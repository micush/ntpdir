package cluster

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"ntpdir/internal/core"
)

// What a cluster replicates.  Gateway groups are the same group on every
// member (same VIP, key, timers), but each node has its own interface,
// priority, weight, preempt flag and unicast neighbours — those are local and
// never replicated.  The ntp block is shared as a whole, and so are the web login groups and sign-in rules (see WebGroup, WebAuth); the rest of web, cluster and
// log_level are local.

// SharedGroup is the replicated part of a GroupConfig.
type SharedGroup struct {
	// Name is omitted when empty so a cluster with no names keeps the same hash
	// as before (members on different versions during a rolling update agree).
	Name        string        `json:"name,omitempty"`
	FQDN        string        `json:"fqdn,omitempty"`
	AnycastFQDN string        `json:"anycast_fqdn,omitempty"`
	GroupID     int           `json:"group_id"`
	VIP4        string        `json:"vip4"`
	VIP6        string        `json:"vip6"`
	LBMethod    core.LBMethod `json:"lb_method"`
	HelloMS     int           `json:"hello_ms"`
	HoldMS      int           `json:"hold_ms"`
	MaxAFNs     int           `json:"max_afns"`
	Key         string        `json:"key"`
	// ExtraVIPs are the anycast addresses (omitted when none, so the hash of a
	// cluster without any is unchanged).
	ExtraVIPs []string `json:"extra_vips,omitempty"`
	// Piggyback: the gateway that answers on dnsdir's addresses (omitted when not: the hash is unchanged).
	Piggyback bool `json:"piggyback,omitempty"`
	// PiggybackOf is the dnsdir gateway it mirrors (omitted when none).
	PiggybackOf int `json:"piggyback_of,omitempty"`
	// DNSDirShared are the shared addresses among DNSDirVIPs (omitted when none).
	DNSDirShared []string `json:"dnsdir_shared,omitempty"`
	// DNSDirVIPs are the dnsdir anycast addresses the gateway also answers NTP on (omitted when none: the hash is unchanged).
	DNSDirVIPs []string `json:"dnsdir_vips,omitempty"`
	// MoreVIP4 / MoreVIP6 are the further shared addresses in the subnet (omitted when none: the hash is unchanged).
	MoreVIP4 []string `json:"more_vip4,omitempty"`
	MoreVIP6 []string `json:"more_vip6,omitempty"`
	// Neighbors are the unicast addresses of every node of the gateway, this one included (a node skips its own);
	// omitted when empty (multicast), so the hash of a multicast cluster is unchanged.
	Neighbors []string `json:"neighbors,omitempty"`
	// PausedVIPs are the anycast addresses paused on every node (omitted when none: the hash is unchanged).
	PausedVIPs []string `json:"paused_vips,omitempty"`
	// PausedAll: the gateway is paused on every node (omitted when not).
	PausedAll bool `json:"paused_all,omitempty"`
	// RealMACs: the gateway runs without virtual MACs on every node (omitted when not, so the hash is unchanged).
	RealMACs bool `json:"real_macs,omitempty"`
	// ExcludedNodes are the nodes (by node ID) removed from the gateway (omitted when none: the hash is unchanged).
	ExcludedNodes []string `json:"excluded_nodes,omitempty"`
	// NodeOrder is the order the nodes are drawn in beside the gateway (omitted when not set).
	NodeOrder []string `json:"node_order,omitempty"`
	// NTP is the group's own upstream pool (nil: it uses the shared one).
	NTP *core.NTPConfig `json:"ntp,omitempty"`
}

// SharedConfig is the replicated document.
type SharedConfig struct {
	NTP    core.NTPConfig `json:"ntp"`
	Groups []SharedGroup  `json:"groups"`
	// WebGroup is the web login groups setting (web.group), so the same people may sign in on every node.  It is omitted
	// while it is the single local group every earlier version had (legacyWebGroup): the hash of a cluster that has not
	// set it is unchanged, so members on different versions during a rolling update agree.  A member that gets no value
	// keeps its own.
	WebGroup string `json:"web_group,omitempty"`
	// WebAuth is the sign-in lockout (max_failed_logins, failed_login_window_minutes, lockout_minutes) and the minimum
	// password length, so the same rules hold on every node.  Omitted while all four are the defaults every earlier version
	// had, for the same reason as WebGroup; a member that gets none keeps its own.
	WebAuth *SharedWebAuth `json:"web_auth,omitempty"`
	// SSO is single sign-on (providers, users); omitted while nothing is set, so the hash of a cluster that does not use it is unchanged.
	SSO *core.SSOConfig `json:"sso,omitempty"`
	// LDAP is sign-in with a directory (servers, service account, groups); omitted while nothing is set, for the same reason.
	LDAP *core.LDAPConfig `json:"ldap,omitempty"`
}

