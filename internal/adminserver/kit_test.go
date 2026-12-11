package adminserver

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/internal/kitcache"
	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
)

func TestPlatformKit(t *testing.T) {
	f := adminTest(t, "local")
	const j = "application/json"
	f.request(t, "PUT", "/admin/endpoint", `{"address":"test.example:443"}`, j, "local", 200)
	w := f.request(t, "POST", "/admin/devices", `{"name":"Lab"}`, j, "local", 201)
	var d onboarding.Device
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	path := "/admin/devices/" + d.ID + "/kit/"
	f.request(t, "GET", path+"linux-arm64", "", "", "wrong", 401)
	f.request(t, "GET", path+"other", "", "", "local", 404)
	f.request(t, "GET", path+"linux-arm64", "", "", "local", 503)
	s, err := onboarding.OpenSettings(f.dir, "")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	f.handler = New(s, f.reg, f.dir, "local", nil, Operations{OpenKit: func(_ context.Context, platform string) (kitcache.Archive, error) {
		calls++
		kit, err := zip.OpenReader(filepath.Join(f.dir, "epaperctl-"+platform+".zip"))
		if err != nil {
			return kitcache.Archive{}, err
		}
		return kitcache.Archive{Reader: &kit.Reader, Closer: kit}, nil
	}})
	f.request(t, "GET", path+"linux-arm64", "", "", "wrong", http.StatusUnauthorized)
	f.request(t, "GET", "/admin/devices/bad/kit/linux-arm64", "", "", "local", 404)
	if calls != 0 {
		t.Fatal("requested platform tools before authentication and pending validation")
	}
	f.request(t, "GET", path+"linux-arm64", "", "", "local", 503)
	writeToolFixture(t, f.dir)
	f.request(t, "GET", path+"linux-arm64", "", "", "local", 503)
	image := append([]byte{0xe9}, make([]byte, 23)...)
	for name, data := range map[string][]byte{"bootloader.bin": image, "partition-table.bin": {0xaa, 0x50}, "firmware.bin": image} {
		if err := os.WriteFile(filepath.Join(f.dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	kit := f.request(t, "GET", path+"linux-arm64", "", "", "local", 200)
	data := unpackDisplay(t, kit.Body)
	plain := f.request(t, "GET", "/admin/devices/"+d.ID+"/package", "", "", "local", 200)
	if !bytes.Equal(data, plain.Body.Bytes()) {
		t.Fatal("incorrect personal package")
	}
}

func writeToolFixture(t *testing.T, dir string) {
	t.Helper()
	var template bytes.Buffer
	z := zip.NewWriter(&template)
	entry, err := z.Create("epaperctl")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(entry, "test executable"); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "epaperctl-linux-arm64.zip"), template.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func unpackDisplay(t *testing.T, body *bytes.Buffer) []byte {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(body.Bytes()), int64(body.Len()))
	if err != nil || len(r.File) != 2 || r.File[0].Name != "epaperctl" || r.File[1].Name != "display.zip" {
		t.Fatal(err)
	}
	file, err := r.Open("display.zip")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}

	return data
}
