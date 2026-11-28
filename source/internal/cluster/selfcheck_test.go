package cluster

import (
	"encoding/json"
	"strings"
	"testing"

	"ntpdir/internal/core"
)

// The setting is on unless the file says false, and a file that never mentioned it is written back the same.
func TestSelfCheckSetting(t *testing.T) {
	dc := core.NewDaemonConfig()
	if !dc.SelfCheckOn() || !(*core.DaemonConfig)(nil).SelfCheckOn() {
		t.Fatal("on by default")
	}
	b, _ := json.Marshal(dc)
	if strings.Contains(string(b), "self_check") {
		t.Fatalf("a config that never used it must not carry the key (older versions reject unknown keys): %s", b)
	}
	off := false
	dc.SelfCheck = &off
	b, _ = json.Marshal(dc)
	if !strings.Contains(string(b), `"self_check":false`) {
		t.Fatalf("off must be written: %s", b)
	}
	back := core.NewDaemonConfig()
	if err := json.Unmarshal(b, back); err != nil || back.SelfCheckOn() {
		t.Fatalf("round trip: %v on=%v", err, back.SelfCheckOn())
	}
	d1, d2 := core.NewDaemonConfig(), core.NewDaemonConfig()
	d2.SelfCheck = &off
	var found bool
	for _, s := range ConfigSections(d1, d2) {
		if s.Label == "Self-check" && strings.Contains(s.Detail, "off") {
			found = true
		}
	}
	if !found {
		t.Fatal("the history must show the change")
	}
}
