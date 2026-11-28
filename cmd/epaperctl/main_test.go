package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/internal/adminserver"
	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
)

func TestAdminEndpointRoundTrip(t *testing.T) {
	s, err := onboarding.OpenSettings(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	registry, err := onboarding.OpenRegistry(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(adminserver.New(s, registry, t.TempDir(), "test-only", nil))
	defer server.Close()
	var out bytes.Buffer
	command := func(password string, args ...string) error {
		return run(append([]string{"-server", server.URL}, args...), func(string) string { return password }, &out)
	}
	if err = command("test-only", "endpoint", "paper.example:9757"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err = command("test-only", "endpoint"); err != nil || !strings.Contains(out.String(), "paper.example:9757") {
		t.Fatal(out.String(), err)
	}
	for _, password := range []string{"", "wrong"} {
		if command(password, "endpoint") == nil {
			t.Fatal("expected access denial")
		}
	}
	if command("test-only", "endpoint", "invalid") == nil || command("test-only", "unknown") == nil {
		t.Fatal("invalid operation accepted")
	}
}

func TestOperatorCanFindDisplayAfterReload(t *testing.T) {
	dir := t.TempDir()
	settings, err := onboarding.OpenSettings(dir, "paper.example:443")
	if err != nil {
		t.Fatal(err)
	}
	registry, err := onboarding.OpenRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(adminserver.New(settings, registry, dir, "local-only", nil))
	defer server.Close()
	var out bytes.Buffer
	call := func(args ...string) error {
		out.Reset()
		return run(append([]string{"-server", server.URL, "device"}, args...), func(string) string { return "local-only" }, &out)
	}
	if err := call("add", "studio"); err != nil {
		t.Fatal(err)
	}
	var added onboarding.Device
	if err := json.Unmarshal(out.Bytes(), &added); err != nil {
		t.Fatal(err)
	}
	if err := call("list"); err != nil || !strings.Contains(out.String(), added.ID) {
		t.Fatal(out.String(), err)
	}
	if err := call("status", added.ID); err != nil || !strings.Contains(out.String(), `"confirmed":0`) {
		t.Fatal(out.String(), err)
	}
	card := filepath.Join(dir, "card.png")
	if err := call("card", added.ID, card); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(card)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("private card", err)
	}
	if call("card", added.ID, card) == nil {
		t.Fatal("overwrote private card")
	}
	if call("package", added.ID, filepath.Join(dir, "pack")) == nil {
		t.Fatal("missing firmware")
	}
}
