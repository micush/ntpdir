package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestServerNamesValidation(t *testing.T) {
	d := DefaultNTP()
	d.Servers = []string{"192.0.2.8", "[2001:db8::53]:5353"}
	d.ServerNames = map[string]string{"192.0.2.8:123": "  ntp-a  ", "[2001:db8::53]:5353": "", "192.0.2.8": "ntp-a"}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(d.ServerNames) != 1 || d.ServerNames["192.0.2.8:123"] != "ntp-a" {
		t.Fatalf("names are keyed by the normalised server, trimmed, and an empty one is dropped: %v", d.ServerNames)
	}
	// none left at all: the key disappears from the file
	d.ServerNames = map[string]string{"192.0.2.8": " "}
	if err := d.Validate(); err != nil || d.ServerNames != nil {
		t.Fatalf("empty names: %v %v", d.ServerNames, err)
	}
	if b, _ := json.Marshal(d); strings.Contains(string(b), "server_names") {
		t.Fatalf("an empty map is written out: %s", b)
	}
	for name, d2 := range map[string]map[string]string{
		"not a server": {"9.9.9.9": "x"},
		"too long":     {"192.0.2.8": strings.Repeat("a", 41)},
		"control char": {"192.0.2.8": "bad\x07name"},
	} {
		d.ServerNames = d2
		if d.Validate() == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	d.ServerNames = map[string]string{"192.0.2.8": strings.Repeat("é", 40)}
	if err := d.Validate(); err != nil {
		t.Fatalf("40 characters (not bytes) are allowed: %v", err)
	}
	// round trip through the file
	d.ServerNames = map[string]string{"192.0.2.8": "ntp-a"}
	b, _ := json.Marshal(d)
	var back NTPConfig
	if err := back.UnmarshalJSON(b); err != nil || back.ServerNames["192.0.2.8"] != "ntp-a" {
		t.Fatalf("round trip: %v %v", back.ServerNames, err)
	}
}
