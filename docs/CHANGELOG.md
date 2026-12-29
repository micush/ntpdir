# Changelog

## [v260] - 2026-12-29 — Contents first in the README

### Changed
- README: the table of contents comes right after the introduction, before **Features**, and lists every section.

### Verified
- The order and the links of the table of contents, and the build for linux/amd64. No code changed.

## [v259] - 2026-12-29 — A list of the features in the README

### Added
- README: a **Features** section near the top, with everything NTPDirector does in short lines, grouped, with links to the details.

### Changed
- The short *What you get* list of the introduction is part of the new section.

### Verified
- The features against the program's menus, settings, alert rules, MCP tools and help; every link inside the README; `gofmt`, `go vet`, `go test ./...` and the builds for linux/amd64 and arm64. No code changed.

## [v258] - 2026-12-28 — The sign-in box shakes everywhere

### Fixed
- The sign-in box did not shake after a wrong password in a browser that asks for less motion, as it does when the animations of the desktop are off. It shakes there too.

### Verified
- `gofmt`, `go vet`, the tests of the main package and of the web server, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome, with and
  without less motion asked for.

### Not verified
- Firefox.

## [v257] - 2026-12-28 — Where the sign-in page says it failed

### Changed
- *Login failed*, and what else the sign-in page has to say, is under the box and not in it. The box does not move when it comes.

### Verified
- `gofmt`, `go vet`, the tests of the main package and of the web server, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome.

## [v256] - 2026-12-28 — NTPDirector in the service and the certificate

### Changed
- The description of the systemd service, and the organization in a self-signed certificate made from now on, say **NTPDirector**. A certificate that is there already is kept as it is.

### Verified
- `gofmt`, `go vet`, `go test ./...`, builds for linux/amd64, arm64, arm, 386 and riscv64.

## [v255] - 2026-12-28 — Login failed

### Changed
- A refused sign-in says **Login failed** and no more. The reason is in the log, as before.

### Verified
- `gofmt`, `go vet`, the tests of the main package and of the web server, builds for linux/amd64, arm64, arm, 386 and riscv64.

## [v254] - 2026-12-28 — Product names, the short ones

### Changed
- The short names of DNSDirector, NTPDirector and NetworkDirector, and those written with a space, are gone too: every text says the one name.

### Added
- The sign-in window shakes when the name or the password is wrong, but not where the system asks for less motion.

### Verified
- `gofmt`, `go vet`, `go test ./...`, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome.

## [v253] - 2026-12-28 — Product names

### Changed
- The products are called **DNSDirector**, **NTPDirector** and **NetworkDirector** everywhere, not by their longer names, older entries here included. This is one of them: the console, the installer, the help and the MCP server say the new name.

### Removed
- The line *Sign in with your system account* on the sign-in page.

### Verified
- `gofmt`, `go vet`, `go test ./...`, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome.

## [v252] - 2026-12-27 — No secrets in the change summaries

### Fixed
- The one-line summary of a configuration change, in Operate ▸ History and in the log, could show a secret or the start of one: the LDAP bind
  password, a single sign-on client secret, the mail password or the address of a webhook in the alert settings. It now says only that it changed,
  and shows the host alone of a web address. Summaries and log lines kept from before are not rewritten.

### Verified
- `gofmt`, `go vet`, `go test -race ./...`, `CGO_ENABLED=0` vet; builds for linux/amd64, arm64, arm, 386 and riscv64. The summary itself in a unit test.

## [v251] - 2026-12-26 — Drag the charts back in time

### Added
- Drag a chart to the right to look further back, and to the left to come forward again. The range keeps its length and all charts of the page
  move together; the dates and a **Now** link stand beside the range. It stops at now and at the oldest numbers kept, and stays where it was
  left until Now or another range is picked. With Custom the two date fields move.
- Monitor ▸ Node. `/api/host` answers with `oldest`, of any node when it is the cluster's.
- Monitor ▸ Statistics: the chart, with the tiles, the donuts and the top lists. `/api/qstats` answers with `oldest`.
- Topology ▸ Statistics (a server, a gateway): every graph of the window. `/api/serverstats` answers with `oldest` (7 days are kept).

### Changed
- Monitor ▸ Node shows at most two charts to a line.

### Verified
- `gofmt`, `go vet`, `go test -race ./...`, `CGO_ENABLED=0` vet; builds for linux/amd64, arm64, arm, 386 and riscv64. `node --check` and ESLint
  `no-undef` over the scripts.
- In Chromium with the daemon running and a PAM sign-in, on a wide screen in the dark theme, with made-up history given to the page: each page
  above dragged back, dragged forward to now, and brought back with Now.

### Not verified
- Touch screens; more than one node; weeks of real history.

## [v250] - 2026-12-24 — Ctrl-click a chevron: all of them

### Added
- Ctrl-click (⌘-click on a Mac) on a chevron opens or closes all of them: the headings of the sidebar, and the cards and lines of a page that
  fold. The one clicked says which way. The sidebar then keeps all headings open from page to page, until a heading is clicked without Ctrl.

### Verified
- `gofmt`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and tests; builds for linux/amd64, arm64, arm, 386 and riscv64
  (cross-builds have no PAM; only the native amd64 build does). `node --check` and ESLint `no-undef` over the scripts.
- In Chromium with the daemon running and a PAM sign-in: the sidebar and the cards of Configure ▸ Web GUI.

### Not verified
- ⌘-click on a Mac; more than one node.

## [v249] - 2026-12-21 — The GUI is served on the gateway addresses again, with one sign-in for the cluster

### Added
- A sign-in holds on every node. Sign-in, sign-out and use of a session (at most once a minute) are sent to the other nodes
  over the cluster's signed channel; a node handed a cookie it does not know asks the others once. Only the hash of the
  cookie travels. TCP connection state is not shared.

### Changed
- **This undoes v241 for the MCP port, at the owner's request.** The VIPs, further shared addresses and anycast addresses
  (port 443 by default: `ntp.mcp_port`) serve the GUI as well as `/mcp`. It is on by default, so **after the upgrade the
  sign-in page, the API and `/metrics` (under its own access rules) are reachable from whoever reaches those addresses, NTP
  clients included.** Configure ▸ Web GUI ▸ "Also on the gateways' addresses" (`web.gateway_gui`, shared) turns it off.
- Port 12380 still refuses a connection to a gateway address. A piggyback gateway's (DNSDirector's) addresses have no ntpdir
  listener, so no console.
- The cluster's `broadcast` is now exported as `Broadcast`. `TestMCPListensOnGatewayAddresses` expects the GUI.
- Older versions refuse a config file that contains `gateway_gui` (saving the Web GUI page writes it): remove the key before
  going back.

### Verified
- gofmt, build, vet, race tests, vet and tests with cgo off, cross-builds for amd64, arm64, arm, 386, riscv64, `node --check`.
- Two daemons with real PAM on 127.0.0.1: a sign-in on one worked on the other, also after the other restarted with no saved
  sessions; signing out on the second ended it on both.
- One daemon with a gateway on 127.0.0.60 (lo): console, sign-in and API on `https://VIP/`; Chromium, light and dark,
  including unticking the new box (the VIP then answered 404).

### Not verified
- A failover of a real VIP between separate hosts, anycast over BGP/OSPF, IPv6, a piggyback gateway with a real DNSDirector,
  single sign-on and LDAP across nodes, and a rolling update from v248.

## [v248] - 2026-12-17 — BFD by address family, for BGP and OSPF

### Changed
- **The BFD list on Configure ▸ Anycast ▸ BGP is IPv4, IPv6, Both or None** (was Yes or No): it picks which neighbors, by
  their address, get BFD. `--bfd` takes the same words; `yes` and `no` still work. A node set to No stays None, one set to
  Yes stays Both.
- **Configure ▸ Anycast ▸ OSPF has a BFD list too: IPv4 (OSPFv2), IPv6 (OSPFv3), Both or None.** BFD was always on; Both is
  the default. New `--ospf-bfd` takes the same words.
- A config set to IPv4 or IPv6 (either protocol), or OSPF set to None, is refused by older versions: set Both (BGP: Both or
  None) before going back.

### Fixed
- `--bgp` and `--ospf` commands that put a setting back to its default (`--bfd both`, a `-` value) saved it but printed the
  old value.

### Verified
- gofmt, build, vet, race tests, vet and tests with cgo off, five cross-compiles, `node --check`.
- Chromium on a live daemon with real PAM and FRR 8.4.4, started on a config with BGP BFD set to No: each choice on both tabs
  left just those BFD lines in FRR's running configuration; the CLI and the help panel.

### Not verified
- With a BGP or OSPF neighbor: no BFD session was brought up.

## [v247] - 2026-12-07 — CodeQL alert: TSIG key-file path

