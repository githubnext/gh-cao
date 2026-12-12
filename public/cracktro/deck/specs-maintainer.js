// specs-maintainer (docs band, build): Code ↔ consequence split. Left: Go code merged in #22147 with no spec change.
// Right: the spec paragraph the specs-maintainer added six days later in #22328, wired to the lines it now binds.
// Then the example gives way to all 13 merged fixes as bars from the cited code merge, split where the draft opened
// (most of each gap is before the draft). Final step: one limits line.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:07Z); refresh plan in ../refresh/specs-maintainer.md.
window.CracktroDeck.slide({
  id: "specs-maintainer",
  css: `
    .sm { color: #f0f6fc; }
    .sm header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .sm h2 { margin: 12px 0 14px; max-width: 1640px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .sm .ck-kicker { color: #79c0ff; }
    .sm .ck-measured { text-align: left; }
    .sm-panel { position: absolute; border: 1.5px solid #30363d; border-radius: 14px; background: #0d1117e6;
      transition: opacity .5s, transform .5s, border-color .5s; }
    .sm-panel .pt { position: absolute; left: 20px; right: 20px; top: 12px; display: flex; align-items: center; gap: 12px;
      color: #8b949e; font: 600 18px/1.3 var(--mono); letter-spacing: .06em; }
    .sm-panel .pt b { color: #cae8ff; font-weight: 650; }
    .sm-panel .pt .evb { margin-left: auto; }
    .sm-code { left: 110px; top: 300px; width: 790px; height: 410px; }
    .sm-spec { left: 1010px; top: 300px; width: 800px; height: 410px; }
    .sm-code pre, .sm-spec .doc { position: absolute; left: 14px; right: 14px; top: 50px; margin: 0; }
    .sm-code pre { color: #c9d1d9; font: 500 18px/30px var(--mono); }
    .sm .ln { display: block; position: relative; padding: 0 10px 0 74px; white-space: pre; overflow: hidden; text-overflow: ellipsis; }
    .sm .ln::before { content: attr(data-n); position: absolute; left: 0; width: 44px; text-align: right; color: #8b949e; font: 500 16px/30px var(--mono); }
    .sm .ln::after { content: attr(data-d); position: absolute; left: 54px; font-weight: 800; }
    .sm .ln.add { background: #2ea04322; }
    .sm .ln.add::after { color: #7ee787; }
    .sm .ln.del { background: #f8514918; color: #ffa198; text-decoration: line-through; text-decoration-color: #ffa19888; }
    .sm .ln.del::after { color: #ffa198; }
    .sm .ln.add.hot, .sm .ln.hot { background: #1f6feb33; box-shadow: inset 4px 0 #58a6ff; color: #f0f6fc; }
    .sm-code .tag { position: absolute; left: 20px; right: 20px; bottom: 14px; color: #e3b341; font: 600 20px/1.3 var(--sans); }
    .sm-spec .doc { color: #c9d1d9; font: 450 18px/30px var(--sans); }
    .sm-spec .doc .ln { font: 450 18px/30px var(--sans); }
    .sm-spec .new { opacity: 0; transition: opacity .6s .35s; }
    .sm-spec .ghost { position: absolute; left: 88px; right: 24px; top: 96px; height: 230px; display: grid; place-items: center;
      border: 2px dashed #8b949e; border-radius: 10px; color: #c9d1d9; font: 600 22px/1.4 var(--sans); text-align: center;
      transition: opacity .4s; }
    .sm-spec .ghost b { display: block; color: #e3b341; font: 650 22px/1.5 var(--mono); }
    .sm-spec .tag { position: absolute; left: 20px; right: 20px; bottom: 14px; color: #7ee787; font: 600 20px/1.3 var(--sans);
      opacity: 0; transition: opacity .5s .5s; }
    .sm:not([data-step="0"]) .sm-spec .new, .sm:not([data-step="0"]) .sm-spec .tag { opacity: 1; }
    .sm:not([data-step="0"]) .sm-spec .ghost { opacity: 0; }
    .sm:not([data-step="0"]) .sm-spec { border-color: #58a6ff; }
    .sm-wire { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; pointer-events: none; overflow: visible; }
    .sm-wire path { fill: none; stroke: #58a6ff; stroke-width: 3; stroke-dasharray: 8 7; opacity: 0; transition: opacity .5s .2s; }
    .sm-wire text { fill: #a5d6ff; font: 700 22px var(--mono); opacity: 0; transition: opacity .5s .2s; }
    .sm-wire .sub { fill: #c9d1d9; font: 500 18px var(--sans); }
    .sm:not([data-step="0"]) .sm-wire path, .sm:not([data-step="0"]) .sm-wire text { opacity: 1; }
    .sm-code, .sm-spec, .sm-wire { transition: opacity .5s, transform .5s, border-color .5s; }
    .sm[data-phase="all"] .sm-code, .sm[data-phase="all"] .sm-spec, .sm[data-phase="all"] .sm-wire {
      opacity: 0; transform: translateY(-18px); visibility: hidden; }
    .sm-lag { left: 110px; top: 300px; width: 1700px; height: 630px; opacity: 0; transform: translateY(18px); visibility: hidden; }
    .sm[data-phase="all"] .sm-lag { opacity: 1; transform: none; visibility: visible; }
    .sm-lag svg.chart { position: absolute; left: 24px; top: 58px; width: 1652px; height: 560px; overflow: visible; }
    .sm-lag .lbl { fill: #c9d1d9; font: 500 18px var(--mono); }
    .sm-lag .lbl .pr { fill: #8b949e; }
    .sm-lag .grid { stroke: #30363d; stroke-width: 1; }
    .sm-lag .axis { fill: #8b949e; font: 500 17px var(--mono); }
    .sm-lag .bars { transform: scaleX(0); transform-origin: 410px 0; transition: transform .7s cubic-bezier(.2,.7,.2,1); }
    .sm[data-phase="all"] .sm-lag .bars { transform: scaleX(1); }
    .sm-lag .det, .sm-lag .rev { fill: #58a6ff; transition: fill .5s, opacity .5s; }
    .sm[data-split="1"] .sm-lag .rev { fill: #8b949e; opacity: .75; }
    .sm-lag .lag { fill: #a5d6ff; font: 600 18px var(--mono); }
    .sm-lag .row.ex .lbl, .sm-lag .row.ex .lag { fill: #f0f6fc; font-weight: 750; }
    .sm-lag .row.ex .det { fill: #a5d6ff; }
    .sm-lag .exn { fill: #8b949e; font: 500 17px var(--sans); }
    .sm-lag .med line { stroke: #f0f6fc; stroke-width: 2; stroke-dasharray: 6 6; }
    .sm-lag .med text { fill: #f0f6fc; font: 700 18px var(--mono); }
    .sm-lag .call { opacity: 0; transition: opacity .5s .3s; }
    .sm[data-split="1"] .sm-lag .call { opacity: 1; }
    .sm-lag .call .big { fill: #79c0ff; font: 750 64px/1 var(--display, var(--sans)); letter-spacing: -.02em; }
    .sm-lag .call .t { fill: #c9d1d9; font: 500 21px var(--sans); }
    .sm-lag .call .k { fill: #8b949e; font: 500 18px var(--sans); }
    .sm-lag .call .sw-d { fill: #58a6ff; }
    .sm-lag .call .sw-r { fill: #8b949e; opacity: .75; }
    .sm-foot { position: absolute; left: 110px; right: 110px; top: 960px; display: flex; align-items: center; gap: 14px;
      color: #8b949e; font: 500 20px/1.35 var(--sans); opacity: 0; visibility: hidden; transition: opacity .5s; }
    .sm-foot b { color: #c9d1d9; font-weight: 650; }
    .sm[data-step="4"] .sm-foot { opacity: 1; visibility: visible; }
    @media (prefers-reduced-motion: reduce) {
      .sm-panel, .sm-code, .sm-spec, .sm-wire, .sm-spec .new, .sm-spec .ghost, .sm-spec .tag, .sm-wire path, .sm-wire text,
      .sm-foot, .sm-lag .bars, .sm-lag .det, .sm-lag .rev, .sm-lag .call { transition: none; } }
    body.light .sm-panel { background: #ffffffee; border-color: #d0d7de; }
    body.light .sm:not([data-step="0"]) .sm-spec { border-color: #0969da; }
    body.light .sm-panel .pt b { color: #0969da; }
    body.light .sm-code pre, body.light .sm-spec .doc, body.light .sm-lag .lbl, body.light .sm-lag .call .t,
    body.light .sm-spec .ghost, body.light .sm-foot b { color: #24292f; fill: #24292f; }
    body.light .sm .ln.add { background: #dafbe1; }
    body.light .sm .ln.add::after { color: #1a7f37; }
    body.light .sm .ln.del { background: #ffebe9; color: #82071e; }
    body.light .sm .ln.del::after { color: #cf222e; }
    body.light .sm .ln.add.hot, body.light .sm .ln.hot { background: #ddf4ff; box-shadow: inset 4px 0 #0969da; color: #0a3069; }
    body.light .sm-code .tag, body.light .sm-spec .ghost b { color: #9a6700; }
    body.light .sm-spec .tag { color: #1a7f37; }
    body.light .sm-wire path { stroke: #0969da; }
    body.light .sm-wire text { fill: #0550ae; }
    body.light .sm-wire .sub { fill: #24292f; }
    body.light .sm-lag .grid { stroke: #d0d7de; }
    body.light .sm-lag .det, body.light .sm-lag .rev, body.light .sm-lag .call .sw-d { fill: #0969da; }
    body.light .sm[data-split="1"] .sm-lag .rev, body.light .sm-lag .call .sw-r { fill: #8c959f; }
    body.light .sm-lag .row.ex .det { fill: #0a3069; }
    body.light .sm-lag .lag { fill: #0550ae; }
    body.light .sm-lag .row.ex .lbl, body.light .sm-lag .row.ex .lag { fill: #0a3069; }
    body.light .sm-lag .med line { stroke: #24292f; }
    body.light .sm-lag .med text { fill: #24292f; }
    body.light .sm-lag .call .big { fill: #0969da; }
    body.light .sm-lag .lbl .pr, body.light .sm-lag .axis, body.light .sm-lag .exn, body.light .sm-lag .call .k, body.light .sm-foot { color: #57606a; fill: #57606a; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton, evidenceOf }) => {
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const BLOB = path => `https://github.com/githubnext/gh-cao/blob/${SHA}/${path}?plain=1`;
    const WF = ".github/workflows/self-care-specs-maintainer.md";

    // Each merged spec PR: [number, spec file(s), +, −, opened, merged, latest cited code-PR merge (UTC)].
    const FIXES = [
      [20833, "dashboard-data", 18, 2, "2026-11-13T20:25:51Z", "2026-11-13T20:38:41Z", "2026-11-07T14:54:29Z"],
      [20995, "server-ingestion", 14, 0, "2026-11-15T17:24:33Z", "2026-11-15T20:08:23Z", "2026-11-14T21:40:40Z"],
      [21155, "server-ingestion", 6, 4, "2026-11-17T16:43:05Z", "2026-11-18T06:45:01Z", "2026-11-12T04:31:11Z"],
      [21275, "control-architecture", 3, 0, "2026-11-19T17:39:19Z", "2026-11-20T15:54:52Z", "2026-11-19T16:35:55Z"],
      [21517, "dashboard-data", 36, 2, "2026-11-25T08:58:05Z", "2026-11-26T05:35:47Z", "2026-11-23T23:58:19Z"],
      [21570, "marketplace", 12, 0, "2026-11-26T09:41:10Z", "2026-11-26T21:21:30Z", "2026-11-24T19:29:37Z"],
      [22017, "server-ingestion", 18, 0, "2026-11-30T21:39:08Z", "2026-11-30T23:16:53Z", "2026-11-27T21:57:09Z"],
      [22118, "dashboard", 7, 1, "2026-12-02T15:48:01Z", "2026-12-02T20:20:29Z", "2026-12-02T06:25:57Z"],
      [22148, "server-operational-storage", 9, 0, "2026-12-02T23:59:35Z", "2026-12-03T07:06:32Z", "2026-11-26T22:30:42Z"],
      [22166, "marketplace + rate-limiting", 18, 1, "2026-12-03T07:19:21Z", "2026-12-03T23:34:32Z", "2026-11-27T17:08:22Z"],
      [22328, "server-rate-limiting", 19, 0, "2026-12-09T00:40:55Z", "2026-12-09T03:37:12Z", "2026-12-03T01:10:59Z"],
      [22393, "layout + op-storage", 10, 0, "2026-12-10T00:46:08Z", "2026-12-10T02:02:09Z", "2026-12-03T21:04:50Z"],
      [22443, "gh-aw-jsonl-mapping", 29, 0, "2026-12-11T01:16:12Z", "2026-12-11T01:30:55Z", "2026-12-11T00:13:16Z"],
    ].map(([n, file, add, del, opened, merged, code]) => ({ n, file, add, del, opened: Date.parse(opened), merged: Date.parse(merged), code: Date.parse(code) }));
    const OPENED = 16, CLOSED = 3;
    const median = xs => { const a = [...xs].sort((x, y) => x - y), m = a.length >> 1; return a.length % 2 ? a[m] : (a[m - 1] + a[m]) / 2; };
    const hoursToMerge = FIXES.map(f => (f.merged - f.opened) / 36e5);
    const lagDays = FIXES.map(f => (f.merged - f.code) / 864e5);
    const MED_H = median(hoursToMerge).toFixed(1), MED_LAG = median(lagDays).toFixed(1), MAX_LAG = Math.max(...lagDays).toFixed(1);
    const ADD = FIXES.reduce((a, f) => a + f.add, 0), DEL = FIXES.reduce((a, f) => a + f.del, 0);
    const EX = FIXES.find(f => f.n === 22328);
    const EX_LAG = ((EX.merged - EX.code) / 864e5).toFixed(1), EX_H = ((EX.merged - EX.opened) / 36e5).toFixed(1);

    // Left: the code change that left the spec behind (#22147, merged 2026-12-03 01:10Z).
    const codeEv = evidenceOf({
      kind: "diff", title: "#22147 Allow Container Apps reserved ingress proxy ranges · server/internal/server/hosted.go",
      href: "https://github.com/githubnext/gh-cao/pull/22147/files", first: 1, mark: [5, 6, 12, 13, 14, 15],
      lines: ["@@ -314,7 +314,7 @@ func parseTrustedProxyPrefixes(value string) ([]netip.Prefix, error) {",
        " \tfor _, item := range splitCSV(value) {", " \t\tprefix, err := netip.ParsePrefix(item)", " \t\tif err != nil || !privateProxyPrefix(prefix) {",
        "-\t\t\treturn nil, errors.New(\"CAO_TRUSTED_PROXY_CIDRS must contain only private network CIDR prefixes\")",
        "+\t\t\treturn nil, errors.New(\"CAO_TRUSTED_PROXY_CIDRS must contain only private, loopback, or Azure Container Apps reserved CIDR prefixes\")",
        " \t\t}", "@@ -327,6 +327,10 @@ func privateProxyPrefix(prefix netip.Prefix) bool {",
        " \t\tnetip.MustParsePrefix(\"172.16.0.0/12\"),", " \t\tnetip.MustParsePrefix(\"192.168.0.0/16\"),", " \t\tnetip.MustParsePrefix(\"127.0.0.0/8\"),",
        "+\t\tnetip.MustParsePrefix(\"100.100.0.0/17\"),", "+\t\tnetip.MustParsePrefix(\"100.100.128.0/19\"),",
        "+\t\tnetip.MustParsePrefix(\"100.100.160.0/19\"),", "+\t\tnetip.MustParsePrefix(\"100.100.192.0/19\"),", " \t\tnetip.MustParsePrefix(\"fc00::/7\"),"],
      note: "Merged 2026-12-03 01:10Z; no file under specs/ changed. A product change to the hosted server's trusted-proxy admission. It also edited docs, topology and tests, but no specification. Before #22328 no file under specs/ mentioned CAO_TRUSTED_PROXY_CIDRS.",
    });
    const cl = (n, d, cls, text) => h("span", { class: `ln ${cls}`, "data-n": n, "data-d": d }, text);
    const code = h("div", { class: "sm-panel sm-code" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "CODE"), " · hosted.go · #22147"), evidenceButton(codeEv)),
      h("pre", {},
        cl("316", "", "", "  if err != nil || !privateProxyPrefix(prefix) {"),
        cl("317", "−", "del", "    \"… only private network CIDR prefixes\""),
        cl("317", "+", "add", "    \"… only private, loopback, or Azure Container Apps …\""),
        cl("327", "", "", "  netip.MustParsePrefix(\"172.16.0.0/12\"),"),
        cl("329", "", "", "  netip.MustParsePrefix(\"127.0.0.0/8\"),"),
        cl("330", "+", "add hot", "  netip.MustParsePrefix(\"100.100.0.0/17\"),"),
        cl("331", "+", "add hot", "  netip.MustParsePrefix(\"100.100.128.0/19\"),"),
        cl("332", "+", "add hot", "  netip.MustParsePrefix(\"100.100.160.0/19\"),"),
        cl("333", "+", "add hot", "  netip.MustParsePrefix(\"100.100.192.0/19\"),")),
      h("div", { class: "tag" }, "Merged Dec 3 · new accepted proxy ranges · specs/ untouched"));

    // Right: the paragraph the specs-maintainer added (#22328), at the pinned SHA.
    const specEv = evidenceOf({
      kind: "pull", title: "#22328 [self-care:specs-maintainer] Specify trusted proxy CIDR admission for rate limiting",
      href: "https://github.com/githubnext/gh-cao/pull/22328", first: 1, mark: [1, 5],
      lines: ["`specs/server-rate-limiting.md` §4 was silent on how the trusted proxy boundary is configured. This PR specifies the `CAO_TRUSTED_PROXY_CIDRS` admission rules, including the Azure Container Apps reserved ingress ranges the server now accepts.",
        "", "**Action:** Review the specification changes and merge only when each cited merged pull request supports the correction.", "",
        "> Only behavior enforced by the current implementation is specified.", "",
        "- Supporting merged pull request: #22147 (changed `server/internal/server/hosted.go` without touching `specs/`).",
        "- Specification sections changed: `specs/server-rate-limiting.md` §4 (Enterprise proxy identity) and §9 (Change log)."],
      outcome: `Draft opened 2026-12-09 00:40Z · merged ${EX_H} h later · +19/−0, 1 file`,
      note: `Opened ${EX_LAG} days after #22147 merged. The worker cited the code PR and the implementation files (hosted.go, proxy.go, rate_limit.go) rather than the code PR's description.`,
      source: { kind: "markdown", title: "specs/server-rate-limiting.md §4 · the added paragraph at the pinned SHA", file: "specs/server-rate-limiting.md",
        href: `${BLOB("specs/server-rate-limiting.md")}#L137-L153`, first: 137, mark: [148, 149],
        lines: ["A trusted proxy boundary is defined by the trusted proxy CIDR configuration", "(`CAO_TRUSTED_PROXY_CIDRS`, a comma-separated list). When prefixes are",
          "configured, the server MUST honor forwarding headers only for requests whose", "direct peer address lies within a configured prefix, and MUST ignore them for",
          "every other peer. Each configured prefix MUST be wholly contained in one of the", "following ranges, and the server MUST reject configuration that includes any", "other prefix:", "",
          "- the private IPv4 ranges `10.0.0.0/8`, `172.16.0.0/12`, and `192.168.0.0/16`;", "- the loopback ranges `127.0.0.0/8` and `::1/128`;", "- the IPv6 unique local range `fc00::/7`; and",
          "- the Azure Container Apps reserved ingress ranges `100.100.0.0/17`,", "  `100.100.128.0/19`, `100.100.160.0/19`, and `100.100.192.0/19`.", "",
          "A hosted deployment that trusts forwarding headers MUST configure explicit", "trusted proxy prefixes. The only exception is a process-served loopback listener", "without direct TLS, which MUST default to the loopback prefixes."] },
    });
    const sl = (n, cls, text) => h("span", { class: `ln ${cls}`, "data-n": n, "data-d": cls.includes("new") ? "+" : "" }, text);
    const spec = h("div", { class: "sm-panel sm-spec" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "SPEC"), " · server-rate-limiting.md §4"), evidenceButton(specEv)),
      h("div", { class: "doc" },
        sl("135", "", "A directly exposed listener MUST ignore forwarding headers."),
        sl("137", "new add", "A trusted proxy boundary is defined by … CAO_TRUSTED_PROXY_CIDRS."),
        sl("139", "new add", "MUST honor forwarding headers only from a peer within a configured prefix"),
        sl("142", "new add", "and MUST reject configuration that includes any other prefix:"),
        sl("145", "new add", "– private IPv4 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16;"),
        sl("146", "new add", "– loopback 127.0.0.0/8 and ::1/128; unique local fc00::/7; and"),
        sl("148", "new add hot", "– Azure Container Apps reserved ingress 100.100.0.0/17,"),
        sl("149", "new add hot", "   100.100.128.0/19, 100.100.160.0/19, and 100.100.192.0/19."),
        sl("151", "new add", "A hosted deployment that trusts forwarding headers MUST configure them.")),
      h("div", { class: "ghost" }, h("div", {}, h("b", {}, "CAO_TRUSTED_PROXY_CIDRS"), "not mentioned in any spec on Dec 3")),
      h("div", { class: "tag" }, `#22328 · draft by the specs-maintainer · merged ${EX_H} h after opening`));

    const wire = s("svg", { class: "sm-wire", viewBox: "0 0 1920 1080", "aria-hidden": "true" },
      s("path", { d: "M900 560 L1010 560" }),
      s("text", { x: 955, y: 516, "text-anchor": "middle" }, `${EX_LAG} d`),
      s("text", { class: "sub", x: 955, y: 540, "text-anchor": "middle" }, "later"));

    // Peak: every merged fix as a bar from its cited code merge (0 d), longest first. The bar splits at the
    // moment the draft opened: before = waiting for the drift to be noticed, after = review to merge.
    const DET = f => (f.opened - f.code) / 864e5, LAG = f => (f.merged - f.code) / 864e5;
    const MED_DET = median(FIXES.map(DET)).toFixed(1);
    const MOSTLY_DET = FIXES.filter(f => f.opened - f.code > f.merged - f.opened).length;
    const SORTED = [...FIXES].sort((a, b) => LAG(b) - LAG(a));
    const X0 = 410, PXD = 108, RH = 36, Y0 = 46, BH = 20;
    const xd = d => X0 + d * PXD;
    const yEnd = Y0 + (SORTED.length - 1) * RH + BH;
    const rows = SORTED.map((f, i) => {
      const y = Y0 + i * RH, det = DET(f), lag = LAG(f), ex = f.n === EX.n;
      return s("g", { class: `row${ex ? " ex" : ""}` },
        s("text", { class: "lbl", x: X0 - 18, y: y + 6, "text-anchor": "end" }, s("tspan", { class: "pr" }, `#${f.n} `), f.file),
        s("g", { class: "bars" },
          s("rect", { class: "det", x: X0, y: y - BH / 2, width: Math.max(1.5, det * PXD), height: BH }),
          s("rect", { class: "rev", x: xd(det), y: y - BH / 2, width: Math.max(1.5, (lag - det) * PXD), height: BH })),
        s("text", { class: "lag", x: xd(lag) + 12, y: y + 6 }, `${lag.toFixed(1)} d`),
        ex ? s("text", { class: "exn", x: xd(lag) + 80, y: y + 6 }, "◂ the example") : null);
    });
    const ticks = [0, 1, 2, 3, 4, 5, 6, 7];
    const wfEv = evidenceOf({
      kind: "yaml", title: "self-care-specs-maintainer.md · one draft PR, specs/*.md only", file: WF,
      href: `${BLOB(WF)}#L106-L118`, first: 106, mark: [111, 118],
      lines: ["safe-outputs:", "  create-pull-request:", "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[self-care:specs-maintainer] \"", "    labels: [self-care, self-care:specs-maintainer]", "    draft: true", "    max: 1", "    expires: 7d",
        "    if-no-changes: ignore", "    protected-files: fallback-to-issue", "    max-patch-files: 3", "    allowed-files:", "      - \"specs/*.md\""],
      note: `Every PR on this slide carries the label self-care:specs-maintainer. ${OPENED} opened in the window: ${FIXES.length} merged, ${CLOSED} closed unmerged, 0 open. Each spec PR cites the merged code PRs it corrects; each bar starts at the latest of those merges. The prompt (lines 155-157) ranks contradictions first, then missing requirements, then stale text, and says to specify only behavior the implementation enforces.`,
    });
    const lagPanel = h("div", { class: "sm-panel sm-lag" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, `ALL ${FIXES.length} MERGED FIXES`), " · days from the cited code merge to the spec merge"), evidenceButton(wfEv)),
      s("svg", { class: "chart", viewBox: "0 0 1652 560", role: "img",
        "aria-label": `Bar chart of the ${FIXES.length} merged spec PRs, longest first. Each bar runs from the merge of the latest code PR it cites to the spec PR's merge: ${MAX_LAG} days at most, median ${MED_LAG} days. Each bar splits where the draft opened; in ${MOSTLY_DET} of ${FIXES.length} most of the gap came before the draft. The highlighted bar is #22328, ${EX_LAG} days.` },
        ...ticks.map(d => s("g", {},
          s("line", { class: "grid", x1: xd(d), x2: xd(d), y1: Y0 - 18, y2: yEnd }),
          s("text", { class: "axis", x: xd(d), y: yEnd + 28, "text-anchor": "middle" }, d === 0 ? "code merged" : `${d} d`))),
        ...rows,
        s("g", { class: "med" },
          s("line", { x1: xd(+MED_LAG), x2: xd(+MED_LAG), y1: Y0 - 22, y2: yEnd + 4 }),
          s("text", { x: xd(+MED_LAG) + 10, y: Y0 - 26 }, `median ${MED_LAG} d`)),
        s("g", { class: "call" },
          s("text", { class: "big", x: 1300, y: 140 }, `${MOSTLY_DET} of ${FIXES.length}`),
          s("text", { class: "t", x: 1300, y: 184 }, "spent most of the gap"),
          s("text", { class: "t", x: 1300, y: 214 }, "before the draft opened."),
          s("text", { class: "t", x: 1300, y: 268 }, `Median ${MED_DET} d to open it,`),
          s("text", { class: "t", x: 1300, y: 298 }, `${MED_H} h to merge it.`),
          s("rect", { class: "sw-d", x: 1300, y: 348, width: 26, height: 18, rx: 2 }),
          s("text", { class: "k", x: 1338, y: 363 }, "code merged → draft opened"),
          s("rect", { class: "sw-r", x: 1300, y: 384, width: 26, height: 18, rx: 2 }),
          s("text", { class: "k", x: 1338, y: 399 }, "draft opened → merged"))));

    const fallbackEv = evidenceOf({
      kind: "issue", title: "#21851 [self-care:specs-maintainer] Specify Windows managed PostgreSQL data volume",
      href: "https://github.com/githubnext/gh-cao/issues/21851", first: 1,
      lines: ["The dashboard-data specification still required the managed local PostgreSQL container to bind-mount its data from the cache directory. The merged implementation now uses an owner-labelled engine volume on Windows and protected-ACL private files. This PR corrects §2's managed-PostgreSQL requirement (spec version 1.8.7).",
        "", "**Action:** Review the specification changes and merge only when each cited merged pull request supports the correction."],
      outcome: "Closed as not planned · 2026-12-06",
      note: "One of two fallback issues for the same correction (#21851, #21982); the PR could not be created, so the patch landed as an issue, and both were closed not planned. Three further [aw] issues report incomplete runs (#21229, #21622, #21719).",
    });

    const el = h("section", { class: "slide sm", "data-step": "0", "data-phase": "ex" },
      h("header", {},
        kicker("Docs and discoverability · self-care-specs-maintainer"),
        h("h2", {}, `${FIXES.length} spec fixes merged, a median ${MED_LAG} days after the code`),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11",
          values: [["merged spec PRs", `${FIXES.length} of ${OPENED}`], ["median to merge", `${MED_H} h`], ["lines", `+${ADD}/−${DEL}`]] })),
      code, spec, wire, lagPanel,
      h("footer", { class: "sm-foot" }, evidenceButton(fallbackEv),
        h("span", {}, h("b", {}, "Limits: "), `${CLOSED} of ${OPENED} drafts closed unmerged, reasons not read · 2 fallback issues closed not planned · nothing checks that specs stay true after merge.`)));

    const TOTAL = 4;
    let step = 0;
    const show = k => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.dataset.step = String(step);
      el.dataset.phase = step < 2 ? "ex" : "all";
      el.dataset.split = step >= 3 ? "1" : "0";
    };
    const STEPS = [
      "Code: on December 3, #22147 taught the hosted server to accept four Azure Container Apps proxy ranges. It changed hosted.go and no specification; no spec mentioned CAO_TRUSTED_PROXY_CIDRS.",
      `Consequence: ${EX_LAG} days later the specs-maintainer opened draft #22328, adding MUST rules for the trusted proxy boundary to server-rate-limiting.md §4, wired here to the new code lines. It merged ${EX_H} hours after opening.`,
      `All fixes: the example gives way to all ${FIXES.length} merged spec PRs, each a bar from its cited code merge to the spec merge, longest first. Median ${MED_LAG} days, at most ${MAX_LAG}; #22328 is highlighted.`,
      `Where the wait is: each bar splits where the draft opened. In ${MOSTLY_DET} of ${FIXES.length} most of the gap came before the draft: a median ${MED_DET} days to open it, ${MED_H} hours to merge it.`,
      `Limits: ${CLOSED} of ${OPENED} drafts closed unmerged, reasons not read. Two fallback issues for one Windows fix were closed not planned. Nothing measures whether specs stay true after merge.`,
    ];
    return {
      id: "specs-maintainer",
      group: "docs",
      el,
      notes: `What: The specs-maintainer reads recently merged code PRs that left specs/ behind and opens one draft PR that specifies only behavior the code enforces. ${FIXES.length} of ${OPENED} merged in the window, median ${MED_H} hours to merge.\nWhy: Specs bind agents and reviewers; when code changes a rule and the spec stays silent, the contract drifts. Peak: the wait is in noticing the drift, not in reviewing the fix. Example: #22147 added Azure Container Apps proxy ranges in hosted.go on Dec 3 and no spec mentioned them; #22328 specified them ${EX_LAG} days later.\nWhen: 2026-11-11..2026-12-11, one draft PR at most per run, limited to specs/*.md and three files.\nMeasured: PRs labelled self-care:specs-maintainer created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:07Z: ${OPENED} opened, ${FIXES.length} merged, ${CLOSED} closed, 0 open; +${ADD}/−${DEL} merged lines; median ${MED_H} h opened→merged; median ${MED_LAG} d from the latest cited code-PR merge to the spec merge (max ${MAX_LAG} d); median ${MED_DET} d from that code merge to the draft opening, and in ${MOSTLY_DET} of ${FIXES.length} that part was longer than review. 2 fallback issues closed not planned; 3 incomplete-run reports. Runs are not counted as work.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the specs-maintainer opened ${OPENED} draft spec PRs and ${FIXES.length} merged, a median ${MED_H} hours after opening, +${ADD}/−${DEL} lines in total. Each fix follows code that changed behavior without a spec update: a median ${MED_LAG} days from the cited code merge to the spec merge. In ${MOSTLY_DET} of ${FIXES.length} most of that gap came before the draft opened (median ${MED_DET} days), not in review. Example: #22147 added Azure Container Apps proxy ranges on 2026-12-03; #22328 specified them on 2026-12-09.`,
        blocks: [
          { type: "code", text: "// server/internal/server/hosted.go after #22147 (merged 2026-12-03)\nnetip.MustParsePrefix(\"127.0.0.0/8\"),\n+netip.MustParsePrefix(\"100.100.0.0/17\"),\n+netip.MustParsePrefix(\"100.100.128.0/19\"),\n+netip.MustParsePrefix(\"100.100.160.0/19\"),\n+netip.MustParsePrefix(\"100.100.192.0/19\")," },
          { type: "text", text: `specs/server-rate-limiting.md §4 after #22328 (merged 2026-12-09, ${EX_H} h after opening): "Each configured prefix MUST be wholly contained in one of the following ranges, and the server MUST reject configuration that includes any other prefix: … the Azure Container Apps reserved ingress ranges 100.100.0.0/17, 100.100.128.0/19, 100.100.160.0/19, and 100.100.192.0/19."` },
          { type: "table", caption: `The ${FIXES.length} merged spec PRs`,
            columns: ["PR", "Spec", "Lines", "Code merged → draft opened", "Opened → merged", "Code merged → spec merged"],
            rows: FIXES.map(f => [`#${f.n}`, f.file, `+${f.add}/−${f.del}`, `${DET(f).toFixed(1)} d`, `${((f.merged - f.opened) / 36e5).toFixed(1)} h`, `${LAG(f).toFixed(1)} d`]) },
          { type: "text", text: `Limits: ${CLOSED} PRs closed unmerged (#20714, #21350, #22032), reasons not read. Two fallback issues for the same Windows PostgreSQL correction (#21851, #21982) were closed not planned; 3 [aw] issues report incomplete runs. The lag uses the latest code PR each spec PR cites, not when the worker noticed the drift. Nothing measures whether specs stay accurate after merge.` },
        ],
      },
      enter: dir => show(dir < 0 ? TOTAL : 0),
      still: () => show(TOTAL),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
