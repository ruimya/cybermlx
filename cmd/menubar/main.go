//go:build darwin

// Package main bridges the menu bar app to the same recipes as the CLI.
// It replaces itself with the bundled runtime, keeping one owned process.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/ruimya/cybermlx/internal/recipe"
	"github.com/ruimya/cybermlx/internal/runtime"
	"github.com/ruimya/cybermlx/internal/verify"
)

type item struct {
	Precision   string         `json:"precision"`
	Limits      map[string]int `json:"limits"`
	Bytes       int64          `json:"bytes"`
	Partial     bool           `json:"partial"`
	Converted   bool           `json:"converted"`
	Interrupted bool           `json:"interrupted"`
	Foreign     bool           `json:"foreign"`
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Port        int            `json:"port"`
	Installed   bool           `json:"installed"`
}

func plan(r *recipe.Recipe, root, engine, preset string) (recipe.Paths, []string, error) {
	paths, err := r.Resolve(root, engine)
	if err != nil {
		return paths, nil, err
	}
	if _, err = os.Stat(engine); err != nil {
		return paths, nil, err
	}
	args, err := runtime.Command(r, paths, runtime.Options{Mode: "serve", Host: "127.0.0.1", Port: r.Runtime.DefaultPort, Preset: preset})
	if err == nil && (len(args) == 0 || args[0] != engine) {
		err = errors.New("bundled runtime is not executable")
	}
	return paths, args, err
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "list" {
		recipes, err := recipe.All()
		if err != nil {
			return err
		}
		items := []item{}
		for _, r := range recipes {
			paths, err := r.Resolve("", "")
			if err != nil {
				return err
			}
			items = append(items, catalog(r, paths))
		}
		return json.NewEncoder(os.Stdout).Encode(items)
	}
	if len(args) == 2 && (args[0] == "install" || args[0] == "remove" || args[0] == "purge") {
		r, err := recipe.ByName(args[1])
		if err != nil || args[1] != r.ShortName() {
			return errors.New("unknown model")
		}
		self, err := os.Executable()
		if err != nil {
			return err
		}
		paths, err := r.Resolve("", filepath.Join(filepath.Dir(self), "inferrax"))
		if err != nil {
			return err
		}
		return manage(args[0], r, paths)
	}
	if len(args) != 3 || (args[0] != "serve" && args[0] != "check") {
		return errors.New("expected list, check or serve")
	}
	r, err := recipe.ByName(args[1])
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	engine := filepath.Join(filepath.Dir(self), "inferrax")
	paths, cmd, err := plan(r, "", engine, args[2])
	if err != nil {
		return err
	}
	if err = runtime.Validate(r, paths, cmd); err != nil {
		return err
	}
	if _, err = verify.Model(r, paths.Output, false); err != nil {
		return err
	}
	if args[0] == "check" {
		return json.NewEncoder(os.Stdout).Encode(cmd)
	}
	return syscall.Exec(engine, cmd, os.Environ())
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
