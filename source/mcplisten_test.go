package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"ntpdir/internal/core"
	"ntpdir/internal/mcp"
	"ntpdir/internal/web"
)

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// a node with one gateway on 127.0.0.2 and an anycast address 127.0.0.3, and the MCP endpoint started
func newMCPListenNode(t *testing.T, port int, webListen string) (*core.Supervisor, func() core.MCPListenState) {
	t.Helper()
	dir := t.TempDir()
	dc := core.NewDaemonConfig()
	dc.Cluster.Enabled = false
	mg, err := NewMgmt(filepath.Join(dir, "ntpdir.conf"), filepath.Join(dir, "state"), dc)
	if err != nil {
		t.Fatal(err)
	}
	sup := core.NewSupervisor(context.Background(), core.NewDaemonConfig())
	run := core.NewDaemonConfig()
	g := core.NewGatewayGroup()
	g.VIP4, g.ExtraVIPs = "127.0.0.2/8", []string{"127.0.0.3"}
	pig := core.NewGatewayGroup()
	pig.GroupID, pig.Piggyback, pig.DNSDirVIPs = 101, true, []string{"127.0.0.4"}
	run.Groups = []core.GroupConfig{g, pig}
	run.NTP.MCPACL = []string{"127.0.0.1"}
	run.NTP.MCPPort = port
	run.Web.Listen = webListen
	sup.Mu.Lock()
	sup.Dc = run
	sup.Mu.Unlock()
	st := NewStatusServer("", sup)
	st.mg = mg
	ws := web.NewWebServer(mg, st, &fakeAuth{})
	me := mcp.NewMCPEndpoint(ws)
	me.Start()
	t.Cleanup(me.Stop)
	return sup, core.GetMCPListenState
}

func TestMCPListensOnGatewayAddresses(t *testing.T) {
	port := freePort(t)
	_, state := newMCPListenNode(t, port, "127.0.0.1:1")
	st := state()
	if st.Port != port || strings.Join(st.Listening, ",") != "127.0.0.2,127.0.0.3" || len(st.Failed) != 0 {
		t.Fatalf("state %+v: want the VIP and the anycast address, not the piggyback gateway's address", st)
	}
	cl := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	for _, a := range []string{"127.0.0.2", "127.0.0.3"} {
		base := "https://" + net.JoinHostPort(a, strconv.Itoa(port))
		res, err := cl.Post(base+"/mcp", "application/json", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.Contains(string(b), `"serverInfo"`) {
			t.Fatalf("%s/mcp: %d %s", base, res.StatusCode, b)
		}
		// the console too, by default; the API there still needs a sign-in (websessions_test.go has gateway_gui off)
		for p, want := range map[string]int{"/": 200, "/api/session": 401} {
			res, err := cl.Get(base + p)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != want {
				t.Fatalf("%s%s: %d, want %d", base, p, res.StatusCode, want)
			}
		}
	}
	if c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.4", strconv.Itoa(port)), time.Second); err == nil {
		c.Close()
		t.Fatal("listening on the piggyback gateway's (dnsdir's) address")
	}
}

func TestMCPListenerFollowsConfigAndPause(t *testing.T) {
	port := freePort(t)
	sup, state := newMCPListenNode(t, port, "127.0.0.1:1")
	nu := *sup.Config()
	nu.Groups = append([]core.GroupConfig(nil), nu.Groups...)
	nu.Groups[0].Paused = true
	sup.Mu.Lock()
	sup.Dc = &nu
	sup.Mu.Unlock()
	time.Sleep(4 * time.Second) // one round
	if st := state(); len(st.Listening) != 0 {
		t.Fatalf("a gateway paused here still has listeners: %+v", st)
	}
}

func TestMCPListenerSamePortAsGUI(t *testing.T) {
	port := freePort(t)
	_, state := newMCPListenNode(t, port, "127.0.0.1:"+strconv.Itoa(port))
	st := state()
	if len(st.Listening) != 0 || !strings.Contains(st.Failed["all"], "web GUI uses port") {
		t.Fatalf("state %+v: want one failure naming the GUI's port", st)
	}
}

func TestMCPPortValidation(t *testing.T) {
	for _, c := range []struct {
		port   int
		listen string
		bad    bool
	}{{0, ":443", false}, {8443, ":12380", false}, {-1, ":12380", true}, {70000, ":12380", true}, {12380, ":12380", true}} {
		dc := core.NewDaemonConfig()
		dc.NTP.MCPPort, dc.Web.Listen = c.port, c.listen
		if err := dc.Validate(); (err != nil) != c.bad {
			t.Errorf("mcp_port %d with web.listen %s: %v", c.port, c.listen, err)
		}
	}
}
