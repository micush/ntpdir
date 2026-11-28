package cluster

import (
	"testing"
)

func TestPauseScopeEffectiveLiveShared(t *testing.T) {
	dc := pauseTestConfig()
	dc.PausedServersHere = []string{"192.0.2.2:123"}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	eff := dc.Effective()
	if eff.NTP.ServerPausedScope("192.0.2.2:123") != "node" {
		t.Fatal("effective config lost the node-local pause")
	}
	live := eff.NTP.Live()
	if len(live.Servers) != 1 || live.Servers[0] != "192.0.2.1:123" {
		t.Fatalf("live servers: %v", live.Servers)
	}
	// the node-local list is never replicated; the shared one is
	if SharedOf(dc).Hash() != SharedOf(pauseTestConfig()).Hash() {
		t.Fatal("node-local pauses changed the shared hash")
	}
	dc.NTP.PausedServers = []string{"192.0.2.2:123"}
	if SharedOf(dc).Hash() == SharedOf(pauseTestConfig()).Hash() {
		t.Fatal("shared server pause not replicated")
	}
}
