// calesi-design-principles: a boundary map where one consumer call meets the shared operational contract and three
// real adapters; the worker's 12 draft PRs travel to the adapter each one fixed.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/calesi-design-principles.md.
window.CracktroDeck.slide({
  id: "calesi-design-principles",
  css: `
    .cdp { color: #f0f6fc; }
    .cdp header { position: absolute; top: 64px; left: 110px; width: 1120px; }
    .cdp h2 { margin: 12px 0 16px; font: 750 56px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; }
    .cdp .ck-kicker { color: #58a6ff; }
    .cdp header .ck-measured { white-space: normal; max-width: 1080px; line-height: 1.5; }
    .cdp-kpis { position: absolute; top: 56px; right: 110px; width: 540px; display: grid;
      grid-template-columns: 1fr 1fr; gap: 14px; }
    .cdp-kpi { border: 1.5px solid #30363d; border-radius: 12px; padding: 12px 18px; background: #0d111766;
      opacity: .16; transition: opacity .45s, border-color .45s; }
    .cdp-kpi b { display: block; font: 800 44px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; color: #cae8ff; }
    .cdp-kpi span { display: block; margin-top: 4px; color: #c9d1d9; font: 550 17px/1.25 var(--mono); }
    .cdp.s2 .cdp-kpi.suite, .cdp.s3 .cdp-kpi { opacity: 1; }
    .cdp.s2 .cdp-kpi.suite { border-color: #388bfd99; }
    .cdp-kpi.suite b { color: #58a6ff; }
    .cdp > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .cdp-cap { fill: #c9d1d9; font: 600 18px var(--mono); letter-spacing: .04em; transition: opacity .45s; }
    .cdp-cap.bins { opacity: 0; }
    .cdp.s2 .cdp-cap.bins { opacity: 1; }
    .cdp-node { fill: #0d1117; stroke: #6e7681; stroke-width: 1.6; }
    .cdp-t { fill: #f0f6fc; font: 700 24px var(--sans); }
    .cdp-sub { fill: #8b949e; font: 500 17px var(--mono); }
    .cdp-band { fill: #0d419d66; stroke: #58a6ff; stroke-width: 2; transition: fill .45s, stroke-width .45s; }
    .cdp.s2 .cdp-band { fill: #0d419dcc; stroke-width: 3; }
    .cdp-band-t { fill: #cae8ff; font: 700 18px var(--mono); letter-spacing: .05em; }
    .cdp-room { fill: #0d111799; stroke: #388bfd; stroke-width: 1.6; }
    .cdp-room.other { stroke: #6e7681; stroke-dasharray: 6 5; }
    .cdp-wire { fill: none; stroke: #30363d; stroke-width: 2; }
    .cdp-wire.other { stroke-dasharray: 6 5; }
    .cdp-count { fill: #58a6ff; font: 750 20px var(--mono); opacity: 0; transition: opacity .45s; }
    .cdp-count.mem { fill: #8b949e; }
    .cdp.s2 .cdp-count { opacity: 1; }
    .cdp-state { fill: #c9d1d9; font: 500 17px var(--mono); opacity: 0; transition: opacity .45s; }
    .cdp.s3 .cdp-state { opacity: 1; }
    .cdp-call { opacity: 0; transition: opacity .45s; }
    .cdp.s1 .cdp-call { opacity: 1; }
    .cdp.s2 .cdp-call { opacity: 0; }
    .cdp-pill { fill: #ffa65722; stroke: #ffa657; stroke-width: 2; }
    .cdp-pill-t { fill: #ffa657; font: 650 18px var(--mono); }
    .cdp-trace { fill: none; stroke: #58a6ff; stroke-width: 3; stroke-dasharray: 1; stroke-dashoffset: 1;
      transition: stroke-dashoffset .9s cubic-bezier(.4,0,.2,1); }
    .cdp-trace.r { stroke: #ffa657; }
    .cdp.s1 .cdp-trace { stroke-dashoffset: 0; }
    .cdp-res { font: 650 20px var(--mono); fill: #c9d1d9; opacity: 0; transition: opacity .4s .7s; }
    .cdp-res.r { fill: #ffa657; }
    .cdp-res.note { font: 500 17px var(--mono); fill: #8b949e; }
    .cdp.s1 .cdp-res { opacity: 1; }
    .cdp.s2 .cdp-res { opacity: 0; transition-delay: 0s; }
    .cdp-pkt { opacity: 0; transform: translate(var(--x0), var(--y0));
      transition: transform .7s cubic-bezier(.4,0,.2,1) var(--d), opacity .3s var(--d); }
    .cdp.s2 .cdp-pkt { opacity: 1; transform: translate(var(--x1), var(--y1)); }
    .cdp-pkt rect { fill: #388bfd; stroke: #58a6ff; stroke-width: 1.6; transition: fill .45s, stroke .45s; }
    .cdp-pkt text { fill: #f0f6fc; font: 650 16px var(--mono); transition: fill .45s; }
    .cdp.s3 .cdp-pkt.C rect { fill: none; stroke: #6e7681; stroke-dasharray: 5 4; }
    .cdp.s3 .cdp-pkt.C text { fill: #8b949e; }
    .cdp.s3 .cdp-pkt.O rect { fill: none; stroke: #cae8ff; stroke-width: 2.4; }
    .cdp .cdp-pkt rect.cdp-hot { fill: none; stroke: #ffa657; stroke-width: 2.5; stroke-dasharray: none; }
    .cdp.s4 .cdp-pkt { opacity: .45; }
    .cdp.s4 .cdp-pkt.hot { opacity: 1; }
    .cdp-retry { opacity: 0; transition: opacity .45s; }
    .cdp.s3 .cdp-retry { opacity: 1; }
    .cdp-arc { fill: none; stroke: #cae8ff; stroke-width: 2; marker-end: url(#cdp-ah); }
    .cdp-arc-t { fill: #cae8ff; font: 600 16px var(--mono); }
    .cdp-ah { fill: #cae8ff; }
    .cdp-leg { fill: #8b949e; font: 500 17px var(--mono); opacity: 0; transition: opacity .45s; }
    .cdp.s3 .cdp-leg { opacity: 1; }
    .cdp-sw { stroke-width: 1.6; }
    .cdp-sw.m { fill: #388bfd; stroke: #58a6ff; }
    .cdp-sw.c { fill: none; stroke: #6e7681; stroke-dasharray: 4 3; }
    .cdp-sw.o { fill: none; stroke: #cae8ff; stroke-width: 2.4; }
    .cdp-ev { position: absolute; left: 1150px; top: 836px; width: 660px; display: flex; flex-wrap: wrap; gap: 12px 14px;
      align-items: center; opacity: 0; visibility: hidden; transition: opacity .45s; }
    .cdp.s1 .cdp-ev { opacity: 1; visibility: visible; }
    .cdp-card { position: absolute; left: 110px; top: 828px; width: 1000px; margin: 0; color: #8b949e;
      font: 500 17px/1.35 var(--mono); opacity: 0; transition: opacity .45s; }
    .cdp.s4 .cdp-card { opacity: 1; }
    .cdp-foot { position: absolute; left: 110px; right: 110px; top: 952px; margin: 0; color: #f0f6fc;
      font: 600 30px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .cdp-foot b { color: #58a6ff; }
    .cdp.s4 .cdp-foot { opacity: 1; transform: none; }
    body.light .cdp { color: #1f2328; }
    body.light .cdp .ck-kicker { color: #0969da; }
    body.light .cdp-kpi { border-color: #d0d7de; background: #ffffffcc; }
    body.light .cdp-kpi b { color: #0a3069; }
    body.light .cdp-kpi.suite b, body.light .cdp-foot b, body.light .cdp-count { color: #0969da; fill: #0969da; }
    body.light .cdp-count.mem { fill: #59636e; }
    body.light .cdp-kpi span { color: #424a53; }
    body.light .cdp.s2 .cdp-kpi.suite { border-color: #0969da99; }
    body.light .cdp-cap, body.light .cdp-state { fill: #424a53; }
    body.light .cdp-node, body.light .cdp-room { fill: #ffffff; stroke: #8c959f; }
    body.light .cdp-room { stroke: #0969da; }
    body.light .cdp-room.other { stroke: #8c959f; }
    body.light .cdp-t { fill: #1f2328; }
    body.light .cdp-sub, body.light .cdp-leg, body.light .cdp-res.note, body.light .cdp-card { fill: #59636e; color: #59636e; }
    body.light .cdp-band { fill: #ddf4ff; stroke: #0969da; }
    body.light .cdp.s2 .cdp-band { fill: #b6e3ff; }
    body.light .cdp-band-t { fill: #0a3069; }
    body.light .cdp-wire { stroke: #d0d7de; }
    body.light .cdp-trace { stroke: #0969da; }
    body.light .cdp-trace.r, body.light .cdp-pill, body.light .cdp .cdp-pkt rect.cdp-hot { stroke: #bc4c00; }
    body.light .cdp-pill { fill: #fff1e5; }
    body.light .cdp-pill-t, body.light .cdp-res.r { fill: #bc4c00; }
    body.light .cdp-res { fill: #424a53; }
    body.light .cdp-pkt rect, body.light .cdp-sw.m { fill: #0969da; stroke: #0969da; }
    body.light .cdp-pkt text { fill: #ffffff; }
    body.light .cdp.s3 .cdp-pkt.C rect, body.light .cdp-sw.c { fill: none; stroke: #8c959f; }
    body.light .cdp.s3 .cdp-pkt.C text { fill: #59636e; }
    body.light .cdp.s3 .cdp-pkt.O rect, body.light .cdp-sw.o { fill: none; stroke: #0a3069; }
    body.light .cdp.s3 .cdp-pkt.O text { fill: #0a3069; }
    body.light .cdp-arc { stroke: #0a3069; }
    body.light .cdp-arc-t, body.light .cdp-ah { fill: #0a3069; }
    body.light .cdp-foot { color: #1f2328; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // [PR, state M/C/O, opened, merged or closed (hours after 2026-11-11T00:00Z; open ends at snapshot), adapter,
    //  +lines, -lines, files]. Creation cohort: titles "[self-care:calesi-design-principles]" opened in the window.
    const PRS = [
      [20791, "M", 56.2, 61.02, "other", 87, 10, 3], [20916, "M", 90.22, 92.5, "pg", 26, 1, 2],
      [21103, "C", 143.2, 144.92, "redis", 54, 4, 3], [21115, "M", 146.15, 147.28, "other", 211, 3, 2],
      [21121, "M", 148.23, 151.82, "pg", 93, 12, 3], [21143, "M", 154.13, 174.75, "redis", 46, 4, 3],
      [21206, "C", 180.12, 231.88, "redis", 132, 1, 2], [21324, "M", 236.13, 239.42, "redis", 97, 3, 3],
      [21347, "M", 246.62, 332.73, "redis", 98, 0, 3], [21575, "M", 373.23, 382.5, "pg", 27, 3, 2],
      [21633, "M", 400.08, 401.13, "redis", 70, 2, 3], [22470, "O", 735.57, 739.33, "redis", 25, 0, 2],
    ];
    // The two PRs outside the shared operational conformance suite (repository memory, collect recovery).
    const OFF_SUITE = new Set([21115, 20791]);
    const HOT = 21324;
    const merged = PRS.filter(p => p[1] === "M");
    const closed = PRS.filter(p => p[1] === "C").length;
    const open = PRS.filter(p => p[1] === "O").length;
    const hours = merged.map(p => p[3] - p[2]).sort((a, b) => a - b);
    const median = (hours[(hours.length - 1) >> 1] + hours[hours.length >> 1]) / 2;
    const added = merged.reduce((a, p) => a + p[5], 0), removed = merged.reduce((a, p) => a + p[6], 0);
    const files = merged.reduce((a, p) => a + p[7], 0);
    const suite = PRS.filter(p => !OFF_SUITE.has(p[0])).length;
    const of = a => PRS.filter(p => p[4] === a);
    const tally = a => {
      const xs = of(a), m = xs.filter(p => p[1] === "M").length, c = xs.filter(p => p[1] === "C").length, o = xs.length - m - c;
      return [`${m} merged`, c ? `${c} closed` : "", o ? `${o} open` : ""].filter(Boolean).join(" · ");
    };

    // Geometry: consumer (left) → contract band → adapter rooms (centre) → bins of PRs (right).
    const BAND_X = 560, BAND_W = 64, GATE = BAND_X + BAND_W / 2;
    const ROOM_X = 720, ROOM_W = 380, BIN_X = 1150, PW = 60, PH = 34, PITCH = 70;
    const ROOMS = [
      { key: "mem", name: "memory", pkg: "operational/memory", y: 350, hgt: 84 },
      { key: "pg", name: "PostgreSQL", pkg: "operational/postgres", y: 452, hgt: 84 },
      { key: "redis", name: "Redis", pkg: "operational/redisx", y: 554, hgt: 128 },
      { key: "other", name: "other boundaries", pkg: "two other packages", y: 704, hgt: 84 },
    ];
    const room = k => ROOMS.find(r => r.key === k);
    const pktY = r => r.y + r.hgt - PH - (r.key === "redis" ? 16 : 25);
    const CY = 500;
    const order = new Map(PRS.map(([n], i) => [n, i]));
    const pos = new Map();
    ["pg", "redis", "other"].forEach(a => of(a).forEach(([n], k) => {
      const r = room(a);
      pos.set(n, { x0: a === "other" ? 450 : GATE - PW / 2, y0: a === "other" ? r.y + 25 : CY - PH / 2, x1: BIN_X + k * PITCH, y1: pktY(r) });
    }));
    const packets = PRS.map(([n, st, , , a]) => {
      const p = pos.get(n);
      return s("g", { class: `cdp-pkt ${st}${n === HOT ? " hot" : ""}`,
        style: `--x0:${p.x0}px;--y0:${p.y0}px;--x1:${p.x1}px;--y1:${p.y1}px;--d:${(order.get(n) * 0.11).toFixed(2)}s` },
        s("title", {}, `#${n} · ${a === "other" ? (n === 21115 ? "repositorymemory" : "collect recovery") : room(a).name} · ${st === "M" ? "merged" : st === "C" ? "closed" : "open"}${OFF_SUITE.has(n) ? " · outside the shared suite" : " · extends the shared conformance suite"}`),
        s("rect", { x: 0, y: 0, width: PW, height: PH, rx: 6 }),
        s("text", { x: PW / 2, y: 23, "text-anchor": "middle" }, String(n)),
        n === HOT ? s("rect", { class: "cdp-hot", x: -5, y: -5, width: PW + 10, height: PH + 10, rx: 9 }) : null);
    });

    // Closed Redis PRs, each followed hours later by a same-file PR that merged.
    const RETRIES = [[21103, 21143, "+9 h"], [21206, 21324, "+4 h"]];
    const retries = RETRIES.map(([a, b, label]) => {
      const pa = pos.get(a), pb = pos.get(b), x1 = pa.x1 + PW / 2, x2 = pb.x1 + PW / 2, y = pa.y1 - 6;
      return s("g", { class: "cdp-retry" },
        s("path", { class: "cdp-arc", d: `M${x1},${y} C${x1},${y - 34} ${x2},${y - 34} ${x2},${y - 4}` }),
        s("text", { class: "cdp-arc-t", x: (x1 + x2) / 2, y: y - 34, "text-anchor": "middle" }, label));
    });

    const rooms = ROOMS.map(r => {
      const cy = r.key === "redis" ? r.y + 44 : r.y + r.hgt / 2;
      const n = r.key === "mem" ? 0 : of(r.key).length;
      return s("g", {},
        r.key === "other"
          ? s("path", { class: "cdp-wire other", d: `M450,${CY + 40} C500,${CY + 40} 520,${cy} ${ROOM_X},${cy}` })
          : s("path", { class: "cdp-wire", d: `M${BAND_X + BAND_W},${CY} C${BAND_X + 110},${CY} ${ROOM_X - 50},${cy} ${ROOM_X},${cy}` }),
        s("rect", { class: `cdp-room${r.key === "other" ? " other" : ""}`, x: ROOM_X, y: r.y, width: ROOM_W, height: r.hgt, rx: 10 }),
        s("text", { class: "cdp-t", x: ROOM_X + 22, y: cy - 4 }, r.name),
        s("text", { class: "cdp-sub", x: ROOM_X + 22, y: cy + 22 }, r.pkg),
        s("text", { class: `cdp-count${r.key === "mem" ? " mem" : ""}`, x: ROOM_X + ROOM_W - 20, y: cy - 4, "text-anchor": "end" },
          r.key === "mem" ? "0 PRs" : `${n} PRs`),
        r.key === "mem" ? s("text", { class: "cdp-count mem", x: BIN_X, y: cy + 7 }, "no PR changed the in-memory adapter")
          : r.key === "redis" ? s("text", { class: "cdp-state", x: ROOM_X + 22, y: cy + 50 }, tally(r.key))
          : s("text", { class: "cdp-state", x: ROOM_X + ROOM_W - 20, y: cy + 22, "text-anchor": "end" }, tally(r.key)));
    });

    // Step 1: the #21324 baseline test, one call routed through the contract to every adapter.
    const roomCY = k => (k === "redis" ? room(k).y + 44 : room(k).y + room(k).hgt / 2);
    const call = s("g", { class: "cdp-call" },
      s("rect", { class: "cdp-pill", x: 128, y: 590, width: 404, height: 44, rx: 22 }),
      s("text", { class: "cdp-pill-t", x: 330, y: 619, "text-anchor": "middle" }, "TransferOwners(installation=0)"),
      ...["mem", "pg", "redis"].map(k => s("path", { class: `cdp-trace${k === "redis" ? " r" : ""}`, pathLength: 1,
        d: `M450,${CY} H${BAND_X + BAND_W} C${BAND_X + 110},${CY} ${ROOM_X - 50},${roomCY(k)} ${ROOM_X},${roomCY(k)}` })),
      s("text", { class: "cdp-res", x: BIN_X, y: roomCY("mem") + 7 }, "ErrInvalid → rejected"),
      s("text", { class: "cdp-res", x: BIN_X, y: roomCY("pg") + 7 }, "ErrInvalid → rejected"),
      s("text", { class: "cdp-res r", x: BIN_X, y: roomCY("redis") + 7 }, "transferred 1, error <nil> → accepted"),
      s("text", { class: "cdp-res note", x: BIN_X, y: roomCY("redis") + 36 }, "baseline: only the redis case of the shared test failed"));

    const outputs = { evidence: { kind: "yaml", title: "self-care-calesi-design-principles.md · safe-outputs",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-calesi-design-principles.md?plain=1#L97-L112", first: 97, mark: [103, 112], file: ".github/workflows/self-care-calesi-design-principles.md",
      note: "One draft PR per run, at most 10 files and 50 KiB, Go files under server/internal only; protected files are blocked with no issue fallback.",
      lines: [
        "safe-outputs:",
        "  concurrency-group: \"${{ github.workflow }}-${{ inputs.target_repo }}-outputs\"",
        "  create-pull-request:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[self-care:calesi-design-principles] \"",
        "    labels: [self-care, self-care:calesi-design-principles]",
        "    draft: true",
        "    max: 1",
        "    expires: 7d",
        "    if-no-changes: ignore",
        "    protected-files: blocked",
        "    fallback-as-issue: false",
        "    max-patch-files: 10",
        "    max-patch-size: 50",
        "    allowed-files:",
        "      - \"server/internal/**/*.go\"",
      ] } }.evidence;
    const principle = { evidence: { kind: "markdown", title: "self-care-calesi-design-principles.md · principle 4",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-calesi-design-principles.md?plain=1#L140", first: 140, mark: [140, 140], file: ".github/workflows/self-care-calesi-design-principles.md",
      note: "The check behind the Redis fixes: compare every registered adapter for the same promised semantics.",
      lines: ["4. **Interchangeable implementations without consumer disruption.** Compare all registered adapters for the selected shared semantics and their conformance tests. Detect missing or inconsistent multi-adapter conformance for supported behavior, including result/error shapes, missing versus null, exact repository scope, cancellation and atomicity/CAS. An intentional backend limitation is not a defect if explicitly represented and rejected by the contract; uniform interfaces do not imply equal latency, durability, transactions, backend capabilities or authority. Do not emulate unsupported operations with success-shaped defaults."] } }.evidence;
    const example = { evidence: {
      kind: "pull", title: "#21324 [self-care:calesi-design-principles] Align Redis TransferOwners validation with memory and PostgreSQL adapters",
      href: "https://github.com/githubnext/gh-cao/pull/21324", first: 1, mark: [9, 10],
      lines: [
        "The Redis `CollectionMetadata.TransferOwners` accepted input that the memory and PostgreSQL adapters reject (non-positive installation IDs, blank names) and counted duplicate repositories twice. This PR makes Redis match the shared contract and adds a three-adapter conformance case.",
        "",
        "**Action:** Reviewer (server/operational owner): confirm the Redis behavior now matches memory/PostgreSQL and that the new `transfer-owners-validation-and-duplicates` conformance subtest passes for all three real backends. Proposed only, not deployed or accepted.",
        "",
        "### Finding",
        "- **Principle:** 4, interchangeable implementations without consumer disruption (also 2, protocol-independent consumption).",
        "- **Frozen SHA:** `e408102ea1b6bcc7ac796c5dd2945d8155f7d3a2`",
        "- **Consumer → contract → adapters:** `server/internal/collect/enrollment.go:225` → `operational.CollectionMetadata.TransferOwners` (`server/internal/operational/store.go:434`) → `memory/metadata.go`, `postgres/metadata.go`, `redisx/operational.go:125`.",
        "- **Observed vs promised:** with `installation=0` or `-3`, Redis wrote `owners[repo]=-3` (and returned success); memory/PostgreSQL return an `ErrInvalid`-wrapped error and write nothing. A blank repository in a batch was written to Redis while the others rejected the batch. Duplicate repositories in one call counted a transfer twice on Redis (2) versus once on memory/PostgreSQL (1).",
        "- **Impact:** a backend swap changes whether corrupt ownership is persisted; the only production caller validates `installationID > 0`, so impact is defense-in-depth for the contract rather than a currently reachable production bug.",
        "- **Counter-evidence / limitations preserved:** Redis cannot be transactional across `HGET`/`HSET` here (pre-existing; unchanged). Validation now completes before the first write, so rejected input never partially applies. No new fallback or success-shaped default was added. Remaining Redis collection methods (`AddMembers`, `ScanMembers`, etc.) have similar validation differences and are intentionally left for separate work to keep this patch bounded.",
      ],
      outcome: "Merged 2026-11-20 · 3.3 h after opening · +97 −3 in 3 files",
      note: "Lines 9-10: Redis accepted installation 0 or -3 where memory and PostgreSQL return ErrInvalid; impact is defense in depth because the only caller validates. The PR's validation section records the baseline: only the redis case of the new shared conformance subtest failed.",
      source: {
      kind: "markdown", title: "self-care-calesi-design-principles.md · regression rule",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-calesi-design-principles.md?plain=1#L157", first: 157, mark: [157, 157], file: ".github/workflows/self-care-calesi-design-principles.md",
        note: "Why 10 of 12 PRs touched the same test file: promised multi-adapter semantics go into the shared conformance suite.",
        lines: ["Before editing, run focused existing tests and reproduce the selected failure on the unchanged baseline. Add a directly related regression test that fails before the fix and passes after it. Use existing shared conformance suites for semantics promised by multiple adapters, exercising each relevant real adapter; do not add a parallel testing framework. Explicitly cover unsupported operations and adverse cases appropriate to the finding. Unit mocks cannot prove durability, transaction or backend conformance."] } } }.evidence;

    const redis = of("redis").length;
    const el = h("section", { class: "slide cdp", "data-step": "0" },
      h("header", {},
        kicker("Server and data · Calesi design principles worker"),
        h("h2", {}, `Seven of twelve contract fixes pulled the Redis adapter back in line`),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["draft PRs", PRS.length], ["on Redis", redis], ["merged", merged.length], ["h median to merge", median.toFixed(1)]] })),
      h("div", { class: "cdp-kpis", "aria-hidden": "true" },
        h("div", { class: "cdp-kpi suite" }, h("b", {}, `${suite} of ${PRS.length}`), h("span", {}, "extend the shared conformance test")),
        h("div", { class: "cdp-kpi" }, h("b", {}, `${merged.length} of ${PRS.length}`), h("span", {}, `merged · ${closed} closed · ${open} open`)),
        h("div", { class: "cdp-kpi" }, h("b", {}, `${median.toFixed(1)} h`), h("span", {}, "median, opened → merged")),
        h("div", { class: "cdp-kpi" }, h("b", {}, `+${added} −${removed}`), h("span", {}, `merged lines · ${files} files`))),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `A consumer call crosses the shared operational contract into the memory, PostgreSQL and Redis adapters. ${PRS.length} draft PRs land on the adapter each fixed: Redis ${redis}, PostgreSQL ${of("pg").length}, other boundaries ${of("other").length}, memory none; ${merged.length} merged, ${closed} closed, ${open} open.` },
        s("defs", {}, s("marker", { id: "cdp-ah", viewBox: "0 0 10 10", refX: 8, refY: 5, markerWidth: 7, markerHeight: 7, orient: "auto" },
          s("path", { class: "cdp-ah", d: "M0,0 L10,5 L0,10 z" }))),
        s("text", { class: "cdp-cap", x: 110, y: 330 }, "ONE CONSUMER · ONE CONTRACT · THREE REAL ADAPTERS"),
        s("text", { class: "cdp-cap bins", x: BIN_X, y: 330 }, "12 DRAFT PRs, FILED BY THE ADAPTER THEY FIXED"),
        s("rect", { class: "cdp-node", x: 110, y: CY - 66, width: 340, height: 132, rx: 12 }),
        s("text", { class: "cdp-sub", x: 132, y: CY - 30 }, "CONSUMER"),
        s("text", { class: "cdp-t", x: 132, y: CY + 4 }, "collect/enrollment.go"),
        s("text", { class: "cdp-sub", x: 132, y: CY + 34 }, "calls TransferOwners"),
        s("path", { class: "cdp-wire", d: `M450,${CY} H${BAND_X}` }),
        ...rooms,
        s("rect", { class: "cdp-band", x: BAND_X, y: 350, width: BAND_W, height: 332, rx: 10 }),
        s("text", { class: "cdp-band-t", transform: `translate(${GATE + 7} 516) rotate(-90)`, "text-anchor": "middle" }, "conformance_test.go"),
        call, ...retries, ...packets,
        s("g", { class: "cdp-leg", transform: "translate(1150 808)" },
          s("rect", { class: "cdp-sw m", x: 0, y: -14, width: 22, height: 16, rx: 3 }), s("text", { x: 30, y: 0 }, "merged"),
          s("rect", { class: "cdp-sw c", x: 130, y: -14, width: 22, height: 16, rx: 3 }), s("text", { x: 160, y: 0 }, "closed"),
          s("rect", { class: "cdp-sw o", x: 260, y: -14, width: 22, height: 16, rx: 3 }), s("text", { x: 290, y: 0 }, "open at snapshot"),
          s("text", { x: 480, y: 0 }, "↷ same-file retry"))),
      h("div", { class: "cdp-ev" }, evidenceButton(outputs), evidenceButton(principle), evidenceButton(example)),
      h("p", { class: "cdp-card" },
        "Not counted as work: 1,704 runs, mostly no-ops, and 30 failure issues (unclassified). One bounded pass per run is not certification; #21324 hardened a path its only caller already validates."),
      h("p", { class: "cdp-foot" },
        "The shared suite made ", h("b", {}, "Redis's quiet yes"), " fail next to memory's and PostgreSQL's no."));

    const TOTAL = 4;
    let step = 0;
    const show = k => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.dataset.step = String(step);
      for (let i = 1; i <= TOTAL; i++) el.classList.toggle(`s${i}`, step >= i);
    };
    const STEPS = [
      "The map: a consumer calls one shared operational contract, and three real adapters, memory, PostgreSQL and Redis, implement it; two PRs fixed other boundaries.",
      "One example, #21324: the same TransferOwners call with installation 0. Memory and PostgreSQL reject it; Redis wrote the owners and returned no error.",
      `All ${PRS.length} draft PRs in the order opened, filed by the adapter they fixed: Redis ${redis}, PostgreSQL ${of("pg").length}, other ${of("other").length}, memory none. ${suite} of ${PRS.length} extend the shared conformance test.`,
      `${merged.length} merged with a median of ${median.toFixed(1)} h; both closed PRs were Redis, and each was followed within hours by a same-file PR that merged.`,
      "What it means: the shared suite turns adapter drift into a failing test. Runs and failure issues are not counted as work, and a bounded pass is not certification.",
    ];
    return {
      id: "calesi-design-principles",
      group: "server",
      el,
      notes: `What: The Calesi design-principles worker opened ${PRS.length} draft pull requests in the month and ${merged.length} merged (+${added}/−${removed} in ${files} files, median ${median.toFixed(1)} hours); ${redis} of the ${PRS.length} fixed the Redis operational adapter, ${of("pg").length} PostgreSQL, ${of("other").length} other boundaries (repositorymemory and collect recovery), and none the in-memory adapter.\nWhy: Its contract asks for one reproducible violation per run, proved by a regression test in the existing shared conformance suite, so ${suite} of the ${PRS.length} PRs extend the same test file that runs every real adapter. Example #21324: Redis accepted TransferOwners with installation 0 where memory and PostgreSQL returned ErrInvalid; the only production caller already validates, so the fix is defense in depth.\nWhen: Both closed PRs were Redis and each was followed by a same-file PR that merged (+9 h and +4 h). #22470 was open at the snapshot and merged later that day.\nMeasured: PRs titled [self-care:calesi-design-principles] opened 2026-11-11 to 2026-12-11, snapshot 2026-12-11T19:20Z. 1,704 runs (mostly no-ops) and 30 unclassified failure issues are not counted as output.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the Calesi design-principles worker opened ${PRS.length} draft pull requests; ${merged.length} merged (+${added}/−${removed} in ${files} files, median ${median.toFixed(1)} h), ${closed} closed and ${open} open. ${redis} fixed the Redis operational adapter, and ${suite} of ${PRS.length} extended the shared conformance test that runs every real adapter.`,
        blocks: [
          { type: "table", caption: "Pull requests by adapter fixed (creation cohort, snapshot 2026-12-11)", columns: ["Adapter", "PRs", "Merged", "Closed", "Open"],
            rows: ["redis", "pg", "other"].map(a => [room(a).name, of(a).length, of(a).filter(p => p[1] === "M").length,
              of(a).filter(p => p[1] === "C").length, of(a).filter(p => p[1] === "O").length]) },
          { type: "text", text: "Example #21324: with installation 0, memory and PostgreSQL returned ErrInvalid while Redis transferred one owner and returned no error; the shared test TestAdapters/redis/transfer-owners-validation-and-duplicates failed on the baseline and passed after the fix. Both closed PRs (#21103 and #21206) were Redis, each followed by a same-file PR that merged (#21143 after 9 hours, #21324 after 4 hours). #22470 merged after the snapshot. 1,704 runs and 30 failure issues are not counted as work." },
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
