# NTPDirector

NTPDirector gives a group of machines one shared NTP address. Clients point at that address, called a **gateway**, and every node answers it. The nodes agree among themselves, over a small multicast or unicast protocol, who owns which share of the traffic, so a node can fail or restart without clients noticing.

![The Topology page: a gateway, its nodes, an anycast address and its upstream NTP servers](snaps/topology.png)

## Contents

- [Features](#features)
- [How it works](#how-it-works)
- [Install, upgrade, uninstall](#install-upgrade-uninstall)
- [How NTP is served](#how-ntp-is-served)
- [Topology](#topology)
- [Anycast addresses and BGP](#anycast-addresses-and-bgp)
- [Gateway roles, virtual MACs and real-MAC mode](#gateway-roles-virtual-macs-and-real-mac-mode)
- [The web GUI](#the-web-gui)
- [Users](#users)
- [Config history](#config-history)
- [The GUI certificate](#the-gui-certificate)
- [Clustering](#clustering)
- [Monitoring: statistics, host, capture and log](#monitoring)
- [Operating a node](#operating-a-node)
- [Scheduled tasks](#scheduled-tasks)
- [Upgrading a running cluster](#upgrading-a-running-cluster)
- [Build from source](#build-from-source)
- [License](#license)

## Features

### Serving time

- **chrony answers the clients** on every node, with the servers you define as its only sources. See [How NTP is served](#how-ntp-is-served).
- **Upstream servers tested with real NTP requests**: one that fails, is too slow, too far off or disagrees with the others is taken out within seconds and put back when it recovers. See [Choosing the upstream servers](#choosing-the-upstream-servers).
- **[Fallback servers](#fallback-servers)** for when no normal server is in service.
- **No wrong time**: a node whose clock is off by more than 50 ms (you can change it) answers nobody and leaves the shared addresses until it is right again. See [Serving only with the right time](#serving-only-with-the-right-time).
- **Leap seconds**: how chrony applies them, or smeared for the clients.
- **No gap when chrony restarts**: the nodes do it one at a time, each out of service. See [Port and clients](#port-and-clients).
- **Works beside DNSDirector** on the same machines, on the same shared addresses. See [Installed next to DNSDirector](#installed-next-to-dnsdirector-ntpdirector-mirrors-dnsdirectors-gateways).

### Protection

- **Allowed and blocked clients**, and a rate limit per client.
- **NTS and symmetric keys** to the upstream servers, and symmetric keys for the clients.

### Statistics and graphs

- **30 days of [statistics](#statistics)**: requests and clients, for one node or the cluster.
- **Act from the list**: block, ping, look up or scan a client.
- **Graphs** of round trip, clock offset and loss for every server.

### Alerts and webhook

- **[Alerts](#alerts)** for chrony, the clock, stratum, servers that are down or wrong, fallbacks, gateways, certificates, backups, CPU, memory and disk.
- **Webhook**, acknowledge, silence, and repeats while an alert is open.

### High availability

- **One shared address** (IPv4, IPv6 or both) served by every node, so clients keep the same address when a node fails or restarts. See [How it works](#how-it-works).
- **Load spread over the nodes**, with virtual MAC addresses or the nodes' own. Nodes find each other by multicast or a unicast list.
- **Anycast addresses** announced over BGP (with BFD) or OSPF, and withdrawn by a node that cannot answer. See [Anycast addresses and BGP](#anycast-addresses-and-bgp).
- **Pause a node** for maintenance; the others take over first.

### Running the cluster

- **Managed from any node**: shared settings and certificates are copied to all of them. See [Clustering](#clustering).
- **Automatic failover** of the primary role with three or more members.
- **Updates one node at a time**, uploaded or fetched from GitHub. The first node has to run well before the rest follow, and a failed update is rolled back.
- **Configuration history**: every change is saved, and can be compared, restored and downloaded.
- **Scheduler** for backups, pauses, restarts, updates and commands of your own.
- **Backups of the nodes** over SFTP, to your servers or to each other.
- **DNS registration** of the nodes and gateways by signed dynamic updates.

### Managing it

- **[Web GUI](#the-web-gui)** on every node and on the shared addresses, in light, dark or automatic colours, with help for every page and field.
- **Command line** for the same jobs.
- **Sign-in** with system accounts, LDAP or Active Directory, Google, Microsoft or any OpenID Connect provider, with read-only accounts and a lockout after failed attempts. See [Users](#users).
- **Certificates**: install your own, create a request, or start with the self-signed one.
- **Node charts, packet capture and log**: on one node or the whole cluster. Captures open in Wireshark.
- **Network tools** in the right-click menus: ping, traceroute, lookup, scan and whois.
- **Monitoring by others**: Prometheus metrics, SNMP, syslog forwarding and LLDP.
- **Troubleshooting bundle** in one download.

### AI assistants (MCP)

- **Read and, if you allow it, change everything the GUI can** over [MCP](https://modelcontextprotocol.io), by address or key, read-only or read-write.
- **Secrets are never shown** to an assistant, and every change it makes is logged under its name.

## How it works

A **gateway** is one shared address, its **VIP** (IPv4, IPv6 or both), served by several nodes.

The nodes of a gateway find each other over multicast, or over a unicast list of every node's address where multicast is blocked, and elect one **controller (AGC)**. The others are **forwarders (AFN)**. The controller answers ARP (IPv4) and neighbour solicitations (IPv6) for the VIP with the MAC address of a node picked by the gateway's load-balancing method, so clients are spread over all the nodes.

That MAC is normally a virtual one per node, which another node takes over when the node stops or fails. With **real MAC addresses** switched on (the default for a gateway you create, see [Real-MAC mode](#real-mac-mode-no-virtual-macs)), it is the node's own MAC. Virtual MACs need Linux, macvlan support and root.

Every node answers NTP on the VIP through chrony. NTPDirector probes the upstream servers you give it with real NTP requests and writes the healthy ones into chrony's sources. Extra **anycast** addresses on a gateway can be announced to your routers over BGP.

Several nodes can be managed as one **cluster**. Shared settings, config history, certificates and software updates are kept in step from any node. The cluster is for management only and is independent of the gateway election.

## Install, upgrade, uninstall

New here? `QUICKSTART.md` at the top of the tarball walks through the install, the first gateway and the web GUI.

### From GitHub

To install the latest tagged release straight from GitHub (this also upgrades an existing install):

```
curl -fsSL https://raw.githubusercontent.com/micush/ntpdir/HEAD/get.sh | sudo bash
```

`get.sh` finds the newest GitHub release (or, if there is none, the highest `v<number>` tag), downloads that tag's source archive and runs its `install.sh`. Everything after `--` goes to `install.sh`, except `--version TAG`, which installs that tag instead. It needs `curl` or `wget`, and `tar`. To publish a version, push a tag named `v<VERSION>` (for example `v223`).

### From a tarball

```
tar xzf ntpdir_vN.tgz && cd ntpdir
sudo ./install.sh [--add-user NAME] [--no-start] [--no-keep-go] [--force] [-y] [--dry-run]
sudo ntpdir-uninstall [--purge] [--remove-group] [-y]
```

Supported systems are Ubuntu, Debian, Fedora, RHEL, Rocky, Alma, Arch and Manjaro, and derivatives that list one of them in `ID_LIKE`.

### What the installer does

The installer builds NTPDirector from the source tree, installing only the prerequisites that are missing:

- **chrony** (enabled and started; see below), **gcc and the PAM headers**, **iproute2**, **FRR** (for the Anycast pages) **nmap**, **ping** and **mtr** (for Scan, Ping and Traceroute on the Statistics page), **snmpd** (`snmpd` on Debian and Ubuntu, `net-snmp` elsewhere; for Configure ▸ SNMP, switched off by the installer until a community string is set), **lldpd** (for Configure ▸ Settings ▸ General ▸ Neighbor discovery; optional, and on the RHEL family it is in EPEL, which the installer does not switch on, so there it is only installed when EPEL is already enabled; an lldpd the installer adds is left stopped until LLDP is switched on, and one that was already there is left as it was).
- **A Go toolchain, version 1.24 or newer.** It is taken from the distribution's own package (`golang-1.2x-go`, `golang-go`, `golang` or `go`) when that is recent enough. Otherwise it is downloaded from go.dev with a checksum check. A downloaded toolchain is kept in `/usr/local/share/ntpdir/go`, because the daemon rebuilds itself with it when you apply an update; `--no-keep-go` removes it.
- FRR comes from the distribution's `frr` package (EPEL on the RHEL family). Its reload script, `frr-reload.py`, is in the separate `frr-pythontools` package on Debian and Ubuntu (the installer adds it) and part of `frr` on the RPM distributions; it is looked for in `/usr/lib/frr` and `/usr/libexec/frr`, and without it every BGP change restarts FRR and drops the sessions briefly. If installing FRR fails the installer only warns, and NTPDirector leaves FRR untouched until a local AS is set on the Anycast page. A failed nmap, ping or mtr install is a warning too; only Scan, Ping and Traceroute need them.

**chrony.** chrony 4.0 or newer (it needs `sourcedir`) answers NTP clients and keeps the node's clock. The installer adds a marked block to its configuration (`/etc/chrony/chrony.conf` on Debian and Ubuntu, `/etc/chrony.conf` elsewhere) with `sourcedir /etc/chrony/ntpdir.sources.d` and `confdir /etc/chrony/ntpdir.conf.d`, creates both directories, and switches off the servers chrony came with: its `pool`, `server` and `peer` lines are commented out with a `#ntpdir-off#` marker and the distribution's `sources.d/*.sources` files are renamed to `*.ntpdir-off`. Until you define NTP servers in NTPDirector, the node therefore has no time source, and the installer says so. chrony is enabled and restarted when the block changes. The uninstaller removes the block and puts the servers back (it leaves chrony installed; `--purge` also removes the two directories).

**In a container.** An LXC container (Proxmox, for example) cannot set the clock, and Ubuntu's chrony unit then refuses to start ("start condition unmet"). When the installer finds it cannot set the clock, it adds a systemd drop-in (`ntpdir.conf` in the chrony unit's `.d` directory) that starts chrony as `chronyd -x` and clears those start conditions. chrony then answers the clients with the clock of the container's host, and still measures how far that clock is from your servers, so [Serve only within](#serving-only-with-the-right-time) shows when the host is wrong. It does not take its time from the servers you define. Use a virtual machine, or a physical host, when the node must set its own clock. The uninstaller removes the drop-in.

It then installs `/usr/local/sbin/ntpdir`, the state directory `/var/lib/ntpdir` (mode 0700), the `ntpdir` group, `/etc/pam.d/ntpdir`, a NetworkManager drop-in that leaves the `ntpdir*` macvlan interfaces alone, and the `ntpdir` systemd unit.

### Upgrading and uninstalling

If NTPDirector is already installed, the script upgrades it. The config, certificate, group members and an existing PAM file are kept, and the old binary is saved as `/usr/local/share/ntpdir/ntpdir.prev`. If the new version does not start, the old one is restored. Installing the same version is a no-op, `--force` reinstalls, and a downgrade needs `--force`.

The user who ran the installer (the one behind `sudo`) is added to the `ntpdir` group so they can log in to the GUI; `--add-user NAME` adds others. Uninstalling keeps `/var/lib/ntpdir` (the config, the certificate, config history and the cluster identity) unless you give `--purge`.

### Where things live

Everything NTPDirector keeps is in `/var/lib/ntpdir` (mode 0700): `ntpdir.conf`, the GUI certificate, `versions/`, the cluster identity and the update data. The control socket is `/run/ntpdir/ntpdir.sock`.

### Fresh start or cloned VM

If `ntpdir.conf` does not exist, the daemon creates it with the defaults and **no gateways**, then starts. You draw the gateways on the Topology page.

To reset a node, stop the service, run `rm -rf /var/lib/ntpdir/*` and start it again. The web certificate and the cluster identity are regenerated too, so give a cloned machine its own address first.

## How NTP is served

Every node runs chrony, and chrony answers the clients on every address of the node, including the gateway's shared address (there is no switch for it). NTPDirector does not touch client packets. It does three things:

- It **tests** the upstream servers you define (Topology page, or Configure ▸ NTP ▸ Servers) with real NTP requests.
- It writes the servers that pass into `<sourcedir>/ntpdir.sources` and tells chrony (`chronyc reload sources`). Servers that stop passing are removed the same way. This is done every 2 seconds on every node, so the nodes agree because they test the same servers.
- It writes the client settings into `<confdir>/ntpdir.conf` (the port, `allow` and `ratelimit`) ; a new allow list is applied to the running chrony (`chronyc allow`/`deny`), and chrony is restarted only when the port or the rate limit changes, because chrony reads those at start and has no command for them: see the rolling restart below.

The NTP page (Monitor ▸ NTP, or `ntpdir --show-ntp`) shows chrony's state (synchronised, stratum, offset, its time source (the server it has selected), the requests it has handled and dropped) and, for every server, its health and whether chrony has it as a source (on its card: selected, combined, not combined, not reachable, falseticker, too variable, or not in chrony).

![Monitor ▸ NTP: chrony's state and each server's health and role in chrony](snaps/ntp.png)

In the GUI, the settings are under Configure ▸ NTP, on three tabs: **Servers**, **Health** and **Clients**. In the file they are the top-level `ntp` block (shared by the cluster) and, per gateway, an optional `ntp` block inside the group.

**Which servers a node uses.** Only the servers of the topology: a gateway's own servers, or the shared list (Configure ▸ NTP ▸ Servers) for a gateway that has none of its own, from every gateway that is not paused. Every node uses the same list. chrony has one set of sources, so with several gateways the node uses the healthy servers of all of them together. A shared list that no gateway uses is not given to chrony.

**When no server passes.** chrony keeps the sources it has, and the fallback servers become sources only while no normal server passes. With no fallback either (every server down or paused) the gateway is red and the node answers no clients: ntpdir tells chrony to allow nobody, live and in its file, and the allowed clients come back as soon as one server passes. If every server is paused, the sources file is emptied.

### Serving only with the right time

A node answers clients only while its own clock agrees with the servers. **`serve_offset_ms`** (Configure ▸ NTP ▸ Health ▸ *Serve only within*, default 50, 0 turns it off) is how far the node's clock may be from what chrony measures against the servers. Beyond it the node behaves like a node whose chrony is down: chrony is told to answer nobody, the node leaves the gateway and its anycast addresses, and the other nodes carry on. It comes back when the offset is within 80% of the limit, so a clock on the edge does not flap. Every node serving a gateway therefore has the same time, within the limit.

A gateway that is red (no server in service, no fallback) is muted the same way. The offset is shown on the topology (the circle's tooltip, and the third line of a server box shows each server's offset). In a container chrony cannot set the clock, so the node serves the host's clock; when the host is off by more than the limit the node leaves the gateway, which is what you want.

### Choosing the upstream servers

- **Probing.** Every `probe_interval_ms` (default 16000) NTPDirector sends each server a real NTP client request (timeout `probe_timeout_ms`, default 1000). The offset and delay come from the four timestamps (RFC 5905).
- **Eligibility.** A server is healthy when it answers, its stratum is at most `max_stratum` (default 15; 16 is an unsynchronised clock), its root distance is at most `max_root_distance_ms` (default 1500; 0 turns the check off), its round trip is at most `max_rtt_ms` (default 500; 0 turns the check off: this is "too slow") and it did not answer with a kiss-o'-death or the unsynchronised leap indicator. It is down after `fail_threshold` (default 2) failures in a row.
- **Falsetickers.** With three or more servers, one whose offset differs from the median of the servers' by more than `max_offset_ms` (default 128; 0 turns it off) is taken out of service until it agrees again. This is "too far out of sync".

chrony then does its own selection among the servers it is given. The old forwarding relay's ranking, spreading (`spread`, `spread_band`, `max_attempts`, `latency_alpha`, `query_timeout_ms`) and its per-client exemptions and limits (`client_exempt`, `client_limits`) no longer exist; the keys are still accepted in a file but have no effect.

**Where the health settings live.** Highest stratum, largest root distance, falseticker offset, failures before down and the serve-only-within limit are the Settings values, shared by the cluster. A gateway can have its own set (Topology ▸ right-click the gateway ▸ Edit ▸ Health checks ▸ own values; CLI `--canvas-set gateway … --max-stratum …`).

### Fallback servers

`fallback_servers` in the `ntp` block lists upstreams that are used **only while no normal server is in service**: every one down or paused, or none listed. They are **asked every probe round** and reported (the Servers page shows *no answer*, `--show-ntp` shows `silent`, and the alert *Fallback server not answering* opens), but they always count as up: a silent last resort is still the last resort. As soon as a normal server answers again, the fallbacks are dropped. The NTP page marks them and says when they are in use, and the canvas shows amber "answering from the fallback servers".

### Port and clients

chrony answers on `listen_port` (default 123; chrony's `port`). Server addresses are written `10.0.0.123`, `10.0.0.123:1123`, `[2001:db8::123]:123` or a host name. Changing the port or the rate limit restarts chrony on each node, one node at a time and out of service (see below); changing the allowed clients does not restart anything.

**Rolling chrony restart.** chrony reads its port and rate limit only when it starts, and a restart means the node answers nothing until chrony has polled its sources again (a few seconds to tens of seconds). So when either changes, the nodes restart chrony **one at a time, each out of service**: the node is paused (its gateways resign and the other nodes take over), chrony is restarted, NTPDirector waits until chrony is synchronised, and the node is resumed. There is no coordinator: each node reads what the others report (`pending`, `restarting`, `failed`) and goes when nobody is restarting or failed, no node with a lower address is waiting, and nobody is installing an update. A change is known for 15 seconds before a node starts, so the others have seen it. The NTP page (the chrony tile) and `--show-ntp` show where a node is: "restart waiting: why", "restarting chrony", or "restart failed: why".

- A node that is **alone**, or the last one serving a gateway, cannot be paused (nobody could take over), so it restarts chrony anyway and has the gap. A node that was already paused stays paused.
- If chrony is not synchronised within 3 minutes, the node is resumed anyway, shows **failed**, and the other nodes **wait**; it tries again after 10 minutes. Fix the cause (usually no server passes the health checks) and the roll continues by itself.
- Addresses announced by DNSDirector cannot be withdrawn by NTPDirector, so clients that use one still reach the node while chrony restarts.
- If the daemon stops while a roll has the node paused, it resumes the node when chrony is synchronised after the daemon starts again (`chrony-roll.json` in the state directory).
- A paused node keeps its probe pools, so chrony keeps its sources while the node is paused.

**Allowed clients.** `allowed_clients` lists the networks that may use the node (`10.0.0.0/8`, `192.168.1.5`, `2001:db8::/32`; chrony's `allow`); empty means everyone. The node itself (loopback) is always allowed.

**Blocked clients.** `blocked_clients` lists clients and networks that get no answers (chrony's `deny all`, written after the `allow` lines, so a block wins over the allowed list, also for a network inside an allowed one). It is applied to the running chrony without a restart. Loopback cannot be blocked. In the web GUI, Statistics ▸ Top Clients ▸ right-click ▸ **Block** / **Unblock** edits it for one address, and a 🚫 marks blocked clients (dim when a network holds the address). chrony has no per-client rate, so there is no per-client limit.

**Authentication (NTS and keys).** Configure ▸ NTP ▸ Security. `ntp.keys` holds symmetric keys in chrony's key-file form (`7 SHA256 HEX:5e0c…`); chrony answers a client that signs its request with one of them with a signed answer. `ntp.server_auth` lists upstream servers that chrony reaches with **NTS** (`time.cloudflare.com nts`) or a key (`10.0.0.5 key 7`); `ntp.nts_server` makes chrony also serve NTS to clients (NTS-KE on TCP 4460) with the web GUI certificate, which ntpdir copies to `/etc/chrony/ntpdir.auth.d/` (readable by root and chrony's group only) and follows when it is renewed. Everything is shared by the cluster; chrony reads it only at start, so a change rolls a chrony restart through the nodes one at a time. Until chrony has been restarted with a new key or NTS setting, a server that is to be authenticated stays out of its sources rather than being used without authentication. ntpdir's own health probe is a plain NTP request, so an authenticated server must answer plain NTP too. NTS needs a chrony built with it (`chronyd -v` shows `+NTS`); without it the NTS settings are ignored and the Log says so. The keys are left out of support bundles and the history shows only how many there are.

**Leap seconds.** Configure ▸ NTP ▸ Leap seconds: `ntp.leap_tz` (chrony's `leapsectz`, normally `right/UTC`; a node without the table leaves the line out), `ntp.leap_mode` (`leapsecmode`: system, step, slew, ignore) and `ntp.leap_smear` (`smoothtime 400 0.001 leaponly`: clients get time smeared across the leap second). Shared, applied by the same rolling chrony restart.

**SNMP.** Configure ▸ Monitoring ▸ SNMP (`snmp_communities`, `snmp_acl` and `snmp_contact` in the shared `ntp` block, `location` in this node's own `snmp` block) runs net-snmp's `snmpd` for monitoring systems. **With at least one community string snmpd is enabled and running; with none it is disabled.** Any number of community strings can be set (up to 16); each gives read-only access over IPv4 and IPv6 on UDP 161 (open the port in the firewall), and `location` and `contact` become `sysLocation` and `sysContact`. ntpdir writes `/etc/snmp/snmpd.conf` (mode 0600; its first line says it is managed) and starts, restarts or stops the `snmpd` service when the settings change and when ntpdir starts. A `snmpd.conf` that was there before is kept once as `snmpd.conf.ntpdir-orig` and put back when the communities are emptied or ntpdir is uninstalled; an snmpd that ntpdir never took over is left alone. The community strings and the contact are cluster settings (replicated); the location is local to each node. The community strings are left out of support bundles and only their number appears in the history. `snmp_acl` is the list of sources snmpd answers to (an address, a network or a host name each; **empty = nobody**, so a community string answers no one until a source is listed; a name is turned into its addresses when snmpd.conf is written, and again every 5 minutes): every community is written once per source (`rocommunity NAME SOURCE`, `rocommunity6` for IPv6).

**LLDP.** Configure ▸ Settings ▸ General ▸ Neighbor discovery (`lldp` in the shared `ntp` block, off by default; `ntpdir --lldp-enable` / `--lldp-disable`) runs **lldpd** on every node: the switches learn each node's name, port and management address, and each node learns which switch and port each of its interfaces is plugged into, listed on Monitor ▸ Node under **LLDP neighbors** (switch, port, VLAN, management address, when last heard), by `ntpdir --lldp` and by the MCP tool `get_lldp`. It is off by default because LLDP tells everything on the segment the host's name, OS and addresses.
- **The setting decides, whoever started lldpd**: on, lldpd is enabled and running on every node; off, it is stopped and disabled, also one started by hand or by its package (Debian starts lldpd as soon as it is installed). Each node checks once a minute, so an lldpd installed or started behind ntpdir's back follows the setting again within a minute. To run lldpd on these nodes, switch LLDP on here. While LLDP is on, `/etc/lldpd.d/ntpdir.conf` (comments only; lldpd reads that directory's `*.conf` as lldpcli commands) says so; the uninstaller stops lldpd when that file is there, and never removes the package.
- **On a host with DNSDirector (dnsdir) too, DNSDirector decides**: while it is installed, ntpdir neither starts nor stops lldpd, drops its file, and the box on this page cannot be changed (switch LLDP in DNSDirector). ntpdir decides again within a minute of DNSDirector being removed.
- No neighbors on a virtual switch or in a cloud network is normal: many do not pass LLDP. Some Intel cards (i40e, ice) run their own LLDP agent in firmware and keep the frames from the OS (`ethtool --set-priv-flags IFACE disable-fw-lldp on`). CDP and the other vendor protocols are off in lldpd unless you turn them on with a file of your own in `/etc/lldpd.d/`.
- The support bundle (tshoot) has `lldp/neighbors.txt` and `lldp/status.txt` (lldpcli's view: neighbors, interfaces and counters).

**Metrics.** Configure ▸ Monitoring ▸ Metrics (`metrics_acl` in the shared `ntp` block) lists who may read `GET /metrics` on the web GUI port, in the Prometheus text format, from every node (each node its own numbers). The page is always there, but the list is empty until you fill it in, and an empty list means nobody: everybody not listed gets 403. There is no login: the address of the connection decides, never a header. An entry is an address (`10.1.1.1`), a network (`10.1.1.0/24`; an address with host bits such as `10.1.1.1/24` is read as its network) or a host name (`prom.example.com`, looked up again every minute). The page has numbers and states only, no client addresses: the clock (`ntpdir_chrony_synchronised`, `_stratum`, `_offset_ms`, `_root_delay_ms`, `_root_dispersion_ms`, `ntpdir_chrony_source_reach` and `_selected` per source, `ntpdir_ntp_requests_total` and `_dropped_total`), `ntpdir_upstream_healthy`, `_falseticker`, `_latency_ms`, `_failures_total`, `_stratum` and `_offset_ms` per upstream server, `ntpdir_gateway_active` and `_ntp_listening` per group, the host (`ntpdir_host_cpu_percent`, `_load`, `_memory_*`, `_swap_*`, `_disk_io_percent`, `_filesystem_*` per mount, `_interface_*` per interface) and `ntpdir_info{version}`. In `prometheus.yml` use `scheme: https` and the web GUI port as the target. The certificates are in it too (`ntpdir_certificate_expires_in_seconds` and `_not_after_timestamp_seconds`, labelled `certificate="web"`). Under the **Allowed sources** list are two links, **Grafana dashboard example** and **Prometheus alert rules example**: downloads (for a signed-in user) of a dashboard to import in Grafana and a rule file for Prometheus, both made for these metrics.

**MCP.** Configure ▸ Monitoring ▸ MCP (`mcp_acl` in the shared `ntp` block) lists who may use the Model Context Protocol at `POST /mcp` (streamable HTTP, JSON answers; protocol versions 2024-11-05 to 2025-11-25), so an assistant such as Claude can look at the cluster and, from an rw address, change anything the GUI can. Like `/metrics` there is no login: the address of the connection decides, an empty list is nobody, and a browser page of another site is refused (`Origin`). An entry is an address, a network or a host name, read-only, or `ADDRESS rw` for one single address that may also change things (`10.1.0.0/24`, `ops.example.com`, `10.1.1.50 rw`). Any node answers for the whole cluster: tools take a `node` (address or host name).

**MCP on the gateway addresses.** Every node also answers `/mcp` on every address its gateways carry (the VIPs, the further shared addresses and the anycast addresses) with a listener of its own that serves `/mcp` and the web GUI, on port 443 by default (`mcp_port` in the shared `ntp` block, Configure ▸ Monitoring ▸ MCP ▸ Port; it cannot be the GUI's port). Point a client at `https://VIP/mcp`: it keeps answering when a node is down. The same access list and keys apply. The listeners are bound with `IP_FREEBIND`, so they are ready before an address moves to the node, and they follow the configuration every few seconds: a gateway paused on the node, or that the node does not serve, has none, and a piggyback gateway has none, since its addresses are DNSDirector's, which has its own MCP listener there. `/mcp` on the GUI port keeps working, on the node's own address. **NTP never depends on these listeners:** one that cannot be bound (the port taken, the certificate) is logged and shown in red under the Port field (`GET /api/mcp/listeners`), and the node keeps its VIPs and keeps announcing its anycast addresses. This differs from the other Director products, where MCP is the service and a node withdraws its anycast addresses when its listener fails.

**MCP keys.** For a caller whose address changes (a laptop on DHCP, Wi-Fi or a VPN), Configure ▸ Monitoring ▸ MCP ▸ **Keys** (`mcp_keys` in the shared `ntp` block) holds up to 32 keys, each with a name and `ro` or `rw`. A request with `Authorization: Bearer KEY` gets the key's access from any address; from a listed address it gets the higher of the two. A key that matches none is refused with 401 whatever the address (logged once a minute per address), and a request with neither a listed address nor a key gets 403. Right-click ▸ **Add key** makes a random 256-bit key in the browser (`ntpdir_…`) and sends it with the save. The key is kept in the configuration beside its `"hash": "sha256:…"` (the hash is what a request is checked against), so it is in the file, its history and on every node, and the **Key** column of the table shows it again: dots like the other secrets, and the eye shows it; right-click ▸ **Copy key** copies it. It is never shown to an MCP caller or a read-only account (both read `(hidden)`). A key made before keys were kept has only its hash and cannot be shown: right-click ▸ **Replace key** makes it a new one. A key can also be given as `{"name": "laptop", "access": "rw", "key": "AT-LEAST-32-CHARACTERS"}` in the file or through `edit_config`; the hash is worked out from it when the configuration is checked. Requests with a key run as `mcp:NAME@ADDRESS`. Claude Code: `claude mcp add --transport http ntpdir https://VIP/mcp --header "Authorization: Bearer KEY"`; `mcp-remote`: add `"--header", "Authorization: Bearer KEY"` to its `args`.
- Read tools: `list_nodes`, `get_topology`, `get_ntp`, `get_time`, `get_gateways`, `get_alerts` (`node: "all"` for every node), `get_log`, `get_query_stats` (NTP client requests: a node, `node: "cluster"`, or `gateway: N`), `get_host_stats`, `get_lldp` (the switch port of each interface), `get_server_stats`, `get_schedule`, `get_updates`, `get_node_status`.
- Write tools (rw only): `set_node_paused`, `set_paused` (gateway, server or anycast address; scope node or all), `alert_action` (ack, unack, silence, resolve, fix: recheck or restart_chrony), `schedule_set`, `schedule_delete`, `schedule_run`, `update_fetch`, `update_apply`, `update_push`, `update_cancel`, `rename_node` (the host name, as Operate ▸ Node), `set_label` (a gateway's or server's name), `set_gateway_node` (remove a node from a gateway or add it back, by node ID for one that left), `clear_left_nodes` (drop the removed-node entries of nodes no longer in the cluster, from one gateway or all).
- Full access for rw: `edit_config` (`set` merged into the configuration: objects key by key, anything else replaced, `null` removes; checked and saved as Configure does; `dry_run`) and `api_request` (any method and route of the GUI's API with a JSON body; `list_api` lists the routes, generated from the source by `TestAPIRoutesListed` into `apiroutes.go`), so an rw address can do everything the GUI can, shell tasks of the scheduler included. Read-only: `api_get` and `get_config`. Not reachable: login, logout, the session and the SSO sign-in routes, and the configuration versions' contents (`/api/versions/get`, `diff`, `download`), which are whole files with their secrets.
- **No MCP caller is shown a secret, rw included** (`mcpsecrets.go`): what a tool answers ends up in an assistant's conversation, so keys and passwords (gateway keys, BGP/OSPF, LDAP and backup passwords, chrony keys, SNMP communities, SSO client secrets, private keys, join codes and tokens) read `(hidden)` in every answer, and in the log line of a change. Sent back as `(hidden)` through `edit_config` or `api_request`, a secret keeps its current value, list entries being matched by `group_id`, `peer`, `name` and the like rather than by position; a `(hidden)` that matches nothing is refused, never saved. To set a new secret, send the real value.
- Each tool is a request to the GUI's own API made in-process as the user `mcp@ADDRESS`, or `mcp:NAME@ADDRESS` with a key (read-only unless the address or the key is rw), so the GUI's rules apply, another node is reached through the cluster relay, and changes are logged and kept in the configuration history under that name. `POST /api/canvas/edit` (the `--canvas-*` edits, plus `prune node`) is new for this.
- Claude Desktop: a local server in `claude_desktop_config.json`, relayed by `mcp-remote` (Node.js): `"ntpdir": { "command": "npx", "args": ["mcp-remote", "https://VIP/mcp"], "env": { "NODE_TLS_REJECT_UNAUTHORIZED": "0" } }`; the `env` accepts the self-signed certificate unchecked (or set `NODE_EXTRA_CA_CERTS` to the nodes' `ntpdir-web.crt` files). Claude Code: `claude mcp add --transport http ntpdir https://VIP/mcp`. Connectors added on claude.ai connect from Anthropic's servers and cannot reach it.

**Client rate limiting** (Configure ▸ NTP ▸ Clients) maps to chrony's `ratelimit` and applies to every gateway.

- **`client_rate`** is the limit per client in requests per second; 0 is no limit. It is rounded to a power of two (chrony's `interval`). **`client_burst`** is how many a client may send at once (0 means twice the rate, at least 10; at most 255).
- **`client_action`** is what a client over its rate gets: `drop` (nothing is sent: the default and the safest) or `kod` (a kiss-o'-death, which a polite client reads as "slow down"; chrony answers every second excess packet that way).

The NTP page and `--show-ntp` show the limit and the number of requests chrony has dropped.

### Hot reload

The whole `ntp` block hot-reloads when you edit the file or use the GUI; a gateway's pool is only rebuilt when its servers or timing change.

## Topology

The first page of the GUI is a drawing of your configuration. Each **gateway is an item under Topology** in the sidebar (right-click it ▸ **Rename** or **Delete**), with *＋ New gateway* at the end. A gateway you create (the GUI form or `--canvas-add gateway`) starts with four NTP servers, `pool.ntp.org`, `time.nist.gov`, `time.google.com` and `time.cloudflare.com`; they are ordinary servers, so delete the ones you do not want. A gateway already in a config file, and the shared server list, are not changed.

The drawing has two kinds of shape, plus the anycast pills:

- a **circle** for the gateway (its shared address, the VIP),
- a **square** under it for every NTP server of the gateway.

**The drawing is the gateway, not the selected node.** When the node picked in the Node menu does not serve the gateway (another subnet, removed from it, or paused there), it has no servers probed of its own. The circle, servers and anycast addresses are then those of a node that does serve it, asked over the cluster channel, and the circle's tooltip says which ("As NODE sees it"). The node shapes still say what each node, this one included, is doing. If no node serves the gateway, or the one asked does not answer within a few seconds, you see the selected node's own view. `ntpdir --canvas` is always the node's own view.

![Right-clicking the gateway circle opens its menu](snaps/topology-menu.png)

### What the colours mean

The colours come from the running daemon.

- **Green** is working.
- **Yellow** is degraded: the gateway runs but a server is down, or the gateway is answering from its fallback servers.
- **Red** is down: no healthy server.
- **Grey** is not known yet (not applied, or not probed yet).
- **Dashed grey** is paused.

A gateway's dot in the sidebar is the state of the gateway for the **cluster as a whole**, built from its nodes and the same whichever node the Node menu has selected. It is green while any node serves it, amber while it is only served degraded, dashed grey when every node has it paused, and red when no node serves it. A node on another subnet that does not run the gateway does not count against it.

The circle shows the **time**, the gateway's name and its address (no prefix length), and sizes itself to fit even a full IPv6 address. A dual-stack gateway shows both addresses, with a small green, yellow or red chip for each family, and the gateway's own colour is the worst of the two (an IPv6 engine that is not serving is yellow even if IPv4 is fine). Hover the circle to see which cluster nodes are serving the gateway right now: which is this node, which is the controller, and each node's slot.

A server named by host name is probed over IPv4 and over IPv6, each family it has an address for; it is up when either passes, and IPv4 is preferred (the numbers shown are IPv4's whenever IPv4 passes). A server given as an address is probed over that family only. A server is probed with real NTP requests (see [How NTP is served](#how-ntp-is-served)); a server that is down, a falseticker, too slow, or above the stratum or root-distance limit is red.

**The time and the time zone.** The time in the circle is the time of the node you are looking at, counted by the second and checked against the node every 15 seconds (hover it for the date, chrony's stratum, reference and the clock's offset). Every node serving the gateway has the same time, so it belongs to the gateway. The **Time zone** picker at the top left, on the line of the node picker, chooses the zone it is shown in: UTC, or any zone your browser knows. Click it for the list or type part of a name (`phoe`, `kolkata`) to narrow it. The choice is kept in a cookie in your browser, so each person sees the zone they last picked.

**What a server box shows.** From the top: the server's **clock offset** in bold (`+2.81 ms`; `down` or `paused` when it is not answering), its name when it has one, and its address. A `*` after the offset marks the source chrony has selected. The line from the gateway to a server is **blue** when chrony takes the time from it: the selected source (`*`) and the sources it combines with it (`+`). Chrony makes that choice itself, from the servers' own measurements, so it follows the offsets and the delays, not just who answered fastest; a server it leaves out, or that is not in service, has a grey line.

Every tooltip ends with the item's **uptime**: how long the gateway, anycast address, server has been online since it last came back, or how long it has been down, and how many failures it has had ("Online for 1m 1s - 0 failures"). Green and yellow count as online; paused and grey items show nothing. A sampler in the daemon notes the changes every 2 seconds (no browser needed), in memory only, so the counting, failures included, restarts with ntpdir. `ntpdir --canvas` prints the same in brackets.

### The cluster nodes

Each node of the cluster (or just this node, when it is alone) is a **parallelogram** to the left of the circle, this node first and marked with a star. It is named by host name (by address when two nodes share a name), with how it stands for this gateway:

- green *serving*,
- amber *not serving* (up, but not serving the gateway yet),
- amber *degraded* (serving, but its own view of the gateway is degraded, for example because some of its NTP servers are down),
- dashed *paused* (the node is paused on the Operate page, or the gateway is paused or absent there), and
- red dashed *not answering*.

A node whose **CPU, memory or fullest disk is over 85%** is **solid yellow** (degraded), whatever else it is doing, even paused. It names what is over ("CPU 91% · disk 88%"; the tooltip names the mount) until every one is back at 85% or below. The figures are the Monitor ▸ Node numbers: the last 10-second CPU sample, memory in use, and the fullest of the tracked filesystems. The log records it too: a warning when a node goes over (naming CPU, memory and/or disk) and an info line when it is back at or under, for this node and every reachable member, checked each sync interval. A reading that only moves while still over is not logged again.

Hover a node for its address, role, last-seen time, version, whether it has caught up with the primary's settings, and any update under way. Right-click a reachable node for:

- *Pause node* or *Resume node* (another node is paused through the cluster, like the Node page does with the Node menu; its shape reads "pausing…" until it reports back),
- *Remove from this gateway* (see below),
- *Host statistics*, and, for another node, *Open this node* (the same as the Node menu, top right).

For an unreachable node the menu offers *Cluster page*. Nodes are read-only here; add or remove them on the Cluster page. `ntpdir --canvas` lists them as `/_/ cluster node` lines.

### Which nodes serve a gateway

A node serves a gateway unless it is removed from it. A node that joins the cluster, and a gateway that is created in a cluster, start that way round: the new node serves no gateway, and the new gateway runs only on the node it was made on. Add them where they should serve: right-click the gateway ▸ *Add* ▸ *Node* ▸ the node; to take one off again, right-click the node ▸ *Remove*. On the command line, use `--canvas-del node --group N --node NODE` and `--canvas-add node --group N --node NODE`, where NODE is the node's address or host name.

The removal is **shared** (`excluded_nodes` in the gateway's block, a list of node IDs, absent while empty so older versions still read the file). Any node can change it, every node follows, and it survives restarts. A removed node behaves as if the gateway were paused on it: it resigns, gives up the address, and stops answering and probing for that gateway only. Its shape is no longer drawn on that gateway on any node (`ntpdir --canvas` still lists it, as *removed*), and the gateway's circle on that node says it was removed. *Add node* on the gateway lists the removed nodes by name.

A node that **joins** the cluster later is left out of every gateway when it joins (the primary adds it to each gateway's `excluded_nodes` before the joiner's first sync), so joining changes nothing about who answers. Put it where it should serve with right-click the gateway ▸ *Add* ▸ *Node*. Gateways created afterwards are served by every node. The last node serving a gateway cannot be removed; pause the gateway on all nodes instead. This is not the same as *Pause ▸ This node*, which is kept on that node alone, for maintenance.

### Layout of the drawing

The anycast addresses (right of the circle) and the cluster nodes (left) stand four to a column, and the fifth starts a new column further out, and so on. When a four-row side would have a line to a server run through a box, both sides use three rows instead. Anycast addresses can be dragged to any slot, in any column. The drawing grows wider as columns are added (pan with the mouse).

**Zoom, pan and arrange.** Dragging the empty background moves around the drawing in any direction. The mouse wheel over the drawing zooms it (20% to 300%, around the pointer); the zoom is kept across refreshes and reset when you pick another gateway, and a double-click on the empty drawing fits it to the window again. **Drag** a server left or right, or an anycast address up or down to put it in another place. A dashed outline shows where it will land, letting go saves the new order, Escape puts it back, and a click without moving still just selects. The order is only how things are drawn and probed (servers are still chosen by speed). CLI: `ntpdir --canvas-move server|anycast … --to N`.

### Editing the drawing

**Right-click** anything. The circle offers *Statistics*, *Edit*, *Add NTP server*, *Paste server*, *Add anycast address*, *Add node*, *Pause* and *Delete*. A square offers *Statistics*, *Capture*, *Logs*, *Edit*, *Copy server*, *Pause* and *Delete*. *Copy server* then *Paste server* (on a gateway: the circle, or the empty drawing; it can be another gateway) adds the same server, with its name, there; if that gateway already has its address, the Add NTP server form opens so the copy can be given its own. A pause is not copied. *Capture* opens Monitor ▸ Capture with the filter `host SERVERIP and port 123` already filled in (the server's own port when it has one, 853 for `tls://`, 443 for `https://`; a server given by host name is looked up first and filtered by its address, IPv4 preferred; only if the name cannot be resolved is it just `port N`), and only Start is left. *Logs* opens Monitor ▸ Log with the server's address already in the search box. The empty drawing offers *New gateway* and *Add NTP server*. Add and Edit open a popup form; deleting something with things under it asks first and says how many. Left-click selects a shape, and the Delete key deletes it. There is no button row; the right-click menu is the one place for these actions.

**Add NTP server** looks things up for you. Fill in the IP address and the **Name** is filled in from its reverse (PTR) record; fill in a host name as the Name and the address is looked up (IPv4 preferred). The lookup is made once by the node being configured, when you leave the field, and only fills a field that is empty or still holds an earlier lookup. A name or address you typed yourself is never overwritten, and you can change a looked-up name to anything (it is saved as typed). CLI: `ntpdir --host-lookup IP|NAME`. A long server address or name is cut with "…" inside its box (hover for the full text).

**Deleting.** Deleting a square removes the server, and deleting a circle removes the gateway and everything under it (you are asked first, with counts). Deleting the last circle leaves a configuration with no gateways: `"groups": []`.

**Every change is saved as soon as you make it**; there is no Apply button, and every change is a config version (see [Config history](#config-history)). To keep every saved state valid, a new gateway starts with no servers (it is idle until it has one), and deleting the last server leaves a bare gateway. If the daemon refuses a change, the drawing goes back to what is saved and the reason is shown.

### Pause and resume

Right-click a gateway, server or anycast address ▸ *Pause ▸ This node* or *All nodes* (and *Resume* the same way). *This node* is kept in this node's own settings and never replicated; *All nodes* is shared. The two scopes are independent, so an item paused on both stays paused until both are resumed. Paused items are grey and dashed, and the tooltip says where.

- A paused **gateway** releases its address and stops answering.
- A paused **server** gets no requests or probes.
- A paused **anycast address** is not announced (the gateway keeps serving).

CLI: `--canvas-pause|--canvas-resume gateway|server|anycast --group 1 [--server ADDR] [--address ADDR] --scope node|all`. `--scope` defaults to node for a gateway and all for a server, and is required for an anycast address. To take the **whole node** out at once (every gateway on it, including ones added later), use Operate ▸ Node ▸ *Maintenance* (or `--node-pause`); see [Operating a node](#operating-a-node).

**Resuming** (and starting the daemon, or adding a gateway) does not put the node back in service at once. It first probes its NTP servers and only joins the gateway when they all answer, or, after 10 seconds, when at least one does (after 60 seconds it starts regardless). Meanwhile the other nodes keep serving and the circle shows "starting — waiting for the NTP servers to answer".

### Statistics from the drawing

Right-click a square or the circle ▸ *Statistics* for graphs over the last hour, day or week (per minute for the hour, per 5 minutes for a day, per 30 minutes for a week). CLI: `ntpdir --server-stats ADDR [--stats-range 1h|1d|7d]`, `ntpdir --gateway-stats GROUP`.

![Statistics for a gateway: answer time, errors, availability and requests per second](snaps/gateway-stats.png)

- A **server** (square) shows **round trip** (the average and worst of its probes), **clock offset** and **failed probes** (the share of the server's own probes that failed, which is what decides whether it is up).
- The **gateway** (circle) shows its **availability** (the share of the 2-second checks, the same ones that drive the circle's uptime, that found the gateway working; paused or not-yet-started time is not counted), and the node's **clock offset** and **root delay** against the servers, which is what decides whether it serves. Answer time and request rates per gateway are not recorded: chrony answers the clients and does not report them per gateway. See Statistics for chrony's totals.

A server's graphs are the picked node's own view. A gateway's graphs add up every reachable node of the cluster, since which node answers a client is up to the clients; the dialog says "All 3 nodes counted together", or how many were counted and how many did not answer (a single node shows just this node). A gap means nothing happened in that time: paused, the node was down, or, for a server, nothing was asked of it. The history is kept per node for 7 days, one slot per minute, and saved with the other statistics (`stats.json.gz`, every 5 minutes and when NTPDirector stops), so a restart keeps it; the time NTPDirector was down is a gap. A server address listed by two gateways is one series, and a gateway's series covers all its addresses (IPv4, IPv6, anycast) on this node.

### Pools, families and the cluster

- Each gateway has its **own pool**, and two gateways may use different servers. A server can be an IP (`10.0.0.124`, `10.0.0.124:1123`, `[2001:db8::123]`) or a host name (resolved each time it is probed).
- A gateway may have an IPv4 and an IPv6 address (one engine per family). NTP servers can be IPv4, IPv6 (`2001:db8::123`, `[2001:db8::123]:1123`) or names.
- A gateway may hold **more than one address per family**, all in the subnet of its VIP: Edit gateway ▸ *More IPv4 addresses* / *More IPv6 addresses* (comma separated, no prefix length; `more_vip4` and `more_vip6` in the file, up to 32 each). They fail over with the VIP, are answered in ARP / neighbor discovery the same way, and answer NTP through the same pool and statistics. The VIP stays the one the nodes find each other by. An address of another subnet is an anycast address instead.
- In a cluster the whole drawing (address, servers) is shared and edited anywhere. The network interface stays per node.
- Two gateways cannot use the same shared address. An anycast address may be on several gateways (see [Anycast addresses and BGP](#anycast-addresses-and-bgp)); it is held while any of them can answer.

### The same thing on the command line

`ntpdir --canvas` prints the same tree and the same colours, and the other commands change it:

```
ntpdir --canvas                                  # tree with status
ntpdir --canvas-add gateway --vip 10.0.0.123/24 --interface eth0 \
     --server 10.0.0.124                        # circle + its starting servers (pool.ntp.org, time.nist.gov, time.google.com, time.cloudflare.com) + this one
ntpdir --canvas-add server --group 100 --server 10.0.0.125
ntpdir --canvas-del server --group 100 --server 10.0.0.125
ntpdir --canvas-add fallback --group 100 --server 0.pool.ntp.org   # used only while every server is down
ntpdir --canvas-set gateway --group 100 --vip6 2001:db8::123/64      # add IPv6
ntpdir --test-vmac --group 100                                # do virtual MACs reach this node? (changes nothing)
ntpdir --canvas-set gateway --group 100 --real-macs on        # no virtual MACs, on every node (off undoes it)
ntpdir --canvas-set gateway --group 100 --label "Office NTP"  # a name instead of the address (--label - clears)
ntpdir --canvas-set gateway --group 100 --max-stratum 6     # this gateway's own health checks (also --max-root-distance,
                                                           #   --max-offset, --fail-threshold); --lb settings goes back to following Settings
ntpdir --canvas-set server --group 100 --server 10.0.0.124 --label ntp-a   # a server's name (also on --canvas-add server; - clears)
ntpdir --canvas-add anycast --group 100 --address 203.0.113.123   # an anycast address (--canvas-del anycast removes one)
ntpdir --canvas-add dnsdirvip --group 100 --address 203.0.113.53  # answer NTP on an anycast address DNSDirector announces (--canvas-del dnsdirvip stops)
ntpdir --canvas-set gateway --group 100 --anycast A,B           # or replace the whole list (--anycast - clears)
ntpdir --canvas-del gateway --group 100 --yes
```

A new gateway gets the group number 100, the next one 101, and so on (`--group N` picks another). Each CLI step is saved at once. In the file it is an `ntp` block inside the group:

```
"ntp": { "servers": ["10.0.0.124", "10.0.0.125"], "fallback_servers": ["0.pool.ntp.org"] }
```

Groups without their own `ntp` block use the top-level one.

## Anycast addresses and BGP

### Anycast addresses

A gateway can carry extra addresses of **any subnet** next to its shared address (`extra_vips`). In the GUI, right-click the gateway circle ▸ *Add anycast address*; each address becomes a pill beside the circle with its own menu. On the command line, use `--canvas-add anycast --group 1 --address 203.0.113.123`, `--canvas-del anycast …`, or `--canvas-set gateway --group 1 --anycast A,B` to replace the whole list.

Anycast addresses are not checked against the interface and do not take part in the election. **Every** node running the gateway puts them on `lo` and answers NTP on them, with the same servers and failover as the shared address, on `listen_port`. They are shared across the cluster and need NTP servers on the gateway.

An address is held only while this node can answer on it: the gateway is running and not paused, the listener is up, and at least one NTP server is healthy. It is also held only while **BGP or OSPF can carry it**: BGP is configured and enabled on the node and at least one neighbor of the address's family has an established session, or OSPF is configured and enabled and an interface has a neighbor in state Full. With neither, or every neighbor of that family down, the address is taken off `lo` and does not answer; it returns within seconds of a session coming up. Otherwise it is taken off `lo`, so the route disappears from your routing daemon. It is added with a 10-second lifetime that NTPDirector renews every 3 seconds, so if NTPDirector crashes or hangs, the kernel removes the address by itself within about 10 seconds instead of leaving a route that nothing answers.

The drawing and `--canvas` show whether each address is announced from the node you are looking at. When the node manages BGP, the pill is **green** when every neighbor of its family has an established session (IPv4 address → IPv4 neighbors, IPv6 → IPv6), **amber** when some do and some do not, and **red** when none does, when it has no neighbor of that family, or when BGP is disabled on the node (Operate ▸ Anycast). A neighbor that is disabled or still connecting counts as not established. With OSPF (below) the same colours count the enabled interfaces that have a neighbor in state Full, and with both protocols the better picture is shown.

### Installed next to DNSDirector: NTPDirector mirrors DNSDirector's gateways

When the DNSDirector is installed on the same host, ntpdir does not use a gateway VIP or anycast addresses of its own. It **piggybacks on DNSDirector**: the Topology shows **one gateway for each gateway of DNSDirector**, with DNSDirector's name, and ntpdir answers NTP on that gateway's shared addresses and anycast addresses. They are read from `/var/lib/dnsdir/dnsdir.conf` (`name`, `extra_vips`, `vip4`, `vip6`, `more_vip4`, `more_vip6`) every few seconds, so a gateway or address DNSDirector gains or loses is followed without a restart.

- The gateways are made, renamed and removed by ntpdir itself to match DNSDirector. All of them use **one list of NTP servers**: add a server to any of them (right-click ▸ *Add NTP server*, or `--canvas-add server --group N`) and the others get it. There is no per-address choice. *New gateway*, *Edit*, *Add anycast address*, *Add DNSDirector address*, renaming and *Delete* are refused on them (GUI, CLI and API), and no other gateway can be added while DNSDirector is present. There is no *Pause* either, on a gateway or on a node: DNSDirector decides where the addresses answer and chrony answers on them either way, so pausing here would stop nothing (the GUI does not offer it; the CLI and API refuse while DNSDirector is installed, and resuming still works). Drain the node or gateway in DNSDirector.
- Gateways ntpdir had of its own stay in the configuration but do not run (no engine, no VIP, no anycast) and show grey with the reason. When DNSDirector is removed they run again and the mirrored ones stop. Standalone, nothing changes. A gateway made by v167 is adopted for the first DNSDirector gateway.
- ntpdir only **listens**. DNSDirector adds, removes and announces the addresses; ntpdir never adds, removes or announces them and never touches FRR. The circle shows the gateway's shared addresses as DNSDirector's does, with its anycast addresses as pills. It is green when this node holds the gateway's anycast addresses (or its shared address) and a server answers, amber when only some are held or some servers are down, grey when this node holds none (the nodes that do answer). A node that does not hold the shared address is not short of anything: DNSDirector holds it on one node of the gateway at a time.
- The mirrored gateways are shared by the cluster like any other. Run them on every node that runs DNSDirector.

### NTP on DNSDirector's anycast addresses

Only when the DNSDirector is installed on the same host. BGP is then DNSDirector's (see below), so ntpdir cannot announce anything itself, but a gateway can **also answer NTP on anycast addresses that DNSDirector announces** (`dnsdir_vips`). In the GUI, right-click the gateway circle ▸ *Add DNSDirector address* lists what DNSDirector announces (read from `/var/lib/dnsdir/dnsdir.conf`, the `extra_vips` of its gateways); on the command line use `--canvas-add dnsdirvip --group 100 --address 203.0.113.53` and `--canvas-del dnsdirvip ...`. The pill sits under the anycast pills.

ntpdir only **listens** on the address. DNSDirector holds it on `lo` and announces it; ntpdir never adds it, removes it or withdraws it, and never touches FRR. chrony answers on the address once DNSDirector has it on `lo`, on the NTP port. The pill is green while DNSDirector has the address on `lo` and a server answers, amber when DNSDirector holds it but no NTP server answers (DNSDirector still announces it, so clients get no answer), and grey while DNSDirector does not hold it, no longer announces it, or is gone; ntpdir looks again every few seconds, so installing or removing DNSDirector needs no restart. An address DNSDirector does not announce is refused (GUI, CLI and API); one already saved stays when DNSDirector goes away and is answered again when it returns. The list is shared by the cluster. An address is either ntpdir's own anycast address or DNSDirector's, and only one gateway may answer on a DNSDirector address.

**Because DNSDirector decides when the address is announced, it knows nothing about NTP health.** If DNSDirector's DNS is up and every NTP upstream is down, the route stays and NTP clients get no answer.

### BGP through FRR

**Not with DNSDirector on the same host.** The DNSDirector manages `/etc/frr/frr.conf` too, and two products rewriting one file would wipe each other's BGP setup. When ntpdir finds DNSDirector installed (`/usr/local/sbin/dnsdir`, `/usr/local/share/dnsdir` or `/etc/systemd/system/dnsdir.service`) it logs that at start-up, leaves FRR, `frr.conf`, the `daemons` file and its own marker alone, treats BGP as off, and refuses to set up or enable BGP (GUI, CLI and API); clearing the settings and disabling still work. BGP settings already in the config are kept but have no effect, and the Anycast pages say BGP is unavailable. The check is made each time, so removing DNSDirector lifts the block without a restart. Anycast addresses themselves still work as plain addresses on `lo`.

NTPDirector can drive FRR on a node so the anycast addresses are announced without any hand-written routing config. In the GUI that is **Configure ▸ Anycast**; the command line is below. It is **per node**: the AS, router ID and neighbors are never replicated, because a node usually peers with its own upstream router. Only the anycast addresses are shared.

![Configure ▸ Anycast: the local AS, router ID, timers and the neighbor table](snaps/anycast.png)

**Turning BGP on.** BGP runs on a node while a local AS number is set. That makes NTPDirector the owner of the node's `/etc/frr/frr.conf`: it renders the whole file, sets `bgpd=yes` and `bfdd=yes` in `/etc/frr/daemons`, and reloads FRR (`systemctl reload frr`; a restart when a daemon is switched on or off). FRR must be installed with its `frr-pythontools` package (the installer adds both). Without it a reload cannot work, so NTPDirector restarts FRR for every change and the sessions drop briefly. An `frr.conf` that NTPDirector did not write is saved once as `frr.conf.pre-ntpdir` before it is replaced. Do not run this on a host whose FRR is managed by something else; they would overwrite each other.

**Turning it off.** The **Enabled** box on a neighbor's row in **Configure ▸ Anycast** shuts that session down and back up (the same as right-click ▸ Disable in Operate ▸ Anycast). Clearing the AS number removes the BGP section and leaves FRR running (the router ID can only be set while an AS is set, and clearing the AS clears it). **Operate ▸ Anycast** does the same without forgetting any setting (*Disable BGP*), and can shut down a single neighbor (`neighbor … shutdown`; the neighbor stays configured). A node that never set an AS never has its FRR files touched.

**Settings.**

- BFD is on for every neighbor.
- BGP keepalive and hold time are settings next to the router ID (default 3 s and 9 s; `--keepalive S --hold S`, `-` for the default). The session uses the lower hold time of the two ends.
- **AS prepend** (Configure ▸ Anycast, a tick box; `--as-prepend on|off`; `as_prepend` in the `bgp` block) adds the local AS three more times to every anycast route the node announces (`set as-path prepend ASN ASN ASN` in the outbound route-maps), so routers prefer the nodes that do not have it. Tick it on the nodes that should be the backup.
- A neighbor can have a **multihop** limit (2–255, eBGP only) for a peer that is not on a connected subnet. FRR then runs BFD to it in multihop mode, so the peer must be set up the same way.

```
ntpdir --bgp                                                    # settings, neighbor and BFD state (with the time a dead node is noticed in), announced addresses
ntpdir --asn 64512 --router-id 192.0.2.10        # --router-id needs an AS, set now or earlier
ntpdir --keepalive 3 --hold 9
ntpdir --as-prepend on                  # the local AS three more times on every announcement (off undoes it)
ntpdir --bgp-neighbor-add 192.0.2.1 --remote-as 64500 --description core
ntpdir --bgp-neighbor-add 2001:db8::1 --remote-as 64500
ntpdir --bgp-neighbor-add 10.0.1.5 --remote-as 64512 --multihop 2   # peer not on a connected subnet (e.g. AWS VPC Route Server)
ntpdir --bgp-neighbor-del 192.0.2.1
ntpdir --asn off                                 # also clears the router id
ntpdir --bgp-disable                             # stop BGP on this node, settings kept (--bgp-enable)
ntpdir --bgp-neighbor-disable 192.0.2.1          # shut one neighbor down, kept (--bgp-neighbor-enable)
```

**What the node does, and no more.**

- **It announces only its anycast addresses.** Each is a `network` statement, and an outbound route-map permits only those prefixes (`/32` and `/128`).
- **It accepts nothing.** An inbound route-map denies every route, so a peer cannot change the host's routing table.
- **An IPv4 address goes to the IPv4 neighbors, and an IPv6 address to the IPv6 ones.** Add a neighbor of each family to announce both.
- **A prefix is in FRR's table only while NTPDirector holds the address on `lo`**, so it is withdrawn when no NTP server answers, the gateway is paused or NTPDirector stops, and within about 10 seconds if NTPDirector is killed (the address lifetime, above). Lower the router's timers to shorten the time your peers need to notice.
- **The neighbor password** is an MD5 TCP session password. It is stored in the config file and its history (root-only), and `--password` on the command line is visible to other users of the host, so the Anycast page is the safer place to set it.

**Where to look.** **Monitor ▸ Anycast** shows each neighbor's session and BFD state, read from FRR every few seconds (`vtysh -c "show bgp summary json"`, `show bfd peers json`), and which anycast addresses are announced. Beside a session's BFD state is the time the neighbor takes to drop this node once it goes silent: the detect multiplier times the slower of this node's transmit interval and the neighbor's receive interval, as negotiated (the hover has the numbers). This node sends BFD at FRR's defaults (every 300 ms, 3 missed packets: 900 ms), so a router with slower timers makes the time longer, but a faster one cannot make it shorter. **Configure ▸ Anycast** (tab *BGP*, the first one) has the AS, router ID and the neighbor table (**+** adds a row, **−** removes the highlighted one).

The generated config looks like this:

```
ip prefix-list NTPDIR-ANYCAST-V4 seq 10 permit 203.0.113.123/32
route-map NTPDIR-OUT-V4 permit 10
 match ip address prefix-list NTPDIR-ANYCAST-V4
route-map NTPDIR-IN deny 10
router bgp 64512
 no bgp default ipv4-unicast
 neighbor 192.0.2.1 remote-as 64500
 address-family ipv4 unicast
  network 203.0.113.123/32
  neighbor 192.0.2.1 activate
  neighbor 192.0.2.1 route-map NTPDIR-IN in
  neighbor 192.0.2.1 route-map NTPDIR-OUT-V4 out
 exit-address-family
```

### OSPF through FRR

Instead of BGP, or together with it, NTPDirector can announce the anycast addresses with **OSPF**: OSPFv2 (`ospfd`) carries the IPv4 addresses and OSPFv3 (`ospf6d`) the IPv6 ones. In the GUI it is the **OSPF** tab of **Configure ▸ Anycast** (the **BGP** tab is the first one); the command line is below. Like BGP it is **per node** and never replicated.

**Turning OSPF on.** OSPF runs on a node while it has at least one interface listed. The settings are the **router ID** (an IPv4 address, unique among your routers; it is required once there is an interface and is saved with the first one), the **hello** and **dead** interval (FRR's 10 and 40 seconds when empty), the **metric** the announced addresses carry (FRR's 20 when empty; give a node a higher one to make it the backup), and per interface the **area** (empty is 0), the **link type** (default, point-to-point or broadcast) and an optional OSPFv2 MD5 **key** (up to 16 characters; OSPFv3 does not use it). NTPDirector then renders the OSPF part of `/etc/frr/frr.conf` next to any BGP part, sets `ospfd=yes`, `ospf6d=yes` and `bfdd=yes` in `/etc/frr/daemons` and reloads FRR (a restart when a daemon is switched on or off).

**The OSPF daemons run only while OSPF is set up.** `ospfd` and `ospf6d` are `no` in `/etc/frr/daemons` until the first interface is added, and are switched back to `no` (and FRR restarted) when the last interface is removed or **Disable OSPF** is pressed in Operate ▸ Anycast. `bgpd` follows BGP in the same way, and `bfdd` stays on while either protocol is in use. A node that uses neither never has its FRR files touched.

**Posture.** As with BGP, the node announces its anycast addresses and nothing else: connected routes are redistributed into OSPF through a route-map that permits only those addresses (`redistribute connected metric-type 1 route-map NTPDIR-OSPF-V4`, and `-V6` for OSPFv3), so an address exists in OSPF only while NTPDirector holds it on `lo`. Nothing is taken in: a route-map on zebra's OSPF routes (`ip protocol ospf route-map NTPDIR-OSPF-IN`, `ipv6 protocol ospf6 …`) denies every route, so a neighbor cannot change this host's routing table. The networks of the OSPF interfaces themselves are part of OSPF and are advertised as usual. **BFD** is on for every interface.

**Both protocols.** An address is held on `lo` while **BGP or OSPF** can carry it: for OSPF, when an enabled interface has a neighbor in state **Full** (OSPFv2 for an IPv4 address, OSPFv3 for IPv6). The Topology pill shows the better of the two pictures: green when every enabled interface has a Full neighbor, amber when some do, red when none does or OSPF is disabled.

**Turning it off.** Remove all the interfaces: the OSPF part leaves `frr.conf`, `ospfd` and `ospf6d` go back to `no`, and the router ID is cleared with them. **Operate ▸ Anycast** (*Disable OSPF*) does the same without forgetting any setting, and the **Enabled** box of an interface (or right-click ▸ Disable) makes just that interface passive: no hellos, no neighbors, still configured.

**Not with DNSDirector on the same host.** The same rule as for BGP: when DNSDirector is installed, ntpdir leaves FRR alone, treats OSPF as off and refuses to set it up or enable it (clearing the settings still works); the Anycast pages say OSPF is unavailable.

```
ntpdir --ospf                                                    # settings, neighbor state, announced addresses
ntpdir --ospf-router-id 192.0.2.10 --ospf-interface-add eth0     # the router id is saved with the first interface
ntpdir --ospf-interface-add eth1 --ospf-area 0.0.0.1 --ospf-network point-to-point --ospf-key SECRET
ntpdir --ospf-hello 10 --ospf-dead 40 --ospf-metric 100          # - goes back to the default
ntpdir --ospf-interface-del eth1                                 # the last one turns OSPF off
ntpdir --ospf-disable                                            # stop OSPF on this node, settings kept (--ospf-enable)
ntpdir --ospf-interface-disable eth0                             # make one interface passive, kept (--ospf-interface-enable)
```

**Where to look.** **Monitor ▸ Anycast** shows the OSPF neighbors per interface (`show ip ospf neighbor json`, `show ipv6 ospf6 neighbor json`) with their state and BFD, on its own **OSPF** tab (the BGP neighbors are on the **BGP** tab). **Operate ▸ Anycast** has the same two tabs. The generated OSPF part of `frr.conf` looks like this:

```
route-map NTPDIR-OSPF-V4 permit 10
 match ip address prefix-list NTPDIR-ANYCAST-V4
route-map NTPDIR-OSPF-V6 permit 10
 match ipv6 address prefix-list NTPDIR-ANYCAST-V6
route-map NTPDIR-OSPF-IN deny 10
!
interface eth0
 ip ospf area 0.0.0.0
 ipv6 ospf6 area 0.0.0.0
 ip ospf network point-to-point
 ipv6 ospf6 network point-to-point
 ip ospf bfd
 ipv6 ospf6 bfd
!
router ospf
 ospf router-id 192.0.2.10
 redistribute connected metric-type 1 route-map NTPDIR-OSPF-V4
!
router ospf6
 ospf6 router-id 192.0.2.10
 redistribute connected metric-type 1 route-map NTPDIR-OSPF-V6
!
ip protocol ospf route-map NTPDIR-OSPF-IN
ipv6 protocol ospf6 route-map NTPDIR-OSPF-IN
```

### Cloud use (untested)

Clouds block multicast and ignore virtual MACs, so the gateway VIP cannot be reached there (real-MAC mode lessens the second problem, not the first). The anycast addresses can: they are plain `/32` routes announced over BGP. A possible setup follows, **not tried in any cloud**:

1. Give a gateway a VIP that is an **unused address in the node's own subnet** (a gateway only starts when the node has an address in the VIP's subnet), and list **every node's address** under *Neighbors (unicast mode)* so the nodes find each other without multicast. The list is shared, so you fill it in once. The VIP forms but nobody uses it.
2. Add the anycast addresses to that gateway and announce them with BGP (Configure ▸ Anycast). For a peer that is not on a connected subnet, such as an AWS VPC Route Server endpoint, set the neighbor's **Multihop** (usually 2); the peer must use multihop BFD as well.
3. The gateway joins the election only after its NTP servers answer, and an anycast address is announced only while a server answers.
4. In AWS, also turn off source/dest check on the instances, and allow BGP (TCP 179) and BFD (UDP 3784 and 4784) in the security groups.

## Gateway roles, virtual MACs and real-MAC mode

This section is the detail behind [How it works](#how-it-works), for when you need to know exactly what the nodes do on the wire.

### The gateway key, clocks and replay

Every packet of the election protocol is signed with the gateway's **HMAC shared key** (Configure ▸ Gateways), so a machine without the key cannot take part. Anyone who has the key can take over the gateway, so use a long random one: a new gateway starts with a random 32-character key, and a gateway whose key is well known (`ntpdir`, `dgw`, `change-me`) or shorter than 12 characters is named in the log, by `--canvas` and in red beside the field in Settings. Changing the key there is pushed to every node by the cluster and restarts the gateway on each; for a moment the nodes do not hear each other, so do it at a quiet time.

Since protocol version 3 every packet also carries the sender's clock (Unix milliseconds) under the signature. A node drops a packet whose clock is more than 30 seconds from its own, and a packet that is not newer than the last one it took from the same sender, so a recorded packet cannot be played back. Keep the nodes' clocks in step with NTP; a node whose clock is off is named in the log once a minute ("is N s off this node's clock"). **Version 3 nodes and version 2 nodes (ntpdir v77 and earlier) do not hear each other**, so while a cluster is being updated a gateway can have more than one controller until all its nodes have the new version; update them close together.

### The VIP on controllers and forwarders

The AGC owns the VIP on its macvlan. An AFN is reached through its vMAC, but the kernel only accepts traffic for addresses it owns. So an AFN adds the VIP to `lo` as a /32 (/128) and sets `arp_ignore=1` and `arp_announce=2` on the parent interface and its macvlan, so it never answers or advertises ARP for the VIP. The AGC stays the only ARP and neighbour-solicitation authority.

### Who is controller

The node that is controller stays controller. A node that joins or restarts becomes a forwarder even when its priority is higher or its address sorts higher. It takes the role only if it has **preemption** enabled (the Settings switch) and outranks the controller, or if two controllers meet and one must give way. So after a node is restarted, the roles stay as they fell, instead of moving twice.

The controller marks its hellos with a flag (bit 3). A node that took over keeps its old slot number, so slot 1 alone no longer tells a joiner who the controller is. A leaving node sets bit 2.

### Slots and virtual MACs

A slot is one MAC (`00:1a:7c:<group>:<slot>:00`) on the wire, whichever address family uses it. A node takes the same slot in IPv4 and IPv6 when it can, and never one that a node it hears (in either family) already has.

A controller that gives way to a better one moves to a free forwarder slot. Two forwarders that picked the same slot settle it by rank (the lower one moves). The IPv4 and IPv6 sides of a node share the interface of a slot, which is removed only when neither uses it any more. The two families elect their controllers separately and may pick different nodes; the IPv6 controller then moves off slot 1 to a free slot, so no MAC is ever on two nodes.

### Real-MAC mode (no virtual MACs)

Virtual MACs need the network to deliver frames addressed to a MAC that is not the NIC's own. A VMware port group with promiscuous mode off drops them, and so do clouds that allow one MAC per interface. For those networks, a gateway has a setting, **Use real MAC addresses** (Configure ▸ Gateways; `real_macs` in the file; `--configure`). It is shared by the cluster, and changing it restarts the gateway.

It is **on for a gateway you create** (first start, Add gateway, `--canvas-add gateway`, `--configure`), because most networks need it. A gateway that already existed keeps the setting it had (a file that does not say `real_macs` means off), so an upgrade changes nothing. Off is the older way: a virtual MAC per node, which fails over without depending on the neighbors (see the last point below).

In real-MAC mode, everything above is replaced as follows:

- **No macvlan, no slot MAC.** Every node, the controller too, holds the VIP on `lo` and has `arp_ignore=1` and `arp_announce=2` set on the real interface (put back when the gateway stops).
- **The controller still answers** ARP and IPv6 neighbor solicitations for the VIP, and still picks a node by the load-balancing method. The answer names the **real MAC** of the node it picked: its own MAC for its own slot, and also for any node whose MAC it does not know yet (it holds the VIP too, so that is always right). It is sent from the controller's own MAC.
- **The controller learns the real MACs** without any change to the gateway protocol: from an ARP a node sends, from any IPv6 frame from a node's link-local address, and by asking (an ARP request or a neighbor solicitation of its own) for the ones it has not heard, again every minute. Nodes of any version take part.
- **A real MAC cannot be taken over.** When a node dies or leaves, the controller announces the VIP at its own MAC with an unsolicited ARP (or neighbor advertisement), now and twice more within a second. Neighbors that honor one repoint at once; the others keep sending to the dead node until their ARP entry ages out (a Palo Alto's default is 30 minutes). Check how your firewalls treat it, and turn the setting off for a gateway whose neighbors do not honor one. A planned stop gives the announcement a head start, because the leaving node stays up for a moment after the controller has been told.
- **The vMAC column** of Monitor ▸ Gateways shows real MAC addresses (the controller knows all of them; a forwarder only its own).

![Monitor ▸ Gateways: roles, slots and MACs of every node, and the state of each gateway's NTP listener](snaps/gateways.png)

## The web GUI

Everything the command line does is also in a browser, over HTTPS on port **12380** (`web.listen`), on each node's own address, and on every gateway address (VIP, further shared address, anycast address) on `ntp.mcp_port` (443 by default), where a sign-in holds on whichever node answers. Set `web.gateway_gui` to `false` (Configure ▸ Web GUI) to keep those addresses to `/mcp` only. Port 12380 itself refuses a connection that arrives on a gateway address, and a piggyback gateway's addresses are DNSDirector's, so the console is not served there. The page follows the system light or dark theme automatically. The **?** at the top right of every page opens a slide-out help panel for the screen you are on. Every screen has a panel of its own, and so does every tab and sub-tab (for example Configure ▸ NTP ▸ Security, and the Google, Microsoft and OpenID Connect tabs of Users ▸ SSO); the panel changes when you change tab. Each panel says what the screen is for, what you can do on it, the steps for the usual jobs, every field, and the command-line equivalents.

Saving applies immediately, with the same hot reload as editing the file.

![The sign-in page](snaps/login.png)

### Signing in

**Login** is backed by PAM: a user may log in if PAM accepts their password *and* they are a member of the `ntpdir` group.

```
groupadd ntpdir
usermod -aG ntpdir alice
cp contrib/pam.d/ntpdir.debian /etc/pam.d/ntpdir     # or ntpdir.rhel
```

Without `/etc/pam.d/ntpdir`, PAM falls back to its `other` policy, which usually denies everything. The help panel has a **Find** box at its top: every match in the page's help is marked, Enter goes to the next one (Shift+Enter the one before) and Esc empties the box. `root` is not special: add it to the group if you want it to log in. Removing a user from the group ends their session within a minute.

For Active Directory (or any directory that sssd serves), see [Signing in with Active Directory](#signing-in-with-active-directory) below.

The PAM binding uses cgo, so build natively with `libpam0g-dev` (Debian and Ubuntu) or `pam-devel` (RHEL) installed. A build without cgo, including any cross-compile, has no PAM, so it **refuses to start the GUI** rather than serve it unauthenticated. The daemon and the command line work normally.

### Signing in with Active Directory

Accounts do not have to be local. A node that is joined to an Active Directory domain (Samba AD or Windows AD) with sssd sees the domain's users and groups through the operating system, and ntpdir signs them in through the same PAM service as a local user: it has no LDAP code of its own and stores no directory password. Tested with a Samba AD domain controller and `realm join`. Do the steps on **every** node: the login groups are a per-node setting, and each node must be joined.

**1. Join the node to the domain.** The node needs DNS that can find the domain controller, and a clock within five minutes of it.

```
# Debian / Ubuntu
apt install realmd sssd sssd-ad adcli sssd-tools krb5-user libpam-sss libnss-sss pamtester
# RHEL / Rocky / Alma
dnf install realmd sssd adcli oddjob-mkhomedir krb5-workstation samba-common-tools pamtester

realm discover example.com
realm join -U Administrator example.com
```

**2. Settings in `/etc/sssd/sssd.conf`**, in the `[domain/example.com]` section that `realm join` made, then `systemctl restart sssd`:

```
use_fully_qualified_names = False      # sign in as  alice,  not  alice@example.com
fallback_homedir = /nonexistent        # these accounts only sign in here
default_shell = /sbin/nologin
```

**3. Make a group in the directory.** Create a group called `ntpdir-users` in Active Directory and put the people who may sign in in it. Give it a different name from the local `ntpdir` group the installer creates: the local group is looked up first, so a directory group with the same name would be hidden by it and its members could not sign in.

The **Login groups** setting (Configure ▸ Web, or `web.group` in `ntpdir.conf`) takes several groups separated by commas; a member of any of them may sign in, and a group that does not exist on a node is skipped. A new installation has `ntpdir,ntpdir-users`: the local group, which the Users page manages, and the directory group, which is managed in the directory. An existing configuration is not changed by an update. In a cluster the setting is shared: set it on any node (after every node is updated) and the others follow. The setting is live; people who are not in a listed group are signed out within a minute.

**Read-only access.** The **Read-only groups** setting (Configure ▸ Web, or `web.read_group` in `ntpdir.conf`) takes groups in the same form as the login groups; the default is `ntpdir-ro`, the local group the installer creates (`--add-ro-user NAME` adds someone to it; an empty setting turns read-only access off). A member of one of them who is in none of the login groups can sign in and look at every page, but cannot change anything: every save, button and action is refused (HTTP 403, with a message), and Sign out still works. Keys and passwords in the configuration are shown as `(hidden)` and the saved configuration versions cannot be opened or downloaded. **Users page:** choose *Read-only* under Access when adding a user or adding an existing account, or change an existing user's Access and Save; it moves the account between the login group and the first local read-only group, on every node of the cluster. A directory group (for example `ntpdir-ro-users` in Active Directory, added to the setting after a comma) is managed in the directory. A member of a login group keeps full access. The setting is shared by the cluster and is live (a signed-in person moves to or from read-only within a minute). The command line and the local socket are not affected: they are for the administrator of the machine.

**4. Group policy.** sssd applies the domain's group policy (GPO) at the account step of PAM and refuses every PAM service that has no logon right, and `ntpdir` is not one it knows: the password is accepted and the sign-in still fails with `pam account check (password accepted): Permission denied`, even though ssh works. When the daemon starts it looks for this, and if it finds an AD domain in `sssd.conf` that enforces group policy without a mapping for its PAM service it adds the line below to that domain's section, keeps the old file as `sssd.conf.ntpdir.bak` (once) and restarts sssd:

```
ad_gpo_map_interactive = +ntpdir
```

DNSDirector and ntpdir on the same host each add their own item to the same line. A domain that is defined only in a `conf.d` snippet is not edited; the log says what to add. A domain with `ad_gpo_access_control` set to `permissive` or `disabled`, or one that is not Active Directory, needs nothing.

**In a container (LXC, Proxmox).** An unprivileged container has only the user IDs of its `uid_map` (usually 0–65535; see `/proc/self/uid_map`), and sssd makes the IDs of AD users from 200000 up, which do not exist there: the password is accepted and the sign-in fails anyway. When the daemon starts in such a container, and an AD domain in `sssd.conf` has no `ldap_idmap_range_*` of its own, it adds these lines to the domain's section, stops sssd, deletes its cache (`/var/lib/sss/db`, `/var/lib/sss/mc`, which hold the IDs it made), and starts it again:

```
ldap_idmap_range_min = 10000
ldap_idmap_range_max = 60000
ldap_idmap_range_size = 50000
```

Use the same range on every node, so a user has the same ID everywhere; a node that is not in a container keeps sssd's default unless you set these lines on it too. A range you set yourself is never changed, and a container whose map is smaller than 60000 only gets a warning in the log. Changing the range changes the IDs of every directory user and group on the node. 50000 IDs cover directory objects with a relative ID (the last part of the SID) up to 50000.

**5. Check from the shell** before the GUI:

```
sss_cache -E
id alice                                   # lists ntpdir-users
getent group ntpdir-users                    # lists its members
pamtester ntpdir alice authenticate acct_mgmt  # both steps must succeed
```

Then sign in with the name `id` prints (`alice` with the setting above). When it does not work, the reason is in the log (`journalctl -u ntpdir | grep 'login failed'`); the login page gives one message for every cause:

| The log says | Meaning |
|---|---|
| `authentication failed: pam: Authentication failure` | wrong password, or the PAM service file `/etc/pam.d/ntpdir` does not use sssd |
| `authentication failed: pam account check (password accepted): Permission denied` | sssd refused the service: group policy (step 4), `simple_allow_groups`, or an `ldap_access_filter` |
| `group lookup failed` / `not a member of group` | the user or the group is not visible to the operating system: look at `id` and `getent group`, and remember that sssd caches (`sss_cache -E`) |

A directory account keeps its password and expiry date in the directory. **Add an existing account…** on the Users page can still add one by name to the local group (instead of using a directory group); the password and expiry buttons then refuse it, and Disable removes it from the group as for any account. Changes to a person's groups in the directory take effect when sssd's cache refreshes; a session that is open is re-checked about once a minute.

### Which page does what

| CLI | Web GUI |
| --- | --- |
| `--canvas`, `--canvas-add`, `--canvas-del` | Topology page (draw gateways and servers; live colours) |
| `--canvas-add node` / `--canvas-del node` `--group N` `--node NODE` | Topology page: right-click the gateway ▸ **Add node** / right-click a node ▸ **Remove from this gateway** |
| `--server-stats ADDR` `[--stats-range 1h\|1d\|7d]` | Topology page: right-click a server ▸ **Statistics** (latency and loss graphs) |
| `--canvas-move server\|anycast` `--group N` `--server ADDR` `[--address ADDR]` `--to N` | Topology page: drag a server left/right or an anycast address up/down |
| `--host-lookup IP\|NAME` | Add NTP server form: the Name is filled in from the address (reverse DNS), or the address from a name |
| `--gateway-stats GROUP` `[--stats-range 1h\|1d\|7d]` | Topology page: right-click the gateway circle ▸ **Statistics** (answer time, errors, availability, requests) |
| `--show-gateways`, `--show-neighbors` | Gateways page (roles, slots, vMACs, NTP listener state) |
| `--node-rename NAME` | Topology: right-click a node ▸ **Rename** (the host name and its `/etc/hosts` entry) |
| `--schedule`, `--schedule-history`, `--schedule-set JSON`, `--schedule-del ID`, `--schedule-run ID` | Operate ▸ **Scheduler** (the tasks, their history on this node; New / right-click ▸ Edit, Copy, Paste, Run now, Disable, Delete) |
| `--assert-agc` | Operate ▸ Node ▸ **Gateway controller**: "Make this node the gateway controller" (asks to confirm) |
| `--cluster-status` | Monitor ▸ Cluster (the members) |
| `--show-ntp` | NTP tab (chrony's state, each server's health and role in chrony) |
| `--show-config`, `--configure` | Configure pages (form; every edit saves and applies at once) |
| `--versions`, `--version-show/-diff/-snapshot/-restore/-export`, `--config-import` | Operate ▸ **History** (every saved version; diff, restore, download, upload, snapshot) |
| `--users`, `--user-add`, `--user-grant`, `--user-revoke`, `--user-passwd`, `--user-expiry`, `--user-del` | Configure ▸ Users |
| `--tls-status/-install/-csr/-revert/-regenerate` | Configure ▸ Web GUI (certificate) |
| `--cluster-status/-token/-join/-promote/-remove/-unremove/-leave/-sync` | Cluster tab |
| `--update-status/-history/-upload/-apply/-push` | Upgrade tab (stats at the top, upload, a paged History of every update event (`--update-history` prints them all; `--update-status` the newest 50), Nodes card: tick members, **Update this node now** / **Update N selected**) |
| `--update-auto` | Configure ▸ Settings ▸ **Upgrades** tab |
| `--update-repo` | Configure ▸ Settings ▸ **Upgrades** tab (Online repository) |
| `--update-cancel` | command line only (the Upgrade tab shows what is queued) |
| `--stats-clear` `[--all-nodes]`, `--scan ADDR`, `--ping ADDR\|NAME`, `--traceroute ADDR\|NAME` | Statistics page: **Clear**; right-click a client ▸ **Scan**, **Ping**, **Traceroute** |
| `--stats` `[--stats-range now\|1h\|1d\|7d\|30d] [--stats-outcome KIND] [--stats-client ADDR \| --stats-server ADDR] [--all-nodes]`, `--whois ADDR` | Statistics page (Monitor); `--whois` is right-click ▸ **Whois** |
| `--host` `[--host-range 1h\|1d\|7d\|30d] [--all-nodes]` | Monitor ▸ Node page; `--all-nodes` is the Node menu's **Cluster** entry (also on Statistics) |
| `--capture IFACE` `[--capture-seconds N] [--capture-filter EXPR] [--capture-file FILE] [--all-nodes] [--group N]`, `--capture-interfaces` | Capture page (Monitor); `--all-nodes` is the Node menu's **Cluster** entry there, `--group N` (with `--capture -`) its **Gateway** entries |
| `--tshoot` `[--all-nodes] [--tshoot-file F]` | Log page ▸ tshoot |
| `--log` `[--log-min LEVEL] [--log-grep WORDS] [--log-since 6h] [--log-lines N]` | Log page (Monitor) |
| `--power restart\|shutdown\|cancel\|status` `[--in MIN \| --at HH:MM]` | Operate ▸ Node ▸ **Host** |
| `--node-pause`, `--node-resume`, `--node-status` | Operate ▸ Node ▸ **Maintenance** (Pause / Resume this node) |
| `--bgp-disable`, `--bgp-enable`, `--bgp-neighbor-disable ADDR`, `--bgp-neighbor-enable ADDR` | Operate ▸ Anycast (Disable / Enable BGP, and per neighbor) |
| `--ospf`, `--ospf-router-id`, `--ospf-interface-add NAME` `[--ospf-area A] [--ospf-network T] [--ospf-key K]`, `--ospf-interface-del NAME`, `--ospf-hello`, `--ospf-dead`, `--ospf-metric` | Configure ▸ Anycast ▸ OSPF |
| `--ospf-disable`, `--ospf-enable`, `--ospf-interface-disable NAME`, `--ospf-interface-enable NAME` | Operate ▸ Anycast (Disable / Enable OSPF, and per interface) |
| `--syslog`, `--syslog-server`, `--syslog-protocol`, `--syslog-facility`, `--syslog-format`, `--syslog-ca`, `--syslog-tls-insecure`, `--syslog-disable`, `--syslog-enable`, `--syslog-test` | Configure ▸ Settings ▸ Logs (Syslog card) |
| `--dnsreg`, `--dnsreg-key`, `--dnsreg-domain`, `--dnsreg-server`, `--dnsreg-interval`, `--dnsreg-ttl`, `--dnsreg-skip`, `--dnsreg-enable`, `--dnsreg-disable`, `--dnsreg-now`, `--dnsreg-remove` | Configure ▸ Settings ▸ DNS |
| `--lldp-enable`, `--lldp-disable` | Configure ▸ Settings ▸ General ▸ Neighbor discovery |
| `--lldp` | Monitor ▸ Node (LLDP neighbors card; the state of lldpd also beside the box on Configure ▸ Settings ▸ General ▸ Neighbor discovery) |
| `--version`, `--help` | version in the header; the **?** at the top right of every page opens a slide-out help panel for that page or tab (what it is for, the steps for the usual jobs, every field, and the command-line equivalents) |

### TLS and security notes

**TLS.** With no certificate configured, a self-signed one is generated next to the config file (`ntpdir-web.crt` and `.key`, key mode 0600) and renewed at start-up when it is within 30 days of expiry. Your browser will warn until you install a real certificate; see [The GUI certificate](#the-gui-certificate).

**Exposure.** The GUI can reconfigure a daemon that runs as root and listens on all interfaces by default. Bind it to a management address (`"listen": "10.0.0.5:12380"`) or firewall the port.

**Sessions and cookies.** Sessions are kept in memory and saved to `sessions.json` in the state directory (mode 0600, only a SHA-256 of each cookie), so an upgrade or a restart of the daemon does not sign anyone out; the idle timeout and the 12 hour limit still apply. Changing the GUI listen address does sign everyone out. A user's sessions also end when that user's password changes, the account is deleted or it expires. Cookies are HttpOnly, Secure and SameSite=Strict, named with the `__Host-` prefix. Every change carries a CSRF token, and a strict CSP (no inline script) is in force.

**Failed logins** are limited. By default, 3 wrong passwords within 1 minute lock that address, and that address together with that user name (never the user name alone), out for 15 minutes. All three numbers are on Configure ▸ Web GUI (`web.max_failed_logins`, `web.failed_login_window_minutes`, `web.lockout_minutes`). A failed login gets one message that does not say what was wrong, which group is needed, or how many tries are left, because that would give a guesser a target. Only once an address is locked out does the login page say "Too many failed attempts." and disable its form until the lockout ends.

**LDAP sign-in (Samba 4 / Active Directory).** Configure ▸ Users ▸ LDAP lets people sign in on the ordinary login form with a directory account. The host's accounts are tried first, then the directory. Keys in the `web` block: `ldap_servers` (list of `ldaps://host:636` or `ldap://host:389` addresses, up to 8, tried in order; `ldap://` requires StartTLS and a password is never sent unencrypted), `ldap_skip_verify` (accept any server certificate: encrypted but not authenticated; off by default and logged), `ldap_bind_dn` and `ldap_bind_password` (a read-only service account), `ldap_base_dn`, `ldap_rw_group` and `ldap_ro_group` (a group name or DN; nested groups count; both means full access). The user is found by `sAMAccountName` or `userPrincipalName`, must be enabled, and the password is checked last by binding as that user. Sessions are rechecked each minute; an unreachable directory leaves them in place. Filters are built from escaped values, empty passwords are never sent, computer accounts and ambiguous names are refused. The Test box tries a lookup and lists the steps. The bind account is optional: with `ldap_bind_dn` and `ldap_bind_password` both empty each person binds as themselves (`alice` becomes `alice@` plus the domain of `ldap_base_dn`; `alice@example.lan` and `EXAMPLE\alice` are used as typed) and their own groups are read, but sessions are then not rechecked. The OpenID Connect provider has a matching `sso_oidc_skip_verify`.

**Single sign-on (Google, Microsoft Entra ID, any OpenID Connect provider).** Besides the system password, the login page can offer **Sign in with Google** and **Sign in with Microsoft** (OpenID Connect, authorization code flow with PKCE, nothing outside the standard library). Set it up under Configure ▸ Users ▸ SSO, or in the `web` block: `sso_google_client_id` and `sso_google_client_secret`; `sso_entra_tenant` (the Directory/tenant GUID), `sso_entra_client_id` and `sso_entra_client_secret`; `sso_oidc_name`, `sso_oidc_issuer`, `sso_oidc_client_id` and `sso_oidc_client_secret` for your own OpenID Connect provider (Authentik, Keycloak, Authelia, Zitadel; the issuer is its https address, tokens must be signed RS256 and the address verified, and a private certificate authority must be in the host's trust store); `sso_users`, one `alice@example.com rw`, `bob@example.com ro` or `carol@example.com rw google` per entry (no level means `ro`; a provider, `google`, `microsoft` or `oidc`, admits the address through that provider only, none means any); and optionally `sso_base_url` (`https://name:port`) when the provider should always send the browser back to one address. Register the console with the provider as a web application and give it the redirect URI `https://THIS-NODE:12380/api/sso/callback` (Google Cloud Console ▸ APIs & Services ▸ Credentials ▸ OAuth client ID; Entra ▸ App registrations ▸ Web, with a client secret's Value). A provider appears on the login page only when all its values are filled in. Only the addresses on the `sso_users` list get in, whatever account they use; the ID token's signature, issuer, audience, expiry and nonce are checked, Microsoft accounts must belong to the configured tenant, and Google addresses must be verified. SSO sessions are checked against the list every minute, so removing an address ends them and `rw` to `ro` makes them read-only. The settings are shared by the cluster and the secrets are hidden from read-only accounts. Each node needs HTTPS access to `accounts.google.com` or `login.microsoftonline.com`. The password login stays available either way. The settings are edited in the GUI or with `--config-import`; there is no separate command line for them.

**Passwords** set on the Users page must have at least 8 characters (`web.min_password_length`, 1–128; absent or 0 means 8).

**Management commands** (everything under `--versions`, `--tls-*`, `--cluster-*`, `--update-*`, and `--assert-agc`) go over the local status socket, which only root may use (file mode plus `SO_PEERCRED`).

## Users

Configure ▸ Users (or `ntpdir --users`) manages the accounts that may sign in to the GUI: the members of the GUI group (`ntpdir`, or `web.group`). They are ordinary operating-system accounts on the node, managed with `useradd`, `usermod`, `userdel` and `chpasswd`, so PAM stays the single place passwords are checked. A new account has no shell and no home directory and exists only to sign in. Each account can have an expiry date, and the operating system refuses it from that day.

The accounts are listed on the left. Pick one to change it on the right: type a new password and/or change the expiry date and press **Save** (leave the date blank and the account never expires). **Disable** takes the account out of the group while keeping it, and **Delete** removes it. **+ New** and **Add an existing account…** open their forms in the same place.

![Configure ▸ Users: the accounts on the left, the chosen account on the right](snaps/users.png)

```
ntpdir --users
ntpdir --user-add alice --expires 2027-06-30     # asks for the password
ntpdir --user-passwd alice
ntpdir --user-expiry alice --expires never
ntpdir --user-grant bob                          # an account that already exists joins the group
ntpdir --user-revoke bob                         # leaves the group; the account is kept
ntpdir --user-del alice
```

**The rules.**

- Names are 1–32 lower-case letters, digits, `_` or `-`.
- Passwords go to `chpasswd` on its standard input, never on a command line.
- *Add user* never touches an account that already exists. **Add an existing account…** (`--user-grant`) puts one in the group with `usermod -aG` and, on the other nodes, adds it where it exists and creates it with the same password hash where it does not.
- **Disable** (`--user-revoke`) takes any member out with `gpasswd -d` and keeps the account. It is refused for yourself, for the last account, and for one that is a member only as its primary group.
- Only members of the group can be changed. `root` is never listed or changeable, and neither the signed-in user nor the last account that can sign in can be deleted.
- Any member can manage the others, which is the same power they already have over the daemon. Every change is logged with who made it. The installer adds the user who ran it to the group.

**In a cluster, every change applies to every node.** Add, delete, password and expiry are made on the node you are on and sent to the others over the cluster channel as the password *hash*; the password itself never leaves the node that received it. The reply says on how many nodes the change was applied and names any that were not (a node that was down misses the change, and the CLI exits with 2). To bring such a node in line, set the password again (that re-sends the whole account and creates it where it is missing), or repeat `--user-del` (a node where the account is already gone accepts it). A node never takes over an account that already exists there outside the GUI group.

**A node that joins a cluster gets the cluster's accounts.** Right after joining, it copies the GUI-group accounts (name, password hash, expiry) from the node it joined through. An account that already exists on the new node is left exactly as it is, and accounts with no password are not copied. If that fails, the join still succeeds and the log says so; set a password again to send it.

## Config history

Every change to the configuration, whether from the GUI, the CLI, a cluster sync or a hand edit of the file, is stored as a version in `/var/lib/ntpdir/versions` (one JSON file each; the newest 200 are kept). A version records when it happened, who made it (`alice`, `cli:root`, `file edit`, `cluster sync` and so on) and a one-line summary such as `NTP settings: probe_interval_ms 5000 → 7777`. Secrets (keys) never appear in summaries, and identical saves are not recorded again.

![Operate ▸ History: every saved version, with who made it and what changed](snaps/history.png)

```
ntpdir --versions                         # list
ntpdir --version-diff 1790827200558       # that version → live config
ntpdir --version-diff A..B                # two versions
ntpdir --version-snapshot --note "before the VIP change"
ntpdir --version-restore 1790827179815    # applies it; the live config is saved first
ntpdir --version-export [ID] > ntpdir.conf  # download
ntpdir --config-import ntpdir.conf          # validate and apply a file
```

In the GUI, **Operate ▸ History** lets you view a version, diff it against the live config, the previous version or two selected ones, restore, download, upload and snapshot. A snapshot note can only be given on the command line. In a cluster, restoring changes the shared part through the primary, like any other edit.

## The GUI certificate

`web.cert_file` and `web.key_file` take precedence, and are re-read when the files change, so a renewal needs no restart. Without them you can manage the certificate at runtime, under Configure ▸ Web GUI or with the commands below.

![Configure ▸ Web GUI: the certificate card, the listen address and the login limits](snaps/web-certificate.png)

```
ntpdir --tls-status
ntpdir --tls-csr --cn gw.example.com --san gw.example.com,10.0.0.5   # key stays on the node
ntpdir --tls-install --cert-file gw.pem --key-file gw.key             # key optional after a CSR
ntpdir --tls-revert                                                   # back to self-signed
ntpdir --tls-regenerate                                               # new self-signed
```

An installed certificate is checked (chain order, key match, validity, server auth, names) and served from the next connection on, with no restart and no logout. The order of precedence is: files named in the config, then the installed certificate (or the one replicated from the cluster), then self-signed. The GUI warns when the certificate expires within 30 days. The primary's certificate is copied to every member, and reverting it on the primary reverts them all.

## Clustering

Clustering is for **management only**. It keeps the settings of several NTPDirector nodes in step and lets you update them together, and it is independent of the AGC/AFN election. It is always on: every node is the primary of a cluster of one until it joins another. The only settings are:

```
"cluster": {"listen": ":12381", "self": "10.0.0.5:12381"}
```

`self` is the address the other nodes use to reach this node. Open TCP **12381** between the nodes.

The gateway protocol (election, heartbeats) uses UDP **12382** and the multicast groups `224.1.3.123` and `ff02::1:123`; open UDP 12382 between the nodes. These differ from the DNSDirector's (4729, `224.1.3.7`, `ff02::1:307`), so both products can run on one host, provided their gateway ids differ. BGP is not available in ntpdir while DNSDirector is installed (see below), so only DNSDirector can announce anycast addresses.

![Monitor ▸ Cluster: the members, their role, address, version and whether they have caught up](snaps/cluster.png)

### How nodes reach each other

Nodes are reached by **every address they have**, not by one name. `self`, the host name, and all the node's IPv4 and IPv6 addresses (link-local and loopback excluded) go into the join code and are shared between members. The joining node tries them in order until one answers, and every later request tries the IP address that last worked first, then the rest.

IP addresses are tried before names, and a name is looked up for at most 2 seconds. Each node saves the addresses its peers report about themselves with the member list, so cluster traffic keeps working while a name cannot be resolved (the gateway being paused on every node, say), and also right after a restart. Addresses are re-read at every sync, so a changed IP is picked up on its own.

### Joining and roles

One node is the **primary** and the rest are **replicas**. A new node is the primary of a cluster of one. To join:

1. On any member, run `ntpdir --cluster-token`. It prints a join code (single use, valid for one hour).
2. On the new node, run `ntpdir --cluster-join 'ntpdir-join-v1:…'`. In the GUI, use Cluster tab ▸ Create join code / Join.

Joining replaces the new node's *shared* settings with the cluster's, after saving a snapshot of what it had. A node cannot join a cluster while it has the same cluster address (`cluster.self`) as a member, for instance a cloned machine: both sides refuse, and the message says to give the new node its own address first.

### What is shared and what is per node

**Shared** settings are the NTP block and, per group, `group_id`, `name`, `vip4`, `vip6`, `more_vip4`, `more_vip6`, `key`, `lb_method`, `hello_ms`, `hold_ms`, `max_afns` and `neighbors` (the unicast list: every node's address; each node skips its own). **Per node** are the interface, priority, weight, preempt, the log level, and the web and cluster blocks, except the web **Login groups** (`web.group`), the sign-in lockout (`max_failed_logins`, `failed_login_window_minutes`, `lockout_minutes`) and the minimum password length, which are shared too: the same people may sign in on every node, under the same rules. A cluster whose login group is still the single group `ntpdir` and whose lockout and password length are the defaults shares nothing; any other value is replicated, so update every node before changing them (a node on an older version does not know these settings). Putting a setting back to its default on the primary does not reach nodes that kept another value; set it on them, or give it any other value and then the default again from a node that has the change.

You can edit anywhere. A change to shared settings made on a replica is forwarded to the primary, validated there, and replicated to everyone within the sync interval (5 seconds). A group added on the primary appears on replicas with the primary's interface and priority as a starting point.

### The node picker

In a cluster, the GUI has a drop-down at the top right to configure and monitor any member from the node you are logged in to. Requests are relayed over the cluster channel and recorded as `user via node`. Every page follows the picked node, including Cluster (leave, promote, join code, sync), Upgrade (upload, update now) and Configure ▸ General ▸ Upgrade (auto-update); only the sign-in is always on the node you logged in to. Uploads through another node are limited to 5 MB.

### Security between nodes

Nodes authenticate each other with a pinned per-node identity certificate (SHA-256 from the join code) and an HMAC over every request using the cluster secret, with timestamps and a replay cache. The cluster port is not the GUI port and is not affected by GUI certificates.

### Promotion, removal and the epoch

**Promotion is explicit.** If the primary is gone for good, run `ntpdir --cluster-promote` on the replica you want; the others follow. Nothing promotes itself after a failure, so a network split cannot silently create two primaries, and a primary that sees a higher epoch becomes a replica. The one planned exception: a primary that restarts into an update lends the role to another member, and once the whole update is over (nothing queued, installing or restarting for 30 seconds, home up and not failed) the role goes back to the node that was primary when the update began. A failed update of that node, a removed member or a promotion by hand drops it; a plain restart or shutdown leaves the role where it landed.

The **epoch** (shown on the Cluster page) is the counter that says which node is the primary. It starts at 1 and goes up by one on every `--cluster-promote` and on every planned hand-over, and at no other time. **Planned hand-over:** when the primary is restarted or shut down from the GUI or `--power now`, or restarts to install an update, it first gives the role to the reachable replica with the newest shared settings (one that is not itself updating); that node is the primary from then on, and the old one comes back as a replica. If no replica can take it, nothing changes. A primary that goes offline unexpectedly keeps the role until you promote another node or **automatic failover** does: when the primary has not answered for 5 minutes and a strict majority of the members (this one included) say so, the replica with the newest shared settings (then the newest version, then the lowest address) promotes itself and the others follow. It is not a setting: it is on from three members and off with two, where each side would see the other as down. A replica cut off from the others never has a majority, so it never promotes. The old primary comes back as a replica and shared-settings edits it took while cut off are overwritten. A restart or shut down scheduled with `--power ... in`/`at` (or with `shutdown` directly) hands the role over in the last minute before it fires; cancelling it before then leaves the role alone. Members follow the primary with the highest epoch; a returning old primary at a lower epoch is ignored, and two different claims at the same epoch are refused.

To manage members: `--cluster-delete ADDR` deletes a member for good (nothing is kept about it, so its address is free to use again; right-click ▸ **Delete** on the Cluster page), `--cluster-remove ADDR` drops a member but blocks its address and identity (it resets itself to a cluster of one when it next hears from the cluster), `--cluster-unremove` allows it back, `--cluster-leave` leaves from the node itself, and `--cluster-sync` syncs now.

### Members on different subnets

Members may sit in different subnets; the cluster only needs them to reach each other's cluster port. A gateway, however, runs on a node only if that node's interface has an address inside the gateway's VIP subnet for every family the gateway has, because the election runs on that network. IPv4 is always checked. IPv6 is checked when the interface has a global (non link-local) address, so globally addressed v6 gateways are protected too, while a node with only link-local v6 is let through.

A node without such an address does not start that gateway. It shows grey ("not running here — no address in the gateway's subnet"), is not counted as serving it by the update check, and starts it by itself within seconds of getting an address there. It stays a full cluster member and still takes shared settings and updates. A node that is already running a gateway when its address changes is not stopped. If the VIP prefix differs from the prefix the node has on the same link, the node is held back: give the node an address in the VIP prefix.

### How many members?

There is no member limit. Measured on one 2-core host with real daemons on loopback: 40 members joined in about 40 ms each. A settings change made on any member, primary or replica, reached all 40 within about one sync interval (5 seconds by default). The Cluster page answered in under 15 ms. Five members frozen (not refusing, just silent) were marked unreachable within seconds, did not slow the others, and caught up when resumed. Real networks add latency this loopback test cannot show.

A hand edit of the config file on a *replica* is not a shared edit and is overwritten by the primary's next sync; use the GUI or CLI there.

## Monitoring

The Monitor section of the GUI has pages for statistics, the host, packet capture and the log. Each has a command-line equivalent, and in a cluster each follows the node picked in the Node menu at the top right.

### Alerts

**Monitor ▸ Alerts** shows the alerts of the node picked in the top bar; **Configure ▸ Alerts** (`alerts` in the shared `ntp` block: `webhook`, `repeat_hours`, `rules`) holds the rules. The engine looks at the node every 15 seconds. A rule opens an alert when its condition has held long enough: *N failed checks in a row*, *N minutes*, or *M of the last N checks* for up/down rules (chrony not running, clock not synchronised, no time source answers, upstream server down or a falseticker, only fallback servers in use, a fallback server not answering, NTP listener down, no active gateway), and *past a threshold for N minutes* for value rules (clock offset, stratum, certificate days left, CPU, memory, disk; stratum is off by default). It closes by itself after *N good checks in a row* or *N minutes* good (**Clear**). Only rules that are changed are written to the configuration; the others follow the defaults. An alert has a severity (info, warning, critical).

States: open, recovering (good again, clear time not over), acknowledged (ends with the alert), silenced (a silence covers a rule and subject for 15 minutes to 7 days and outlives the alert) and closed (cleared, marked resolved, or rule switched off). An alert that closes and reopens within an hour is the same alert with its count raised. Right-click: Acknowledge, Silence…, Mark resolved, Copy, and More (Fix actions that are safe for the rule - check upstream servers now, restart chrony -, Go to, Edit rule…). Opened and resolved alerts are posted to the webhook as JSON and written to the log; with a repeat time the webhook is told again while the alert stays unacknowledged. Alerts and silences are kept per node in `alerts.json` in the state directory (30 days, 1000 alerts) and are not replicated. `/metrics` carries only counts: `ntpdir_alerts_active{severity}`, `ntpdir_alerts_acknowledged{severity}`, `ntpdir_alerts_opened_total`. API: `GET /api/alerts`, `POST /api/alerts/{ack,silence,resolve,fix,test}`.

### Backup

**Configure ▸ Backup** (`backup` in the shared `ntp` block: `targets`; when it runs is a Scheduler task with the action `backup`) makes every node copy its state to one or more servers of yours. `targets` is a list of up to eight servers, each with `name`, `host`, `port`, `user`, `dir` and `keep`; the single server of v184 (`host`, `port`, `user`, `dir`, `keep` directly in the block) is read as the first entry and rewritten that way on the next save. The nodes do it themselves; the settings are cluster-wide, the SSH key (`/var/lib/ntpdir/backup/id_ed25519`, ed25519, made on first use) is each node's own and one key serves all of its servers. The servers need an SFTP service; no shell is needed. ntpdir runs the system `sftp` (`StrictHostKeyChecking=accept-new`, its own `known_hosts` in the backup directory, key login only).

**Installing the keys.** Instead of copying public keys by hand, **Install key…** on a server asks for the password of the account there, logs in once with it (through `SSH_ASKPASS`; the password is never written to disk or logged), asks every node of the cluster for its public key and adds them to `~/.ssh/authorized_keys` of the account, each as `restrict ssh-ed25519 …` (no shell, no forwarding), skipping keys that are already there and keeping all other lines. It then tests the key login and reports it.

An archive is a gzip-compressed tar of the state directory, sealed in 64 KiB pieces with AES-256-GCM, so a cut-off or changed file is refused. There is no password to set (since v188 the key comes from an empty one, PBKDF2-HMAC-SHA256, 600000 rounds, random salt): anyone who can read an archive can read the private keys in it, so keep the backup directories private. Archives of v184–v187 were sealed with the `password` of that time; it stays in the settings and a restore tries it when an archive does not open without one. The first entry is `MANIFEST.json`. What is in it: the configuration file, `versions/`, the web and DNS certificates and keys, `acme/`, the cluster identity, `scheduler.json`, `alerts.json`, the users, and `backup/` (the node's key and known hosts). What is not: the log, `update/`, `blocklists/`, `pairs/` and `stats.json.gz`, `sessions.json`. Files are named `NODE-YYYYMMDD-HHMMSS.ntpbak`, uploaded as `.part` and renamed, and after each upload this node's oldest files beyond that server's `keep` (default 14) are removed; files of other names are never touched. One archive is made per run and sent to every server; a server that fails does not stop the others, and only the failed ones are tried again (after 15 minutes). **When backups run is the Scheduler's**: a task with the action `backup` (*Back up this node*) backs up every node it is for to every server, and its history on each node says which servers took the archive and which failed. **Schedule daily backups** on the Backup page adds one (`id` `backup`, daily at 02:30 UTC, the nodes spread over five minutes); change or add tasks on Operate ▸ Scheduler. The `enabled`, `hours` and `at` of v184–v187 are turned into such a task the first time the configuration is read (the time of day converted from the node's clock to UTC) and then dropped. While a backup task runs on a node, a server that failed is tried again after 15 minutes and a server added later gets its first backup at once. The alert rule **Backup failed** opens when it keeps failing and names the servers that failed.

**Restore from the GUI.** On the Backup page, the **Restore** card (the node picked in the top bar) takes the backup from one of the configured servers (picked first, using the same server settings and key as the backups; this node's backups on it are listed as soon as it is picked, and **All nodes** shows every node's, to rebuild a lost node), from another server (host, user, directory and the account's password, so a brand-new node needs nothing set up) or from a file uploaded from the browser (32 MB at most, 5 MB through another node). **Restore** opens the archive, verifies it, unpacks it next to the state directory (`/var/lib/ntpdir.restore-pending`) and asks for one confirmation that names its node and date (with a note when it was made by a newer version); for another node's backup that confirmation is an "Are you sure?" that says this node then takes over that node's identity. Declining drops what was unpacked. On confirming, the node restarts, and before it reads its configuration the start-up swaps the files in, keeping the old state in `/var/lib/ntpdir.before-restore-TIME`. A preparation that is not confirmed is dropped at the next start.

**Restore from the command line.** Install ntpdir on the new machine without starting it (or stop it), fetch the file (`scp user@server:dir/NODE-...ntpbak .`) and run `ntpdir --restore FILE`, then start the service. Only an archive of v184–v187 needs a password: it is asked for, or given with `--restore-password-file FILE` or `NTPDIR_BACKUP_PASSWORD`. The archive is read completely and checked before anything is replaced; each top-level entry it holds replaces the one in the state directory, and the old ones are kept in `/var/lib/ntpdir.before-restore-TIME`. Entries with paths that leave the directory, and links, are refused. Restoring a node's backup while the original node is still running gives two nodes the same identity: use it to replace a lost node. Other commands: `ntpdir --backup-status`, `ntpdir --backup-now`. API: `GET /api/backup`, `POST /api/backup/run`, `/test`, `/install`, `/files`, `/upload`, `/restore/prepare`, `/restore/apply`, `/restore/cancel` (any node can be picked in the top bar).

### Statistics

Monitor ▸ Statistics (or `ntpdir --stats`) shows what chrony has done (read from chrony every 10 seconds, so the figures have that granularity):

- the total number of requests and how they ended (Answered, Refused; Failed and Kiss-o'-death are always 0 because chrony does not report them), and the **RPS** (requests per second in the last finished interval, with the peak of the range under it; click it to draw the rate in the chart),
- the number of different clients,
- a line chart over time (hover for the values, click a name in the legend to hide a line),
- donuts for the outcome (answered, refused, kiss-o'-death, failed) and the IP family, and
- the top clients (with the reverse-DNS name once it is known). The top-servers list shows one entry, `chrony`.

![Monitor ▸ Statistics: request rates, outcomes, IP families and top clients](snaps/statistics.png)

The range is Last Hour, Last Day, Last Week, Last Month, or a custom start and end.

**Drilling down.** Click a tile (Answered, Failed, Kiss-o'-death, Refused) to limit the chart, the donuts and the top lists to that outcome, for example to see which servers fail and for whom. Total Requests clears it. Click a client to list the servers that answered it, or a server to list the clients it served; this combines with the tiles.

**Naming a client.** Right-click a client in Top Clients ▸ **Name** gives it a name by hand (up to 64 characters), shown under its address instead of the reverse-DNS name, found by the Filter box, and shared by the cluster (`client_names` in the `ntp` block: address to name). A named client's menu has **Rename** and **Remove name** instead.

**Filtering the lists.** The Filter box of Top Clients and Top Servers lists every client or server whose address or name contains what you type (any case, from everything counted in the range, not just the ten shown); Esc empties it. The box on one list does not change the other.

**Ping and traceroute.** Right-click a client or a server ▸ **Ping** or **Traceroute** opens a popup with the output of `ping -n -c 4 -W 2` or of `mtr -n --raw -c 10` (shown as the usual table, growing hop by hop), run on the node you are looking at (four pings, at most 15 seconds; mtr at most two minutes; four at a time). **Run again** repeats it. Both programs are prerequisites the installer adds; without them the popup says so.

**Scanning a client.** Right-click a client ▸ **Scan** runs nmap on the node you are looking at (`-Pn -F -sV -O`, the 100 commonest ports with service and OS detection, at most two minutes; two scans at a time). When it is done a popup shows a short summary: whether the host is up, its operating system, the MAC address and its maker, and the open ports with the service and version on each (twelve at most). nmap is a prerequisite the installer adds; without it the scan says so.

**Clearing the statistics.** **Clear** (next to the range buttons) forgets the counts and top lists of the node, or of every node when the Node menu says Cluster, and rewrites `stats.json.gz` at once.

**Whois.** Right-click a client or a server ▸ **Whois** opens a popup with the address block, name, organization, country and origin AS from its regional registry (found through whois.iana.org; none for private addresses). It is fetched only when asked for, by the daemon on the picked node (TCP port 43), and cached for a day. That sends the address, and nothing else, to the registry; a node without outbound port 43 says "not reachable".

**How long it is kept.** The counters are kept for **30 days**. They live in memory and are saved to `stats.json.gz` in the state directory every 5 minutes and when NTPDirector stops, and read back at start-up, so a restart or an update does not empty them. The time NTPDirector was not running is a gap. The file is gzip-compressed JSON, mode 0600, and holds client addresses; delete it, with NTPDirector stopped, to forget them.

Top lists are collected in 10-minute steps for the last day and in hourly steps beyond that, keeping the busiest 300 clients and 600 servers per step (the rest count as "(others)"), so a flood of random addresses cannot use up memory.

**In a cluster.** Each node counts its own requests and has its own file; nothing is shared. Pick a member in the top-bar Node menu to see its statistics, or **Cluster** (its last entry, on Statistics and Host only) to see every node's numbers added together (`--all-nodes` on the command line).

**Who asked for what, on disk.** The pairs behind "what did this client ask for" and "who asked for this" are in `<state-dir>/pairs/`, one gzip file per 10 minutes. Once an hour is over its six files are merged into one hour file, and once a day is over its hour files into one day file; identical pairs add up, so these are also smaller. The 10-minute files are kept for 26 hours, the hour and day files for the whole 30 days (about twice the space of the hour files alone). A range uses a day file for each whole day, an hour file for each whole hour and 10-minute files for the rest, so picking a client over a week reads about a dozen files instead of a thousand; what a finished file holds for the picked client or domain is also remembered in memory, so a refresh reads only the file still being filled. The merging runs in the background (at start-up for what an earlier version left, then every five minutes); a merged file keeps up to 2 million (hour) or 4 million (day) distinct pairs, beyond that a flood shows as "(others)" as before.

```
ntpdir --stats
ntpdir --stats --stats-outcome failed          (also answered, kod, refused)
ntpdir --stats --stats-client 192.0.2.7        (the servers that answered that client)
ntpdir --stats --stats-server 10.0.0.124       (the clients that server served)
ntpdir --whois 192.0.2.7                       (registry record of an address)
ntpdir --stats --stats-range now
ntpdir --stats --stats-range 1d
ntpdir --stats --stats-range 30d
ntpdir --stats --all-nodes                     (every cluster node's numbers added together)
```

### The memory guard

The statistics and the host history live in memory. Every 30 seconds NTPDirector looks at how much memory the machine is using. That is the figure Monitor ▸ Node shows: what programs hold, caches excluded; in a container with a memory limit, the container's use against its limit, whichever is higher.

At **85%** or more it drops the **oldest data**. Each round removes the oldest tenth of the time span the statistics and the host history cover (top lists, per-minute counters and host minutes alike, so they stay consistent). It then hands the memory back to the system and measures again, up to 5 rounds per check, until use is below the limit. If it is still above, the next check carries on.

Newer data always outlives older data, and the newest hour of statistics and host history is never dropped. That hour is tiny, and a machine short of memory for another reason should not lose its recent history too. Cuts are made at whole hours so the top lists and the counters go together.

Each time it drops something, the log says so (WARN), and the Statistics and Monitor ▸ Node pages (and `ntpdir --stats`, `ntpdir --host`) show a line with the count, the time and what was dropped. What is dropped is gone from the saved file too after the next save.

The limit is the environment variable `NTPDIR_MEMORY_LIMIT_PERCENT` of the daemon (1–99, default 85); there is no other switch. It can only drop what NTPDirector itself holds (at most about 100 MB), so if something else fills the machine, it will keep trimming and cannot fix that.

### Host

Monitor ▸ Node (or `ntpdir --host`) shows how busy the machine is: **CPU**, **memory**, **disk** (space used per filesystem, and how busy the busiest disk was) and **network** (traffic in and out of the real interfaces, and each link's use when the driver reports its speed).

![Monitor ▸ Node: CPU, memory, disk and network over time, with the filesystems and interfaces below](snaps/host.png)

The daemon samples `/proc` and `/sys` every 10 seconds and keeps per-minute averages and peaks for **30 days** (about 4 MB in memory; saved with the Statistics file, so a restart keeps them). Tiles show the latest sample, four charts follow the range (Last Hour, Day, Week, Month or custom; hover for value and peak), and two tables list the filesystems and network interfaces. In a cluster the Node menu picks the member. Loopback, ntpdir's own `ntpdirN.M` links, container and bridge plumbing, and bridge or bond ports are left out of the network totals.

```
ntpdir --host
ntpdir --host --host-range 1d
ntpdir --host --all-nodes                      (the cluster as one machine)
```

With **Cluster** chosen in the Node menu (or `--all-nodes`), the nodes are added together. Network rates, load averages, memory, swap, disk sizes and cores are summed; CPU is averaged over all the cores; memory and each filesystem are taken per byte of the whole; disk-busy is the mean. A peak is the busiest node's (the network's is the sum of the nodes' peaks, an upper bound). A node that cannot answer is named and left out.

### Capture

Monitor ▸ Capture (or `ntpdir --capture`) is a `tcpdump` on any node of the cluster, or on all of them at once. It only listens: nothing is sent and nothing is changed. It uses a raw socket (no libpcap), so it needs only the privileges the daemon already has, and it does nothing until you press Start.

![Monitor ▸ Capture: a live packet list with a filter, on one interface](snaps/capture.png)

**One node** (the Node menu picks it). Choose an interface (a gateway's is marked; the virtual-MAC `ntpdirN.M` interfaces are listed too), optionally a filter, and Start. The newest packets are listed live, one line each, with TCP flags, NTP packets (`NTPv4 client`, `NTPv4 server stratum 2`, `kiss-o'-death RATE`) and, for ARP and IPv6 neighbor discovery, the Ethernet addresses they were sent from and to, so a virtual MAC that is announced but not the one that answers shows at once. The buffer holds the newest 5000 packets or 32 MB. **Download .tgz** saves it as an archive with one `.pcap` in it, for Wireshark. A node has one capture of its own: starting another replaces it.

**Every node.** Choose **Cluster** in the Node menu, an interface (every node needs one of that name), a filter, and 5, 10, 30 or 60 seconds. All nodes capture at the same moment into a buffer of their own (so nobody's Capture page is disturbed) and keep their newest packets (about 4 MB each). **Download .tgz** gives one `.pcap` per node (this node's ends in `-this-node`), a `summary.txt`, and an `errors.txt` naming any node that could not capture and why (a node on a version without capture says so). One capture of this kind runs at a time. It is the way to see whether what one node sent is what another received.

**The filter** is a small version of the tcpdump language, applied in the daemon before a packet is kept:

- `host`, `src host`, `dst host`, `net 10.0.0.0/24`
- `port 123`, `src port`, `dst port`, `portrange 50-60`
- `tcp`, `udp`, `icmp`, `icmp6`, `arp`, `ip`, `ip6`, `ntp` (port 123)
- `ether host 00:1a:7c:01:02:00` (also `src` and `dst`)
- joined with `and`, `or`, `not` and brackets; a protocol before host, net or port narrows it (`udp port 123`).

Addresses only, no names. A filter that is not understood is refused when the capture starts. The filter runs in the daemon, not in the kernel, so a very busy interface still costs the daemon every packet; keep captures short.

```
ntpdir --capture-interfaces
ntpdir --capture eth0 --capture-seconds 10 --capture-filter "host 10.20.0.205 and port 123"
ntpdir --capture eth0 --capture-file /tmp/eth0.pcap
ntpdir --capture eth0 --capture-seconds 30 --all-nodes --capture-file /tmp/cluster.tgz
ntpdir --capture - --group 100 --capture-seconds 30 --capture-file /tmp/gateway.tgz
```

The last form captures one gateway: it runs only on the nodes that serve it (every node but the ones removed from it), on the gateway's interface (`-`; give an interface instead to override), and keeps only the packets to and from the gateway's addresses (its VIPs, further shared addresses and anycast addresses), narrowed further by `--capture-filter`. On the Capture page it is the Node menu's **Gateway** entries.

Without `--capture-file` the packets are printed (the first 500); with `--all-nodes` or `--group` a file is required. Every start is logged with the name of the user who made it.

### Log

Monitor ▸ Log (or `ntpdir --log`) shows the daemon's log and filters it by words (every word must appear), by level, by time range and by line count, with the matches marked. **Live** mode follows the newest line, and **Download** saves what is on screen. With the Node menu the page shows any member's log. `--log` without `--log-lines` prints the whole matching log.

![Monitor ▸ Log: filtered by level and words, with the matches marked](snaps/log.png)

The text is the same that goes to stderr (the system journal under systemd). NTPDirector also keeps it in `ntpdir.log` in the state directory (`/var/lib/ntpdir`, root-only), rotated at 100 MB with the two previous files kept, so it survives restarts and needs no journal access. Besides the usual events, it logs server up and down changes and each domain that starts or stops answering on a server, so one failing domain shows even while the server stays up.

**Sending the log to a syslog server (Configure ▸ Settings ▸ Logs).** Every line the log shows can also be sent to a syslog server, over TCP, UDP or TLS, as RFC 5424 (or RFC 3164 for an old collector) messages with the severity of the line and the facility you pick (`daemon`, `local0` to `local7`, …). It is set per node and is not replicated. A server that is down never holds NTPDirector up: messages wait in a queue of 2000, the oldest are dropped when it fills, and the connection is retried with a growing pause. On TLS the server's certificate is checked against the CA file you give (or the system's authorities); ticking *Do not check the server's certificate* turns the check off. The tab shows whether the connection is up, how many messages were sent and dropped, and has a **Send test message** button. From the command line: `ntpdir --syslog`, `--syslog-server HOST[:PORT]`, `--syslog-protocol udp|tcp|tls`, `--syslog-facility`, `--syslog-format`, `--syslog-ca FILE`, `--syslog-tls-insecure`, `--syslog-disable`, `--syslog-enable`, `--syslog-test`. The local file and the journal are written as before, whatever the syslog server does.

**Registering this node's addresses in DNS (Configure ▸ Settings ▸ DNS).** Each node can put its own addresses into DNS by RFC 2136 dynamic update over TCP, signed with a TSIG key (hmac-md5, -sha1, -sha256, -sha384 or -sha512): `host.domain` (the first IPv4 and IPv6 address), `host-interface.domain` (every address of the interface) and a PTR record for each address, in its reverse zone (a /24 for IPv4, a /64 for IPv6). The domain is the first search domain in `/etc/resolv.conf` and the server the primary named by the zone's SOA record, unless the `domain` and `server` settings say otherwise. A check runs every `interval_sec` (default 300, plus up to 30 % at random) and sends an update only for a record that is wrong or missing. Loopback, link-local and multicast addresses, interfaces that are down, interfaces matching `skip_interfaces` and the gateways' own VIPs and anycast addresses are never registered under the node's name. The names given to a gateway are registered too: its VIP FQDN holds its shared addresses (A and AAAA) and its Anycast FQDN its anycast addresses, and each of those addresses gets a PTR record pointing back at its name (a paused anycast address gets neither), every node with registration turned on keeps them right. The setting is per node, never replicated (`dns_register` in the node's config file; the `key` is hidden from read-only accounts and from the troubleshooting bundle). `--dnsreg-now` checks at once and lists every record, `--dnsreg-remove` takes this node's records out (turn registration off first, or the next check puts them back).

**tshoot** (Monitor ▸ Log ▸ tshoot, or `ntpdir --tshoot [--all-nodes]`) downloads one `.tgz` with what is needed to find out why something does not work, from every node:

- the log (newest 20000 lines), the configuration and its versions;
- cluster, gateway, NTP, BGP, anycast, virtual-MAC and update state, and host numbers;
- addresses, links, routes, rules, neighbors, ARP, sockets, the ARP and routing sysctl settings, firewall rules, and FRR's BGP, OSPF and BFD output;
- service status, the journal and the kernel log tail;
- 8 seconds of ARP and neighbor-discovery traffic per gateway interface (always; `--tshoot-capture` is still accepted and does nothing);
- a dump of every goroutine of the daemon (`ntpdir/goroutines.txt`: what it is busy with, for a node that is up but stuck). `kill -USR1 $(pidof ntpdir)` writes the same dump to standard error (`journalctl -u ntpdir`), for a daemon whose pages and cluster port do not answer.

Passwords, the gateway key, tokens, join codes and private keys are removed (each node's `README.txt` says how many), and other programs' command lines are not included. It is read-only, and a node that cannot be reached has a note in the bundle.

```
ntpdir --tshoot --all-nodes                # ntpdir-tshoot-HOST-TIME.tgz, every node
ntpdir --tshoot --tshoot-file /tmp/t.tgz   # this node only
ntpdir --log --log-min warn --log-since 6h
ntpdir --log --log-grep "server 192.0.2.123" --log-lines 200
```

## Operating a node

The Operate section of the GUI is for actions on a node: Node (controller, maintenance, host power), Cluster, Anycast and Upgrade. With the Node menu, each page acts on any member.

![Operate ▸ Node: make this node the controller, pause it for maintenance, or restart or shut down the host](snaps/node.png)

### Rename a node

Right-click a node on the Topology page ▸ **Rename** (or `ntpdir --node-rename NAME` on the node itself) changes the operating system's host name and `/etc/hosts` on that node. In `/etc/hosts` every name that was the old host name, short or full, becomes the new one, keeping the addresses, the other aliases and comments; when no line names the host, a `127.0.1.1` line is added. The host name is set with `hostnamectl`, or with `hostname` and `/etc/hostname` where systemd is not running. A name is letters, digits and hyphens, in up to four parts separated by dots. If the host name cannot be set, `/etc/hosts` is put back as it was. The cluster identifies nodes by address, so a rename changes only the name shown.

### Make this node the gateway controller

Operate ▸ Node (or `ntpdir --assert-agc`) asks the current controller to hand the shared address to this node. The node takes the role first (the VIP on its macvlan, announced) and only then asks the old controller to step down. The old controller steps down in place: it keeps its own virtual MAC, the MACs it covers and its NTP up (it only stops answering ARP and neighbour solicitations and moves the VIP onto `lo`), and releases a MAC it no longer needs after a few seconds.

When a controller stops (a restart, an update, **Pause this node**), it tells the group twice, and the node that takes over announces the MAC it inherits again and again for a couple of seconds, so the last word at the switch is the new owner's. A controller that dies is noticed after the hold time, as before. To prefer a node permanently, raise its priority and turn on preemption in Settings.

### Maintenance: pause this node

Operate ▸ Node ▸ *Maintenance* (or `ntpdir --node-pause`, `--node-resume`, `--node-status`) pauses every gateway on the node in one step. It resigns, stops answering NTP and stops probing, and the other nodes carry the traffic; the gateway controller role moves to another node, and if this node was the cluster's primary the primary role is handed to a running node too. Nothing is shut down.

The flag (`node_paused` in the config file) is local to the node, never replicated, and survives restarts of NTPDirector and of the host. Resuming brings the gateways back once their NTP servers answer. A gateway you paused on its own stays paused after the node resumes. With the Node menu, the page pauses any member, so to send all traffic to one node (to benchmark it, say), pause the others instead of shutting them down.

**Self-check (a node whose NTP stops answering pauses itself).** The gateway address and the anycast routes follow what ntpdir says the node can do: the gateway runs, chrony is up and keeping time, an upstream server is healthy. A chrony that is stuck while it still runs would keep both on the node and clients would time out. So every 5 seconds the node sends a real NTP request, over UDP from its own loopback address (chrony always allows 127.0.0.0/8 and ::1 while it serves, whatever `allowed_clients` and `blocked_clients` say, and the address is the node's own, so the request reaches chrony's socket), to each address it serves: the gateway's shared addresses while the node is the active or a forwarding member, and the anycast addresses that are on lo. A kiss-o'-death answer counts as an answer. After 3 misses in a row the node pauses itself, in memory only, like Operate ▸ Node ▸ Pause: its gateways resign, the addresses come off and the other nodes carry on; the log says why and the Node page and `--node-status` show that the node paused itself. The configuration file is not changed, so a restart starts clean. After a minute the gateways start again to check, and 6 good answers in a row end the trouble; if they fail again the node pauses for twice as long, up to 10 minutes. Pause or Resume by hand takes over at once. Nothing counts as a miss while chrony is silent on purpose (no server in service, the clock too far off, chrony not running yet or its allow rules not sent yet) or for an address that is not on the machine. It never pauses the only node in service or the only node serving a gateway (it logs that instead), and it does nothing while DNSDirector is installed on the host. A request goes out once every 5 seconds to each address, far under any `client_rate`. Switch it off in Configure ▸ Settings ▸ General (`self_check: false` in the file; it is on when the key is absent, and a file that never mentioned it stays readable by older versions).

```
ntpdir --node-pause
ntpdir --node-resume
ntpdir --node-status
```

### Restart or shut down the host

Operate ▸ Node ▸ *Host* (or `ntpdir --power`) restarts or shuts down the whole host: now, in 1–10080 minutes, or at a time of day. A scheduled action is kept by the operating system (`shutdown(8)`, so it survives a restart of NTPDirector), shows on the page, and can be cancelled. It needs `shutdown` (systemd or sysvinit-compatible) on the host.

An action started *now* is refused when this node is the only member serving one of its gateways (the same check updates use). The GUI asks whether to go ahead anyway, and the CLI needs `--yes`. The check is made when you ask, not at a scheduled time. A stopping controller announces that it is leaving, so another member takes over at once.

```
ntpdir --power restart --in 10
ntpdir --power shutdown --at 02:30
ntpdir --power status
ntpdir --power cancel
```

## Scheduled tasks

Operate ▸ **Scheduler** runs tasks on every node of the cluster, or on the nodes you pick: restart chrony, pause or resume the node, clear the statistics, or a **shell command** (`/bin/sh -c`, as root; anyone who can sign in to the GUI can therefore run commands on every node). The task list is part of the shared settings, so every node has it; what ran is kept per node (the last 300 runs, with the output of a command) and shown for the node picked at the top right.

A task runs **once** (on a date you pick) or repeats **hourly, daily, weekly, monthly or yearly**, every N of them if you like. A monthly or yearly task can be on a day of the month (the 31st means the last day in a shorter month, `-1` the last day) or on the **1st to 4th or last** occurrence of one or more weekdays — "the 3rd Saturday of every month", or "the 2nd or 3rd Saturday or Sunday". The window is a **To** time next to **At** ("any time between 01:00 and 10:00": At 01:00, To 10:00; for an hourly task, a minute past the hour). **All times are UTC**, on every node.

A shell command **fails** when it exits with anything but 0, or when the time limit stops it. Tick **Ignore the exit status** (`"ignore_exit":true` on the command line) for a command whose non-zero exit is an answer, such as `systemctl status` on a stopped service: the run then counts as ok and its output ends with the exit status. A command that cannot start, or that the time limit stops, still fails.

When a monthly or yearly task names several occurrences or weekdays (the 2nd or 3rd Saturday or Sunday), it runs **once** in that month, on the first of the days that match, unless *run on* is set to *each of those days* (`"each_day":true`), which runs it on every matching day, or to *one of those days, chosen per node* (`"pick_day":true`): each node runs it on one matching day of the month, picked from the node, the task and the month, so the nodes do not all act on the same day (and **To** spreads the time of day).

**To** spreads the nodes: a task is due at its **At** time and, when you give a **To** time, each node runs it at a time of its own between the two (on an hourly task they are minutes past the hour, and the window is at most 59 minutes), the same place every time for the same node and task (a hash of the node, the task and the occurrence). Without **To** every node runs it at **At**. A task saved by an older version with an offset window shows it as its **To** time. Tasks whose windows overlap are **staggered** on a node: no two start less than a minute apart (a task with no window keeps its time, the others move to the next free place in their window). A node that was off or busy runs a missed task once when it comes back, if that is still inside the window; older runs are skipped and the history says so. **One job runs at a time on a node**: a job that falls due while another is running waits in a queue (first come, first served) and starts as soon as the one before it has finished, however late that is; *Run now* is refused while a job is running. A task whose previous run is still going or waiting when its next one falls due skips that one, and the history says so. A new or re-enabled task owes nothing for times before that.

Right-click a task for **Edit, Copy, Paste, Run now on… (this node, or all nodes), Disable/Enable and Delete**; *Paste* adds a copy with a new name. *All nodes* asks every node the task is for to run it now, one after another 1 minute apart in node-ID order; each node runs it when it has finished what it is doing. On the command line: `--schedule`, `--schedule-history`, `--schedule-set '{"name":"3rd Saturday","action":"chrony_restart","freq":"monthly","nths":[2,3],"weekdays":[6,0],"at":"01:00","until":"10:00"}'` (give `"id"` to replace a task; actions `chrony_restart`, `node_pause`, `node_resume`, `stats_clear`, `update_online` (fetch the newest release online and queue this node for the update, when it is newer), `node_reboot` (restart the host once it is safe), `backup` (back this node up to the servers of Configure ▸ Backup and wait for it; the history names the servers that failed), or `shell` with `"command"`), `--schedule-del ID` and `--schedule-run ID`.

## Upgrading a running cluster

Upload a release archive (`ntpdir_vN.tgz` or `.zip`, the same one you would install from) on the Upgrade tab, or with `ntpdir --update-upload FILE`. The node checks it (safe extraction, module `ntpdir`, integer `VERSION`), keeps the source under `/var/lib/ntpdir/update/source` and offers it to its peers. Instead of a file you can tick **Fetch from online** next to the file box: **Upload** then has this node download the newest release of `micush/ntpdir` (or its highest `v<number>` tag when there is no release; the same lookup `get.sh` does) and stage it exactly like an uploaded archive. The node needs to reach api.github.com and github.com.

![Operate ▸ Upgrade: the update status, the nodes and a history of every update event](snaps/upgrade.png)

```
ntpdir --update-status
ntpdir --update-apply                 # build and install on this node now
ntpdir --update-push all              # ask nodes (or ADDR,ADDR) to update
ntpdir --update-auto on               # every node follows the newest source
ntpdir --update-repo https://github.com/you/ntpdir   # where "fetch online" downloads from (default: micush/ntpdir)
ntpdir --update-cancel all
ntpdir --update-history
```

### How a node updates

A node that has just joined a cluster does not offer the source it had staged at that moment to the other members, so joining with a newer version never makes auto-update pull the cluster up to it; uploading or fetching a release on that node (or staging a newer one) offers it. A joining node on an older version updates itself from the cluster as usual. Each node that is asked pulls the source from the peer that has the newest one and **builds it natively** (the Go toolchain, gcc and the PAM headers, which is what `install.sh` sets up). It checks the result (version number, PAM linked), keeps the old binary as `/var/lib/ntpdir/update/ntpdir.prev`, swaps it in and re-executes itself.

A new binary that does not stay up is rolled back automatically (three boot attempts; it is confirmed after 60 seconds), and the failure is shown in the Upgrade tab. The queue and the auto-update setting are cluster-wide and live on the primary. Run it under a supervisor that restarts the process; the unit does (`Restart=always`).

### One node at a time, and only while the gateways stay served

Nodes update one at a time, and **only while the gateways stay served**. A node holds back its update until every gateway it is serving is also being served by another reachable member, so a node that is still recovering from its own update keeps the next one waiting. **The first node to take a new version is the canary:** the others hold while it has run the new version for less than 2 minutes, while any gateway on it shows bad, and while an update to that version has failed on any member (including one the boot guard rolled back, which stays failed until a newer version is staged, and one that vanished while updating) (a canary that crashes restarts the clock, and one that rolls back holds the rest for the retry period). While it soaks, an hourglass next to its name shows `soaking: Ns remaining` when you hover it. Once one node has settled, the rest follow in turn. A node that stops answering while it installs an update is shown as restarting (grey on the Topology, "restarting" on the Cluster and Upgrade pages), not as down, for up to 5 minutes after it was last seen. `--update-apply` on one node refuses in the same situation unless you add `--yes` (the GUI asks).

A node that is not clustered, is the only member, or serves nothing is never held back (a lone node restarts briefly; nothing could cover for it). The same goes for a gateway that no other member can serve because they are all on another subnet (sites that each have their own gateway): waiting for them would be for ever, so that gateway no longer holds the update back.

**Paused nodes update first.** A node that is paused serves nothing, so it can restart at any time. A member that is held back only because it is the sole one serving a gateway (the others are paused or down) does not make the rest wait for it: the paused nodes update one after another, then you resume one and the last node follows. The held node says why on the Upgrade page.

### No outage while a node restarts

After building, the node does not restart until another member has been serving each of its gateways for at least 15 seconds (the same check that gates a rolling update; `--update-apply --yes` skips it). A stopping node says so: a controller announces that it is leaving and the best remaining node becomes controller at once, and a forwarder tells the controller, which covers its virtual MAC immediately instead of a hold time later.

Whoever covers a MAC also announces it on the wire (an ARP probe or IPv6 DAD solicitation from that MAC, which changes no host's neighbour cache). A switch or a Linux bridge keeps a MAC on its old port until something transmits from the new one, and clients cached on that MAC would lose their answers for about 3 seconds. A returning node announces its MAC once it can answer, and the controller hands the MAC back a moment later. Forwarders, and a controller for the MACs it covers, repeat the announcement every 2 seconds, so a switch entry that went stale is corrected in seconds. On start-up a gateway joins only after its NTP pool answers.

Measured with two real nodes in network namespaces on a bridge and a client sending NTP requests to the VIP every 100 ms, pinned to the restarting node's MAC: restarting the controller or a forwarder caused no failed requests.

## Build from source

```
# the Go module is in source/; docs/ has the changelog
cd source
go build -o ntpdir .          # no third-party dependencies
go test -race ./...
./ntpdir --config ./ntpdir.conf
```

## License

NTPDirector is free software under the GNU General Public License, version 3 (see `LICENSE` next to this file).
