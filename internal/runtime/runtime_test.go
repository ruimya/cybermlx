package runtime

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func TestBalancedCommandUsesFP16AndDFlash2(t *testing.T) {
	r, err := recipe.ByName("qwen")
	if err != nil {
		t.Fatal(err)
	}
	paths, err := r.Resolve("/tmp/Models", "")
	if err != nil {
		t.Fatal(err)
	}
	command, err := commandFor(r, paths, Options{Preset: "balanced", Mode: "serve"}, "inferrax")
	if err != nil {
		t.Fatal(err)
	}
	joined := Quote(command)
	for _, expected := range []string{"--prefix-cache-entries 1", "--token-budget 1024", "--kv-cache fp16", "--max-model-len 65536", "--draft /tmp/Models/MLX/Qwen4-35B-A3B-Dflash2"} {
		if !containsText(joined, expected) {
			t.Errorf("command %q does not contain %q", joined, expected)
		}
	}
}

func TestQualityCommandDisablesDraftAndActivationQuantization(t *testing.T) {
	r, _ := recipe.ByName("qwen")
	paths, _ := r.Resolve("/tmp/Models", "")
	command, err := commandFor(r, paths, Options{Preset: "quality", Mode: "chat"}, "inferrax")
	if err != nil {
		t.Fatal(err)
	}
	joined := Quote(command)
	if !containsText(joined, "--no-draft") || !containsText(joined, "--act-quant off") {
		t.Fatalf("unexpected quality command %q", joined)
	}
}

func TestInklingBalancedCommandUsesMixedPrecisionDefaults(t *testing.T) {
	r, err := recipe.ByName("inkling")
	if err != nil {
		t.Fatal(err)
	}
	paths, _ := r.Resolve("/tmp/Models", "")
	command, err := commandFor(r, paths, Options{Preset: "balanced", Mode: "serve"}, "inferrax")
	if err != nil {
		t.Fatal(err)
	}
	joined := Quote(command)
	for _, expected := range []string{
		"--kv-cache fp16",
		"--max-model-len 65536",
		"--expert-cache-mib 16384",
		"--thinking medium",
		"--draft /tmp/Models/MLX/Inkling-2-Mini-DFlash2",
		"--draft-format mxfp8",
		"--prefix-cache-entries 1",
		"--port 18082",
	} {
		if !containsText(joined, expected) {
			t.Errorf("command %q does not contain %q", joined, expected)
		}
	}
}

func TestVersionParserRejectsOldInferrax(t *testing.T) {
	actual, ok := versionNumbers("inferrax 0.1.1 (Apple Silicon Metal)")
	if !ok || actual != [3]int{0, 1, 1} {
		t.Fatalf("unexpected version: %#v, %v", actual, ok)
	}
	old, ok := versionNumbers("inferrax v0.1.0")
	if !ok || old != [3]int{0, 1, 0} {
		t.Fatalf("unexpected old version: %#v, %v", old, ok)
	}
}

func TestInferraxVersionEnforcesMinimum(t *testing.T) {
	writeVersionBinary := func(name, output string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		payload := []byte("#!/bin/sh\necho '" + output + "'\n")
		if err := os.WriteFile(path, payload, 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	current := writeVersionBinary("current", "inferrax 0.1.1 (Apple Silicon Metal)")
	if version, err := InferraxVersion(current); err != nil || version != "0.1.1" {
		t.Fatalf("current runtime: version=%q err=%v", version, err)
	}
	future := writeVersionBinary("future", "inferrax 0.2.0")
	if version, err := InferraxVersion(future); err != nil || version != "0.2.0" {
		t.Fatalf("future runtime: version=%q err=%v", version, err)
	}
	old := writeVersionBinary("old", "inferrax 0.1.0")
	if _, err := InferraxVersion(old); err == nil {
		t.Fatal("old Inferrax unexpectedly passed the minimum version check")
	}
}

func containsText(value, target string) bool {
	for index := 0; index+len(target) <= len(value); index++ {
		if value[index:index+len(target)] == target {
			return true
		}
	}
	return false
}
