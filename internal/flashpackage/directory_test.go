package flashpackage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func extractSample(t *testing.T) (string, []Segment) {
	t.Helper()
	buf, _ := samplePackage(t)
	archive, err := Read(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := ReadDirectory(dir); !os.IsNotExist(err) {
		t.Fatal("expected missing segment", err)
	}
	for _, seg := range archive {
		if err := os.WriteFile(filepath.Join(dir, seg.Name), seg.Data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".DS_Store"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	return dir, archive
}

func TestExtractedPackage(t *testing.T) {
	dir, archive := extractSample(t)
	got, err := ReadDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i, seg := range archive {
		if got[i].Name != seg.Name || got[i].Offset != seg.Offset || string(got[i].Data) != string(seg.Data) {
			t.Fatal("extracted package differs from archive")
		}
	}
}

func TestExtractedPackageRejectsCorruption(t *testing.T) {
	dir, _ := extractSample(t)
	path := filepath.Join(dir, "bootstrap.bin")
	if err := os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDirectory(dir); err == nil {
		t.Fatal("accepted damaged bootstrap")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("firmware.bin", path); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDirectory(dir); err == nil {
		t.Fatal("accepted linked bootstrap")
	}
}
