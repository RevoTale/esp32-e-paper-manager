package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"io"
	"testing"
	"time"
)

type wifiPort struct {
	io.Reader
	io.Writer
}

func TestUSBWiFiReceipt(t *testing.T) {
	q, err := wifiRequest([]byte("visiting"), []byte("synthetic-pass"))
	if err != nil {
		t.Fatal(err)
	}
	if string(q[:4]) != "EPW1" || q[20] != 8 || q[21] != 14 || binary.BigEndian.Uint32(q[124:]) != crc32.ChecksumIEEE(q[:124]) {
		t.Fatal("request format")
	}
	if _, err := wifiRequest(nil, []byte("abcdefgh")); err == nil {
		t.Fatal("empty SSID")
	}
	if _, err := wifiRequest([]byte("visiting"), []byte("tiny")); err == nil {
		t.Fatal("short credential")
	}
	testReceiptCases(t, q)
}
func testReceiptCases(t *testing.T, q [128]byte) {
	t.Helper()
	for _, mode := range []string{"accepted", "declined", "other-request", "bad-crc", "short"} {
		var reply [28]byte
		copy(reply[:4], "EPWA")
		copy(reply[4:20], q[4:20])
		switch mode {
		case "declined":
			reply[20] = 1
		case "other-request":
			reply[5] ^= 1
		}
		binary.BigEndian.PutUint32(reply[24:], crc32.ChecksumIEEE(reply[:24]))
		if mode == "bad-crc" {
			reply[27] ^= 1
		}
		response := reply[:]
		if mode == "short" {
			response = response[:26]
		}
		var sent bytes.Buffer
		err := wifiExchange(wifiPort{bytes.NewReader(response), &sent}, q[:], time.Now().Add(time.Second))
		if (err == nil) != (mode == "accepted") || !bytes.Equal(sent.Bytes(), q[:]) {
			t.Fatal(mode, err)
		}
	}
}
