package main

import (
	"context"
	"os"
	"testing"
	"time"

	"ntpdir/internal/core"
)

// The node is paused, chrony restarted, and the node resumed only when chrony is synchronised again.
func TestChronyRollPausesRestartsWaitsResumes(t *testing.T) {
	f := hookChrony(t)
	od, os_ := core.ChronyDrainWait, core.ChronySyncWait
	core.ChronyDrainWait, core.ChronySyncWait = 10*time.Millisecond, 5*time.Second
	t.Cleanup(func() { core.ChronyDrainWait, core.ChronySyncWait = od, os_ })
	mg := newPowerMgmt(t)
	if err := core.NewDaemonConfig().Save(mg.confPath); err != nil {
		t.Fatal(err)
	}
	mg.othersFn = func() int { return 1 }
	core.Chrony.KeyFile = t.TempDir() + "/applied"
	d := core.DefaultNTP()
	d.ClientRate = 8
	core.Chrony.ApplyClients(d)
	if !core.Chrony.NeedsRestart() {
		t.Fatal("no restart is waiting")
	}
	// chrony is up and synchronised only after the restart
	f.answers["-c -m tracking sources -n"] = ""
	synced := false
	pausedAtRestart := false
	core.ChronyRestart = func() error {
		st, _ := mg.NodePauseStatus()
		pausedAtRestart = st.Paused
		synced = true
		return nil
	}
	ot := core.ChronyRollTrack
	core.ChronyRollTrack = func() core.ChronyState { return core.ChronyState{Running: true, Synced: synced} }
	t.Cleanup(func() { core.ChronyRollTrack = ot })

	mg.croll.Running.Store(true)
	mg.chronyRollRun(context.Background())
	if !pausedAtRestart {
		t.Fatal("chrony was restarted before the node was paused")
	}
	if st, _ := mg.NodePauseStatus(); st.Paused {
		t.Fatal("the node was not resumed")
	}
	if core.Chrony.NeedsRestart() {
		t.Fatal("the new settings were not marked as applied")
	}
	if _, err := os.Stat(mg.rollMarkerPath()); err == nil {
		t.Fatal("the marker was left behind")
	}
	if mg.ChronyRollLabel() != "" {
		t.Fatalf("label %q", mg.ChronyRollLabel())
	}
}

// A node that cannot be taken out of service (it is the last) restarts chrony anyway; one that was paused before stays paused.
func TestChronyRollWithoutPauseAndFailure(t *testing.T) {
	hookChrony(t)
	od, os_ := core.ChronyDrainWait, core.ChronySyncWait
	core.ChronyDrainWait, core.ChronySyncWait = 10*time.Millisecond, 300*time.Millisecond
	t.Cleanup(func() { core.ChronyDrainWait, core.ChronySyncWait = od, os_ })
	mg := newPowerMgmt(t)
	if err := core.NewDaemonConfig().Save(mg.confPath); err != nil {
		t.Fatal(err)
	}
	mg.othersFn = func() int { return 0 } // alone: the pause is refused
	core.Chrony.KeyFile = t.TempDir() + "/applied"
	d := core.DefaultNTP()
	d.ListenPort = 1123
	core.Chrony.ApplyClients(d)
	restarted := false
	core.ChronyRestart = func() error { restarted = true; return nil }
	ot := core.ChronyRollTrack
	core.ChronyRollTrack = func() core.ChronyState { return core.ChronyState{Running: true, Synced: false} } // never synchronises
	t.Cleanup(func() { core.ChronyRollTrack = ot })
	mg.croll.Running.Store(true)
	mg.chronyRollRun(context.Background())
	if !restarted {
		t.Fatal("not restarted")
	}
	if st, _ := mg.NodePauseStatus(); st.Paused {
		t.Fatal("an unpausable node was paused")
	}
	if mg.ChronyRollLabel() != core.RollFailed {
		t.Fatalf("a chrony that does not synchronise is a failure, label %q", mg.ChronyRollLabel())
	}
}
