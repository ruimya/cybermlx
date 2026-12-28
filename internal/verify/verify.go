package verify

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/ruimya/cybermlx/internal/recipe"
	"github.com/ruimya/cybermlx/internal/safetensors"
)

const legacyManifest = "CYBER_CONVERSION.json"

type Report struct {
	Model         string `json:"model"`
	Manifest      string `json:"manifest"`
	Format        string `json:"format"`
	Entries       int    `json:"entries"`
	Roots         int    `json:"roots"`
	Full          bool   `json:"full"`
	VerifiedBytes int64  `json:"verified_bytes"`
}

func loadManifest(r *recipe.Recipe, model string) (string, recipe.PatchManifest, error) {
	for _, name := range []string{r.Output.Manifest, legacyManifest} {
		path := filepath.Join(model, name)
		payload, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", recipe.PatchManifest{}, err
		}
		var manifest recipe.PatchManifest
		if err := json.Unmarshal(payload, &manifest); err != nil {
			return "", recipe.PatchManifest{}, fmt.Errorf("decode %s: %w", path, err)
		}
		return path, manifest, nil
	}
	return "", recipe.PatchManifest{}, fmt.Errorf("no CyberMLX conversion manifest in %s", model)
}

func Model(r *recipe.Recipe, model string, full bool) (Report, error) {
	abs, err := filepath.Abs(model)
	if err != nil {
		return Report{}, err
	}
	manifestPath, manifest, err := loadManifest(r, abs)
	if err != nil {
		return Report{}, err
	}
	if manifest.EffectiveSourceRepo() != r.Source.Repo || manifest.EffectiveSourceRevision() != r.Source.Revision {
		return Report{}, errors.New("conversion source does not match the pinned recipe")
	}
	if manifest.BaseRevision != r.Base.Revision {
		return Report{}, errors.New("conversion base does not match the pinned recipe")
	}
	if len(manifest.Entries) != r.Selection.ExpectedEntries {
		return Report{}, fmt.Errorf("expected %d entries, found %d", r.Selection.ExpectedEntries, len(manifest.Entries))
	}
	if manifest.EditedRoots != r.Selection.ExpectedRoots {
		return Report{}, fmt.Errorf("expected %d edited roots, found %d", r.Selection.ExpectedRoots, manifest.EditedRoots)
	}
	shards := make([]string, 0, r.Source.Shards)
	for shard := 1; shard <= r.Source.Shards; shard++ {
		path := filepath.Join(abs, r.ShardName(shard))
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			return Report{}, fmt.Errorf("missing model shard %s", path)
		}
		shards = append(shards, path)
	}
	locations, err := safetensors.Map(shards)
	if err != nil {
		return Report{}, err
	}
	names := make([]string, 0, len(manifest.Entries))
	for name := range manifest.Entries {
		names = append(names, name)
	}
	sort.Strings(names)
	var checked int64
	for index, sourceName := range names {
		record := manifest.Entries[sourceName]
		pinned, ok := r.ExpectedPatches.Entries[sourceName]
		if !ok || pinned.Bytes != record.Bytes || pinned.SHA256 != record.SHA256 {
			return Report{}, fmt.Errorf("conversion manifest differs from pinned hash for %s", sourceName)
		}
		targetName := record.TargetName
		if targetName == "" {
			targetName = r.Base.Prefix + sourceName
		}
		location, ok := locations[targetName]
		if !ok {
			return Report{}, fmt.Errorf("converted model has no tensor %q", targetName)
		}
		if location.Size() != record.Bytes {
			return Report{}, fmt.Errorf("size mismatch for %s", targetName)
		}
		if full {
			actual, err := safetensors.SHA256Region(location.Path, location.Begin, location.End)
			if err != nil {
				return Report{}, err
			}
			if actual != record.SHA256 {
				return Report{}, fmt.Errorf("SHA-256 mismatch for %s", targetName)
			}
			checked += location.Size()
			if (index+1)%30 == 0 || index+1 == len(names) {
				fmt.Printf("verified %d/%d\n", index+1, len(names))
			}
		}
	}
	return Report{
		Model: abs, Manifest: manifestPath, Format: manifest.Format, Entries: len(manifest.Entries),
		Roots: manifest.EditedRoots, Full: full, VerifiedBytes: checked,
	}, nil
}
