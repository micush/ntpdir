package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// chrony answers the clients; ntpdir decides which upstream servers chrony takes its time from.
//
// Every node runs chrony.  ntpdir probes the servers that are defined (the shared list and the gateways' own), and the
// ones that pass are written to a file chrony reads as a source directory (`sourcedir`), then chrony is told to read
// it again (`chronyc reload sources`).  A server that stops passing (it does not answer, is too far out of step with
// the others, is too slow, has too high a stratum or root distance) is left out of the file at the next look, so
// chrony stops using it.  The installer adds `sourcedir` and `confdir` to chrony's configuration; see install.sh.
//
// Clients reach chrony on the gateway addresses (chrony listens on every address, so the address on lo or on the
// macvlan is served as soon as it is there).  The allowed-clients list and the rate limit are written for chrony as a
// second small file in its confdir (allow, ratelimit, port); chrony has to be restarted to read that one, which
// happens only when its content changes.

const chronyHeader = "# Written by ntpdir. Changes made here are overwritten.\n"

// Where the files go; the installer creates both directories and points chrony at them.  Replaceable for tests.
var (
	ChronySourceDir = envOr("NTPDIR_CHRONY_SOURCEDIR", "/etc/chrony/ntpdir.sources.d")
	ChronyConfDir   = envOr("NTPDIR_CHRONY_CONFDIR", "/etc/chrony/ntpdir.conf.d")
)

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// chronyc runs the chrony control program (replaceable in tests).  NTPDIR_CHRONYC_ARGS can add arguments in front, such
// as "-h /run/chrony/chronyd.sock".
var Chronyc = func(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	bin := envOr("NTPDIR_CHRONYC", "chronyc")
	full := append(strings.Fields(os.Getenv("NTPDIR_CHRONYC_ARGS")), args...)
	cmd := exec.CommandContext(ctx, bin, full...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = strings.TrimSpace(out.String())
		}
		if msg != "" {
			return out.Bytes(), fmt.Errorf("%s: %s", bin, firstLine(msg))
		}
		return out.Bytes(), fmt.Errorf("%s: %w", bin, err)
	}
	return out.Bytes(), nil
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// chronyRestart restarts the chrony service (replaceable in tests): the unit is chrony on Debian and Ubuntu and chronyd
// elsewhere.
var ChronyRestart = func() error {
	var last error
	for _, u := range []string{"chrony.service", "chronyd.service"} {
		if out, err := exec.Command(envOr("NTPDIR_SYSTEMCTL", "systemctl"), "restart", u).CombinedOutput(); err == nil {
			return nil
		} else {
			last = fmt.Errorf("systemctl restart %s: %s", u, firstLine(strings.TrimSpace(string(out))))
		}
	}
	return last
}

// ── Sources ──────────────────────────────────────────────────────────────────

func validChronyHost(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	if a, err := netip.ParseAddr(h); err == nil {
		return a.Zone() == "" // an address; a zone is not accepted
	}
	for _, r := range h { // a host name: letters, digits, dots, hyphens and underscores
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// chronyServerLine is the `server` line for an upstream as written in the configuration: "10.0.0.1", "10.0.0.1:1123",
// "[2001:db8::1]:123", "ntp.example.com".
func chronyServerLine(addr string) (string, error) {
	host, port := addr, ""
	if h, p, err := net.SplitHostPort(addr); err == nil {
		host, port = h, p
	} else if strings.HasPrefix(addr, "[") && strings.HasSuffix(addr, "]") {
		host = addr[1 : len(addr)-1]
	}
	if !validChronyHost(host) {
		return "", fmt.Errorf("%q is not a server chrony can use", addr)
	}
	line := "server " + host
	if port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return "", fmt.Errorf("%q: bad port", addr)
		}
		if n != 123 {
			line += " port " + port
		}
	}
	return line + " iburst", nil
}

// chronySourcesFile is the content of the source file for a set of servers (sorted, once each).
func chronySourcesFile(servers []string) (string, error) { return chronySourcesFileAuth(servers, nil) }

// chronySourcesFileAuth is the same with each server's options (auth, by server address) on its line.
func chronySourcesFileAuth(servers []string, auth map[string]string) (string, error) {
	seen := map[string]bool{}
	var lines []string
	for _, s := range servers {
		l, err := chronyServerLine(s)
		if err != nil {
			return "", err
		}
		if n, err := NormalizeServer(s); err == nil {
			l += auth[n]
		}
		if !seen[l] {
			seen[l] = true
			lines = append(lines, l)
		}
	}
	sort.Strings(lines)
	return chronyHeader + strings.Join(lines, "\n") + "\n", nil
}

