package screenclient

import (
	"errors"
	"testing"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/screenlink"
	"github.com/RevoTale/esp32-e-paper-manager/screenwire"
	"github.com/RevoTale/esp32-e-paper-manager/streamrx"
)

func TestReconcileCooldownRetainsOnlyVerifiedCurrentBaseline(t *testing.T) {
	for _, current := range []bool{true, false} {
		t.Run(map[bool]string{true: "current", false: "overwritten"}[current], func(t *testing.T) {
			c, _, rw, sink, frame := fixture(t)
			if err := c.Send(frame); err != nil {
				t.Fatal(err)
			}
			baseline := c.Baseline()
			var remote RemoteError
			if err := c.Send(frame); !errors.As(err, &remote) || remote.Status.Code != screenwire.CodeCooldown {
				t.Fatal(err)
			}
			if c.Baseline() != ([32]byte{}) {
				t.Fatal("pending send exposes old baseline")
			}
			if !current {
				rewriteStatus(t, rw, screenwire.Query, func(s *screenwire.Status) { s.CurrentImage = false })
			}
			result, err := c.ReconcileCooldown()
			assertUnstartedReconciliation(t, result, err, current, sink.commits, c.Pending())
			assertCooldownBaseline(t, c, current, baseline)
			rw.now += time.Second
			err = c.Send(frame)
			assertCooldownNextCommit(t, err, c.baselineID, sink.commits)
		})
	}
}

func assertCooldownBaseline(t *testing.T, c *Client, current bool, baseline [32]byte) {
	t.Helper()
	if current && (c.baselineID != 1 || c.Baseline() != baseline) {
		t.Fatal("lost current baseline")
	}
	if !current && (c.baselineID != 0 || c.Baseline() != ([32]byte{})) {
		t.Fatal("trusted overwritten baseline")
	}
}

func TestCooldownCannotPreserveActuallyStartedUpload(t *testing.T) {
	c, _, rw, sink, frame := fixture(t)
	rewriteStatus(t, rw, screenwire.Begin, func(s *screenwire.Status) {
		s.Code, s.State = screenwire.CodeCooldown, streamrx.Idle
	})
	var remote RemoteError
	if err := c.Send(frame); !errors.As(err, &remote) || remote.Status.Code != screenwire.CodeCooldown {
		t.Fatal(err)
	}
	// False wire evidence of an idle attempt is insufficient if Query shows
	// that Begin actually started. The preexisting reconciliation aborts it.
	result, err := c.ReconcileCooldown()
	if err != nil || result.Unstarted || result.Status.State != streamrx.Receiving || sink.commits != 0 {
		t.Fatal(result, err)
	}
}

func TestInitialCooldownCanKeepPreparedFullFrame(t *testing.T) {
	fixtureClient, _, _, _, frame := fixture(t)
	sink := &recordingSink{}
	d, err := screenlink.New(fixtureClient.caps, [16]byte{1}, sink, time.Second, time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	rw := &transport{connection: d.Open()}
	c := randomClient(t, 6)
	if _, err = c.Connect(rw); err != nil {
		t.Fatal(err)
	}
	var remote RemoteError
	if err = c.Send(frame); !errors.As(err, &remote) || remote.Status.Code != screenwire.CodeCooldown {
		t.Fatal(err)
	}
	result, err := c.ReconcileCooldown()
	if err != nil || !result.Unstarted || c.Pending() || sink.commits != 0 {
		t.Fatal(result, err, sink.commits)
	}
}

func assertUnstartedReconciliation(t *testing.T, result Reconciliation, err error, current bool, commits int, pending bool) {
	t.Helper()
	if err != nil || result.Confirmed || result.Unstarted != current || result.Status.State != streamrx.Idle || commits != 1 || pending {
		t.Fatal(result, err)
	}
}

func assertCooldownNextCommit(t *testing.T, err error, id uint64, commits int) {
	t.Helper()
	if err != nil || id != 3 || commits != 2 {
		t.Fatal("transaction IDs must advance after known deferral", err, id, commits)
	}
}
