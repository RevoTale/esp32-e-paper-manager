//go:build !tinygo

package screenhub

import (
	"context"
	"time"
)

const heartbeatInterval = 20 * time.Second

// The timer only wakes the pump. A single owner performs all encrypted I/O.
func (h *Hub) armHeartbeat() {
	h.nextProbe = h.now().Add(heartbeatInterval)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	if h.timer != nil {
		h.timer.Stop()
	}
	h.timer = time.AfterFunc(heartbeatInterval, func() {
		select {
		case h.changed <- struct{}{}:
		default:
		}
	})
}

func (h *Hub) probe(ctx context.Context) error {
	if h.nextProbe.IsZero() || h.now().Before(h.nextProbe) {
		return nil
	}
	socket := h.current.socket
	stop := context.AfterFunc(ctx, func() { _ = socket.Close() })
	defer stop()
	if err := h.client.Probe(); err != nil {
		h.disconnect()
		return err
	}
	h.armHeartbeat()
	return nil
}

// ReceiverTiming tells the pump that portable startup uses the authenticated
// receiver's remaining cooldown. Fixed transports keep their historical guard.
func (h *Hub) ReceiverTiming() bool { return h.receiverTiming }
func (h *Hub) UseReceiverTiming()   { h.receiverTiming = true }

func (h *Hub) initialCooldown() {
	if !h.receiverTiming {
		if h.floor.IsZero() {
			h.cooldown()
		}
		return
	}
	now := h.now()
	remaining := time.Duration(h.client.CooldownMS()) * time.Millisecond
	physical := time.Duration(h.caps.MinimumFullMS) * time.Millisecond
	elapsed := max(time.Duration(0), physical-remaining)
	normal := max(remaining, h.cadence.Policy.Normal-elapsed)
	urgent := max(remaining, h.cadence.Policy.Urgent-elapsed)
	if deadline := now.Add(normal); deadline.After(h.floor) {
		h.floor = deadline
	}
	if deadline := now.Add(urgent); deadline.After(h.cadence.Urgent) {
		h.cadence.Urgent = deadline
	}
}

func (h *Hub) checkBaseline() error {
	if !h.receiverTiming || h.client.Baseline() == ([32]byte{}) {
		return nil
	}
	if err := h.client.VerifyBaseline(); err != nil {
		h.disconnect()
		return err
	}
	return nil
}
