package buildmodel

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ruimya/cybermlx/internal/download"
	"github.com/ruimya/cybermlx/internal/recipe"
	"github.com/ruimya/cybermlx/internal/safetensors"
	"github.com/ruimya/cybermlx/internal/version"
)

type Plan struct {
	Source   map[string]safetensors.Location
	Target   map[string]safetensors.Location
	Names    []string
	Roots    map[string]struct{}
	Requests []download.RangeRequest
}

type Options struct {
	Workers int
	Proxy   string
}

func rangePath(cache string, shard int, begin, end int64) string {
	return filepath.Join(cache, "ranges", fmt.Sprintf("shard-%05d-%d-%d.bin", shard, begin, end))
}

func selectedTensor(name string, r *recipe.Recipe) bool {
	const marker = "model.layers."
	index := strings.Index(name, marker)
	if index < 0 || (index > 0 && name[index-1] != '.') {
		return false
	}
	rest := name[index+len(marker):]
	period := strings.IndexByte(rest, '.')
	if period <= 0 {
		return false
	}
	layer, err := strconv.Atoi(rest[:period])
	if err != nil || layer < r.Selection.LayerStart || layer >= r.Selection.LayerEnd {
		return false
	}
	for _, target := range r.Selection.Markers {
		if strings.Contains(name, target) {
			return true
		}
	}
	return false
}

func SelectedTensor(name string, r *recipe.Recipe) bool { return selectedTensor(name, r) }

func ensureHeaders(ctx context.Context, r *recipe.Recipe, paths recipe.Paths, client *download.Client) ([]string, error) {
	directory := filepath.Join(paths.Cache, "headers")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, err
	}
	result := make([]string, 0, r.Source.Shards)
	for shard := 1; shard <= r.Source.Shards; shard++ {
		destination := filepath.Join(directory, fmt.Sprintf("source-%05d.safetensors.header", shard))
		if _, _, err := safetensors.ReadHeader(destination); err != nil {
			if removeErr := os.Remove(destination); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				return nil, removeErr
			}
		}
		if _, err := os.Stat(destination); errors.Is(err, os.ErrNotExist) {
			if _, err := client.FetchRange(ctx, download.RangeRequest{
				Repo: r.Source.Repo, Revision: r.Source.Revision, RemoteName: r.ShardName(shard),
				Begin: 0, End: r.Source.HeaderProbeBytes, Destination: destination,
			}); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}
		file, err := os.Open(destination)
		if err != nil {
			return nil, err
		}
		var raw [8]byte
		_, readErr := io.ReadFull(file, raw[:])
		closeErr := file.Close()
		if readErr != nil || closeErr != nil {
			return nil, errors.Join(readErr, closeErr)
		}
		headerLength := int64(binary.LittleEndian.Uint64(raw[:]))
		if headerLength <= 0 || headerLength > safetensors.MaxHeaderBytes {
			return nil, fmt.Errorf("invalid source header length in shard %d", shard)
		}
		required := headerLength + 8
		info, err := os.Stat(destination)
		if err != nil {
			return nil, err
		}
		if info.Size() < required {
			if _, err := client.FetchRange(ctx, download.RangeRequest{
				Repo: r.Source.Repo, Revision: r.Source.Revision, RemoteName: r.ShardName(shard),
				Begin: 0, End: required, Destination: destination,
			}); err != nil {
				return nil, err
			}
		}
		if _, _, err := safetensors.ReadHeader(destination); err != nil {
			return nil, err
		}
		result = append(result, destination)
	}
	return result, nil
}

