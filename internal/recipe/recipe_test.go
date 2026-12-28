package recipe

import "testing"

func TestBuiltinRecipe(t *testing.T) {
	r, err := Builtin()
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "qwen4-35b-a3b-cyber" {
		t.Fatalf("unexpected name %q", r.Name)
	}
	if r.Source.Revision != "05e94f8e6190eb1eedd5fb60ae1964e1be3b0ef5" {
		t.Fatalf("unexpected source revision %q", r.Source.Revision)
	}
	if len(r.ExpectedPatches.Entries) != 252 || r.Selection.ExpectedRoots != 84 {
		t.Fatalf("unexpected patch set: %d entries, %d roots", len(r.ExpectedPatches.Entries), r.Selection.ExpectedRoots)
	}
	if r.Runtime.Presets["balanced"].KVCache != "fp16" || r.Runtime.Presets["balanced"].MaxModelLen != 65536 {
		t.Fatal("balanced preset lost the FP16 64K defaults")
	}
	if ManifestBytes(r.BaseManifest) < 30_000_000_000 {
		t.Fatal("base manifest size is unexpectedly small")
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
	if paths.Output != "/tmp/CyberMLXModels/MLX/Qwen4-35B-A3B-Cyber-Inferrax-MLX-4bit" {
		t.Fatalf("unexpected output path %q", paths.Output)
	}
}
