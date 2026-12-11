package manager

import (
	"github.com/RevoTale/esp32-e-paper-manager/display"
	"github.com/RevoTale/esp32-e-paper-manager/refreshstamp"
	"github.com/RevoTale/esp32-e-paper-manager/screendelivery"
)

// reconfigurePanel is called by the pump after resolving the previous lease.
// It keeps the author's revision and markup and schedules a fresh full frame.
func (s *Screen) reconfigurePanel(size display.Size, partial bool) error {
	if !validScreenSize(size) {
		return ErrConfiguration
	}
	area, err := refreshstamp.Bounds(size)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cycles == nil || s.state.InFlight != 0 {
		return ErrConflict
	}
	if partial && s.cycles.partialOptions != nil {
		if err := s.cycles.partialOptions.Rules.Validate(size); err != nil {
			return err
		}
	}
	s.cycles.panelPartial = partial
	s.size = size
	s.baseline = nil
	s.state.Confirmed = 0
	s.state.FullRefresh = nil
	s.state.Failure, s.state.RefreshFailure, s.state.Warnings = nil, nil, nil
	s.cycles.area, s.cycles.partials = area, 0
	s.invalidateStamp()
	s.clearRejected()
	s.cycles.resync = true
	s.notify()
	return nil
}

func (r *screenRecovery) updateGeometry() error {
	source, ok := r.transport.(screendelivery.PanelGeometrySource)
	if !ok {
		return nil
	}
	profile, ok := source.PanelGeometry()
	if !ok || r.profile == profile {
		return nil
	}
	if err := r.resolve(false); err != nil {
		return err
	}
	if err := r.pump.screen.reconfigurePanel(profile.Size, profile.Partial); err != nil {
		return err
	}
	r.profile = profile
	return nil
}

// allowsPartial requires the screen lock after the delivery pump starts.
func (s *Screen) allowsPartial() bool {
	return s.cycles != nil && s.cycles.partialOptions != nil &&
		(!s.cycles.negotiatedPanel || s.cycles.panelPartial)
}

func (s *Screen) acceptsPartial() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.partialEnabled && s.allowsPartial()
}
