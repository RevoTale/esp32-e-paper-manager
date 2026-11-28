package flashpackage

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCorruptSegmentRejectsEntirePackage(t *testing.T) {
	buf, _ := samplePackage(t)
	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range r.File {
		t.Run(f.Name, func(t *testing.T) {
			offset, err := f.DataOffset()
			if err != nil {
				t.Fatal(err)
			}
			damaged := bytes.Clone(buf.Bytes())
			damaged[offset] ^= 1
			parts, err := Read(bytes.NewReader(damaged), int64(len(damaged)))
			if err == nil || parts != nil {
				t.Fatal("released flash segments from a corrupted package")
			}
		})
	}
}

func TestFlashArchiveRequiresKnownLayoutAndValidSegments(t *testing.T) {
	source, _ := samplePackage(t)
	segments, err := Read(bytes.NewReader(source.Bytes()), int64(source.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		edit func([]Segment) []Segment
	}{
		{"missing", func(s []Segment) []Segment { return s[:3] }},
		{"duplicate", func(s []Segment) []Segment { s[1] = s[0]; return s }},
		{"path", func(s []Segment) []Segment { s[0].Name = "../bootloader.bin"; return s }},
		{"empty", func(s []Segment) []Segment { s[2].Data = nil; return s }},
		{"oversized", func(s []Segment) []Segment { s[1].Data = make([]byte, 0x1001); return s }},
		{"wrong image", func(s []Segment) []Segment { s[2].Data = make([]byte, 24); return s }},
		{"wrong partition signature", func(s []Segment) []Segment { s[1].Data = []byte{1, 2}; return s }},
		{"wrong receiver bootstrap", func(s []Segment) []Segment { s[3].Data = []byte("other"); return s }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			z := zip.NewWriter(&buf)
			for _, s := range tc.edit(append([]Segment(nil), segments...)) {
				w, err := z.CreateHeader(&zip.FileHeader{Name: s.Name, Method: zip.Store})
				if err != nil {
					t.Fatal(err)
				}
				if _, err = w.Write(s.Data); err != nil {
					t.Fatal(err)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			parts, err := Read(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			if err == nil || parts != nil {
				t.Fatal("accepted invalid flash archive")
			}
		})
	}
}

func TestPackagerRefusesUnreadableOrUnusableReleaseInputs(t *testing.T) {
	_, b := samplePackage(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "bootloader.bin")
	for _, input := range [][]byte{nil, make([]byte, 0x7001), []byte("wrong image")} {
		if err := os.WriteFile(path, input, 0600); err != nil {
			t.Fatal(err)
		}
		if Write(io.Discard, dir, b) == nil {
			t.Fatal("packaged unusable bootloader")
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if Write(io.Discard, dir, b) == nil {
		t.Fatal("packaged a directory")
	}
	b.Code = [32]byte{}
	if Write(io.Discard, dir, b) == nil {
		t.Fatal("packaged missing enrollment proof")
	}
}
