package setup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ruimya/cybermlx/internal/buildmodel"
	"github.com/ruimya/cybermlx/internal/download"
	"github.com/ruimya/cybermlx/internal/recipe"
	runtimecmd "github.com/ruimya/cybermlx/internal/runtime"
	"github.com/ruimya/cybermlx/internal/verify"
)

type Options struct {
	Yes       bool
	Workers   int
	Proxy     string
	KeepCache bool
}

func directory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func Plan(r *recipe.Recipe, paths recipe.Paths) string {
	var downloadBytes int64
	var steps []string
	if !directory(paths.Output) {
		if !download.ModelReady(r.BaseManifest, paths.Base) {
			downloadBytes += recipe.ManifestBytes(r.BaseManifest)
			steps = append(steps, fmt.Sprintf("download compatible base (%.2f GB)", float64(recipe.ManifestBytes(r.BaseManifest))/1e9))
		} else {
			steps = append(steps, "reuse compatible base")
		}
		steps = append(steps, fmt.Sprintf("download Cyber tensor delta (up to %.2f GB)", float64(r.Selection.EstimatedDeltaBytes)/1e9))
		downloadBytes += r.Selection.EstimatedDeltaBytes
		steps = append(steps, "APFS-clone the base and patch 252 pinned entries")
	} else {
		steps = append(steps, "reuse existing converted Cyber model")
	}
	if !download.ModelReady(r.DraftManifest, paths.Draft) {
		downloadBytes += recipe.ManifestBytes(r.DraftManifest)
		steps = append(steps, fmt.Sprintf("download DFlash2 draft (%.2f GB)", float64(recipe.ManifestBytes(r.DraftManifest))/1e9))
	} else {
		steps = append(steps, "reuse DFlash2 draft")
	}
	steps = append(steps, "verify all 252 patched tensor hashes")
	var output strings.Builder
	output.WriteString("CyberMLX setup plan\n\n")
	fmt.Fprintf(&output, "Models: %s\nInferrax: %s\nEstimated network download: %.2f GB\n\n", paths.ModelsRoot, runtimecmd.ResolveInferrax(paths), float64(downloadBytes)/1e9)
	for index, step := range steps {
		fmt.Fprintf(&output, "%d. %s\n", index+1, step)
	}
	output.WriteString("\nNothing has been changed. Run `cybermlx setup --yes` to continue.")
	return output.String()
}

func Run(ctx context.Context, r *recipe.Recipe, paths recipe.Paths, options Options) error {
	if !options.Yes {
		fmt.Println(Plan(r, paths))
		return nil
	}
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		return fmt.Errorf("CyberMLX requires macOS on Apple Silicon; detected %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	inferrax := runtimecmd.ResolveInferrax(paths)
	if info, err := os.Stat(inferrax); err != nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
		return fmt.Errorf("Inferrax is required before model setup\nNo-compiler installation:\n1. Download https://github.com/fellowgeek/inferrax-ui/releases/latest\n2. Move Inferrax UI.app to /Applications\n3. Run cybermlx doctor, then retry setup\nAdvanced: install Inferrax 0.1.1+ at %s", paths.Inferrax)
	}
	if options.Workers <= 0 {
		options.Workers = 4
	}
	if err := os.MkdirAll(paths.ModelsRoot, 0o755); err != nil {
		return err
	}
	client, err := download.New(options.Proxy)
	if err != nil {
		return err
	}
	if !directory(paths.Output) {
		if !download.ModelReady(r.BaseManifest, paths.Base) {
			fmt.Printf("Downloading compatible base to %s\n", paths.Base)
			if err := client.EnsureModel(ctx, r.BaseManifest, paths.Base, options.Workers, os.Stdout); err != nil {
				return err
			}
		} else {
			fmt.Printf("Reusing compatible base at %s\n", paths.Base)
		}
		if err := buildmodel.Build(ctx, r, paths, buildmodel.Options{Workers: options.Workers * 4, Proxy: options.Proxy}); err != nil {
			return err
		}
	} else {
		fmt.Printf("Reusing converted Cyber model at %s\n", paths.Output)
	}
	if !download.ModelReady(r.DraftManifest, paths.Draft) {
		fmt.Printf("Downloading DFlash2 draft to %s\n", paths.Draft)
		if err := client.EnsureModel(ctx, r.DraftManifest, paths.Draft, options.Workers, os.Stdout); err != nil {
			return err
		}
	} else {
		fmt.Printf("Reusing DFlash2 draft at %s\n", paths.Draft)
	}
	report, err := verify.Model(r, paths.Output, true)
	if err != nil {
		return err
	}
	fmt.Printf("\nSetup complete: %d entries, %.2f GB verified\n", report.Entries, float64(report.VerifiedBytes)/1e9)
	if !options.KeepCache {
		relative, err := filepath.Rel(paths.ModelsRoot, paths.Cache)
		if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("refusing to clean unsafe cache path %s", paths.Cache)
		}
		if err := os.RemoveAll(paths.Cache); err != nil {
			return err
		}
		fmt.Printf("Cleaned verified delta cache: %s\n", paths.Cache)
	}
	fmt.Println("Start the local API with: cybermlx serve --preset balanced")
	return nil
}
