// self-care-results: a clinic check-up chart of all 22 self-care workers — runs (faint) against merged PRs (lit).
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T18:49Z); refresh plan in ../refresh/self-care-results.md.
window.CracktroDeck.slide({
  id: "self-care-results",
  css: `
    .scr { color: #f0f6fc; }
    .scr header { position: absolute; top: 64px; left: 110px; width: 1080px; }
    .scr h2 { margin: 12px 0 16px; font: 750 58px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .scr .ck-kicker { color: #7ee787; }
    .scr-kpis { position: absolute; top: 56px; right: 110px; width: 560px; display: grid;
      grid-template-columns: 1fr 1fr; gap: 14px; }
    .scr-kpi { border: 1.5px solid #30363d; border-radius: 12px; padding: 12px 18px 12px; background: #0d111766;
      opacity: .18; transition: opacity .45s, border-color .45s; }
    .scr-kpi b { display: block; font: 800 46px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; }
    .scr-kpi span { display: block; margin-top: 4px; color: #c9d1d9; font: 550 18px/1.25 var(--mono); }
    .scr-kpi.runs b { color: #8b949e; }
    .scr-kpi.merged b, .scr-kpi.plus b { color: #7ee787; }
    .scr-kpi.zero b { color: #f0f6fc; }
    .scr-kpi.zero { border-style: dashed; }
    .scr .scr-kpi.runs,
    .scr:not([data-step="0"]) .scr-kpi.merged,
    .scr[data-step="2"] .scr-kpi.plus, .scr[data-step="3"] .scr-kpi.plus, .scr[data-step="4"] .scr-kpi.plus,
    .scr[data-step="3"] .scr-kpi.zero, .scr[data-step="4"] .scr-kpi.zero { opacity: 1; }
    .scr:not([data-step="0"]) .scr-kpi.merged { border-color: #3fb95099; }
    .scr > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .scr-name { fill: #f0f6fc; font: 550 20px var(--sans); }
    .scr-num { fill: #8b949e; font: 500 18px var(--mono); }
    .scr-bar { fill: #6e7681; opacity: .55; }
    .scr-grp { fill: #c9d1d9; font: 650 18px var(--mono); letter-spacing: .06em; transition: opacity .45s; }
    .scr-rule { stroke: #30363d; stroke-width: 1.5; }
    .scr-dot { fill: #3fb950; opacity: 0; transition: opacity .45s; }
    .scr-dot.open { fill: none; stroke: #7ee787; stroke-width: 1.6; }
    .scr-cnt { fill: #7ee787; font: 700 20px var(--mono); opacity: 0; transition: opacity .45s; }
    .scr-note { fill: #c9d1d9; font: 450 18px var(--sans); opacity: 0; transition: opacity .45s; }
    .scr-zero .scr-name { fill: #c9d1d9; }
    .scr-chip { fill: none; stroke: #8b949e; stroke-width: 1.5; stroke-dasharray: 5 4; opacity: 0; transition: opacity .45s; }
    .scr-zero .scr-note { fill: #f0f6fc; font-family: var(--mono); font-size: 17px; }
    .scr-row { transition: opacity .45s; }
    .scr:not([data-step="0"]) .g-lab .scr-dot, .scr:not([data-step="0"]) .g-lab .scr-cnt { opacity: 1; }
    .scr[data-step="1"] .g-pre, .scr[data-step="1"] .g-chk, .scr[data-step="1"] .g-zero { opacity: .45; }
    .scr[data-step="2"] .g-pre .scr-dot, .scr[data-step="2"] .g-pre .scr-cnt,
    .scr[data-step="3"] .g-pre .scr-dot, .scr[data-step="3"] .g-pre .scr-cnt,
    .scr[data-step="4"] .g-pre .scr-dot, .scr[data-step="4"] .g-pre .scr-cnt { opacity: 1; }
    .scr[data-step="2"] .g-chk .scr-note, .scr[data-step="3"] .g-chk .scr-note, .scr[data-step="4"] .g-chk .scr-note { opacity: 1; }
    .scr[data-step="2"] .g-zero { opacity: .45; }
    .scr[data-step="3"] .g-zero .scr-note, .scr[data-step="4"] .g-zero .scr-note,
    .scr[data-step="3"] .g-zero .scr-chip, .scr[data-step="4"] .g-zero .scr-chip { opacity: 1; }
    .scr[data-step="3"] .g-lab, .scr[data-step="3"] .g-pre, .scr[data-step="3"] .g-chk { opacity: .45; }
    .scr-pair { fill: none; stroke: #f0f6fc; stroke-width: 2.5; rx: 8; opacity: 0; transition: opacity .45s; }
    .scr[data-step="4"] .scr-pair { opacity: 1; }
    .scr-ev { position: absolute; left: 1010px; top: 780px; width: 800px; display: flex; flex-wrap: wrap; align-items: center;
      gap: 12px 16px; color: #c9d1d9; font: 450 19px/1.3 var(--sans); opacity: 0; visibility: hidden; transition: opacity .45s; }
    .scr[data-step="3"] .scr-ev, .scr[data-step="4"] .scr-ev { opacity: 1; visibility: visible; }
    .scr-ev p { margin: 0; flex: 1 1 100%; }
    .scr-foot { position: absolute; left: 110px; right: 110px; top: 930px; margin: 0; color: #f0f6fc;
      font: 600 30px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .scr-foot b { color: #7ee787; }
    .scr-foot span { display: block; margin-top: 6px; color: #8b949e; font: 500 20px/1.3 var(--mono); }
    .scr[data-step="4"] .scr-foot { opacity: 1; transform: none; }
    .scr[data-step="4"] .g-lab, .scr[data-step="4"] .g-pre, .scr[data-step="4"] .g-chk, .scr[data-step="4"] .g-zero { opacity: .55; }
    .scr[data-step="4"] .scr-row.hot { opacity: 1; }
    body.light .scr { color: #1f2328; }
    body.light .scr .ck-kicker { color: #1a7f37; }
    body.light .scr-kpi { border-color: #d0d7de; background: #ffffffcc; }
    body.light .scr-kpi span { color: #424a53; }
    body.light .scr-kpi.runs b { color: #59636e; }
    body.light .scr-kpi.merged b, body.light .scr-kpi.plus b, body.light .scr-cnt, body.light .scr-foot b { color: #1a7f37; fill: #1a7f37; }
    body.light .scr:not([data-step="0"]) .scr-kpi.merged { border-color: #1a7f3799; }
    body.light .scr-kpi.zero b, body.light .scr-name, body.light .scr-zero .scr-note { color: #1f2328; fill: #1f2328; }
    body.light .scr-zero .scr-name, body.light .scr-note, body.light .scr-grp { fill: #424a53; }
    body.light .scr-num { fill: #59636e; }
    body.light .scr-bar { fill: #8c959f; }
    body.light .scr-rule { stroke: #d0d7de; }
    body.light .scr-dot { fill: #1a7f37; }
    body.light .scr-dot.open { fill: none; stroke: #1a7f37; }
    body.light .scr-chip { stroke: #59636e; }
    body.light .scr-pair { stroke: #1f2328; }
    body.light .scr-ev { color: #424a53; }
    body.light .scr-foot { color: #1f2328; }
    body.light .scr-foot span { color: #59636e; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // [worker workflow, display name, runs, merged PRs, note]; runs = Actions runs per lock file in the window.
    const GROUPS = [
      { id: "lab", title: "MERGED · LABELLED SELF-CARE", rows: [
        ["dashboard-debug-logging", "Debug logging", 1704, 50],
        ["server-go-logging", "Go server logging", 1705, 43],
        ["accessibility-checker", "Accessibility", 1705, 17],
        ["docs-maintainer", "Docs maintainer", 28, 15],
        ["specs-maintainer", "Specs maintainer", 30, 13],
        ["glossary", "Glossary", 28, 13],
        ["calesi-design-principles", "Calesi design", 1704, 9],
        ["reactive-ui-expert", "Reactive UI", 1703, 7],
        ["database-architecture", "Database architecture", 35, 4],
        ["server-soc2", "Server SOC 2", 31, 3],
        ["dashboard-data-schema", "Data schema", 27, 3],
      ] },
      { id: "pre", title: "MERGED · TITLE PREFIX, NO LABEL", rows: [
        ["data-acquisition-audit", "Data acquisition audit", 28, 13],
        ["primer-brand-checker", "Primer brand", 1705, 1],
      ] },
      { id: "chk", title: "CHECKS & PROPOSALS · NONE ADOPTED", rows: [
        ["pages-health", "Pages health", 116, 0, "checked; nothing to file"],
        ["dashboard-review", "Dashboard review", 1704, 0, "0 issues · 12 incomplete"],
        ["docs-build-time-investigator", "Docs build time", 1703, 0, "2 proposals, 0 adopted"],
        ["documentation-discoverability", "Docs discoverability", 6, 0, "tracker open · 4 of 10 route"],
      ] },
      { id: "zero", title: "FIVE ZEROS · NO ACCEPTED OUTPUT", rows: [
        ["code-improvement", "Code quality", 1704, 0, "stopped before agent · baseline"],
        ["dashboard-language-refactor", "View reuse", 1704, 0, "stopped before agent · npm ci"],
        ["cli-consistency", "CLI consistency", 1705, 0, "agent ran · toolchain denied"],
        ["dashboard-performance", "Dashboard performance", 1706, 0, "agent ran · incomplete, crashes"],
        ["agent-discoverability", "Agent discoverability", 27, 0, "5 proposals · all declined"],
      ] },
    ];
    const RUNS = 20808;
    const all = GROUPS.flatMap(g => g.rows);
    const labelled = GROUPS[0].rows.reduce((a, r) => a + r[3], 0);
    const prefixed = GROUPS[1].rows.reduce((a, r) => a + r[3], 0);
    const fmt = n => n.toLocaleString("en-US");
    const ROW = 34, BAR = 130, MAXR = 1706;
    const COLS = { lab: { x: 110, y: 350 }, pre: { x: 110, y: 790 }, chk: { x: 1010, y: 350 }, zero: { x: 1010, y: 540 } };
    const HOT = new Set(["dashboard-debug-logging", "code-improvement"]);
    const pairs = [];

    const groupEl = g => {
      const { x, y } = COLS[g.id];
      const right = g.id === "lab" || g.id === "pre";
      const kids = [
        s("text", { class: "scr-grp", x, y }, g.title),
        s("line", { class: "scr-rule", x1: x, x2: x + 800, y1: y + 10, y2: y + 10 }),
      ];
      g.rows.forEach(([wf, name, runs, merged, note], i) => {
        const ry = y + 22 + i * ROW, mid = ry + ROW / 2;
        const bx = x + 250, bw = Math.max(2, Math.round(runs / MAXR * BAR));
        const row = [
          s("title", {}, `${wf}: ${fmt(runs)} runs, ${merged} merged${note ? `; ${note}` : ""}`),
          s("text", { class: "scr-name", x, y: mid + 7 }, name),
          s("rect", { class: "scr-bar", x: bx, y: mid - 6, width: bw, height: 12, rx: 2 }),
          s("text", { class: "scr-num", x: bx + BAR + 10, y: mid + 6 }, fmt(runs)),
        ];
        if (right) {
          const dx = x + 470;
          for (let k = 0; k < merged; k++) {
            row.push(s("circle", { class: g.id === "pre" ? "scr-dot open" : "scr-dot", r: 4.2,
              cx: dx + Math.floor(k / 2) * 10.5, cy: mid + (k % 2 ? 5 : -5) }));
          }
          row.push(s("text", { class: "scr-cnt", x: dx + Math.ceil(Math.max(merged, 1) / 2) * 10.5 + 8, y: mid + 7 }, String(merged)));
        } else {
          if (g.id === "zero") row.push(s("rect", { class: "scr-chip", x: x + 452, y: mid - 15, width: 348, height: 30, rx: 15 }));
          row.push(s("text", { class: "scr-note", x: x + 468, y: mid + 6 }, note));
        }
        if (HOT.has(wf)) pairs.push(s("rect", { class: "scr-pair", x: x - 14, y: ry - 1, width: 828, height: ROW + 2 }));
        kids.push(s("g", { class: `scr-row${HOT.has(wf) ? " hot" : ""}${g.id === "zero" ? " scr-zero" : ""}` }, ...row));
      });
      return s("g", { class: `g-${g.id}` }, ...kids);
    };

    const baseline = { evidence: {
      kind: "issue",
      title: "#21475 SelfCare Code Quality fails at Validate dashboard baseline",
      href: "https://github.com/githubnext/gh-cao/issues/21475",
      first: 1,
      lines: ["SelfCare / Code Quality (`self-care-code-improvement`) failed 4 times in about 2.25 hours on 2026-11-24. The `agent` job fails at the step `Validate dashboard baseline`. Full context is in #aw_report."],
      outcome: "Closed as not planned · no fix merged in the window",
      note: "Filed by the failures investigator; the worker's runs never reached the agent.",
      source: {
        kind: "yaml",
        title: "self-care-code-improvement.md · pre-agent steps",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-code-improvement.md?plain=1#L128-L134",
        first: 128,
        file: ".github/workflows/self-care-code-improvement.md",
        mark: [128, 128],
        note: "The full dashboard test suite runs before the agent starts; when it fails, the run ends with no output.",
        lines: [
          "  - name: Validate dashboard baseline",
          "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}",
          "    run: |",
          "      npm --prefix dashboard/site run typecheck",
          "      npm --prefix dashboard/site run lint",
          "      npm --prefix dashboard/site test",
          "      npm --prefix dashboard/site run test:e2e",
        ],
      },
    } }.evidence;
    const incomplete = { evidence: {
      kind: "issue",
      title: "#22331 SelfCare / CLI Consistency: reported incomplete result",
      href: "https://github.com/githubnext/gh-cao/issues/22331",
      first: 12,
      lines: ["- **Reported reason (agent-declared, unverified):** `CLI consistency cleanup blocked: the mandatory gh-aw compiler is unavailable, and installing pinned v1.4.8 was denied. No repository files changed and no pull request was created.`"],
      outcome: "Open · no pull request",
      note: "The agent ran, could not install its required compiler, and reported incomplete instead of guessing.",
    } }.evidence;

    const el = h("section", { class: "slide scr", "data-step": "0" },
      h("header", {},
        kicker("Results · all 22 self-care workers"),
        h("h2", {}, "Twenty thousand runs, one hundred seventy-seven merges, five honest zeros"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["runs", fmt(RUNS)], ["merged", labelled + prefixed]] })),
      h("div", { class: "scr-kpis", "aria-hidden": "true" },
        h("div", { class: "scr-kpi runs" }, h("b", {}, fmt(RUNS)), h("span", {}, "runs · dispatches")),
        h("div", { class: "scr-kpi merged" }, h("b", {}, String(labelled)), h("span", {}, "merged · labelled")),
        h("div", { class: "scr-kpi plus" }, h("b", {}, `+${prefixed}`), h("span", {}, "merged · prefix only")),
        h("div", { class: "scr-kpi zero" }, h("b", {}, "5 of 22"), h("span", {}, "nothing accepted"))),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `Check-up chart of 22 self-care workers: grey bars show ${fmt(RUNS)} runs, green dots show ${labelled} labelled and ${prefixed} unlabelled merged pull requests; five workers produced no accepted output.` },
        s("text", { class: "scr-num", x: 360, y: 322 }, "runs"),
        s("text", { class: "scr-num", x: 580, y: 322 }, "merged PRs, one dot each"),
        s("text", { class: "scr-num", x: 1260, y: 322 }, "runs"),
        s("text", { class: "scr-num", x: 1478, y: 322 }, "outcome"),
        ...GROUPS.map(groupEl), ...pairs),
      h("div", { class: "scr-ev" },
        evidenceButton(baseline),
        evidenceButton(incomplete),
        h("p", {}, "Two stopped in setup before the agent ran; three reached the agent and came back incomplete or declined.")),
      h("p", { class: "scr-foot" },
        "Same 1,704 runs: ", h("b", {}, "50 merges"), " for debug logging, none for code quality.",
        h("span", {}, "Runs are dispatches, mostly 20-minute no-ops — count what merges, and fix the five zeros first.")));

    const TOTAL = 4;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      `22 self-care workers, each with a grey bar for its ${fmt(RUNS)}-run share: most bars sit near 1,700 runs a month.`,
      `${labelled} merged pull requests carrying the self-care label light up as green dots across 11 workers; debug logging leads with 50.`,
      `Two more workers merged ${prefixed} pull requests by title prefix without the label; four check workers filed nothing that was adopted.`,
      "Five workers have no accepted output: two stopped in setup before the agent, three reached the agent and came back incomplete or declined.",
      "Debug logging and code quality each ran 1,704 times: 50 merges against none. Runs are not output.",
    ];
    return {
      id: "self-care-results",
      group: "results",
      el,
      notes: "What: Over the month, 22 self-care workers ran 20,808 times and merged 177 labelled pull requests, plus 14 more by title prefix; five workers had nothing accepted.\nWhy: A per-worker ledger separates activity from output: two workers with the same 1,704 runs ended at 50 merges and at zero.\nWhen: Two of the five zeros never got past setup; three reached the agent and reported incomplete or were declined, so fixing setup first is the cheapest win.\nMeasured: Actions runs per worker lock file and merged pull requests by label or title prefix, 2026-11-11 to 2026-12-11, snapshot 2026-12-11. Labels are a lower bound; cost per merge is not computed.",
      reading: {
        summary: `From 2026-11-11 to 2026-12-11, 22 self-care workers ran ${fmt(RUNS)} times and merged ${labelled} labelled pull requests plus ${prefixed} by title prefix; five workers produced no accepted output.`,
        blocks: [
          { type: "table", caption: "Runs and merged pull requests per worker (snapshot 2026-12-11)", columns: ["Group", "Worker", "Runs", "Merged PRs", "Outcome"],
            rows: GROUPS.flatMap(g => g.rows.map(([wf, , runs, merged, note]) => [g.title.toLowerCase(), wf, runs, merged, note || "merged"])) },
          { type: "text", text: `Totals: ${fmt(RUNS)} runs across ${all.length} workers; ${labelled} merged PRs carry the self-care label (34% of 526 repository merges); ${prefixed} more matched a worker title prefix without the label. Runs include pre-activation no-ops; cost per merge is not computed.` },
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
