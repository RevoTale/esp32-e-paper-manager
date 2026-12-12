package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func checkProducerFiles(directory string) error {
	for _, name := range []string{"api-token", "tls.crt"} {
		path := filepath.Join(directory, name)
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("expected a nonempty regular file: %s", path)
		}
	}
	return nil
}
