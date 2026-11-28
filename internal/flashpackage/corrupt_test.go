package flashpackage

import (
	"archive/zip"
	"bytes"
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
