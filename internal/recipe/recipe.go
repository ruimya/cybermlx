package recipe

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed data/*/*.json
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
	Format          string           `json:"format"`
	BaseRepo        string           `json:"base_repo"`
	BaseRevision    string           `json:"base_revision"`
	CyberRepo       string           `json:"cyber_repo"`
	CyberRevision   string           `json:"cyber_revision"`
	SourceRepo      string           `json:"source_repo"`
	SourceRevision  string           `json:"source_revision"`
	EditedRoots     int              `json:"edited_tensor_roots"`
	PatchedEntries  int              `json:"patched_quantized_entries"`
	OverlayFile     string           `json:"overlay_file,omitempty"`
	OverlayBytes    int64            `json:"overlay_bytes,omitempty"`
	OverlaySHA256   string           `json:"overlay_sha256,omitempty"`
	MaskedEntries   int              `json:"masked_base_entries,omitempty"`
	AdapterRepo     string           `json:"adapter_repo,omitempty"`
	AdapterRevision string           `json:"adapter_revision,omitempty"`
	SpliceScale     float64          `json:"splice_scale,omitempty"`
	EffectiveScale  float64          `json:"effective_scale,omitempty"`
	TargetBits      int              `json:"target_bits,omitempty"`
	GroupSize       int              `json:"group_size,omitempty"`
	Entries         map[string]Patch `json:"entries"`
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
	Format   string `json:"format"`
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

type Conversion struct {
	Strategy          string   `json:"strategy"`
	OverlayFile       string   `json:"overlay_file,omitempty"`
	MaskFrom          string   `json:"mask_from,omitempty"`
	MaskTo            string   `json:"mask_to,omitempty"`
	MetadataFiles     []string `json:"metadata_files,omitempty"`
	UpstreamTotalSize int64    `json:"upstream_total_size,omitempty"`
	TargetBits        int      `json:"target_bits,omitempty"`
	GroupSize         int      `json:"group_size,omitempty"`
	AdapterRepo       string   `json:"adapter_repo,omitempty"`
	AdapterRevision   string   `json:"adapter_revision,omitempty"`
	SpliceScale       float64  `json:"splice_scale,omitempty"`
	EffectiveScale    float64  `json:"effective_scale,omitempty"`
}

func (c Conversion) EffectiveStrategy() string {
	if c.Strategy == "" {
		return "inplace"
	}
	return c.Strategy
}

type Preset struct {
	MaxModelLen        int    `json:"max_model_len"`
	KVCache            string `json:"kv_cache"`
	ExpertCacheMiB     int    `json:"expert_cache_mib"`
	UseDraft           bool   `json:"use_draft"`
	ActQuant           string `json:"act_quant"`
	Thinking           string `json:"thinking,omitempty"`
	PrefixCacheEntries int    `json:"prefix_cache_entries,omitempty"`
}

type Runtime struct {
	TokenBudget int               `json:"token_budget,omitempty"`
	ModelName   string            `json:"model_name"`
	DefaultPort int               `json:"default_port"`
	Presets     map[string]Preset `json:"presets"`
}

type Recipe struct {
	SchemaVersion int         `json:"schema_version"`
	Name          string      `json:"name"`
	Aliases       []string    `json:"aliases,omitempty"`
	Description   string      `json:"description"`
	License       string      `json:"license"`
	PrecisionBits int         `json:"precision_bits"`
	Conversion    Conversion  `json:"conversion"`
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

const DefaultName = "inkling-2-mini-cyber"

var builtinFiles = []string{"qwen/recipe.json", "inkling/recipe.json"}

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

func load(recipeFile string) (*Recipe, error) {
	var r Recipe
	if err := readJSON(recipeFile, &r); err != nil {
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

func Builtin() (*Recipe, error) { return ByName(DefaultName) }

func All() ([]*Recipe, error) {
	result := make([]*Recipe, 0, len(builtinFiles))
	for _, name := range builtinFiles {
		r, err := load(name)
		if err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, nil
}

func ByName(name string) (*Recipe, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		name = DefaultName
	}
	recipes, err := All()
	if err != nil {
		return nil, err
	}
	for _, r := range recipes {
		if name == strings.ToLower(r.Name) {
			return r, nil
		}
		for _, alias := range r.Aliases {
			if name == strings.ToLower(alias) {
				return r, nil
			}
		}
	}
	available := make([]string, 0, len(recipes))
	for _, r := range recipes {
		available = append(available, r.Name)
	}
	return nil, fmt.Errorf("unknown recipe %q (available: %s)", name, strings.Join(available, ", "))
}

func (r *Recipe) ShortName() string {
	if len(r.Aliases) > 0 {
		return r.Aliases[0]
	}
	return r.Name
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
	if r.ExpectedPatches.BaseRepo != "" && r.ExpectedPatches.BaseRepo != r.Base.Repo {
		return errors.New("expected patch hashes do not match the base repository")
	}
	if r.ExpectedPatches.Format == "" {
		return errors.New("expected patch manifest has no format")
	}
	if len(r.ExpectedPatches.Entries) != r.Selection.ExpectedEntries {
		return fmt.Errorf("expected %d patch hashes, found %d", r.Selection.ExpectedEntries, len(r.ExpectedPatches.Entries))
	}
	if r.ExpectedPatches.EditedRoots != r.Selection.ExpectedRoots || r.ExpectedPatches.PatchedEntries != r.Selection.ExpectedEntries {
		return errors.New("expected patch counts do not match the recipe selection")
	}
	if r.Source.Shards <= 0 || r.Cache.BlockBytes <= 0 {
		return errors.New("invalid shard or cache configuration")
	}
	if r.Runtime.DefaultPort <= 0 || r.Runtime.DefaultPort > 65535 {
		return errors.New("invalid runtime default port")
	}
	switch r.Conversion.EffectiveStrategy() {
	case "inplace":
	case "overlay":
		if r.Conversion.OverlayFile == "" || filepath.Base(r.Conversion.OverlayFile) != r.Conversion.OverlayFile {
			return errors.New("overlay recipe requires a safe overlay_file name")
		}
		if r.Conversion.MaskFrom == "" || len(r.Conversion.MaskFrom) != len(r.Conversion.MaskTo) {
			return errors.New("overlay mask prefixes must be non-empty and equal length")
		}
		if r.Conversion.UpstreamTotalSize <= 0 || r.Conversion.TargetBits <= 0 || r.Conversion.GroupSize <= 0 {
			return errors.New("overlay recipe has incomplete precision metadata")
		}
		if r.ExpectedPatches.OverlayFile != r.Conversion.OverlayFile ||
			r.ExpectedPatches.OverlayBytes <= 0 || r.ExpectedPatches.OverlaySHA256 == "" ||
			r.ExpectedPatches.MaskedEntries != r.Selection.ExpectedEntries {
			return errors.New("overlay output identity is not fully pinned")
		}
		if r.ExpectedPatches.AdapterRepo != r.Conversion.AdapterRepo ||
			r.ExpectedPatches.AdapterRevision != r.Conversion.AdapterRevision ||
			r.ExpectedPatches.SpliceScale != r.Conversion.SpliceScale ||
			r.ExpectedPatches.EffectiveScale != r.Conversion.EffectiveScale ||
			r.ExpectedPatches.TargetBits != r.Conversion.TargetBits ||
			r.ExpectedPatches.GroupSize != r.Conversion.GroupSize {
			return errors.New("overlay precision provenance does not match the recipe")
		}
		for _, name := range r.Conversion.MetadataFiles {
			if _, ok := manifestFile(r.SourceManifest, name); !ok {
				return fmt.Errorf("source manifest is missing overlay metadata %s", name)
			}
		}
	default:
		return fmt.Errorf("unsupported conversion strategy %q", r.Conversion.Strategy)
	}
	if r.Draft.Format == "" {
		r.Draft.Format = "mxfp4"
	}
	for shard := 1; shard <= r.Source.Shards; shard++ {
		if _, ok := r.SourceFile(shard); !ok {
			return fmt.Errorf("source manifest is missing %s", r.ShardName(shard))
		}
	}
	return nil
}

func manifestFile(manifest Manifest, name string) (File, bool) {
	for _, file := range manifest.Files {
		if file.Name == name {
			return file, true
		}
	}
	return File{}, false
}

func (r *Recipe) SourceAsset(name string) (File, bool) {
	return manifestFile(r.SourceManifest, name)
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

func DefaultInferraxPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin", "inferrax"), nil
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
		inferrax, err = DefaultInferraxPath()
		if err != nil {
			return Paths{}, err
		}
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
