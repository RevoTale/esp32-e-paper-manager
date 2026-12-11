package kitcache

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func download(data []byte) transportFunc {
	return func(*http.Request) (*http.Response, error) {
		return response(http.StatusOK, int64(len(data)), bytes.NewReader(data)), nil
	}
}

func assertCacheEntries(t *testing.T, c *Cache, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, want) {
		t.Fatalf("cache contains %v, want %v", names, want)
	}
}

func TestIncompleteDownloadsCloseBodyAndLeaveCacheReusable(t *testing.T) {
	data := testZIP(t)
	for _, name := range []string{"truncated", "read error after partial write"} {
		t.Run(name, func(t *testing.T) {
			c := testCache(t, data)
			var source io.Reader = bytes.NewReader(data[:len(data)/2])
			if name == "read error after partial write" {
				source = io.MultiReader(source, failedReader{})
			}
			body := &trackedBody{Reader: source}
			c.client.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, ContentLength: int64(len(data)), Body: body}, nil
			})
			if err := readKit(c); err == nil || !body.closed {
				t.Fatalf("incomplete download returned %v, body closed: %t", err, body.closed)
			}
			assertCacheEntries(t, c)
			c.client.Transport = download(data)
			if err := readKit(c); err != nil {
				t.Fatal(err)
			}
			assertCacheEntries(t, c, testName)
		})
	}
}

func TestCacheDirectoryCollisionPreventsStore(t *testing.T) {
	data := testZIP(t)
	c := testCache(t, data)
	writeTestManifest(t, c.dir, "occupied by a file")
	c.client.Transport = download(data)
	if err := readKit(c); err == nil {
		t.Fatal("stored an archive beneath a regular file")
	}
	got, err := os.ReadFile(c.dir)
	if err != nil || string(got) != "occupied by a file" {
		t.Fatalf("cache directory collision changed the original file: %q, %v", got, err)
	}
}

func TestPublishFailureKeepsExternalDestinationAndRemovesStagingFile(t *testing.T) {
	data := testZIP(t)
	c := testCache(t, data)
	path := filepath.Join(c.dir, testName)
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(path, "keep")
	writeTestManifest(t, marker, "existing directory")
	c.client.Transport = download(data)
	err := readKit(c)
	var linkError *os.LinkError
	if !errors.As(err, &linkError) || linkError.Op != "rename" || linkError.New != path {
		t.Fatalf("expected publish error for %s, got %v", path, err)
	}
	got, err := os.ReadFile(marker)
	if err != nil || string(got) != "existing directory" {
		t.Fatalf("cache publish modified the destination: %q, %v", got, err)
	}
	assertCacheEntries(t, c, testName)
}

func TestCorruptedKitIsReplacedAndOpenArchiveSurvivesPathReplacement(t *testing.T) {
	data := testZIP(t)
	c := testCache(t, data)
	if err := os.Mkdir(c.dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(c.dir, testName)
	writeTestManifest(t, path, "corrupted cache")
	c.client.Transport = download(data)
	archive, err := c.Open(context.Background(), testPlatform)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = archive.Close() }()
	published, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(published, data) {
		t.Fatalf("cache did not publish the verified kit: %v", err)
	}
	replacement := filepath.Join(c.dir, "replacement")
	writeTestManifest(t, replacement, "externally replaced")
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	member, err := archive.Open("epaperctl.exe")
	if err != nil {
		t.Fatal(err)
	}
	contents, err := io.ReadAll(member)
	if err = errors.Join(err, member.Close()); err != nil || len(contents) != 0 {
		t.Fatalf("opened archive stopped reading from its verified file: %v", err)
	}
	if err := readKit(c); err != nil {
		t.Fatal(err)
	}
	assertCacheEntries(t, c, testName)
}

type blockedBody struct {
	context.Context
	reading chan struct{}
}

func (b blockedBody) Read([]byte) (int, error) {
	close(b.reading)
	<-b.Done()
	return 0, b.Err()
}

func TestCanceledClientDownloadCleansUpAndUnblocksNextRequest(t *testing.T) {
	data := testZIP(t)
	c := testCache(t, data)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reading := make(chan struct{})
	body := &trackedBody{}
	c.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		body.Reader = io.MultiReader(bytes.NewReader(data[:len(data)/2]), blockedBody{r.Context(), reading})
		return &http.Response{StatusCode: http.StatusOK, ContentLength: int64(len(data)), Body: body}, nil
	})
	done := make(chan error, 1)
	go func() {
		archive, err := c.Open(ctx, testPlatform)
		if err == nil {
			err = archive.Close()
		}
		done <- err
	}()
	select {
	case <-reading:
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("download did not start reading")
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || !body.closed {
			t.Fatalf("canceled download returned %v, body closed: %t", err, body.closed)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("download did not unblock on disconnect")
	}
	assertCacheEntries(t, c)
	c.client.Transport = download(data)
	if err := readKit(c); err != nil {
		t.Fatal(err)
	}
}
