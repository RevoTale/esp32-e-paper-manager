package deviceidentity

import (
	"crypto/sha256"
	"crypto/tls"
	"fmt"
	"strings"
	"testing"
)

func TestEndpointBindsAddressToLeaf(t *testing.T) {
	cert, key, err := Certificate([]string{"paper.example", "192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	pair, err := tls.X509KeyPair(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(pair.Certificate[0])
	for input, address := range map[string]string{"paper.example": "paper.example:443", "192.0.2.10:9757": "192.0.2.10:9757"} {
		got, err := Endpoint(input, cert)
		if err != nil || got != fmt.Sprintf("tls://%s#%x", address, digest) {
			t.Fatalf("%s: endpoint %q, error %v", input, got, err)
		}
	}
	for _, address := range []string{"wrong.example", "paper.example:65536", "::1"} {
		if _, err := Endpoint(address, cert); err == nil {
			t.Fatalf("accepted %q", address)
		}
	}
	for _, invalid := range [][]byte{nil, key, append(append([]byte{}, cert...), cert...), []byte("-----BEGIN CERTIFICATE-----\nYQ==\n-----END CERTIFICATE-----\n")} {
		if _, err := Endpoint("paper.example", invalid); err == nil {
			t.Fatal("accepted invalid certificate")
		}
	}
}

func TestCertificateValidity(t *testing.T) {
	if _, _, err := Certificate([]string{"user@example.org"}); err == nil {
		t.Fatal("accepted invalid name")
	}
	name := strings.Repeat("a", 63)
	name = strings.Join([]string{name, name, name}, ".")
	cert, _, err := Certificate([]string{name})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Endpoint(name, cert); err == nil {
		t.Fatal("endpoint exceeds firmware record")
	}
}
