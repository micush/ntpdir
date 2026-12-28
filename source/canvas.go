package main

import (
	"errors"
	"fmt"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"

	"ntpdir/internal/cluster"
	"ntpdir/internal/core"
)

// membersOf lists the nodes serving group gid, one entry per node even when
// both address families are running.
func membersOf(rows []core.SnapshotRow, gid int) []core.CanvasMember {
	out := []core.CanvasMember{}
	idx := map[string]int{}
	for _, r := range rows {
		if r.GroupID != gid || r.AfnID == 0 || r.State == "expired" || r.PeerIP == "" {
			continue
		}
		i, ok := idx[r.PeerIP]
		if !ok {
			i = len(out)
			idx[r.PeerIP] = i
			out = append(out, core.CanvasMember{IP: r.PeerIP, Local: r.Local, AfnID: r.AfnID, Weight: r.Weight})
		}
		if out[i].AFs != "" {
			out[i].AFs += "+"
		}
		out[i].AFs += r.AF
		if r.AGCIP == r.PeerIP {
			out[i].AGC = true
			if out[i].AGCAFs != "" {
				out[i].AGCAFs += "+"
			}
			out[i].AGCAFs += r.AF
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].IP < out[b].IP })
	return out
}

// mergeFamilyMembers makes the members of each gateway one per node.  membersOf can only tell members apart by the
// address they speak the gateway protocol from, and a node with both address families running has a different one for
// each (its IPv4 address and an IPv6 one), so a dual-stack gateway on 4 nodes listed 8 members and the tooltip said
// "Serving nodes: 8".  names maps the cluster's node addresses to node names (nodeNamesByIP: one per node, the address
// when two nodes share a host name); members with the same name are one node.  An address that is not in the map stays
// its own member.  The IPv4 address is kept as the member's address (the node's addresses on the Nodes page are
// matched against it), and the families are joined.
func mergeFamilyMembers(gs []core.CanvasGateway, names map[string]string) {
	for i := range gs {
		ms := gs[i].Members
		if len(ms) < 2 {
			continue
		}
		out := make([]core.CanvasMember, 0, len(ms))
		at := map[string]int{}
		for _, m := range ms {
			name := names[core.NormIP(m.IP)]
			if name == "" {
				out = append(out, m)
				continue
			}
			j, ok := at[name]
			if !ok {
				at[name] = len(out)
				out = append(out, m)
				continue
			}
			o := &out[j]
			if a, err := netip.ParseAddr(m.IP); err == nil && a.Is4() { // the IPv4 side stands for the node
				m.AFs, o.AFs = o.AFs, m.AFs
				o.IP, o.AfnID, o.Weight = m.IP, m.AfnID, m.Weight
			}
			if o.AFs != "" && m.AFs != "" && !strings.Contains(o.AFs, m.AFs) {
				o.AFs += "+" + m.AFs
			}
			o.Local = o.Local || m.Local
			o.AGC = o.AGC || m.AGC
			for _, af := range strings.Split(m.AGCAFs, "+") {
				if af != "" && !core.ContainsStr(strings.Split(o.AGCAFs, "+"), af) {
					if o.AGCAFs != "" {
						o.AGCAFs += "+"
					}
					o.AGCAFs += af
				}
			}
		}
		sort.Slice(out, func(a, b int) bool { return out[a].IP < out[b].IP })
		gs[i].Members = out
	}
}