// writeIfChanged writes the file atomically unless it already has this content; it says whether it changed.
func writeIfChanged(dir, name, content string) (bool, error) {
	path := dir + "/" + name
	if old, err := os.ReadFile(path); err == nil && string(old) == content {
		return false, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return false, err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return false, err
	}
	return true, nil
}

// ── The manager ──────────────────────────────────────────────────────────────

// ChronyState is what chrony says about itself (chronyc tracking).
type ChronyState struct {
	Running   bool         `json:"running"`
	Synced    bool         `json:"synced"`
	Stratum   int          `json:"stratum"`
	Ref       string       `json:"ref,omitempty"`      // the server it is synchronised to, or its reference ID
	OffsetMS  float64      `json:"offset_ms"`          // the system clock's offset from the time chrony believes
	RootDelay float64      `json:"root_delay_ms"`      // ms
	RootDisp  float64      `json:"root_dispersion_ms"` // ms
	Leap      string       `json:"leap,omitempty"`     // Normal, Insert second, Delete second, Not synchronised
	Err       string       `json:"error,omitempty"`    // why it could not be read
	At        int64        `json:"at,omitempty"`       // unix seconds of the reading
	Sources   []ChronySrc  `json:"sources"`            // the sources chrony has
	Auth      []ChronyAuth `json:"auth,omitempty"`     // what chrony says about the authentication of its sources (chronyc authdata)
}

// ChronySrc is one source chrony has: State is chronyc's mark (* selected, + combined, - not combined, ? unreachable,
// x falseticker, ~ too variable).
type ChronySrc struct {
	Name  string `json:"name"`
	Alias string `json:"alias,omitempty"` // the name the source was configured with ("time.google.com"), when Name is its address
	State string `json:"state"`
	Reach int    `json:"reach"` // how many of its last 8 polls were answered
}

// stateOf is chrony's mark for a server written as in the configuration ("10.0.0.1", "10.0.0.1:1123", "[::1]:123",
// "ntp.example.com"), or "" when chrony does not have it.
func (s ChronyState) StateOf(addr string) string {
	host := addr
	if h, _, err := net.SplitHostPort(addr); err == nil {
		host = h
	} else if strings.HasPrefix(addr, "[") && strings.HasSuffix(addr, "]") {
		host = addr[1 : len(addr)-1]
	}
	for _, c := range s.Sources {
		if strings.EqualFold(c.Name, host) || (c.Alias != "" && strings.EqualFold(c.Alias, host)) {
			return c.State
		}
	}
	return ""
}

type ChronyMgr struct {
	Mu       sync.Mutex              `json:"-"`
	last     []string                // the servers last written (sorted lines)
	Pending  bool                    `json:"-"` // the file was written but chrony has not yet taken it
	reading  ChronyState             // the last chronyc tracking reading (State)
	aliasKey string                  // the addresses of the sources the aliases were read for
	aliasAt  time.Time               // when
	aliases  []string                // the configured name of each source, in the order of the numeric list (nil: not known)
	confBody string                  // the client file as last written, "" before the first look
	offLimit int                     // how far the clock may be off and still serve, ms (0: no limit)
	offOver  bool                    // the clock is beyond that now
	muted    bool                    // no server is in service: chrony is told to answer nobody
	auth     map[string]string       // per-server options (" nts", " key 7") by server address
	allowed  bool                    // the allow rules were put into the running chrony at least once
	KeyFile  string                  `json:"-"` // where the port and rate limit chrony runs with are remembered ("": not kept)
	seen     map[string]chronyClient // chrony's totals per client at the last look (nil before the first)
	Warned   map[string]time.Time    `json:"-"`
}

var Chrony = &ChronyMgr{Warned: map[string]time.Time{}}

// warnEvery logs a message once a minute at most for a key.
func (m *ChronyMgr) warnEvery(key, msg string) {
	m.Mu.Lock()
	t := m.Warned[key]
	if time.Since(t) < time.Minute {
		m.Mu.Unlock()
		return
	}
	m.Warned[key] = time.Now()
	m.Mu.Unlock()
	Warnf("%s", msg)
}

