package screendelivery

import "github.com/RevoTale/esp32-e-paper-manager/display"

// PanelGeometry identifies one negotiated monochrome panel layout.
type PanelGeometry struct {
	Size    display.Size
	ID      uint32
	Version uint16
	Partial bool
}

// PanelGeometrySource is optional on recovering senders. The delivery owner
// reads it after WaitReady, when the transport has authenticated the profile.
type PanelGeometrySource interface {
	PanelGeometry() (PanelGeometry, bool)
}
