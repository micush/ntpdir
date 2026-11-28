package main

import (
	"path/filepath"
	"testing"

	"ntpdir/internal/core"
)

func TestDefaultLocations(t *testing.T) {
	if core.ConfPath != "/var/lib/ntpdir/ntpdir.conf" || filepath.Dir(core.ConfPath) != defaultStateDir {
		t.Fatalf("the config lives in the state directory: %s vs %s", core.ConfPath, defaultStateDir)
	}
	if core.StatusSocket != "/run/ntpdir/ntpdir.sock" {
		t.Fatalf("socket: %s", core.StatusSocket)
	}
}
