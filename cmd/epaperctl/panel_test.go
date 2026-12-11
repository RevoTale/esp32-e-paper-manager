package main

import (
	"bytes"
	"encoding/binary"
	"github.com/RevoTale/esp32-e-paper-manager/internal/flashpackage"
	"go.bug.st/serial"
	"hash/crc32"
	"io"
	"testing"
)

func testPartition() []byte {
	entry := make([]byte, 32)
	copy(entry, []byte{0xaa, 0x50, 1, 0x42})
	binary.LittleEndian.PutUint32(entry[4:], 0x3f1000)
	binary.LittleEndian.PutUint32(entry[8:], 4096)
	copy(entry[12:], "panel")
	return entry
}
func TestFlashPanelSelection(t *testing.T) {
	segments := []flashpackage.Segment{{}, {Data: append(make([]byte, 0), testPartition()...)}}
	got, err := withPanel(segments, "2.13-d")
	if err != nil {
		t.Fatal(err)
	}
	p := got[2]
	if p.Offset != 0x3f1000 || string(p.Data[:4]) != "EPM1" || binary.BigEndian.Uint32(p.Data[4:]) != 8 || binary.BigEndian.Uint32(p.Data[8:]) != crc32.ChecksumIEEE(p.Data[:8]) {
		t.Fatal(p)
	}
	if _, err = withPanel(segments, "unknown"); err == nil {
		t.Fatal("accepted unknown model")
	}
	segments[1].Data[3]++
	if _, err = withPanel(segments, "2.13-d"); err == nil {
		t.Fatal("wrote to unallocated sector")
	}
}

type panelPort struct {
	setupPort
	response string
}

func (p *panelPort) Write(q []byte) (int, error) {
	if len(q) != 28 || string(q[:4]) != "EPP1" || binary.BigEndian.Uint32(q[20:]) != 8 || crc32.ChecksumIEEE(q[:24]) != binary.BigEndian.Uint32(q[24:]) {
		return 0, io.ErrUnexpectedEOF
	}
	ack := bytes.Clone(q)
	copy(ack, p.response)
	binary.BigEndian.PutUint32(ack[24:], crc32.ChecksumIEEE(ack[:24]))
	if p.response == "bad!" {
		ack[4]++
	}
	p.reply.Reset(ack)
	return len(q), nil
}
func TestChangePanelOnly(t *testing.T) {
	for _, ack := range []string{"EPPA", "EPPE", "bad!"} {
		port := &panelPort{response: ack}
		open := func(string, *serial.Mode) (serial.Port, error) { return port, nil }
		err := panelCommand([]string{"-model", "2.13-d", "-port", "COM1"}, io.Discard, open)
		if (err == nil) != (ack == "EPPA") || !port.closed {
			t.Fatal(ack, err)
		}
	}
	for _, args := range [][]string{{"-bad"}, {}, {"-port", "COM1", "-model", "x"}} {
		if panelCommand(args, io.Discard, nil) == nil {
			t.Fatal(args)
		}
	}
}
