package main

import (
	"errors"

	"github.com/RevoTale/esp32-e-paper-manager/display"
	"github.com/RevoTale/esp32-e-paper-manager/internal/panelcatalog"
	"github.com/RevoTale/esp32-e-paper-manager/screenhub"
	"github.com/RevoTale/esp32-e-paper-manager/screenwire"
)

func portablePanelSize(fallback display.Size, profile uint32) display.Size {
	if panel, ok := panelcatalog.Lookup(profile); ok {
		return display.Size{Width: panel.Width, Height: panel.Height}
	}
	return fallback
}

func (f *portableFleet) acceptPanel(id [16]byte, caps screenwire.Capabilities) (bool, error) {
	panel, ok := panelcatalog.Lookup(caps.Profile)
	if !ok || int(caps.Width) != panel.Width || int(caps.Height) != panel.Height ||
		caps.ProfileVersion != panel.Version || int(caps.Passes) != panel.Passes || caps.MinimumFullMS < panel.MinimumFullMS {
		return false, screenhub.ErrProfile
	}
	if err := f.reg.SetPanelProfile(id, panel.ID); err != nil {
		return false, errors.Join(screenhub.ErrProfile, err)
	}
	return panel.ID == 1, nil
}
