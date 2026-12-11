// dashboard-performance (dashboard band, Release): Scenario console. Three real dispatches replay against the
// worker's own prompt gates: Dec 1 stops at the complete-baseline gate, Dec 11 passes it and stops at the
// after-change proof, Nov 27 crashes and reports nothing. Then a unit tally of all 33 failure reports in the window.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:05Z); refresh plan in ../refresh/dashboard-performance.md.
window.CracktroDeck.slide({
  id: "dashboard-performance",
  css: `
    .dp { color: #f0f6fc; }
    .dp header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .dp h2 { margin: 12px 0 14px; max-width: 1640px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .dp .ck-kicker { color: #79c0ff; }
    .dp .ck-measured { text-align: left; }
    .dp-panel { position: absolute; border: 1.5px solid #30363d; border-radius: 14px; background: #0d1117e6;
      transition: opacity .5s, transform .5s, border-color .5s; }
    .dp-panel .pt { position: absolute; left: 20px; right: 20px; top: 12px; display: flex; align-items: center; gap: 12px;
      color: #8b949e; font: 600 17px/1.3 var(--mono); letter-spacing: .06em; }
    .dp-panel .pt b { color: #cae8ff; font-weight: 650; }
    .dp-panel .pt .evb { margin-left: auto; }
    .dp-scen { left: 110px; top: 362px; width: 380px; height: 360px; }
    .dp-card { position: absolute; left: 16px; right: 16px; height: 88px; padding: 10px 14px; box-sizing: border-box;
      border: 1.5px solid #30363d; border-radius: 10px; background: #161b22; opacity: .45; transition: opacity .4s, border-color .4s, background .4s; }
    .dp-card.seen { opacity: .8; }
    .dp-card.on { opacity: 1; border-color: #79c0ff; background: #0c2d6b55; }
    .dp-card button.pick { all: unset; cursor: pointer; display: block; width: 280px; }
    .dp-card button.pick:focus-visible { outline: 2px solid #79c0ff; outline-offset: 4px; border-radius: 4px; }
    .dp-card .d { color: #8b949e; font: 600 15px/1.2 var(--mono); letter-spacing: .04em; }
    .dp-card .t { margin-top: 4px; color: #f0f6fc; font: 650 19px/1.25 var(--sans); }
    .dp-card .o { margin-top: 3px; font: 600 15px/1.2 var(--mono); color: #ffa198; }
    .dp-card .o.rep { color: #e3b341; }
    .dp-term { left: 520px; top: 362px; width: 740px; height: 360px; background: #010409f2; }
    .dp-term .pt i { width: 12px; height: 12px; border-radius: 50%; background: #484f58; display: inline-block; }
    .dp-term .pt i:nth-child(1) { background: #f85149aa; } .dp-term .pt i:nth-child(2) { background: #d29922aa; } .dp-term .pt i:nth-child(3) { background: #2ea043aa; }
    .dp-term .pt span { margin-left: 8px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .dp-term .scr { position: absolute; left: 22px; right: 22px; top: 50px; bottom: 14px; overflow: hidden;
      color: #c9d1d9; font: 500 18px/27px var(--mono); }
    .dp-term .ln { display: block; white-space: pre-wrap; opacity: 0; transform: translateY(4px); transition: opacity .18s, transform .18s; }
    .dp-term .ln.on { opacity: 1; transform: none; }
    .dp-term .cmd { color: #79c0ff; }
    .dp-term .ok { color: #7ee787; }
    .dp-term .bad { color: #ffa198; }
    .dp-term .gate { color: #f0f6fc; font-weight: 700; }
    .dp-term .q { color: #e3b341; padding-left: 2ch; }
    .dp-term .dim { color: #8b949e; }
    .dp-gates { left: 1290px; top: 362px; width: 520px; height: 360px; }
    .dp-gate { position: absolute; left: 16px; right: 16px; height: 66px; display: grid; grid-template-columns: 30px 1fr 112px 40px;
      align-items: center; gap: 10px; border-bottom: 1px solid #21262d; }
    .dp-gate .n { color: #8b949e; font: 700 20px var(--mono); }
    .dp-gate .g { color: #c9d1d9; font: 550 18px/1.22 var(--sans); }
    .dp-gate .g small { display: block; color: #8b949e; font: 500 14px var(--mono); }
    .dp-stamp { justify-self: end; padding: 4px 8px; border: 2px solid #484f58; border-radius: 6px; color: #8b949e;
      font: 800 15px/1 var(--mono); letter-spacing: .06em; transform: rotate(-3deg); transition: all .3s; }
    .dp-stamp.stop { border-color: #f85149; color: #ffa198; background: #2d1214; }
    .dp-stamp.pass { border-color: #2ea043; color: #7ee787; background: #12261e; }
    .dp-stamp.held { border-color: #79c0ff; color: #cae8ff; background: #0c2d6b66; }
    .dp-stamp.rep { border-color: #d29922; color: #e3b341; background: #2b230d; }
    .dp-stamp.none { border-style: dashed; }
    .dp-tally { left: 110px; top: 742px; width: 1700px; height: 212px; }
    .dp-tally svg { position: absolute; left: 20px; top: 46px; width: 1660px; height: 160px; overflow: visible; }
    .dp-tally .u { rx: 4; }
    .dp-tally .why { fill: #d29922; } .dp-tally .why.b { fill: #e3b341; } .dp-tally .why.c { fill: #bb8009; } .dp-tally .why.d { fill: #9e6a03; }
    .dp-tally .mute { fill: #6e7681; } .dp-tally .crash { fill: #f85149; }
    .dp-tally .inv { fill: none; stroke: #f85149; stroke-width: 2.5; stroke-dasharray: 4 3; }
    .dp-tally .rl { fill: #f0f6fc; font: 750 24px var(--mono); }
    .dp-tally .rs { fill: #8b949e; font: 500 15px var(--sans); }
    .dp-tally .cl { fill: #c9d1d9; font: 500 15px var(--mono); }
    .dp-tally .tick { stroke: #484f58; stroke-width: 1.5; }
    .dp-tally .big { fill: #e3b341; font: 800 22px var(--sans); }
    .dp-hide { opacity: 0; transform: translateY(14px); visibility: hidden; }
    .dp[data-step="2"] .dp-tally, .dp[data-step="3"] .dp-tally { opacity: 1; transform: none; visibility: visible; }
    .dp-foot { position: absolute; left: 110px; right: 110px; top: 972px; display: flex; align-items: flex-start; gap: 14px;
      color: #8b949e; font: 500 18px/1.35 var(--mono); opacity: 0; visibility: hidden; transition: opacity .5s; }
    .dp-foot b { color: #c9d1d9; }
    .dp[data-step="3"] .dp-foot { opacity: 1; visibility: visible; }
    @media (prefers-reduced-motion: reduce) { .dp-panel, .dp-card, .dp-stamp, .dp-term .ln, .dp-foot { transition: none; } }
    body.light .dp-panel { background: #ffffffee; border-color: #d0d7de; }
    body.light .dp-panel .pt b { color: #0969da; }
    body.light .dp-card { background: #f6f8fa; border-color: #d0d7de; }
    body.light .dp-card.on { background: #ddf4ff; border-color: #0969da; }
    body.light .dp-card .t, body.light .dp-gate .g { color: #24292f; }
    body.light .dp-card .d, body.light .dp-gate .n, body.light .dp-gate .g small { color: #57606a; }
    body.light .dp-card .o { color: #cf222e; } body.light .dp-card .o.rep { color: #9a6700; }
    body.light .dp-term { background: #f6f8faf2; }
    body.light .dp-term .scr { color: #24292f; }
    body.light .dp-term .cmd { color: #0550ae; } body.light .dp-term .ok { color: #1a7f37; }
    body.light .dp-term .bad { color: #cf222e; } body.light .dp-term .gate { color: #24292f; }
    body.light .dp-term .q { color: #9a6700; } body.light .dp-term .dim { color: #57606a; }
    body.light .dp-gate { border-color: #d0d7de; }
    body.light .dp-stamp { color: #57606a; border-color: #afb8c1; }
    body.light .dp-stamp.stop { color: #cf222e; border-color: #cf222e; background: #ffebe9; }
    body.light .dp-stamp.pass { color: #1a7f37; border-color: #1a7f37; background: #dafbe1; }
    body.light .dp-stamp.held { color: #0550ae; border-color: #0969da; background: #ddf4ff; }
    body.light .dp-stamp.rep { color: #9a6700; border-color: #bf8700; background: #fff8c5; }
    body.light .dp-tally .rl { fill: #24292f; } body.light .dp-tally .rs { fill: #57606a; }
    body.light .dp-tally .cl { fill: #24292f; } body.light .dp-tally .big { fill: #9a6700; }
    body.light .dp-tally .mute { fill: #8c959f; } body.light .dp-tally .crash, body.light .dp-tally .inv { fill: #cf222e; stroke: #cf222e; }
    body.light .dp-tally .inv { fill: none; }
    body.light .dp-foot b { color: #24292f; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const RUNS = { total: 1706, success: 431, failure: 159, cancelled: 1113 };
    const fmt = n => n.toLocaleString("en-US");

    // The worker's own prompt rules, in the order a dispatch meets them.
    const GATES = [
      { n: 1, label: "Complete baseline", sub: "all 3 personas · L172", evidence: {
        kind: "yaml", title: "self-care-dashboard-performance.md · no complete baseline, stop", file: ".github/workflows/self-care-dashboard-performance.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-performance.md?plain=1#L172", first: 172, mark: [172],
        lines: ["2. If the baseline produced no complete summary for all three personas, upload any collected evidence, call `noop` with the exact blocker, and stop."],
        note: "The prompt makes a complete CFO, CTO and CSO Lighthouse baseline a precondition. In this window the agent submitted report_incomplete with the blocker, which gh-aw files as a failure-report issue." } },
      { n: 2, label: "Never invent a saving", sub: "ROI from evidence only · L180", evidence: {
        kind: "yaml", title: "self-care-dashboard-performance.md · ROI only from available evidence", file: ".github/workflows/self-care-dashboard-performance.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-performance.md?plain=1#L180", first: 180, mark: [180],
        lines: ["Give each candidate a stable fingerprint formed from persona, Lighthouse audit or metric ID, and the responsible source path. Estimate ROI only from available evidence: use Lighthouse estimated savings or metric deficit as impact, and production files, component touchpoints, validation scope, and regression risk as effort. Never invent a numeric saving. Rank candidates by highest evidence-backed impact per unit of effort, then by lower regression risk, fewer production files, and fingerprint ascending. Candidates without comparable numeric evidence rank below candidates with it."],
        note: "Impact must come from Lighthouse estimated savings or a measured metric deficit." } },
      { n: 3, label: "After-change proof", sub: "no persona −0.02 · L200", evidence: {
        kind: "yaml", title: "self-care-dashboard-performance.md · improvement and no regression required", file: ".github/workflows/self-care-dashboard-performance.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-performance.md?plain=1#L200", first: 200, mark: [200],
        lines: ["Require the selected metric or audit to improve, the performance budget suite to pass, and no persona's Lighthouse performance score to regress by more than 0.02 absolute score points. Then run, from `dashboard/site`, `npm run typecheck`, `npm run lint`, `npm test`, and `npm run test:e2e`. Review the final diff and scan changed files for secrets."],
        note: "A second Lighthouse run after the change must show the improvement before any PR." } },
      { n: 4, label: "No proof, no PR", sub: "report instead · L206", evidence: {
        kind: "yaml", title: "self-care-dashboard-performance.md · noop when improvement is not measurable", file: ".github/workflows/self-care-dashboard-performance.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-performance.md?plain=1#L206", first: 206, mark: [206],
        lines: ["Call `noop` exactly once after updating memory when no actionable non-duplicate candidate exists, the change boundary cannot contain the fix, improvement is not measurable, a persona regresses, or validation fails. Never finish with only a textual response."],
        note: "The exit the worker took 21 times in this window, as report_incomplete." } },
    ];

    // Three real dispatches. Lines replay what the failure report and run record say; reasons are agent-declared.
    const SCEN = [
      { id: "a", date: "Dec 1 · run 46579115396", title: "Baseline only 18 of 24", outcome: "reported incomplete", rep: true,
        stamps: [["stop", "STOPPED", 5], null, null, ["rep", "REPORTED", 7]],
        evidence: { kind: "issue", title: "#22033 [aw] SelfCare / Dashboard Performance: reported incomplete result",
          href: "https://github.com/githubnext/gh-cao/issues/22033", first: 1,
          lines: ["### What happened", "", "**SelfCare / Dashboard Performance** reported incomplete result."],
          outcome: "Closed",
          note: "Reported reason (agent-declared, unverified): \"The performance baseline is incomplete: exit code 1, failed summary, and only 18 of 24 scenarios recorded. All six populated-mobile CFO, CTO, and CSO scenarios are missing. No dashboard code was changed and no pull request was created.\" Run 46579115396, pi engine routed to gpt-6.1-sol high, about 19 AIC.",
          source: { kind: "yaml", title: "self-care-dashboard-performance.md · baseline step records its exit code and never fails the job", file: ".github/workflows/self-care-dashboard-performance.md",
            href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-performance.md?plain=1#L149-L158", first: 149, mark: [156, 158],
            lines: ["  - name: Collect baseline performance evidence", "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}", "    run: |", "      set +e", "      evidence_root=\"$GITHUB_WORKSPACE/self-care-dashboard-performance-evidence\"", "      mkdir -p \"$evidence_root\"", "      DASHBOARD_PERFORMANCE_OUTPUT_DIR=\"$evidence_root/before\" \\", "        npm --prefix dashboard/site run test:performance", "      printf '%s\\n' \"$?\" > \"$evidence_root/baseline-exit-code\"", "      exit 0"],
            note: "The baseline never blocks the agent: it writes its exit code for the agent to judge." } },
        lines: [
          ["cmd", "$ npm run test:performance   → before/"],
          ["bad", "  scenarios recorded   18 / 24"],
          ["bad", "  missing  populated-mobile CFO · CTO · CSO"],
          ["bad", "  summary.json failed · baseline-exit-code 1"],
          ["gate", "gate 1 · complete baseline ............ STOPPED"],
          ["cmd", "$ safeoutputs report_incomplete"],
          ["q", "\"The performance baseline is incomplete: exit code 1, failed summary, and only 18 of 24 scenarios recorded.\""],
          ["dim", "  pull request: none · Lighthouse score claimed: none"],
        ] },
      { id: "b", date: "Dec 11 · run 48675801433", title: "After-change run can't build", outcome: "reported incomplete", rep: true,
        stamps: [["pass", "PASSED", 3], ["held", "HELD", 3], ["stop", "STOPPED", 7], ["rep", "REPORTED", 9]],
        evidence: { kind: "issue", title: "#22442 [aw] SelfCare / Dashboard Performance: reported incomplete result",
          href: "https://github.com/githubnext/gh-cao/issues/22442", first: 1,
          lines: ["### What happened", "", "**SelfCare / Dashboard Performance** reported incomplete result."],
          outcome: "Open",
          note: "Reported reason (agent-declared, unverified): \"Required after-change Lighthouse validation could not start: the site build failed to download Go 1.27.3 because proxy.golang.org failed TLS certificate name validation. No measurable improvement or pull request was produced.\" Run 48675801433, pi engine routed to gpt-6.1-sol high, about 83 AIC. #22349 (Dec 9) reports the same block." },
        lines: [
          ["cmd", "$ npm run test:performance   → before/"],
          ["ok", "  baseline accepted"],
          ["gate", "gate 1 · complete baseline ............ PASSED"],
          ["cmd", "$ npm run test:performance   → after/"],
          ["bad", "  site build: download Go 1.27.3"],
          ["bad", "  proxy.golang.org: TLS certificate name invalid"],
          ["gate", "gate 3 · after-change proof ........... STOPPED"],
          ["cmd", "$ safeoutputs report_incomplete"],
          ["q", "\"No measurable improvement or pull request was produced.\""],
        ] },
      { id: "c", date: "Nov 27 · 7 runs in 24 h", title: "Engine driver crashes", outcome: "no report · #21657 open", rep: false,
        stamps: [null, null, null, ["stop", "SILENT", 4]],
        evidence: { kind: "issue", title: "#21657 SelfCare / Dashboard Performance: driver SIGABRT before terminal safe output",
          href: "https://github.com/githubnext/gh-cao/issues/21657", first: 1,
          lines: ["**SelfCare / Dashboard Performance** (`self-care-dashboard-performance`) crashed in the engine driver in 7 failed runs in the last 24 hours. The driver exited with code 134 (SIGABRT) before any terminal safe output was recorded, so the agent produced no result. The signature is a driver crash, not a reported incomplete result. This is the P0 bucket from the consolidated failure report created by this run."],
          outcome: "Open since 2026-11-27",
          note: "Filed by the failures investigator. No stderr was captured, so the root cause is unverified. Five failure reports in the window carry the driver-crash signature." },
        lines: [
          ["cmd", "$ pi --engine-driver …"],
          ["bad", "  driver exited 134 (SIGABRT)"],
          ["bad", "  no terminal safe output recorded"],
          ["dim", "  no reason, no evidence upload, no report"],
          ["gate", "gates ................................. never reached"],
          ["dim", "  the investigator had to infer what happened: #21657"],
        ] },
    ];

    let step = 0, scen = 0, start = 0, shown = -1, seen = new Set([0]);
    const TOTAL = 3, STEP_SCEN = [0, 1, 2, 2];
    const reduced = () => !!window.CracktroDeck.reducedMotion?.();

    const cards = SCEN.map((sc, i) => {
      const pick = h("button", { class: "pick", type: "button", "aria-label": `Replay ${sc.date}: ${sc.title}` },
        h("div", { class: "d" }, sc.date), h("div", { class: "t" }, sc.title),
        h("div", { class: `o${sc.rep ? " rep" : ""}` }, sc.outcome));
      pick.addEventListener("click", () => { seen.add(i); select(i); });
      const eb = evidenceButton(sc.evidence);
      Object.assign(eb.style, { position: "absolute", right: "10px", top: "10px" });
      return h("div", { class: "dp-card", style: `top:${52 + i * 100}px` }, pick, eb);
    });
    const scenPanel = h("div", { class: "dp-panel dp-scen" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "THREE DISPATCHES"), " · replay")), ...cards);

    const ttl = h("span", {}, "");
    const scr = h("div", { class: "scr", role: "log", "aria-live": "off" });
    const term = h("div", { class: "dp-panel dp-term" }, h("div", { class: "pt" }, h("i"), h("i"), h("i"), ttl), scr);

    const stamps = [];
    const gates = h("div", { class: "dp-panel dp-gates" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "THE WORKER'S OWN GATES"), " · prompt")),
      ...GATES.map((g, i) => {
        const st = h("span", { class: "dp-stamp none" }, "—");
        stamps.push(st);
        return h("div", { class: "dp-gate", style: `top:${50 + i * 74}px` },
          h("span", { class: "n" }, String(g.n)), h("div", { class: "g" }, g.label, h("small", {}, g.sub)), st, evidenceButton(g.evidence));
      }));

    // Tally: one square per failure-report issue filed in the window (33).
    const U = 30, G = 6;
    const WHY = [["", 13, "baseline incomplete"], ["b", 2, "env limits"], ["c", 4, "infra errors"], ["d", 2, "after-change TLS"]];
    const SILENT = [["crash", 5, "driver crash"], ["mute", 5, "before agent"], ["mute", 1, "failed"]];
    const row = (y, groups, base) => {
      const out = []; let x = 250;
      for (const [cls, n, label] of groups) {
        const x0 = x;
        for (let k = 0; k < n; k++) { out.push(s("rect", { class: `u ${base} ${cls}`, x, y, width: U, height: U })); x += U + G; }
        out.push(s("line", { class: "tick", x1: x0, x2: x - G, y1: y + U + 6, y2: y + U + 6 }));
        const lbl = `${n} ${label}`;
        out.push(s("text", { class: "cl", x: x0, y: y + U + 24 }, lbl));
        x = Math.max(x - G, x0 + lbl.length * 11) + 28;
      }
      return { out, x };
    };
    const r1 = row(4, WHY, "why"), r2 = row(86, SILENT, "");
    const tally = h("div", { class: "dp-panel dp-tally dp-hide" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "33 FAILURE REPORTS"), " · Nov 11 → Dec 11 · one square each")),
      s("svg", { viewBox: "0 0 1660 160", role: "img",
        "aria-label": "33 failure-report issues in the window. 21 are the worker reporting incomplete with a reason: 13 baseline incomplete, 2 environment limits, 4 infrastructure_error, 2 after-change TLS failures. 11 carry no reason: 5 driver crashes, 5 failed before the agent started, 1 failed. One investigator issue, #21657, remains open. No report claims a Lighthouse score." },
        s("text", { class: "rl", x: 0, y: 26 }, "21 said why"), s("text", { class: "rs", x: 0, y: 48 }, "report_incomplete + reason"),
        ...r1.out,
        s("text", { class: "rl", x: 0, y: 108 }, "11 said nothing"), s("text", { class: "rs", x: 0, y: 130 }, "crash or no agent"),
        ...r2.out,
        s("rect", { class: "u inv", x: r2.x, y: 86, width: U, height: U }),
        s("text", { class: "cl", x: r2.x, y: 86 + U + 24 }, "+1 investigator #21657 (open)"),
        s("text", { class: "big", x: 1660, y: 26, "text-anchor": "end" }, "0 invented scores"),
        s("text", { class: "rs", x: 1660, y: 48, "text-anchor": "end" }, "0 performance PRs")));

    const pr = { evidence: {
      kind: "pull", title: "#14464 [self-care:dashboard-performance] Minify inlined dashboard stylesheets to reduce shipped CSS bytes",
      href: "https://github.com/githubnext/gh-cao/pull/14464", first: 1,
      lines: ["Lighthouse's \"Minify CSS\" audit scored **0.5** (est. ~6 KiB savings) for all three deterministic personas (CFO, CTO, CSO) because `primerStylesheet()` and `notificationStylesheet()` in `dashboard/site/src/styles.js` return large, whitespace-heavy CSS template literals that are injected verbatim into an inline `<style>` element on every page load."],
      outcome: "Merged 2026-09-28 · about 4 h after opening",
      note: "What a passing dispatch produces: Minify CSS 0.5 → 1.0 for CFO, CTO and CSO with overall scores unchanged inside the 0.02 tolerance; +46/−2 in 1 file. All time the worker has 4 labelled PRs: 3 merged (the last on 2026-09-30), 1 closed.",
    } };
    const conc = { evidence: {
      kind: "yaml", title: "self-care-dashboard-performance.md · a newer dispatch cancels the one in progress", file: ".github/workflows/self-care-dashboard-performance.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-performance.md?plain=1#L80-L82", first: 80, mark: [82],
      lines: ["  group: \"${{ github.workflow }}-${{ inputs.target_repo }}\"", "  job-discriminator: ${{ github.run_id }}", "  cancel-in-progress: true"],
      note: "1,113 of 1,706 runs in the window were cancelled after a median 18.9 min (p10 15.9, p90 25.1). This setting is a likely cause; it is not classified per run.",
    } };

    const el = h("section", { class: "slide dp", "data-step": "0" },
      h("header", {},
        kicker("Dashboard code health · SelfCare / Dashboard Performance · pi"),
        h("h2", {}, "The performance worker reports \u201cincomplete\u201d rather than inventing a Lighthouse score"),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11",
          values: [["PRs this window", 0], ["incomplete reports", 21], ["cancelled runs", `${fmt(RUNS.cancelled)} of ${fmt(RUNS.total)}`]] })),
      scenPanel, term, gates, tally,
      h("footer", { class: "dp-foot" }, evidenceButton(pr.evidence), evidenceButton(conc.evidence),
        h("span", {}, h("b", {}, "Runs are not work"), `: ${fmt(RUNS.cancelled)} of ${fmt(RUNS.total)} dispatches cancelled after a median 19 min, likely by the next dispatch (cause not classified). Reasons are agent-declared. A pass looks like `,
          h("b", {}, "#14464"), ": Minify CSS 0.5 → 1.0 on all three personas; last merge Sep 30.")));

    const paint = (n) => {
      const sc = SCEN[scen];
      [...scr.children].forEach((ln, i) => ln.classList.toggle("on", i < n));
      sc.stamps.forEach((st, i) => {
        const [cls, txt] = st && n >= st[2] ? st : ["none", "—"];
        stamps[i].className = `dp-stamp ${cls}`; stamps[i].textContent = txt;
      });
    };
    function select(i, instant) {
      scen = i; shown = -1;
      const sc = SCEN[i];
      cards.forEach((c, k) => { c.classList.toggle("on", k === i); c.classList.toggle("seen", seen.has(k)); });
      ttl.textContent = `${sc.date} · replay`;
      scr.replaceChildren(...sc.lines.map(([k, t]) => h("span", { class: `ln ${k}` }, t)));
      start = window.CracktroDeck.now();
      if (instant || reduced()) { shown = sc.lines.length; paint(shown); } else paint(0);
    }
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step);
      for (let q = 0; q <= STEP_SCEN[step]; q++) seen.add(q);
      select(STEP_SCEN[step], instant);
    };

    const STEPS = [
      "December 1: the baseline Lighthouse run records only 18 of 24 scenarios, so the worker stops at its first gate and submits report_incomplete with the exact blocker; no PR, no score.",
      "December 11: the baseline passes, but the after-change run cannot build because a Go download fails TLS validation; with no proof of improvement the worker stops at gate 3 and reports instead of guessing.",
      "November 27: the engine driver crashes with SIGABRT and nothing is reported. Of 33 failure reports in the window, 21 are the worker explaining why it stopped and 11 say nothing; none claims a Lighthouse score.",
      `Limits: ${fmt(RUNS.cancelled)} of ${fmt(RUNS.total)} runs were cancelled after a median 19 minutes, likely by the next dispatch; runs are not work and the reasons are agent-declared. A passing dispatch looks like #14464, merged on September 28.`,
    ];
    return {
      id: "dashboard-performance",
      group: "dashboard",
      el,
      notes: `What: In this window the dashboard-performance worker opened 0 PRs; 21 times it stopped and reported incomplete with a reason instead of guessing a Lighthouse saving.\nWhy: Its prompt requires a complete three-persona baseline, ROI only from measured evidence, and an after-change Lighthouse run with no persona regressing by more than 0.02; when any is missing it must not open a PR. The blockers were environmental: an incomplete baseline (13 reports), runner limits, infrastructure errors and a Go TLS download failure.\nWhen: Every live dispatch from 2026-11-11 to 2026-12-11; no runs on Dec 4–8 during the orchestrator credential outage. Driver crashes (#21657, opened 2026-11-27) remain open and report nothing.\nMeasured: ${RUNS.total} runs of self-care-dashboard-performance created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:05Z: ${RUNS.success} success, ${RUNS.failure} failure, ${RUNS.cancelled} cancelled (median 18.9 min). 33 failure-report issues in the window, classified by title and agent-declared reason. Labelled PRs all time: 3 merged, 1 closed, none in the window. Runs are not work.`,
      reading: {
        summary: `No performance PRs from 2026-11-11 to 2026-12-11: ${fmt(RUNS.cancelled)} of ${fmt(RUNS.total)} runs were cancelled, and 21 failure reports say the worker stopped because its evidence was incomplete, so it reported incomplete instead of inventing a Lighthouse score.`,
        blocks: [
          { type: "table", caption: "Three dispatches against the worker's gates",
            columns: ["Dispatch", "Gate 1 complete baseline", "Gate 3 after-change proof", "Result"],
            rows: [["Dec 1, run 46579115396 (#22033)", "stopped: 18 of 24 scenarios, exit 1", "not reached", "report_incomplete with reason"],
              ["Dec 11, run 48675801433 (#22442)", "passed", "stopped: Go 1.27.3 download failed TLS validation", "report_incomplete with reason"],
              ["Nov 27, 7 runs (#21657)", "not reached", "not reached", "driver SIGABRT, nothing reported"]] },
          { type: "table", caption: "33 failure-report issues, 2026-11-11..2026-12-11",
            columns: ["Kind", "Issues"],
            rows: [["Reported incomplete: baseline incomplete", "13"], ["Reported incomplete: environment limits", "2"],
              ["Reported incomplete: infrastructure_error", "4"], ["Reported incomplete: after-change Go TLS failure", "2"],
              ["Engine driver crashed", "5"], ["Failed before the agent started", "5"], ["Failed", "1"], ["Investigator issue #21657 (open)", "1"]] },
          { type: "code", text: "2. If the baseline produced no complete summary for all three personas, upload any collected evidence, call `noop` with the exact blocker, and stop.\n...\nNever invent a numeric saving.\n...\nRequire the selected metric or audit to improve, the performance budget suite to pass, and no persona's Lighthouse performance score to regress by more than 0.02 absolute score points." },
          { type: "text", text: `Limits: ${fmt(RUNS.total)} runs in the window, ${fmt(RUNS.success)} success, ${fmt(RUNS.failure)} failure and ${fmt(RUNS.cancelled)} cancelled after a median 18.9 minutes; the workflow cancels an in-progress run when a newer one starts, a likely but unclassified cause. Runs are dispatches, not work. Reasons are agent-declared and unverified. A passing dispatch looks like #14464 (merged 2026-09-28): Minify CSS 0.5 to 1.0 on all three personas. All time: 3 merged, the last on 2026-09-30.` },
        ],
      },
      enter: dir => show(dir < 0 ? TOTAL : 0, dir < 0),
      tick: t => {
        const sc = SCEN[scen];
        if (shown >= sc.lines.length) return;
        const n = Math.min(sc.lines.length, Math.floor((t - start) / 380) + 1);
        if (n !== shown) { shown = n; paint(n); }
      },
      still: () => show(TOTAL, true),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1, true), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
