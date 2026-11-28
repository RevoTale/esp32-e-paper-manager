package onboarding

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"testing"
	"time"
)

func TestPinnedEnrollmentThenReconnect(t *testing.T) {
	dir := t.TempDir()
	settings, err := OpenSettings(dir, "paper.example:9757")
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := settings.PinnedEndpoint()
	if err != nil {
		t.Fatal(err)
	}
	reg, err := OpenRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, b, err := reg.Issue("display", endpoint)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(settings.value.Certificate) {
		t.Fatal("certificate")
	}
	client := &tls.Config{RootCAs: roots, ServerName: "paper.example", MinVersion: tls.VersionTLS13}
	server := &tls.Config{GetCertificate: settings.TLSCertificate, MinVersion: tls.VersionTLS13}
	key := [32]byte{9}
	hello := append([]byte("EPN2"), b.ID[:]...)
	for _, first := range []bool{true, false} {
		left, right := net.Pipe()
		t.Cleanup(func() { _ = left.Close(); _ = right.Close() })
		if err := right.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		result := make(chan error, 1)
		go func() {
			result <- reg.AcceptDevice(t.Context(), tls.Server(left, server), func(_ context.Context, id [16]byte, got [32]byte, conn net.Conn) error {
				var hdr [20]byte
				if _, err := io.ReadFull(conn, hdr[:]); err != nil {
					return err
				}
				if id != b.ID || got != key || !bytes.Equal(hdr[:], hello) {
					return ErrEnrollment
				}
				return nil
			})
		}()
		c := tls.Client(right, client)
		if _, err := c.Write(append([]byte("EPQ1"), b.ID[:]...)); err != nil {
			t.Fatal(err)
		}
		if first {
			readCode(t, c, 1)
			if _, err := c.Write(append(b.Code[:], key[:]...)); err != nil {
				t.Fatal(err)
			}
		}
		readCode(t, c, 2)
		if _, err := c.Write(hello); err != nil {
			t.Fatal(err)
		}
		if err := <-result; err != nil {
			t.Fatal(err)
		}
	}
}

func readCode(t *testing.T, r io.Reader, want byte) {
	t.Helper()
	var b [1]byte
	if _, err := io.ReadFull(r, b[:]); err != nil || b[0] != want {
		t.Fatalf("response %v, error %v", b, err)
	}
}