// applySources makes chrony use exactly these servers.  An empty list changes nothing unless empty is set (no server
// is defined at all, or every one is paused): with servers defined but none passing, chrony keeps the ones it has.
func (m *ChronyMgr) applySources(servers []string, empty bool) error {
	if len(servers) == 0 && !empty {
		return nil
	}
	m.Mu.Lock()
	auth := m.auth
	m.Mu.Unlock()
	if len(auth) > 0 && !m.authApplied() {
		// the keys or NTS settings are not in the running chrony yet (a restart is due): a server that is to be
		// authenticated stays out rather than being used without it
		var plain []string
		for _, s := range servers {
			if n, err := NormalizeServer(s); err == nil {
				if _, need := auth[n]; need {
					continue
				}
			}
			plain = append(plain, s)
		}
		if len(plain) == 0 && len(servers) > 0 {
			return nil
		}
		servers = plain
	}
	body, err := chronySourcesFileAuth(servers, auth)
	if err != nil {
		return err
	}
	changed, err := writeIfChanged(ChronySourceDir, "ntpdir.sources", body)
	if err != nil {
		return fmt.Errorf("chrony sources: %w", err)
	}
	m.Mu.Lock()
	if changed {
		m.Pending = true
	}
	need := m.Pending
	m.Mu.Unlock()
	if !need {
		return nil
	}
	if out, err := Chronyc("reload", "sources"); err != nil {
		return fmt.Errorf("chrony sources: %w", err)
	} else if !strings.Contains(string(out), "200 OK") && len(bytes.TrimSpace(out)) > 0 {
		return fmt.Errorf("chrony sources: %s", firstLine(strings.TrimSpace(string(out))))
	}
	m.Mu.Lock()
	m.Pending = false
	m.last = append(m.last[:0], strings.Split(strings.TrimSpace(body), "\n")[1:]...)
	m.Mu.Unlock()
	Infof("chrony: sources now %s", strings.Join(serverNames(body), ", "))
	return nil
}

func serverNames(body string) []string {
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "server" {
			out = append(out, f[1])
		}
	}
	return out
}

// chronyConfBody is the file for chrony's confdir: the port, who may ask and how often.
func chronyConfBody(d NTPConfig) (string, error) { return chronyConfBodyMuted(d, false) }

// chronyConfBodyMuted is the file with no keys, NTS or leap-second settings written out (tests, and chrony before the
// files for them exist); chronyConfBodyAuth adds them.
func chronyConfBodyMuted(d NTPConfig, muted bool) (string, error) {
	return chronyConfBodyAuth(d, muted, authFiles{})
}

// chronyConfBodyAuth is the file; muted leaves out every allow line, so chrony answers nobody, also after a restart.
func chronyConfBodyAuth(d NTPConfig, muted bool, af authFiles) (string, error) {
	var b strings.Builder
	b.WriteString(chronyHeader)
	port := d.ListenPort
	if port == 0 {
		port = 123
	}
	fmt.Fprintf(&b, "port %d\n", port)
	if !muted {
		b.WriteString("allow 127.0.0.0/8\nallow ::1\n")
		if len(d.AllowedClients) == 0 {
			b.WriteString("allow all\n")
		} else {
			nets, err := parseClientNets(d.AllowedClients)
			if err != nil {
				return "", err
			}
			for _, n := range nets {
				fmt.Fprintf(&b, "allow %s\n", n.String())
			}
		}
		// blocked clients come after every allow, and `deny all` also drops any more specific allow inside the block
		blocked, err := blockedNets(d.BlockedClients)
		if err != nil {
			return "", err
		}
		for _, n := range blocked {
			fmt.Fprintf(&b, "deny all %s\n", n.String())
		}
	}
	if d.ClientRate > 0 {
		interval := int(math.Round(-math.Log2(float64(d.ClientRate))))
		if interval < -19 {
			interval = -19
		}
		if interval > 12 {
			interval = 12
		}
		burst := int(EffectiveBurst(d.ClientRate, d.ClientBurst))
		if burst < 1 {
			burst = 1
		}
		if burst > 255 {
			burst = 255
		}
		leak := 4 // a limited client mostly gets nothing
		if d.ClientAction == actKoD {
			leak = 2 // and more often a kiss-o'-death RATE, which tells it to slow down
		}
		fmt.Fprintf(&b, "ratelimit interval %d burst %d leak %d\n", interval, burst, leak)
	}
	b.WriteString(authConf(d, af))
	return b.String(), nil
}

