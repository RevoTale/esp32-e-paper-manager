package main

import (
	"bytes"
	"go.bug.st/serial"
	"io"
	"strings"
	"testing"
)

type diagnosticPort struct{ setupPort }

func (p *diagnosticPort) Write(b []byte) (int, error) {
	if string(b) != "EPDG" {
		return 0, io.ErrUnexpectedEOF
	}
	var frame [28]byte
	copy(frame[:], "EPD1\x07\x03\x02\x01\x03\x1a")
	p.reply.Reset(frame[:])
	return len(b), p.check("write")
}

type emptyProbe struct{}

func (emptyProbe) Read([]byte) (int, error) { return 0, nil }
func TestDiagnostics(t *testing.T) {
	for _, fault := range []string{"open", "timeout", "reset", "write", "read", "success"} {
		p := &diagnosticPort{}
		p.fault = fault
		var out bytes.Buffer
		err := diagnose([]string{"-port", "COM4"}, &out, func(string, *serial.Mode) (serial.Port, error) { return p, p.check("open") })
		if (err == nil) != (fault == "success") {
			t.Fatal(fault, err)
		}
		if err == nil && !strings.Contains(out.String(), "Last failed stage: TLS verification") {
			t.Fatal(out.String())
		}
	}
	for _, args := range [][]string{{}, {"-bogus"}} {
		if diagnose(args, io.Discard, nil) == nil {
			t.Fatal(args)
		}
	}
	for _, r := range []io.Reader{emptyProbe{}, strings.NewReader("wrong123")} {
		if readDiagnostic(r, io.Discard) == nil {
			t.Fatal("missing error")
		}
	}
	if phaseLabel(255) != "unknown stage" {
		t.Fatal("unknown phase")
	}
}

func TestDeviceCommands(t *testing.T) {
	id := strings.Repeat("a", 32)
	op, err := parseOperation([]string{"device", "delete", id})
	if err != nil || op.method != "DELETE" || op.path != "admin/devices/"+id {
		t.Fatal(op, err)
	}
	if run([]string{"diagnose", "-port", "bad"}, nil, io.Discard) == nil {
		t.Fatal("bad port")
	}
}

func TestDiagnosticOutputErrors(t *testing.T) {
	var frame [28]byte
	copy(frame[:], "EPD1\x07\x03\x02\x01\x03")
	for _, writes := range []int{0, 1} {
		if readDiagnostic(bytes.NewReader(frame[:]), &brokenMenu{writes}) != io.ErrClosedPipe {
			t.Fatal(writes)
		}
	}
}