// buildCanvas combines the running configuration with what the engines and
// the probe pools currently report.
func buildCanvas(dc *core.DaemonConfig, rows []core.SnapshotRow, pools []core.PoolInfo) []core.CanvasGateway {
	out := make([]core.CanvasGateway, 0, len(dc.Groups))
	chronyNow := core.Chrony.State()
	for i := range dc.Groups {
		g := &dc.Groups[i]
		cg := core.CanvasGateway{Name: g.Name, Piggyback: g.Piggyback, GroupID: g.GroupID, Interface: g.Interface, VIP4: g.VIP4, VIP6: g.VIP6,
			Servers: []core.CanvasServer{}, Fallback: []string{}, Families: []core.CanvasFamily{}, Members: membersOf(rows, g.GroupID), Paused: g.Paused, NodePaused: dc.NodePausedNow(), ExcludedNodes: append([]string(nil), g.ExcludedNodes...), WeakKey: core.IsWeakKey(g.Key)}

		if g.Piggyback {
			cg.PiggybackShared = append([]string(nil), g.DNSDirShared...)
			for _, a := range g.DNSDirShared {
				if ip, err := netip.ParseAddr(a); err == nil && ip.Is4() && cg.PiggybackVIP4 == "" {
					cg.PiggybackVIP4 = a
				} else if err == nil && !ip.Is4() && cg.PiggybackVIP6 == "" {
					cg.PiggybackVIP6 = a
				}
			}
		}

		stats := map[string]core.ServerStat{}
		var cfg core.NTPConfig
		{
			var key int
			key, cfg = dc.PoolFor(g)
			for _, p := range pools {
				if p.Key == key {
					for _, s := range p.Pool.Snapshot() {
						stats[s.Addr] = s
					}
				}
			}
			for _, addr := range cfg.Servers {
				cs := core.CanvasServer{Addr: addr, Name: cfg.ServerNames[addr]}
				st, probed := stats[addr]
				switch {
				case cfg.IsPaused(addr):
					cs.Paused = cfg.ServerPausedScope(addr)
					cs.Status, cs.Detail = "paused", "paused on "+pausedWhere(cs.Paused)+" — not probed or used until resumed"
				case !probed || st.Successes+st.Failures == 0:
					cs.Status, cs.Detail = "idle", "waiting for the first probe"
					if g.Paused {
						cs.Detail = "gateway paused on this node — not probed"
					}
				case !st.Healthy:
					cs.Status, cs.Detail = "bad", core.OrDefault(st.LastError, "not answering")
					cs.Time, cs.Falseticker = st.Time, st.Falseticker
				default:
					cs.MS, cs.Rank, cs.Time = st.EWMAMS, st.Rank, st.Time
					cs.Status, cs.Detail = "ok", fmt.Sprintf("healthy, %.2f ms", st.EWMAMS)
					if t := st.Time; t != nil {
						cs.Detail = fmt.Sprintf("stratum %d, offset %+.2f ms, round trip %.2f ms", t.Stratum, t.OffsetMS, st.EWMAMS)
					}
				}
				if !cfg.IsPaused(addr) {
					cs.Chrony = chronyNow.StateOf(addr)
					if cs.Status == "ok" && (cs.Chrony == "*" || cs.Chrony == "+") {
						cs.Detail += " — chrony takes the time from it"
						if cs.Chrony == "*" {
							cs.Detail += " (the selected source)"
						}
					}
				}
				cg.Servers = append(cg.Servers, cs)
			}
		}

		cg.Fallback = append(cg.Fallback, cfg.FallbackServers...)
		fbUp := false
		for _, addr := range cfg.FallbackServers {
			if st, ok := stats[addr]; ok && st.Healthy {
				fbUp = true
			}
			if st, ok := stats[addr]; ok && st.Answering != nil && !*st.Answering {
				cg.FallbackDown = append(cg.FallbackDown, addr)
			}
		}
		// the gateway itself, one state per address family
		anyHealthy, anyDown, nPaused, nUsable := false, false, 0, 0
		for _, s := range cg.Servers {
			if s.Status == "paused" {
				nPaused++
			}
			if s.Status == "ok" || s.Status == "warn" {
				anyHealthy = true
				nUsable++
			}
			if s.Status == "bad" {
				anyDown = true
			}
		}
		for _, f := range []struct{ af, vip, name string }{{"v4", g.VIP4, "IPv4"}, {"v6", g.VIP6, "IPv6"}} {
			if f.vip == "" {
				continue
			}
			running, active, answering := false, false, false
			state := "starting"
			for _, r := range rows {
				if r.GroupID != g.GroupID || r.AF != f.af {
					continue
				}
				running = true
				if !r.Local {
					continue
				}
				state = r.State
				if r.State == "active" || r.State == "forward" {
					active = true
				}
				if r.NTPUp {
					answering = true
				}
			}
			cf := core.CanvasFamily{AF: f.af, VIP: f.vip}
			switch {
			case !running:
				cf.Status, cf.Detail = "idle", "not running"
			case fbUp && !anyHealthy && (anyDown || nPaused > 0 || len(cg.Servers) == 0):
				cg.UsingFallback = true
				cf.Status, cf.Detail = "warn", "every NTP server is down or paused — answering from the fallback servers"
			case len(cg.Servers) > 0 && !anyHealthy && anyDown:
				cf.Status, cf.Detail = "bad", "no NTP server is healthy, so clients cannot be answered"
			case len(cg.Servers) > 0 && nPaused == len(cg.Servers):
				cf.Status, cf.Detail = "bad", "every NTP server is paused, so clients cannot be answered"
			case !active:
				cf.Status, cf.Detail = "warn", "this node is not serving the gateway yet (state: "+state+")"
			case !answering:
				cf.Status, cf.Detail = "warn", "the gateway is up but NTP is not answering yet"
				if chronyNow.Running && chronyNow.Synced && core.Chrony.TooFar(chronyNow) {
					cf.Detail = fmt.Sprintf("this node's clock is %+.1f ms off, more than serve_offset_ms: not serving until it is back within the limit", chronyNow.OffsetMS)
				}
			case len(cg.Servers) == 0:
				cf.Status, cf.Detail = "warn", "running, but no NTP server is configured yet, so clients cannot be answered"
			case anyDown:
				cf.Status, cf.Detail = "warn", "running, but some NTP servers are down"
			case nPaused > 0 && nUsable == 1 && len(cg.Servers) >= 3:
				cf.Status, cf.Detail = "warn", "running, but only one of the "+strconv.Itoa(len(cg.Servers))+" NTP servers is left (the rest are paused)"
			default:
				cf.Status, cf.Detail = "ok", "running and answering"
			}
			cg.Families = append(cg.Families, cf)
		}
		cg.Status, cg.Detail = combineFamilies(cg.Families)
		if g.Paused {
			cg.Status, cg.Detail = "paused", "Paused on this node — it is not serving; the other nodes carry on"
			if dc.NodePausedNow() {
				cg.Detail = "This node is paused — it is not serving; the other nodes carry on"
			}
			if g.PausedAll {
				cg.PausedScope = "all"
				cg.Detail = "Paused on all nodes — none of them serves it until it is resumed"
			} else if !dc.NodePausedNow() {
				cg.PausedScope = "node"
			}
			for i := range cg.Families {
				cg.Families[i].Status, cg.Families[i].Detail = "paused", "paused on this node"
			}
			if g.ExcludedHere { // removed from the gateway, which says more than the pause it is carried out as
				cg.Excluded, cg.PausedScope = true, ""
				cg.Detail = "This node was removed from the gateway — it does not serve it; the other nodes carry on"
				for i := range cg.Families {
					cg.Families[i].Detail = "this node was removed from the gateway"
				}
			}
		}
		cg.LB = cfg.LbValues()
		if g.NTP != nil {
			_, cg.LBOwn = g.NTP.OwnLB()
		}
		out = append(out, cg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GroupID < out[j].GroupID })
	return out
}

