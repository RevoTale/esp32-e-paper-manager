package screenclient

import "github.com/RevoTale/esp32-e-paper-manager/screenwire"

// Probe checks a remembered connection using read-only Hello. It cannot adopt
// ownership, reconcile an unknown update, or perform a physical refresh. The
// single client owner must reconcile pending identity before an idle probe.
func (c *Client) Probe() error {
	if c.Pending() {
		return ErrPending
	}
	if !c.bound {
		return ErrConnection
	}
	r, err := c.exchange(screenwire.Record{Kind: screenwire.Hello})
	if err != nil {
		return err
	}
	if err = remoteOK(r.Status); err != nil {
		return err
	}
	if r.Status.Boot != c.lease.Boot || r.Status.Generation != c.lease.Generation || r.Capabilities != c.caps {
		c.bound = false
		return ErrResync
	}
	return nil
}

// CooldownMS is the remaining physical interval reported in the last successful Hello.
func (c *Client) CooldownMS() uint32 { return c.cooldownMS }

// VerifyBaseline queries the last confirmed transaction after reconnect without
// restaging pixels. A lost or overwritten physical baseline needs a fresh scene.
func (c *Client) VerifyBaseline() error {
	if c.Baseline() == ([32]byte{}) {
		return ErrPending
	}
	current, err := c.previousImageCurrent()
	if err != nil {
		return err
	}
	if !current {
		return ErrResync
	}
	return nil
}
