// Package onboarding owns the manager's portable display enrollment state.
package onboarding

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"

	"github.com/RevoTale/esp32-e-paper-manager/hostprovision"
	"github.com/RevoTale/esp32-e-paper-manager/internal/deviceidentity"
	"github.com/RevoTale/esp32-e-paper-manager/provision"
)

// Settings owns one manager's device endpoint and pinned TLS identity.
// A single manager process owns the volume. Readers see a complete generation.
type Settings struct {
	mu    sync.RWMutex
	path  string
	value identityRecord
}

type identityRecord struct {
	Address     string
	Certificate []byte
	Key         []byte
}

func OpenSettings(directory, initialAddress string) (*Settings, error) {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	s := &Settings{path: filepath.Join(directory, "device-listener.json")}
	_, err := os.Lstat(s.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if initialAddress != "" {
			err = s.SetAddress(initialAddress)
			return s, err
		}
	case err == nil:
		if err := s.load(); err != nil {
			return nil, err
		}
	default:
		return nil, err
	}
	return s, nil
}

func (s *Settings) load() error {
	raw, err := hostprovision.ReadPrivateFile(s.path, 4096)
	if err != nil {
		return err
	}
	defer clear(raw)
	if err := json.Unmarshal(raw, &s.value); err != nil {
		return err
	}
	if _, err := tls.X509KeyPair(s.value.Certificate, s.value.Key); err != nil {
		return err
	}
	_, err = deviceidentity.Endpoint(s.value.Address, s.value.Certificate)
	return err
}

func (s *Settings) Address() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value.Address
}

// SetAddress keeps existing pins valid. A certificate for a different host
// requires explicit trust migration, never an implicit identity replacement.
func (s *Settings) SetAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil || !provision.ValidESP32Endpoint("tcp://"+address) {
		return errors.New("expected a DNS name or IPv4 address with a port")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.value.Address == address {
		return nil
	}
	next := s.value
	if len(next.Certificate) == 0 {
		next.Certificate, next.Key, err = deviceidentity.Certificate([]string{host})
		if err != nil {
			return err
		}
	}
	if _, err = deviceidentity.Endpoint(address, next.Certificate); err != nil {
		return err
	}
	next.Address = address
	if err = saveRecord(s.path, next); err != nil {
		return err
	}
	s.value = next
	return nil
}

// TLSCertificate can be installed as tls.Config.GetCertificate before the operator sets an address.
func (s *Settings) TLSCertificate(_ *tls.ClientHelloInfo) (*tls.Certificate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.value.Address == "" {
		return nil, errors.New("device endpoint is not configured")
	}
	pair, err := tls.X509KeyPair(s.value.Certificate, s.value.Key)
	return &pair, err
}

func (s *Settings) PinnedEndpoint() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return deviceidentity.Endpoint(s.value.Address, s.value.Certificate)
}

func saveRecord(path string, record any) error {
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	f, err := os.CreateTemp(dir.Name(), ".pending-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err = json.NewEncoder(f).Encode(record); err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	return dir.Sync()
}
