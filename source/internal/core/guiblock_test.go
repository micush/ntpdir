package core

import (
	"io"
	"net"
	"net/netip"
	"testing"
	"time"
)

// The GUI refuses a connection that arrived on a gateway address.
func TestNoGatewayListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	blocked := netip.MustParseAddr("127.0.0.1")
	nl := NoGatewayListener{Listener: ln, Blocked: func(a netip.Addr) bool { return a == blocked }}
	done := make(chan error, 1)
	go func() { _, err := nl.Accept(); done <- err }()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("a blocked connection should be closed: %v", err)
	}
	ln.Close()
	<-done
}

// Every gateway's addresses are refused, paused or not, and so are dnsdir's under a piggyback gateway; nothing else is.
func TestGUIBlocked(t *testing.T) {
	dc := NewDaemonConfig()
	a := NewGatewayGroup()
	a.VIP4, a.VIP6, a.MoreVIP4, a.ExtraVIPs, a.Paused = "10.0.0.100/24", "2001:db8::100/64", []string{"10.0.0.101/24"}, []string{"10.9.9.9"}, true
	b := NewGatewayGroup()
	b.GroupID, b.Piggyback, b.DNSDirVIPs, b.DNSDirShared = 101, true, []string{"10.8.8.8", "10.0.1.53"}, []string{"10.0.1.53"}
	dc.Groups = []GroupConfig{a, b}
	for s, want := range map[string]bool{"10.0.0.100": true, "2001:db8::100": true, "10.0.0.101": true, "10.9.9.9": true, "10.8.8.8": true,
		"10.0.1.53": true, "::ffff:10.9.9.9": true, "10.0.0.11": false, "127.0.0.1": false, "2001:db8::11": false} {
		if got := GUIBlocked(dc, netip.MustParseAddr(s)); got != want {
			t.Errorf("%s: blocked %v, want %v", s, got, want)
		}
	}
	if GUIBlocked(nil, netip.MustParseAddr("10.0.0.100")) {
		t.Error("no configuration blocks nothing")
	}
}
