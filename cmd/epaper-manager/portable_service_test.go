package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"github.com/RevoTale/esp32-e-paper-manager/internal/adminserver"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
	"github.com/RevoTale/esp32-e-paper-manager/network"
	"github.com/RevoTale/esp32-e-paper-manager/screenpeer"
	"github.com/RevoTale/esp32-e-paper-manager/screenwire"
	"github.com/RevoTale/esp32-e-paper-manager/securetransport"
)

func TestPortableServiceStartsAllThreeListeners(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EPAPER_PUBLIC_ENDPOINT", "paper.example:9757")
	t.Setenv("EPAPER_ADMIN_PASSWORD", "test-only")
	// Bind real ephemeral TCP ports for all three listeners, including the private producer.
	original := listenTCP
	opened := make(chan struct{ name, actual string }, 3)
	listenTCP = func(network, address string) (net.Listener, error) {
		l, err := net.Listen(network, "127.0.0.1:0")
		if err == nil {
			opened <- struct{ name, actual string }{address, l.Addr().String()}
		}
		return l, err
	}
	defer func() { listenTCP = original }()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- servePortable(ctx, []string{"-data", dir}) }()
	defer func() { cancel(); mustSucceed(t, <-done) }()
	endpoints := map[string]string{}
	for range 3 {
		select {
		case v := <-opened:
			endpoints[v.name] = v.actual
		case <-time.After(3 * time.Second):
			t.Fatal("listeners failed to start")
		}
	}
	c := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequest("GET", "http://"+endpoints["127.0.0.1:8080"]+"/admin/endpoint", nil)
	mustSucceed(t, err)
	req.SetBasicAuth("admin", "test-only")
	res, err := c.Do(req)
	mustSucceed(t, err)
	var metadata map[string]string
	mustSucceed(t, json.NewDecoder(res.Body).Decode(&metadata))
	mustSucceed(t, res.Body.Close())
	if metadata["address"] != "paper.example:9757" {
		t.Fatal(metadata)
	}
	state := filepath.Join(dir, "portable")
	testPortableDeviceTLS(t, endpoints[":9757"], state)
	testLoopbackAPI(t, endpoints["127.0.0.1:8443"], state)
	verifyAdminStatsAndDelete(t, endpoints["127.0.0.1:8080"], state)
}

func testLoopbackAPI(t *testing.T, address, state string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(state, "credentials", "api", "tls.crt"))
	mustSucceed(t, err)
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(raw) {
		t.Fatal("missing producer CA")
	}
	tr := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS13}}
	defer tr.CloseIdleConnections()
	c := http.Client{Transport: tr, Timeout: 3 * time.Second}
	resp, err := c.Get("https://" + address + "/v2/screen/status")
	mustSucceed(t, err)
	mustSucceed(t, resp.Body.Close())
	verifyProducerUpload(t, &c, address, state)
	if resp.StatusCode != 401 {
		t.Fatal(resp.StatusCode)
	}
}