func CreatePlan(ctx context.Context, r *recipe.Recipe, paths recipe.Paths, client *download.Client) (*Plan, error) {
	headers, err := ensureHeaders(ctx, r, paths, client)
	if err != nil {
		return nil, err
	}
	source, err := safetensors.Map(headers)
	if err != nil {
		return nil, err
	}
	targetPaths := make([]string, 0, r.Source.Shards)
	for shard := 1; shard <= r.Source.Shards; shard++ {
		path := filepath.Join(paths.Base, r.ShardName(shard))
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			if err == nil {
				err = errors.New("not a regular file")
			}
			return nil, fmt.Errorf("missing base shard %s: %w", path, err)
		}
		targetPaths = append(targetPaths, path)
	}
	target, err := safetensors.Map(targetPaths)
	if err != nil {
		return nil, err
	}
	var names []string
	roots := make(map[string]struct{})
	for name := range source {
		if !selectedTensor(name, r) {
			continue
		}
		names = append(names, name)
		if index := strings.LastIndexByte(name, '.'); index > 0 {
			roots[name[:index]] = struct{}{}
		}
	}
	sort.Strings(names)
	if len(names) != r.Selection.ExpectedEntries || len(roots) != r.Selection.ExpectedRoots {
		return nil, fmt.Errorf("unexpected edit set: %d entries and %d roots", len(names), len(roots))
	}
	for _, name := range names {
		targetName := r.Base.Prefix + name
		targetLocation, ok := target[targetName]
		if !ok {
			return nil, fmt.Errorf("base model has no tensor %q", targetName)
		}
		if !safetensors.SameLayout(source[name], targetLocation) {
			return nil, fmt.Errorf("incompatible tensor layout: %s", name)
		}
	}
	type key struct {
		shard      int
		begin, end int64
	}
	unique := make(map[key]struct{})
	for _, name := range names {
		location := source[name]
		segments, err := safetensors.Segments(location.Begin, location.End, r.Cache.BlockBytes)
		if err != nil {
			return nil, err
		}
		for _, segment := range segments {
			unique[key{location.Shard, segment.Begin, segment.End}] = struct{}{}
		}
	}
	keys := make([]key, 0, len(unique))
	for value := range unique {
		keys = append(keys, value)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].shard != keys[j].shard {
			return keys[i].shard < keys[j].shard
		}
		return keys[i].begin < keys[j].begin
	})
	requests := make([]download.RangeRequest, 0, len(keys))
	for _, value := range keys {
		requests = append(requests, download.RangeRequest{
			Repo: r.Source.Repo, Revision: r.Source.Revision, RemoteName: r.ShardName(value.shard),
			Begin: value.begin, End: value.end,
			Destination: rangePath(paths.Cache, value.shard, value.begin, value.end),
		})
	}
	return &Plan{Source: source, Target: target, Names: names, Roots: roots, Requests: requests}, nil
}

func downloadRanges(ctx context.Context, client *download.Client, requests []download.RangeRequest, workers int) error {
	if workers < 1 {
		workers = 1
	}
	if workers > 64 {
		workers = 64
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan download.RangeRequest)
	errorsChannel := make(chan error, workers)
	var wait sync.WaitGroup
	var progress sync.Mutex
	completed := 0
	for index := 0; index < workers; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for request := range jobs {
				if _, err := client.FetchRange(ctx, request); err != nil {
					select {
					case errorsChannel <- err:
					default:
					}
					cancel()
					return
				}
				progress.Lock()
				completed++
				if completed%20 == 0 || completed == len(requests) {
					fmt.Printf("ranges %d/%d\n", completed, len(requests))
				}
				progress.Unlock()
			}
		}()
	}
loop:
	for _, request := range requests {
		select {
		case jobs <- request:
		case <-ctx.Done():
			break loop
		}
	}
	close(jobs)
	wait.Wait()
	select {
	case err := <-errorsChannel:
		return err
	default:
	}
	return ctx.Err()
}

