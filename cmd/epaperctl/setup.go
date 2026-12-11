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

	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"github.com/RevoTale/esp32-e-paper-manager/provision"
	"go.bug.st/serial"
)

type setupActions struct {
	ports func() ([]string, error)
	flash func(string, string, func(string) error) error
	wifi  func(string, string) error
	check func(string) error
	panel func(string, string) error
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
	return configuredActions(filepath.Join(base, "display.zip"), input, out, func(args []string, w io.Writer) error { return runTool(tool, args, w) }, serial.Open)
}

func configuredActions(pkg string, input *os.File, out io.Writer, invoke func([]string, io.Writer) error, open openSerial) setupActions {
	var installed *bootstrap.Record
	check := func(port string, target bootstrap.Record, confirm func(string) error) error {
		if err := reconcileBinding(target, confirm, func() (bindingSession, provision.Response, error) { return inspectBooted(port, open) }); err != nil {
			return err
		}
		installed = &target
		return nil
	}
	return setupActions{
		ports: serial.GetPortsList,
		panel: func(port, name string) error { return savePanel(port, name, out, open) },
		flash: func(port, model string, confirm func(string) error) error {
			return install([]string{"-port", port, "-panel", model, pkg}, out, invoke, confirm, check)
		},
		wifi: func(port, ssid string) error {
			return wifi([]string{"-port", port, "-ssid", ssid}, input, out, serial.Open)
		},
		check: func(port string) error {
			if installed != nil {
				s, p, err := inspectBooted(port, open)
				if err != nil {
					return err
				}
				s.close()
				if err = verifyConfigured(p, *installed); err != nil {
					return err
				}
			}
			return waitForManager(port, out, open)
		},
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
	mode, err := c.ask("[1] Set up display  [2] Change Wi-Fi only  [3] Change panel only\nChoose: ")
	if err != nil {
		return err
	}
	if mode != "1" && mode != "2" && mode != "3" {
		return errors.New("choose 1, 2 or 3")
	}
	ports, err := a.ports()
	if err != nil {
		return err
	}
	port, err := c.selectPort(ports)
	if err != nil {
		return err
	}
	return c.configureDisplay(a, mode, port)
}
func (c console) configureDisplay(a setupActions, mode, port string) error {
	if mode != "2" {
		model, err := c.selectPanel()
		if err != nil {
			return err
		}
		if mode == "3" {
			return a.panel(port, model)
		}
		if err = c.confirmFlash(port, func(port string, confirm func(string) error) error { return a.flash(port, model, confirm) }); err != nil {
			return err
		}
	}
	ssid, err := c.ask("Wi-Fi network name: ")
	if err != nil {
		return err
	}
	if err := a.wifi(port, ssid); err != nil {
		return err
	}
	return a.check(port)
}
func (c console) confirmFlash(port string, flash func(string, func(string) error) error) error {
	s, err := c.ask("Write firmware to " + port + "? [y/N] ")
	if err != nil {
		return err
	}
	if !strings.EqualFold(s, "y") {
		return errors.New("flash cancelled")
	}
	if err = flash(port, c.confirmBinding); err != nil {
		return err
	}
	_, err = fmt.Fprintln(c.output, "Firmware written.")
	return err
}

func (c console) confirmBinding(reason string) error {
	s, err := c.ask(reason + " Apply this change? [y/N] ")
	if err != nil {
		return err
	}
	if !strings.EqualFold(s, "y") {
		return errors.New("binding change cancelled; previous profile preserved")
	}
	return nil
}
