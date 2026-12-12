// code-improvement (dashboard band, Peak): Trace across panels. Panel 1: the worker's merge history (152 merged,
// then nothing). Panel 2: one dispatch traced step by step until it stops at the e2e baseline. Panel 3: the e2e
// errors wired to the config line that installs only Chromium and no PostgreSQL. Footer: the limits.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:05Z); refresh plan in ../refresh/code-improvement.md.
window.CracktroDeck.slide({
  id: "code-improvement",
  css: `
    .ci { color: #f0f6fc; }
    .ci header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .ci h2 { margin: 12px 0 14px; max-width: 1640px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .ci .ck-kicker { color: #79c0ff; }
    .ci .ck-measured { text-align: left; }
    .ci-panel { position: absolute; border: 1.5px solid #30363d; border-radius: 14px; background: #0d1117e6;
      transition: opacity .5s, transform .5s, border-color .5s; }
    .ci-panel .pt { position: absolute; left: 20px; right: 20px; top: 12px; display: flex; align-items: center; gap: 12px;
      color: #8b949e; font: 600 17px/1.3 var(--mono); letter-spacing: .06em; }
    .ci-panel .pt b { color: #cae8ff; font-weight: 650; }
    .ci-panel .pt .evb { margin-left: auto; }
    .ci-hist { left: 110px; top: 362px; width: 800px; height: 310px; }
    .ci-hist svg.chart { position: absolute; left: 20px; top: 52px; width: 760px; height: 246px; overflow: visible; }
    .ci-hist .bar { fill: #58a6ff; }
    .ci-hist .base { stroke: #8b949e; stroke-width: 1.5; }
    .ci-hist .flat { stroke: #8b949e; stroke-width: 3; stroke-dasharray: 2 6; stroke-linecap: round; }
    .ci-hist .win { fill: #f8514926; stroke: #f85149; stroke-width: 1.5; stroke-dasharray: 6 5; }
    .ci-hist .wint { fill: #ffa198; font: 700 22px var(--mono); }
    .ci-hist .winn { fill: #c9d1d9; font: 450 16px var(--sans); }
    .ci-hist .lbl { fill: #cae8ff; font: 650 20px var(--mono); }
    .ci-hist .sub { fill: #c9d1d9; font: 450 16px var(--sans); }
    .ci-hist .axis { fill: #8b949e; font: 500 15px var(--mono); }
    .ci-hist .pg { opacity: 0; transition: opacity .5s; }
    .ci-hist .pg line { stroke: #d29922; stroke-width: 2.5; }
    .ci-hist .pg text { fill: #e3b341; font: 600 15px var(--mono); }
    .ci[data-step="2"] .ci-hist .pg, .ci[data-step="3"] .ci-hist .pg { opacity: 1; }
    .ci-trace { left: 970px; top: 362px; width: 840px; height: 310px; }
    .ci-trace .rail { position: absolute; left: 38px; top: 66px; width: 3px; height: 222px; background: #30363d; }
    .ci-trace .run { position: absolute; left: 38px; top: 66px; width: 3px; height: 0; background: #58a6ff; transition: height 1.4s ease-out; }
    .ci-trace .tok { position: absolute; left: 30px; top: 58px; width: 19px; height: 19px; border-radius: 50%; background: #79c0ff;
      box-shadow: 0 0 0 5px #79c0ff33; transition: top 1.4s ease-out, background .3s 1.2s, box-shadow .3s 1.2s; }
    .ci-trace .st { position: absolute; left: 66px; right: 20px; display: flex; align-items: baseline; gap: 14px;
      color: #c9d1d9; font: 500 19px/1.2 var(--mono); }
    .ci-trace .st .m { width: 22px; font-weight: 800; }
    .ci-trace .ok .m { color: #7ee787; }
    .ci-trace .st .why { color: #8b949e; font: 450 16px var(--sans); }
    .ci-trace .never { color: #8b949e; }
    .ci-trace .never .m { color: #8b949e; }
    .ci-trace .never span:nth-child(2) { text-decoration: line-through; text-decoration-color: #8b949eaa; }
    .ci-trace .chips { position: absolute; left: 92px; top: 190px; display: flex; gap: 10px; }
    .ci-chip { padding: 6px 12px; border: 1.5px solid #2ea043; border-radius: 8px; color: #c9d1d9; background: #12261e;
      font: 550 17px/1.2 var(--mono); white-space: nowrap; }
    .ci-chip b { color: #7ee787; }
    .ci-chip.bad { border-color: #f85149; background: #2d1214; color: #ffdcd7; }
    .ci-chip.bad b { color: #ffa198; }
    .ci-trace .halt { position: absolute; right: 20px; top: 66px; width: 230px; color: #c9d1d9; font: 450 17px/1.35 var(--sans); text-align: right; }
    .ci-trace .halt b { display: block; color: #ffa198; font: 750 36px/1.1 var(--mono); }
    .ci-hide { opacity: 0; transform: translateY(14px); visibility: hidden; }
    .ci:not([data-step="0"]) .ci-trace { opacity: 1; transform: none; visibility: visible; }
    .ci:not([data-step="0"]) .ci-trace .run { height: 142px; }
    .ci:not([data-step="0"]) .ci-trace .tok { top: 200px; background: #f85149; box-shadow: 0 0 0 6px #f8514940; }
    .ci-log { left: 110px; top: 692px; width: 800px; height: 262px; }
    .ci-cfg { left: 970px; top: 692px; width: 840px; height: 262px; }
    .ci[data-step="2"] .ci-log, .ci[data-step="3"] .ci-log,
    .ci[data-step="2"] .ci-cfg, .ci[data-step="3"] .ci-cfg { opacity: 1; transform: none; visibility: visible; }
    .ci-log .rows, .ci-cfg pre { position: absolute; left: 20px; right: 20px; top: 52px; margin: 0; }
    .ci-log .row { display: grid; grid-template-columns: 64px 1fr; gap: 14px; align-items: start; margin: 0 0 14px; }
    .ci-log .n { color: #ffa198; font: 750 30px/1 var(--mono); text-align: right; }
    .ci-log .n.ok { color: #8b949e; }
    .ci-log .t { color: #c9d1d9; font: 450 17px/1.3 var(--sans); }
    .ci-log code { display: block; margin-bottom: 4px; color: #ffdcd7; font: 500 16px/1.3 var(--mono); }
    .ci-cfg pre { padding: 0; color: #c9d1d9; font: 500 17px/25px var(--mono); }
    .ci-cfg .ln { display: block; padding: 0 12px 0 60px; position: relative; white-space: pre; }
    .ci-cfg .ln::before { content: attr(data-n); position: absolute; left: 6px; width: 40px; text-align: right; color: #8b949e; }
    .ci-cfg .hot { background: #bb800926; box-shadow: inset 4px 0 #d29922; color: #f0f6fc; }
    .ci-cfg .e2e { background: #f8514922; box-shadow: inset 4px 0 #f85149; color: #f0f6fc; }
    .ci-cfg .gap { position: absolute; left: 20px; right: 20px; bottom: 14px; color: #e3b341; font: 600 17px/1.3 var(--sans); }
    .ci-wires { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; pointer-events: none; overflow: visible; }
    .ci-wires path { fill: none; stroke-width: 2.5; stroke-dasharray: 8 7; opacity: 0; transition: opacity .5s .3s; }
    .ci-wires .w1 { stroke: #f85149; }
    .ci-wires .w2 { stroke: #d29922; }
    .ci-wires text { fill: #e3b341; font: 650 15px var(--mono); opacity: 0; transition: opacity .5s .3s; }
    .ci[data-step="2"] .ci-wires path, .ci[data-step="3"] .ci-wires path,
    .ci[data-step="2"] .ci-wires text, .ci[data-step="3"] .ci-wires text { opacity: 1; }
    .ci-foot { position: absolute; left: 110px; right: 110px; top: 972px; display: flex; align-items: flex-start; gap: 14px;
      color: #8b949e; font: 500 18px/1.35 var(--mono); opacity: 0; visibility: hidden; transition: opacity .5s; }
    .ci-foot b { color: #c9d1d9; }
    .ci[data-step="3"] .ci-foot { opacity: 1; visibility: visible; }
    @media (prefers-reduced-motion: reduce) { .ci-trace .run, .ci-trace .tok, .ci-panel { transition: none; } }
    body.light .ci-panel { background: #ffffffee; border-color: #d0d7de; }
    body.light .ci-panel .pt b { color: #0969da; }
    body.light .ci-hist .bar { fill: #0969da; }
    body.light .ci-hist .lbl { fill: #0550ae; }
    body.light .ci-hist .sub, body.light .ci-hist .winn { fill: #24292f; }
    body.light .ci-hist .wint { fill: #cf222e; }
    body.light .ci-hist .pg text { fill: #9a6700; }
    body.light .ci-trace .st, body.light .ci-log .t, body.light .ci-cfg pre, body.light .ci-trace .halt { color: #24292f; }
    body.light .ci-trace .ok .m { color: #1a7f37; }
    body.light .ci-trace .never, body.light .ci-trace .never .m { color: #57606a; }
    body.light .ci-chip { background: #dafbe1; border-color: #1a7f37; color: #24292f; }
    body.light .ci-chip b { color: #1a7f37; }
    body.light .ci-chip.bad { background: #ffebe9; border-color: #cf222e; color: #24292f; }
    body.light .ci-chip.bad b, body.light .ci-trace .halt b, body.light .ci-log .n { color: #cf222e; }
    body.light .ci-log code { color: #82071e; }
    body.light .ci-cfg .hot, body.light .ci-cfg .e2e { color: #24292f; }
    body.light .ci-cfg .gap, body.light .ci-wires text { color: #9a6700; fill: #9a6700; }
    body.light .ci-foot b { color: #24292f; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const SRC = `https://github.com/githubnext/gh-cao/blob/${SHA}/.github/workflows/self-care-code-improvement.md?plain=1`;

    // Merged PRs titled "[dashboard-components] …" per UTC day (all time). Nothing merged after 2026-09-29.
    const MERGES = { "08-29": 5, "08-30": 7, "08-31": 11, "09-01": 11, "09-02": 5, "09-03": 4, "09-04": 15, "09-05": 17,
      "09-06": 16, "09-07": 8, "09-08": 13, "09-09": 8, "09-10": 14, "09-11": 2, "09-26": 3, "09-27": 4, "09-28": 6, "09-29": 3 };
    const MERGED = Object.values(MERGES).reduce((a, b) => a + b, 0);
    const OPENED = 170;
    const RUNS = { total: 1704, failure: 1136, cancelled: 566, success: 2 };

    // History panel: one bar per day, 2026-08-29 .. 2026-12-11.
    const D0 = Date.UTC(2026, 7, 29), DAYS = 105, X0 = 0, X1 = 740, YB = 176, PX = 8;
    const day = md => Math.round((Date.UTC(2026, +md.slice(0, 2) - 1, +md.slice(3)) - D0) / 864e5);
    const dx = i => X0 + (i / (DAYS - 1)) * (X1 - X0);
    const bars = Object.entries(MERGES).map(([md, n]) =>
      s("rect", { class: "bar", x: dx(day(md)) - 2.5, y: YB - n * PX, width: 5.5, height: n * PX, rx: 1.5 }));
    const w0 = dx(day("11-11")), w1 = dx(day("12-11")), pg = dx(day("11-12"));
    const ex14648 = { evidence: {
      kind: "pull", title: "#14648 [dashboard-components] Reuse renderDlRow instead of duplicating dt/dd markup",
      href: "https://github.com/githubnext/gh-cao/pull/14648", first: 1,
      mark: [3, 15],
      lines: ["### Duplicated construct", "", "`data-view.js` and `problem-detail.js` each hand-rolled the same", "`h('div', null, h('dt', null, term), h('dd', null, description))`", "pattern at five call sites (three in `data-view.js`'s document-list,", "entity-card, and issue-list detail renderers; two in", "`problem-detail.js`'s `renderHighlight` and `renderDetailGroup`", "helpers), duplicating a definition-list row construction that", "`view-chrome.js` already builds via the existing `renderDlRow`", "export from `ui-primitives.js`.", "", "### Extraction", "", "Both files now import `renderDlRow` from `./ui-primitives.js` and", "call it directly at all five sites instead of re-declaring the", "`div`/`dt`/`dd` triple inline."],
      outcome: "Merged 2026-09-29 · 16 min after opening",
      note: "What the worker did when it ran: +15/−20 across 3 files. All time: 170 PRs opened, 152 merged, 18 closed; median 15 min to merge; median 47 changed lines. The last merge was 2026-09-29.",
      source: { kind: "yaml", title: "self-care-code-improvement.md · one draft PR, dashboard JS only", file: ".github/workflows/self-care-code-improvement.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-code-improvement.md?plain=1#L101-L106", first: 101, mark: [103],
        lines: ["  create-pull-request:", "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          "    title-prefix: \"[dashboard-components] \"", "    labels: [dashboard-component-refactor, ai-generated]", "    draft: true", "    max: 1"],
        note: "The title prefix that identifies every PR counted on this slide." },
    } };
    const hist = h("div", { class: "ci-panel ci-hist" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "MERGED PRs PER DAY"), " · all time"), evidenceButton(ex14648.evidence)),
      s("svg", { class: "chart", viewBox: "0 0 760 246", role: "img",
        "aria-label": `Merged code-quality PRs per day from 2026-08-29 to 2026-12-11: ${MERGED} merged between August 29 and September 29, up to 17 in a day, then none. The window November 11 to December 11 is shaded and holds zero PRs.` },
        s("text", { class: "lbl", x: 0, y: 14 }, `${MERGED} merged`),
        s("text", { class: "sub", x: 0, y: 36 }, `of ${OPENED} opened · Aug 29 → Sep 29`),
        s("rect", { class: "win", x: w0, y: 6, width: w1 - w0, height: YB - 6, rx: 8 }),
        s("text", { class: "wint", x: (w0 + w1) / 2, y: 92, "text-anchor": "middle" }, "0 PRs"),
        s("text", { class: "winn", x: (w0 + w1) / 2, y: 116, "text-anchor": "middle" }, "this window"),
        ...bars,
        s("line", { class: "flat", x1: dx(day("09-30")), x2: w0 - 8, y1: YB - 3, y2: YB - 3 }),
        s("line", { class: "base", x1: X0, x2: X1, y1: YB, y2: YB }),
        s("g", { class: "pg" },
          s("line", { x1: pg, x2: pg, y1: YB + 4, y2: YB + 26 }),
          s("text", { x: pg - 6, y: YB + 44, "text-anchor": "end" }, "Nov 12 · e2e now needs PostgreSQL (#20668)")),
        ...[["08-29", "Aug 29"], ["09-29", "Sep 29"], ["11-11", "Nov 11"], ["12-11", "Dec 11"]].map(([md, t], i) =>
          s("text", { class: "axis", x: dx(day(md)), y: YB + 66, "text-anchor": i ? (i === 3 ? "end" : "middle") : "start" }, t))));

    // Trace panel: one live dispatch (run 48390437928, 2026-12-09), step by step.
    const run = {
      kind: "run", title: "SelfCare / Code Quality · Validate dashboard baseline fails at test:e2e",
      href: "https://github.com/githubnext/gh-cao/actions/runs/48390437928", first: 1,
      lines: ["Install dashboard dependencies: success", "Install Chromium: success",
        "Validate dashboard baseline: typecheck ok · lint ok · unit tests 425 files, 4,168 passed",
        "test:e2e — Running 319 tests using 1 worker", "  50 failed", "  4 did not run", "  265 passed (7.0m)",
        "##[error]Process completed with exit code 1.", "agent never started; create_pull_request never called"],
      note: "Run of 2026-12-09. In a sample of 30 failed runs across the window (every 38th), 29 stopped at Validate dashboard baseline and 1 at checkout in pre_activation; 7 of 10 sampled cancelled runs were cancelled inside the same step.",
    };
    const st = (cls, top, mark, label, why) =>
      h("div", { class: `st ${cls}`, style: `top:${top}px` }, h("span", { class: "m" }, mark), h("span", {}, label), why ? h("span", { class: "why" }, why) : null);
    const trace = h("div", { class: "ci-panel ci-trace ci-hide" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "ONE DISPATCH"), " · 2026-12-09 · live mode"), evidenceButton(run)),
      h("div", { class: "rail" }), h("div", { class: "run" }), h("div", { class: "tok" }),
      st("ok", 58, "✓", "pre_activation"),
      st("ok", 92, "✓", "npm ci"),
      st("ok", 126, "✓", "playwright install chromium"),
      st("", 160, "", "Validate dashboard baseline"),
      h("div", { class: "chips" },
        h("span", { class: "ci-chip" }, h("b", {}, "✓"), " typecheck"),
        h("span", { class: "ci-chip" }, h("b", {}, "✓"), " lint"),
        h("span", { class: "ci-chip" }, h("b", {}, "✓"), " unit 4,168"),
        h("span", { class: "ci-chip bad" }, h("b", {}, "✗"), " e2e 50 failed")),
      st("never", 240, "–", "agent", "never starts"),
      st("never", 272, "–", "create_pull_request", "never called"),
      h("div", { class: "halt" }, h("b", {}, "29 of 30"), "sampled failed runs stop at this baseline"));

    // Findings: the e2e errors (run log) and the config that provisions the environment.
    const log = h("div", { class: "ci-panel ci-log ci-hide" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "WHY e2e FAILS"), " · 50 failed tests in that run")),
      h("div", { class: "rows" },
        h("div", { class: "row" }, h("span", { class: "n" }, "25"),
          h("div", { class: "t" }, h("code", {}, "Dashboard tests require an explicitly configured disposable POSTGRES_URL."), "Chrome tests: no PostgreSQL to test against.")),
        h("div", { class: "row" }, h("span", { class: "n" }, "24"),
          h("div", { class: "t" }, h("code", {}, "browserType.launch: Executable doesn't exist at …/webkit-2388/pw_run.sh"), "Safari tests: WebKit was never installed.")),
        h("div", { class: "row" }, h("span", { class: "n ok" }, "1"),
          h("div", { class: "t" }, "ordinary assertion failure: the only one that is about code."))));
    const cfgEv = { evidence: {
      kind: "yaml", title: "pre-agent-steps: installs Chromium only, then runs the full e2e suite", file: ".github/workflows/self-care-code-improvement.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-code-improvement.md?plain=1#L125-L134", first: 125, mark: [127, 134],
      lines: ["  - name: Install Chromium", "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}",
        "    run: npm exec --prefix dashboard/site -- playwright install --with-deps chromium", "  - name: Validate dashboard baseline",
        "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}", "    run: |",
        "      npm --prefix dashboard/site run typecheck", "      npm --prefix dashboard/site run lint", "      npm --prefix dashboard/site test",
        "      npm --prefix dashboard/site run test:e2e"],
      note: "No step provisions PostgreSQL or sets POSTGRES_URL, and only the Chromium browser is installed; the e2e suite also runs desktop-safari and iphone-safari projects. Since #20668 (2026-11-12) dashboard e2e tests require PostgreSQL.",
    } };
    const cl = (n, cls, text) => h("span", { class: `ln ${cls}`, "data-n": String(n) }, text);
    const cfg = h("div", { class: "ci-panel ci-cfg ci-hide" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "WHAT THE WORKER PROVISIONS"), " · self-care-code-improvement.md"), evidenceButton(cfgEv.evidence)),
      h("pre", {},
        cl(125, "", "- name: Install Chromium"),
        cl(127, "hot", "  run: playwright install --with-deps chromium"),
        cl(128, "", "- name: Validate dashboard baseline"),
        cl(131, "", "    npm run typecheck · npm run lint · npm test"),
        cl(134, "e2e", "    npm run test:e2e")),
      h("div", { class: "gap" }, "No PostgreSQL service, no POSTGRES_URL, no WebKit: the suite cannot pass here, whatever the code."));

    const wires = s("svg", { class: "ci-wires", viewBox: "0 0 1920 1080", "aria-hidden": "true" },
      s("path", { class: "w1", d: "M1640 584 L1640 664 Q1640 682 1620 682 L580 682 Q560 682 560 692" }),
      s("path", { class: "w2", d: "M910 823 L968 823" }),
      s("text", { x: 939, y: 813, "text-anchor": "middle" }, "why"));

    const issue = { evidence: {
      kind: "issue", title: "#21475 SelfCare Code Quality fails at Validate dashboard baseline",
      href: "https://github.com/githubnext/gh-cao/issues/21475", first: 1,
      lines: ["SelfCare / Code Quality (`self-care-code-improvement`) failed 4 times in about 2.25 hours on 2026-11-24. The `agent` job fails at the step `Validate dashboard baseline`. Full context is in #aw_report.", "", "**Action:** Assign this issue to Copilot to diagnose and fix the baseline step. Acceptance: two consecutive dispatches of the workflow pass `Validate dashboard baseline`."],
      outcome: "Closed as not planned · 2026-12-08",
      note: "Opened by the failures investigator on 2026-11-24. Its own prompt asks whether the baseline needs Playwright browsers or other unprovisioned setup. No fix landed; 26 failure-report issues were filed in the window, the latest (#22334) still open.",
    } };

    const el = h("section", { class: "slide ci", "data-step": "0" },
      h("header", {},
        kicker("Dashboard code health · code-quality worker"),
        h("h2", {}, `A worker with ${MERGED} merged PRs produced none this month: its baseline check fails first`),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11",
          values: [["PRs this window", 0], ["failed runs", RUNS.failure.toLocaleString("en-US")], ["agent starts", 0]] })),
      hist, trace, log, cfg, wires,
      h("footer", { class: "ci-foot" }, evidenceButton(issue.evidence),
        h("span", {}, h("b", {}, `${RUNS.total.toLocaleString("en-US")} runs`), `: ${RUNS.failure.toLocaleString("en-US")} failed, ${RUNS.cancelled} cancelled, ${RUNS.success} green that skipped the agent; runs are not work. `,
          h("b", {}, "#21475"), " asked for a fix and closed not planned. Cause from 3 sampled logs; Dec 4–8 had no runs (credential outage).")));

    const TOTAL = 3;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      `History: the code-quality worker merged ${MERGED} of ${OPENED} PRs between August 29 and September 29, up to 17 a day, then nothing; the shaded window holds zero PRs.`,
      "Trace: a live dispatch on December 9 installs dependencies and Chromium, passes typecheck, lint and 4,168 unit tests, then fails the e2e baseline; the agent never starts. 29 of 30 sampled failed runs stop here.",
      "Cause: 25 of the 50 failed e2e tests need a PostgreSQL URL and 24 need WebKit; the workflow installs only Chromium and provisions no database. Since November 12, e2e tests require PostgreSQL.",
      `Limits: ${RUNS.total.toLocaleString("en-US")} runs, ${RUNS.failure.toLocaleString("en-US")} failed and ${RUNS.cancelled} cancelled; runs are not work. Issue #21475 asked for this fix and was closed not planned. The cause rests on 3 sampled logs.`,
    ];
    return {
      id: "code-improvement",
      group: "dashboard",
      el,
      notes: `What: The code-quality worker merged ${MERGED} small dashboard refactor PRs before October, then nothing; in this window it opened 0 PRs because its pre-agent baseline fails before the agent starts.\nWhy: The baseline runs the full e2e suite, which since 2026-11-12 needs PostgreSQL and also runs Safari projects; the workflow installs only Chromium and no database, so 49 of 50 e2e failures are environment, not code.\nWhen: Every live dispatch from 2026-11-11 to 2026-12-11; no runs on Dec 4–8 during the orchestrator credential outage. Issue #21475 (2026-11-24) asked for a fix and was closed not planned on 2026-12-08.\nMeasured: PRs titled [dashboard-components] (all time, 170 opened, 152 merged); ${RUNS.total} runs of self-care-code-improvement.lock.yml created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:05Z: ${RUNS.failure} failure, ${RUNS.cancelled} cancelled, ${RUNS.success} success with the agent skipped. Failing step from 30 sampled runs; cause from 3 run logs. Runs are not work.`,
      reading: {
        summary: `The code-quality worker merged ${MERGED} of ${OPENED} PRs between 2026-08-29 and 2026-09-29, then none. From 2026-11-11 to 2026-12-11 it opened 0 PRs: ${RUNS.failure.toLocaleString("en-US")} of ${RUNS.total.toLocaleString("en-US")} runs failed, and in a sample 29 of 30 failures stopped at "Validate dashboard baseline" before the agent started. The e2e suite needs PostgreSQL and WebKit, which the workflow never provisions.`,
        blocks: [
          { type: "table", caption: "One live dispatch, run 48390437928 (2026-12-09)",
            columns: ["Step", "Result"],
            rows: [["pre_activation", "passed"], ["npm ci (dashboard)", "passed"], ["playwright install chromium", "passed"],
              ["baseline: typecheck, lint", "passed"], ["baseline: unit tests", "4,168 passed"], ["baseline: test:e2e", "50 of 319 failed"],
              ["agent", "never started"], ["create_pull_request", "never called"]] },
          { type: "table", caption: "Why the 50 e2e tests failed in that run",
            columns: ["Tests", "Error", "Meaning"],
            rows: [["25", "Dashboard tests require an explicitly configured disposable POSTGRES_URL.", "no PostgreSQL provisioned"],
              ["24", "browserType.launch: Executable doesn't exist at …/webkit-2388/pw_run.sh", "WebKit not installed (only Chromium is)"],
              ["1", "expect(locator).toBeVisible() failed", "ordinary assertion"]] },
          { type: "code", text: "- name: Install Chromium\n  run: npm exec --prefix dashboard/site -- playwright install --with-deps chromium\n- name: Validate dashboard baseline\n  run: |\n    npm --prefix dashboard/site run typecheck\n    npm --prefix dashboard/site run lint\n    npm --prefix dashboard/site test\n    npm --prefix dashboard/site run test:e2e" },
          { type: "text", text: `Limits: ${RUNS.total.toLocaleString("en-US")} runs in the window, ${RUNS.failure.toLocaleString("en-US")} failed, ${RUNS.cancelled} cancelled, ${RUNS.success} green with the agent skipped; runs are dispatches, not work. 26 failure-report issues were filed; investigator issue #21475 asked for a fix and was closed not planned on 2026-12-08. The failing step comes from 30 sampled runs and the cause from 3 run logs; no runs happened on 2026-12-04..08 during the orchestrator credential outage.` },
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
