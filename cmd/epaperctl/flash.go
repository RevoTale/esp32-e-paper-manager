package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/RevoTale/esp32-e-paper-manager/internal/flashpackage"
)

// Flash only the fixed ESP32 release segments. Esptool handles USB bootloader
// entry and integrity verification. It never receives credentials as arguments.
func flash(args []string, out io.Writer, invoke func([]string, io.Writer) error) error {
	fs := flag.NewFlagSet("flash", flag.ContinueOnError)
	port := fs.String("port", "", "local serial device")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 || !localPort(*port) {
		return errors.New("usage: epaperctl flash -port LOCAL_SERIAL_PATH DISPLAY.zip")
	}
	segments, err := readPackage(fs.Arg(0))
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "epaper-usb-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	command := []string{"--chip", "esp32", "--port", *port, "write_flash"}
	for _, s := range segments {
		path := filepath.Join(dir, s.Name)
		if err = os.WriteFile(path, s.Data, 0600); err != nil {
			return err
		}
		command = append(command, fmt.Sprintf("0x%x", s.Offset), path)
	}
	return invoke(command, out)
}

func readPackage(path string) ([]flashpackage.Segment, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular package file")
	}
	return flashpackage.Read(f, info.Size())
}

func localPort(port string) bool {
	if filepath.Dir(port) == "/dev" && filepath.Clean(port) == port {
		return true
	}
	num, ok := strings.CutPrefix(strings.ToUpper(port), "COM")
	if !ok || len(num) == 0 || len(num) > 3 {
		return false
	}
	return strings.Trim(num, "0123456789") == ""
}

func esptool(args []string, out io.Writer) error {
	cmd := exec.Command("esptool", args...)
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}