// SharedWebAuth is the replicated part of the sign-in rules.
type SharedWebAuth struct {
	MaxFailedLogins          int    `json:"max_failed_logins"`
	FailedLoginWindowMinutes int    `json:"failed_login_window_minutes"`
	LockoutMinutes           int    `json:"lockout_minutes"`
	MinPasswordLength        int    `json:"min_password_length"`
	ReadGroup                string `json:"read_group,omitempty"`  // the read-only login groups
	GatewayGUI               *bool  `json:"gateway_gui,omitempty"` // the GUI on the gateways' addresses (nil: on)
}

// sharedWebAuth is the document's WebAuth for a web block: nil while every value is the default.
func sharedWebAuth(w core.WebConfig) *SharedWebAuth {
	d := core.DefaultWeb()
	if w.MaxFailedLogins == d.MaxFailedLogins && w.FailedLoginWindowMinutes == d.FailedLoginWindowMinutes &&
		w.LockoutMinutes == d.LockoutMinutes && w.MinPassword() == core.DefaultMinPassword && w.ReadGroup == d.ReadGroup && w.GatewayGUIOn() {
		return nil
	}
	var gg *bool
	if !w.GatewayGUIOn() {
		f := false
		gg = &f
	}
	return &SharedWebAuth{w.MaxFailedLogins, w.FailedLoginWindowMinutes, w.LockoutMinutes, w.MinPasswordLength, w.ReadGroup, gg}
}

func (a *SharedWebAuth) applyTo(w *core.WebConfig) {
	if a != nil {
		w.MaxFailedLogins, w.FailedLoginWindowMinutes, w.LockoutMinutes, w.MinPasswordLength, w.ReadGroup =
			a.MaxFailedLogins, a.FailedLoginWindowMinutes, a.LockoutMinutes, a.MinPasswordLength, a.ReadGroup
		w.GatewayGUI = a.GatewayGUI
	} else {
		w.GatewayGUI = nil // every value the default: the GUI on the gateways' addresses is on
	}
}

// legacyWebGroup is the value web.group had before it could be shared.
const legacyWebGroup = "ntpdir"

// GroupSeed carries the primary's local values for a group, used only to
// initialise a group a replica doesn't have yet.
type GroupSeed struct {
	GroupID   int    `json:"group_id"`
	Interface string `json:"interface"`
	Priority  int    `json:"priority"`
	Weight    int    `json:"weight"`
	Preempt   bool   `json:"preempt"`
}

func SharedOf(dc *core.DaemonConfig) SharedConfig {
	sc := SharedConfig{NTP: dc.NTP, Groups: []SharedGroup{}}
	if dc.Web.Group != legacyWebGroup {
		sc.WebGroup = dc.Web.Group
	}
	sc.WebAuth = sharedWebAuth(dc.Web)
	sc.SSO = dc.Web.SSOConfig.Clone()
	sc.LDAP = dc.Web.LDAPConfig.Clone()
	if sc.NTP.Servers == nil {
		sc.NTP.Servers = []string{}
	}
	sc.NTP = core.CloneNTP(sc.NTP)
	for _, g := range dc.Groups {
		sc.Groups = append(sc.Groups, SharedGroup{
			GroupID: g.GroupID, Name: g.Name, FQDN: g.FQDN, AnycastFQDN: g.AnycastFQDN, VIP4: g.VIP4, VIP6: g.VIP6, LBMethod: g.LBMethod,
			HelloMS: g.HelloMS, HoldMS: g.HoldMS, MaxAFNs: g.MaxAFNs, Key: g.Key,
			NTP: core.CloneNTPPtr(g.NTP), Piggyback: g.Piggyback, PiggybackOf: g.PiggybackOf, DNSDirShared: nonEmpty(g.DNSDirShared), ExtraVIPs: nonEmpty(g.ExtraVIPs), DNSDirVIPs: nonEmpty(g.DNSDirVIPs), MoreVIP4: nonEmpty(g.MoreVIP4), MoreVIP6: nonEmpty(g.MoreVIP6), PausedVIPs: nonEmpty(g.PausedVIPs), PausedAll: g.PausedAll, Neighbors: nonEmpty(g.Neighbors), RealMACs: g.RealMACs, ExcludedNodes: nonEmpty(g.ExcludedNodes), NodeOrder: nonEmpty(g.NodeOrder),
		})
	}
	sort.Slice(sc.Groups, func(i, j int) bool { return sc.Groups[i].GroupID < sc.Groups[j].GroupID })
	return sc
}

func SeedsOf(dc *core.DaemonConfig) []GroupSeed {
	var out []GroupSeed
	for _, g := range dc.Groups {
		out = append(out, GroupSeed{g.GroupID, g.Interface, g.Priority, g.Weight, g.Preempt})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GroupID < out[j].GroupID })
	return out
}

