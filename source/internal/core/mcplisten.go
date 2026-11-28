package core

import (
	"net"
	"net/netip"
	"sort"
	"sync"
)

// The MCP endpoint on the gateways' addresses.  Besides /mcp on the web GUI port (mcp.go), every node has a listener of its
// own on every address a gateway carries (the VIPs, the further addresses and the anycast addresses), on ntp.mcp_port (443
// by default), and that listener serves /mcp and nothing else.  A client that uses a gateway address keeps working when one
// node is down.  The same access list and keys apply (ntp.mcp_acl, ntp.mcp_keys).
//
// Each listener is bound with IP_FREEBIND, so it exists before the address does (an address that moves to this node with
// the election, or an anycast address put on lo) and keeps working while it comes and goes.  The set follows the
// configuration every few seconds.  A gateway that is paused here or everywhere, or that this node does not serve, has no
// listener.  A piggyback gateway has none either: its addresses belong to AnyName DNS Director (dnsdir), which has its own
// MCP listener on them.
//
// The web GUI is not served on any of these addresses, nor on a piggyback gateway's (dnsdir's): its listener closes a
// connection that arrived on one before TLS (NoGatewayListener, GUIBlockedAddr), so the page and the API are reached on the
// node's own addresses only.  That holds for every gateway in the configuration, paused or not served here included.
//
// Unlike the other products, NTP never depends on these listeners: one that cannot be bound is logged and shown on
// Configure ▸ Settings ▸ Monitoring ▸ MCP, and the node keeps its VIPs and keeps announcing its anycast addresses.

const DefaultMCPPort = 443

// McpPort is the port of the MCP listeners on the gateway addresses.
func (n NTPConfig) McpPort() int {
	if n.MCPPort == 0 {
		return DefaultMCPPort
	}
	return n.MCPPort
}

// GatewayAddrs is every address the gateways of dc carry, as plain addresses.  serving limits it to the gateways this node
// serves now (not paused here or everywhere, not excluded).  Piggyback gateways are left out.
func GatewayAddrs(dc *DaemonConfig, serving bool) []netip.Addr {
	if dc == nil {
		return nil
	}
	seen := map[netip.Addr]bool{}
	var out []netip.Addr
	add := func(s string) {
		if s == "" {
			return
		}
		if p, err := netip.ParsePrefix(s); err == nil {
			s = p.Addr().String()
		}
		a, err := netip.ParseAddr(s)
		if err != nil {
			return
		}
		a = a.Unmap()
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	self := LocalNodeID()
	for i := range dc.Groups {
		g := &dc.Groups[i]
		if g.Piggyback {
			continue
		}
		if serving {
			if g.Paused || g.PausedAll || g.ExcludedHere {
				continue
			}
			out2 := false
			for _, id := range g.ExcludedNodes {
				if id == self {
					out2 = true
				}
			}
			if out2 {
				continue
			}
		}
		add(g.VIP4)
		add(g.VIP6)
		for _, a := range g.MoreVIP4 {
			add(a)
		}
		for _, a := range g.MoreVIP6 {
			add(a)
		}
		for _, a := range g.ExtraVIPs {
			add(a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Less(out[j]) })
	return out
}

// MCPListenState is what the MCP listeners on the gateway addresses are doing on this node (GET /api/mcp/listeners).
type MCPListenState struct {
	Port      int               `json:"port"`
	Listening []string          `json:"listening"`        // "ADDRESS" (plain, sorted)
	Failed    map[string]string `json:"failed,omitempty"` // address (or "certificate") → why it is not served
}

var mcpListen struct {
	mu sync.Mutex
	st MCPListenState
}

// SetMCPListenState records the listeners' state (the MCP layer calls it after each round).
func SetMCPListenState(st MCPListenState) {
	mcpListen.mu.Lock()
	mcpListen.st = st
	mcpListen.mu.Unlock()
}

// GetMCPListenState is a copy of the last state recorded.
func GetMCPListenState() MCPListenState {
	mcpListen.mu.Lock()
	defer mcpListen.mu.Unlock()
	st := mcpListen.st
	st.Listening = append([]string{}, st.Listening...)
	if len(st.Failed) > 0 {
		f := make(map[string]string, len(st.Failed))
		for k, v := range st.Failed {
			f[k] = v
		}
		st.Failed = f
	}
	return st
}

// GUIBlocked says whether a is an address the web GUI must not answer on: an address of any gateway of dc (paused, not
// served here and piggyback gateways included), or one of AnyName's (dnsdir's) that a piggyback gateway answers NTP on.
func GUIBlocked(dc *DaemonConfig, a netip.Addr) bool {
	if dc == nil {
		return false
	}
	a = a.Unmap()
	for _, g := range GatewayAddrs(dc, false) {
		if g == a {
			return true
		}
	}
	for i := range dc.Groups {
		g := &dc.Groups[i]
		for _, s := range append(append([]string(nil), g.DNSDirVIPs...), g.DNSDirShared...) {
			if p, err := netip.ParsePrefix(s); err == nil {
				s = p.Addr().String()
			}
			if b, err := netip.ParseAddr(s); err == nil && b.Unmap() == a {
				return true
			}
		}
	}
	return false
}

// NoGatewayListener hands the GUI no connection that came in on a gateway address: it is closed at once.
type NoGatewayListener struct {
	net.Listener
	Blocked func(netip.Addr) bool `json:"-"`
}

func (l NoGatewayListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if ta, ok := c.LocalAddr().(*net.TCPAddr); ok {
			if a, ok := netip.AddrFromSlice(ta.IP); ok && l.Blocked(a.Unmap()) {
				c.Close()
				continue
			}
		}
		return c, nil
	}
}