// combineFamilies folds the per-family states into the gateway's own: the worst
// one wins, and a family that is not running while the other is counts as
// degraded.  The detail names the family when there is more than one.
func combineFamilies(fs []core.CanvasFamily) (status, detail string) {
	if len(fs) == 0 {
		return "idle", "no address"
	}
	rank := map[string]int{"ok": 0, "idle": 1, "warn": 2, "bad": 3}
	allIdle := true
	worst := "ok"
	for _, f := range fs {
		if f.Status != "idle" {
			allIdle = false
		}
		if rank[f.Status] > rank[worst] {
			worst = f.Status
		}
	}
	switch {
	case allIdle:
		worst = "idle"
	case worst == "idle":
		worst = "warn" // one family runs, the other does not
	}
	if len(fs) == 1 {
		return worst, fs[0].Detail
	}
	var parts []string
	for _, f := range fs {
		name := "IPv4"
		if f.AF == "v6" {
			name = "IPv6"
		}
		parts = append(parts, name+": "+f.Detail)
	}
	return worst, strings.Join(parts, "; ")
}

// canvasGroups is the picture as the GUI and CLI show it, with the uptimes noted.
func (s *StatusServer) CanvasGroups() []core.CanvasGateway {
	groups := buildCanvas(s.sup.Config(), s.Snapshot(), s.sup.PoolList())
	mergeFamilyMembers(groups, s.IPNames())
	markWarming(groups, s.sup.WarmingGroups())
	markOffnet(groups, s.sup.OffnetGroups())
	markInactive(groups, s.sup.InactiveGroups())
	cfg := s.sup.Config()
	real := map[int]bool{}
	for _, g := range cfg.Groups {
		real[g.GroupID] = g.RealMACs
	}
	core.MarkVmac(groups, real)
	s.markAnycast(groups)
	markPiggyback(groups)
	s.markNodes(groups)
	s.up.Annotate(groups, time.Now())
	cluster.StoreAnycastLocal(groups)
	if s.mg != nil {
		for i := range groups {
			for j := range groups[i].Anycast {
				groups[i].Anycast[j].ClusterUpSec = s.mg.cl.AnyUpSeconds(groups[i].Anycast[j].Addr)
			}
		}
	}
	return groups
}

func (s *StatusServer) canvasView() map[string]any {
	return map[string]any{"ok": true, "data": s.CanvasGroups(), "dnsdir": core.DnsdirInfo()}
}

// markAnycast lists each gateway's anycast addresses and whether this node
// announces them now.
func (s *StatusServer) markAnycast(groups []core.CanvasGateway) {
	cfg := s.sup.Config()
	for i := range groups {
		st := s.sup.AnycastStates(groups[i].GroupID)
		if st == nil {
			for _, g := range cfg.Groups {
				if g.GroupID != groups[i].GroupID {
					continue
				}
				why := "gateway not running on this node"
				paused := g.PausedAnycast()
				for _, a := range g.ExtraVIPs {
					st = append(st, core.AnycastState{Addr: a, Reason: why, Paused: paused[a]})
				}
				for _, a := range g.DNSDirVIPs {
					st = append(st, core.AnycastState{Addr: a, Reason: why, External: true})
				}
			}
		}
		switch {
		case cfg.BGP.Active() || cfg.OSPF.Active():
			var bp []core.BGPPeer
			var bok bool
			if cfg.BGP.Active() {
				bp, bok = core.LiveBGPPeers()
			}
			var op []core.OSPFPeer
			var ook bool
			if cfg.OSPF.Active() {
				op, ook = core.LiveOSPFPeers()
			}
			for j := range st {
				if st[j].Up && st[j].Paused == "" && !st[j].External {
					st[j].Status, st[j].Detail, st[j].BGP = core.AnycastRouteStatus(cfg, st[j].Addr, bp, bok, op, ook)
				}
			}
		case cfg.BGP.Configured() || cfg.OSPF.Configured(): // routing is disabled here (Operate ▸ Anycast): nothing is announced
			what := "BGP"
			if !cfg.BGP.Configured() {
				what = "OSPF"
			}
			for j := range st {
				if st[j].Up && st[j].Paused == "" && !st[j].External {
					st[j].Status, st[j].Detail, st[j].BGP = "bad", what+" is disabled on this node (Operate ▸ Anycast): the address is not announced", "disabled"
				}
			}
		}
		groups[i].Anycast = st
	}
}

// markWarming shows the gateways this node is holding back until their NTP
// servers answer, instead of an alarming "not running".
func markWarming(groups []core.CanvasGateway, warming map[int]bool) {
	const why = "starting — waiting for the NTP servers to answer before this node serves; the other nodes carry on"
	for i := range groups {
		if !warming[groups[i].GroupID] {
			continue
		}
		groups[i].Status, groups[i].Detail = "warn", why
		for j := range groups[i].Families {
			groups[i].Families[j].Status, groups[i].Families[j].Detail = "warn", why
		}
	}
}

