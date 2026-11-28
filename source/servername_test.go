package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"ntpdir/internal/core"
)

func TestCanvasEditServerNames(t *testing.T) {
	dc := core.NewDaemonConfig()
	dc.Groups = []core.GroupConfig{}
	do := func(e core.CanvasEdit) string {
		t.Helper()
		msg, err := applyCanvasEdit(dc, e)
		if err != nil {
			t.Fatalf("%+v: %v", e, err)
		}
		return msg
	}
	do(core.CanvasEdit{Action: "add", Kind: "gateway", VIP: "10.0.0.1/24", Interface: "eth0"})
	do(core.CanvasEdit{Action: "add", Kind: "server", Group: 100, Server: "10.0.0.53", Label: "ntp-a"})
	do(core.CanvasEdit{Action: "add", Kind: "server", Group: 100, Server: "10.0.0.54"})
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	d := dc.Groups[0].NTP
	if d.ServerNames["10.0.0.53:123"] != "ntp-a" || len(d.ServerNames) != 1 {
		t.Fatalf("a name given while adding: %v", d.ServerNames)
	}
	if g := dc.Groups[0]; g.Name != "" {
		t.Fatalf("the gateway must not take the server's name: %q", g.Name)
	}
	do(core.CanvasEdit{Action: "set", Kind: "server", Group: 100, Server: "10.0.0.54", Label: "ntp-b"})
	do(core.CanvasEdit{Action: "set", Kind: "server", Group: 100, Server: "10.0.0.53", Label: "primary"})
	if err := dc.Validate(); err != nil || d.ServerNames["10.0.0.53:123"] != "primary" || d.ServerNames["10.0.0.54:123"] != "ntp-b" {
		t.Fatalf("renamed: %v %v", d.ServerNames, err)
	}
	do(core.CanvasEdit{Action: "set", Kind: "server", Group: 100, Server: "10.0.0.53", Label: "-"})
	if _, has := d.ServerNames["10.0.0.53:123"]; has {
		t.Fatalf("not cleared: %v", d.ServerNames)
	}
	for e, want := range map[core.CanvasEdit]string{
		{Action: "set", Kind: "server", Group: 100, Server: "10.0.0.99", Label: "x"}: "not on gateway",
		{Action: "set", Kind: "server", Group: 100, Server: "10.0.0.53"}:             "--label",
		{Action: "set", Kind: "server", Group: 100, Label: "x"}:                      "--server",
	} {
		if _, err := applyCanvasEdit(dc, e); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%+v: want %q, got %v", e, want, err)
		}
	}
	// a name too long is refused when the config is validated
	do(core.CanvasEdit{Action: "set", Kind: "server", Group: 100, Server: "10.0.0.54", Label: strings.Repeat("x", 60)})
	if dc.Validate() == nil {
		t.Fatal("a 60-character name was accepted")
	}
	do(core.CanvasEdit{Action: "set", Kind: "server", Group: 100, Server: "10.0.0.54", Label: "ntp-b"})
	// deleting the server takes its name along (a stale name would make the config invalid)
	do(core.CanvasEdit{Action: "del", Kind: "server", Group: 100, Server: "10.0.0.54"})
	if err := dc.Validate(); err != nil || len(d.ServerNames) != 0 {
		t.Fatalf("after deleting: %v %v", d.ServerNames, err)
	}
}

func TestCanvasCarriesServerNames(t *testing.T) {
	a, b := newFakeNTP(t), newFakeNTP(t)
	d := testNTPCfg(a.addr, b.addr)
	d.ServerNames = map[string]string{a.addr: "ntp-a"}
	g := core.DefaultGroup()
	g.NTP = &d
	dc := core.NewDaemonConfig()
	dc.Groups = []core.GroupConfig{g}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	s := core.NewSupervisor(context.Background(), dc)
	s.RefreshPool(dc, true)
	t.Cleanup(func() { s.StopAll() })
	cv := buildCanvas(dc, nil, s.PoolList())
	got := map[string]string{}
	for _, sv := range cv[0].Servers {
		got[sv.Addr] = sv.Name
	}
	if got[a.addr] != "ntp-a" || got[b.addr] != "" {
		t.Fatalf("names on the canvas: %v", got)
	}
	js, _ := json.Marshal(cv[0].Servers)
	var raw []map[string]any
	if err := json.Unmarshal(js, &raw); err != nil {
		t.Fatal(err)
	}
	withName := 0
	for _, m := range raw {
		if _, ok := m["name"]; ok {
			withName++
		}
	}
	if withName != 1 {
		t.Fatalf("only the named server carries a name field: %s", js)
	}

	// a rename is only a label: the pool keeps running (probe history, cache) and is not rebuilt
	p := s.PoolFor(1)
	nu := *dc
	d2 := d
	d2.ServerNames = map[string]string{a.addr: "renamed", b.addr: "ntp-b"}
	g2 := g
	g2.NTP = &d2
	nu.Groups = []core.GroupConfig{g2}
	s.RefreshPool(&nu, true)
	if s.PoolFor(1) != p {
		t.Fatal("renaming a server restarted its pool")
	}
	if cv := buildCanvas(&nu, nil, s.PoolList()); cv[0].Servers[0].Name != "renamed" && cv[0].Servers[1].Name != "renamed" {
		t.Fatalf("the new name is not drawn: %+v", cv[0].Servers)
	}
}
