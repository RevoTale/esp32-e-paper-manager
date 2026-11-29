package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestMacPortSelection(t *testing.T) {
	ports := []string{"/dev/cu.Bluetooth-Incoming-Port", "/dev/cu.debug-console"}
	if _, err := chooseMacPort(ports, strings.NewReader("1\n"), io.Discard); err == nil {
		t.Fatal("accepted non-USB ports")
	}
	ports = append(ports, "/dev/cu.usbserial-1", "/dev/cu.wchusbserial1", "/dev/cu.SLAB_USBtoUART", "/dev/cu.usbmodem1")
	var menu bytes.Buffer
	got, err := chooseMacPort(ports, strings.NewReader("2\n"), &menu)
	if err != nil || got != ports[3] || strings.Contains(menu.String(), "Bluetooth") {
		t.Fatal(got, err, menu.String())
	}
	for _, choice := range []string{"", "\n", "-1\n", "5\n", "bad\n"} {
		if _, err := chooseMacPort(ports, strings.NewReader(choice), io.Discard); err == nil {
			t.Fatal("accepted", choice)
		}
	}
}

type brokenMenu struct{ remaining int }

func (w *brokenMenu) Write(p []byte) (int, error) {
	if w.remaining == 0 {
		return 0, io.ErrClosedPipe
	}
	w.remaining--
	return len(p), nil
}

func TestMacPortMenuWriteFailure(t *testing.T) {
	for _, writes := range []int{0, 1} {
		_, err := chooseMacPort([]string{"/dev/cu.usbmodem1"}, strings.NewReader("1\n"), &brokenMenu{writes})
		if err != io.ErrClosedPipe {
			t.Fatalf("after %d successful writes: %v", writes, err)
		}
	}
}
