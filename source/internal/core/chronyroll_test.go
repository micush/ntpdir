package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestChronyMayGo(t *testing.T) {
	pv := func(addr string, self bool, roll string) PeerView {
		return PeerView{Addr: addr, Self: self, Reachable: true, ChronyRoll: roll}
	}
	cases := []struct {
		name  string
		peers []PeerView
		ok    bool
		why   string
	}{
		{"alone", []PeerView{pv("b", true, "pending")}, true, ""},
		{"nobody else busy", []PeerView{pv("b", true, "pending"), pv("a", false, ""), pv("c", false, "")}, true, ""},
		{"a lower address is waiting", []PeerView{pv("b", true, "pending"), pv("a", false, "pending")}, false, "a is first"},
		{"a higher address waits for us", []PeerView{pv("b", true, "pending"), pv("c", false, "pending")}, true, ""},
		{"someone is restarting", []PeerView{pv("b", true, "pending"), pv("c", false, "restarting")}, false, "c is restarting"},
		{"someone failed", []PeerView{pv("b", true, "pending"), pv("c", false, "failed")}, false, "c failed"},
		{"someone is updating", []PeerView{pv("b", true, "pending"), {Addr: "c", Reachable: true, Updating: true}}, false, "c is installing"},
	}
	for _, c := range cases {
		ok, why := ChronyMayGo(c.peers)
		if ok != c.ok || !strings.Contains(why, c.why) {
			t.Errorf("%s: got %v %q", c.name, ok, why)
		}
	}
	// a member that cannot be reached is not waited for
	down := pv("a", false, "restarting")
	down.Reachable = false
	if ok, _ := ChronyMayGo([]PeerView{pv("b", true, "pending"), down}); !ok {
		t.Error("an unreachable member held the roll")
	}
}

func TestApplyClientsNeverRestartsAndTracksTheKey(t *testing.T) {
	f := hookChrony(t)
	m := Chrony
	m.KeyFile = t.TempDir() + "/applied"
	d := DefaultNTP()
	if err := m.ApplyClients(d); err != nil || f.restarts != 0 || m.NeedsRestart() {
		t.Fatalf("defaults: %v restarts %d need %v", err, f.restarts, m.NeedsRestart())
	}
	d.ClientRate = 16
	if err := m.ApplyClients(d); err != nil || f.restarts != 0 || !m.NeedsRestart() {
		t.Fatalf("new rate: %v restarts %d need %v", err, f.restarts, m.NeedsRestart())
	}
	m.MarkApplied()
	if m.NeedsRestart() {
		t.Fatal("still needed after it was applied")
	}
	d.AllowedClients = []string{"10.0.0.0/8"} // allow rules are live
	if err := m.ApplyClients(d); err != nil || m.NeedsRestart() {
		t.Fatalf("allow list: %v need %v", err, m.NeedsRestart())
	}
	d.ListenPort = 1123
	if err := m.ApplyClients(d); err != nil || !m.NeedsRestart() {
		t.Fatalf("port: %v need %v", err, m.NeedsRestart())
	}
}

func TestNoServerInServiceMutesChronyAndRestoresIt(t *testing.T) {
	f := hookChrony(t)
	d := NTPConfig{}
	if err := Chrony.ApplyClients(d); err != nil {
		t.Fatal(err)
	}
	read := func() string {
		b, _ := os.ReadFile(filepath.Join(ChronyConfDir, "ntpdir.conf"))
		return string(b)
	}
	if !strings.Contains(read(), "allow all") {
		t.Fatal("clients are allowed while a server is in service")
	}
	if !Chrony.setServing(false, d) || strings.Contains(read(), "allow") {
		t.Fatalf("no server in service must leave no allow line:\n%s", read())
	}
	if Chrony.setServing(false, d) {
		t.Fatal("a second call with the same answer changes nothing")
	}
	last := f.calls[len(f.calls)-1]
	if strings.Join(last, " ") != "deny all" {
		t.Fatalf("the live rules must end with deny all, got %v", last)
	}
	if !Chrony.setServing(true, d) || !strings.Contains(read(), "allow all") || f.restarts != 0 {
		t.Fatalf("a server back restores the clients without a restart:\n%s", read())
	}
}

func TestNodeClockReportsNowAndChrony(t *testing.T) {
	hookChrony(t)
	c := NodeClock()
	if d := time.Since(time.UnixMilli(c.NowMS)); d < 0 || d > 5*time.Second {
		t.Fatalf("now_ms is %v off", d)
	}
}

func TestTooFarHasHysteresisAndCanBeOff(t *testing.T) {
	m := &ChronyMgr{Warned: map[string]time.Time{}}
	st := func(off float64) ChronyState { return ChronyState{Running: true, Synced: true, OffsetMS: off} }
	if m.TooFar(st(500)) {
		t.Fatal("no limit set: never too far")
	}
	m.setOffsetLimit(50)
	for _, c := range []struct {
		off  float64
		want bool
	}{{10, false}, {50, false}, {51, true}, {-45, true}, {-41, true}, {39, false}, {-39, false}, {60, true}} {
		if got := m.TooFar(st(c.off)); got != c.want {
			t.Fatalf("offset %v: tooFar = %v, want %v", c.off, got, c.want)
		}
	}
	m.setOffsetLimit(0)
	if m.TooFar(st(900)) {
		t.Fatal("0 turns the check off")
	}
}
