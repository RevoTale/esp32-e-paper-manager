package adminserver

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"github.com/RevoTale/esp32-e-paper-manager/manager"
	"io"
	"net/http"

	"github.com/RevoTale/esp32-e-paper-manager/internal/flashpackage"
	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
	qrcode "github.com/skip2/go-qrcode"
)

type devices struct {
	settings    *onboarding.Settings
	registry    *onboarding.Registry
	firmwareDir string
	live        DisplayStatus
	stats       func([16]byte) LinkStats
	openKit     openKitFunc
}

func (d devices) routes(m *http.ServeMux) {
	m.HandleFunc("GET /admin/devices", d.list)
	m.HandleFunc("POST /admin/devices", d.issue)
	m.HandleFunc("GET /admin/devices/{id}", d.status)
	m.HandleFunc("GET /admin/devices/{id}/package", d.download)
	m.HandleFunc("GET /admin/devices/{id}/kit/{platform}", d.kit)
	m.HandleFunc("GET /admin/devices/{id}/card.png", d.card)
}

func (d devices) issue(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
		return
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	dec.DisallowUnknownFields()
	var req struct {
		Name string `json:"name"`
	}
	if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	endpoint, err := d.settings.PinnedEndpoint()
	if err != nil {
		http.Error(w, "set the device-facing address first", http.StatusConflict)
		return
	}
	device, _, err := d.registry.Issue(req.Name, endpoint)
	if err != nil {
		http.Error(w, "unable to create display", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/admin/devices/"+device.ID)
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(device)
}

func deviceID(r *http.Request) ([16]byte, bool) {
	var id [16]byte
	value := r.PathValue("id")
	if len(value) != 32 {
		return id, false
	}
	_, err := hex.Decode(id[:], []byte(value))
	return id, err == nil
}
func (d devices) status(w http.ResponseWriter, r *http.Request) {
	id, ok := deviceID(r)
	device, err := d.registry.Device(id)
	if !ok || err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	var state manager.ScreenStatus
	connected := false
	if d.live != nil {
		connected, state = d.live(id)
	}
	var stats LinkStats
	if d.stats != nil {
		stats = d.stats(id)
	}
	_ = json.NewEncoder(w).Encode(struct {
		LinkStats
		onboarding.Device
		Connected bool                 `json:"connected"`
		Screen    manager.ScreenStatus `json:"screen"`
	}{stats, device, connected, state})
}

func (d devices) list(w http.ResponseWriter, _ *http.Request) {
	all, err := d.registry.List()
	if err != nil {
		http.Error(w, "could not list displays", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(all)
}

func (d devices) pending(w http.ResponseWriter, r *http.Request) (bootstrap.Record, bool) {
	id, ok := deviceID(r)
	b, err := d.registry.Pending(id)
	if !ok || err != nil {
		http.Error(w, "package unavailable", http.StatusNotFound)
		return bootstrap.Record{}, false
	}
	return b, true
}

func (d devices) download(w http.ResponseWriter, r *http.Request) {
	b, ok := d.pending(w, r)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := flashpackage.Write(&buf, d.firmwareDir, b); err != nil {
		http.Error(w, "release firmware unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="epaper-display.zip"`)
	_, _ = w.Write(buf.Bytes())
}

func (d devices) card(w http.ResponseWriter, r *http.Request) {
	b, ok := d.pending(w, r)
	if !ok {
		return
	}
	png, err := qrcode.Encode(b.WiFiQR(), qrcode.Medium, 384)
	if err != nil {
		http.Error(w, "could not generate card", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(png)
}
