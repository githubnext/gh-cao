// data-acquisition-audit: a three-panel dashboard on one time axis; 28 green runs split into what they actually did.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/data-acquisition-audit.md.
window.CracktroDeck.slide({
  id: "data-acquisition-audit",
  css: `
    .dac { color: #f0f6fc; }
    .dac header { position: absolute; top: 64px; left: 110px; width: 1100px; }
    .dac h2 { margin: 12px 0 16px; font: 750 56px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; }
    .dac .ck-kicker { color: #58a6ff; }
    .dac header .ck-measured { white-space: normal; max-width: 1080px; line-height: 1.5; }
    .dac-kpis { position: absolute; top: 56px; right: 110px; width: 540px; display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
    .dac-kpi { border: 1.5px solid #30363d; border-radius: 12px; padding: 12px 18px; background: #0d111766;
      opacity: .18; transition: opacity .45s, border-color .45s; }
    .dac-kpi b { display: block; font: 800 46px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; color: #cae8ff;
      font-variant-numeric: tabular-nums; }
    .dac-kpi span { display: block; margin-top: 4px; color: #c9d1d9; font: 550 18px/1.25 var(--mono); }
    .dac-kpi.green b { color: #3fb950; }
    .dac-kpi.merged b { color: #58a6ff; }
    .dac .dac-kpi.green, .dac:not([data-step="0"]) .dac-kpi.agent,
    .dac[data-step="2"] .dac-kpi.merged, .dac[data-step="3"] .dac-kpi.merged, .dac[data-step="4"] .dac-kpi.merged,
    .dac[data-step="2"] .dac-kpi.time, .dac[data-step="3"] .dac-kpi.time, .dac[data-step="4"] .dac-kpi.time { opacity: 1; }
    .dac:not([data-step="0"]) .dac-kpi.green { opacity: .45; }
    .dac[data-step="2"] .dac-kpi.merged, .dac[data-step="3"] .dac-kpi.merged, .dac[data-step="4"] .dac-kpi.merged { border-color: #388bfd99; }
    .dac > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .dac-cap { fill: #c9d1d9; font: 600 18px var(--mono); letter-spacing: .04em; transition: opacity .45s; }
    .dac-cap b, .dac-cap tspan.n { fill: #f0f6fc; font-weight: 750; }
    .dac-cap.split, .dac[data-step="1"] .dac-cap.green, .dac[data-step="2"] .dac-cap.green,
    .dac[data-step="3"] .dac-cap.green, .dac[data-step="4"] .dac-cap.green { opacity: 0; }
    .dac:not([data-step="0"]) .dac-cap.split { opacity: 1; }
    @keyframes dac-pop { from { opacity: 0; transform: scale(.2); } to { opacity: 1; transform: none; } }
    .dac-run { transform-box: fill-box; transform-origin: center; }
    .dac.active .dac-run { animation: dac-pop .35s cubic-bezier(.3,1.4,.5,1) both; animation-delay: var(--d); }
    .dac-dot { fill: #238636; stroke: #3fb950; stroke-width: 2; transition: fill .5s, stroke .5s, r .5s; }
    .dac-tick { fill: none; stroke: #f0f6fc; stroke-width: 2.4; stroke-linecap: round; stroke-linejoin: round; transition: opacity .4s; }
    .dac:not([data-step="0"]) .dac-tick { opacity: 0; }
    .dac:not([data-step="0"]) .dac-run.P .dac-dot { fill: #388bfd; stroke: #79c0ff; }
    .dac:not([data-step="0"]) .dac-run.N .dac-dot { fill: #0d1117; stroke: #8b949e; }
    .dac:not([data-step="0"]) .dac-run.S .dac-dot { fill: none; stroke: #8b949e; stroke-dasharray: 3 3; }
    .dac-leg { fill: #8b949e; font: 500 17px var(--mono); opacity: 0; transition: opacity .45s; }
    .dac-leg tspan.n { fill: #f0f6fc; font-weight: 700; }
    .dac:not([data-step="0"]) .dac-leg { opacity: 1; }
    .dac-sw { stroke-width: 2; }
    .dac-sw.P { fill: #388bfd; stroke: #79c0ff; }
    .dac-sw.N { fill: #0d1117; stroke: #8b949e; }
    .dac-sw.S { fill: none; stroke: #8b949e; stroke-dasharray: 3 3; }
    .dac-pnl { opacity: 0; transition: opacity .5s; }
    .dac[data-step="2"] .dac-pnl.prs, .dac[data-step="3"] .dac-pnl.prs, .dac[data-step="4"] .dac-pnl.prs,
    .dac[data-step="3"] .dac-pnl.size, .dac[data-step="4"] .dac-pnl.size { opacity: 1; }
    .dac-track { fill: #0d1117aa; stroke: #30363d; stroke-width: 1.5; }
    .dac-span { fill: #388bfd; }
    .dac-span.C { fill: none; stroke: #8b949e; stroke-width: 1.8; stroke-dasharray: 4 3; }
    .dac-guide { stroke: #8b949e; stroke-width: 1.4; stroke-dasharray: 2 4; }
    .dac-gap { fill: none; stroke: #cae8ff; stroke-width: 1.8; }
    .dac-axis { stroke: #30363d; stroke-width: 1.5; }
    .dac-day { fill: #8b949e; font: 500 16px var(--mono); }
    .dac-ann { fill: #c9d1d9; font: 450 18px var(--sans); }
    .dac-ann tspan.b { fill: #f0f6fc; font-weight: 700; }
    .dac-brk { stroke: #0d1117; stroke-width: 4; }
    body.light .dac-brk { stroke: #ffffff; }
    .dac-zero { stroke: #484f58; stroke-width: 1.5; }
    .dac-add { fill: #79c0ff; }
    .dac-del { fill: #388bfd; fill-opacity: .55; }
    .dac[data-step="4"] .dac-bar { opacity: .4; }
    .dac[data-step="4"] .dac-bar.hot { opacity: 1; }
    .dac-ring { fill: none; stroke: #f0f6fc; stroke-width: 2.2; opacity: 0; transition: opacity .45s; }
    .dac[data-step="4"] .dac-ring { opacity: 1; }
    .dac-ev { position: absolute; left: 1150px; top: 838px; width: 660px; display: flex; flex-wrap: wrap; gap: 12px 14px;
      align-items: center; opacity: 0; visibility: hidden; transition: opacity .45s; }
    .dac:not([data-step="0"]) .dac-ev { opacity: 1; visibility: visible; }
    .dac-card { position: absolute; left: 110px; top: 830px; width: 1000px; margin: 0; color: #c9d1d9;
      font: 450 20px/1.35 var(--sans); opacity: 0; transition: opacity .45s; }
    .dac-card code { color: #f0f6fc; font: 550 19px var(--mono); }
    .dac-card b { color: #f0f6fc; }
    .dac-card .dac-lim { display: block; margin-top: 8px; color: #8b949e; font: 500 17px/1.3 var(--mono); }
    .dac[data-step="4"] .dac-card { opacity: 1; }
    .dac-foot { position: absolute; left: 110px; right: 110px; top: 968px; margin: 0; color: #f0f6fc;
      font: 600 30px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .dac-foot b { color: #58a6ff; }
    .dac[data-step="4"] .dac-foot { opacity: 1; transform: none; }
    body.light .dac { color: #1f2328; }
    body.light .dac .ck-kicker { color: #0969da; }
    body.light .dac-kpi { border-color: #d0d7de; background: #ffffffcc; }
    body.light .dac-kpi b { color: #0a3069; }
    body.light .dac-kpi.green b { color: #1a7f37; }
    body.light .dac-kpi.merged b, body.light .dac-foot b { color: #0969da; }
    body.light .dac-kpi span, body.light .dac-card { color: #424a53; }
    body.light .dac-cap, body.light .dac-ann { fill: #424a53; }
    body.light .dac-cap b, body.light .dac-cap tspan.n, body.light .dac-ann tspan.b, body.light .dac-leg tspan.n { fill: #1f2328; }
    body.light .dac-leg, body.light .dac-day { fill: #59636e; }
    body.light .dac-dot { fill: #1a7f37; stroke: #1a7f37; }
    body.light .dac:not([data-step="0"]) .dac-run.P .dac-dot, body.light .dac-sw.P { fill: #0969da; stroke: #0969da; }
    body.light .dac:not([data-step="0"]) .dac-run.N .dac-dot, body.light .dac-sw.N { fill: #ffffff; stroke: #6e7781; }
    body.light .dac:not([data-step="0"]) .dac-run.S .dac-dot, body.light .dac-sw.S { fill: none; stroke: #6e7781; }
    body.light .dac-track { fill: #f6f8fa; stroke: #d0d7de; }
    body.light .dac-span, body.light .dac-add { fill: #0969da; }
    body.light .dac-del { fill: #0969da; fill-opacity: .45; }
    body.light .dac-span.C { fill: none; stroke: #6e7781; }
    body.light .dac-guide { stroke: #6e7781; }
    body.light .dac-gap, body.light .dac-ring { stroke: #1f2328; }
    body.light .dac-axis, body.light .dac-zero { stroke: #d0d7de; }
    body.light .dac-card code, body.light .dac-card b, body.light .dac-foot { color: #1f2328; }
    body.light .dac-card .dac-lim { color: #59636e; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // Hours after 2026-11-11T00:00Z. Runs: [started, "A" agent ran | "S" skipped at pre-activation].
    const RUNS = [
      [19.48, "A"], [43.83, "A"], [68.27, "A"], [92.51, "A"], [108.54, "A"], [113.23, "A"], [136.3, "A"], [160.55, "A"],
      [185.24, "A"], [209.49, "A"], [227.82, "S"], [247.82, "A"], [272.29, "S"], [296.39, "S"], [320.58, "S"], [322.82, "S"],
      [347.26, "A"], [371.53, "A"], [395.82, "A"], [420.32, "A"], [444.57, "A"], [468.86, "A"], [493.34, "A"], [517.61, "S"],
      [541.89, "A"], [672.55, "A"], [696.6, "A"], [721.09, "A"],
    ];
    // PRs: [number, M merged | C closed, opened, merged or closed, +lines, -lines, what the refresh recorded].
    const PRS = [
      [20610, "M", 19.61, 39.29, 6, 4, "Dependabot Value collector"],
      [20836, "M", 68.45, 68.68, 11, 3, "local dashboard collector"],
      [20927, "M", 92.68, 93.1, 67, 426, "inventory consolidated; retired Activity and SQLite claims removed"],
      [20977, "M", 108.7, 109.3, 38, 8, "general refresh"],
      [21083, "M", 136.56, 144.95, 12, 4, "native lifecycle refresh"],
      [21157, "M", 160.73, 174.74, 8, 3, "repository-memory resolver and replay fallback"],
      [21276, "C", 209.79, 231.88, 11, 5, "local Marketplace adapter and action checkouts"],
      [21352, "M", 248.01, 332.73, 11, 8, "local Marketplace adapter"],
      [21572, "M", 371.68, 381.37, 4, 2, "local gh-aw startup bootstrap"],
      [21993, "M", 469.15, 469.36, 16, 6, "administrator inventory sync"],
      [22053, "M", 493.58, 518.53, 10, 2, "CI report and dashboard resource reads"],
      [22193, "C", 542.08, 551.96, 7, 4, "local self-update and runtime setup reads"],
      [22340, "M", 672.92, 675.59, 10, 5, "new scheduled and opt-in read paths"],
      [22392, "M", 696.71, 698.03, 7, 2, "local webhook gateway poller"],
      [22447, "M", 721.28, 723.37, 6, 2, "daily LikeC4 maintainer"],
    ];
    const HOT = 22392, BIG = 20927;
    // A run "opened a refresh" when one of its PRs was created within the hour after it started.
    const kind = ([t, k]) => k === "S" ? "S" : PRS.some(p => p[2] >= t && p[2] - t < 1) ? "P" : "N";
    const kinds = RUNS.map(kind);
    const nP = kinds.filter(k => k === "P").length, nN = kinds.filter(k => k === "N").length, nS = kinds.filter(k => k === "S").length;
    const merged = PRS.filter(p => p[1] === "M");
    const hours = merged.map(p => p[3] - p[2]).sort((a, b) => a - b);
    const median = (hours[(hours.length - 1) >> 1] + hours[hours.length >> 1]) / 2;
    const skipsInsideOpen = RUNS.filter(([t, k]) => k === "S" && PRS.some(p => p[2] < t && t < p[3])).length;

    // One time axis for all three panels: Nov 11 00:00 to Dec 12 00:00 UTC across 1700px.
    const LX = 110, LW = 1700, SPAN = 744;
    const xt = t => LX + t / SPAN * LW;
    const RY = 392, PY = 528, LH = 36, AY = PY + LH + 18, ZY = 736;

    let prev = -99, lvl = 0;
    const runs = RUNS.map(([t], i) => {
      lvl = t - prev < 12 ? lvl + 1 : 0; prev = t;
      const cx = xt(t), cy = RY + lvl * 30, k = kinds[i];
      return s("g", { class: `dac-run ${k}`, style: `--d:${(0.3 + i * 0.06).toFixed(2)}s` },
        s("title", {}, `Run ${i + 1} · ${k === "P" ? "opened a refresh PR" : k === "N" ? "agent ran, no material change" : "skipped: a refresh PR was still open"}`),
        s("circle", { class: "dac-dot", cx, cy, r: 11 }),
        s("path", { class: "dac-tick", d: `M${cx - 5},${cy} l3.5,4 l6.5,-8` }));
    });
    const guides = RUNS.map(([t, k], i) => k === "S"
      ? s("line", { class: "dac-guide", x1: xt(t), x2: xt(t), y1: RY + 14 + (i && t - RUNS[i - 1][0] < 12 ? 30 : 0), y2: PY - 2 }) : null);

    const DAYS = [["Nov 11", 0], ["Nov 18", 168], ["Nov 25", 336], ["Dec 2", 504], ["Dec 9", 672]];
    const gap = [551.96, 672.55];
    const prPanel = s("g", { class: "dac-pnl prs" },
      s("text", { class: "dac-cap", x: LX, y: PY - 18 }, "REFRESH PRS · ",
        s("tspan", { class: "n" }, `${merged.length} MERGED`), ` · ${PRS.length - merged.length} CLOSED`),
      s("rect", { class: "dac-track", x: LX, y: PY, width: LW, height: LH, rx: 6 }),
      ...guides,
      ...PRS.map(([n, st, a, b, , , what]) => s("rect", { class: `dac-span ${st}`,
        x: xt(a), y: PY + 6, width: Math.max(3, xt(b) - xt(a)), height: LH - 12, rx: 1.5 },
        s("title", {}, `#${n} · ${st === "M" ? "merged" : "closed"} after ${(b - a).toFixed(1)} h · ${what}`))),
      s("path", { class: "dac-gap", d: `M${xt(gap[0]) + 6},${PY - 4} v-8 H${xt(gap[1]) - 6} v8` }),
      s("text", { class: "dac-ann", x: (xt(gap[0]) + xt(gap[1])) / 2, y: PY - 44, "text-anchor": "middle" },
        s("tspan", { class: "b" }, "Dec 4–8 no runs"), " · orchestrator failed closed"),
      s("text", { class: "dac-ann", x: xt(326) + 22, y: PY - 44 },
        s("tspan", { class: "b" }, `${skipsInsideOpen} of ${nS} skips`), " fell inside an open PR"));
    const axis = s("g", {},
      s("line", { class: "dac-axis", x1: LX, x2: LX + LW, y1: AY, y2: AY }),
      ...DAYS.flatMap(([d, t]) => [
        s("line", { class: "dac-axis", x1: xt(t), x2: xt(t), y1: AY, y2: AY + 8 }),
        s("text", { class: "dac-day", x: xt(t) + 4, y: AY + 24 }, d)]));

    const PX = 2, CAP = 80; // pixels per changed line; taller bars are cut with a break mark
    const sizes = PRS.map(p => p[4] + p[5]).sort((a, b) => a - b);
    const medSize = sizes[sizes.length >> 1];
    const sizePanel = s("g", { class: "dac-pnl size" },
      s("text", { class: "dac-cap", x: LX, y: ZY - CAP - 26 }, "LINES CHANGED PER REFRESH · ABOVE = ADDED · BELOW = REMOVED · ",
        s("tspan", { class: "n" }, `median ${medSize}`)),
      s("line", { class: "dac-zero", x1: LX, x2: LX + LW, y1: ZY, y2: ZY }),
      ...PRS.map(([n, st, a, , add, del, what]) => s("g", { class: `dac-bar${n === HOT || n === BIG ? " hot" : ""}` },
        s("title", {}, `#${n} · +${add} −${del} · ${what}`),
        s("rect", { class: "dac-add", x: xt(a) - 6, y: ZY - Math.min(CAP, add * PX), width: 12, height: Math.min(CAP, add * PX) }),
        s("rect", { class: "dac-del", x: xt(a) - 6, y: ZY, width: 12, height: Math.min(CAP, del * PX) }),
        add * PX > CAP ? s("path", { class: "dac-brk", d: `M${xt(a) - 9},${ZY - CAP + 8} l18,-6` }) : null,
        del * PX > CAP ? s("path", { class: "dac-brk", d: `M${xt(a) - 9},${ZY + CAP - 8} l18,-6` }) : null,
        n === HOT ? s("rect", { class: "dac-ring", x: xt(a) - 12, y: ZY - 20, width: 24, height: 30, rx: 5 }) : null)),
      s("text", { class: "dac-ann", x: xt(PRS[2][2]) + 16, y: ZY + 50 },
        s("tspan", { class: "b" }, "#20927 +67 −426 (bars cut)"), " · retired Activity and SQLite claims removed"),
      s("text", { class: "dac-ann", x: xt(PRS[13][2]) - 22, y: ZY + 50, "text-anchor": "end" },
        s("tspan", { class: "b" }, "#22392 +7 −2"), " · local webhook poller"));

    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const SRC = ".github/workflows/self-care-data-acquisition-audit.md";
    const blob = r => `https://github.com/githubnext/gh-cao/blob/${SHA}/${SRC}?plain=1#${r}`;
    const gate = { kind: "yaml", title: "self-care-data-acquisition-audit.md · skip-if-match", href: blob("L30"), first: 30, mark: [30, 30], file: SRC,
      note: "While a refresh PR from this worker is open, the next run stops at pre-activation: those are the 6 short green runs.",
      lines: ["  skip-if-match: 'is:pr is:open \"gh-aw-workflow-id: self-care-data-acquisition-audit\" in:body'"] };
    const contract = { kind: "markdown", title: "self-care-data-acquisition-audit.md · when to write", href: blob("L100-L102"), first: 100, mark: [102, 102], file: SRC,
      note: "Write only on a material change, and add one dated ledger row when it does; otherwise noop.",
      lines: [
        "Read `/tmp/gh-aw/agent/control-precompute.json` first. This worker is authorized only when its precomputed `target_repo` is exactly `githubnext/gh-cao` and its precomputed `safe_output_mode` is `live`. If either condition is false, call `noop` once with the denied scope and stop without investigating or changing files.",
        "",
        "Re-audit the target repository and update `specs/data-acquisition-audit.md` only when its material findings have changed. When you make a material update, also add one dated row to its refresh ledger `specs/data-acquisition-audit-history.md`. Those two files are the only files you may change.",
      ] };
    const outputs = { kind: "yaml", title: "self-care-data-acquisition-audit.md · safe-outputs", href: blob("L86-L95"), first: 86, mark: [89, 95], file: SRC,
      note: "One draft PR per run, limited to the audit and its ledger. All 15 PRs touched exactly those two files.",
      lines: [
        "safe-outputs:",
        "  create-pull-request:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[data-acquisition-audit] \"",
        "    draft: true",
        "    max: 1",
        "    if-no-changes: ignore",
        "    allowed-files:",
        "      - \"specs/data-acquisition-audit.md\"",
        "      - \"specs/data-acquisition-audit-history.md\"",
      ] };
    const example = { kind: "pull", title: "#22392 [data-acquisition-audit] Add local webhook poller to data acquisition audit",
      href: "https://github.com/githubnext/gh-cao/pull/22392", first: 1,
      lines: ["The data acquisition audit omitted the operator-run `cao-webhook-gateway local` poller. It makes a real GitHub read path that the inventory, bottleneck table, and request-relationship diagram did not cover."],
      outcome: "Merged 2026-12-10 · 1.3 h after opening · +7 −2 in 2 files (audit + one ledger row)",
      note: "Adds the poller's identity and events reads to the inventory, the bottleneck table and the Mermaid request diagram." };

    const el = h("section", { class: "slide dac", "data-step": "0" },
      h("header", {},
        kicker("Server and data · data-acquisition audit worker"),
        h("h2", {}, "All twenty-eight audit runs went green; thirteen changed the inventory"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["runs green", `${RUNS.length}/${RUNS.length}`], ["refresh PRs merged", `${merged.length}/${PRS.length}`], ["h median to merge", median.toFixed(1)]] })),
      h("div", { class: "dac-kpis", "aria-hidden": "true" },
        h("div", { class: "dac-kpi green" }, h("b", {}, `${RUNS.length}/${RUNS.length}`), h("span", {}, "runs green · 0 failed")),
        h("div", { class: "dac-kpi agent" }, h("b", {}, String(nP)), h("span", {}, `opened a PR · ${nN} no change · ${nS} skipped`)),
        h("div", { class: "dac-kpi merged" }, h("b", {}, `${merged.length}/${PRS.length}`), h("span", {}, "refresh PRs merged")),
        h("div", { class: "dac-kpi time" }, h("b", {}, `${median.toFixed(1)} h`), h("span", {}, "median open → merge"))),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `${RUNS.length} data-acquisition audit runs, all successful: ${nP} opened a refresh pull request, ${nN} ran the agent and found no material change, ${nS} were skipped while a refresh was still open. ${merged.length} of ${PRS.length} refreshes merged, median ${median.toFixed(1)} hours; most changed about ${medSize} lines.` },
        s("text", { class: "dac-cap green", x: LX, y: RY - 40 }, `RUNS · ONE DOT PER RUN · `, s("tspan", { class: "n" }, `${RUNS.length} OF ${RUNS.length} GREEN`)),
        s("text", { class: "dac-cap split", x: LX, y: RY - 40 }, "THE SAME 28 RUNS, BY WHAT THEY DID"),
        s("g", { transform: `translate(${LX + 560} ${RY - 52})` },
          s("circle", { class: "dac-sw P", cx: 8, cy: 6, r: 8 }),
          s("text", { class: "dac-leg", x: 24, y: 12 }, s("tspan", { class: "n" }, String(nP)), " opened a refresh PR"),
          s("circle", { class: "dac-sw N", cx: 318, cy: 6, r: 8 }),
          s("text", { class: "dac-leg", x: 334, y: 12 }, s("tspan", { class: "n" }, String(nN)), " agent ran, no material change"),
          s("circle", { class: "dac-sw S", cx: 718, cy: 6, r: 8 }),
          s("text", { class: "dac-leg", x: 734, y: 12 }, s("tspan", { class: "n" }, String(nS)), " skipped: PR still open")),
        ...runs, prPanel, axis, sizePanel),
      h("div", { class: "dac-ev" }, evidenceButton(gate), evidenceButton(contract), evidenceButton(outputs), evidenceButton(example)),
      h("p", { class: "dac-card" },
        h("b", {}, "#22392"), " · ", h("code", {}, "specs/data-acquisition-audit.md"), " + one ledger row · adds the local webhook poller's ",
        h("code", {}, "/repos"), " and ", h("code", {}, "/events"), " reads · merged in 1.3 h.",
        h("span", { class: "dac-lim" }, "Not measured: whether the inventory is complete. 2 refreshes closed unmerged with no recorded reason; 28 green runs are not 28 outputs.")),
      h("p", { class: "dac-foot" },
        "Green only says a run finished. The work is ", h("b", {}, `${merged.length} merged refreshes`), ", each a small dated change."));

    const TOTAL = 4;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      `${RUNS.length} runs on one time axis, one dot each: every one ended green, none failed.`,
      `The same runs by what they did: ${nP} opened a refresh pull request, ${nN} ran the agent and found nothing material, ${nS} stopped before the agent.`,
      `Refresh PRs on the same axis: ${merged.length} of ${PRS.length} merged, median ${median.toFixed(1)} h; all ${nS} skipped runs fell while a refresh was still open, and nothing ran Dec 4–8.`,
      `Lines changed per refresh: most are around ${medSize} lines; one, #20927, removed 426 lines of retired Activity and SQLite claims.`,
      "Example #22392 adds the local webhook poller's reads in +7 −2 lines, merged in 1.3 h. Completeness of the inventory is not measured.",
    ];
    return {
      id: "data-acquisition-audit",
      group: "server",
      el,
      notes: `What: The data-acquisition audit worker ran ${RUNS.length} times and every run was green, but only ${nP} opened a refresh pull request; ${nN} ran the agent and found no material change, and ${nS} were skipped because the previous refresh was still open. ${merged.length} of ${PRS.length} refreshes merged with a median of ${median.toFixed(1)} hours.\nWhy: CAO reads GitHub through many paths, and each new collector adds calls and rate-limit risk; this worker keeps specs/data-acquisition-audit.md current and adds one dated ledger row whenever it changes.\nWhen: Typical refreshes change about ${medSize} lines, naming one new read path such as the local webhook poller; one, #20927, removed 426 lines of retired claims. Nothing ran from Dec 4 to Dec 8, when the orchestrator failed closed.\nMeasured: workflow runs and PRs titled [data-acquisition-audit] opened 2026-11-11 to 2026-12-11, snapshot 2026-12-11. Run counts are not output; whether the inventory is complete is not measured.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the data-acquisition audit worker ran ${RUNS.length} times, all successful: ${nP} runs opened a refresh pull request, ${nN} ran the agent without a material change and ${nS} were skipped while a refresh was open. ${merged.length} of ${PRS.length} refreshes merged (median ${median.toFixed(1)} h).`,
        blocks: [
          { type: "table", caption: "Refresh pull requests (creation cohort, snapshot 2026-12-11)", columns: ["PR", "State", "Hours open", "Lines", "Recorded"],
            rows: PRS.map(([n, st, a, b, add, del, what]) => [`#${n}`, st === "M" ? "merged" : "closed", (b - a).toFixed(1), `+${add} −${del}`, what]) },
          { type: "text", text: `Runs by outcome: ${nP} opened a PR, ${nN} agent runs with no material change, ${nS} skipped at pre-activation while a refresh PR was open. Every PR changed only the audit and its refresh ledger. No runs from Dec 4 to Dec 8. Completeness of the inventory is not measured.` },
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
