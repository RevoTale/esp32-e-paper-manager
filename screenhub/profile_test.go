package screenhub

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/display"
	"github.com/RevoTale/esp32-e-paper-manager/refreshpolicy"
	"github.com/RevoTale/esp32-e-paper-manager/screenclient"
	"github.com/RevoTale/esp32-e-paper-manager/screendelivery"
	"github.com/RevoTale/esp32-e-paper-manager/screenlink"
	"github.com/RevoTale/esp32-e-paper-manager/screenwire"
)

func TestNegotiatedProfileReadyWithFullOnlyPeer(t *testing.T) {
	f := deviceTest(t, 3)
	f.hub.config.Size = display.Size{Width: 8, Height: 1}
	f.hub.config.AcceptProfile = func(caps screenwire.Capabilities) (bool, error) {
		checkProfileTestCaps(t, caps)
		return true, nil
	}
	configureFullOnlyNegotiatedProfile(t, f)
	done := f.offer(t, 0)
	if _, err := f.hub.WaitReady(context.Background()); err != nil {
		t.Fatal(err)
	}
	geometry, ok := f.hub.PanelGeometry()
	if !ok || geometry.Partial || geometry.Size != (display.Size{Width: 17, Height: 9}) {
		t.Fatal(geometry, ok)
	}
	if err := f.hub.SendRegion(t.Context(), screendelivery.RegionPlan{}, refreshpolicy.Options{}); !errors.Is(err, screenclient.ErrUnsupportedRefresh) {
		t.Fatal(err)
	}
	_ = f.hub.Close()
	awaitPeer(t, done)
}

func TestNegotiatedProfileRejectsIdentityAndRespectsRegionFeature(t *testing.T) {
	h, err := New(testConfig())
	if err != nil {
		t.Fatal(err)
	}
	h.config.AcceptProfile = func(screenwire.Capabilities) (bool, error) {
		return true, nil
	}
	caps := screenwire.Capabilities{Features: screenwire.FeatureRegion}
	if err := h.acceptProfile(caps); !errors.Is(err, ErrProfile) {
		t.Fatal("allowed unmatching identity", err)
	}
	caps.DeviceID = h.config.ID
	h.cadence.PartialPolicy.Normal = time.Second
	if err := h.acceptProfile(caps); err != nil || !h.dynamicPartial {
		t.Fatal("compatible region profile disabled", err)
	}
	if !h.rejectedProfile(ErrProfile) || !h.rejectedProfile(screenclient.ErrUnsupportedRefresh) || h.rejectedProfile(context.Canceled) {
		t.Fatal("profile rejection classification")
	}
}

func checkProfileTestCaps(t *testing.T, caps screenwire.Capabilities) {
	t.Helper()
	if caps.Width != 17 || caps.Height != 9 || caps.DeviceID != testConfig().ID {
		t.Fatal(caps)
	}
}

func configureFullOnlyNegotiatedProfile(t *testing.T, f *deviceFixture) {
	t.Helper()
	policy := refreshpolicy.Policy{Normal: time.Second, Urgent: time.Second}
	if err := f.hub.ConfigureRefresh(policy); err != nil {
		t.Fatal(err)
	}
	if err := f.hub.ConfigurePartial(policy); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.hub.PanelGeometry(); ok {
		t.Fatal("geometry available before authenticated hello")
	}
	config := testConfig()
	caps := screenwire.Capabilities{Width: 17, Height: 9, Stride: 3, MaxChunk: 10, Passes: 2,
		Format: screenwire.Mono1, Features: screenwire.RawFull | screenwire.FeatureRefreshPolicy,
		Profile: 1, ProfileVersion: 1, MinimumFullMS: 1000, DeviceID: config.ID}
	var err error
	f.device, err = screenlink.New(caps, [16]byte{3}, f.sink, time.Second, time.Minute, nil)
	if err != nil {
		t.Fatal(err)
	}
}
