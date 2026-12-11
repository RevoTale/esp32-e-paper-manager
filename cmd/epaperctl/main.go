// Command epaperctl operates the portable manager through its private HTTP API.
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"go.bug.st/serial"
)

func main() {
	if err := run(os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "epaperctl:", err)
		os.Exit(1)
	}
}

type operation struct {
	method, path, output string
	payload              map[string]string
}

func parseOperation(words []string) (operation, error) {
	op := operation{method: http.MethodGet}
	if len(words) == 0 {
		return op, errors.New("expected an operation")
	}
	switch words[0] {
	case "endpoint":
		switch len(words) {
		case 1:
			op.path = "admin/endpoint"
		case 2:
			op.method, op.path, op.payload = http.MethodPut, "admin/endpoint", map[string]string{"address": words[1]}
		default:
			return op, errors.New("usage: endpoint [HOST:PORT]")
		}
	case "device":
		return parseDevice(words)
	default:
		return op, errors.New("usage: epaperctl endpoint [HOST:PORT] | device list | device add NAME | device status ID | device package|card ID FILE")
	}
	return op, nil
}
func parseDevice(words []string) (operation, error) {
	op := operation{method: http.MethodGet}
	switch {
	case len(words) == 2 && words[1] == "list":
		op.path = "admin/devices"
	case len(words) == 3 && words[1] == "add":
		op.method, op.path, op.payload = http.MethodPost, "admin/devices", map[string]string{"name": words[2]}
	case len(words) >= 3:
		return deviceOperation(words)
	default:
		return op, errors.New("expected device list, add, status, package or card")
	}
	return op, nil
}
func deviceOperation(words []string) (operation, error) {
	op := operation{method: http.MethodGet}
	id, err := hex.DecodeString(words[2])
	if err != nil || len(id) != 16 {
		return op, errors.New("expected a 32-digit hexadecimal display ID")
	}
	op.path = "admin/devices/" + words[2]
	if len(words) == 3 && words[1] == "delete" {
		op.method = http.MethodDelete
		return op, nil
	}
	if len(words) == 3 && words[1] == "status" {
		return op, nil
	}
	return outputOperation(words, op)
}
func outputOperation(words []string, op operation) (operation, error) {
	if len(words) != 4 || words[3] == "" {
		return op, errors.New("expected a private output file path")
	}
	switch words[1] {
	case "package":
		op.path += "/package"
	case "card":
		op.path += "/card.png"
	default:
		return op, errors.New("unknown display operation")
	}
	op.output = words[3]
	return op, nil
}

func run(args []string, getenv func(string) string, out io.Writer) error {
	if len(args) == 0 {
		return runRemote(args, getenv, out)
	}
	switch args[0] {
	case "panel":
		return panelCommand(args[1:], out, serial.Open)
	case "diagnose":
		return diagnose(args[1:], out, serial.Open)
	case "setup":
		if len(args) == 1 {
			return terminalSetup(out)
		}
	case "wifi":
		return wifi(args[1:], os.Stdin, out, serial.Open)
	case "flash":
		return flash(args[1:], out, esptool)
	}

	return runRemote(args, getenv, out)
}
func runRemote(args []string, getenv func(string) string, out io.Writer) error {
	flags := flag.NewFlagSet("epaperctl", flag.ContinueOnError)
	server := flags.String("server", "http://127.0.0.1:8080", "private manager URL")
	if err := flags.Parse(args); err != nil {
		return err
	}
	op, err := parseOperation(flags.Args())
	if err != nil {
		return err
	}
	return op.execute(*server, getenv("EPAPER_ADMIN_PASSWORD"), out)
}
func (op operation) execute(server, password string, out io.Writer) error {
	target, err := url.Parse(server)
	if err != nil || target.Host == "" || target.User != nil || (target.Scheme != "http" && target.Scheme != "https") {
		return errors.New("expected an HTTP or HTTPS manager URL")
	}

	if password == "" {
		return errors.New("set EPAPER_ADMIN_PASSWORD")
	}
	var body bytes.Buffer
	if op.payload != nil {
		if err = json.NewEncoder(&body).Encode(op.payload); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(op.method, target.JoinPath(op.path).String(), &body)
	if err != nil {
		return err
	}
	req.SetBasicAuth("admin", password)
	req.Header.Set("Content-Type", "application/json")
	return op.send(req, out)
}
func (op operation) send(req *http.Request, out io.Writer) error {
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNoContent && op.method == http.MethodDelete {
		return nil
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		return fmt.Errorf("manager returned HTTP %d", res.StatusCode)
	}
	if op.output != "" {
		return saveDownload(op.output, res.Body)
	}
	_, err = io.Copy(out, res.Body)
	return err
}

// Publish only a complete private file; an existing package/card stays intact.
func saveDownload(path string, r io.Reader) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".epaper-download-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	const limit = 5 << 20
	n, err := io.Copy(f, io.LimitReader(r, limit+1))
	if n > limit || n == 0 {
		err = errors.New("invalid download size")
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Link(f.Name(), path)
}
