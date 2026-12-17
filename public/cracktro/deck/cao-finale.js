// Finale: the self-care band's next-shift handover board. Three columns read left to right as a plan, not results:
// Unblock (five workers that produced nothing mergeable, each stamped with the measured place it stops), Decide (two
// calls only people can make) and Measure (177 merged self-care PRs, none yet checked for reverts against the
// survival rule in specs/value.md). The last beat hands over to the docs. Data and pins:
// public/cracktro/refresh/cao-finale.md.
window.CracktroDeck.slide({
  id: "cao-finale",
  css: `
    .cfn { position: absolute; inset: 0; padding: 64px 110px 0; color: #e6edf3; font-family: var(--sans); }
    .cfn header h2 { margin: 10px 0 0; max-width: 40ch; font: 750 54px/1.08 var(--display, var(--sans)); letter-spacing: -.02em; }
    .cfn-board { position: absolute; left: 110px; right: 110px; top: 236px; display: grid; grid-template-columns: 1.62fr 1fr 1fr; gap: 22px; }
    .cfn-col { border: 1px solid #263445; border-radius: 14px; background: rgba(13, 17, 23, .78); padding: 18px 20px 20px;
      opacity: .14; transform: translateY(10px); transition: opacity .45s ease, transform .45s ease, border-color .45s ease; }
    .cfn-col.on { opacity: 1; transform: none; }
    .cfn-col.now { border-color: #79c0ff; box-shadow: 0 0 0 1px #79c0ff55, 0 18px 50px #0006; }
    .cfn-col h3 { margin: 0 0 4px; font: 700 18px var(--mono); letter-spacing: .14em; color: #79c0ff; }
    .cfn-col .sub { margin: 0 0 14px; color: #8b949e; font: 500 19px/1.3 var(--sans); }
    .cfn-row { display: grid; grid-template-columns: 1fr auto; gap: 4px 12px; align-items: center; padding: 11px 0; border-top: 1px solid #21262d; }
    .cfn-row .w { font: 650 21px var(--mono); color: #f0f6fc; }
    .cfn-row .why { grid-column: 1 / 2; color: #c9d1d9; font: 500 19px/1.25 var(--sans); }
    .cfn-row .ev { grid-row: 1 / 3; grid-column: 2; }
    .cfn-st { display: inline-block; margin-left: 10px; padding: 1px 8px; border: 1px solid #ffa657; border-radius: 6px; color: #ffa657;
      font: 700 14px var(--mono); letter-spacing: .08em; vertical-align: 3px; }
    .cfn-st.inc { border-style: dashed; }
    .cfn-card { padding: 14px 0 12px; border-top: 1px solid #21262d; }
    .cfn-card .k { color: #f0f6fc; font: 700 26px/1.15 var(--sans); }
    .cfn-card .why { margin: 6px 0 10px; color: #c9d1d9; font: 500 19px/1.3 var(--sans); }
    .cfn-big { font: 800 112px/1 var(--mono); color: #f0f6fc; font-variant-numeric: tabular-nums; }
    .cfn-big.zero { color: #79c0ff; opacity: 0; transform: scale(.85); transition: opacity .5s ease, transform .5s ease; }
    .cfn[data-step="3"] .cfn-big.zero, .cfn[data-step="4"] .cfn-big.zero { opacity: 1; transform: none; }
    .cfn .lab { color: #c9d1d9; font: 500 20px/1.3 var(--sans); margin: 4px 0 14px; }
    .cfn .rule { opacity: 0; transition: opacity .5s ease; color: #c9d1d9; font: 500 18px/1.3 var(--sans); }
    .cfn[data-step="3"] .rule, .cfn[data-step="4"] .rule { opacity: 1; }
    .cfn .rule .evs { display: flex; gap: 8px; margin-top: 8px; }
    .cfn-docs { position: absolute; right: 110px; top: 800px; display: flex; align-items: center; gap: 14px; padding: 14px 22px;
      border: 1px solid #79c0ff; border-radius: 12px; color: #79c0ff; text-decoration: none; font: 650 24px var(--mono);
      opacity: 0; transform: translateY(8px); transition: opacity .45s ease, transform .45s ease; }
    .cfn[data-step="4"] .cfn-docs { opacity: 1; transform: none; }
    .cfn-docs small { color: #8b949e; font: 500 17px var(--sans); }
    .cfn .ck-measured { position: absolute; left: 110px; top: 944px; }
    .cfn.rm * { transition: none !important; }
    body.light .cfn { color: #1f2328; }
    body.light .cfn-col { background: rgba(255, 255, 255, .9); border-color: #d0d7de; }
    body.light .cfn-col.now { border-color: #0969da; box-shadow: 0 0 0 1px #0969da55, 0 18px 50px #0001; }
    body.light .cfn-col h3, body.light .cfn-big.zero, body.light .cfn-docs { color: #0969da; }
    body.light .cfn-docs { border-color: #0969da; }
    body.light .cfn-row, body.light .cfn-card { border-top-color: #d8dee4; }
    body.light .cfn-row .w, body.light .cfn-card .k, body.light .cfn-big { color: #1f2328; }
    body.light .cfn-row .why, body.light .cfn-card .why, body.light .cfn .lab, body.light .cfn .rule { color: #424a53; }
    body.light .cfn-col .sub, body.light .cfn-docs small { color: #59636e; }
    body.light .cfn-st { color: #bc4c00; border-color: #bc4c00; }
  `,
  build: ({ h, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const GH = "https://github.com/githubnext/gh-cao";

    // Evidence: the same excerpts the band's worker slides show, re-noted for the handover.
    const evCode = {
      kind: "issue", title: "#21475 SelfCare Code Quality fails at Validate dashboard baseline", href: `${GH}/issues/21475`, first: 1,
      lines: ["SelfCare / Code Quality (`self-care-code-improvement`) failed 4 times in about 2.25 hours on 2026-11-24. The `agent` job fails at the step `Validate dashboard baseline`. Full context is in #aw_report.", "", "**Action:** Assign this issue to Copilot to diagnose and fix the baseline step. Acceptance: two consecutive dispatches of the workflow pass `Validate dashboard baseline`."],
      outcome: "Closed as not planned · 2026-12-08",
      note: "The baseline E2E step runs before the agent and needs PostgreSQL and WebKit, which the job does not provision; 29 of 30 sampled failures stop there. 1,704 runs, 0 PRs in 2026-11-11..12-11.",
    };
    const evView = {
      kind: "issue", title: "#21533 SelfCare View Reuse fails at Install dashboard dependencies", href: `${GH}/issues/21533`, first: 5, mark: [5],
      lines: ["**Problem:** `SelfCare / View Reuse` (`self-care-dashboard-language-refactor`) has no successful run in the last 24 hours (35 failed, 35 cancelled). The `agent` job fails at `Install dashboard dependencies` (`.github/workflows/self-care-dashboard-language-refactor.md`, line 121), so the agent does not start. Source issue `#21500` reports `agent_startup_failure` with `Agent execution state: not_started`."],
      outcome: "Diagnosis not confirmed",
      note: "Measured step metadata shows 1,685 of 1,704 runs stopping at the pre-agent baseline check, not the install step this issue names; the root cause is still unknown.",
    };
    const evCli = {
      kind: "issue", title: "#22464 [aw] SelfCare / CLI Consistency: is missing required tools", href: `${GH}/issues/22464`, first: 1,
      lines: ["### What happened", "", "**SelfCare / CLI Consistency** is missing required tools."],
      outcome: "Open",
      note: "Agent-declared blockers across the window, in order: golangci-lint missing (12 reports), gh-aw compiler install denied (10), and on Dec 11 a finished 4-file patch rejected by the allowed-files check (run 48739679998). 145 of 1,705 runs succeeded; 0 PRs.",
    };
    const evPerf = {
      kind: "issue", title: "#22033 [aw] SelfCare / Dashboard Performance: reported incomplete result", href: `${GH}/issues/22033`, first: 1,
      lines: ["### What happened", "", "**SelfCare / Dashboard Performance** reported incomplete result."],
      outcome: "Closed",
      note: "Reported reason (agent-declared): the Lighthouse baseline was incomplete, 18 of 24 scenarios. 21 of 33 failure reports give a reason; 13 are this baseline. 1,113 of 1,706 runs were cancelled; 0 PRs.",
    };
    const evDisc = {
      kind: "yaml", title: "self-care-agent-discoverability.md · tools since Dec 8 (#22320)", file: ".github/workflows/self-care-agent-discoverability.md",
      href: `${GH}/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-agent-discoverability.md?plain=1#L92-L95`, first: 92, mark: [93, 94],
      lines: ["tools:", "  github:", "    mode: gh-proxy", "  bash: [\"cat\", \"curl\", \"grep\", \"node\", \"npm\"]"],
      note: "Until #22320 (Dec 8) the agent had only the repos and actions toolsets, so 17 of 27 runs ended incomplete: it could not search issues to deduplicate. Its 5 issues all closed or expired; 0 PRs, because fixes are limited to four site files.",
    };
    const evSpacing = {
      kind: "pull", title: "#22036 [self-care:accessibility-checker] Keep landing page text visible under WCAG 1.4.12 text spacing", href: `${GH}/pull/22036`, first: 1, mark: [3],
      lines: ["Under the WCAG 1.4.12 text spacing override, the landing page clipped copy and links in the hero, the product story sections, and the `Start slideshow` presentation. The 16:9 layout was pinned with `aspect-ratio` on clipped containers, so text that grew with the extra spacing was cut off.",
        "", "This change keeps 16:9 as a minimum height derived from the landing container width. Boxes keep their layout when content fits and grow when it does not. With the override applied, no text is clipped on the landing page or in the slideshow. The default layout is unchanged except the hero, which is about 18 to 27 px taller at 1200 to 1920 px widths to fit content that previously spilled into its padding."],
      outcome: "Closed unmerged · 2026-12-02 · no comment",
      note: "The third attempt: #21128 (Nov 17) and #21604 (Nov 27) proposed the same taller hero and were also closed without a comment. Whether to accept the taller hero is a design decision.",
    };
    const evBuild = {
      kind: "issue", title: "#22341 [self-care:docs-build-time-investigator] Move the dashboard capture gate out of the Documentation Pages build job", href: `${GH}/issues/22341`, first: 1,
      lines: ["Moving the populated-dashboard capture gate out of the `build` job into a parallel job would cut the median Documentation Pages run from about 680 s to about 440 s (about 34%), and publication would still wait for that gate. Since `0af9724` (#22213, 2026-12-04), three Playwright gates run inside `build`; together they total a median of 579 s of the 662 s median build job."],
      outcome: "Open · no comments · not adopted",
      note: "A projection, not a measurement: it trades about 13% more billed time for the shorter wall time. The earlier proposal #20815 was closed as not planned. docs.yml shows neither change.",
    };
    const evSurvive = {
      kind: "markdown", title: "specs/value.md · attributed contribution needs the effect to survive", file: "specs/value.md",
      href: `${GH}/blob/${SHA}/specs/value.md?plain=1#L131-L133`, first: 131,
      lines: ["3. **Attributed contribution** means the frozen operational-value function was", "   evaluated around the adoption event and the adopted effect survived the", "   complete post-adoption measurement window."],
      note: "A merge is adoption, not yet value. The deck did not scan the 177 merged self-care PRs for reverts or removal.",
    };
    const evRevert = {
      kind: "markdown", title: "specs/value.md · a reverted merge counts as rejection", file: "specs/value.md",
      href: `${GH}/blob/${SHA}/specs/value.md?plain=1#L157`, first: 157,
      lines: ["| Created pull request | Merge by a human (`accepted-human`, including human-enabled auto-merge or approval followed by merge) or by a bot/App such as a merge queue (`accepted-automation`) | Closed without merge; reverted accepted change; forced head rewrite that removes the delivered change. Bot closure without merge is workflow lifecycle. | `merged_at` or the authoritative decision event |"],
    };

    const row = (w, stamp, inc, why, ev) => h("div", { class: "cfn-row" },
      h("div", { class: "w" }, w, h("span", { class: `cfn-st${inc ? " inc" : ""}` }, stamp)),
      h("div", { class: "why" }, why),
      h("div", { class: "ev" }, evidenceButton(ev)));
    const card = (k, why, ev) => h("div", { class: "cfn-card" },
      h("div", { class: "k" }, k), h("p", { class: "why" }, why), evidenceButton(ev));

    const cols = [
      h("div", { class: "cfn-col" },
        h("h3", {}, "1 · UNBLOCK"),
        h("p", { class: "sub" }, "5 of 22 workers, 0 merged PRs"),
        row("code-improvement", "✗ BEFORE AGENT", false, "Baseline E2E needs PostgreSQL + WebKit", evCode),
        row("dashboard-language-refactor", "✗ BEFORE AGENT", false, "1,685 of 1,704 runs stop at baseline", evView),
        row("cli-consistency", "✗ INCOMPLETE", true, "No Go lint; patch rejected by allowed-files", evCli),
        row("dashboard-performance", "✗ INCOMPLETE", true, "Lighthouse baseline: 18 of 24 scenarios", evPerf),
        row("agent-discoverability", "✗ INCOMPLETE", true, "No issue search until Dec 8", evDisc)),
      h("div", { class: "cfn-col" },
        h("h3", {}, "2 · DECIDE"),
        h("p", { class: "sub" }, "Calls only people can make"),
        card("Hero +18–27 px for WCAG 1.4.12?", "3 PRs closed with no comment", evSpacing),
        card("Docs build 680 → 440 s?", "#22341 open, unanswered (projected)", evBuild)),
      h("div", { class: "cfn-col" },
        h("h3", {}, "3 · MEASURE"),
        h("p", { class: "sub" }, "Merged is adoption, not value"),
        h("div", { class: "cfn-big" }, "177"),
        h("p", { class: "lab" }, "self-care PRs merged, Nov 11 → Dec 11"),
        h("div", { class: "cfn-big zero" }, "0"),
        h("div", { class: "rule" }, "checked for reverts. Value needs the merge to survive.",
          h("div", { class: "evs" }, evidenceButton(evSurvive), evidenceButton(evRevert)))),
    ];

    const el = h("section", { class: "slide cfn", "data-step": "0" },
      h("header", {},
        kicker("Finale · Self-care · next shift"),
        h("h2", {}, "Unblock five workers, then measure what stays merged")),
      h("div", { class: "cfn-board", role: "group",
        "aria-label": "Handover board in three columns. Unblock: five of 22 self-care workers produced no merged PR; two stop before the agent at the dashboard baseline check and three report incomplete for missing tools or an incomplete baseline. Decide: whether to accept an 18 to 27 pixel taller hero for WCAG 1.4.12 after three closed PRs, and whether to adopt the projected 680 to 440 second docs build. Measure: 177 self-care PRs merged from November 11 to December 11, 0 checked for reverts, and value requires a merge to survive." }, ...cols),
      measured({ window: "2026-11-11..2026-12-11", snapshot: "2026-12-11", values: [["stalled workers", "5 of 22"], ["self-care merges", "177"], ["checked for reverts", "0"]] }),
      h("a", { class: "cfn-docs", href: "https://githubnext.github.io/gh-cao/", target: "_blank", rel: "noopener" },
        "githubnext.github.io/gh-cao", h("small", {}, "docs →")));

    const TOTAL = 4;
    let step = 0;
    const show = k => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.dataset.step = String(step);
      const active = Math.min(step, 2);
      cols.forEach((c, i) => { c.classList.toggle("on", i <= active); c.classList.toggle("now", i === active && step < 4); });
    };
    const STEPS = [
      "Unblock: five of the 22 self-care workers merged nothing in the window. Two stop before the agent at the dashboard baseline check; three reach the agent and report incomplete.",
      "Decide: two calls only people can make. Accept an 18 to 27 px taller hero for WCAG 1.4.12 after three silent closures, and answer the projected 680 to 440 second docs-build change.",
      "Measure: 177 self-care PRs merged in the window. Merging is adoption, not yet value.",
      "Peak: 0 of them were checked for reverts. The value spec counts a merge only if the change survives, and a reverted merge as a rejection.",
      "Handover: the board is the next shift's plan; the docs carry the rest.",
    ];
    return {
      group: "finale",
      el,
      notes: `What: The handover board for the next self-care shift: unblock five workers, make two decisions, then measure whether merged work stays merged.\nWhy: Most failure is upstream of the agent or in its tools, not in the model. The two decisions have waited on people, not workers. And 177 merges only become value if they survive the window.\nWhen: Use this board to prioritize the next shift. 0 of 177 merged PRs were checked for reverts.\nRelease: The docs at githubnext.github.io/gh-cao carry the setup and the value model.\nMeasured: 2026-11-11..2026-12-11, snapshot 2026-12-11. 22 self-care workers, 20,808 worker runs; runs are not work. Five workers merged 0 PRs. Stop points from step metadata and agent-declared incomplete reports (see each worker slide). Two PR populations: 177 of 526 repo-wide merges in the window were self-care (34%, median 3.0 h to merge); of 223 self-care PRs created, 175 merged, 44 closed, 4 open (median 2.9 h). The 680→440 s build time is the worker's projection, not a measurement. No revert scan was run. This is a plan, not results.`,
      reading: {
        summary: "Next for self-care, as of 2026-12-11: five of 22 workers merged nothing, two stopped before the agent at the dashboard baseline check and three reported incomplete for missing tools or an incomplete baseline. Two decisions wait on people: a taller hero to meet WCAG 1.4.12 after three silently closed PRs, and a projected 680 to 440 second docs build. 177 self-care PRs merged from 2026-11-11 to 2026-12-11, and none has been checked for reverts, which the value spec requires before a merge counts as value.",
        blocks: [
          { type: "table", caption: "Unblock: self-care workers with no merged PR, 2026-11-11..2026-12-11", columns: ["Worker", "Where it stops", "Measured blocker", "Evidence"],
            rows: [
              ["code-improvement", "before the agent", "baseline E2E needs PostgreSQL and WebKit (29 of 30 sampled failures)", "#21475"],
              ["dashboard-language-refactor", "before the agent", "1,685 of 1,704 runs stop at the baseline check; cause unknown", "#21533"],
              ["cli-consistency", "agent reports incomplete", "golangci-lint missing, compiler install denied, patch rejected by allowed-files", "#22464"],
              ["dashboard-performance", "agent reports incomplete", "Lighthouse baseline 18 of 24 scenarios; 1,113 of 1,706 runs cancelled", "#22033"],
              ["agent-discoverability", "agent reports incomplete", "could not search issues until #22320 on Dec 8 (17 of 27 runs)", "#22320"],
            ] },
          { type: "table", caption: "Decide", columns: ["Decision", "Status"],
            rows: [["Accept an 18 to 27 px taller hero for WCAG 1.4.12 text spacing", "#21128, #21604, #22036 closed without comment"],
              ["Move the dashboard capture gate out of the docs build job (projected 680 to 440 s, +13% billed)", "#22341 open, no comments"]] },
          { type: "text", text: "Measure: 177 self-care PRs merged in the window (34% of 526 repo-wide merges). 0 were checked for reverts. specs/value.md counts an adopted change only if it survives the post-adoption window, and treats a reverted merge as a rejection." },
          { type: "text", text: "Limits: a plan, not results. Incomplete reasons are agent-declared. The build-time figure is a projection. Runs are dispatches, not work. Docs: https://githubnext.github.io/gh-cao/" },
        ],
      },
      enter: dir => { el.classList.toggle("rm", D().reducedMotion()); show(dir < 0 ? TOTAL : 0); },
      leave: () => {},
      still: () => show(TOTAL),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
