package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestProducerFileReadiness(t *testing.T) {
	for _, name := range []string{"api-token", "tls.crt"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range []string{"api-token", "tls.crt"} {
				if file != name {
					if err := os.WriteFile(filepath.Join(dir, file), []byte("fixture"), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			path := filepath.Join(dir, name)
			if checkProducerFiles(dir) == nil {
				t.Fatal("missing file reported ready")
			}
			if err := os.Mkdir(path, 0700); err != nil {
				t.Fatal(err)
			}
			if checkProducerFiles(dir) == nil {
				t.Fatal("directory reported ready")
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, nil, 0600); err != nil {
				t.Fatal(err)
			}
			if checkProducerFiles(dir) == nil {
				t.Fatal("empty file reported ready")
			}
			if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := checkProducerFiles(dir); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestHealthcheckCommandUsesPortableProducerDirectory(t *testing.T) {
	want := checkProducerFiles("/data/portable/credentials/api")
	got := run([]string{"healthcheck"})
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("healthcheck command returned %v, expected %v", got, want)
	}
}