// markInactive shows the gateways that do not run on this host because of dnsdir (or, for the piggyback gateway, because dnsdir
// is not installed): grey, with the reason.
func markInactive(groups []core.CanvasGateway, off map[int]string) {
	for i := range groups {
		why, ok := off[groups[i].GroupID]
		if !ok {
			continue
		}
		groups[i].Status, groups[i].Detail = "idle", "not running here — "+why
		for j := range groups[i].Families {
			groups[i].Families[j].Status, groups[i].Families[j].Detail = "idle", "not running here — "+why
		}
	}
}

// markPiggyback works out the state of the gateway that answers on dnsdir's addresses from its NTP servers and from which of
// dnsdir's addresses this node holds: it has no election of its own.  Run after the anycast pills are filled in.
func markPiggyback(groups []core.CanvasGateway) {
	for i := range groups {
		g := &groups[i]
		if !g.Piggyback || g.Status == "idle" && strings.HasPrefix(g.Detail, "not running here") {
			continue
		}
		// An address of the gateway itself is held on one node of dnsdir's gateway at a time, so a node that does not hold it
		// is not short of anything; an anycast address is held on every node that serves.
		shared := map[string]bool{}
		for _, a := range g.PiggybackShared {
			shared[a] = true
		}
		held, total := 0, 0
		for _, a := range g.Anycast {
			if a.Up {
				held++
				total++
			} else if !shared[a.Addr] {
				total++
			}
		}
		healthy, down, paused := 0, 0, 0
		for _, s := range g.Servers {
			switch s.Status {
			case "ok", "warn":
				healthy++
			case "bad":
				down++
			case "paused":
				paused++
			}
		}
		switch {
		case len(g.Anycast) == 0:
			g.Status, g.Detail = "idle", "DNSDirector has no addresses yet"
		case g.Paused:
			g.Status, g.Detail = "paused", "Paused on this node — it is not serving; the other nodes carry on"
		case held == 0:
			g.Status, g.Detail = "idle", "this node holds none of this DNSDirector gateway's addresses right now; the nodes that do answer"
		case len(g.Servers) == 0:
			g.Status, g.Detail = "warn", "answering on DNSDirector's addresses, but no NTP server is configured yet, so clients cannot be answered"
		case healthy == 0 && !g.UsingFallback:
			g.Status, g.Detail = "bad", "no NTP server is healthy, so clients cannot be answered"
		case g.UsingFallback:
			g.Status, g.Detail = "warn", "every NTP server is down or paused — answering from the fallback servers"
		case down > 0:
			g.Status, g.Detail = "warn", "answering on "+strconv.Itoa(held)+" of DNSDirector's "+strconv.Itoa(total)+" addresses, but some NTP servers are down"
		case held < total:
			g.Status, g.Detail = "warn", "answering on "+strconv.Itoa(held)+" of DNSDirector's "+strconv.Itoa(total)+" addresses here"
		default:
			g.Status, g.Detail = "ok", "answering on "+strconv.Itoa(held)+" of this DNSDirector gateway's addresses"
		}
	}
}

// markOffnet shows the gateways this node does not run because it has no address
// in their subnet: grey, with the reason.  The other members are unaffected.
func markOffnet(groups []core.CanvasGateway, off map[int]string) {
	for i := range groups {
		why, ok := off[groups[i].GroupID]
		if !ok {
			continue
		}
		detail := "not running here — " + why + "; members on that subnet serve it"
		groups[i].Status, groups[i].Detail = "idle", detail
		for j := range groups[i].Families {
			groups[i].Families[j].Status, groups[i].Families[j].Detail = "idle", detail
		}
	}
}

// lastServerInService reports whether addr is the only server of d that is not paused (on every node or on this one).
func lastServerInService(d *core.NTPConfig, pausedHere []string, addr string) bool {
	for _, sv := range d.Servers {
		if sv != addr && !core.ContainsStr(d.PausedServers, sv) && !core.ContainsStr(pausedHere, sv) {
			return false
		}
	}
	return true
}

// moveTo returns list with the item at index from moved to index to (both 0-based, to clamped).
func moveTo[T any](list []T, from, to int) []T {
	if to < 0 {
		to = 0
	}
	if to > len(list)-1 {
		to = len(list) - 1
	}
	out := append([]T(nil), list...)
	it := out[from]
	out = append(out[:from], out[from+1:]...)
	out = append(out[:to], append([]T{it}, out[to:]...)...)
	return out
}

// setVIPs assigns the shared addresses: vip may be IPv4 or IPv6, vip6 is IPv6.
// An empty argument leaves that family as it is.
func setVIPs(g *core.GroupConfig, vip, vip6 string) {
	for _, v := range []string{vip, vip6} {
		if v == "" {
			continue
		}
		if p, err := netip.ParsePrefix(v); err == nil && p.Addr().Is6() {
			g.VIP6 = v
		} else {
			g.VIP4 = v
		}
	}
}

