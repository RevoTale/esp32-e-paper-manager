package managersetup

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestImportProducerCredentialsDoesNotCopyDeviceKey(t *testing.T) {
	c := fixture(t)
	if err := Run(c); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "producer")
	for range 2 {
		if err := ImportAPI(c.Directory, dest); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "device.json")); !os.IsNotExist(err) {
		t.Fatal("device enrollment in producer state", err)
	}
	for _, name := range []string{"api-token", "tls.crt", "tls.key", "api/api-token", "api/tls.crt"} {
		before, err := os.ReadFile(filepath.Join(c.Directory, name))
		if err != nil {
			t.Fatal(err)
		}
		after, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal(name, err)
		}
	}
}
func TestImportRefusesConflictingOrIncompleteDestination(t *testing.T) {
	c := fixture(t)
	if err := Run(c); err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(t.TempDir(), "existing")
	if err := ImportAPI(c.Directory, d); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "api-token"), bytes.Repeat([]byte{'x'}, 64), 0600); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{c.Directory, d}, {c.Directory, filepath.Join(d, "absent", "child")}, {filepath.Join(d, "missing"), d}} {
		if ImportAPI(pair[0], pair[1]) == nil {
			t.Fatal("accepted conflicting import")
		}
	}
	if err := os.Remove(filepath.Join(d, "api", "tls.crt")); err != nil {
		t.Fatal(err)
	}
	if ImportAPI(c.Directory, d) == nil {
		t.Fatal("repaired incomplete producer")
	}
}
