package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestDNSDirAddrs(t *testing.T) {
	dnsdirWith(t, dnsdirConf)
	any, shared := dnsdirAddrs()
	if strings.Join(any, " ") != "203.0.113.53 203.0.113.54" {
		t.Errorf("anycast: %v", any)
	}
	if strings.Join(shared, " ") != "10.0.0.53 10.0.0.54 10.0.1.53 2001:db8::53" {
		t.Errorf("shared (the prefix length is dropped): %v", shared)
	}
	if got := dnsdirOffered(); len(got) != 6 {
		t.Errorf("offered: %v", got)
	}
	if set := dnsdirSharedSet(); !set["10.0.0.53"] || set["203.0.113.53"] {
		t.Errorf("shared set: %v", set)
	}
}

func TestWantPiggybackAdoptsAV167Gateway(t *testing.T) {
	dnsdirWith(t, dnsdirConf)
	dc := NewDaemonConfig()
	old := DefaultGroup()
	old.GroupID, old.Piggyback, old.Name, old.VIP4, old.Interface = 100, true, "dnsdir", "", ""
	dc.Groups = []GroupConfig{old}
	WantPiggyback(dc)
	if len(dc.Groups) != 2 || dc.Groups[0].GroupID != 100 || dc.Groups[0].PiggybackOf != 1 || dc.Groups[0].Name != "PHX" {
		t.Fatalf("not adopted: %+v", dc.Groups)
	}
}

func TestInactiveReason(t *testing.T) {
	own, pig := DefaultGroup(), DefaultGroup()
	pig.Piggyback = true
	restore := setDnsdir([]string{filepath.Join(t.TempDir(), "absent")}, "")
	if inactiveReason(own) != "" || inactiveReason(pig) == "" {
		t.Error("without dnsdir the own gateway runs and the piggyback one does not")
	}
	restore()
	withDnsdir(t)
	if inactiveReason(own) == "" || inactiveReason(pig) != "" {
		t.Error("with dnsdir the own gateway does not run and the piggyback one does")
	}
}

// With dnsdir installed a gateway of ntpdir's own is not started (no engine, no anycast) and says why; the piggyback gateway
// is, and answers on dnsdir's addresses.
func TestSupervisorStartsOnlyThePiggybackGateway(t *testing.T) {
	dnsdirWith(t, dnsdirConf)
	own := DefaultGroup()
	own.GroupID = 100
	pig := DefaultGroup()
	pig.GroupID, pig.Piggyback, pig.VIP4, pig.Interface, pig.DNSDirVIPs = 101, true, "", "", []string{"203.0.113.53"}
	dc := NewDaemonConfig()
	dc.Groups = []GroupConfig{own, pig}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := NewSupervisor(ctx, dc)
	s.Mu.Lock()
	s.StartGroupWhenReadyLocked(own)
	s.Mu.Unlock()
	if why := s.InactiveGroups()[100]; why == "" {
		t.Fatal("the gateway of ntpdir's own was not held back")
	}
	if len(s.engines) != 0 {
		t.Fatalf("engines were started: %v", s.engines)
	}
	s.Mu.Lock()
	s.StartGroupLocked(pig)
	started := s.anycast[101] != nil
	s.Mu.Unlock()
	if !started {
		t.Fatal("the piggyback gateway does not answer on dnsdir's address")
	}
	s.StopAll()
}

func TestPiggybackRefusal(t *testing.T) {
	dnsdirWith(t, dnsdirConf)
	own, pig := DefaultGroup(), DefaultGroup()
	own.GroupID, pig.GroupID, pig.Piggyback, pig.VIP4, pig.Interface = 100, 101, true, "", ""
	dc := NewDaemonConfig()
	dc.Groups = []GroupConfig{own, pig}
	for _, e := range []CanvasEdit{
		{Action: "add", Kind: "gateway", VIP: "10.9.0.1/24", Interface: "eth0"},
		{Action: "add", Kind: "anycast", Group: 101, Address: "203.0.113.9"},
		{Action: "add", Kind: "dnsdirvip", Group: 101, Address: "203.0.113.53"},
		{Action: "del", Kind: "gateway", Group: 101},
		{Action: "set", Kind: "gateway", Group: 101, VIP: "10.9.0.1/24"},
		{Action: "set", Kind: "gateway", Group: 101, Label: "NTP"},
		{Action: "pause", Kind: "gateway", Group: 101},
	} {
		if err := PiggybackRefusal(dc, e); err == nil {
			t.Errorf("%+v was accepted", e)
		}
	}
	for _, e := range []CanvasEdit{
		{Action: "add", Kind: "server", Group: 101, Server: "10.1.1.1"},
		{Action: "set", Kind: "gateway", Group: 100, VIP: "10.9.0.1/24"},
	} {
		if err := PiggybackRefusal(dc, e); err != nil {
			t.Errorf("%+v was refused: %v", e, err)
		}
	}
}

func TestPiggybackServing(t *testing.T) {
	srv := []CanvasServer{{Status: "ok"}}
	for _, c := range []struct {
		g    CanvasGateway
		want bool
	}{
		{CanvasGateway{Status: "ok", Servers: srv}, true},
		{CanvasGateway{Status: "warn", Servers: srv}, true},
		{CanvasGateway{Status: "warn"}, false},   // no NTP server to answer from
		{CanvasGateway{Status: "idle"}, false},   // holds none of the addresses
		{CanvasGateway{Status: "paused"}, false}, // paused here
		{CanvasGateway{Status: "bad", Servers: srv}, false},
	} {
		if got := PiggybackServing(c.g); got != c.want {
			t.Errorf("%s: %v, want %v", c.g.Status, got, c.want)
		}
	}
}
