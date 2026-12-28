package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDNSDir pretends dnsdir is installed here and announces the given anycast addresses; the returned func
// removes the install, and the second rewrites dnsdir's list.
func fakeDNSDir(t *testing.T, offered ...string) (uninstall func(), setOffered func(...string)) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "dnsdir")
	os.WriteFile(bin, []byte("x"), 0o755)
	conf := filepath.Join(dir, "dnsdir.conf")
	t.Cleanup(setDnsdir([]string{bin}, conf))
	set := func(a ...string) {
		q := make([]string, len(a))
		for i, x := range a {
			q[i] = `"` + x + `"`
		}
		os.WriteFile(conf, []byte(`{"groups":[{"group_id":1,"extra_vips":[`+strings.Join(q, ",")+`]},{"group_id":2}]}`), 0o600)
	}
	set(offered...)
	return func() { os.Remove(bin) }, set
}

func TestDNSDirOffered(t *testing.T) {
	_, set := fakeDNSDir(t, "203.0.113.53/32", "2001:DB8::1", "203.0.113.53", "127.0.0.1", "junk")
	got := dnsdirOffered()
	if len(got) != 2 || got[0] != "2001:db8::1" || got[1] != "203.0.113.53" {
		t.Fatalf("offered: %v", got)
	}
	os.WriteFile(DnsdirConfPath, []byte("not json"), 0o600)
	if len(dnsdirOffered()) != 0 {
		t.Fatal("an unreadable dnsdir config offered something")
	}
	set("198.51.100.7")
	os.Remove(DnsdirMarkers[0])
	if len(dnsdirOffered()) != 0 || DnsdirInfo().Present {
		t.Fatal("offered while dnsdir is not installed")
	}
}

func TestDNSDirVIPConfigRules(t *testing.T) {
	g := DefaultGroup()
	g.DNSDirVIPs = []string{"203.0.113.53/32", "2001:DB8::1"}
	dc := NewDaemonConfig()
	dc.Groups = []GroupConfig{g}
	if err := dc.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := dc.Groups[0].DNSDirVIPs; got[0] != "203.0.113.53" || got[1] != "2001:db8::1" {
		t.Fatalf("not normalised: %v", got)
	}
	bad := func(name string, f func(dc *DaemonConfig)) {
		t.Helper()
		d := NewDaemonConfig()
		g := DefaultGroup()
		g.DNSDirVIPs = []string{"203.0.113.53"}
		d.Groups = []GroupConfig{g}
		f(d)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	bad("junk", func(d *DaemonConfig) { d.Groups[0].DNSDirVIPs = []string{"x"} })
	bad("twice", func(d *DaemonConfig) { d.Groups[0].DNSDirVIPs = []string{"203.0.113.53", "203.0.113.53"} })
	bad("shared address", func(d *DaemonConfig) { d.Groups[0].DNSDirVIPs = []string{"10.0.0.1"} })
	bad("own anycast", func(d *DaemonConfig) { d.Groups[0].ExtraVIPs = []string{"203.0.113.53"} })
	bad("two gateways", func(d *DaemonConfig) {
		g2 := DefaultGroup()
		g2.GroupID, g2.VIP4, g2.DNSDirVIPs = 2, "10.9.0.1/24", []string{"203.0.113.53"}
		d.Groups = append(d.Groups, g2)
	})
	// a listener restart is not needed: the list is applied in place, like the anycast list
	a, b := DefaultGroup(), DefaultGroup()
	b.DNSDirVIPs = []string{"203.0.113.53"}
	if RestartDiffers(&a, &b) {
		t.Fatal("changing the dnsdir list restarts the gateway")
	}
}

func TestDNSDirVIPCheckOnAdd(t *testing.T) {
	cur := NewDaemonConfig()
	cur.Groups = []GroupConfig{DefaultGroup()}
	next := NewDaemonConfig()
	g := DefaultGroup()
	g.DNSDirVIPs = []string{"203.0.113.53"}
	next.Groups = []GroupConfig{g}

	restore := setDnsdir([]string{filepath.Join(t.TempDir(), "absent")}, "")
	if err := CheckDNSDirAdded(cur, next); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("added without dnsdir: %v", err)
	}
	restore()

	_, set := fakeDNSDir(t, "198.51.100.7")
	if err := CheckDNSDirAdded(cur, next); err == nil || !strings.Contains(err.Error(), "not an anycast address of DNSDirector") {
		t.Fatalf("added an address dnsdir does not announce: %v", err)
	}
	set("203.0.113.53")
	if err := CheckDNSDirAdded(cur, next); err != nil {
		t.Fatalf("an announced address refused: %v", err)
	}
	// already in the configuration: kept even when dnsdir is gone
	os.Remove(DnsdirMarkers[0])
	if err := CheckDNSDirAdded(next, next); err != nil {
		t.Fatalf("an address already saved was re-checked: %v", err)
	}
}

// ntpdir listens on a dnsdir address while dnsdir is installed and announces it, and never adds it to or takes it off lo.
func TestDNSDirVIPListensAndNeverTouchesLo(t *testing.T) {
	lo := hookLo(t)
	uninstall, set := fakeDNSDir(t, "203.0.113.53")
	onLo := false
	oo := addrOnLoFn
	addrOnLoFn = func(string) bool { return onLo }
	t.Cleanup(func() { addrOnLoFn = oo })

	up := newFakeNTP(t)
	p := NewPool(testNTPCfg(up.addr))
	p.ProbeNow(context.Background())
	const addr = "203.0.113.53"
	a := newAnycastSet(1, nil, func() *Pool { return p })
	a.addExternal([]string{addr})
	// chrony answers on the address once dnsdir has it on lo; ntpdir only says whether that is so
	listening := func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.extOK[addr]
	}

	a.step()
	st := a.state()[0]
	if !listening() || !st.External || st.Up || !strings.Contains(st.Reason, "not announcing") {
		t.Fatalf("listener up, dnsdir not holding it yet: %+v listening=%v", st, listening())
	}
	onLo = true
	a.step()
	if st := a.state()[0]; !st.Up || st.Reason != "" {
		t.Fatalf("dnsdir holds it and a server answers: %+v", st)
	}
	up.mode.Store(2)
	p.ProbeNow(context.Background())
	a.step()
	if st := a.state()[0]; !st.Up || !strings.Contains(st.Reason, "no NTP server") || !listening() {
		t.Fatalf("a dead pool must be said, and the address left to dnsdir: %+v", st)
	}
	up.mode.Store(0)
	p.ProbeNow(context.Background())

	set("198.51.100.7") // dnsdir stops announcing it
	a.step()
	if listening() || a.state()[0].Up || !strings.Contains(a.state()[0].Reason, "does not announce") {
		t.Fatalf("still listening on an address dnsdir dropped: %+v", a.state()[0])
	}
	set(addr)
	a.step()
	if !listening() {
		t.Fatal("not listening again when dnsdir announces it")
	}
	uninstall()
	a.step()
	if listening() || !strings.Contains(a.state()[0].Reason, "not installed") {
		t.Fatalf("still listening after dnsdir was removed: %+v", a.state()[0])
	}

	a.step()
	a.cancel = func() {}
	a.done = make(chan struct{})
	close(a.done)
	a.Stop()
	if lo.adds != 0 || lo.dels != 0 {
		t.Fatalf("lo was touched for a dnsdir address: %d adds, %d dels", lo.adds, lo.dels)
	}
}
