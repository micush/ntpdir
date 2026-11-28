package cluster

import (
	"encoding/json"
	"testing"

	"ntpdir/internal/core"
)

// testNTPCfg is a pool configuration with short timeouts for the given servers.
func testNTPCfg(servers ...string) core.NTPConfig {
	d := core.DefaultNTP()
	d.Servers = servers
	d.ProbeTimeoutMS = 300
	d.QueryTimeoutMS = 300
	d.FailThreshold = 1
	d.LatencyAlpha = 0.5
	return d
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// pauseTestConfig is a one-gateway configuration with two servers, for the pause tests.
func pauseTestConfig() *core.DaemonConfig {
	dc := core.NewDaemonConfig()
	g := core.DefaultGroup()
	g.NTP = nil
	dc.Groups = []core.GroupConfig{g}
	dc.NTP.Servers = []string{"192.0.2.1:123", "192.0.2.2:123"}
	if err := dc.Validate(); err != nil {
		panic(err)
	}
	return dc
}
