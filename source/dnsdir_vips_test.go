package main

import (
	"testing"

	"ntpdir/internal/core"
)

func TestDNSDirCanvasEdit(t *testing.T) {
	dc := core.NewDaemonConfig()
	dc.Groups = []core.GroupConfig{core.DefaultGroup()}
	ed := func(action, addr string) error {
		_, err := applyCanvasEdit(dc, core.CanvasEdit{Action: action, Kind: "dnsdirvip", Group: 1, Address: addr})
		return err
	}
	if err := ed("add", "203.0.113.53"); err != nil {
		t.Fatal(err)
	}
	if ed("add", "203.0.113.53") == nil || ed("add", "") == nil || ed("add", "10.0.0.0/8") == nil || ed("del", "203.0.113.99") == nil {
		t.Fatal("a bad edit was accepted")
	}
	if got := dc.Groups[0].DNSDirVIPs; len(got) != 1 || got[0] != "203.0.113.53" {
		t.Fatalf("got %v", got)
	}
	if err := ed("del", "203.0.113.53"); err != nil || len(dc.Groups[0].DNSDirVIPs) != 0 {
		t.Fatalf("not removed: %v %v", err, dc.Groups[0].DNSDirVIPs)
	}
}