// restartKey is the part of the client file that chrony can only read at start: the port, the rate limit, the keys, NTS and
// the leap-second settings.
func restartKey(body string) string {
	var k []string
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, "port ") || strings.HasPrefix(l, "ratelimit ") || strings.HasPrefix(l, "keyfile ") ||
			strings.HasPrefix(l, "ntsserver") || strings.HasPrefix(l, "leapsec") || strings.HasPrefix(l, "smoothtime ") ||
			strings.HasPrefix(l, "# authsum ") {
			k = append(k, l)
		}
	}
	return strings.Join(k, "\n")
}

// allowLive puts the allow rules into the running chrony: who may ask can change without a restart.
func allowLive(d NTPConfig) error { return allowLiveMuted(d, false) }

func allowLiveMuted(d NTPConfig, muted bool) error {
	if _, err := Chronyc("deny", "all"); err != nil { // forgets every earlier rule, whatever its family
		return err
	}
	if muted {
		return nil
	}
	rules := []string{"127.0.0.0/8", "::1"}
	if len(d.AllowedClients) == 0 {
		rules = append(rules, "")
	} else {
		nets, err := parseClientNets(d.AllowedClients)
		if err != nil {
			return err
		}
		for _, n := range nets {
			rules = append(rules, n.String())
		}
	}
	for _, r := range rules {
		args := []string{"allow", "all"}
		if r != "" {
			args = append(args, r)
		}
		if _, err := Chronyc(args...); err != nil {
			return err
		}
	}
	blocked, err := blockedNets(d.BlockedClients)
	if err != nil {
		return err
	}
	for _, n := range blocked {
		if _, err := Chronyc("deny", "all", n.String()); err != nil {
			return err
		}
	}
	return nil
}

// defaultRestartKey is what chrony runs with when it has read no file of ours.
const defaultRestartKey = "port 123"

// appliedKey is the port and rate limit the running chrony was started with, as far as ntpdir knows.
func (m *ChronyMgr) appliedKey() string {
	m.Mu.Lock()
	f := m.KeyFile
	m.Mu.Unlock()
	if f != "" {
		if b, err := os.ReadFile(f); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return defaultRestartKey
}

// setAuth gives the per-server options chrony's source lines carry (" nts", " key 7"), by server address.
func (m *ChronyMgr) setAuth(auth map[string]string) {
	m.Mu.Lock()
	m.auth = auth
	m.Mu.Unlock()
}

// authApplied says the running chrony has the keys and NTS settings the client file now holds (the "# authsum" line of the
// file equals the one it was started with).
func (m *ChronyMgr) authApplied() bool {
	m.Mu.Lock()
	body := m.confBody
	m.Mu.Unlock()
	return authSumOf(body) == authSumOf(m.appliedKey())
}

// answering says whether chrony is meant to answer clients as far as ntpdir's own settings go: it has been given its allow
// rules and has not been told to answer nobody.  (Whether it runs and keeps time is chronyServingFn's question.)
func (m *ChronyMgr) Answering() bool {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	return m.allowed && !m.muted
}

func (m *ChronyMgr) allowedOK() bool {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	return m.allowed
}

// markApplied records that chrony was (re)started with the settings now in the file.
func (m *ChronyMgr) MarkApplied() {
	m.Mu.Lock()
	f, body := m.KeyFile, m.confBody
	m.Mu.Unlock()
	if f != "" {
		_ = os.WriteFile(f, []byte(restartKey(body)+"\n"), 0o600)
	}
}

// needsRestart says the file holds a port or rate limit that the running chrony does not have yet.
func (m *ChronyMgr) NeedsRestart() bool {
	m.Mu.Lock()
	body := m.confBody
	m.Mu.Unlock()
	return body != "" && restartKey(body) != m.appliedKey()
}

// applyClients writes chrony's client file and puts a new allow list into the running chrony.  It never restarts
// chrony: the port and the rate limit are read only at start, so a change of either is left for the rolling restart
// (chronyroll.go), which takes the nodes one at a time and out of service while chrony starts.
func (m *ChronyMgr) ApplyClients(d NTPConfig) error {
	m.Mu.Lock()
	muted := m.muted
	m.Mu.Unlock()
	af, warns := prepareAuth(d)
	for i, w := range warns {
		m.warnEvery(fmt.Sprintf("auth%d", i), "chrony: "+w)
	}
	if d.LeapTZ != "" && !leapTZExists(d.LeapTZ) {
		m.warnEvery("leaptz", "chrony: the leap-second table "+d.LeapTZ+" is not in "+zoneinfoDir+" on this node (install tzdata), so it is left out")
	}
	body, err := chronyConfBodyAuth(d, muted, af)
	if err != nil {
		return err
	}
	changed, err := writeIfChanged(ChronyConfDir, "ntpdir.conf", body)
	if err != nil {
		return fmt.Errorf("chrony clients: %w", err)
	}
	m.Mu.Lock()
	m.confBody = body
	first := !m.allowed
	m.Mu.Unlock()
	if !changed && !first {
		return nil
	}
	if err := allowLiveMuted(d, muted); err != nil {
		// chrony is not running: it reads the file when it starts
		m.warnEvery("allow", "chrony: could not apply the allowed clients now ("+err.Error()+"); chrony reads them when it starts")
		return nil
	}
	m.Mu.Lock()
	m.allowed = true
	m.Mu.Unlock()
	if changed {
		Infof("chrony: allowed clients applied without a restart")
	}
	return nil
}

// setServing says whether any server is in service.  With none, chrony is told to answer nobody (the gateway is red: clients
// are not to get a time from a source that is gone), and the allowed clients come back as soon as one is.  Reports a change.
func (m *ChronyMgr) setServing(serve bool, d NTPConfig) bool {
	m.Mu.Lock()
	if m.muted == !serve {
		m.Mu.Unlock()
		return false
	}
	m.muted = !serve
	m.Mu.Unlock()
	if serve {
		Infof("chrony: a server is in service again; answering clients")
	} else {
		Warnf("chrony: no server is in service; not answering clients until one is")
	}
	_ = m.ApplyClients(d)
	return true
}

// ── Reading chrony ───────────────────────────────────────────────────────────

func csvFields(line string) []string { return strings.Split(strings.TrimSpace(line), ",") }

func atof(s string) float64 { f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64); return f }

