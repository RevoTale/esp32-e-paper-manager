package onboarding

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/hostprovision"
	"github.com/RevoTale/esp32-e-paper-manager/internal/deviceidentity"
	"github.com/RevoTale/esp32-e-paper-manager/internal/managersetup"
)

func TestV03MigrationPreservesBothIdentitiesAndProducer(t *testing.T) {
	old, source, e, cert := legacyFixture(t)
	var err error
	dest := t.TempDir()
	migrate := func(addr string) error { return MigrateV03(dest, source, old, addr) }
	if migrate("different.example:443") == nil {
		t.Fatal("accepted a changed pin target")
	}
	target := filepath.Join(dest, "portable")
	if _, err = os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("partial migration", err)
	}
	mustSucceed(t, migrate("paper.example:443"))
	if err = migrate("paper.example:443"); err != nil {
		t.Fatal("idempotent retry", err)
	}
	assertMigrated(t, target, source, cert, e)
	mustSucceed(t, os.WriteFile(filepath.Join(source, "api-token"), bytes.Repeat([]byte{'u'}, 40), 0600))
	if migrate("paper.example:443") == nil {
		t.Fatal("destination token overwritten")
	}
}
func assertMigrated(t *testing.T, target, source string, cert []byte, e hostprovision.Enrollment) {
	t.Helper()
	s, err := OpenSettings(target, "wrong.example:443")
	mustSucceed(t, err)
	want, err := deviceidentity.Endpoint("paper.example:443", cert)
	mustSucceed(t, err)
	if got, err := s.PinnedEndpoint(); err != nil || got != want {
		t.Fatal("wrong pin", err)
	}
	r, err := OpenRegistry(target)
	mustSucceed(t, err)
	if got, err := r.DeviceKey(e.DeviceID); err != nil || got != e.DeviceKey {
		t.Fatal("wrong device identity", err)
	}
	if d, err := r.Device(e.DeviceID); err != nil || d.Timezone != e.Timezone {
		t.Fatal("wrong timezone", err)
	}
	checkImportedFiles(t, source, target)
}
func checkImportedFiles(t *testing.T, source, target string) {
	t.Helper()
	for _, name := range []string{"api-token", "tls.key", "tls.crt", "api/api-token", "api/tls.crt"} {
		before, err := os.ReadFile(filepath.Join(source, name))
		mustSucceed(t, err)
		after, err := os.ReadFile(filepath.Join(target, "credentials", name))
		if err != nil || !bytes.Equal(after, before) {
			t.Fatal("producer changed", name, err)
		}
	}
}

func legacyFixture(t *testing.T) (string, string, hostprovision.Enrollment, []byte) {
	t.Helper()
	old := t.TempDir()
	mustSucceed(t, os.Chmod(old, 0700))
	source := filepath.Join(old, "credentials")
	e := hostprovision.Enrollment{DeviceID: [16]byte{1}, DeviceKey: [32]byte{9}, Timezone: "Australia/Perth"}
	input := filepath.Join(old, "source.json")
	mustSucceed(t, hostprovision.SaveEnrollment(input, e))
	mustSucceed(t, managersetup.Run(managersetup.Config{Enrollment: input, Directory: source, UID: -1, GID: -1}))
	cert, key, err := deviceidentity.Certificate([]string{"paper.example"})
	mustSucceed(t, err)
	for name, data := range map[string][]byte{"device-tls.crt": cert, "device-tls.key": key} {
		mustSucceed(t, os.WriteFile(filepath.Join(old, name), data, 0600))
	}
	return old, source, e, cert
}

func TestMigrationRejectsDamagedSourceWithoutPublishing(t *testing.T) {
	for _, tc := range []struct {
		name, file string
		missing    bool
	}{
		{"lost enrollment", "credentials/device.json", true},
		{"lost certificate", "device-tls.crt", true},
		{"lost device TLS key", "device-tls.key", true},
		{"invalid device TLS key", "device-tls.key", false},
		{"invalid producer key", "credentials/tls.key", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old, source, _, _ := legacyFixture(t)
			path := filepath.Join(old, tc.file)
			if tc.missing {
				mustSucceed(t, os.Remove(path))
			} else {
				mustSucceed(t, os.WriteFile(path, []byte("invalid"), 0600))
			}
			dest := t.TempDir()
			if MigrateV03(dest, source, old, "paper.example:9757") == nil {
				t.Fatal("migrated unreadable source")
			}
			items, err := os.ReadDir(dest)
			if err != nil || len(items) != 0 {
				t.Fatal("failed migration left state", err)
			}
		})
	}
}
func TestMigrationRefusesPartialOrDifferentExistingManager(t *testing.T) {
	old, source, e, cert := legacyFixture(t)
	for _, tc := range []struct{ name, path string }{
		{"missing identity", "device-listener.json"},
		{"lost receiver", "devices/01000000000000000000000000000000.json"},
		{"missing producer", "credentials"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dest := t.TempDir()
			mustSucceed(t, MigrateV03(dest, source, old, "paper.example:443"))
			root := filepath.Join(dest, "portable")
			// Preserve the original so rollback can be verified.
			path := filepath.Join(root, tc.path)
			mustSucceed(t, os.Rename(path, path+".saved"))
			if MigrateV03(dest, source, old, "paper.example:443") == nil {
				t.Fatal("accepted damaged manager")
			}
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("modified an existing manager", err)
			}
			mustSucceed(t, os.Rename(path+".saved", path))
			assertMigrated(t, root, source, cert, e)
			if MigrateV03(dest, source, old, "paper.example:444") == nil {
				t.Fatal("changed existing endpoint")
			}
		})
	}
}
