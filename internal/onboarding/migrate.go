package onboarding

import (
	"bytes"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"github.com/RevoTale/esp32-e-paper-manager/hostprovision"
	"github.com/RevoTale/esp32-e-paper-manager/internal/deviceidentity"
	"github.com/RevoTale/esp32-e-paper-manager/internal/managersetup"
)

// MigrateV03 publishes a complete private state directory in one rename.
// A failed import never makes partial state visible to serve.
func MigrateV03(data, source, mobile, address string) error {
	if data == "" || source == "" || mobile == "" || address == "" {
		return errors.New("migration requires data, legacy credentials, mobile identity and endpoint")
	}
	enrollment, err := hostprovision.LoadEnrollment(filepath.Join(source, "device.json"))
	if err != nil {
		return err
	}
	defer clear(enrollment.DeviceKey[:])
	identity, err := legacyIdentity(mobile, address)
	if err != nil {
		return err
	}
	defer clear(identity.Key)
	dest := filepath.Join(data, "portable")
	if _, err = os.Lstat(dest); err == nil {
		return checkMigration(dest, source, enrollment, identity)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return publishMigration(data, dest, source, enrollment, identity)
}

func publishMigration(data, dest, source string, enrollment hostprovision.Enrollment, identity identityRecord) error {
	stage, err := os.MkdirTemp(data, ".migration-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	if err = managersetup.ImportAPI(source, filepath.Join(stage, "credentials")); err != nil {
		return err
	}
	if err = saveRecord(filepath.Join(stage, "device-listener.json"), identity); err != nil {
		return err
	}
	r, err := OpenRegistry(stage)
	if err != nil {
		return err
	}
	record := deviceRecord{Device: Device{ID: hex.EncodeToString(enrollment.DeviceID[:]), Name: "Migrated display", Timezone: enrollment.Timezone, Enrolled: true}, Key: enrollment.DeviceKey}
	if err = saveRecord(r.path(enrollment.DeviceID), record); err != nil {
		return err
	}
	if err = os.Rename(stage, dest); err != nil {
		return err
	}
	parent, err := os.Open(data)
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	return parent.Sync()
}

func legacyIdentity(mobile, address string) (identityRecord, error) {
	var out identityRecord
	cert, err := hostprovision.ReadPrivateFile(filepath.Join(mobile, "device-tls.crt"), 4096)
	if err != nil {
		return out, err
	}
	key, err := hostprovision.ReadPrivateFile(filepath.Join(mobile, "device-tls.key"), 4096)
	if err != nil {
		return out, err
	}
	if _, err = tls.X509KeyPair(cert, key); err != nil {
		clear(key)
		return out, err
	}
	if _, err = deviceidentity.Endpoint(address, cert); err != nil {
		clear(key)
		return out, err
	}
	return identityRecord{Address: address, Certificate: cert, Key: key}, nil
}

func checkMigration(dest, source string, e hostprovision.Enrollment, want identityRecord) error {
	s := Settings{path: filepath.Join(dest, "device-listener.json")}
	if err := s.load(); err != nil {
		return err
	}
	if s.value.Address != want.Address || !bytes.Equal(s.value.Certificate, want.Certificate) || !bytes.Equal(s.value.Key, want.Key) {
		return errors.New("existing manager identity differs; destination preserved")
	}
	r := Registry{dir: filepath.Join(dest, "devices")}
	record, err := r.read(e.DeviceID)
	if err != nil || !record.Device.Enrolled || record.Key != e.DeviceKey || record.Device.Timezone != e.Timezone {
		return ErrEnrollment
	}
	if _, err = os.Lstat(filepath.Join(dest, "credentials")); err != nil {
		return err
	}
	return managersetup.ImportAPI(source, filepath.Join(dest, "credentials"))
}
