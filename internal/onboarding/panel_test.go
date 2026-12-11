package onboarding

import (
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

func TestPanelProfilePersistsAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	registry, err := OpenRegistry(dir)
	mustSucceed(t, err)
	device := pendingTestDisplay(t, registry)
	key := [32]byte{7}
	mustSucceed(t, registry.Redeem(device.ID, device.Code, key))
	checkPanelProfile(t, registry, device.ID, 0)

	mustSucceed(t, registry.SetPanelProfile(device.ID, 8))
	reopened, err := OpenRegistry(dir)
	mustSucceed(t, err)
	checkPanelProfile(t, reopened, device.ID, 8)
	mustSucceed(t, reopened.SetPanelProfile(device.ID, 8))

	mustSucceed(t, reopened.SetPanelProfile(device.ID, 24))
	checkPanelProfile(t, registry, device.ID, 24)
	got, err := reopened.DeviceKey(device.ID)
	if err != nil || got != key {
		t.Fatal("panel update changed enrollment", err)
	}
}

func TestPanelProfileRejectsInvalidIdentityAndProfile(t *testing.T) {
	registry, err := OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	pending := pendingTestDisplay(t, registry)
	checkPanelProfileRejected(t, registry, [16]byte{}, 8)
	checkPanelProfileRejected(t, registry, pending.ID, 8)
	checkPanelProfile(t, registry, pending.ID, 0)
	mustSucceed(t, registry.Redeem(pending.ID, pending.Code, [32]byte{7}))
	checkPanelProfileRejected(t, registry, pending.ID, 0)
	mustSucceed(t, registry.Delete(pending.ID))
	checkPanelProfileRejected(t, registry, pending.ID, 8)
}

func checkPanelProfileRejected(t *testing.T, registry *Registry, id [16]byte, profile uint32) {
	t.Helper()
	if err := registry.SetPanelProfile(id, profile); !errors.Is(err, ErrEnrollment) {
		t.Fatalf("expected enrollment error, got %v", err)
	}
}

func checkPanelProfile(t *testing.T, registry *Registry, id [16]byte, want uint32) {
	t.Helper()
	device, err := registry.Device(id)
	mustSucceed(t, err)
	if device.PanelProfile != want {
		t.Fatalf("profile = %d, want %d", device.PanelProfile, want)
	}
}

func TestPanelProfileStorageFailurePreservesValue(t *testing.T) {
	if dir := os.Getenv("EPAPER_PANEL_TEST_REGISTRY"); dir != "" {
		checkReadOnlyPanelProfile(t, dir)
		return
	}
	// The Dev Container runs tests as root. Use a normal effective UID for
	// the permission check so the test exercises real storage failure there.
	dir, err := os.MkdirTemp("", "epaper-panel-test-")
	mustSucceed(t, err)
	t.Cleanup(func() { mustSucceed(t, os.RemoveAll(dir)) })
	registry, err := OpenRegistry(dir)
	mustSucceed(t, err)
	device := pendingTestDisplay(t, registry)
	mustSucceed(t, registry.Redeem(device.ID, device.Code, [32]byte{7}))
	mustSucceed(t, registry.SetPanelProfile(device.ID, 8))

	t.Setenv("EPAPER_PANEL_TEST_ID", hex.EncodeToString(device.ID[:]))
	if os.Geteuid() == 0 {
		checkPanelProfileAsUnprivileged(t, registry, dir, device.ID)
	} else {
		mustSucceed(t, os.Chmod(registry.dir, 0500))
		t.Cleanup(func() { mustSucceed(t, os.Chmod(registry.dir, 0700)) })
		checkReadOnlyPanelProfile(t, dir)
	}
	checkPanelProfile(t, registry, device.ID, 8)
}

func checkReadOnlyPanelProfile(t *testing.T, dir string) {
	t.Helper()
	var id [16]byte
	_, err := hex.Decode(id[:], []byte(os.Getenv("EPAPER_PANEL_TEST_ID")))
	mustSucceed(t, err)
	registry, err := OpenRegistry(dir)
	mustSucceed(t, err)
	checkPanelProfile(t, registry, id, 8)
	mustSucceed(t, registry.SetPanelProfile(id, 8))
	if err := registry.SetPanelProfile(id, 24); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected write permission error, got %v", err)
	}
	checkPanelProfile(t, registry, id, 8)
}

func checkPanelProfileAsUnprivileged(t *testing.T, registry *Registry, dir string, id [16]byte) {
	t.Helper()
	const unprivileged = 65534
	mustSucceed(t, os.Chown(dir, unprivileged, unprivileged))
	mustSucceed(t, os.Chown(registry.dir, unprivileged, unprivileged))
	mustSucceed(t, os.Chown(registry.path(id), unprivileged, unprivileged))
	mustSucceed(t, os.Chmod(registry.dir, 0500))
	exe, err := os.Executable()
	mustSucceed(t, err)
	// Go may create the test binary inside a root-only cache. Put this copy
	// beside the registry before dropping privileges.
	data, err := os.ReadFile(exe)
	mustSucceed(t, err)
	binary := dir + "/panel-test"
	mustSucceed(t, os.WriteFile(binary, data, 0755))
	cmd := exec.CommandContext(t.Context(), binary, "-test.run=^TestPanelProfileStorageFailurePreservesValue$")
	cmd.Env = append(os.Environ(), "EPAPER_PANEL_TEST_REGISTRY="+dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: unprivileged, Gid: unprivileged}}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("unprivileged registry check: %v\n%s", err, output)
	}
}
