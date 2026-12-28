"use strict";
// NTPDirector web GUI: the stats page.

// 2,710,532 -> 2.71M, 100,555,111 -> 100.56M: rounded to two decimals (a trailing 0 dropped), M, B, T from a million up; below a million in full
const shortCount = (v) => {
  v = Number(v || 0);
  if (v < 1e6) return Number(v).toLocaleString();
  const units = ["M", "B", "T"];
  let i = 0, x = v / 1e6;
  while (i < units.length - 1 && Math.round(x * 100) / 100 >= 1000) { x /= 1000; i++; }
  return String(Math.round(x * 100) / 100) + units[i];
};
const csvShare = (n, t) => (t > 0 ? Math.round((n / t) * 1e6) / 1e4 : "");

// ── Statistics, Monitor  (CLI: --stats) ──────────────────────────────────────
// Requests by outcome over time, NTP versions, IP families, top clients and servers.  The daemon keeps them for 30 days (in memory, saved to disk every 5 minutes).  The picked node (top-bar
// Node menu) is the one shown.
VIEWS.stats = (() => {
  const SVGNS = "http://www.w3.org/2000/svg";
  const sv = (tag, attrs, ...kids) => {
    const el = document.createElementNS(SVGNS, tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v == null || v === false) continue;
      if (k.startsWith("on")) el.addEventListener(k.slice(2), v); else el.setAttribute(k, v);
    }
    for (const kid of kids.flat(Infinity)) if (kid != null) el.append(kid.nodeType ? kid : document.createTextNode(String(kid)));
    return el;
  };
  // Series in the validated colour order; the colour belongs to the entity.
  const SERIES = [
    { key: "total", label: "Total", cls: "q-total" },
    { key: "answered", label: "Answered", cls: "q-ok" },
    { key: "kod", label: "Kiss-o'-death", cls: "q-nx" },
    { key: "refused", label: "Refused", cls: "q-ref" },
    { key: "failed", label: "Failed", cls: "q-fail" },
  ];
  // an NTP version / IP family keeps its colour whatever its rank
  const TYPE_CLS = { "NTPv4": "t1", "NTPv3": "t2", "NTPv2": "t3", "NTPv1": "t4" };
  const OUTCOME_CLS = Object.fromEntries(SERIES.filter((x) => x.key !== "total").map((x) => [x.label, x.cls]));   // chrony cannot tell the NTP version of a client, so the card shows how the requests ended
  const PROTO_CLS = { IPv4: "t1", IPv6: "t2" };
  const RANGES = [["now", "Now"], ["1h", "Last Hour"], ["1d", "Last Day"], ["7d", "Last Week"], ["30d", "Last Month"], ["custom", "Custom"]];
  const REFRESH_MS = 10000;
  const n0 = (n) => Number(n || 0).toLocaleString();
  // a share is rounded to two decimals at most, but never to 100% unless it is all of them (99.99%) or to 0% unless it is none (<0.01%)
  const pct = (n, t) => {
    if (t <= 0) return "–";
    if (n === 0) return "0%";
    if (n >= t) return "100%";
    const x = Math.round((100 * n) / t * 100) / 100;
    return x >= 100 ? "99.99%" : x <= 0 ? "<0.01%" : String(x) + "%";
  };

  let status, bar, cnote, tiles, chartBox, pies, tops, foot, rangeBtns, fromIn, toIn, customRow;
  const SPAN = { "1h": 3600, "1d": 86400, "7d": 7 * 86400, "30d": 30 * 86400 };
  let drag;   // the chart dragged through time (core.js)
  let range = "1h", qpsView = false, clientsView = false, sel = "", pickClient = "", pickServer = "", last = null, lastAt = 0, seq = 0, topPage = { c: 0, d: 0 }, topKey = "", cFilter = "", sFilter = "", filterTimer = 0;

  // ── fetching ──
  // the picked node (Node menu in the top bar) answers; pick another member there
  // sel: the answer kind a tile picked ("" = everything); the daemon limits the donuts and
  // top lists to it, the chart just shows that one line
  const q = (from, to) => "/api/qstats?from=" + encodeURIComponent(from) + (to ? "&to=" + encodeURIComponent(to) : "") + (sel ? "&outcome=" + sel : "") + (pickClient ? "&client=" + encodeURIComponent(pickClient) : "") + (pickServer ? "&server=" + encodeURIComponent(pickServer) : "") + (cFilter ? "&cmatch=" + encodeURIComponent(cFilter) : "") + (sFilter ? "&smatch=" + encodeURIComponent(sFilter) : "");
  const KINDS = { answered: "answered", failed: "failed", kod: "kod", refused: "refused" };
  async function fetchData() {
    let from = range, to = "";
    if (range === "custom") {
      const a = new Date(fromIn.value), b = new Date(toIn.value);
      if (isNaN(a) || isNaN(b) || a >= b) throw new Error("Pick a start that is before the end.");
      from = String(Math.floor(a / 1000)); to = String(Math.floor(b / 1000));
    } else if (drag.moved()) { from = String(drag.moved().from); to = String(drag.moved().to); }
    return (await api("GET", q(from, to))).data;
  }

  // ── drawing ──
  const when2 = (sec, step) => {
    const d = new Date(sec * 1000);
    const hm = d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });
    return step >= 3600 || state.statsLong ? d.toLocaleDateString([], { month: "short", day: "numeric" }) + " " + hm : hm;
  };
  const niceMax = (v) => {
    if (v <= 5) return 5;
    const p = Math.pow(10, Math.floor(Math.log10(v)));
    for (const m of [1, 2, 2.5, 5, 10]) if (m * p >= v) return m * p;
    return 10 * p;
  };

  function drawTiles(d) {
    const t = d.sums.total;
    // a tile with a kind is a button: it limits the lists and the chart to that answer; Total Queries clears it
    const tile = (cls, label, value, sub, key, tip) => h(key === undefined ? "div" : "button", key === undefined ? { class: "qtile " + cls, title: tip || null } :
      { type: "button", class: "qtile pick " + cls, "aria-pressed": (key === "qps" ? qpsView : key === "clients" ? clientsView : (KINDS[key] || "") === sel && !qpsView && !clientsView) ? "true" : "false",
        title: key === "qps" || key === "clients" ? (tip || "") : key ? "Show only " + label + " in the chart and lists" : "Show everything",
        onclick: () => (key === "qps" ? toggleQps() : key === "clients" ? toggleClients() : pick(KINDS[key] || "")) },
      h("div", { class: "qv", title: typeof value === "string" ? null : n0(value) }, typeof value === "string" ? value : shortCount(value)),   // a million and up is written short (2.71M, 100.5M), the full number in the tooltip
      h("div", { class: "qs" }, sub || "\u00a0"), h("div", { class: "ql" }, label));
    clear(tiles).append(
      tile("q-total", "Total Requests", t, "", ""),
      // requests per second: now = the last finished bucket (the newest one is still filling), with the average and the peak over the range
      (() => { const b = d.total || [], st = d.step || 60, f = (v) => (v >= 100 ? shortCount(Math.round(v)) : v.toFixed(1)),
          rate = b.map((v) => v / st), cur = rate.length > 1 ? rate[rate.length - 2] : rate.length ? rate[0] : 0,
          avg = rate.length ? rate.reduce((a, v) => a + v, 0) / rate.length : 0, peak = rate.length ? Math.max(...rate) : 0;
        return tile("q-qps", "RPS", f(cur), rate.length ? "peak " + f(peak) : "", "qps", "Click to draw requests per second in the chart. Requests per second in the last finished interval. Over the chosen range: average " + f(avg) + ", peak " + f(peak)); })(),
      tile("q-ok", "Answered", d.sums.answered, pct(d.sums.answered, t), "answered"),
      tile("q-fail", "Failed", d.sums.failed, pct(d.sums.failed, t), "failed"),
      tile("q-nx", "Kiss-o'-death", d.sums.kod, pct(d.sums.kod, t), "kod"),
      tile("q-ref", "Refused", d.sums.refused, pct(d.sums.refused, t), "refused"),
      tile("q-clients", "Clients", d.sums.clients, "", "clients", "Click to draw the clients counted so far in the chart; its last point is this number (the line moves in steps of ten minutes up to a day and a half, an hour beyond)"));
  }

  // the chart's numbers: every line, one row per interval (the one still filling is left out, as in the chart)
  const chartRows = (d) => {
    const len = d.total.length, n = len - (partialLast(d, len) ? 1 : 0);
    const rows = [["Time (UTC)", ...SERIES.map((s) => s.label), ...(d.client_counts ? ["Clients"] : [])]];
    for (let i = 0; i < n; i++) rows.push([csvIso(d.start + i * d.step), ...SERIES.map((s) => (d[s.key] || [])[i]), ...(d.client_counts ? [d.client_counts[i]] : [])]);
    return rows;
  };
  function drawChart(d) {
    clear(chartBox);
    const src = d;   // the data as the daemon sent it (below, a view may add a line of its own)
    const only = Object.keys(KINDS).find((k) => KINDS[k] === sel); // the one line a tile picked
    const single = qpsView || clientsView;   // one line of its own: no series toggles, no RPS row
    if (clientsView) d = Object.assign({}, d, { client_counts: d.client_counts || d.total.map(() => 0) });
    if (qpsView) d = Object.assign({}, d, { qps: (d[only || "total"] || d.total).map((v) => v / (d.step || 60)) });   // the rate of what is picked (all queries when nothing is)
    const fq = (v) => (v >= 10 ? n0(Math.round(v)) : Number(v).toFixed(1));
    const qs = SERIES.find((s) => s.key === (only || "total"));
    const avail = clientsView ? [{ key: "client_counts", label: "Clients" + (only ? " — " + qs.label : ""), cls: qs.cls }] : qpsView ? [{ key: "qps", label: "RPS" + (only ? " — " + qs.label : ""), cls: qs.cls }] : SERIES.filter((s) => only ? s.key === only : true);
    // no legend: each tile's coloured edge is its line's colour, and clicking a tile shows only that line
    const shown = avail;
    const n = d.total.length - (partialLast(d, d.total.length) && !clientsView ? 1 : 0);   // the bucket still filling is left out (not for the running client count: it only grows, and its last point is the tile)
    const top = Math.max(qpsView ? 0.1 : 1, ...shown.flatMap((s) => d[s.key].slice(0, n))), max = qpsView ? 4 * niceMax(top / 4) : niceMax(top);   // a rate gets four round steps
    const yLabels = [0, 1, 2, 3, 4].map((g) => (qpsView ? fq((max * g) / 4) : n0(Math.round((max * g) / 4))));
    const W = 1000, H = 300, L = axisMargin(yLabels, 52), R = 14, T = 12, B = 28, pw = W - L - R, ph = H - T - B;
    const x = (i) => L + (n <= 1 ? pw / 2 : (pw * i) / (n - 1));
    const y = (v) => T + ph - (ph * v) / max;
    const svg = sv("svg", { class: "qchart", viewBox: `0 0 ${W} ${H}`, role: "img", "aria-label": clientsView ? "Distinct clients over time" : qpsView ? "Requests per second over time" : "Requests over time" });
    for (let g = 0; g <= 4; g++) {
      const v = (max * g) / 4;
      svg.append(sv("line", { class: "qgrid", x1: L, x2: W - R, y1: y(v), y2: y(v) }), sv("text", { class: "qax", x: L - 6, y: y(v) + 4, "text-anchor": "end" }, yLabels[g]));
    }
    const times = chartWindow(svg, 0, H - B, W, B), lines = chartWindow(svg, L - 1, T - 3, pw + 2, ph + 6);   // what a drag moves
    chartSpan(svg, (n - 1) * d.step, pw);
    const ticks = Math.min(8, n);
    for (let k = 0; k < ticks; k++) {
      const i = ticks === 1 ? 0 : Math.round((k * (n - 1)) / (ticks - 1));
      times.append(sv("text", { class: "qax", x: x(i), y: H - 8, "text-anchor": k === 0 ? "start" : k === ticks - 1 ? "end" : "middle" }, when2(d.start + i * d.step, d.step)));
    }
    for (const s of shown) {
      const pts = d[s.key].slice(0, n).map((v, i) => x(i).toFixed(1) + "," + y(v).toFixed(1)).join(" ");
      lines.append(sv("polyline", { class: "qline " + s.cls, points: pts }));
    }
    // hover: a crosshair, a dot per series and one tooltip with the values
    const cross = sv("line", { class: "qcross hidden", y1: T, y2: T + ph });
    const dots = shown.map((s) => sv("circle", { class: "qdot hidden " + s.cls, r: 4, cx: 0, cy: 0 }));
    const tip = sv("g", { class: "qtip hidden" });
    const tipBg = sv("rect", { class: "qtipbg", rx: 6, width: 210, height: 20 + 18 * (shown.length + 1 + (single ? 0 : 1)) });
    const tipHead = sv("text", { class: "qtiph", x: 10, y: 17 });
    const tipRows = shown.map((s, k) => sv("g", { transform: `translate(10 ${36 + 18 * k})` }, sv("rect", { class: s.cls + " sw", width: 10, height: 10, y: -9, rx: 2 }), sv("text", { class: "qtipt", x: 16, y: 0 }, "")));
    const qpsRow = single ? null : sv("g", { transform: `translate(10 ${36 + 18 * shown.length})` }, sv("rect", { class: "sw qpsw", width: 10, height: 10, y: -9, rx: 2 }), sv("text", { class: "qtipt", x: 16, y: 0 }, ""));   // the rate at this point, beside the counts
    tip.append(tipBg, tipHead, ...tipRows, ...(qpsRow ? [qpsRow] : []));
    const hit = sv("rect", { class: "qhit", x: L, y: T, width: pw, height: ph,
      onmousemove: (e) => {
        const r = svg.getBoundingClientRect();
        const px = ((e.clientX - r.left) / r.width) * W;
        const i = Math.max(0, Math.min(n - 1, Math.round(((px - L) / pw) * (n - 1))));
        cross.setAttribute("x1", x(i)); cross.setAttribute("x2", x(i)); cross.classList.remove("hidden");
        shown.forEach((s, k) => { dots[k].classList.remove("hidden"); dots[k].setAttribute("cx", x(i)); dots[k].setAttribute("cy", y(d[s.key][i])); });
        tipHead.textContent = when((d.start + i * d.step) * 1000);
        shown.forEach((s, k) => { tipRows[k].lastChild.textContent = s.label + ": " + (qpsView ? fq(d[s.key][i]) : n0(d[s.key][i])); });
        if (qpsRow) qpsRow.lastChild.textContent = "RPS" + (only ? " — " + qs.label : "") + ": " + fq(d[only || "total"][i] / (d.step || 60));
        const tx = x(i) > W / 2 ? x(i) - 220 : x(i) + 12;
        tip.setAttribute("transform", `translate(${tx} ${T + 6})`); tip.classList.remove("hidden");
      },
      onmouseleave: () => { cross.classList.add("hidden"); tip.classList.add("hidden"); dots.forEach((c) => c.classList.add("hidden")); } });
    svg.append(cross, ...dots, hit, tip);
    chartBox.append(h("div", { class: "qtools" }, csvButton("Requests over time", () => chartRows(src))), svg);
  }

  function donut(title, items, clsOf, keep) {
    const total = items.reduce((a, e) => a + e.count, 0);
    const head = h("div", { class: "qdhead" }, h("h3", {}, tc(title)));
    const card = h("div", { class: "qdonut" }, head);
    if (!total) return card.appendChild(h("div", { class: "empty" }, "No requests in this range.")), card;
    head.append(csvButton(title, () => [["Name", "Requests", "Share %"], ...items.map((e) => [e.name, e.count, csvShare(e.count, total)])]));
    // fold everything beyond the named, coloured ones into "Other"
    const rows = [];
    let other = 0;
    for (const e of items) { if (clsOf[e.name] && rows.length < keep) rows.push(e); else other += e.count; }
    if (other) rows.push({ name: "Other", count: other, cls: "t-other" });
    const S = 180, c = S / 2, ro = 84, ri = 52;
    const svg = sv("svg", { class: "qpie", viewBox: `0 0 ${S} ${S}`, role: "img", "aria-label": title });
    let a0 = -Math.PI / 2;
    for (const e of rows) {
      const frac = e.count / total, a1 = a0 + frac * 2 * Math.PI;
      const cls = e.cls || clsOf[e.name];
      const tt = sv("title", {}, e.name + ": " + n0(e.count) + " (" + pct(e.count, total) + ")");
      if (frac > 0.9999) {
        svg.append(sv("circle", { class: "qseg ring " + cls, cx: c, cy: c, r: (ro + ri) / 2, "stroke-width": ro - ri }, tt));
      } else {
        const p = (r, a) => (c + r * Math.cos(a)).toFixed(2) + " " + (c + r * Math.sin(a)).toFixed(2);
        const big = a1 - a0 > Math.PI ? 1 : 0;
        svg.append(sv("path", { class: "qseg " + cls, "stroke-width": 2, d: `M ${p(ro, a0)} A ${ro} ${ro} 0 ${big} 1 ${p(ro, a1)} L ${p(ri, a1)} A ${ri} ${ri} 0 ${big} 0 ${p(ri, a0)} Z` }, tt));
      }
      a0 = a1;
    }
    svg.append(sv("text", { class: "qpiet", x: c, y: c + 5, "text-anchor": "middle" }, sv("title", {}, n0(total)), shortCount(total)));
    card.append(h("div", { class: "qrow" }, svg, h("ul", { class: "qkey" }, rows.map((e) => h("li", {}, h("span", { class: "sw " + (e.cls || clsOf[e.name]) }), h("span", { class: "kn" }, e.name), h("span", { class: "kc", title: n0(e.count) }, shortCount(e.count) + " · " + pct(e.count, total)))))));
    return card;
  }

  // Tooltips: a client shows every reverse-DNS name the daemon has for it.  Whois is a popup (right-click ▸ Whois):
  // the daemon caches the answer and asks the registry from the picked node.
  const whoisText = (w) => {
    if (w.kind === "ip") {
      if (!w.found) return w.domain + " — " + w.note;
      return [w.domain, w.network && "Network: " + w.network, w.netname && "Name: " + w.netname, w.org && "Organization: " + w.org, w.country && "Country: " + w.country,
        w.origin && "Origin AS: " + w.origin, "From: " + w.server].filter(Boolean).join("\n");
    }
    const addrs = w.name ? [w.name, w.ipv4 && "IPv4: " + w.ipv4, w.ipv6 && "IPv6: " + w.ipv6, !w.ipv4 && !w.ipv6 && "No address found", ""].filter((x) => x !== false && x !== undefined && x !== null && x !== 0).join("\n") + "\n" : "";
    if (!w.found) return addrs + w.domain + " — " + w.note;
    return addrs + [w.domain, w.registrar && "Registrar: " + w.registrar, w.registrant && "Registrant: " + w.registrant, w.registered && "Registered: " + w.registered,
      w.updated && "Updated: " + w.updated, w.expires && "Expires: " + w.expires, (w.name_servers || []).length && "Name servers: " + w.name_servers.join(", "), "From: " + w.server].filter(Boolean).join("\n");
  };
  // A row is a button: picking a client lists the servers that answered it, picking a
  // server lists its clients in Top Clients.  o.picked is this list's picked row,
  // o.note says the list is filtered, o.onClear drops that filter.
  // Clear: forget the counts and the top lists (of every node when the Node menu says Cluster)
  async function clearStats() {
    const all = state.target === CLUSTER;
    if (!confirm("Clear the statistics" + (all ? " of every node in the cluster" : " of this node") + "?\n\nThe counts, the chart and the top lists start again from nothing. This cannot be undone.")) return;
    try {
      const r = (await api("POST", "/api/qstats/clear", {})).data || {};
      const bad = (r.nodes || []).filter((n) => !n.ok);
      await load();
      if (bad.length) say(status, "bad", "Cleared, except on: " + bad.map((n) => n.name + " (" + n.error + ")").join(", "));
      else say(status, "info", "The statistics are cleared.");
    } catch (e) { if (e.message !== "unauthenticated") say(status, "bad", "Not cleared: " + e.message); }
  }

  // Scan: an nmap of a client, run on the picked node; a popup with the report when it is done
  function scanPopup(addr) {
    textPopup("Scan " + addr, async (put, live) => {
      let j = (await api("POST", "/api/scan", { client: addr })).data;
      while (j.state === "running") {
        await new Promise((r) => setTimeout(r, 3000));
        if (!live()) return;
        j = (await api("GET", "/api/scan?client=" + encodeURIComponent(addr))).data;
      }
      put(j.text || "nmap printed nothing");
    });
  }

  // A popup with text in it that a function fills in (and can fill in again: Run again): Whois, Ping, Traceroute.
  // run(put, live) calls put(text) as often as it likes and returns when done; live() says whether the popup still wants it.
  function textPopup(title, run, extra) {
    const out = h("pre", { class: "nt-out", tabindex: "0", "aria-live": "off" }, "…");
    const again = h("button", { class: "btn", type: "button", disabled: true }, "Run again");
    const d = h("dialog", { class: "cv-dialog nt-dialog", "aria-label": title });
    let alive = true, round = 0;
    const close = () => { alive = false; try { d.close(); } catch (_) { /* closed */ } d.remove(); };
    d.addEventListener("close", () => { alive = false; d.remove(); });
    d.append(h("button", { class: "dlg-x", type: "button", "aria-label": "Close", title: "Close", onclick: close }, "✕"), h("h2", {}, title), out,
      h("div", { class: "toolbar" }, extra || null, again, h("button", { class: "btn", type: "button", onclick: close }, "Close")));
    root.append(d);
    d.showModal();
    const go = async () => {
      const me = ++round;
      const live = () => alive && me === round;
      again.disabled = true;
      out.textContent = "…";
      const put = (text) => { if (!live()) return; const end = out.scrollTop + out.clientHeight >= out.scrollHeight - 4; out.textContent = text; if (end) out.scrollTop = out.scrollHeight; };
      try { await run(put, live); } catch (e) { if (live() && e.message !== "unauthenticated") out.textContent = e.message; }
      if (live()) again.disabled = false;
    };
    again.addEventListener("click", go);
    go();
  }
  // Ping / Traceroute of a client or server address: ping or mtr run on the picked node, shown as it comes in
  // a traceroute as a table, with the host names or the addresses (the daemon looks the names up as the hops appear, so the box can be ticked at any time)
  let traceNames = false;
  try { traceNames = localStorage.getItem("nt_trace_names") === "1"; } catch (_) { /* no storage */ }
  const traceText = (j, names) => {
    if (!j.hops || !j.hops.length) return j.text || "";
    const who = (x) => (names && x.name ? x.name : x.addr) || "???";
    const w = Math.max(7, ...j.hops.map((x) => who(x).length));
    const f = (v) => v.toFixed(1).padStart(7);
    return (j.text || "").split("\n")[0] + "\n" + "".padEnd(w + 4) + "  " + "Loss%".padStart(6) + " " + "Snt".padStart(4) + " " + ["Last", "Avg", "Best", "Wrst"].map((x) => x.padStart(7)).join(" ") + "\n" +
      j.hops.map((x, i) => String(i + 1).padStart(2) + ". " + who(x).padEnd(w) + "  " + (x.loss.toFixed(1) + "%").padStart(6) + " " + String(x.sent).padStart(4) + " " + [x.last, x.avg, x.best, x.worst].map(f).join(" ")).join("\n") + "\n";
  };
  function netTool(kind, name) {
    let putFn = null, last = null;
    const box = h("input", { type: "checkbox", checked: traceNames });
    const show = () => { if (putFn && last) putFn(kind === "trace" ? traceText(last, box.checked) : last.text); };
    box.addEventListener("change", () => { traceNames = box.checked; try { localStorage.setItem("nt_trace_names", traceNames ? "1" : "0"); } catch (_) { /* no storage */ } show(); });
    const extra = kind === "trace" ? h("label", { class: "nt-opt", title: "Show the host name of each hop where it has one; untick for the addresses" }, box, " Resolve names") : null;
    textPopup((kind === "ping" ? "Ping " : "Traceroute ") + name, async (put, live) => {
      putFn = put;
      let j = (await api("POST", "/api/nettool", { kind, client: name })).data;
      for (;;) {
        last = j;
        if (j.text) show();
        if (j.state !== "running") return;
        await new Promise((r) => setTimeout(r, 1000));
        if (!live()) return;
        j = (await api("GET", "/api/nettool?kind=" + kind + "&client=" + encodeURIComponent(name))).data;
      }
    }, extra);
  }
  // Lookup: what this node's resolver says about a client address (its reverse names) or a server name (addresses, CNAME, MX, NS, TXT)
  function lookupPopup(name) {
    textPopup("Lookup " + name, async (put) => put((await api("GET", "/api/dnslookup/full?lookup=" + encodeURIComponent(name))).data.text));
  }
  function whoisPopup(name) {
    textPopup("Whois " + name, async (put) => put(whoisText((await api("GET", "/api/whois?lookup=" + encodeURIComponent(name))).data)));
  }

  // Copy: the address or the name to the clipboard
  async function copyAddr(text) {
    try { await navigator.clipboard.writeText(text); } catch (_) { /* no permission: nothing copied */ }
  }
  // Name…: give a client a name by hand (Settings ▸ client_names); an empty name removes it
  async function setClientName(addr, name) {
    try {
      const cfg = (await api("GET", "/api/config")).config;
      cfg.ntp = cfg.ntp || {};
      const names = Object.assign({}, cfg.ntp.client_names || {});
      if (name) names[addr] = name; else delete names[addr];
      if (Object.keys(names).length) cfg.ntp.client_names = names; else delete cfg.ntp.client_names;
      await api("PUT", "/api/config", { config: cfg, note: "Client name from Statistics: " + addr + (name ? " is " + name : " name removed") });
      await load();
    } catch (e) { if (e.message !== "unauthenticated") say(status, "bad", "Name not saved: " + e.message); }
  }
  function askName(addr, current) {
    const input = h("input", { type: "text", autocomplete: "off", spellcheck: "false", maxlength: "64", value: current || "", placeholder: "e.g. ann-pc.corp.example", "aria-label": "Name" });
    const err = h("div", { "aria-live": "polite" });
    const d = h("dialog", { class: "cv-dialog", "aria-label": "Name " + addr });
    const close = () => { try { d.close(); } catch (_) { /* closed */ } d.remove(); };
    d.addEventListener("close", () => d.remove());
    d.append(h("h2", {}, "Name " + addr),
      h("form", { onsubmit: (ev) => {
        ev.preventDefault();
        const v = input.value.trim();
        const lc = v.toLowerCase().replace(/\.$/, "");
        if (v && !(lc.split(".").length >= 2 && lc.split(".").every((l) => /^[a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?$/.test(l)))) { errorBox(err, "Give the full host name: at least two parts separated by dots, using letters, digits, - and _ (e.g. ann-pc.corp.example)."); return; }
        close(); setClientName(addr, lc);
      } },
      h("label", { class: "f wide" }, "Name", input,
        h("span", { class: "hint" }, "The full host name, shown under the address in Top Clients instead of the reverse-DNS name. Empty removes it.")),
      err,
      h("div", { class: "toolbar" }, h("button", { class: "btn primary", type: "submit" }, "Save"), h("button", { class: "btn", type: "button", onclick: close }, "Cancel"))));
    root.append(d);
    d.showModal();
    input.focus(); input.select();
  }
  // ── blocked clients (Settings ▸ blocked_clients, written to chrony as `deny`) ──
  // an address as [number, bits]; a prefix is the same plus its length
  const blocked = { list: [], nets: [] };
  function ipBig(t) {
    t = String(t).replace(/%.*$/, "");
    const m4 = t.match(/^(\d+)\.(\d+)\.(\d+)\.(\d+)$/);
    if (m4) return { v: m4.slice(1).reduce((a, x) => a * 256n + BigInt(x), 0n), bits: 32 };
    if (!t.includes(":")) return null;
    let [head, tail] = t.split("::");
    const grp = (x) => (x ? x.split(":") : []);
    let hs = grp(head), ts = tail === undefined ? [] : grp(tail);
    const v4 = (a) => { const l = a[a.length - 1]; if (l && l.includes(".")) { const b = ipBig(l).v; a.splice(a.length - 1, 1, ((b >> 16n) & 0xffffn).toString(16), (b & 0xffffn).toString(16)); } };
    v4(hs); v4(ts);
    if (tail === undefined ? hs.length !== 8 : hs.length + ts.length > 7) return null;
    const all = tail === undefined ? hs : [...hs, ...Array(8 - hs.length - ts.length).fill("0"), ...ts];
    return { v: all.reduce((a, x) => a * 65536n + BigInt(parseInt(x || "0", 16)), 0n), bits: 128 };
  }
  function setBlocked(list) {
    blocked.list = list;
    blocked.nets = list.map((t) => {
      const [a, l] = t.split("/"), ip = ipBig(a);
      return ip ? { text: t, v: ip.v, bits: ip.bits, len: l === undefined ? ip.bits : Number(l) } : null;
    }).filter(Boolean);
  }
  // the entry that blocks this client, or null: its own address (exact) or a network that holds it
  function blockedBy(addr) {
    const ip = ipBig(addr);
    if (!ip) return null;
    let hit = null;
    for (const n of blocked.nets) {
      if (n.bits !== ip.bits) continue;
      const sh = BigInt(n.bits - n.len);
      if ((ip.v >> sh) === (n.v >> sh) && (!hit || n.len > hit.len)) hit = n;
    }
    return hit ? { text: hit.text, exact: hit.len === hit.bits } : null;
  }
  async function setBlock(addr, on) {
    try {
      const cfg = (await api("GET", "/api/config")).config;
      cfg.ntp = cfg.ntp || {};
      const list = (cfg.ntp.blocked_clients || []).filter((x) => x !== addr && x !== addr + "/32" && x !== addr + "/128");
      if (on) list.push(addr);
      if (list.length) cfg.ntp.blocked_clients = list; else delete cfg.ntp.blocked_clients;
      await api("PUT", "/api/config", { config: cfg, note: "Client " + (on ? "blocked" : "unblocked") + " from Statistics: " + addr });
      await load();
    } catch (e) { if (e.message !== "unauthenticated") say(status, "bad", (on ? "Not blocked: " : "Not unblocked: ") + e.message); }
  }
  const isSelfAddr = (a) => /^127\./.test(a) || a === "::1" || /^0*:0*:0*:0*:0*:0*:0*:0*1$/.test(a);
  function clientMenu(e, addr, entry) {
    e.preventDefault(); e.stopPropagation();
    const blk = blockedBy(addr);
    const manual = !!(entry && entry.manual), host = (entry && entry.host) || "";
    rowMenu([["Whois", () => whoisPopup(addr)], ["Lookup", () => lookupPopup(addr)], "-",
      ["Ping", () => netTool("ping", addr)], ["Traceroute", () => netTool("trace", addr)], ["Scan", () => scanPopup(addr)], "-",
      ["Copy", () => copyAddr(addr)], "-",
      isSelfAddr(addr) ? ["Block", () => {}, "", null, "This node itself cannot be blocked: it asks its own NTP service from there"] :
      blk ? (blk.exact ? ["Unblock", () => setBlock(addr, false)] : ["Blocked by " + blk.text + " (edit it in Settings)", () => say(status, "info", addr + " is blocked by " + blk.text + ". Edit Blocked clients in Configure ▸ Settings.")]) : ["Block", () => setBlock(addr, true)], "-",
      ...(host ? [["Rename…", () => askName(addr, host)], ...(manual ? [["Remove name", () => setClientName(addr, "")]] : [])] : [["Name…", () => askName(addr, "")]])])(e);
  }
  function serverMenu(e, addr) {
    e.preventDefault(); e.stopPropagation();
    rowMenu([["Whois", () => whoisPopup(addr.replace(/:\d+$/, ""))], ["Lookup", () => lookupPopup(addr.replace(/:\d+$/, ""))], "-", ["Ping", () => netTool("ping", addr.replace(/:\d+$/, ""))], ["Traceroute", () => netTool("trace", addr.replace(/:\d+$/, ""))], "-", ["Copy", () => copyAddr(addr)]])(e);
  }

  // the filter box of a top list: the server keeps only the names that contain the text (everything it counted, not only
  // the ten shown), a moment after the typing stops
  function onFilter(withHost, text) {
    if (withHost) cFilter = text.trim().toLowerCase(); else sFilter = text.trim().toLowerCase();
    clearTimeout(filterTimer);
    filterTimer = setTimeout(load, 300);
  }
  const TOP_PAGE = 10, TOP_PAGE_PLAIN = 12;   // rows with a host name under them are taller, so the list without them holds more and the two cards stay level
  function topTable(title, items, total, withHost, o) {
    const filtered = !!(withHost ? cFilter : sFilter);
    const pk = withHost ? "c" : "d";
    const size = withHost ? TOP_PAGE : TOP_PAGE_PLAIN;
    const pages = Math.max(1, Math.ceil(items.length / size));
    topPage[pk] = Math.min(Math.max(topPage[pk], 0), pages - 1);
    const from = topPage[pk] * size;
    const rows = items.slice(from, from + size);   // every result is listed, a page at a time
    const go = (d) => () => { topPage[pk] += d; draw(last); };
    const pager = h("span", { class: "pager" },
      h("span", { class: "muted small" }, (rows.length ? (from + 1) + "–" + (from + rows.length) : "0") + " of " + items.length),
      h("button", { class: "btn small", type: "button", "aria-label": "Previous page", disabled: topPage[pk] === 0, onclick: go(-1) }, "‹"),
      h("span", { class: "muted small" }, "Page " + (topPage[pk] + 1) + " of " + pages),
      h("button", { class: "btn small", type: "button", "aria-label": "Next page", disabled: topPage[pk] >= pages - 1, onclick: go(1) }, "›"));
    const mine = withHost ? "Client" : "Server";
    return h("div", { class: "card qcard" }, h("header", { class: "bar" }, h("h2", {}, tc(title)), h("span", { class: "grow" }),
      h("input", { type: "text", class: "qfilter", placeholder: "Filter (AND, OR, !not)", "aria-label": "Filter " + (withHost ? "clients" : "servers") + ", words may be joined by AND or OR, and ! or NOT leaves a word out", autocomplete: "off", spellcheck: "false",
        value: withHost ? cFilter : sFilter, oninput: (ev) => onFilter(withHost, ev.currentTarget.value),
        onkeydown: (ev) => { if (ev.key === "Escape" && ev.currentTarget.value) { ev.currentTarget.value = ""; onFilter(withHost, ""); } } }),
      items.length ? csvButton(title, () => withHost
        ? [["Client", "Host names", "Requests", "Share %"], ...items.map((e) => [e.name, (e.hosts && e.hosts.length ? e.hosts : e.host ? [e.host] : []).join("; "), e.count, csvShare(e.count, total)])]
        : [["Server", "Requests", "Share %"], ...items.map((e) => [e.name, e.count, csvShare(e.count, total)])]) : null,
      ),
      h("div", { class: "hint qnote" }, o.note ? [o.note, " ", h("button", { class: "qlink", type: "button", onclick: o.onClear }, "Show all")] : "\u00a0"),
      h("div", { class: "body flush" }, rows.length
        ? h("div", { class: "scroll" }, h("table", { class: "qtop" + (withHost ? "" : " plain") }, h("thead", {}, h("tr", {}, h("th", {}, mine), h("th", { class: "num" }, "Requests"), h("th", { class: "num" }, "Share"))),
          h("tbody", {}, rows.map((e) => h("tr", { class: inPick(o.picked, e.name) ? "picked" : null,
            oncontextmenu: e.name === "(others)" ? null : (ev) => (withHost ? clientMenu(ev, e.name, e) : serverMenu(ev, e.name)) },
            h("td", {}, e.name === "(others)" ? h("div", { class: "muted" }, e.name)
              : (() => {
                const tail = withHost ? "\n\nClick: show the servers that answered this client (Ctrl-click: add more clients)" : "\n\nClick (Ctrl-click: add more servers): show the clients this server answered";
                const head = withHost ? (e.hosts && e.hosts.length ? e.hosts.join("\n") : "No reverse DNS name known (yet)") : "";
                const b = h("button", { type: "button", class: "qlink mono", "data-name": e.name, "aria-pressed": inPick(o.picked, e.name) ? "true" : "false",
                  title: withHost ? head + tail : tail.trim(),
                  onclick: (ev) => o.onPick(e.name, ev.ctrlKey || ev.metaKey) }, e.name);
                const blk = withHost ? blockedBy(e.name) : null;
                return blk ? h("div", { class: "qname" }, b, h("span", { class: "qblocked" + (blk.exact ? "" : " qdim"), role: "img", "aria-label": "blocked",
                  title: blk.exact ? "Blocked: this client gets no answers. Right-click ▸ Unblock to remove it." : "Blocked by " + blk.text + ": this client gets no answers. Edit it in Configure ▸ Settings ▸ Blocked clients." }, "🚫")) : b;
              })(),
              e.host ? h("div", { class: "muted small" }, e.host) : null),
            h("td", { class: "num", title: n0(e.count) }, shortCount(e.count)), h("td", { class: "num" }, pct(e.count, total)))))))
        : h("div", { class: "empty" }, filtered ? "Nothing matches “" + (withHost ? cFilter : sFilter) + "”." : "No requests in this range.")),
      h("footer", { class: "qpager" }, pager));
  }

  const shareBase = (d) => { const k = Object.keys(KINDS).find((x) => KINDS[x] === sel); return k ? d.sums[k] : d.sums.total; };
  const kindLabel = (sep = " — ") => { const s = SERIES.find((x) => KINDS[x.key] === sel); return s ? sep + s.label : ""; };   // the donuts say "Outcome — Refused", the top lists "Top Clients: Refused"
  // picking a client clears the server and the other way round: one drill-down at a time
  // Ctrl-click (Cmd on a Mac) adds a row to what is picked, or takes it off again; the picks travel as a comma-separated list
  function inPick(picked, name) { return !!picked && picked.split(",").includes(name); }
  function pickText(picked) { const l = picked.split(","); return l.length > 3 ? l.length + " picked (" + l.slice(0, 2).join(", ") + ", …)" : l.join(", "); }
  function togglePick(cur, name, add) {
    if (name === "") return "";
    const l = cur ? cur.split(",") : [];
    if (!add) return l.length === 1 && l[0] === name ? "" : name;
    const i = l.indexOf(name);
    if (i >= 0) l.splice(i, 1); else l.push(name);
    return l.join(",");
  }
  function pickC(c, add) { const v = togglePick(pickClient, c, add); if (v === pickClient) return; pickClient = v; pickServer = ""; load(); }
  function pickD(n, add) { const v = togglePick(pickServer, n, add); if (v === pickServer) return; pickServer = v; pickClient = ""; load(); }
  function pick(kind) {
    const was = qpsView || clientsView;
    qpsView = clientsView = false;   // any other tile goes back to counting queries
    if (kind === sel) { if (was && last) draw(last); return; }
    sel = kind;
    load();
  }
  function toggleQps() { qpsView = !qpsView; clientsView = false; if (last) draw(last); }
  function toggleClients() { clientsView = !clientsView; qpsView = false; if (last) draw(last); }

  function draw(d) {
    last = d;
    state.statsLong = d.step >= 600 && d.to - d.from > 20 * 3600;
    clear(status);
    drawTiles(d);
    drawChart(d);
    clear(pies).append(donut("Outcome" + kindLabel(), SERIES.filter((x) => x.key !== "total").map((x) => ({ name: x.label, count: d.sums[x.key] || 0 })).filter((x) => x.count > 0), OUTCOME_CLS, 4), donut("IP family" + kindLabel(), d.families, PROTO_CLS, 2));
    const sumOf = (l) => l.reduce((a, e) => a + e.count, 0);
    const tk = [range, sel, pickClient, pickServer, cFilter, sFilter].join("|");   // a different question starts on page one
    if (tk !== topKey) { topKey = tk; topPage = { c: 0, d: 0 }; }
    fill(tops,
      topTable("Top Clients" + kindLabel(": "), d.clients, pickServer ? sumOf(d.clients) : shareBase(d), true,
        { picked: pickClient, onPick: pickC, note: pickServer ? "Clients that " + pickText(pickServer) + " answered" : "", onClear: () => pickD("") }),
      topTable("Top Servers" + kindLabel(": "), d.servers, pickClient ? sumOf(d.servers) : shareBase(d), false,
        { picked: pickServer, onPick: pickD, note: pickClient ? "Servers that answered " + pickText(pickClient) : "", onClear: () => pickC("") }));
    clear(cnote).append(...clusterNote(d.cluster));   // which nodes are added together, when the Node menu says Cluster
    foot.hidden = true;
  }

  async function load() {
    const my = ++seq;
    try {
      const [d, blk] = await Promise.all([fetchData(), api("GET", "/api/config").then((r) => (r.config && r.config.ntp && r.config.ntp.blocked_clients) || []).catch(() => blocked.list)]);
      if (my !== seq) return;
      setBlocked(blk);
      lastAt = Date.now();
      if (!drag.draw()) return;   // not from under the pointer
      drag.first(d.oldest);
      draw(d);
    } catch (e) { fail(status)(e); }
  }

  function setRange(r) {
    range = r;
    drag.reset();
    for (const [id, b] of rangeBtns) b.setAttribute("aria-pressed", id === r ? "true" : "false");
    customRow.classList.toggle("hidden", r !== "custom");
    if (r === "custom" && !fromIn.value) {
      const f = (d) => new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
      toIn.value = f(new Date()); fromIn.value = f(new Date(Date.now() - 6 * 3600 * 1000));
    }
    if (r !== "custom") load();
  }

  return {
    mount(main) {
      status = h("div", { "aria-live": "polite" });
      rangeBtns = new Map(RANGES.map(([id, label]) => [id, h("button", { type: "button", class: "seg", "aria-pressed": id === range ? "true" : "false", onclick: () => setRange(id) }, label)]));
      fromIn = h("input", { type: "datetime-local", "aria-label": "From" });
      toIn = h("input", { type: "datetime-local", "aria-label": "To" });
      customRow = h("span", { class: "qcustom hidden" }, fromIn, " to ", toIn,
        h("button", { class: "btn", type: "button", onclick: load }, "Apply"), h("span", { class: "muted small" }, " only the last 30 days exist"));
      drag = dragRange({ secs: () => SPAN[range] || (last && last.to > last.from ? last.to - last.from : 0), custom: () => (range === "custom" ? [fromIn, toIn] : null), load, now: () => setRange(range) });
      bar = h("div", { class: "toolbar qbar" }, h("span", { class: "segs", role: "group", "aria-label": "Time range" }, [...rangeBtns.values()]),
        h("button", { class: "btn", type: "button", title: isGw() ? "Pick this node or Cluster to clear" : "Forget the counts and top lists", disabled: isGw() ? "" : null, onclick: clearStats }, "Clear"), customRow, drag.at);
      tiles = h("div", { class: "qtiles" });
      chartBox = h("div", { class: "card qchartcard" });
      drag.attach(chartBox);
      pies = h("div", { class: "qpies" });
      tops = h("div", { class: "grid2" });
      foot = h("p", { class: "hint" });
      cnote = h("div", {});
      main.append(status, bar, cnote, tiles, h("div", { class: "card" }, h("div", { class: "body" }, chartBox)), pies, tops, foot);
      setRange(range);
    },
    async poll() {
      if (range === "custom" || drag.moved() || drag.hold()) return;   // what is past does not change
      if (Date.now() - lastAt >= REFRESH_MS) await load();
    },
  };
})();
