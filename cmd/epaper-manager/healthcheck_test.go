package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestProducerFileReadiness(t *testing.T) {
	for _, file := range []string{"api-token", "tls.crt"} {
		for _, state := range []string{"missing", "directory", "empty", "ready"} {
			t.Run(file+"/"+state, func(t *testing.T) {
				dir := t.TempDir()
				for _, name := range []string{"api-token", "tls.crt"} {
					kind := "ready"
					if name == file {
						kind = state
					}
					if err := createProbeFixture(filepath.Join(dir, name), kind); err != nil {
						t.Fatal(err)
					}
				}
				if err := checkProducerFiles(dir); (err == nil) != (state == "ready") {
					t.Fatalf("unexpected readiness result: %v", err)
				}
			})
		}
	}
}

func createProbeFixture(path, kind string) error {
	switch kind {
	case "missing":
		return nil
	case "directory":
		return os.Mkdir(path, 0700)
	case "empty":
		return os.WriteFile(path, nil, 0600)
	default:
		return os.WriteFile(path, []byte("fixture"), 0600)
	}
}

func TestHealthcheckCommandUsesPortableProducerDirectory(t *testing.T) {
	want := checkProducerFiles("/data/portable/credentials/api")
	got := run([]string{"healthcheck"})
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("healthcheck command returned %v, expected %v", got, want)
	}
}
