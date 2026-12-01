package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/internal/bootstrap"
	"github.com/RevoTale/esp32-e-paper-manager/provision"
	"github.com/RevoTale/esp32-e-paper-manager/provisionclient"
	"go.bug.st/serial"
)

type bindingDevice interface {
	Execute(provision.Request) (provision.Response, error)
	SetManager(string) (provision.Response, error)
}
type bindingSession struct {
	device bindingDevice
	close  func()
}
type bindingProbe func() (bindingSession, provision.Response, error)

// Inspect using the newly flashed firmware, so even a receiver running an older
// USB protocol before installation follows the same binding rules.
func checkInstalledBinding(port string, target bootstrap.Record, confirm func(string) error) error {
	probe := func() (bindingSession, provision.Response, error) { return inspectBooted(port, serial.Open) }
	return reconcileBinding(target, confirm, probe)
}

func inspectBooted(port string, open openSerial) (bindingSession, provision.Response, error) {
	deadline := time.Now().Add(20 * time.Second)
	for {
		session, profile, err := inspectOnce(port, open)
		if err == nil || time.Now().After(deadline) {
			return session, profile, err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func inspectOnce(port string, open openSerial) (bindingSession, provision.Response, error) {
	var blank provision.Response
	p, err := open(port, &serial.Mode{BaudRate: 115200, InitialStatusBits: &serial.ModemOutputBits{}})
	if err != nil {
		return bindingSession{}, blank, err
	}
	closePort := func() { _ = p.Close() }
	if err = p.SetReadTimeout(300 * time.Millisecond); err == nil {
		err = p.ResetInputBuffer()
	}
	if err != nil {
		closePort()
		return bindingSession{}, blank, err
	}
	client, err := provisionclient.NewCorrelated(p)
	if err != nil {
		closePort()
		return bindingSession{}, blank, err
	}
	profile, err := client.Execute(provision.Request{Operation: provision.OperationInspect})
	if err != nil {
		closePort()
		return bindingSession{}, blank, fmt.Errorf("could not inspect saved display binding: %w", err)
	}
	return bindingSession{client, closePort}, profile, nil
}

func reconcileBinding(target bootstrap.Record, confirm func(string) error, probe bindingProbe) error {
	s, p, err := probe()
	if err != nil {
		return err
	}
	changed, err := updateBinding(s.device, p, target, confirm)
	s.close()
	if err != nil || !changed {
		return err
	}
	after, profile, err := probe()
	if err != nil {
		return err
	}
	defer after.close()
	if p.State == provision.StateProvisioned && p.DeviceID == target.ID {
		return verifyConfigured(profile, target)
	} else if profile.State == provision.StateBlank {
		return nil
	}
	return errors.New("binding verification failed after reboot; stop before entering Wi-Fi credentials")
}

func updateBinding(d bindingDevice, p provision.Response, target bootstrap.Record, confirm func(string) error) (bool, error) {
	if p.State == provision.StateBlank {
		return false, nil
	}
	if p.State != provision.StateProvisioned && p.State != provision.StateCorrupt {
		return false, errors.New("display storage unavailable")
	}
	if verifyConfigured(p, target) == nil {
		return false, nil
	}
	addr := func(s string) string { a, _, _ := strings.Cut(s, "#"); return a }
	reason := fmt.Sprintf("Replace saved display %x (%s) with kit %x (%s)? Saved Wi-Fi and the previous device key will be cleared.", p.DeviceID, addr(p.Manager), target.ID, addr(target.Endpoint))
	same := p.State == provision.StateProvisioned && p.DeviceID == target.ID
	if same {
		reason = fmt.Sprintf("Update manager address or TLS trust from %s to %s for display %x? Wi-Fi and device key will be preserved.", addr(p.Manager), addr(target.Endpoint), target.ID)
	}
	if confirm == nil {
		return false, errors.New(reason + " Use setup for guided confirmation or flash -replace-binding.")
	}
	if err := confirm(reason); err != nil {
		return false, err
	}
	return true, applyBinding(d, p, target)
}
func applyBinding(d bindingDevice, p provision.Response, target bootstrap.Record) error {
	fresh, err := d.Execute(provision.Request{Operation: provision.OperationInspect})
	if err != nil {
		return err
	}
	if fresh.State != p.State || fresh.Generation != p.Generation || fresh.DeviceID != p.DeviceID || fresh.Manager != p.Manager {
		return errors.New("saved binding changed during confirmation; run setup again")
	}
	if p.State == provision.StateProvisioned && p.DeviceID == target.ID {
		_, err = d.SetManager(target.Endpoint)
		return err
	}
	_, err = d.Execute(provision.Request{Operation: provision.OperationErase})
	return err
}

func verifyConfigured(p provision.Response, target bootstrap.Record) error {
	if p.State != provision.StateProvisioned || p.DeviceID != target.ID || p.Manager != target.Endpoint {
		return errors.New("saved profile differs from this kit after Wi-Fi setup; manager connection unconfirmed")
	}
	return nil
}
