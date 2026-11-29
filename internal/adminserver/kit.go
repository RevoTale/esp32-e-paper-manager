package adminserver

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	"github.com/RevoTale/esp32-e-paper-manager/internal/flashpackage"
)

// Platform selects only a release-controlled file in the immutable image.
func (d devices) kit(w http.ResponseWriter, r *http.Request) {
	b, ok := d.pending(w, r)
	if !ok {
		return
	}
	platform := r.PathValue("platform")
	switch platform {
	case "macos-arm64", "macos-amd64", "linux-amd64", "linux-arm64", "windows-amd64":
	default:
		http.NotFound(w, r)
		return
	}
	kit, err := zip.OpenReader(filepath.Join(d.firmwareDir, "epaperctl-"+platform+".zip"))
	if err != nil {
		http.Error(w, "platform tools unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = kit.Close() }()
	var display bytes.Buffer
	if err = flashpackage.Write(&display, d.firmwareDir, b); err != nil {
		http.Error(w, "firmware unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"epaper-%s-%s.zip\"", r.PathValue("id"), platform))
	if err = writeKit(w, &kit.Reader, display.Bytes()); err != nil {
		panic(http.ErrAbortHandler)
	}
}

func writeKit(w io.Writer, kit *zip.Reader, display []byte) error {
	z := zip.NewWriter(w)
	for _, f := range kit.File {
		if err := z.Copy(f); err != nil {
			return err
		}
	}
	h := zip.FileHeader{Name: "display.zip", Method: zip.Store}
	h.SetMode(0600)
	f, err := z.CreateHeader(&h)
	if err != nil {
		return err
	}
	if _, err = f.Write(display); err != nil {
		return err
	}
	return z.Close()
}