// parseAnycastList reads --anycast: addresses separated by commas or spaces,
// "-" for none.
func parseAnycastList(v string) ([]string, error) {
	if strings.TrimSpace(v) == "-" {
		return nil, nil
	}
	var out []string
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		n, err := core.NormalizeAnycast(f)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

// setLB applies --max-stratum, --max-root-distance, --max-offset, --fail-threshold (the gateway
// then uses its own values, starting from the ones it uses now) or --lb settings (back to following Settings).
func setLB(dc *core.DaemonConfig, g *core.GroupConfig, e core.CanvasEdit) (string, error) {
	have := e.MaxStratum != 0 || e.MaxRootDist != 0 || e.MaxOffset != nil || e.FailThreshold != 0
	if e.LB != "" && e.LB != "settings" {
		return "", errors.New("--lb must be settings (to follow Settings again); giving any health value makes the gateway use its own")
	}
	if e.LB == "" && !have {
		return "", nil
	}
	if e.LB == "settings" {
		if have {
			return "", errors.New("--lb settings cannot be combined with health values")
		}
		if g.NTP != nil {
			g.NTP.LB = nil
			def := core.DefaultNTP()
			g.NTP.SetLBValues(def.LbValues()) // so an old pool at other values does not count as its own
		}
		return "health checks follow Settings", nil
	}
	d := ownNTP(dc, g)
	cur, own := d.OwnLB()
	if !own {
		cur = dc.NTP.LbValues()
	}
	var parts []string
	if e.MaxStratum != 0 {
		cur.MaxStratum = e.MaxStratum
		parts = append(parts, fmt.Sprintf("highest stratum %d", e.MaxStratum))
	}
	if e.MaxRootDist != 0 {
		cur.MaxRootDistanceMS = e.MaxRootDist
		parts = append(parts, fmt.Sprintf("root distance up to %d ms", e.MaxRootDist))
	}
	if e.MaxOffset != nil {
		cur.MaxOffsetMS = *e.MaxOffset
		if *e.MaxOffset == 0 {
			parts = append(parts, "falseticker check off")
		} else {
			parts = append(parts, fmt.Sprintf("falseticker beyond %d ms", *e.MaxOffset))
		}
	}
	if e.FailThreshold != 0 {
		cur.FailThreshold = e.FailThreshold
		parts = append(parts, fmt.Sprintf("%d failures before down", e.FailThreshold))
	}
	if err := cur.Validate(); err != nil {
		return "", err
	}
	d.LB = &cur
	return "this gateway's own health checks: " + strings.Join(parts, ", "), nil
}

// ownPoolFrom is the start of a gateway's own pool: a copy of the shared one, with the load-balancing values back at
// their defaults, so the gateway keeps following Settings for them until it is given its own.
func ownPoolFrom(shared core.NTPConfig) core.NTPConfig {
	c := core.CloneNTP(shared)
	c.ClearNodeWide()
	c.LB = nil
	c.SetLBValues(core.DefaultNTP().LbValues())
	return c
}

// ownNTP makes sure the group has its own NTP pool, copying the shared one the
// first time.
func ownNTP(dc *core.DaemonConfig, g *core.GroupConfig) *core.NTPConfig {
	if g.NTP == nil {
		c := ownPoolFrom(dc.NTP)
		g.NTP = &c
	}
	return g.NTP
}

// setServerName gives a server a name, or clears it with "".
func setServerName(d *core.NTPConfig, addr, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		delete(d.ServerNames, addr)
		if len(d.ServerNames) == 0 {
			d.ServerNames = nil
		}
		return
	}
	if d.ServerNames == nil {
		d.ServerNames = map[string]string{}
	}
	d.ServerNames[addr] = name
}

