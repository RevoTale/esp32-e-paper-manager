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
	old := t.TempDir()
	if err := os.Chmod(old, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(old, "credentials")
	e := hostprovision.Enrollment{DeviceID: [16]byte{1}, DeviceKey: [32]byte{9}, Timezone: "Australia/Perth"}
	input := filepath.Join(old, "source.json")
	if err := hostprovision.SaveEnrollment(input, e); err != nil {
		t.Fatal(err)
	}
	if err := managersetup.Run(managersetup.Config{Enrollment: input, Directory: source, UID: -1, GID: -1}); err != nil {
		t.Fatal(err)
	}
	cert, key, err := deviceidentity.Certificate([]string{"paper.example"})
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"device-tls.crt": cert, "device-tls.key": key} {
		if err := os.WriteFile(filepath.Join(old, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	dest := t.TempDir()
	migrate := func(addr string) error { return MigrateV03(dest, source, old, addr) }
	if migrate("different.example:443") == nil {
		t.Fatal("accepted a changed pin target")
	}
	target := filepath.Join(dest, "portable")
	if _, err = os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("partial migration", err)
	}
	if err = migrate("paper.example:443"); err != nil {
		t.Fatal(err)
	}
	if err = migrate("paper.example:443"); err != nil {
		t.Fatal("idempotent retry", err)
	}
	assertMigrated(t, target, source, cert, e)
	if err = os.WriteFile(filepath.Join(source, "api-token"), bytes.Repeat([]byte{'u'}, 40), 0600); err != nil {
		t.Fatal(err)
	}
	if migrate("paper.example:443") == nil {
		t.Fatal("destination token overwritten")
	}
}
func assertMigrated(t *testing.T, target, source string, cert []byte, e hostprovision.Enrollment) {
	t.Helper()
	s, err := OpenSettings(target, "wrong.example:443")
	if err != nil {
		t.Fatal(err)
	}
	want, err := deviceidentity.Endpoint("paper.example:443", cert)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.PinnedEndpoint(); err != nil || got != want {
		t.Fatal("wrong pin", err)
	}
	r, err := OpenRegistry(target)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := r.DeviceKey(e.DeviceID); err != nil || got != e.DeviceKey {
		t.Fatal("wrong device identity", err)
	}
	if d, err := r.Device(e.DeviceID); err != nil || d.Timezone != e.Timezone {
		t.Fatal("wrong timezone", err)
	}
	for _, name := range []string{"api-token", "tls.key", "tls.crt", "api/api-token", "api/tls.crt"} {
		before, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		after, err := os.ReadFile(filepath.Join(target, "credentials", name))
		if err != nil || !bytes.Equal(after, before) {
			t.Fatal("producer changed", name, err)
		}
	}
}
