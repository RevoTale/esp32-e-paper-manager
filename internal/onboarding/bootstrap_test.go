package onboarding

import (
	"strings"
	"testing"
)

func TestBootstrapRecord(t *testing.T) {
	b := Bootstrap{ID: [16]byte{1, 2, 3}, Code: [32]byte{2}, SetupPassword: [16]byte{3}, Endpoint: "tls://paper.example:9757#" + strings.Repeat("a", 64)}
	raw, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseBootstrap(raw)
	if err != nil || got != b {
		t.Fatal("bootstrap round trip", err)
	}
	if qr := got.WiFiQR(); qr != "WIFI:T:WPA;S:Epaper-010203;P:03"+strings.Repeat("00", 15)+";;" {
		t.Fatal("unexpected QR payload")
	}
	for _, index := range []int{0, 4, 20, 52, 69, 511} {
		bad := append([]byte(nil), raw...)
		if index == 4 {
			clear(bad[4:20])
		} else {
			bad[index] = 0
			if index == 511 {
				bad[index] = 1
			}
		}
		if _, err = ParseBootstrap(bad); err == nil {
			t.Errorf("accepted damaged record at %d", index)
		}
	}
	if _, err = ParseBootstrap(raw[:3]); err == nil {
		t.Fatal("accepted truncated record")
	}
}
