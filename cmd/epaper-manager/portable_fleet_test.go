package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/RevoTale/esp32-e-paper-manager/network"
	"github.com/RevoTale/esp32-e-paper-manager/screenpeer"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
	"github.com/RevoTale/esp32-e-paper-manager/manager"
)

func TestPortableProducerRoutingAndFrameState(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	reg, err := onboarding.OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	cfg, err := parseConfig(wifiArgs())
	mustSucceed(t, err)
	f := &portableFleet{ctx: ctx, reg: reg, token: []byte(strings.Repeat("a", 32)), conf: cfg.screen, displays: make(map[[16]byte]*portableScreen)}
	defer func() { cancel(); f.workers.Wait() }()
	const endpoint = "tls://paper.example:9757#"
	issue := func() (string, [16]byte) {
		d, b, e := reg.Issue("studio", endpoint+strings.Repeat("a", 64))
		mustSucceed(t, e)
		mustSucceed(t, reg.Redeem(b.ID, b.Code, [32]byte{1}))
		return d.ID, b.ID
	}
	call := func(method, path, target, bearer, tag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader("<p>studio</p>"))
		r.Header.Set("Content-Type", "text/html")
		if target != "" {
			r.Header.Set("X-Epaper-Device", target)
		}
		r.Header.Set("Authorization", "Bearer "+bearer)
		r.Header.Set("If-Match", tag)
		w := httptest.NewRecorder()
		f.ServeHTTP(w, r)
		return w
	}
	if r := call("GET", "/v2/screen", "", "wrong", ""); r.Code != 401 {
		t.Fatal(r.Code)
	}
	bearer := string(f.token)
	d1, id := issue()
	first := call("GET", "/v2/screen", "", bearer, "")
	if first.Code != 200 {
		t.Fatal(first.Code, first.Body)
	}
	submit := call("PUT", "/v2/screen", "", bearer, first.Header().Get("ETag"))
	if submit.Code != http.StatusAccepted {
		t.Fatal(submit.Code, submit.Body)
	}
	live, status := f.status(id)
	if live || status.Current != 1 || status.Confirmed != 0 {
		t.Fatal(live, status)
	}
	d2, _ := issue()
	if r := call("GET", "/v2/screen", "", bearer, ""); r.Code != 409 {
		t.Fatal(r.Code)
	}
	checkProducerIsolation(t, call, bearer, d1, d2)
	stopDisplayTransport(t, f.displays[id])
	if r := call("PUT", "/v2/screen", d1, bearer, first.Header().Get("ETag")); r.Code != 503 {
		t.Fatal(r.Code, r.Body)
	}
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func checkProducerIsolation(t *testing.T, call func(string, string, string, string, string) *httptest.ResponseRecorder, bearer, d1, d2 string) {
	t.Helper()
	for device, want := range map[string]int{d1: 1, d2: 0} {
		r := call("GET", "/v2/screen/status", device, bearer, "")
		var got manager.ScreenStatus
		if err := json.Unmarshal(r.Body.Bytes(), &got); err != nil || int(got.Current) != want {
			t.Fatal(r.Code, got, err)
		}
	}
}