// parseTracking reads `chronyc -c tracking`.
func parseTracking(out []byte) (ChronyState, error) {
	f := csvFields(firstLine(string(out)))
	if len(f) < 14 {
		return ChronyState{}, errors.New("unexpected answer from chronyc tracking")
	}
	st := ChronyState{Running: true, Leap: f[13], At: time.Now().Unix()}
	st.Stratum, _ = strconv.Atoi(f[2])
	st.Ref = f[1]
	if st.Ref == "" {
		st.Ref = f[0]
	}
	st.OffsetMS = atof(f[4]) * 1000
	st.RootDelay = atof(f[10]) * 1000
	st.RootDisp = atof(f[11]) * 1000
	st.Synced = f[13] != "Not synchronised" && st.Stratum > 0 && st.Stratum < 16
	return st, nil
}

// chronySource is one line of `chronyc -n -c sources`.
type chronySource struct {
	Mode  string // ^ server, = peer, # local clock
	State string // * selected, + combined, - not combined, ? unreachable, x falseticker, ~ too variable
	Name  string
	Reach int // octal reachability register as a number of recent good replies (0-8)
}

func parseSources(out []byte) []chronySource {
	var res []chronySource
	for _, l := range strings.Split(string(out), "\n") {
		f := csvFields(l)
		if len(f) < 7 || len(f[0]) != 1 {
			continue
		}
		reach, _ := strconv.ParseUint(f[5], 8, 16)
		n := 0
		for r := reach; r > 0; r >>= 1 {
			n += int(r & 1)
		}
		res = append(res, chronySource{Mode: f[0], State: f[1], Name: f[2], Reach: n})
	}
	return res
}

