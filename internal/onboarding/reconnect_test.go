package onboarding

import (
	"io"
	"net"
	"testing"
	"time"
)

// A dropped TCP stream must never consume a partial proof. After commit an
// ACK can be lost: the next socket must reuse the same key and skip redemption.
func TestInterruptedPortableBootstrapCanResume(t *testing.T) {
	r, err := OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	b := pendingTestDisplay(t, r)
	key := [32]byte{9}
	dial := func() (net.Conn, <-chan error) {
		a, c := net.Pipe()
		mustSucceed(t, c.SetDeadline(time.Now().Add(2*time.Second)))
		done := make(chan error, 1)
		go func() { defer func() { _ = a.Close() }(); done <- r.route(t.Context(), a, nil) }()
		writeHandshake(t, c, append([]byte("EPQ1"), b.ID[:]...))
		return c, done
	}
	c, done := dial()
	readCode(t, c, 1)
	writeHandshake(t, c, b.Code[:5])
	mustSucceed(t, c.Close())
	if <-done == nil {
		t.Fatal("accepted partial proof")
	}
	c, done = dial()
	readCode(t, c, 1)
	writeHandshake(t, c, append(b.Code[:], key[:]...))
	mustSucceed(t, c.Close())
	if <-done == nil {
		t.Fatal("lost ACK")
	}
	got, err := r.DeviceKey(b.ID)
	mustSucceed(t, err)
	if got != key {
		t.Fatal("committed wrong key")
	}
	c, done = dial()
	readCode(t, c, 2)
	mustSucceed(t, c.Close())
	if <-done == nil {
		t.Fatal("missing device handshake")
	}
	mustSucceed(t, r.Delete(b.ID))
	c, done = dial()
	var one [1]byte
	if _, err = io.ReadFull(c, one[:]); err == nil {
		t.Fatal("revoked device accepted")
	}
	mustSucceed(t, c.Close())
	if <-done == nil {
		t.Fatal("revocation lost")
	}
}
