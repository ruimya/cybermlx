package buildmodel

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
	"github.com/ruimya/cybermlx/internal/safetensors"
)

func TestSelectedTensorHasStrictLayerBounds(t *testing.T) {
	r, err := recipe.ByName("qwen")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{
		"model.layers.8.self_attn.o_proj.weight":          true,
		"model.layers.35.mlp.switch_mlp.down_proj.scales": true,
		"model.layers.7.self_attn.o_proj.weight":          false,
		"model.layers.36.self_attn.o_proj.weight":         false,
		"model.layers.8.self_attn.q_proj.weight":          false,
	}
	for name, want := range cases {
		if got := SelectedTensor(name, r); got != want {
			t.Errorf("SelectedTensor(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestMaskShardHeaderPreservesDataAndHidesOldTensorName(t *testing.T) {
	oldName := "language_model.model.layers.4.self_attn.o_proj.weight"
	newName := "cybermlx_old__.model.layers.4.self_attn.o_proj.weight"
	payload := []byte("old-4bit")
	header := map[string]any{
		oldName: map[string]any{"dtype": "U8", "shape": []int{len(payload)}, "data_offsets": []int{0, len(payload)}},
	}
	encoded, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	for len(encoded)%8 != 0 {
		encoded = append(encoded, ' ')
	}
	var raw [8]byte
	binary.LittleEndian.PutUint64(raw[:], uint64(len(encoded)))
	path := filepath.Join(t.TempDir(), "model.safetensors")
	if err := os.WriteFile(path, append(append(raw[:], encoded...), payload...), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &recipe.Recipe{Conversion: recipe.Conversion{MaskFrom: "language_model", MaskTo: "cybermlx_old__"}}
	if err := maskShardHeader(r, path, []string{oldName}); err != nil {
		t.Fatal(err)
	}
	locations, err := safetensors.Map([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := locations[oldName]; exists {
		t.Fatal("old tensor name is still visible")
	}
	location, exists := locations[newName]
	if !exists {
		t.Fatal("masked tensor name is missing")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data[location.Begin:location.End]) != string(payload) {
		t.Fatal("masking changed tensor data")
	}
}
