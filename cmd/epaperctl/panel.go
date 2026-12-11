package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/internal/flashpackage"
	"github.com/RevoTale/esp32-e-paper-manager/internal/panelcatalog"
	"go.bug.st/serial"
)

func (c console) selectPanel() (string, error) {
	for _, p := range panelcatalog.All() {
		if _, err := fmt.Fprintf(c.output, "%s (%d × %d)\n", p.Name, p.Width, p.Height); err != nil {
			return "", err
		}
	}
	name, err := c.ask("Enter the exact panel model and revision from the list: ")
	if err != nil {
		return "", err
	}
	if _, ok := panelcatalog.Named(name); !ok {
		return "", errors.New("unknown panel model")
	}
	return name, nil
}

// An old package has no reserved model sector. Never write an extra segment for it.
func withPanel(segments []flashpackage.Segment, name string) ([]flashpackage.Segment, error) {
	if name == "" {
		return segments, nil
	}
	p, ok := panelcatalog.Named(name)
	if !ok {
		return nil, errors.New("unknown panel model")
	}
	table := segments[1].Data
	for len(table) >= 32 && table[0] == 0xaa && table[1] == 0x50 {
		if isPanelPartition(table[:32]) {
			return append(segments, panelSegment(p.ID)), nil
		}
		table = table[32:]
	}
	return nil, errors.New("package has no Rev3 panel selection partition")
}
func isPanelPartition(entry []byte) bool {
	return entry[2] == 1 && entry[3] == 0x42 && binary.LittleEndian.Uint32(entry[4:8]) == 0x3f1000 &&
		binary.LittleEndian.Uint32(entry[8:12]) == 4096 && string(bytes.TrimRight(entry[12:28], "\x00")) == "panel" &&
		binary.LittleEndian.Uint32(entry[28:]) == 0
}
func panelSegment(id uint32) flashpackage.Segment {
	data := make([]byte, 12)
	copy(data, "EPM1")
	binary.BigEndian.PutUint32(data[4:], id)
	binary.BigEndian.PutUint32(data[8:], crc32.ChecksumIEEE(data[:8]))
	return flashpackage.Segment{Name: "panel.bin", Offset: 0x3f1000, Data: data}
}

func panelCommand(args []string, out io.Writer, open openSerial) error {
	fs := flag.NewFlagSet("panel", flag.ContinueOnError)
	port := fs.String("port", "", "local serial device")
	model := fs.String("model", "", "exact panel model from setup")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || !localPort(*port) {
		return errors.New("usage: epaperctl panel -port PORT -model MODEL")
	}
	return savePanel(*port, *model, out, open)
}
func savePanel(port, name string, out io.Writer, open openSerial) error {
	p, ok := panelcatalog.Named(name)
	if !ok {
		return errors.New("unknown panel model")
	}
	var packet [28]byte
	copy(packet[:], "EPP1")
	rand.Read(packet[4:20])
	binary.BigEndian.PutUint32(packet[20:], p.ID)
	binary.BigEndian.PutUint32(packet[24:], crc32.ChecksumIEEE(packet[:24]))
	if err := usbSettingsExchange(port, packet[:], open, verifyPanelReply); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "Saved panel %s. Power down, connect the matching panel, then power up.\n", name)
	return err
}
func verifyPanelReply(reply, q []byte) error {
	if !bytes.Equal(reply[4:24], q[4:24]) || binary.BigEndian.Uint32(reply[24:]) != crc32.ChecksumIEEE(reply[:24]) {
		return errors.New("uncorrelated panel confirmation")
	}
	if string(reply[:4]) != "EPPA" {
		return errors.New("receiver could not save this panel model")
	}
	return nil
}
func usbSettingsExchange(port string, q []byte, open openSerial, verify func([]byte, []byte) error) error {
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
	return settingsReceipt(device, q, time.Now().Add(15*time.Second), verify)
}