// applyCanvasEdit changes dc as asked.  The caller validates and saves.
func applyCanvasEdit(dc *core.DaemonConfig, e core.CanvasEdit) (string, error) {
	if err := core.PiggybackRefusal(dc, e); err != nil {
		return "", err
	}
	switch e.Kind {
	case "gateway":
		switch e.Action {
		case "set":
			g, err := core.FindGroup(dc, e.Group)
			if err != nil {
				return "", err
			}
			var did []string
			if e.VIP != "" || e.VIP6 != "" {
				setVIPs(g, e.VIP, e.VIP6)
				did = append(did, "address")
			}
			if e.Interface != "" {
				g.Interface = e.Interface
				did = append(did, "interface")
			}
			if e.Label != "" {
				if e.Label == "-" {
					g.Name = ""
				} else {
					g.Name = e.Label
				}
				did = append(did, "name")
			}
			if e.Anycast != "" {
				l, err := parseAnycastList(e.Anycast)
				if err != nil {
					return "", err
				}
				g.ExtraVIPs = l
				did = append(did, "anycast addresses")
			}
			switch e.RealMACs {
			case "":
			case "on", "off":
				g.RealMACs = e.RealMACs == "on"
				did = append(did, "real MAC addresses "+e.RealMACs)
			default:
				return "", errors.New("--real-macs must be on or off")
			}
			if msg, err := setLB(dc, g, e); err != nil {
				return "", err
			} else if msg != "" {
				did = append(did, msg)
			}
			if len(did) == 0 {
				return "", errors.New("nothing to change: give --vip, --vip6, --interface, --label, --anycast, --real-macs or a load-balancing setting")
			}
			return fmt.Sprintf("gateway %d: changed %s", e.Group, strings.Join(did, ", ")), nil
		case "add":
			if e.VIP == "" && e.VIP6 == "" {
				return "", errors.New("--vip is required (the shared address, e.g. 10.0.0.1/24; add --vip6 for an IPv6 address too)")
			}
			id := e.Group
			if id == 0 {
				used := map[int]bool{}
				for _, g := range dc.Groups {
					used[g.GroupID] = true
				}
				for id = core.FirstGroupID; used[id] && id < 256; id++ {
				}
			}
			for _, g := range dc.Groups {
				if g.GroupID == id {
					return "", fmt.Errorf("gateway %d already exists", id)
				}
			}
			g := core.NewGatewayGroup()
			g.GroupID = id
			g.VIP4, g.VIP6 = "", ""
			if e.Label != "-" {
				g.Name = e.Label
			}
			setVIPs(&g, e.VIP, e.VIP6)
			if e.Anycast != "" {
				l, err := parseAnycastList(e.Anycast)
				if err != nil {
					return "", err
				}
				g.ExtraVIPs = l
			}
			if e.Interface != "" {
				g.Interface = e.Interface
			} else if len(dc.Groups) > 0 {
				g.Interface = dc.Groups[0].Interface
			}
			d := core.DefaultNTP()
			d.Servers = core.NewGatewayServers()
			g.NTP = &d
			dc.Groups = append(dc.Groups, g)
			msg := fmt.Sprintf("added gateway %d (%s) with the NTP servers %s (remove one with --canvas-del server --group %d --server ADDR)",
				id, core.OrDefault(e.VIP, e.VIP6), strings.Join(core.DefaultGatewayServers, ", "), id)
			if e.Server != "" { // one more server in the same step (not again if it is one of the starting ones)
				if n, err := core.NormalizeServer(e.Server); err == nil && core.ContainsStr(d.Servers, n) {
					return msg, nil
				}
				if _, err := applyCanvasEdit(dc, core.CanvasEdit{Action: "add", Kind: "server", Group: id, Server: e.Server}); err != nil {
					return "", err
				}
				return msg + " and " + e.Server, nil
			}
			return msg, nil
		case "pause", "resume":
			g, err := core.FindGroup(dc, e.Group)
			if err != nil {
				return "", err
			}
			scope := core.OrDefault(e.Scope, "node") // this node unless said otherwise
			if scope != "node" && scope != "all" {
				return "", errors.New("--scope must be node (this node only) or all (every node)")
			}
			want := e.Action == "pause"
			flag, where := &g.Paused, "this node"
			if scope == "all" {
				flag, where = &g.PausedAll, "all nodes"
			}
			if *flag == want {
				return fmt.Sprintf("gateway %d is already %s on %s", e.Group, map[bool]string{true: "paused", false: "running"}[want], where), nil
			}
			*flag = want
			if want {
				return fmt.Sprintf("gateway %d paused on %s — it stops serving there; resume it when maintenance is done", e.Group, where), nil
			}
			return fmt.Sprintf("gateway %d resumed on %s", e.Group, where), nil
		case "del":
			g, err := core.FindGroup(dc, e.Group)
			if err != nil {
				return "", err
			}
			kept := dc.Groups[:0]
			for _, x := range dc.Groups {
				if x.GroupID != g.GroupID {
					kept = append(kept, x)
				}
			}
			dc.Groups = kept
			return fmt.Sprintf("deleted gateway %d with all its NTP servers", e.Group), nil
		}
	case "node":
		if e.Action == "prune" { // the entries of nodes that have left the cluster, from one gateway (group) or all (0)
			if e.Members == "" {
				return "", errors.New("the cluster's nodes are not known here, so nothing is taken as having left")
			}
			members := strings.Split(e.Members, ",")
			if e.Group != 0 {
				if _, err := core.FindGroup(dc, e.Group); err != nil {
					return "", err
				}
			}
			var did []string
			for i := range dc.Groups {
				g := &dc.Groups[i]
				if e.Group != 0 && g.GroupID != e.Group {
					continue
				}
				var kept []string
				for _, id := range g.ExcludedNodes {
					if core.ContainsStr(members, id) {
						kept = append(kept, id)
					} else {
						did = append(did, fmt.Sprintf("%s from gateway %d", shortID(id), g.GroupID))
					}
				}
				g.ExcludedNodes = kept
			}
			if len(did) == 0 {
				return "", errNoChange
			}
			return "cleared the entries of nodes that left the cluster: " + strings.Join(did, ", "), nil
		}
		g, err := core.FindGroup(dc, e.Group)
		if err != nil {
			return "", err
		}
		if e.NodeID == "" {
			return "", errors.New("--node is required: the node's address, host name or node ID (see --cluster)")
		}
		who := core.OrDefault(e.Node, e.NodeID)
		out := core.ContainsStr(g.ExcludedNodes, e.NodeID)
		switch e.Action {
		case "del": // removed from the gateway
			if out {
				return fmt.Sprintf("node %s is already removed from gateway %d", who, e.Group), nil
			}
			if e.Members != "" {
				left := 0
				for _, id := range strings.Split(e.Members, ",") {
					if id != e.NodeID && !core.ContainsStr(g.ExcludedNodes, id) {
						left++
					}
				}
				if left == 0 {
					return "", fmt.Errorf("that would leave no node serving gateway %d — pause it on all nodes instead (--canvas-pause gateway --group %d --scope all)", e.Group, e.Group)
				}
			}
			g.ExcludedNodes = append(g.ExcludedNodes, e.NodeID)
			return fmt.Sprintf("node %s removed from gateway %d — it stops serving it and the other nodes carry on", who, e.Group), nil
		case "add": // back in the gateway
			if !out {
				return fmt.Sprintf("node %s is already serving gateway %d", who, e.Group), nil
			}
			kept := g.ExcludedNodes[:0:0]
			for _, id := range g.ExcludedNodes {
				if id != e.NodeID {
					kept = append(kept, id)
				}
			}
			g.ExcludedNodes = kept
			return fmt.Sprintf("node %s added back to gateway %d — it serves it again once its NTP servers answer", who, e.Group), nil
		}
		return "", fmt.Errorf("a node can be added to or removed from a gateway: --canvas-add|--canvas-del node --group N --node NODE")
	case "server":
		g, err := core.FindGroup(dc, e.Group)
		if err != nil {
			return "", err
		}
		if e.Server == "" {
			return "", errors.New("--server is required")
		}
		addr, err := core.NormalizeServer(e.Server)
		if err != nil {
			return "", err
		}
		d := ownNTP(dc, g)
		idx := -1
		for i, s := range d.Servers {
			if n, _ := core.NormalizeServer(s); n == addr {
				idx = i
			}
		}
		switch e.Action {
		case "add":
			if idx >= 0 {
				return "", fmt.Errorf("server %s is already on gateway %d", addr, e.Group)
			}
			d.Servers = append(d.Servers, addr)
			if e.Label != "" && e.Label != "-" {
				setServerName(d, addr, e.Label)
			}
			return fmt.Sprintf("added server %s to gateway %d", addr, e.Group), nil
		case "move":
			if idx < 0 {
				return "", fmt.Errorf("server %s is not on gateway %d", addr, e.Group)
			}
			if e.Pos < 1 {
				return "", errors.New("--to is required: the new place in the row, 1 = leftmost")
			}
			d.Servers = moveTo(d.Servers, idx, e.Pos-1)
			return fmt.Sprintf("moved server %s to place %d of %d", addr, min(e.Pos, len(d.Servers)), len(d.Servers)), nil
		case "set":
			if idx < 0 {
				return "", fmt.Errorf("server %s is not on gateway %d", addr, e.Group)
			}
			if e.Label == "" {
				return "", errors.New("nothing to change: give --label (a name, or - to clear it)")
			}
			if e.Label == "-" {
				setServerName(d, addr, "")
				return fmt.Sprintf("server %s: name cleared", addr), nil
			}
			setServerName(d, addr, e.Label)
			return fmt.Sprintf("server %s: now named %q", addr, strings.TrimSpace(e.Label)), nil
		case "pause", "resume":
			if idx < 0 {
				return "", fmt.Errorf("server %s is not on gateway %d", addr, e.Group)
			}
			scope := core.OrDefault(e.Scope, "all") // every node unless said otherwise (what pausing a server always did)
			if scope != "node" && scope != "all" {
				return "", errors.New("--scope must be node (this node only) or all (every node)")
			}
			list, where := &dc.PausedServersHere, "this node"
			if scope == "all" {
				list, where = &d.PausedServers, "all nodes"
			}
			have := core.ContainsStr(*list, addr)
			if e.Action == "pause" {
				if !have && lastServerInService(d, dc.PausedServersHere, addr) && len(d.FallbackServers) == 0 {
					return "", fmt.Errorf("server %s is the last one in service on gateway %d and the gateway has no fallback servers, so pausing it would leave clients unanswered — add a fallback server first", addr, e.Group)
				}
				if !have {
					*list = append(*list, addr)
				}
				return fmt.Sprintf("server %s paused on %s — no requests or probes there until you resume it", addr, where), nil
			}
			kept := []string{}
			for _, p := range *list {
				if p != addr {
					kept = append(kept, p)
				}
			}
			if len(kept) == 0 {
				kept = nil
			}
			*list = kept
			return fmt.Sprintf("server %s resumed on %s", addr, where), nil
		case "del":
			if idx < 0 {
				return "", fmt.Errorf("server %s is not on gateway %d", addr, e.Group)
			}
			d.Servers = append(d.Servers[:idx], d.Servers[idx+1:]...)
			setServerName(d, addr, "")
			return fmt.Sprintf("deleted server %s", addr), nil
		}
	case "fallback":
		g, err := core.FindGroup(dc, e.Group)
		if err != nil {
			return "", err
		}
		if e.Server == "" {
			return "", errors.New("--server is required")
		}
		addr, err := core.NormalizeServer(e.Server)
		if err != nil {
			return "", err
		}
		d := ownNTP(dc, g)
		idx := -1
		for i, s := range d.FallbackServers {
			if n, _ := core.NormalizeServer(s); n == addr {
				idx = i
			}
		}
		switch e.Action {
		case "add":
			if idx >= 0 {
				return "", fmt.Errorf("%s is already a fallback server of gateway %d", addr, e.Group)
			}
			for _, s := range d.Servers {
				if n, _ := core.NormalizeServer(s); n == addr {
					return "", fmt.Errorf("%s is already a normal server of gateway %d", addr, e.Group)
				}
			}
			d.FallbackServers = append(d.FallbackServers, addr)
			return fmt.Sprintf("added fallback server %s to gateway %d (used only while every other server is down)", addr, e.Group), nil
		case "del":
			if idx < 0 {
				return "", fmt.Errorf("%s is not a fallback server of gateway %d", addr, e.Group)
			}
			d.FallbackServers = append(d.FallbackServers[:idx], d.FallbackServers[idx+1:]...)
			if len(d.FallbackServers) == 0 {
				d.FallbackServers = nil
			}
			return fmt.Sprintf("removed fallback server %s", addr), nil
		}
	case "dnsdirvip":
		g, err := core.FindGroup(dc, e.Group)
		if err != nil {
			return "", err
		}
		if e.Address == "" {
			return "", errors.New("--address is required")
		}
		addr, err := core.NormalizeAnycast(e.Address)
		if err != nil {
			return "", err
		}
		idx := -1
		for i, a := range g.DNSDirVIPs {
			if a == addr {
				idx = i
			}
		}
		switch e.Action {
		case "add":
			if idx >= 0 {
				return "", fmt.Errorf("gateway %d already answers on the DNSDirector address %s", e.Group, addr)
			}
			g.DNSDirVIPs = append(g.DNSDirVIPs, addr)
			return fmt.Sprintf("gateway %d now answers NTP on the DNSDirector address %s", e.Group, addr), nil
		case "del":
			if idx < 0 {
				return "", fmt.Errorf("gateway %d does not answer on the DNSDirector address %s", e.Group, addr)
			}
			g.DNSDirVIPs = append(g.DNSDirVIPs[:idx], g.DNSDirVIPs[idx+1:]...)
			return fmt.Sprintf("gateway %d no longer answers on the DNSDirector address %s", e.Group, addr), nil
		}
	case "anycast":
		g, err := core.FindGroup(dc, e.Group)
		if err != nil {
			return "", err
		}
		if e.Address == "" {
			return "", errors.New("--address is required")
		}
		addr, err := core.NormalizeAnycast(e.Address)
		if err != nil {
			return "", err
		}
		idx := -1
		for i, a := range g.ExtraVIPs {
			if n, _ := core.NormalizeAnycast(a); n == addr {
				idx = i
			}
		}
		switch e.Action {
		case "add":
			if idx >= 0 {
				return "", fmt.Errorf("anycast address %s is already on gateway %d", addr, e.Group)
			}
			g.ExtraVIPs = append(g.ExtraVIPs, addr)
			return fmt.Sprintf("added anycast address %s to gateway %d", addr, e.Group), nil
		case "move":
			if idx < 0 {
				return "", fmt.Errorf("anycast address %s is not on gateway %d", addr, e.Group)
			}
			if e.Pos < 1 {
				return "", errors.New("--to is required: the new place in the list, 1 = top")
			}
			g.ExtraVIPs = moveTo(g.ExtraVIPs, idx, e.Pos-1)
			return fmt.Sprintf("moved anycast address %s to place %d of %d", addr, min(e.Pos, len(g.ExtraVIPs)), len(g.ExtraVIPs)), nil
		case "pause", "resume":
			if idx < 0 {
				return "", fmt.Errorf("anycast address %s is not on gateway %d", addr, e.Group)
			}
			if e.Scope != "node" && e.Scope != "all" {
				return "", errors.New("--scope node|all is required: pause on this node only, or on every node")
			}
			list, where := &g.PausedVIPsHere, "this node"
			if e.Scope == "all" {
				list, where = &g.PausedVIPs, "all nodes"
			}
			have := core.ContainsStr(*list, addr)
			if e.Action == "pause" {
				if have {
					return fmt.Sprintf("anycast address %s is already paused on %s", addr, where), nil
				}
				*list = append(*list, addr)
				return fmt.Sprintf("anycast address %s paused on %s — it is withdrawn there until you resume it", addr, where), nil
			}
			if !have {
				return fmt.Sprintf("anycast address %s is not paused on %s", addr, where), nil
			}
			kept := []string{}
			for _, p := range *list {
				if p != addr {
					kept = append(kept, p)
				}
			}
			if len(kept) == 0 {
				kept = nil
			}
			*list = kept
			return fmt.Sprintf("anycast address %s resumed on %s", addr, where), nil
		case "del":
			if idx < 0 {
				return "", fmt.Errorf("anycast address %s is not on gateway %d", addr, e.Group)
			}
			g.ExtraVIPs = append(g.ExtraVIPs[:idx], g.ExtraVIPs[idx+1:]...)
			return fmt.Sprintf("removed anycast address %s from gateway %d", addr, e.Group), nil
		}
	}
	return "", fmt.Errorf("unknown canvas edit %q %q (use add, del or move with gateway, server, fallback, node, anycast or dnsdirvip)", e.Action, e.Kind)
}

