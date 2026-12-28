package download

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ruimya/cybermlx/internal/recipe"
)

const fileChunkBytes int64 = 64 * 1024 * 1024

type RangeRequest struct {
	Repo        string
	Revision    string
	RemoteName  string
	Begin       int64
	End         int64
	Destination string
}

func (r RangeRequest) Size() int64 { return r.End - r.Begin }

type Client struct {
	http       *http.Client
	token      string
	maxRetries int
	baseURL    string
}

func New(proxy string) (*Client, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	transport.IdleConnTimeout = 90 * time.Second
	transport.MaxIdleConns = 64
	transport.MaxIdleConnsPerHost = 32
	if proxy != "" {
		parsed, err := url.Parse(proxy)
		if err != nil {
			return nil, fmt.Errorf("parse proxy: %w", err)
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" && parsed.Scheme != "socks5" {
			return nil, fmt.Errorf("unsupported proxy scheme %q", parsed.Scheme)
		}
		transport.Proxy = http.ProxyURL(parsed)
	}
	client := &http.Client{Transport: transport}
	client.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if len(via) > 0 && !strings.EqualFold(request.URL.Hostname(), via[0].URL.Hostname()) {
			request.Header.Del("Authorization")
		}
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		return nil
	}
	return &Client{http: client, token: os.Getenv("HF_TOKEN"), maxRetries: 20, baseURL: "https://huggingface.co"}, nil
}

func ResolveURL(repo, revision, name string) string {
	return resolveURL("https://huggingface.co", repo, revision, name)
}

func resolveURL(base, repo, revision, name string) string {
	value, err := url.Parse(base)
	if err != nil {
		panic(err)
	}
	value.Path = strings.TrimRight(value.Path, "/") + "/" + repo + "/resolve/" + revision + "/" + name
	return value.String()
}

func (c *Client) FetchRange(ctx context.Context, request RangeRequest) (int64, error) {
	if request.Begin < 0 || request.End <= request.Begin {
		return 0, errors.New("invalid HTTP range")
	}
	if err := os.MkdirAll(filepath.Dir(request.Destination), 0o755); err != nil {
		return 0, err
	}
	info, err := os.Stat(request.Destination)
	if err == nil {
		if info.Size() == request.Size() {
			return 0, nil
		}
		if info.Size() > request.Size() {
			return 0, fmt.Errorf("oversized cached range %s", request.Destination)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}

	var transferred int64
	for attempt := 0; attempt < c.maxRetries; attempt++ {
		info, err := os.Stat(request.Destination)
		present := int64(0)
		if err == nil {
			present = info.Size()
		} else if !errors.Is(err, os.ErrNotExist) {
			return transferred, err
		}
		start := request.Begin + present
		if start == request.End {
			return transferred, nil
		}

		httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet,
			resolveURL(c.baseURL, request.Repo, request.Revision, request.RemoteName), nil)
		if err != nil {
			return transferred, err
		}
		httpRequest.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, request.End-1))
		httpRequest.Header.Set("Accept-Encoding", "identity")
		httpRequest.Header.Set("User-Agent", "cybermlx/1")
		if c.token != "" {
			httpRequest.Header.Set("Authorization", "Bearer "+c.token)
		}
		response, err := c.http.Do(httpRequest)
		if err == nil {
			accepted := response.StatusCode == http.StatusPartialContent ||
				(response.StatusCode == http.StatusOK && start == 0)
			if accepted {
				output, openErr := os.OpenFile(request.Destination, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
				if openErr != nil {
					response.Body.Close()
					return transferred, openErr
				}
				remaining := request.End - start
				written, copyErr := io.Copy(output, io.LimitReader(response.Body, remaining+1))
				closeErr := output.Close()
				response.Body.Close()
				if copyErr == nil && closeErr == nil && written > 0 && written <= remaining {
					transferred += written
					continue
				}
				if written > remaining {
					if truncateErr := os.Truncate(request.Destination, present); truncateErr != nil {
						return transferred, errors.Join(fmt.Errorf("server exceeded requested range for %s", request.RemoteName), truncateErr)
					}
					return transferred, fmt.Errorf("server exceeded requested range for %s", request.RemoteName)
				}
				err = errors.Join(copyErr, closeErr)
			} else {
				payload, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
				response.Body.Close()
				err = fmt.Errorf("HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(payload)))
				if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusNotFound {
					return transferred, err
				}
			}
		}
		if attempt+1 == c.maxRetries {
			return transferred, fmt.Errorf("download %s at %d: %w", request.RemoteName, start, err)
		}
		delay := time.Duration(attempt+2) * time.Second
		if delay > 30*time.Second {
			delay = 30 * time.Second
		}
		select {
		case <-ctx.Done():
			return transferred, ctx.Err()
		case <-time.After(delay):
		}
	}
	return transferred, errors.New("unreachable")
}

func validateRelative(name string) error {
	clean := filepath.Clean(filepath.FromSlash(name))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("unsafe manifest path %q", name)
	}
	return nil
}

