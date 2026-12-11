package main

import (
	"errors"
	"flag"
	"time"

	"github.com/RevoTale/esp32-e-paper-manager/manager"
	"github.com/RevoTale/esp32-e-paper-manager/refreshpolicy"
	"github.com/RevoTale/esp32-e-paper-manager/screendelivery"
)

type partialConfig struct {
	enabled              bool
	policy               refreshpolicy.Policy
	maxUpdates, maxBytes int
}

func partialFlags(f *flag.FlagSet, p *partialConfig, enabled bool) {
	f.BoolVar(&p.enabled, "experimental-partial", enabled, "enable small updates for the region-capable 7.5 V2 profile")
	f.DurationVar(&p.policy.Normal, "partial-interval", time.Second, "normal partial budget; not a panel safety guarantee")
	f.DurationVar(&p.policy.Urgent, "partial-urgent-interval", time.Second, "urgent partial budget; cannot bypass BUSY")
	f.IntVar(&p.maxUpdates, "partial-max-updates", 5, "operator limit of consecutive partials before full")
	f.IntVar(&p.maxBytes, "partial-max-bytes", 12000, "operator limit per packed old/new region plane")
}

func validatePartial(c screenConfig) error {
	p := c.partial
	if !p.enabled {
		return nil
	}
	if !c.refreshPolicy || c.size.Width != 800 || c.size.Height != 480 || p.maxUpdates < 1 || p.maxUpdates > 65535 || p.maxBytes < 4 || p.maxBytes > 48000 {
		return errors.New("partial candidate requires refresh-policy, 800x480, 1..65535 updates and 4..48000 bytes")
	}
	var cadence screendelivery.Cadence
	return cadence.ConfigurePartial(p.policy)
}

func (p partialConfig) options() *manager.ScreenPartialOptions {
	if !p.enabled {
		return nil
	}
	// Hardware geometry: V2 specification R90h; see docs/esp32-partial-research.md.
	return &manager.ScreenPartialOptions{
		Rules:          screendelivery.RegionRules{MinWidth: 16, MinHeight: 2, MaxBytes: p.maxBytes},
		MaxConsecutive: uint16(p.maxUpdates),
	}
}

// Portable sessions may negotiate current firmware with bounded region budgets.
func (p partialConfig) portableLimits() partialConfig {
	if p.policy.Normal > 0 {
		p.policy.Normal = max(p.policy.Normal, time.Second)
	}
	if p.policy.Urgent > 0 {
		p.policy.Urgent = max(p.policy.Urgent, time.Second)
	}
	p.maxUpdates = min(p.maxUpdates, 5)
	p.maxBytes = min(p.maxBytes, 12000)
	return p
}
