package adminserver

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
	"github.com/RevoTale/esp32-e-paper-manager/manager"
)

type adminFixture struct {
	handler http.Handler
	dir     string
	reg     *onboarding.Registry
}

func adminTest(t *testing.T, password string) adminFixture {
	t.Helper()
	dir := t.TempDir()
	s, err := onboarding.OpenSettings(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := onboarding.OpenRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	return adminFixture{New(s, r, dir, password, func([16]byte) (bool, manager.ScreenStatus) { return true, manager.ScreenStatus{Confirmed: 7} }, Operations{}), dir, r}
}
func (f adminFixture) request(t *testing.T, method, path, body, kind, pass string, code int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", kind)
	r.SetBasicAuth("admin", pass)
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != code || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%s %s HTTP %d, expected %d", method, path, w.Code, code)
	}
	return w
}
func TestProtectedOperations(t *testing.T) {
	const j = "application/json"
	f := adminTest(t, "local")
	adminTest(t, "").request(t, "GET", "/", "", "", "", 403)
	f.request(t, "GET", "/", "", "", "other", 401)
	f.request(t, "GET", "/", "", "", "local", 200)
	f.request(t, "GET", "/admin/endpoint", "", "", "local", 200)
	f.request(t, "POST", "/admin/devices", `{"name":"Test"}`, j, "local", 409)
	for _, route := range []struct{ method, path string }{{"PUT", "/admin/endpoint"}, {"POST", "/admin/devices"}} {
		f.request(t, route.method, route.path, "{}", "text/plain", "local", 415)
		f.request(t, route.method, route.path, "{}{}", j, "local", 400)
		f.request(t, route.method, route.path, `{"extra":0}`, j, "local", 400)
	}
	f.request(t, "PUT", "/admin/endpoint", `{"address":"bad"}`, j, "local", 400)
	f.request(t, "PUT", "/admin/endpoint", `{"address":"test.example:443"}`, j, "local", 200)
	f.request(t, "POST", "/admin/devices", `{"name":""}`, j, "local", 400)
	f.request(t, "GET", "/admin/devices/no-such-display", "", "", "local", 404)
	f.request(t, "GET", "/admin/devices/fail/card.png", "", "", "local", 404)
}
func TestPersonalPackageAndCard(t *testing.T) {
	const j = "application/json"
	f := adminTest(t, "local")
	f.request(t, "PUT", "/admin/endpoint", `{"address":"test.example:443"}`, j, "local", 200)
	w := f.request(t, "POST", "/admin/devices", `{"name":"Kitchen"}`, j, "local", 201)
	var device onboarding.Device
	if err := json.Unmarshal(w.Body.Bytes(), &device); err != nil {
		t.Fatal(err)
	}
	path := "/admin/devices/" + device.ID
	f.request(t, "GET", "/admin/devices", "", "", "local", 200)
	status := f.request(t, "GET", path, "", "", "local", 200)
	if !strings.Contains(status.Body.String(), `"confirmed":7`) {
		t.Fatal("missing confirmed revision")
	}
	card := f.request(t, "GET", path+"/card.png", "", "", "local", 200)
	if !bytes.HasPrefix(card.Body.Bytes(), []byte("\x89PNG")) {
		t.Fatal("missing QR image")
	}
	f.request(t, "GET", path+"/package", "", "", "local", 503)
	image := append([]byte{0xe9}, make([]byte, 23)...)
	for name, data := range map[string][]byte{"bootloader.bin": image, "firmware.bin": image, "partition-table.bin": {0xaa, 0x50}} {
		if err := os.WriteFile(filepath.Join(f.dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	download := f.request(t, "GET", path+"/package", "", "", "local", 200)
	files, err := zip.NewReader(bytes.NewReader(download.Body.Bytes()), int64(download.Body.Len()))
	if err != nil || len(files.File) != 4 {
		t.Fatal("invalid archive", err)
	}
}

func TestEnrolledPackageCannotBeDownloadedAgain(t *testing.T) {
	f := adminTest(t, "local")
	d, b, err := f.reg.Issue("completed", "tls://paper.example:9757#"+strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	if err = f.reg.Redeem(b.ID, b.Code, [32]byte{1}); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"/package", "/card.png"} {
		f.request(t, "GET", "/admin/devices/"+d.ID+suffix, "", "", "local", 404)
	}
	if err = os.WriteFile(filepath.Join(f.dir, "devices", "invalid.json"), []byte("synthetic-private-value"), 0600); err != nil {
		t.Fatal(err)
	}
	out := f.request(t, "GET", "/admin/devices", "", "", "local", 500)
	if strings.Contains(out.Body.String(), "synthetic-private-value") {
		t.Fatal("leaked invalid record")
	}
}

func TestDeleteRevokesKit(t *testing.T) {
	f := adminTest(t, "local")
	d, _, err := f.reg.Issue("desk", "tls://paper.example:9757#"+strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	path := "/admin/devices/" + d.ID
	f.request(t, "DELETE", path, "", "", "bad", 401)
	f.request(t, "DELETE", "/admin/devices/wrong", "", "", "local", 404)
	f.request(t, "DELETE", path, "", "", "local", 204)
	f.request(t, "DELETE", path, "", "", "local", 404)
	f.request(t, "GET", path+"/card.png", "", "", "local", 404)
}

func TestOperationsReportStorageErrorAndLinkStats(t *testing.T) {
	dir := t.TempDir()
	reg, err := onboarding.OpenRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := onboarding.OpenSettings(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := reg.Issue("desk", "tls://paper.example:9757#"+strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	f := adminFixture{New(s, reg, dir, "local", nil, Operations{
		Stats:  func([16]byte) LinkStats { return LinkStats{Bytes: 42} },
		Remove: func([16]byte) error { return os.ErrPermission },
	}), dir, reg}
	path := "/admin/devices/" + d.ID
	resp := f.request(t, "GET", path, "", "", "local", 200)
	if !strings.Contains(resp.Body.String(), `"bytes_sent":42`) {
		t.Fatal(resp.Body)
	}
	f.request(t, "DELETE", path, "", "", "local", 500)
}
