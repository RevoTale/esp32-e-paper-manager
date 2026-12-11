package screenhub

import (
	"context"
	"testing"
	"time"
)

func TestIdleHeartbeatAndKnownReconnect(t *testing.T) {
	f := deviceTest(t, 1)
	f.hub.UseReceiverTiming()
	if !f.hub.ReceiverTiming() {
		t.Fatal("missing receiver guard")
	}
	ctx := context.Background()
	peer := f.offer(t, 0)
	ready, err := f.hub.WaitReady(ctx)
	if err != nil || ready.NotBefore.After(f.now) {
		t.Fatal("idle panel received startup guard", ready, err)
	}
	if err = f.hub.Send(ctx, f.frame); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		f.now = f.now.Add(heartbeatInterval)
		if _, err = f.hub.WaitReady(ctx); err != nil {
			t.Fatal(err)
		}
	}
	f.hub.disconnect()
	awaitPeer(t, peer)
	peer = f.offer(t, 0)
	if _, err = f.hub.WaitReady(ctx); err != nil || f.sink.commits.Load() != 1 {
		t.Fatal("reconnect repainted", err)
	}
	f.hub.disconnect()
	awaitPeer(t, peer)
}

func TestHeartbeatWakesIdlePumpAndDropsLostSocket(t *testing.T) {
	f := deviceTest(t, 1)
	done := f.offer(t, 0)
	if _, err := f.hub.WaitReady(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Consume the offer notification, then fire the existing scheduled wake.
	<-f.hub.Changed()
	f.hub.timer.Reset(0)
	select {
	case <-f.hub.Changed():
	case <-time.After(time.Second):
		t.Fatal("idle pump never woke")
	}
	if err := f.hub.current.socket.Close(); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(heartbeatInterval)
	if err := f.hub.probe(context.Background()); err == nil || f.hub.Connected() {
		t.Fatal("lost peer still connected", err)
	}
	awaitPeer(t, done)
	if err := f.hub.Close(); err != nil {
		t.Fatal(err)
	}
	f.hub.armHeartbeat()
}