// readState asks chrony how it is doing and remembers the answer.  Tracking and the sources come from one chronyc
// run (`-m` takes several commands; `sources -n` keeps the sources numeric as before, while tracking still shows
// the reference by name): the daemon looks every two seconds, and each run is a fork and an exec.  Should the
// combined run fail, the two are asked for one at a time as they used to be, so a chrony that answers one and not
// the other is read as before.
func (m *ChronyMgr) ReadState() ChronyState {
	out, err := Chronyc("-c", "-m", "tracking", "sources -n")
	var so []byte
	haveSources := err == nil
	if haveSources {
		so = out
	} else {
		out, err = Chronyc("-c", "tracking")
	}
	st := ChronyState{}
	if err == nil {
		st, err = parseTracking(out)
	}
	if err != nil {
		st = ChronyState{Err: err.Error(), At: time.Now().Unix()}
	} else {
		if !haveSources {
			so, err = Chronyc("-n", "-c", "sources")
			haveSources = err == nil
		}
		if haveSources {
			srcs := parseSources(so)
			names := m.sourceNames(srcs)
			for i, s := range srcs {
				cs := ChronySrc{Name: s.Name, State: s.State, Reach: s.Reach}
				if names != nil && names[i] != s.Name {
					cs.Alias = names[i]
				}
				st.Sources = append(st.Sources, cs)
			}
		}
		m.Mu.Lock()
		wantAuth := len(m.auth) > 0
		m.Mu.Unlock()
		if wantAuth { // only when a server is set to be authenticated
			if ao, err := Chronyc("-n", "-c", "authdata"); err == nil {
				st.Auth = parseAuthdata(ao)
			}
		}
	}
	m.Mu.Lock()
	m.reading = st
	m.Mu.Unlock()
	return st
}

// sourceNames gives, for each source of the numeric list, the name it was configured with (chronyc -N: "time.google.com"
// where the numeric list has 216.239.35.8), so a server written as a host name can be found in chrony's list.  It
// is asked again only when the list of addresses changes or once a minute, not at every look; nil when this chrony
// cannot say (before 4.0) or the two lists do not line up.
func (m *ChronyMgr) sourceNames(srcs []chronySource) []string {
	ips := make([]string, len(srcs))
	for i, s := range srcs {
		ips[i] = s.Name
	}
	key := strings.Join(ips, ",")
	m.Mu.Lock()
	if key == m.aliasKey && time.Since(m.aliasAt) < time.Minute {
		a := m.aliases
		m.Mu.Unlock()
		return a
	}
	m.Mu.Unlock()
	var names []string
	if out, err := Chronyc("-c", "-N", "sources"); err == nil {
		if ns := parseSources(out); len(ns) == len(srcs) {
			names = make([]string, len(ns))
			for i := range ns {
				if ns[i].Mode != srcs[i].Mode {
					names = nil
					break
				}
				names[i] = ns[i].Name
			}
		}
	}
	m.Mu.Lock()
	m.aliasKey, m.aliasAt, m.aliases = key, time.Now(), names
	m.Mu.Unlock()
	return names
}

// State is the last reading.
func (m *ChronyMgr) State() ChronyState {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	return m.reading
}

// chronyServing says whether chrony is up and keeping time (replaceable in tests): it answers clients while it is.
var ChronyServingFn = func() bool { s := Chrony.State(); return s.Running && s.Synced && !Chrony.TooFar(s) }

// setOffsetLimit sets how far the clock may be off (ms; 0 = no limit) and still serve.
func (m *ChronyMgr) setOffsetLimit(ms int) {
	m.Mu.Lock()
	m.offLimit = ms
	m.Mu.Unlock()
}

// tooFar says whether the clock is further from what chrony measures than the limit.  Once over, it takes a reading
// within 80% of the limit to be trusted again, so a clock at the edge does not flap.
func (m *ChronyMgr) TooFar(s ChronyState) bool {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	if m.offLimit <= 0 || !s.Running || !s.Synced {
		m.offOver = false
		return false
	}
	off := math.Abs(s.OffsetMS)
	if m.offOver {
		m.offOver = off > 0.8*float64(m.offLimit)
	} else {
		m.offOver = off > float64(m.offLimit)
	}
	return m.offOver
}

// ServerStats is chrony's own count of the NTP packets it has handled.
type ServerStats struct {
	Received uint64 `json:"received"`
	Dropped  uint64 `json:"dropped"`
	Err      string `json:"error,omitempty"`
}

func ReadServerStats() ServerStats {
	out, err := Chronyc("-c", "serverstats")
	if err != nil {
		return ServerStats{Err: err.Error()}
	}
	f := csvFields(firstLine(string(out)))
	if len(f) < 2 {
		return ServerStats{Err: "unexpected answer from chronyc serverstats"}
	}
	r, _ := strconv.ParseUint(f[0], 10, 64)
	d, _ := strconv.ParseUint(f[1], 10, 64)
	return ServerStats{Received: r, Dropped: d}
}

