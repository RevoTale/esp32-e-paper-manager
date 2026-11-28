package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableCommandsRejectInvalidSetupBeforeListening(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "file")
	mustSucceed(t, os.WriteFile(bad, []byte("occupied"), 0600))
	for _, args := range [][]string{
		{"serve", "-screen-transport", "usb"}, {"serve", "-device-tls-key", "unused"}, {"serve", "-width", "0"}, {"serve", "-invalid"}, {"serve", "extra"}, {"serve", "-data", bad},
		{"migrate-v03", "-invalid"}, {"migrate-v03", "extra"},
		{"migrate-v03", "-data", dir, "-legacy", dir, "-mobile", dir, "-endpoint", "paper.example:9757"},
	} {
		if run(args) == nil {
			t.Fatal("accepted invalid setup", args)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "portable")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("published incomplete migration", err)
	}
}

func TestPortableListenerFailureStopsOtherEndpoints(t *testing.T) {
	original := listenTCP
	defer func() { listenTCP = original }()
	failure := errors.New("device port occupied")
	listenTCP = func(network, address string) (net.Listener, error) {
		if address == ":9757" {
			return nil, failure
		}
		return net.Listen(network, "127.0.0.1:0")
	}
	err := servePortable(t.Context(), []string{"-data", t.TempDir()})
	if !errors.Is(err, failure) {
		t.Fatal("lost device listener failure", err)
	}
}

func TestPortableStartupRefusesDamagedVolume(t *testing.T) {
	for _, occupied := range []string{"devices", "credentials"} {
		t.Run(occupied, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "portable")
			mustSucceed(t, os.Mkdir(dir, 0700))
			path := filepath.Join(dir, occupied)
			mustSucceed(t, os.WriteFile(path, []byte("untouched"), 0600))
			if servePortable(t.Context(), []string{"-data", root}) == nil {
				t.Fatal("served a damaged volume")
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != "untouched" {
				t.Fatal("overwrote volume data", err)
			}
		})
	}
}
