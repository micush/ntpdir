package core

import (
	"fmt"
)

// The canvas is a picture of the configuration: one circle per gateway group
// (its shared address) and a square under it per NTP server.  Both the web GUI and the
// CLI (--canvas) show the same view built here, with the same colours:
//
//	ok    green   working
//	warn  yellow  degraded (works, but something underneath it does not)
//	bad   red     down
//	idle  grey    not known yet (not applied, or not probed yet)
type CanvasServer struct {
	Addr   string  `json:"addr"`
	Name   string  `json:"name,omitempty"` // optional label shown instead of the address
	Status string  `json:"status"`
	Detail string  `json:"detail"`
	MS     float64 `json:"ms"`
	Rank   int     `json:"rank"`
	// Time is what the server's last answer said about its clock; absent until it has answered once.
	Time        *TimeStat `json:"time,omitempty"`
	Falseticker bool      `json:"falseticker,omitempty"`
	Uptime      *UpInfo   `json:"uptime,omitempty"`
	Paused      string    `json:"paused,omitempty"` // "node" or "all" when the server is paused
	// Chrony is chrony's mark for the server when it is one of this node's sources: * selected, + combined (those two are the ones the
	// time comes from), - not combined, ? unreachable, x falseticker, ~ too variable.
	Chrony string `json:"chrony,omitempty"`
}

