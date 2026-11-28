package cluster

import (
	"encoding/json"
	"strings"
	"testing"

	"ntpdir/internal/core"
)

func TestNodePauseFlagIsLocalAndOptional(t *testing.T) {
	dc := core.NewDaemonConfig()
	if b, _ := json.Marshal(dc); strings.Contains(string(b), "node_paused") {
		t.Fatalf("a config that never paused the node must have no node_paused key (older versions reject unknown keys): %s", b)
	}
	dc.NodePaused = true
	b, _ := json.Marshal(dc)
	var back core.DaemonConfig
	if err := json.Unmarshal(b, &back); err != nil || !back.NodePaused {
		t.Fatalf("round trip: %v %+v", err, back.NodePaused)
	}
	if sb, _ := json.Marshal(SharedOf(dc)); strings.Contains(string(sb), "paused") {
		t.Fatalf("the node pause is per node and must not be replicated: %s", sb)
	}
}

func TestNodePauseHistoryReadsInWords(t *testing.T) {
	a, b := core.NewDaemonConfig(), core.NewDaemonConfig()
	b.NodePaused = true
	var found bool
	for _, s := range ConfigSections(a, b) {
		if s.Label == "Node" && strings.Contains(s.Detail, "paused") {
			found = true
		}
	}
	if !found {
		t.Fatalf("history diff: %+v", ConfigSections(a, b))
	}
}

// Pausing the primary moves the primary role to a node that is running, never to a paused one.
func TestPickSuccessorSkipsPausedNodes(t *testing.T) {
	peers := []core.PeerView{
		{Addr: "10.0.0.1:12381", Self: true, IsPrimary: true, Reachable: true},
		{Addr: "10.0.0.2:12381", Reachable: true, NodePaused: true, SharedRev: 9},
		{Addr: "10.0.0.3:12381", Reachable: true, SharedRev: 5},
	}
	if got := pickSuccessor(peers, "1"); got != "10.0.0.3:12381" {
		t.Fatalf("successor %q, want the running node", got)
	}
	peers[2].NodePaused = true
	if got := pickSuccessor(peers, "1"); got != "" {
		t.Fatalf("every other node is paused: successor %q", got)
	}
}
