package cluster

import (
	"testing"

	"ntpdir/internal/core"
)

func TestServerNamesInHistoryAndClone(t *testing.T) {
	d := core.DefaultNTP()
	d.ServerNames = map[string]string{"8.8.8.8:123": "a"}
	c := core.CloneNTP(d)
	c.ServerNames["8.8.8.8:123"] = "changed"
	if d.ServerNames["8.8.8.8:123"] != "a" {
		t.Fatal("cloneNTP shares the names map")
	}
	a, b := core.NewDaemonConfig(), core.NewDaemonConfig()
	a.NTP, b.NTP = d, d
	b.NTP.ServerNames = map[string]string{"8.8.8.8:123": "b"}
	found := false
	for _, s := range ConfigSections(a, b) {
		if s.Label == "NTP server names" {
			found = true
		}
	}
	if !found {
		t.Fatal("a rename is not in the history entry")
	}
}
