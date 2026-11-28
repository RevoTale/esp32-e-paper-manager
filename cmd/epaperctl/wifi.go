package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"time"
	"unicode/utf8"

	"go.bug.st/serial"
	"golang.org/x/term"
)

// Wi-Fi credentials travel only over the operator-selected local serial port.
type openSerial func(string, *serial.Mode) (serial.Port, error)

func wifi(args []string, stdin *os.File, out io.Writer, open openSerial) error {
	f := flag.NewFlagSet("wifi", flag.ContinueOnError)
	port := f.String("port", "", "local serial device")
	ssid := f.String("ssid", "", "destination Wi-Fi name")
	piped := f.Bool("password-stdin", false, "read password from a pipe or private file")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || !localPort(*port) || *ssid == "" {
		return errors.New("usage: epaperctl wifi -port LOCAL_SERIAL_PATH -ssid NAME [-password-stdin]")
	}
	pass, err := wifiPassword(stdin, out, *piped)
	if err != nil {
		return err
	}
	defer clear(pass)
	packet, err := wifiRequest([]byte(*ssid), pass)
	if err != nil {
		return err
	}
	defer clear(packet[:])
	return sendWiFi(*port, packet[:], out, open)
}
func sendWiFi(port string, packet []byte, out io.Writer, open openSerial) error {
	device, err := open(port, &serial.Mode{BaudRate: 115200, InitialStatusBits: &serial.ModemOutputBits{}})
	if err != nil {
		return err
	}
	defer func() { _ = device.Close() }()
	if err = device.SetReadTimeout(500 * time.Millisecond); err != nil {
		return err
	}
	if err = device.ResetInputBuffer(); err != nil {
		return err
	}
	if err = wifiExchange(device, packet[:], time.Now().Add(15*time.Second)); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Wi-Fi saved on the display. Check manager status after reconnect.")
	return err
}
func wifiPassword(stdin *os.File, out io.Writer, piped bool) ([]byte, error) {
	tty := term.IsTerminal(int(stdin.Fd()))
	if piped && !tty {
		raw, err := io.ReadAll(io.LimitReader(stdin, 66))
		if err != nil {
			clear(raw)
			return nil, err
		}
		return bytes.TrimSuffix(bytes.TrimSuffix(raw, []byte("\n")), []byte("\r")), nil
	}
	if piped || !tty {
		return nil, errors.New("use a terminal for hidden input or -password-stdin with a pipe")
	}
	if _, err := fmt.Fprint(out, "Wi-Fi password (hidden): "); err != nil {
		return nil, err
	}
	return term.ReadPassword(int(stdin.Fd()))
}
func wifiRequest(ssid, pass []byte) ([128]byte, error) {
	var q [128]byte
	if !wifiText(ssid, 1, 32) || !wifiText(pass, 8, 63) {
		return q, errors.New("invalid Wi-Fi name or password length/encoding")
	}
	copy(q[:4], "EPW1")
	if _, err := rand.Read(q[4:20]); err != nil {
		return q, err
	}
	q[20], q[21] = byte(len(ssid)), byte(len(pass))
	copy(q[22:54], ssid)
	copy(q[54:117], pass)
	binary.BigEndian.PutUint32(q[124:], crc32.ChecksumIEEE(q[:124]))
	return q, nil
}
func wifiText(value []byte, minLen, maxLen int) bool {
	return len(value) >= minLen && len(value) <= maxLen && utf8.Valid(value) && bytes.IndexFunc(value, func(r rune) bool { return r < 32 || r == 127 }) < 0
}
func wifiExchange(port io.ReadWriter, q []byte, until time.Time) error {
	n, err := port.Write(q)
	if err != nil {
		return err
	}
	if n != len(q) {
		return io.ErrShortWrite
	}
	var reply [28]byte
	for n = 0; n < len(reply); {
		if time.Now().After(until) {
			return errors.New("no USB confirmation; inspect the device before retrying")
		}
		got, err := port.Read(reply[n:])
		if err != nil {
			return err
		}
		n += got
	}
	return verifyWiFiReply(reply[:], q)
}
func verifyWiFiReply(reply, q []byte) error {
	if string(reply[:4]) != "EPWA" || subtle.ConstantTimeCompare(reply[4:20], q[4:20]) != 1 ||
		binary.BigEndian.Uint32(reply[24:]) != crc32.ChecksumIEEE(reply[:24]) || !bytes.Equal(reply[21:24], []byte{0, 0, 0}) {
		return errors.New("invalid USB confirmation")
	}
	if reply[20] != 0 {
		return errors.New("device could not store Wi-Fi settings")
	}
	return nil
}
