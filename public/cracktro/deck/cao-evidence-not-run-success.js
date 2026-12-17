// cao-evidence-not-run-success: Side-by-side race / strike-out. Four cases race the same window in two lanes:
// what the run reports (green ticks) against what the evidence shows on GitHub. Where the two disagree the
// run's reading is struck out; where evidence is missing the cell reads UNKNOWN, never a zero.
// Measured: SelfCare, 2026-11-11..2026-12-11, snapshot 2026-12-11T18:49Z (refresh/cao-evidence-not-run-success.md).
window.CracktroDeck.slide({
  id: "cao-evidence-not-run-success",
  css: `
    .ens { color: #f0f6fc; }
    .ens header { position: absolute; top: 64px; left: 110px; width: 1360px; }
    .ens h2 { margin: 12px 0 16px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .ens .ck-kicker { color: #79c0ff; }
    .ens-claim { position: absolute; top: 74px; right: 110px; display: flex; align-items: center; gap: 12px;
      color: #c9d1d9; font: 450 20px/1.25 var(--sans); }
    .ens-claim b { color: #f0f6fc; font-weight: 650; }
    .ens-board { position: absolute; left: 110px; right: 110px; top: 330px; display: grid; gap: 12px; }
    .ens-row { display: grid; grid-template-columns: 380px 500px 1fr; gap: 18px; align-items: stretch; }
    .ens-lanes { color: #8b949e; font: 650 18px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .ens-lanes > div { padding: 0 4px 2px; }
    .ens-lanes .l-run { color: #7ee787; }
    .ens-lanes .l-ev { color: #79c0ff; }
    .ens-case, .ens-run, .ens-ev { box-sizing: border-box; height: 124px; border-radius: 12px; padding: 14px 20px; }
    .ens-case { display: flex; flex-direction: column; justify-content: center; border-left: 4px solid #30363d; }
    .ens-case b { font: 650 25px/1.15 var(--sans); }
    .ens-case span { margin-top: 6px; color: #8b949e; font: 500 18px/1.2 var(--mono); }
    .ens-run { position: relative; display: grid; grid-template-columns: auto 1fr; column-gap: 16px; align-items: center;
      border: 1.5px solid rgba(63,185,80,.55); background: rgba(46,160,67,.08); }
    .ens-run .big { grid-row: span 2; color: #7ee787; font: 750 52px/1 var(--mono); letter-spacing: -.02em; }
    .ens-run .big i { font-style: normal; font-size: 34px; margin-right: 8px; vertical-align: 6px; }
    .ens-run .what { color: #c9d1d9; font: 500 20px/1.2 var(--sans); }
    .ens-run .reads { justify-self: start; margin-top: 6px; padding: 3px 12px; border: 1.5px solid #3fb950; border-radius: 999px;
      color: #7ee787; font: 650 17px/1.2 var(--mono); letter-spacing: .04em; text-decoration: none;
      transition: color .4s, border-color .4s, text-decoration-color .4s; }
    .ens-ev { position: relative; display: grid; grid-template-columns: 1fr auto; column-gap: 16px; align-items: center;
      border: 1.5px solid #30363d; background: #0d1117; }
    .ens-ev .out { font: 700 30px/1.15 var(--sans); }
    .ens-ev .sub { grid-column: 1; margin-top: 6px; color: #c9d1d9; font: 450 19px/1.25 var(--sans); }
    .ens-ev .evb { grid-row: 1 / span 2; grid-column: 2; }
    .ens-ev.kept { border-color: #79c0ff; background: rgba(56,139,253,.10); }
    .ens-ev.kept .out { color: #a5d6ff; }
    .ens-ev.miss { border-color: #d29922; background: rgba(210,153,34,.08); }
    .ens-ev.miss .out { color: #e3b341; }
    .ens-ev.unknown { border: 2px dashed #8b949e; background: repeating-linear-gradient(135deg, rgba(139,148,158,.08) 0 10px, transparent 10px 20px); }
    .ens-ev.unknown .out { color: #f0f6fc; letter-spacing: .08em; font-family: var(--mono); }
    .ens-ev.unknown .out em { margin-left: 14px; color: #e3b341; font: 650 19px/1 var(--mono); font-style: normal; letter-spacing: .04em; }
    /* reveal: a row's run lane lands first, its evidence a beat later, then the run's reading is judged */
    .ens-row.r { opacity: 0; transform: translateY(10px); transition: opacity .45s, transform .45s; }
    .ens-row.r .ens-ev { opacity: 0; transition: opacity .45s .7s; }
    .ens-row.r.on { opacity: 1; transform: none; }
    .ens-row.r.on .ens-ev { opacity: 1; }
    .ens-row.r.struck .reads { color: #d29922; border-color: #9e6a03; text-decoration: line-through 3px #d29922; transition-delay: 1.1s; }
    .ens-row.r.kept .reads { color: #a5d6ff; border-color: #79c0ff; transition-delay: 1.1s; }
    .ens-row.r.peak .ens-case { border-left-color: #e3b341; }
    .ens[data-step="4"] .ens-row.r.on:not(.peak) { opacity: .45; }
    .ens.instant .ens-row.r, .ens.instant .ens-row.r *, .ens.still .ens-row.r, .ens.still .ens-row.r * { transition: none !important; }
    .ens.still .ens-run .reads, .ens.still .ens-row.r .ens-ev, .ens.still .ens-tally { transition: none !important; }
    .ens-tally { position: absolute; left: 110px; right: 110px; top: 922px; display: flex; gap: 40px; align-items: baseline;
      padding-top: 16px; border-top: 1.5px solid #30363d; font: 500 24px/1.3 var(--sans); color: #c9d1d9;
      opacity: 0; transition: opacity .5s; }
    .ens-tally b { color: #f0f6fc; }
    .ens-tally .k-run { color: #7ee787; }
    .ens-tally .k-ev { color: #a5d6ff; }
    .ens-tally .k-unk { color: #e3b341; }
    .ens[data-step="5"] .ens-tally { opacity: 1; }
  `,
  build: ({ h, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;

    const evPrinciple = { evidence: { kind: "markdown", title: "docs/architecture-at-a-glance.md · evaluate results",
      file: "docs/architecture-at-a-glance.md", first: 30, href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/docs/architecture-at-a-glance.md?plain=1#L30-L33", mark: [32, 33],
      note: "CAO's own definition of evaluating a run: follow it to accepted outcomes, and treat missing evidence as missing.",
      lines: [
        "2. **Evaluate results.** Follow runs and outputs back to GitHub; check",
        "   [freshness and completeness](dashboard.md#read-a-result) and",
        "   [accepted outcomes](operational-value-how-to.md), not just run success.",
        "   Missing evidence is not a healthy zero.",
      ] } }.evidence;
    const evMerged = { evidence: { kind: "pull", title: "#22457 [self-care:debug-logging] Log unparseable URLs in link-content",
      href: "https://github.com/githubnext/gh-cao/pull/22457", first: 3,
      lines: ["**Diagnostic gap:** `renderWorkflowRunUrl` and `renderShortenedUrl` silently returned `null` when `new URL()` threw. A malformed link therefore rendered as plain text with no trace. Only valid-but-rejected URLs were already logged."],
      outcome: "Merged · 16 min after opening",
      note: "One of the 50 debug-logging PRs merged in the window: the green run is backed by a change that landed.",
      source: { kind: "yaml", title: "self-care-dashboard-debug-logging.md · safe-outputs",
        file: ".github/workflows/self-care-dashboard-debug-logging.md", first: 101, mark: [102, 106],
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-debug-logging.md?plain=1#L101-L108",
        note: "The worker may open one labelled draft PR per run; its fate on GitHub is the outcome CAO counts.",
        lines: [
          "safe-outputs:",
          "  create-pull-request:",
          "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          "    title-prefix: \"[self-care:debug-logging] \"",
          "    labels: [self-care, self-care:dashboard-debug-logging]",
          "    draft: true",
          "    max: 1",
          "    expires: 7d",
        ] } } }.evidence;
    const evProposal = { evidence: { kind: "issue", title: "#22341 [self-care:docs-build-time-investigator] Move the dashboard capture gate out of the Documentation Pages build job",
      href: "https://github.com/githubnext/gh-cao/issues/22341", first: 1,
      lines: ["Moving the populated-dashboard capture gate out of the `build` job into a parallel job would cut the median Documentation Pages run from about 680 s to about 440 s (about 34%), and publication would still wait for that gate. Since `0af9724` (#22213, 2026-12-04), three Playwright gates run inside `build`; together they total a median of 579 s of the 662 s median build job."],
      outcome: "Open · not adopted in the window",
      note: "One of two proposals in the window; the other (#20815) was closed as not planned. Neither change is in docs.yml.",
      source: { kind: "yaml", title: "self-care-docs-build-time-investigator.md · safe-outputs",
        file: ".github/workflows/self-care-docs-build-time-investigator.md", first: 103, mark: [104, 110],
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-build-time-investigator.md?plain=1#L103-L110",
        note: "This worker files issues, not PRs, and most runs are gated no-ops; a green run here says nothing about adoption.",
        lines: [
          "safe-outputs:",
          "  create-issue:",
          "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          "    title-prefix: \"[self-care:docs-build-time-investigator] \"",
          "    labels: [self-care, self-care:docs-build-time-investigator]",
          "    deduplicate-by-title: true",
          "    max: 1",
          "    expires: 14d",
        ] } } }.evidence;
    const evIncomplete = { evidence: { kind: "issue", title: "#22329 [aw] SelfCare / Dashboard: reported incomplete result",
      href: "https://github.com/githubnext/gh-cao/issues/22329", first: 12,
      lines: ["- **Reported reason (agent-declared, unverified):** `The Chromium launch succeeded, but the required browser proxy routing could not be verified. The deployed synthetic demo was not opened, so route rendering, desktop/mobile usability, and all three persona assessments remain unverified.`"],
      outcome: "Open · the review it was asked for never happened",
      note: "One of 12 incomplete reports in the window. The agent said so itself; CAO keeps that signal instead of counting the run as a review." } }.evidence;
    const evOutage = { kind: "run", title: "Fail closed: no usable read credential, no worker dispatched",
      href: "https://github.com/githubnext/gh-cao/actions/runs/47717969413", first: 1,
      lines: ["pre_activation: failure", "CAO precompute incomplete (credential-unavailable): The selected pat read credential is unavailable.", "activation, agent, safe_outputs, conclusion: skipped"],
      note: "Orchestrator run of 2026-12-06. On 2026-12-04..08 all 352 orchestrator runs failed closed like this, so no SelfCare worker ran: zero worker failures that week means no evidence, not a healthy week." };

    const CASES = [
      { name: "Debug logging", role: "worker · opens draft PRs", runs: "1,661", what: "green runs", cls: "kept",
        out: "50 PRs merged", sub: "of 64 opened · 13 closed unmerged · 1 open", ev: evMerged, verdict: "kept" },
      { name: "Docs build-time investigator", role: "worker · files issues", runs: "1,648", what: "green runs", cls: "miss",
        out: "2 proposals · 0 adopted", sub: "1 closed as not planned · 1 still open · −233 s projected, not shipped", ev: evProposal, verdict: "struck" },
      { name: "Dashboard review", role: "worker · files issues", runs: "1,335", what: "green runs", cls: "miss",
        out: "0 review issues filed", sub: "12 runs reported incomplete: browser routing unverified", ev: evIncomplete, verdict: "struck" },
      { name: "All 22 workers · Dec 4–8", role: "campaign · 5 days", runs: "0", what: "worker failures", cls: "unknown",
        out: "UNKNOWN", unk: "≠ 0", sub: "352 / 352 orchestrator runs failed closed on credentials · no worker ran", ev: evOutage, verdict: "struck", peak: true },
    ];
    const rows = CASES.map(c => h("div", { class: `ens-row r${c.peak ? " peak" : ""}`, role: "group",
      "aria-label": `${c.name}: run reports ${c.runs} ${c.what}; evidence shows ${c.out}${c.unk ? " (not zero)" : ""}, ${c.sub}.` },
      h("div", { class: "ens-case" }, h("b", {}, c.name), h("span", {}, c.role)),
      h("div", { class: "ens-run" },
        h("div", { class: "big" }, h("i", { "aria-hidden": "true" }, "✓"), c.runs),
        h("div", { class: "what" }, c.what),
        h("div", { class: "reads" }, c.peak ? "reads as a quiet week" : "reads as healthy")),
      h("div", { class: `ens-ev ${c.cls}` },
        h("div", { class: "out" }, c.out, c.unk ? h("em", {}, c.unk) : null),
        h("div", { class: "sub" }, c.sub),
        evidenceButton(c.ev))));

    const el = h("section", { class: "slide ens", "data-step": "0" },
      h("header", {},
        kicker("The product"),
        h("h2", {}, "A green run is not an outcome, and missing evidence is not a healthy zero"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11", values: [["SelfCare worker runs", "20,808"], ["workers", "22"]] })),
      h("div", { class: "ens-claim" }, evidenceButton(evPrinciple), h("span", {}, h("b", {}, "Docs"), " · evaluate results")),
      h("div", { class: "ens-board" },
        h("div", { class: "ens-row ens-lanes", "aria-hidden": "true" },
          h("div", {}, "Case"), h("div", { class: "l-run" }, "What the run reports"), h("div", { class: "l-ev" }, "What the evidence shows on GitHub")),
        ...rows),
      h("div", { class: "ens-tally" },
        h("span", {}, h("b", { class: "k-run" }, "Runs"), " tell you a job finished"),
        h("span", {}, h("b", { class: "k-ev" }, "Outcomes"), " tell you what landed and what became of it"),
        h("span", {}, h("b", { class: "k-unk" }, "Gaps"), " stay unknown, never zero")));

    const TOTAL = 5;
    let step = 0;
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.dataset.step = String(step);
      el.classList.toggle("instant", !!instant || D().reducedMotion());
      rows.forEach((r, i) => {
        const on = i + 1 <= step;
        r.classList.toggle("on", on);
        r.classList.toggle("struck", on && CASES[i].verdict === "struck");
        r.classList.toggle("kept", on && CASES[i].verdict === "kept");
      });
    };
    const STEPS = [
      "Two empty lanes: what the run reports, and what the evidence shows on GitHub.",
      "Debug logging: 1,661 green runs, and the evidence agrees — 50 of its 64 PRs merged.",
      "Docs build-time investigator: almost as many green runs, 1,648, but only 2 proposals and none adopted; 'healthy' is struck out.",
      "Dashboard review: 1,335 green runs and no review issue filed; 12 runs reported they could not finish.",
      "The peak: Dec 4–8 shows zero worker failures because no worker ran — all 352 orchestrator runs failed closed on credentials. CAO marks that week unknown, not zero.",
      "Runs tell you a job finished; outcomes tell you what landed; gaps stay unknown.",
    ];
    return {
      id: "cao-evidence-not-run-success",
      group: "product",
      el,
      notes: "What: CAO follows each run to its outputs and their fate on GitHub. Two workers with almost the same number of green runs end very differently: 50 merged PRs against 2 proposals that nobody adopted.\nWhy: A run that succeeded only says a job finished. Leads need to know what landed, and a quiet week can be an outage.\nWhen: From Dec 4 to 8 no worker ran because the orchestrator failed closed on credentials, so zero worker failures meant no evidence. CAO shows that as unknown.\nMeasured: SelfCare, 2026-11-11 to 2026-12-11, snapshot 2026-12-11 — 20,808 worker runs across 22 workers; PR counts are PRs opened in the window.",
      reading: {
        summary: "CAO follows each run to its outputs and their fate on GitHub and treats missing evidence as unknown, never as a healthy zero. In CAO's own SelfCare campaign, 2026-11-11 to 2026-12-11, similar green-run counts led to very different outcomes, and a week with zero worker failures was really a week with no evidence.",
        blocks: [
          { type: "table", caption: "What the run reports against what the evidence shows (SelfCare, 2026-11-11 to 2026-12-11, snapshot 2026-12-11)",
            columns: ["Case", "Run reports", "Evidence shows"],
            rows: CASES.map(c => [`${c.name} (${c.role})`, `${c.runs} ${c.what}`, `${c.out === "UNKNOWN" ? "Unknown, not zero" : c.out}: ${c.sub}`]) },
          { type: "text", text: "PR and issue counts are items opened by each worker in the window, followed to their state at the snapshot. Worker run counts are successful runs from the Actions API. The 20,808 worker runs across 22 workers are activity, not output." },
        ],
      },
      enter: dir => { el.classList.remove("still"); show(dir < 0 ? TOTAL : 0, dir < 0); },
      still: () => { el.classList.add("still"); show(TOTAL, true); },
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1, true), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