// chronyClient is one line of `chronyc -c clients`: a client chrony has answered, with its totals since chrony started.
type chronyClient struct {
	Addr    string
	Packets uint64
	Drops   uint64
}

func parseClients(out []byte) []chronyClient {
	var res []chronyClient
	for _, l := range strings.Split(string(out), "\n") {
		f := csvFields(l)
		if len(f) < 3 || f[0] == "" || strings.EqualFold(f[0], "Hostname") {
			continue
		}
		p, e1 := strconv.ParseUint(f[1], 10, 64)
		d, e2 := strconv.ParseUint(f[2], 10, 64)
		if e1 != nil || e2 != nil {
			continue
		}
		res = append(res, chronyClient{Addr: f[0], Packets: p, Drops: d})
	}
	return res
}

func readClients() ([]chronyClient, error) {
	out, err := Chronyc("-n", "-c", "clients")
	if err != nil {
		return nil, err
	}
	return parseClients(out), nil
}

// qsServerName is what the statistics call the thing that answered: this node, by its host name (chrony answers on every
// node, so the name is what tells the nodes apart in Top servers, and the cluster view adds up the same name).  A node
// with no host name falls back to "chrony".
func qsServerName() string {
	if h := strings.TrimSpace(HostCurrent()); h != "" {
		return h
	}
	return "chrony"
}

// sampleClients folds what chrony reports per client into the statistics: the requests each client has made since the
// last look.  The first look only learns the totals (chrony has been counting since before ntpdir started).
func (m *ChronyMgr) sampleClients(rec *QStats) {
	cl, err := readClients()
	if err != nil {
		return
	}
	m.Mu.Lock()
	first := m.seen == nil
	prev := m.seen
	m.seen = make(map[string]chronyClient, len(cl))
	for _, c := range cl {
		m.seen[c.Addr] = c
	}
	m.Mu.Unlock()
	if first {
		return
	}
	node := qsServerName()
	for _, c := range cl {
		ip, err := netip.ParseAddr(c.Addr)
		if err != nil {
			continue
		}
		if ip.Unmap().IsLoopback() {
			continue // the node's own self-check and chronyc asks: not a client, and not counted in the statistics
		}
		dp, dd := c.Packets, c.Drops
		if p, ok := prev[c.Addr]; ok {
			if c.Packets >= p.Packets {
				dp -= p.Packets
			}
			if c.Drops >= p.Drops {
				dd -= p.Drops
			}
		}
		if dd > dp {
			dd = dp
		}
		rec.RecordN(ip.Unmap(), node, 0, OutAnswered, clampCount(dp-dd))
		rec.RecordN(ip.Unmap(), node, 0, outRefused, clampCount(dd))
	}
}

// clampCount turns a 64-bit counter delta into the 32-bit count RecordN takes, capped at 1<<30 so one poll can never
// wrap or flood the statistics.
func clampCount(v uint64) uint32 {
	const maxCount = 1 << 30
	if v > maxCount {
		return maxCount
	}
	return uint32(v)
}

// coversThisNode says whether the network holds the loopback addresses the node asks itself from (its self-check, and the
// chronyc commands).  Blocking those would make the node think its own NTP service is dead and pause itself.
func coversThisNode(n netip.Prefix) bool {
	return n.Contains(netip.MustParseAddr("127.0.0.1")) || n.Contains(netip.MustParseAddr("::1"))
}

var blockWarned sync.Map

// blockedNets are the blocked_clients as networks, without any that covers this node itself: the settings refuse such an
// entry, but one that got in some other way (an older version, a settings file written by hand) must not take the node's own
// self-check down with it, so it is left out of what chrony is told, with one warning in the log.
func blockedNets(list []string) ([]netip.Prefix, error) {
	nets, err := parseClientNets(list)
	if err != nil {
		return nil, err
	}
	out := nets[:0:0]
	for _, n := range nets {
		if coversThisNode(n) {
			if _, seen := blockWarned.LoadOrStore(n.String(), true); !seen {
				Warnf("ntp: blocked_clients entry %s covers this node itself (loopback) and is ignored; remove it in Configure ▸ Settings", n)
			}
			continue
		}
		out = append(out, n)
	}
	return out, nil
}