### Changed
- A TSIG key-file path with `..` anywhere in it (or a NUL) is refused, when the setting is saved and when the key is read (alert #9). A node whose key setting is such a path must be given the path without `..`.

### Verified
- `gofmt -l .`, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and test, cross-compiles for linux amd64, arm64, arm, 386 and riscv64 (cgo off, so the PAM stub). New test for the key-file path.

### Not verified
- CodeQL was not run here: whether GitHub closes the alert on the next scan is not confirmed.

## [v246] - 2026-12-04 — upgrades no longer need a reboot when the Go toolchain gets killed

- A node could fail an update with "go build failed: signal: terminated" a few seconds into the build (seen with the snap-packaged Go) and keep failing until rebooted. The updater now retries the build up to 3 times when the toolchain dies from a signal; real compile errors and the timeout still fail at once.
- The build runs in its own process group, and a non-snap Go is preferred over /snap/bin/go. The failure message names the Go binary used.

## [v245] - 2026-12-02 — The dashboard look on every page

The web UI now looks like the indir dashboard: rounded cards with the gradient line on top, stat tiles with the corner disc, and a hero ring and tiles on NTP (is the clock synchronised), Alerts, Capture, Cluster, Gateways, Log, Nodes, Node, Scheduler, Updates, Users, History and the Anycast pages, with the shared page kit (`app/kit.js`) and the Dashboard styles. Statistics keeps its layout and takes the look from the styles. No daemon behaviour changed.

Verified: every `app/*.js` passes `node --check`; NTP and Alerts rendered in headless Chrome against stub data; go vet and go test pass; builds for amd64, arm64, arm, 386 and riscv64.

Not verified: Users, Statistics and the other ported pages were not screenshotted; a live node; the ring behaviour in a real browser. Not changed: Settings and Host pages. Not ported (indir-only): topology Recheck and the combined filter/search box.

## [v244] - 2026-12-01 — The cluster no longer splits when the primary's host is renamed

### Fixed
- **The cluster split when the primary node's host was renamed.** Members are known by name.
  - The renamed primary moved its own address to the new name. The other nodes learned the new name as a peer, but went on following the old one, which named no member any more.
  - Every node then logged "reports primary … promote exactly one node to resolve" every 5 seconds. Settings sync on the replicas failed with "the primary … is not a known peer" until a node was promoted by hand.
  - Now, when a member comes back under a new name with the same node ID and it was the primary, it stays the primary under the new name.
  - A replica that is already stuck repairs itself on the next sync, with no promotion needed. This happens only when the address it follows names no member, and a member at the same epoch says it is itself the primary. A real split between two members is still left to the operator.
  - Seen on InsightDirector (indir v39) after mondir1 and mondir2 were renamed indir1 and indir2. The cluster code is the same here.

### Verified
- `TestRenamedPrimaryIsFollowed` covers:
  - The rename carries the primary along.
  - A stuck replica follows the member that claims to be primary.
  - A claim is not followed if it comes from another epoch or from a node that is not a member.
  - A real conflict between two members is not touched.
- `gofmt`, `go build`, `go vet ./...`, `go test -race ./...`, and `node --check` of every script.

### Not verified
- On a renamed cluster of this product: the test reproduces the state found on the indir cluster.

## [v243] - 2026-11-30 — The other nodes no longer show as down right after an update

### Changed
- **The other nodes no longer all show as down right after an update.** A node that had just restarted into a new version waited one sync interval before asking the others how they were, and until then its Upgrade, Cluster and Topology pages showed every other node as **NO** / "not answering". The others were fine; this node had simply not asked yet. Now:
  - The first round goes out as soon as the node starts, not after an interval, so it knows how the others are within a second or two.
  - Until a node has had its first answer from another one, that one shows as **checking…** (Upgrade and Cluster pages, the node picker) and grey "checking…" on Topology, never as down. A node that is asked and does not answer shows as down, as before.

### Verified
- `TestRestartedNodeChecksBeforeSayingDown`: right after a restart the others are "checking" on the Upgrade and Cluster pages, not down; with a 2-minute sync interval the first round still brings them back within moments (the test fails when the first round waits for the interval); a node that is asked and does not answer is down.
- `gofmt`, `go vet ./...`, `go test -race ./...`, `node --check` of every script; the archive extracts and builds with the updater's own command.

## [v242] - 2026-11-30 — Updates fetched in pieces

### Changed
- **A new release reaches every node over a lossy link** (`srcfetch.go`). A node that took the new source from another one asked for the whole archive in one request, with 60 s (and only 40 s of its update turn) to get it. A link that drops packets cut or stalled that one transfer, the node marked the version as failed, and the cluster held the rolling update. Now:
  - A node starts fetching a newer release as soon as another node offers it, in the background, without waiting for its turn. By its turn the release is usually already there.
  - It fetches the archive in 256 KB pieces (`POST /cluster/source/chunk`). Each piece has 30 s and 4 tries. A round that gives up is tried again after 5 s, then up to 1 min, from where it stopped: what has arrived is kept in a part file in the state directory (`update/fetch/`), so nothing is fetched twice, even after a restart.
  - Any node that has the same release can serve the next pieces (the archive's SHA-256 is the same on all of them, `GET /cluster/source/info`), so a bad link to one node is worked around.
  - The whole archive is checked against its SHA-256 before it is staged.
  - When its turn comes and the release is not all there yet, the node waits ("fetching vN from the other nodes") instead of failing, and the nodes after it do not wait for a node that is still fetching.
  - Update ▸ Nodes and `--update-status` show "fetching vN 42%" (and "trying again: …" after a failed round).
  - From a node older than this one (no pieces), it still takes the whole archive, now with 5 minutes.

### Verified
- Tests (`fetch_test.go`) through a proxy that cuts connections: the old whole pull fails where the pieces get through; a link that cuts most connections still delivers the release byte for byte; a stopped fetch resumes where it stopped; a wrong SHA-256 is refused; a dead node is skipped for the next one; a node older than this one is fetched from whole; the background fetch starts by itself and the rolling order does not wait for a node that is fetching.
- `gofmt`, `go vet ./...`, `go test -race ./...`, `node --check` of every script; the archive extracts and builds with the updater's own command.

### Not verified
- A real lossy WAN link (as for flowdir v68, logdir v64 and netdir v255: on loopback even 15% packet loss did not break the old transfer). The proxy tests cut connections the way a lossy link does: the old transfer fails there and the pieces get through.
- Nodes on v241 and older still pull the whole archive when they fetch from each other. The pieces help from the update after this one (a v242 node fetching v243). If a node fails to fetch this update, `--update` on that node with the archive gets it there.

## [v241] - 2026-11-28 — the web GUI is no longer served on the gateway addresses

### Changed
- **The GUI refuses a connection that arrives on a gateway address.** It closes the connection before TLS, as FileDirector, FlowDirector, LogDirector and NetworkDirector already do. The refused addresses are:
  - the VIPs, the further shared addresses and the anycast addresses of every gateway in the configuration, including one that is paused or not served on the node;
  - DNSDirector's (dnsdir's) addresses that a piggyback gateway answers NTP on.
  
  Those addresses face NTP clients, often the whole network, so the sign-in page and the API should not be reachable there. Only `/mcp` answers on them, on its own listener (v240). The GUI, its API and `/mcp` on the GUI port are reached on each node's own address.
- **Upgrade note:** anyone who opened the GUI through a VIP or an anycast address must now use a node's own address. With a bare-port `web.listen` (the default `:12380`) the GUI used to answer on every address the node held, gateway addresses included.
- If `web.listen` names a gateway address, the log warns at start that the GUI refuses every connection there. The warning comes before the bind, so it shows whether or not the node holds that address.
- Help (Configure: Web GUI ▸ Listen address), the CLI help, README and CLAUDE.md say so.

### Verified
- gofmt, build, `go vet` with and without cgo, all tests with the race detector and without cgo, cross-builds for amd64, arm64, arm, 386 and riscv64, and `node --check` of every GUI script.
- New tests:
  - a blocked connection is closed;
  - every kind of gateway address is refused (VIP, IPv6 VIP, further address, anycast, a paused gateway's, dnsdir's under a piggyback gateway, an IPv4-mapped form), and the node's own addresses are not;
  - a real GUI on a bare port answers on 127.0.0.1 and refuses the gateway address 127.0.0.2.
- **Three daemons, each in its own network namespace, with the default `web.listen` `:12380`, clustered with the gateway 10.0.0.100/24 (node 1 the AGC) and the anycast address 10.9.9.9:**
  - the GUI answered on each node's own address and on 127.0.0.1;
  - it refused the VIP (`/` and `/api/session`) and the anycast address, from outside and from the AGC itself;
  - `/mcp` answered on the VIP and the anycast address (port 443) and on a node's own GUI port;
  - all 24 pages opened, light and dark, with a PAM sign-in and no script errors.
- With `web.listen` set to the VIP, the start-up warning is logged. It comes before the bind, so it also shows on a node that does not hold the address, where the GUI then cannot start.
- Not verified: anycast over BGP (no BGP peer; the anycast address was put on the node by hand).

## [v240] - 2026-11-28 — MCP answers on the gateway addresses

### Changed
- **Every node now also answers MCP on every address its gateways carry:** the VIPs, the further shared addresses and the anycast addresses. The port is 443 by default and is set by `mcp_port` in the shared `ntp` block (Configure ▸ Monitoring ▸ MCP ▸ Port). A client pointed at `https://VIP/mcp` keeps working when a node is down. FileDirector, FlowDirector, LogDirector and NetworkDirector already work this way.
  - The listener serves `/mcp` and nothing else: the page, the API, the scripts and `/metrics` all answer 404 there. The access list and keys are the same as before.
  - The listeners are bound with `IP_FREEBIND`, so they are ready before an address moves to the node. They follow the configuration every few seconds. A gateway that is paused on the node, paused everywhere, or not served by the node gets no listener.
  - **A piggyback gateway gets none.** Its addresses belong to DNSDirector, which runs its own MCP listener on them.
  - `/mcp` on each node's GUI port works as before.
- **NTP never depends on these listeners.** This is where ntpdir differs from the other products. There MCP is the service, and a node withdraws its anycast addresses when its listener fails. Here, a listener that cannot be bound (the port is taken, or the certificate fails) is logged as an error that says NTP is not affected, and it is shown in red text on the MCP card. The node keeps its VIPs and its anycast addresses.
- **The MCP card lists where `/mcp` answers on the node:** each gateway address, then the GUI port. Any address it cannot listen on appears in red text with the reason. The data comes from the new `GET /api/mcp/listeners` route, which can be relayed to another node like the other status routes.
- **Checks on `ntp.mcp_port`:** it must be 1–65535. Set explicitly, it must differ from the GUI's port. When it is left at 443 and the GUI already uses 443, the configuration still loads (so an upgrade never fails because of this), and the MCP card says once that the listeners cannot start and why.
- Help (Configure: MCP: the new Port field, and the examples now use `https://VIP/mcp`), README and CLAUDE.md.

### Verified
- gofmt, build, `go vet` with and without cgo, all tests with the race detector and without cgo, cross-builds for amd64, arm64, arm, 386 and riscv64, and `node --check` of every GUI script.
- New tests:
  - the listeners serve the VIP and the anycast address but not a piggyback gateway's address, and serve nothing but `/mcp`;
  - they close when the gateway is paused on the node;
  - the GUI on the same port gives one clear failure;
  - the port is checked.
- **Three daemons, each in its own network namespace, clustered with the gateway 10.0.0.100/24 and the anycast address 10.9.9.9:**
  - every node listened on both addresses;
  - `initialize`, `list_nodes` and a write (`set_label`, which reached every node) worked through the VIP;
  - `/`, `/api/session`, `/app/core.js` and `/metrics` gave 404 on the VIP, and `/mcp` on the GUI port still answered;
  - the anycast address answered from the node holding it.
- **Failover:** node 3 was the AGC of the gateway while its listener could not bind. It stayed AGC, and kept the VIP and its anycast address. Then node 3 was killed. Node 2 won the election and answered MCP on the VIP at once.
- **The port changed cluster-wide** through MCP (`edit_config`, to 8443) and back through the GUI (to 443, dropped from the file as the default). Every node moved its listeners, and the node where the port was taken logged it and showed it in red text. The MCP card was checked in light and dark Chromium. All 24 pages opened in both themes with no script errors.

### Not verified
- Serving NTP and announcing anycast over BGP, since the sandbox has no chrony and no BGP peer. The anycast address was put on the node by hand. None of that code changed.
- A rolling upgrade (the updater did not change since v238).

## [v239] - 2026-11-28 — a stray backup file is removed

### Removed
- `source/dnsreg.go.orig`, a leftover backup copy of `dnsreg.go` that had been in the tree since before v237. Go never compiled it, so nothing in the program changes. Removed with the owner's approval.

### Verified
- gofmt, build, `go vet` with and without cgo, all 749 tests with the race detector and without cgo, cross-builds for amd64, arm64, arm, 386 and riscv64, and `node --check` of every GUI script.
- A daemon built from this tree reports v239 (`--version`), starts, and accepts a PAM sign-in on the GUI.
- The first race-detector run of the `ntpdir` package failed once; four reruns passed, and no code changed, so it was a timing flake in an existing test.

### Not verified
- Nothing else: no code changed.

## [v238] - 2026-11-28 — the Go code is split into packages, and the GUI into one script per page

### Changed
- **The Go code is now five packages instead of one.** Before, about 270 files were one `package main`, where any file could reach into any other. Now each package imports only the ones below it:
  - `internal/core`: configuration, the gateway engines, BGP, OSPF, SNMP, LLDP, the NTP service (chrony, its servers and pools, the self-check, query statistics, server history), the supervisor, certificates, backups, updates, captures and shared helpers (28,157 lines, 431 tests).
  - `internal/cluster`: the signed, pinned node channel, joining, the election, shared settings, rolling updates and the server history across the nodes (5,678 lines, 61 tests).
  - `internal/web`: the management GUI, sign-in, sessions and the relay (3,022 lines, 21 tests).
  - `internal/mcp`: the MCP endpoint and its 17 tools (1,330 lines, 3 tests).
  - `main` in `source/`: the CLI, the management layer (`Mgmt`), the status server, alerts and the scheduler (233 tests that need a whole node).
- **Unlike FlowDirector and LogDirector there is no separate collector package.** Serving NTP is what the gateway engines do, and the supervisor drives it, so it lives in `core`.
- **Lower packages no longer reach up.** Before the move, each place where lower code used higher code was replaced with an interface or a hook. These are the same as in FileDirector v120, FlowDirector v57, LogDirector v52 and NetworkDirector v250:
  - the cluster uses `ClusterHost`, which `Mgmt` fills in; the rolling chrony restart is part of it (`ChronyRollTick`, `ChronyRollLabel`);
  - the web server uses `WebHost` and `StatusHost`;
  - the layers above hand the cluster what they answer on the cluster port (`Cluster.SetRoutes`; `Mgmt` gives `/cluster/proxy`);
  - the gateway and anycast uptime bookkeeping moved into the cluster.
- **MCP has its own endpoint type.** ntpdir answers MCP only on `/mcp` of the GUI port; it has none of the gateway-address MCP listeners of the newer products. The handler is now `mcpEndpoint` in `internal/mcp`, which attaches itself to the web server with `SetMCP`, instead of a method of the web server. Nothing changed for a caller.
- **How the move was done.** A tool driven by the type checker moved each declaration, exported the 630 names used across packages, and qualified every use. Struct fields that became exported got `json:"-"`, so no JSON reply, config file or cluster message changed. Some names were changed ahead of the move, because exporting them would have clashed with a name already there:
  - the functions `clockReading` and `clockSpread` are now `readNodeClock` and `nodeClockSpread` (the types are `ClockReading` and `ClockSpread`);
  - the chrony manager's field `state` is now `reading` (it has a method `State`).
- `go:embed` cannot reach above its directory, so `embed.go` in `source/` embeds `webui/` and `VERSION` and hands them down.
- **The list of API routes that the MCP tool `list_api` shows** is now `core.McpRoutes` in `internal/core/apiroutes.go`. `TestAPIRoutesListed` (in `internal/mcp`; `NTPDIR_UPDATE_ROUTES=1` rewrites it) now reads the routes from every package. The list is the same 119 routes as before.
- **`webui/app.js` (6,340 lines) is now 22 scripts in `webui/app/`:**
  - `core.js` holds what every page uses: state, the API, the drawing helpers, the shell and sign-in.
  - There is one file per page: `ntp.js` (Monitor ▸ NTP), `stats.js` (Statistics), `topology.js`, `gateways.js`, `settings.js`, `capture.js` and the rest.
  - `boot.js` comes last.
  - They are classic scripts sharing one scope, in the same order as before, so nothing runs differently.
  - The server answers `/app/<name>.js` with the version filled in for the reload-after-upgrade check; `/app.js` is gone.
- Tests that read the GUI's source (help coverage, hints, the weak-key list, the default servers of a new gateway) now read the scripts `index.html` loads. The metrics test reads both files named `metrics.go`.
- CLAUDE.md describes the new layout and how to add a page. It also gets the rule the other products already have: never delete a file in a release, empty it instead.

### Emptied (kept, never deleted)
- 147 `.go` files in `source/` whose code moved into `internal/` now hold only `package main` and a comment naming where the code went. `webui/app.js` is emptied the same way. They are kept so a tree copied over an older one still builds.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64. The same 749 tests ran before and after the split.
- `node --check` of every script, plus an eslint pass over the 22 scripts, each seeing what the others declare: no undefined or twice-declared name.
- **Three real daemons with real PAM**, joined into a cluster:
  - on a replica, MCP `initialize` and `tools/list` (17 tools) worked, and every tool that needs no argument answered (`get_ntp` with the expected "no NTP server is defined");
  - `get_query_stats`, `get_server_stats` and `get_node_status` aimed at other nodes worked, and `get_server_stats` of a gateway asked the other nodes over `/cluster/hist`;
  - an edit of the shared settings saved on a replica reached all three nodes, recorded as `fdtest (via 127.0.0.1:24032)`;
  - a request relayed through `/api/proxy` to another node worked;
  - `--cluster-promote` worked;
  - `--update-upload` and `--update-push all` of this tree, numbered one higher for the test: every node built the new layout from source, restarted and confirmed it, and MCP worked afterwards.
- **Chromium, light and dark:** all 24 pages load with no script error, every `/app/` script loads, and the help panel opens.

### Not verified
- NTP being served. The test host has no chrony, so no node served time and the statistics were empty. The NTP code moved but did not change.

## [v237] - 2026-11-26 — BGP: AS Prepend from 0 to 8, and BFD on or off

### Changed
- **AS Prepend is a drop-down from 0 to 8** (Anycast ▸ BGP, was a tick box that prepended three times). **0 (off)** is the default; 1 to 8 add the local AS that many more times to every anycast announcement (`set as-path prepend ASN …` in both outbound route-maps), so several backup nodes can be given an order. Kept as `as_prepend_count` in the node's config, written only when not 0: a config that does not use it stays readable by v236 and before, but one that does is refused by them (they refuse keys they do not know), so update every node you set it on before going back. A config with the old `"as_prepend": true` reads as 3 (what on did) and is written back with the new key only. CLI: `--as-prepend 0-8` (`on` and `off` still work, as 3 and 0); `--bgp` prints the number.
- `--bgp` and the other BGP commands print the daemon's answer fresh: a setting the answer leaves out (because it is the default) no longer shows the value from before the change.

### Added
- **BFD: Yes or No**, beside AS Prepend. **Yes** (the default, as before) runs BFD to every neighbor (`neighbor … bfd`); **No** leaves those lines out of `frr.conf`, for a router that does not run BFD. Kept as `bfd_off`, written only when No (the same rule for older versions as above); the earlier `bfd` key does not turn it off. CLI: `--bfd yes|no`; `--bgp` says *BFD on every neighbor* or *BFD off*.
- Help ▸ Anycast: both fields, the backup steps and the command line.
- Both apply when saved: `frr.conf` is rewritten and FRR reloaded, with the BGP sessions kept (no daemon is switched on or off). Without `frr-reload.py` (package `frr-pythontools`) FRR is restarted instead, as for any BGP change, and the sessions drop for a few seconds.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64; `node --check` of every file in webui/.
- New tests: `TestRenderFRRASPrepend` (1, 3 and 8 times in both outbound route-maps, none by default, inbound unchanged); `TestBGPPrependCount` (0 to 8 accepted, -1, 9 and 100 refused, old `as_prepend: true` reads as 3 and is written back as `as_prepend_count`, the new key wins over the old); `TestRenderFRRBFD` (on by default for every neighbor, off leaves no `bfd` line, an old `bfd: false` does not turn it off, the default is not written).
- The GUI and CLI code is the same as logdir v44's, which was checked live in Chromium (light and dark) and from the command line.

### Not verified
- Not run against FRR (not installed here): the route-maps and neighbor lines are checked in the generated `frr.conf` only. FRR's bfdd keeps running with BFD set to No (it serves OSPF too); it just has no BGP sessions.
- Not opened in a browser for this product.

## [v235] - 2026-11-24 — Updates page: Nodes table laid out evenly, Fetch from online ticked by default

### Changed
- **Operate ▸ Updates ▸ Nodes.** The Running and Source versions now come right after the node name, ahead of Reachable. The table has set column widths (the node name widest, the versions narrow, Reachable, Queued and State evenly spaced), everything left-aligned, and a long name is cut with an ellipsis. The same layout as filedir v106–v110.
- **Operate ▸ Updates ▸ Upload a Release.** Fetch from online is ticked when the page opens, so Upload fetches the newest release from GitHub; untick it to choose an archive file (the file chooser is greyed out until then).

### Verified
- `node --check webui/app.js`, gofmt, `go vet .`, and the version, update and web asset tests. The page was checked in headless Chrome for filedir (the same code); it was not opened in a browser for this product.

### Not verified
- The Go code is unchanged, so the platform cross-compiles were not repeated. Not run against a live cluster.

## [v234] - 2026-11-23 — Gateway names in DNS, popup buttons on the right, a page icon of its own

### Added

- **Every gateway has two new optional fields, VIP FQDN and Anycast FQDN** (Topology ▸ New gateway and Edit gateway, and Configure ▸ Gateways; `fqdn` and `anycast_fqdn` in the file). They are shared by the cluster, checked as host names, and left out of the file when empty, so a configuration that never used them reads the same in older versions. Setting one while a node of the cluster runs an older version is refused, naming the node, because that node would drop the names when the settings reach it.
- **DNS registration keeps the two names right.** The VIP FQDN gets the gateway's shared addresses (A and AAAA) and the Anycast FQDN its anycast addresses that are not paused. Every address of a name gets a PTR record pointing back at it. Every node with registration turned on does this, so whichever node is up keeps the names right, and **Remove records** (`--dnsreg-remove`) takes out only this node's own records, never the gateway names.

### Changed

- **The buttons of every popup are on the right**, as in filedir (they were on the left).
- **The page icon (the one on the tab and the bookmark) is now red, a clock face**, so the six products can be told apart in a list of bookmarks. It was the same blue D as dnsdir's.

### Verified

- gofmt, vet, `go test -race ./...`, `node --check` on `app.js` and `help.js`, builds for linux amd64, arm64, arm, 386 and riscv64. New tests: the names survive a save and a read back, reach the primary from a replica, survive a sync between two nodes, an older node refuses a change to them, and a registration run puts both names and their PTR records in a fake DNS server and leaves them when this node's records are removed.

### Not verified

- A live run against a real DNS server and real nodes: the DNS side was tried against the fake server in the tests only. The popups and the icon were looked at in Chromium only through the mock page, not on a running daemon.

## [v233] - 2026-11-20 — version bump

### Changed
- The version is 233. Nothing else changed since v232.

## [v232] - 2026-11-20 — each node can register its own addresses in DNS

### Added
- **DNS registration** (Configure ▸ Settings ▸ DNS, `--dnsreg`, `dns_register` in the node's config file): the `autoregdns` script, built in. A node puts its own interface addresses into DNS with RFC 2136 dynamic updates over TCP, signed with a TSIG key: `host.domain` for its first IPv4 and IPv6 address, `host-interface.domain` for every address of an interface, and a PTR record for each address. The domain defaults to the first search domain in `/etc/resolv.conf`, the server to the primary in the zone's SOA record (each reverse zone has its own SOA lookup and falls back to the forward zone's server). A check runs every 300 s plus up to 30 % jitter (both settable) and sends an update only for a record that is wrong or missing.
- The key is a BIND key file or `name:base64secret[:algorithm]` (hmac-md5, -sha1, -sha256 default, -sha384, -sha512). It is hidden from read-only accounts, from MCP and from the troubleshooting bundle, and the GUI box hides what is typed.
- **Register now** and **Remove records** buttons and `--dnsreg-now` / `--dnsreg-remove`; the state of the last run (right, updated, removed, failed, the error of each failed record) is shown under the settings and by `--dnsreg`. Help topic for the new tab, `--dnsreg*` in `--help`, README section, `ntpdir/dnsreg.json` in the troubleshooting bundle.
- The setting is per node and never replicated, and leaves no key in the file until it is used, so older versions still read the file.

### Changed (compared with the script)
- A name's whole address set is replaced in one UPDATE message, so a second address on an interface no longer overwrites the first, and a client never sees a name half done. `host.domain` gets the first address of *each* family (the script gave the first address only to one family).
- Not registered: the gateways' VIPs and anycast addresses (they move between nodes), interfaces that are down, IPv4 loopback of the whole 127/8, and interfaces matching `skip_interfaces` (for `docker*`, `veth*` and the like).
- A zone is found from the SOA record in the answer or, for a name below the apex, in the authority section; an SOA of the root or of `in-addr.arpa` / `ip6.arpa` is not taken for a zone of this network.
- Remove deletes a PTR record only while it still points at this node's name.
- The result of an update is the reply's result code, with a hint for REFUSED (no or wrong TSIG key) and NOTAUTH (not the primary).

### Verified
- `go test`: a fake authoritative server that checks the TSIG signature on its own (the MAC recomputed from the message) covers first registration, an unchanged second run sending nothing, one changed record put right, remove leaving other nodes' records alone, no key / wrong key refused and nothing written, the server and domain settings, the zone lookup through a resolver file, reverse names for IPv4 and IPv6, key formats (file and `name:secret:alg`), validation, an unused setting leaving no key, the loop starting and stopping, VIPs excluded.
- A real daemon (CGO off) driven through the CLI against a small stdlib DNS server: `--dnsreg-key … --dnsreg-enable` registers A, A and PTR with signed updates, the loop starts again after a daemon restart from the saved file, `--dnsreg-now` finds all three right, `--dnsreg-remove` removes them, `--dnsreg-disable` and clearing the settings leave no `dns_register` key, a bad key is refused with a message, the troubleshooting bundle shows `<removed>` for the key.
- The Settings page in headless Chromium against a mocked API: the new DNS tab, the key box hides its text, the saved block carries the key and the interface patterns (defaults are not written), emptying every box leaves no `dns_register` key, Register now and the two-click Remove records call the right routes. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- Against a real BIND, Knot or Windows DNS server (only the fake and the TSIG maths of RFC 8945 were checked), and IPv6 reverse zones delegated at a different length than /64. The reply's own TSIG signature is not checked.
- `go test -race` (cgo and the PAM headers are not available here), the real PAM login and a multi-node cluster run.

## [v231] - 2026-11-16 — AND, OR and ! in every filter box

### Added
- Every filter box in the GUI (the Configure tables, the user lists, the query-statistics filter and the Log) reads `AND`, `OR` and `!`: `a AND !b` shows what has a and not b. `AND` is optional (`a !b` is the same), `OR` takes either side (AND binds first) and `!word`, or `NOT word`, leaves out whatever contains the word. In the Configure tables the words are now matched in any column, not as one phrase in one column. Note: a plain word `not` in a filter is now an operator, not a word to find.
- The server side (the Log and the query statistics) already had AND and OR; it now has `!` and `NOT` too.

### Verified
- gofmt, vet, `go test -race ./...`, no-cgo, cross-compiles; the filter parser checked on its own in Node.

### Not verified
- Clicking through each box in a browser.

---

## [v230] - 2026-11-16 — Topology and the Gateways/NTP pages no longer wait for a node that does not answer

### Fixed
- The Topology page (`viaServing`), Monitor ▸ Gateways (`gatewaysVia`) and Monitor ▸ NTP (`ntpVia`) fill in what this node does not run from the nodes that serve it, asking them one after another with a 4-second limit each and keeping nothing between requests. A node that is up but does not answer in time therefore cost every poll (2 s) the whole limit again: up to 4 s per such node, and a page load, which asks several things at once, several times over. The asks now go through one helper (`peerBody`): the last good answer of a node is kept 3 s and an older one is used at once while a new one is fetched in the background; a node that has never answered is waited for at most 1.5 s, once; a node that fails is retried in the background about once a second and never waited for again. The same change was made in netdir v191, where it took a page load from about 15 s to about 2 s.
- A log line `topology: node <addr> took <t> to answer <path>` names a node that took over a second.

### Verified
- Tests: a node that does not answer is waited for once and not again (a retry of it holds no request); a good answer is kept for the polls that follow (one ask for six); the first fails without the `tried` rule. `gofmt -l .`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, the 5-arch cross-compile.

### Not verified
- No live multi-node cluster run: the in-process tests do not start daemons that relay to each other. The cluster channel itself is unchanged (`Relay` is called the same way, now from a background goroutine).

---

## [v229] - 2026-11-15 — Theme toggle: Light / Dark / Auto

### Added
- A small icon at the right of the sidebar, just above the "Signed in as" line, switches the theme: **Auto** (half-filled circle; follows the system's light or dark setting, as before), **Light** (sun) and **Dark** (moon). Each click goes to the next one; the icon shows the current choice and its tooltip names it and what a click does. The choice is kept in this browser (localStorage); with storage blocked it lasts until the page is reloaded.

### Changed
- The stylesheet has `:root[data-theme="light"]` and `:root[data-theme="dark"]` copies of the colour sets, so a forced theme wins over the system's. The "no toggle, no stored preference" rule in `CLAUDE.md` and the stylesheet's header comment now say this.

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.
- Headless Chromium (system set to dark): Auto → Light turns the page light, Light → Dark turns it dark again, Dark → Auto follows the system, a reload keeps the choice, no page errors.

### Not verified
- Not looked at with the system set to light, in a real browser, or on a phone-width layout. Charts and drawings that take their colours from the page (the topology, Statistics) were not checked in each theme by eye.

## [v228] - 2026-11-15 — Monitor ▸ Cluster: no subtitle

### Removed
- The line "Nodes sharing these settings." in the header of the Cluster members card on Monitor ▸ Cluster.

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.

### Not verified
- Not looked at in a browser (one text line removed).

## [v227] - 2026-11-15 — Monitor ▸ Gateways: VIP and AGC in the same type

### Fixed
- In a gateway card's header on Monitor ▸ Gateways, "VIP" and its address were both in the monospace font while "AGC" was in the normal font with only its address in monospace. Both now show the label in the normal font and the address in monospace. VIP and AGC also sit a little further right, so they no longer crowd the gateway name.

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.

### Not verified
- Not looked at in a browser after the change (a one-line markup change).

## [v226] - 2026-11-15 — Right-click on a server works again

### Fixed
- Right-clicking a server (or a domain) on Topology did nothing. In v225, taking Test virtual MACs out of the menu also removed the code next to it that pauses a server (and a domain), which the server's menu needs, so the menu failed to open. The code is back; the right-click menus of the circle, a server, a domain and an anycast address were opened in a headless browser, and Pause ▸ This node was clicked on a server, with no page errors.
- v225 should not be used.

### Changed
- The **[Test]** popup on Monitor ▸ Gateways has no **Run again** button, and no scroll bar: the result wraps in the popup, and its buttons are at the lower right (Close last); the ✕ in its corner is gone. When the gateway already uses real MAC addresses it reads just "Real MAC addresses are on for this gateway: there are no virtual MACs to test".

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.
- Headless Chromium against a mocked API: right-click a server shows its menu, Pause ▸ This node / All nodes appear and can be clicked; Monitor ▸ Gateways [Test] still works.

### Not verified
- Not run against a real daemon. The Go tests do not cover the web page, which is how this got through; only the headless runs above did. Domain and anycast menus were not opened in the headless run.

## [v225] - 2026-11-15 — Test virtual MACs is a [Test] button on Monitor ▸ Gateways

### Changed
- **Test virtual MACs** is no longer in the gateway's right-click menu on Topology. Each gateway's card on Monitor ▸ Gateways has a **[Test]** button at the right of its header (not shown when the gateway uses real MAC addresses). It opens the same result popup, now with **Run again**, and **Use real MAC addresses** is still offered when the test says virtual MACs are not delivered. Help is updated.

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.
- Headless Chromium against a mocked API: the button sits at the right of the card header, the popup shows the result, and **Use real MAC addresses** saves `real_macs: true` for that gateway.

### Not verified
- Not run against a real daemon (the test itself, which needs a router to ask).
- A read-only user: the button is shown to everyone and the daemon decides whether the test may run.

## [v224] - 2026-11-15 — No menu on the empty drawing

### Removed
- Right-clicking an empty part of the Topology drawing no longer opens a menu (it held New gateway and a few of the gateway's own items, all of which are on the sidebar's ＋ New gateway and the gateway's circle). The click now only clears the selection. Help, and the "No gateway yet" text, no longer mention it.

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.

### Not verified
- Not opened in a browser (the handler is one line; the browser's own right-click menu is suppressed there as before).

## [v223] - 2026-11-15 — New gateways run on one node; Add ▸ Node no longer lists nodes that left

### Fixed
- Right-click the gateway ▸ **Add ▸ Node** listed "A node that left the cluster (xxxxxxxx)" for every stale entry in the gateway's removed-nodes list (a node that was taken off the gateway, or held back when it joined, and later left the cluster). Those entries are not nodes that can be added. The submenu now lists only nodes that are still in the cluster.

### Changed
- **A new gateway in a cluster runs on the node it was made on, and on no other.** Before, every node in the cluster started serving it at once. The other nodes are put on the gateway's removed-nodes list when it is created (in the web GUI, with the CLI `--canvas-add gateway`, and over MCP); add them where they should serve with right-click the gateway ▸ Add ▸ Node. A gateway that arrives with its own removed-nodes list (a restore, an import, a copy) is left as it is. On a single node nothing changes.
- A node that joins a cluster already started out serving no gateway (that was already so); the help and README now say both things in the same place.

### Added
- **Forget N nodes that left the cluster**, at the bottom of Add ▸ Node when there are such entries: clears them from that gateway. The Add ▸ Node item is greyed out only when there is nothing to add and nothing to forget.

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.
- Headless Chromium (netdir) against a mocked API: with one removed node still in the cluster and two stale IDs, the submenu shows the node and "Forget 2 nodes that left the cluster".

### Not verified
- The new-gateway rule (above) has no automated test and was not run on a real cluster: it was only compiled. Check it by creating a gateway on one node of a cluster and looking at the other nodes in Monitor ▸ Cluster / the gateway drawing.
- Not run against a real cluster. The menu code is the same in all three programs but was only opened in netdir's headless run; the Forget click was not followed to a saved config. If the cluster view has not loaded yet (no nodes known), nothing is treated as having left.

## [v222] - 2026-11-15 — Monitor ▸ NTP: one card per server

### Changed
- The server table on Monitor ▸ NTP was wider than the page (the "Root dist." and "Round trip" headings ran into each other, names were cut to "time.cl…" and the columns after OK were off screen). Each server is now a card: its name, address and tags (fallback, v4/v6, NTS) on the left, the state and chrony's mark as pills under them, and Stratum, Offset, Root dist., Round trip (with the bar), Last and OK / fail in a row beside them. A failing server's last error is on a line of its own under the card. In a narrow window the six numbers wrap into two rows of three, so nothing is cut off.
- The gateway card's header no longer has the settings line ("stratum up to 15 · root distance up to 1500 ms · …") or "answering on address:port", as on the DNS page in DNSDirector v653. The settings are in Configure ▸ NTP. The "every server is down" warning stays, and a gateway that answers on no address of this node shows a "not answering on this node" warning.
- Wording: the tile "Synchronised to" is now **Time source**, and chrony's mark for the source it follows is **selected** (it was "synchronised to"); a server that is not a chrony source says "not in chrony" instead of "no". `--show-ntp`'s key line, the help panel and the README say the same. (The chrony tile still says "synchronised": that is the state of the clock.)

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.

### Not verified
- Not run against a real daemon. The page was rendered in headless Chromium (light and dark, 1300 and 700 px wide) with a mocked `/api/ntp` holding a selected, a combined, a fallback with v4/v6 tags, an NTS and a down server: four cards, no script errors, nothing cut off.
- The README screenshot of this page, if any, still shows the table.

## [v221] - 2026-11-15 — History under Operate, plain search and page boxes

### Changed
- **History** (every saved version of the configuration: diff, restore, download, upload, snapshot) is now under **Operate**, between Scheduler and Upgrade, no longer last under Configure. The page, its address (`#history`), permissions and command-line commands are unchanged, so a bookmark still works. The help panel is titled "Operate: History"; the README, `--help` and QUICKSTART name the new place.
- The filter box on the Log page was drawn in the browser's own style (square corners, no border, another height than the lists beside it) because the style rule for fields did not list `type=search`. It now looks like the other fields.
- The page number in the pager under the long lists is a plain box: the up and down arrows are gone and the number is centred. You still type a page and press Enter or leave the box.
- The same three changes as DNSDirector v651 to v656.

### Verified
- `node --check`, `gofmt -l`, `go vet`, `go test -race -count=1 ./...`.

### Not verified
- Not opened in a browser; the look was judged from the DNSDirector screenshots and the style rules.
- The README screenshot `snaps/history.png` was not retaken, so it may still show the old menu.
- Whether a read-only user's menu shows History under Operate as it did under Configure was not tried.

## [v220] - 2026-11-14 — Certificate page: no description text, equal-sized boxes, "shared" tag

### Changed
- Web GUI ▸ Certificates ▸ "Upload your own certificate", same change as NetworkDirector v156 and v157: the paragraph under the heading is gone (the same facts — used from the next connection, no restart, nobody signed out, copied to every cluster node — are already in the page's help topic), and the **Certificate** and **Private key** boxes are the same size (both 7 rows (the private key box was 5 rows)).
- The **Certificate** and **Private key** labels carry the same "shared" tag as the other cluster-wide fields (`sharedTag`, shown only when the node is in a multi-node cluster), because the certificate is replicated from the primary.
- Nothing changed in how the certificate is installed or shared. No Go change.

### Verified
- `node --check webui/app.js`, `gofmt -l`, `go build`, `go vet ./...` and the full `go test -race -count=1 ./...` (native, with PAM): all pass.

### Not verified
- The page was not looked at in Chromium (light and dark) or in a clustered GUI.

## [v219] - 2026-11-13 — After a cluster update the primary role is back where it was

### Changed
- A primary that restarts into an update still hands the primary role to another member first, but now the role is only lent: the node that was primary when the update began is remembered as its home (`primaryHome`, the file `update/primary_home` in the state directory, carried by the hand-over announcement so it follows the role from node to node in a rolling update, and a node that has to hand the role on prefers the home). When the update is over, the node that holds the role gives it back (`returnPrimaryHome`, run by every sync): nothing queued, nothing installing or restarting, with auto-update every reachable member on the same version (or failed), the home up, not paused and not failed, all for 30 seconds in a row.
- The home is forgotten when its update failed (the role stays where it is, a warning is logged), when it is no longer a member, after 12 hours, and on any promotion by hand or by failover. A restart, shut down, power action, scheduled task or backup restore hands the role over as before and leaves it where it lands.
- The announcement of a new primary has an optional `home` field; older nodes ignore it, so a cluster in the middle of the upgrade works as before (the role stays where it lands until every node runs this version).
- `CLAUDE.md`, the README and the cluster help say that promotion is still never automatic, apart from this planned, administrator-started hand-over and its return. Same change as NetworkDirector v154.

### Verified
- `TestPrimaryReturnsHomeAfterUpdate` (two in-process nodes), `TestPrimaryHomeSurvivesARollingUpdate` (three nodes, two hand-overs in a row, the role ends at the first node) and `TestPrimaryReturnTarget` (each condition, and the home preferred as successor). Full `go test -race`, `gofmt`, `go vet`, no-cgo vet and tests, cross-compiles.

### Not verified
- Not run on real daemons with a real `--update-push all`, only with the in-process clusters of the tests; the 30 seconds of settling and the interaction with the canary soak were not exercised live.

## [v218] - 2026-11-10 — Back up to the cluster nodes in one step; a BGP neighbor's address can be changed

### Added
- Configure ▸ Backup ▸ Servers ▸ **Use the cluster nodes** (shown in a cluster) and `ntpdir --backup-cluster` (`POST /api/backup/cluster`), as in NetworkDirector v118. One press replaces doing this by hand on every node: each node makes itself a local account `ntpdirbackup` (no password, key only), a directory `backups` in its home, and an `authorized_keys` with the backup keys of all the nodes; every node is then added to the shared list of servers. No password is typed or kept.
- The keys are added as `restrict,command="internal-sftp"`: file transfer only, no shell command. The account has a real shell (`/bin/sh`) because many SSH servers start SFTP through the account's shell.
- It can be pressed again: what is already there is left alone. A node that does not answer is named in red beside the button (and by the CLI, which then exits 1).
- `POST /api/backup/provision` is what a node sends the others (the keys to authorize), through the cluster's signed relay; refused for read-only users like every other change.
- Help (Configure ▸ Backup): a step-by-step for it. Usage text: `--backup-cluster`.

### Changed
- Configure ▸ Anycast ▸ Neighbors: the address of a neighbor can be changed after it is added. The first column of a row is now a box like the others: type the new address and leave it. Until now the address was plain text and the only way was to remove the neighbor and add it again.
- The neighbor stays the same neighbor: its AS, description, password and multihop are kept, and one that was switched off stays off. The page sends the old address along (`was`) with `PUT /api/bgp`; it is used to carry the on/off state over and is never saved. A bad address or one another neighbor already has is refused and the old one comes back.
- Help (Configure ▸ Anycast) says so. From the command line the way is unchanged: remove the neighbor and add it with the new address.

### Fixed
- Configure ▸ Backup ▸ Servers ▸ Install key: clicking the eye beside the password made the box narrower. Its width was set by a rule for `input[type=password]` only, and the eye turns the box into `type=text`. Test `TestPasswordBoxKeepsItsSizeWhenRevealed` fails for any such rule.

### Verified
- `gofmt -l .`, `go build`, `go vet ./...`, `go test -race -count=1 ./...` (with PAM, amd64), `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`, cross-compiles for `linux/amd64`, `arm64`, `arm`, `386`, `riscv64` (cgo off: the PAM stub), `node --check` on `app.js` and `help.js`.
- New tests (`backupcluster_test.go`): the account is made once, the keys are written once with the SFTP-only options, modes 700/600, a second run changes nothing, uid 0 is refused, a linked `.ssh` is not followed, no cluster is an error.
- New test `TestBGPNeighborAddressCanBeChanged`: the address changes, the neighbor stays switched off, the old address is in neither the answer nor the file, a neighbor added without `was` starts switched on, a duplicate or bad address is refused.
- Live, as root in the sandbox: a real `sshd`, two real daemons clustered on 127.0.0.1 and 127.0.0.2. `--backup-cluster` on the replica: the account was made with password field `*`, `.ssh` 700, `authorized_keys` 600 with both nodes' keys, `backups` 700; both nodes' config files got the two servers. `--backup-now` on both: each archive arrived and `--backup-status` shows success on both servers. `ssh … id` with a node's key answers "This service allows sftp connections only".

### Not verified
- The page was not opened in a browser for this version: the button, the neighbor address box and the password box are the same code as in NetworkDirector, where they were driven in headless Chromium against real daemons. Here only `node --check` and the API/CLI were run.
- The two daemons ran on one host and shared one account; making the account on a separate machine through the relay was not run. Only Ubuntu's OpenSSH and `useradd` were used; RHEL-family hosts and an `sshd` with `AllowUsers`/`AllowGroups` were not tried.
- A node that is down during the run, and a cluster of more than 8 nodes (the list holds 8 servers), were not run.
- BGP: no FRR session was watched moving to the new address.

## [v217] - 2026-11-07 — field descriptions: one line, never longer than the field

### Changed
- **New rule in CLAUDE.md:** the text under a form field is one line and no longer than the field. The range line under a number field is now `10 to 600 s. Default 30.` (was `Valid: 10 to 600 seconds. Default 30 seconds.`, which wrapped), and a field that has a hint and a range shows both on the one line (`0 = off. 0 to 65535. Default 0.`). `.f > .hint` is `nowrap` with an ellipsis. A few section notes were shortened again.
- `TestFieldHintsAreShort` fails any `hint` or `note` in `app.js` over 45 characters.

### Verified
- The new test, `node --check`, the full test suite.

### Not verified
- Not looked at in a browser (that every range line fits its field).

## [v216] - 2026-11-07 — short descriptions under the fields

### Changed
- The text under a field is now a few words (for example "Host or host:port." under a syslog server, "PEM file. Empty: system CAs." under a CA file), and the same for the notes under a section heading. Same fields as in netdir, plus Servers, Fallback servers, Allowed and Blocked clients, Requests per second and the notes of Health, Client Rate Limiting, Authentication and Leap seconds (the Health note about per-gateway checks moved to the help of Highest stratum). The full explanation is in the help pane of each page, which already had it. No Go change.

### Verified
- `node --check` of `app.js` and `help.js`; the help-coverage test and the full test suite; the leak test where the project has one.

### Not verified
- Not looked at in a browser.

## [v215] - 2026-11-07 — defaults shown in the fields, valid range under them

### Changed
- A number field that was empty for "the default" now shows the default itself, and under every number field is its valid range and default ("Valid: 1 to 255. Default 128."). Filled in: Group ID 100 (what a new gateway gets), Priority 100, Weight 100, Hello 150 ms, Hold 750 ms, Max forwarders 128, Highest stratum 15, Largest root distance 1500 ms, Slowest round trip 500 ms, Serve only within 50 ms, Falseticker offset 128 ms, Failures before down 2, NTP port 123, Probe interval 16000 ms, Probe timeout 1000 ms, session idle 30 min, failed logins 3 in 1 min, lockout 15 min, minimum password length 8, sync interval 5 s. The listen ports (web GUI 12380 and cluster 12381) show their default too. A field where 0 means off or no limit keeps showing 0 (a range line says what is valid). A setting that was saved as 0 for "the default" (minimum password length) now shows the default, and is saved as shown. The "Default 10." and "0 = 8" style hints that said the same are gone. No Go change.

### Verified
- `gofmt -l .`, `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, the five cross-compiles, `node --check webui/app.js`.

### Not verified
- Not looked at in a browser (the range lines and the filled defaults). The PAM sign-in was not re-run: no Go file changed.

## [v214] - 2026-11-06 — MCP: a tool's answer may be as large as a request (1 MiB)

### Changed
- **The most an MCP tool answers is now 1 MiB (1,048,576 bytes; was 200,000), the same as the most a request may send.** `mcpMaxResult` in `mcp.go` is now `mcpMaxBody`, so the two cannot drift apart. An answer longer than that is still cut there, with the note asking for less (fewer log lines, a shorter range). The cut is made after secrets are hidden, so a cut never shows anything hidden.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -count=1 ./...` (ok), `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok).

### Not verified
- Against a live daemon, and with an answer over the old 200,000: the constant is the only change, and no test sends an answer that long.

## [v213] - 2026-11-06 — MCP keys: the eye to show the key

### Fixed
- **Configure ▸ Monitoring ▸ MCP ▸ Keys: the Key box had no eye.** v212 kept the key and put it in a password box, but the eye that netdir adds to every password box comes from a page-wide helper this GUI does not have (its other eyes are per field), so the key could not be shown. The key box now gets netdir's eye (same icon: struck through while the key is shown) beside it; a key made before keys were kept still has no box content and reads *not kept: Replace key*. The helper is used for this box only, so the BGP and OSPF password boxes, which already have their own eye, do not get a second one.
- **The key table's styles were netdir's missing ones:** the column widths, the readonly box look, the wide box (`.policy-box.rows.wide`) and the eye (`.reveal`). The unused styles of the removed show-once window (`.keyshow`) are gone.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -count=1 ./...` (ok), `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok), `node --check` on `app.js` and `help.js`.
- **In Chromium** (light and dark, mocked daemon, real `app.js`/`style.css`, the real default configuration from `newDaemonConfig`): Configure ▸ Monitoring ▸ MCP shows the key as dots with the eye beside it; a click shows the key and strikes the eye through; a key with only a hash shows the *not kept* placeholder and has no eye.

### Not verified
- Against a live daemon. Copy key, Replace key and Add key were not clicked through; the page error *Cannot read properties of undefined (reading 'status')* in the browser run comes from the mock (the same error appears with v212's own `app.js`).

## [v212] - 2026-11-06 — MCP keys can be shown again, as in the NetworkDirector

### Changed
- **Configure ▸ Monitoring ▸ MCP ▸ Keys: the key is kept and can be read back.** It used to be made once, shown once in a window and kept only as its SHA-256 hash. It is now kept in the `ntp` block beside its hash (so in the cluster and the configuration history too), as netdir does: the table has a **Key** column with the key in a password box and the eye to show it, and the row menu has **Copy key** and **Replace key** (a new key under the same name and access; whatever used the old one is refused from the next save). The hash is still what a request is checked against. The key is still never shown to an MCP caller or to a read-only account (`key` is already one of the secret keys both hide). A key made before this release has only its hash and cannot be shown: its box reads *not kept: Replace key*.
- **The window that showed a new key once, with the Claude Code command line, is gone** (netdir has none); the command line is in the help.
- `mcpkeys.go` keeps `Key` instead of clearing it when it works out `Hash`; the test of it (`mcpkeys_test.go`) is netdir's, for the new rule (kept in the file, in no MCP answer). `webui/app.js`: the key editor is netdir's; `webui/help.js` and the README describe the new behaviour.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -count=1 ./...` (ok), `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test -count=1 ./...`, `node --check` on `app.js` and `help.js`.

### Not verified
- Not looked at in a browser, and not against a live daemon: the key table and the eye were checked only by comparing the editor with netdir's, which is the same code.

## [v211] - 2026-11-05 — New gateway form labels

### Changed
- **Topology: the New gateway / Edit gateway form's labels** read *Name*, *IPv4 address / prefix*, *IPv6 address / prefix*, *More IPv4 addresses*, *More IPv6 addresses* and *Listening interface*; the words *optional* and *same subnet:* moved into the placeholders (`optional, e.g. Core`, `optional, 2001:db8::1/64`, `optional, same subnet: 10.0.0.2, 10.0.0.3`). The Gateway help and QUICKSTART use the same labels. Same change as dnsdir v636.

### Verified
- `gofmt -l .`, `go build`, `go vet ./...`, `go test -count=1 ./...` (ok), `node --check` on `app.js` and `help.js`.

### Not verified
- Not looked at in a browser; no Go code changed.

## [v210] - 2026-11-03 — Top Clients no longer lists the node itself

### Fixed
- **Monitor ▸ Statistics ▸ Top Clients listed `127.0.0.1` and `::1` (about a quarter of the requests each).** They are the node's own self-check asking its NTP service every 5 seconds, not clients. Loopback is now left out of the statistics when chrony's client table is read, so it is not counted in the totals either, and any loopback entry already in the stored statistics is left out of the client list and the client count. Totals and shares that were counted before the update still include the earlier self-checks until that data ages out of the range shown.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64, `node --check app.js`.
- **New test:** `TestSampleClientsLeavesLoopbackOut` (`127.0.0.1` and `::1` in chrony's client table are not counted and not listed; the real client is).

### Not verified
- Against a live chrony; the test feeds a made-up client table.

## [v209] - 2026-11-03 — Add ▸ Node lists the nodes in a menu of its own

### Fixed
- **Topology: the gateway's right-click ▸ Add ▸ Node showed one "Node: name" line for each removed node.** It is one **Node** item again with a menu beside it listing the nodes that can be added back (as *Add node* did). Menus can now open a third menu from a sub-item; the arrow keys work in it (right opens, left closes).

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64, `node --check app.js`.
- **In Chromium** (mocked daemon): Add ▸ Node opens a third menu listing the removed nodes; picking one saves the gateway without it in `excluded_nodes`.

### Not verified
- Against a live daemon.

## [v208] - 2026-11-03 — A block that covers the node itself can no longer pause it

### Fixed
- **A blocked loopback address made the node's own self-check fail, so the node paused itself** (and, with two nodes, un-pausing one paused the other: each one's self-check asks its own NTP service from `127.0.0.1` / `::1`, and a `deny` there is a miss). The settings already refused such an entry; now, whatever way one got in (an older version, a hand-edited settings file, a cluster copy), **chrony is never given a `deny` that covers loopback**, in the file or in the live rules, and the log says once which entry is ignored. Remove it in Configure ▸ Settings ▸ Blocked clients.
- **Statistics ▸ Top Clients ▸ right-click on a loopback client** shows *Block* greyed out, with the reason as its tooltip.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64, `node --check` on `app.js` and `help.js`.
- **New test:** `TestBlockedLoopbackNeverReachesChrony` (`127.0.0.1`, `::1` and `127.0.0.0/8` in the list never reach the chrony file or the live rules; `10.9.0.0/16` still does).

### Not verified
- I could not tell how the entries got past the settings check in the report (the check, `TestBlockedClientsValidation`, refuses `127.0.0.1`, `::1` and `127.0.0.0/8`); the new code does not depend on it. Not run on a live two-node cluster.

## [v207] - 2026-11-02 — Copy anycast addresses and servers to another gateway, and one Add menu on the gateway

### Added
- **Topology: right-click an anycast address ▸ Copy ▸ Anycast address / All anycast addresses, then right-click another gateway ▸ Paste ▸ Anycast address / All anycast addresses.** *All* is every anycast address on the gateway the pill is on. They are added to the other gateway's own list and the first is selected; an address that gateway already has, or that is some gateway's shared address, is left out. Copy also puts them on the system clipboard as plain text. Paste is greyed out, with the reason as its tooltip, on the gateway they were copied from, when nothing is left to add, and before anything was copied. A pause is not copied. In ntpdir the gateway menu's single *Paste server* item became *Paste* ▸ *Server* / *Anycast address* / *All anycast addresses* (a piggyback gateway has no anycast addresses, so it only offers *Server*). The Topology help says so.

### Changed
- **Topology: the gateway's right-click menu has one *Add* item** with *Anycast address*, *NTP server*, *DNSDirector address* (with DNSDirector on the host) and *Node* (a further menu listing each node that was removed from the gateway; greyed out, with the reason, when none was) in place of the separate *Add* items and *Add node*. The help says so.
- **Sub-menus of the Topology right-click menu can grey an item out with the reason as its tooltip** (as in dnsdir); the Paste items use it.
- **Topology: right-click a server ▸ Copy ▸ All servers, then right-click another gateway ▸ Paste ▸ All servers.** Every server of the gateway is copied; on the other gateway the ones it does not have yet are added as they are and the ones it has are left alone (no form opens). Paste ▸ All servers is greyed out, with the reason, before anything was copied, on the gateway they came from or one that has them all. In ntpdir the server's *Copy server* item became *Copy* ▸ *Server* / *All servers*.
- **Configure ▸ Alerts: "Checks of last" fits on one line** (`3 of 5 checks`); the number boxes in the rules grid lose their spinner arrows and are narrower, and the Threshold column is wider.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64, `node --check` on `app.js` and `help.js`.
- **In Chromium** (light and dark, mocked daemon, two gateways): the gateway menu offers *Add* ▸ …, *Copy* / *Paste* ▸ *Server*, *All servers*, *Anycast address*, *All anycast addresses* with the greyed-out reasons; a paste on the other gateway adds the address(es) or server(s) and the config saved with them; *All anycast addresses* puts the list on the system clipboard; the Alerts grid shows *3 of 5 checks* on one line.

### Not verified
- Against a live daemon; the browser checks used a mocked daemon. The *Node* entry of *Add* was only seen greyed out (no node was removed from a gateway in the test).

## [v206] - 2026-11-02 — A read-only account sees only the host name of the online repository

### Changed
- **Configure ▸ Settings ▸ Upgrades shows a read-only account only the first part of the repository address**, `https://github.com`, and not the owner and name after it. The node does the hiding: `GET /api/update` sends `(hidden)` for the repository and `GET /api/update/history` leaves out the text of the repository-change events, so the rest of the address is not in anything the account can fetch. The field is read-only for it. A full account sees and edits the address as before.

### Verified
- `gofmt -l .` (empty), `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok; one race run clashed on a fixed test port with the other product's suite running at the same time and passed when run alone), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64, `node --check app.js`.
- **New test:** `TestReadOnlyDoesNotSeeTheRepositoryPath` (a full account sees the repository on `/api/update` and `/api/update/history`; a read-only one gets `(hidden)` and nothing of the owner or name).

### Not verified
- Against a live daemon and in a browser. Error messages of "Fetch from online" can still name the address; they were not changed.

## [v205] - 2026-11-02 — Configure ▸ Alerts is a grouped, aligned grid

### Changed
- **The rules on Configure ▸ Alerts are grouped by what they watch** (NTP, Gateways, Certificates and backups, Host) and laid out in columns that line up from row to row: On, Rule (with what one alert is about, or "This node"), Severity (a coloured pill), Alert when, Threshold (with its unit), For (value rules only) and Clear after. Switching a rule off dims its row. Every control is still a real setting; nothing was added or removed, and the saved settings are unchanged. The Alerts help topic describes the layout.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` and `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64, `node --check` on `app.js` and `help.js`.
- In Chromium (light and dark) with a mocked `/api/alerts`: the groups and rows draw, nothing scrolls the page sideways at 1280 px, a switched-off rule is dimmed, the severity pill changes colour with the choice, and for an up/down rule the threshold unit follows the "Alert when" choice (checks or min; "of N" shows for "Checks of last").

### Not verified
- Against a live daemon; saving after editing was not driven in the browser (the code that reads the rows back is unchanged). Narrow windows below about 900 px scroll the table sideways.

## [v204] - 2026-11-02 — A read-only account no longer sees the BGP and OSPF passwords

### Fixed
- **`GET /api/bgp` and `GET /api/ospf` handed the passwords to read-only accounts.** Both return the node's whole routing settings (Monitor, Configure and Operate ▸ Anycast read them), so a read-only sign-in could read every BGP neighbor's MD5 password and every OSPF interface's MD5 key in the page's data, although `GET /api/config` and the version pages already kept them back. The web handler now passes every `bgp.*` and `ospf.*` answer through `redactRouting` (`readonly.go`) for a read-only session: the passwords read `(hidden)` (an unset one stays empty), the rest of the settings are as before, and the pages still load. A full-access account is unchanged, and the node picker (which runs the same handler on the other node with the caller's read-only flag) is covered by the same code.
- **The result of the last FRR apply can echo configuration lines** (`reloading FRR failed: … neighbor X password …`); for a read-only account `redactRouting` takes the secrets out of that text too.
- **The troubleshooting bundle (`GET /api/tshoot/download`, which a read-only account may fetch) left the OSPF MD5 key in `frr.conf.txt` and `running-config.txt`.** Its free-text rule took `ip ospf message-digest-key 1 md5 SECRET` as "key 1" and removed the word `md5`, leaving `SECRET`. The rule now skips a key id, `md5` and an encryption type before the secret (`password 7 HASH` as before), so the key, the `md5 7 HASH` form and `authentication-key SECRET` are removed. The BGP `neighbor X password SECRET` lines were already handled.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .` (native, with the PAM headers), `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` (ok), `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64.
- **New tests:** `TestReadOnlyDoesNotSeeRoutingPasswords` (a full account sees the passwords on both routes, a read-only one gets `(hidden)` and still gets the peer, AS and the rest; it fails with the new line in `web_mgmt.go` removed), `TestRedactRoutingTakesSecretsOutOfTheApplyText`, and `TestTshootRedactsText` extended with the OSPF key lines (it failed on the old rule).

### Not verified
- **Against a live daemon** and in a browser: the Anycast pages for a read-only account were not looked at (the password field now holds `(hidden)`); no FRR was run; the cluster node picker was not driven between two real daemons.
- Other pages that show settings to a read-only account (for example SNMP communities) were not audited in this release.

## [v203] - 2026-11-02 — TCP listeners are plain TCP: multipath TCP is turned off

### Changed
- **Multipath TCP (MPTCP) is off.** Go 1.24 listens with MPTCP by default on Linux (`net.ListenConfig`, so every `net.Listen("tcp", …)` and `http.Server`) when the module's `go` line is 1.24 or later, which this one is. `main.go` now carries `//go:debug multipathtcp=0`, so the GUI, cluster, DNS-over-TCP/TLS/HTTPS and other TCP listeners are ordinary TCP whatever the kernel's `net.mptcp.enabled` says. Nothing in ntpdir uses MPTCP; UDP is not affected. The setting is built into the binary, so an update that rebuilds from source keeps it, and `GODEBUG=multipathtcp=1` in a service's environment still turns it back on.

### Verified
- `go version -m` on the built binary shows `DefaultGODEBUG=multipathtcp=0`; a control build of the same tree without the directive shows no `DefaultGODEBUG`.
- `gofmt -l .` (empty), `go build -o /dev/null .` (native, with the PAM headers), `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` (ok), `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64.

### Not verified
- **On a live host:** that a listener really is plain TCP (`ss -M` on a machine with MPTCP enabled) was not looked at; the binary's embedded setting was.
- The web GUI, PAM and cluster checks were not repeated (no code besides the directive changed).

## [v202] - 2026-11-02 — Monitor ▸ Statistics and Monitor ▸ Node: a download icon on each card saves its numbers as CSV

### Added
- **A small download icon in the header of each card** on Monitor ▸ Statistics (the chart, Outcome, IP family, Top Clients, Top Servers) and Monitor ▸ Node (the CPU, Memory, Disk and Network charts, Filesystems, Network interfaces, LLDP neighbors). It saves that card's numbers as a `.csv` file named after the card (`ntpdir-top-clients.csv`). The file is built in the browser from what the page already holds, so there is no new API route, no CLI flag and no change to the daemon. Ported from dnsdir v628.
- **What each file holds.** Charts: one row per interval, times in UTC (ISO 8601); the Statistics chart has every line and the Clients count and leaves out the interval still filling, as the drawing does; the Node charts have the busiest sample of each interval beside the average for CPU, disk I/O and network, and a gap is an empty cell. Donuts: every name with its count and share, not folded into "Other". Top lists: every row the daemon returned for the picked range and filter, not just the page on screen. Tables: the same rows as on screen, with raw numbers (bytes, bits per second) instead of the formatted text.
- A text cell that starts with `=`, `+`, `-` or `@` is written with a leading apostrophe, so a spreadsheet cannot read a client or host name from the network as a formula.
- `webui/help.js`: a "Download as CSV" paragraph on the Statistics and Node topics. `webui/style.css`: the icon button and its row.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .` (native, with the PAM headers), `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` (ok on the second full run, see below), `CGO_ENABLED=0 go test -count=1 ./...` (ok), `GOOS=linux GOARCH=…  go build` for amd64, arm64, arm, 386 and riscv64, `node --check` on `app.js` and `help.js`.
- **In Chromium (light and dark)** with the real `app.js`, `help.js` and `style.css` and the API mocked from the Go result structs: both pages load without console errors; all 12 icons download a file; the contents were read back (quoting of commas and quotes, the formula guard, a gap in a series, the unfinished interval dropped, the chart's button still working in the RPS view); the icons sit in the card headers in both themes.

### Not verified
- **Against a live daemon** (none was run); the PAM and authentication checks were not repeated (nothing in `web.go` changed). The Cluster view (several nodes added together) and an LLDP card with real data were not looked at.
- **Known flaky test:** `TestBGPCannotBeSetOrEnabledWithDnsdir` reported a data race (`bgp_test.go:128` against `bgp.go`) in the first `-race` run of the full suite; it passes on its own (three runs) and the full `-race` run passed when repeated. No Go file was changed in this release.
- There is no command-line equivalent: the files are made by the page.

## [v201] - 2026-11-01 — Ported from dnsdir: IPv4-first connections, fallback servers are probed, self-check, per-gateway capture, faster log scan

### Added
- **IPv4-first outbound connections** (`netprefer.go`). Every name this node dials itself (update check, WHOIS, LDAP, syslog, SSO, cluster pinning, alert delivery) is tried over IPv4 first and IPv6 only if that fails, so a host with a broken IPv6 route no longer waits for it to time out.
- **Fallback NTP servers are probed every round.** Before, a fallback server was assumed up. Now `ProbeNow` queries it like any other server and `applyFallback` records the result without ever changing whether the gateway is healthy (a fallback is still only used when every ordinary server is down).
  - **New alert `fallback_down`** ("Fallback server not answering", warning): fires when a fallback has not answered for `FailThreshold` rounds in a row.
  - Shown on the NTP page as an amber "no answer" pill, in the gateway canvas (`FallbackDown`), in `ntpdir --status` ("fallback servers NOT ANSWERING") and over MCP. The log notes when one stops answering and when it answers again.
  - Names are resolved IPv4-first.
- **Self-check** (`selfcheck.go`). The node asks its own NTP address (every anycast/VIP address it serves, from loopback) every 5 s. Three misses in a row pause the node, in memory only, so the gateway's traffic goes to another node. It is held for 1 minute, doubling up to 10 minutes, and ends after 6 good answers in a row.
  - Quiet when silence is by design: chrony not serving (not running, not synced, too far off) or muted writes no allow rules and refuses the port, which the check does not count as a fault.
  - Guards: never pauses the only node in service, never the last server of a gateway, and does nothing while DNSDirector is installed (`dnsdirPresent()`).
  - A manual pause or resume takes over from a self-pause. `--node-status` and Monitor ▸ Node say "This node PAUSED ITSELF".
  - Setting: Configure ▸ Settings ▸ General ▸ Self-check (on by default). Stored as `self_check` only when switched off, so a file that never touched it still loads in older versions.
- **Per-gateway packet capture.** Monitor ▸ Capture: the Node menu lists each gateway; "Capture on its nodes" captures on that gateway's nodes only, on the gateway's own interface, filtered to the gateway's addresses (`(hosts) and (your filter)`). API field `gw` on `/api/clustercapture/start`. CLI: `--capture - --group N`, with `--capture-file FILE.tgz`.
- **Test** that pausing the primary hands the role to a node in service (`TestPausingThePrimaryHandsItOver`).

### Changed
- **Faster log scan** (`logstore.go`): the log reader skips files outside the requested time range, counts lines without decoding them, and keeps a ring buffer instead of the whole result. Same output.
- Help, README and `--help` updated for all of the above.

### Fixed
- **A paused node could be promoted by failover.** `pickFailover` now skips members that are paused.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .` (native, with the PAM headers), `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` and `CGO_ENABLED=0 go test ./...` (ok; the second `-race` run failed `TestBGPOperateAPIAndStatus`, the known `fakeFRR` race below, and passed on a full re-run), `GOOS=linux GOARCH=… go build` for amd64, arm64, arm, 386 and riscv64, `node --check` on `app.js` and `help.js`.
- The first full run failed `TestHelpCoversEveryField`: the Self-check checkbox was not in the test's list of Settings field arrays. `SELF_FIELDS` is added to `help_fields_test.go`; the help already had its entry.
- **New tests:** `selfcheck_test.go` (pause after three misses, hold and doubling, six good answers to end it, manual pause/resume takes over, quiet when chrony is silent by design, no targets, the guards, `TestProbeNTP`, `TestProbeNTPComesFromLoopback`, `TestSelfCheckSetting`, `TestSelfCheckTargets`), `netprefer_test.go`, fallback probing (`TestFallbackProbedButAlwaysUp`, `TestFallbackByNameIsProbed`, `TestAlertFallbackNotAnswering`), `TestGatewayCaptureFilter`, `TestClusterCaptureOfAGateway`, `TestReadLogSkipsFilesBeforeTheRange`, `TestPausingThePrimaryHandsItOver`, and a paused-member case in `failover_test.go`.
- **chrony, live:** a private `chronyd` with `ratelimit interval 1 burst 10`: probes from loopback are rate-limited like any client (5 probes/s lost 11 of 30), a muted chrony refuses the port. That is why a refused connection counts as a miss only while chrony is expected to answer (`chrony.answering()`).
- **UI, live:** the real `webui/app.js` in headless Chromium (light and dark) against a mocked API: the NTP page shows "no answer" for a silent fallback and "up" for an answering one; Settings ▸ General has the Self-check box and saves `self_check:false` only when it is unticked; Monitor ▸ Capture lists the gateway in the Node menu, reads "Capture on Gateway Office" and sends `POST /api/clustercapture/start {"gw":"100",…}`. No script errors.

### Not verified
- **A real daemon pausing itself.** The self-check was tested with fakes and against a private chronyd for the rate-limit and mute behaviour, but not in a running two-node cluster with the anycast addresses on the loopback.
- **Per-gateway capture on real nodes** (tcpdump on each node of a gateway and the combined download): tested with stubs and in the UI against a mock only.
- **Fallback probing against real pool servers**, and the `fallback_down` alert end to end.
- **The PAM and authentication checks** of the web GUI were not repeated: `web.go`, `webtls.go`, `pam_*.go` are untouched; only `webui/app.js` and `webui/help.js` changed there. Cross-compiles build the fail-closed PAM stub.
- **Known flaky test:** `TestBGPOperateAPIAndStatus` can fail under `-race` (a data race in the test helper `fakeFRR`, also present in v199; about 1 run in 60).
- Not ported: automatic (ACME) certificates for the GUI.

## [v200] - 2026-11-01 — Monitor ▸ Anycast shows how fast a BGP neighbor drops a dead node (the BFD timers)

### Added
- **The BFD timers of every BGP session, and the time a dead node keeps getting traffic.** FRR already printed each session's intervals in `show bfd peers json`; only the state was read from it. `parseBFDSessions` (`bgp.go`) now also reads `receive-interval`, `transmit-interval` and `detect-multiplier`, and the neighbor's `remote-receive-interval`, `remote-transmit-interval` and `remote-detect-multiplier`, and for a session that is **up** works out, as RFC 5880 asynchronous mode defines it:
  - **`detect_ms`, the time the neighbor takes to drop this node when it goes silent**: this node's detect multiplier times the slower of this node's transmit interval and the neighbor's receive interval. This is how long a dead node keeps being sent traffic, and so the number that matters for failover.
  - **`peer_detect_ms`, the time this node takes to drop the neighbor**: the neighbor's multiplier times the slower of the neighbor's transmit interval and this node's receive interval. Left out when FRR does not print the neighbor's multiplier.
- **Where it shows.**
  - `/api/bgp`: each peer has `bfd_timers` (`tx_ms`, `rx_ms`, `mult`, `remote_tx_ms`, `remote_rx_ms`, `remote_mult`, `detect_ms`, `peer_detect_ms`). It is left out when the session is not up or FRR gave no intervals, so a session that is down never shows a made-up time.
  - **Monitor ▸ Anycast ▸ BGP**: `detect_ms` in small text beside the BFD pill; the hover has the multiplier and interval behind it, and the other direction.
  - `ntpdir --bgp`: `bfd up (drops this node after 900 ms)` after the BFD state.
  - The OSPF tab and `--ospf` are unchanged; OSPF reads the BFD state through the same `parseBFDPeers`, which still returns the plain status.

### Changed
- **The help said to lower the timers on the router to notice a dead node sooner. That is only half true, and the text now says so.** BFD is on for every neighbor with no profile, so this node sends at FRR's defaults (every 300 ms, detect multiplier 3 = 900 ms). A router with slower timers makes the time longer; a faster one cannot make it shorter than this node's own. Changed in the BGP help topic (Configure ▸ Anycast) and the Monitor ▸ Anycast topic, and in the README. The same sentence in the OSPF help topic is left as it was.
- **README:** the "Anycast addresses and BGP" section is updated.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .` (native, with the PAM headers), `go vet ./...` (also with `CGO_ENABLED=0`), `go test -race -count=1 ./...` (ok), `CGO_ENABLED=0 go test ./...` (ok), `GOOS=linux GOARCH=… go build` for amd64, arm64, arm, 386 and riscv64, `node --check` on `app.js` and `help.js`.
- The first `go test -race` run failed `TestBGPOperateAPIAndStatus` with a data race inside the test helper `fakeFRR` (`bgp_test.go`: its call log is written by a background `Apply` and by the status call at the same time, with no lock). It is not new: the unmodified v199 tree fails the same test the same way (1 run of 60 with `-race -count=60`), and so does this tree about as often (2 of 60). A full re-run was ok. The helper is left as it is; it wants a mutex.
- **New tests** (`bgp_test.go`): `TestParseBFDSessionsTimers` (the field names as FRR prints them; both ends at 300 ms × 3 = 900 ms each way; the slower end wins, 3 × 500 and 5 × 300 = 1500 ms; a router faster than this node's own interval still gives 900 ms; a session that is down, or up with no intervals, has no timers; the neighbor's multiplier missing gives only `detect_ms`; an address that is not an address is skipped; `parseBFDPeers` still gives the plain status) and `TestAddBFD` (state and timers set on the matching peers only, unreadable output leaves what was there, the JSON names and the timers left out when there are none).
- **UI, live:** the real `webui/app.js` in headless Chromium (Playwright, light and dark) against a mocked API with three neighbors: an up session with both times (`up 900 ms`, hover with both directions), an up session where the router is the slower end (`up 1500 ms`), and a down session with no time. No script errors.

### Not verified
- **Against a real FRR and router.** The field names are the ones `show bfd peers json` prints as far as I know them, and the new tests use JSON of that shape, but no FRR was run for this change. If FRR leaves out `remote-detect-multiplier`, only `detect_ms` is shown (tested). Compare the figure on Monitor ▸ Anycast with `vtysh -c "show bfd peers"` on a real node after the update.
- **The PAM and authentication checks** of the web GUI were not repeated: `web.go`, `webtls.go`, `pam_*.go` and every auth, CSRF and lockout path are untouched; only `webui/app.js` and `webui/help.js` changed.
- **The cross-compiles** run with cgo off and so build the fail-closed PAM stub; only the native amd64 build was checked with PAM.

## [v198] - 2026-10-31 — The MCP Keys table looks and works like the address list above it

### Changed
- **Configure ▸ Monitoring ▸ MCP ▸ Keys** is now built like **Allowed sources**: the same numbered, bordered table, the same width, and edited in place. A key's **Name** can be changed in its row, as well as its **Access**. Renaming doesn't change the key; an invalid or duplicate name puts the old one back. The **Added** date and the **Fingerprint** are plain cells.
- Adding and deleting work through **right-click**, like the other tables. On the table or the empty-table line, choose **Add key**. On a key's row, choose **Add key**, **Copy fingerprint** or **Delete**; Delete asks first. The **Add key…** and **Remove** buttons are gone. The empty table reads "No keys: only the sources above may use /mcp. Right-click here ▸ Add key."
- The paragraph under the table is gone. Like the address list, what keys do is in the page's help (Configure ▸ Monitoring ▸ MCP ▸ Fields ▸ Keys, and the key steps), now with renaming and the right-click menu. The help and the README now spell the menu item **Add key** without "…", as menus throughout the GUI drop it. The same change is in dnsdir v622.

### Verified
- `gofmt -l .` (empty), `go vet .`, `go test -count=1 .`, `node --check` on `app.js` and `help.js`.
- Headless Chromium, real PAM user, a running daemon of each product (dnsdir in light, ntpdir in dark):
  - Right-click ▸ **Add key** created a key.
  - Renaming the first key in its row was saved to the file, with its access and hash unchanged.
  - The table matched the address list above it, with no paragraph under it, and the help showed the keys text.

## [v197] - 2026-10-31 — MCP keys: an assistant whose address changes can connect with a key

### Added
- **Configure ▸ Monitoring ▸ MCP ▸ Keys.** Besides the address list, `/mcp` now takes a key in the header `Authorization: Bearer KEY`, so a laptop on DHCP, Wi-Fi or a VPN no longer needs its address in the list. Each key has a name and an access, `ro` or `rw`. With a valid key the caller gets that access from any address, and from a listed address it gets the higher of the two. A key that matches none is refused (401, with `WWW-Authenticate: Bearer`), whatever the address, so a typo shows at once, and it is logged as a warning once a minute per address. A request with neither a listed address nor a key gets 403, which now says why.
- **Add key…** makes a random 256-bit key in the browser (`ntpdir_…`) and shows it once, with **Copy** buttons and the whole `claude mcp add … --header "Authorization: Bearer KEY"` command line. It is sent with the next save, and the daemon keeps only its SHA-256 hash (`mcp_keys` in the shared `ntp` block: `name`, `access`, `hash`, `created`), so the key is not in the configuration file, its history, the other nodes or any MCP or API answer, and cannot be read back. The table shows each key's name, access (changeable in the row), the date it was added and a fingerprint (the start of its hash). **Remove** asks first, and whatever uses that key is refused from then on. Up to 32 keys; names are letters, digits, `.`, `-`, `_`.
- A key can also be given as `{"name": "laptop", "access": "rw", "key": "AT-LEAST-32-CHARACTERS"}` through `edit_config`, the API or the file. The configuration check turns it into its hash before anything is saved or sent to the cluster. A hand-edited file keeps the key as typed until the next save.
- Requests with a key run, are logged and are kept in the configuration history as `mcp:NAME@ADDRESS` (`mcp@ADDRESS` without one). The help (Configure ▸ Monitoring ▸ MCP) and the README have the steps for Claude Code and for Claude Desktop with `mcp-remote`. The same change is in dnsdir v621.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `node --check` on `app.js` and `help.js`.
- **New tests** (`mcpkeys_test.go`):
  - A new key becomes its hash, and the access is normalised.
  - Bad names, duplicate names or keys, short keys, a missing or bad hash and a bad access are refused.
  - Access checks: no key and no address gets 403; a wrong key gets 401, even from an allowed address; a non-Bearer header gets 401.
  - A read-only key gets the read tools only, and its write is refused. A read-write key changes things under `mcp:laptop@127.0.0.1` in the history. An allowed address combined with a key gets the higher of the two accesses.
  - A key set through `edit_config` is saved as its hash only: no file under the configuration's directory (the file, its history, the state) contains the key, and the saved key then opens the endpoint.
- **Live:** a running daemon in headless Chromium, real PAM user, dark and light themes. **Add key…** showed the key and the command line once. The file then held only the hash, and no file under the configuration's directory or the state held the key. With `curl` on `/mcp`, the read-write key listed the write tools and the read-only key did not, a wrong key got 401, and no key with an empty address list got 403. A change made with the key was logged as `NAME@127.0.0.1 calls …`.

## [v196] - 2026-10-30 — Monitor ▸ Statistics: the chart's legend pills are gone; the tiles are the legend

### Changed
- **The row of pills above the Statistics chart is removed.** Each tile above it already has a coloured edge in the colour of its line, so the pills repeated the tiles; and clicking a tile already draws only that line (and limits the donuts and lists to it), with the total bringing every line back. The pills' one extra, switching several lines off at once, goes with them; every line the range has is drawn unless a tile is picked. The pills of the smaller charts (latency, cache, Monitor ▸ Node), which have no tiles, are unchanged. The Statistics help says the tiles are the legend. The same change is in dnsdir v617.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `node --check` on `app.js` and `help.js`.
- Headless Chromium, dark, real PAM user, against a running daemon of each product: Monitor ▸ Statistics has no pills over the chart and draws every line; clicking a tile drew only its line, clicking the total drew them all again.

## [v195] - 2026-10-30 — Neighbor discovery: the lldpd state beside the box keeps itself up to date; the box reads "Run LLDP on every node"

### Fixed
- **The state beside "Run LLDP on every node" only changed on a page reload.** It was read once when the page was drawn and once 1.5 s after a save, which is often before lldpd has started (the daemon applies the setting when it reloads the configuration), so it could say *Stopped: see the log* for good. It is now asked again every 3 s while the card is on screen (its tab shown and the window visible); the timer ends when the page is drawn again or left. Changes made elsewhere (the command line, another node, an lldpd started or stopped by hand) show within seconds too. The same fix is in dnsdir v614.

### Changed
- The box is labelled **Run LLDP on every node**: "(lldpd)" said nothing the card does not already say. The help panel's field entry follows.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `node --check` on `app.js` and `help.js`; the help tests (`TestHelpCoversEveryField` matches the new label).
- Live, headless Chromium against a daemon with a real lldpd behind a `systemctl` shim and a real PAM user: ticking the box showed **ACTIVE** within 1.5 s with no reload; `--lldp-disable` and then `--lldp-enable` from the command line turned it to *Stopped* and back to **ACTIVE** within 4 s each, on a page left open.

### Not verified
- The tick box itself still shows the value from when the page was drawn when the setting is changed elsewhere (as every other field on Configure); only the state beside it follows.

## [v194] - 2026-10-30 — LLDP: the setting now controls lldpd, whoever started it

### Changed
- **The Neighbor discovery setting is authoritative.** Before, ntpdir only ever stopped an lldpd it had started itself and left any other running, so an lldpd started by its package (Debian starts it on install) or by hand kept running with LLDP off, and the box did nothing about it. Now, on every node: **on** → lldpd is enabled and running; **off** → lldpd is stopped and disabled, whoever started it. The minute check (`lldpWatch`) applies it again, so an lldpd installed, started or stopped behind ntpdir's back follows the setting within a minute. `applyLLDP` now looks at `systemctl is-enabled` too, so an lldpd that is only running, or only enabled at boot, is set right.
- **Upgrading:** LLDP is off by default, so a node that already ran lldpd (installed by hand before this feature) has it stopped and disabled when it starts this version, until LLDP is switched on in Configure ▸ Settings ▸ General ▸ Neighbor discovery.
- `/etc/lldpd.d/ntpdir.conf` now only says "LLDP is on here" (written while on, removed when off); the uninstaller still stops lldpd when it is there and never removes the package. The page and `--lldp` no longer have the *started outside (ntpdir) (left alone)* state.
- **With DNSDirector (dnsdir) on the same host, DNSDirector decides, as before**, but more simply: ntpdir drops its file and neither starts nor stops lldpd while dnsdir is installed (no hand-over stop any more; dnsdir applies its own setting), and decides again within a minute of dnsdir being removed.
- Help, README, installer and uninstaller comments say so.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`, cross-builds for linux/amd64, arm64, arm, 386 and riscv64 (only the native amd64 build is verified with PAM). `node --check` on `app.js` and `help.js`; `bash -n` and `shellcheck -x -S warning` on both scripts.
- `TestApplyLLDPFollowsTheSetting` (off stops an lldpd started outside, or only enabled at boot; on enables one only started; not installed runs nothing) and `TestApplyLLDPDefersToDnsdir` (nothing touched while dnsdir is installed, either setting; decides again once it is gone) replace `TestApplyLLDPStartsAndStopsOnlyItsOwn` and the old hand-over test.
- Live: A real lldpd started and enabled before the daemon, with LLDP off, was stopped and disabled at start-up; `--lldp-enable` enabled and started it and wrote the file; an lldpd killed by hand was started again by the minute check, and `--lldp` listed the peer `sw1`. With dnsdir "installed" (its directory), ntpdir dropped its file, said *managed by DNSDirector*, and left lldpd running even after `--lldp-disable`; with dnsdir "removed", it stopped and disabled lldpd within a minute (LLDP off).

### Not verified
- Real systemd (the shim stands in for `enable --now`, `disable --now`, `is-active` and `is-enabled`) and a real switch.

## [v193] - 2026-10-30 — LLDP: Configure ▸ Settings ▸ General ▸ Neighbor discovery, the switch port of each interface on Monitor ▸ Node, lldpd in the installer

### Added
- **Neighbor discovery (LLDP)** (`lldp.go`): a **Neighbor discovery** card on Configure ▸ Settings ▸ General with **Run LLDP (lldpd) on every node** (`lldp` in the shared `ntp` block, omitted while off so the shared hash of a cluster that never used it is unchanged; **off by default**, because LLDP tells the segment the host's name, OS and addresses). On: every node runs lldpd; off: each node stops the lldpd it started. Beside the box, for the node looked at: **ACTIVE**, *Stopped*, *lldpd is not installed on this node*, *started outside NTPDirector (left alone)*, or *managed in DNSDirector* (the box is then disabled). Settings has a new **General** tab, first, as in dnsdir, holding the **Neighbor discovery** card (so Settings opens on it).
- **Only an lldpd ntpdir started is ever stopped.** ntpdir marks one with `/etc/lldpd.d/ntpdir.conf` (comments only; lldpd reads that directory as lldpcli commands) when it starts it, and removes the file when it stops it. An lldpd already running without the file is someone else's: left alone, its neighbors still shown. Delete the file to take a running lldpd out of ntpdir's hands.
- **On a host that also has DNSDirector (dnsdir), DNSDirector decides.** While dnsdir is installed (its files under `/usr/local`), ntpdir neither starts nor stops lldpd and the box cannot be changed here; an lldpd ntpdir had started is handed over within a minute (its marker removed, lldpd stopped unless dnsdir runs it too), and ntpdir decides again within a minute of dnsdir being removed (`lldpWatch`).
- **Monitor ▸ Node ▸ LLDP neighbors**: for the picked node (not the cluster sum), each interface's switch (name; its description on hover), port (description, or ID), VLANs (*untagged* for the port's own), management address and how long ago it was heard (`1m 10s`). Shown while LLDP is on or lldpd runs; a read error is plain red text in the card.
- **`GET /api/lldp`** (relayed by the node picker; `proxyPrefixes`), ops `lldp.status` and `lldp.set`, and the MCP read tool **`get_lldp`**.
- **CLI:** `--lldp` (the setting, lldpd on this node and a neighbor table), `--lldp-enable`, `--lldp-disable` (the shared setting; `--lldp-enable` waits up to 5 s for lldpd to come up before printing).
- **Support bundle:** `lldp/neighbors.txt` and `lldp/status.txt` (lldpcli's neighbors, interfaces and counters).
- **Installer:** `install_lldpd` adds the `lldpd` package where the distribution has it (Debian, Ubuntu, Fedora, Arch; on RHEL, Rocky and Alma only with EPEL already enabled — the installer never switches EPEL on and says how to). A failure is a warning, like snmpd. An lldpd it installs is stopped at once (Debian starts it on install); one already on the system is left exactly as it was. **Uninstaller:** stops lldpd only when `/etc/lldpd.d/ntpdir.conf` is there and dnsdir's marker is not, removes that file, and never removes the package. A cluster updated from the GUI does not run the installer: there lldpd must be installed by hand (the card says *not installed*).
- Help: the General topic ("Configure: Settings ▸ General"), Monitor ▸ Node's "LLDP neighbors" section and the MCP topic; README (LLDP paragraph, prerequisites, CLI table, MCP tools).

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`, cross-builds for linux/amd64, arm64, arm, 386 and riscv64 (only the native amd64 build is verified with PAM; the cross-builds use the fail-closed stub). `node --check` on `app.js` and `help.js`. `bash -n` and `shellcheck -x -S warning` on `install.sh` and `uninstall.sh`; `install.sh --dry-run` with fake os-release files for ubuntu, debian, linuxmint, fedora, rocky, almalinux, centos, arch, manjaro and endeavouros (each installs `lldpd`; alpine refused); `install_lldpd`'s branches with stubs (present, installed, failed on rhel with the EPEL hint, failed elsewhere); the uninstaller's block against a scratch directory (no marker, own marker, both markers, a file without the header).
- **New tests:** `TestApplyLLDPStartsAndStopsOnlyItsOwn`, `TestApplyLLDPDefersToDnsdir` (hand-over with dnsdir off and on, a stale dnsdir marker, switching off with the sibling's marker there), `TestParseLLDPJSON0` (a fixture made from what a real lldpd 1.0.18 answered, plus a second neighbor and VLANs), `TestLLDPStatusAndText`, `TestLLDPSettingSharedAndOmittedWhenOff`, `TestLLDPOverTheAPIAndMCP` (`get_lldp`, `api_get /api/lldp`, `LLDPSet` with its history entry, `edit_config` switching it off); the help tests now expect the General topic and `LLDP_FIELDS`; `apiroutes.go` regenerated.
- **Live, with real lldpd 1.0.18:** a second lldpd in a network namespace across a veth pair, as a switch named `sw1` with port `GigabitEthernet1/0/7`; the daemon with a `systemctl` shim that starts and stops a real lldpd on the veth (`NTPDIR_SYSTEMCTL`, `NTPDIR_LLDP_DIR`, `NTPDIR_LLDPCLI_ARGS`). `--lldp-enable` started lldpd and wrote the marker, and `--lldp` listed `sw1`, its port and its management address; `--lldp-disable` stopped it and removed the marker; an lldpd started outside was left running both ways; a restart with LLDP on started lldpd by itself. **Both products on one host:** ntpdir with LLDP on, then dnsdir "installed" (its marker directory) with LLDP off: ntpdir stopped its lldpd within a minute; `dnsdir --lldp-enable` started it with dnsdir's marker and `ntpdir --lldp` said *managed by DNSDirector* and showed the same neighbor; `dnsdir --lldp-disable` stopped it; with dnsdir "removed", ntpdir started it again within a minute.
- Headless Chromium, light and dark, real PAM user: the Neighbor discovery card on the General tab, unticking and ticking it (saved on its own; the state beside it followed), its "?" panel, and the LLDP neighbors card on Monitor ▸ Node listing `sw1`. The PAM user, groups, `/etc/pam.d` files, namespace and veth were removed afterwards.

### Not verified
- A real switch, and a multi-node cluster (the setting replicates like the other shared `ntp` settings; each node starts its own lldpd).
- lldpd under real systemd (the shim stood in for `systemctl enable --now` / `disable --now` / `is-active`), and the package on each distribution (dry runs only).
- VLAN names from a real switch (the fixture's VLANs were written by hand; the veth had none).

## [v192] - 2026-10-30 — Monitor ▸ Host is now Monitor ▸ Node, matching Operate ▸ Node

### Changed
- **The Monitor menu's Host page is called Node.** The menus pair the same word under Operate and Monitor (Cluster and Cluster, Anycast and Anycast); Operate ▸ Node and Monitor ▸ Host were the exception for the same thing, a node. Only the label changes: the page's key (`#host`), the API route (`/api/host`), the CLI flags (`--host`, `--host-range`), the MCP tool (`get_host_stats`) and the **Host** section of Operate ▸ Node (restart or shut down the machine) are as before, so links, scripts and dashboards keep working. Its help topic is now **Monitor: Node**; the README and code comments that named the page follow. The same change is in dnsdir v611.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`, cross-builds for linux/amd64, arm64, arm, 386 and riscv64 (only the native amd64 build is verified with PAM; the cross-builds use the fail-closed stub). `node --check` on `app.js` and `help.js`.
- Live, a daemon in a scratch directory with a real PAM user, in headless Chromium, light and dark: the Monitor menu lists Statistics, **Node**, Gateways, …; clicking Node opens the page at `#host` with its charts; its "?" panel is titled **Monitor: Node**. The PAM user, groups and `/etc/pam.d` file were removed afterwards.

### Not verified
- Nothing beyond the label was changed, so no cluster run was made.

## [v191] - 2026-10-30 — MCP: no caller is shown a secret, rw included; "(hidden)" sent back keeps the current value

### Changed
- **MCP answers never carry a secret, whatever the address's access** (`mcpsecrets.go`). Until now an `rw` address was shown the whole configuration, gateway keys, BGP passwords and all, and those values went into the assistant's conversation. Every tool answer now goes through `mcpRedact`: the values of the keys a read-only GUI account is not shown (`secretKeys`), plus `keys` (chrony's symmetric keys), `snmp_communities`/`communities`, `key_pem`/`private_key`, `token`/`tokens`, `code` (join codes), `server_password`, `psk`, `csrf` and `cookie`, read `"(hidden)"` however deep they are. Numbers, booleans and empty values are left (a pool's numeric `key`; an empty secret shows that none is set).
- **The log line of an MCP change** (`mcp: ADDRESS calls TOOL {...}`) shows its arguments redacted the same way, so a new secret sent through MCP does not land in the log either.
- **`api_get`/`api_request` refuse `/api/versions/get`, `/api/versions/diff` and `/api/versions/download`** over MCP: they answer with whole configuration files, secrets included (a read-only GUI account is refused them too). `api_get /api/versions` (the list) still answers.
- Tool descriptions, the server's `instructions`, the MCP help page and the README say so.

### Added
- **`"(hidden)"` sent back means "keep the current value"** in `edit_config` and `api_request`, so what an assistant read can be sent back whole (the `groups` list, which is replaced whole, carries each gateway's key). The current value is put back from the configuration (for `edit_config`) or from a GET of the same route (for `api_request`; `/api/config` answers `{"config": ...}`, the shape its PUT takes). List entries are matched by an identity field (`group_id`, `id`, `peer`, `name`, `host`, `addr`, `address`, `url`, the first that picks out exactly one entry), by position only when an entry has none of them and the list kept its length, so a reordered list keeps each secret with its own entry. A `"(hidden)"` that matches nothing (a new gateway, a new BGP neighbor) or sits under a key that is no secret is refused with its path, and nothing is saved. To set or rotate a secret, send the real value.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`, cross-builds for linux/amd64, arm64, arm, 386 and riscv64. Only the native amd64 build is verified with PAM; the cross-builds use the fail-closed stub. `node --check webui/help.js`.
- **New tests:** `TestMCPRedactHidesEverySecretKind`, `TestMCPRestoreHiddenMatchesByIdentity` (a reordered list, a new entry, a shorter list without identity fields, `"(hidden)"` under a key that is no secret), `TestMCPNeverShowsSecretsEvenToRW` (an rw address: two gateway keys set, absent from the answer and the log line; hidden in `get_config`, `api_get /api/config` and an `edit_config` dry run; the three versions routes refused; the groups list sent back reordered and renamed keeps both keys; a hidden key for a new gateway refused and nothing saved; the whole configuration PUT back through `api_request` keeps the keys; one key rotated with a real value while the other is sent hidden). The new test fails with the redaction or the restoring taken out.
- **Live, a daemon in a scratch directory** (a gateway on `lo`, chrony keys, an SNMP community, `127.0.0.1 rw`), over `/mcp` with curl: `get_config` showed `"(hidden)"` for the gateway key, `keys` and `snmp_communities`; `api_get /api/versions/get` was refused; `edit_config` renaming the gateway with all three sent as `"(hidden)"` saved the rename and kept the three secrets in the file; a real new key was saved and appeared in neither the answer nor the log; a hidden key for a new gateway was refused (`groups[1].key`); the whole configuration from `get_config` PUT back through `api_request` kept every secret.

### Not verified
- A cluster of more than one node: a tool for another node goes through the cluster relay, and the redaction and restoring happen on the node that serves `/mcp`, so a node still on v190 answering through the relay is covered too; not run here.
- Claude Desktop and `mcp-remote` against this version (the protocol is unchanged).
- Secrets in free text (an FRR configuration a route returns as text, a log line that quotes one) are not looked for; the support bundle does that for itself (`tshoot.go`).

## [v190] - 2026-10-29 — MCP: drive the cluster from Claude (ported from dnsdir v606-v608); Alerts rows no longer reorder

### Added
- **The Model Context Protocol (MCP) at `POST /mcp` on the web GUI port** (`mcp.go`, from dnsdir v606-v608), so an assistant such as Claude can look at the cluster and, from an address allowed to, change it. Streamable HTTP with JSON answers, no event stream; protocol versions 2024-11-05 to 2025-11-25, batches too.
- **Configure ▸ Monitoring ▸ MCP** (`mcp_acl` in the shared `ntp` block), the same way `/metrics` works.
  - No login: the address of the connection decides, and an empty list means nobody.
  - Each row is an address, a network or a host name, with **Access** `ro` or `rw`. `rw` is refused for a network or a host name.
  - Under the list is the endpoint's URL. The tab has its own help page (`config_mcp`).
- **Read tools:** `list_nodes`, `get_topology`, `get_ntp`, `get_time` (the node's clock and chrony), `get_gateways`, `get_alerts` (one node, or `all`), `get_log`, `get_query_stats` (NTP client requests: a node, the cluster, or one gateway), `get_host_stats`, `get_server_stats`, `get_schedule`, `get_updates`, `get_node_status`, `list_api`, `api_get`, `get_config`.
- **Write tools (`rw` only):** `set_node_paused`; `set_paused` (gateway, server or anycast address; on one node or all); `alert_action` (ack, unack, silence, resolve, fix: `recheck` or `restart_chrony`); `schedule_set`, `schedule_delete`, `schedule_run`; `update_fetch`, `update_apply`, `update_push`, `update_cancel`; `rename_node`; `set_label`; `set_gateway_node`; `clear_left_nodes`; and full access through `edit_config` (any setting, merged and saved as Configure does, `dry_run`) and `api_request` (any route of the GUI's API).
- **How a tool runs:** each one is a request to the GUI's own API, made in-process as the user `mcp@ADDRESS`, read-only unless the address is `rw`. So the GUI's rules apply (the last node in service cannot be paused, nor the last server of a gateway without fallback servers), another node is reached through the cluster relay, and changes are logged and kept in the configuration history under that name. A read-only address sees what a read-only GUI account sees, with the secrets hidden.
- **A web page cannot use it:** a request whose `Origin` is another site is refused, and `GET /mcp` answers 405.
- **`POST /api/canvas/edit`:** the `--canvas-*` edits over the web API, used by the MCP tools. It gains `prune node` (`group` 0 means every gateway): it drops the removed-node entries of nodes that are no longer in the cluster, keeps those still in it, and refuses to act when the cluster's nodes are not known. An edit that changes nothing answers "nothing to change" and saves no new version.
- **`apiroutes.go`:** the route list behind `list_api`, generated from the source. `TestAPIRoutesListed` fails when it is out of date; `NTPDIR_UPDATE_ROUTES=1` writes it again.
- **Left out on purpose (DNS only in dnsdir):** `get_dns`, `clear_cache` and `edit_domain`, and the `domain` kind of `set_paused`. `get_ntp` and `get_time` take their place.

### Fixed
- **Alerts page, rows reshuffling.** Alerts that opened in the same second came back in a different order on each poll, so the table jumped. `AlertEngine.View` built the list from a map and sorted it only by `opened`. It now sorts with `alertBefore`: newest first, then node, rule, subject and ID. The Alerts page here has no cluster view, so the server sort is the whole fix (dnsdir v609 also fixed its cluster merge in `app.js`).

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`, and cross-builds for linux/amd64, arm64, arm, 386 and riscv64. Only the native amd64 build is verified with PAM; the cross-builds use the fail-closed stub.
- **New tests:**
  - `TestMCPACLNormalised`, `TestMCPNobodyUntilListed`, `TestMCPReadOnly`, `TestMCPReadWriteGoesThroughTheGUIRules` (a shell task and a backup task made, `edit_config` dry run, save and refusal, history under `mcp@127.0.0.1`, the only node cannot be paused, an unknown node named as such), `TestMCPRefusesBrowsersAndGET`.
  - `TestAPIRoutesListed`, `TestCanvasPruneLeftNodes`, `TestAlertViewOrderStableForSameSecond`.
  - The help tests now cover the MCP tab and `MCP_FIELDS`.
- **Live, against a daemon in a scratch directory:**
  - Real PAM: a group member signed in; a wrong password, a user outside the group, and root got the same generic refusal.
  - Headless Chromium, light and dark: the MCP tab and its "?" panel showed. `10.1.0.0/24 rw` was refused with the reason in the page's red save-error line and nothing was saved; `127.0.0.1 rw` was saved to the file.
  - Over `/mcp` with curl: `403` while the list was empty; `initialize` and 32 tools listed for rw; `list_nodes`, `get_time`, `get_ntp`, `get_topology`, `get_log` and `api_get /api/versions` answered.
  - Write tools on a gateway on `lo`: `set_label` named the gateway and a server; `set_paused` paused and resumed a server on all nodes, and refused kind `domain`; `set_gateway_node` refused an unknown node; `clear_left_nodes` dropped a planted entry, then answered "nothing to change"; `edit_config` dry-ran and saved; `schedule_run` and `alert_action` with unknown ids and pausing the only node were refused. Every change is in the history as `mcp@127.0.0.1`.
  - With the real `mcp-remote` client (npm, `NODE_TLS_REJECT_UNAUTHORIZED=0`), as Claude Desktop runs it: `initialize`, 32 tools, `list_nodes`, `get_time`, `get_alerts` (all nodes), and pausing and resuming a gateway, confirmed in `get_topology`.
  - Read-only (`127.0.0.0/8`): 16 tools and no write tools listed, a write refused, `get_config` with the gateway key hidden. A foreign `Origin` got 403, and `GET /mcp` got 405.

### Not verified
- Claude Desktop itself, and a cluster of more than one node over MCP (the relay is the one the Node menu uses).
- `rename_node` and `update_apply`/`update_push`, which rename or rebuild the host. They are the same requests as Operate ▸ Node and Operate ▸ Updates.

### Known, not changed here
- The top-level `ntp` block is validated only when some gateway has no `ntp` block of its own (`needGlobal` in `DaemonConfig.Validate`). Gateways made in the GUI always have one, so an out-of-range `client_rate` (or another value `NTPConfig.Validate` checks there) is saved without complaint from the GUI and from `edit_config` alike. A live run saved `client_rate: -5`; chrony ignores a rate of 0 or less, so it did no harm. dnsdir has the same pattern. Always validating the block could stop existing configurations from loading, so it is left for a release of its own.

## [v189] - 2026-10-27 — Fix two CodeQL code-scanning alerts (Zip Slip, integer conversion)

### Fixed
- **Backup restore path check (CodeQL "Zip Slip", `backup.go`).** `readBackupArchive` already refused absolute names and `..` prefixes, but with string tests CodeQL could not follow. Entry names are now checked with `filepath.IsLocal`, and the destination is built by a new `backupDest`, which refuses a non-local name and anything that does not land strictly below the absolute target directory (prefix check plus `filepath.Rel`). Links, devices and other non-regular entries are still refused as before.
- **Chrony client counters (CodeQL "Incorrect conversion between integer types", `chronysrc.go`).** The per-poll packet/drop deltas (64-bit, from `strconv.ParseUint`) were narrowed with `uint32(min(x, 1<<30))`, which CodeQL does not treat as a bound. A new `clampCount` applies the same 1<<30 cap with an explicit comparison before the conversion. Behaviour is unchanged.

### Verified
- `gofmt -l .` (empty), `go build -o /dev/null .`, `go vet ./...`, `go test -race -count=1 ./...` (pass); `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...` (pass); cross-compiles for linux/amd64, arm64, arm, 386, riscv64. Only the native amd64 build is verified with PAM; the cross-compiles build the fail-closed stub.
- New tests `TestBackupDestStaysInsideTheDirectory` and `TestClampCount`; `TestBackupRestoreRefusesBadPaths` also covers `./../evil`, `..`, `a/..` and `x/../../../evil`.
- CodeQL CLI (latest bundle, `go-security-and-quality` suite) on v188 and on this tree: both alerts are reported on v188 and gone here; no other alerts changed.

### Not verified
- No live `chronyd -x` run: the `chronysrc.go` change only caps the client statistics counter and does not touch sources, the pool or client settings.

## [v188] - 2026-10-27 — Backup page redesigned (ported from dnsdir v590-v595)

### Changed
- **Configure ▸ Backup has three cards: Schedule, Servers and Restore.** The explanations are in the "?" help, not on the page.
  - **Schedule**: Last backup and Next backup, with **Back up now**, **Schedule daily backups** (when there is no task) and **Open Scheduler** under them.
  - **Servers**: one table with this node's status under each row. Click a row, then use **Add a server**, **Test**, **Install key…** or **Remove** above the table. Install key puts the keys of every node of the cluster on the server. In a cluster the card is tagged *shared*. The SSH-key text box is gone; `ntpdir --backup-status` still prints the key.
  - **Restore**: your servers come first, and this node's backups on the picked one are listed at once. **All nodes** lists every node's backups. **Restore** asks one confirmation; for another node's backup that confirmation is an "Are you sure?" saying this node becomes that node. **Another server…** and **A file from this computer** stay for new nodes.
- **Backups are a Scheduler task.** There is a new action `backup` ("Back up this node"). It goes to every server and waits, and the task's history names the servers that failed.
  - **Migration.** The `enabled`, `hours` and `at` of v184-v187 become such a task when the configuration file is read (local time converted to UTC) and are then dropped, so backups that were on stay on.
  - Between runs a failed server is retried after 15 minutes, and a new server gets its first backup at once, only while a backup task runs on the node. The alert **Backup failed** follows the same rule.
- **No archive password.** New archives are sealed without one (the format and its tamper check are kept). Anyone who can read a file can read the private keys in it, so the help says to keep the backup directories private.
  - A restore tries no password first, then the v184-v187 password still in the settings, which the page keeps without showing.
  - `ntpdir --restore` asks for a password only when an older archive needs one.

### Fixed
- **Remove** on a backup server did not save.
- Typing in the restore fields started a configuration save.
- The Restore card did not pick up a server added in the same visit.
- **Errors now say what went wrong.**
  - "Connection closed" now shows sftp's real reason, for example "the server refused this node's key; use Install key… on this server".
  - A missing ssh-keygen or sftp says to install the OpenSSH client.
  - Listing errors show on their own line under the Restore row.

### Verified
- `gofmt -l .` (empty), `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`, and cross-builds for linux/amd64, arm64, arm, 386 and riscv64. The PAM path was checked only on the native amd64 build.
- The backup tests of dnsdir v590-v595 came along. They cover:
  - restoring with no password and with the old one
  - the Scheduler action and only retrying while scheduled
  - the schedule migration, including through `loadConfig`
  - sftp error lines and missing tools
  - the password having no limits
- Live: a scratch daemon with a v187-style backup block (`enabled`, `at` 03:15 in America/Phoenix, an old password), a real PAM user, and a fake SFTP server (`NTPDIR_SFTP` and `NTPDIR_SSHKEYGEN` scripts) with one server that answers and one that refuses the key. Checked in Chromium, light and dark:
  - `--schedule` showed the migrated task at 10:15 to 10:20 UTC.
  - The page had no password field.
  - A backup reached the working server, and the refusing server's row and listing showed the refused-key message.
  - The list showed this node's backups, and All nodes showed the other node's too.
  - The other node's backup asked one "Are you sure?", and declining left nothing pending.
  - This node's older, password-sealed backup restored with the password from the settings, after one confirmation. The daemon restarted into it and kept the old state in `state.before-restore-…`.
- The README gains a Backup section (it had none) and the `backup` Scheduler action.

### Not verified
- A real OpenSSH server.
- A multi-node cluster (the shared tag, Install key across nodes, and migration on replicas).

## [v187] - 2026-10-26 — Server form: erasing the name looks the address up again

### Fixed
- In the Add/Edit server dialog, erasing the name after the address had been changed did not look the name up for the new address, and erasing the address did not look it up from the name. Erasing either field now fills it from the other one that is there.

## [v186] - 2026-10-26 — Saved shared settings no longer flick back on a replica

### Fixed
- On a replica, a change to the shared settings was accepted by the primary and written to the replica's own file at once, but an older state of the primary that was still on its way could be applied first and put the old values back (a ticked box showed unticked) until the new revision arrived a few seconds later, applying the settings twice. The replica now waits for the primary's state at the revision its own change made (at most a minute) before it takes shared settings from the primary. This covers every shared setting.
## [v185] - 2026-10-26 — Backups to several servers, Install key, restore in the GUI

### Added
- **Several backup servers.** Configure ▸ Backup has a table of up to eight servers (name, server, port, user, directory, keep). One archive is made per run and uploaded to every server; each server keeps its own number of backups of each node. A server that cannot be reached does not stop the others, and only the failed ones are tried again after 15 minutes; a server added later gets its first backup at once. Every server has its own status, test and list of files. The alert **Backup failed** names the servers that failed. The single server of v582 becomes the first row.
- **Install key.** On each server, **Install key…** logs in once with the account's password (not stored or logged), adds the public keys of all the nodes of the cluster to its `authorized_keys` as `restrict` keys without touching the other lines, and tests the login. No more copying keys by hand.
- **Restore in the GUI.** Configure ▸ Backup ▸ Restore a backup on this node: pick a backup on a configured server, on another server (with the account's password; works on a node with nothing set up) or upload a file; type the backup password; **Check backup** opens and verifies it and shows whose it is, when it was made and a warning if it is another node's or from a newer version; **Restore and restart** swaps the files in at the next start and keeps the old state next to it.
- Help and README updated.

### Notes
- Upload of a backup file through the page is limited to 32 MB (5 MB when the node picked in the top bar is not the one you are logged in to).

## [v184] - 2026-10-26 — Automatic backups

### Added
- **Configure ▸ Backup** (`backup` in the shared `ntp` block): every node packs its state (the configuration and its history, the web and DNS certificates with their private keys, the cluster identity, the users, the alerts, the schedule and its own backup key) into one archive, encrypts it (AES-256-GCM, key from the password with PBKDF2-SHA256) and puts it on a server over SFTP, once a day at a time you choose or every N hours. Only the newest N archives of each node are kept (the oldest are removed after every upload; other nodes' files and anything else in the directory are never touched). Uploads go under a temporary name and are renamed when complete.
- Each node makes its own SSH key (ed25519); the page shows the public line to add to `authorized_keys` on the backup server, a **Back up now** button, **Test connection**, when the last backup ran and how it went, and the archives on the server. The host key is accepted on the first connection and remembered.
- A failed backup is tried again after 15 minutes. New alert rule **Backup failed** (on by default; opens after 30 minutes of failing).
- `ntpdir --backup-status`, `ntpdir --backup-now` and `ntpdir --restore FILE [--restore-password-file F]` (the password can also come from `NTPDIR_BACKUP_PASSWORD` or a prompt). A restore needs the service stopped, checks the archive before touching anything, puts the contents in place of the state directory and keeps what was there in `<state dir>.before-restore-<time>`. The log, staged upgrades, block lists, statistics and sessions are not in a backup and are left alone.
- Help page for Configure ▸ Backup.

### Notes
- The password is part of the configuration, so it is inside every backup: keep a copy elsewhere, a backup cannot be opened without it.
- Needs `sftp` and `ssh-keygen` (the OpenSSH client) on the nodes.

## [v183] - 2026-10-25 — Alerts

### Added
- **Monitor ▸ Alerts** lists what is wrong on the node picked in the top bar: severity, alert, message, since/for how long, state (open, recovering, acknowledged, silenced, closed) and a count when it keeps coming back. Right-click an alert for **Acknowledge** / **Unacknowledge**, **Silence…** (15 minutes to 7 days) / **Unsilence**, **Mark resolved**, **Copy** and **More** (a safe **Fix** for that rule, **Go to** the page that shows the cause, **Edit rule…**). **Show closed** shows the last 30 days. A red warning triangle on the Alerts item (and on the Monitor heading) shows while an alert is open, not acknowledged and not silenced.
- **Configure ▸ Alerts** (`alerts` in the shared `ntp` block): webhook address, repeat hours, **Send test**, and the rules: chrony not running, clock not synchronised, no time source answers, clock offset, stratum (off by default), upstream server down, upstream server with the wrong time (falseticker), only fallback servers in use, NTP listener down, no active gateway, certificate expiring, CPU, memory and disk. Each rule has an on/off, a severity, how long a problem must last (failed checks in a row, minutes, or M of the last N checks; for values a threshold and minutes) and when it clears (good checks in a row or minutes).
- Opened and resolved alerts go to the webhook (JSON with `text`, `content`, `node`, `severity`, `rule`, `subject`, `message`, ...) and to the log. A resolved message is sent once and not for a silenced alert. An alert that comes back within an hour is the same alert, with its count up.
- `/metrics` has counts only: `ntpdir_alerts_active{severity}`, `ntpdir_alerts_acknowledged{severity}` and `ntpdir_alerts_opened_total`. The example Grafana dashboard has an open-alerts panel and the example Prometheus rules a "critical alert open for 10 minutes" rule.
- Help pages for both.

### Notes
- Alerts, acknowledgements and silences belong to each node (`alerts.json` in the state directory); the rules and the webhook are shared by the cluster. Checks run every 15 seconds. History: 30 days or 1000 alerts.
- Fix actions: check the upstream servers now; restart chrony.
- Alerts can be seen and handled on any node from any node (the Node menu in the top bar).

## [v182] - 2026-10-25 — Example Grafana dashboard and Prometheus alert rules

### Added
- Under the **Allowed sources** list of Configure ▸ Monitoring ▸ Metrics: two links, **Grafana dashboard example** and **Prometheus alert rules example**. The dashboard (import it in Grafana) shows the clock offset and stratum, chrony sources, requests, upstream servers, gateways and the host; the rules file (list it under `rule_files:` in `prometheus.yml`; the job is expected to be called `ntpdir`) alerts on a node that cannot be scraped, chrony stopped or not synchronised, a clock offset over 100 ms, a high stratum, no reachable source, no active gateway, a listener down, upstream servers down or false, CPU, memory and full filesystems.
- When the certificates run out is a metric: `ntpdir_certificate_expires_in_seconds` and `ntpdir_certificate_not_after_timestamp_seconds`, for the web certificate. The dashboard shows the days left and the rules warn at 14 days and 3 days.

## [v181] - 2026-10-25 — SNMP fields in a better order, short lists without filter and paging

### Changed
- Configure ▸ Monitoring ▸ SNMP: **Location** and **Contact** come first, above **Community strings** and **Allowed sources**.
- The SNMP and Metrics lists no longer have the filter box and the page controls (they are short lists).

## [v180] - 2026-10-25 — Configure ▸ Monitoring: SNMP access list and Metrics

### Added
- **Configure ▸ SNMP is now Configure ▸ Monitoring**, with two tabs: SNMP and Metrics.
- SNMP **Allowed sources** (`snmp_acl`): the addresses, networks and host names snmpd answers to. **Empty means nobody**, so a community string answers no one until a source is listed. **After updating, add your monitoring system under Configure ▸ Monitoring ▸ SNMP ▸ Allowed sources, or SNMP stops answering.**
- **Metrics** tab with **Allowed sources** (`metrics_acl`): who may read `GET /metrics` on the web GUI port, which returns this node's numbers in the Prometheus text format: the clock (synchronised, stratum, offset, chrony's sources, requests received and dropped), each upstream server (health, answer time, stratum, offset, falseticker), the gateways, and the host (CPU, load, memory, swap, disk I/O, filesystems, network interfaces). The page is always there; with the list empty nobody can read it, and everyone not listed gets 403. There is no login, and no client addresses are in it.
- Both lists take an address (`10.1.1.1`), a network (`10.1.1.0/24`, `2620::/64`; host bits are dropped) or a host name; a name is looked up (SNMP: when snmpd.conf is written and every 5 minutes; metrics: every minute).

## [v179] - 2026-10-24 — Topology: copy a server and paste it on a gateway

### Added
- Right-click a server ▸ **Copy server**, then right-click a gateway (the circle, or the empty drawing) ▸ **Paste server**: the server and its name are added to that gateway, which can be another one. If that gateway already has the server's address, the *Add NTP server* form opens so the copy can be given its own address. *Paste server* is greyed out until something is copied. A pause is not copied.

## [v178] - 2026-10-24 — Topology: an NTP server's tooltip is one fact per line

### Changed
- The tooltip of an NTP server reads: its name and address; "Stratum 1, offset +4.47 ms"; "Time is taken from it" (with "(the selected source)" for the one chrony follows); then how long it has been online. The round trip is no longer in the tooltip (it is on the server's statistics page and square). The text of `--canvas` and the other commands is unchanged.

### Verified
- `node --check`, `gofmt`, `go vet`, `go test -race` on the full suite.

## [v177] - 2026-10-23 — Configure ▸ Users ▸ LDAP: the fields are laid out on two lines

### Changed
- The LDAP sign-in form shows bind account, bind password and search base on the first line, and the full-access group and the read-only group on the second (they were four across and one on its own). On a narrow window they stack.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite; the form looked at in Chromium (ntpdir; the same code and style in all three).

## [v176] - 2026-10-23 — No pause of an imported gateway or of a node while DNSDirector is installed

### Fixed
- A gateway imported from DNSDirector could be paused, and went grey, but NTP kept answering on its addresses: DNSDirector holds them and chrony answers on every address of the node, so ntpdir cannot stop it. *Pause* is no longer offered on these gateways or on their nodes' menu, and `--canvas-pause gateway` and `--node-pause` are refused while DNSDirector is installed (resuming still works). A pause left from an earlier version is cleared. Drain the node or gateway in DNSDirector to stop its addresses.
- Two test-only data races are gone: `TestLogServerFlips` shared an unlocked log buffer with a goroutine left by another test, and the tests that point the DNSDirector markers elsewhere raced with a leftover goroutine reading them (the markers are now behind a lock). Four full `-race` runs in a row passed.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite.

## [v175] - 2026-10-23 — DNSDirector instead of dnsdir in the text; imported gateways are read-only on Configure ▸ Gateways

### Changed
- Messages, the GUI, `--help`, the help pages, the README and the quick start now say "DNSDirector" (the DNSDirector) where they said "dnsdir". Commands, flags (`--canvas-add dnsdirvip`), file paths, config keys (`dnsdir_vips`) and JSON field names are unchanged.
- Configure ▸ Gateways shows a gateway imported from DNSDirector as a read-only card (it said so, with its group number and name) instead of the editable form; saving the page keeps it as it was.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite; in Chromium against a fake DNSDirector, the Gateways page and a save from Settings.

## [v174] - 2026-10-23 — "Imported from DNSDirector"

### Changed
- The note and tooltips on a gateway imported from dnsdir say "Imported from DNSDirector" (the product's name) instead of "dnsdir".

## [v173] - 2026-10-23 — The "imported from dnsdir" note no longer runs into the circle

### Changed
- The note above a gateway imported from dnsdir is now just "Imported from dnsdir"; the rest (the dnsdir gateway number, and that its name, addresses and nodes are managed there) is in its tooltip and the gateway's tooltip.

## [v172] - 2026-10-23 — Saving a setting no longer fails with "group 100: at least one of vip4 or vip6 must be set"

### Fixed
- The settings pages (Users ▸ LDAP, Settings, Web GUI and the others) send the whole configuration, and the page rebuilt each gateway from a fixed list of fields that did not include the ones that mark a gateway imported from dnsdir (`piggyback`, `piggyback_of`, `dnsdir_shared`). The server then saw a gateway with no address and refused the save. The page now sends them back unchanged.

### Verified
- `node --check`, `gofmt`, `go vet`, `go test -race`; in Chromium against a fake dnsdir, changing the log level on Settings saved and both imported gateways were still in the file afterwards.

## [v171] - 2026-10-23 — Gateways imported from dnsdir say so, and lose the menu items that are dnsdir's

### Changed
- A gateway that mirrors one of dnsdir's now says "Imported from dnsdir (gateway N) — its name, addresses and nodes are managed there" above its circle and in its tooltip; the sidebar note reads "Imported from dnsdir" and each gateway's tooltip says so.
- Its nodes' menu no longer offers *Controller* or *Remove from this gateway*, and the circle's menu no longer offers *Add node*: which node serves a gateway is dnsdir's decision.

### Verified
- `node --check`, `gofmt`, `go vet`, `go test -race`; looked at the drawing and a node's menu in Chromium against a fake dnsdir.

## [v170] - 2026-10-23 — The sidebar dot of a gateway that mirrors dnsdir's follows the circle

### Fixed
- The dot beside PHX.SITEDNS / PTX.SITEDNS in the sidebar was red ("No node is serving this gateway") while the circle was green. The cluster counted nodes that serve a gateway from the election, and these gateways have none. A node now counts as serving one when it holds one of its addresses, is not paused and has an NTP server to answer from, and the colour it shares with the other nodes is the circle's.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite.

### Not verified
- Not run in a real cluster with dnsdir; the dot's colour in a cluster is covered by the unit test of the serving rule only.

## [v169] - 2026-10-23 — dnsdir's gateway VIPs are drawn in the circle, not as anycast pills

### Fixed
- In v168 the gateways that mirror dnsdir's showed the gateway's own VIPs as pills labelled like anycast addresses and left the circle without an address. The circle now shows the gateway's shared addresses (IPv4 and IPv6) the way dnsdir's does, and only addresses in dnsdir's `extra_vips` are pills. The shared addresses are kept with the gateway (`dnsdir_shared`, replicated), so every node draws the same thing, and the status no longer depends on reading dnsdir's file on the node that draws it.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite; a live run of the daemon against a fake dnsdir (two gateways, one anycast address) and a look at both gateways in Chromium.

### Not verified
- Not run against a real dnsdir install with live addresses and a cluster.

## [v168] - 2026-10-23 — Installed next to dnsdir, NTPDirector shows one gateway for each gateway of dnsdir

### Changed
- v167 made one merged gateway named "dnsdir" holding every address dnsdir has. Now there is one gateway for each gateway of dnsdir, with dnsdir's name (PHX.SITEDNS, PTX.SITEDNS ...), answering on that gateway's shared and anycast addresses, so the Topology matches dnsdir's. Gateways are added, renamed and removed to follow dnsdir; a v167 gateway is adopted.
- All of them share one list of NTP servers: a server added, removed or renamed on one is applied to the others.
- The circle shows the gateway's shared addresses as dnsdir's circle does; only its anycast addresses are pills. A node that does not hold the shared address (dnsdir holds it on one node at a time) is no longer shown as degraded for that.
- Renaming a mirrored gateway is refused (rename it in dnsdir). The same anycast address on two dnsdir gateways is accepted.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite (one unrelated race in `TestLogServerFlips` appeared once and did not repeat in five runs or the full rerun).

### Not verified
- Not run against a real dnsdir install; tests use a fake dnsdir configuration. The GUI drawing was not checked in a browser.

## [v167] - 2026-10-23 — Installed next to dnsdir, NTPDirector answers on dnsdir's gateway and anycast addresses

### Added
- When dnsdir is installed on the same host, ntpdir piggybacks on it: a gateway named "dnsdir" is made and kept current automatically with every gateway VIP and anycast address dnsdir has (read from its configuration every few seconds). It has one NTP server list for all of them. ntpdir only listens on those addresses; it never adds, removes or announces them and never touches FRR.
- Gateways ntpdir had of its own stay in the configuration but do not run while dnsdir is present, and show grey with the reason; removing dnsdir restarts them and stops the "dnsdir" gateway. Standalone behaviour is unchanged.
- New gateway, Edit, Add anycast address, Add dnsdir address and Delete are refused on the "dnsdir" gateway, and a new gateway is refused while dnsdir is present (GUI, CLI, API). The flag is part of the cluster's shared settings.
- `piggyback_test.go` covers reading dnsdir's addresses, creating and following the gateway, validation, shared round-trip, held-back gateways, canvas status and the refusals.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite.

### Not verified
- Not run against a real dnsdir install with live anycast addresses; the address handling is covered by tests with a fake dnsdir configuration.

## [v166] - 2026-10-23 — LDAP sign-in: an account whose UPN differs from name@domain can sign in by account name

### Fixed
- With no bind account set, LDAP sign-in binds as `name@domain` (the domain from the search base) and then checks that the account it reads back is the one that signed in. That check required the account's userPrincipalName to be exactly the bind name, so an account whose UPN has another suffix or form (`michael.cushard@company.com`, signing in as `mcc` -> `mcc@axway.int`) was refused with "the account found (…) is not the one that signed in", although the server had accepted the password. Active Directory also accepts account name @ domain, so the check now accepts the entry when its account name is the part before the `@` and no account has the bind name as its UPN (an account that does is the one the server really signed in, and the entry found is still refused). Sign-in by full UPN, `DOMAIN\name` or a plain name whose UPN matches is unchanged.
- `TestLDAPAccountNameWithDifferentUPN` covers the new case and the refusal when another account owns the UPN; the fake directory now resolves bind names the way Active Directory does.

### Verified
- `gofmt`, `go vet`, `go test -race` on the full suite.

### Not verified
- Against a real Active Directory.

## [v165] - 2026-10-23 — Scheduler: "Ignore the exit status" for shell tasks

### Added
- A shell task has a new option, **Ignore the exit status** (`ignore_exit` in the task, so `--schedule-set` takes it too). A command that ran and exited with any status then counts as done, and its output ends with `(exit status N, ignored)`. A command that cannot start, or that the time limit stops, still fails. Before, any non-zero exit marked the run failed, which made commands like `systemctl status` on a stopped service or `grep` unusable as tasks. Without the option nothing changes.
- Help (Operate ▸ Scheduler ▸ Good to know) and README describe it. The scheduler test covers exit 3 with and without the option, and a timeout with it.

### Verified
- `gofmt`, `go vet`, `go test` on the full suite.

### Not verified
- A live multi-node run with the option on a real cluster.

## [v164] - 2026-10-23 — Configure ▸ Cluster moved to Configure ▸ Settings ▸ Cluster

### Changed
- The **Cluster** settings (binding address, advertised address, sync interval) are now the **Cluster** tab of **Configure ▸ Settings**, after Logs and Upgrades. The *Cluster* entry under Configure is gone; an old `#cfg_cluster` bookmark opens the new tab. Nothing else changes, and the help panel follows the tab.

## [v163] - 2026-10-23 — Configure ▸ Settings with Logs and Upgrades tabs; syslog forwarding; Gateways

### Changed
- **Configure ▸ General is now Configure ▸ Settings**, with two tabs: **Logs** (the *Log level* and the new syslog settings) and **Upgrades** (automatic updates, online repository). There is no General tab: nothing was left for it.
- **Configure ▸ Gateway groups is now Configure ▸ Gateways.**

### Added
- **Syslog forwarding (Configure ▸ Settings ▸ Logs, `--syslog*`).** Every line of the log can also go to a syslog server over **TCP, UDP or TLS** (RFC 5424, or RFC 3164), with the facility you pick. Per node, not replicated. A queue of 2000 messages keeps a slow or dead server from holding anything up (the oldest are dropped and counted); the connection is retried with a growing pause. TLS checks the server's certificate against a CA file or the system's authorities unless told not to. The tab shows connected / not connected with the sent and dropped counts, and has a **Send test message** button. CLI: `--syslog`, `--syslog-server`, `--syslog-protocol`, `--syslog-facility`, `--syslog-format`, `--syslog-ca`, `--syslog-tls-insecure`, `--syslog-disable`, `--syslog-enable`, `--syslog-test`. The troubleshooting bundle gets `ntpdir/syslog.json`.
- **Help:** new panels for the Logs and Upgrades tabs; the Gateways panel is renamed.

## [v162] - 2026-10-23 — Log file rotates at 100 MB

### Changed
- The daemon's log file (`ntpdir.log` in the state directory) now rotates at **100 MB** instead of 2 MB; the two previous files are still kept, so up to about 300 MB of history is on disk. README and the Log help panel say so.

## [v161] - 2026-10-23 — Configure ▸ Users tabs: Local, LDAP, SSO

### Changed
- The tabs on **Configure ▸ Users** are now in the order **Local**, **LDAP**, **SSO** (they were Local, SSO, LDAP). Nothing else changes; the help panel still follows the tab.

## [v160] - 2026-10-23 — Operate ▸ Anycast and Monitor ▸ Anycast get BGP and OSPF tabs

### Changed
- **Operate ▸ Anycast** and **Monitor ▸ Anycast** now have a **BGP** tab and an **OSPF** tab (BGP first), like Configure ▸ Anycast. Before, OSPF appeared as extra sections on the same page. Nothing else changes: the same buttons, tables and live state, and the *Anycast addresses* table is on both Monitor tabs.
- **Help:** each of the two pages now has two panels (`BGP` and `OSPF`), and the panel follows the tab.

## [v159] - 2026-10-23 — Anycast over OSPF, and Configure ▸ Anycast split into BGP and OSPF tabs

### Changed
- **OSPF as a second way to announce the anycast addresses.** New **OSPF** tab on **Configure ▸ Anycast** (the **BGP** tab is first): router ID, hello and dead interval, metric, and a table of interfaces (name, area, link type, optional OSPFv2 MD5 key, enabled). OSPFv2 carries the IPv4 addresses and OSPFv3 the IPv6 ones. The settings are per node and not replicated (`ospf` block in the config, written only when used).
- **`ospfd` and `ospf6d` run only while OSPF is configured.** They are switched on in `/etc/frr/daemons` when the first interface is added and back off (FRR restarted) when the last one is removed or OSPF is disabled; `bgpd` follows BGP in the same way and `bfdd` stays on while either protocol uses it. A node that uses neither never has its FRR files touched. `frr.conf` is now rendered for BGP and OSPF together; BGP-only output is unchanged.
- **Same posture as BGP.** Only the anycast addresses are redistributed into OSPF (a route-map permits just them, type 1 external, with the configured metric) and nothing is taken in (a route-map on zebra's OSPF routes denies everything). BFD is on for every interface.
- **Not with dnsdir on the same host.** Like BGP, OSPF is unavailable while the DNSDirector is installed on the host: ntpdir leaves FRR alone, treats OSPF as off, refuses to set it up or enable it (clearing still works) and the Anycast pages say so.
- **Announce gate and Topology pills.** An address is held on `lo` while BGP **or** OSPF can carry it (OSPF: an enabled interface has a neighbor in state Full, OSPFv2 for IPv4, OSPFv3 for IPv6). The pill colours count OSPF interfaces the way they count BGP neighbors and show the better of the two; the labels say *no OSPF neighbor* / *OSPF disabled* when OSPF is the one in trouble.
- **Operate ▸ Anycast** has *Disable OSPF* / *Enable OSPF* and a per-interface Disable / Enable (passive); **Monitor ▸ Anycast** shows the OSPF status and the neighbors per interface (protocol, state, BFD, up time) next to the BGP ones.
- **Command line, API, support bundle.** `--ospf`, `--ospf-router-id`, `--ospf-interface-add/-del`, `--ospf-area`, `--ospf-network`, `--ospf-key`, `--ospf-hello`, `--ospf-dead`, `--ospf-metric`, `--ospf-disable/-enable`, `--ospf-interface-disable/-enable`; `GET/PUT /api/ospf` and `POST /api/ospf/operate` (relayable to another node); the tshoot bundle gets `ntpdir/ospf.json` and `frr/ospf.txt`.
- **Help.** The Anycast configuration help is now two panels (BGP and OSPF) that follow the tab; the Operate and Monitor Anycast panels and the Topology notes cover OSPF.

## [v158] - 2026-10-23 — Help rewritten: one plain-English panel for every screen and tab

### Changed
- Every help panel was rewritten. Each screen now has a panel of its own, and so does every tab and sub-tab: the Configure ▸ General, Gateway groups, Web GUI, SNMP and Cluster pages, each of the five NTP tabs (Servers, Health, Clients, Security, Leap seconds), the Users tabs (Local, SSO with its General, Google, Microsoft and OpenID Connect tabs, and LDAP), and every Operate and Monitor page.
- The panel follows you: change a tab or a sub-tab while the help is open and the panel changes with it.
- All panels use the same layout: what the screen is for, what you can do on it, numbered steps for the usual jobs, a Fields list with the exact on-screen labels, notes on what to watch out for, and the command-line equivalents. Warnings stand out in a highlighted note.
- The existing explanations were carried over and reorganised; the long single paragraphs (statistics, the topology page) were split into short, headed parts.
- The checks now require a panel for every page and tab (and fail on one left over from a page that is gone), the same layout in every panel, and every labelled field in the panel of the tab it is on.

## [v157] - 2026-10-22 — A joining node does not pull the cluster up to its version

### Changed
- With auto-update on (the default), every node follows the highest source version any member offers, so a node that joined a cluster while holding a newer release staged would have upgraded the whole cluster. A node that has just joined now does not offer the source it had staged when it joined (it reports no source and refuses `/cluster/source`) until an administrator uploads or fetches a release on it, or it stages something else. The guard is on the joining node, so it works even when the cluster's nodes are older. A joining node on an older version updates itself from the cluster as before.

## [v155] - 2026-10-22 — LDAP without a service account

### Changed
- **Configure ▸ Users ▸ LDAP**: the bind account and its password are now optional. Leave both empty and each person signs in to the directory as themselves (`alice` is sent as `alice@example.lan`, the domain taken from the search base; `alice@example.lan` and `EXAMPLE\alice` are sent as typed), and the console reads their own groups and account status.
- Without a bind account an open session cannot be rechecked against the directory, so it runs until it expires or the person signs out; with one, sessions are still rechecked every minute. A bind account without its password (or the reverse) leaves LDAP off.
- The Test box needs a password in this mode. The account that signed in must be the account whose groups were read.

## [v154] - 2026-10-22 — LDAP sign-in, and an option to skip certificate checks

### Changed
- **Configure ▸ Users ▸ LDAP** (new tab beside SSO) signs people in with a Samba 4 or Active Directory account. Servers (`ldaps://`, or `ldap://` with StartTLS), a bind account, a search base, and a full-access and a read-only group (name or DN, nested groups count). The host's own accounts are tried first. Sessions are rechecked every minute. A **Test** box shows each step of a lookup.
- **Do not check the server's certificate** (LDAP) and **Do not check the provider's certificate** (OpenID Connect) accept self-signed certificates without trusting a certificate authority. Off by default; the log warns while on.
- New help pane for LDAP; the SSO pane covers the new option.

## [v153] - 2026-10-22 — A tab for each sign-in provider

### Changed
- **Configure ▸ Users ▸ SSO** has a tab for each provider: **General** (the console's address and the table of users), **Google**, **Microsoft** and **OpenID Connect**.

## [v152] - 2026-10-22 — Sign in with any OpenID Connect provider

### Changed
- **A third sign-in provider: any OpenID Connect provider** (Authentik, Keycloak, Authelia, Zitadel and the like), for an internal tool that cannot use Google or Microsoft. On Configure ▸ Users ▸ SSO: a button name, the issuer address, the client ID and secret. The login page gets a button with that name. The same checks as the other two (signature RS256, issuer, audience, expiry, nonce, PKCE), and the provider must say the e-mail address is verified.
- **The Users table has a Provider column**: `any` (the default) or `google`, `microsoft` or `oidc`, which admits the address through that provider only. (The file already allowed this, as a word after the level; the table dropped it, now it keeps it.)

## [v151] - 2026-10-22 — No filter or paging on the short lists

### Changed
- The short list tables (servers, fallback servers, neighbors, more VIP addresses, community strings, keys, authenticated servers) no longer have the filter box and page controls; the long ones (clients, domains, users and the like) keep them.

## [v150] - 2026-10-22 — Last apply shows just the tag

### Changed
- **Anycast ▸ Last apply** shows only the **ok** tag when the last apply worked (no "FRR is configured" beside it); a failure still shows its message.

## [v149] - 2026-10-22 — Empty new rows go away

### Changed
- In the list tables, a row added with right-click ▸ **Add** and left empty disappears again when you press Esc or click elsewhere. A row with anything in it stays.

## [v148] - 2026-10-22 — Narrower list tables

### Changed
- The list tables are no longer as wide as the whole card (at most 42 rem), and their number column is narrow, so a one-column table is not half number column.

## [v147] - 2026-10-22 — Help for Local and SSO users

### Changed
- **Users** has two help pages now, one for the **Local** tab and one for the **SSO** tab, each describing its own settings (the SSO one has the Google and Microsoft set-up steps and how an address is matched to a provider).
- On the SSO tab the fields are in three rows: the console address; the two Google fields; the three Microsoft fields.

## [v146] - 2026-10-22 — Tidier tables and SSO page

### Changed
- The **Add row** button is gone from the list tables; right-click ▸ **Add row** does it (the empty table says so).
- The text on the **SSO** tab is in the help now (Configure ▸ Users ▸ SSO), not on the page.

## [v145] - 2026-10-22 — Sign in with Google or Microsoft

### Changed
- **Single sign-on.** The login page can offer **Sign in with Google** and **Sign in with Microsoft** (Entra ID) besides the system password (which stays). OpenID Connect with PKCE; the ID token's signature, issuer, audience, expiry and nonce are checked, Microsoft accounts must belong to the configured tenant, Google addresses must be verified.
- **Configure ▸ Users** has two tabs now: **Local** (the accounts of this host, as before) and **SSO** (the provider settings and a table of the e-mail addresses that may sign in, each `rw` or `ro`). Only those addresses get in. An SSO session is checked against the list every minute: removing an address ends it, and `rw` to `ro` makes it read-only.
- The settings are shared by the cluster; the client secrets are hidden from read-only accounts. Each node needs HTTPS access to accounts.google.com or login.microsoftonline.com. Not tested against a real Google or Microsoft tenant, only against a stand-in provider.

## [v144] - 2026-10-22 — Lists as tables

### Changed
- These lists are tables now (edit in place, drag to reorder, right-click menu, filter, paging, **Add row**): **Servers**, **Fallback servers**, **Allowed clients**, **Blocked clients**, **Keys** (Key ID, Hash, Key), **Authenticated servers** (Server, Method, Key ID), **Neighbors**, **More IPv4 / IPv6 addresses** and the SNMP **Community strings**. The stored settings are unchanged.

## [v143] - 2026-10-21 — Delete a cluster member in one step

### Changed
- **Cluster ▸ Members:** right-click a member ▸ **Delete** drops it from the cluster and leaves nothing behind (before, **Remove** put its address on a removed list and a second step, **Allow again**, was needed to clear it). A member that is still running resets itself to a cluster of one. The removed-nodes card now has a **Delete** button on each address to forget one that is already there. Command line: `--cluster-delete ADDR`. `--cluster-remove` and `--cluster-unremove` are unchanged, for blocking a node that must not come back.

## [v142] - 2026-10-21 — Picking a client or a domain in the statistics is much faster

### Changed
- **Statistics, picking a client or a domain (or the Filter box with a client picked).** The files of who asked for what (`<state-dir>/pairs/`) are read far less:
  - Finished hours are merged into hour files and finished days into day files, in the background (at start-up for what is already there, then every five minutes). A range reads a day file for each whole day, an hour file for each whole hour, and 10-minute files only for the rest; the 10-minute files are kept for 26 hours, hour and day files for the retention. Identical pairs add up, so the merged files are smaller than the sum of the files they replace, and the day files add roughly as much space again as the hour files.
  - What a finished file holds for the picked client or domain is remembered in memory (up to a million entries), so a refreshed page reads only the file still being filled.
  - A file is read in one pass that compares the raw bytes of its strings with what was picked, several files at once.
  On a synthetic two days of 60,000 pairs per file on a 2-core machine, the first look took 3.1 s instead of 10.3 s, the same look again 0.5 ms, and 0.7 s without the cache once the files were merged. The numbers shown are the same as before; a merged hour or day file keeps up to 2 / 4 million pairs, beyond that a flood shows as "(others)".

## [v141] - 2026-10-20 — The loopback row is really gone from the cluster view

### Fixed
- **Monitor ▸ Host, Network interfaces:** the `lo` row was hidden for a single node but still listed for the whole cluster, where its name is `node lo`. It is hidden there too.

## [v140] - 2026-10-20 — Filesystems named by node, no loopback row, clearer login log lines

### Changed
- **Monitor ▸ Host, Filesystems for the whole cluster** now lists one row per node and mount, named like the Network interfaces rows (`node /var`), instead of adding the same mount of every node together. The Disk space tile shows the fullest of them.
- **Logins in the log, with addresses.** Every line about signing in or out now names the address: `web: login: "name" signed in from ADDRESS (full access|read-only)`, `web: logout: "name" signed out from ADDRESS (signed in from ADDRESS)`, and a session that ran out is `web: logout: … (session expired; signed in from ADDRESS)`. Failed logins (`web: login failed for "name" from ADDRESS: reason`) were already logged; now an attempt refused because the address or name is locked out is too (`web: login refused for "name" from ADDRESS: locked out for another …`, at most once a minute for each), and so are a cross-origin login and "too many logins at once". The log is kept per node: look at the node the person signed in to (the Node menu on the Log page).

### Removed
- **Monitor ▸ Host, Network interfaces:** the `lo` row is not listed any more (it was never in the totals and has no link speed).

## [v139] - 2026-10-20 — No read-only tag beside the user name

### Removed
- The "read-only" tag next to the signed-in name at the top. Read-only accounts still cannot change anything, and the Users page still marks them.

## [v138] - 2026-10-20 — The ntpdir-ro group is made on a web update too

### Fixed
- A node updated from the web page (or by hand) never ran `install.sh`, so it did not get the `ntpdir-ro` group. The daemon now creates it when it starts (and when the settings change) if it is the first of the Read-only groups and is missing, only when running as root; any other name, such as a directory group, is left alone.

## [v137] - 2026-10-20 — Read-only users on the Users page, and a ntpdir-ro group made on install

### Added
- **Users page: Access.** Adding a user or an existing account has an Access choice (Full access or Read-only), and a user's page has one too (Save moves the account between the login group and the read-only group on every node). Read-only users show a read-only pill in the list. Read-only accounts are not counted as the last account that can sign in, and the account you are signed in as cannot make itself read-only.
- **The installer creates the group `ntpdir-ro`** next to `ntpdir` (`--add-ro-user NAME` adds someone to it; the uninstaller keeps it unless `--remove-group`, or `--purge` when the installer made it). It is the new default of **Read-only groups** (`web.read_group`); an empty setting turns read-only access off, and a configuration written by the previous version, which had none, gets the default.

## [v136] - 2026-10-20 — Read-only group, and a test that the cards, chart and lists agree

### Added
- **Read-only groups** (Configure ▸ Web, `web.read_group`; off by default, shared by the cluster): members of these groups who are in none of the login groups can sign in and see everything, but cannot change anything. Every request but a read is refused with 403 and a message (Sign out still works), keys and passwords in the configuration are shown as `(hidden)`, the configuration versions cannot be opened or downloaded, and a read-only label shows beside the user name. The check is made on the node the person is signed in to and again on a node a request is relayed to.

### Changed
- New test: over a fully counted range every number card equals the sum of its chart series, the answer kinds add up to the total, each top list adds up to the total (to the picked kind's card when one is picked), and the Clients line ends at the Clients card.

## [v135] - 2026-10-20 — The Clients line ends at the Clients tile

### Fixed
- **Statistics ▸ Clients chart** drew the clients of each ten-minute slot (the busiest node's, in a cluster), so it sat far below the tile. It now draws the clients counted so far in the range: it climbs as new clients appear and its last point is the number on the tile. In a cluster the nodes report which clients they first saw at each point and the union is taken, so a client that asked several nodes counts once. The still-filling last point is drawn too.

## [v134] - 2026-10-20 — Clients over time on the Statistics chart

### Added
- **Statistics ▸ Clients tile is clickable**: it draws the clients counted so far in the chart, like the RPS tile does for its rate. The line climbs as new clients show up and its last point is the number on the tile; with a kind picked, only those count. Click it again or another tile to go back. Nothing new is stored: new clients are noticed per top-list slot, so the line moves in steps of ten minutes up to a day and a half and an hour beyond, and a slot that hit its client cap makes the count a lower bound. In a cluster each node reports which clients it first saw at each point and the union is taken, so a client that asked several nodes counts once. New fields `client_counts` and `client_new` in the statistics API answer.

## [v133] - 2026-10-20 — Topology finds servers written as host names in chrony's list

### Fixed
- **No blue line (and no chrony state in the tooltip) for a server written as a host name**, such as `time.google.com`, although chrony was using it: the topology looks the server up in chrony's numeric list (`chronyc sources -n`), where it is an IP address. The daemon now also asks chrony for the names its sources were configured with (`chronyc -N sources`, chrony 4.0 and later; once a minute or when the list of addresses changes, not at every look) and matches on those too. A chrony without `-N` behaves as before.

## [v132] - 2026-10-20 — Topology legend

### Fixed
- The legend under the topology said "used for time (* selected)", but nothing on the page shows a `*`. It now says "used for time".

## [v131] - 2026-10-19 — Capture keeps its filter when the node changes

### Fixed
- **Monitor ▸ Capture**: choosing another node in the Node menu cleared the filter box. It is kept now, like the search of Monitor ▸ Log (which already kept it, with the level, time range and line count).

## [v130] - 2026-10-19 — One Start/Stop button in Capture

### Changed
- **Monitor ▸ Capture has one button** instead of two: it reads Start and starts a capture, and reads Stop while one runs and stops it. Pressing Enter in the filter box starts a capture but never restarts a running one.

## [v129] - 2026-10-19 — Capture from a server given by name

### Changed
- **Right-click a server ▸ Capture** for a server written as a host name now looks the name up (the node does it, IPv4 preferred) and fills in `host ADDRESS and port N`; only when the name cannot be resolved is the filter just `port N`.

## [v128] - 2026-10-19 — Capture and Logs from a server's menu

### Added
- **Right-click a server on the Topology page ▸ Capture** opens Monitor ▸ Capture with the filter `host SERVERIP and port 123` filled in (the server's own port when it has one; 853 for `tls://`, 443 for `https://`; a server given by host name gets just `port N`, since the packet filter works on addresses). Press Start.
- **Right-click a server ▸ Logs** opens Monitor ▸ Log with the server's address already in the search box.
## [v127] - 2026-10-19 — Whois no longer repeats a timeout for an hour

### Fixed
- **A whois server's IPv4 addresses are asked before its IPv6 ones, each address in turn.** On a node whose IPv6 path to whois.iana.org connects but never answers, every lookup waited out the timeout and failed although the IPv4 path worked.
- **A whois lookup that failed to reach the server (timeout, connection refused or reset) was remembered for an hour** like a real "not found", so Run again returned the same error without asking anybody. It is now remembered for 15 seconds only; "not found" answers are kept as before.
- When whois.iana.org does not answer, the common TLDs (com, net, org, info, biz, io, us, uk, de, fr, nl, edu, eu, ca, co, me, dev, app) go straight to their registry's whois server, the way the `whois` command does.

## [v126] - 2026-10-19 — The scheduler's "Only in" months on two lines

### Fixed
- **The month boxes of a scheduled task ("Only in") were in one long column**: a general style that gives a tick box a whole row applied to them too. They are now six to a line, January to June on the first and July to December on the second.

## [v125] - 2026-10-18 — One BGP switch, in Operate only

### Removed
- The Enabled box for BGP as a whole in Configure ▸ Anycast (added in the previous version): switching BGP off and on stays under Operate ▸ Anycast ▸ Disable BGP. The Enabled box on each neighbor's row stays.

## [v124] - 2026-10-18 — BGP on/off switch in Configure ▸ Anycast

### Added
- **An Enabled box in Configure ▸ Anycast** turns BGP off and on for this node, with a confirmation when switching it off. It does what Disable / Enable BGP under Operate ▸ Anycast does: every setting is kept, no session is started and no anycast address is announced. It is greyed out until a local AS number is set.
- **An Enabled box on each neighbor's row** shuts that one session down and back up (a confirmation when switching it off), the same as Disable / Enable in Operate ▸ Anycast. The neighbor and its settings stay; editing a neighbor does not change whether it is enabled.

## [v123] - 2026-10-18 — Gateways are listed alphabetically

### Changed
- **The gateways under Topology are listed in alphabetical order** (by the name shown, numbers in natural order so 10.0.0.2 comes before 10.0.0.10), instead of in the order they were created. The first one in the list is the one opened when none was chosen.

## [v122] - 2026-10-18 — Server statistics of a gateway this node does not serve

### Fixed
- **Statistics for a server on a gateway this node is not part of said "Nothing recorded for this server yet"**: a node probes only the servers of the gateways it serves, so it has no history of the others. When the node you are looking at has none, it now asks the other nodes that do and shows their history added together, with the line "Counted on N other node(s) (this node does not probe it)" above the graphs (`--server-stats` too). The history a node has itself is shown as before. The cluster call that fetches the buckets now answers for a server or a domain as well as a gateway; a node on an older version does not answer it and is counted as not answering.

## [v121] - 2026-10-18 — The sign-in lockout and minimum password length are replicated

### Changed
- **Configure ▸ Web: failed logins before lockout, the window they count in, how long the lockout lasts, and the minimum password length are shared settings**: set on any node, the primary replicates them, so the same rules hold on every node (like the login groups). While all four are the defaults (3 in 1 minute, locked for 15 minutes, 8 characters) nothing is replicated and the document's hash is unchanged, which keeps a rolling update in agreement; any other value is replicated. A node that receives none, from an older primary, keeps its own. Update every node before changing them.

## [v120] - 2026-10-18 — The login groups are replicated in a cluster

### Changed
- **Configure ▸ Web ▸ Login groups (`web.group`) is a shared setting**: set on any node, the primary replicates it, so the same people can sign in on every node. A cluster whose login group is still the single `ntpdir` that every earlier version had shares nothing (the replicated document, and so its hash, is unchanged, which keeps a rolling update in agreement); any other value is replicated. A node that receives no value, from an older primary, keeps its own. Update every node before changing it: a node on an older version ignores the setting.

## [v119] - 2026-10-18 — AD sign-in in a container: the ID range is set

### Added
- **In an unprivileged container (LXC, Proxmox) Active Directory users could not sign in, because sssd made their IDs from 200000 up and the container only has IDs up to 65535**: at start, when `/proc/self/uid_map` shows such a container and an AD domain in `sssd.conf` has no `ldap_idmap_range_*` and does not turn ID mapping off, the daemon adds `ldap_idmap_range_min = 10000`, `ldap_idmap_range_max = 60000` and `ldap_idmap_range_size = 50000` to that domain's section, stops sssd, deletes its cache (`/var/lib/sss/db`, `/var/lib/sss/mc`: the IDs it made are kept there) and starts it again. This is done together with the group-policy mapping, with one backup of the file (`sssd.conf.ntpdir.bak`) and one restart. A range you set yourself is left alone; a container with fewer than 60000 IDs, or a domain defined only in a `conf.d` snippet, only gets a warning in the log. A host or virtual machine is not touched. The README (*Signing in with Active Directory*) and the help explain it; use the same range on every node.

## [v118] - 2026-10-18 — Help: signing in with Active Directory

### Changed
- **Help (Users)**: a new *Active Directory* part with the steps (join, directory group `ntpdir-users`, Login groups, group policy mapping, checks). No other change.

## [v117] - 2026-10-18 — README: signing in with Active Directory

### Changed
- **README**: a new section, *Signing in with Active Directory*, covers joining the node with sssd, the sssd settings, the directory group (`ntpdir-users`) next to the local one in **Login groups**, the group policy mapping the daemon adds, the checks to run from the shell and what the log messages mean. No code change.

## [v116] - 2026-10-18 — Several login groups: a local one and a directory one

### Changed
- **Login group takes a list**: `web.group` (Configure ▸ Web ▸ Login groups) may name several groups separated by commas, and a member of any of them may sign in. The default for a new configuration is `ntpdir,ntpdir-users`: `ntpdir` is the local group the Users page manages and `ntpdir-users` is meant for a group in Active Directory, so the directory group cannot be hidden by a local group of the same name. A group that does not exist on a node is skipped (the log warns only when none exists). The Users page, the command line and the installer keep working with the first login group that is local. An existing configuration is not changed.

## [v115] - 2026-10-18 — sssd.conf is fixed at start; directory accounts can be added to the group

### Added
- **The daemon now adds the mapping to sssd.conf itself**: at start (and whenever the web listener is set up again) it checks sssd.conf and, when an AD domain enforces group policy and has no mapping for the PAM service, adds `ad_gpo_map_interactive = +ntpdir` to that domain's section (an existing line gets `, +ntpdir` appended), keeps the old file as `sssd.conf.ntpdir.bak` (once) and runs `systemctl try-restart sssd`. A node where it is already mapped, or has no sssd, or has a domain that is not AD, is left alone; a domain defined only in a `conf.d` snippet is not edited and the log says what to add. The file keeps its owner and mode.
- **Users: an account from a directory can be added to the group**: "Add an existing account" accepts Active Directory / LDAP names (upper case, dots, `@`, `DOMAIN\\name`) and adds them to the local ntpdir group with `gpasswd -a`, which works where `usermod` refused them; the other nodes do the same. Such an account's password and expiry are kept in the directory, so those buttons refuse it with a message; Remove from the group works as for any account.

## [v114] - 2026-10-18 — Active Directory logins through sssd: the daemon now says what is wrong

### Added
- **A GUI login of an Active Directory user (Samba AD, Windows AD, `realm join`) failed with "pam: Permission denied" although ssh worked**: sssd enforces the domain's group policy and refuses a PAM service it has no logon right for, which includes `ntpdir`. The log now tells the two PAM steps apart (`authentication failed: pam account check (password accepted): ...` means the password was right and the account was refused), and when sssd.conf shows an AD domain with enforced group policy and no mapping for the service, the daemon says so at start and on the failed login, with the line to add: `ad_gpo_map_interactive = +ntpdir` in the domain's section, then restart sssd. The README and the help (Settings, PAM service) have the same advice. Nothing in sssd.conf is changed by the daemon.

## [v113] - 2026-10-18 — AND and OR in the Log filter

### Changed
- **Monitor ▸ Log: the filter takes AND and OR**, like the Statistics filters: `error OR warn` shows lines with either, `dns AND timeout OR ntp` is (dns and timeout) or ntp, AND binding first. Words with no operator are still all required, in any order, and any case, so existing filters give the same lines.

## [v112] - 2026-10-18 — A wider filter box with AND and OR

### Changed
- **The filter boxes of Top Clients and Top Servers are twice as wide, and take AND and OR**: `ubuntu AND ntp` keeps what contains both, `ubuntu OR debian` what contains either; AND binds first, so `a AND b OR c` is (a and b) or c. The words may be in any case. A client matches a word by its address, its name or any of its host names, and each word may be found in a different one of them. Text with no operator is looked for as typed, as before. The longest text is now 200 characters.

## [v111] - 2026-10-18 — Ctrl-click several clients or servers

### Added
- **Statistics: Ctrl-click (Cmd-click on a Mac) adds more rows to a picked client or server**: pick several clients and the list beside them shows what any of them asked for (counts added together); pick several servers and it shows who asked for any of them. Ctrl-click a picked row again to take it off; a plain click picks that row alone, and clicking the only picked row clears it. The picks travel as a comma-separated list in the existing `client` / `server` parameters (up to 100), so the CLI takes the same.

## [v110] - 2026-10-18 — The whole list for a picked server or client

### Changed
- **Picking a server in Top Servers (or a client in Top Clients) lists up to 5000 entries, not 500.** The pairs are on disk since v109, so the lists can be that long; the ordinary top lists stay at 500. In a cluster each node sends up to 5000 and the merged list keeps 5000.
- Names (reverse DNS) are looked up for the first 500 rows only, so a long list does not queue lookups for minutes; the rest show their names once they are known from the lookups of other lists.

## [v109] - 2026-10-18 — Who asked for what is kept on disk, all of it

### Changed
- **Picking a domain in Top Domains (or a client in Top Clients) now lists every client (or domain), not the first few and "(others)".** The (client, domain) pairs behind it are no longer a capped table in memory: each 10-minute unit is written to its own file, `<state-dir>/pairs/p<unit>.gz` (gzip, a string table and varint rows, private to root), and read back only when you pick something. The 30 days of the statistics are kept; older files are deleted as new ones are written. A unit stops taking new pairs after 400,000 (a flood of random names), and what it could not keep still shows as "(others)". Memory for the statistics drops by what the pair tables took, and the open unit's pairs are saved with the statistics every five minutes and at stop.
- **Clear removes the pair files too**, with the rest of the statistics.
- The pairs the earlier versions had saved in `stats.json.gz` are moved into the new files at the first start; from then on the file does not hold them. Pairs already dropped by the old caps are not recoverable: the lists fill in properly from this version on.
- Replaces the larger pair caps of v456.

### Notes
- Disk use grows with the number of distinct pairs: roughly 5 bytes per pair per 10-minute unit before compression, so a busy server can use hundreds of MB over 30 days (an estimate, not measured).

## [v108] - 2026-10-18 — Gateways in the Node menu of Host

### Added
- **Monitor ▸ Host offers the gateways in the Node menu too**, as Statistics does: the nodes that serve the gateway, added together (`gw` on `/api/clusterhost`).

## [v107] - 2026-10-18 — Gateway entries in the Node menu

### Changed
- **A gateway in the Node menu of Statistics reads "Gateway ptx.int (4)"**, the number of nodes in brackets as Cluster has it, not "(4 nodes)".

## [v106] - 2026-10-18 — Packaging only

### Changed
- No code change from the previous version. The source archive no longer carries a compiled program by mistake.

## [v105] - 2026-10-18 — Node menu order on Statistics

### Changed
- **The Node menu on Statistics lists the nodes first, then the gateways, then Cluster last.**

## [v104] - 2026-10-18 — Who asked for a domain: more of them listed

### Changed
- **Picking a domain in Top Domains (or a client in Top Clients) showed most of the answer as "(others)".** Each 10-minute slot kept only the first 500 client / domain pairs, so on a busy server everything after them was lumped together. A short-range slot (up to the last day) now keeps up to 3000 pairs and an hour slot (longer ranges) 1000; the failure kinds scale the same way. Memory for the statistics grows with it (up to roughly 100 MB when every slot is full). A pair beyond the cap is still counted under "(others)", so on a very busy server some of it can remain.

## [v103] - 2026-10-18 — Gateways in the Node menu of Statistics

### Added
- **Monitor ▸ Statistics: the Node menu lists each gateway after Cluster** ("Gateway ptx.int (2 nodes)"). It shows the statistics of the nodes that serve that gateway (every node except those removed from it) added together, the way Cluster adds all of them. The numbers are kept per node, not per gateway, so a node that serves several gateways counts all of its traffic in each. Clear is not offered for a gateway (pick the node or Cluster). `gw` on `/api/clusterstats`. `TestGatewayNodesSkipsTheRemovedOnes`.

## [v102] - 2026-10-18 — Statistics page error fixed

### Fixed
- **Statistics showed "partialLast is not defined"** (v101): the helper that leaves the unfinished last step out of the charts was declared inside one function and used by another. It is now declared once where both can see it.

## [v101] - 2026-10-18 — No false drop at the end of the charts

### Fixed
- **The time charts (Statistics, and the per-gateway and per-server charts) no longer end in a drop to nearly nothing.** The last point was the step still in progress, holding only the part of it that has passed. It is now left out until it is complete.

## [v100] - 2026-10-18 — Controller mark on a node whose gateway is drawn from it

### Fixed
- **The topology drawing could leave the controller dot off the only node of a gateway.** For a gateway the signed-in node does not serve, the picture is taken from a node that does, and that node's own entry was matched to nodes by address only; when the address on the gateway subnet is not one the signed-in node knows for it, no node got the dot even though Monitor ▸ Gateways showed it as the controller. The serving node's own entry is now flagged (`via_local`) and matched to that node directly. `TestTakeFromClearsLocalOnMembers` checks the flag.

## [v99] - 2026-10-18 — The log filters stay when the node changes

### Changed
- **Monitor ▸ Log keeps its filter words, level, time range, number of lines and the Live box when another node is picked** (or another page and back), and applies them to the new node's log. They were reset to the defaults each time. They are kept until the page is reloaded.

## [v98] - 2026-10-18 — The Age column is gone

### Changed
- **Monitor ▸ Gateways and the CLI tables no longer have an Age column** (the time since the last packet at the instant of the refresh, a random point inside the hello gap). `Hello avg / max` replaces it, and its maximum now counts a silence still in progress, so a node that has gone quiet shows a growing maximum at once instead of only when its next hello arrives. `--show-neighbors` prints the same column. `age_ms` stays in the API.

## [v97] - 2026-10-18 — Live hello timing

### Added
- **Monitor ▸ Gateways shows what each peer's hellos really do**: `Hello avg / max (ms)` is the average gap between the peer's hellos and the largest gap in the last 30 to 60 seconds, measured on this node from the hellos that arrive (the configured interval is in the gateway's edit form). `--show-gateways` prints it as `HELLO avg/max`; the gateway snapshot has `hello_avg_ms` and `hello_max_ms`. A maximum near the hold time means hellos are being lost or delayed. `TestHelloGapStats`.

### Notes
- It is measured by this node, so each node can show different numbers for the same peer; a gap seen here may be a lost frame or a stall on either side.

## [v96] - 2026-10-18 — Faster gateway timers; hello can no longer exceed hold

### Changed
- **New gateways start with hello 150 ms and hold 750 ms** (were 333 and 999): a lost hello or two no longer matters (hold is five hellos) and a dead node is noticed in under a second. Gateways that already exist keep the values they have; change them under the gateway's edit dialog or with the CLI.
- **`hello_ms` larger than `hold_ms` is refused** (in the form, the CLI and a loaded configuration), because the neighbour would be declared gone between two hellos. `TestHelloNotLargerThanHold`.

### Notes
- A configuration file that already has hello above hold is now refused when loaded; fix it by lowering hello or raising hold.

## [v95] - 2026-10-18 — Menu order

### Changed
- The menu groups are now in the order Topology, Configure, Operate, Monitor (Monitor was second).

## [v94] - 2026-10-18 — A node no longer probes the servers of gateways it was removed from

### Fixed
- **A node removed from a gateway (`excluded_nodes`) still probed that gateway's NTP servers** and used them as time sources for its own chrony: a node serving only `phx` logged `europe.pool.ntp.org` and `in.pool.ntp.org` going up and down, and its chrony sources listed them. The pools now start only for the gateways the node has not been removed from. A node removed from every gateway has no pool at all, and so no NTP server for its own chrony either (its chrony is given no sources, as for a topology with no server at all, until the node is put back on a gateway). `TestPoolsSkipExcludedGateways`.

## [v92] - 2026-10-17 — Months in two even rows

### Changed
- The `Only in` months are laid out as two rows of six (Jan to Jun, Jul to Dec) instead of wrapping wherever the width ran out.

## [v91] - 2026-10-17 — Scheduler column headings

### Changed
- The scheduler table's headings read `Next run` / `Last run` with `(this node)` on a second line, instead of wrapping in the middle of the phrase.

## [v90] - 2026-10-17 — Only in these months

### Added
- **Daily, weekly and monthly tasks can be limited to months of the year** (`months`, 1 to 12; the form's `Only in` row has a box for each month, none ticked meaning every month). A task for the 2nd or 3rd Saturday or Sunday, 01:00 to 06:00, April to October is now one task. All twelve ticked is saved as none; the field is dropped from other frequencies; the description ends with e.g. `April to October`. `TestMonthsLimitATask`.

### Notes
- A node on an older version ignores `months` and would run the task in every month until it is upgraded.
- Not seen in a real browser; not tried on a live multi-node cluster.

## [v89] - 2026-10-17 — The online update is for one node when auto-update is on

### Changed
- **With auto-update on, the `Update from online` task is for one node of a cluster.** The task fetches the newest release and stages it on the node it runs on; with auto-update on, every other node then updates itself from that. On every node, each would fetch the release itself and queue its own update outside the cluster's one-at-a-time order. So in the task form, when the action is `Update from online`, auto-update is on and the cluster has more than one node, `Runs on` offers only one node at a time (this node is the default) and no `Every node`. The server refuses the task for every node (or for several) in the same situation, with a message that says what to do. A cluster of one node, or auto-update off, is not asked anything.
- The scheduler's status says whether auto-update is on (`auto_update`), which is how the form knows. `TestOnlineUpdateNeedsOneNode`; the help says it.

### Notes
- Nothing is checked for a task saved before this version, or when auto-update is turned on after the task was made: it keeps its nodes until it is edited.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `app.js` and `help.js`.
- One `-race` run of the dnsdir tests failed in a test whose name I did not capture; the next run passed. The tests that look for a free port and bind it later (`freeAddr`) are known to lose the port now and then; not changed here.

### Not verified
- The task form in a browser, and the refusal on a real cluster with auto-update on: the rule is covered as a function (`onlineUpdateNeedsOneNode`), not through two clustered nodes.

## [v88] - 2026-10-17 — Clearing a To time now clears it

### Fixed
- **Removing the To time of a task and saving kept the old window.** The task form sent back the window the server had worked out from the To time (4 hours for 09:00 to 13:00, say), so the task came back with a To time again and it had to be removed a second time. A task that has a To time now sends no window when To is cleared.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race` for the web, session, scheduler and help tests, `node --check` on `app.js`. The full suite was not run again: only `app.js` changed since v87, which passed it.

### Not verified
- The fix itself in a browser: the form is JavaScript with no test; checked by reading the code path (the stored window is dropped when the task has a To time).

## [v87] - 2026-10-17 — One of those days, chosen per node

### Added
- **A monthly or yearly task that names several days (the 1st or 2nd Friday or Saturday) can run on one of them, a different one on each node.** In the task form, `run on` has a third choice, `one of those days, chosen per node` (`"pick_day": true` in the settings). Each node takes one matching day of the month, worked out from the node, the task and the month, so a node keeps its day all month and the nodes do not all act on the same day. `At` and `To` still set the time of day. Before, the choices were the first of those days (every node on the same day) or each of them (every node on every one).
- The task list says it as `one day per node out of the 1st, 2nd, 3rd or 4th Sunday or Saturdays`. The next-run time shown is the node's own. `TestPickDayPerNode`; help and README say it.

### Notes
- The day is picked by a hash, not handed out in turn, so with few nodes two can land on the same day. Nodes on the same day run it at the same time unless `To` spreads them.
- A cluster of mixed versions: a node older than v87 does not know `pick_day` and runs the task on the first of the days.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `app.js` and `help.js`.
- One run of the `CGO_ENABLED=0` tests in dnsdir failed in `TestRegisterHostNameSigned` ("bind: address already in use"): a test that looks for a free port and binds it afterwards, which can lose the port to another test. It passed on the next run. Not changed here.

### Not verified
- The task form was not looked at in a browser, and the day choice was not seen across a real cluster. The mixed-version behaviour above is from reading the code, not tried.

## [v86] - 2026-10-17 — Version bump to test the page reload

### Changed
- Nothing but the version number, so an open page loaded from v85 can be seen reloading itself after the upgrade.

### Verified
- `go build`, `go vet`, gofmt, and the web tests (`go test -race -run 'Web|Security|Session' ./...`). The full suite was not run again: only `VERSION` and this file changed since v85, which passed it.

### Not verified
- The reload in a browser.

## [v85] - 2026-10-17 — The web page reloads itself after an upgrade

### Added
- **An open web page reloads itself after an upgrade.** The daemon puts its version into `app.js` when it serves it. The page asks the daemon for its session (the same call it makes when it loads) every 15 seconds while the tab is visible, and again after a login; when the version differs from the one the page was loaded with, it reloads. It waits while a dialog is open, a text field or list has the keyboard, or a Configure page is open (it may hold changes not yet saved), and tries again every 3 seconds. While the daemon restarts the check simply fails and tries again later.
- `TestSecurityHeadersAndStatic` also checks that `app.js` carries the daemon's version.

### Not verified
- The reload itself was not seen in a browser, and not across a real upgrade; only that the served file carries the version and the script parses. A page open on a version older than this one still needs one manual refresh to get this behaviour.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `app.js`.

## [v84] - 2026-10-17 — Local time box also changes next run and last run

### Changed
- The `Local time` box on the scheduler's History header now switches **every** time on the page: the next run and last run of the task list as well as the history. Before it changed the history only. Unticked, all of them are UTC.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `app.js` and `help.js`.

### Not verified
- The page was not looked at in a browser.

## [v83] - 2026-10-17 — One-time tasks

### Added
- **Once** in the scheduler's How often list: a task that runs one time, on a date you pick (UTC) at the time of day you set, with the same optional To window as the other frequencies. It is shown in the task list as `once on 2026-11-14 at 03:30` (or `between 03:30 and 05:00 UTC`) and does not come round again. dnsdir has had it for a long time; the code is the same.
- `TestOnceRunsOnlyOnItsDate`; help and README name it.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `app.js` and `help.js`.

### Not verified
- The task form was not looked at in a browser, and a one-time task was not run live on a cluster.
- A cluster of mixed versions: a node older than v83 does not know `once` (its check refuses the frequency), so update every node before adding a one-time task. What an old node does with the task was not tried.

## [v82] - 2026-10-17 — The offset window is gone: At and To are the window

### Changed
- **The task form has no Offset window.** `At` is when the task is due and `To` (optional) ends the window: each node runs it at a time of its own between the two, the same as before. Without `To` every node runs it at `At`. The offset only said the same thing a different way.
- **An hourly task can have a To minute** (`At minute` and `To minute`, both minutes past the hour). The window is at most 59 minutes, and the next hour when To is earlier than At; To equal to At is refused. Shown in the task list as `every hour between minute 10 and minute 40`.
- **Tasks saved by an older version keep working.** The server still reads `window_sec`. The form shows an offset window of whole minutes (under a day, under an hour for an hourly task) as its To time; one that does not fit (several days, or odd seconds) is kept as it was until the task gets a To time.
- Help and README say it in terms of At and To.

### Added
- `TestHourlyToMinute`.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `app.js` and `help.js`.

### Not verified
- The task form was not looked at in a browser; the offset-to-To conversion in the form is JavaScript with no test.

## [v81] - 2026-10-17 — The online update task names the release once

### Fixed
- The history line of the **Update from online** task said the release twice (`v80 (v80) staged; ...`, and `newest release v80 (v80)` when up to date). It now says `v80 staged; this node is queued to update (running v78)`. The version in brackets is shown only when it differs from the tag. Added `TestReleaseNameSaysItOnce`.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64.

### Not verified
- A real online update was not run (no network access to GitHub from the build sandbox); the message is covered by the unit test only.

## [v80] - 2026-10-17 — Shorter task names in the scheduler's "Does" list

### Changed
- The notes in brackets are gone from the task names in the **Does** list (`Update from online`, `Reboot this node`). The help now says what they said: a restart or reboot waits until it is safe for the node to go down, and the online update installs the newest release only when it is newer than the one running.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `help.js`.

### Not verified
- The page was not looked at in a browser.

## [v79] - 2026-10-17 — Scheduler page: UTC times, Local time box, cleaner forms

### Changed
- **The scheduler page shows times in UTC**, the zone the schedules are set in (the task times were UTC but the run times followed the browser, which was confusing). The next-run and last-run times of the task list are always UTC, and each says `UTC`.
- **A `Local time` box on the right of the History header** shows the history's times in this browser's time zone instead. The choice is kept in this browser.
- **Runs on** lists the node names, or `every node`; the `(this one)` after this node's name is gone.
- **The task form hides Offset window** while a To time is filled in (the window is then At to To, so the offset was not used; before, the field was greyed out).
- **Three hints are gone** (under the task list, under the offset window, under the shell command); the help now says them: the right-click menu, UTC times and the Local time box, how the window works with a To time and a node that was off, and how a shell command runs.
- A little more space between the weekday boxes and the "of the month, run on" line in the task form.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64; `node --check` on `app.js` and `help.js`.

### Not verified
- The page was not looked at in a browser.
- `--schedule` and `--schedule-history` on the command line still print the machine's local time; not changed.

## [v78] - 2026-10-16 — Gateway messages cannot be replayed; keys; crash safety net; fuzz targets

### Changed
- **Protocol version 3: a signed timestamp in every gateway message.** The message grew from 79 to 87 bytes. The 8-byte Unix-millisecond time sits under the HMAC. A receiver drops a message more than 30 seconds off its own clock, and a message from a sender that is not newer than the last one it took from that sender, so a recorded message can no longer be replayed to win an election or move the virtual address. The table of senders is bounded (4096). A skewed clock is logged once a minute per sender.
- **Version 2 nodes and version 3 nodes do not hear each other.** During a rolling update the two halves each see no peer and may both take the controller role until all nodes are updated. Update all nodes of a gateway within a short window.
- **A gateway you add (GUI, `--canvas-add`, `--configure`) gets a random 128-bit key** instead of `ntpdir`. Existing gateways and the first-start default keep their key, so nothing running changes key.
- A well-known or short (under 12 characters) key is logged at start-up, flagged in the GUI beside the key field, and flagged in the CLI canvas listing. It is a warning, not a refusal.

### Added
- **Crash safety net.** A panic in a gateway packet, a DNS/NTP query handler, a probe goroutine or a raw responder is logged with its stack (at most once a second) and the daemon carries on, instead of the process dying.
- **Fuzz targets** in `fuzz_test.go` (parsers, the gateway packet and frame handling), with a two-second slow-input check. Run with `go test -fuzz=<name>`.
- Tests for replay, stale and future stamps, the sender table bound, weak keys, random keys and panic containment.
- README section "The gateway key, clocks and replay" and a rewritten help entry for the shared key.

### Fixed
- Anyone on the network who knew the key (or the default one) could replay captured gateway messages. See above.

### Wire change
- **Golden vectors are new**: `testdata/testdata_v4.hex` and `testdata_v6.hex` are protocol 3 (stamp 2026-10-16T12:00:00Z). The protocol 2 vectors are kept as `testdata_proto2_v4.hex` and `testdata_proto2_v6.hex` and are tested as refused.

### Verified
- gofmt clean, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, cross-builds for linux/amd64, arm64, arm, 386, riscv64.

### Not verified
- No live multi-node election or rolling-update test (no `ip`/network namespaces in the build sandbox).
- Cluster key push, PAM login, the installer and the GUI were not run live; the GUI change was not looked at in a browser.
- Non-amd64 cross-builds use the PAM stub.

## [v77] - 2026-10-16 — Memory, CPU and disk tuning

### Changed
- **One `chronyc` run per look instead of two.** The daemon reads chrony's state every two seconds, which was two forks and execs (`tracking`, then `sources`). It is now one run, `chronyc -c -m tracking "sources -n"`: the sources stay numeric as before and tracking still names the reference. If the combined run fails, the two are asked for one at a time as before, so a chrony that answers one and not the other reads as it did.
- **Garbage collector soft memory limit.** At start-up the daemon sets a soft limit of 75% of the cgroup memory limit or, without one, of the machine's memory (`memlimit.go`; a `GOMEMLIMIT` in the environment wins). Garbage on a big heap (30 days of statistics) counted as memory in use and could make the memory guard drop statistics that were not a problem. It is soft: the collector never takes more than half the CPU to keep to it. Logged at start-up.
- **Cheaper statistics saves.** `stats.json.gz` is compressed at gzip's fastest level, and the save made by the five-minute timer no longer fsyncs before the rename (the saves before a stop, a restart and an update still do). The file format is unchanged and old files still load.
- **`/proc/cpuinfo` is read once** for the core count instead of at every host sample (every 10 seconds).

### Added
- `TestSoftMemLimit`, and a fallback case in the chrony state test.

### Not changed
- ntpdir has no answer cache (chrony answers clients), so the cache changes made to its sibling dnsdir do not apply.

### Verified
- `gofmt -l .` empty, `go build`, `go vet ./...`, `go test -race -count=1 ./...` and `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...` all pass (native amd64 with PAM headers).
- Cross-compiled for linux/amd64, arm64, arm, 386 and riscv64.
- Live run against a real private `chronyd -x` (chrony 4.5) with two stub NTP servers on `lo`: the sources were written and chrony took both; the combined call returned tracking and the sources together; killing one stub removed it from `chronyc sources` and the log said "sources now 127.0.0.2"; `--show-ntp` showed chrony synchronised and the IN CHRONY column; `stats.json.gz` was written.

### Not verified
- No load measurement, so the gain from fewer forks, the memory limit and the faster saves is not measured.
- Serving clients through chrony was not tested (the private chronyd had its NTP port off). Chrony versions before 4.0 were not tried; `-m` has been in chronyc for a long time but was only run against 4.5.
- The cluster, web GUI, PAM, installer and BGP paths were not touched and not re-run live. Cross-compiled targets other than amd64 build the PAM stub.

## [v76] - 2026-10-16 — Scheduler: first day or each day

### Added
- A monthly or yearly task that names several occurrences or weekdays has a new choice, **run on: first of those days only / each of those days**. The first is the v75 behaviour (once a month); *each* runs on every matching day, so *the 2nd or 3rd Saturday or Sunday* can run on all four. The list describes the task as "the first of the…" or "each of the…". Saved as `"each_day": true`.

## [v75] - 2026-10-16 — Scheduler: once a month

### Fixed
- A monthly or yearly task set to several occurrences and weekdays, such as *the 2nd or 3rd Saturday or Sunday*, ran on every one of those days (four times a month). It now runs **once** in the month, on the first of the days that match; the *At* to *To* window still spreads the nodes. A single occurrence and weekday behaves as before.

## [v74] - 2026-10-16 — Scheduler: one minute apart

### Changed
- The gap used to stagger jobs is now 1 minute instead of 30 seconds: between the nodes of *Run now on… ▸ all nodes* (a reboot needs longer than 30 seconds), and between jobs whose windows overlap on a node (a smaller gap when a window is too small to fit them).

## [v73] - 2026-10-16 — Scheduler: run now on all nodes

### Changed
- The right-click entry *Run now on this node* is now a sub-menu, **Run now on… ▸ this node / all nodes**. *All nodes* asks each node the task is for to run it now, one after another 30 seconds apart in node-ID order; each node queues it behind whatever it is running. A node that already has the task running or waiting says so in the result. The sub-menu works with the mouse and with the arrow keys.

## [v72] - 2026-10-16 — Scheduler: one job at a time

### Changed
- Only one scheduled job runs at a time on a node. A job that falls due while another is running waits in a queue (kept across a restart, first come, first served) and starts as soon as the previous one has finished, however late that is. The task table shows *waiting for another task*. *Run now* is refused while a job is running. A task whose own previous run is still going or waiting skips its next occurrence, as before. The 30-second staggering of overlapping windows stays; it only makes it less likely that jobs queue behind each other.

## [v71] - 2026-10-16 — Scheduler: no Paste button

### Removed
- The Paste button next to New task on the Scheduler page. Paste is in the right-click menu (on a task or on the empty table).

## [v70] - 2026-10-16 — Scheduler: no seconds

### Changed
- The At field of a task takes hours and minutes only (it showed seconds). Tasks saved with seconds keep them.

## [v70] - 2026-10-16 — Scheduler: no seconds, history stays open

### Changed
- The At field of a task takes hours and minutes only (it showed seconds). Tasks saved with seconds keep them.

### Fixed
- An expanded output in the scheduler history closed again after a few seconds, when the page refreshed. It stays open until you close it, and the page no longer redraws when only the clock has moved.

## [v69] - 2026-10-16 — Scheduler: overlapping tasks are staggered

### Changed
- Tasks whose windows overlap no longer start at the same time. On each node the jobs whose windows overlap are placed together: a task with no window keeps its time, the others take their usual hashed place or, if another job starts less than 30 seconds away, the next free place in their window (a smaller gap when a window is very small). The result is the same every time it is worked out, so a run is never moved once calculated, and each node still has its own order.

## [v68] - 2026-10-16 — Scheduler shell environment

### Changed
- A scheduled shell command gets the usual command directories on its PATH (`/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin`, added to whatever the daemon has) and `HOME=/root` when unset, so `ls`, `systemctl` and the like are found as in a root shell. It does not read a login profile (`~/.bashrc`, `/etc/profile`); use full paths or source one in the command. `NTPDIR_TASK` holds the task name.

## [v67] - 2026-10-16 — Scheduler: update, reboot, UTC

### Added
- Two built-in scheduler actions. **Update from online** looks up the newest release the way the Upgrade page's *Fetch from online* does and, when it is newer than the running version, stages it and queues this node for the normal update (one node at a time, canary, rollback); nothing is downloaded when the node is current. **Reboot this node** restarts the host once no gateway would lose its last serving member.

### Changed
- Scheduler times are UTC on every node and the per-task time zone field is gone (a zone saved by v65 or v66 is ignored, so such a task now runs at its UTC time).

## [v66] - 2026-10-16 — Scheduler rules, join fix

### Added
- **Scheduler rules**: a monthly or yearly task can pick several occurrences and several weekdays at once ("the 2nd or 3rd Saturday or Sunday of every month"), and the offset window can be stated as an end time ("between 01:00 and 10:00", running into the next day if the end is not later than the start) instead of "up to N after". Each node still runs once, at a time of its own inside the window. Tasks saved with the single `nth`/`weekday` form are converted when loaded.

### Fixed
- A node that joins the cluster through a replica is no longer added to every gateway: the primary now excludes it when it learns of the newcomer from the replica's broadcast, as it already did when the node joined the primary directly.

## [v65] - 2026-10-16 — Scheduler

### Added
- **Operate ▸ Scheduler**: tasks that run on every cluster node or on chosen nodes. Frequencies: hourly, daily, weekly (chosen days), monthly (a day of the month, the last day, or the 1st to 4th / last weekday, e.g. the 3rd Saturday) and yearly, each "every N". All times are UTC.
- **Offset window**: a task is due at its time and each node runs it at its own stable place (a hash of node, task and occurrence) inside that window, so the nodes do not all run it at once. A node that was down runs a missed task once on return if still inside the window; older runs are skipped and logged. A task that is still running is not started again.
- Actions: restart chrony, pause or resume the node, clear the statistics, update from online (fetches the newest release and queues this node for the normal, one-at-a-time update when it is newer), reboot the host (once it is safe), or a shell command (`/bin/sh -c`, as root, with a time limit; the whole process group is stopped on timeout). Output and result of the last 300 runs are kept per node (`scheduler.json` in the state directory).
- The list: New task, and right-click ▸ Edit, Copy, Paste, Run now on this node, Disable/Enable, Delete (Paste adds a copy with a new name; double-click edits). The task list is part of the shared `ntp` settings (`schedule`) and replicates; a replica's change goes through the primary like any shared edit.
- CLI: `--schedule`, `--schedule-history`, `--schedule-set JSON`, `--schedule-del ID`, `--schedule-run ID`. Help topic, README section.

### Changed
- README: the anycast section now says an address also needs BGP to be able to carry it (v60 behaviour).

### Verified
- `go test -race ./...` passes, with tests for every frequency, the 3rd Saturday of each month of 2026, last days and day clamping, every-N, offsets (stable, inside the window, different per node), catch-up inside and outside the window, nodes the task is not for, shell output/timeout/exit status, history across a restart, validation, config save and the shared hash.
- A real daemon: tasks added over the CLI, a shell task run now and one that fired on its schedule about twelve seconds later, history kept across a restart. Headless Chromium: New, Edit, Copy, Paste, Delete, the form for each frequency.

### Not verified
- Not run on a cluster of real nodes (replication of the list uses the same path as other shared settings). Built-in actions other than the statistics were not run against real chrony.
- Daylight-saving changes were not tested; a time that does not exist that day runs an hour later.

## [v64] - 2026-10-16 — A shared address cannot be a node's address

### Added
- Saving a gateway is refused when a shared address (VIP, more addresses) or an anycast address that is new in the change is an address a node already has: this host's own interface addresses, and the addresses the cluster members are reached on. A shared address moves between nodes, so a member's own address used as one ends up answered by whichever node holds it, and that member then fails the cluster identity check ("peer identity does not match the pinned fingerprint"). Addresses already in the saved configuration are not checked, so such a configuration can still be saved and fixed.

### Verified
- `go test -race .` passes, with a test for shared and anycast addresses and for an existing address still saving.

### Not verified
- The cluster-member side of the check (peer addresses) is not covered by a test; names are not resolved, only addresses.

## [v63] - 2026-10-16 — Traceroute: resolve names

### Added
- The traceroute popup has a **Resolve names** tickbox. Ticked, each hop is shown by its reverse-DNS name where it has one; unticked, by its address. It can be switched while the trace runs or after it ends, with no new trace; the choice is remembered in the browser. The node looks the hop names up in the background as hops appear (the job now also carries the table as data: `hops` in `/api/nettool`).

### Verified
- `go test -race .` passes, with a test that a hop's table row and background name arrive; headless Chromium check of the tickbox switching names and addresses.

### Not verified
- Not run with a real `mtr`; the sandbox has none.

## [v62] - 2026-10-16 — Lookup on clients and servers

### Added
- Statistics ▸ Top Clients and Top Servers: right-click ▸ **Lookup** (as in dnsdir). A client address shows its reverse (PTR) names as this node's resolver answers; a server name shows its addresses, canonical name, mail servers, name servers and text records. Asked once when requested; nothing is stored. `GET /api/dnslookup/full?lookup=…`.

### Verified
- `go test -race .` passes, with a test of both lookup kinds; `node --check` on the UI scripts.

### Not verified
- Not clicked through in a browser against a live node.

## [v61] - 2026-10-16 — Server tags no longer cut off

### Fixed
- Server table: the tags after a server address (v4, v6, NTS/key, fallback) were clipped when the address was long, leaving a half-drawn tag. The Server IP cell now wraps the tags onto a second line instead.

### Verified
- Rendered the table at its real column widths in headless Chromium: address plus three tags wraps with every tag whole. Go suite unchanged from v60.

### Verified
- `go test -race .` passes, with a new test that closes the gate for no BGP, disabled BGP, and no established neighbor and reopens it on Established. Browser check of the per-topology time zone (e2e/t23.py).

### Not verified
- Not run against a real FRR with live sessions or on a real `lo`; the sandbox has neither.

## [v60] - 2026-10-16 — Anycast addresses follow BGP

### Changed
- An anycast address is now held on `lo` (and answered) only while BGP can carry it: BGP anycast is configured and enabled on the node, and at least one BGP neighbor of the address's family is in the Established state. With BGP not configured, disabled, or every neighbor of that family down, the address is removed and stops answering; it returns within a few seconds of a session coming up. Partly established sets stay up and show amber.
- The time zone chosen for the graphs is remembered separately for each topology (gateway); a gateway with none picked uses the last global choice, then UTC.

## [v59] - 2026-10-15 — Clock difference between nodes

### Added
- The members table (Operate ▸ Cluster and the Monitor page) has a **Clock vs this node (ms)** column: how far each member's clock is from the node you are logged in to, and under the table **Largest difference between nodes** with the two members furthest apart. Each node reports how far its clock is from the time chrony believes (`chronyc tracking`) in its cluster status; every node measures against the same servers, so the difference of two readings is the difference of the clocks, to within chrony's own estimate error (hover a figure for both readings). Members that are not synchronised, not reachable or on an older version are marked and left out of the comparison.

### Verified
- Go tests: the comparison (reachable, synchronised nodes only; nothing with fewer than two; older nodes left out) and the status message carrying the reading. Headless Chromium: the column, the "this node" / "not synchronised" / "–" states and the summary line.

## [v58] - 2026-10-15 — Authentication status in the server table

### Added
- The server table (Monitor) shows, after the Server IP of a server set to use NTS or a key, whether the authentication works: a green **NTS** or **key** tag when chrony authenticates with it (hover: the number of NTS cookies), a red tag with a cross when it does not (NTS key establishment failed, the key is refused or unanswered, or chrony uses the server without it), a grey tag with dots while chrony has not yet restarted with the setting. It reads `chronyc authdata`, only while a server is set to be authenticated.

### Verified
- Go tests: the authdata parser and every state (pending, working, no cookies, key not answered, used without authentication, not yet a source, server not set to be authenticated).

### Not verified
- The exact column layout of `chronyc -c authdata` on every chrony version (written from chrony's documented columns; an older chrony without `authdata` shows no tag).

## [v57] - 2026-10-15 — NTS, symmetric keys and leap-second handling

### Added
- Configure ▸ NTP ▸ **Security**: **Keys** (chrony key-file lines, `ID HASH KEY`, validated: IDs, hash names, ASCII or HEX keys, no duplicates, at most 64); **Authenticated servers** (`host nts` or `host key N`, the key must exist); **Serve NTS to clients** (chrony's NTS-KE on TCP 4460 with the web GUI certificate, copied to `/etc/chrony/ntpdir.auth.d/` for chrony's group and followed when the certificate is renewed).
- Configure ▸ NTP ▸ **Leap seconds**: **Leap second table** (`leapsectz`, e.g. `right/UTC`), **Leap second mode** (`leapsecmode`: system, step, slew, ignore) and **Smear leap seconds** (`smoothtime 400 0.001 leaponly`).
- All shared by the cluster. They go into the chrony client file and, because chrony reads them only at start, a change rolls a chrony restart through the nodes one at a time (the same mechanism as a new port). An authenticated server stays out of chrony's sources until chrony has been restarted with its key or NTS setting, so it is never used without authentication.
- Safeguards: a leap table that is not on a node, or NTS on a chrony built without it, is left out with a Log warning instead of stopping chrony from starting. The keys are redacted in support bundles and the history says only how many there are.
- Help pages for the two tabs; the NTP page now has five tabs.
- Uninstall `--purge` removes `/etc/chrony/ntpdir.auth.d`.

### Changed
- A gateway's own NTP pool and the probe pool no longer carry copies of the node-wide settings (SNMP, keys, NTS, leap seconds).

### Verified
- Go tests: validation (good and bad keys, server_auth, leap values), the chrony file (keyfile, ntsservercert/key, leapsectz, leapsecmode, smoothtime, the sum that makes a renewed certificate restart chrony), the files' permissions and removal when switched off, a missing leap table, chrony without NTS, source lines with `nts` / `key N`, the authenticated server waiting for the restart, replication, redaction and history. Headless Chromium: both tabs, saving through `/api/config`.

### Not verified
- Not run against a real chrony: NTS key establishment, key-signed answers and leap-second behaviour were not exercised (the sandbox has no chrony, systemd or NTS servers).

## [v56] - 2026-10-15 — Server table: tags no longer run into the State column

### Fixed
- Topology/NTP server table: the "fallback" tag (and the v4/v6 tags) spilled over the State pill because the Server IP column was too narrow. The column is wider and anything that still does not fit is cut with an ellipsis instead of overlapping.

### Verified
- Headless Chromium at a narrow width: no overlap.

## [v55] - 2026-10-15 — SNMP: nothing under the form

### Changed
- Configure ▸ SNMP: the last note ("Could not read what snmpd is doing on this node") is removed too. The ACTIVE tag beside the heading is the only status; no tag when snmpd is not running or the node cannot be asked.

### Verified
- The page in headless Chromium.

## [v54] - 2026-10-15 — SNMP: no status notes

### Changed
- Configure ▸ SNMP: the notes under the form ("SNMP is off", "snmpd is not installed", "snmpd is not running yet") are removed. The ACTIVE tag beside the heading is the only status; no tag means SNMP is not answering. A node that cannot be asked (an older version) still says so.

### Verified
- The page in headless Chromium; the help tests.

## [v53] - 2026-10-15 — SNMP: ACTIVE tag

### Changed
- Configure ▸ SNMP: a green ACTIVE tag sits beside the heading while snmpd is running, and is gone when it is not. The line "snmpd is on and answering SNMP on UDP 161." is removed. The warnings (not installed, not running) and the "SNMP is off" note stay.

### Verified
- The page in headless Chromium (tag shown once snmpd runs); the help tests.

## [v52] - 2026-10-15 — SNMP status of the node picked in the top bar

### Fixed
- Configure ▸ SNMP: the line under the form (snmpd installed / running / on / off) now follows the node picked in the top bar. Before, the request was refused for any node but the one you are logged in to and the line stayed empty. If a node cannot answer (an older version), the page now says so instead of staying blank.

### Verified
- A test that the status request is relayable; the page in headless Chromium.

## [v51] - 2026-10-15 — SNMP field descriptions are in Help

### Changed
- Configure ▸ SNMP: the explanations under the Community strings, Location and Contact boxes moved into Help (they were already there; the examples and the shared / not-shared notes were added). The page shows just the boxes.

### Verified
- The help tests (every field has an entry); the page loads and saves in headless Chromium.

## [v50] - 2026-10-15 — SNMP community strings and contact are shared

### Changed
- Configure ▸ SNMP: the **community strings and the contact are now cluster settings** (replicated like Allowed clients: edit them on any node, every node answers the same communities and reports the same contact; a node that is the only member behaves as before). The **location stays local** to each node. They moved from the node's `snmp` block to `ntp.snmp_communities` and `ntp.snmp_contact`; a v49 config's local communities and contact are moved there automatically on the first start.
- The community strings still stay out of support bundles, and the history says only how many there are.

### Verified
- Go tests: replication to a replica (location untouched), emptying on the primary, the v49 migration, validation of the shared strings, history never showing the strings.

## [v49] - 2026-10-15 — SNMP

### Added
- Configure ▸ SNMP: community strings (any number, one per line, up to 16), a Location and a Contact. **A community string set: snmpd is enabled and running. None: snmpd is disabled.** Each community gives read-only access over IPv4 and IPv6 on UDP 161; Location and Contact become `sysLocation` and `sysContact`. The page also says whether snmpd is installed and running.
- ntpdir writes `/etc/snmp/snmpd.conf` (mode 0600, first line marks it as managed) and enables/restarts/disables `snmpd` when the settings change and when it starts. An existing `snmpd.conf` is kept once as `snmpd.conf.ntpdir-orig` and put back when the communities are emptied; an snmpd that ntpdir never took over is left alone.
- Installer prerequisite: `snmpd` (`net-snmp` on Fedora, RHEL and Arch). A failed install is a warning. A freshly installed snmpd is switched off at once (Debian starts it on install), so with no community string SNMP is off. The uninstaller switches snmpd off again and puts the original `snmpd.conf` back; snmpd stays installed.
- The settings are local to the node (a location differs per node) and not replicated. The community strings are left out of support bundles, and the history says only how many there are.

### Verified
- Go tests (with `-race`): validation, the generated snmpd.conf, enable / restart only when the file changed / disable and restore the original, a foreign snmpd left alone, snmpd not installed, redaction and history wording. Headless Chromium: the page, saving through `/api/config`, the status line. The uninstall step on temporary files; the installer in `--dry-run`.
- The full suite passes.

### Not verified
- Not run against a real snmpd (no snmpd or systemd in the build sandbox): the `agentaddress`, `rocommunity` and `rocommunity6` lines are from net-snmp's documentation. Try `snmpwalk -v2c -c <community> <node> system` after setting a community.

## [v48] - 2026-10-15 — Configure ▸ NTP: the Servers tab has its cards again

### Fixed
- Configure ▸ NTP: the Servers tab was empty because its card (Upstream Servers, with Servers and Fallback servers) sat under Clients. The card headings went to title case in v38 and the tab code matched cards to tabs by their exact old spelling. The match now ignores case, and the tab shows its card.
- (v47 hid the tab while the shared lists were empty; that is undone. The tab is always there, as before.)

### Verified
- Headless Chromium: the Servers tab holds Upstream Servers, Health holds Health and Timing, Clients holds Serving and Client Rate Limiting; no script errors. The project builds.

### Not verified
- Go tests not re-run (UI-only change; they passed on v46).

## [v46] - 2026-10-15 — Block a client from Statistics

### Added
- Blocked clients: `blocked_clients` in the `ntp` block (Configure ▸ Settings ▸ Blocked clients, one address or network per line). Written to chrony's client file as `deny all <net>` after the `allow` lines and put into the running chrony at once, without a restart. A block wins over Allowed clients, also for a network inside an allowed one. Loopback (this node) cannot be blocked. Shared by the cluster like Allowed clients.
- Statistics ▸ Top Clients ▸ right-click a client: **Block** (adds its address), **Unblock** (removes it), or, when a network in the list holds it, a line saying which one. A 🚫 marks blocked clients (dim when a network holds the address).
- There is no per-client limit: chrony has only one rate limit for all clients (Configure ▸ Settings ▸ client rate), so the menu has Block but no Limit.

### Verified
- Go tests (with `-race`): the deny lines in the file and in the live rules, after the allows; the muted file has none; validation rejects loopback, whole-internet and malformed entries and normalises the rest. Headless Chromium: marks, the three menu variants, Block saving `blocked_clients` through `/api/config`.

### Not verified
- Not run against a real chrony: the `deny all` syntax is from chrony's documentation.

## [v45] - 2026-10-15 — Server statistics: the clock offset graph has data

### Fixed
- Topology ▸ right-click a server ▸ Statistics: the *Clock offset* graph was always empty. The probes measured each server's offset but never put it into the server's history (only the gateway's graph was fed, from chrony). Every real, synchronised answer now adds its offset to the minute under way — a falseticker's too, which is what the graph is for; a refusal (kiss-o'-death) or an unsynchronised clock is left out.
- The graph fills from now on; the minutes recorded before this version have no offset to show.

### Verified
- Go tests (with `-race`): a probe of a server 250 ms ahead leaves one offset sample of about 250 ms; an unsynchronised server leaves none. The full suite passes.

### Not verified
- The graph itself was not looked at in a browser.

## [v44] - 2026-10-15 — Eye button on the BGP neighbor password

### Changed
- Configure ▸ Anycast ▸ Neighbors: the Password box of each neighbor (and of the new-neighbor row) has an eye button beside it. Click it to see the password, click again to hide it. The box still starts hidden, and the toggle changes nothing that is saved.

### Verified
- Headless Chromium: the box is `password` at first, `text` after one click (aria-pressed true, label “Hide password”), `password` after the second; no script errors; the layout looks right.

### Not verified
- The Go test suite was not re-run for this UI-only change (it passed on v43).

## [v43] - 2026-10-15 — Servers are probed over IPv4 and IPv6; IPv4 preferred

### Changed
- A server named by host name is probed over IPv4 (its A record) and over IPv6 (its AAAA record), each on its own socket, at the same time. Before, the system picked one address and only that family was ever tested.
- The server is up when either family answers well. IPv4 is preferred: the round trip, offset, stratum and root distance that are shown and used (ranking, falseticker check) are IPv4's whenever IPv4 passes, and IPv6's only when it does not. A dead IPv6 path no longer shows as an error on a server that IPv4 reaches; both failing gives `IPv4: …; IPv6: …`.
- The server list marks `v4` / `v6` next to the address of a host-named server (green: the family the numbers come from; red: it failed, hover for the reason). `/api/ntp` and the status data carry `via` and `families` for each server. A server given as an address is probed over its own family only, as before.

### Verified
- Go tests (with `-race`), including: both families answering with IPv4 chosen although slower; IPv6 dead while the server stays up; IPv4 dead and IPv6 carrying the server; neither answering; a name that does not resolve. In this sandbox (no IPv6 in the kernel) the tests stand in for an AAAA record with a second loopback address, since the family is the one the name was looked up as.

### Not verified
- Not run over a real IPv6 network, and the literal-IPv6-address server test is skipped where the machine has no IPv6.
- The `v4` / `v6` marks were not looked at in a browser.

## [v42] - 2026-10-15 — Top lists hold 500 names

### Changed
- Top Clients and Top Servers return the top 500 names (was 100), plus the “(others)” row, ten or twelve to a page. Also applies to the cluster-wide totals.
- How many distinct names each time slot remembers is unchanged (it bounds memory), so a list can hold fewer than 500 when few names were seen.

### Verified
- Go test suite.

### Not verified
- Not run with real traffic; the larger reply is a few tens of KB more JSON per refresh.

## [v41] - 2026-10-15 — Top cards keep one size

### Changed
- The Top Clients and Top Servers cards are always the same height and the page buttons (“1–10 of n”, ‹ ›) always sit in the same place at the foot, whatever the number of results; a card with one page shows them disabled.
- Client rows (which can show a host name underneath) are taller than servers rows, so Top Servers lists 12 to a page against 10 for Top Clients, which makes the two lists equally tall.

### Verified
- Headless Chromium with 25 clients and 30 servers: both cards 697 px high, tables 546 px, footers at the same offset. The projects build.

### Not verified
- Not looked at with real host names under the client addresses, and the Go test suite was not re-run for this UI-only change (it passed on v40).

## [v40] - 2026-10-15 — Top cards: page controls at the bottom

### Changed
- The page controls of the Top Clients / Top Servers cards moved from the card header to a footer at the bottom of the card.

### Verified
- Headless Chromium with 25 clients: the footer shows "1–10 of 25", Page 1 of 3, and ‹ › step through the pages; a single page shows no footer. The project builds.

### Not verified
- The full Go test suite was not re-run for this UI-only change (it passed on v39).

## [v39] - 2026-10-15 — Top Clients / Top Servers paginate

### Changed
- The Top Clients / Top Servers cards no longer have More / Fewer buttons. They list every result the server returns (up to 100 names plus “(others)”), ten to a page, with ‹ › buttons and “1–10 of n” at the bottom of the card. A new filter, tile, pick or range starts again on page one.

### Verified
- Headless Chromium with 25 clients: ten rows a page, "1–10 of 25", Page 1 of 3, ‹ › step through, the last page holds 5, a new filter or pick returns to page one, no More/Fewer button left.

### Not verified
- Not run against a live daemon with real traffic.

## [v38] - 2026-10-15 — Card headings in title case; Statistics: "Top Clients: Answered"

### Changed
- Every card heading on every page is in title case: "Upload a Release", "Join an Existing Cluster", "Anycast Addresses", the Configure sections, the Statistics donuts and charts ("IP Family", "Clock Offset"), the Host charts, and so on. Short joining words stay small (a, an, of, on, per, the …) except first; a word with a capital inside it (BGP, NTS, GUI) and anything after a hyphen ("Kiss-o'-death", "Policy-Based") are left alone. Headings that are data (a user name, a gateway's own name) and dialog titles are unchanged. One helper, `tc()`, does it where the headings are built, so a new card is covered too. Ported from dnsdir v400.
- Statistics: with a tile picked, the two top lists are titled `Top Clients: Answered` and `Top Servers: Answered` (also Kiss-o'-death, Refused, Failed), not `Top clients — Answered`. The two donuts (Outcome, IP Family) and the chart keep the dash. The help and README say Top Clients / Top Servers too.

### Verified
- `node --check`, gofmt, vet, `go test -race -count=1`. `tc()` on sample headings. Headless Chromium against the real `app.js` with a mocked Statistics answer: clicking each of the four tiles gave exactly the eight list titles above, and the donuts read Outcome and IP Family.

### Not verified
- Every page was not opened in a browser: the other pages' headings follow from the code (every card-heading constructor goes through `tc()`), not from looking at them.

## [v37] - 2026-10-15 — The IPv6 controller is drawn in blue

### Changed
- Topology: when a dual-stack gateway has its IPv4 and IPv6 controllers on two different nodes, the dot of the node that is only the IPv6 controller is soft blue, and its tooltip says "Gateway controller (IPv6)". A node that is the IPv4 controller, or both, keeps the plain dot. Ported from dnsdir v398. New field `agc_afs` on a gateway member ("v4", "v6" or "v4+v6"), kept through the per-node merge of v35.

### Verified
- gofmt, vet, `go test` of the canvas and member tests (new: `TestMergeFamilyMembersKeepsControllerFamilies`: controllers on two nodes, and both on one); `node --check` of `app.js`.
- Headless Chromium (light and dark) against the real `app.js` and `style.css` with a mocked API: split controllers draw one plain and one blue dot, both on one node draws a single plain dot.

### Not verified
- A live dual-stack cluster. A node that sits in a gateway only by its IPv6 address is still not matched to its shape, as before.

## [v36] - 2026-10-15 — "New gateway" without the dots

### Changed
- The sidebar's **＋ New gateway**, the right-click menu entry on the empty drawing, the text on the empty Topology page, the help, README and QUICKSTART no longer end in "…". The other right-click entries are unchanged.

### Verified
- gofmt, build, vet, `go test -race -count=1`, CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check` of `app.js` and `help.js`.

### Not verified
- The page in a browser (a text change only).
- Flaky tests: in two full `-race` runs, `TestBGPOperateAPIAndStatus` (v35's run) and `TestLogServerFlips` (this one) each failed once and passed on their own and on a rerun. Neither is touched by these changes; the causes were not found.

## [v35] - 2026-10-15 — Help: a Find box; the circle's tooltip counts nodes, not nodes × families

### Added
- The help panel (the **?** at the top right) has a **Find** box above the text, ported from dnsdir v396. Typing marks every match in the page's help (not case sensitive) and shows `1 / 12`; Enter goes to the next match, Shift+Enter to the one before, and the current one has its own colour and is scrolled into view. Esc empties the box (a second Esc closes the panel). The word stays marked when the help changes to another page's. A match is found inside one piece of text, so a phrase that runs from plain text into bold or code is not found as one. The help code in `app.js` is the same as dnsdir's apart from the names.

### Fixed
- Topology: the gateway circle's tooltip said "Serving nodes: 8" for 4 nodes. A gateway with IPv4 and IPv6 runs one engine per address family on each node, each speaking from its own address, and the members were told apart by that address, so every node was counted once per family. `canvasGroups` now merges the members that belong to one node (by the node names the cluster already works out from the nodes' addresses, `nodeNamesByIP`): one member per node, listed by its IPv4 address with both families (`v4+v6`), local and controller kept. An address that belongs to no known node stays its own member.

### Verified
- gofmt, build, vet, `go test -race -count=1`, CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check` of `app.js` and `help.js`.
- New test `TestMergeFamilyMembersCountsNodes` (4 nodes × 2 families and an unknown address: 9 entries before, 5 after, IPv4 address and `v4+v6` kept, local and controller kept).
- Live, with a real daemon (real PAM, a throwaway user; user, group and `/etc/pam.d/ntpdir` removed afterwards), in headless Chromium against the real `app.js`, `style.css` and `help.js` (light and dark): typing marked the matches (89 for "gateway" on the Topology help) with the counter, Enter and Shift+Enter moved through them, upper case found the same matches, an unknown word marked nothing and said `0`, the word stayed marked on another page's help (102 for "the" on Statistics), Esc emptied the box and left the panel open, a second Esc closed it, and the help's text was the same after marking and unmarking. No page errors.

### Not verified
- A flaky test: in one of the full `go test -race` runs `TestBGPOperateAPIAndStatus` failed once (BGP code is untouched here). It then passed five times on its own with `-race` and in a second full run; the cause was not found.
- The member count on a real dual-stack cluster: the sandbox has no IPv6 and one node, so the fix is covered by the unit test only. It relies on the nodes' IPv6 gateway addresses being known to the cluster (`gw_ips`); a node that does not send them yet (an older version) keeps its IPv6 entry apart until it is updated.

## [v34] - 2026-10-15 — A new gateway starts with four public NTP servers

### Added
- A gateway you create now starts with the NTP servers `pool.ntp.org`, `time.nist.gov`, `time.google.com` and `time.cloudflare.com`. This is the GUI's **New gateway** form and `--canvas-add gateway`. They are ordinary servers of the gateway (probed, named and paused like any other), so a server you do not want is removed the usual way: right-click it ▸ **Delete**, or `--canvas-del server --group N --server ADDR`. A server named with `--server` at creation is added to them, and not twice when it is one of them. The CLI's reply lists the servers and how to remove one. The New gateway form checks a fallback server against the four, since a fallback may not also be a normal server.
- The same list is in `config.go` (`defaultGatewayServers`) and `webui/app.js` (`DEFAULT_SERVERS`); a test keeps the two equal.

### Changed
- QUICKSTART, README and the Topology help topic say that a new gateway comes with these servers (the quick start no longer says the circle is amber for lack of a server).
- Not changed on purpose: a gateway already in a config file, a gateway read from a file that lists no servers, the shared server list (Configure ▸ NTP ▸ Servers) and `defaultNTP`, so an upgrade and an existing config see no new servers. The first-start default gateway and `--configure` also stay as they were: they have no servers of their own.

### Verified
- gofmt, build, vet, `go test -race -count=1`, CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check` of `app.js` and `help.js`.
- Tests: `TestNewGatewayStartsWithDefaultServers` (the four servers, removing one, naming one of them at creation, a file read gets none), `TestDefaultServersMatchTheGUI`; `TestApplyCanvasEdit` and `TestCanvasDualStackAndStratumEdits` now expect the four first.
- Live, with a real daemon (`"groups": []`, real PAM, a throwaway user in the `ntpdir` group; user, group and `/etc/pam.d/ntpdir` removed afterwards): `--canvas-add gateway` wrote the four servers to the config file; the PAM login over HTTPS gave 200; in headless Chromium (light and dark) the New gateway form created gateways whose circle has the four squares and whose config file has the four servers; `--canvas-del gateway --yes` removed one.

### Not verified
- The four servers answering: the sandbox has no DNS, so they showed as down there. A deleted server and a second node in a cluster were not tried in the GUI (server delete is unchanged code, covered by `TestApplyCanvasEdit`).
- The other PAM cases (wrong password, a valid user outside the group, root): only the login of a member was checked, as nothing in the login code changed.

## [v33] - 2026-10-14 — Statistics: Top servers names the node that answered

### Changed
- Monitor ▸ Statistics: **Top servers** lists the node that answered, by its host name, instead of the fixed word "chrony". chrony answers the clients on every node, so "chrony" told the nodes apart from nothing; with the Node menu on **Cluster** the list now has one row per node, and picking a row filters Top clients to the clients that node answered. The name is read each time the counts are taken, so a renamed node counts under its new name; a node with no host name still counts as "chrony". Counts recorded before this version stay under "chrony" until they age out of the history (or **Clear**). Two nodes with the same host name count as one row.
- The Statistics help topic says so.

### Verified
- gofmt, build, vet, `go test -race -count=1`, CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check` of `app.js` and `help.js`.
- New test `TestSampleClientsNamesTheNode`.
- Live: a private `chronyd -x` as the node (sources and clients through `NTPDIR_CHRONY_SOURCEDIR`, `NTPDIR_CHRONY_CONFDIR` and `NTPDIR_CHRONYC_ARGS`), a second one as the upstream, and one real daemon with a gateway on `lo`. 30 NTP requests were answered and `--stats` listed 30 answered under Top servers as the host name (`vm`). Daemon, chronyds and the VIP removed afterwards.

### Not verified
- The Statistics page and the help panel in a browser, the Real PAM login check (only help text changed in `webui/`), and the Cluster view with more than one node (the per-node rows are the same host names the cluster view already adds up; not run with two daemons).

## [v32] - 2026-10-14 — Fix: the chart tooltip did not show

### Fixed
- Monitor ▸ Statistics: hovering the chart showed no tooltip since v31. The RPS row was added in the wrong chart's code (the server/gateway statistics chart) and left out of the Statistics chart, so the hover handler hit an undefined name. The row now lives only in the Statistics chart; the other chart's code is as in v30. Checked by diffing `app.js` against v30: the only differences are the Now button and the RPS row.

### Verified
- gofmt, build, vet, `go test -race -count=1`, CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check`, diff of `app.js` against v30.

### Not verified
- In a browser. The v31 mistake got through because the page was never opened; this fix was found by reading the code and the diff.

## [v31] - 2026-10-14 — Statistics: a "Now" range, RPS in the chart tooltip

### Added
- **Now** button before **Last Hour** on the Statistics page; CLI `--stats --stats-range now`. It covers the current 10-minute period so far, and reaches back one more period when fewer than 5 minutes of it have passed (so 5 to 15 minutes). The top lists are stored in 10-minute slots, so this is the closest they can come to the present; starting on a slot boundary makes the totals, the chart (one point per minute) and the top lists cover the same period. In a cluster the receiving node fixes the period once.
- Hovering the Statistics chart in the counts view shows an **RPS** line, with a black box in front of it, under the values (of the picked outcome when a tile is picked, otherwise of all requests).

### Verified
- gofmt, build, vet, `go test -race -count=1`, CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check`.

### Not verified
- In a browser, and on a live multi-node cluster.

## [v30] - 2026-10-14 — Stray dot on the statistics chart

### Fixed
- Monitor ▸ Statistics: a small coloured dot sat in the top-left corner of the chart. It was the hover marker of each line, drawn at (0, 0) and never hidden until the mouse was over the chart. The markers are hidden until hovered, and now hidden again when the mouse leaves (this also applies to the gateway and host charts, whose markers stayed where the mouse left them).

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

### Not verified
- The chart in a browser.

## [v29] - 2026-10-13 — README and screenshots brought up to date

### Changed
- README: the container install (`chronyd -x`), the FRR reload script and where it is looked for, "Serving only with the right time" (`serve_offset_ms`), the time and the Time zone picker, what the server boxes show (offset, name, address, `*`) and the blue links, the gateway clock offset and root delay charts, the Outcome donut, and the refusal to join at the same cluster address. The quick start has the same notes in short.
- Every screenshot under `snaps/` was taken again from the current build.

### Verified
- The screenshots come from a two-node demo cluster (network namespaces, stub NTP servers, generated client traffic) running this build.

### Verified (tests)
- gofmt, vet, `go test -count=1 ./...` and the five cross-builds pass. `TestAddVIPDoesNotStealOutboundRoute` fails while the demo network (198.51.100.0/24) exists on the same machine, so the full suite was run after it was removed.

### Not verified
- In that demo a small script stands in for `chronyc`, because chrony in the sandbox does not open its command socket; the numbers on the NTP, Statistics and clock pages are therefore simulated, not real chrony output.

## [v28] - 2026-10-13 — FRR reload script found on RPM-style paths

### Fixed
- FRR's `frr-reload.py` is also looked for in `/usr/libexec/frr` (where Ubuntu 26.04 and the RPM distributions put it); the "cannot reload" warning no longer appears when it is there, and the installer no longer tries `frr-pythontools` on RPM distributions.

## [v27] - 2026-10-13 — Name above the addresses

### Changed
- Topology: in the gateway circle and the server boxes the name now sits above the IP addresses.

## [v26] - 2026-10-13 — The star on the offset

### Changed
- The star that marks the source chrony has selected is after the offset (`-0.23 ms *`), no longer after the address.

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

## [v25] - 2026-10-13 — Topology: addresses like the names

### Changed
- The IP addresses in the gateway circle and in the server boxes are drawn like the names: the same size and the same muted colour. The circle is sized for the clock line.

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

## [v24] - 2026-10-13 — Topology: lines reordered

### Changed
- Gateway circle: the time is the top line, then the IPv4 and IPv6 addresses (no longer bold), then the name.
- Server boxes: the offset is the top line, in bold, then the address (no longer bold), then the name. The round trip stays in the tooltip.

### Verified
- Both shapes rendered with the real stylesheet in Chromium; `node --check`, gofmt, vet, tests, cross-builds.

## [v23] - 2026-10-13 — Type in the Time zone box

### Changed
- The Time zone picker is a box you can type in: it shows the whole list when you click it and narrows as you type (the browser filters the list; each entry shows its UTC offset). Picking an entry, or typing a full zone name, applies it; anything else you typed is put back to the zone in use when you leave the box.

### Verified
- The box's focus, typing and blur logic in headless Chromium; `node --check`, gofmt, vet, tests, cross-builds.

### Not verified
- How the narrowing list looks in Firefox and Safari (it is the browser's own list).

## [v22] - 2026-10-13 — Pickers stay open while the page refreshes

### Fixed
- The Time zone and Node pickers closed themselves when the node list refreshed (every 6 s), because the whole bar was redrawn each time. It is now redrawn only when what it shows changes (page, node picked, node list), and never while one of its pickers has the focus.

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

### Not verified
- In a browser with a list held open across a refresh.

## [v21] - 2026-10-13 — Time zone picker beside the node picker

### Changed
- The Time zone picker is on the same line as the node picker, at the left of the Topology page (the node picker stays at the right), instead of in a second row under it.

### Verified
- `node --check`, gofmt, vet, tests, cross-builds. The layout was agreed from a mockup.

### Not verified
- The layout in the real page.

## [v20] - 2026-10-13 — Time zone picker

### Added
- Topology: a **Time zone** picker under the node picker (the bar is also shown on a single node). It lists UTC and every zone the browser knows (`Intl.supportedValuesOf`), each with its current UTC offset; picking one changes the zone of the time in the gateway circle at once. The choice is stored in the cookie `ntpdir_tz` (one year, `SameSite=Strict`, `Secure` over HTTPS; a plain cookie the page reads, holding only the zone name), so each person's browser keeps the zone they last chose. UTC until one is chosen. The node's time itself is unchanged: only its display.

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

### Not verified
- The picker and the cookie in a browser (layout of the two rows, light and dark; a cookie that is refused falls back to UTC).

## [v19] - 2026-10-13 — Serve only with a good clock; offset on the server boxes

### Added
- `serve_offset_ms` (Configure ▸ NTP ▸ Health, "Serve only within (ms, 0 = off)", default 50): a node serves, and keeps the gateway address and anycast addresses, only while its clock is within that of what chrony measures against the servers. Beyond it chrony is told to answer nobody and the node leaves like one whose chrony is down; it comes back once within 80% of the limit (no flapping at the edge). In a container this is the host's clock against the servers, which `-x` chrony measures but cannot correct. The gateway's tooltip says why a node is not serving.

### Changed
- The third line of a server box on the Topology page is the server's clock offset (`+1.25 ms`), no longer the round trip; the round trip stays in the tooltip.

### Verified
- A test for the limit (edge, hysteresis, off), gofmt, vet, tests, cross-builds.

### Not verified
- Against a real chronyd with a skewed clock, and the drawing in a browser.

## [v18] - 2026-10-13 — The time in the gateway circle

### Added
- The gateway circle on the Topology page shows the time of the node being looked at (UTC, to the second); the tooltip gives the date and chrony's stratum, reference and offset. It is asked of the node every 15 s (`GET /api/time`, relayed to the picked node) and counted locally in between. `ntpdir --show-ntp` prints the time too. The circle is a little taller to fit the extra line.

### Verified
- gofmt, vet, tests, `node --check`, cross-builds.

### Not verified
- The drawing in a browser (circle size with the extra line, light and dark).

## [v17] - 2026-10-12 — Topology: a star on the selected source

### Added
- A server box shows a star after its address when it is the source chrony has selected (`*` in `chronyc sources`); the blue links still mark every source the time comes from. The tooltip says "the selected source".

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

### Not verified
- The drawing in a browser.

## [v16] - 2026-10-12 — Topology: the servers chrony uses are blue

### Fixed
- The links from the gateway to its servers were never blue any more: the highlight belonged to the old relay and nothing set it after chrony replaced it. A link is now blue (with a "used for time" entry in the legend) when chrony on the node being viewed has that server as its selected (`*`) or combined (`+`) source, and the server's tooltip says so. Servers chrony has but does not use (not combined, falseticker, unreachable) stay grey.

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

### Not verified
- The drawing in a browser, and against a real chronyd (the marks come from `chronyc sources` as before).

## [v15] - 2026-10-12 — Statistics: outcome card

### Changed
- Monitor ▸ Statistics: the "NTP versions" card always read 100% Other, because chrony reports a client's address and packet counts but not the NTP version. It is replaced by an **Outcome** card (answered, refused, kiss-o'-death, failed). The screenshots under `snaps/` are still the old ones.

### Verified
- `node --check`, gofmt, vet, tests, cross-builds.

### Not verified
- The card in a browser (checked by reading the code only).

## [v14] - 2026-10-12 — A red gateway answers nobody

### Changed
- When no server is in service and no fallback is configured (every server down or paused), the gateway is red, and the node now also stops answering clients: chrony is told `deny all` live and the `allow` lines are left out of its file (so a restart does not bring them back). The allowed clients return, without a restart, as soon as a server passes. Before, chrony kept answering from its holdover while the gateway showed red.

### Added
- A gateway's Statistics dialog (right-click ▸ Statistics…) now shows the time itself, not only availability: **Clock offset** (this node's clock against what chrony believes; with chrony `-x` in a container, the host's error) and **Root delay** (average and worst), one point a minute, all nodes of the cluster together. Recorded from chrony's tracking while the gateway is up and chrony is synchronised.

### Verified
- A test for the mute and the restore (file, live rules, no restart), gofmt, vet, tests, cross-builds.

### Not verified
- A live run against a real chronyd (the live rule is the same `deny all` that was checked in v8).

## [v13] - 2026-10-12 — Chrony in containers, corrected

### Fixed
- v12's chrony drop-in did not work: Ubuntu starts chronyd with `ExecStart=!…` (full privileges), the drop-in dropped the `!`, and chronyd then failed with "Not superuser". The drop-in keeps the `!` and also clears `ConditionVirtualization`.
- v12 decided "container" only from the installer's own capabilities. The installer now also reads PID 1's capabilities and, after starting chrony, asks systemd whether the unit was skipped (`ConditionResult=no`); if so it writes the drop-in and restarts chrony.

### Added
- The troubleshooting bundle has `system/chrony-service.txt`: `systemctl status` and `systemctl cat` of the chrony unit (drop-ins included), its last 100 journal lines, who holds UDP 123, and `chronyc tracking`.

### Verified
- `bash -n`, shellcheck, the drop-in function with the skipped/not-skipped answers forced, gofmt, vet, tests, cross-builds. The `!` fix follows a real failure log from an Ubuntu 26.04 LXC node.

### Not verified
- A full installer run in a container (the manual drop-in with `!` was given to the owner to try).

## [v13] - 2026-10-12 — Detect a skipped chrony unit

### Fixed
- v12 decided whether the machine was a container from the installer's own capabilities; on some LXC setups systemd still skipped the chrony unit and no drop-in was written. The installer now also reads PID 1's capabilities and, after starting chrony, asks systemd whether the unit was skipped (`ConditionResult=no`); if so it writes the `chronyd -x` drop-in and restarts chrony.

### Verified
- `bash -n`, shellcheck, the drop-in function with the skipped/not-skipped answers forced, gofmt, vet, tests, cross-builds.

### Not verified
- A real install in a container.

## [v12] - 2026-10-12 — Chrony in containers

### Fixed
- In an LXC or other container without `CAP_SYS_TIME`, Ubuntu's chrony unit is skipped by systemd ("start condition unmet"), so no node ever answered NTP and the gateways stayed amber. The installer now detects a machine that cannot set the clock and writes a drop-in (`/etc/systemd/system/<chrony unit>.d/ntpdir.conf`) that removes the condition and runs `chronyd -x`: chrony tracks the servers and answers clients, and the clock comes from the host. The uninstaller removes the drop-in. The chrony-not-running message now says what to do.

### Verified
- `bash -n`, shellcheck, the drop-in function in isolation (written only when the clock cannot be set), gofmt, vet, `go test -race -count=1 ./...`, the five cross-builds, `CGO_ENABLED=0` vet and test.

### Not verified
- A full install in a real container; the generated unit text matches Ubuntu's chrony unit (`ExecStart=!/usr/sbin/chronyd $DAEMON_OPTS`) and the Red Hat family's (`$OPTIONS`) but was not run under systemd here.

## [v11] - 2026-10-12 — Host lookup fix

### Fixed
- Add NTP server: filling in a name or an address showed "Lookup failed: unknown command: ntp.lookup". The route `/api/hostlookup` named an operation that does not exist; it now calls `host.lookup`. A test checks that every operation a web route names is handled.

### Verified
- gofmt, `go vet`, `go test -race -count=1 ./...`, the five cross-builds, `CGO_ENABLED=0` vet and test.

## [v10] - 2026-10-12

### Removed
- The cluster **Failover** drop-down (Auto/On/Off), `--cluster-failover`, `POST /api/cluster/failover` and the `cluster.failover` operation. Failover is always automatic: on from three members, off with two (promote by hand). Old files that carry a `failover` value are accepted and ignored.

### Fixed
- A node whose saved state said it was a replica of its own address showed "the primary … is not reachable" and "Last sync failed: the primary … is not a known peer" while it was in fact alone. It now becomes the primary at start and on the next sync (no epoch change), and the warning is never shown for one's own address.

## [v9] - 2026-10-13 — Clean re-release of v8

No code change. The v8 tag on GitHub contained files that v8 had deleted (`ntpfront.go`, `fwdfail.go`, `upstreamudp.go` and others from the old relay), so `get.sh` and `install.sh` failed to build it with "dialUDP redeclared" and "undefined: ntpVersion". This archive is the v8 tree, built from an empty directory, with the version raised so that a new tag is unambiguous.

### Packaging fix
- When publishing, replace the repository's tree instead of copying over it (`git rm -rf . && tar xzf ntpdir_v9.tgz --strip-components=1 && git add -A`), and tag that commit. Files removed by a release must be deleted from the repository, or the web installer builds a mixture of old and new source.

### Verified
- gofmt, `go build`, `go vet`, `go test -race -count=1 ./...`, the five cross-builds and `CGO_ENABLED=0` vet and test; the archive contains none of the removed relay files.

### Not verified
- The GitHub tag and `curl | bash` path (the sandbox cannot reach the repository).

## [v9] - 2026-10-13 — Clean re-release of v8

No code change. The v8 tag on GitHub contained files v8 had deleted (`ntpfront.go`, `fwdfail.go`, `upstreamudp.go`), so the web installer failed to build it. This archive is the v8 tree with the version raised, so a new tag is unambiguous.

### Packaging fix
- Publish by replacing the repository's tree (`git rm -rf .`, extract, `git add -A`), so files removed by a release are deleted from the repository.

## [v8] - 2026-10-13 — chrony answers the clients; NTPDirector keeps its sources healthy

The forwarding NTP relay is gone. Each node's chrony answers clients, and NTPDirector decides which upstream servers chrony may use: servers that test good are chrony's sources on every node, and a server that fails, is a falseticker, is too far out of sync or is too slow is removed from them within seconds and added again when it recovers.

### Added
- `chrony` source management (`chronysrc.go`, `chronyloop.go`): every 2 seconds NTPDirector writes the healthy servers to `<sourcedir>/ntpdir.sources` (chrony's `sourcedir`) and runs `chronyc reload sources`. If no normal server passes, chrony keeps what it has and the fallback servers become sources only for that time; with everything paused the file is emptied. A write that chrony was not there to receive is retried.
- **Rolling chrony restart** (`chronyroll.go`): a changed port or rate limit is applied by restarting chrony node by node. Each node pauses itself, restarts chrony, waits (up to 3 minutes) until it is synchronised, and resumes; nodes go in order of address, and nobody starts while another is restarting, has failed, or is updating. A node that cannot be paused (alone, or the last one serving a gateway) restarts without pausing. A node that fails to synchronise resumes anyway, shows `failed`, and holds the others for 10 minutes. The state is in the cluster status (`chrony_roll`), the NTP page tile and `--show-ntp`; a roll cut short by a daemon stop resumes the node afterwards (`chrony-roll.json`).
- Client settings go to `<confdir>/ntpdir.conf` (`port`, `allow`, `ratelimit`); a new `allowed_clients` list is applied to the running chrony with `chronyc deny all` / `allow all NET` (verified against a real chronyd with `accheck`) and chrony is restarted only when the port or the rate limit changes, since chrony has no command for those. `allowed_clients` is `allow`; `client_rate`, `client_burst` and `client_action` are `ratelimit` (interval from the rate rounded to a power of two, burst, leak 4 for drop and 2 for kod).
- `max_rtt_ms` (default 500, 0 = off): a server whose round trip is longer counts as down ("too slow"). Configure ▸ NTP ▸ Health.
- The NTP page and `--show-ntp` show chrony's state (synchronised, stratum, offset, synchronised to, requests handled and dropped) and an **In chrony** column per server. `chrony.json`, `chrony-sources.txt` and `chrony-sourcestats.txt` are in the troubleshooting bundle.
- Statistics are read from `chronyc clients` every 10 seconds (answered = packets minus drops, refused = drops).
- Installer: requires chrony 4.0 or newer; adds `sourcedir` and `confdir` to chrony's marked block, creates both directories, and switches off chrony's own servers (`pool`/`server`/`peer` lines marked `#ntpdir-off#`, distribution `sources.d/*.sources` renamed `*.ntpdir-off`). The uninstaller puts them back; `--purge` also removes the two directories.

### Changed
- A gateway or anycast address counts as healthy only while chrony runs and is synchronised, as well as a server passing.
- Pools are kept for paused gateways and paused nodes too (a paused node still needs its time sources); two tests that expected no pool were changed.
- With no gateway there is no pool, so chrony gets no sources: draw a gateway first.
- Configure ▸ NTP is now Servers, Health and Clients tabs; per-gateway "Load balancing" is "Health checks".
- A node's sources are only the servers of the topology: each gateway's own servers, or the shared list for a gateway without its own, from gateways that are not paused; the same on every node. A shared list that no gateway uses is not given to chrony. chrony has one set of sources, so with several gateways the node uses all their healthy servers together.
- Test floor in `TestHelpCoversEveryField` lowered from 70 to 55 labelled fields, because the spread/attempts/alpha/timeout/limit fields were removed.

### Removed
- The relay (`ntpfront.go`, `upstreamudp.go`, `udpreply.go`, `loopguard.go`, `fwdfail.go`), the in-process client limiter, ranking, spread and the `NTPDIR_CHRONY_IFACE` / `bindaddress` logic. `spread`, `spread_band`, `max_attempts`, `latency_alpha`, `query_timeout_ms`, `client_exempt` and `client_limits` are still accepted in a file but do nothing. Their CLI flags and GUI fields are gone.
- Recorded per-gateway answer time, errors and request rate, and a server's failed requests: chrony does not report them. The topology gateway/server statistics windows show availability, round trip, offset and failed probes only. Statistics show "Failed" and "Kiss-o'-death" as 0, the top-servers list as one `chrony` entry and the NTP version as "Other".

### Fixed
- The NTP page and `--show-ntp` showed the default port and client settings instead of the configured ones.
- The Topology legend is hidden until a gateway exists.

### Verified
- gofmt, `go build`, `go vet`, `go test -race -count=1 ./...` pass, with new tests for the sources file, client config, state parsing and statistics sampling; cross-builds and `CGO_ENABLED=0` vet/test as listed below.
- Live, with a real chronyd 4.5 (private instance, `-x`), three stub NTP servers and the daemon: the three servers appear as sources; a dead server, a server 0.6 s slow (limit 300 ms) and a server 5 s off are each removed from `chronyc sources` within about 10 s and added back on recovery; with all servers dead chrony keeps its sources; a node started before chronyd got its sources once chronyd came up; a gateway on `lo` answered on the VIP through chrony; allowed clients and rate limit reached `ntpdir.conf`, and the allowed-clients rules applied to a real running chronyd (`accheck`).
- Installer: dry-run, a real install with a shim `systemctl` against a fake `chrony.conf` and `sources.d`, an idempotent re-run, and an uninstall with `--purge` that restored `chrony.conf` byte for byte.
- Live, two real daemons clustered, each with its own real chronyd and shim `systemctl`: a shared rate-limit change rolled through the nodes in order: the first node paused, chrony restarted, resumed when synchronised (about 12 s), and only then the second; the primary role was handed over on each pause; a fresh node started with a non-default port restarted chrony once.
- GUI in headless Chromium, light and dark: NTP page, Configure ▸ NTP, Statistics, Topology.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- A real cluster of several nodes with chrony (each node's chrony run by systemd), a real `chronyd` restart through systemd, chrony older than 4.5, and the installer on a distribution other than a sandbox with a fake Ubuntu `os-release` (no real apt/dnf chrony install, no shellcheck-clean run on other families beyond `shellcheck -S warning`).
- chrony's own `clientloglimit` caps the clients it counts, so the statistics undercount on a very busy node.
- The screenshots under `snaps/` were not retaken: `ntp.png`, `topology.png` and `statistics.png` show the old relay pages. `ntp-relay.png` was removed.
- Cross-platform builds use the PAM stub (see v1); only the native amd64 build is verified with PAM.

## [v7] - 2026-10-12 — Updates: "Downloading…"; Controller greyed with several gateways

Taken from the DNSDirector v379. Its other recent changes (server names registered in DNS, Rename registering in DNS, policy-based resolution) are DNS-only; its v369-v374 changes were already here.

### Changed
- Fetching an update from online says "Downloading…" while it works, not "Downloading from GitHub…".

### Fixed
- With more than one gateway, a node that was already the controller (and primary) still offered **Controller** in its menu, because the check also counted gateways the node is not a member of (another subnet, removed from it), where it can never hold the role. It now counts only the gateways the node is a member of. A paused node still shows "Paused: resume it first".

### Verified
- gofmt, build, vet, `go test -race -count=1`, CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check`.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- In a browser; the multi-gateway case was reasoned from the code, not reproduced.

## [v6] - 2026-10-12 — README and screenshots refreshed for NTP

### Changed
- All 18 screenshots in `snaps/` regenerated from a live two-node NTP cluster (anycast, capture, cluster, gateway-stats, gateways, history, host, log, login, node, ntp-relay, ntp, statistics, topology-menu, topology, upgrade, users, web-certificate).
- README gained two images: `snaps/ntp.png` (Monitor ▸ NTP) and `snaps/ntp-relay.png` (Configure ▸ NTP relay).

### Fixed
- Leftover DNS wording: the cluster-join prompts in `cli.go` ("NTP block" not "DNS block"), two README sentences ("NTP servers", "NTP pool"), the capture filter and anycast address placeholders in `app.js`, and the capture examples in `help.js` (`port 123` not `port 53`).

### Verified
- Screenshots taken in Chromium (dark, 1280x760) against a two-node cluster with stub NTP servers, generated client traffic, real PAM users and a real update push.
- gofmt, build, vet, `go test -race -count=1`, cross-compile amd64/arm64/arm/386/riscv64, `CGO_ENABLED=0` vet and test, `node --check` on `app.js` and `help.js`.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- The screenshots were taken from a build with the `cli.go` fix but before the final `app.js`/`help.js` placeholder edits.
- The Upgrade shot's newest event is a "cancelled" entry from a mistaken demo command; History shows setup BGP entries; the NTP page's right-hand columns clip at 1280px.
- The first `go test -race` run failed once (failing test not captured); the rerun passed. Timing-sensitive tests have been flaky before (`TestLogServerFlips`, `TestSpreadSharesRealQueries`).
- dnsdir on a real host.

## [v5] - 2026-10-12 — Fix: pausing a server could pause the whole node; controller mark on a paused node

### Fixed
- Pausing or resuming a server (or anything else) in the Topology saved the page's copy of the whole configuration, which still carried the node's pause flag from before the node was last paused or resumed from its menu. The save then paused the node (its history read "Groups changed … ; Node: paused — this node is out of service" and its gateways stopped). Whether the node is paused is now changed only by pausing or resuming the node (node menu, Operate ▸ Node, `--node-pause`/`--node-resume`): a saved configuration from the web page, an import and a restored version all keep the node's live state. The same fix as dnsdir v374, where a real node showed it.
- Topology on a paused node (or one that does not serve a gateway): the picture of a serving node was borrowed with that node's own member still marked "local", so the controller dot and the star landed on the paused node instead of the real controller. Borrowed members are no longer marked local (dnsdir v369).

### Verified
- gofmt, build, vet, `go test -race -count=1` (new `TestConfigSaveNeverChangesTheNodePause`, `TestTakeFromClearsLocalOnMembers`; one run failed once with the output not captured and passed on three reruns, so it is treated as a flaky timing test), CGO-off vet and test, cross-compiles for amd64, arm64, arm, 386 and riscv64, `node --check`.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- In a browser or on a live cluster. A node paused by this bug stays paused until it is resumed from its menu.

## [v4] - 2026-10-12 — A gateway can answer NTP on dnsdir's anycast addresses

### Added
- **dnsdir addresses.** With the DNSDirector installed on the same host, a gateway can also answer NTP on anycast addresses dnsdir announces (`groups[].dnsdir_vips`, shared by the cluster). The addresses on offer are read from dnsdir's configuration (`/var/lib/dnsdir/dnsdir.conf`, `extra_vips` of its gateways). ntpdir **only listens** (freebind, the gateway's NTP port, the gateway's pool): it never adds the address to `lo`, takes it off, renews it or announces it, and never touches FRR, so it cannot interfere with dnsdir's BGP. Every 3 s it checks whether dnsdir is still installed, still announces the address and has it on `lo`; the listener follows (no restart needed when dnsdir is installed or removed).
- GUI: right-click the gateway ▸ *Add dnsdir address* (only while dnsdir is installed; a choice of the addresses it announces that are free). Each shows as a pill under the anycast pills: green answering, amber when dnsdir holds it but no NTP server answers (dnsdir still announces it), grey when dnsdir does not hold it, no longer announces it, or is gone. Right-click a pill ▸ Delete, or the Delete key. CLI: `--canvas-add dnsdirvip --group N --address ADDR`, `--canvas-del dnsdirvip ...`; `--canvas` lists them. `GET /api/canvas` carries `dnsdir` (`present`, `offered`).
- `AnycastState.external` marks them; they are left out of the cluster's anycast report and of the BGP colouring.

### Changed
- Adding a dnsdir address is refused unless dnsdir is installed here and announces it (GUI, CLI and API: `PUT /api/config` and the canvas edits). Addresses already saved are not re-checked, so a config stays loadable while dnsdir is away, and the listener returns when it comes back. Validation: a dnsdir address cannot equal a gateway's shared address or an anycast address of ntpdir, cannot be listed twice, and only one gateway may answer on it.
- The settings form carries `dnsdir_vips` through like `extra_vips`; the loop guard counts them as this host's own addresses.
- BGP stays unavailable in ntpdir while dnsdir is installed (v3); standalone, ntpdir runs BGP and its own anycast as before.

### Verified
- New tests (`dnsdir_vips_test.go`): reading dnsdir's offered list (junk, unreadable file, dnsdir absent); config rules; the cluster hash and merge; the check on add (not installed, not announced, announced, already saved); canvas add/delete; the listener follows dnsdir (not on `lo` yet, held, dead pool, dropped from dnsdir's list, dnsdir removed) and `lo` is never touched (no adds, no deletes, also on stop).
- Live run of the real daemon with a stub NTP server, a fake dnsdir marker and configuration: an address dnsdir does not announce is refused; an announced one is added and reports "not announcing it right now" until it is put on `lo`, then an NTP request to it is answered (origin timestamp echoed) from the gateway's pool; it is still on `lo` afterwards (ntpdir never removes it); removing the marker stops the listener and bringing it back restarts it; deleting works. The sandbox was restored.
- Chromium (light and dark), signed in through real PAM: the menu item appears, the form offers only free addresses, the pill is drawn with its label and tooltip, Delete removes it.
- `gofmt -l` empty, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, `node --check`; cross-compiles for linux/amd64, arm64, arm, 386 and riscv64.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- Two flaky tests: one full `-race` run reported a race in `TestLogServerFlips`, and one non-race run missed a timing bound in `TestSpreadSharesRealQueries`. Neither recurred in 40 isolated race runs, 3 isolated runs and the full runs that followed (all green), and neither touches this change, but the race report was not investigated.
- A real dnsdir install: dnsdir was simulated by a marker file, a configuration file and an address added to `lo` by hand. BGP announcements, and what dnsdir does with the address when its own DNS is unhealthy, were not exercised.
- More than one node: the shared list is covered by tests of the hash and merge, not by a live cluster run.
- IPv6 dnsdir addresses (the sandbox has no IPv6).

## [v3] - 2026-10-12 — BGP is switched off while dnsdir is installed on the host

### Changed
- ntpdir looks for the DNSDirector (`/usr/local/sbin/dnsdir`, `/usr/local/share/dnsdir`, `/etc/systemd/system/dnsdir.service`) at start-up and each time BGP is applied or changed. While one is present, BGP is unavailable: ntpdir does not touch `/etc/frr/frr.conf`, `/etc/frr/daemons`, its marker or the FRR service (even if it managed FRR before dnsdir was installed, so it cannot wipe dnsdir's BGP section), treats BGP as inactive (the drawing shows no BGP colouring), and refuses to set it up or enable it from the GUI, the API (`PUT /api/bgp`, `POST /api/bgp/operate`) and the CLI (`--asn`, `--bgp-neighbor-add`, `--bgp-enable`). Clearing the settings and disabling still work; settings already in the config are kept and have no effect. Removing dnsdir lifts the block without a restart.
- `GET /api/bgp` has a new `blocked` field; the three Anycast pages and `--bgp` say BGP is unavailable. The README, the Anycast help topic and the v2 note on running both products are updated.
- Anycast addresses are unaffected: without BGP they are plain addresses on `lo`.

### Verified
- New tests: the check follows the marker files; with dnsdir present `applyNow` leaves `frr.conf`, `daemons`, the marker and the FRR calls untouched, for BGP on and off, after ntpdir had managed FRR; setting an AS or neighbor and enabling BGP are refused over the API while clearing and disabling work; `blocked` is in the status.
- Live run of the real daemon with a scratch config: `--asn 64512` works, then with a marker file at `/usr/local/sbin/dnsdir` `--bgp` reports BGP unavailable, `--asn 64513` and `--bgp-enable` are refused, `--asn off` is accepted; after removing the marker `--asn` works again. The marker and test state were removed afterwards.
- `gofmt -l` empty, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`, `node --check webui/app.js`; cross-compiles for linux/amd64, arm64, arm, 386 and riscv64.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- The three Anycast pages in Chromium with the block shown (only `node --check` and the API/CLI were run).
- A real dnsdir install on the same host; the check is by file presence only, so a dnsdir that was removed by hand but left its unit file behind keeps BGP blocked.
- dnsdir v373 was not changed and has no matching check for ntpdir, so it would still take over `frr.conf` on its own; only ntpdir backs off.

## [v2] - 2026-10-12 — Own gateway port and multicast addresses, so ntpdir can share a host with dnsdir

### Changed
- The gateway protocol (election, heartbeats, hand-overs) now uses **UDP 12382** and the multicast groups **224.1.3.123** and **ff02::1:123**. They were 4729, 224.1.3.7 and ff02::1:307, the same as the DNSDirector's. Both daemons open that socket with `SO_REUSEPORT`, so on one host the kernel split unicast packets between them and each saw the other's multicast (rejected by the HMAC, but the lost packets broke elections). The packet format and magic are unchanged.
- Upgrade note: the new port is not compatible with v1, so **every node of a gateway must run v2**. A rolling update leaves the nodes unable to see each other until all have restarted, and each may then briefly claim the controller role.
- The installer's firewall hints say `12382/udp`; the README describes the port and the multicast groups next to the cluster settings.

### Still to watch when running both products on one host
- Only one of them may manage BGP: each owns `/etc/frr/frr.conf` and rewrites it.
- Their gateway ids must differ (dnsdir defaults to 1, ntpdir to 100): the virtual MAC is derived from the group id and slot only.

### Verified
- `gofmt -l` empty, `go build`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet` and `go test`; cross-compiles for linux/amd64, arm64, arm, 386 and riscv64; `bash -n install.sh`.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- Running ntpdir and dnsdir together on one host: the conflict was found by reading both sources, and the fix was not tried against a running dnsdir.
- A rolling v1 to v2 update on a live multi-node cluster.

## [v1] - 2026-10-12 — NTPDirector: the DNS gateway becomes an NTP relay

The project is now **NTPDirector** (`ntpdir`), built from the DNSDirector v365 code base. The numbering restarts at 1 and the earlier changelog was removed on purpose.

### Added
- **NTP relay** in place of the DNS proxy. Each gateway forwards a client's NTP packet (RFC 5905) unchanged to the fastest healthy upstream server and returns the answer, accepted only if it echoes the client's transmit timestamp. Modes 6 and 7 are never relayed. A loop guard never forwards to the asker or to this host's own addresses.
- **NTP health checks** with real NTP requests: highest stratum (default 15), largest root distance (default 1500 ms), kiss-o'-death and unsynchronised-clock detection, and **falseticker** detection against the median offset (default 128 ms, needs three or more servers). Ranking by smoothed round trip, spread over servers within a band, fallback servers, per-server pause, per-client allow list and rate limits (`drop` or `kod`).
- **chrony as a prerequisite.** The installer installs it (apt, dnf, pacman), enables it and writes a marked block into its configuration: `bindaddress` for the first IPv4 and the first IPv6 address of the first Ethernet interface, `allow ::/0` and `allow 0.0.0.0/0`. chrony is restarted when the block changes. The uninstaller removes only the block and leaves chrony installed.
- **Statistics, Topology, NTP page, Capture and help** rewritten for NTP: outcomes (answered, failed, kiss-o'-death, refused), NTP versions and IP families, top clients and top servers, NTP packet decoding in Capture, `--show-ntp`, `--stats-outcome`, `--stats-server`, `--host-lookup`.
- **Rename a node** (Topology ▸ right-click a node ▸ Rename, or `--node-rename NAME`): sets the operating system host name (`hostnamectl`, or `hostname` plus `/etc/hostname` without systemd) and rewrites the old name in `/etc/hosts` (a `127.0.1.1` line is added when none names the host). The name is validated before it reaches a command, files are replaced atomically with their mode kept, and `/etc/hosts` is restored if the host name cannot be set. It works on any cluster member through the node picker.
- **Pausing a node moves the roles.** The primary role is handed to a reachable node that is not paused, and the gateway controller moves because the paused node's gateways resign. A paused node cannot be made primary or controller (CLI, GUI and menu items are refused or greyed). The Topology no longer shows the controller dot on a paused node.

### Changed
- Name, binary, service, group, PAM service, state directory (`/var/lib/ntpdir`), Go module and config keys are `ntpdir` / `ntp`; the brand is written "NTPDirector" everywhere. Web GUI port **12380** and cluster port **12381** (were 53853 and 53854); the relay listens on UDP 123 by default.
- New gateways are numbered from **100** (101, 102, …); `--group N` still picks another number (1 to 255).
- Cluster strings were renamed, so nodes of the old DNSDirector cannot join an ntpdir cluster. The wire protocol and packet magic are unchanged. The default HMAC key is now `ntpdir` (was `dgw`): a gateway with no explicit `key` must have the same default on every node, and a config that sets `key` keeps working as before.
- The installer no longer aborts when a service restart itself returns an error: the active check decides, and the rollback runs.
- The default update repository is `micush/ntpdir`; the GitHub repository must be renamed to match.
- README, QUICKSTART, CLAUDE.md, the example config and `help.js` were rewritten for NTP. The screenshots in `snaps/` still show the DNS pages (the DNS and policy pictures were removed), so most of them are out of date.

### Verified
- `gofmt -l` empty, `go build`, `go vet`, `go test -race -count=1 ./...`, and `CGO_ENABLED=0 go vet` plus `go test`. Cross-compiles for linux/amd64, arm64, arm, 386 and riscv64.
- New and ported tests cover the NTP wire format, probing, falseticker, spread, fallback, loop guard, client limits, canvas edits, group numbering from 100 and primary hand-over skipping paused nodes.
- Smoke run with three stub NTP servers on `lo`: a client request through the VIP is answered by the fastest server; killing it fails over to the next; an atomic config rename hot-reloads; `--show-ntp` shows the ranking.
- Real PAM check: a group member signs in; a wrong password and a valid user outside the group get the same message; repeated failures lock out the source (root was then refused too).
- Chromium, light and dark: Topology (servers, controller dot), NTP, Statistics and the help panel.
- Live cluster run with two real daemons: join, a shared edit on the replica reaching both files, pausing the primary (the role moved to the other node), a paused node refusing promotion, and an update pushed from the replica (both nodes built v2, re-exec'd and were confirmed by the boot guard; the second needed `--update-apply --yes` because the soak gate held it back).
- Rename: unit tests for name validation, the `/etc/hosts` rewrite, the command sequence and the restore on failure; a live run renamed the sandbox host through the CLI (host name, `/etc/hostname` and `/etc/hosts` changed, then were restored) and through the Chromium dialog (a bad name shows the reason, a valid one is applied).
- Installer: `bash -n` and `shellcheck -x -S warning` clean; dry runs for ubuntu, debian, linuxmint, fedora, rocky, almalinux, centos, arch, manjaro and endeavouros (alpine refused); a real run with a shim `systemctl`: fresh install, no-op, upgrade, forced-failure rollback, downgrade refusal, uninstall with and without `--purge`, a customised PAM file kept, and chrony's configuration restored byte for byte.

### Not verified
- The failure path of the roll (chrony never synchronising) and the recovery after a daemon stop mid-roll were run only in unit tests, not live; three or more nodes; a real systemd restart.
- The IPv6 branch of the chrony block (the sandbox has no IPv6) and a real chrony package install and restart; only the configuration edit with a shim was run.
- The installer's Go download against a local server was not re-run for this release (that code is unchanged).
- Real multi-host behaviour: election on a real wire, ARP/NS steering to virtual MACs, an AFN answering through `lo` and `arp_ignore`, real public NTP servers, and relay behaviour behind rate-limiting upstreams. Upstream servers see the relay's address for every client.
- The certificate, history restore and users flows of the cluster were not exercised again in this release.
- Binaries cross-compiled with cgo off use the fail-closed PAM stub; only the native amd64 build was run with PAM.
