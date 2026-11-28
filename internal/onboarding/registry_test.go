package onboarding

import (
	"bytes"
	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRedeemSurvivesLostReplyAndRestart(t *testing.T) {
	dir := t.TempDir()
	r, err := OpenRegistry(dir)
	mustSucceed(t, err)
	_, b, err := r.Issue("kitchen", "tls://paper.example:9757#"+strings.Repeat("f", 64))
	mustSucceed(t, err)
	if pending, err := r.Pending(b.ID); err != nil || pending != b {
		t.Fatal("pending bootstrap unavailable", err)
	}
	key := [32]byte{9}
	if _, err = r.DeviceKey(b.ID); err == nil || r.Redeem(b.ID, [32]byte{1}, key) == nil {
		t.Fatal("unauthorized")
	}
	assertSingleRedemption(t, r, b, key)
	assertRedeemedOnRestart(t, dir, b, key)
}
func assertRedeemedOnRestart(t *testing.T, dir string, b bootstrap.Record, key [32]byte) {
	t.Helper()
	other, err := OpenRegistry(dir)
	mustSucceed(t, err)
	if got, err := other.DeviceKey(b.ID); err != nil || got != key {
		t.Fatal("lost reply prevented recovery", err)
	}
	if other.Redeem(b.ID, b.Code, key) == nil {
		t.Fatal("replayed credential")
	}
	if _, err = other.Pending(b.ID); err == nil {
		t.Fatal("redeemed package available")
	}
	raw, err := os.ReadFile(other.path(b.ID))
	if err != nil || bytes.Contains(raw, []byte("Pending")) {
		t.Fatal("record retained bootstrap material", err)
	}
}

func TestExpiryAtDeadline(t *testing.T) {
	r, err := OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	now := time.Unix(1, 0)
	r.now = func() time.Time { return now }
	addr := "tls://192.0.2.1:443#" + strings.Repeat("1", 64)
	if _, _, err = r.Issue("\n", addr); err == nil {
		t.Fatal("accepted bad name")
	}
	if _, _, err = r.Issue("desk", "invalid"); err == nil {
		t.Fatal("accepted bad endpoint")
	}
	_, b, err := r.Issue("desk", addr)
	mustSucceed(t, err)
	now = now.Add(24 * time.Hour)
	if r.Redeem(b.ID, b.Code, [32]byte{1}) == nil {
		t.Fatal("expired redemption")
	}
	if _, err = r.Pending(b.ID); err == nil {
		t.Fatal("expired package available")
	}
}

func assertSingleRedemption(t *testing.T, r *Registry, b bootstrap.Record, key [32]byte) {
	t.Helper()
	var winners atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if r.Redeem(b.ID, b.Code, key) == nil {
				winners.Add(1)
			}
		})
	}
	wg.Wait()
	if winners.Load() != 1 {
		t.Fatal("token must be consumed once")
	}
}
