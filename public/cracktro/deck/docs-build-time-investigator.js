// Docs-build-time-investigator: a measured stacked-bar chart of the Documentation Pages `build` job. Step 0 shows the
// Nov 13 baseline the worker measured for #20815 (median 72 s). Step 1 drops in the 19 successful runs of Dec 6-8 that
// the worker measured for #22341, stacked by step: since #22213 (Dec 4) three Playwright gates run inside `build`, and
// the median job is 662 s. Step 2 lifts the capture gate out into a parallel lane: wall time 680 s -> 440 s projected
// (modelled, not trialled), billed time +13%. Step 3: both proposals and docs.yml at HEAD, 0 of 2 adopted. Step 4:
// limits. Data: issues #20815 and #22341 and docs.yml (see public/cracktro/refresh/docs-build-time-investigator.md).
window.CracktroDeck.slide({
  id: "docs-build-time-investigator",
  css: `
    .dbt { position: absolute; inset: 0; padding: 56px 96px 0; color: #e6edf3; font-family: var(--sans); }
    .dbt header h2 { margin: 10px 0 10px; max-width: 42ch; font: 750 52px/1.06 var(--display, var(--sans)); letter-spacing: -.02em; }
    .dbt-map { position: absolute; left: 96px; top: 292px; width: 1176px; height: 690px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(8, 16, 32, .84); }
    .dbt-map svg { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
    .dbt .lane { fill: #8b949e; font: 600 16px var(--mono); letter-spacing: .06em; }
    .dbt .lane2 { fill: #8b949e; font: 500 14px var(--mono); }
    .dbt .axis { stroke: #30363d; } .dbt .grid { stroke: #21262d; stroke-dasharray: 2 6; }
    .dbt .tk { fill: #8b949e; font: 550 14px var(--mono); }
    .dbt .ruler { fill: #8b949e; font: 550 14px var(--mono); }
    .dbt .seg { transition: opacity .45s ease, transform .7s cubic-bezier(.3,1.1,.4,1); transform-box: fill-box; }
    .dbt .seg.o { fill: #58a6ff; } .dbt .seg.i { fill: #6e7681; } .dbt .seg.m { fill: #a5d6ff; } .dbt .seg.c { fill: #e3b341; }
    .dbt .base { fill: #58a6ff; }
    .dbt .run { opacity: 0; transform: translateX(-24px); transition: opacity .35s ease, transform .45s ease; }
    .dbt .run.in { opacity: 1; transform: none; }
    .dbt .brk { stroke: #0d1117; stroke-width: 4; } .dbt .brkt { fill: #c9d1d9; font: 650 14px var(--mono); }
    .dbt .medl { stroke: #f0f6fc; stroke-width: 2.5; stroke-dasharray: 6 5; opacity: 0; transition: opacity .4s ease; }
    .dbt .medt { fill: #f0f6fc; font: 700 16px var(--mono); opacity: 0; transition: opacity .4s ease; }
    .dbt .basel { stroke: #79c0ff; stroke-width: 2.5; } .dbt .baset { fill: #79c0ff; font: 700 16px var(--mono); }
    .dbt:not([data-step="0"]) .medl, .dbt:not([data-step="0"]) .medt { opacity: 1; }
    .dbt .mult { fill: #f0f6fc; font: 800 30px var(--mono); opacity: 0; transition: opacity .4s ease; }
    .dbt[data-step="1"] .mult { opacity: 1; }
    .dbt .lgd { opacity: 0; transition: opacity .4s ease; } .dbt:not([data-step="0"]) .lgd { opacity: 1; }
    .dbt .lgd text { fill: #c9d1d9; font: 550 15px var(--sans); }
    .dbt[data-step="2"] .seg:not(.c), .dbt[data-step="3"] .seg:not(.c), .dbt[data-step="4"] .seg:not(.c) { opacity: .22; }
    .dbt[data-step="2"] .seg.c, .dbt[data-step="3"] .seg.c, .dbt[data-step="4"] .seg.c { opacity: 1; }
    .dbt .proj { opacity: 0; transition: opacity .5s ease; }
    .dbt[data-step="2"] .proj, .dbt[data-step="3"] .proj, .dbt[data-step="4"] .proj { opacity: 1; }
    .dbt .pb { fill: #58a6ff; } .dbt .pbp { fill: rgba(88, 166, 255, .16); stroke: #79c0ff; stroke-width: 2; stroke-dasharray: 6 5; }
    .dbt .pc { fill: rgba(227, 179, 65, .25); stroke: #e3b341; stroke-width: 2; }
    .dbt .pl { fill: #c9d1d9; font: 600 16px var(--sans); } .dbt .pv { fill: #f0f6fc; font: 750 18px var(--mono); }
    .dbt .pvp { fill: #79c0ff; font: 750 18px var(--mono); } .dbt .pct { fill: #e3b341; font: 600 14px var(--mono); }
    .dbt .save { fill: #7ee787; font: 800 22px var(--mono); }
    .dbt-side { position: absolute; left: 1300px; right: 96px; top: 292px; }
    .dbt-cards { position: relative; height: 690px; }
    .dbt-card { position: absolute; inset: 0 0 auto 0; padding: 14px 18px 16px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(10, 20, 40, .92);
      opacity: 0; visibility: hidden; transform: translateY(12px); transition: opacity .4s ease, transform .4s ease, visibility 0s .4s; }
    .dbt[data-step="0"] .dbt-c0, .dbt[data-step="1"] .dbt-c1, .dbt[data-step="2"] .dbt-c2, .dbt[data-step="3"] .dbt-c3, .dbt[data-step="4"] .dbt-c4 {
      opacity: 1; visibility: visible; transform: none; transition: opacity .4s ease, transform .4s ease; }
    .dbt.rm .dbt-card, .dbt.rm .run, .dbt.rm .seg, .dbt.rm .medl, .dbt.rm .medt, .dbt.rm .mult, .dbt.rm .proj, .dbt.rm .lgd { transition: none; }
    .dbt-card .t { display: flex; justify-content: space-between; align-items: center; gap: 12px; color: #a5d6ff; font: 650 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .dbt-card p { margin: 10px 0 0; color: #c9d1d9; font: 500 20px/1.32 var(--sans); }
    .dbt-card p b { color: #f0f6fc; }
    .dbt-card ul { margin: 8px 0 0; padding-left: 22px; color: #c9d1d9; font: 500 19px/1.35 var(--sans); }
    .dbt-card .srcn { color: #8b949e; font: 500 15px var(--mono); }
    .dbt-code { margin: 10px 0 0; padding: 8px 12px; border-radius: 8px; background: #0d1117; color: #c9d1d9; font: 500 15px/1.5 var(--mono); white-space: pre-wrap; overflow: hidden; }
    .dbt-code .ln { color: #8b949e; } .dbt-code .hot { color: #f0f6fc; background: rgba(227, 179, 65, .22); }
    .dbt-iss { margin-top: 12px; padding: 10px 12px; border: 1px solid #1f3a5f; border-radius: 10px; }
    .dbt-iss .h { display: flex; justify-content: space-between; align-items: center; gap: 10px; color: #f0f6fc; font: 650 18px/1.25 var(--sans); }
    .dbt-iss .s { margin-top: 6px; color: #8b949e; font: 550 15px var(--mono); }
    .dbt-iss .s b { color: #e3b341; } .dbt-iss .s i { color: #ffa198; font-style: normal; }
    .dbt-zero { margin-top: 14px; color: #f0f6fc; font: 800 34px/1 var(--mono); }
    body.light .dbt { color: #1f2328; }
    body.light .dbt-map, body.light .dbt-card { background: rgba(255, 255, 255, .93); border-color: #a5c8f0; }
    body.light .dbt-card .t { color: #0550ae; }
    body.light .dbt-card p, body.light .dbt-card ul, body.light .dbt .lgd text, body.light .dbt .pl { color: #424a53; fill: #424a53; }
    body.light .dbt-card p b, body.light .dbt-iss .h, body.light .dbt-zero { color: #1f2328; }
    body.light .dbt .lane, body.light .dbt .lane2, body.light .dbt .tk, body.light .dbt .ruler, body.light .dbt-card .srcn, body.light .dbt-iss .s { fill: #57606a; color: #57606a; }
    body.light .dbt .seg.o, body.light .dbt .base, body.light .dbt .pb { fill: #0969da; } body.light .dbt .seg.i { fill: #8c959f; }
    body.light .dbt .seg.m { fill: #54aeff; } body.light .dbt .seg.c { fill: #bf8700; }
    body.light .dbt .basel { stroke: #0969da; } body.light .dbt .baset, body.light .dbt .pvp { fill: #0550ae; }
    body.light .dbt .medl { stroke: #1f2328; } body.light .dbt .medt, body.light .dbt .mult, body.light .dbt .pv, body.light .dbt .brkt { fill: #1f2328; }
    body.light .dbt .brk { stroke: #ffffff; } body.light .dbt .axis { stroke: #d0d7de; } body.light .dbt .grid { stroke: #eaeef2; }
    body.light .dbt .pbp { fill: rgba(9, 105, 218, .1); stroke: #0969da; } body.light .dbt .pc { fill: rgba(191, 135, 0, .18); stroke: #9a6700; }
    body.light .dbt .pct, body.light .dbt-iss .s b { fill: #9a6700; color: #9a6700; } body.light .dbt .save { fill: #1a7f37; }
    body.light .dbt-iss { border-color: #a5c8f0; } body.light .dbt-iss .s i { color: #cf222e; }
    body.light .dbt-code { background: #f6f8fa; color: #24292f; } body.light .dbt-code .ln { color: #57606a; } body.light .dbt-code .hot { color: #1f2328; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";

    // The 19 successful docs.yml runs the worker measured for #22341 (2026-12-06T17:42Z..12-08T23:46Z), oldest first:
    // [run id, build job s, install Playwright browsers s, media gate s, capture gate s]. The failed run 48012255926 is
    // excluded, as in the issue.
    const RUNS = [
      [47680788297, 784, 35, 204, 427], [47684381612, 655, 53, 165, 335], [47737999936, 759, 34, 207, 414], [47739292300, 473, 29, 134, 246],
      [47756549675, 582, 42, 158, 303], [47907893893, 1016, 468, 160, 309], [47928096042, 771, 35, 205, 357], [47928869324, 2832, 2135, 195, 400],
      [47956627445, 662, 38, 189, 352], [47961209193, 683, 34, 215, 341], [47964084983, 595, 33, 191, 283], [47968026955, 459, 37, 137, 212],
      [47968246493, 645, 36, 201, 324], [47994184639, 596, 44, 172, 272], [48012411043, 623, 47, 177, 295], [48127568353, 443, 40, 138, 195],
      [48159555688, 1910, 1357, 190, 267], [48172937323, 678, 57, 187, 351], [48189946005, 670, 34, 197, 350],
    ];
    const median = a => { const v = [...a].sort((x, y) => x - y), m = v.length >> 1; return v.length % 2 ? v[m] : (v[m - 1] + v[m]) / 2; };
    const N = RUNS.length;
    const MED_BUILD = median(RUNS.map(r => r[1])), MED_CAP = median(RUNS.map(r => r[4])), MED_MEDIA = median(RUNS.map(r => r[3])), MED_INST = median(RUNS.map(r => r[2]));
    // From the issues (not recomputable from the table above): #20815 Nov 13 baseline and #22341's modelled projection.
    const BASE_BUILD = 72, BASE_N = 20, WALL = 680, PROJ = 440, SAVE = 233, BILL0 = 672, BILL1 = 760;
    const MULT = Math.round(MED_BUILD / BASE_BUILD);

    const EV_22341 = { evidence: { kind: "issue", title: "#22341 Move the dashboard capture gate out of the Documentation Pages build job",
      href: "https://github.com/githubnext/gh-cao/issues/22341", first: 1, mark: [1, 7, 9],
      lines: [
        "Moving the populated-dashboard capture gate out of the `build` job into a parallel job would cut the median Documentation Pages run from about 680 s to about 440 s (about 34%), and publication would still wait for that gate. Since `0af9724` (#22213, 2026-12-04), three Playwright gates run inside `build`; together they total a median of 579 s of the 662 s median build job.",
        "",
        "**Action:** Assign this issue to Copilot with the agent prompt below, then have a maintainer review the pull request and merge only if a trial `workflow_dispatch` run shows the capture gate in its own job, deploy waiting for both jobs, a forced capture failure blocking deploy, and the focused workflow-contract tests passing.",
        "",
        "### Summary",
        "",
        "- Build job execution: median 662 s, p90 1910 s over 19 successful runs. One failed run is excluded and disclosed.",
        "- Dashboard capture gate: median 324 s, p90 414 s. Its dependency chain does not read Astro `dist/`, so it can run in parallel with `build`.",
        "- Projected wall time (build created to deploy completed): median 680 s to 440 s, a saving of 233 s (per-run range 169–266 s). Billed job time rises about 13% because checkout, npm ci, Go setup, and browser install repeat.",
        "- Confidence: high for the measured timings; medium for the projection, which is modeled from per-step medians and not yet measured in a trial run.",
      ],
      outcome: "Open · 0 comments · expires 2026-12-23",
      note: "Filed 2026-12-09 from the 20 newest docs.yml runs (19 successful). The per-run table behind the bars on this slide comes from this issue."  } };
    const EV_20815 = { evidence: { kind: "issue", title: "#20815 Fetch blobless history in the Documentation Pages checkout",
      href: "https://github.com/githubnext/gh-cao/issues/20815", first: 16, mark: [19],
      lines: [
        "| Metric | Median | p90 |",
        "| --- | --- | --- |",
        "| Workflow execution (build start to deploy end) | 87.5 s | 98 s |",
        "| Build job | 72 s | 82 s |",
        "| Checkout | 24.5 s | 29 s |",
      ],
      outcome: "Closed as not planned · 2026-11-27, by 14-day expiry",
      note: "Measured over the 20 docs.yml runs of 2026-11-13 (all successful); it proposed `filter: blob:none` on Checkout for about 19 s per run. Its only comment is the expiry notice; no person acted on it."  } };
    const EV_DOCS = { evidence: { kind: "yaml", title: "docs.yml · three Playwright gates inside build; deploy needs build",
      file: ".github/workflows/docs.yml", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/docs.yml?plain=1#L59-L66", first: 59, mark: [59, 65],
      lines: [
        "      - name: Install locked Playwright browsers",
        "        run: npx --no-install playwright install --with-deps chromium webkit",
        "      - name: Check documentation media before publishing",
        "        env:",
        "          PLAYWRIGHT_JSON_OUTPUT_NAME: test-results/docs-media/results.json",
        "        run: npm run test:e2e:docs-media",
        "      - name: Check populated dashboard snapshot captures",
        "        run: npm run test:e2e:docs-dashboard-capture",
      ],
      note: "Still in the build job at the verified SHA; `deploy` (L86) still has `needs: build` (L87) and Checkout keeps `fetch-depth: 0` with no filter (L42). Neither proposal is applied." } };
    const EV_GATE = { evidence: { kind: "markdown", title: "self-care-docs-build-time-investigator.md · non-repeating, thresholded suggestions",
      file: ".github/workflows/self-care-docs-build-time-investigator.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-build-time-investigator.md?plain=1#L144", first: 144, mark: [144],
      lines: ["Evaluate the next category that has sufficient evidence. Do not repeat a suggestion recorded in memory or represented by an open issue unless its source or timing evidence has materially changed. A recommendation is actionable only when repeated evidence identifies a concrete workflow change expected to save at least 60 seconds or 15 percent of median execution time without weakening correctness, freshness, or deployment safety."],
      note: "The worker rotates through five categories in repo-memory and only files when a change clears 60 s or 15% of the median. It cannot edit the repository or open a PR (L148): adoption is a person's call." } };
    const EV_OUT = { evidence: { kind: "yaml", title: "self-care-docs-build-time-investigator.md · one issue, expires in 14 days",
      file: ".github/workflows/self-care-docs-build-time-investigator.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-build-time-investigator.md?plain=1#L103-L113", first: 103, mark: [109, 110],
      lines: ["safe-outputs:", "  create-issue:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[self-care:docs-build-time-investigator] \"", "    labels: [self-care, self-care:docs-build-time-investigator]",
        "    deduplicate-by-title: true", "    max: 1", "    expires: 14d", "  noop:", "    max: 2", "    report-as-issue: false"],
      note: "At most one issue per run, deduplicated by title, and it expires after 14 days. If nobody acts, the proposal closes itself." } };

    // Chart geometry (SVG 1176 x 690): x axis 0..1000 s, runs past it are broken at the edge.
    const X0 = 230, X1 = 1130, XMAX = 1000, PX = (X1 - X0) / XMAX;
    const xs = v => X0 + Math.min(v, XMAX) * PX;
    const BASE_Y = 70, RY0 = 136, RSTEP = 19, RH = 14, AXIS_Y = RY0 + N * RSTEP + 4;
    const P1 = AXIS_Y + 62, P2 = P1 + 36, P3 = P2 + 36;

    const runG = RUNS.map(([id, b, inst, media, cap], i) => {
      const y = RY0 + i * RSTEP, other = b - inst - media - cap;
      const parts = [["i", inst], ["m", media], ["c", cap], ["o", other]];
      let acc = 0;
      const segs = parts.map(([c, v]) => {
        const a = acc; acc += v;
        if (a >= XMAX) return null;
        return s("rect", { class: `seg ${c}`, x: xs(a), y, width: Math.max(0, xs(acc) - xs(a) - 1), height: RH, rx: 2 });
      }).filter(Boolean);
      const broken = b > XMAX ? [s("line", { class: "brk", x1: X1 - 14, x2: X1 - 6, y1: y + RH + 2, y2: y - 2 }),
        s("text", { class: "brkt", x: X1 + 6, y: y + 12 }, `${b} s`)] : [];
      return s("g", { class: "run" }, s("title", {}, `run ${id}: build ${b} s · browsers ${inst} s · media gate ${media} s · capture gate ${cap} s`), ...segs, ...broken);
    });
    const ticks = [0, 200, 400, 600, 800, 1000].map(v => [
      s("line", { class: "grid", x1: xs(v), x2: xs(v), y1: BASE_Y - 16, y2: AXIS_Y }),
      s("text", { class: "tk", x: xs(v), y: AXIS_Y + 22, "text-anchor": "middle" }, `${v} s`)]).flat();
    const legend = [["i", "install browsers"], ["m", "media gate"], ["c", "capture gate"], ["o", "everything else"]].map(([c, t], i) =>
      s("g", { class: "lgd" }, s("rect", { class: `seg ${c}`, x: 480 + i * 165, y: AXIS_Y + 34, width: 14, height: 14, rx: 2 }),
        s("text", { x: 500 + i * 165, y: AXIS_Y + 46 }, t)));
    const proj = s("g", { class: "proj" },
      s("text", { class: "pl", x: 24, y: P1 + 17 }, "Wall time today"),
      s("rect", { class: "pb", x: X0, y: P1, width: xs(WALL) - X0, height: 24, rx: 4 }),
      s("text", { class: "pv", x: xs(WALL) + 10, y: P1 + 19 }, `${WALL} s median`),
      s("text", { class: "pl", x: 24, y: P2 + 17 }, "Capture in parallel"),
      s("rect", { class: "pbp", x: X0, y: P2, width: xs(PROJ) - X0, height: 24, rx: 4 }),
      s("text", { class: "pvp", x: xs(PROJ) + 10, y: P2 + 19 }, `${PROJ} s projected`),
      s("text", { class: "save", x: xs(WALL) + 170, y: P2 + 20 }, `−${SAVE} s`),
      s("rect", { class: "pc", x: X0, y: P3, width: xs(MED_CAP) - X0, height: 18, rx: 4 }),
      s("text", { class: "pct", x: xs(MED_CAP) + 10, y: P3 + 14 }, `capture gate ${MED_CAP} s, own job · billed time +13% (${BILL0} → ${BILL1} s)`),
      s("text", { class: "lane2", x: 24, y: P3 + 14 }, "modelled, not trialled"));

    const map = h("div", { class: "dbt-map" },
      s("svg", { viewBox: "0 0 1176 690", role: "img",
        "aria-label": `Horizontal bar chart of the Documentation Pages build job in seconds, axis 0 to 1000. Top: the November 13 baseline, median ${BASE_BUILD} seconds over ${BASE_N} runs. Below: ${N} successful runs from December 6 to 8, each stacked into browser install, media gate, capture gate and everything else; median ${MED_BUILD} seconds, about ${MULT} times the baseline, and two runs over 1000 seconds (1910 and 2832) because browser install took 1357 and 2135 seconds. The capture gate's median is ${MED_CAP} seconds. Projection: moving the capture gate to a parallel job cuts median wall time from ${WALL} to ${PROJ} seconds, minus ${SAVE}, modelled and not trialled, with billed time up 13 percent.` },
        ...ticks,
        s("text", { class: "lane", x: 24, y: BASE_Y + 14 }, "Nov 13"),
        s("text", { class: "lane2", x: 24, y: BASE_Y + 34 }, `${BASE_N} runs · #20815`),
        s("rect", { class: "base", x: X0, y: BASE_Y, width: xs(BASE_BUILD) - X0, height: 22, rx: 3 }),
        s("line", { class: "basel", x1: xs(BASE_BUILD), x2: xs(BASE_BUILD), y1: BASE_Y - 10, y2: AXIS_Y }),
        s("text", { class: "baset", x: xs(BASE_BUILD) + 10, y: BASE_Y + 17 }, `median build ${BASE_BUILD} s`),
        s("text", { class: "lane", x: 24, y: RY0 + 14 }, "Dec 6–8"),
        s("text", { class: "lane2", x: 24, y: RY0 + 34 }, `${N} runs · #22341`),
        s("text", { class: "lane2", x: 24, y: RY0 + 54 }, "after #22213"),
        s("text", { class: "lane2", x: 24, y: RY0 + 74 }, "(Dec 4)"),
        ...runG,
        s("line", { class: "medl", x1: xs(MED_BUILD), x2: xs(MED_BUILD), y1: RY0 - 14, y2: AXIS_Y }),
        s("text", { class: "medt", x: xs(MED_BUILD) + 8, y: RY0 - 18 }, `median ${MED_BUILD} s`),
        s("text", { class: "mult", x: xs(MED_BUILD) - 14, y: BASE_Y + 22, "text-anchor": "end" }, `${MULT}× slower`),
        s("line", { class: "axis", x1: X0, x2: X1, y1: AXIS_Y, y2: AXIS_Y }),
        ...legend, proj,
        s("text", { class: "ruler", x: 24, y: 676 }, "Build job execution, seconds · bars past 1000 s are broken · timings as reported by the worker from the Actions jobs API")));

    const cl = (n, text, cls) => h("span", { class: cls || "" }, h("span", { class: "ln" }, `${n}  `), text);
    const iss = (n, title, status, save, ev) => h("div", { class: "dbt-iss" },
      h("div", { class: "h" }, h("span", {}, `#${n} ${title}`), evidenceButton(ev.evidence)),
      h("div", { class: "s" }, h("b", {}, save), " · ", h("i", {}, status)));
    const c0 = h("div", { class: "dbt-card dbt-c0" },
      h("div", { class: "t" }, h("span", {}, "The stopwatch"), evidenceButton(EV_GATE.evidence), evidenceButton(EV_OUT.evidence)),
      h("p", {}, "Times the docs build from its Actions runs and files ", h("b", {}, "one issue"), " when a change would save at least:"),
      h("pre", { class: "dbt-code" }, cl(144, "60 seconds or 15 percent of median", "hot"), "\n", cl(110, "expires: 14d")),
      h("p", {}, "On Nov 13 it measured ", h("b", {}, `a ${BASE_BUILD} s build job`), " and proposed a blobless checkout: −19 s."));
    const c1 = h("div", { class: "dbt-card dbt-c1" },
      h("div", { class: "t" }, h("span", {}, `${MULT}× in three weeks`), evidenceButton(EV_22341.evidence)),
      h("p", {}, "On Dec 4, #22213 moved three Playwright gates into ", h("b", {}, "build"), `. The median job went from ${BASE_BUILD} s to `, h("b", {}, `${MED_BUILD} s`), "."),
      h("p", {}, `Median capture gate `, h("b", {}, `${MED_CAP} s`), `, media gate ${MED_MEDIA} s, browser install ${MED_INST} s, but 1357 s and 2135 s on two runs.`),
      h("p", {}, h("span", { class: "srcn" }, "The worker caught the regression from run data, not a report.")));
    const c2 = h("div", { class: "dbt-card dbt-c2" },
      h("div", { class: "t" }, h("span", {}, "The fix it proposed"), evidenceButton(EV_22341.evidence)),
      h("p", {}, "The capture gate never reads the Astro output, so it can run ", h("b", {}, "beside build"), ", and deploy waits for both."),
      h("p", {}, `Median wall time ${WALL} s → `, h("b", {}, `${PROJ} s (−${SAVE} s, −34%)`), "; per-run 169–266 s."),
      h("p", {}, "The trade: ", h("b", {}, "+13% billed time"), ", because checkout, npm ci and browser install repeat."),
      h("p", {}, h("span", { class: "srcn" }, "Modelled from step medians, not yet trialled.")));
    const c3 = h("div", { class: "dbt-card dbt-c3" },
      h("div", { class: "t" }, h("span", {}, "Adopted in the window"), evidenceButton(EV_DOCS.evidence)),
      h("div", { class: "dbt-zero" }, "0 of 2"),
      iss(20815, "Blobless docs checkout", "closed not planned by expiry, Nov 27", "−19 s", EV_20815),
      iss(22341, "Capture gate in its own job", "open, no comments, expires Dec 23", `−${SAVE} s`, EV_22341),
      h("pre", { class: "dbt-code" }, cl(42, "fetch-depth: 0"), "\n", cl(65, "- name: Check populated dashboard …", "hot"), "\n", cl(87, "needs: build", "hot")));
    const c4 = h("div", { class: "dbt-card dbt-c4" },
      h("div", { class: "t" }, h("span", {}, "What this does not show")),
      h("ul", {},
        h("li", {}, `The ${SAVE} s is a projection; no trial run exists yet.`),
        h("li", {}, "Timings are the worker's reading of the Actions jobs API, as published in its issues."),
        h("li", {}, "Of 1,703 worker runs in the window most were gated no-ops: runs are not work."),
        h("li", {}, "Why no one picked up the issues is not recorded.")),
      h("p", {}, h("span", { class: "srcn" }, "An expired issue is a missed decision, not a wrong one.")));

    const el = h("section", { class: "slide dbt", "data-step": "0" },
      h("header", {},
        kicker("Docs and discoverability · docs-build-time-investigator"),
        h("h2", {}, "A projected four-minute saving on the docs build is still unadopted"),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11", values: [["median build, Dec 6–8", `${MED_BUILD} s`], ["projected saving", `${SAVE} s`], ["proposals adopted", "0/2"]] })),
      map,
      h("div", { class: "dbt-side" }, h("div", { class: "dbt-cards" }, c0, c1, c2, c3, c4)));

    const TOTAL = 4, STAG = 70;
    let step = 0, still = false, timers = [];
    const runs = () => [...el.querySelectorAll(".run")];
    const clear = () => { timers.forEach(clearTimeout); timers = []; };
    const showRuns = animate => {
      clear();
      runs().forEach((g, i) => {
        if (!animate) { g.classList.add("in"); return; }
        timers.push(setTimeout(() => g.classList.add("in"), i * STAG));
      });
    };
    const hideRuns = () => { clear(); runs().forEach(g => g.classList.remove("in")); };
    const show = (k, animate) => {
      const prev = step;
      step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step);
      if (step === 0) hideRuns(); else if (prev === 0 || !animate) showRuns(animate && prev === 0);
    };
    const STEPS = [
      `November 13: the investigator times ${BASE_N} Documentation Pages runs. The build job takes a median ${BASE_BUILD} seconds, and it proposes a blobless checkout to save about 19 seconds. It only files when a change saves at least 60 seconds or 15 percent of the median.`,
      `December 6 to 8: ${N} successful runs drop in, each split into browser install, media gate, capture gate and everything else. After #22213 moved three Playwright gates into the build job on December 4, the median is ${MED_BUILD} seconds, about ${MULT} times November's. The capture gate alone is a median ${MED_CAP} seconds; browser install spiked to 1357 and 2135 seconds on two runs.`,
      `The proposal in #22341: run the capture gate in its own job beside build, with deploy waiting for both. Median wall time drops from ${WALL} to ${PROJ} seconds, ${SAVE} seconds saved, but billed time rises 13 percent from ${BILL0} to ${BILL1} seconds. It is modelled from step medians, not trialled.`,
      `Adopted: 0 of 2. #20815 expired as not planned on November 27 with no human comment; #22341 is open with no comments and expires December 23. docs.yml at the verified commit still has fetch-depth 0 with no filter, the capture gate inside build, and deploy needs build.`,
      "Limits: the saving is a projection, timings are the worker's reading of the Actions jobs API, most of its 1,703 runs in the window were gated no-ops, and why nobody picked up the issues is not recorded.",
    ];
    return {
      group: "docs",
      el,
      notes: `What: The docs build-time investigator caught the Documentation Pages build job growing from a median ${BASE_BUILD} s (Nov 13, ${BASE_N} runs) to ${MED_BUILD} s (Dec 6–8, ${N} runs) after #22213 put three Playwright gates inside it, and proposed moving the ${MED_CAP} s capture gate to a parallel job: wall time ${WALL} → ${PROJ} s, −${SAVE} s. Neither of its two issues in the window was adopted.\nWhy: The worker is advisory. It files at most one issue per run, only above 60 s or 15% of the median, and the issue expires after 14 days; it cannot edit docs.yml. A projection with a +13% billed-time trade-off needs a person to decide.\nWhen: 2026-11-11 to 2026-12-11. #20815 filed Nov 13, closed not planned by expiry Nov 27. #22341 filed Dec 9, open, expires Dec 23.\nMeasured: per-run build, install, media-gate and capture-gate seconds for the 19 successful docs.yml runs 2026-12-06T17:42Z..12-08T23:46Z and the Nov 13 medians are taken from the tables in #22341 and #20815 (the worker's reading of the Actions jobs API); the 440 s figure is the worker's model, not a trial. docs.yml read at ${SHA.slice(0, 7)}. 1,703 worker runs in the window, most gated no-ops; runs are not work. Snapshot 2026-12-11T19:07Z.`,
      reading: {
        summary: `From November 13 to December 8 2026 the Documentation Pages build job went from a median ${BASE_BUILD} s to ${MED_BUILD} s, after #22213 moved three Playwright gates into it on December 4. The docs build-time investigator measured both and filed two issues: #20815 (blobless checkout, −19 s) expired as not planned, and #22341 (move the ${MED_CAP} s capture gate into a parallel job, projected ${WALL} → ${PROJ} s, −${SAVE} s, at +13% billed time) is open with no comments. Neither change is in docs.yml.`,
        blocks: [
          { type: "table", caption: `Build job, ${N} successful docs.yml runs 2026-12-06..08 (seconds, from #22341)`, columns: ["Run", "Build", "Install browsers", "Media gate", "Capture gate"],
            rows: RUNS.map(r => r.map(String)) },
          { type: "table", caption: "Proposals in the window", columns: ["Issue", "Change", "Projected saving", "Status"],
            rows: [["#20815", "filter: blob:none on Checkout", "≈19 s per run (on an 87.5 s run)", "Closed not planned by expiry, 2026-11-27"],
              ["#22341", "Capture gate in its own job; deploy needs both", `${WALL} → ${PROJ} s (−${SAVE} s), billed +13%`, "Open, expires 2026-12-23"]] },
          { type: "code", text: "# .github/workflows/docs.yml at e1f901e0\n  build:\n      - name: Checkout\n        with:\n          fetch-depth: 0\n      - name: Install locked Playwright browsers\n      - name: Check documentation media before publishing\n      - name: Check populated dashboard snapshot captures\n  deploy:\n    needs: build" },
          { type: "text", text: "Limits: the 440 s figure is modelled from step medians and not trialled. Timings are the worker's reading of the Actions jobs API as published in its issues. Most of the worker's 1,703 runs in the window were gated no-ops; runs are not work. Why neither issue was picked up is not recorded." },
        ],
      },
      enter: dir => {
        still = false;
        el.classList.toggle("rm", D().reducedMotion());
        show(dir < 0 ? TOTAL : 0, false);
      },
      leave: () => { clear(); still = false; },
      still: () => { still = true; show(TOTAL, false); },
      onNext: () => (step < TOTAL ? (show(step + 1, !D().reducedMotion()), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1, false), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
