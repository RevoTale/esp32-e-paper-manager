package onboarding

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"time"
)

// OfferDevice takes ownership of a successfully authenticated EPN2 connection.
type OfferDevice func(context.Context, [16]byte, [32]byte, net.Conn) error

type prefixedConn struct {
	net.Conn
	prefix *bytes.Reader
}

func (c *prefixedConn) Read(dst []byte) (int, error) {
	if c.prefix.Len() != 0 {
		return c.prefix.Read(dst)
	}
	return c.Conn.Read(dst)
}

// AcceptDevice accepts an optional EPQ1 bootstrap exchange before the existing
// EPN2 handshake. The caller retains ownership on error. Enrollment is complete
// only after Redeem durably commits; an ACK lost there is safe to retry.
func (r *Registry) AcceptDevice(ctx context.Context, conn *tls.Conn, offer OfferDevice) error {
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	if err := conn.HandshakeContext(ctx); err != nil {
		return fmt.Errorf("TLS handshake: %w", err)
	}
	if conn.ConnectionState().Version != tls.VersionTLS13 {
		return errors.New("device TLS 1.3 required")
	}
	return r.route(ctx, conn, offer)
}
func (r *Registry) route(ctx context.Context, conn net.Conn, offer OfferDevice) error {
	var header [20]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return fmt.Errorf("reading device preface: %w", err)
	}
	id := [16]byte(header[4:])
	if string(header[:4]) == "EPQ1" {
		if err := r.bootstrapExchange(conn, id); err != nil {
			return fmt.Errorf("bootstrap enrollment for %x: %w", id, err)
		}
		if _, err := io.ReadFull(conn, header[:]); err != nil {
			return err
		}
	}
	if string(header[:4]) != "EPN2" || id != [16]byte(header[4:]) {
		return fmt.Errorf("invalid device preface: %w", ErrEnrollment)
	}
	key, err := r.DeviceKey(id)
	if err != nil {
		return fmt.Errorf("device key lookup for %x: %w", id, err)
	}
	return offer(ctx, id, key, &prefixedConn{Conn: conn, prefix: bytes.NewReader(header[:])})
}

func (r *Registry) bootstrapExchange(conn io.ReadWriter, id [16]byte) error {
	if _, err := r.DeviceKey(id); err == nil {
		_, err = conn.Write([]byte{2})
		return err
	}
	if _, err := r.Pending(id); err != nil {
		return err
	}
	if _, err := conn.Write([]byte{1}); err != nil {
		return err
	}
	var proof [64]byte
	defer clear(proof[:])
	if _, err := io.ReadFull(conn, proof[:]); err != nil {
		return err
	}
	if err := r.Redeem(id, [32]byte(proof[:32]), [32]byte(proof[32:])); err != nil {
		return err
	}
	slog.Info("device enrolled", "device", fmt.Sprintf("%x", id))
	_, err := conn.Write([]byte{2})
	return err
}
