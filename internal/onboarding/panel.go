package onboarding

// SetPanelProfile remembers the last profile accepted over the authenticated
// delivery transport. A revoked or pending identity cannot record a profile.
func (r *Registry) SetPanelProfile(id [16]byte, profile uint32) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, err := r.read(id)
	if err != nil || !record.Device.Enrolled || profile == 0 {
		return ErrEnrollment
	}
	if record.Device.PanelProfile == profile {
		return nil
	}
	record.Device.PanelProfile = profile
	return saveRecord(r.path(id), record)
}
