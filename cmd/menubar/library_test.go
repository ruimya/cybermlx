//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

func TestManageIsolated(t *testing.T) {
	root := t.TempDir()
	all, err := recipe.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range all {
		p, err := r.Resolve(root, "")
		if err != nil {
			t.Fatal(err)
		}
		if i := catalog(r, p); i.Installed || i.Bytes == 0 {
			t.Fatal(i)
		}
		for _, d := range []string{p.Base, p.Draft, p.Cache, p.Output, p.Building} {
			if err = os.MkdirAll(d, 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := uninstall(r, p, false); err == nil {
			t.Fatal("unmarked output not protected")
		}
		data, err := os.ReadFile(filepath.Join("../../internal/recipe/data", r.Source.ExpectedPatches))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(p.Output, r.Output.Manifest), data, 0600); err != nil {
			t.Fatal(err)
		}
		marker := filepath.Join(root, "keep")
		os.WriteFile(marker, []byte("keep"), 0600)
		link := filepath.Join(p.Cache, "link")
		if err = os.Symlink(marker, link); err != nil {
			t.Fatal(err)
		}
		if err := uninstall(r, p, false); err == nil {
			t.Fatal("link not protected")
		}
		os.Remove(link)
		if err = uninstall(r, p, false); err != nil {
			t.Fatal(err)
		}
		if !exists(p.Base) || !exists(p.Draft) || exists(p.Cache) || exists(p.Output) || exists(p.Building) || !exists(marker) {
			t.Fatal("wrong scope")
		}
		unknown := filepath.Join(p.Base, r.BaseManifest.Files[0].Name+".partial.notes")
		if err = os.MkdirAll(filepath.Dir(unknown), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(unknown, []byte("user file"), 0600); err != nil {
			t.Fatal(err)
		}
		if err = uninstall(r, p, true); err == nil || !exists(unknown) {
			t.Fatal("unrecognized shared file must be preserved")
		}
		if err = os.Rename(unknown, filepath.Join(p.Base, r.BaseManifest.Files[0].Name+".partial.0-100.range")); err != nil {
			t.Fatal(err)
		}
		if err = uninstall(r, p, true); err != nil {
			t.Fatal(err)
		}
		if exists(p.Base) || exists(p.Draft) || !exists(marker) {
			t.Fatal("purge")
		}
	}
}
