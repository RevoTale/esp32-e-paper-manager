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

	"go.bug.st/serial"
)

type setupActions struct {
	ports func() ([]string, error)
	flash func(string) error
	wifi  func(string, string) error
	check func(string) error
}

func terminalSetup(out io.Writer) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return setup(os.Stdin, out, kitActions(filepath.Dir(exe), runtime.GOOS, os.Stdin, out))
}

func kitActions(base, platform string, input *os.File, out io.Writer) setupActions {
	tool := filepath.Join(base, "tools", "esptool")
	if platform == "windows" {
		tool += ".exe"
	}
	return setupActions{
		ports: serial.GetPortsList,
		flash: func(port string) error {
			return flash([]string{"-port", port, filepath.Join(base, "display.zip")}, out, func(args []string, w io.Writer) error { return runTool(tool, args, w) })
		},
		wifi: func(port, ssid string) error {
			return wifi([]string{"-port", port, "-ssid", ssid}, input, out, serial.Open)
		},
		check: func(port string) error { return waitForManager(port, out, serial.Open) },
	}
}

type console struct {
	input  *bufio.Reader
	output io.Writer
}

func (c console) ask(prompt string) (string, error) {
	if _, err := fmt.Fprint(c.output, prompt); err != nil {
		return "", err
	}
	line, err := c.input.ReadString('\n')
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), err
}

func (c console) selectPort(ports []string) (string, error) {
	var choices []string
	for _, p := range ports {
		if localPort(p) {
			choices = append(choices, p)
			if _, err := fmt.Fprintf(c.output, "%d. %s\n", len(choices), p); err != nil {
				return "", err
			}
		}
	}
	if len(choices) == 0 {
		return "", errors.New("no serial ports found; connect the display using a USB data cable")
	}
	line, err := c.ask("Select the port belonging to your ESP32: ")
	if err != nil {
		return "", err
	}
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 || n > len(choices) {
		return "", errors.New("invalid port selection")
	}
	return choices[n-1], nil
}

func setup(input io.Reader, out io.Writer, a setupActions) error {
	c := console{bufio.NewReader(input), out}
	mode, err := c.ask("[1] Set up display  [2] Change Wi-Fi only\nChoose: ")
	if err != nil {
		return err
	}
	if mode != "1" && mode != "2" {
		return errors.New("choose 1 or 2")
	}
	ports, err := a.ports()
	if err != nil {
		return err
	}
	port, err := c.selectPort(ports)
	if err != nil {
		return err
	}
	if mode == "1" {
		if err = c.confirmFlash(port, a.flash); err != nil {
			return err
		}
	}
	ssid, err := c.ask("Wi-Fi network name: ")
	if err != nil {
		return err
	}
	if err = a.wifi(port, ssid); err != nil {
		return err
	}
	return a.check(port)
}
func (c console) confirmFlash(port string, flash func(string) error) error {
	s, err := c.ask("Write firmware to " + port + "? [y/N] ")
	if err != nil {
		return err
	}
	if !strings.EqualFold(s, "y") {
		return errors.New("flash cancelled")
	}
	if err = flash(port); err != nil {
		return err
	}
	_, err = fmt.Fprintln(c.output, "Firmware written.")
	return err
}
