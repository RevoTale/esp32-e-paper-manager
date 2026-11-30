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
	mustSucceed(t, err)
	registry, err := onboarding.OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	server := httptest.NewServer(adminserver.New(s, registry, t.TempDir(), "test-only", nil, adminserver.Operations{}))
	defer server.Close()
	var out bytes.Buffer
	command := func(password string, args ...string) error {
		return run(append([]string{"-server", server.URL}, args...), func(string) string { return password }, &out)
	}
	mustSucceed(t, command("test-only", "endpoint", "paper.example:9757"))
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
	mustSucceed(t, err)
	registry, err := onboarding.OpenRegistry(dir)
	mustSucceed(t, err)
	server := httptest.NewServer(adminserver.New(settings, registry, dir, "local-only", nil, adminserver.Operations{}))
	defer server.Close()
	var out bytes.Buffer
	call := func(args ...string) error {
		out.Reset()
		return run(append([]string{"-server", server.URL, "device"}, args...), func(string) string { return "local-only" }, &out)
	}
	mustSucceed(t, call("add", "studio"))
	var added onboarding.Device
	mustSucceed(t, json.Unmarshal(out.Bytes(), &added))
	if err := call("list"); err != nil || !strings.Contains(out.String(), added.ID) {
		t.Fatal(out.String(), err)
	}
	if err := call("status", added.ID); err != nil || !strings.Contains(out.String(), `"confirmed":0`) {
		t.Fatal(out.String(), err)
	}
	card := filepath.Join(dir, "card.png")
	mustSucceed(t, call("card", added.ID, card))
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
	mustSucceed(t, call("delete", added.ID))
	if call("status", added.ID) == nil {
		t.Fatal("deleted display still available")
	}
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
