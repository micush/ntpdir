package core

// cloneNTP copies a NTPConfig deeply enough that two configs never share
// slices or maps (Validate normalises in place).
func CloneNTP(d NTPConfig) NTPConfig {
	d.Servers = append([]string{}, d.Servers...)
	if len(d.FallbackServers) > 0 {
		d.FallbackServers = append([]string{}, d.FallbackServers...)
	} else {
		d.FallbackServers = nil
	}
	d.AllowedClients = append([]string(nil), d.AllowedClients...)
	if len(d.AllowedClients) == 0 {
		d.AllowedClients = nil
	}
	d.BlockedClients = append([]string(nil), d.BlockedClients...)
	if len(d.BlockedClients) == 0 {
		d.BlockedClients = nil
	}
	d.Keys = append([]string(nil), d.Keys...)
	if len(d.Keys) == 0 {
		d.Keys = nil
	}
	d.ServerAuth = append([]string(nil), d.ServerAuth...)
	if len(d.ServerAuth) == 0 {
		d.ServerAuth = nil
	}
	d.SNMPCommunities = append([]string(nil), d.SNMPCommunities...)
	if len(d.SNMPCommunities) == 0 {
		d.SNMPCommunities = nil
	}
	d.Alerts = d.Alerts.clone()
	d.Backup = d.Backup.Clone()
	d.SNMPACL = append([]string(nil), d.SNMPACL...)
	if len(d.SNMPACL) == 0 {
		d.SNMPACL = nil
	}
	d.MetricsACL = append([]string(nil), d.MetricsACL...)
	if len(d.MetricsACL) == 0 {
		d.MetricsACL = nil
	}
	d.MCPACL = append([]string(nil), d.MCPACL...)
	if len(d.MCPACL) == 0 {
		d.MCPACL = nil
	}
	d.MCPKeys = append([]MCPKey(nil), d.MCPKeys...)
	if len(d.MCPKeys) == 0 {
		d.MCPKeys = nil
	}
	if len(d.Schedule) > 0 {
		sch := make([]SchedTask, len(d.Schedule))
		for i, t := range d.Schedule {
			t.Days, t.Nodes = append([]int(nil), t.Days...), append([]string(nil), t.Nodes...)
			if len(t.Days) == 0 {
				t.Days = nil
			}
			if len(t.Nodes) == 0 {
				t.Nodes = nil
			}
			sch[i] = t
		}
		d.Schedule = sch
	} else {
		d.Schedule = nil
	}
	d.ClientExempt = append([]string(nil), d.ClientExempt...)
	if len(d.ClientExempt) == 0 {
		d.ClientExempt = nil
	}
	d.ClientLimits = append([]string(nil), d.ClientLimits...)
	if len(d.ClientLimits) == 0 {
		d.ClientLimits = nil
	}
	if len(d.ClientNames) > 0 {
		m := make(map[string]string, len(d.ClientNames))
		for k, v := range d.ClientNames {
			m[k] = v
		}
		d.ClientNames = m
	} else {
		d.ClientNames = nil
	}
	d.PausedServers = append([]string(nil), d.PausedServers...)
	if len(d.PausedServers) == 0 {
		d.PausedServers = nil
	}
	if len(d.ServerNames) > 0 {
		m := make(map[string]string, len(d.ServerNames))
		for k, v := range d.ServerNames {
			m[k] = v
		}
		d.ServerNames = m
	} else {
		d.ServerNames = nil
	}
	if d.LB != nil {
		l := *d.LB
		d.LB = &l
	}
	return d
}

func CloneNTPPtr(d *NTPConfig) *NTPConfig {
	if d == nil {
		return nil
	}
	c := CloneNTP(*d)
	return &c
}
