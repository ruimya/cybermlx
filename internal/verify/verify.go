package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ruimya/cybermlx/internal/download"
	"github.com/ruimya/cybermlx/internal/recipe"
	"github.com/ruimya/cybermlx/internal/safetensors"
)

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
	path := filepath.Join(model, r.Output.Manifest)
	payload, err := os.ReadFile(path)
	if err != nil {
		return "", recipe.PatchManifest{}, err
	}
	var manifest recipe.PatchManifest
	if err := json.Unmarshal(payload, &manifest); err != nil {
		return "", recipe.PatchManifest{}, fmt.Errorf("decode %s: %w", path, err)
	}
	return path, manifest, nil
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
	if manifest.PatchedEntries != r.Selection.ExpectedEntries {
		return Report{}, fmt.Errorf("expected patched entry count %d, found %d", r.Selection.ExpectedEntries, manifest.PatchedEntries)
	}
	if manifest.Format != r.ExpectedPatches.Format {
		return Report{}, fmt.Errorf("conversion format %q does not match recipe %q", manifest.Format, r.ExpectedPatches.Format)
	}
	if r.Conversion.EffectiveStrategy() == "overlay" {
		return verifyOverlay(r, abs, manifestPath, manifest, full)
	}
	return verifyInplace(r, abs, manifestPath, manifest, full)
}

func modelShards(r *recipe.Recipe, model string) ([]string, error) {
	shards := make([]string, 0, r.Source.Shards)
	for shard := 1; shard <= r.Source.Shards; shard++ {
		path := filepath.Join(model, r.ShardName(shard))
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("missing model shard %s", path)
		}
		shards = append(shards, path)
	}
	return shards, nil
}

func verifyInplace(r *recipe.Recipe, model, manifestPath string, manifest recipe.PatchManifest, full bool) (Report, error) {
	shards, err := modelShards(r, model)
	if err != nil {
		return Report{}, err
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
		Model: model, Manifest: manifestPath, Format: manifest.Format, Entries: len(manifest.Entries),
		Roots: manifest.EditedRoots, Full: full, VerifiedBytes: checked,
	}, nil
}

type overlayIndex struct {
	Metadata struct {
		TotalSize int64 `json:"total_size"`
	} `json:"metadata"`
	WeightMap map[string]string `json:"weight_map"`
}

