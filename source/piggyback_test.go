package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ntpdir/internal/core"
)

// dnsdirWith installs a fake dnsdir (a marker and a configuration) for the test and returns the path of the configuration.
func dnsdirWith(t *testing.T, conf string) string {
	t.Helper()
	withDnsdir(t)
	p := filepath.Join(t.TempDir(), "dnsdir.conf")
	if err := os.WriteFile(p, []byte(conf), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(setDnsdirConf(p))
	return p
}

const dnsdirConf = `{"groups":[
 {"group_id":1,"name":"PHX","vip4":"10.0.0.53/24","vip6":"2001:db8::53/64","more_vip4":["10.0.0.54/24"],"extra_vips":["203.0.113.53"]},
 {"group_id":2,"name":"PTX","vip4":"10.0.1.53/24","extra_vips":["203.0.113.54","203.0.113.53"]}]}`

func TestWantPiggyback(t *testing.T) {
	dc := core.NewDaemonConfig()
	own := core.DefaultGroup()
	dc.Groups = []core.GroupConfig{own}
	// no dnsdir: nothing is added
	restore := setDnsdir([]string{filepath.Join(t.TempDir(), "absent")}, "")
	if core.WantPiggyback(dc) || len(dc.Groups) != 1 {
		t.Fatal("changed without dnsdir")
	}
	restore()
	conf := dnsdirWith(t, dnsdirConf)
	if !core.WantPiggyback(dc) || len(dc.Groups) != 3 {
		t.Fatalf("one gateway for each of dnsdir's was not made: %+v", dc.Groups)
	}
	phx, ptx := dc.Groups[1], dc.Groups[2]
	if !phx.Piggyback || phx.Name != "PHX" || phx.PiggybackOf != 1 || phx.GroupID == own.GroupID || phx.VIP4 != "" {
		t.Fatalf("PHX: %+v", phx)
	}
	if strings.Join(phx.DNSDirVIPs, " ") != "10.0.0.53 10.0.0.54 2001:db8::53 203.0.113.53" {
		t.Errorf("PHX addresses: %v", phx.DNSDirVIPs)
	}
	if strings.Join(phx.DNSDirShared, " ") != "10.0.0.53 10.0.0.54 2001:db8::53" || strings.Join(ptx.DNSDirShared, " ") != "10.0.1.53" {
		t.Errorf("shared addresses: %v %v", phx.DNSDirShared, ptx.DNSDirShared)
	}
	if ptx.Name != "PTX" || ptx.PiggybackOf != 2 || strings.Join(ptx.DNSDirVIPs, " ") != "10.0.1.53 203.0.113.53 203.0.113.54" {
		t.Errorf("PTX: %+v", ptx)
	}
	// the same anycast address on two of dnsdir's gateways is fine
	if err := dc.Validate(); err != nil {
		t.Fatalf("the gateways must validate: %v", err)
	}
	if core.WantPiggyback(dc) {
		t.Fatal("changed again with nothing new")
	}
	// a server added to one is the list of the others (the edit path calls syncPiggybackNTP)
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "add", Kind: "server", Group: phx.GroupID, Server: "198.51.100.1"}); err != nil {
		t.Fatal(err)
	}
	core.SyncPiggybackNTP(dc, phx.GroupID)
	if dc.Groups[2].NTP == nil || !strings.Contains(strings.Join(dc.Groups[2].NTP.Servers, " "), "198.51.100.1") {
		t.Fatalf("the list was not shared: %+v", dc.Groups[2].NTP)
	}
	// a gateway that was paused before (an earlier version allowed it) is running again: a pause here stops nothing
	dc.Groups[1].Paused, dc.Groups[1].PausedAll = true, true
	if !core.WantPiggyback(dc) || dc.Groups[1].Paused || dc.Groups[1].PausedAll {
		t.Fatalf("a pause was kept: %+v", dc.Groups[1])
	}
	// a new dnsdir gateway gets the same list; one that is gone takes its gateway with it; a rename follows
	if err := os.WriteFile(conf, []byte(`{"groups":[{"group_id":1,"name":"PHX2","vip4":"10.0.0.53/24","extra_vips":["203.0.113.99"]},{"group_id":3,"name":"LAX","vip4":"10.0.3.53/24"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if !core.WantPiggyback(dc) || len(dc.Groups) != 3 {
		t.Fatalf("did not follow dnsdir: %+v", dc.Groups)
	}
	names := []string{}
	for _, g := range dc.Groups {
		if g.Piggyback {
			names = append(names, g.Name)
			if g.NTP == nil || !strings.Contains(strings.Join(g.NTP.Servers, " "), "198.51.100.1") {
				t.Errorf("%s does not have the shared list", g.Name)
			}
		}
	}
	if strings.Join(names, " ") != "PHX2 LAX" {
		t.Errorf("names: %v", names)
	}
}

func TestMarkPiggyback(t *testing.T) {
	dnsdirWith(t, dnsdirConf)
	srv := func(st ...string) []core.CanvasServer {
		var out []core.CanvasServer
		for _, s := range st {
			out = append(out, core.CanvasServer{Status: s})
		}
		return out
	}
	up := func(n int, of int) []core.AnycastState {
		var out []core.AnycastState
		for i := 0; i < of; i++ {
			out = append(out, core.AnycastState{Addr: "10.0.0." + core.Itoa(i+1), External: true, Up: i < n})
		}
		return out
	}
	for _, c := range []struct {
		name    string
		g       core.CanvasGateway
		status  string
		contain string
	}{
		{"no addresses", core.CanvasGateway{Servers: srv("ok")}, "idle", "no addresses"},
		{"none held here", core.CanvasGateway{Servers: srv("ok"), Anycast: up(0, 2)}, "idle", "none of this DNSDirector"},
		{"no servers", core.CanvasGateway{Anycast: up(2, 2)}, "warn", "no NTP server is configured"},
		{"all down", core.CanvasGateway{Servers: srv("bad", "bad"), Anycast: up(2, 2)}, "bad", "no NTP server is healthy"},
		{"some down", core.CanvasGateway{Servers: srv("ok", "bad"), Anycast: up(2, 2)}, "warn", "some NTP servers are down"},
		{"some held", core.CanvasGateway{Servers: srv("ok"), Anycast: up(1, 2)}, "warn", "1 of DNSDirector's 2"},
		{"shared held elsewhere", core.CanvasGateway{PiggybackShared: []string{"10.0.0.53"}, Servers: srv("ok"), Anycast: []core.AnycastState{{Addr: "10.0.0.53", External: true}, {Addr: "203.0.113.53", External: true, Up: true}}}, "ok", "answering on 1"},
		{"fine", core.CanvasGateway{Servers: srv("ok", "ok"), Anycast: up(2, 2)}, "ok", "answering on 2 of this"},
		{"paused", core.CanvasGateway{Servers: srv("ok"), Anycast: up(2, 2), Paused: true}, "paused", "Paused"},
	} {
		c.g.Piggyback = true
		gs := []core.CanvasGateway{c.g}
		markPiggyback(gs)
		if gs[0].Status != c.status || !strings.Contains(gs[0].Detail, c.contain) {
			t.Errorf("%s: %s %q, want %s ... %q", c.name, gs[0].Status, gs[0].Detail, c.status, c.contain)
		}
	}
}
