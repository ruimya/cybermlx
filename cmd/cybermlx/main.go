package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/ruimya/cybermlx/internal/bench"
	"github.com/ruimya/cybermlx/internal/buildmodel"
	"github.com/ruimya/cybermlx/internal/doctor"
	"github.com/ruimya/cybermlx/internal/lifecycle"
	"github.com/ruimya/cybermlx/internal/recipe"
	runtimecmd "github.com/ruimya/cybermlx/internal/runtime"
	setupcmd "github.com/ruimya/cybermlx/internal/setup"
	"github.com/ruimya/cybermlx/internal/verify"
	"github.com/ruimya/cybermlx/internal/version"
)

const usage = `CyberMLX — reproducible cybersecurity MLX models for Apple Silicon

Usage:
  cybermlx <command> [options]

Getting started:
  cybermlx doctor                 Check the Mac, Inferrax, and model paths
  cybermlx setup                  Preview downloads and disk usage
  cybermlx setup --yes            Download, convert, and verify everything
  cybermlx serve                  Start the optimized local API

Commands:
  doctor     Diagnose prerequisites with actionable fixes
  setup      Prepare the base, DFlash2 draft, and Cyber model
  build      Build only the Cyber delta conversion
  verify     Verify conversion structure and all pinned hashes
  serve      Start an OpenAI-compatible Inferrax endpoint
  chat       Start an interactive Inferrax chat
  bench      Benchmark a running CyberMLX endpoint
  clean      Preview or remove temporary downloads and build data
  uninstall  Remove CyberMLX safely while preserving shared models by default
  version    Print build version information
  help       Show this help

Models default to ~/Models. Run "cybermlx <command> --help" for options.
`

type commonFlags struct {
	modelsRoot *string
	inferrax   *string
}

func addCommon(flags *flag.FlagSet) commonFlags {
	defaultRoot, _ := recipe.DefaultModelsRoot()
	return commonFlags{
		modelsRoot: flags.String("models-root", defaultRoot, "model root directory"),
		inferrax:   flags.String("inferrax", "", "path to the Inferrax executable"),
	}
}

func resolve(r *recipe.Recipe, common commonFlags) (recipe.Paths, error) {
	return r.Resolve(*common.modelsRoot, *common.inferrax)
}

func newFlags(name, description string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: cybermlx %s [options]\n\n%s\n\nOptions:\n", name, description)
		flags.PrintDefaults()
	}
	return flags
}

func doctorCommand(r *recipe.Recipe, args []string) int {
	flags := newFlags("doctor", "Check prerequisites and show exact fixes for anything missing.")
	common := addCommon(flags)
	asJSON := flags.Bool("json", false, "print machine-readable JSON")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	report := doctor.Inspect(r, paths)
	if *asJSON {
		payload, err := report.JSON()
		if err != nil {
			return fail(err)
		}
		fmt.Println(string(payload))
	} else {
		fmt.Println(report.String())
	}
	if !report.OK() {
		return 1
	}
	return 0
}

func setupCommand(ctx context.Context, r *recipe.Recipe, args []string) int {
	flags := newFlags("setup", "Preview or perform the complete model setup. Without --yes, this command changes nothing.")
	common := addCommon(flags)
	yes := flags.Bool("yes", false, "download, convert, and verify after prerequisite checks")
	workers := flags.Int("workers", 4, "parallel model downloads (1-16)")
	proxy := flags.String("proxy", "", "optional HTTP/HTTPS/SOCKS5 proxy URL")
	keepCache := flags.Bool("keep-cache", false, "keep verified Cyber delta ranges after setup")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	if err := setupcmd.Run(ctx, r, paths, setupcmd.Options{Yes: *yes, Workers: *workers, Proxy: *proxy, KeepCache: *keepCache}); err != nil {
		return fail(err)
	}
	return 0
}

func buildCommand(ctx context.Context, r *recipe.Recipe, args []string) int {
	flags := newFlags("build", "Build the pinned Cyber delta on top of an existing compatible base model.")
	common := addCommon(flags)
	dryRun := flags.Bool("dry-run", false, "show the pinned inputs and paths without network or file changes")
	workers := flags.Int("workers", 16, "parallel range downloads (1-64)")
	proxy := flags.String("proxy", "", "optional HTTP/HTTPS/SOCKS5 proxy URL")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	if *dryRun {
		fmt.Println(buildmodel.Describe(r, paths))
		return 0
	}
	if err := buildmodel.Build(ctx, r, paths, buildmodel.Options{Workers: *workers, Proxy: *proxy}); err != nil {
		return fail(err)
	}
	return 0
}

