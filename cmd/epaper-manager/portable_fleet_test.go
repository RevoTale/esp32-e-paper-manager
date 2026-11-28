package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
	f.displays[id].failed.Store(true)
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
