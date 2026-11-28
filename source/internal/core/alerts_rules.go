package core

// The rules of the alerts (see alerts.go) and what they read.

var AlertDefs = []alertDef{
	{ID: "chrony_down", Title: "Chrony is not running", Subject: "", Kind: "updown", Sev: "critical", On: true, Fix: []string{"restart_chrony"}, Go: "ntp"},
	{ID: "not_synchronised", Title: "Clock not synchronised", Subject: "", Kind: "updown", Sev: "critical", On: true, DefMode: "minutes", DefAfter: 10, Go: "ntp"},
	{ID: "no_reachable_source", Title: "No time source answers", Subject: "", Kind: "updown", Sev: "critical", On: true, Fix: []string{"recheck"}, Go: "ntp"},
	{ID: "clock_offset", Title: "Clock is off", Subject: "", Kind: "value", Sev: "warning", On: true, Unit: "ms offset", Thresh: 100, ForMin: 10, Go: "ntp"},
	{ID: "stratum_high", Title: "Stratum is high", Subject: "", Kind: "value", Sev: "info", On: false, Unit: "stratum", Thresh: 4, ForMin: 15, Go: "ntp"},
	{ID: "upstream_down", Title: "Upstream server down", Subject: "upstream server", Kind: "updown", Sev: "warning", On: true, Fix: []string{"recheck"}, Go: "ntp"},
	{ID: "upstream_falseticker", Title: "Upstream server has the wrong time", Subject: "upstream server", Kind: "updown", Sev: "warning", On: true, Fix: []string{"recheck"}, Go: "ntp"},
	{ID: "fallback_in_use", Title: "Only fallback servers in use", Subject: "pool", Kind: "updown", Sev: "warning", On: true, Fix: []string{"recheck"}, Go: "ntp"},
	{ID: "fallback_down", Title: "Fallback server not answering", Subject: "fallback server", Kind: "updown", Sev: "warning", On: true, Fix: []string{"recheck"}, Go: "ntp"},
	{ID: "listener_down", Title: "NTP listener down", Subject: "gateway", Kind: "updown", Sev: "critical", On: true, Fix: []string{"restart_chrony"}, Go: "gateways"},
	{ID: "no_active_gateway", Title: "No active gateway", Subject: "gateway", Kind: "updown", Sev: "critical", On: true, Go: "gateways"},
	{ID: "certificate_expiring", Title: "Certificate about to expire", Subject: "certificate", Kind: "value", Sev: "warning", On: true, Unit: "days left", Below: true, Thresh: 14, ForMin: 0, Go: "cfg_web"},
	{ID: "backup_failed", Title: "Backup failed", Subject: "", Kind: "updown", Sev: "warning", On: true, DefMode: "minutes", DefAfter: 30, Go: "cfg_backup"},
	{ID: "cpu_high", Title: "CPU busy", Subject: "", Kind: "value", Sev: "warning", On: true, Unit: "% CPU", Thresh: 90, ForMin: 15, Go: "host"},
	{ID: "memory_high", Title: "Memory nearly full", Subject: "", Kind: "value", Sev: "warning", On: true, Unit: "% memory", Thresh: 90, ForMin: 15, Go: "host"},
	{ID: "disk_full", Title: "Disk nearly full", Subject: "filesystem", Kind: "value", Sev: "warning", On: true, Unit: "% full", Thresh: 90, ForMin: 10, Go: "host"},
}

func AlertDefByID(id string) (alertDef, bool) {
	for _, d := range AlertDefs {
		if d.ID == id {
			return d, true
		}
	}
	return alertDef{}, false
}
