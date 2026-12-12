// Pages-health: an animated monitor over the window 2026-11-11..2026-12-11. One progress value sweeps a
// playhead across three lanes (dispatches, audit verdict, filed output) and drives the four KPI tiles.
// Data: Actions runs API for self-care-pages-health.lock.yml and the agent-output-fallback artifact of every
// successful run (see public/cracktro/refresh/pages-health.md).
window.CracktroDeck.slide({
  id: "pages-health",
  css: `
    .ph { position: absolute; inset: 0; padding: 64px 96px 0; color: #e6edf3; font-family: var(--sans); }
    .ph header h2 { margin: 10px 0 12px; max-width: 30ch; font: 750 54px/1.06 var(--display, var(--sans)); letter-spacing: -.02em; }
    .ph-kpis { display: grid; grid-template-columns: repeat(4, 1fr); gap: 20px; margin-top: 22px; }
    .ph-kpi { padding: 14px 20px 14px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(8, 36, 43, .78); }
    .ph-kpi .k { color: #8fd8de; font: 650 17px/1.2 var(--mono); letter-spacing: .12em; text-transform: uppercase; }
    .ph-kpi .v { margin-top: 4px; color: #f0f6fc; font: 750 54px/1 var(--mono); font-variant-numeric: tabular-nums; }
    .ph-kpi .s { margin-top: 6px; color: #b1bac4; font: 500 18px/1.25 var(--sans); }
    .ph-kpi.zero .v { color: #e3b341; }
    .ph-board { position: relative; margin-top: 18px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(6, 26, 31, .82); }
    .ph-board svg { display: block; width: 100%; height: auto; }
    .ph-board .lane { fill: #c9d1d9; font: 650 17px var(--mono); letter-spacing: .08em; }
    .ph-board .lsub { fill: #8b949e; font: 500 16px var(--sans); }
    .ph-board .rule { stroke: #1f5f66; stroke-width: 1; }
    .ph-board .axis { fill: #8b949e; font: 550 16px var(--mono); }
    .ph-board .tk { stroke-width: 4; stroke-linecap: round; }
    .ph-board .tk.s { stroke: #56d4dd; } .ph-board .tk.c { stroke: #6e7681; } .ph-board .tk.f { stroke: #f85149; }
    .ph-board .inc { fill: #e3b341; } .ph-board .cf { fill: none; stroke: #f85149; stroke-width: 3; }
    .ph-board .empty { stroke: #3fb950; stroke-width: 2; stroke-dasharray: 6 8; }
    .ph-board .zero { fill: #e3b341; font: 750 20px var(--mono); }
    .ph-board .gap { fill: rgba(139, 148, 158, .10); stroke: #6e7681; stroke-dasharray: 4 6; }
    .ph-board .gapt { fill: #b1bac4; font: 550 16px var(--sans); }
    .ph-board .iss { fill: #f85149; } .ph-board .isst { fill: #ffa198; font: 550 16px var(--sans); }
    .ph-board .head { stroke: #b3f0ff; stroke-width: 2; }
    .ph-board .now { fill: #b3f0ff; font: 650 16px var(--mono); }
    .ph-cards { position: absolute; left: 96px; right: 96px; top: 812px; display: grid; grid-template-columns: 1fr 1.25fr 1fr; gap: 20px; }
    .ph-card { position: relative; min-height: 190px; padding: 14px 18px 12px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(8, 36, 43, .9);
      opacity: 0; transform: translateY(14px); transition: opacity .45s ease, transform .45s ease; }
    .ph[data-step="1"] .ph-c1, .ph[data-step="2"] .ph-c1, .ph[data-step="2"] .ph-c2, .ph[data-step="3"] .ph-card { opacity: 1; transform: none; }
    .ph.rm .ph-card { transition: none; }
    .ph-card .t { display: flex; justify-content: space-between; align-items: center; gap: 12px; color: #8fd8de; font: 650 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .ph-card p { margin: 8px 0 0; color: #c9d1d9; font: 500 19px/1.3 var(--sans); }
    .ph-card p b { color: #f0f6fc; }
    .ph-prof { display: grid; grid-template-columns: 150px 1fr 74px; align-items: center; gap: 10px; margin-top: 10px; font: 550 17px var(--mono); color: #c9d1d9; }
    .ph-prof .bar { display: flex; height: 18px; border-radius: 4px; overflow: hidden; background: #0d1117; }
    .ph-prof .ok { background: #56d4dd; } .ph-prof .no { background: #e3b341; }
    .ph-prof .n { color: #e3b341; text-align: right; font-variant-numeric: tabular-nums; }
    .ph-code { margin: 8px 0 0; padding: 8px 12px; border-radius: 8px; background: #0d1117; color: #c9d1d9; font: 500 16px/1.45 var(--mono); white-space: pre; }
    .ph-code .hot { color: #f0f6fc; background: rgba(227, 179, 65, .22); display: inline-block; width: 100%; }
    .ph-code .ln { color: #6e7681; }
    body.light .ph { color: #1f2328; }
    body.light .ph-kpi, body.light .ph-card { background: rgba(255, 255, 255, .92); border-color: #8fd8de; }
    body.light .ph-board { background: rgba(255, 255, 255, .9); border-color: #8fd8de; }
    body.light .ph-kpi .k, body.light .ph-card .t { color: #0e6b73; }
    body.light .ph-kpi .v, body.light .ph-card p b { color: #1f2328; }
    body.light .ph-kpi .s, body.light .ph-card p, body.light .ph-prof { color: #424a53; }
    body.light .ph-kpi.zero .v, body.light .ph-prof .n, body.light .ph-board .zero { color: #9a6700; fill: #9a6700; }
    body.light .ph-board .lane { fill: #1f2328; } body.light .ph-board .lsub, body.light .ph-board .axis, body.light .ph-board .gapt { fill: #57606a; }
    body.light .ph-board .tk.s { stroke: #0e8a94; } body.light .ph-board .inc { fill: #bf8700; }
    body.light .ph-board .head { stroke: #0e6b73; } body.light .ph-board .now { fill: #0e6b73; } body.light .ph-board .isst { fill: #cf222e; }
    body.light .ph-board .empty { stroke: #1a7f37; }
    body.light .ph-code { background: #f6f8fa; color: #24292f; } body.light .ph-code .hot { color: #1f2328; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    // Hours after 2026-11-11T00:00Z at which each run was created; suffix: i = audit finished but navigation
    // incomplete (agent noop), x = collector failed (agent noop), c = cancelled, f = failed run.
    const RUNS = ("19.5f 25.8i 32.3i 38.5i 44.8i 51.3i 57.5i 63.8i 70.2i 76.5i 82.8i 89.2i 95.5x 101.8i 108.3c 108.6i 113.2i " +
      "119.5i 125.8i 132.4i 136.3i 142.5i 148.8i 155.2i 161.3i 167.5i 172.5i 176.3x 179.8i 182.5i 184.8i 190.5i 196.8i 203.2x " +
      "209.5i 215.8i 222.4i 227.8i 234.3i 240.5i 246.6i 248.5i 254.8i 261.2i 267.3i 273.5x 279.8i 286.2i 292.3c 292.6i 298.8i " +
      "305.3i 306.3i 312.5i 318.7c 318.9i 325.3i 331.5i 337.8i 344.3i 350.5i 356.8i 363.3i 369.3i 375.5i 381.8i 388.3i 394.5i " +
      "400.8i 407.2i 413.5i 419.8i 426.3i 432.6c 433.0c 433.3i 439.5c 439.8i 441.3i 447.5c 448.3i 450.3c 450.5i 456.6i 463.1c " +
      "463.4i 469.6c 470.6i 476.8c 477.5i 482.0i 488.4i 493.3i 499.6i 501.3i 505.7i 507.9i 514.3i 520.6i 525.9i 527.8i 533.9i " +
      "537.6c 538.3c 538.9i 672.6i 678.8i 684.9i 691.2i 697.4i 703.6i 709.8i 716.3i 722.4i 728.6i 734.8i")
      .split(" ").map(t => ({ t: parseFloat(t), k: t.slice(-1) }));
    const N = RUNS.length;
    const count = k => RUNS.filter(r => k.includes(r.k)).length;
    const FIN = count("ix"), INC = count("i"), CF = count("x"), CAN = count("c"), FAIL = count("f");

    // Board geometry: hours 0..744 (Nov 11 00:00Z .. Dec 12 00:00Z) across x 250..1700.
    const X0 = 250, X1 = 1630, HMAX = 744;
    const xh = t => X0 + (t / HMAX) * (X1 - X0);
    const L1 = 58, L2a = 150, L2b = 196, L3 = 278;
    const ticks = RUNS.map(r => s("line", { class: `tk ${r.k === "c" ? "c" : r.k === "f" ? "f" : "s"}`, x1: xh(r.t), x2: xh(r.t), y1: L1 - 22, y2: L1 + 22 }));
    const dots = RUNS.filter(r => r.k === "i" || r.k === "x").map(r => r.k === "i"
      ? s("circle", { class: "inc", cx: xh(r.t), cy: L2b, r: 6 })
      : s("rect", { class: "cf", x: xh(r.t) - 6, y: L2b - 6, width: 12, height: 12, transform: `rotate(45 ${xh(r.t)} ${L2b})` }));
    const gx0 = xh(538.9 + 2), gx1 = xh(672.6 - 2);
    const clipRect = s("rect", { x: 0, y: 0, width: X0, height: 330 });
    const head = s("line", { class: "head", x1: X0, x2: X0, y1: 22, y2: 300 });
    const nowT = s("text", { class: "now", x: X0, y: 16, "text-anchor": "middle" }, "Nov 11");
    const day = d => xh((d - 11 + (d < 11 ? 30 : 0)) * 24);
    const axis = [[11, "Nov 11"], [18, "Nov 18"], [25, "Nov 25"], [2, "Dec 2"], [9, "Dec 9"]].map(([d, t]) =>
      s("text", { class: "axis", x: day(d), y: 324, "text-anchor": "middle" }, t));
    const lane = (y, t, sub) => [s("text", { class: "lane", x: 18, y: y - 4 }, t), s("text", { class: "lsub", x: 18, y: y + 18 }, sub)];
    const board = h("div", { class: "ph-board" },
      s("svg", { viewBox: "0 0 1760 336", role: "img",
        "aria-label": `Pages-health runs from November 11 to December 11, 2026: ${N} dispatches about every 6 hours, none on December 4 to 8. ${FIN} audits finished; ${INC} reported incomplete navigation and ${CF} had a failed collector, so the complete lane stays empty. Nothing was filed except one failure report on November 11.` },
        s("defs", {}, s("clipPath", { id: "ph-clip" }, clipRect)),
        ...lane(L1, "DISPATCHES", `${N} runs`),
        ...lane(L2a + 4, "AUDIT", "complete"),
        s("text", { class: "lsub", x: 18, y: L2b + 6 }, "incomplete"),
        ...lane(L3, "FILED", "PRs + issues"),
        s("line", { class: "rule", x1: 0, x2: 1760, y1: 104, y2: 104 }),
        s("line", { class: "rule", x1: 0, x2: 1760, y1: 234, y2: 234 }),
        s("rect", { class: "gap", x: gx0, y: 30, width: gx1 - gx0, height: 268, rx: 8 }),
        s("text", { class: "gapt", x: (gx0 + gx1) / 2, y: 54, "text-anchor": "middle" }, "Dec 4–8"),
        s("text", { class: "gapt", x: (gx0 + gx1) / 2, y: 76, "text-anchor": "middle" }, "credential outage"),
        s("g", { "clip-path": "url(#ph-clip)" },
          ...ticks,
          s("line", { class: "empty", x1: X0, x2: X1, y1: L2a, y2: L2a }),
          ...dots,
          s("line", { class: "empty", x1: X0, x2: X1, y1: L3, y2: L3 }),
          s("circle", { class: "iss", cx: xh(21), cy: L3, r: 8 }),
          s("text", { class: "isst", x: xh(21) + 16, y: L3 - 14 }, "#20625 failure report")),
        s("text", { class: "zero", x: X1 + 14, y: L2a + 7 }, "0"),
        s("text", { class: "zero", x: X1 + 14, y: L3 + 7 }, "0 PRs"),
        head, nowT, ...axis));

    const kpi = (k, sub, zero) => {
      const v = h("div", { class: "v" }, "0");
      return { v, el: h("div", { class: `ph-kpi${zero ? " zero" : ""}` }, h("div", { class: "k" }, k), v, h("div", { class: "s" }, sub)) };
    };
    const kRuns = kpi("Dispatches", `every ~6 h · ${CAN} cancelled · ${FAIL} failed`);
    const kFin = kpi("Audits finished", "collector + Lighthouse");
    const kFull = kpi("Complete audits", `${INC} nav incomplete · ${CF} collector failed`, true);
    const kOut = kpi("PRs filed", `every audit: noop`, true);

    const runEv = {
      kind: "run", title: "Run 48806741596 · the agent's noop after the Dec 11 audit",
      href: "https://github.com/githubnext/gh-cao/actions/runs/48806741596", first: 1, mark: [2, 3, 4],
      lines: ["SelfCare Pages Health: no PR opened.",
        "The collector exited 0, but dashboard navigation/scroll coverage is incomplete in all three profiles, so the quick wins are not validated.",
        "Coverage was 66 pages per profile with 66 Lighthouse results each. Navigation was incomplete for 47 pages on desktop, 42 on mobile and 27 on low-bandwidth.",
        "Blockers were `scrollIntoViewIfNeeded: Element is not attached to the DOM`, a 30s `waitFor` timeout on `[data-page-id]` (commands, command, governance), and \"did not render declared views: view-1\" (firewall-domain-workflows, repository-workflows, workflow-run-cards, campaign-problem-detail, run-events).",
        "No console or page errors were recorded. Lighthouse minimum scores were 0.85 desktop, 0.75 mobile and 0.41 low-bandwidth; low-bandwidth LCP reached about 7.6s on campaign pages.",
        "These are synthetic-demo UI health and performance results only; operational freshness and completeness were not assessed."],
      note: `The noop message from the agent-output-fallback artifact, abridged. All ${FIN} finished audits in the window ended in a noop: ${INC} because navigation was incomplete (${91} of them name detached elements during scroll), ${CF} because the collector failed or timed out.`,
    };
    const ruleEv = {
      kind: "markdown", title: "self-care-pages-health.md · an incomplete check is a finding, and a reason to noop", file: ".github/workflows/self-care-pages-health.md",
      href: `https://github.com/githubnext/gh-cao/blob/${SHA}/.github/workflows/self-care-pages-health.md?plain=1#L171-L179`, first: 171, mark: [173, 179],
      lines: ["1. Read `self-care-pages-health-evidence/collector-exit-code` first. If it is missing or nonzero (including timeout codes 124 and 137), upload the available evidence, call `noop` exactly once with the collector failure or timeout, and stop without requiring `summary.json`. Otherwise read `self-care-pages-health-evidence/summary.json` and the referenced per-page Lighthouse JSON reports. Do not rerun the collector or install dependencies.", "2. Verify that every page in `summary.json.declaredPages` and every view in `summary.json.declaredViews` has navigation evidence, and that every page has one Lighthouse result in each of the `desktop`, `mobile`, and `low-bandwidth` profiles.", "3. Treat console errors, uncaught page errors, failed requests, HTTP responses at or above 400, incomplete navigation, and incomplete Lighthouse runs as explicit findings. Never classify an incomplete check as passing.", "4. Report the Lighthouse performance score, First Contentful Paint, Largest Contentful Paint, Cumulative Layout Shift, Speed Index, and Total Blocking Time for every page and profile. Compare profiles without inventing thresholds or causal claims.", "5. Inspect only the JavaScript source needed to connect the three most important opportunities to concrete, bounded improvements. Prefer measured synthetic demo evidence. If the collector is incomplete or fewer than three measured opportunities exist, use current repository evidence for the remaining quick wins, explicitly mark them as not performance-validated, and never invent metrics or claim measured impact. Recommendations must not propose removing useful content, weakening tests, or suppressing audits.", "", "## Output", "", "Upload `self-care-pages-health-evidence` once as `self-care-pages-health-${{ github.run_id }}` before the final result whenever evidence files exist. If the collector is incomplete, no actionable problem is evidenced, or the quick wins are not validated, Call `noop` exactly once with the blocker and stop. If the audit identifies one to three bounded JavaScript improvements with concrete synthetic demo evidence and the relevant dashboard validation passes, Call `create_pull_request` exactly once. Provide only the unprefixed pull request subject because the configured `title-prefix` is added automatically; do not repeat it or add a semantically equivalent category prefix."],
      note: "The worker does what its prompt says: an incomplete navigation is never a pass, and an incomplete audit ends in a noop. The collector it reads is dashboard/site/test/performance/pages-health.mjs (line 121 scrolls each view into place).",
    };
    const octEv = {
      kind: "issue", title: "#20028 [self-care:pages-health] Bound shard size probe concurrency in dashboard data worker",
      href: "https://github.com/githubnext/gh-cao/issues/20028", first: 1, mark: [1],
      lines: ["The deployed dashboard is reachable and all 210 Lighthouse runs completed, but navigation coverage is incomplete (136 of 210 page/profile checks) and every recorded browser error is an aborted `HEAD` request for an activity shard (6,936 in total). This PR bounds the concurrency of those probes; the fix is not performance-validated against production.",
        "", "**Action:** Dashboard maintainer: review and merge this PR, then rerun Pages Health and confirm `net::ERR_ABORTED` shard `HEAD` requests drop and the incomplete-navigation count falls below 136."],
      outcome: "Closed as not planned · 2026-11-07",
      note: "The worker's last finding, filed 2026-10-31 as an issue (its PR output allows protected-file fallback to an issue; why it fell back is unverified). It already reported incomplete navigation. All time: 0 PRs, this one finding, and 34 failure reports.",
    };

    const prof = (name, bad) => h("div", { class: "ph-prof" }, h("span", {}, name),
      h("span", { class: "bar" }, h("span", { class: "ok", style: `width:${((66 - bad) / 66) * 100}%` }), h("span", { class: "no", style: `width:${(bad / 66) * 100}%` })),
      h("span", { class: "n" }, `${bad}/66`));
    const c1 = h("div", { class: "ph-card ph-c1" },
      h("div", { class: "t" }, h("span", {}, "Latest audit · Dec 11 14:50"), evidenceButton(runEv)),
      h("p", {}, "Pages with ", h("b", {}, "incomplete navigation"), ", of 66:"),
      prof("desktop", 47), prof("mobile", 42), prof("low-bandwidth", 27));
    const cl = (n, text, hot) => h("span", { class: hot ? "hot" : "" }, h("span", { class: "ln" }, `${n}  `), text);
    const c2 = h("div", { class: "ph-card ph-c2" },
      h("div", { class: "t" }, h("span", {}, "Why · the collector, not the site"), evidenceButton(ruleEv)),
      h("pre", { class: "ph-code" },
        cl(121, "  await view.scrollIntoViewIfNeeded();", true), "\n",
        cl(127, "  throw new Error(`did not render declared views…`)")),
      h("p", {}, h("b", {}, "91 of 98"), " noops: ", h("i", {}, "element detached"), " as the view re-renders."));
    const c3 = h("div", { class: "ph-card ph-c3" },
      h("div", { class: "t" }, h("span", {}, "Silent, not healthy"), evidenceButton(octEv)),
      h("p", {}, "A noop is a green run: nobody is alerted. October's ", h("b", {}, "#20028"),
        " (136 of 210 checks incomplete) was closed not planned."));

    const el = h("section", { class: "slide ph", "data-step": "0" },
      h("header", {},
        kicker("Rendered experience · Pages-health worker"),
        h("h2", {}, `Pages-health audited the demo ${FIN} times and filed nothing: every audit came back incomplete`),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11", values: [["runs", N], ["complete", 0]] })),
      h("div", { class: "ph-kpis" }, kRuns.el, kFin.el, kFull.el, kOut.el),
      board,
      h("div", { class: "ph-cards" }, c1, c2, c3));

    // One progress value drives the playhead, the clip, the date label and the KPI counters.
    const DUR = 4200, MON = ["Nov", "Dec"];
    const draw = p => {
      const hr = p * 739, x = xh(hr);
      clipRect.setAttribute("width", String(x + 8));
      head.setAttribute("x1", String(x)); head.setAttribute("x2", String(x));
      nowT.setAttribute("x", String(Math.min(x, X1 - 30)));
      const d = 11 + Math.floor(hr / 24);
      nowT.textContent = d <= 30 ? `${MON[0]} ${d}` : `${MON[1]} ${d - 30}`;
      const seen = RUNS.filter(r => r.t <= hr);
      kRuns.v.textContent = String(seen.length);
      kFin.v.textContent = String(seen.filter(r => r.k === "i" || r.k === "x").length);
      kFull.v.textContent = "0";
      kOut.v.textContent = "0";
    };
    const TOTAL = 3;
    let step = 0, start = 0, still = false, done = false;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const finish = () => { done = true; draw(1); };
    const STEPS = [
      `Monitor: a playhead sweeps November 11 to December 11. ${N} dispatches about every 6 hours (none on December 4 to 8), ${FIN} audits finished, and the complete-audit lane and the filed lane stay empty.`,
      "Latest audit, December 11: navigation was incomplete for 47 of 66 pages on desktop, 42 on mobile and 27 on low-bandwidth, so the agent called noop instead of opening a PR.",
      `Cause: the collector scrolls each view into place and the element detaches as the view re-renders; 91 of ${INC} noops name that error. The prompt treats an incomplete check as a finding and a reason to noop.`,
      "Limits: a noop is a green run, so nobody is told. In October issue #20028 already reported 136 of 210 checks incomplete and was closed not planned. The site itself may be fine; this month's evidence cannot say.",
    ];
    return {
      group: "experience",
      el,
      notes: `What: The Pages-health worker audits the published Pages demo about every 6 hours. In the window it finished ${FIN} audits and filed nothing, because every audit came back incomplete and its prompt says an incomplete audit ends in a noop.\nWhy: Its collector scrolls each dashboard view into place; the views re-render and the element detaches, so 27 to 47 of 66 pages per profile never finish navigation. Silence here is blindness, not health, and the worker says so in every noop; but a noop is a green run, so no one is told.\nWhen: 2026-11-11 to 2026-12-11. One failed run on Nov 11 produced failure report #20625 (closed not planned). No dispatches Dec 4–8 during the orchestrator credential outage. The last finding, #20028 in October, already reported 136 of 210 checks incomplete and was closed not planned.\nMeasured: ${N} runs of self-care-pages-health.lock.yml created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:10Z: ${FIN} success, ${CAN} cancelled, ${FAIL} failure. Verdicts from the noop message in the agent-output-fallback artifact of all ${FIN} successful runs: ${INC} navigation incomplete (91 name detached elements), ${CF} collector failed or timed out. 0 PRs and 0 issues other than one failure report. Runs are not work.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the Pages-health worker was dispatched ${N} times, about every 6 hours, and finished ${FIN} audits of the synthetic Pages demo. All ${FIN} ended in a noop and it opened 0 PRs: ${INC} audits found navigation incomplete and ${CF} had a failed collector. The collector's scroll step hits detached elements as views re-render; the worker reports this in every noop, but a noop is a green run and nobody is told.`,
        blocks: [
          { type: "table", caption: `Run outcomes, ${N} runs (2026-11-11..2026-12-11)`, columns: ["Outcome", "Runs", "What happened"],
            rows: [["Audit finished, navigation incomplete", String(INC), "agent noop; no PR"], ["Audit finished, collector failed or timed out", String(CF), "agent noop; no PR"],
              ["Cancelled", String(CAN), "superseded or stopped before finishing"], ["Failed", String(FAIL), "failure report #20625, closed not planned"]] },
          { type: "table", caption: "Latest audit, run 48806741596 (2026-12-11)", columns: ["Profile", "Pages with incomplete navigation (of 66)"],
            rows: [["desktop", "47"], ["mobile", "42"], ["low-bandwidth", "27"]] },
          { type: "code", text: "for (let index = 0; index < viewCount; index += 1) {\n  const view = views.nth(index);\n  await view.scrollIntoViewIfNeeded();   // \"Element is not attached to the DOM\" in 91 of 98 noops\n  visitedViews.push(await view.getAttribute('data-view-id'));\n}" },
          { type: "text", text: "Limits: runs are dispatches, not work. Verdicts come from the agent's own noop messages, not from re-reading the collector reports. No dispatches 2026-12-04..08 (orchestrator credential outage). The site may be healthy; Lighthouse completed in most audits and the latest recorded no console errors, but incomplete coverage means this month's evidence cannot say. The last finding, issue #20028 (2026-10-31), already reported 136 of 210 checks incomplete and was closed not planned." },
        ],
      },
      enter: dir => {
        still = false; start = D().now(); done = false;
        el.classList.toggle("rm", D().reducedMotion());
        show(dir < 0 ? TOTAL : 0);
        if (dir < 0 || D().reducedMotion()) finish(); else draw(0);
      },
      leave: () => { still = false; },
      still: () => { still = true; show(TOTAL); finish(); },
      tick: () => {
        if (done || still) return;
        const p = Math.min(1, (D().now() - start) / DUR);
        draw(1 - (1 - p) ** 2);
        if (p >= 1) done = true;
      },
      onNext: () => {
        if (!done) { finish(); return true; }
        if (step < TOTAL) { show(step + 1); return true; }
        return false;
      },
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
