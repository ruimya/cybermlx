//go:build darwin

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/ruimya/cybermlx/internal/download"
	"github.com/ruimya/cybermlx/internal/lifecycle"
	"github.com/ruimya/cybermlx/internal/recipe"
	"github.com/ruimya/cybermlx/internal/setup"
)

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func catalog(r *recipe.Recipe, p recipe.Paths) item {
	output := exists(p.Output)
	manifest := exists(filepath.Join(p.Output, r.Output.Manifest))
	draft := download.ModelReady(r.DraftManifest, p.Draft)
	i := item{ID: r.ShortName(), Name: r.Runtime.ModelName, Port: r.Runtime.DefaultPort, Installed: manifest && draft,
		Partial:   exists(p.Building) || exists(p.Cache) || output || exists(p.Base) || exists(p.Draft),
		Converted: manifest, Interrupted: exists(p.Building), Foreign: output && !manifest}
	i.Precision = fmt.Sprintf("%d-bit", r.PrecisionBits)
	if r.Conversion.TargetBits > 0 {
		i.Precision = fmt.Sprintf("%d/%d-bit", r.PrecisionBits, r.Conversion.TargetBits)
	}
	i.Limits = make(map[string]int)
	for name, preset := range r.Runtime.Presets {
		i.Limits[name] = preset.MaxModelLen
	}
	if !output {
		if !download.ModelReady(r.BaseManifest, p.Base) {
			i.Bytes += recipe.ManifestBytes(r.BaseManifest)
		}
		i.Bytes += r.Selection.EstimatedDeltaBytes
	}
	if !draft {
		i.Bytes += recipe.ManifestBytes(r.DraftManifest)
	}
	return i
}

// Refuse to follow symlinks inside any managed model directory.
func checkPaths(p recipe.Paths) error {
	for _, dir := range []string{p.Base, p.Draft, p.Output, p.Building, p.Cache} {
		rel, err := filepath.Rel(p.ModelsRoot, dir)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			return errors.New("invalid model path")
		}
		for here := dir; here != p.ModelsRoot; here = filepath.Dir(here) {
			if info, err := os.Lstat(here); err == nil && !info.IsDir() {
				return errors.New("unsafe model path")
			} else if err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		if !exists(dir) {
			continue
		}
		err = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				return errors.New("unsafe model path")
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Only the downloader's two temporary filename forms belong to the app.
var partialSuffix = regexp.MustCompile("\\.partial(?:\\.[0-9]+-[0-9]+\\.range)?$")

func uninstall(r *recipe.Recipe, p recipe.Paths, shared bool) error {
	if err := checkPaths(p); err != nil {
		return err
	}
	info := catalog(r, p)
	if info.Foreign {
		return errors.New("unrecognized model directory")
	}
	if info.Converted {
		b, err := os.ReadFile(filepath.Join(p.Output, r.Output.Manifest))
		if err != nil {
			return err
		}
		var m recipe.PatchManifest
		if json.Unmarshal(b, &m) != nil || m.EffectiveSourceRepo() != r.Source.Repo || m.BaseRevision != r.Base.Revision {
			return errors.New("unrecognized model manifest")
		}
	}
	plan, err := lifecycle.RemoveModelPlan(p, shared)
	if err != nil {
		return err
	}
	if shared {
		all, err := recipe.All()
		if err != nil {
			return err
		}
		for _, other := range all {
			if other.Name == r.Name {
				continue
			}
			op, err := other.Resolve(p.ModelsRoot, "")
			if err != nil {
				return err
			}
			if op.Base == p.Base || op.Draft == p.Draft {
				return errors.New("shared by another recipe")
			}
		}
		// Refuse to delete arbitrary user content in a shared model folder.
		for dir, manifest := range map[string]recipe.Manifest{p.Base: r.BaseManifest, p.Draft: r.DraftManifest} {
			if !exists(dir) {
				continue
			}
			allowed := map[string]bool{}
			for _, f := range manifest.Files {
				allowed[f.Name] = true
			}
			err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() || d.Name() == ".DS_Store" {
					return nil
				}
				name, err := filepath.Rel(dir, path)
				if err != nil {
					return err
				}
				name = partialSuffix.ReplaceAllString(name, "")
				if !allowed[name] {
					return errors.New("unrecognized shared files")
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
	}
	return lifecycle.Apply(plan, true, io.Discard)
}

func manage(action string, r *recipe.Recipe, paths recipe.Paths) error {
	if err := checkPaths(paths); err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", r.Runtime.DefaultPort))
	if err != nil {
		return errors.New("port in use")
	}
	listener.Close()
	if action == "remove" || action == "purge" {
		return uninstall(r, paths, action == "purge")
	}
	if action != "install" {
		return errors.New("unknown action")
	}
	i := catalog(r, paths)
	if i.Foreign || i.Interrupted {
		return errors.New("unrecognized or interrupted model directory")
	}
	if err := os.MkdirAll(paths.ModelsRoot, 0755); err != nil {
		return err
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(paths.ModelsRoot, &stat); err != nil {
		return err
	}
	if int64(stat.Bavail)*int64(stat.Bsize) < i.Bytes+1<<30 {
		return errors.New("insufficient disk space")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	go func() {
		ticker := time.NewTicker(1500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				var n int64
				for _, folder := range []string{paths.Base, paths.Draft, paths.Cache} {
					filepath.WalkDir(folder, func(_ string, d fs.DirEntry, e error) error {
						if e == nil && d.Type().IsRegular() {
							if f, err := d.Info(); err == nil {
								n += f.Size()
							}
						}
						return nil
					})
				}
				fmt.Printf("stored %.2f GB\n", float64(n)/1e9)
			}
		}
	}()
	return setup.Run(ctx, r, paths, setup.Options{Yes: true, Workers: 4})
}
