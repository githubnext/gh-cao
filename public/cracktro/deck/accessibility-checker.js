// Accessibility-checker: a measured dot plot of every draft PR the worker opened in 2026-11-11..2026-12-11.
// x = when the PR opened, y = changed lines (log). A playhead drops the 24 PRs in, then the chart sorts them into
// merged / closed, adds hours-to-merge, links closed fixes that came back and merged, and isolates the WCAG 1.4.12
// lane where three attempts were closed. Data: gh pr list for label self-care:accessibility-checker
// (see public/cracktro/refresh/accessibility-checker.md).
window.CracktroDeck.slide({
  id: "accessibility-checker",
  css: `
    .xa { position: absolute; inset: 0; padding: 60px 96px 0; color: #e6edf3; font-family: var(--sans); }
    .xa header h2 { margin: 10px 0 10px; max-width: 34ch; font: 750 52px/1.08 var(--display, var(--sans)); letter-spacing: -.02em; }
    .xa-board { position: relative; margin-top: 14px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(6, 26, 31, .82); }
    .xa-board svg { display: block; width: 100%; height: auto; }
    .xa-board .t { fill: #8fd8de; font: 650 17px var(--mono); letter-spacing: .1em; }
    .xa-board .ax { fill: #8b949e; font: 550 16px var(--mono); }
    .xa-board .grid { stroke: #1f5f66; stroke-width: 1; }
    .xa-board .sep { stroke: #1f5f66; stroke-width: 1; stroke-dasharray: 3 6; }
    .xa-board .d { stroke-width: 3; transition: fill .45s ease, stroke .45s ease, opacity .45s ease; }
    .xa-board .d { fill: rgba(86, 212, 221, .25); stroke: #8fd8de; }
    .xa[data-step]:not([data-step="0"]) .d.m { fill: #56d4dd; stroke: #b3f0ff; }
    .xa[data-step]:not([data-step="0"]) .d.c { fill: #0d1117; stroke: #6e7681; }
    .xa[data-step="4"] .d:not(.ts) { opacity: .28; }
    .xa .d.ts { transition: stroke .45s ease, fill .45s ease; }
    .xa[data-step="4"] .d.ts { stroke: #f0883e; stroke-dasharray: 5 4; fill: #0d1117; }
    .xa-board .med, .xa-board .medt, .xa-board .merge, .xa-board .retry, .xa-board .lane { opacity: 0; transition: opacity .5s ease; }
    .xa-board .med { stroke: #b3f0ff; stroke-width: 2; stroke-dasharray: 8 6; }
    .xa-board .medt { fill: #b3f0ff; font: 650 17px var(--mono); }
    .xa[data-step]:not([data-step="0"]) .med, .xa[data-step]:not([data-step="0"]) .medt { opacity: 1; }
    .xa[data-step="2"] .merge, .xa[data-step="3"] .merge, .xa[data-step="4"] .merge { opacity: 1; }
    .xa[data-step="4"] .merge { opacity: .35; }
    .xa-board .hd { fill: #56d4dd; stroke: #b3f0ff; stroke-width: 2; }
    .xa-board .retry path { fill: none; stroke: #b3f0ff; stroke-width: 3; stroke-dasharray: 2 7; stroke-linecap: round; }
    .xa-board .retry text { fill: #b3f0ff; font: 600 16px var(--sans); }
    .xa[data-step="3"] .retry { opacity: 1; }
    .xa[data-step="4"] .retry { opacity: .25; }
    .xa-board .lane path { fill: none; stroke: #f0883e; stroke-width: 3; stroke-dasharray: 10 8; }
    .xa-board .lane text { fill: #ffa657; font: 650 18px var(--sans); }
    .xa-board .lane .n { font: 650 16px var(--mono); }
    .xa[data-step="4"] .lane { opacity: 1; }
    .xa-board .head { stroke: #b3f0ff; stroke-width: 2; }
    .xa-board .now { fill: #b3f0ff; font: 650 16px var(--mono); }
    .xa-board .key text { fill: #c9d1d9; font: 550 16px var(--sans); }
    .xa-board .km { fill: #56d4dd; stroke: #b3f0ff; stroke-width: 3; } .xa-board .kc { fill: #0d1117; stroke: #6e7681; stroke-width: 3; }
    body.light .xa-board .km { fill: #0e8a94; stroke: #0e6b73; } body.light .xa-board .kc { fill: #ffffff; stroke: #6e7781; }
    .xa-chips { position: absolute; left: 96px; right: 96px; top: 790px; display: grid; grid-template-columns: .9fr 1fr 1fr 1.15fr 1.35fr; gap: 16px; }
    .xa-chip { position: relative; min-height: 168px; padding: 12px 16px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(8, 36, 43, .9);
      opacity: 0; transform: translateY(12px); transition: opacity .45s ease, transform .45s ease; }
    .xa.rm .xa-chip, .xa.rm .xa-board * { transition: none; }
    .xa[data-step="0"] .xa-k0, .xa[data-step="1"] :is(.xa-k0, .xa-k1), .xa[data-step="2"] :is(.xa-k0, .xa-k1, .xa-k2),
    .xa[data-step="3"] :is(.xa-k0, .xa-k1, .xa-k2, .xa-k3), .xa[data-step="4"] .xa-chip { opacity: 1; transform: none; }
    .xa-chip .v { color: #f0f6fc; font: 750 46px/1 var(--mono); font-variant-numeric: tabular-nums; }
    .xa-chip .v small { font-size: 26px; color: #8fd8de; }
    .xa-chip p { margin: 8px 0 0; color: #c9d1d9; font: 500 18px/1.28 var(--sans); }
    .xa-chip .top { display: flex; justify-content: space-between; align-items: flex-start; gap: 8px; }
    .xa-k4 { border-color: #9b4f1c; } .xa-k4 .v { color: #ffa657; }
    body.light .xa { color: #1f2328; }
    body.light .xa-board { background: rgba(255, 255, 255, .92); border-color: #8fd8de; }
    body.light .xa-chip { background: rgba(255, 255, 255, .94); border-color: #8fd8de; }
    body.light .xa-k4 { border-color: #bc4c00; } body.light .xa-k4 .v { color: #bc4c00; }
    body.light .xa-chip .v { color: #1f2328; } body.light .xa-chip .v small { color: #0e6b73; }
    body.light .xa-chip p, body.light .xa-board .key text { color: #424a53; fill: #424a53; }
    body.light .xa-board .t { fill: #0e6b73; } body.light .xa-board .ax { fill: #57606a; }
    body.light .xa-board .grid, body.light .xa-board .sep { stroke: #b6e3e7; }
    body.light .xa-board .d { fill: rgba(14, 138, 148, .18); stroke: #0e8a94; }
    body.light .xa[data-step]:not([data-step="0"]) .d.m, body.light .xa-board .hd { fill: #0e8a94; stroke: #0e6b73; }
    body.light .xa[data-step]:not([data-step="0"]) .d.c { fill: #ffffff; stroke: #6e7781; }
    body.light .xa[data-step="4"] .d.ts { stroke: #bc4c00; fill: #ffffff; }
    body.light .xa-board .med, body.light .xa-board .retry path, body.light .xa-board .head { stroke: #0e6b73; }
    body.light .xa-board .medt, body.light .xa-board .retry text, body.light .xa-board .now { fill: #0e6b73; }
    body.light .xa-board .lane path { stroke: #bc4c00; } body.light .xa-board .lane text { fill: #953800; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
        // One token per PR labelled self-care:accessibility-checker, created 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:10Z):
    // number : hours after 2026-11-11T00:00Z it opened : hours to merge or close : changed lines : files : m(erged) / c(losed).
    const PRS = ("20621:20.2:14.9:2:1:m 20701:42.1:6.7:12:1:c 20744:49.1:3.8:2:1:m 20767:54.1:0.3:2:1:m 20795:57.1:3.9:6:1:m " +
      "20816:65.8:0.4:8:1:c 20844:69.2:3.7:1:1:m 20882:76.2:7.92:2:1:m 21044:124.1:4.4:6:3:m 21072:133.4:11.6:6:1:m " +
      "21128:150.2:1.7:11:1:c 21146:155.2:19.5:67:1:c 21216:182.1:49.8:3:1:c 21356:250.2:81.5:3:1:m 21495:334.1:6.95:7:1:m " +
      "21525:351.2:14.4:6:1:m 21560:367.3:14.1:5:1:m 21604:384.9:14.6:11:1:c 21666:408.2:0.3:8:1:m 22002:471.2:8.1:76:1:m " +
      "22036:486.3:32.2:13:2:c 22163:534.8:0.3:12:1:m 22172:537.2:14.4:8:1:m 22408:703.9:0.6:2:1:c")
      .split(" ").map(tok => { const [n, t, d, l, f, k] = tok.split(":"); return { n: +n, t: +t, d: +d, l: +l, f: +f, k }; });
    const TEXT_SPACING = [21128, 21604, 22036];                       // WCAG 1.4.12 attempts, all closed
    const RETRIES = [[20701, 20744, "glow loop"], [21216, 21356, "link underline"], [21146, 22002, "pause control"]];
    const N = PRS.length;
    const merged = PRS.filter(p => p.k === "m"), closed = PRS.filter(p => p.k === "c");
    const median = a => { const v = [...a].sort((x, y) => x - y), m = v.length >> 1; return v.length % 2 ? v[m] : (v[m - 1] + v[m]) / 2; };
    const MED_LINES = median(merged.map(p => p.l)), MED_FILES = median(merged.map(p => p.f));
    const MED_HOURS = median(merged.map(p => p.d));
    const hrs = MED_HOURS.toFixed(1);
    const byN = Object.fromEntries(PRS.map(p => [p.n, p]));

    // Main plot: hours 0..744 (Nov 11 00:00Z .. Dec 12 00:00Z) on x; changed lines 1..100 (log) on y.
    const X0 = 120, X1 = 1210, HMAX = 744, YB = 420, YT = 70;
    const xh = t => X0 + (t / HMAX) * (X1 - X0);
    const yl = v => YB - (Math.log10(v) / 2) * (YB - YT);
    const R = 11;
    const dot = p => s("circle", { class: `d ${p.k}${TEXT_SPACING.includes(p.n) ? " ts" : ""}`, cx: xh(p.t), cy: yl(p.l), r: R });
    const dots = PRS.map(dot);
    const clipRect = s("rect", { x: 0, y: 0, width: X0, height: 480 });
    const head = s("line", { class: "head", x1: X0, x2: X0, y1: 52, y2: YB + 14 });
    const nowT = s("text", { class: "now", x: X0, y: 44, "text-anchor": "middle" }, "Nov 11");
    const day = d => xh((d - 11 + (d < 11 ? 30 : 0)) * 24);
    const dates = [[11, "Nov 11"], [18, "Nov 18"], [25, "Nov 25"], [2, "Dec 2"], [9, "Dec 9"]].map(([d, t]) =>
      s("text", { class: "ax", x: day(d), y: YB + 46, "text-anchor": "middle" }, t));
    const yTicks = [[1, "1"], [10, "10"], [100, "100"]].flatMap(([v, t]) => [
      s("line", { class: "grid", x1: X0 - 10, x2: X1 + 20, y1: yl(v), y2: yl(v) }),
      s("text", { class: "ax", x: X0 - 18, y: yl(v) + 6, "text-anchor": "end" }, t)]);

    // Retry arcs: a closed PR and the later merged PR for the same barrier (matched by title).
    const arc = (a, b, label, up) => {
      const A = byN[a], B = byN[b], x1 = xh(A.t), y1 = yl(A.l), x2 = xh(B.t), y2 = yl(B.l);
      const cy = Math.min(y1, y2) - (up ? 70 : 52);
      return [s("path", { d: `M${x1},${y1 - R - 3} Q${(x1 + x2) / 2},${cy} ${x2},${y2 - R - 3}` }),
        s("text", { x: (x1 + x2) / 2, y: (y1 + y2 - 2 * R - 6) / 4 + cy / 2 - 10, "text-anchor": "middle" }, label)];
    };
    const retry = s("g", { class: "retry" },
      ...arc(20701, 20744, "glow loop", false), ...arc(21216, 21356, "link underline", false), ...arc(21146, 22002, "pause control", true));

    // WCAG 1.4.12 lane: the three closed attempts, joined and carried to the window's end.
    const ts = TEXT_SPACING.map(n => byN[n]);
    const laneY = YB - 6;
    const lane = s("g", { class: "lane" },
      s("path", { d: `M${xh(ts[0].t)},${yl(ts[0].l) + R + 4} V${laneY} H${X1 + 10}` }),
      ...ts.slice(1).map(p => s("path", { d: `M${xh(p.t)},${yl(p.l) + R + 4} V${laneY}` })),
      s("text", { x: xh(ts[0].t) - 4, y: yl(ts[0].l) - 26 }, "WCAG 1.4.12 text spacing"),
      ...ts.map(p => s("text", { class: "n", x: xh(p.t), y: yl(p.l) + 6 - 30 + (p.n === 21128 ? 60 : 0), "text-anchor": "middle" }, `#${p.n}`)),
      s("text", { x: X1 + 4, y: laneY - 14, "text-anchor": "end" }, "3 attempts · 0 merged"));

    // Right panel: hours from open to merge for the 16 merged PRs (log), with the median.
    const PX0 = 1300, PX1 = 1690, HY = h => YB - (Math.log10(h / 0.25) / Math.log10(400)) * (YB - YT);
    const sortedM = [...merged].sort((a, b) => a.d - b.d);
    const mergeDots = sortedM.map((p, i) => s("circle", { class: "hd", cx: PX0 + 120 + ((i % 4) - 1.5) * 34, cy: HY(p.d), r: 9 }));
    const merge = s("g", { class: "merge" },
      s("text", { class: "t", x: PX0, y: 34 }, "HOURS TO MERGE"),
      s("text", { class: "ax", x: PX0, y: 58 }, `${merged.length} merged PRs`),
      ...[[1, "1 h"], [10, "10 h"], [100, "100 h"]].flatMap(([v, t]) => [
        s("line", { class: "grid", x1: PX0 + 40, x2: PX1 - 20, y1: HY(v), y2: HY(v) }),
        s("text", { class: "ax", x: PX0 + 30, y: HY(v) + 6, "text-anchor": "end" }, t)]),
      ...mergeDots,
      s("line", { class: "med", style: "opacity:1", x1: PX0 + 40, x2: PX1 - 20, y1: HY(MED_HOURS), y2: HY(MED_HOURS) }),
      s("text", { class: "medt", style: "opacity:1", x: PX0 + 236, y: HY(MED_HOURS) - 10 }, `median ${hrs} h`));

    const board = h("div", { class: "xa-board" },
      s("svg", { viewBox: "0 0 1728 480", role: "img",
        "aria-label": `Dot plot of ${N} draft pull requests the accessibility worker opened from November 11 to December 11, 2026, by open date and changed lines on a log scale. ${merged.length} merged, ${closed.length} closed. Merged fixes have a median of ${MED_LINES} changed lines in ${MED_FILES} file and a median of ${hrs} hours to merge. Three closed fixes, for a glow loop, a link underline and a pause control, came back and merged. Three attempts at WCAG 1.4.12 text spacing, #21128, #21604 and #22036, were all closed.` },
        s("defs", {}, s("clipPath", { id: "xa-clip" }, clipRect)),
        s("text", { class: "t", x: X0 - 70, y: 34 }, "CHANGED LINES · LOG"),
        s("g", { class: "key" },
          s("circle", { cx: 930, cy: 28, r: 8, class: "km" }), s("text", { x: 946, y: 34 }, "merged"),
          s("circle", { cx: 1050, cy: 28, r: 8, class: "kc" }), s("text", { x: 1066, y: 34 }, "closed unmerged")),
        ...yTicks,
        s("line", { class: "med", x1: X0 - 10, x2: X1 + 20, y1: yl(MED_LINES), y2: yl(MED_LINES) }),
        s("text", { class: "medt", x: X1 + 20, y: yl(MED_LINES) - 10, "text-anchor": "end" }, `median merged fix: ${MED_LINES} lines`),
        s("line", { class: "sep", x1: PX0 - 40, x2: PX0 - 40, y1: 20, y2: 460 }),
        s("g", { "clip-path": "url(#xa-clip)" }, ...dots),
        retry, lane, merge, head, nowT, ...dates));

    const chip = (k, value, text, ev) => h("div", { class: `xa-chip xa-k${k}` },
      h("div", { class: "top" }, h("div", { class: "v" }, ...value), ev ? evidenceButton(ev) : null),
      h("p", {}, ...text));
    const evSafe = { evidence: {
      kind: "markdown", title: "self-care-accessibility-checker.md · one draft PR, at most 4 files, docs only", file: ".github/workflows/self-care-accessibility-checker.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-accessibility-checker.md?plain=1#L114-L127", first: 114, mark: [116, 118, 119, 123],
      lines: ["  create-pull-request:", "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[self-care:accessibility-checker] \"", "    labels: [self-care, self-care:accessibility-checker]", "    draft: true", "    max: 1",
        "    if-no-changes: ignore", "    fallback-as-issue: false", "    protected-files: blocked", "    max-patch-files: 4", "    allowed-files:",
        "      - \"docs/styles/*.css\"", "      - \"docs/components/*.astro\"", "      - \"docs/*.md\""],
      note: "Every PR on this slide carries this label and title prefix. The safe output allows one draft PR per run, at most 4 files, only docs styles, components and pages: 24 opened in the window.",
    } }.evidence;
    const evFix = { evidence: {
      kind: "markdown", title: "self-care-accessibility-checker.md · the smallest coherent change, re-audited", file: ".github/workflows/self-care-accessibility-checker.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-accessibility-checker.md?plain=1#L285-L291", first: 285, mark: [285, 287, 291],
      lines: ["Choose the single highest-impact reproducible barrier that can be fixed within the allowed documentation files. Make the smallest coherent change to its root cause, preferring shared styles or components over page-specific overrides. Do not change workflows, dependencies, generated files, or files outside `docs/styles/*.css`, `docs/components/*.astro`, and `docs/*.md`. Do not make speculative fixes or create a report-only pull request.",
        "", "Run `git diff --check` and `npm run docs:build`. Serve the updated build and repeat the affected page's axe audit in both color schemes, plus the relevant manual keyboard, focus, reflow, and motion checks from Step 3. Confirm the original violation is gone without introducing new violations. Review the final diff and scan every changed file for secrets.",
        "", "Call `create_pull_request` exactly once only when the fix is supported by rendered evidence, remains within the allowed files, and all validation succeeds. Provide only the unprefixed fix summary as the title; the configured `title-prefix` is added automatically, so do not repeat it or add a semantically equivalent category prefix. Begin the PR body with a concise unheaded summary of the barrier and fix. Include the affected URLs, original WCAG finding and before/after browser evidence, audit coverage and any remaining barriers or skipped checks, the validation results, and a `### Control Plane` section with correlation ID `${{ inputs.correlation_id }}`, central repository `${{ inputs.central_repo }}`, and control plane run `${{ inputs.control_plane_run_url }}`. Cite the [workflow run](${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}).",
        "", "Call `noop` exactly once instead if the audit is clean, tooling fails, evidence is insufficient, the fix is outside the allowed files, validation fails, or no safe improvement can be made. Never claim skipped checks passed or publish an issue as a fallback."],
      note: "The prompt asks for one fix, as small as its root cause allows, re-audited before the PR opens. Merged fixes: median 6 changed lines in 1 file; the largest is #22002 at 76 lines.",
    } }.evidence;
    const evRetry = { evidence: {
      kind: "pull", title: "#22002 [self-care:accessibility-checker] Add a pause control to the catalog dispatch animation",
      href: "https://github.com/githubnext/gh-cao/pull/22002", first: 1, mark: [1, 6],
      lines: ["The dispatch illustration on the catalog page loops automatically and forever, and visitors had no way to pause it. This draft adds a Pause animation control under the illustration, matching the pattern the landing page already uses. Users who set reduced motion at the OS level already had the animation stopped; everyone else had no in-page control.",
        "", "**Action:** Maintainer review: on https://githubnext.github.io/gh-cao/catalog/ confirm the Pause animation button stops and restarts the illustration with mouse and keyboard, then merge.",
        "", "### Critical finding", "- WCAG 2.2.2 Pause, Stop, Hide (Level A): on the catalog page, 32 CSS animations and two SMIL route animations ran automatically and indefinitely at default motion settings, with no in-page pause control. This PR fixes it."],
      outcome: "Merged · 2026-11-30 · +75 / −1",
      note: "The same barrier was first proposed in #21146 (67 lines), closed unmerged on 2026-11-18. Two other closed fixes came back the same way: #20701 → #20744 (glow loop) and #21216 → #21356 (link underline). Pairs are matched by title.",
    } }.evidence;
    const evSpacing = { evidence: {
      kind: "pull", title: "#22036 [self-care:accessibility-checker] Keep landing page text visible under WCAG 1.4.12 text spacing",
      href: "https://github.com/githubnext/gh-cao/pull/22036", first: 1, mark: [3, 5],
      lines: ["Under the WCAG 1.4.12 text spacing override, the landing page clipped copy and links in the hero, the product story sections, and the `Start slideshow` presentation. The 16:9 layout was pinned with `aspect-ratio` on clipped containers, so text that grew with the extra spacing was cut off.",
        "", "This change keeps 16:9 as a minimum height derived from the landing container width. Boxes keep their layout when content fits and grow when it does not. With the override applied, no text is clipped on the landing page or in the slideshow. The default layout is unchanged except the hero, which is about 18 to 27 px taller at 1200 to 1920 px widths to fit content that previously spilled into its padding.",
        "", "**Action:** Docs maintainer: review the default hero height change and merge if it is acceptable. Acceptance check: with the text spacing override applied in light and dark mode, the landing page shows no clipped copy or links, and axe reports no violations."],
      outcome: "Closed unmerged · 2026-12-02 · no comment",
      note: "The third attempt. #21128 (2026-11-17) and #21604 (2026-11-27) proposed the same fix, a 16:9 minimum height that makes the hero 18 to 27 px taller, and were also closed without a comment. Whether the barrier is still on main was not re-verified.",
    } }.evidence;
    const chips = h("div", { class: "xa-chips" },
      chip(0, [String(N)], ["draft PRs opened, one per run at most"], evSafe),
      chip(1, [String(merged.length), h("small", {}, ` / ${N}`)], ["merged; median fix ", h("b", {}, `${MED_LINES} lines`), `, ${MED_FILES} file`], evFix),
      chip(2, [hrs, h("small", {}, " h")], ["median from draft to merge; range ", h("b", {}, "0.3–81.5 h")]),
      chip(3, ["3", h("small", {}, ` of ${closed.length}`)], ["closed fixes came back and merged"], evRetry),
      chip(4, ["0", h("small", {}, " / 3")], ["text-spacing fixes merged; each asked for an ", h("b", {}, "18–27 px taller hero")], evSpacing));

    const el = h("section", { class: "slide xa", "data-step": "0" },
      h("header", {},
        kicker("Rendered experience · Accessibility worker"),
        h("h2", {}, "Sixteen accessibility fixes merged, most six lines long; one text-spacing barrier resists"),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11", values: [["PRs opened", N], ["merged", merged.length], ["median lines", MED_LINES]] })),
      board, chips);

    // One progress value drives the playhead, the clip and the date label while the PRs drop in.
    const DUR = 3600, MON = ["Nov", "Dec"];
    const draw = p => {
      const hr = p * 740, x = xh(hr);
      clipRect.setAttribute("width", String(x + R + 2));
      head.setAttribute("x1", String(x)); head.setAttribute("x2", String(x));
      head.style.opacity = p >= 1 ? "0" : "1"; nowT.style.opacity = p >= 1 ? "0" : "1";
      nowT.setAttribute("x", String(Math.min(x, X1 - 30)));
      const d = 11 + Math.floor(hr / 24);
      nowT.textContent = d <= 30 ? `${MON[0]} ${d}` : `${MON[1]} ${d - 30}`;
    };
    const TOTAL = 4;
    let step = 0, start = 0, still = false, done = false;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const finish = () => { done = true; draw(1); };
    const STEPS = [
      `Drop-in: a playhead sweeps November 11 to December 11 and drops in the ${N} draft PRs the worker opened, by date and changed lines on a log scale.`,
      `Sort: ${merged.length} merged (filled) and ${closed.length} closed (hollow). The median merged fix changes ${MED_LINES} lines in ${MED_FILES} file; the largest is 76 lines.`,
      `Speed: the merged PRs took a median of ${hrs} hours from draft to merge, from 0.3 to 81.5 hours.`,
      "Retries: three closed fixes came back and merged: the glow loop (#20701 → #20744), the link underline (#21216 → #21356) and the pause control (#21146 → #22002).",
      "Resists: three attempts at WCAG 1.4.12 text spacing (#21128, #21604, #22036) proposed the same fix, an 18 to 27 px taller hero, and were each closed without a comment.",
    ];
    return {
      group: "experience",
      el,
      notes: `What: This is the worker whose fixes reach the site. It audits the docs site in a browser with axe-core, keyboard, contrast, reflow and motion checks, picks one barrier, fixes it in a few lines and re-audits before opening a draft PR.\nWhy: Merged fixes are small on purpose: the prompt asks for the smallest change to the root cause, and the safe output allows one draft PR of at most 4 docs files. Small diffs are easy to review, so ${merged.length} of ${N} merged with a median of ${hrs} hours to merge. A closed fix is not the end: three came back in a better form and merged.\nWhen: 2026-11-11 to 2026-12-11. The pause control was closed as #21146 on Nov 18 and merged as #22002 on Nov 30. The text-spacing barrier was attempted on Nov 17, Nov 27 and Dec 1; all three asked a maintainer to accept a taller landing hero and were closed without a comment. That is a design decision, not a smaller diff.\nMeasured: PRs labelled self-care:accessibility-checker created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:10Z: ${N} opened, ${merged.length} merged, ${closed.length} closed, 0 open; merged median ${MED_LINES} changed lines, ${MED_FILES} file, ${hrs} h to merge (n=${merged.length}). Retry pairs are matched by title. No independent audit confirms the site now conforms, and whether the 1.4.12 barrier is still on main was not re-checked. Runs are not work: its 1,705 runs are not counted here.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the accessibility worker opened ${N} draft PRs against the docs site; ${merged.length} merged and ${closed.length} were closed unmerged. Merged fixes had a median of ${MED_LINES} changed lines in ${MED_FILES} file and took a median of ${hrs} hours to merge. Three closed fixes came back and merged, but three attempts at the WCAG 1.4.12 text-spacing barrier, each asking for an 18 to 27 px taller landing hero, were closed without a comment.`,
        blocks: [
          { type: "table", caption: `Draft PRs labelled self-care:accessibility-checker, ${N} opened 2026-11-11..2026-12-11`,
            columns: ["PR", "Outcome", "Changed lines", "Files", "Hours to merge or close"],
            rows: PRS.map(p => [`#${p.n}`, p.k === "m" ? "merged" : (TEXT_SPACING.includes(p.n) ? "closed (1.4.12)" : "closed"), String(p.l), String(p.f), String(p.d)]) },
          { type: "table", caption: "Closed fixes that came back and merged (matched by title)", columns: ["Barrier", "Closed", "Merged"],
            rows: RETRIES.map(([a, b, t]) => [t, `#${a}`, `#${b}`]) },
          { type: "text", text: `Limits: ${N} PRs is a lower bound (label search). Retry pairs are matched by PR title. Closed PRs carry no comment, so why each was closed is not recorded. No independent audit confirms the site now conforms to WCAG 2.2 AA, and whether the 1.4.12 barrier is still on main was not re-verified. The worker's 1,705 runs are dispatches, not work, and are not counted here.` },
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
