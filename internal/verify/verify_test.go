package verify

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func writeFixture(t *testing.T, path, name string, payload []byte) int64 {
	t.Helper()
	header := map[string]any{
		name: map[string]any{
			"dtype": "U8", "shape": []int{len(payload)}, "data_offsets": []int{0, len(payload)},
		},
	}
	encoded, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	for len(encoded)%8 != 0 {
		encoded = append(encoded, ' ')
	}
	var length [8]byte
	binary.LittleEndian.PutUint64(length[:], uint64(len(encoded)))
	if err := os.WriteFile(path, append(append(length[:], encoded...), payload...), 0o644); err != nil {
		t.Fatal(err)
	}
	return int64(8 + len(encoded))
}

func TestFullVerificationDetectsTampering(t *testing.T) {
	model := t.TempDir()
	sourceName := "model.layers.8.self_attn.o_proj.weight"
	targetName := "language_model." + sourceName
	data := []byte("cyber")
	shard := filepath.Join(model, "model-00001-of-00001.safetensors")
	dataOffset := writeFixture(t, shard, targetName, data)
	hash := sha256.Sum256(data)
	patch := recipe.Patch{Bytes: int64(len(data)), SHA256: hex.EncodeToString(hash[:]), TargetName: targetName}
	r := &recipe.Recipe{
		Source:          recipe.ModelSource{Repo: "example/source", Revision: "source-revision", Shards: 1, ShardTemplate: "model-%05d-of-00001.safetensors"},
		Base:            recipe.BaseModel{Revision: "base-revision", Prefix: "language_model."},
		Output:          recipe.Output{Manifest: "CYBERMLX_CONVERSION.json"},
		Selection:       recipe.Selection{ExpectedEntries: 1, ExpectedRoots: 1},
		ExpectedPatches: recipe.PatchManifest{Format: "cybermlx-delta-v1", Entries: map[string]recipe.Patch{sourceName: patch}},
	}
	manifest := recipe.PatchManifest{
		Format: "cybermlx-delta-v1", BaseRevision: "base-revision",
		SourceRepo: "example/source", SourceRevision: "source-revision", EditedRoots: 1, PatchedEntries: 1,
		Entries: map[string]recipe.Patch{sourceName: patch},
	}
	payload, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(model, r.Output.Manifest), payload, 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := Model(r, model, true)
	if err != nil {
		t.Fatal(err)
	}
	if report.VerifiedBytes != 5 {
		t.Fatalf("verified %d bytes", report.VerifiedBytes)
	}
	file, err := os.OpenFile(shard, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteAt([]byte("X"), dataOffset); err != nil {
		t.Fatal(err)
	}
	file.Close()
	if _, err := Model(r, model, true); err == nil {
		t.Fatal("tampered tensor passed verification")
	}
}

func TestOverlayVerificationChecksRoutingAndPinnedIdentity(t *testing.T) {
	model := t.TempDir()
	targetName := "language_model.model.layers.4.self_attn.o_proj.weight"
	maskedName := "cybermlx_old__.model.layers.4.self_attn.o_proj.weight"
	data := []byte("eight-bit-cyber")
	overlayName := "model-cyber-overlay.safetensors"
	overlayPath := filepath.Join(model, overlayName)
	writeFixture(t, overlayPath, targetName, data)
	baseName := "model-00001-of-00001.safetensors"
	writeFixture(t, filepath.Join(model, baseName), maskedName, []byte("old-four-bit"))

	tensorHash := sha256.Sum256(data)
	overlayPayload, err := os.ReadFile(overlayPath)
	if err != nil {
		t.Fatal(err)
	}
	overlayHash := sha256.Sum256(overlayPayload)
	patch := recipe.Patch{Bytes: int64(len(data)), SHA256: hex.EncodeToString(tensorHash[:]), TargetName: targetName}
	expected := recipe.PatchManifest{
		Format: "cybermlx-overlay-v1", OverlayFile: overlayName, OverlayBytes: int64(len(overlayPayload)),
		OverlaySHA256: hex.EncodeToString(overlayHash[:]), MaskedEntries: 1,
		Entries: map[string]recipe.Patch{targetName: patch},
	}
	r := &recipe.Recipe{
		Source:    recipe.ModelSource{Repo: "example/cyber", Revision: "source-revision", Shards: 1, ShardTemplate: "model-%05d-of-00001.safetensors"},
		Base:      recipe.BaseModel{Revision: "base-revision"},
		Output:    recipe.Output{Manifest: "CYBERMLX_CONVERSION.json"},
		Selection: recipe.Selection{ExpectedEntries: 1, ExpectedRoots: 1},
		Conversion: recipe.Conversion{
			Strategy: "overlay", OverlayFile: overlayName, MaskFrom: "language_model", MaskTo: "cybermlx_old__", UpstreamTotalSize: 123,
		},
		ExpectedPatches: expected,
	}
	index := overlayIndex{}
	index.Metadata.TotalSize = 123
	index.WeightMap = map[string]string{targetName: overlayName, maskedName: baseName}
	indexPayload, _ := json.Marshal(index)
	if err := os.WriteFile(filepath.Join(model, "model.safetensors.index.json"), indexPayload, 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := expected
	manifest.BaseRevision = "base-revision"
	manifest.SourceRepo = "example/cyber"
	manifest.SourceRevision = "source-revision"
	manifest.EditedRoots = 1
	manifest.PatchedEntries = 1
	manifestPayload, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(model, r.Output.Manifest), manifestPayload, 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := Model(r, model, true)
	if err != nil {
		t.Fatal(err)
	}
	if report.VerifiedBytes != int64(len(data)) {
		t.Fatalf("verified %d bytes", report.VerifiedBytes)
	}

	file, err := os.OpenFile(overlayPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	locationOffset := writeFixtureOffset(t, overlayPath)
	if _, err := file.WriteAt([]byte("X"), locationOffset); err != nil {
		file.Close()
		t.Fatal(err)
	}
	_ = file.Close()
	if _, err := Model(r, model, true); err == nil {
		t.Fatal("tampered overlay passed verification")
	}
}

func writeFixtureOffset(t *testing.T, path string) int64 {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var raw [8]byte
	if _, err := file.Read(raw[:]); err != nil {
		t.Fatal(err)
	}
	return 8 + int64(binary.LittleEndian.Uint64(raw[:]))
}