// CanvasFamily is the state of one address family of a gateway (a gateway with
// both an IPv4 and an IPv6 address runs one engine per family).
type CanvasFamily struct {
	AF     string `json:"af"` // v4 | v6
	VIP    string `json:"vip"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type CanvasGateway struct {
	Name      string `json:"name"`
	GroupID   int    `json:"group_id"`
	Interface string `json:"interface"`
	WeakKey   bool   `json:"weak_key,omitempty"` // the gateway's HMAC key is well known or short (gkey.go)
	// Piggyback marks the gateway that answers on dnsdir's addresses (piggyback.go); it has no address or interface of its own.
	Piggyback bool `json:"piggyback,omitempty"`
	// PiggybackVIP4 and PiggybackVIP6 are the shared addresses of the dnsdir gateway this one mirrors: what the circle shows.
	PiggybackVIP4   string         `json:"piggyback_vip4,omitempty"`
	PiggybackVIP6   string         `json:"piggyback_vip6,omitempty"`
	PiggybackShared []string       `json:"piggyback_shared,omitempty"`
	VIP4            string         `json:"vip4"`
	VIP6            string         `json:"vip6"`
	Anycast         []AnycastState `json:"anycast,omitempty"`
	Status          string         `json:"status"`
	Detail          string         `json:"detail"`
	Families        []CanvasFamily `json:"families"`
	// Vmac is the last virtual-MAC test on this node (see vmactest.go); absent until one has run.
	Vmac *VmacResult `json:"vmac,omitempty"`
	// LB is the load-balancing settings this gateway runs with; LBOwn says they are its own rather than Settings'.
	LB      LBConfig       `json:"lb"`
	LBOwn   bool           `json:"lb_own"`
	Servers []CanvasServer `json:"servers"`
	// Fallback are the servers used only while every one of Servers is down; UsingFallback says they are in use now.
	Fallback      []string `json:"fallback"`
	UsingFallback bool     `json:"using_fallback,omitempty"`
	// FallbackDown are the fallback servers that did not answer their last probe (they still count as up).
	FallbackDown []string       `json:"fallback_down,omitempty"`
	Members      []CanvasMember `json:"members"`
	Paused       bool           `json:"paused"`
	// NodePaused says the pause comes from the whole node being paused, not from this gateway.
	NodePaused bool `json:"node_paused,omitempty"`
	// PausedScope says where this gateway is paused by its own setting: "all" (every node) or "node" (this one).
	PausedScope string `json:"paused_scope,omitempty"`
	// Excluded says this node has been removed from the gateway (shared setting); ExcludedNodes lists the node IDs removed.
	// ClusterStatus / ClusterDetail are the gateway's state for the whole cluster, from its nodes (the sidebar's dot): the same
	// whichever node is asked.  Absent without a cluster, where Status is it.
	ClusterStatus string `json:"cluster_status,omitempty"`
	ClusterDetail string `json:"cluster_detail,omitempty"`
	// ClusterUpSec is how long the gateway has been served without a break by the cluster as a whole (see clusterUpSec).
	ClusterUpSec int64 `json:"cluster_up_sec,omitempty"`
	// Via names the node whose picture of the gateway this is, when this node does not serve it itself (see viaServing).
	Via           string   `json:"via,omitempty"`
	ViaAddr       string   `json:"via_addr,omitempty"`
	Excluded      bool     `json:"excluded,omitempty"`
	ExcludedNodes []string `json:"excluded_nodes,omitempty"`
	Uptime        *UpInfo  `json:"uptime,omitempty"`
	// Nodes are the cluster's nodes and how each stands for this gateway (empty without a cluster); this node first.
	Nodes []CanvasNode `json:"nodes,omitempty"`
}

// CanvasMember is one cluster node currently serving the gateway: it holds an
// address-forwarding slot (AFN) and is still sending hellos.
type CanvasMember struct {
	// ViaLocal marks the entry of the node whose picture this is, in a gateway the signed-in node does not serve (Local is
	// cleared there, as it would point at the signed-in node)
	ViaLocal bool   `json:"via_local,omitempty"`
	IP       string `json:"ip"`
	Local    bool   `json:"local"`
	AGC      bool   `json:"agc"`
	// AGCAFs is the address families this node is the controller for ("v4", "v6" or "v4+v6"), empty when it is not.  A
	// dual-stack gateway elects its controllers separately, so they may be two nodes.
	AGCAFs string `json:"agc_afs,omitempty"`
	AfnID  int    `json:"afn_id"`
	Weight int    `json:"weight"`
	AFs    string `json:"afs"`
}

// config returns the supervisor's current configuration.
func (s *Supervisor) Config() *DaemonConfig {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	return s.Dc
}

// ── editing (CLI: --canvas-add / --canvas-del) ───────────────────────────────

type CanvasEdit struct {
	Action string `json:"action"` // add | del | set | pause | resume | move
	Kind   string `json:"kind"`   // gateway | server | domain
	Group  int    `json:"group"`
	VIP    string `json:"vip"`  // IPv4 (or IPv6) address/prefix
	VIP6   string `json:"vip6"` // IPv6 address/prefix
	// RealMACs on | off | "" (unchanged): the gateway runs without virtual MACs on every node (a shared setting)
	RealMACs string `json:"real_macs"`
	// load balancing of the gateway's own pool: any of these makes the gateway use its own values (starting from what
	// it uses now); LB "settings" goes back to following Settings
	LB            string `json:"lb"`
	MaxStratum    int    `json:"max_stratum"`
	MaxRootDist   int    `json:"max_root_distance_ms"`
	MaxOffset     *int   `json:"max_offset_ms"` // nil = unchanged, 0 = falseticker check off
	FailThreshold int    `json:"fail_threshold"`
	Interface     string `json:"interface"`
	Label         string `json:"label"`   // gateway or server name; "-" clears it
	Anycast       string `json:"anycast"` // anycast addresses, comma separated; "-" clears them
	Address       string `json:"address"` // one anycast address (--canvas-add|del|pause|resume anycast)
	Scope         string `json:"scope"`   // pausing an anycast address: node (this one) or all (every node)
	Server        string `json:"server"`
	Pos           int    `json:"pos"` // --canvas-move: the new place in the list, 1 = first
	// Node names a cluster node for --canvas-add|del node: its address, host name or node ID.  CanvasEdit turns it into
	// nodeID and lists the cluster's node IDs in members, so the last member cannot be removed.
	Node    string `json:"node"`
	NodeID  string `json:"-"`
	Members string `json:"-"` // the cluster's node IDs, comma separated (a slice would make canvasEdit incomparable)
}

func FindGroup(dc *DaemonConfig, id int) (*GroupConfig, error) {
	for i := range dc.Groups {
		if dc.Groups[i].GroupID == id {
			return &dc.Groups[i], nil
		}
	}
	return nil, fmt.Errorf("there is no gateway with group number %d (see --canvas)", id)
}
