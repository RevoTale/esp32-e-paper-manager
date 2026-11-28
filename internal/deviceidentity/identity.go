// Package deviceidentity creates and pins manager certificates for ESP32 receivers.
package deviceidentity

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strings"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/provision"
)

// Certificate creates the manager identity for the device-facing TLS listener.
func Certificate(hosts []string) ([]byte, []byte, error) {
	t := &x509.Certificate{Subject: pkix.Name{CommonName: "E-paper device manager"},
		NotBefore: time.Now().Add(-5 * time.Minute), NotAfter: time.Now().AddDate(5, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	for _, host := range hosts {
		if !provision.ValidESP32Endpoint("tcp://" + host + ":443") {
			return nil, nil, errors.New("invalid IPv4 address or DNS name")
		}
		if ip := net.ParseIP(host); ip != nil {
			t.IPAddresses = append(t.IPAddresses, ip)
		} else {
			t.DNSNames = append(t.DNSNames, host)
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	t.SerialNumber, err = rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, err
	}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}
	raw, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	defer clear(raw)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: raw}), nil
}

// Endpoint binds the address to the exact public certificate installed on the receiver.
func Endpoint(hostPort string, raw []byte) (string, error) {
	if !strings.Contains(hostPort, ":") {
		hostPort = net.JoinHostPort(hostPort, "443")
	}
	host, _, err := net.SplitHostPort(hostPort)
	if err != nil {
		return "", err
	}
	block, rest := pem.Decode(raw)
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return "", errors.New("expected one public manager certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return "", err
	}
	if err = cert.VerifyHostname(host); err != nil {
		return "", err
	}
	endpoint := fmt.Sprintf("tls://%s#%x", hostPort, sha256.Sum256(block.Bytes))
	if !provision.ValidESP32Endpoint(endpoint) {
		return "", errors.New("invalid or oversized TLS endpoint")
	}
	return endpoint, nil
}
