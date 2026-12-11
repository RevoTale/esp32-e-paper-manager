// Package adminserver exposes the private portable manager operations.
package adminserver

import (
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"github.com/RevoTale/esp32-e-paper-manager/manager"
	"io"
	"net/http"

	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
)

// Admin serves the private HTTP interface behind the operator's VPN, SSH tunnel or proxy.
type DisplayStatus func([16]byte) (bool, manager.ScreenStatus)

func New(settings *onboarding.Settings, registry *onboarding.Registry, firmwareDir, password string, status DisplayStatus, ops Operations) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, adminPage)
	})
	mux.HandleFunc("GET /admin/endpoint", func(w http.ResponseWriter, _ *http.Request) {
		writeAddress(w, settings)
	})
	mux.HandleFunc("PUT /admin/endpoint", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
			return
		}
		var body struct {
			Address string `json:"address"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		d.DisallowUnknownFields()
		if d.Decode(&body) != nil || !errors.Is(d.Decode(new(any)), io.EOF) {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if err := settings.SetAddress(body.Address); err != nil {
			http.Error(w, "could not set device address", http.StatusBadRequest)
			return
		}
		writeAddress(w, settings)
	})
	if ops.Remove == nil {
		ops.Remove = registry.Delete
	}
	mux.HandleFunc("DELETE /admin/devices/{id}", ops.remove)
	devices{settings, registry, firmwareDir, status, ops.Stats, ops.OpenKit}.routes(mux)
	protected := http.NewCrossOriginProtection().Handler(mux)
	want := sha256.Sum256([]byte(password))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		if password == "" {
			http.Error(w, "administration disabled", http.StatusForbidden)
			return
		}
		user, pass, ok := r.BasicAuth()
		got := sha256.Sum256([]byte(pass))
		if !ok || user != "admin" || subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="e-paper manager", charset="UTF-8"`)
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		protected.ServeHTTP(w, r)
	})
}

func writeAddress(w http.ResponseWriter, s *onboarding.Settings) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"address": s.Address()})
}

//go:embed index.html
var adminPage string
