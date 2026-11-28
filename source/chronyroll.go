package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"ntpdir/internal/core"
)

// ChronyRollLabel is this node's part in the rolling restart, for the cluster status.
func (m *Mgmt) ChronyRollLabel() string { return m.croll.Label(core.Chrony.NeedsRestart()) }

// ChronyRollText is the same in words, for the NTP page and --show-ntp.
func (m *Mgmt) ChronyRollText() string { return m.croll.Text(core.Chrony.NeedsRestart()) }

func (m *Mgmt) rollMarkerPath() string { return filepath.Join(m.stateDir, "chrony-roll.json") }

func (m *Mgmt) loadRollMarker() (core.RollMarker, bool) {
	var mk core.RollMarker
	b, err := os.ReadFile(m.rollMarkerPath())
	if err != nil || json.Unmarshal(b, &mk) != nil {
		return mk, false
	}
	return mk, true
}

func (m *Mgmt) saveRollMarker(mk core.RollMarker) {
	b, _ := json.Marshal(mk)
	_ = os.WriteFile(m.rollMarkerPath(), b, 0o600)
}

// ChronyRollTick looks, every few seconds, whether this node has a chrony restart to do and whether it is its turn.
func (m *Mgmt) ChronyRollTick(ctx context.Context) {
	r := &m.croll
	if r.Running.Load() {
		return
	}
	_, leftover := m.loadRollMarker() // a roll that was cut short (the daemon stopped) while the node was paused by it
	need := core.Chrony.NeedsRestart()
	if !need && !leftover {
		r.Mu.Lock()
		r.Failed, r.Waiting, r.Since = "", "", time.Time{}
		r.Mu.Unlock()
		return
	}
	r.Mu.Lock()
	if r.Failed != "" && time.Since(r.FailedAt) < core.ChronyRetryWait {
		r.Mu.Unlock()
		return
	}
	r.Failed = ""
	if r.Since.IsZero() {
		r.Since = time.Now()
	}
	young := !leftover && time.Since(r.Since) < core.ChronyStartAfter
	r.Mu.Unlock()
	if young {
		return
	}
	if m.upd != nil && m.upd.Busy() {
		r.SetWaiting("an update is being installed here")
		return
	}
	if !leftover && m.cl != nil && m.cl.Enabled() {
		if ok, why := core.ChronyMayGo(m.cl.View().Peers); !ok {
			r.SetWaiting(why)
			return
		}
	}
	r.SetWaiting("")
	if r.Running.CompareAndSwap(false, true) {
		go m.chronyRollRun(ctx)
	}
}

// chronyRollRun is one node's turn.
func (m *Mgmt) chronyRollRun(ctx context.Context) {
	r := &m.croll
	defer r.Running.Store(false)
	mk, leftover := m.loadRollMarker()
	core.Infof("chrony: restarting chrony to apply a new port or rate limit")
	if !leftover {
		if st, err := m.NodePauseStatus(); err == nil && !st.Paused {
			if _, err := m.NodePause(true, "chrony restart"); err != nil {
				// alone, or the last node serving a gateway: nobody could take over, so the gap is accepted
				core.Infof("chrony: restarting without taking the node out of service (%v)", err)
			} else {
				mk.Paused = true
				m.saveRollMarker(mk)
				select { // the other nodes take over
				case <-ctx.Done():
					return
				case <-time.After(core.ChronyDrainWait):
				}
			}
		}
		if err := core.ChronyRestart(); err != nil {
			core.Warnf("chrony: restart failed: %v", err)
			r.Fail(err.Error())
			m.chronyRollResume(mk)
			return
		}
		core.Chrony.MarkApplied()
		core.Chrony.Mu.Lock()
		core.Chrony.Pending = true // the sources added at run time are gone: write them again
		core.Chrony.Mu.Unlock()
	}
	ok := false
	deadline := time.Now().Add(core.ChronySyncWait)
	for time.Now().Before(deadline) {
		if st := core.ChronyRollTrack(); st.Running && st.Synced {
			ok = true
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
	m.chronyRollResume(mk)
	if !ok {
		why := "chrony was not synchronised after " + core.ChronySyncWait.String()
		core.Warnf("chrony: %s; the other nodes wait until this is looked at", why)
		r.Fail(why)
		return
	}
	core.Infof("chrony: restarted and synchronised")
}

// chronyRollResume puts the node back into service if this roll paused it.
func (m *Mgmt) chronyRollResume(mk core.RollMarker) {
	if !mk.Paused {
		return
	}
	if _, err := m.NodePause(false, "chrony restart"); err != nil {
		core.Warnf("chrony: could not resume the node: %v", err)
		return
	}
	_ = os.Remove(m.rollMarkerPath())
}
