// self-care-activity: merged PRs as a unit chart (one dot per PR, one column per UTC day), then time to merge.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T18:49Z); refresh plan in ../refresh/self-care-activity.md.
window.CracktroDeck.slide({
  id: "self-care-activity",
  css: `
    .sca { color: #f0f6fc; }
    .sca header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .sca h2 { margin: 12px 0 14px; max-width: 30ch; font: 750 62px/1.02 var(--display, var(--sans)); letter-spacing: -.03em; }
    .sca-big { position: absolute; top: 40px; right: 110px; text-align: right; opacity: 0; transform: translateY(12px);
      transition: opacity .5s, transform .5s; }
    .sca-big b { display: block; color: #d2a8ff; font: 800 128px/1.2 var(--display, var(--sans)); letter-spacing: -.04em; margin-bottom: 14px; }
    .sca-big span { color: #c9d1d9; font: 550 24px/1.3 var(--mono); }
    .sca[data-step="0"] .sca-big { opacity: 0; }
    .sca:not([data-step="0"]) .sca-big { opacity: 1; transform: none; }
    .sca > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .sca-dot { fill: #6e7681; transition: fill .45s, opacity .45s; }
    .sca:not([data-step="0"]) .sca-dot.sc { fill: #d2a8ff; }
    .sca:not([data-step="0"]) .sca-dot:not(.sc) { opacity: .55; }
    .sca-axis { fill: #8b949e; font: 500 18px var(--mono); }
    .sca-base { stroke: #8b949e; stroke-width: 1.5; }
    .sca-gap { opacity: 0; transition: opacity .5s; }
    .sca-gap rect { fill: none; stroke: #eddeff; stroke-width: 2; stroke-dasharray: 6 6; }
    .sca-gap text { fill: #eddeff; font: 600 21px var(--mono); }
    .sca-gap .soft { fill: #c9d1d9; font: 450 19px var(--sans); }
    .sca[data-step="2"] .sca-gap, .sca[data-step="3"] .sca-gap, .sca[data-step="4"] .sca-gap { opacity: 1; }
    .sca-ttm { opacity: 0; transition: opacity .5s; }
    .sca[data-step="3"] .sca-ttm, .sca[data-step="4"] .sca-ttm { opacity: 1; }
    .sca-ttm .t { fill: #d2a8ff; opacity: .8; }
    .sca-ttm .ref { stroke: #eddeff; stroke-width: 1.5; stroke-dasharray: 4 5; }
    .sca-ttm .ref.med { stroke-dasharray: none; stroke-width: 3; }
    .sca-ttm .lbl { fill: #eddeff; font: 650 20px var(--mono); }
    .sca-ttm .title { fill: #c9d1d9; font: 600 22px var(--mono); letter-spacing: .06em; }
    .sca .ck-kicker { color: #d2a8ff; }
    .sca-ev { position: absolute; left: 1220px; top: 740px; display: flex; align-items: center; gap: 14px; opacity: 0;
      visibility: hidden; transition: opacity .5s; color: #c9d1d9; font: 450 20px/1.3 var(--sans); max-width: 590px; }
    .sca[data-step="3"] .sca-ev, .sca[data-step="4"] .sca-ev { opacity: 1; visibility: visible; }
    .sca-foot { position: absolute; left: 1220px; right: 110px; top: 850px; }
    .sca-runs { margin: 0; color: #8b949e; font: 550 20px/1.3 var(--mono); opacity: 0; transition: opacity .5s; }
    .sca-runs b { color: #c9d1d9; }
    .sca[data-step="4"] .sca-runs { opacity: 1; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // [all merged PRs, self-care-labelled] per UTC merge day, 2026-11-11 .. 2026-12-11.
    const DAYS = [[19,2],[40,5],[52,21],[28,8],[29,14],[21,5],[24,12],[16,4],[2,0],[8,7],[4,2],[2,0],[3,0],[9,6],[5,5],[17,11],
      [19,13],[5,3],[3,0],[8,5],[6,0],[17,6],[25,12],[4,0],[14,0],[13,0],[14,0],[31,0],[35,12],[32,14],[21,10]];
    // Hours from open to merge for the 177 self-care PRs, sorted (0.01 h precision).
    const TTM = [
      0.02,0.04,0.05,0.11,0.12,0.14,0.15,0.15,0.16,0.18,0.2,0.2,0.21,0.21,0.22,0.25,0.25,0.25,0.26,0.26,0.27,0.28,
      0.29,0.3,0.31,0.32,0.33,0.34,0.34,0.36,0.44,0.5,0.58,0.61,0.61,0.68,0.75,0.79,0.79,0.8,0.81,0.82,0.83,0.84,0.9,
      0.92,0.92,0.92,0.97,0.98,1.04,1.06,1.09,1.13,1.2,1.21,1.21,1.24,1.25,1.25,1.27,1.33,1.42,1.46,1.47,1.51,1.55,
      1.59,1.63,1.68,1.81,1.86,1.92,1.93,2.14,2.21,2.23,2.27,2.29,2.42,2.5,2.55,2.63,2.72,2.73,2.8,2.92,2.94,3.03,
      3.05,3.1,3.2,3.21,3.28,3.41,3.58,3.66,3.84,3.87,3.94,3.96,4.04,4.31,4.32,4.33,4.4,4.54,4.57,4.71,4.78,4.81,4.82,
      5.04,5.08,5.25,5.43,5.7,5.77,5.95,6.13,6.43,6.45,6.95,7.12,7.42,7.57,7.7,7.92,8.07,8.45,8.47,8.47,8.57,9.2,9.26,
      9.29,9.63,9.91,9.92,10.52,11.63,11.67,11.88,11.99,12.69,13.53,13.96,14.03,14.07,14.14,14.39,14.41,14.84,14.94,
      15.45,15.46,15.64,16.25,16.45,17.2,17.88,18.47,19.1,19.56,20.28,20.63,20.63,22.26,26.56,35.18,46.87,58.91,59.05,
      81.46,84.65,86.11,99.36];
    const total = DAYS.reduce((a, [t]) => a + t, 0);
    const selfCare = DAYS.reduce((a, [, c]) => a + c, 0);
    const day = i => new Date(Date.UTC(2026, 10, 11 + i));
    const md = new Intl.DateTimeFormat("en", { month: "short", day: "numeric", timeZone: "UTC" });

    // Unit chart: 3 dots per row, columns 54 px apart, baseline at y=640.
    const X0 = 140, COL = 54, CELL = 15, R = 6, BASE = 612;
    const dots = [], labels = [];
    DAYS.forEach(([t, c], i) => {
      for (let k = 0; k < t; k++) {
        const cx = X0 + i * COL + (k % 3) * CELL, cy = BASE - 10 - Math.floor(k / 3) * CELL;
        dots.push(s("circle", { class: k < c ? "sca-dot sc" : "sca-dot", cx, cy, r: R }));
      }
      if (i % 5 === 0 || i === DAYS.length - 1) {
        labels.push(s("text", { class: "sca-axis", x: X0 + i * COL + CELL, y: BASE + 30, "text-anchor": "middle" }, md.format(day(i))));
      }
    });
    const gx = X0 + 23 * COL - 12, gw = 5 * COL - 6;
    const gap = s("g", { class: "sca-gap" },
      s("rect", { x: gx, y: 330, width: gw, height: 294, rx: 8 }),
      s("text", { x: gx - 18, y: 356, "text-anchor": "end" }, "Dec 4–8 · 0 self-care merges"),
      s("text", { class: "soft", x: gx - 18, y: 384, "text-anchor": "end" }, "the orchestrator failed 352 of 352 runs;"),
      s("text", { class: "soft", x: gx - 18, y: 410, "text-anchor": "end" }, "the PRs stopped with it"));

    // Time-to-merge strip on a log axis, 0.02 h .. 100 h.
    const TX0 = 140, TX1 = 1150, TY = 890;
    const lx = hrs => TX0 + (Math.log10(Math.max(hrs, 0.02)) - Math.log10(0.02)) / (Math.log10(100) - Math.log10(0.02)) * (TX1 - TX0);
    const binCount = new Map();
    const tdots = TTM.map(v => {
      const x = Math.round(lx(v) / 8) * 8, n = binCount.get(x) || 0;
      binCount.set(x, n + 1);
      return s("circle", { class: "t", cx: x, cy: TY - 6 - n * 9, r: 4 });
    });
    const ticks = [[0.1, "6 min"], [1, "1 h"], [10, "10 h"], [100, "100 h"]].map(([v, t]) =>
      s("text", { class: "sca-axis", x: lx(v), y: TY + 30, "text-anchor": "middle" }, t));
    const ref = (v, label, med) => [
      s("line", { class: med ? "ref med" : "ref", x1: lx(v), x2: lx(v), y1: TY + 6, y2: TY - (med ? 128 : 100) }),
      s("text", { class: "lbl", x: lx(v), y: TY - (med ? 138 : 110), "text-anchor": "middle" }, label)];
    const ttm = s("g", { class: "sca-ttm" },
      s("text", { class: "title", x: TX0, y: 690 }, "TIME FROM OPEN TO MERGE · 177 SELF-CARE PRS · LOG HOURS"),
      s("line", { class: "sca-base", x1: TX0, x2: TX1, y1: TY + 6, y2: TY + 6 }),
      ...tdots, ...ticks, ...ref(0.9, "p25 0.9 h"), ...ref(3.0, "median 3.0 h", true), ...ref(8.6, "p75 8.6 h"));

    const pr = { evidence: {
      kind: "pull",
      title: "#21639 [self-care:debug-logging] Add debug logging to the inventory sync control",
      href: "https://github.com/githubnext/gh-cao/pull/21639",
      first: 1,
      lines: ["Instruments `dashboard/site/src/components/inventory-sync.js` with category-filtered debug logging so later incident debugging can see whether an Updates-page Sync click was requested, queued, or failed."],
      outcome: "Merged · 3.0 h after opening",
      note: "A median self-care PR: opened as a labelled draft, reviewed and merged the same afternoon.",
      source: {
        kind: "yaml",
        title: "self-care-dashboard-debug-logging.md · safe-outputs",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-debug-logging.md?plain=1#L101-L108",
        first: 101,
        file: ".github/workflows/self-care-dashboard-debug-logging.md",
        mark: [106, 107],
        note: "Every PR this worker opens is a draft labelled self-care, which is what the chart counts.",
        lines: [
          "safe-outputs:",
          "  create-pull-request:",
          "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          "    title-prefix: \"[self-care:debug-logging] \"",
          "    labels: [self-care, self-care:dashboard-debug-logging]",
          "    draft: true",
          "    max: 1",
          "    expires: 7d",
        ],
      },
    } }.evidence;

    const pct = Math.round(selfCare / total * 100);
    const el = h("section", { class: "slide sca", "data-step": "0" },
      h("header", {},
        kicker("Self-care · merged pull requests"),
        h("h2", {}, "One in three merged PRs this month came from the self-care campaign"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["merged", total], ["self-care", selfCare], ["median to merge", "3.0 h"]] })),
      h("div", { class: "sca-big", "aria-hidden": "true" }, h("b", {}, `${pct}%`), h("span", {}, `${selfCare} of ${total} merged PRs`)),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `Unit chart: ${total} merged pull requests by UTC merge day, ${selfCare} labelled self-care; then time to merge for the self-care PRs.` },
        ...dots,
        s("line", { class: "sca-base", x1: X0 - 14, x2: X0 + 31 * COL - 4, y1: BASE + 4, y2: BASE + 4 }),
        ...labels, gap, ttm),
      h("div", { class: "sca-ev" },
        evidenceButton(pr),
        h("span", {}, "#21639 merged 3.0 h after opening — the label comes from the worker’s safe-output config.")),
      h("footer", { class: "sca-foot" },
        h("p", { class: "sca-runs" }, h("b", {}, "20,808"), " worker runs in the same window — runs are dispatches, not work; only merged PRs count here.")));

    const TOTAL = 4;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      `${total} pull requests merged into the repository over 31 days, one dot each, stacked by UTC merge day.`,
      `${selfCare} of them (${pct}%) carry the self-care label, lit purple at the base of each day.`,
      "December 4 to 8: the self-care orchestrator failed all 352 runs and no self-care PR merged.",
      "Time to merge for the 177 self-care PRs: p25 0.9 h, median 3.0 h, p75 8.6 h; PR #21639 sits at the median.",
      "20,808 worker runs in the same window are dispatches, not output.",
    ];
    return {
      id: "self-care-activity",
      group: "selfcare",
      el,
      notes: "What: Self-care merged 177 of the repository's 526 PRs, about one in three, with half merged within three hours of opening.\nWhy: Merged PRs are the output that counts; worker runs are only dispatches, so they never stand in for work.\nWhen: A five-day gap in December shows the merges stop when the orchestrator stops.\nMeasured: merged PRs and their self-care labels, 2026-11-11 to 2026-12-11, snapshot 2026-12-11. Labels are a lower bound.",
      reading: {
        summary: `From 2026-11-11 to 2026-12-11, ${selfCare} of ${total} merged PRs (${pct}%) carried the self-care label; median time from open to merge was 3.0 hours.`,
        blocks: [
          { type: "table", caption: "Merged PRs per UTC day (snapshot 2026-12-11)", columns: ["Day", "All merged", "Self-care"],
            rows: DAYS.map(([t, c], i) => [day(i).toISOString().slice(0, 10), t, c]) },
          { type: "table", caption: "Time from open to merge, 177 self-care PRs", columns: ["Statistic", "Hours"],
            rows: [["min", 0.02], ["p25", 0.9], ["median", 3.0], ["p75", 8.6], ["max", 99.4]] },
          { type: "text", text: "Dec 4-8: the self-care orchestrator failed all 352 runs and no self-care PR merged. 20,808 worker runs in the window are dispatches and no-ops, not work. Label counts are lower bounds." },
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
