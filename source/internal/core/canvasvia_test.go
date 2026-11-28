package core

import (
	"encoding/json"
	"testing"
)

func viaNodes(self string, others ...CanvasNode) []CanvasNode {
	return append([]CanvasNode{{Name: "me", Addr: "10.0.0.1:1", Self: true, Gw: self, Reachable: true}}, others...)
}

func peer(name, gw string) CanvasNode {
	return CanvasNode{Name: name, Addr: "10.0.0." + name + ":1", Gw: gw, Reachable: true}
}

func TestTakeFromKeepsThisNodesOwnEntry(t *testing.T) {
	mine := CanvasGateway{GroupID: 1, Name: "x", Status: "idle", Detail: "not running here", Nodes: viaNodes("notserving"), Servers: []CanvasServer{}, Paused: true, NodePaused: true}
	theirs := CanvasGateway{GroupID: 1, Status: "ok", Detail: "running and answering", Servers: []CanvasServer{{Addr: "192.0.2.1:123", Status: "ok"}}, Families: []CanvasFamily{{AF: "v4", Status: "ok"}}}
	mine.TakeFrom(theirs, peer("2", "ok"))
	if mine.Status != "ok" || mine.Detail != "running and answering" || len(mine.Servers) != 1 || len(mine.Families) != 1 {
		t.Fatalf("not taken: %+v", mine)
	}
	if mine.Via != "2" || mine.ViaAddr != "10.0.0.2:1" || len(mine.Nodes) != 1 || mine.Name != "x" || !mine.Paused {
		t.Fatalf("this node's own part changed: %+v", mine)
	}
}

func TestAddNTPPoolsTakesTheOtherGatewaysPool(t *testing.T) {
	resp := map[string]any{"ok": true, "data": map[string]any{
		"pools":     []map[string]any{{"key": 2, "groups": []int{2}}},
		"listeners": []string{"group 2 10.2.0.1:123"},
		"servers":   "x",
	}}
	var from NtpAnswer
	if err := json.Unmarshal([]byte(`{"data":{"pools":[{"key":1,"groups":[1],"servers":[]},{"key":2,"groups":[2]}],"listeners":["group 1 10.1.0.1:123","group 2 10.2.0.9:123"]}}`), &from); err != nil {
		t.Fatal(err)
	}
	if AddNTPPools(resp, from, 3) {
		t.Fatal("a group nobody has was found")
	}
	if !AddNTPPools(resp, from, 1) {
		t.Fatal("group 1 not found")
	}
	d := resp["data"].(map[string]any)
	pools := d["pools"].([]map[string]any)
	if len(pools) != 2 || pools[0]["key"].(float64) != 1 || pools[1]["key"].(int) != 2 {
		t.Fatalf("wrong pools or order: %+v", pools)
	}
	if ls := d["listeners"].([]string); len(ls) != 2 || ls[1] != "group 1 10.1.0.1:123" {
		t.Fatalf("listeners: %v", ls)
	}
	if !AddNTPPools(resp, from, 2) || len(d["pools"].([]map[string]any)) != 2 {
		t.Fatal("a pool this node has was added again")
	}
	// a node with no pool at all gets a whole answer
	none := map[string]any{"ok": false, "error": "no gateway"}
	if !AddNTPPools(none, from, 1) || none["ok"] != true || none["error"] != nil || len(none["data"].(map[string]any)["pools"].([]map[string]any)) != 1 {
		t.Fatalf("empty node: %+v", none)
	}
}

// The serving node's own member is "local" to it; borrowed by a paused node it must not read as this node,
// or the controller mark lands on the node the page is open on.
func TestTakeFromClearsLocalOnMembers(t *testing.T) {
	mine := CanvasGateway{GroupID: 1, Nodes: viaNodes("paused")}
	theirs := CanvasGateway{GroupID: 1, Members: []CanvasMember{{IP: "10.0.0.3", Local: true, AGC: true}, {IP: "10.0.0.4"}}}
	mine.TakeFrom(theirs, peer("3", "ok"))
	for _, m := range mine.Members {
		if m.Local {
			t.Errorf("%s still local", m.IP)
		}
	}
	if !mine.Members[0].AGC || !theirs.Members[0].Local || !mine.Members[0].ViaLocal || mine.Members[1].ViaLocal {
		t.Errorf("the controller flag must stay, and the serving node's own copy must not change: %+v %+v", mine.Members, theirs.Members)
	}
}
