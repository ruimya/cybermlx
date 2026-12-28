package recipe

import (
	"strings"
	"testing"
)

func TestBuiltinRecipe(t *testing.T) {
	r, err := Builtin()
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "inkling-2-mini-cyber" {
		t.Fatalf("unexpected name %q", r.Name)
	}
	if r.Source.Revision != "41732f51e315c1572002a3d3d2b7954a353bbb67" {
		t.Fatalf("unexpected source revision %q", r.Source.Revision)
	}
	if len(r.ExpectedPatches.Entries) != 60 || r.Selection.ExpectedRoots != 20 {
		t.Fatalf("unexpected patch set: %d entries, %d roots", len(r.ExpectedPatches.Entries), r.Selection.ExpectedRoots)
	}
	if r.Runtime.Presets["balanced"].KVCache != "fp16" || r.Runtime.Presets["balanced"].MaxModelLen != 65536 {
		t.Fatal("balanced preset lost the FP16 64K defaults")
	}
	if ManifestBytes(r.BaseManifest) < 17_000_000_000 {
		t.Fatal("base manifest size is unexpectedly small")
	}
}

func TestInklingRecipeAndAliases(t *testing.T) {
	all, err := All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("got %d built-in recipes, want 2", len(all))
	}
	for _, name := range []string{"inkling", "inkling-cyber", "INKLING-2-MINI-CYBER"} {
		r, err := ByName(name)
		if err != nil {
			t.Fatalf("ByName(%q): %v", name, err)
		}
		if r.Name != "inkling-2-mini-cyber" {
			t.Fatalf("ByName(%q) selected %q", name, r.Name)
		}
		if r.Conversion.EffectiveStrategy() != "overlay" || r.Conversion.TargetBits != 8 {
			t.Fatal("Inkling lost its mixed-precision overlay configuration")
		}
		if r.Draft.Format != "mxfp8" || r.Runtime.DefaultPort != 18082 {
			t.Fatal("Inkling lost its optimized runtime defaults")
		}
	}
}

func TestUnknownRecipeListsSupportedModels(t *testing.T) {
	_, err := ByName("missing")
	if err == nil || !strings.Contains(err.Error(), "qwen4-35b-a3b-cyber") || !strings.Contains(err.Error(), "inkling-2-mini-cyber") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestResolveUsesUnifiedModelsRoot(t *testing.T) {
	r, err := Builtin()
	if err != nil {
		t.Fatal(err)
	}
	paths, err := r.Resolve("/tmp/CyberMLXModels", "")
	if err != nil {
		t.Fatal(err)
	}
	if paths.Output != "/tmp/CyberMLXModels/MLX/Inkling-2-Mini-Cyber-MLX-4bit" {
		t.Fatalf("unexpected output path %q", paths.Output)
	}
	if paths.Inferrax == "/tmp/CyberMLXModels/Inferrax/inferrax" {
		t.Fatal("Inferrax executable must not be stored under the model root")
	}
}
