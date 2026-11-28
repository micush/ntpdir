package cluster

import (
	"testing"

	"ntpdir/internal/core"
)

func TestDNSDirVIPSharedAcrossCluster(t *testing.T) {
	dc := core.NewDaemonConfig()
	dc.Groups = []core.GroupConfig{core.DefaultGroup()}
	plain := SharedOf(dc).Hash()
	dc.Groups[0].DNSDirVIPs = []string{}
	if SharedOf(dc).Hash() != plain {
		t.Fatal("an empty list changes the cluster hash")
	}
	dc.Groups[0].DNSDirVIPs = []string{"203.0.113.53"}
	sh := SharedOf(dc)
	if sh.Hash() == plain {
		t.Fatal("the dnsdir addresses are not shared")
	}
	rep := core.NewDaemonConfig()
	rep.Groups = []core.GroupConfig{core.DefaultGroup()}
	if changed, err := MergeShared(rep, sh, nil); err != nil || !changed || len(rep.Groups[0].DNSDirVIPs) != 1 {
		t.Fatalf("replica did not receive it: %v %v %v", changed, err, rep.Groups[0].DNSDirVIPs)
	}
}
