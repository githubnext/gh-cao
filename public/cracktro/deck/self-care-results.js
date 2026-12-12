// self-care-results: two workers with the same 1,704 runs (50 merges vs none), then a strip chart of all 22 self-care workers by merges, split by how often they ran.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T18:49Z); refresh plan in ../refresh/self-care-results.md.
window.CracktroDeck.slide({
  id: "self-care-results",
  css: `
    .eqr { color: #f0f6fc; }
    .eqr header { position: absolute; top: 64px; left: 110px; width: 1500px; }
    .eqr h2 { margin: 12px 0 0; max-width: 1400px; font: 750 64px/1.06 var(--display, var(--sans)); letter-spacing: -.03em; }
    .eqr .ck-kicker { color: #7ee787; }
    .eqr .ck-measured { position: absolute; left: 110px; top: 968px; }
    .eqr > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .eqr-lab { fill: #c9d1d9; font: 650 18px var(--mono); letter-spacing: .08em; }
    .eqr-lab .g { fill: #7ee787; }
    .eqr-hname { fill: #f0f6fc; font: 700 34px var(--sans); }
    .eqr-bar { fill: #6e7681; opacity: .6; }
    .eqr-runs { fill: #c9d1d9; font: 550 22px var(--mono); }
    .eqr-unit { fill: #3fb950; }
    .eqr-ghost { fill: none; stroke: #8b949e; stroke-width: 2; stroke-dasharray: 7 6; }
    .eqr-big { fill: #7ee787; font: 800 112px var(--display, var(--sans)); letter-spacing: -.04em; }
    .eqr-big.z { fill: #f0f6fc; }
    .eqr-unitlab { fill: #c9d1d9; font: 550 20px var(--mono); }
    .eqr-why { fill: #f0f6fc; font: 500 21px var(--sans); }
    .eqr-ask { fill: #c9d1d9; font: 600 30px var(--sans); }
    .eqr-axis { stroke: #6e7681; stroke-width: 2; }
    .eqr-tick { fill: #8b949e; font: 500 17px var(--mono); }
    .eqr-rowlab { fill: #f0f6fc; font: 650 22px var(--sans); }
    .eqr-rowsub { fill: #8b949e; font: 500 18px var(--mono); }
    .eqr-sum { fill: #7ee787; font: 700 22px var(--mono); }
    .eqr-dot { fill: #c9d1d9; stroke: #c9d1d9; stroke-width: 2.5; transition: fill .45s, stroke .45s; }
    .eqr-ring { fill: none; stroke: #f0f6fc; stroke-width: 2.5; }
    .eqr-dl { fill: #f0f6fc; font: 600 19px var(--sans); }
    .eqr-call { fill: #f0f6fc; font: 700 24px var(--sans); }
    .eqr-call2 { fill: #e3b341; font: 600 20px var(--sans); }
    .eqr-peak { fill: #f0f6fc; font: 800 220px var(--display, var(--sans)); letter-spacing: -.05em; }
    .eqr-peak .g { fill: #7ee787; }
    .eqr-peaksub { fill: #c9d1d9; font: 500 30px var(--sans); }
    .eqr-key { fill: #c9d1d9; font: 500 19px var(--sans); }
    .eqr-key b { fill: #f0f6fc; font-weight: 750; }
    .eqr[data-step="3"] .eqr-dot.lab { fill: #3fb950; stroke: #3fb950; }
    .eqr[data-step="3"] .eqr-dot.pre { fill: none; stroke: #3fb950; }
    .eqr[data-step="3"] .eqr-dot.chk { fill: #484f58; stroke: #8b949e; }
    .eqr[data-step="3"] .eqr-dot.zero { fill: #d29922; stroke: #d29922; }
    .eqr-k-lab { fill: #3fb950; } .eqr-k-pre { fill: none; stroke: #3fb950; stroke-width: 2.5; }
    .eqr-k-chk { fill: #484f58; stroke: #8b949e; stroke-width: 2.5; } .eqr-k-zero { fill: #d29922; }
    .eqr-res, .eqr-ask, .eqr-hero, .eqr-chart, .eqr-s1, .eqr-s2, .eqr-s3, .eqr-ev1, .eqr-ev2, .eqr-ev3 { transition: opacity .45s; }
    .eqr-res, .eqr-chart, .eqr-s1, .eqr-s2, .eqr-s3, .eqr-ev1, .eqr-ev2, .eqr-ev3 { opacity: 0; }
    .eqr[data-step="1"] .eqr-s1 { opacity: 1; }
    .eqr-ev1, .eqr-ev2, .eqr-ev3 { position: absolute; display: flex; align-items: center; gap: 12px; color: #c9d1d9;
      font: 500 19px var(--sans); visibility: hidden; }
    .eqr-ev1 { left: 560px; top: 470px; }
    .eqr-ev2 { left: 560px; top: 734px; }
    .eqr-ev3 { left: 960px; top: 896px; }
    .eqr:not([data-step="0"]) .eqr-res, .eqr:not([data-step="0"]) .eqr-ev1, .eqr:not([data-step="0"]) .eqr-ev2 { opacity: 1; visibility: visible; }
    .eqr:not([data-step="0"]) .eqr-ask { opacity: 0; }
    .eqr[data-step="2"] .eqr-chart, .eqr[data-step="3"] .eqr-chart, .eqr[data-step="2"] .eqr-s2 { opacity: 1; }
    .eqr[data-step="2"] .eqr-hero, .eqr[data-step="3"] .eqr-hero { opacity: .5; }
    .eqr[data-step="3"] .eqr-s3, .eqr[data-step="3"] .eqr-ev3 { opacity: 1; visibility: visible; }
    body.light .eqr { color: #1f2328; }
    body.light .eqr .ck-kicker { color: #1a7f37; }
    body.light .eqr-lab, body.light .eqr-runs, body.light .eqr-peaksub, body.light .eqr-unitlab, body.light .eqr-ask, body.light .eqr-key { fill: #424a53; }
    body.light .eqr-lab .g, body.light .eqr-peak .g, body.light .eqr-big, body.light .eqr-sum { fill: #1a7f37; }
    body.light .eqr-hname, body.light .eqr-big.z, body.light .eqr-why, body.light .eqr-rowlab, body.light .eqr-dl,
    body.light .eqr-call, body.light .eqr-peak, body.light .eqr-key b { fill: #1f2328; }
    body.light .eqr-call2 { fill: #7d4e00; }
    body.light .eqr-bar { fill: #8c959f; }
    body.light .eqr-unit { fill: #1a7f37; }
    body.light .eqr-ghost { stroke: #59636e; }
    body.light .eqr-axis { stroke: #8c959f; }
    body.light .eqr-tick, body.light .eqr-rowsub { fill: #59636e; }
    body.light .eqr-dot { fill: #59636e; stroke: #59636e; }
    body.light .eqr-ring { stroke: #1f2328; }
    body.light .eqr[data-step="3"] .eqr-dot.lab, body.light .eqr-k-lab { fill: #1a7f37; stroke: #1a7f37; }
    body.light .eqr[data-step="3"] .eqr-dot.pre, body.light .eqr-k-pre { fill: none; stroke: #1a7f37; }
    body.light .eqr[data-step="3"] .eqr-dot.chk, body.light .eqr-k-chk { fill: #d0d7de; stroke: #59636e; }
    body.light .eqr[data-step="3"] .eqr-dot.zero, body.light .eqr-k-zero { fill: #9a6700; stroke: #9a6700; }
    body.light .eqr-ev1, body.light .eqr-ev2, body.light .eqr-ev3 { color: #424a53; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // [worker workflow, display name, runs, merged PRs, outcome group]; runs = Actions runs per lock file in the window.
    // Groups: lab = merged with the self-care label, pre = merged by title prefix, chk = check worker with nothing adopted,
    // zero = no accepted output (setup failure before the agent, agent incomplete, or proposals declined).
    const WORKERS = [
      ["dashboard-debug-logging", "Debug logging", 1704, 50, "lab"],
      ["server-go-logging", "Go logging", 1705, 43, "lab"],
      ["accessibility-checker", "Accessibility", 1705, 17, "lab"],
      ["docs-maintainer", "Docs", 28, 15, "lab"],
      ["specs-maintainer", "Specs", 30, 13, "lab"],
      ["glossary", "Glossary", 28, 13, "lab"],
      ["calesi-design-principles", "Calesi design", 1704, 9, "lab"],
      ["reactive-ui-expert", "Reactive UI", 1703, 7, "lab"],
      ["database-architecture", "Database", 35, 4, "lab"],
      ["server-soc2", "Server SOC 2", 31, 3, "lab"],
      ["dashboard-data-schema", "Data schema", 27, 3, "lab"],
      ["data-acquisition-audit", "Data audit", 28, 13, "pre"],
      ["primer-brand-checker", "Primer brand", 1705, 1, "pre"],
      ["pages-health", "Pages health", 116, 0, "chk"],
      ["dashboard-review", "Dash review", 1704, 0, "chk"],
      ["docs-build-time-investigator", "Docs build", 1703, 0, "chk"],
      ["documentation-discoverability", "Docs discovery", 6, 0, "chk"],
      ["code-improvement", "Code quality", 1704, 0, "zero"],
      ["dashboard-language-refactor", "View reuse", 1704, 0, "zero"],
      ["cli-consistency", "CLI consistency", 1705, 0, "zero"],
      ["dashboard-performance", "Dash perf", 1706, 0, "zero"],
      ["agent-discoverability", "Agent discovery", 27, 0, "zero"],
    ];
    const RUNS = WORKERS.reduce((a, w) => a + w[2], 0);
    const count = g => WORKERS.filter(w => w[4] === g);
    const sumMerged = rows => rows.reduce((a, w) => a + w[3], 0);
    const labelled = sumMerged(count("lab")), prefixed = sumMerged(count("pre"));
    const fmt = n => n.toLocaleString("en-US");
    const byWf = Object.fromEntries(WORKERS.map(w => [w[0], w]));
    const A = byWf["dashboard-debug-logging"], B = byWf["code-improvement"];
    // Cohorts: workers dispatched on every orchestrator pass (~1,704 runs) vs workers that ran rarely (6-116 runs).
    const busy = WORKERS.filter(w => w[2] >= 1000), light = WORKERS.filter(w => w[2] < 1000);
    const range = rows => `${fmt(Math.min(...rows.map(w => w[2])))}–${fmt(Math.max(...rows.map(w => w[2])))}`;
    const busyZero = busy.filter(w => !w[3]);

    // Left: two workers with identical run counts.
    const hero = (row, y, zero) => {
      const [wf, name, runs, merged] = row;
      const gy = y + 68, res = [];
      if (zero) {
        res.push(s("rect", { class: "eqr-ghost", x: 110, y: gy, width: 276, height: 136, rx: 10 }));
        res.push(s("text", { class: "eqr-why", x: 248, y: gy + 62, "text-anchor": "middle" }, "stopped before"));
        res.push(s("text", { class: "eqr-why", x: 248, y: gy + 92, "text-anchor": "middle" }, "the agent"));
      } else {
        for (let k = 0; k < merged; k++) {
          res.push(s("circle", { class: "eqr-unit", r: 10, cx: 124 + (k % 10) * 27.5, cy: gy + 14 + Math.floor(k / 10) * 27 }));
        }
      }
      res.push(s("text", { class: `eqr-big${zero ? " z" : ""}`, x: 416, y: gy + 96 }, String(merged)));
      res.push(s("text", { class: "eqr-unitlab", x: 420, y: gy + 150 }, zero ? "merged PRs" : "merged PRs, one dot each"));
      return s("g", {},
        s("title", {}, `${wf}: ${fmt(runs)} runs, ${merged} merged pull requests`),
        s("text", { class: "eqr-hname", x: 110, y }, name),
        s("rect", { class: "eqr-bar", x: 110, y: y + 22, width: 380, height: 14, rx: 3 }),
        s("text", { class: "eqr-runs", x: 506, y: y + 37 }, `${fmt(runs)} runs`),
        s("g", { class: "eqr-res" }, ...res),
        s("text", { class: "eqr-ask", x: 110, y: gy + 78 }, zero ? "…and this one?" : "How many merged?"));
    };

    // Right: strip chart, one dot per worker, x = merged PRs; dots that collide stack upward.
    const X0 = 1000, X1 = 1780, MAX = 50, R = 7.5, STEP = 17;
    const xs = m => X0 + (m / MAX) * (X1 - X0);
    const ORDER = { zero: 0, chk: 1, pre: 2, lab: 3 };
    const strip = (rows, base) => {
      const placed = [], out = [];
      const sorted = [...rows].sort((a, b) => a[3] - b[3] || ORDER[a[4]] - ORDER[b[4]] || (a[0] === B[0] ? -1 : 0));
      for (const w of sorted) {
        const x = xs(w[3]);
        let lvl = 0;
        while (placed.some(p => p.lvl === lvl && Math.abs(p.x - x) < 2 * R)) lvl++;
        placed.push({ x, lvl, w });
        const cy = base - lvl * STEP;
        out.push(s("circle", { class: `eqr-dot ${w[4]}`, r: R, cx: x, cy }, s("title", {}, `${w[0]}: ${fmt(w[2])} runs, ${w[3]} merged`)));
        if (w[0] === A[0] || w[0] === B[0]) out.push(s("circle", { class: "eqr-ring", r: R + 6, cx: x, cy }));
      }
      return { out, placed };
    };
    const BY = 612, LY = 806;
    const top = strip(busy, BY), bot = strip(light, LY);
    const at = (pl, wf) => pl.find(p => p.w[0] === wf);
    const label = (pl, base, wf, text, dy, anchor = "middle", dx = 0) => {
      const p = at(pl, wf);
      return s("text", { class: "eqr-dl", x: p.x + dx, y: base - p.lvl * STEP + dy, "text-anchor": anchor }, text);
    };
    const busyTop = BY - (Math.max(...top.placed.filter(p => !p.w[3]).map(p => p.lvl)) * STEP);
    const lightTop = LY - (Math.max(...bot.placed.filter(p => !p.w[3]).map(p => p.lvl)) * STEP);
    const ticks = [0, 10, 20, 30, 40, 50].flatMap(t => [
      s("line", { class: "eqr-axis", x1: xs(t), x2: xs(t), y1: 838, y2: 846 }),
      s("text", { class: "eqr-tick", x: xs(t), y: 870, "text-anchor": "middle" }, String(t)),
    ]);
    const zeroGroups = count("zero");
    const keyItem = (x, y, cls, n, text) => [
      s("circle", { class: cls, r: R, cx: x, cy: y - 6 }),
      s("text", { class: "eqr-key", x: x + 16, y }, s("tspan", { "font-weight": 750 }, n), ` ${text}`),
    ];
    const chart = s("g", { class: "eqr-chart" },
      s("text", { class: "eqr-lab", x: 960, y: 316 }, "ALL 22 WORKERS · MERGED PRs EACH"),
      s("text", { class: "eqr-rowlab", x: 960, y: 444 }, `Ran on every pass · ${busy.length} workers`),
      s("text", { class: "eqr-rowsub", x: 960, y: 470 }, `${range(busy)} runs each`),
      s("text", { class: "eqr-sum", x: 1810, y: 444, "text-anchor": "end" }, `${sumMerged(busy)} merged`),
      ...top.out,
      s("text", { class: "eqr-rowlab", x: 960, y: 690 }, `Ran rarely · ${light.length} workers`),
      s("text", { class: "eqr-rowsub", x: 960, y: 716 }, `${range(light)} runs each`),
      s("text", { class: "eqr-sum", x: 1810, y: 690, "text-anchor": "end" }, `${sumMerged(light)} merged`),
      ...bot.out,
      s("line", { class: "eqr-axis", x1: X0 - 14, x2: X1 + 14, y1: 838, y2: 838 }),
      ...ticks,
      s("text", { class: "eqr-tick", x: X1 + 14, y: 896, "text-anchor": "end" }, "merged PRs per worker →"),
      label(top.placed, BY, A[0], `${A[1]} ${A[3]}`, -22, "end", 14),
      label(top.placed, BY, "server-go-logging", "Go logging 43", 34),
      label(bot.placed, LY, "docs-maintainer", "Docs 15", 6, "start", 16),
      label(top.placed, BY, B[0], B[1], 38),
      s("g", { class: "eqr-s2" },
        s("text", { class: "eqr-call", x: xs(0) + 40, y: busyTop - 4 }, `${busyZero.length} of ${busy.length} merged nothing`),
        s("text", { class: "eqr-call2", x: xs(0) + 40, y: busyTop + 24 }, "same dispatches as the top two")),
      s("g", { class: "eqr-s3" },
        ...keyItem(1180, 330 + 24, "eqr-k-lab", String(labelled), `labelled merges · ${count("lab").length} workers`),
        ...keyItem(1530, 330 + 24, "eqr-k-pre", `+${prefixed}`, `by title prefix · ${count("pre").length}`),
        ...keyItem(1180, 330 + 56, "eqr-k-chk", String(count("chk").length), "checks, nothing to adopt"),
        ...keyItem(1530, 330 + 56, "eqr-k-zero", String(zeroGroups.length), "nothing accepted"),
        s("text", { class: "eqr-call2", x: xs(0) + 40, y: busyTop - 4 }, "4 nothing accepted · 2 checks"),
        s("text", { class: "eqr-call2", x: xs(0) + 22, y: lightTop - 34 }, "1 declined · 2 checks")),
    );

    const evMerged = { evidence: {
      kind: "pull",
      title: "#22454 [self-care:debug-logging] Log undecodable navigation routes in link-button-list",
      href: "https://github.com/githubnext/gh-cao/pull/22454",
      first: 3,
      lines: ["**Diagnostic gap:** when a dashboard route in a link-button-list item could not be percent-decoded, the `catch` silently removed `data-nav-page-id`. The navigation link then stopped acting as a page link with no trace of why."],
      outcome: "Merged · 2026-12-11 · +21 / −0 · 63 min after opening",
      note: "One of debug logging's 50 merged pull requests in the window: a one-file log call with its own test.",
    } }.evidence;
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

    const el = h("section", { class: "slide eqr", "data-step": "0" },
      h("header", {},
        kicker("Results · 22 self-care workers"),
        h("h2", {}, "Equal runs, unequal work: 50 merges against none")),
      measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
        values: [["worker runs", fmt(RUNS)], ["labelled merges", labelled], ["by prefix", prefixed]] }),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `Debug logging and code quality each ran ${fmt(A[2])} times: ${A[3]} merged pull requests against none. Strip chart of all 22 self-care workers by merged pull requests: ${busy.length} workers ran on every pass and merged ${sumMerged(busy)}, ${busyZero.length} of them nothing; ${light.length} workers ran rarely and merged ${sumMerged(light)}. In total ${labelled} labelled merges across ${count("lab").length} workers, ${prefixed} more by title prefix, ${count("chk").length} checks with nothing to adopt and ${zeroGroups.length} workers with nothing accepted.` },
        s("g", { class: "eqr-hero" },
          s("text", { class: "eqr-lab", x: 110, y: 316 }, "TWO WORKERS · SAME RUNS"),
          hero(A, 380, false), hero(B, 640, true)),
        s("g", { class: "eqr-s1" },
          s("text", { class: "eqr-peak", x: 1010, y: 590 }, s("tspan", { class: "g" }, String(A[3])), " : ", String(B[3])),
          s("text", { class: "eqr-peaksub", x: 1016, y: 700 }, `Same ${fmt(A[2])} dispatches. One worker landed`),
          s("text", { class: "eqr-peaksub", x: 1016, y: 742 }, "fifty changes; the other kept stopping before its agent.")),
        chart),
      h("div", { class: "eqr-ev1" }, evidenceButton(evMerged), h("span", {}, "One of the 50")),
      h("div", { class: "eqr-ev2" }, evidenceButton(baseline), h("span", {}, "Why zero: setup failed")),
      h("div", { class: "eqr-ev3" }, evidenceButton(incomplete),
        h("span", {}, "Nothing accepted: 2 stopped in setup, 2 agents reported incomplete, 1 declined")));

    const TOTAL = 3;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      `Two self-care workers, debug logging and code quality, each ran ${fmt(A[2])} times in the month. Which one merged anything?`,
      `Debug logging merged ${A[3]} pull requests, one dot each. Code quality merged none: its runs stopped at a setup step before the agent.`,
      `All 22 workers by merges. ${busy.length} ran on every pass and merged ${sumMerged(busy)}, yet ${busyZero.length} of them merged nothing; ${light.length} rarely-run workers merged ${sumMerged(light)}.`,
      `By outcome: ${labelled} labelled merges across ${count("lab").length} workers, ${prefixed} more by title prefix, ${count("chk").length} checks with nothing to adopt, and ${zeroGroups.length} workers with nothing accepted: two stopped in setup, two reported incomplete, one declined.`,
    ];
    return {
      id: "self-care-results",
      group: "results",
      el,
      notes: `What: Debug logging and code quality each ran ${fmt(A[2])} times; one merged ${A[3]} pull requests, the other none. Across all 22 self-care workers, ${fmt(RUNS)} runs produced ${labelled} labelled merges plus ${prefixed} by title prefix. ${busy.length} workers ran on every orchestrator pass and ${busyZero.length} of them merged nothing.\nWhy: Runs are dispatches, mostly short no-ops; counting merges per worker shows where accepted work comes from. Do not read the run counts as cost per merge.\nWhen: Of the five workers with nothing accepted, two never got past setup, two reached the agent and reported incomplete, and one had its proposals declined, so fixing setup is the cheapest win.\nMeasured: Actions runs per worker lock file and pull requests merged in the window by label or title prefix, 2026-11-11 to 2026-12-11, snapshot 2026-12-11. Labels are a lower bound; cost per merge is not computed.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11, debug logging and code quality each ran ${fmt(A[2])} times: ${A[3]} merged pull requests against none. All 22 self-care workers ran ${fmt(RUNS)} times and merged ${labelled} labelled pull requests plus ${prefixed} by title prefix; ${busyZero.length} of the ${busy.length} workers that ran on every pass merged nothing, and five workers had nothing accepted.`,
        blocks: [
          { type: "table", caption: "Runs and merged pull requests per worker (snapshot 2026-12-11)", columns: ["Worker", "Runs", "Merged PRs", "Outcome"],
            rows: WORKERS.map(([wf, , runs, mergedPrs, g]) => [wf, runs, mergedPrs,
              { lab: "merged, labelled", pre: "merged, title prefix", chk: "check, nothing adopted", zero: "nothing accepted" }[g]]) },
          { type: "text", text: `Totals: ${fmt(RUNS)} runs across ${WORKERS.length} workers; ${labelled} merged PRs carry the self-care label (34% of 526 repository merges in the window); ${prefixed} more matched a worker title prefix without the label. Nothing accepted: code-improvement and dashboard-language-refactor stopped before the agent; cli-consistency and dashboard-performance reported incomplete; agent-discoverability proposals were closed as not planned. Runs include pre-activation no-ops; cost per merge is not computed.` },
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
