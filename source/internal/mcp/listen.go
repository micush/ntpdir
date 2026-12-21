package mcp

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strconv"
	"sync"
	"syscall"
	"time"

	"ntpdir/internal/core"
)

// The MCP listeners on the gateway addresses (see core/mcplisten.go for what they are and why NTP never depends on them).

// IP_FREEBIND and IPV6_FREEBIND are missing from package syscall; the same on every Linux architecture.
const (
	soIPFreebind   = 15
	soIPv6Freebind = 78
)

// failAll is the key of a failure that stops every listener (the certificate, or the GUI on the same port).
var failAll = netip.Addr{}

type gwListener struct {
	srv *http.Server
	ln  net.Listener
}

// gatewayListeners keeps one listener per gateway address.
type gatewayListeners struct {
	me     *mcpEndpoint
	mu     sync.Mutex
	port   int
	ls     map[netip.Addr]*gwListener
	failed map[netip.Addr]string // an address that could not be bound, with the reason (logged once)
	cancel context.CancelFunc
}

// Start opens the listeners on the gateway addresses and keeps them in step with the configuration until Stop.
func (me *mcpEndpoint) Start() {
	g := &me.gl
	g.me = me
	ctx, cancel := context.WithCancel(context.Background())
	g.mu.Lock()
	g.ls, g.failed, g.cancel = map[netip.Addr]*gwListener{}, map[netip.Addr]string{}, cancel
	g.mu.Unlock()
	g.Reconcile()
	go func() {
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				g.Reconcile()
			}
		}
	}()
}

// Stop closes every listener on the gateway addresses.
func (me *mcpEndpoint) Stop() {
	g := &me.gl
	g.mu.Lock()
	if g.cancel != nil {
		g.cancel()
		g.cancel = nil
	}
	g.closeAllLocked()
	g.failed = map[netip.Addr]string{}
	g.publishLocked()
	g.mu.Unlock()
}

// Reconcile makes the listeners match the configuration now (Start does it every few seconds).
func (me *mcpEndpoint) Reconcile() { me.gl.Reconcile() }

func (g *gatewayListeners) closeAllLocked() {
	for a, l := range g.ls {
		l.srv.Close()
		delete(g.ls, a)
	}
}

func (g *gatewayListeners) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", g.me.handleMCP)
	gui := g.me.w.Handler()
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			if p := g.me.w.Policy.Load(); p != nil && p.GatewayGUIOn() {
				gui.ServeHTTP(rw, r)
				return
			}
		}
		mux.ServeHTTP(rw, r)
	})
}

// GatewayHandler serves a gateway address: /mcp always, and the GUI too unless web.gateway_gui is false, so the console is
// at https://VIP/ (and the anycast addresses) on whichever node answers them; the sign-in holds on every node.
func (me *mcpEndpoint) GatewayHandler() http.Handler {
	me.gl.me = me
	return me.gl.handler()
}

func freebindControl(network, address string, c syscall.RawConn) error {
	var serr error
	err := c.Control(func(fd uintptr) {
		if network == "tcp6" {
			serr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IPV6, soIPv6Freebind, 1)
		} else {
			serr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, soIPFreebind, 1)
		}
	})
	if err != nil {
		return err
	}
	return serr
}

// failAllLocked stops every listener for one reason (logged once).
func (g *gatewayListeners) failAllLocked(why string) {
	if g.failed[failAll] != why {
		core.Errorf("mcp: not listening on the gateway addresses: %s (NTP is not affected)", why)
	}
	g.closeAllLocked()
	g.failed = map[netip.Addr]string{failAll: why}
	g.publishLocked()
}

// Reconcile makes the listeners match the configuration.
func (g *gatewayListeners) Reconcile() {
	dc := g.me.w.Status.Sup().Config()
	if dc == nil {
		return
	}
	port := dc.NTP.McpPort()
	want := core.GatewayAddrs(dc, true)
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cancel == nil {
		return // stopped
	}
	if port != g.port {
		g.closeAllLocked()
		g.failed = map[netip.Addr]string{}
		g.port = port
	}
	// the GUI on the same port holds it on every address: say so once rather than one bind error per address
	if _, wp, err := net.SplitHostPort(dc.Web.Listen); err == nil && wp == strconv.Itoa(port) {
		g.failAllLocked("the web GUI uses port " + wp + " (web.listen); set ntp.mcp_port to another port")
		return
	}
	if err := g.me.w.Mg.Certs().Ensure(); err != nil {
		g.failAllLocked("TLS certificate: " + err.Error())
		return
	}
	delete(g.failed, failAll)
	wanted := map[netip.Addr]bool{}
	for _, a := range want {
		wanted[a] = true
	}
	for a, l := range g.ls {
		if !wanted[a] {
			l.srv.Close()
			delete(g.ls, a)
			core.Infof("mcp: stopped listening on %s", net.JoinHostPort(a.String(), strconv.Itoa(g.port)))
		}
	}
	for a := range g.failed {
		if !wanted[a] {
			delete(g.failed, a)
		}
	}
	for _, a := range want {
		if g.ls[a] != nil {
			continue
		}
		l, err := g.listen(a)
		if err != nil {
			if g.failed[a] != err.Error() {
				core.Errorf("mcp: cannot listen on %s: %v (NTP is not affected)", net.JoinHostPort(a.String(), strconv.Itoa(g.port)), err)
			}
			g.failed[a] = err.Error()
			continue
		}
		delete(g.failed, a)
		g.ls[a] = l
		core.Infof("mcp: listening on https://%s/mcp", net.JoinHostPort(a.String(), strconv.Itoa(g.port)))
	}
	g.publishLocked()
}

// publishLocked records what the listeners are doing, for GET /api/mcp/listeners.
func (g *gatewayListeners) publishLocked() {
	st := core.MCPListenState{Port: g.port, Listening: []string{}}
	if st.Port == 0 {
		st.Port = core.DefaultMCPPort
	}
	for a := range g.ls {
		st.Listening = append(st.Listening, a.String())
	}
	sort.Slice(st.Listening, func(i, j int) bool {
		return netip.MustParseAddr(st.Listening[i]).Less(netip.MustParseAddr(st.Listening[j]))
	})
	for a, why := range g.failed {
		if st.Failed == nil {
			st.Failed = map[string]string{}
		}
		k := "all"
		if a.IsValid() {
			k = a.String()
		}
		st.Failed[k] = why
	}
	core.SetMCPListenState(st)
}

func (g *gatewayListeners) listen(a netip.Addr) (*gwListener, error) {
	network := "tcp4"
	if a.Is6() {
		network = "tcp6"
	}
	lc := net.ListenConfig{Control: freebindControl}
	ln, err := lc.Listen(context.Background(), network, net.JoinHostPort(a.String(), strconv.Itoa(g.port)))
	if err != nil {
		return nil, err
	}
	srv := &http.Server{
		Handler: g.handler(),
		TLSConfig: &tls.Config{
			GetCertificate: g.me.w.Mg.Certs().GetCertificate,
			MinVersion:     tls.VersionTLS12,
			NextProtos:     []string{"h2", "http/1.1"},
		},
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	go func() {
		if err := srv.ServeTLS(ln, "", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			core.Errorf("mcp: listener on %s stopped: %v", ln.Addr(), err)
			g.mu.Lock()
			if g.ls[a] != nil && g.ls[a].srv == srv {
				delete(g.ls, a) // the next round binds it again
				g.publishLocked()
			}
			g.mu.Unlock()
		}
	}()
	return &gwListener{srv: srv, ln: ln}, nil
}