// CanvasEdit applies one edit to the saved configuration.
func (m *Mgmt) CanvasEdit(e core.CanvasEdit, actor string) (string, error) {
	dc, _, err := m.LiveConfig()
	if err != nil {
		return "", err
	}
	if e.Kind == "node" && e.Action == "prune" {
		var ids []string
		if m.cl != nil {
			for _, p := range m.cl.View().Peers {
				if p.NodeID != "" {
					ids = append(ids, p.NodeID)
				}
			}
		}
		e.Members = strings.Join(ids, ",")
	} else if e.Kind == "node" {
		if err := m.resolveNode(dc, &e); err != nil {
			return "", err
		}
	}
	known := cluster.GroupIDSet(dc)
	msg, err := applyCanvasEdit(dc, e)
	if errors.Is(err, errNoChange) {
		return "nothing to change", nil
	}
	if err != nil {
		return "", err
	}
	m.HoldBackFromNewGateways(dc, known)
	core.SyncPiggybackNTP(dc, e.Group) // the gateways that mirror dnsdir's share one list of servers
	if err := m.PutConfig(dc, actor, "canvas: "+e.Action+" "+e.Kind); err != nil {
		return "", err
	}
	return msg, nil
}

// errNoChange: the edit would change nothing, so nothing is saved.
var errNoChange = errors.New("nothing to change")

// shortID is a node ID cut to its first 8 characters, as messages show it.
func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// pausedWhere words a pause scope: "all nodes" or "this node".
func pausedWhere(scope string) string {
	if scope == "all" {
		return "all nodes"
	}
	return "this node"
}
