package buildmodel

import (
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func TestSelectedTensorHasStrictLayerBounds(t *testing.T) {
	r, err := recipe.Builtin()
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
