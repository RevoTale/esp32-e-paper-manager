package main

import (
	"encoding/hex"
	"github.com/RevoTale/esp32-e-paper-manager/internal/adminserver"
	"log/slog"
	"net"
	"sync"
	"time"
)

type linkMeter struct {
	mu    sync.Mutex
	state adminserver.LinkStats
}

func (m *linkMeter) established() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	m.state.ConnectedAt = &now
}

type meteredConn struct {
	net.Conn
	meter *linkMeter
	id    [16]byte
	once  sync.Once
}

func (c *meteredConn) Close() error {
	var err error
	c.once.Do(func() {
		err = c.Conn.Close()
		slog.Info("device session closed", "device", hex.EncodeToString(c.id[:]), "error", err)
	})
	return err
}
func (c *meteredConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	if n > 0 {
		m := c.meter
		m.mu.Lock()
		now := time.Now().UTC()
		m.state.SentAt = &now
		m.state.Bytes += uint64(n)
		m.mu.Unlock()
	}
	return n, err
}
func (f *portableFleet) stats(id [16]byte) adminserver.LinkStats {
	f.mu.Lock()
	defer f.mu.Unlock()
	if d := f.displays[id]; d != nil {
		d.meter.mu.Lock()
		defer d.meter.mu.Unlock()
		return d.meter.state
	}
	return adminserver.LinkStats{}
}
func (f *portableFleet) remove(id [16]byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.reg.Delete(id); err != nil {
		return err
	}
	if d := f.displays[id]; d != nil {
		d.cancel()
		// TLS shutdown can report a peer that already disconnected. The
		// registry revocation is durable and each socket logs its close result.
		_ = d.hub.Close()
		delete(f.displays, id)
	}
	return nil
}
