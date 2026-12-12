// self-care-results: two workers with the same 1,704 runs (50 merges vs none), then small multiples of all 22 self-care workers.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T18:49Z); refresh plan in ../refresh/self-care-results.md.
window.CracktroDeck.slide({
  id: "self-care-results",
  css: `
    .scr { color: #f0f6fc; }
    .scr header { position: absolute; top: 64px; left: 110px; width: 1500px; }
    .scr h2 { margin: 12px 0 0; max-width: 1180px; font: 750 60px/1.06 var(--display, var(--sans)); letter-spacing: -.03em; }
    .scr .ck-kicker { color: #7ee787; }
    .scr .ck-measured { position: absolute; left: 110px; top: 944px; }
    .scr > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .scr-lab { fill: #c9d1d9; font: 650 18px var(--mono); letter-spacing: .08em; }
    .scr-lab b, .scr-lab .g { fill: #7ee787; }
    .scr-hname { fill: #f0f6fc; font: 700 34px var(--sans); }
    .scr-bar { fill: #6e7681; opacity: .6; }
    .scr-runs { fill: #c9d1d9; font: 550 22px var(--mono); }
    .scr-unit { fill: #3fb950; }
    .scr-ghost { fill: none; stroke: #8b949e; stroke-width: 2; stroke-dasharray: 7 6; }
    .scr-big { fill: #7ee787; font: 800 104px var(--display, var(--sans)); letter-spacing: -.04em; }
    .scr-big.z { fill: #f0f6fc; }
    .scr-unitlab { fill: #c9d1d9; font: 550 20px var(--mono); }
    .scr-why { fill: #f0f6fc; font: 500 21px var(--sans); }
    .scr-ask { fill: #c9d1d9; font: 600 28px var(--sans); }
    .scr-tile { fill: #161b2299; stroke: #30363d; stroke-width: 1.5; }
    .scr-z .scr-tile { fill: none; stroke: #8b949e; stroke-dasharray: 6 5; }
    .scr-tn { fill: #f0f6fc; font: 600 17px var(--sans); }
    .scr-tc { fill: #7ee787; font: 800 40px var(--display, var(--sans)); letter-spacing: -.03em; }
    .scr-z .scr-tc, .scr-c .scr-tc { fill: #f0f6fc; }
    .scr-td { fill: #3fb950; }
    .scr-td.open { fill: none; stroke: #7ee787; stroke-width: 1.4; }
    .scr-tr { fill: #8b949e; font: 500 17px var(--mono); }
    .scr-tw { fill: #c9d1d9; font: 500 16px var(--sans); }
    .scr-hot { fill: none; stroke: #f0f6fc; stroke-width: 3; }
    .scr-res, .scr-grid, .scr-g-n, .scr-hot, .scr-ev1, .scr-ev2 { transition: opacity .45s; }
    .scr-res, .scr-grid, .scr-hot, .scr-ev1, .scr-ev2 { opacity: 0; }
    .scr-ev1, .scr-ev2 { position: absolute; display: flex; align-items: center; gap: 12px; color: #c9d1d9;
      font: 500 19px var(--sans); visibility: hidden; }
    .scr-ev1 { left: 540px; top: 752px; }
    .scr-ev2 { left: 1664px; top: 776px; width: 150px; flex-wrap: wrap; gap: 6px; font-size: 17px; }
    .scr:not([data-step="0"]) .scr-res, .scr:not([data-step="0"]) .scr-ev1 { opacity: 1; visibility: visible; }
    .scr[data-step="0"] .scr-ask { opacity: 1; }
    .scr-ask { opacity: 0; transition: opacity .45s; }
    .scr[data-step="2"] .scr-grid, .scr[data-step="3"] .scr-grid { opacity: 1; }
    .scr[data-step="2"] .scr-g-n { opacity: .25; }
    .scr[data-step="3"] .scr-hot, .scr[data-step="3"] .scr-ev2 { opacity: 1; visibility: visible; }
    body.light .scr { color: #1f2328; }
    body.light .scr .ck-kicker { color: #1a7f37; }
    body.light .scr-lab { fill: #424a53; }
    body.light .scr-lab b, body.light .scr-lab .g, body.light .scr-big, body.light .scr-tc { fill: #1a7f37; }
    body.light .scr-hname, body.light .scr-big.z, body.light .scr-why, body.light .scr-tn,
    body.light .scr-z .scr-tc, body.light .scr-c .scr-tc { fill: #1f2328; }
    body.light .scr-bar { fill: #8c959f; }
    body.light .scr-runs, body.light .scr-unitlab, body.light .scr-ask, body.light .scr-tw { fill: #424a53; }
    body.light .scr-unit, body.light .scr-td { fill: #1a7f37; }
    body.light .scr-td.open { fill: none; stroke: #1a7f37; }
    body.light .scr-ghost, body.light .scr-z .scr-tile { stroke: #59636e; }
    body.light .scr-tile { fill: #ffffffcc; stroke: #d0d7de; }
    body.light .scr-tr { fill: #59636e; }
    body.light .scr-hot { stroke: #1f2328; }
    body.light .scr-ev1, body.light .scr-ev2 { color: #424a53; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // [worker workflow, tile name, runs, merged PRs, reason line 1, reason line 2]; runs = Actions runs per lock file in the window.
    const GROUPS = [
      { id: "lab", rows: [
        ["dashboard-debug-logging", "Debug logging", 1704, 50],
        ["server-go-logging", "Go logging", 1705, 43],
        ["accessibility-checker", "Accessibility", 1705, 17],
        ["docs-maintainer", "Docs", 28, 15],
        ["specs-maintainer", "Specs", 30, 13],
        ["glossary", "Glossary", 28, 13],
        ["calesi-design-principles", "Calesi design", 1704, 9],
        ["reactive-ui-expert", "Reactive UI", 1703, 7],
        ["database-architecture", "Database", 35, 4],
        ["server-soc2", "Server SOC 2", 31, 3],
        ["dashboard-data-schema", "Data schema", 27, 3],
      ] },
      { id: "pre", rows: [
        ["data-acquisition-audit", "Data audit", 28, 13],
        ["primer-brand-checker", "Primer brand", 1705, 1],
      ] },
      { id: "chk", rows: [
        ["pages-health", "Pages health", 116, 0, "nothing", "to file"],
        ["dashboard-review", "Dash review", 1704, 0, "12 runs", "incomplete"],
        ["docs-build-time-investigator", "Docs build", 1703, 0, "2 proposed", "0 adopted"],
        ["documentation-discoverability", "Docs discovery", 6, 0, "tracker", "still open"],
      ] },
      { id: "zero", rows: [
        ["code-improvement", "Code quality", 1704, 0, "setup:", "baseline"],
        ["dashboard-language-refactor", "View reuse", 1704, 0, "setup:", "npm ci"],
        ["cli-consistency", "CLI consistency", 1705, 0, "agent:", "denied"],
        ["dashboard-performance", "Dash perf", 1706, 0, "agent:", "incomplete"],
        ["agent-discoverability", "Agent discovery", 27, 0, "5 proposed", "declined"],
      ] },
    ];
    const RUNS = 20808;
    const all = GROUPS.flatMap(g => g.rows);
    const labelled = GROUPS[0].rows.reduce((a, r) => a + r[3], 0);
    const prefixed = GROUPS[1].rows.reduce((a, r) => a + r[3], 0);
    const fmt = n => n.toLocaleString("en-US");
    const HOT = new Set(["dashboard-debug-logging", "code-improvement"]);
    const byWf = Object.fromEntries(all.map(r => [r[0], r]));
    const A = byWf["dashboard-debug-logging"], B = byWf["code-improvement"];

    // Hero: two workers with identical run counts.
    const hero = (row, y, zero) => {
      const [wf, name, runs, merged] = row;
      const kids = [
        s("title", {}, `${wf}: ${fmt(runs)} runs, ${merged} merged pull requests`),
        s("text", { class: "scr-hname", x: 110, y }, name),
        s("rect", { class: "scr-bar", x: 110, y: y + 22, width: 380, height: 14, rx: 3 }),
        s("text", { class: "scr-runs", x: 506, y: y + 37 }, `${fmt(runs)} runs`),
      ];
      const gy = y + 68, res = [];
      if (zero) {
        res.push(s("rect", { class: "scr-ghost", x: 110, y: gy, width: 276, height: 136, rx: 10 }));
        res.push(s("text", { class: "scr-why", x: 248, y: gy + 62, "text-anchor": "middle" }, "stopped before"));
        res.push(s("text", { class: "scr-why", x: 248, y: gy + 92, "text-anchor": "middle" }, "the agent"));
      } else {
        for (let k = 0; k < merged; k++) {
          res.push(s("circle", { class: "scr-unit", r: 10, cx: 124 + (k % 10) * 27.5, cy: gy + 14 + Math.floor(k / 10) * 27 }));
        }
      }
      res.push(s("text", { class: `scr-big${zero ? " z" : ""}`, x: 420, y: gy + 92 }, String(merged)));
      res.push(s("text", { class: "scr-unitlab", x: 424, y: gy + 142 }, zero ? "merged PRs" : "merged PRs, one dot each"));
      kids.push(s("g", { class: "scr-res" }, ...res));
      kids.push(s("text", { class: "scr-ask", x: 110, y: gy + 76 }, zero ? "…and this one?" : "How many merged?"));
      return s("g", {}, ...kids);
    };

    // Small multiples: one tile per worker.
    const X0 = 880, TW = 146, TH = 112, GAP = 10;
    const tile = (row, gid, col, y) => {
      const [wf, name, runs, merged, w1, w2] = row;
      const x = X0 + col * (TW + GAP);
      const kids = [
        s("title", {}, `${wf}: ${fmt(runs)} runs, ${merged} merged${w1 ? `; ${w1} ${w2}` : ""}`),
        s("rect", { class: "scr-tile", x, y, width: TW, height: TH, rx: 10 }),
        s("text", { class: "scr-tn", x: x + 12, y: y + 27 }, name),
        s("text", { class: "scr-tc", x: x + 12, y: y + 74 }, String(merged)),
        s("text", { class: "scr-tr", x: x + 12, y: y + 101 }, `${fmt(runs)} runs`),
      ];
      if (merged) {
        for (let k = 0; k < merged; k++) {
          kids.push(s("circle", { class: gid === "pre" ? "scr-td open" : "scr-td", r: 2.8,
            cx: x + 72 + (k % 10) * 7, cy: y + 44 + Math.floor(k / 10) * 7 }));
        }
      } else {
        kids.push(s("text", { class: "scr-tw", x: x + 52, y: y + 52 }, w1));
        kids.push(s("text", { class: "scr-tw", x: x + 52, y: y + 74 }, w2));
      }
      const out = [s("g", { class: gid === "zero" ? "scr-z" : gid === "chk" ? "scr-c" : "" }, ...kids)];
      if (HOT.has(wf)) out.push(s("rect", { class: "scr-hot", x: x - 5, y: y - 5, width: TW + 10, height: TH + 10, rx: 13 }));
      return out;
    };
    const R1 = 330, R2 = R1 + TH + 12, R3 = 612, R4 = 770;
    const lab = GROUPS[0].rows, pre = GROUPS[1].rows, chk = GROUPS[2].rows, zero = GROUPS[3].rows;
    const merged = [
      s("text", { class: "scr-lab", x: X0, y: R1 - 14 }, s("tspan", { class: "g" }, String(labelled)), " LABELLED MERGES · 11 WORKERS"),
      ...lab.slice(0, 6).flatMap((r, i) => tile(r, "lab", i, R1)),
      ...lab.slice(6).flatMap((r, i) => tile(r, "lab", i, R2)),
      s("text", { class: "scr-lab", x: X0, y: R3 - 14 }, s("tspan", { class: "g" }, `+${prefixed}`), " BY PREFIX"),
      ...pre.flatMap((r, i) => tile(r, "pre", i, R3)),
    ];
    const none = [
      s("text", { class: "scr-lab", x: X0 + 2 * (TW + GAP), y: R3 - 14 }, "4 CHECKS · NOTHING ADOPTED"),
      ...chk.flatMap((r, i) => tile(r, "chk", i + 2, R3)),
      s("text", { class: "scr-lab", x: X0, y: R4 - 14 }, "5 ZEROS · NO ACCEPTED OUTPUT"),
      ...zero.flatMap((r, i) => tile(r, "zero", i, R4)),
    ];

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
        h("h2", {}, "Same 1,704 runs: fifty merges for one worker, none for another")),
      measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
        values: [["worker runs", fmt(RUNS)], ["labelled merges", labelled], ["by prefix", prefixed]] }),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `Debug logging and code quality each ran ${fmt(A[2])} times: ${A[3]} merged pull requests against none. Small multiples of all 22 self-care workers: ${labelled} labelled merges across 11 workers, ${prefixed} more by title prefix, four checks with nothing adopted and five workers with no accepted output.` },
        s("text", { class: "scr-lab", x: 110, y: 316 }, "TWO WORKERS · SAME RUNS"),
        hero(A, 380, false), hero(B, 640, true),
        s("g", { class: "scr-grid" }, ...merged, s("g", { class: "scr-g-n" }, ...none))),
      h("div", { class: "scr-ev1" }, evidenceButton(baseline), h("span", {}, "Why: the baseline step failed")),
      h("div", { class: "scr-ev2" }, evidenceButton(incomplete), h("span", {}, "An agent's incomplete report")));

    const TOTAL = 3;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      `Two self-care workers, debug logging and code quality, each ran ${fmt(A[2])} times in the month. Which one merged anything?`,
      `Debug logging merged ${A[3]} pull requests, one dot each; code quality merged none, because its runs never got past a setup step.`,
      `All 22 workers as small multiples: ${labelled} labelled merges across 11 workers, plus ${prefixed} found by title prefix. Run counts barely predict the totals.`,
      "Four check workers had nothing adopted and five had no accepted output: two stopped in setup, three reached the agent and came back incomplete or declined.",
    ];
    return {
      id: "self-care-results",
      group: "results",
      el,
      notes: `What: Debug logging and code quality each ran ${fmt(A[2])} times; one merged ${A[3]} pull requests, the other none. Across all 22 self-care workers, ${fmt(RUNS)} runs produced ${labelled} labelled merges plus ${prefixed} by title prefix.\nWhy: Runs are dispatches, mostly short no-ops; counting merges per worker shows where output really comes from.\nWhen: Of the five zero-output workers, two never got past setup and three reached the agent and reported incomplete or were declined, so fixing setup is the cheapest win.\nMeasured: Actions runs per worker lock file and pull requests merged in the window by label or title prefix, 2026-11-11 to 2026-12-11, snapshot 2026-12-11. Labels are a lower bound; cost per merge is not computed.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11, debug logging and code quality each ran ${fmt(A[2])} times: ${A[3]} merged pull requests against none. All 22 self-care workers ran ${fmt(RUNS)} times and merged ${labelled} labelled pull requests plus ${prefixed} by title prefix; five produced no accepted output.`,
        blocks: [
          { type: "table", caption: "Runs and merged pull requests per worker (snapshot 2026-12-11)", columns: ["Group", "Worker", "Runs", "Merged PRs", "Outcome"],
            rows: GROUPS.flatMap(g => g.rows.map(([wf, , runs, mergedPrs, w1, w2]) => [
              { lab: "merged, labelled", pre: "merged, title prefix", chk: "check, nothing adopted", zero: "no accepted output" }[g.id],
              wf, runs, mergedPrs, w1 ? `${w1} ${w2}` : "merged"])) },
          { type: "text", text: `Totals: ${fmt(RUNS)} runs across ${all.length} workers; ${labelled} merged PRs carry the self-care label (34% of 526 repository merges in the window); ${prefixed} more matched a worker title prefix without the label. Runs include pre-activation no-ops; cost per merge is not computed.` },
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
