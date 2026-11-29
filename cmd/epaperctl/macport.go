package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/term"
)

func flashPort(explicit string, output io.Writer) (string, error) {
	if explicit == "" && runtime.GOOS == "darwin" && term.IsTerminal(int(os.Stdin.Fd())) {
		ports, _ := filepath.Glob("/dev/cu.*")
		return chooseMacPort(ports, os.Stdin, output)
	}
	if !localPort(explicit) {
		return "", errors.New("specify the local display port with -port")
	}
	return explicit, nil
}

func macUSBPort(port string) bool {
	name := filepath.Base(port)
	return strings.HasPrefix(name, "cu.usbserial") || strings.HasPrefix(name, "cu.wchusbserial") ||
		strings.HasPrefix(name, "cu.SLAB_USBtoUART") || strings.HasPrefix(name, "cu.usbmodem")
}

// Ask before writing, even with one USB port: it might be a different ESP32.
func chooseMacPort(ports []string, input io.Reader, output io.Writer) (string, error) {
	var usb []string
	for _, port := range ports {
		if macUSBPort(port) {
			usb = append(usb, port)
			if _, err := fmt.Fprintf(output, "%d. %s\n", len(usb), port); err != nil {
				return "", err
			}
		}
	}
	if len(usb) == 0 {
		return "", errors.New("connect the ESP32 with a USB data cable or specify -port")
	}
	if _, err := fmt.Fprint(output, "Select the display's port number (blank cancels): "); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(input).ReadString('\n')
	n, parseErr := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || parseErr != nil || n < 1 || n > len(usb) {
		return "", errors.New("no display port selected")
	}
	return usb[n-1], nil
}
