package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"strings"
	"testing"

	"time"

	"go.bug.st/serial"
)

// Emulate the device's EPWA reply, including the per-request nonce.
type setupPort struct {
	serial.Port
	request []byte
	reply   bytes.Reader
	fault   string
	closed  bool
}

func (p *setupPort) Close() error {
	p.closed = true
	return nil
}
func (p *setupPort) ResetInputBuffer() error            { return p.check("reset") }
func (p *setupPort) SetReadTimeout(time.Duration) error { return p.check("timeout") }
func (p *setupPort) check(stage string) error {
	if p.fault == stage {
		return io.ErrUnexpectedEOF
	}
	return nil
}
func (p *setupPort) Write(q []byte) (int, error) {
	if p.fault == "short" {
		return 1, nil
	}
	if err := p.check("write"); err != nil {
		return 0, err
	}
	p.request = bytes.Clone(q)
	var ack [28]byte
	copy(ack[:4], "EPWA")
	copy(ack[4:20], q[4:20])
	binary.BigEndian.PutUint32(ack[24:], crc32.ChecksumIEEE(ack[:24]))
	p.reply.Reset(ack[:])
	return len(q), nil
}
func (p *setupPort) Read(b []byte) (int, error) {
	if err := p.check("read"); err != nil {
		return 0, err
	}
	return p.reply.Read(b)
}

func TestWiFiPasswordOverLocalUSB(t *testing.T) {
	for _, stage := range []string{"success", "open", "timeout", "reset", "short", "write", "read"} {
		t.Run(stage, func(t *testing.T) {
			const pass = "synthetic-passphrase"
			port := &setupPort{fault: stage}
			in := passwordInput(t, pass+"\r\n")
			var output bytes.Buffer
			err := wifi([]string{"-port", "/dev/ttyUSB0", "-ssid", "visiting", "-password-stdin"}, in, &output, port.opener(t))
			if (err == nil) != (stage == "success") || port.closed != (stage != "open") {
				t.Fatal("unexpected exchange result", err)
			}
			if strings.Contains(output.String(), pass) || (err != nil && strings.Contains(err.Error(), pass)) {
				t.Fatal("printed password")
			}
			if stage == "success" && (string(port.request[54:54+len(pass)]) != pass || !strings.Contains(output.String(), "saved")) {
				t.Fatal("missing password or receipt")
			}
		})
	}
}
func (port *setupPort) opener(t *testing.T) openSerial {
	return func(path string, mode *serial.Mode) (serial.Port, error) {
		if path != "/dev/ttyUSB0" || mode.BaudRate != 115200 || mode.InitialStatusBits == nil || mode.InitialStatusBits.DTR || mode.InitialStatusBits.RTS {
			t.Fatal("unexpected serial configuration")
		}
		if port.fault == "open" {
			return nil, errors.New("unavailable")
		}
		return port, nil
	}
}

func passwordInput(t *testing.T, value string) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	if _, err = io.WriteString(w, value); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	return r
}
