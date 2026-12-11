package flashpackage

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
)

func TestPackageRoundTrip(t *testing.T) {
	buf, b := samplePackage(t)
	parts, err := Read(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil || len(parts) != 4 {
		t.Fatal(err)
	}
	for i, spec := range layout {
		if parts[i].Offset != spec.offset || parts[i].Name != spec.name {
			t.Fatal("flash map mismatch")
		}
	}
	got, err := bootstrap.Parse(parts[3].Data)
	if err != nil || got != b {
		t.Fatal("wrong personalization")
	}
	for _, size := range []int64{0, 12, MaxPackageBytes + 1} {
		if _, err = Read(bytes.NewReader(buf.Bytes()), size); err == nil {
			t.Fatal("invalid size")
		}
	}
}

func samplePackage(t *testing.T) (*bytes.Buffer, bootstrap.Record) {
	t.Helper()
	dir := t.TempDir()
	image := append([]byte{0xe9}, make([]byte, 23)...)
	for name, data := range map[string][]byte{"bootloader.bin": image, "firmware.bin": image, "partition-table.bin": {0xaa, 0x50}} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	b := bootstrap.Record{ID: [16]byte{1}, Code: [32]byte{2}, SetupPassword: [16]byte{3}, Endpoint: "tls://example.org:443#" + strings.Repeat("f", 64)}
	var buf bytes.Buffer
	if err := Write(&buf, dir, b); err != nil {
		t.Fatal(err)
	}
	return &buf, b
}

func TestPanelLicenseTravelsWithPrivateFirmware(t *testing.T) {
	dir, parts := extractSample(t)
	b, err := bootstrap.Parse(parts[3].Data)
	if err != nil {
		t.Fatal(err)
	}
	notice := filepath.Join(dir, "WAVESHARE-NOTICE")
	if err = os.WriteFile(notice, []byte("manufacturer attribution"), 0600); err != nil {
		t.Fatal(err)
	}
	var raw bytes.Buffer
	if err = Write(&raw, dir, b); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(raw.Bytes()), int64(raw.Len()))
	if err != nil || z.Comment != "manufacturer attribution" || len(z.File) != 4 {
		t.Fatal("notice or flash layout changed", err)
	}
	if err = os.WriteFile(notice, make([]byte, 65536), 0600); err != nil {
		t.Fatal(err)
	}
	if Write(&raw, dir, b) == nil {
		t.Fatal("silently discarded long notice")
	}
}
