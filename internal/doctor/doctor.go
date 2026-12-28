package doctor

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/ruimya/cybermlx/internal/download"
	"github.com/ruimya/cybermlx/internal/recipe"
	runtimecmd "github.com/ruimya/cybermlx/internal/runtime"
)

type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
	Fix    string `json:"fix,omitempty"`
}

type Report struct {
	OS           string  `json:"os"`
	Architecture string  `json:"architecture"`
	MemoryGiB    float64 `json:"memory_gib,omitempty"`
	Model        string  `json:"model"`
	ModelsRoot   string  `json:"models_root"`
	FreeDiskGB   float64 `json:"free_disk_gb"`
	Checks       []Check `json:"checks"`
}

func directory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func memoryGiB() float64 {
	output, err := exec.Command("/usr/sbin/sysctl", "-n", "hw.memsize").Output()
	if err != nil {
		return 0
	}
	value, err := strconv.ParseUint(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		return 0
	}
	return float64(value) / (1024 * 1024 * 1024)
}

func freeDiskGB(path string) float64 {
	if !directory(path) {
		path = "/"
	}
	var stats syscall.Statfs_t
	if err := syscall.Statfs(path, &stats); err != nil {
		return 0
	}
	return float64(stats.Bavail) * float64(stats.Bsize) / 1e9
}

func Inspect(r *recipe.Recipe, paths recipe.Paths) Report {
	inferrax := runtimecmd.ResolveInferrax(paths)
	_, inferraxErr := runtimecmd.InferraxVersion(inferrax)
	engineDetail := "ready"
	if inferraxErr != nil {
		engineDetail = "unavailable or incompatible"
	}
	setupCommand := fmt.Sprintf("cybermlx setup %s", r.ShortName())
	checks := []Check{
		{Name: "macOS", OK: runtime.GOOS == "darwin", Detail: runtime.GOOS, Fix: "CyberMLX currently supports macOS only."},
		{Name: "Apple Silicon", OK: runtime.GOARCH == "arm64", Detail: runtime.GOARCH, Fix: "MLX requires an Apple Silicon Mac (M1 or newer)."},
		{Name: "inference support", OK: inferraxErr == nil, Detail: engineDetail, Fix: fmt.Sprintf(
			"Reinstall CyberMLX to restore its managed components; no compiler is required:\n  Homebrew: brew reinstall ruimya/tap/cybermlx\n  Standalone: rerun install.sh\nThen run: cybermlx doctor %s",
			r.ShortName())},
		{Name: "compatible base model", OK: download.ModelReady(r.BaseManifest, paths.Base), Detail: paths.Base, Fix: "CyberMLX installs and verifies this automatically. Run: " + setupCommand},
		{Name: "Cyber model", OK: directory(paths.Output), Detail: paths.Output, Fix: "CyberMLX builds this automatically. Run: " + setupCommand},
		{Name: "DFlash2 draft", OK: download.ModelReady(r.DraftManifest, paths.Draft), Detail: paths.Draft, Fix: "CyberMLX installs and verifies this automatically. Run: " + setupCommand},
	}
	return Report{
		OS: runtime.GOOS, Architecture: runtime.GOARCH, MemoryGiB: memoryGiB(), Model: r.Runtime.ModelName,
		ModelsRoot: paths.ModelsRoot, FreeDiskGB: freeDiskGB(paths.ModelsRoot), Checks: checks,
	}
}

func (r Report) OK() bool {
	for _, check := range r.Checks {
		if !check.OK {
			return false
		}
	}
	return true
}

func (r Report) JSON() ([]byte, error) { return json.MarshalIndent(r, "", "  ") }

func (r Report) String() string {
	var output strings.Builder
	fmt.Fprintf(&output, "system: macOS/%s", r.Architecture)
	if r.MemoryGiB > 0 {
		fmt.Fprintf(&output, ", %.0f GiB unified memory", r.MemoryGiB)
	}
	fmt.Fprintf(&output, "\nmodel: %s\nmodels: %s\nfree disk: %.2f GB\n\n", r.Model, r.ModelsRoot, r.FreeDiskGB)
	for _, check := range r.Checks {
		state := "OK"
		if !check.OK {
			state = "MISSING"
		}
		fmt.Fprintf(&output, "%-7s %-24s %s\n", state, check.Name, check.Detail)
		if !check.OK && check.Fix != "" {
			for index, line := range strings.Split(check.Fix, "\n") {
				marker := "  "
				if index == 0 {
					marker = "->"
				}
				fmt.Fprintf(&output, "        %s %s\n", marker, line)
			}
		}
	}
	return strings.TrimRight(output.String(), "\n")
}
