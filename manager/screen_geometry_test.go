package manager

import (
	"context"
	"errors"
	"image"
	"testing"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/display"
	"github.com/RevoTale/esp32-e-paper-manager/refreshpolicy"
	"github.com/RevoTale/esp32-e-paper-manager/renderbatch"
	"github.com/RevoTale/esp32-e-paper-manager/renderdiag"
	"github.com/RevoTale/esp32-e-paper-manager/screendelivery"
)

type geometrySender struct {
	*recoveringSender
	geometry screendelivery.PanelGeometry
}

func (s *geometrySender) PanelGeometry() (screendelivery.PanelGeometry, bool) {
	return s.geometry, s.geometry.ID != 0
}

func TestNewPanelRendersLastDashboardAtNewGeometry(t *testing.T) {
	s, clock := cycleFixture(t, renderbatch.Policy{})
	submitCycle(t, s, clock, "latest dashboard")
	confirmCycle(t, s, nextCycle(t, s, clock))
	submitCycle(t, s, clock, "new dashboard")
	pending := nextCycle(t, s, clock)
	sender := &geometrySender{geometry: screendelivery.PanelGeometry{ID: 2, Version: 1,
		Size: display.Size{Width: 104, Height: 80}}}
	recovery := screenRecovery{pump: &ScreenPump{screen: s}, transport: sender, pending: pending, unsent: true}
	if err := recovery.updateGeometry(); err != nil {
		t.Fatal(err)
	}
	checkSwitchedPanelStatus(t, s.Status())
	s.cycles.renderer = reservedRenderer{render: func(ctx context.Context, size display.Size, markup []byte, area image.Rectangle) (display.Frame, []renderdiag.Warning, error) {
		if string(markup) != "new dashboard" || area.Dx() != 78 {
			t.Fatal("changed scene or missed compact stamp", string(markup), area)
		}
		return (reservedRenderer{}).RenderReserved(ctx, size, markup, area)
	}}
	delivery := nextCycle(t, s, clock)
	checkSwitchedPanelDelivery(t, delivery, pending, sender.geometry.Size)
	confirmCycle(t, s, delivery)
	if err := recovery.updateGeometry(); err != nil || nextCycle(t, s, clock).Revision != 0 {
		t.Fatal("unchanged profile triggered work", err)
	}
}

func TestGeometryRefusesInvalidSizeAndActiveLease(t *testing.T) {
	s, clock := cycleFixture(t, renderbatch.Policy{})
	if err := s.reconfigurePanel(display.Size{}, false); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if err := s.reconfigurePanel(display.Size{Width: 8, Height: 8}, false); !errors.Is(err, display.ErrFrameGeometry) {
		t.Fatal(err)
	}
	submitCycle(t, s, clock, "dashboard")
	d := nextCycle(t, s, clock)
	if err := s.reconfigurePanel(s.size, false); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	confirmCycle(t, s, d)
}

func TestNegotiatedPanelEnablesOnlyCompatiblePartials(t *testing.T) {
	s, _ := cycleFixture(t, renderbatch.Policy{})
	s.cycles.negotiatedPanel = true
	s.partialEnabled = true
	s.cycles.partialOptions = &ScreenPartialOptions{Rules: screendelivery.RegionRules{MinWidth: 16, MinHeight: 2, MaxBytes: 64}}
	if s.acceptsPartial() {
		t.Fatal("partial allowed before negotiation")
	}
	if err := s.reconfigurePanel(display.Size{Width: 129, Height: 100}, true); !errors.Is(err, screendelivery.ErrRegionInput) {
		t.Fatal(err)
	}
	if err := s.reconfigurePanel(s.size, true); err != nil || !s.acceptsPartial() {
		t.Fatal("partial-capable panel disabled", err)
	}
	if err := s.reconfigurePanel(s.size, false); err != nil || s.acceptsPartial() {
		t.Fatal("full-only panel enabled partial", err)
	}
	s.cycles.resync = false
	if _, err := s.submitOptionsAt(0, []byte("scene"), func() time.Duration { return 0 }, refreshpolicy.Options{Mode: refreshpolicy.Partial}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenderNext(t.Context(), 0, true); !errors.Is(err, ErrPartialUnavailable) {
		t.Fatal("explicit partial silently fell back to full", err)
	}
}

func checkSwitchedPanelStatus(t *testing.T, status ScreenStatus) {
	t.Helper()
	if status.Current != 2 || status.Delivered != 1 || status.Confirmed != 0 ||
		status.InFlight != 0 || status.FullRefresh != nil || status.RefreshTrusted {
		t.Fatal(status)
	}
}

func checkSwitchedPanelDelivery(t *testing.T, delivery, previous ScreenDelivery, size display.Size) {
	t.Helper()
	if delivery.Frame.Size() != size || delivery.Revision != 2 ||
		delivery.Cycle <= previous.Cycle || delivery.Options.Mode != refreshpolicy.Full {
		t.Fatal(delivery)
	}
}

func TestGeometryNegotiationKeepsExistingStateOnInvalidProfile(t *testing.T) {
	screen, clock := cycleFixture(t, renderbatch.Policy{})
	submitCycle(t, screen, clock, "dashboard")
	confirmCycle(t, screen, nextCycle(t, screen, clock))
	initial := screendelivery.PanelGeometry{ID: 1, Version: 1, Size: screen.size}
	sender := &geometrySender{}
	r := screenRecovery{pump: &ScreenPump{screen: screen}, transport: sender, profile: initial}
	if err := r.updateGeometry(); err != nil {
		t.Fatal("missing negotiated geometry changed the screen", err)
	}
	sender.geometry = screendelivery.PanelGeometry{ID: 2, Version: 1}
	if err := r.updateGeometry(); !errors.Is(err, ErrConfiguration) {
		t.Fatal("invalid geometry accepted", err)
	}
	status := screen.Status()
	if r.profile != initial || screen.size != initial.Size || status.Confirmed != 1 || !status.RefreshTrusted {
		t.Fatal("invalid profile changed active state", r.profile, screen.size, status)
	}
}

func TestGeometryNegotiationRefusesStaleDeliveryLease(t *testing.T) {
	screen, clock := cycleFixture(t, renderbatch.Policy{})
	submitCycle(t, screen, clock, "dashboard")
	delivery := nextCycle(t, screen, clock)
	sender := &geometrySender{geometry: screendelivery.PanelGeometry{ID: 2, Version: 1,
		Size: display.Size{Width: 104, Height: 80}}}
	stale := delivery
	stale.Cycle++
	r := screenRecovery{pump: &ScreenPump{screen: screen}, transport: sender, pending: stale, unsent: true}
	if err := r.updateGeometry(); !errors.Is(err, ErrConflict) {
		t.Fatal("invalid lease was accepted", err)
	}
	if r.profile.ID != 0 || screen.Status().InFlightCycle != delivery.Cycle {
		t.Fatal("invalid lease replaced active geometry", r.profile, screen.Status())
	}
	confirmCycle(t, screen, delivery)
}
