package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/RevoTale/esp32-e-paper-manager/internal/adminserver"
	"github.com/RevoTale/esp32-e-paper-manager/internal/managersetup"
	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
	"golang.org/x/net/netutil"
)

func runPortable(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return servePortable(ctx, args)
}

func servePortable(parent context.Context, args []string) error {
	f := flag.NewFlagSet("serve", flag.ContinueOnError)
	data := f.String("data", "/data", "persistent manager directory")
	admin := f.String("admin-listen", "127.0.0.1:8080", "private management address")
	device := f.String("device-listen", ":9757", "device TLS listener")
	var conf screenConfig
	displayFlags(f, &conf)
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("unexpected serve arguments")
	}
	conf.transport, conf.trusted, conf.refreshPolicy = "wifi", true, true
	if err := validateScreen(conf); err != nil {
		return err
	}
	stateDir := filepath.Join(*data, "portable")
	settings, err := onboarding.OpenSettings(stateDir, os.Getenv("EPAPER_PUBLIC_ENDPOINT"))
	if err != nil {
		return err
	}
	reg, err := onboarding.OpenRegistry(stateDir)
	if err != nil {
		return err
	}
	dir := filepath.Join(stateDir, "credentials")
	if err = managersetup.PrepareAPI(dir); err != nil {
		return err
	}
	token, err := readSecret(filepath.Join(dir, "api-token"))
	if err != nil {
		return err
	}
	defer clear(token)
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	fleet := &portableFleet{ctx: ctx, conf: conf, reg: reg, token: token, displays: make(map[[16]byte]*portableScreen)}
	handler := adminserver.New(settings, reg, "/usr/share/epaper/firmware", os.Getenv("EPAPER_ADMIN_PASSWORD"), fleet.status, adminserver.Operations{Stats: fleet.stats, Remove: fleet.remove})
	done := make(chan error, 3)
	go func() { done <- portableHTTP(ctx, httpServer(*admin, handler), "", "") }()
	go func() {
		done <- portableHTTP(ctx, httpServer("127.0.0.1:8443", fleet), filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key"))
	}()
	go func() { done <- fleet.listen(ctx, *device, settings) }()
	err = screenStopError(<-done)
	cancel()
	for range 2 {
		err = errors.Join(err, screenStopError(<-done))
	}
	fleet.mu.Lock()
	fleet.closed = true
	fleet.mu.Unlock()
	fleet.workers.Wait()
	return err
}

func portableHTTP(ctx context.Context, s *http.Server, cert, key string) error {
	l, err := listenTCP("tcp", s.Addr)
	if err != nil {
		return err
	}
	defer func() { _ = l.Close() }()
	l = netutil.LimitListener(l, maxHTTPSConnections)
	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()
	if cert != "" {
		return s.ServeTLS(l, cert, key)
	}
	return s.Serve(l)
}

func (f *portableFleet) listen(ctx context.Context, address string, settings *onboarding.Settings) error {
	l, err := listenTCP("tcp", address)
	if err != nil {
		return err
	}
	defer func() { _ = l.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	conf := &tls.Config{MinVersion: tls.VersionTLS13, GetCertificate: settings.TLSCertificate, SessionTicketsDisabled: true}
	var handshakes sync.WaitGroup
	defer handshakes.Wait()
	slots := make(chan struct{}, 8)
	for {
		conn, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		select {
		case slots <- struct{}{}:
			handshakes.Go(func() { defer func() { <-slots }(); f.accept(ctx, conn, conf) })
		default:
			_ = conn.Close()
		}
	}
}

func (f *portableFleet) accept(ctx context.Context, conn net.Conn, config *tls.Config) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := f.reg.AcceptDevice(ctx, tls.Server(conn, config), f.offer); err != nil {
		if ctx.Err() == nil {
			slog.Warn("device connection failed", "error", err)
		}
		_ = conn.Close()
	}
}