func testPortableDeviceTLS(t *testing.T, address, state string) {
	t.Helper()
	s, err := onboarding.OpenSettings(state, "")
	mustSucceed(t, err)
	pair, err := s.TLSCertificate(nil)
	mustSucceed(t, err)
	cert, err := x509.ParseCertificate(pair.Certificate[0])
	mustSucceed(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	reg, err := onboarding.OpenRegistry(state)
	mustSucceed(t, err)
	ep, err := s.PinnedEndpoint()
	mustSucceed(t, err)
	_, b, err := reg.Issue("synthetic", ep)
	mustSucceed(t, err)
	socket, err := tls.Dial("tcp", address, &tls.Config{ServerName: "paper.example", RootCAs: roots, MinVersion: tls.VersionTLS13})
	mustSucceed(t, err)
	defer func() { _ = socket.Close() }()
	mustSucceed(t, socket.SetDeadline(time.Now().Add(3*time.Second)))
	_, err = socket.Write(append([]byte("EPQ1"), b.ID[:]...))
	mustSucceed(t, err)
	var mode [1]byte
	_, err = io.ReadFull(socket, mode[:])
	mustSucceed(t, err)
	if mode[0] != 1 {
		t.Fatal("missing enrollment challenge")
	}
	key := [32]byte{4}
	_, err = socket.Write(append(b.Code[:], key[:]...))
	mustSucceed(t, err)
	_, err = io.ReadFull(socket, mode[:])
	mustSucceed(t, err)
	if mode[0] != 2 {
		t.Fatal("missing enrollment ACK")
	}
	testEnrolledHello(t, socket, b.ID, key)
}

func testEnrolledHello(t *testing.T, socket *tls.Conn, id [16]byte, key [32]byte) {
	t.Helper()
	life, err := network.NewLifetime([8]byte{9}, 1)
	mustSucceed(t, err)
	stream, err := screenpeer.Device(socket, key, id, life, time.Now())
	mustSucceed(t, err)
	var data [screenwire.MaxRecord]byte
	n, err := stream.ReadRecord(data[:], securetransport.ReadLimits{
		Idle: 3 * time.Second, Active: 3 * time.Second, SetDeadline: socket.SetDeadline,
	})
	mustSucceed(t, err)
	msg, err := screenwire.Decode(data[:n])
	mustSucceed(t, err)
	if msg.Kind != screenwire.Hello {
		t.Fatalf("first encrypted command %d", msg.Kind)
	}
}

func verifyProducerUpload(t *testing.T, c *http.Client, address, state string) {
	t.Helper()
	token, err := readSecret(filepath.Join(state, "credentials", "api-token"))
	mustSucceed(t, err)
	endpoint := "https://" + address + "/v2/screen"
	call := func(method, tag string) *http.Response {
		req, err := http.NewRequest(method, endpoint, strings.NewReader("<p>Enrollment succeeded</p>"))
		mustSucceed(t, err)
		req.Header.Set("Authorization", "Bearer "+string(token))
		req.Header.Set("Content-Type", "text/html")
		req.Header.Set("If-Match", tag)
		resp, err := c.Do(req)
		mustSucceed(t, err)
		mustSucceed(t, resp.Body.Close())
		return resp
	}
	snapshot := call("GET", "")
	if snapshot.StatusCode != 200 {
		t.Fatal(snapshot.Status)
	}
	if res := call("PUT", snapshot.Header.Get("ETag")); res.StatusCode != 202 {
		t.Fatal(res.Status)
	}
}

func verifyAdminStatsAndDelete(t *testing.T, address, state string) {
	t.Helper()
	reg, err := onboarding.OpenRegistry(state)
	mustSucceed(t, err)
	id, err := reg.OnlyEnrolled()
	mustSucceed(t, err)
	url := "http://" + address + "/admin/devices/" + hex.EncodeToString(id[:])
	call := func(method string) *http.Response {
		req, err := http.NewRequest(method, url, nil)
		mustSucceed(t, err)
		req.SetBasicAuth("admin", "test-only")
		resp, err := http.DefaultClient.Do(req)
		mustSucceed(t, err)
		return resp
	}
	resp := call("GET")
	var stats adminserver.LinkStats
	mustSucceed(t, json.NewDecoder(resp.Body).Decode(&stats))
	mustSucceed(t, resp.Body.Close())
	if stats.SentAt == nil || stats.ConnectedAt == nil || stats.Bytes == 0 {
		t.Fatal(stats)
	}
	resp = call("DELETE")
	mustSucceed(t, resp.Body.Close())
	if resp.StatusCode != 204 {
		t.Fatal(resp.Status)
	}
	resp = call("GET")
	mustSucceed(t, resp.Body.Close())
	if resp.StatusCode != 404 {
		t.Fatal(resp.Status)
	}
}

func TestPlainTCPProbeClosesWithoutEnrolling(t *testing.T) {
	f := new(portableFleet)
	a, c := net.Pipe()
	done := make(chan struct{})
	go func() { defer close(done); f.accept(t.Context(), a, &tls.Config{MinVersion: tls.VersionTLS13}) }()
	mustSucceed(t, c.Close())
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("TCP probe retained")
	}
}
