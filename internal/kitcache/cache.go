// Package kitcache stores the generic USB tools pinned to the manager release.
package kitcache

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	releaseBase  = "https://github.com/RevoTale/esp32-e-paper-manager/releases/download/"
	maxKitBytes  = 64 << 20
	fetchTimeout = 15 * time.Second
)

var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?$`)

type Archive struct {
	*zip.Reader
	io.Closer
}

type Cache struct {
	dir, manifest, tag string
	client             *http.Client
	slots              map[string]chan struct{}
}

func New(dir, manifest, tag string) *Cache {
	slots := make(map[string]chan struct{})
	for _, platform := range []string{"macos-arm64", "macos-amd64", "linux-amd64", "linux-arm64", "windows-amd64"} {
		slots[platform] = make(chan struct{}, 1)
	}
	return &Cache{dir, manifest, tag, &http.Client{Timeout: fetchTimeout, CheckRedirect: checkRedirect}, slots}
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	switch req.URL.Host {
	case "github.com", "release-assets.githubusercontent.com":
		if req.URL.Scheme == "https" && req.URL.User == nil && len(via) < 4 {
			return nil
		}
	}
	return errors.New("unexpected release asset redirect")
}

func (c *Cache) Open(ctx context.Context, platform string) (Archive, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	slot, ok := c.slots[platform]
	if !ok || !releaseTag.MatchString(c.tag) {
		return Archive{}, errors.New("release kit unavailable")
	}
	name := "epaperctl-" + platform + ".zip"
	digest, err := readDigest(c.manifest, name)
	if err != nil {
		return Archive{}, err
	}
	select {
	case slot <- struct{}{}:
		defer func() { <-slot }()
	case <-ctx.Done():
		return Archive{}, ctx.Err()
	}
	path := filepath.Join(c.dir, name)
	if file, err := os.Open(path); err == nil {
		if archive, err := verify(file, digest); err == nil {
			return archive, nil
		}
		_ = file.Close()
	}
	return c.fetch(ctx, name, path, digest)
}

func readDigest(manifest, name string) ([]byte, error) {
	data, err := os.ReadFile(manifest)
	if err != nil {
		return nil, err
	}
	var digest []byte
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == name {
			if digest != nil {
				return nil, errors.New("duplicate release kit digest")
			}
			digest, err = hex.DecodeString(fields[0])
			if err != nil || len(digest) != sha256.Size {
				return nil, errors.New("invalid release kit digest")
			}
		}
	}
	if digest == nil {
		return nil, errors.New("missing release kit digest")
	}
	return digest, nil
}

func verify(file *os.File, digest []byte) (Archive, error) {
	h := sha256.New()
	size, err := io.Copy(h, io.LimitReader(file, maxKitBytes+1))
	if err != nil {
		return Archive{}, err
	}
	if size > maxKitBytes || !bytes.Equal(h.Sum(nil), digest) {
		return Archive{}, errors.New("release kit checksum mismatch")
	}
	reader, err := zip.NewReader(file, size)
	return Archive{reader, file}, err
}

func (c *Cache) fetch(ctx context.Context, name, path string, digest []byte) (Archive, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseBase+c.tag+"/"+name, nil)
	if err != nil {
		return Archive{}, err
	}
	response, err := c.client.Do(request)
	if err != nil {
		return Archive{}, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK || response.ContentLength > maxKitBytes {
		return Archive{}, errors.New("release kit download unavailable")
	}
	return c.store(response.Body, path, digest)
}

func (c *Cache) store(body io.Reader, path string, digest []byte) (Archive, error) {
	if err := os.MkdirAll(c.dir, 0700); err != nil {
		return Archive{}, err
	}
	file, err := os.CreateTemp(c.dir, ".kit-*")
	if err != nil {
		return Archive{}, err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	archive, err := writeVerified(file, body, digest)
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		_ = file.Close()
		return Archive{}, err
	}
	return archive, nil
}

func writeVerified(file *os.File, body io.Reader, digest []byte) (Archive, error) {
	if _, err := io.Copy(file, io.LimitReader(body, maxKitBytes+1)); err != nil {
		return Archive{}, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return Archive{}, err
	}
	return verify(file, digest)
}
