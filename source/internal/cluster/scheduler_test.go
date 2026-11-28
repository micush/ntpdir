package cluster

import (
	"testing"

	"ntpdir/internal/core"
)

func TestScheduleSurvivesConfigSave(t *testing.T) {
	dc := core.NewDaemonConfig()
	dc.NTP.Schedule = []core.SchedTask{{Name: "n", Action: "stats_clear", Freq: "daily", At: "03:00"}}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	if dc.NTP.Schedule[0].ID == "" {
		t.Fatal("no id given")
	}
	sh := SharedOf(dc)
	if len(sh.NTP.Schedule) != 1 {
		t.Fatal("the schedule is not replicated")
	}
	h1 := sh.Hash()
	dc.NTP.Schedule[0].Name = "changed"
	if SharedOf(dc).Hash() == h1 {
		t.Fatal("a change of the schedule does not change the shared hash")
	}
	c := core.CloneNTP(dc.NTP)
	c.ClearNodeWide()
	if c.Schedule != nil || dc.NTP.Schedule == nil {
		t.Fatal("clearNodeWide must drop the schedule from the copy only")
	}
}
