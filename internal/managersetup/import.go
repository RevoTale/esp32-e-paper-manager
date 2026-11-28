package managersetup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
)

// ImportAPI copies only verified producer credentials from the read-only v0.3.0
// volume. Device enrollment is imported separately into the per-display registry.
func ImportAPI(source, destination string) error {
	c := Config{Directory: source, UID: -1, GID: -1}
	if err := PrepareAPIReadOnly(c); err != nil {
		return err
	}
	src, err := os.OpenRoot(source)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	files := map[string][]byte{}
	names := credentialFiles(nil)
	for _, name := range names {
		data, err := readExisting(src, name, c)
		if err != nil {
			return err
		}
		files[name] = data
		defer clear(data)
	}
	return importCredentials(destination, c, files, names)
}

func importCredentials(destination string, c Config, files map[string][]byte, names []string) error {
	parent, err := os.OpenRoot(filepath.Dir(destination))
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	name := filepath.Base(destination)
	c.Directory = destination
	if _, err = parent.Lstat(name); errors.Is(err, os.ErrNotExist) {
		return publishCredentials(parent, name, c, files, names)
	}
	if err != nil {
		return err
	}
	if err = validateExisting(parent, name, c, nil); err != nil {
		return err
	}
	dest, err := parent.OpenRoot(name)
	if err != nil {
		return err
	}
	defer func() { _ = dest.Close() }()
	for _, name := range names {
		got, err := readExisting(dest, name, c)
		if err != nil {
			return err
		}
		same := bytes.Equal(files[name], got)
		clear(got)
		if !same {
			return errors.New("existing producer credentials differ from migration source")
		}
	}
	return nil
}

func PrepareAPIReadOnly(c Config) error {
	parent, err := os.OpenRoot(filepath.Dir(c.Directory))
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	return validateExisting(parent, filepath.Base(c.Directory), c, nil)
}
