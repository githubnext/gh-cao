// dashboard-debug-logging: 64 debug-logging PRs morph from an "opened" row into a time-to-merge swarm, then one
// 15-minute PR opens into its two-line diff. Creation cohort 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:05Z);
// refresh plan in ../refresh/dashboard-debug-logging.md.
window.CracktroDeck.slide({
  id: "dashboard-debug-logging",
  css: `
    .ddl { color: #f0f6fc; }
    .ddl header { position: absolute; top: 64px; left: 110px; width: 1700px; }
    .ddl h2 { margin: 12px 0 16px; max-width: 1500px; font: 750 58px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .ddl > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .ddl-dot { fill: #79c0ff; stroke: #0d1117; stroke-width: 1.5; transition: transform .9s cubic-bezier(.3,.8,.3,1), opacity .45s, fill .45s; }
    .ddl-dot.c, .ddl-dot.r { fill: #6e7681; }
    .ddl-dot.o { fill: none; stroke: #79c0ff; stroke-width: 2; }
    .ddl.rm .ddl-dot { transition: none; }
    .ddl-lab { fill: #c9d1d9; font: 550 20px var(--mono); letter-spacing: .04em; transition: opacity .45s; }
    .ddl-cap { fill: #8b949e; font: 500 18px var(--mono); }
    .ddl-rule { stroke: #30363d; stroke-width: 1.5; }
    .ddl-axis { transition: opacity .45s; opacity: 0; }
    .ddl-tick { stroke: #30363d; stroke-width: 1.5; }
    .ddl-row0 { transition: opacity .45s; }
    .ddl:not([data-step="0"]) .ddl-row0 { opacity: 0; }
    .ddl:not([data-step="0"]) .ddl-axis, .ddl:not([data-step="0"]) .ddl-tray { opacity: 1; }
    .ddl-tray { opacity: 0; transition: opacity .45s, visibility .45s; }
    .ddl-traybox { fill: #0d111766; stroke: #30363d; stroke-width: 1.5; }
    .ddl-cum { opacity: 0; transition: opacity .45s; }
    .ddl-cum text { fill: #cae8ff; font: 650 19px var(--mono); }
    .ddl-cum line { stroke: #58a6ff; stroke-width: 1.5; stroke-dasharray: 4 5; }
    .ddl-med line { stroke: #cae8ff; stroke-width: 3; }
    .ddl-med text { fill: #f0f6fc; font: 750 26px var(--display, var(--sans)); }
    .ddl[data-step="2"] .ddl-cum, .ddl[data-step="3"] .ddl-cum, .ddl[data-step="4"] .ddl-cum { opacity: 1; }
    .ddl[data-step="3"] .ddl-cum .ddl-q, .ddl[data-step="4"] .ddl-cum .ddl-q { opacity: .4; }
    .ddl-ring { fill: none; stroke: #f0f6fc; stroke-width: 3; opacity: 0; transition: opacity .45s; }
    .ddl-wire { fill: none; stroke: #cae8ff; stroke-width: 2; stroke-dasharray: 6 6; opacity: 0; transition: opacity .45s; }
    .ddl[data-step="3"] .ddl-ring, .ddl[data-step="3"] .ddl-wire { opacity: 1; }
    .ddl[data-step="3"] .ddl-dot.m:not(.hero), .ddl[data-step="4"] .ddl-dot.m { opacity: .45; }
    .ddl[data-step="3"] .ddl-tray { opacity: 0; visibility: hidden; }
    .ddl[data-step="3"] .ddl-dot:not(.m) { opacity: 0; }
    .ddl-retry { opacity: 0; transition: opacity .45s; }
    .ddl-retry rect { fill: none; stroke: #f0f6fc; stroke-width: 2; stroke-dasharray: 5 4; }
    .ddl-retry text { fill: #f0f6fc; font: 600 19px var(--mono); }
    .ddl[data-step="4"] .ddl-retry { opacity: 1; }
    .ddl[data-step="4"] .ddl-dot.r { fill: #c9d1d9; }
    .ddl-card { position: absolute; left: 1360px; top: 300px; width: 450px; padding: 18px 20px 16px; border: 1.5px solid #58a6ff;
      border-radius: 12px; background: #0d1117f2; color: #c9d1d9; font: 450 19px/1.3 var(--sans);
      opacity: 0; visibility: hidden; transform: translateY(14px); transition: opacity .45s, transform .45s, visibility .45s; }
    .ddl[data-step="3"] .ddl-card { opacity: 1; visibility: visible; transform: none; }
    .ddl-card h3 { margin: 0 0 4px; color: #f0f6fc; font: 700 23px/1.2 var(--sans); }
    .ddl-card .ddl-meta { margin: 0 0 12px; color: #79c0ff; font: 600 17px/1.3 var(--mono); }
    .ddl-code { margin: 0 0 10px; padding: 10px 12px; border-radius: 8px; background: #161b22; color: #c9d1d9;
      font: 500 15.5px/1.38 var(--mono); white-space: pre-wrap; word-break: break-word; }
    .ddl-code .ddl-add { display: block; color: #aff5b4; background: #2ea04326; }
    .ddl-card p { margin: 0 0 12px; }
    .ddl-card .ddl-btns { display: flex; flex-wrap: wrap; gap: 10px 14px; align-items: center; }
    .ddl-foot { position: absolute; left: 110px; right: 110px; top: 912px; margin: 0; color: #f0f6fc;
      font: 600 30px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .ddl-foot b { color: #79c0ff; }
    .ddl-foot span { display: block; margin-top: 6px; color: #8b949e; font: 500 20px/1.35 var(--mono); }
    .ddl[data-step="4"] .ddl-foot { opacity: 1; transform: none; }
    body.light .ddl { color: #1f2328; }
    body.light .ddl .ck-kicker { color: #0969da; }
    body.light .ddl-dot { fill: #0969da; stroke: #ffffff; }
    body.light .ddl-dot.c, body.light .ddl-dot.r { fill: #8c959f; }
    body.light .ddl-dot.o { fill: none; stroke: #0969da; }
    body.light .ddl[data-step="4"] .ddl-dot.r { fill: #424a53; }
    body.light .ddl-lab { fill: #424a53; }
    body.light .ddl-cap { fill: #59636e; }
    body.light .ddl-rule, body.light .ddl-tick, body.light .ddl-traybox { stroke: #d0d7de; }
    body.light .ddl-traybox { fill: #ffffffcc; }
    body.light .ddl-cum text { fill: #0550ae; }
    body.light .ddl-cum line { stroke: #0969da; }
    body.light .ddl-med line { stroke: #0550ae; }
    body.light .ddl-med text, body.light .ddl-retry text { fill: #1f2328; }
    body.light .ddl-retry rect, body.light .ddl-ring { stroke: #1f2328; }
    body.light .ddl-wire { stroke: #0969da; }
    body.light .ddl-card { background: #fffffff5; border-color: #0969da; color: #424a53; }
    body.light .ddl-card h3 { color: #1f2328; }
    body.light .ddl-card .ddl-meta { color: #0550ae; }
    body.light .ddl-code { background: #f6f8fa; color: #424a53; }
    body.light .ddl-code .ddl-add { color: #116329; background: #dafbe1; }
    body.light .ddl-foot { color: #1f2328; }
    body.light .ddl-foot b { color: #0969da; }
    body.light .ddl-foot span { color: #59636e; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    // [PR number, outcome: m merged · c closed · r closed retry of safe-output-lifecycle.js · o open, hours to merge]
    // PRs labelled self-care:dashboard-debug-logging created 2026-11-11..2026-12-11, in creation order.
    const PRS = [[20681,"m",2.5],[20755,"m",0.92],[20763,"m",0.15],[20783,"m",0.12],[20784,"m",0.81],[20794,"m",4.04],
      [20805,"m",0.8],[20810,"c"],[20819,"m",2.23],[20850,"m",19.1],[20914,"m",3.1],[20938,"m",2.27],[20945,"m",4.78],
      [20962,"m",2.21],[20967,"m",1.21],[20972,"m",2.42],[20986,"m",5.04],[21009,"m",1.51],[21021,"m",2.92],[21034,"m",5.77],
      [21064,"m",0.36],[21066,"m",14.84],[21114,"r"],[21116,"r"],[21118,"m",4.33],[21134,"r"],[21138,"r"],[21195,"r"],
      [21199,"r"],[21315,"m",2.55],[21323,"m",0.83],[21326,"r"],[21484,"c"],[21503,"m",1.25],[21511,"r"],[21577,"m",26.56],
      [21639,"m",3.03],[21649,"m",1.86],[22000,"m",8.57],[22045,"c"],[22114,"m",4.82],[22152,"m",5.08],[22181,"m",12.69],
      [22336,"c"],[22347,"c"],[22351,"m",2.63],[22360,"m",0.32],[22364,"m",6.13],[22371,"m",0.31],[22376,"m",0.34],
      [22378,"m",1.92],[22388,"m",0.04],[22389,"m",1.09],[22398,"m",0.68],[22400,"m",0.14],[22402,"m",0.82],[22406,"m",3.87],
      [22411,"m",0.02],[22416,"m",3.2],[22421,"m",0.79],[22426,"m",7.7],[22454,"m",1.06],[22457,"m",0.25],[22461,"o"]];
    const HERO = 22457, R = 8.5;
    const merged = PRS.filter(p => p[1] === "m");
    const hrs = merged.map(p => p[2]).sort((a, b) => a - b);
    const median = (hrs[24] + hrs[25]) / 2;
    const within = t => hrs.filter(v => v <= t).length;
    const closed = [...PRS.filter(p => p[1] === "r"), ...PRS.filter(p => p[1] === "c")];
    const retries = PRS.filter(p => p[1] === "r").length;

    // Log time axis: 1 minute .. 2 days.
    const X0 = 180, X1 = 1250, AXY = 760, LMIN = Math.log10(1 / 60), LMAX = Math.log10(48);
    const xOf = hr => X0 + (Math.log10(hr) - LMIN) / (LMAX - LMIN) * (X1 - X0);
    // One-sided beeswarm: each dot rises from the axis to the first slot free of overlaps.
    const pos = new Map();
    const placed = [];
    [...merged].sort((a, b) => a[2] - b[2]).forEach(([n, , v]) => {
      const x = xOf(v);
      let y = AXY - R - 4;
      for (;;) {
        const hit = placed.some(p => Math.hypot(p.x - x, p.y - y) < 2 * R + 1.5);
        if (!hit) break;
        y -= 3;
      }
      placed.push({ x, y });
      pos.set(n, [x, y]);
    });
    // Tray of closed and open PRs, right column.
    const TX = 1400, TY = 420;
    closed.forEach((p, i) => pos.set(p[0], [TX + 30 + (i % 8) * 26, TY + 76 + Math.floor(i / 8) * 34]));
    const openPr = PRS.find(p => p[1] === "o");
    pos.set(openPr[0], [TX + 30, TY + 160]);
    const row = new Map(PRS.map((p, i) => [p[0], [X0 + i * 17.6, 440]]));

    const dots = PRS.map(([n, k, v]) => s("circle", { class: `ddl-dot ${k}${n === HERO ? " hero" : ""}`, cx: 0, cy: 0, r: R },
      s("title", {}, `#${n}: ${k === "m" ? `merged in ${v < 1 ? Math.round(v * 60) + " min" : v + " h"}` : k === "o" ? "open" : "closed unmerged"}`)));
    const place = step => PRS.forEach(([n], i) => {
      const [x, y] = step === 0 ? row.get(n) : pos.get(n);
      dots[i].style.transform = `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px)`;
    });

    const TICKS = [[1 / 60, "1 min"], [10 / 60, "10 min"], [1, "1 h"], [4, "4 h"], [8, "8 h"], [24, "1 day"]];
    const CUM = [[1, within(1)], [4, within(4)], [8, within(8)], [24, within(24)]];
    const [hx, hy] = pos.get(HERO);

    const prEv = { evidence: {
      kind: "pull",
      title: "#22457 [self-care:debug-logging] Log unparseable URLs in link-content",
      href: "https://github.com/githubnext/gh-cao/pull/22457",
      file: "Pull request #22457 body",
      first: 3,
      mark: [3, 9],
      lines: [
        "**Diagnostic gap:** `renderWorkflowRunUrl` and `renderShortenedUrl` silently returned `null` when `new URL()` threw. A malformed link therefore rendered as plain text with no trace. Only valid-but-rejected URLs were already logged.",
        "",
        "**Change:** Two `debugLinkContent` calls, one in each `catch`, using the existing `link-content` logger. Each emits `{ event: 'url-parse-failed', renderer: 'workflow-run-url' | 'shortened-url', valueLength }`.",
        "",
        "**Enable:** `?debug=link-content` (or `?debug=1`, `?debug=components*`-style patterns, `-link-content` to exclude).",
        "",
        "**Privacy and side effects:** Only the renderer name and the input length are logged. The value, URL parts and error message or stack are never logged. The calls only observe existing values: no control-flow changes, no new catches, no I/O, no timers. The `catch` blocks return the same `null`.",
      ],
      outcome: "Merged 2026-12-11 · 15 minutes after opening · 2 files, +32 −0",
      note: "The gap it closes and the privacy rule it keeps: only the renderer name and input length are logged.",
    } }.evidence;
    const contractEv = { evidence: {
      kind: "markdown",
      title: "self-care-dashboard-debug-logging.md · the logging contract",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-debug-logging.md?plain=1#L146-L147",
      file: ".github/workflows/self-care-dashboard-debug-logging.md",
      first: 146,
      lines: [
        "3. Keep logging disabled unless the `debug` query argument selects the category. Add at most one module-scoped logger and three calls in the selected file, placed only at meaningful operation boundaries or state transitions—not in render, record-processing, polling, or other hot loops.",
        "4. Log a small object of already-computed scalar metadata with stable keys, such as an operation or event name, status, count, coarse duration, cache outcome, or sanitized `error.name`. Never log secrets, tokens, credentials, prompts, raw records, payload bodies, repository contents, user-authored text, query strings, full URLs, headers, cookies, stack traces, or unconstrained error messages.",
      ],
      note: "The worker's prompt caps each PR at one file, one logger and three calls: that cap is why every diff is reviewable in minutes.",
    } }.evidence;

    const el = h("section", { class: "slide ddl", "data-step": "0" },
      h("header", {},
        kicker("Dashboard code health · debug-logging worker"),
        h("h2", {}, "Diffs this small get reviewed fast: 50 of 64 logging PRs merged, half within 2.2 hours"),
        measured({ window: "PRs opened 2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["opened", PRS.length], ["merged", merged.length], ["median to merge", `${median.toFixed(1)} h`]] })),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `Unit chart of ${PRS.length} debug-logging pull requests: ${merged.length} merged, placed on a log time-to-merge axis with a median of ${median.toFixed(1)} hours; ${closed.length} closed unmerged, ${retries} of them retries of one file; 1 still open.` },
        s("g", { class: "ddl-row0" },
          s("text", { class: "ddl-lab", x: X0 - 8, y: 400 }, `${PRS.length} PRS OPENED · ONE DOT EACH · IN ORDER OF OPENING`),
          s("line", { class: "ddl-rule", x1: X0 - 8, x2: X0 + 63 * 17.6 + 8, y1: 466, y2: 466 }),
          s("text", { class: "ddl-cap", x: X0 - 8, y: 496 }, "Nov 12"),
          s("text", { class: "ddl-cap", x: X0 + 63 * 17.6 + 8, y: 496, "text-anchor": "end" }, "Dec 11")),
        s("g", { class: "ddl-axis" },
          s("text", { class: "ddl-lab", x: X0 - 8, y: 400 }, `${merged.length} MERGED · TIME FROM OPEN TO MERGE (LOG SCALE)`),
          s("line", { class: "ddl-rule", x1: X0 - 20, x2: X1 + 20, y1: AXY, y2: AXY }),
          ...TICKS.flatMap(([t, lab]) => [
            s("line", { class: "ddl-tick", x1: xOf(t), x2: xOf(t), y1: AXY, y2: AXY + 10 }),
            s("text", { class: "ddl-cap", x: xOf(t), y: AXY + 34, "text-anchor": "middle" }, lab),
          ])),
        s("g", { class: "ddl-tray" },
          s("rect", { class: "ddl-traybox", x: TX, y: TY, width: 410, height: 250, rx: 12 }),
          s("text", { class: "ddl-lab", x: TX + 18, y: TY + 38 }, `${closed.length} CLOSED UNMERGED`),
          s("text", { class: "ddl-lab", x: TX + 50, y: TY + 167 }, "1 STILL OPEN")),
        s("g", { class: "ddl-cum" },
          ...CUM.map(([t, n], i) => s("g", { class: "ddl-q" },
            s("line", { x1: xOf(t), x2: xOf(t), y1: AXY + 46, y2: AXY + 62 + (i % 2) * 30 }),
            s("text", { x: xOf(t), y: AXY + 86 + (i % 2) * 30, "text-anchor": "middle" }, `${n} by ${t === 24 ? "1 day" : t + " h"}`))),
          s("g", { class: "ddl-med" },
            s("line", { x1: xOf(median), x2: xOf(median), y1: 560, y2: AXY }),
            s("text", { x: xOf(median) + 10, y: 556 }, `median ${median.toFixed(1)} h`))),
        ...dots,
        s("circle", { class: "ddl-ring", cx: hx, cy: hy, r: R + 7 }),
        s("path", { class: "ddl-wire", d: `M ${hx} ${hy - R - 8} C ${hx} 450, 1150 450, 1356 440` }),
        s("g", { class: "ddl-retry" },
          s("rect", { x: TX + 12, y: TY + 60, width: 228, height: 32, rx: 16 }),
          s("text", { x: TX + 18, y: TY + 224 }, `${retries} retried one file, none merged`))),
      h("div", { class: "ddl-card" },
        h("h3", {}, "#22457 Log unparseable URLs"),
        h("p", { class: "ddl-meta" }, "merged in 15 min · 2 files · +32 −0"),
        h("div", { class: "ddl-code" },
          "} catch {",
          h("span", { class: "ddl-add" }, "+ // Only the length is logged; the rejected value may carry user-controlled text."),
          h("span", { class: "ddl-add" }, "+ debugLinkContent({ event: 'url-parse-failed', renderer: 'workflow-run-url', valueLength: href.length });")),
        h("p", {}, "Its test feeds a URL containing 'secret-token' and asserts the log never contains it."),
        h("div", { class: "ddl-btns" }, evidenceButton(prEv), evidenceButton(contractEv))),
      h("p", { class: "ddl-foot" },
        "The cap does the work: ", h("b", {}, "one file, three calls, no user text"), " makes each PR a minutes-long review.",
        h("span", {}, `Limits: ${retries} of ${closed.length} closures retried one file · merged ≠ kept (no revert scan) · 1,704 runs were dispatches, not PRs.`)));

    const TOTAL = 4;
    let step = 0;
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.classList.toggle("rm", !!instant || D().reducedMotion());
      el.dataset.step = String(step);
      place(step);
    };
    place(0);
    const STEPS = [
      `${PRS.length} draft pull requests from the debug-logging worker, one dot each, in the order they were opened over 30 days.`,
      `The dots sort by outcome: ${merged.length} merged land on a time-to-merge axis from one minute to a day; ${closed.length} closed unmerged and 1 open move to a tray.`,
      `Median time to merge is ${median.toFixed(1)} hours: ${within(1)} merged within an hour, ${within(4)} within 4 hours, ${within(8)} within 8 and ${within(24)} within a day.`,
      "One 15-minute merge, #22457, opens into its diff: two added lines inside a catch block, logging only a length, plus a test that the secret never appears.",
      `The cap on each PR is why review is fast. Limits: ${retries} of the ${closed.length} closures were retries of one file, merged is not kept, and runs are not PRs.`,
    ];
    return {
      id: "dashboard-debug-logging",
      group: "dashboard",
      el,
      notes: `What: Each dot is one pull request from the debug-logging worker. They start as a row of everything opened, then sort into a time-to-merge swarm and a tray of closures.\nWhy: The worker's prompt allows one file, one logger and three calls, and forbids logging user text. That cap keeps each diff to a couple of lines a reviewer can check in minutes.\nWhen: Use this shape when you want a worker's output merged quickly: shrink the unit of change before tuning the agent. Watch the tray: 8 closures were retries of one file, a signal to rotate targets.\nMeasured: PRs labelled self-care:dashboard-debug-logging created 2026-11-11 to 2026-12-11, snapshot 2026-12-11. Merged is not kept long term; no revert scan was run.`,
      reading: {
        summary: `Of ${PRS.length} debug-logging pull requests opened 2026-11-11 to 2026-12-11, ${merged.length} merged with a median of ${median.toFixed(1)} hours from open to merge; each adds privacy-safe logging to one file, and ${retries} of ${closed.length} closures retried the same file.`,
        blocks: [
          { type: "table", caption: "Debug-logging pull requests by outcome (creation cohort, snapshot 2026-12-11)",
            columns: ["Outcome", "Pull requests"],
            rows: [["Merged", merged.length], ["Closed unmerged, retry of safe-output-lifecycle.js", retries],
              ["Closed unmerged, other", closed.length - retries], ["Open", 1]] },
          { type: "table", caption: "Merged pull requests by time from open to merge",
            columns: ["Within", "Merged pull requests"], rows: CUM.map(([t, n]) => [t === 24 ? "1 day" : `${t} hours`, n]) },
          { type: "text", text: `Median ${median.toFixed(1)} hours; fastest about 1 minute, slowest 26.6 hours. Example: #22457 merged in 15 minutes with two added lines that log only a URL's length, plus a test asserting a planted 'secret-token' never reaches the log. The worker ran 1,704 times in the window; runs are 20-minute dispatches, not pull requests. Merged is not the same as kept: no revert scan was run.` },
        ],
      },
      enter: dir => show(dir < 0 ? TOTAL : 0),
      still: () => show(TOTAL, true),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
