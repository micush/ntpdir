package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func lbTestConfig() *DaemonConfig {
	dc := NewDaemonConfig()
	dc.NTP.Servers = []string{"192.0.2.1:123"}
	g := dc.Groups[0]
	own := DefaultNTP()
	own.Servers = []string{"192.0.2.9:123"}
	g.NTP = &own
	dc.Groups = []GroupConfig{g}
	return dc
}

// A gateway's own pool follows Settings for load balancing until it is given its own values.
func TestGatewayPoolFollowsSettingsLoadBalancing(t *testing.T) {
	dc := lbTestConfig()
	dc.NTP.SpreadBand, dc.NTP.MaxAttempts, dc.NTP.Spread = 200, 5, false
	_, c := dc.PoolFor(&dc.Groups[0])
	if c.SpreadBand != 200 || c.MaxAttempts != 5 || c.Spread {
		t.Fatalf("a pool at the defaults must follow Settings, got band %d attempts %d spread %v", c.SpreadBand, c.MaxAttempts, c.Spread)
	}
	if c.Servers[0] != "192.0.2.9:123" {
		t.Fatalf("the gateway's own servers must stay: %v", c.Servers)
	}
	// its own values win, and a later Settings change does not touch them
	lb := LBConfig{Spread: true, SpreadBand: 50, MaxStratum: 6, FailThreshold: 4, MaxAttempts: 2, LatencyAlpha: 0.5}
	dc.Groups[0].NTP.LB = &lb
	dc.NTP.SpreadBand = 300
	_, c = dc.PoolFor(&dc.Groups[0])
	if c.SpreadBand != 50 || c.MaxStratum != 6 || c.FailThreshold != 4 || c.MaxAttempts != 2 || c.LatencyAlpha != 0.5 || !c.Spread || c.LB != nil {
		t.Fatalf("own load balancing: %+v", c)
	}
	// a gateway without its own pool is the shared pool itself
	dc.Groups[0].NTP = nil
	if k, c := dc.PoolFor(&dc.Groups[0]); k != 0 || c.SpreadBand != 300 {
		t.Fatalf("shared pool: key %d band %d", k, c.SpreadBand)
	}
}

// A pool written before LB existed, at values other than the defaults, keeps them (they were set on purpose).
func TestLegacyGatewayPoolKeepsItsOwnValues(t *testing.T) {
	dc := lbTestConfig()
	dc.NTP.SpreadBand = 200
	dc.Groups[0].NTP.SpreadBand = 75
	if l, own := dc.Groups[0].NTP.OwnLB(); !own || l.SpreadBand != 75 {
		t.Fatalf("a legacy pool at non-default values is the gateway's own: %+v %v", l, own)
	}
	if _, c := dc.PoolFor(&dc.Groups[0]); c.SpreadBand != 75 {
		t.Fatalf("band %d, want the pool's own 75", c.SpreadBand)
	}
	dc.Groups[0].NTP.SpreadBand = 20
	if _, own := dc.Groups[0].NTP.OwnLB(); own {
		t.Fatal("a pool at the defaults follows Settings")
	}
}

func TestLoadBalancingConfigRules(t *testing.T) {
	dc := lbTestConfig()
	dc.Groups[0].NTP.LB = &LBConfig{Spread: true, SpreadBand: 0, MaxStratum: 15, MaxRootDistanceMS: 1500, MaxOffsetMS: 128, FailThreshold: 2, MaxAttempts: 3, LatencyAlpha: 0.3}
	if err := dc.Validate(); err == nil || !strings.Contains(err.Error(), "spread_band") {
		t.Fatalf("a gateway's lb is validated: %v", err)
	}
	dc = lbTestConfig()
	dc.NTP.LB = &LBConfig{Spread: true, SpreadBand: 20, MaxStratum: 15, MaxRootDistanceMS: 1500, MaxOffsetMS: 128, FailThreshold: 2, MaxAttempts: 3, LatencyAlpha: 0.3}
	if err := dc.Validate(); err == nil {
		t.Fatal("the shared pool has no lb of its own")
	}
	// absent unless used, so an older version can still read the file
	b, _ := json.Marshal(DefaultNTP())
	if strings.Contains(string(b), `"lb"`) {
		t.Fatalf("lb must be omitted when unused: %s", b)
	}
	// round trip, and a deep copy
	d := DefaultNTP()
	d.LB = &LBConfig{Spread: true, SpreadBand: 33, MaxStratum: 15, MaxRootDistanceMS: 1500, MaxOffsetMS: 128, FailThreshold: 2, MaxAttempts: 3, LatencyAlpha: 0.3}
	b, _ = json.Marshal(d)
	var back NTPConfig
	if err := json.Unmarshal(b, &back); err != nil || back.LB == nil || back.LB.SpreadBand != 33 {
		t.Fatalf("round trip: %v %+v", err, back.LB)
	}
	c := CloneNTP(d)
	c.LB.SpreadBand = 1
	if d.LB.SpreadBand != 33 {
		t.Fatal("cloneNTP must copy lb")
	}
}
