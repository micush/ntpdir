package core

// takeFrom puts the serving node's picture of the gateway in place of this node's: its colour, servers, anycast
// addresses, members and uptime; the cluster's nodes and everything about this node's own entry stay.
func (g *CanvasGateway) TakeFrom(p CanvasGateway, from CanvasNode) {
	g.Status, g.Detail, g.Families, g.Servers, g.Fallback, g.UsingFallback, g.FallbackDown = p.Status, p.Detail, p.Families, p.Servers, p.Fallback, p.UsingFallback, p.FallbackDown
	g.Members, g.Anycast, g.Uptime, g.LB, g.LBOwn = p.Members, p.Anycast, p.Uptime, p.LB, p.LBOwn
	// the serving node's own entry is "local" to it, not to this node: nobody is this node here, or the
	// page would put the controller mark (and the star) on the node it is open on
	g.Members = make([]CanvasMember, len(p.Members))
	copy(g.Members, p.Members)
	for i := range g.Members {
		g.Members[i].ViaLocal = g.Members[i].Local
		g.Members[i].Local = false
	}
	g.Via, g.ViaAddr = from.Name, from.Addr
}
