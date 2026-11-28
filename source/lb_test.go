package main

import (
	"strings"
	"testing"

	"ntpdir/internal/core"
)

func lbTestConfig() *core.DaemonConfig {
	dc := core.NewDaemonConfig()
	dc.NTP.Servers = []string{"192.0.2.1:123"}
	g := dc.Groups[0]
	own := core.DefaultNTP()
	own.Servers = []string{"192.0.2.9:123"}
	g.NTP = &own
	dc.Groups = []core.GroupConfig{g}
	return dc
}

func TestCanvasSetOwnLoadBalancingAndBack(t *testing.T) {
	dc := lbTestConfig()
	dc.NTP.MaxRootDistanceMS, dc.NTP.FailThreshold = 900, 4
	gid := dc.Groups[0].GroupID
	msg, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "set", Kind: "gateway", Group: gid, MaxStratum: 8})
	if err != nil || !strings.Contains(msg, "own health checks") {
		t.Fatalf("set: %q %v", msg, err)
	}
	lb := dc.Groups[0].NTP.LB
	if lb == nil || lb.MaxStratum != 8 || lb.MaxRootDistanceMS != 900 || lb.FailThreshold != 4 {
		t.Fatalf("the rest must start from what the gateway used (Settings): %+v", lb)
	}
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "set", Kind: "gateway", Group: gid, MaxStratum: 50}); err == nil {
		t.Fatal("a stratum of 50 must be refused")
	}
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "set", Kind: "gateway", Group: gid, LB: "settings", MaxStratum: 10}); err == nil {
		t.Fatal("--lb settings with values must be refused")
	}
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "set", Kind: "gateway", Group: gid, LB: "own"}); err == nil {
		t.Fatal("--lb only takes settings")
	}
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "set", Kind: "gateway", Group: gid, LB: "settings"}); err != nil {
		t.Fatal(err)
	}
	if dc.Groups[0].NTP.LB != nil {
		t.Fatal("lb must be gone")
	}
	if _, own := dc.Groups[0].NTP.OwnLB(); own {
		t.Fatal("after --lb settings the pool must not count as own again")
	}
	if _, c := dc.PoolFor(&dc.Groups[0]); c.MaxRootDistanceMS != 900 || c.FailThreshold != 4 {
		t.Fatalf("back to Settings: root distance %d failures %d", c.MaxRootDistanceMS, c.FailThreshold)
	}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Giving a gateway its own pool (adding a server or a fallback) must not freeze today's Settings values into it.
func TestNewOwnPoolStillFollowsSettings(t *testing.T) {
	dc := core.NewDaemonConfig()
	dc.NTP.SpreadBand = 200
	dc.Groups[0].NTP = nil
	gid := dc.Groups[0].GroupID
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "add", Kind: "fallback", Group: gid, Server: "1.1.1.1"}); err != nil {
		t.Fatal(err)
	}
	if _, own := dc.Groups[0].NTP.OwnLB(); own {
		t.Fatalf("a pool made by adding a fallback server must follow Settings, has band %d", dc.Groups[0].NTP.SpreadBand)
	}
	dc.NTP.SpreadBand = 300
	if _, c := dc.PoolFor(&dc.Groups[0]); c.SpreadBand != 300 {
		t.Fatalf("band %d, want 300 after Settings changed", c.SpreadBand)
	}
}

func TestCanvasShowsLoadBalancingInUse(t *testing.T) {
	dc := lbTestConfig()
	dc.NTP.SpreadBand = 200
	cg := buildCanvas(dc, nil, nil)[0]
	if cg.LB.SpreadBand != 200 || cg.LBOwn {
		t.Fatalf("following Settings: %+v own=%v", cg.LB, cg.LBOwn)
	}
	dc.Groups[0].NTP.LB = &core.LBConfig{Spread: true, SpreadBand: 40, MaxStratum: 15, MaxRootDistanceMS: 1500, MaxOffsetMS: 128, FailThreshold: 2, MaxAttempts: 3, LatencyAlpha: 0.3}
	cg = buildCanvas(dc, nil, nil)[0]
	if cg.LB.SpreadBand != 40 || !cg.LBOwn {
		t.Fatalf("own: %+v own=%v", cg.LB, cg.LBOwn)
	}
}

func TestCanvasSetStratumRootDistanceOffset(t *testing.T) {
	dc := lbTestConfig()
	gid := dc.Groups[0].GroupID
	off := 0
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "set", Kind: "gateway", Group: gid, MaxStratum: 4, MaxRootDist: 300, MaxOffset: &off}); err != nil {
		t.Fatal(err)
	}
	lb := dc.Groups[0].NTP.LB
	if lb == nil || lb.MaxStratum != 4 || lb.MaxRootDistanceMS != 300 || lb.MaxOffsetMS != 0 {
		t.Fatalf("own values: %+v", lb)
	}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, c := dc.PoolFor(&dc.Groups[0]); c.MaxStratum != 4 || c.MaxRootDistanceMS != 300 || c.MaxOffsetMS != 0 {
		t.Fatalf("pool: %+v", c)
	}
	if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "set", Kind: "gateway", Group: gid, MaxStratum: 99}); err == nil {
		if dc.Validate() == nil {
			t.Fatal("stratum 99 accepted")
		}
	}
}
