// reactive-ui-expert (dashboard band): Code ↔ consequence split. One real view diff (#22401) on the left,
// where the counting runs (main thread vs data worker) on the right, then the worker's 8-PR ledger and its limits.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:05Z); refresh plan in ../refresh/reactive-ui-expert.md.
window.CracktroDeck.slide({
  id: "reactive-ui-expert",
  css: `
    .rui { --ac: #79c0ff; color: #f0f6fc; }
    .rui header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .rui h2 { margin: 12px 0 14px; max-width: 1560px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .rui .ck-kicker { color: #79c0ff; }
    .rui-code { position: absolute; left: 110px; width: 820px; border: 1.5px solid #30363d; border-radius: 14px;
      background: #0d1117e6; overflow: hidden; transition: opacity .5s, transform .5s; }
    .rui-code .bar { display: flex; justify-content: space-between; gap: 16px; padding: 10px 18px; background: #161b22;
      border-bottom: 1px solid #30363d; color: #8b949e; font: 550 18px/1.3 var(--mono); }
    .rui-code .bar b { color: #cae8ff; font-weight: 650; }
    .rui-code pre { margin: 0; padding: 10px 0; font: 500 18px/24px var(--mono); color: #c9d1d9; }
    .rui-code .ln { display: block; padding: 0 18px 0 46px; position: relative; white-space: pre; transition: background .45s, color .45s, opacity .45s; }
    .rui-code .ln::before { content: attr(data-g); position: absolute; left: 18px; width: 20px; color: #8b949e; }
    .rui-code .k { color: #79c0ff; }
    .rui-code .v { color: #a5d6ff; }
    .rui-view { top: 318px; }
    .rui-query { top: 760px; opacity: 0; transform: translateY(14px); }
    .rui-view .add { display: none; }
    .rui:not([data-step="0"]) .rui-view .add { display: block; background: #12261e; color: #7ee787; }
    .rui:not([data-step="0"]) .rui-view .add::before { content: "+"; color: #7ee787; }
    .rui:not([data-step="0"]) .rui-view .del { background: #2d1214; color: #ffa198; text-decoration: line-through; text-decoration-color: #ffa19899; }
    .rui:not([data-step="0"]) .rui-view .del::before { content: "−"; color: #ffa198; }
    .rui[data-step="0"] .rui-view .hot { background: #1f6feb33; box-shadow: inset 4px 0 #79c0ff; }
    .rui:not([data-step="0"]) .rui-query { opacity: 1; transform: none; }
    .rui-query .ln.hot { background: #1f6feb33; box-shadow: inset 4px 0 #79c0ff; }
    .rui-ev { position: absolute; left: 110px; top: 988px; display: flex; align-items: center; gap: 14px; width: 820px;
      color: #c9d1d9; font: 450 20px/1.3 var(--sans); opacity: 0; visibility: hidden; transition: opacity .5s; }
    .rui:not([data-step="0"]) .rui-ev { opacity: 1; visibility: visible; }
    .rui-map { position: absolute; left: 1000px; top: 318px; width: 810px; height: 330px; overflow: visible; }
    .rui-map .lane { fill: #0d1117; stroke: #30363d; stroke-width: 1.5; }
    .rui-map .lane-t { fill: #8b949e; font: 600 17px var(--mono); letter-spacing: .08em; }
    .rui-map .db { fill: #0d1117; stroke: #58a6ff; stroke-width: 2; }
    .rui-map .db-t { fill: #cae8ff; font: 600 17px var(--mono); }
    .rui-map .row { fill: #79c0ff; }
    .rui-map .cnt rect { fill: #1f6feb; }
    .rui-map .cnt text { fill: #f0f6fc; font: 700 18px var(--mono); }
    .rui-map .note { fill: #c9d1d9; font: 450 18px var(--sans); }
    .rui-map .chart rect { fill: #79c0ff; }
    .rui-map .flow { fill: none; stroke: #58a6ff; stroke-width: 2.5; stroke-dasharray: 7 7; }
    .rui-map .tok { fill: #79c0ff; opacity: .85; }
    .rui-before, .rui-after { transition: opacity .55s; }
    .rui-after { opacity: 0; }
    .rui:not([data-step="0"]) .rui-before { opacity: 0; }
    .rui:not([data-step="0"]) .rui-after { opacity: 1; }
    .rui-map .fm-out { --c: #58a6ff; }
    .rui-led { position: absolute; left: 1000px; top: 670px; width: 810px; opacity: 0; transform: translateY(14px); transition: opacity .5s, transform .5s; }
    .rui[data-step="2"] .rui-led, .rui[data-step="3"] .rui-led { opacity: 1; transform: none; }
    .rui-led .title { margin: 0 0 8px; color: #c9d1d9; font: 600 19px/1.3 var(--mono); letter-spacing: .05em; }
    .rui-led .title b { color: #79c0ff; }
    .rui-led svg { width: 810px; height: 250px; overflow: visible; }
    .rui-led .pr { fill: #c9d1d9; font: 550 17px var(--mono); }
    .rui-led .th { fill: #8b949e; font: 450 17px var(--sans); }
    .rui-led .q .th { fill: #cae8ff; }
    .rui-led .bar { fill: #30363d; }
    .rui-led .q .bar { fill: #58a6ff; }
    .rui-led .open .bar { fill: none; stroke: #58a6ff; stroke-dasharray: 5 5; stroke-width: 2; }
    .rui-led .val { fill: #c9d1d9; font: 600 16px var(--mono); }
    .rui-led .axis { fill: #8b949e; font: 500 15px var(--mono); }
    .rui-led .med { stroke: #cae8ff; stroke-width: 2; }
    .rui-led .medt { fill: #cae8ff; font: 650 16px var(--mono); }
    .rui-foot { position: absolute; left: 1000px; right: 110px; top: 978px; display: flex; align-items: flex-start; gap: 14px;
      color: #8b949e; font: 500 18px/1.35 var(--mono); opacity: 0; visibility: hidden; transition: opacity .5s; }
    .rui-foot b { color: #c9d1d9; }
    .rui[data-step="3"] .rui-foot { opacity: 1; visibility: visible; }
    body.light .rui-code { background: #ffffffee; border-color: #d0d7de; }
    body.light .rui-code .bar { background: #f6f8fa; border-color: #d0d7de; color: #57606a; }
    body.light .rui-code .bar b { color: #0969da; }
    body.light .rui-code pre { color: #24292f; }
    body.light .rui-code .k { color: #0550ae; }
    body.light .rui-code .v { color: #0a3069; }
    body.light .rui-map .lane { fill: #ffffff; stroke: #d0d7de; }
    body.light .rui-map .db { fill: #ffffff; }
    body.light .rui-map .db-t, body.light .rui-map .note { fill: #24292f; }
    body.light .rui-led .pr, body.light .rui-led .val { fill: #24292f; }
    body.light .rui-led .q .th { fill: #0550ae; }
    body.light .rui-led .bar { fill: #d0d7de; }
    body.light .rui-led .med { stroke: #0969da; }
    body.light .rui-led .medt { fill: #0969da; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const { aw } = window.CracktroDeck;

    // Every PR the worker opened in the window, by number; hours = mergedAt - createdAt (null = still open).
    const PRS = [
      [22065, "all-campaign memory pane · reactive render", 20.3, false],
      [22155, "link button list · reactive render", 4.7, false],
      [22196, "campaign issue status counts", 8.47, true],
      [22385, "workflow report status counts", 0.98, true],
      [22401, "campaign report status counts", 0.61, true],
      [22405, "Issues page status counts", 4.3, true],
      [22410, "outcome disposition counts", 0.05, true],
      [22465, "workflow run health counts", null, true],
    ];
    const merged = PRS.filter(p => p[2] != null);
    const counting = merged.filter(p => p[3]).length;
    const sorted = merged.map(p => p[2]).sort((a, b) => a - b);
    const median = sorted[(sorted.length - 1) / 2];
    const hrs = v => (v < 1 ? `${Math.round(v * 60)} min` : `${v.toFixed(1)} h`);

    // Code panes: the #22401 view diff (left, top) and the query it added (left, bottom). Lines are verbatim from the merge.
    const ln = (cls, g, ...parts) => h("span", { class: `ln ${cls}`, "data-g": g }, ...parts);
    const kv = (k, v, tail = ",") => [h("span", { class: "k" }, `"${k}"`), ": ", h("span", { class: "v" }, v), tail];
    const view = h("div", { class: "rui-code rui-view" },
      h("div", { class: "bar" }, h("span", {}, h("b", {}, "view"), " campaign-report-status"), h("span", {}, "campaigns.json")),
      h("pre", {},
        ln("", "", '"data": {'),
        ln("del", "", "  ", ...kv("source", '"campaign-reports"')),
        ln("add", "", "  ", ...kv("source", '"campaign-report-status-counts"')),
        ln("", "", "  ", ...kv("route-field", '"campaign"', "")),
        ln("", "", "},"),
        ln("", "", '"y": {'),
        ln("del", "", "  ", ...kv("field", '"safe-output"')),
        ln("add", "", "  ", ...kv("field", '"reports"')),
        ln("", "", "  ", ...kv("type", '"quantitative"')),
        ln("del hot", "", "  ", ...kv("aggregate", '"count"')),
        ln("", "", "  ", ...kv("title", '"Reports"', "")),
        ln("", "", "}")));
    const query = h("div", { class: "rui-code rui-query" },
      h("div", { class: "bar" }, h("span", {}, h("b", {}, "+ query"), " campaign-report-status-counts"), h("span", {}, "dashboard.queries")),
      h("pre", {},
        ln("", "", ...kv("from", '"campaign-reports"')),
        ln("", "", h("span", { class: "k" }, '"aggregate"'), ": {"),
        ln("", "", "  ", ...kv("by", '["campaign", "outcome-status"]')),
        ln("hot", "", "  ", h("span", { class: "k" }, '"values"'), ': [{ "field": "safe-output",'),
        ln("hot", "", '               "as": "reports", "reducer": "count" }]'),
        ln("", "", "}")));

    // Consequence: where the counting runs. Before: every row crosses into the main thread and is counted there.
    // After: the worker counts; only the totals cross.
    const LW = { x: 200, y: 18, h: 128 }, LM = { x: 200, y: 182, h: 128 };
    const rowsAt = (x0, y0) => Array.from({ length: 12 }, (_, i) =>
      s("rect", { class: "row", x: x0 + (i % 6) * 22, y: y0 + Math.floor(i / 6) * 22, width: 16, height: 16, rx: 3 }));
    const cnt = (x, y) => s("g", { class: "cnt" },
      s("rect", { x, y, width: 132, height: 52, rx: 10 }),
      s("text", { x: x + 66, y: y + 33, "text-anchor": "middle" }, "count"));
    const chart = s("g", { class: "chart" },
      ...[46, 30, 18, 8].map((hh, i) => s("rect", { x: 712 + i * 22, y: 284 - hh, width: 16, height: hh, rx: 2 })),
      s("text", { class: "lane-t", x: 758, y: 304, "text-anchor": "middle" }, "chart"));
    const change = aw.box({ cls: "on", x: 100, y: 62, icon: "file", evidence: {
      kind: "markdown", title: "Change contract: the worker counts, not the component", file: ".github/workflows/self-care-reactive-ui-expert.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-reactive-ui-expert.md?plain=1#L162", first: 162,
      lines: ["1. Follow the installed `reactive-ui` and `migrate-dashboard-view` skills subject to this stricter boundary: all selection, filtering, searching, joins, grouping, aggregation, computation, ordering, pagination, and source derivation must be declared in JSON under `dashboard.queries`, executed by the existing query engine in the data Web Worker, and consumed by a declarative view. Do not implement or preserve JavaScript query callbacks, derived source modules, view-specific projections, main-thread row processing, or test-only JavaScript source synthesis as compatibility paths. Effects may only synchronize resolved query results and local interaction state to the smallest owned DOM surface."],
      note: "The prompt forbids main-thread row processing, so every migration moves aggregation into the worker query." } });
    const map = s("svg", { class: "rui-map", viewBox: "0 0 810 330", role: "img",
      "aria-label": "Where the counting runs: before, every campaign report row crosses into the main thread and is counted there; after, the data worker counts and only the totals cross to the chart." },
      s("rect", { class: "lane", x: LW.x, y: LW.y, width: 610, height: LW.h, rx: 12 }),
      s("text", { class: "lane-t", x: LW.x + 16, y: LW.y + 26 }, "DATA WEB WORKER"),
      s("rect", { class: "lane", x: LM.x, y: LM.y, width: 610, height: LM.h, rx: 12 }),
      s("text", { class: "lane-t", x: LM.x + 16, y: LM.y + 26 }, "MAIN THREAD · UI"),
      s("rect", { class: "db", x: 10, y: 110, width: 160, height: 110, rx: 14 }),
      s("text", { class: "db-t", x: 90, y: 152, "text-anchor": "middle" }, "campaign-"),
      s("text", { class: "db-t", x: 90, y: 176, "text-anchor": "middle" }, "reports"),
      s("text", { class: "lane-t", x: 90, y: 204, "text-anchor": "middle" }, "IndexedDB"),
      chart,
      s("g", { class: "rui-before" },
        s("path", { class: "flow", d: "M170 165 C190 165 200 236 222 236" }),
        ...rowsAt(232, 214),
        cnt(386, 222),
        s("path", { class: "flow", d: "M518 248 L700 248" }),
        s("text", { class: "note", x: LW.x + 20, y: LW.y + 74 }, "only fetches rows"),
        s("text", { class: "note", x: 386, y: 298 }, "buildChartPoints, per render")),
      s("g", { class: "rui-after" },
        s("path", { class: "flow", d: "M170 165 C190 165 200 72 222 72" }),
        ...rowsAt(232, 50),
        cnt(386, 58),
        s("path", { class: "flow", d: "M518 84 C640 84 650 200 700 230" }),
        ...[0, 1, 2, 3].map(i => s("circle", { class: "tok", cx: 600 + i * 14, cy: 96 + i * 26, r: 6 })),
        s("text", { class: "note", x: LM.x + 20, y: LM.y + 74 }, "receives the totals, draws them")),
      change);

    // Ledger: one bar per PR on a log-hours axis (0.03 h .. 30 h).
    const BX0 = 430, BX1 = 760, RH = 26;
    const bx = v => BX0 + (Math.log10(Math.max(v, 0.03)) - Math.log10(0.03)) / (Math.log10(30) - Math.log10(0.03)) * (BX1 - BX0);
    const rows = PRS.map(([n, theme, v, q], i) => {
      const y = i * RH;
      return s("g", { class: `${q ? "q" : ""} ${v == null ? "open" : ""}` },
        s("text", { class: "pr", x: 0, y: y + 18 }, `#${n}`),
        s("text", { class: "th", x: 74, y: y + 18 }, theme),
        v == null
          ? s("rect", { class: "bar", x: BX0, y: y + 5, width: BX1 - BX0, height: 16, rx: 3 })
          : s("rect", { class: "bar", x: BX0, y: y + 5, width: Math.max(4, bx(v) - BX0), height: 16, rx: 3 }),
        s("text", { class: "val", x: BX1 + 46, y: y + 18, "text-anchor": "end" }, v == null ? "open" : hrs(v)));
    });
    const ledger = h("div", { class: "rui-led" },
      h("p", { class: "title" }, h("b", {}, `${merged.length} of ${merged.length}`), " closed PRs merged · ",
        h("b", {}, String(PRS.length - merged.length)), " open · time to merge"),
      s("svg", { viewBox: "0 0 810 262", role: "img",
        "aria-label": `All ${PRS.length} pull requests the worker opened in the window: ${merged.length} merged, none closed unmerged, 1 open. Six move status counting into a declarative query. Time to merge ranges from 3 minutes to 20.3 hours, median ${hrs(median)}.` },
        ...rows,
        s("line", { class: "med", x1: bx(median), x2: bx(median), y1: -4, y2: PRS.length * RH + 2 }),
        s("text", { class: "medt", x: bx(median), y: PRS.length * RH + 20, "text-anchor": "middle" }, `median ${hrs(median)}`),
        ...[[0.1, "6 min"], [1, "1 h"], [10, "10 h"]].map(([v, t]) =>
          s("text", { class: "axis", x: bx(v), y: PRS.length * RH + 40, "text-anchor": "middle" }, t))));

    const pr = {
      kind: "pull",
      title: "#22401 [self-care:reactive-ui] Move campaign report status counting into a declarative query",
      href: "https://github.com/githubnext/gh-cao/pull/22401",
      first: 1,
      lines: ["The Campaign Reports \"Report status\" pie (`campaign-report-status`) no longer counts reports in the main thread. A new declarative `campaign-report-status-counts` query groups `campaign-reports` by `campaign` and `outcome-status` and counts `safe-output` in the data Web Worker. The view binds to it and charts the precomputed `reports` field. It previously relied on `aggregate: count` in the `buildChartPoints` encoding, which is JavaScript aggregation of source rows. The change is JSON-only; no production JavaScript changed."],
      outcome: "Merged · 37 min after opening",
      note: "The diff on this slide is this PR, verbatim: +66/−3 across 4 files, tests included.",
      source: {
        kind: "markdown", title: "self-care-reactive-ui-expert.md · what counts as a migration", file: ".github/workflows/self-care-reactive-ui-expert.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-reactive-ui-expert.md?plain=1#L154", first: 154,
        lines: ["   - **View-source migration:** a view still receives rows shaped or materialized by JavaScript even though canonical entities can supply every required field through a request-scoped `dashboard.queries` entry and declarative view in the composed dashboard source, without adding or changing production JavaScript."],
        note: "The selection rule that picked a chart counting rows in JavaScript.",
      },
    };
    const fallback = {
      kind: "yaml", title: "Skill edits are protected: they fall back to issues that expire in 7 days", file: ".github/workflows/self-care-reactive-ui-expert.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-reactive-ui-expert.md?plain=1#L103-L112", first: 103, mark: [110, 112],
      lines: ["safe-outputs:", "  create-pull-request:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[self-care:reactive-ui] \"", "    labels: [self-care, self-care:reactive-ui-expert]",
        "    draft: true", "    max: 1", "    expires: 7d", "    if-no-changes: ignore", "    protected-files: fallback-to-issue"],
      note: "25 fallback issues in the window; 24 closed on expiry without review, 1 completed (#22007).",
    };

    const el = h("section", { class: "slide rui", "data-step": "0" },
      h("header", {},
        kicker("Dashboard code health · reactive UI expert"),
        h("h2", {}, "Five merged PRs moved chart counting out of main-thread JavaScript and into worker queries"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["PRs opened", PRS.length], ["merged", merged.length], ["moved counting", counting], ["median to merge", hrs(median)]] })),
      view, query, map, ledger,
      h("div", { class: "rui-ev" }, evidenceButton(pr), h("span", {}, "#22401: JSON only, no production JavaScript changed; merged 37 min after opening.")),
      h("footer", { class: "rui-foot" }, evidenceButton(fallback),
        h("span", {}, h("b", {}, "24 of 25"), " fallback issues (skill-sync proposals) expired unreviewed. ",
          h("b", {}, "1,183 of 1,703"), " runs failed, many on TLS errors (#21476); runs are dispatches, not work.")));

    const TOTAL = 3;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      "Before: a dashboard view asks for raw campaign-report rows and its chart encoding says aggregate: count, so every row crosses into the main thread and is counted while rendering.",
      "After PR #22401: the aggregate line is struck, the view reads a new query, and the data worker counts; only the totals reach the chart. JSON only, merged in 37 minutes.",
      `The ledger: ${PRS.length} PRs opened, ${merged.length} merged, none rejected, 1 open; ${counting} merged PRs moved counting the same way; median time to merge ${hrs(median)}.`,
      "Limits: 24 of 25 fallback issues expired unreviewed, and 1,183 of 1,703 runs failed; runs are not work.",
    ];
    return {
      id: "reactive-ui-expert",
      group: "dashboard",
      el,
      notes: `What: The reactive-UI worker opened ${PRS.length} PRs and every closed one merged; ${counting} moved chart counting from the main-thread chart encoding into declarative queries the data worker runs.\nWhy: Counting in the worker keeps rendering cheap and puts the logic in reviewable JSON; #22401 changed no production JavaScript.\nWhen: The counting migrations ran from 2026-12-03 to 2026-12-11; a sixth (#22465) is still open.\nMeasured: PRs labelled self-care:reactive-ui-expert created 2026-11-11 to 2026-12-11, snapshot 2026-12-11; median ${hrs(median)} from open to merge. 24 of 25 fallback issues expired; 1,183 of 1,703 runs failed (#21476 TLS) and are not output.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the reactive-UI worker opened ${PRS.length} PRs: ${merged.length} merged, none closed unmerged, 1 open. ${counting} merged PRs moved status counting from the main-thread chart encoding into declarative queries run by the data worker; median time to merge ${hrs(median)}.`,
        blocks: [
          { type: "text", text: "PR #22401 view diff (campaigns.json): the chart stops counting rows itself." },
          { type: "code", text: '"data": {\n-  "source": "campaign-reports",\n+  "source": "campaign-report-status-counts",\n   "route-field": "campaign"\n},\n"y": {\n-  "field": "safe-output",\n+  "field": "reports",\n   "type": "quantitative",\n-  "aggregate": "count",\n   "title": "Reports"\n}' },
          { type: "table", caption: "Every PR labelled self-care:reactive-ui-expert, created 2026-11-11..2026-12-11 (snapshot 2026-12-11)",
            columns: ["PR", "Change", "Moves counting to a query", "Time to merge"],
            rows: PRS.map(([n, t, v, q]) => [`#${n}`, t, q ? "yes" : "no", v == null ? "open" : hrs(v)]) },
          { type: "text", text: "Limits: 24 of 25 fallback issues (protected skill edits) closed on 7-day expiry without review; 1 completed (#22007). 1,183 of 1,703 runs failed, many on TLS certificate errors (#21476); failures are not classified per log, and runs are dispatches, not work." },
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