func verifyCommand(r *recipe.Recipe, args []string) int {
	flags := newFlags("verify", "Validate the conversion manifest, tensor layout, and pinned SHA-256 values.")
	common := addCommon(flags)
	model := flags.String("model", "", "converted model directory (defaults to the recipe output)")
	quick := flags.Bool("quick", false, "check structure without hashing 4.38 GB of tensor data")
	asJSON := flags.Bool("json", false, "print machine-readable JSON")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	if *model == "" {
		*model = paths.Output
	}
	report, err := verify.Model(r, *model, !*quick)
	if err != nil {
		return fail(err)
	}
	if *asJSON {
		payload, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(payload))
	} else {
		mode := "structure only"
		if report.Full {
			mode = "full SHA-256"
		}
		fmt.Printf("OK: %d entries / %d roots (%s), %.2f GB verified\n", report.Entries, report.Roots, mode, float64(report.VerifiedBytes)/1e9)
	}
	return 0
}

func runtimeCommand(r *recipe.Recipe, mode string, args []string) int {
	flags := newFlags(mode, "Run the converted model with an optimized Inferrax preset.")
	common := addCommon(flags)
	preset := flags.String("preset", "balanced", "runtime preset: balanced, fast, or quality")
	dryRun := flags.Bool("dry-run", false, "print the exact Inferrax command without executing it")
	host := flags.String("host", "127.0.0.1", "API bind address (serve only)")
	port := flags.Int("port", 18080, "API port (serve only)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	command, err := runtimecmd.Command(r, paths, runtimecmd.Options{Preset: *preset, Mode: mode, Host: *host, Port: *port})
	if err != nil {
		return fail(err)
	}
	if *dryRun {
		fmt.Println(runtimecmd.Quote(command))
		return 0
	}
	if err := runtimecmd.Validate(paths, command); err != nil {
		return fail(err)
	}
	if err := runtimecmd.Run(command); err != nil {
		return fail(err)
	}
	return 0
}

func benchCommand(ctx context.Context, r *recipe.Recipe, args []string) int {
	flags := newFlags("bench", "Benchmark a running OpenAI-compatible endpoint with defensive security tasks.")
	endpoint := flags.String("url", "http://127.0.0.1:18080", "endpoint base URL")
	profile := flags.String("profile", "quick", "benchmark profile: quick or standard")
	output := flags.String("output", "benchmark-cybermlx.json", "JSON report path")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	report, err := bench.RunProfile(ctx, *endpoint, r.Runtime.ModelName, *profile, *output)
	if err != nil {
		return fail(err)
	}
	fmt.Printf("\nmedian TTFT: %.1f ms\nmedian E2E: %.2f tok/s\nmedian decode: %.2f tok/s\nreport: %s\n",
		report.Summary.MedianTTFTMillis, report.Summary.MedianEndToEndTokS, report.Summary.MedianDecodeTokS, filepath.Clean(*output))
	return 0
}

func cleanCommand(r *recipe.Recipe, args []string) int {
	flags := newFlags("clean", "Preview or remove CyberMLX caches, interrupted builds, and partial downloads. Models are always preserved.")
	common := addCommon(flags)
	yes := flags.Bool("yes", false, "remove the listed temporary data")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	plan, err := lifecycle.CleanPlan(paths)
	if err != nil {
		return fail(err)
	}
	if err := lifecycle.Apply(plan, *yes, os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func uninstallCommand(r *recipe.Recipe, args []string) int {
	flags := newFlags("uninstall", "Preview or remove CyberMLX. Models are preserved unless an explicit model-removal flag is provided.")
	common := addCommon(flags)
	yes := flags.Bool("yes", false, "perform the displayed removals")
	removeModel := flags.Bool("remove-model", false, "also remove the converted Cyber model")
	removeShared := flags.Bool("remove-shared-models", false, "also remove the compatible base and DFlash2 draft; implies --remove-model")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	plan, err := lifecycle.UninstallPlan(paths, lifecycle.UninstallOptions{
		RemoveModel: *removeModel, RemoveShared: *removeShared,
	})
	if err != nil {
		return fail(err)
	}
	if err := lifecycle.Apply(plan, *yes, os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func fail(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "cybermlx: interrupted")
		return 130
	}
	message := strings.TrimSpace(err.Error())
	fmt.Fprintln(os.Stderr, "cybermlx:", message)
	return 1
}

func run(ctx context.Context, args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Print(usage)
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Printf("cybermlx %s (commit %s, built %s)\n", version.Version, version.Commit, version.Date)
		return 0
	}
	r, err := recipe.Builtin()
	if err != nil {
		return fail(err)
	}
	switch args[0] {
	case "doctor":
		return doctorCommand(r, args[1:])
	case "setup":
		return setupCommand(ctx, r, args[1:])
	case "build":
		return buildCommand(ctx, r, args[1:])
	case "verify":
		return verifyCommand(r, args[1:])
	case "serve", "chat":
		return runtimeCommand(r, args[0], args[1:])
	case "bench":
		return benchCommand(ctx, r, args[1:])
	case "clean":
		return cleanCommand(r, args[1:])
	case "uninstall":
		return uninstallCommand(r, args[1:])
	default:
		fmt.Fprintf(os.Stderr, "cybermlx: unknown command %q\n\n", args[0])
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:]))
}
