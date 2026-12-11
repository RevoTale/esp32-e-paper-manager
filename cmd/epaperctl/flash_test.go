package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"github.com/RevoTale/esp32-e-paper-manager/internal/flashpackage"
)

func sampleArchive(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	img := append([]byte{0xe9}, make([]byte, 23)...)
	for name, data := range map[string][]byte{"bootloader.bin": img, "firmware.bin": img, "partition-table.bin": testPartition()} {
		mustSucceed(t, os.WriteFile(filepath.Join(dir, name), data, 0600))
	}
	b := bootstrap.Record{ID: [16]byte{1}, Code: [32]byte{9}, SetupPassword: [16]byte{7}, Endpoint: "tls://paper.example:443#" + strings.Repeat("d", 64)}
	var buf bytes.Buffer
	mustSucceed(t, flashpackage.Write(&buf, dir, b))
	dest := filepath.Join(dir, "display.zip")
	mustSucceed(t, os.WriteFile(dest, buf.Bytes(), 0600))
	return dest
}
func TestFlashUsesFixedSegmentsAndRemovesPrivateCopy(t *testing.T) {
	args := []string{"-port", "/dev/ttyUSB0", sampleArchive(t)}
	var temp string
	err := install(args, io.Discard, func(args []string, _ io.Writer) error {
		offsets := []string{"0x1000", "0x8000", "0x10000", "0x3f0000"}
		if len(args) != 13 || args[4] != "write-flash" {
			t.Fatal(args)
		}
		for i, offset := range offsets {
			if args[5+2*i] != offset {
				t.Fatal(args)
			}
			path := args[6+2*i]
			info, err := os.Stat(path)
			mustSucceed(t, err)
			if info.Mode().Perm() != 0600 {
				t.Fatal("segment not private")
			}
			temp = filepath.Dir(path)
		}
		return nil
	}, nil, func(port string, b bootstrap.Record, _ func(string) error) error {
		if port != "/dev/ttyUSB0" || b.ID[0] != 1 {
			t.Fatal("wrong binding check")
		}
		return nil
	})
	mustSucceed(t, err)
	if _, err = os.Stat(temp); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("temporary package retained")
	}
}
func TestFlashRefusesInvalidPortAndPackageBeforeInvokingTool(t *testing.T) {
	file := filepath.Join(t.TempDir(), "bad.zip")
	mustSucceed(t, os.WriteFile(file, []byte("bad"), 0600))
	for _, args := range [][]string{{}, {"-unknown"}, {"-port", "socket://remote", file}, {"-port", "COM12", file}, {"-port", "COM1", file + "missing"}, {"-port", "COM1", filepath.Dir(file)}} {
		if err := flash(args, io.Discard, func([]string, io.Writer) error { t.Fatal("unexpected write"); return nil }); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
