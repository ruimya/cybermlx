package recipe

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed data/*.json
var dataFS embed.FS

type LFS struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type File struct {
	Name   string `json:"rfilename"`
	BlobID string `json:"blobId"`
	Size   int64  `json:"size"`
	LFS    *LFS   `json:"lfs,omitempty"`
}

type Manifest struct {
	ID       string `json:"id"`
	Revision string `json:"sha"`
	Files    []File `json:"siblings"`
}

type Patch struct {
	Bytes      int64  `json:"bytes"`
	SHA256     string `json:"sha256"`
	TargetName string `json:"target_name,omitempty"`
}

type PatchManifest struct {
	Format         string           `json:"format"`
	BaseRepo       string           `json:"base_repo"`
	BaseRevision   string           `json:"base_revision"`
	CyberRepo      string           `json:"cyber_repo"`
	CyberRevision  string           `json:"cyber_revision"`
	SourceRepo     string           `json:"source_repo"`
	SourceRevision string           `json:"source_revision"`
	EditedRoots    int              `json:"edited_tensor_roots"`
	PatchedEntries int              `json:"patched_quantized_entries"`
	Entries        map[string]Patch `json:"entries"`
}

func (p PatchManifest) EffectiveSourceRepo() string {
	if p.SourceRepo != "" {
		return p.SourceRepo
	}
	return p.CyberRepo
}

func (p PatchManifest) EffectiveSourceRevision() string {
	if p.SourceRevision != "" {
		return p.SourceRevision
	}
	return p.CyberRevision
}

type ModelSource struct {
	Repo             string `json:"repo"`
	Revision         string `json:"revision"`
	Manifest         string `json:"manifest"`
	ExpectedPatches  string `json:"expected_patches"`
	Shards           int    `json:"shards"`
	ShardTemplate    string `json:"shard_template"`
	HeaderProbeBytes int64  `json:"header_probe_bytes"`
	Prefix           string `json:"prefix"`
}

type BaseModel struct {
	Repo     string `json:"repo"`
	Revision string `json:"revision"`
	Manifest string `json:"manifest"`
	Path     string `json:"path"`
	Prefix   string `json:"prefix"`
}

type DraftModel struct {
	Repo     string `json:"repo"`
	Revision string `json:"revision"`
	Manifest string `json:"manifest"`
	Path     string `json:"path"`
}

type Output struct {
	Path     string `json:"path"`
	Manifest string `json:"manifest"`
}

type Cache struct {
	Path       string `json:"path"`
	BlockBytes int64  `json:"block_bytes"`
}

type Selection struct {
	LayerStart          int      `json:"layer_start"`
	LayerEnd            int      `json:"layer_end"`
	Markers             []string `json:"markers"`
	ExpectedRoots       int      `json:"expected_roots"`
	ExpectedEntries     int      `json:"expected_entries"`
	EstimatedDeltaBytes int64    `json:"estimated_delta_bytes"`
}

type Preset struct {
	MaxModelLen    int    `json:"max_model_len"`
	KVCache        string `json:"kv_cache"`
	ExpertCacheMiB int    `json:"expert_cache_mib"`
	UseDraft       bool   `json:"use_draft"`
	ActQuant       string `json:"act_quant"`
}

type Runtime struct {
	Inferrax  string            `json:"inferrax"`
	ModelName string            `json:"model_name"`
	Presets   map[string]Preset `json:"presets"`
}

type Recipe struct {
	SchemaVersion int         `json:"schema_version"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	License       string      `json:"license"`
	PrecisionBits int         `json:"precision_bits"`
	Source        ModelSource `json:"source"`
	Base          BaseModel   `json:"base"`
	Draft         DraftModel  `json:"draft"`
	Output        Output      `json:"output"`
	Cache         Cache       `json:"cache"`
	Selection     Selection   `json:"selection"`
	Runtime       Runtime     `json:"runtime"`

	SourceManifest  Manifest      `json:"-"`
	BaseManifest    Manifest      `json:"-"`
	DraftManifest   Manifest      `json:"-"`
	ExpectedPatches PatchManifest `json:"-"`
}

type Paths struct {
	ModelsRoot string
	Base       string
	Draft      string
	Output     string
	Building   string
	Cache      string
	Inferrax   string
}

func readJSON(name string, value any) error {
	payload, err := dataFS.ReadFile("data/" + name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(payload, value); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	return nil
}

func Builtin() (*Recipe, error) {
	var r Recipe
	if err := readJSON("recipe.json", &r); err != nil {
		return nil, err
	}
	if err := readJSON(r.Source.Manifest, &r.SourceManifest); err != nil {
		return nil, err
	}
	if err := readJSON(r.Base.Manifest, &r.BaseManifest); err != nil {
		return nil, err
	}
	if err := readJSON(r.Draft.Manifest, &r.DraftManifest); err != nil {
		return nil, err
	}
	if err := readJSON(r.Source.ExpectedPatches, &r.ExpectedPatches); err != nil {
		return nil, err
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &r, nil
}

func (r *Recipe) Validate() error {
	if r.SchemaVersion != 1 {
		return fmt.Errorf("unsupported recipe schema %d", r.SchemaVersion)
	}
	if r.SourceManifest.ID != r.Source.Repo || r.SourceManifest.Revision != r.Source.Revision {
		return errors.New("source manifest does not match its pinned revision")
	}
	if r.BaseManifest.ID != r.Base.Repo || r.BaseManifest.Revision != r.Base.Revision {
		return errors.New("base manifest does not match its pinned revision")
	}
	if r.DraftManifest.ID != r.Draft.Repo || r.DraftManifest.Revision != r.Draft.Revision {
		return errors.New("draft manifest does not match its pinned revision")
	}
	if r.ExpectedPatches.EffectiveSourceRepo() != r.Source.Repo ||
		r.ExpectedPatches.EffectiveSourceRevision() != r.Source.Revision {
		return errors.New("expected patch hashes do not match the source revision")
	}
	if r.ExpectedPatches.BaseRevision != r.Base.Revision {
		return errors.New("expected patch hashes do not match the base revision")
	}
	if len(r.ExpectedPatches.Entries) != r.Selection.ExpectedEntries {
		return fmt.Errorf("expected %d patch hashes, found %d", r.Selection.ExpectedEntries, len(r.ExpectedPatches.Entries))
	}
	if r.Source.Shards <= 0 || r.Cache.BlockBytes <= 0 {
		return errors.New("invalid shard or cache configuration")
	}
	for shard := 1; shard <= r.Source.Shards; shard++ {
		if _, ok := r.SourceFile(shard); !ok {
			return fmt.Errorf("source manifest is missing %s", r.ShardName(shard))
		}
	}
	return nil
}

func (r *Recipe) ShardName(shard int) string {
	return fmt.Sprintf(r.Source.ShardTemplate, shard)
}

func (r *Recipe) SourceFile(shard int) (File, bool) {
	name := r.ShardName(shard)
	for _, file := range r.SourceManifest.Files {
		if file.Name == name {
			return file, true
		}
	}
	return File{}, false
}

func DefaultModelsRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Models"), nil
}

func (r *Recipe) Resolve(modelsRoot, inferraxOverride string) (Paths, error) {
	if modelsRoot == "" {
		var err error
		modelsRoot, err = DefaultModelsRoot()
		if err != nil {
			return Paths{}, err
		}
	}
	abs, err := filepath.Abs(modelsRoot)
	if err != nil {
		return Paths{}, err
	}
	output := filepath.Join(abs, filepath.FromSlash(r.Output.Path))
	inferrax := inferraxOverride
	if inferrax == "" {
		inferrax = filepath.Join(abs, filepath.FromSlash(r.Runtime.Inferrax))
	}
	return Paths{
		ModelsRoot: abs,
		Base:       filepath.Join(abs, filepath.FromSlash(r.Base.Path)),
		Draft:      filepath.Join(abs, filepath.FromSlash(r.Draft.Path)),
		Output:     output,
		Building:   filepath.Join(filepath.Dir(output), "."+filepath.Base(output)+".building"),
		Cache:      filepath.Join(abs, filepath.FromSlash(r.Cache.Path)),
		Inferrax:   inferrax,
	}, nil
}

func ManifestBytes(m Manifest) int64 {
	var total int64
	for _, file := range m.Files {
		if file.Name != ".gitattributes" {
			total += file.Size
		}
	}
	return total
}
