package manager

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/refreshpolicy"
	"github.com/RevoTale/esp32-e-paper-manager/screendelivery"
)

func TestProvenUnstartedCooldownRetainsExplicitPartial(t *testing.T) {
	s, c := partialFixture(t)
	submitCycle(t, s, c, "A")
	confirmCycle(t, s, nextCycle(t, s, c))
	proof := *s.Status().FullRefresh
	var modes []refreshpolicy.Mode
	p := dispatchPump(t, s, c, &dispatchSender{onSend: func(mode refreshpolicy.Mode) error {
		modes = append(modes, mode)
		if len(modes) == 1 {
			return screendelivery.Deferred{Delay: 5 * time.Second, Unstarted: true}
		}
		return nil
	}})
	r := screenRecovery{pump: p}
	r.completed()
	c.advance(2 * time.Second)
	if _, err := s.submitOptionsAt(s.Status().Current, []byte("B"), s.elapsed, refreshpolicy.Options{Mode: refreshpolicy.Partial}); err != nil {
		t.Fatal(err)
	}
	if err := r.deliver(t.Context()); err != nil {
		t.Fatal(err)
	}
	assertDeferredPartial(t, &r, proof)
	if err := r.wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := r.deliver(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(modes, []refreshpolicy.Mode{refreshpolicy.Partial, refreshpolicy.Partial}) ||
		s.Status().Confirmed != 2 || *s.Status().FullRefresh != proof {
		t.Fatal(modes, s.Status())
	}
}

func assertDeferredPartial(t *testing.T, r *screenRecovery, proof ScreenRefresh) {
	t.Helper()
	status := r.pump.screen.Status()
	if !r.unsent || !r.delayed || r.pending.Region == nil || r.remaining() != 5*time.Second ||
		!status.RefreshTrusted || status.Confirmed != 1 || *status.FullRefresh != proof {
		t.Fatal("deferred partial invalidated its prepared scene or prior pixels", status, r.pending)
	}
}

func TestProvenUnstartedCooldownStillSupersedesScene(t *testing.T) {
	s, c := partialFixture(t)
	submitCycle(t, s, c, "A")
	confirmCycle(t, s, nextCycle(t, s, c))
	var sent []refreshpolicy.Mode
	p := dispatchPump(t, s, c, &dispatchSender{onSend: func(mode refreshpolicy.Mode) error {
		sent = append(sent, mode)
		if len(sent) == 1 {
			submitCycle(t, s, c, "C")
			return screendelivery.Deferred{Delay: 5 * time.Second, Unstarted: true}
		}
		return nil
	}})
	r := screenRecovery{pump: p}
	r.completed()
	c.advance(2 * time.Second)
	submitCycle(t, s, c, "B")
	ctx := context.Background()
	if err := r.deliver(ctx); err != nil {
		t.Fatal(err)
	}
	if err := r.wait(ctx); err != nil {
		t.Fatal(err)
	}
	if err := r.deliver(ctx); err != nil || s.Status().Confirmed != 3 || len(sent) != 2 {
		t.Fatal(err, sent, s.Status())
	}
}
