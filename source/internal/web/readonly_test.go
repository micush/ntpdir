package web

import (
	"encoding/json"
	"strings"
	"testing"

	"ntpdir/internal/core"
)

func TestRedactSecrets(t *testing.T) {
	in := map[string]any{"a": map[string]any{"key": "abc", "password": "pw", "name": "n", "list": []any{map[string]any{"secret": "s", "key": ""}}}}
	out := redactSecrets(in)
	b, _ := json.Marshal(out)
	if strings.Contains(string(b), "abc") || strings.Contains(string(b), `"pw"`) || !strings.Contains(string(b), `"name":"n"`) || !strings.Contains(string(b), `"secret":"(hidden)"`) {
		t.Fatalf("redacted: %s", b)
	}
	if in["a"].(map[string]any)["key"] != "abc" {
		t.Fatal("the input was changed")
	}
}

func TestRedactRoutingTakesSecretsOutOfTheApplyText(t *testing.T) {
	st := core.BGPStatus{Config: core.BGPConfig{ASN: 64512, Neighbors: []core.BGPNeighbor{{Peer: "192.0.2.1", RemoteAS: 64500, Password: "bgp-sekrit-1"}}},
		Applied: core.BGPApplied{OK: false, Detail: "reloading FRR failed: exit status 1  neighbor 192.0.2.1 password bgp-sekrit-1\n ip ospf message-digest-key 1 md5 ospfpw1"}}
	b, _ := json.Marshal(redactRouting(st))
	for _, s := range []string{"bgp-sekrit-1", "ospfpw1"} {
		if strings.Contains(string(b), s) {
			t.Errorf("%q is still in %s", s, b)
		}
	}
	if !strings.Contains(string(b), "reloading FRR failed") || !strings.Contains(string(b), `"peer":"192.0.2.1"`) {
		t.Errorf("the rest must stay: %s", b)
	}
	if st.Config.Neighbors[0].Password != "bgp-sekrit-1" {
		t.Error("the status itself must not be changed")
	}
}
