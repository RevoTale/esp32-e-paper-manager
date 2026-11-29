package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"time"

	"go.bug.st/serial"
)

// A read-only probe bypasses display ownership so checking cannot interrupt Wi-Fi.
func waitForManager(port string, out io.Writer, open openSerial) error {
	p, err := open(port, &serial.Mode{BaudRate: 115200, InitialStatusBits: &serial.ModemOutputBits{}})
	if err != nil {
		return err
	}
	defer func() { _ = p.Close() }()
	if err = p.SetReadTimeout(800 * time.Millisecond); err != nil {
		return err
	}
	return observeSetup(func() (byte, error) {
		if err := p.ResetInputBuffer(); err != nil {
			return 0, err
		}
		if _, err := p.Write([]byte("EPST")); err != nil {
			return 0, err
		}
		var reply [5]byte
		for n := 0; n < len(reply); {
			count, err := p.Read(reply[n:])
			if err != nil {
				return 0, err
			}
			if count == 0 {
				return 0, nil
			}
			n += count
		}
		if !bytes.Equal(reply[:4], []byte("EPSA")) {
			return 0, nil
		}
		return reply[4], nil
	}, out, time.After(90*time.Second), func() { time.Sleep(time.Second) })
}

func observeSetup(probe func() (byte, error), out io.Writer, deadline <-chan time.Time, pause func()) error {
	wifiSeen := false
	for {
		select {
		case <-deadline:
			return errors.New("manager connection unconfirmed; check Wi-Fi and manager address. To retry Wi-Fi, choose option 2")
		default:
		}
		state, err := probe()
		if err != nil {
			return err
		}
		if state >= 1 && state <= 2 && !wifiSeen {
			if _, err = fmt.Fprintln(out, "Wi-Fi connected."); err != nil {
				return err
			}
			wifiSeen = true
		}
		if state == 2 {
			_, err = fmt.Fprintln(out, "Authenticated manager connection confirmed.")
			return err
		}
		pause()
	}
}
