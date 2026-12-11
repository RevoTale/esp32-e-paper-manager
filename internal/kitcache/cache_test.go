package kitcache

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const (
	testTag      = "v1.2.3-rc.1"
	testPlatform = "windows-amd64"
	testName     = "epaperctl-windows-amd64.zip"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testCache(t *testing.T, data []byte) *Cache {
	t.Helper()
	dir := t.TempDir()
	manifest := filepath.Join(dir, "manifest")
	writeTestManifest(t, manifest, fmt.Sprintf("%x  %s\n", sha256.Sum256(data), testName))
	return New(filepath.Join(dir, "cache"), manifest, testTag)
}

func writeTestManifest(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func testZIP(t *testing.T) []byte {
	t.Helper()
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	if _, err := archive.Create("epaperctl.exe"); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestConcurrentColdAndOfflineWarmKit(t *testing.T) {
	data := testZIP(t)
	c := testCache(t, data)
	var calls atomic.Int32
	c.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != releaseBase+testTag+"/"+testName {
			t.Errorf("unexpected download %s %s", r.Method, r.URL)
		}
		calls.Add(1)
		return response(http.StatusOK, int64(len(data)), bytes.NewReader(data)), nil
	})
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			if err := readKit(c); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if calls.Load() != 1 {
		t.Fatalf("expected one download, got %d", calls.Load())
	}
	restarted := New(c.dir, c.manifest, c.tag)
	restarted.client.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
		t.Error("warm offline kit attempted a request")
		return nil, errors.New("offline")
	})
	if err := readKit(restarted); err != nil {
		t.Fatal(err)
	}
}

func readKit(c *Cache) error {
	archive, err := c.Open(context.Background(), testPlatform)
	if err != nil {
		return err
	}
	if len(archive.File) != 1 || archive.File[0].Name != "epaperctl.exe" {
		return errors.Join(archive.Close(), errors.New("wrong generic archive"))
	}
	return archive.Close()
}

func response(status int, size int64, body io.Reader) *http.Response {
	return &http.Response{StatusCode: status, ContentLength: size, Body: io.NopCloser(body)}
}

func TestRejectedKitDownloadsDoNotReplaceCache(t *testing.T) {
	for _, name := range []string{"offline", "missing", "oversized", "wrong digest", "invalid ZIP", "broken body"} {
		t.Run(name, func(t *testing.T) {
			data := testZIP(t)
			if name == "invalid ZIP" {
				data = []byte("not a ZIP")
			}
			c := testCache(t, data)
			if err := os.Mkdir(c.dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(c.dir, testName)
			writeTestManifest(t, path, "older release")
			c.client.Transport = rejectedResponse(name, data)
			if err := readKit(c); err == nil {
				t.Fatal("accepted an unavailable or invalid kit")
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != "older release" {
				t.Fatalf("previous cache changed: %q, %v", got, err)
			}
			files, err := os.ReadDir(c.dir)
			if err != nil || len(files) != 1 {
				t.Fatalf("temporary download left behind: %v, %v", files, err)
			}
		})
	}
}

type failedReader struct{}

func (failedReader) Read([]byte) (int, error) { return 0, errors.New("interrupted download") }

func rejectedResponse(name string, data []byte) transportFunc {
	return func(*http.Request) (*http.Response, error) {
		switch name {
		case "offline":
			return nil, errors.New("offline")
		case "missing":
			return response(http.StatusNotFound, 0, strings.NewReader("")), nil
		case "oversized":
			return response(http.StatusOK, maxKitBytes+1, strings.NewReader("")), nil
		case "wrong digest":
			return response(http.StatusOK, -1, strings.NewReader("wrong digest")), nil
		case "broken body":
			return response(http.StatusOK, -1, failedReader{}), nil
		default:
			return response(http.StatusOK, int64(len(data)), bytes.NewReader(data)), nil
		}
	}
}

func TestManifestFailurePreventsDownload(t *testing.T) {
	c := testCache(t, nil)
	c.client.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
		t.Error("downloaded without a valid release manifest")
		return nil, errors.New("unwanted request")
	})
	if _, err := c.Open(context.Background(), "invalid"); err == nil {
		t.Fatal("accepted an unknown platform")
	}
	valid := fmt.Sprintf("%x %s\n", sha256.Sum256(nil), testName)
	for _, manifest := range []string{"", "aa " + testName, "xyz " + testName, valid + valid} {
		writeTestManifest(t, c.manifest, manifest)
		if err := readKit(c); err == nil {
			t.Fatal("accepted an invalid manifest")
		}
	}
	if err := os.Remove(c.manifest); err != nil {
		t.Fatal(err)
	}
	if err := readKit(c); err == nil {
		t.Fatal("accepted a missing manifest")
	}
	writeTestManifest(t, c.manifest, valid)
	c.tag = "latest"
	if err := readKit(c); err == nil {
		t.Fatal("accepted a moving release tag")
	}
}

func TestKitWaitHonorsCancellation(t *testing.T) {
	c := testCache(t, nil)
	c.slots[testPlatform] <- struct{}{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Open(ctx, testPlatform); !errors.Is(err, context.Canceled) {
		t.Fatalf("waiting for cache returned %v", err)
	}
}

func TestReleaseRedirects(t *testing.T) {
	for _, tt := range []struct {
		url     string
		hops    int
		allowed bool
	}{
		{"https://release-assets.githubusercontent.com/test?token=fake", 1, true},
		{"https://github.com/test", 3, true},
		{"https://github.com/test", 4, false},
		{"http://github.com/test", 1, false},
		{"https://user@github.com/test", 1, false},
		{"https://github.com.evil.example/test", 1, false},
	} {
		req, err := http.NewRequest(http.MethodGet, tt.url, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err = checkRedirect(req, make([]*http.Request, tt.hops)); (err == nil) != tt.allowed {
			t.Fatalf("redirect to %s returned %v", tt.url, err)
		}
	}
}
