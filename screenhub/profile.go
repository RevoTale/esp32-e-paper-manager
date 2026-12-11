//go:build !tinygo

package screenhub

import (
	"errors"

	"github.com/RevoTale/esp32-e-paper-manager/display"
	"github.com/RevoTale/esp32-e-paper-manager/refreshpolicy"
	"github.com/RevoTale/esp32-e-paper-manager/screenclient"
	"github.com/RevoTale/esp32-e-paper-manager/screendelivery"
	"github.com/RevoTale/esp32-e-paper-manager/screenwire"
)

func (h *Hub) acceptProfile(caps screenwire.Capabilities) error {
	if h.config.AcceptProfile != nil && caps.DeviceID == h.config.ID {
		partial, err := h.config.AcceptProfile(caps)
		h.dynamicPartial = partial && h.cadence.PartialPolicy.Normal > 0 && caps.Features&screenwire.FeatureRegion != 0
		return err
	}
	if h.matches(caps) {
		return nil
	}
	return ErrProfile
}

// PanelGeometry is called by the delivery owner after a successful WaitReady.
func (h *Hub) PanelGeometry() (screendelivery.PanelGeometry, bool) {
	if h.config.AcceptProfile == nil || h.current == nil {
		return screendelivery.PanelGeometry{}, false
	}
	return screendelivery.PanelGeometry{
		Size: display.Size{Width: int(h.caps.Width), Height: int(h.caps.Height)},
		ID:   h.caps.Profile, Version: h.caps.ProfileVersion, Partial: h.dynamicPartial,
	}, true
}

func (h *Hub) rejectedProfile(err error) bool {
	return h.config.AcceptProfile != nil && (errors.Is(err, ErrProfile) || errors.Is(err, screenclient.ErrUnsupportedRefresh))
}

func (h *Hub) supportsProfile(caps screenwire.Capabilities) bool {
	cadence := h.cadence
	if h.config.AcceptProfile != nil {
		cadence.PartialPolicy = refreshpolicy.Policy{}
	}
	return cadence.Supports(caps)
}