func TestPerDisplayConfigurationFailsBeforeQueueing(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	r, err := onboarding.OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	cfg, err := parseConfig(wifiArgs())
	mustSucceed(t, err)
	_, b, err := r.Issue("visit", "tls://paper.example:443#"+strings.Repeat("a", 64))
	mustSucceed(t, err)
	key := [32]byte{1}
	mustSucceed(t, r.Redeem(b.ID, b.Code, key))
	f := &portableFleet{ctx: ctx, reg: r, conf: cfg.screen, token: []byte(strings.Repeat("x", 32)), displays: make(map[[16]byte]*portableScreen)}
	defer func() { cancel(); f.workers.Wait() }()
	for _, tc := range []struct {
		name   string
		change func(*screenConfig)
	}{
		{"unknown timezone", func(c *screenConfig) { c.timezone = "no/such_zone" }},
		{"invalid panel", func(c *screenConfig) { c.size.Width = 0 }},
		{"invalid full cadence", func(c *screenConfig) { c.interval = 0 }},
		{"invalid partial cadence", func(c *screenConfig) { c.partial.enabled = true; c.partial.policy.Normal = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.conf = cfg.screen
			tc.change(&f.conf)
			if _, err := f.display(b.ID, key); err == nil {
				t.Fatal("accepted invalid display configuration")
			}
		})
	}
	f.conf = cfg.screen
	if _, err = f.display(b.ID, [32]byte{}); err == nil {
		t.Fatal("accepted missing device identity")
	}
	if err = f.offer(ctx, [16]byte{2}, key, nil); err == nil {
		t.Fatal("accepted nonexistent device")
	}
	live, status := f.status(b.ID)
	if live || status.Current != 0 {
		t.Fatal("failed configuration created a display")
	}
	f.token = nil
	if _, err = f.display(b.ID, key); err == nil {
		t.Fatal("accepted missing producer credential")
	}
	cancel()
	if _, err = f.display(b.ID, key); err == nil {
		t.Fatal("started display during shutdown")
	}
	f.closed = true
	if _, err = f.display(b.ID, key); err == nil {
		t.Fatal("reopened closed fleet")
	}
}

func stopDisplayTransport(t *testing.T, d *portableScreen) {
	t.Helper()
	mustSucceed(t, d.hub.Close())
	deadline := time.Now().Add(3 * time.Second)
	for !d.failed.Load() {
		if time.Now().After(deadline) {
			t.Fatal("closed transport did not stop delivery")
		}
		time.Sleep(time.Millisecond)
	}
}

// A TLS peer can disconnect before its close notification is acknowledged.
type disconnectedPeer struct{ net.Conn }

func (p disconnectedPeer) Close() error {
	_ = p.Conn.Close()
	return net.ErrClosed
}

func TestPortableRevokeClosesOfferedSocket(t *testing.T) {
	reg, err := onboarding.OpenRegistry(t.TempDir())
	mustSucceed(t, err)
	_, b, err := reg.Issue("desk", "tls://paper.example:9757#"+strings.Repeat("a", 64))
	mustSucceed(t, err)
	key := [32]byte{3}
	mustSucceed(t, reg.Redeem(b.ID, b.Code, key))
	cfg, err := parseConfig(wifiArgs())
	mustSucceed(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	f := &portableFleet{ctx: ctx, reg: reg, conf: cfg.screen, token: []byte(strings.Repeat("a", 32)), displays: make(map[[16]byte]*portableScreen)}
	defer func() { cancel(); f.workers.Wait() }()
	a, c := net.Pipe()
	defer func() { _ = c.Close() }()
	mustSucceed(t, c.SetDeadline(time.Now().Add(3*time.Second)))
	done := make(chan error, 1)
	go func() { done <- f.offer(ctx, b.ID, key, disconnectedPeer{a}) }()
	life, err := network.NewLifetime([8]byte{1}, 1)
	mustSucceed(t, err)
	_, err = screenpeer.Device(c, key, b.ID, life, time.Now())
	mustSucceed(t, err)
	mustSucceed(t, <-done)
	stats := f.stats(b.ID)
	if stats.Bytes == 0 || stats.SentAt == nil || stats.ConnectedAt == nil {
		t.Fatal(stats)
	}
	mustSucceed(t, f.remove(b.ID))
	var data [1]byte
	if _, err = c.Read(data[:]); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	if f.stats(b.ID).Bytes != 0 || f.remove(b.ID) == nil {
		t.Fatal("revoked display retained")
	}
	if err = f.offer(ctx, b.ID, key, c); err == nil {
		t.Fatal("re-admitted")
	}
}