func (c *Client) fetchFile(ctx context.Context, manifest recipe.Manifest, entry recipe.File, destination string) (int64, error) {
	if err := validateRelative(entry.Name); err != nil {
		return 0, err
	}
	if ok, err := VerifyFile(destination, entry); err != nil {
		return 0, err
	} else if ok {
		return 0, nil
	}
	if _, err := os.Stat(destination); err == nil {
		return 0, fmt.Errorf("unverified existing file: %s", destination)
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	partial := destination + ".partial"
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return 0, err
	}
	info, err := os.Stat(partial)
	present := int64(0)
	if err == nil {
		present = info.Size()
		if present > entry.Size {
			return 0, fmt.Errorf("oversized partial download: %s", partial)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	var transferred int64
	for present < entry.Size {
		end := present + fileChunkBytes
		if end > entry.Size {
			end = entry.Size
		}
		chunk := partial + fmt.Sprintf(".%d-%d.range", present, end)
		amount, err := c.FetchRange(ctx, RangeRequest{
			Repo: manifest.ID, Revision: manifest.Revision, RemoteName: entry.Name,
			Begin: present, End: end, Destination: chunk,
		})
		if err != nil {
			return transferred, err
		}
		input, err := os.Open(chunk)
		if err != nil {
			return transferred, err
		}
		output, err := os.OpenFile(partial, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			input.Close()
			return transferred, err
		}
		written, copyErr := io.Copy(output, input)
		closeErr := errors.Join(input.Close(), output.Close())
		if copyErr != nil || closeErr != nil || written != end-present {
			return transferred, errors.Join(copyErr, closeErr, fmt.Errorf("short range append for %s", entry.Name))
		}
		if err := os.Remove(chunk); err != nil {
			return transferred, err
		}
		present = end
		transferred += amount
	}
	ok, err := VerifyFile(partial, entry)
	if err != nil {
		return transferred, err
	}
	if !ok {
		if removeErr := os.Remove(partial); removeErr != nil {
			return transferred, errors.Join(fmt.Errorf("checksum mismatch: %s", entry.Name), removeErr)
		}
		return transferred, fmt.Errorf("checksum mismatch: %s; corrupt partial download was removed", entry.Name)
	}
	if err := os.Rename(partial, destination); err != nil {
		return transferred, err
	}
	return transferred, nil
}

func expectedHash(entry recipe.File) (hash.Hash, string) {
	if entry.LFS != nil {
		return sha256.New(), strings.ToLower(entry.LFS.SHA256)
	}
	value := sha1.New()
	_, _ = io.WriteString(value, "blob "+strconv.FormatInt(entry.Size, 10)+"\x00")
	return value, strings.ToLower(entry.BlobID)
}

func VerifyFile(path string, entry recipe.File) (bool, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() || info.Size() != entry.Size {
		return false, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()
	digest, expected := expectedHash(entry)
	if _, err := io.Copy(digest, file); err != nil {
		return false, err
	}
	return hex.EncodeToString(digest.Sum(nil)) == expected, nil
}

func ModelReady(manifest recipe.Manifest, destination string) bool {
	for _, entry := range manifest.Files {
		name := filepath.ToSlash(entry.Name)
		required := strings.HasSuffix(name, ".safetensors") ||
			name == "config.json" || name == "tokenizer.json" ||
			name == "tokenizer_config.json" || name == "model.safetensors.index.json"
		if !required {
			continue
		}
		info, err := os.Stat(filepath.Join(destination, filepath.FromSlash(entry.Name)))
		if err != nil || !info.Mode().IsRegular() || info.Size() != entry.Size {
			return false
		}
	}
	return true
}

func (c *Client) EnsureModel(ctx context.Context, manifest recipe.Manifest, destination string, workers int, progress io.Writer) error {
	if workers < 1 {
		workers = 1
	}
	if workers > 16 {
		workers = 16
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	parent := ctx
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan recipe.File)
	errorsChannel := make(chan error, workers)
	var wait sync.WaitGroup
	var printLock sync.Mutex
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for entry := range jobs {
				if entry.Name == ".gitattributes" {
					continue
				}
				target := filepath.Join(destination, filepath.FromSlash(entry.Name))
				_, err := c.fetchFile(ctx, manifest, entry, target)
				if err != nil {
					select {
					case errorsChannel <- err:
					default:
					}
					cancel()
					return
				}
				if progress != nil {
					printLock.Lock()
					fmt.Fprintf(progress, "verified %s\n", entry.Name)
					printLock.Unlock()
				}
			}
		}()
	}
	for _, entry := range manifest.Files {
		select {
		case jobs <- entry:
		case <-ctx.Done():
			break
		}
		if ctx.Err() != nil {
			break
		}
	}
	close(jobs)
	wait.Wait()
	select {
	case err := <-errorsChannel:
		return err
	default:
	}
	if parent.Err() != nil {
		return parent.Err()
	}
	return nil
}

// EnsureFiles downloads and verifies only the named files from a pinned model
// manifest. It is used for small conversion metadata without pulling full
// source checkpoints.
func (c *Client) EnsureFiles(ctx context.Context, manifest recipe.Manifest, destination string, workers int, progress io.Writer, names ...string) error {
	wanted := make(map[string]bool, len(names))
	for _, name := range names {
		wanted[name] = true
	}
	selected := recipe.Manifest{ID: manifest.ID, Revision: manifest.Revision}
	for _, entry := range manifest.Files {
		if wanted[entry.Name] {
			selected.Files = append(selected.Files, entry)
			delete(wanted, entry.Name)
		}
	}
	if len(wanted) > 0 {
		missing := make([]string, 0, len(wanted))
		for name := range wanted {
			missing = append(missing, name)
		}
		sort.Strings(missing)
		return fmt.Errorf("manifest %s is missing files: %s", manifest.ID, strings.Join(missing, ", "))
	}
	return c.EnsureModel(ctx, selected, destination, workers, progress)
}
