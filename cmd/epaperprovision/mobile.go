package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/RevoTale/esp32-e-paper-manager/hostprovision"
	"github.com/RevoTale/esp32-e-paper-manager/internal/deviceidentity"
)

// mobile-init runs offline on a trusted host. A fresh private directory
// keeps existing manager identities safe from replacement.
func mobileInit(args []string, registry string) error {
	if len(args) < 3 || registry == "" {
		return errors.New("usage: -registry device.json mobile-init NEW_DIRECTORY HOST [HOST ...]")
	}
	enroll, err := hostprovision.LoadEnrollment(registry)
	if err != nil {
		return err
	}
	defer clear(enroll.DeviceKey[:])
	cert, key, err := deviceidentity.Certificate(args[2:])
	if err != nil {
		return err
	}
	dir := args[1]
	if err = os.Mkdir(dir, 0700); err != nil {
		return err
	}
	mac := hmac.New(sha256.New, enroll.DeviceKey[:])
	mac.Write([]byte("epaper/mobile-ap/v1"))
	card := fmt.Appendf(nil, "Wi-Fi: Epaper-%x\nPassword: %x\nSetup: http://192.168.4.1/\n", enroll.DeviceID[:3], mac.Sum(nil)[:16])
	defer clear(card)
	defer clear(key)
	for name, data := range map[string][]byte{"device-tls.crt": cert, "device-tls.key": key, "phone-setup.txt": card} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			return err
		}
	}
	return nil
}

func mobileEndpoint(hostPort, certPath string) (string, error) {
	raw, err := os.ReadFile(certPath)
	if err != nil {
		return "", err
	}
	return deviceidentity.Endpoint(hostPort, raw)
}
