package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidOperatorInputFailsBeforeManagerAccess(t *testing.T) {
	id := strings.Repeat("ab", 16)
	cases := [][]string{nil, {"-unknown"}, {"endpoint", "one", "two"}, {"device"}, {"device", "status", "?"}, {"device", "card", id}, {"device", "unknown", id, "output"}, {"-server", "ftp://invalid", "endpoint"}, {"-server", "http://admin:secret@example.org", "endpoint"}, {"wifi"}, {"flash"}}
	for _, args := range cases {
		if run(args, func(string) string { return "synthetic" }, io.Discard) == nil {
			t.Fatal("accepted invalid arguments", args)
		}
	}
}
func TestUSBWiFiValidationPrecedesAccessToSerialPort(t *testing.T) {
	for _, tc := range []struct {
		name, pass string
		args       []string
	}{
		{"unrecognized option", "", []string{"-unknown"}},
		{"password accidentally given as argument", "", []string{"-port", "COM1", "-ssid", "network", "secret"}},
		{"pipe requires explicit choice", "synthetic-secret", []string{"-port", "COM1", "-ssid", "network"}},
		{"overlong credential", strings.Repeat("a", 64), []string{"-port", "COM1", "-ssid", "network", "-password-stdin"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := wifi(tc.args, passwordInput(t, tc.pass), io.Discard, nil); err == nil {
				t.Fatal("accepted invalid Wi-Fi input")
			}
		})
	}
}
func TestFlashFailsCleanlyWhenEsptoolOrTemporaryStorageIsMissing(t *testing.T) {
	args := []string{"flash", "-port", "COM3", sampleArchive(t)}
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	t.Setenv("PATH", t.TempDir())
	if err := run(args, os.Getenv, io.Discard); err == nil {
		t.Fatal("claimed flash success without esptool")
	}
	items, err := os.ReadDir(scratch)
	if err != nil || len(items) != 0 {
		t.Fatal("left private flash segments behind", err)
	}
	t.Setenv("TMPDIR", filepath.Join(scratch, "missing"))
	if err = run(args, os.Getenv, io.Discard); err == nil {
		t.Fatal("accepted unavailable private temporary directory")
	}
}
