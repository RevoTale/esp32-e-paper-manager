package screenhub

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/screenclient"
	"github.com/RevoTale/esp32-e-paper-manager/screendelivery"
	"github.com/RevoTale/esp32-e-paper-manager/screenwire"
)

func TestAuthenticatedSendCooldownAndQuietReconnect(t *testing.T) {
	f := deviceTest(t, 1)
	done := f.offer(t, 0)
	ready, err := f.hub.WaitReady(context.Background())
	if err != nil || ready.Pending != screendelivery.NoPending || !ready.NotBefore.Equal(f.now.Add(time.Second)) {
		t.Fatal(ready, err)
	}
	if err = f.hub.Send(context.Background(), f.frame); !errors.Is(err, ErrCooldown) {
		t.Fatal(err)
	}
	f.now = ready.NotBefore
	if err = f.hub.Send(context.Background(), f.frame); err != nil {
		t.Fatal(err)
	}
	floor := f.hub.floor
	f.hub.disconnect()
	awaitPeer(t, done)
	done = f.offer(t, 0)
	ready, err = f.hub.WaitReady(context.Background())
	if err != nil || ready.Pending != screendelivery.NoPending || !ready.NotBefore.Equal(floor) {
		t.Fatal(ready, err)
	}
	if f.sink.commits.Load() != 1 {
		t.Fatal("reconnect caused physical IO")
	}
	f.hub.disconnect()
	awaitPeer(t, done)
}

func TestReceiverCooldownKeepsAuthenticatedSession(t *testing.T) {
	f := deviceTest(t, 1)
	done := f.offer(t, 0)
	ctx := context.Background()
	ready, err := f.hub.WaitReady(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f.now = ready.NotBefore
	if err = f.hub.Send(ctx, f.frame); err != nil {
		t.Fatal(err)
	}
	// The host clock advances but the simulated receiver still sees its last commit.
	f.now = f.hub.floor
	var deferred screendelivery.Deferred
	if err = f.hub.Send(ctx, f.frame); !errors.As(err, &deferred) || deferred.Delay != time.Second || !deferred.Unstarted {
		t.Fatal(err, deferred)
	}
	if !f.hub.Connected() || f.hub.client.Pending() || f.sink.commits.Load() != 1 {
		t.Fatal("refusal closed session or repeated commit")
	}
	if deferred.Error() != "display deferred frame admission for 1s" {
		t.Fatal("missing diagnostic")
	}
	f.hub.disconnect()
	awaitPeer(t, done)
}

func TestLostReconciliationReplyAfterRefusalPreservesPending(t *testing.T) {
	f := deviceTest(t, 1)
	done := f.offer(t, screenwire.Query)
	ctx := context.Background()
	ready, err := f.hub.WaitReady(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f.now = ready.NotBefore
	if err = f.hub.Send(ctx, f.frame); err != nil {
		t.Fatal(err)
	}
	f.now = f.hub.floor
	if err = f.hub.Send(ctx, f.frame); !errors.Is(err, screendelivery.ErrTransportLost) {
		t.Fatal(err)
	}
	awaitPeer(t, done)
	done = f.offer(t, 0)
	ready, err = f.hub.WaitReady(ctx)
	if err != nil || ready.Pending != screendelivery.PendingUnconfirmed || f.sink.commits.Load() != 1 {
		t.Fatal(ready, err)
	}
	f.hub.disconnect()
	awaitPeer(t, done)
}

func TestOnlyRejectedAdmissionIsDeferred(t *testing.T) {
	for _, tc := range []struct {
		op   screenwire.Kind
		code screenwire.Code
		want bool
	}{
		{screenwire.BeginRefresh, screenwire.CodeCooldown, true},
		{screenwire.BeginRegion, screenwire.CodeConflict, true},
		{screenwire.Commit, screenwire.CodeCooldown, false},
		{screenwire.BeginRefresh, screenwire.CodeHardware, false},
	} {
		_, ok := admissionDeferred(screenclient.RemoteError{Status: screenwire.Status{Operation: tc.op, Code: tc.code}})
		if ok != tc.want {
			t.Fatal(tc, ok)
		}
	}
}

func TestLostReplyReconcilesWithoutRefreshRetry(t *testing.T) {
	for _, kind := range []screenwire.Kind{screenwire.Commit, screenwire.Data} {
		t.Run(kindName(kind), func(t *testing.T) {
			f := deviceTest(t, 1)
			done := f.offer(t, kind)
			ready, err := f.hub.WaitReady(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			f.now = ready.NotBefore
			if err = f.hub.Send(context.Background(), f.frame); !errors.Is(err, screendelivery.ErrTransportLost) {
				t.Fatal(err)
			}
			awaitPeer(t, done)
			done = f.offer(t, 0)
			ready, err = f.hub.WaitReady(context.Background())
			want, commits := screendelivery.PendingUnconfirmed, int32(0)
			if kind == screenwire.Commit {
				want, commits = screendelivery.PendingConfirmed, 1
			}
			if err != nil || ready.Pending != want || f.sink.commits.Load() != commits {
				t.Fatal(ready, err, f.sink.commits.Load())
			}
			f.hub.disconnect()
			awaitPeer(t, done)
		})
	}
}

func kindName(kind screenwire.Kind) string {
	if kind == screenwire.Commit {
		return "commit"
	}
	return "data"
}

func TestRebootRequiresExplicitBaselineInvalidation(t *testing.T) {
	f := deviceTest(t, 1)
	done := f.offer(t, 0)
	if _, err := f.hub.WaitReady(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.hub.disconnect()
	awaitPeer(t, done)
	other := deviceTest(t, 2)
	other.hub = f.hub
	done = other.offer(t, 0)
	if _, err := f.hub.WaitReady(context.Background()); !errors.Is(err, screendelivery.ErrTransportResync) {
		t.Fatal(err)
	}
	awaitPeer(t, done)
	f.hub.ResetSession()
	done = other.offer(t, 0)
	if ready, err := f.hub.WaitReady(context.Background()); err != nil || ready.Pending != screendelivery.NoPending {
		t.Fatal(ready, err)
	}
	f.hub.disconnect()
	awaitPeer(t, done)
}
