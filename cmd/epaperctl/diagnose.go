package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"go.bug.st/serial"
	"io"
	"time"
)

var networkPhases = [...]string{"waiting for setup", "Wi-Fi join", "TCP connect", "TLS verification", "bootstrap enrollment", "device authentication", "authenticated session", "retry backoff", "DNS resolution", "manager certificate pin mismatch", "certificate validation", "radio initialization"}

func phaseLabel(v byte) string {
	if int(v) >= len(networkPhases) {
		return "unknown stage"
	}
	return networkPhases[v]
}
func diagnose(args []string, out io.Writer, open openSerial) error {
	flags := flag.NewFlagSet("diagnose", flag.ContinueOnError)
	path := flags.String("port", "", "ESP32 USB serial port")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || !localPort(*path) {
		return errors.New("usage: epaperctl diagnose -port PORT")
	}
	port, err := open(*path, &serial.Mode{BaudRate: 115200, InitialStatusBits: &serial.ModemOutputBits{}})
	if err != nil {
		return err
	}
	defer func() { _ = port.Close() }()
	if err = port.SetReadTimeout(time.Second); err != nil {
		return err
	}
	if err = port.ResetInputBuffer(); err != nil {
		return err
	}
	if _, err = port.Write([]byte("EPDG")); err != nil {
		return err
	}
	return readDiagnostic(port, out)
}
func readDiagnostic(port io.Reader, out io.Writer) error {
	var frame [28]byte
	for offset := 0; offset < len(frame); {
		n, err := port.Read(frame[offset:])
		if err != nil {
			return err
		}
		if n == 0 {
			return errors.New("no diagnostic reply; check USB port and firmware version")
		}
		offset += n
	}
	if string(frame[:4]) != "EPD1" {
		return errors.New("unexpected diagnostic response")
	}
	last := "none"
	if frame[6] > 0 {
		last = phaseLabel(frame[5])
	}
	_, err := fmt.Fprintf(out, "Wi-Fi online: %t\nCurrent stage: %s\nLast failed stage: %s\nFailures since boot: %d\n", frame[7] == 1, phaseLabel(frame[4]), last, frame[6])
	if err != nil {
		return err
	}
	for i := 8; i < len(frame) && frame[i] != 0; i += 5 {
		if _, err = fmt.Fprintf(out, "At uptime %ds: %s failed\n", binary.LittleEndian.Uint32(frame[i+1:i+5]), phaseLabel(frame[i])); err != nil {
			return err
		}
	}
	return nil
}
