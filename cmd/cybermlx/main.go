package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"text/tabwriter"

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
  cybermlx <command> [model] [options]

Getting started:
  cybermlx setup                      Guided setup for the recommended model
  cybermlx chat                       Start a local terminal chat
  cybermlx serve                      Start the OpenAI-compatible local API

Main commands:
  setup      Guided model download, optimization, and verification
  chat       Start an interactive local chat
  serve      Start an OpenAI-compatible local endpoint
  models     Compare supported models and installation status

Maintenance:
  doctor     Diagnose a setup or startup problem
  verify     Check model structure and integrity
  clean      Preview or remove temporary data
  remove     Preview or remove one installed model

Advanced:
  build      Build only the Cyber model customization
  bench      Benchmark a running local endpoint
  version    Print build version information
  help       Show this help

Use the short model aliases "inkling" or "qwen". Omitting the model selects the
recommended Inkling recipe. Models are stored separately in ~/Models.
Run "cybermlx <command> --help" for options.
`

type commonFlags struct {
	modelsRoot *string
}

func addCommon(flags *flag.FlagSet) commonFlags {
	defaultRoot, _ := recipe.DefaultModelsRoot()
	return commonFlags{
		modelsRoot: flags.String("models-root", defaultRoot, "model root directory"),
	}
}

func resolve(r *recipe.Recipe, common commonFlags) (recipe.Paths, error) {
	return r.Resolve(*common.modelsRoot, "")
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

type modelInfo struct {
	Name        string `json:"name"`
	Alias       string `json:"alias"`
	Description string `json:"description"`
	Precision   string `json:"precision"`
	Context     int    `json:"default_context"`
	Port        int    `json:"default_port"`
	Installed   bool   `json:"installed"`
	Output      string `json:"output"`
}

func precisionLabel(r *recipe.Recipe) string {
	if r.Conversion.EffectiveStrategy() == "overlay" {
		return fmt.Sprintf("%d-bit base + %d-bit Cyber", r.PrecisionBits, r.Conversion.TargetBits)
	}
	return fmt.Sprintf("%d-bit", r.PrecisionBits)
}

func modelsCommand(args []string) int {
	flags := newFlags("models", "List supported models and show which ones are installed.")
	defaultRoot, _ := recipe.DefaultModelsRoot()
	modelsRoot := flags.String("models-root", defaultRoot, "model root directory")
	asJSON := flags.Bool("json", false, "print machine-readable JSON")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		return fail(fmt.Errorf("models does not accept a model selector"))
	}
	recipes, err := recipe.All()
	if err != nil {
		return fail(err)
	}
	items := make([]modelInfo, 0, len(recipes))
	for _, r := range recipes {
		paths, err := r.Resolve(*modelsRoot, "")
		if err != nil {
			return fail(err)
		}
		_, installedErr := os.Stat(paths.Output)
		items = append(items, modelInfo{
			Name: r.Name, Alias: r.ShortName(), Description: r.Description,
			Precision: precisionLabel(r), Context: r.Runtime.Presets["balanced"].MaxModelLen,
			Port: r.Runtime.DefaultPort, Installed: installedErr == nil, Output: paths.Output,
		})
	}
	if *asJSON {
		payload, err := json.MarshalIndent(items, "", "  ")
		if err != nil {
			return fail(err)
		}
		fmt.Println(string(payload))
		return 0
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ALIAS\tMODEL\tPRECISION\tCONTEXT\tPORT\tSTATUS")
	for _, item := range items {
		status := "not installed"
		if item.Installed {
			status = "installed"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%dK\t%d\t%s\n", item.Alias, item.Name, item.Precision, item.Context/1024, item.Port, status)
	}
	_ = w.Flush()
	fmt.Println("\nRecommended on a 64 GiB M5 Pro: inkling (best tested quality/precision balance).")
	fmt.Println("Fastest option: qwen (sparse MoE, higher throughput).")
	fmt.Println("\nNext: cybermlx setup")
	return 0
}

func selectedRecipe(args []string) (*recipe.Recipe, []string, error) {
	name := ""
	remaining := make([]string, 0, len(args))
	for index := 0; index < len(args); index++ {
		value := args[index]
		switch {
		case value == "--recipe":
			if index+1 >= len(args) {
				return nil, nil, errors.New("--recipe requires a model name")
			}
			if name != "" {
				return nil, nil, errors.New("model was selected more than once")
			}
			name = args[index+1]
			index++
		case strings.HasPrefix(value, "--recipe="):
			if name != "" {
				return nil, nil, errors.New("model was selected more than once")
			}
			name = strings.TrimPrefix(value, "--recipe=")
		default:
			remaining = append(remaining, value)
		}
	}
	if len(remaining) > 0 && !strings.HasPrefix(remaining[0], "-") {
		if name != "" {
			return nil, nil, errors.New("use either a positional model or --recipe, not both")
		}
		name = remaining[0]
		remaining = remaining[1:]
	}
	r, err := recipe.ByName(name)
	return r, remaining, err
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

func stdinIsTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func confirmSetup(input io.Reader, output io.Writer) (bool, error) {
	fmt.Fprint(output, "\nContinue with this setup? [y/N] ")
	line, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

func setupCommand(ctx context.Context, r *recipe.Recipe, args []string) int {
	flags := newFlags("setup", "Set up a model with a plan and interactive confirmation. Use --yes for automation.")
	common := addCommon(flags)
	yes := flags.Bool("yes", false, "skip the confirmation prompt and begin setup")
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
	confirmed := *yes
	if !confirmed {
		fmt.Println(setupcmd.Plan(r, paths))
		if !stdinIsTerminal() {
			fmt.Printf("\nTo continue non-interactively, run: cybermlx setup %s --yes\n", r.ShortName())
			return 0
		}
		var err error
		confirmed, err = confirmSetup(os.Stdin, os.Stdout)
		if err != nil {
			return fail(fmt.Errorf("read setup confirmation: %w", err))
		}
		if !confirmed {
			fmt.Println("\nSetup canceled. Nothing was changed.")
			return 0
		}
	}
	if err := setupcmd.Run(ctx, r, paths, setupcmd.Options{Yes: confirmed, Workers: *workers, Proxy: *proxy, KeepCache: *keepCache}); err != nil {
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
	quick := flags.Bool("quick", false, "check structure without hashing Cyber tensor data")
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
	flags := newFlags(mode, "Run the converted model with an optimized preset.")
	common := addCommon(flags)
	preset := flags.String("preset", "balanced", "runtime preset: balanced, fast, or quality")
	dryRun := flags.Bool("dry-run", false, "print the generated launch command without executing it")
	host := flags.String("host", "127.0.0.1", "API bind address (serve only)")
	port := flags.Int("port", r.Runtime.DefaultPort, "API port (serve only)")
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
	if err := runtimecmd.Validate(r, paths, command); err != nil {
		return fail(err)
	}
	if err := runtimecmd.Run(command); err != nil {
		return fail(err)
	}
	return 0
}

func benchCommand(ctx context.Context, r *recipe.Recipe, args []string) int {
	flags := newFlags("bench", "Benchmark a running OpenAI-compatible endpoint with defensive security tasks.")
	endpoint := flags.String("url", fmt.Sprintf("http://127.0.0.1:%d", r.Runtime.DefaultPort), "endpoint base URL")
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

func removeCommand(r *recipe.Recipe, args []string) int {
	flags := newFlags("remove", "Preview or remove the selected Cyber model while keeping CyberMLX installed.")
	common := addCommon(flags)
	yes := flags.Bool("yes", false, "perform the displayed removals")
	removeShared := flags.Bool("remove-shared-models", false, "also remove the compatible base and DFlash2 draft")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths, err := resolve(r, common)
	if err != nil {
		return fail(err)
	}
	plan, err := lifecycle.RemoveModelPlan(paths, *removeShared)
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
	if args[0] == "models" {
		return modelsCommand(args[1:])
	}
	r, commandArgs, err := selectedRecipe(args[1:])
	if err != nil {
		return fail(err)
	}
	switch args[0] {
	case "doctor":
		return doctorCommand(r, commandArgs)
	case "setup":
		return setupCommand(ctx, r, commandArgs)
	case "build":
		return buildCommand(ctx, r, commandArgs)
	case "verify":
		return verifyCommand(r, commandArgs)
	case "serve", "chat":
		return runtimeCommand(r, args[0], commandArgs)
	case "bench":
		return benchCommand(ctx, r, commandArgs)
	case "clean":
		return cleanCommand(r, commandArgs)
	case "remove":
		return removeCommand(r, commandArgs)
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
