package main

import (
	"context"
	"fmt"
	"time"

	"ntpdir/internal/cluster"
	"ntpdir/internal/core"
)

// syncPiggyback keeps the piggyback gateway in step with dnsdir.  Only the primary of a cluster (or a node on its own) writes;
// the others get the change with the shared settings.
func (m *Mgmt) syncPiggyback() error {
	if !core.DnsdirPresent() {
		return nil
	}
	if m.cl.Enabled() && m.cl.Snapshot().Role == cluster.RoleReplica {
		return nil
	}
	m.cfgMu.Lock()
	dc, _, err := m.LiveConfig()
	m.cfgMu.Unlock()
	if err != nil {
		return err
	}
	if !core.WantPiggyback(dc) {
		return nil
	}
	if err := m.PutConfig(dc, "DNSDirector", "DNSDirector addresses"); err != nil {
		return fmt.Errorf("could not follow DNSDirector's addresses: %w", err)
	}
	core.Infof("piggyback: answering NTP on the addresses of DNSDirector's %d gateway(s)", len(core.DnsdirGateways()))
	return nil
}

// RunPiggyback is the loop behind syncPiggyback.
func (m *Mgmt) RunPiggyback(ctx context.Context) {
	t := time.NewTicker(core.PiggybackEvery)
	defer t.Stop()
	last := ""
	for {
		if err := m.syncPiggyback(); err != nil && err.Error() != last {
			last = err.Error()
			core.Warnf("%v", err)
		} else if err == nil {
			last = ""
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