func cloneBase(base, building string) error {
	command := exec.Command("/bin/cp", "-cR", base, building)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("APFS clone failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func patchModel(r *recipe.Recipe, paths recipe.Paths, plan *Plan) (map[string]recipe.Patch, error) {
	outputs := make(map[int]*os.File)
	defer func() {
		for _, output := range outputs {
			_ = output.Close()
		}
	}()
	for shard := 1; shard <= r.Source.Shards; shard++ {
		file, err := os.OpenFile(filepath.Join(paths.Building, r.ShardName(shard)), os.O_RDWR, 0)
		if err != nil {
			return nil, err
		}
		outputs[shard] = file
	}
	entries := make(map[string]recipe.Patch, len(plan.Names))
	buffer := make([]byte, 8*1024*1024)
	for index, name := range plan.Names {
		source := plan.Source[name]
		targetName := r.Base.Prefix + name
		target := plan.Target[targetName]
		segments, err := safetensors.Segments(source.Begin, source.End, r.Cache.BlockBytes)
		if err != nil {
			return nil, err
		}
		digest := sha256.New()
		var written int64
		for _, segment := range segments {
			path := rangePath(paths.Cache, source.Shard, segment.Begin, segment.End)
			input, err := os.Open(path)
			if err != nil {
				return nil, err
			}
			remaining := segment.End - segment.Begin
			for remaining > 0 {
				amount := int64(len(buffer))
				if amount > remaining {
					amount = remaining
				}
				count, readErr := io.ReadFull(input, buffer[:amount])
				if readErr != nil {
					input.Close()
					return nil, fmt.Errorf("read cached range %s: %w", path, readErr)
				}
				if _, err := outputs[target.Shard].WriteAt(buffer[:count], target.Begin+written); err != nil {
					input.Close()
					return nil, err
				}
				_, _ = digest.Write(buffer[:count])
				written += int64(count)
				remaining -= int64(count)
			}
			if err := input.Close(); err != nil {
				return nil, err
			}
		}
		if written != target.Size() {
			return nil, fmt.Errorf("incorrect patch length for %s", name)
		}
		hash := hex.EncodeToString(digest.Sum(nil))
		expected, ok := r.ExpectedPatches.Entries[name]
		if !ok || expected.Bytes != written || expected.SHA256 != hash {
			for _, segment := range segments {
				_ = os.Remove(rangePath(paths.Cache, source.Shard, segment.Begin, segment.End))
			}
			return nil, fmt.Errorf("pinned patch hash mismatch for %s", name)
		}
		entries[name] = recipe.Patch{TargetName: targetName, Bytes: written, SHA256: hash}
		if (index+1)%30 == 0 || index+1 == len(plan.Names) {
			fmt.Printf("patched %d/%d\n", index+1, len(plan.Names))
		}
	}
	for _, output := range outputs {
		if err := output.Sync(); err != nil {
			return nil, err
		}
	}
	return entries, nil
}

func writeMetadata(r *recipe.Recipe, paths recipe.Paths, plan *Plan, entries map[string]recipe.Patch) error {
	manifest := struct {
		Format         string                  `json:"format"`
		Version        string                  `json:"cybermlx_version"`
		CreatedAt      string                  `json:"created_at"`
		Recipe         string                  `json:"recipe"`
		BaseRepo       string                  `json:"base_repo"`
		BaseRevision   string                  `json:"base_revision"`
		SourceRepo     string                  `json:"source_repo"`
		SourceRevision string                  `json:"source_revision"`
		EditedRoots    int                     `json:"edited_tensor_roots"`
		PatchedEntries int                     `json:"patched_quantized_entries"`
		Entries        map[string]recipe.Patch `json:"entries"`
	}{
		Format: "cybermlx-delta-v1", Version: version.Version, CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Recipe: r.Name, BaseRepo: r.Base.Repo, BaseRevision: r.Base.Revision,
		SourceRepo: r.Source.Repo, SourceRevision: r.Source.Revision,
		EditedRoots: len(plan.Roots), PatchedEntries: len(plan.Names), Entries: entries,
	}
	payload, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	if err := os.WriteFile(filepath.Join(paths.Building, r.Output.Manifest), payload, 0o644); err != nil {
		return err
	}
	readme := "# CyberMLX conversion\n\nBuilt from pinned base and source revisions with recipe `" + r.Name + "`.\n\n" +
		"This checkpoint has reduced refusal behavior. Use it only for authorized work, delimit untrusted input, and verify consequential findings.\n"
	return os.WriteFile(filepath.Join(paths.Building, "README-CYBERMLX.md"), []byte(readme), 0o644)
}

func lock(cache string) (*os.File, error) {
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(cache, "build.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("another build is using %s: %w", cache, err)
	}
	return file, nil
}

func Describe(r *recipe.Recipe, paths recipe.Paths) string {
	return fmt.Sprintf(
		"recipe: %s\nsource: %s@%s\nbase: %s\ndraft: %s\noutput: %s\ncache: %s\nexpected edits: %d roots / %d entries\nestimated delta: %.2f GB",
		r.Name, r.Source.Repo, r.Source.Revision, paths.Base, paths.Draft, paths.Output, paths.Cache,
		r.Selection.ExpectedRoots, r.Selection.ExpectedEntries, float64(r.Selection.EstimatedDeltaBytes)/1e9,
	)
}

func Build(ctx context.Context, r *recipe.Recipe, paths recipe.Paths, options Options) error {
	if options.Workers <= 0 {
		options.Workers = 16
	}
	if info, err := os.Stat(paths.Base); err != nil || !info.IsDir() {
		return fmt.Errorf("base model not found: %s", paths.Base)
	}
	for _, target := range []string{paths.Output, paths.Building} {
		if _, err := os.Stat(target); err == nil {
			return fmt.Errorf("conversion target already exists: %s", target)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	client, err := download.New(options.Proxy)
	if err != nil {
		return err
	}
	lockFile, err := lock(paths.Cache)
	if err != nil {
		return err
	}
	defer lockFile.Close()
	plan, err := CreatePlan(ctx, r, paths, client)
	if err != nil {
		return err
	}
	var missing int64
	for _, request := range plan.Requests {
		info, err := os.Stat(request.Destination)
		if err == nil {
			missing += request.Size() - info.Size()
		} else if errors.Is(err, os.ErrNotExist) {
			missing += request.Size()
		} else {
			return err
		}
	}
	fmt.Printf("Cyber delta: %d roots, %d entries, %.2f GB remaining\n", len(plan.Roots), len(plan.Names), float64(missing)/1e9)
	if err := downloadRanges(ctx, client, plan.Requests, options.Workers); err != nil {
		return err
	}
	if err := cloneBase(paths.Base, paths.Building); err != nil {
		return err
	}
	entries, err := patchModel(r, paths, plan)
	if err != nil {
		return err
	}
	if err := writeMetadata(r, paths, plan, entries); err != nil {
		return err
	}
	if err := os.Rename(paths.Building, paths.Output); err != nil {
		return err
	}
	fmt.Printf("ready: %s\n", paths.Output)
	return nil
}
