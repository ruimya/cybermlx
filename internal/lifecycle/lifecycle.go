package lifecycle

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/ruimya/cybermlx/internal/recipe"
	runtimecmd "github.com/ruimya/cybermlx/internal/runtime"
)

type Item struct {
	Label        string
	Path         string
	LogicalBytes int64
	Binary       bool
}

type Plan struct {
	Action         string
	ModelsRoot     string
	CachePath      string
	Items          []Item
	Preserved      []Item
	InstallMethod  string
	Executable     string
	PackageCommand string
	ManualNote     string
}

type UninstallOptions struct {
	RemoveModel  bool
	RemoveShared bool
	Executable   string
	HomeDir      string
}

func measure(path string) (int64, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if !info.IsDir() {
		if info.Mode().IsRegular() {
			return info.Size(), true, nil
		}
		return 0, true, nil
	}
	var total int64
	err = filepath.WalkDir(path, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type().IsRegular() {
			entryInfo, infoErr := entry.Info()
			if infoErr != nil {
				return infoErr
			}
			total += entryInfo.Size()
		}
		return nil
	})
	return total, true, err
}

func item(label, path string, binary bool) (Item, bool, error) {
	size, exists, err := measure(path)
	return Item{Label: label, Path: filepath.Clean(path), LogicalBytes: size, Binary: binary}, exists, err
}

func appendExisting(items []Item, label, path string, binary bool) ([]Item, error) {
	value, exists, err := item(label, path, binary)
	if err != nil {
		return nil, err
	}
	if exists {
		items = append(items, value)
	}
	return items, nil
}

func partialArtifacts(root string) ([]Item, error) {
	var result []Item
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if errors.Is(walkErr, os.ErrNotExist) {
			return fs.SkipDir
		}
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		name := entry.Name()
		partial := strings.HasSuffix(name, ".partial") ||
			(strings.Contains(name, ".partial.") && strings.HasSuffix(name, ".range"))
		if !partial {
			return nil
		}
		value, exists, err := item("partial download", path, false)
		if err != nil {
			return err
		}
		if exists {
			result = append(result, value)
		}
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return result, err
}

func compact(items []Item) []Item {
	result := make([]Item, 0, len(items))
	for index, candidate := range items {
		covered := false
		if !candidate.Binary {
			for otherIndex, other := range items {
				if index == otherIndex || other.Binary || candidate.Path == other.Path {
					continue
				}
				relative, err := filepath.Rel(other.Path, candidate.Path)
				if err == nil && relative != "." && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
					covered = true
					break
				}
			}
		}
		if !covered {
			result = append(result, candidate)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].Path < result[right].Path })
	return result
}

func preserve(label, path string) Item {
	value, _, _ := item(label, path, false)
	return value
}

func CleanPlan(paths recipe.Paths) (Plan, error) {
	plan := Plan{Action: "cleanup", ModelsRoot: paths.ModelsRoot, CachePath: paths.Cache}
	var err error
	plan.Items, err = appendExisting(plan.Items, "Cyber delta cache", paths.Cache, false)
	if err != nil {
		return Plan{}, err
	}
	plan.Items, err = appendExisting(plan.Items, "interrupted conversion", paths.Building, false)
	if err != nil {
		return Plan{}, err
	}
	for _, root := range []string{paths.Base, paths.Draft} {
		partials, partialErr := partialArtifacts(root)
		if partialErr != nil {
			return Plan{}, partialErr
		}
		plan.Items = append(plan.Items, partials...)
	}
	plan.Items = compact(plan.Items)
	plan.Preserved = []Item{
		preserve("Cyber model", paths.Output),
		preserve("compatible base (shared)", paths.Base),
		preserve("DFlash2 draft (shared)", paths.Draft),
		preserve("Inferrax (separately installed)", runtimecmd.ResolveInferrax(paths)),
	}
	return plan, nil
}

