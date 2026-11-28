package onboarding

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/RevoTale/esp32-e-paper-manager/provision"
)

// Bootstrap is the device-specific part of a factory package. No Wi-Fi
// network, manager private key or durable device credential belongs here.
type Bootstrap struct {
	ID            [16]byte
	Code          [32]byte
	SetupPassword [16]byte
	Endpoint      string
}

const BootstrapSize = 512

func (b Bootstrap) MarshalBinary() ([]byte, error) {
	if b.ID == ([16]byte{}) || b.Code == ([32]byte{}) || b.SetupPassword == ([16]byte{}) ||
		!strings.HasPrefix(b.Endpoint, "tls://") || !provision.ValidESP32Endpoint(b.Endpoint) {
		return nil, errors.New("invalid receiver bootstrap")
	}
	out := make([]byte, BootstrapSize)
	copy(out, "EPB1")
	copy(out[4:20], b.ID[:])
	copy(out[20:52], b.Code[:])
	copy(out[52:68], b.SetupPassword[:])
	out[68] = byte(len(b.Endpoint))
	copy(out[69:], b.Endpoint)
	return out, nil
}

func ParseBootstrap(raw []byte) (Bootstrap, error) {
	var b Bootstrap
	if len(raw) != BootstrapSize || !bytes.Equal(raw[:4], []byte("EPB1")) {
		return b, errors.New("unexpected bootstrap format")
	}
	copy(b.ID[:], raw[4:20])
	copy(b.Code[:], raw[20:52])
	copy(b.SetupPassword[:], raw[52:68])
	b.Endpoint = string(raw[69 : 69+int(raw[68])])
	canonical, err := b.MarshalBinary()
	if err != nil || !bytes.Equal(canonical, raw) {
		return Bootstrap{}, errors.New("invalid bootstrap record")
	}
	return b, nil
}

// WiFiQR encodes only the credentials of the receiver's temporary local AP.
// Both varying fields are hex digits and need no Wi-Fi QR escaping.
func (b Bootstrap) WiFiQR() string {
	return "WIFI:T:WPA;S:Epaper-" + hex.EncodeToString(b.ID[:3]) + ";P:" + hex.EncodeToString(b.SetupPassword[:]) + ";;"
}
