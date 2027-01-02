//go:build darwin

package main

import (
	"slices"
	"strconv"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func TestLocalOnly(t *testing.T) {
	all, err := recipe.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range all {
		for _, preset := range []string{"balanced", "fast", "quality"} {
			p, args, err := plan(r, t.TempDir(), "/usr/bin/true", preset)
			if err != nil {
				t.Fatal(err)
			}
			for flag, value := range map[string]string{"--host": "127.0.0.1", "--port": strconv.Itoa(r.Runtime.DefaultPort), "--model-name": r.Runtime.ModelName, "--model": p.Output} {
				i := slices.Index(args, flag)
				if i < 0 || i+1 >= len(args) || args[i+1] != value {
					t.Fatalf("%s %v", flag, args)
				}
			}
			if !slices.Contains(args, "--offline") {
				t.Fatal(args)
			}
		}
		if _, _, err := plan(r, t.TempDir(), "/usr/bin/true", "bad"); err == nil {
			t.Fatal("accepted bad preset")
		}
	}
}