func executablePath(override string) string {
	path := override
	if path == "" {
		path, _ = os.Executable()
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	return filepath.Clean(path)
}

func isHomebrew(path string) bool {
	value := filepath.ToSlash(path)
	return strings.Contains(value, "/Cellar/cybermlx/") || strings.Contains(value, "/Cellar/cybermlx@")
}

func UninstallPlan(paths recipe.Paths, options UninstallOptions) (Plan, error) {
	clean, err := CleanPlan(paths)
	if err != nil {
		return Plan{}, err
	}
	plan := clean
	plan.Action = "uninstall"
	if options.RemoveShared {
		options.RemoveModel = true
	}
	if options.RemoveModel {
		plan.Items, err = appendExisting(plan.Items, "Cyber model", paths.Output, false)
		if err != nil {
			return Plan{}, err
		}
	} else {
		plan.Preserved = append(plan.Preserved, preserve("Cyber model", paths.Output))
	}
	if options.RemoveShared {
		plan.Items, err = appendExisting(plan.Items, "compatible base (shared)", paths.Base, false)
		if err != nil {
			return Plan{}, err
		}
		plan.Items, err = appendExisting(plan.Items, "DFlash2 draft (shared)", paths.Draft, false)
		if err != nil {
			return Plan{}, err
		}
	} else {
		plan.Preserved = append(plan.Preserved,
			preserve("compatible base (shared)", paths.Base),
			preserve("DFlash2 draft (shared)", paths.Draft),
		)
	}

	// Rebuild the preserved list without duplicates introduced by the cleanup plan.
	preserved := make([]Item, 0, 4)
	seen := make(map[string]bool)
	for _, value := range plan.Preserved {
		if options.RemoveModel && value.Path == paths.Output {
			continue
		}
		if options.RemoveShared && (value.Path == paths.Base || value.Path == paths.Draft) {
			continue
		}
		if !seen[value.Path] {
			seen[value.Path] = true
			preserved = append(preserved, value)
		}
	}
	plan.Preserved = preserved
	plan.Items = compact(plan.Items)

	plan.Executable = executablePath(options.Executable)
	if isHomebrew(plan.Executable) {
		plan.InstallMethod = "Homebrew"
		plan.PackageCommand = "brew uninstall cybermlx"
		return plan, nil
	}
	if options.HomeDir == "" {
		options.HomeDir, _ = os.UserHomeDir()
	}
	defaultBinary := executablePath(filepath.Join(options.HomeDir, ".local", "bin", "cybermlx"))
	if plan.Executable == filepath.Clean(defaultBinary) {
		plan.InstallMethod = "standalone installer"
		plan.Items, err = appendExisting(plan.Items, "CyberMLX executable", plan.Executable, true)
		if err != nil {
			return Plan{}, err
		}
		return plan, nil
	}
	plan.InstallMethod = "custom or source build"
	plan.ManualNote = fmt.Sprintf("CyberMLX will not remove an unrecognized executable automatically: %s", plan.Executable)
	return plan, nil
}

func formatBytes(value int64) string {
	const (
		kiB = int64(1024)
		miB = 1024 * kiB
		giB = 1024 * miB
	)
	switch {
	case value >= giB:
		return fmt.Sprintf("%.2f GiB", float64(value)/float64(giB))
	case value >= miB:
		return fmt.Sprintf("%.1f MiB", float64(value)/float64(miB))
	case value >= kiB:
		return fmt.Sprintf("%.1f KiB", float64(value)/float64(kiB))
	default:
		return fmt.Sprintf("%d B", value)
	}
}

func (p Plan) String() string {
	var output strings.Builder
	fmt.Fprintf(&output, "CyberMLX %s plan\n\n", p.Action)
	if p.Action == "uninstall" {
		fmt.Fprintf(&output, "Installation: %s\nExecutable: %s\n\n", p.InstallMethod, p.Executable)
	}
	output.WriteString("Remove:\n")
	var total int64
	if len(p.Items) == 0 {
		output.WriteString("  (nothing found)\n")
	}
	for _, value := range p.Items {
		fmt.Fprintf(&output, "  - %s: %s (%s logical)\n", value.Label, value.Path, formatBytes(value.LogicalBytes))
		total += value.LogicalBytes
	}
	fmt.Fprintf(&output, "Estimated logical data: %s", formatBytes(total))
	if total >= 1<<30 {
		output.WriteString("; APFS clones may release less physical space")
	}
	output.WriteString("\n\nPreserve:\n")
	for _, value := range p.Preserved {
		fmt.Fprintf(&output, "  - %s: %s\n", value.Label, value.Path)
	}
	if p.PackageCommand != "" {
		fmt.Fprintf(&output, "\nPackage-manager step after data cleanup:\n  %s\n", p.PackageCommand)
	}
	if p.ManualNote != "" {
		fmt.Fprintf(&output, "\n%s\n", p.ManualNote)
	}
	return strings.TrimRight(output.String(), "\n")
}

func safeWithin(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	relative, err := filepath.Rel(root, target)
	return err == nil && relative != "." && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func lockCache(cache string) (*os.File, error) {
	lockPath := filepath.Join(cache, "build.lock")
	file, err := os.OpenFile(lockPath, os.O_RDWR, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("a CyberMLX build is using %s; wait for it to finish", cache)
	}
	return file, nil
}

func Apply(plan Plan, yes bool, output io.Writer) error {
	fmt.Fprintln(output, plan.String())
	if !yes {
		fmt.Fprintln(output, "\nNothing has been changed. Re-run with --yes to remove the listed items.")
		return nil
	}
	for _, value := range plan.Items {
		if value.Binary {
			if filepath.Clean(value.Path) != filepath.Clean(plan.Executable) || value.Label != "CyberMLX executable" {
				return fmt.Errorf("refusing unsafe executable path %s", value.Path)
			}
			continue
		}
		if !safeWithin(plan.ModelsRoot, value.Path) {
			return fmt.Errorf("refusing path outside the model root: %s", value.Path)
		}
	}
	lockFile, err := lockCache(plan.CachePath)
	if err != nil {
		return err
	}
	if lockFile != nil {
		defer func() {
			_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
			_ = lockFile.Close()
		}()
	}
	removed := 0
	for _, value := range plan.Items {
		if value.Binary {
			if err := os.Remove(value.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		} else {
			if err := os.RemoveAll(value.Path); err != nil {
				return err
			}
		}
		fmt.Fprintf(output, "Removed: %s\n", value.Path)
		removed++
	}
	if removed == 0 {
		fmt.Fprintln(output, "Nothing needed removal.")
	}
	if plan.PackageCommand != "" {
		fmt.Fprintf(output, "Next, let Homebrew remove the managed executable:\n  %s\n", plan.PackageCommand)
	}
	return nil
}