func maskedName(r *recipe.Recipe, name string) (string, error) {
	if !strings.HasPrefix(name, r.Conversion.MaskFrom) {
		return "", fmt.Errorf("tensor %q does not start with mask prefix %q", name, r.Conversion.MaskFrom)
	}
	return r.Conversion.MaskTo + strings.TrimPrefix(name, r.Conversion.MaskFrom), nil
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func verifyOverlay(r *recipe.Recipe, model, manifestPath string, manifest recipe.PatchManifest, full bool) (Report, error) {
	if manifest.OverlayFile != r.Conversion.OverlayFile {
		return Report{}, fmt.Errorf("overlay file %q does not match recipe %q", manifest.OverlayFile, r.Conversion.OverlayFile)
	}
	if manifest.MaskedEntries != r.ExpectedPatches.MaskedEntries {
		return Report{}, fmt.Errorf("expected %d masked entries, found %d", r.Selection.ExpectedEntries, manifest.MaskedEntries)
	}
	if manifest.OverlayBytes != r.ExpectedPatches.OverlayBytes || manifest.OverlaySHA256 != r.ExpectedPatches.OverlaySHA256 {
		return Report{}, errors.New("overlay identity does not match the pinned recipe")
	}
	if manifest.AdapterRepo != r.Conversion.AdapterRepo ||
		manifest.AdapterRevision != r.Conversion.AdapterRevision ||
		manifest.SpliceScale != r.Conversion.SpliceScale ||
		manifest.EffectiveScale != r.Conversion.EffectiveScale ||
		manifest.TargetBits != r.Conversion.TargetBits || manifest.GroupSize != r.Conversion.GroupSize {
		return Report{}, errors.New("overlay precision provenance does not match the pinned recipe")
	}
	overlayPath := filepath.Join(model, r.Conversion.OverlayFile)
	overlayInfo, err := os.Stat(overlayPath)
	if err != nil || !overlayInfo.Mode().IsRegular() {
		return Report{}, fmt.Errorf("missing overlay %s", overlayPath)
	}
	if manifest.OverlayBytes != overlayInfo.Size() {
		return Report{}, fmt.Errorf("overlay size mismatch: got %d, want %d", overlayInfo.Size(), manifest.OverlayBytes)
	}
	for _, name := range r.Conversion.MetadataFiles {
		asset, ok := r.SourceAsset(name)
		if !ok {
			return Report{}, fmt.Errorf("recipe has no pinned metadata file %s", name)
		}
		valid, err := download.VerifyFile(filepath.Join(model, filepath.FromSlash(name)), asset)
		if err != nil {
			return Report{}, fmt.Errorf("verify metadata %s: %w", name, err)
		}
		if !valid {
			return Report{}, fmt.Errorf("metadata checksum mismatch for %s", name)
		}
	}
	overlayLocations, err := safetensors.Map([]string{overlayPath})
	if err != nil {
		return Report{}, err
	}
	if len(overlayLocations) != r.Selection.ExpectedEntries {
		return Report{}, fmt.Errorf("overlay has %d entries, expected %d", len(overlayLocations), r.Selection.ExpectedEntries)
	}
	shards, err := modelShards(r, model)
	if err != nil {
		return Report{}, err
	}
	baseLocations, err := safetensors.Map(shards)
	if err != nil {
		return Report{}, err
	}
	indexPayload, err := os.ReadFile(filepath.Join(model, "model.safetensors.index.json"))
	if err != nil {
		return Report{}, err
	}
	var index overlayIndex
	if err := json.Unmarshal(indexPayload, &index); err != nil {
		return Report{}, err
	}
	if index.Metadata.TotalSize != r.Conversion.UpstreamTotalSize {
		return Report{}, fmt.Errorf("index total_size is %d, expected %d", index.Metadata.TotalSize, r.Conversion.UpstreamTotalSize)
	}
	names := make([]string, 0, len(manifest.Entries))
	for name := range manifest.Entries {
		names = append(names, name)
	}
	sort.Strings(names)
	checked := int64(0)
	for position, sourceName := range names {
		record := manifest.Entries[sourceName]
		pinned, ok := r.ExpectedPatches.Entries[sourceName]
		if !ok || pinned.Bytes != record.Bytes || pinned.SHA256 != record.SHA256 {
			return Report{}, fmt.Errorf("conversion manifest differs from pinned hash for %s", sourceName)
		}
		targetName := record.TargetName
		if targetName == "" {
			targetName = r.Base.Prefix + sourceName
		}
		location, ok := overlayLocations[targetName]
		if !ok {
			return Report{}, fmt.Errorf("overlay has no tensor %q", targetName)
		}
		if index.WeightMap[targetName] != r.Conversion.OverlayFile {
			return Report{}, fmt.Errorf("index does not route %s to the overlay", targetName)
		}
		if _, duplicate := baseLocations[targetName]; duplicate {
			return Report{}, fmt.Errorf("base shard still exposes duplicate tensor %s", targetName)
		}
		masked, err := maskedName(r, targetName)
		if err != nil {
			return Report{}, err
		}
		maskedLocation, ok := baseLocations[masked]
		if !ok {
			return Report{}, fmt.Errorf("base shard has no masked tensor %s", masked)
		}
		if index.WeightMap[masked] != filepath.Base(maskedLocation.Path) {
			return Report{}, fmt.Errorf("index does not route masked tensor %s to its base shard", masked)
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
			if (position+1)%15 == 0 || position+1 == len(names) {
				fmt.Printf("verified %d/%d\n", position+1, len(names))
			}
		}
	}
	if full {
		actual, err := fileSHA256(overlayPath)
		if err != nil {
			return Report{}, err
		}
		if actual != manifest.OverlaySHA256 {
			return Report{}, errors.New("overlay file SHA-256 mismatch")
		}
	}
	return Report{
		Model: model, Manifest: manifestPath, Format: manifest.Format, Entries: len(manifest.Entries),
		Roots: manifest.EditedRoots, Full: full, VerifiedBytes: checked,
	}, nil
}
