package onboarding

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPersistSettings(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenSettings(dir, "")
	if err != nil || s.Address() != "" {
		t.Fatal(err)
	}
	if _, err = s.TLSCertificate(nil); err == nil {
		t.Fatal("unexpected identity")
	}
	for _, address := range []string{"localhost", "tcp://paper:9757", "paper:0", "[::1]:123"} {
		if s.SetAddress(address) == nil {
			t.Fatal(address)
		}
	}
	mustSucceed(t, s.SetAddress("paper.example:9757"))
	pin, err := s.PinnedEndpoint()
	mustSucceed(t, err)
	checkRestoredEndpoint(t, dir, pin)
}
func checkRestoredEndpoint(t *testing.T, dir, pin string) {
	t.Helper()
	next, err := OpenSettings(dir, "unused.example:443")
	mustSucceed(t, err)
	restored, err := next.PinnedEndpoint()
	if err != nil || restored != pin {
		t.Fatal("identity not restored", err)
	}
	if next.SetAddress(next.Address()) != nil || next.SetAddress("another.example:443") == nil {
		t.Fatal("unexpected endpoint change")
	}
	mustSucceed(t, next.SetAddress("paper.example:443"))
	updated, err := next.PinnedEndpoint()
	if err != nil || updated != strings.Replace(pin, ":9757#", ":443#", 1) {
		t.Fatal("pin changed", err)
	}
	if _, err = next.TLSCertificate(nil); err != nil {
		t.Fatal(err)
	}
}

func TestFailClosedOnDamagedSettings(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenSettings(dir, "192.0.2.1:443")
	if err != nil || s.Address() != "192.0.2.1:443" {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "device-listener.json")
	for _, content := range []string{"invalid", "{}"} {
		mustSucceed(t, os.WriteFile(path, []byte(content), 0600))
		if _, err = OpenSettings(dir, "paper.example:443"); err == nil {
			t.Fatal("replaced damaged settings")
		}
	}
	mustSucceed(t, os.Chmod(path, 0644))
	if _, err = OpenSettings(dir, ""); err == nil {
		t.Fatal("read unsafe settings")
	}
	if _, err = OpenSettings(filepath.Join(path, "bad"), ""); err == nil {
		t.Fatal("bad directory")
	}
}

func TestFailedSettingsWritePreservesPublishedIdentity(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenSettings(dir, "paper.example:443")
	mustSucceed(t, err)
	pin, err := s.PinnedEndpoint()
	mustSucceed(t, err)
	// Simulate a volume disappearing between the first start and an edit.
	mustSucceed(t, os.Rename(dir, dir+".offline"))
	defer func() { mustSucceed(t, os.Rename(dir+".offline", dir)) }()
	if s.SetAddress("paper.example:9757") == nil {
		t.Fatal("reported success while storage offline")
	}
	got, err := s.PinnedEndpoint()
	if err != nil || got != pin {
		t.Fatal("published undurable address", err)
	}
}
func TestFailedRecordReplacementRemovesPrivateTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "occupied")
	mustSucceed(t, os.Mkdir(target, 0700))
	if saveRecord(target, identityRecord{}) == nil {
		t.Fatal("replaced existing directory")
	}
	if saveRecord(filepath.Join(dir, "record"), make(chan struct{})) == nil {
		t.Fatal("invalid record saved")
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "occupied" {
		t.Fatal("private temporary record retained", err)
	}
}
