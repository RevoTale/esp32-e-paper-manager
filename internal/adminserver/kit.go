package adminserver

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/RevoTale/esp32-e-paper-manager/internal/flashpackage"
	"github.com/RevoTale/esp32-e-paper-manager/internal/kitcache"
)

// Platform selects only a release-controlled archive.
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
	if d.openKit == nil {
		http.Error(w, "platform tools unavailable", http.StatusServiceUnavailable)
		return
	}
	kit, err := d.openKit(r.Context(), platform)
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
	if err = writeKit(w, kit.Reader, display.Bytes()); err != nil {
		panic(http.ErrAbortHandler)
	}
}

type openKitFunc func(context.Context, string) (kitcache.Archive, error)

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
