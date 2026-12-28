package setup

import (
	"context"
	"errors"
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
			steps = append(steps, fmt.Sprintf("download the model foundation (%.2f GB)", float64(recipe.ManifestBytes(r.BaseManifest))/1e9))
		} else {
			steps = append(steps, "reuse the existing model foundation")
		}
		steps = append(steps, fmt.Sprintf("download the Cyber customization (up to %.2f GB)", float64(r.Selection.EstimatedDeltaBytes)/1e9))
		downloadBytes += r.Selection.EstimatedDeltaBytes
		if r.Conversion.EffectiveStrategy() == "overlay" {
			steps = append(steps, "build the optimized mixed-precision Cyber model")
		} else {
			steps = append(steps, "build the optimized Cyber model")
		}
	} else {
		steps = append(steps, "reuse the existing Cyber model")
	}
	if !download.ModelReady(r.DraftManifest, paths.Draft) {
		downloadBytes += recipe.ManifestBytes(r.DraftManifest)
		steps = append(steps, fmt.Sprintf("download acceleration data (%.2f GB)", float64(recipe.ManifestBytes(r.DraftManifest))/1e9))
	} else {
		steps = append(steps, "reuse existing acceleration data")
	}
	steps = append(steps, "verify model integrity and Cyber tensor hashes")
	var output strings.Builder
	recommendation := ""
	if r.ShortName() == "inkling" {
		recommendation = " (recommended)"
	}
	fmt.Fprintln(&output, "CyberMLX guided setup")
	fmt.Fprintf(&output, "\nModel: %s%s\nModel storage: %s\nReady model: %s\n", r.Runtime.ModelName, recommendation, paths.ModelsRoot, paths.Output)
	if downloadBytes == 0 {
		output.WriteString("Estimated download: none\n\n")
	} else {
		fmt.Fprintf(&output, "Estimated download: %.2f GB\n\n", float64(downloadBytes)/1e9)
	}
	for index, step := range steps {
		fmt.Fprintf(&output, "%d. %s\n", index+1, step)
	}
	output.WriteString("\nNothing has been changed yet.")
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
	if _, err := runtimecmd.InferraxVersion(inferrax); err != nil {
		return errors.New("a required CyberMLX program component is missing or incompatible\nReinstall CyberMLX with Homebrew or rerun its standalone installer; no compiler is required")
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
	fmt.Printf("\nReady: %s\n", r.Runtime.ModelName)
	fmt.Printf("  Terminal chat: cybermlx chat %s\n", r.ShortName())
	fmt.Printf("  Local API:     cybermlx serve %s\n", r.ShortName())
	fmt.Printf("  API endpoint:  http://127.0.0.1:%d/v1\n", r.Runtime.DefaultPort)
	fmt.Printf("  Model ID:      %s\n", r.Runtime.ModelName)
	return nil
}
