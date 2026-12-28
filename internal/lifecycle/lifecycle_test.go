package lifecycle

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func testPaths(t *testing.T) recipe.Paths {
	t.Helper()
	r, err := recipe.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	paths, err := r.Resolve(filepath.Join(t.TempDir(), "Models"), "")
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCleanPreviewsThenRemovesOnlyTemporaryData(t *testing.T) {
	paths := testPaths(t)
	cacheFile := filepath.Join(paths.Cache, "ranges", "one.bin")
	buildingFile := filepath.Join(paths.Building, "model.safetensors")
	partialFile := filepath.Join(paths.Base, "model.safetensors.partial")
	modelFile := filepath.Join(paths.Output, "model.safetensors")
	baseFile := filepath.Join(paths.Base, "model.safetensors")
	for _, path := range []string{cacheFile, buildingFile, partialFile, modelFile, baseFile} {
		writeFile(t, path, 32)
	}
	plan, err := CleanPlan(paths)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := Apply(plan, false, &output); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cacheFile); err != nil {
		t.Fatalf("preview changed files: %v", err)
	}
	if !strings.Contains(output.String(), "Nothing has been changed") {
		t.Fatalf("missing preview warning: %s", output.String())
	}
	output.Reset()
	if err := Apply(plan, true, &output); err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{cacheFile, buildingFile, partialFile} {
		if _, err := os.Stat(removed); !os.IsNotExist(err) {
			t.Errorf("temporary path was not removed: %s", removed)
		}
	}
	for _, kept := range []string{modelFile, baseFile} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("model path was unexpectedly removed: %s: %v", kept, err)
		}
	}
}

func TestUninstallDefaultsToPreservingModels(t *testing.T) {
	paths := testPaths(t)
	home := t.TempDir()
	binary := filepath.Join(home, ".local", "bin", "cybermlx")
	for _, path := range []string{
		binary,
		filepath.Join(paths.Cache, "range.bin"),
		filepath.Join(paths.Output, "model.safetensors"),
		filepath.Join(paths.Base, "model.safetensors"),
		filepath.Join(paths.Draft, "model.safetensors"),
	} {
		writeFile(t, path, 16)
	}
	plan, err := UninstallPlan(paths, UninstallOptions{Executable: binary, HomeDir: home})
	if err != nil {
		t.Fatal(err)
	}
	if err := Apply(plan, true, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(binary); !os.IsNotExist(err) {
		t.Fatal("standalone binary was not removed")
	}
	if _, err := os.Stat(paths.Cache); !os.IsNotExist(err) {
		t.Fatal("cache was not removed")
	}
	for _, kept := range []string{paths.Output, paths.Base, paths.Draft} {
		if _, err := os.Stat(kept); err != nil {
			t.Fatalf("default uninstall removed model %s: %v", kept, err)
		}
	}
}

func TestUninstallCanExplicitlyRemoveAllModels(t *testing.T) {
	paths := testPaths(t)
	for _, path := range []string{
		filepath.Join(paths.Output, "model.safetensors"),
		filepath.Join(paths.Base, "model.safetensors"),
		filepath.Join(paths.Draft, "model.safetensors"),
	} {
		writeFile(t, path, 8)
	}
	plan, err := UninstallPlan(paths, UninstallOptions{
		RemoveModel: true, RemoveShared: true,
		Executable: filepath.Join(t.TempDir(), "custom", "cybermlx"), HomeDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Apply(plan, true, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{paths.Output, paths.Base, paths.Draft} {
		if _, err := os.Stat(removed); !os.IsNotExist(err) {
			t.Errorf("explicit removal left %s", removed)
		}
	}
}

func TestHomebrewInstallIsDelegatedToBrew(t *testing.T) {
	paths := testPaths(t)
	plan, err := UninstallPlan(paths, UninstallOptions{
		Executable: "/opt/homebrew/Cellar/cybermlx/0.2.0/bin/cybermlx",
		HomeDir:    t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if plan.InstallMethod != "Homebrew" || plan.PackageCommand != "brew uninstall cybermlx" {
		t.Fatalf("unexpected Homebrew plan: %#v", plan)
	}
}

func TestCleanupRefusesAnActiveBuildLock(t *testing.T) {
	paths := testPaths(t)
	lockPath := filepath.Join(paths.Cache, "build.lock")
	writeFile(t, lockPath, 0)
	lockFile, err := os.OpenFile(lockPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer lockFile.Close()
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	defer syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN) //nolint:errcheck
	plan, err := CleanPlan(paths)
	if err != nil {
		t.Fatal(err)
	}
	err = Apply(plan, true, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "build is using") {
		t.Fatalf("expected active-build error, got %v", err)
	}
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("cleanup changed an active cache: %v", err)
	}
}

func TestApplyValidatesEveryPathBeforeRemovingAnything(t *testing.T) {
	paths := testPaths(t)
	safe := filepath.Join(paths.Cache, "safe.bin")
	unsafe := filepath.Join(t.TempDir(), "outside.bin")
	writeFile(t, safe, 4)
	writeFile(t, unsafe, 4)
	plan := Plan{
		Action: "cleanup", ModelsRoot: paths.ModelsRoot, CachePath: paths.Cache,
		Items: []Item{
			{Label: "safe", Path: safe},
			{Label: "unsafe", Path: unsafe},
		},
	}
	if err := Apply(plan, true, &bytes.Buffer{}); err == nil {
		t.Fatal("unsafe plan unexpectedly succeeded")
	}
	if _, err := os.Stat(safe); err != nil {
		t.Fatalf("safe item was removed before validation completed: %v", err)
	}
}
