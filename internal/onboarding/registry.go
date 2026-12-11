package onboarding

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/RevoTale/esp32-e-paper-manager/hostprovision"
)

var ErrEnrollment = errors.New("enrollment unavailable")

// Registry serializes issue and redeem operations for a single manager volume.
// Each atomic record transitions from a pending bootstrap to a durable device key.
type Registry struct {
	mu  sync.Mutex
	dir string
	now func() time.Time
}
type Device struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Enrolled     bool   `json:"enrolled"`
	Timezone     string `json:"timezone,omitempty"`
	PanelProfile uint32 `json:"panel_profile,omitempty"`
}
type deviceRecord struct {
	Device  Device
	Pending *bootstrap.Record `json:",omitempty"`
	Expires time.Time
	Key     [32]byte
}

func OpenRegistry(directory string) (*Registry, error) {
	path := filepath.Join(directory, "devices")
	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	return &Registry{dir: path, now: time.Now}, nil
}

func (r *Registry) Issue(name, endpoint string) (Device, bootstrap.Record, error) {
	if strings.TrimSpace(name) == "" || len(name) > 80 || !utf8.ValidString(name) || strings.ContainsAny(name, "\x00\r\n") {
		return Device{}, bootstrap.Record{}, errors.New("invalid display name")
	}
	b := bootstrap.Record{Endpoint: endpoint}
	for _, dst := range [][]byte{b.ID[:], b.Code[:], b.SetupPassword[:]} {
		if _, err := rand.Read(dst); err != nil {
			return Device{}, bootstrap.Record{}, err
		}
	}
	if _, err := b.MarshalBinary(); err != nil {
		return Device{}, bootstrap.Record{}, err
	}
	d := Device{ID: hex.EncodeToString(b.ID[:]), Name: name}
	r.mu.Lock()
	defer r.mu.Unlock()
	path := r.path(b.ID)
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return Device{}, bootstrap.Record{}, ErrEnrollment
	}
	record := deviceRecord{Device: d, Pending: &b, Expires: r.now().Add(24 * time.Hour)}
	if err := saveRecord(path, record); err != nil {
		return Device{}, bootstrap.Record{}, err
	}
	return d, b, nil
}

func (r *Registry) path(id [16]byte) string {
	return filepath.Join(r.dir, hex.EncodeToString(id[:])+".json")
}

func (r *Registry) read(id [16]byte) (deviceRecord, error) {
	var record deviceRecord
	raw, err := hostprovision.ReadPrivateFile(r.path(id), 4096)
	if err != nil {
		return record, ErrEnrollment
	}
	defer clear(raw)
	if err = json.Unmarshal(raw, &record); err != nil || record.Device.ID != hex.EncodeToString(id[:]) {
		return deviceRecord{}, ErrEnrollment
	}
	return record, nil
}

func (r *Registry) Pending(id [16]byte) (bootstrap.Record, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, err := r.read(id)
	if err != nil || record.Pending == nil {
		return bootstrap.Record{}, ErrEnrollment
	}
	if !r.now().Before(record.Expires) {
		return bootstrap.Record{}, fmt.Errorf("setup kit expired: %w", ErrEnrollment)
	}
	return *record.Pending, nil
}

// Redeem runs only after server-authenticated TLS. The receiver persists its
// fresh key before requesting redemption, so a lost reply can be recovered by
// authenticating with that key. A second redemption always fails.
func (r *Registry) Redeem(id [16]byte, code, key [32]byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, err := r.read(id)
	if err != nil || record.Pending == nil || !r.now().Before(record.Expires) || key == ([32]byte{}) ||
		subtle.ConstantTimeCompare(record.Pending.Code[:], code[:]) != 1 {
		return ErrEnrollment
	}
	record.Pending = nil
	record.Expires = time.Time{}
	record.Device.Enrolled = true
	record.Key = key
	return saveRecord(r.path(id), record)
}

func (r *Registry) DeviceKey(id [16]byte) ([32]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, err := r.read(id)
	if err != nil || !record.Device.Enrolled || record.Key == ([32]byte{}) {
		return [32]byte{}, ErrEnrollment
	}
	return record.Key, nil
}

func (r *Registry) Device(id [16]byte) (Device, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, err := r.read(id)
	return record.Device, err
}

// OnlyEnrolled resolves the legacy single-screen API without guessing a target.
func (r *Registry) OnlyEnrolled() ([16]byte, error) {
	displays, err := r.List()
	var id [16]byte
	if err != nil {
		return id, err
	}
	found := false
	for _, d := range displays {
		if !d.Enrolled {
			continue
		}
		if found {
			return id, ErrEnrollment
		}
		found = true
		if _, err = hex.Decode(id[:], []byte(d.ID)); err != nil {
			return id, err
		}
	}
	if !found {
		return id, ErrEnrollment
	}
	return id, nil
}

// List returns only public display metadata in a stable order.
func (r *Registry) List() ([]Device, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}
	out := make([]Device, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		var id [16]byte
		if len(name) != 37 {
			return nil, ErrEnrollment
		}
		if _, err := hex.Decode(id[:], []byte(name[:32])); err != nil {
			return nil, err
		}
		record, err := r.read(id)
		if err != nil {
			return nil, err
		}
		out = append(out, record.Device)
	}
	return out, nil
}

// Delete permanently revokes both a pending bootstrap and an enrolled key.
func (r *Registry) Delete(id [16]byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return os.Remove(r.path(id))
}
