package main

import (
	"bytes"
	"errors"
	"go.bug.st/serial"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTerminalSetup(t *testing.T) {
	for _, test := range []struct {
		keys, want string
		fail       bool
	}{
		{"1\n1\n7.5-v2\ny\nHome WiFi\n", "flash wifi check", false},
		{"2\n1\nHome WiFi\n", "wifi check", false},
		{"1\n1\n7.5-v2\nN\n", "", true}, {"3\n", "", true}, {"3\n1\n2.13-d\n", "panel", false}, {"3\n1\ninvalid\n", "", true}, {"1\n9\n", "", true},
		{"", "", true}, {"1\n", "", true}, {"1\n1\n", "", true}, {"2\n1\n", "", true},
	} {
		var calls []string
		a := setupActions{func() ([]string, error) { return []string{"invalid", "COM4"}, nil }, func(p, model string, _ func(string) error) error { calls = append(calls, "flash"); return nil }, func(p, s string) error {
			if p != "COM4" || s != "Home WiFi" {
				t.Fatal(p, s)
			}
			calls = append(calls, "wifi")
			return nil
		}, func(p string) error { calls = append(calls, "check"); return nil }, func(p, m string) error { calls = append(calls, "panel"); return nil }}
		err := setup(strings.NewReader(test.keys), io.Discard, a)
		if (err != nil) != test.fail || strings.Join(calls, " ") != test.want {
			t.Fatal(test, err, calls)
		}
	}
}
func TestTerminalFailures(t *testing.T) {
	fail := io.ErrUnexpectedEOF
	for _, stage := range []string{"list", "empty", "flash", "wifi", "check", "menu", "ports", "prompt", "written"} {
		check := func(name string) error {
			if stage == name {
				return fail
			}
			return nil
		}
		a := setupActions{func() ([]string, error) {
			if stage == "empty" {
				return nil, nil
			}
			return []string{"COM1"}, check("list")
		}, func(string, string, func(string) error) error { return check("flash") }, func(string, string) error { return check("wifi") }, func(string) error { return check("check") }, nil}
		out := io.Writer(io.Discard)
		if n, ok := map[string]int{"menu": 0, "ports": 1, "prompt": 2, "written": 4}[stage]; ok {
			out = &brokenMenu{remaining: n}
		}
		if err := setup(strings.NewReader("1\n1\n7.5-v2\ny\nnet\n"), out, a); err == nil {
			t.Fatal(stage)
		}
	}
}

type statusPort struct {
	setupPort
	frame []byte
}

func (p *statusPort) Write(q []byte) (int, error) {
	if string(q) != "EPST" {
		return 0, io.ErrUnexpectedEOF
	}
	p.reply.Reset(p.frame)
	return len(q), p.check("write")
}
func TestUSBSetupStatus(t *testing.T) {
	for _, fault := range []string{"open", "timeout", "reset", "write", "read", "ok"} {
		p := &statusPort{frame: []byte("EPSA\x02")}
		p.fault = fault
		var out bytes.Buffer
		err := waitForManager("COM2", &out, func(_ string, _ *serial.Mode) (serial.Port, error) { return p, p.check("open") })
		if (err == nil) != (fault == "ok") {
			t.Fatal(fault, err)
		}
		if fault == "ok" && (!p.closed || !strings.Contains(out.String(), "manager connection confirmed")) {
			t.Fatal(out.String())
		}
	}
}
func TestObserveSetup(t *testing.T) {
	var out bytes.Buffer
	calls := 0
	if err := observeSetup(func() (byte, error) {
		calls++
		if calls == 3 {
			return 2, nil
		}
		return 1, nil
	}, &out, nil, func() {}); err != nil || strings.Count(out.String(), "Wi-Fi connected.") != 1 {
		t.Fatal(err, out.String())
	}
	ch := make(chan time.Time, 1)
	ch <- time.Now()
	if err := observeSetup(nil, io.Discard, ch, nil); err == nil {
		t.Fatal("missing timeout")
	}
	if err := observeSetup(func() (byte, error) { return 1, nil }, &brokenMenu{}, nil, nil); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestSetupEntrypointAndBundledTools(t *testing.T) {
	old := os.Stdin
	os.Stdin = passwordInput(t, "cancel\n")
	defer func() { os.Stdin = old }()
	if err := run([]string{"setup"}, os.Getenv, io.Discard); err == nil || err.Error() != "choose 1, 2 or 3" {
		t.Fatal(err)
	}
	base := filepath.Dir(sampleArchive(t))
	for _, platform := range []string{"windows", "linux"} {
		a := kitActions(base, platform, os.Stdin, io.Discard)
		if err := a.flash("COM3", "7.5-v2", nil); !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		if err := a.wifi("COM3", "local"); err == nil {
			t.Fatal("accepted visible password input")
		}
		// A nonexistent device must not report an authenticated session.
		if err := a.check("/dev/epaper-absent-fixture"); err == nil {
			t.Fatal("unexpected device")
		}
	}
}

type bootingPort struct {
	statusPort
	polls int
}

func (p *bootingPort) Write(q []byte) (int, error) {
	p.polls++
	switch p.polls {
	case 1:
		p.frame = nil
	case 2:
		p.frame = []byte("noise")
	default:
		p.frame = []byte("EPSA\x02")
	}
	return p.statusPort.Write(q)
}
func (p *bootingPort) Read(b []byte) (int, error) {
	if p.reply.Len() == 0 {
		return 0, nil
	}
	return p.reply.Read(b[:1])
}
func TestSetupObservesRebootThenSession(t *testing.T) {
	p := new(bootingPort)
	if err := waitForManager("COM7", io.Discard, func(string, *serial.Mode) (serial.Port, error) { return p, nil }); err != nil || p.polls != 3 {
		t.Fatal(err, p.polls)
	}
}
