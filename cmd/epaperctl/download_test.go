package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
)

func TestDownloadNeverPublishesAnIncompletePrivateFile(t *testing.T) {
	cases := map[string]io.Reader{
		"empty":       strings.NewReader(""),
		"over limit":  bytes.NewReader(make([]byte, 5<<20+1)),
		"interrupted": io.MultiReader(strings.NewReader("private prefix"), iotest.ErrReader(io.ErrUnexpectedEOF)),
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if saveDownload(filepath.Join(dir, "package.zip"), r) == nil {
				t.Fatal("accepted incomplete file")
			}
			items, err := os.ReadDir(dir)
			if err != nil || len(items) != 0 {
				t.Fatal("left private data in output directory", err)
			}
		})
	}
}
func TestRedirectDoesNotForwardAdminPassword(t *testing.T) {
	var received atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { received.Store(true) }))
	defer other.Close()
	origin := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer origin.Close()
	err := run([]string{"-server", origin.URL, "endpoint"}, func(string) string { return "synthetic" }, io.Discard)
	if err == nil || received.Load() {
		t.Fatal("followed an admin redirect", err)
	}
}
