package core

import (
	"context"
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestGroupsKeyMeaning(t *testing.T) {
	load := func(js string) *DaemonConfig {
		t.Helper()
		dc := NewDaemonConfig()
		if err := json.Unmarshal([]byte(js), dc); err != nil {
			t.Fatal(err)
		}
		return dc
	}
	if n := len(load(`{}`).Groups); n != 1 {
		t.Fatalf("absent groups = default group, got %d", n)
	}
	if n := len(load(`{"groups":null}`).Groups); n != 1 {
		t.Fatalf("null groups = default group, got %d", n)
	}
	dc := load(`{"groups":[]}`)
	if dc.Groups == nil || len(dc.Groups) != 0 {
		t.Fatalf("explicit empty groups must stay empty: %v", dc.Groups)
	}
	if err := dc.Validate(); err != nil {
		t.Fatalf("a config with no gateways is valid: %v", err)
	}
	// and it survives a save/load round trip as [] (not null, not the default)
	path := t.TempDir() + "/c.json"
	if err := dc.Save(path); err != nil {
		t.Fatal(err)
	}
	back, err := LoadConfig(path)
	if err != nil || len(back.Groups) != 0 {
		t.Fatalf("round trip: %v %v", back, err)
	}
}

func TestDuplicateSharedAddressRefused(t *testing.T) {
	dc := NewDaemonConfig()
	g2 := DefaultGroup()
	g2.GroupID = 2
	dc.Groups = append(dc.Groups, g2) // same 10.0.0.1/24 as group 1
	err := dc.Validate()
	if err == nil || !strings.Contains(err.Error(), "shared address") {
		t.Fatalf("two gateways on one address must be refused: %v", err)
	}
	dc.Groups[1].VIP4 = "10.0.1.1/24"
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestSupervisorPerGroupPools(t *testing.T) {
	a, b, shared := newFakeNTP(t), newFakeNTP(t), newFakeNTP(t)
	mk := func(id int, vip string, own *NTPConfig) GroupConfig {
		g := DefaultGroup()
		g.GroupID, g.VIP4, g.NTP = id, vip, own
		return g
	}
	da, db := testNTPCfg(a.addr), testNTPCfg(b.addr)
	dc := NewDaemonConfig()
	dc.NTP = testNTPCfg(shared.addr)
	dc.Groups = []GroupConfig{mk(1, "10.1.0.1/24", &da), mk(2, "10.2.0.1/24", &db), mk(3, "10.3.0.1/24", nil)}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	s := NewSupervisor(context.Background(), dc)
	s.RefreshPool(dc, true)
	t.Cleanup(func() { s.StopAll() })
	if n := len(s.PoolList()); n != 3 {
		t.Fatalf("want 3 pools (two own + shared), got %d", n)
	}
	addrOf := func(gid int) string { return s.PoolFor(gid).Servers[0].Addr }
	if addrOf(1) != a.addr || addrOf(2) != b.addr || addrOf(3) != shared.addr {
		t.Fatalf("groups use the wrong pools: %s %s %s", addrOf(1), addrOf(2), addrOf(3))
	}
	// an unchanged pool is kept (same object), a changed one replaced, a removed one stopped
	p1, p2 := s.PoolFor(1), s.PoolFor(2)
	nu := *dc
	db2 := da
	db2.ListenPort = 12300
	nu.Groups = []GroupConfig{mk(1, "10.1.0.1/24", &da), mk(2, "10.2.0.1/24", &db2)}
	s.RefreshPool(&nu, true)
	if s.PoolFor(1) != p1 {
		t.Fatal("unchanged pool must be kept")
	}
	if s.PoolFor(2) == p2 {
		t.Fatal("changed pool must be replaced")
	}
	if s.PoolFor(3) != nil || len(s.PoolList()) != 2 { // only the topology feeds chrony: the shared list is not a pool of its own
		t.Fatal("removed group's pool must be gone")
	}
	if s.ntpFor(2).ListenPort != 12300 {
		t.Fatal("ntpFor must follow the new settings")
	}
}

// The GUI's New gateway form starts from the same list as the command line (DEFAULT_SERVERS in webui/app/topology.js).
func TestDefaultServersMatchTheGUI(t *testing.T) {
	b, err := guiScripts()
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`const DEFAULT_SERVERS = \[([^\]]*)\];`).FindSubmatch(b)
	if m == nil {
		t.Fatal("DEFAULT_SERVERS not found in the GUI scripts")
	}
	var js []string
	for _, q := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(m[1], -1) {
		js = append(js, string(q[1]))
	}
	if !reflect.DeepEqual(js, DefaultGatewayServers) {
		t.Fatalf("the GUI has %v, config.go has %v", js, DefaultGatewayServers)
	}
}

func TestPoolsSkipExcludedGateways(t *testing.T) {
	a, b := newFakeNTP(t), newFakeNTP(t)
	mk := func(id int, vip string, own NTPConfig, excl ...string) GroupConfig {
		g := DefaultGroup()
		g.GroupID, g.VIP4, g.NTP, g.ExcludedNodes = id, vip, &own, excl
		return g
	}
	old := LocalNodeID()
	SetLocalNodeID("aaaaaaaaaaaaaaaa")
	t.Cleanup(func() { SetLocalNodeID(old) })
	dc := NewDaemonConfig()
	dc.NTP = testNTPCfg(a.addr)
	dc.Groups = []GroupConfig{mk(1, "10.1.0.1/24", testNTPCfg(a.addr)), mk(2, "10.2.0.1/24", testNTPCfg(b.addr), "aaaaaaaaaaaaaaaa")}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	s := NewSupervisor(context.Background(), dc)
	s.RefreshPool(dc, true)
	t.Cleanup(func() { s.StopAll() })
	if s.PoolFor(1) == nil || s.PoolFor(2) != nil || len(s.PoolList()) != 1 {
		t.Fatalf("a gateway this node was removed from must have no pool here: %d pools", len(s.PoolList()))
	}
	// removed from every gateway: no pool at all
	dc.Groups[0].ExcludedNodes = []string{"aaaaaaaaaaaaaaaa"}
	s.RefreshPool(dc, true)
	if len(s.PoolList()) != 0 {
		t.Fatalf("a node removed from every gateway has no pools, got %d", len(s.PoolList()))
	}
}
