package main

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"ntpdir/internal/core"
	"ntpdir/internal/web"
)

// The GUI listening on every address answers on the node's own address and refuses a gateway address (here 127.0.0.2).
func TestGUIRefusesGatewayAddress(t *testing.T) {
	if !core.PamAvailable {
		t.Skip("the GUI needs PAM (cgo)")
	}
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
	g.VIP4 = "127.0.0.2/8"
	run.Groups = []core.GroupConfig{g}
	sup.Mu.Lock()
	sup.Dc = run
	sup.Mu.Unlock()
	st := NewStatusServer("", sup)
	st.mg = mg
	ws := web.NewWebServer(mg, st, &fakeAuth{})
	port := freePort(t)
	wc := dc.Web
	wc.Listen = ":" + strconv.Itoa(port)
	ws.Apply(wc)
	t.Cleanup(ws.Stop)
	cl := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	var res *http.Response
	for i := 0; i < 50; i++ { // the server starts in the background
		if res, err = cl.Get("https://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + "/"); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("the node's own address: %v", err)
	}
	res.Body.Close()
	if _, err := cl.Get("https://" + net.JoinHostPort("127.0.0.2", strconv.Itoa(port)) + "/"); err == nil {
		t.Fatal("the GUI answered on a gateway address")
	}
}
