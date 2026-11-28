package cluster

import (
	"strings"
	"testing"

	"ntpdir/internal/core"
)

func TestSharedConfigCarriesGroupPools(t *testing.T) {
	g := core.DefaultGroup()
	d := testNTPCfg("1.1.1.1")
	d.ServerNames = map[string]string{"1.1.1.1": "one"}
	g.NTP = &d
	dc := core.NewDaemonConfig()
	dc.Groups = []core.GroupConfig{g}
	dc.NTP = testNTPCfg("9.9.9.9")
	if err := dc.Validate(); err != nil { // normalises addresses, as every real save does
		t.Fatal(err)
	}
	sh := SharedOf(dc)
	h1 := sh.Hash()

	// the replica starts without the group's pool and adopts it
	rep := core.NewDaemonConfig()
	rep.NTP = testNTPCfg("9.9.9.9")
	rg := core.DefaultGroup()
	rg.Interface = "eth7"
	rg.GroupID, rg.VIP4 = 1, g.VIP4
	rep.Groups = []core.GroupConfig{rg}
	changed, err := MergeShared(rep, sh, SeedsOf(dc))
	if err != nil || !changed {
		t.Fatalf("merge: %v %v", changed, err)
	}
	if rep.Groups[0].NTP == nil || len(rep.Groups[0].NTP.ServerNames) != 1 {
		t.Fatalf("the pool must replicate: %+v", rep.Groups[0].NTP)
	}
	if rep.Groups[0].Interface != "eth7" {
		t.Fatal("the interface stays local")
	}
	if SharedOf(rep).Hash() != h1 {
		t.Fatal("after the merge both nodes must hash the same")
	}
	// zero gateways replicate too
	empty := SharedConfig{NTP: dc.NTP, Groups: []SharedGroup{}}
	if err := empty.Validate(); err != nil {
		t.Fatalf("an empty shared config is valid: %v", err)
	}
	if _, err := MergeShared(rep, empty, nil); err != nil || len(rep.Groups) != 0 {
		t.Fatalf("empty merge: %v %d", err, len(rep.Groups))
	}
}

func TestHistoryDescribesCanvasChanges(t *testing.T) {
	mk := func(mut func(*core.GroupConfig)) *core.DaemonConfig {
		dc := core.NewDaemonConfig()
		d := testNTPCfg("1.1.1.1:123")
		dc.Groups[0].NTP = &d
		if mut != nil {
			mut(&dc.Groups[0])
		}
		return dc
	}
	before := mk(nil)
	after := mk(func(g *core.GroupConfig) {
		g.NTP.Servers = append(g.NTP.Servers, "2.2.2.2:123")
	})
	var detail string
	for _, s := range ConfigSections(before, after) {
		detail += s.Label + ": " + s.Detail + "\n"
	}
	for _, want := range []string{"servers added 2.2.2.2:123"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("history should say %q, got:\n%s", want, detail)
		}
	}
}
