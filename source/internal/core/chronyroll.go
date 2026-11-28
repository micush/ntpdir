package core

import (
	"sync"
	"sync/atomic"
	"time"
)

// The rolling chrony restart.  chrony reads its port and rate limit only when it starts, so a change of either needs a
// restart, and a restart means the node answers nothing for a while (chrony comes back unsynchronised and has to poll
// its sources again).  So the nodes do it one at a time, and each takes itself out of service first:
//
//	pause the node (its gateways resign and the others take over), restart chrony, wait until it is synchronised,
//	resume the node.
//
// There is no coordinator: every node looks at what the others say about themselves (the "chrony_roll" field of the
// cluster status: pending, restarting or failed) and goes when nobody is restarting or failed and no node with a lower
// address is waiting.  A node that is alone, or whose gateways nobody else could carry, restarts without pausing (the
// pause itself is refused then): that is the gap, and the help says so.

const (
	rollPending    = "pending"
	rollRestarting = "restarting"
	RollFailed     = "failed"
)

var (
	ChronyDrainWait  = 5 * time.Second  // after pausing: the other nodes take over before chrony stops
	ChronySyncWait   = 3 * time.Minute  // how long chrony may take to synchronise again
	ChronyRetryWait  = 10 * time.Minute // a failed node tries again after this, and holds the others until then
	ChronyStartAfter = 15 * time.Second // how long a change is known before a node starts: the others have seen it by then
)

// chronyRollTrack reads chrony's state while the roll waits for it to synchronise (tests replace it).
var ChronyRollTrack = func() ChronyState { return Chrony.ReadState() }

type ChronyRoll struct {
	Mu       sync.Mutex  `json:"-"`
	Running  atomic.Bool `json:"-"`
	Failed   string      `json:"-"`
	FailedAt time.Time   `json:"-"`
	Waiting  string      `json:"-"`
	Since    time.Time   `json:"-"` // since when this node has had a restart to do
}

// label is what the cluster status carries: "" when this node has nothing to do.
func (r *ChronyRoll) Label(need bool) string {
	switch {
	case r.Running.Load():
		return rollRestarting
	}
	r.Mu.Lock()
	defer r.Mu.Unlock()
	switch {
	case r.Failed != "":
		return RollFailed
	case need:
		return rollPending
	}
	return ""
}

// text is a few words for the NTP page.
func (r *ChronyRoll) Text(need bool) string {
	switch r.Label(need) {
	case rollRestarting:
		return "restarting chrony"
	case RollFailed:
		r.Mu.Lock()
		defer r.Mu.Unlock()
		return "restart failed: " + r.Failed
	case rollPending:
		r.Mu.Lock()
		defer r.Mu.Unlock()
		if r.Waiting != "" {
			return "restart waiting: " + r.Waiting
		}
		return "restart waiting"
	}
	return ""
}

func (r *ChronyRoll) SetWaiting(w string) { r.Mu.Lock(); r.Waiting = w; r.Mu.Unlock() }

func (r *ChronyRoll) Fail(why string) {
	r.Mu.Lock()
	r.Failed, r.FailedAt = why, time.Now()
	r.Mu.Unlock()
}

// chronyMayGo says whether this node may restart chrony now, given what the members say.  peers includes this node
// (Self).  Members that are not reachable are ignored: they cannot be waited for.
func ChronyMayGo(peers []PeerView) (bool, string) {
	self := ""
	for _, p := range peers {
		if p.Self {
			self = p.Addr
		}
	}
	for _, p := range peers {
		if p.Self || !p.Reachable {
			continue
		}
		switch {
		case p.ChronyRoll == rollRestarting:
			return false, p.Addr + " is restarting chrony"
		case p.ChronyRoll == RollFailed:
			return false, p.Addr + " failed to restart chrony"
		case p.Updating:
			return false, p.Addr + " is installing an update"
		case p.ChronyRoll == rollPending && p.Addr < self:
			return false, p.Addr + " is first"
		}
	}
	return true, ""
}

type RollMarker struct {
	Paused bool `json:"paused"` // this roll paused the node, so it must resume it
}
