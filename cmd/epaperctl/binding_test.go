package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"strings"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"github.com/RevoTale/esp32-e-paper-manager/provision"
	"go.bug.st/serial"
)

type bindingPort struct {
	setupPort
	profile   *provision.Response
	mutations *int
}

func (p *bindingPort) Write(q []byte) (int, error) {
	if string(q) == "EPST" {
		p.reply.Reset([]byte("EPSA\x02"))
		return len(q), nil
	}
	if len(q) != 512 || q[4] != 3 {
		return 0, errors.New("expected correlated request")
	}
	op := provision.Operation(q[5])
	switch op {
	case provision.OperationErase:
		*p.profile = provision.Response{}
		*p.mutations++
	case provision.OperationSetManager:
		p.profile.Manager = string(q[72 : 72+binary.BigEndian.Uint16(q[20:22])])
		p.profile.Generation++
		*p.mutations++
	case provision.OperationInspect, provision.OperationInspectManager:
	default:
		return 0, errors.New("unexpected mutation")
	}
	meta := *p.profile
	meta.Operation = provision.OperationInspect
	var b [512]byte
	if err := provision.ESP32Codec().EncodeResponse(b[:], meta); err != nil {
		return 0, err
	}
	b[4], b[5] = 3, byte(op)
	copy(b[392:408], q[486:502])
	binary.BigEndian.PutUint32(b[508:], crc32.ChecksumIEEE(b[:508]))
	p.reply.Reset(b[:])
	return len(q), nil
}
func testBinding() provision.Response {
	return provision.Response{State: provision.StateProvisioned, DeviceID: [16]byte{1}, Manager: "tls://paper.example:443#" + strings.Repeat("d", 64), SSID: "test", Timezone: "UTC", Generation: 1, Auth: provision.AuthWPA2PSK}
}
func TestInstallOverPreviousFirmware(t *testing.T) {
	for _, tc := range []struct {
		mode          string
		wantMutations int
		reject        bool
	}{
		{"blank", 0, false}, {"match", 0, false}, {"decline", 0, true}, {"new-id", 1, false}, {"move", 1, false}, {"corrupt", 1, false},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			target := testBinding()
			p := previousProfile(tc.mode)
			mutations := 0
			a := testInstallActions(t, &p, &mutations)
			err := a.flash("COM1", "", func(reason string) error {
				if strings.Contains(reason, "#") {
					t.Fatal("pin printed")
				}
				if tc.reject {
					return errors.New("cancelled")
				}
				return nil
			})
			if (err != nil) != tc.reject || mutations != tc.wantMutations {
				t.Fatal(err, mutations)
			}
			if tc.reject {
				if p.DeviceID[0] != 2 {
					t.Fatal(p)
				}
				return
			}
			checkRebind(t, tc.mode, p, target)
			p = target // Wi-Fi set from the new kit seed on reboot.
			if err = a.check("COM1"); err != nil {
				t.Fatal(err)
			}
			p.DeviceID[0] = 3
			if a.check("COM1") == nil {
				t.Fatal("wrong display accepted")
			}
		})
	}
}
func previousProfile(mode string) provision.Response {
	p := testBinding()
	switch mode {
	case "blank":
		p = provision.Response{}
	case "corrupt":
		p = provision.Response{State: provision.StateCorrupt}
	case "decline", "new-id":
		p.DeviceID[0] = 2
	case "move":
		p.Manager = "tls://old.example:443#" + strings.Repeat("e", 64)
	}

	return p
}
func testInstallActions(t *testing.T, p *provision.Response, mutations *int) setupActions {
	t.Helper()
	flashed := false

	return configuredActions(sampleArchive(t), nil, io.Discard, func(args []string, _ io.Writer) error {
		if args[4] != "write-flash" {
			t.Fatal(args)
		}
		flashed = true
		return nil
	}, func(string, *serial.Mode) (serial.Port, error) {
		if !flashed {
			t.Fatal("required previous firmware to respond")
		}
		return &bindingPort{profile: p, mutations: mutations}, nil
	})

}
func checkRebind(t *testing.T, mode string, p, target provision.Response) {
	t.Helper()
	if mode == "move" && (p.Generation != 2 || p.Manager != target.Manager || p.SSID != "test") {
		t.Fatal(p)
	}
	if mode == "new-id" && p.State != provision.StateBlank {
		t.Fatal(p)
	}

}

func TestBindingFailures(t *testing.T) {
	target := bootstrap.Record{ID: [16]byte{1}, Endpoint: testBinding().Manager}
	saved := testBinding()
	saved.DeviceID[0] = 2
	if _, err := updateBinding(nil, saved, target, nil); err == nil || !strings.Contains(err.Error(), "-replace-binding") {
		t.Fatal(err)
	}
	if _, err := updateBinding(nil, provision.Response{State: provision.StateUnknown}, target, nil); err == nil {
		t.Fatal("unknown state")
	}
	for _, line := range []string{"y\n", "n\n", ""} {
		c := console{bufio.NewReader(strings.NewReader(line)), io.Discard}
		if (c.confirmBinding("Replace profile?") == nil) != (line == "y\n") {
			t.Fatal(line)
		}
	}
}

func TestInspectClosesSerialOnError(t *testing.T) {
	for _, stage := range []string{"open", "reset", "timeout", "read"} {
		p := &setupPort{fault: stage}
		_, _, err := inspectOnce("COM2", func(string, *serial.Mode) (serial.Port, error) {
			if stage == "open" {
				return nil, io.ErrClosedPipe
			}
			return p, nil
		})
		if err == nil || (stage != "open" && !p.closed) {
			t.Fatal(stage, err)
		}
	}
}

func TestExplicitCLIReplacement(t *testing.T) {
	err := install([]string{"-replace-binding", "-port", "COM1", sampleArchive(t)}, io.Discard, func([]string, io.Writer) error { return nil }, nil, func(_ string, _ bootstrap.Record, confirm func(string) error) error { return confirm("test") })
	if err != nil {
		t.Fatal(err)
	}
}

// A missing receipt or a stale post-reboot profile cannot confirm replacement.
func TestBindingReadbackFailsClosed(t *testing.T) {
	target := bootstrap.Record{ID: [16]byte{1}, Endpoint: testBinding().Manager}
	for _, fault := range []string{"probe", "erase", "readback", "mismatch", "changed"} {
		probes := 0
		err := reconcileBinding(target, func(string) error { return nil }, func() (bindingSession, provision.Response, error) {
			probes++
			if fault == "probe" || (probes == 2 && fault == "readback") {
				return bindingSession{}, provision.Response{}, io.ErrUnexpectedEOF
			}
			p := testBinding()
			p.DeviceID[0] = 2
			return bindingSession{device: failingBinding{fault, p}, close: func() {}}, p, nil
		})
		if err == nil || probes > 2 {
			t.Fatal(fault, err, probes)
		}
	}
}

type failingBinding struct {
	fault  string
	before provision.Response
}

func (f failingBinding) Execute(req provision.Request) (provision.Response, error) {
	if req.Operation == provision.OperationInspect {
		if f.fault == "changed" {
			f.before.Generation++
		}
		return f.before, nil
	}
	if f.fault == "erase" {
		return provision.Response{}, io.ErrUnexpectedEOF
	}
	return provision.Response{}, nil
}
func (failingBinding) SetManager(string) (provision.Response, error) {
	panic("unexpected endpoint change")
}
