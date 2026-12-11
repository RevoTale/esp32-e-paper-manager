package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/display"
	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
	"github.com/RevoTale/esp32-e-paper-manager/internal/panelcatalog"
	"github.com/RevoTale/esp32-e-paper-manager/screenhub"
	"github.com/RevoTale/esp32-e-paper-manager/screenwire"
)

func TestPortableProfileValidationAndRecall(t *testing.T) {
	dir := t.TempDir()
	reg, err := onboarding.OpenRegistry(dir)
	mustSucceed(t, err)
	_, b, err := reg.Issue("narrow", "tls://paper.example:9757#"+strings.Repeat("a", 64))
	mustSucceed(t, err)
	f := portableFleet{reg: reg}
	panel, ok := panelcatalog.Lookup(8)
	if !ok {
		t.Fatal("catalog missing narrow panel")
	}
	caps := screenwire.Capabilities{Profile: panel.ID, ProfileVersion: panel.Version,
		Width: uint16(panel.Width), Height: uint16(panel.Height), Passes: uint8(panel.Passes), MinimumFullMS: panel.MinimumFullMS}
	if _, err = f.acceptPanel(b.ID, caps); !errors.Is(err, screenhub.ErrProfile) {
		t.Fatal("pending enrollment accepted profile", err)
	}
	mustSucceed(t, reg.Redeem(b.ID, b.Code, [32]byte{1}))
	checkUnsupportedPanelCaps(t, &f, b.ID, caps)
	for range 2 {
		if partial, err := f.acceptPanel(b.ID, caps); err != nil || partial {
			t.Fatal("full-only panel profile", partial, err)
		}
	}
	reopened, err := onboarding.OpenRegistry(dir)
	mustSucceed(t, err)
	device, err := reopened.Device(b.ID)
	mustSucceed(t, err)
	fallback := display.Size{Width: 800, Height: 480}
	if device.PanelProfile != panel.ID {
		t.Fatal("offline profile not recovered", device)
	}
	if portablePanelSize(fallback, 0) != fallback {
		t.Fatal("legacy record lost configured fallback")
	}
	if got := portablePanelSize(fallback, device.PanelProfile); got != (display.Size{Width: panel.Width, Height: panel.Height}) {
		t.Fatal("offline display used wrong geometry", got)
	}
}

func checkUnsupportedPanelCaps(t *testing.T, f *portableFleet, id [16]byte, caps screenwire.Capabilities) {
	t.Helper()
	for _, change := range []func(*screenwire.Capabilities){
		func(c *screenwire.Capabilities) { c.Profile = 65535 },
		func(c *screenwire.Capabilities) { c.Width++ },
		func(c *screenwire.Capabilities) { c.Height++ },
		func(c *screenwire.Capabilities) { c.ProfileVersion++ },
		func(c *screenwire.Capabilities) { c.Passes++ },
		func(c *screenwire.Capabilities) { c.MinimumFullMS-- },
	} {
		bad := caps
		change(&bad)
		if _, err := f.acceptPanel(id, bad); !errors.Is(err, screenhub.ErrProfile) {
			t.Fatal("unsupported profile accepted", bad, err)
		}
	}
}
