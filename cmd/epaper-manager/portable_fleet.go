package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/engine"
	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
	"github.com/RevoTale/esp32-e-paper-manager/manager"
	"github.com/RevoTale/esp32-e-paper-manager/refreshpolicy"
	"github.com/RevoTale/esp32-e-paper-manager/screenhub"
)

type portableScreen struct {
	screen *manager.Screen
	hub    *screenhub.Hub
	api    *manager.ScreenAPI
	pump   *manager.ScreenPump
}

type portableFleet struct {
	ctx      context.Context
	reg      *onboarding.Registry
	conf     screenConfig
	token    []byte
	mu       sync.Mutex
	displays map[[16]byte]*portableScreen
	workers  sync.WaitGroup
}

func (f *portableFleet) display(id [16]byte, key [32]byte) (*portableScreen, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ctx.Err(); err != nil {
		return nil, err
	}
	if d := f.displays[id]; d != nil {
		return d, nil
	}
	d, err := f.newDisplay(id, key)
	if err != nil {
		return nil, err
	}
	f.displays[id] = d
	f.workers.Go(func() { defer func() { _ = d.hub.Close() }(); _ = d.pump.Run(f.ctx) })
	return d, nil
}

func (f *portableFleet) newDisplay(id [16]byte, key [32]byte) (*portableScreen, error) {
	c := f.conf
	device, err := f.reg.Device(id)
	if err != nil {
		return nil, err
	}
	if device.Timezone != "" {
		c.timezone = device.Timezone
	}
	zone, err := time.LoadLocation(c.timezone)
	if err != nil {
		return nil, err
	}
	renderer, err := engine.New()
	if err != nil {
		return nil, err
	}
	s, err := manager.NewScreenWithOptions(renderer, c.size, c.policy, manager.ScreenOptions{Zone: zone, MaintenanceInterval: c.maintenance, Partial: c.partial.options()})
	if err != nil {
		return nil, err
	}
	h, err := screenhub.New(screenhub.Config{ID: id, Key: key, Size: c.size, Profile: 1, ProfileVersion: 1})
	if err != nil {
		return nil, err
	}
	p, err := manager.NewScreenPumpWithPolicy(s, h, refreshpolicy.Policy{Normal: c.interval, Urgent: c.urgent})
	if err != nil {
		return nil, err
	}
	if c.partial.enabled {
		if err = p.ConfigurePartial(c.partial.policy); err != nil {
			return nil, err
		}
	}
	var epoch [16]byte
	if _, err = rand.Read(epoch[:]); err != nil {
		return nil, err
	}
	api, err := manager.NewScreenAPI(s, f.token, epoch, time.Now)
	if err != nil {
		return nil, err
	}
	return &portableScreen{s, h, api, p}, nil
}

func (f *portableFleet) offer(ctx context.Context, id [16]byte, key [32]byte, conn net.Conn) error {
	d, err := f.display(id, key)
	if err != nil {
		return err
	}
	return d.hub.Offer(ctx, conn)
}

func (f *portableFleet) status(id [16]byte) (bool, manager.ScreenStatus) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if d := f.displays[id]; d != nil {
		return d.hub.Connected(), d.screen.Status()
	}
	return false, manager.ScreenStatus{}
}

// The original single-display API needs no selector. Multi-display adapters
// select an enrolled ID explicitly so a frame cannot go to a different panel.
func (f *portableFleet) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Values("Authorization")
	if len(auth) != 1 || subtle.ConstantTimeCompare([]byte(auth[0]), append([]byte("Bearer "), f.token...)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := f.selectDevice(r.Header.Values("X-Epaper-Device"))
	if err != nil {
		http.Error(w, "select an enrolled display", http.StatusConflict)
		return
	}
	key, err := f.reg.DeviceKey(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	d, err := f.display(id, key)
	if err != nil {
		http.Error(w, "display unavailable", 503)
		return
	}
	d.api.ServeHTTP(w, r)
}

func (f *portableFleet) selectDevice(values []string) ([16]byte, error) {
	var id [16]byte
	if len(values) == 0 {
		return f.reg.OnlyEnrolled()
	}
	if len(values) != 1 || len(values[0]) != 32 {
		return id, errors.New("invalid display ID")
	}
	_, err := hex.Decode(id[:], []byte(values[0]))
	return id, err
}