func (s SharedConfig) Hash() string {
	b, _ := json.Marshal(s)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func (s SharedConfig) Validate() error {
	dc := core.NewDaemonConfig()
	dc.Groups = nil
	for _, g := range s.Groups {
		gc := core.DefaultGroup()
		applySharedGroup(&gc, g)
		dc.Groups = append(dc.Groups, gc)
	}
	dc.NTP = s.NTP
	if s.WebGroup != "" {
		dc.Web.Group = s.WebGroup
	}
	s.WebAuth.applyTo(&dc.Web)
	dc.Web.SSOConfig = ssoOf(s.SSO)
	dc.Web.LDAPConfig = ldapOf(s.LDAP)
	return dc.Validate()
}

func applySharedGroup(gc *core.GroupConfig, g SharedGroup) {
	gc.GroupID, gc.Name, gc.VIP4, gc.VIP6, gc.LBMethod = g.GroupID, g.Name, g.VIP4, g.VIP6, g.LBMethod
	gc.FQDN, gc.AnycastFQDN = g.FQDN, g.AnycastFQDN
	gc.HelloMS, gc.HoldMS, gc.MaxAFNs, gc.Key = g.HelloMS, g.HoldMS, g.MaxAFNs, g.Key
	gc.NTP = core.CloneNTPPtr(g.NTP)
	gc.ExtraVIPs = append([]string(nil), g.ExtraVIPs...)
	gc.DNSDirVIPs = append([]string(nil), g.DNSDirVIPs...)
	gc.Piggyback, gc.PiggybackOf = g.Piggyback, g.PiggybackOf
	gc.DNSDirShared = append([]string(nil), g.DNSDirShared...)
	gc.MoreVIP4 = append([]string(nil), g.MoreVIP4...)
	gc.MoreVIP6 = append([]string(nil), g.MoreVIP6...)
	gc.PausedVIPs = append([]string(nil), g.PausedVIPs...)
	gc.PausedAll = g.PausedAll
	gc.RealMACs = g.RealMACs
	gc.ExcludedNodes = append([]string(nil), g.ExcludedNodes...)
	gc.NodeOrder = append([]string(nil), g.NodeOrder...)
	gc.Neighbors = append([]string{}, g.Neighbors...)
}

// nonEmpty returns a copy of l, or nil when it is empty (keeps omitempty and hashes stable).
func nonEmpty(l []string) []string {
	if len(l) == 0 {
		return nil
	}
	return append([]string(nil), l...)
}

// mergeShared overwrites the shared parts of dc with sh, keeping local fields.
// Groups missing locally are created (initialised from seeds); local groups
// absent from sh are removed.  It reports whether dc changed.
func MergeShared(dc *core.DaemonConfig, sh SharedConfig, seeds []GroupSeed) (bool, error) {
	before := SharedOf(dc).Hash()
	beforeGroups := len(dc.Groups)
	byID := map[int]int{}
	for i, g := range dc.Groups {
		byID[g.GroupID] = i
	}
	seedBy := map[int]GroupSeed{}
	for _, s := range seeds {
		seedBy[s.GroupID] = s
	}
	want := map[int]bool{}
	for _, g := range sh.Groups {
		want[g.GroupID] = true
		if i, ok := byID[g.GroupID]; ok {
			applySharedGroup(&dc.Groups[i], g)
			continue
		}
		gc := core.DefaultGroup()
		applySharedGroup(&gc, g)
		if s, ok := seedBy[g.GroupID]; ok {
			gc.Interface, gc.Priority, gc.Weight, gc.Preempt = s.Interface, s.Priority, s.Weight, s.Preempt
		}
		dc.Groups = append(dc.Groups, gc)
	}
	kept := dc.Groups[:0]
	for _, g := range dc.Groups {
		if want[g.GroupID] {
			kept = append(kept, g)
		}
	}
	dc.Groups = kept
	dc.NTP = sh.NTP
	if sh.WebGroup != "" {
		dc.Web.Group = sh.WebGroup
	}
	sh.WebAuth.applyTo(&dc.Web)
	dc.Web.SSOConfig = ssoOf(sh.SSO)
	dc.Web.LDAPConfig = ldapOf(sh.LDAP)
	if err := dc.Validate(); err != nil {
		return false, err
	}
	return SharedOf(dc).Hash() != before || len(dc.Groups) != beforeGroups, nil
}

// ssoOf is the single sign-on settings of a shared document: none when the document has none (a primary that clears them clears every node's).
func ssoOf(c *core.SSOConfig) core.SSOConfig {
	if c == nil || c.Empty() {
		return core.SSOConfig{}
	}
	return *c.Clone()
}

// ldapOf is the LDAP settings of a shared document: none when the document has none.
func ldapOf(c *core.LDAPConfig) core.LDAPConfig {
	if c == nil || c.Empty() {
		return core.LDAPConfig{}
	}
	return *c.Clone()
}
