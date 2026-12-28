package runtime

import (
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func TestBalancedCommandUsesFP16AndDFlash2(t *testing.T) {
	r, err := recipe.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	paths, err := r.Resolve("/tmp/Models", "")
	if err != nil {
		t.Fatal(err)
	}
	command, err := commandForVersion(r, paths, Options{Preset: "balanced", Mode: "serve"}, "inferrax", false)
	if err != nil {
		t.Fatal(err)
	}
	joined := Quote(command)
	for _, expected := range []string{"--kv-cache fp16", "--max-model-len 65536", "--draft /tmp/Models/MLX/Qwen4-35B-A3B-Dflash2"} {
		if !containsText(joined, expected) {
			t.Errorf("command %q does not contain %q", joined, expected)
		}
	}
}

func TestQualityCommandDisablesDraftAndActivationQuantization(t *testing.T) {
	r, _ := recipe.Builtin()
	paths, _ := r.Resolve("/tmp/Models", "")
	command, err := commandForVersion(r, paths, Options{Preset: "quality", Mode: "chat"}, "inferrax", false)
	if err != nil {
		t.Fatal(err)
	}
	joined := Quote(command)
	if !containsText(joined, "--no-draft") || !containsText(joined, "--act-quant off") {
		t.Fatalf("unexpected quality command %q", joined)
	}
}

func TestLegacyUIEngineUsesCompatibleArguments(t *testing.T) {
	r, _ := recipe.Builtin()
	paths, _ := r.Resolve("/tmp/Models", "")
	command, err := commandForVersion(r, paths, Options{Preset: "balanced", Mode: "serve"}, "/Applications/Inferrax UI.app/Contents/MacOS/inferrax-server", true)
	if err != nil {
		t.Fatal(err)
	}
	joined := Quote(command)
	if containsArg(command, "--model") || containsArg(command, "--offline") || len(command) < 3 || command[2] != paths.Output {
		t.Fatalf("unexpected legacy command %q", joined)
	}
	if _, err := commandForVersion(r, paths, Options{Preset: "fast", Mode: "serve"}, "inferrax", true); err == nil {
		t.Fatal("legacy Inferrax unexpectedly accepted INT8 KV")
	}
}

func containsArg(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func containsText(value, target string) bool {
	for index := 0; index+len(target) <= len(value); index++ {
		if value[index:index+len(target)] == target {
			return true
		}
	}
	return false
}
