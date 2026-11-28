package onboarding

import (
	"bytes"
	"context"
	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pendingTestDisplay(t *testing.T, r *Registry) bootstrap.Record {
	t.Helper()
	_, b, err := r.Issue("room", "tls://paper.example:443#"+strings.Repeat("e", 64))
	mustSucceed(t, err)
	return b
}

func TestDefaultDisplayOnlyWhenUnambiguous(t *testing.T) {
	r, err := OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	mustSucceed(t, os.WriteFile(filepath.Join(r.dir, ".pending-interrupted"), []byte("partial"), 0600))
	a := pendingTestDisplay(t, r)
	b := pendingTestDisplay(t, r)
	if _, err = r.OnlyEnrolled(); err == nil {
		t.Fatal("pending display selected")
	}
	mustSucceed(t, r.Redeem(a.ID, a.Code, [32]byte{1}))
	got, err := r.OnlyEnrolled()
	mustSucceed(t, err)
	if got != a.ID {
		t.Fatal("wrong display selected")
	}
	mustSucceed(t, r.Redeem(b.ID, b.Code, [32]byte{2}))
	if _, err = r.OnlyEnrolled(); err == nil {
		t.Fatal("ambiguous target selected")
	}
}

func TestDamagedRecordPreventsImplicitRouting(t *testing.T) {
	for _, name := range []string{"short.json", strings.Repeat("z", 32) + ".json", strings.Repeat("1", 32) + ".json"} {
		t.Run(name, func(t *testing.T) {
			r, err := OpenRegistry(t.TempDir())
			mustSucceed(t, err)
			mustSucceed(t, os.WriteFile(filepath.Join(r.dir, name), []byte("{}"), 0600))
			if _, err = r.OnlyEnrolled(); err == nil {
				t.Fatal("ignored damaged registry")
			}
		})
	}
}

func TestEnrollmentCutBeforeAndAfterCommit(t *testing.T) {
	r, err := OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	b := pendingTestDisplay(t, r)
	key := [32]byte{9}
	for _, n := range []int{0, 31, 63, 64} {
		server, client := net.Pipe()
		done := make(chan error, 1)
		go func() { defer func() { _ = server.Close() }(); done <- r.bootstrapExchange(server, b.ID) }()
		readCode(t, client, 1)
		proof := append(b.Code[:], key[:]...)
		if n > 0 {
			writeHandshake(t, client, proof[:n])
		}
		mustSucceed(t, client.Close()) // deliberately lose the reply even when all proof bytes arrived
		if <-done == nil {
			t.Fatal("expected interrupted exchange")
		}
		got, e := r.DeviceKey(b.ID)
		if n < 64 && e == nil {
			t.Fatal("partial proof issued a key")
		}
		if n == 64 && (e != nil || got != key) {
			t.Fatal("lost acknowledgement lost durable key", e)
		}
	}
	var status bytes.Buffer
	mustSucceed(t, r.bootstrapExchange(&status, b.ID))
	if !bytes.Equal(status.Bytes(), []byte{2}) {
		t.Fatal("recovery requested secret again")
	}
}

func TestInvalidHandshakeNeverOffersSocket(t *testing.T) {
	r, err := OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	b := pendingTestDisplay(t, r)
	header := func(magic string) []byte { return append([]byte(magic), b.ID[:]...) }
	for _, msg := range [][]byte{{}, header("junk"), header("EPN2"), append(header("EPQ1"), make([]byte, 64)...)} {
		server, client := net.Pipe()
		done := make(chan error, 1)
		go func() {
			defer func() { _ = server.Close() }()
			done <- r.route(context.Background(), server, func(context.Context, [16]byte, [32]byte, net.Conn) error { return nil })
		}()
		if len(msg) > 20 {
			writeHandshake(t, client, msg[:20])
			readCode(t, client, 1)
			writeHandshake(t, client, msg[20:])
		} else if len(msg) > 0 {
			writeHandshake(t, client, msg)
		}
		_ = client.Close()
		if <-done == nil {
			t.Fatal("admitted invalid handshake")
		}
	}
}

func TestReplayedPrefaceContinuesIntoPayload(t *testing.T) {
	server, client := net.Pipe()
	defer func() { _ = server.Close(); _ = client.Close() }()
	go func() { _, _ = client.Write([]byte("payload")) }()
	c := &prefixedConn{Conn: server, prefix: bytes.NewReader([]byte("head"))}
	b := make([]byte, 11)
	_, err := io.ReadFull(c, b)
	mustSucceed(t, err)
	if string(b) != "headpayload" {
		t.Fatal(string(b))
	}
}
