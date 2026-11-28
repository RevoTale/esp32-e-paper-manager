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
	mustSucceed(t, err)
	endpoint, err := settings.PinnedEndpoint()
	mustSucceed(t, err)
	reg, err := OpenRegistry(dir)
	mustSucceed(t, err)
	_, b, err := reg.Issue("display", endpoint)
	mustSucceed(t, err)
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
		mustSucceed(t, right.SetDeadline(time.Now().Add(5*time.Second)))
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
		writeHandshake(t, c, append([]byte("EPQ1"), b.ID[:]...))
		if first {
			readCode(t, c, 1)
			writeHandshake(t, c, append(b.Code[:], key[:]...))
		}
		readCode(t, c, 2)
		writeHandshake(t, c, hello)
		mustSucceed(t, <-result)
	}
}

func readCode(t *testing.T, r io.Reader, want byte) {
	t.Helper()
	var b [1]byte
	if _, err := io.ReadFull(r, b[:]); err != nil || b[0] != want {
		t.Fatalf("response %v, error %v", b, err)
	}
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func writeHandshake(t *testing.T, w io.Writer, p []byte) {
	t.Helper()
	_, err := w.Write(p)
	mustSucceed(t, err)
}
