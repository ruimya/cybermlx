package download

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/ruimya/cybermlx/internal/recipe"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

func TestVerifyFileLFSAndGitBlob(t *testing.T) {
	directory := t.TempDir()
	payload := []byte("cybermlx")
	path := filepath.Join(directory, "file.bin")
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	lfsHash := sha256.Sum256(payload)
	lfs := recipe.File{Name: "file.bin", Size: int64(len(payload)), LFS: &recipe.LFS{SHA256: hex.EncodeToString(lfsHash[:])}}
	if ok, err := VerifyFile(path, lfs); err != nil || !ok {
		t.Fatalf("LFS verification failed: ok=%v err=%v", ok, err)
	}
	git := sha1.New()
	fmt.Fprintf(git, "blob %d\x00", len(payload))
	_, _ = git.Write(payload)
	blob := recipe.File{Name: "file.bin", Size: int64(len(payload)), BlobID: hex.EncodeToString(git.Sum(nil))}
	if ok, err := VerifyFile(path, blob); err != nil || !ok {
		t.Fatalf("Git blob verification failed: ok=%v err=%v", ok, err)
	}
	if err := os.WriteFile(path, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := VerifyFile(path, blob); err != nil || ok {
		t.Fatalf("tamper detection failed: ok=%v err=%v", ok, err)
	}
}

func TestFetchRangeResumesAnExistingDestination(t *testing.T) {
	payload := []byte("abcdefghij")
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Header.Get("Range") != "bytes=3-9" {
			t.Errorf("unexpected Range header %q", request.Header.Get("Range"))
		}
		return &http.Response{
			StatusCode: http.StatusPartialContent,
			Header:     http.Header{"Content-Range": []string{"bytes 3-9/10"}},
			Body:       io.NopCloser(bytes.NewReader(payload[3:])),
		}, nil
	})}
	destination := filepath.Join(t.TempDir(), "range.bin")
	if err := os.WriteFile(destination, payload[:3], 0o644); err != nil {
		t.Fatal(err)
	}
	client := &Client{http: httpClient, maxRetries: 2, baseURL: "https://example.test"}
	if _, err := client.FetchRange(context.Background(), RangeRequest{
		Repo: "owner/repo", Revision: "abc", RemoteName: "model.bin",
		Begin: 0, End: int64(len(payload)), Destination: destination,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("got %q, want %q", got, payload)
	}
}

func TestEnsureModelDownloadsAndVerifiesAtomically(t *testing.T) {
	payload := []byte("model-data")
	digest := sha256.Sum256(payload)
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Header.Get("Range") != "bytes=0-9" {
			t.Errorf("unexpected Range header %q", request.Header.Get("Range"))
		}
		return &http.Response{
			StatusCode: http.StatusPartialContent,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewReader(payload)),
		}, nil
	})}
	client := &Client{http: httpClient, maxRetries: 2, baseURL: "https://example.test"}
	manifest := recipe.Manifest{
		ID: "owner/repo", Revision: "abc123",
		Files: []recipe.File{{
			Name: "model.safetensors", Size: int64(len(payload)),
			LFS: &recipe.LFS{SHA256: hex.EncodeToString(digest[:]), Size: int64(len(payload))},
		}},
	}
	destination := t.TempDir()
	if err := client.EnsureModel(context.Background(), manifest, destination, 1, nil); err != nil {
		t.Fatal(err)
	}
	result, err := os.ReadFile(filepath.Join(destination, "model.safetensors"))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != string(payload) {
		t.Fatalf("got %q, want %q", result, payload)
	}
	if _, err := os.Stat(filepath.Join(destination, "model.safetensors.partial")); !os.IsNotExist(err) {
		t.Fatal("partial file remained after verified download")
	}
}

func TestResolveURLIsRevisionPinned(t *testing.T) {
	got := ResolveURL("owner/repo", "abc123", "folder/model file.bin")
	want := "https://huggingface.co/owner/repo/resolve/abc123/folder/model%20file.bin"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
