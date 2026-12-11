// Package flashpackage assembles and reads sparse USB flash packages for the
// Waveshare ESP32 Rev3. Fixed destinations preserve NVS and the device journal.
package flashpackage

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
)

const MaxPackageBytes = 4 << 20

type Segment struct {
	Name   string
	Offset int
	Data   []byte
}
type limit struct {
	name            string
	offset, maximum int
}

var layout = [...]limit{
	{"bootloader.bin", 0x1000, 0x7000},
	{"partition-table.bin", 0x8000, 0x1000},
	{"firmware.bin", 0x10000, 0x3e0000},
	{"bootstrap.bin", 0x3f0000, bootstrap.Size},
}

// Write uses public, release-matched binaries installed in the manager image.
func Write(out io.Writer, directory string, record bootstrap.Record) error {
	raw, err := record.MarshalBinary()
	if err != nil {
		return err
	}
	z := zip.NewWriter(out)
	if err := includeNotice(z, directory); err != nil {
		return err
	}
	for _, spec := range layout {
		data := raw
		if spec.name != "bootstrap.bin" {
			data, err = readBinary(directory, spec)
			if err != nil {
				return err
			}
		}
		entry, err := z.CreateHeader(&zip.FileHeader{Name: spec.name, Method: zip.Store})
		if err != nil {
			return err
		}
		if _, err = entry.Write(data); err != nil {
			return err
		}
	}
	return z.Close()
}

func includeNotice(z *zip.Writer, dir string) error {
	notice, err := os.ReadFile(filepath.Join(dir, "WAVESHARE-NOTICE"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} // Legacy release directories.
	if err != nil {
		return err
	}
	return z.SetComment(string(notice))
}

func readBinary(dir string, spec limit) ([]byte, error) {
	f, err := os.Open(filepath.Join(dir, spec.name))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, int64(spec.maximum+1)))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > spec.maximum {
		return nil, fmt.Errorf("invalid release segment %s", spec.name)
	}
	return data, validateSegment(spec.name, data)
}

// Read validates every segment before releasing any bytes to a flasher. The
// archive cannot supply addresses, paths, commands or esptool options.
func Read(r io.ReaderAt, size int64) ([]Segment, error) {
	if size <= 0 || size > MaxPackageBytes {
		return nil, errors.New("invalid package size")
	}
	z, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	if len(z.File) != len(layout) {
		return nil, errors.New("incomplete flash package")
	}
	result := make([]Segment, 0, len(layout))
	for i, spec := range layout {
		f := z.File[i]
		if !spec.matches(f) {
			return nil, errors.New("invalid flash segment")
		}
		data, err := readEntry(f, spec.maximum)
		if err != nil {
			return nil, err
		}
		if err = validateSegment(spec.name, data); err != nil {
			return nil, err
		}
		result = append(result, Segment{spec.name, spec.offset, data})
	}
	return result, nil
}

func (s limit) matches(f *zip.File) bool {
	return f.Name == s.name && f.Method == zip.Store && f.UncompressedSize64 > 0 && f.UncompressedSize64 <= uint64(s.maximum)
}
func readEntry(f *zip.File, maximum int) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	data, err := io.ReadAll(io.LimitReader(r, int64(maximum+1)))
	if err != nil || uint64(len(data)) != f.UncompressedSize64 {
		return nil, errors.New("damaged flash segment")
	}
	return data, nil
}

func validateSegment(name string, data []byte) error {
	switch name {
	case "bootstrap.bin":
		_, err := bootstrap.Parse(data)
		return err
	case "partition-table.bin":
		if !bytes.HasPrefix(data, []byte{0xaa, 0x50}) {
			return errors.New("invalid ESP partition table")
		}
	default:
		if len(data) < 24 || data[0] != 0xe9 {
			return errors.New("invalid ESP image")
		}
	}
	return nil
}
