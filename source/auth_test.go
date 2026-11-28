package main

import (
	"strings"
	"testing"

	"ntpdir/internal/cluster"
	"ntpdir/internal/core"
)

func TestKeysStayOutOfSupportBundlesAndHistory(t *testing.T) {
	v, n := redactJSON(map[string]any{"ntp": map[string]any{"keys": []any{"7 SHA256 HEX:00ff", "8 MD5 x"}, "server_auth": []any{"a nts"}}})
	m := v.(map[string]any)["ntp"].(map[string]any)
	if m["keys"] != core.TshootRedacted || n < 1 {
		t.Fatalf("%v (%d)", m, n)
	}
	a, b := core.NewDaemonConfig(), core.NewDaemonConfig()
	b.NTP.Keys = []string{"7 SHA256 HEX:deadbeef"}
	var text string
	for _, s := range cluster.ConfigSections(a, b) {
		text += s.Label + ": " + s.Detail + "\n"
	}
	if !strings.Contains(text, "NTP keys: changed (1 now)") || strings.Contains(text, "deadbeef") {
		t.Fatalf("%q", text)
	}
}

func TestAuthAndLeapSettingsAreSharedAndNotKeptInPools(t *testing.T) {
	a := core.NewDaemonConfig()
	a.NTP.Keys = []string{"7 SHA256 HEX:00ff10"}
	a.NTP.ServerAuth = []string{"10.0.0.5:123 key 7"}
	a.NTP.NTSServer, a.NTP.LeapTZ, a.NTP.LeapSmear = true, "right/UTC", true
	sh := cluster.SharedOf(a)
	b := core.NewDaemonConfig()
	if _, err := cluster.MergeShared(b, sh, nil); err != nil {
		t.Fatal(err)
	}
	if len(b.NTP.Keys) != 1 || !b.NTP.NTSServer || b.NTP.LeapTZ != "right/UTC" || !b.NTP.LeapSmear || len(b.NTP.ServerAuth) != 1 {
		t.Fatalf("not replicated: %+v", b.NTP)
	}
	own := ownPoolFrom(a.NTP)
	if len(own.Keys) != 0 || own.NTSServer || own.LeapTZ != "" || len(own.ServerAuth) != 0 {
		t.Fatalf("a gateway's own pool must not copy them: %+v", own)
	}
	if l := a.NTP.Live(); len(l.Keys) != 0 || l.LeapSmear {
		t.Fatal("the probe pool must not restart for them")
	}
}
