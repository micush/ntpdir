package cluster

import (
	"testing"

	"ntpdir/internal/core"
)

func TestPiggybackValidate(t *testing.T) {
	g := core.DefaultGroup()
	g.Piggyback, g.VIP4, g.Interface = true, "", ""
	if err := g.Validate(); err != nil {
		t.Errorf("no address and no interface: %v", err)
	}
	g.VIP4 = "10.0.0.1/24"
	if err := g.Validate(); err == nil {
		t.Error("a piggyback gateway with an address of its own was accepted")
	}
	a, b := core.DefaultGroup(), core.DefaultGroup()
	a.Piggyback, a.PiggybackOf, a.VIP4, a.Interface, a.GroupID = true, 1, "", "", 100
	b.Piggyback, b.PiggybackOf, b.VIP4, b.Interface, b.GroupID = true, 1, "", "", 101
	dc := core.NewDaemonConfig()
	dc.Groups = []core.GroupConfig{a, b}
	if err := dc.Validate(); err == nil {
		t.Error("two gateways mirroring one dnsdir gateway were accepted")
	}
	// the flag travels with the shared settings
	dc.Groups = []core.GroupConfig{a}
	sh := SharedOf(dc)
	if len(sh.Groups) != 1 || !sh.Groups[0].Piggyback {
		t.Fatalf("shared: %+v", sh.Groups)
	}
	var back core.GroupConfig
	applySharedGroup(&back, sh.Groups[0])
	if !back.Piggyback {
		t.Fatal("not applied")
	}
}
