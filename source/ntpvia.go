package main

import (
	"context"
	"encoding/json"

	"ntpdir/internal/core"
)

// ntpVia fills in the pools of the gateways this node does not run.
func (s *StatusServer) NtpVia(ctx context.Context, resp map[string]any) map[string]any {
	if s.mg == nil || s.mg.cl == nil {
		return resp
	}
	ask := func(n core.CanvasNode) *core.NtpAnswer {
		var out core.NtpAnswer
		if body := s.peerBody(n, "ntp", "/api/ntp?own=1"); body == nil || json.Unmarshal(body, &out) != nil {
			return nil
		}
		return &out
	}
	local := func(gid int) bool {
		data, _ := resp["data"].(map[string]any)
		if data == nil {
			return false
		}
		pools, _ := data["pools"].([]map[string]any)
		for _, p := range pools {
			if core.PoolHasGroup(p, gid) {
				return true
			}
		}
		return false
	}
	for _, cg := range s.CanvasGroups() {
		if local(cg.GroupID) {
			continue
		}
		for _, n := range servingPeers(cg) {
			if a := ask(n); a != nil && core.AddNTPPools(resp, *a, cg.GroupID) {
				break
			}
		}
	}
	return resp
}
