// dashboard-language-refactor: two lanes. Left, the view-reuse worker's 57 PRs (Sep 4 – Oct 15). Right, this month's
// 1,704 runs and the pre-agent step where each stopped; an investigator's "fails at install" verdict is struck out by
// the step metadata of every run. Snapshot 2026-12-11; refresh plan in ../refresh/dashboard-language-refactor.md.
window.CracktroDeck.slide({
  id: "dashboard-language-refactor",
  css: `
    .dlr { color: #f0f6fc; }
    .dlr header { position: absolute; top: 64px; left: 110px; width: 1700px; }
    .dlr h2 { margin: 12px 0 16px; max-width: 1560px; font: 750 56px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; }
    .dlr > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .dlr-lab { fill: #c9d1d9; font: 550 20px var(--mono); letter-spacing: .04em; }
    .dlr-cap { fill: #8b949e; font: 500 19px var(--mono); }
    .dlr-big { fill: #f0f6fc; font: 700 26px var(--sans); }
    .dlr-rule { stroke: #30363d; stroke-width: 1.5; }
    .dlr-dot { fill: #79c0ff; stroke: #0d1117; stroke-width: 1.5; opacity: 0; transition: opacity .35s; }
    .dlr-dot.c { fill: none; stroke: #8b949e; stroke-width: 2; }
    .dlr-left.on .dlr-dot { opacity: 1; }
    .dlr.rm .dlr-dot, .dlr.rm .dlr-right, .dlr.rm .dlr-card, .dlr.rm .dlr-n { transition: none !important; }
    .dlr-left { transition: opacity .45s; }
    .dlr:not([data-step="0"]) .dlr-left { opacity: .55; }
    .dlr-right { opacity: 0; transition: opacity .5s; }
    .dlr:not([data-step="0"]) .dlr-right { opacity: 1; }
    .dlr-box rect { fill: #161b22; stroke: #30363d; stroke-width: 2; transition: stroke .45s, fill .45s; }
    .dlr-box text { fill: #c9d1d9; font: 600 19px var(--mono); }
    .dlr-box.agent rect { stroke-dasharray: 6 6; fill: none; }
    .dlr-box.agent text { fill: #6e7681; }
    .dlr-arrow { stroke: #484f58; stroke-width: 2; }
    .dlr-head { fill: #484f58; }
    .dlr[data-step="2"] .dlr-box.install rect { stroke: #e3b341; fill: #e3b3411f; }
    .dlr[data-step="3"] .dlr-box.base rect, .dlr[data-step="4"] .dlr-box.base rect { stroke: #79c0ff; fill: #58a6ff2e; stroke-width: 3; }
    .dlr[data-step="3"] .dlr-box.base text, .dlr[data-step="4"] .dlr-box.base text { fill: #f0f6fc; }
    .dlr-n { opacity: 0; transition: opacity .45s; }
    .dlr-n text { fill: #8b949e; font: 700 40px var(--sans); }
    .dlr-n text.hot { fill: #79c0ff; font-size: 52px; }
    .dlr-n text.sub { fill: #8b949e; font: 500 18px var(--mono); }
    .dlr[data-step="3"] .dlr-n, .dlr[data-step="4"] .dlr-n { opacity: 1; }
    .dlr-wire { fill: none; stroke-width: 2; stroke-dasharray: 6 6; opacity: 0; transition: opacity .45s; }
    .dlr-wire.claim { stroke: #e3b341; }
    .dlr-wire.fix { stroke: #79c0ff; }
    .dlr:is([data-step="2"], [data-step="3"], [data-step="4"]) .dlr-wire.claim { opacity: 1; }
    .dlr:is([data-step="3"], [data-step="4"]) .dlr-wire.claim { opacity: .35; }
    .dlr:is([data-step="3"], [data-step="4"]) .dlr-wire.fix { opacity: 1; }
    .dlr-card { position: absolute; top: 676px; padding: 14px 18px 14px; border-radius: 12px; background: #0d1117f2;
      color: #c9d1d9; font: 450 19px/1.3 var(--sans); opacity: 0; visibility: hidden; transform: translateY(12px);
      transition: opacity .45s, transform .45s, visibility .45s; }
    .dlr-card h3 { margin: 0 0 6px; color: #f0f6fc; font: 700 21px/1.2 var(--sans); }
    .dlr-card p { margin: 0 0 10px; }
    .dlr-card .dlr-btns { display: flex; flex-wrap: wrap; gap: 8px 12px; align-items: center; }
    .dlr-claim { left: 860px; width: 520px; border: 1.5px solid #e3b341; }
    .dlr-claim q { display: block; margin: 0 0 8px; color: #f0f6fc; font: 600 21px/1.3 var(--sans); }
    .dlr-claim q s { text-decoration: none; background: linear-gradient(#ff7b72, #ff7b72) 0 55% / 0 3px no-repeat; transition: background-size .6s .2s; }
    .dlr:is([data-step="3"], [data-step="4"]) .dlr-claim q s { background-size: 100% 3px; }
    .dlr-fix { left: 1420px; width: 390px; border: 1.5px solid #58a6ff; }
    .dlr-fix b { color: #79c0ff; }
    .dlr:is([data-step="2"], [data-step="3"], [data-step="4"]) .dlr-claim,
    .dlr:is([data-step="3"], [data-step="4"]) .dlr-fix { opacity: 1; visibility: visible; transform: none; }
    .dlr-foot { position: absolute; left: 110px; right: 110px; top: 922px; margin: 0; color: #f0f6fc;
      font: 600 29px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .dlr-foot b { color: #79c0ff; }
    .dlr-foot span { display: block; margin-top: 6px; color: #8b949e; font: 500 19px/1.35 var(--mono); }
    .dlr[data-step="4"] .dlr-foot { opacity: 1; transform: none; }
    body.light .dlr { color: #1f2328; }
    body.light .dlr .ck-kicker { color: #0969da; }
    body.light .dlr-lab { fill: #424a53; }
    body.light .dlr-cap, body.light .dlr-n text, body.light .dlr-n text.sub { fill: #59636e; }
    body.light .dlr-big { fill: #1f2328; }
    body.light .dlr-rule { stroke: #d0d7de; }
    body.light .dlr-dot { fill: #0969da; stroke: #ffffff; }
    body.light .dlr-dot.c { fill: none; stroke: #8c959f; }
    body.light .dlr-box rect { fill: #f6f8fa; stroke: #d0d7de; }
    body.light .dlr-box text { fill: #424a53; }
    body.light .dlr-box.agent rect { fill: none; }
    body.light .dlr-box.agent text { fill: #8c959f; }
    body.light .dlr-arrow { stroke: #8c959f; }
    body.light .dlr-head { fill: #8c959f; }
    body.light .dlr[data-step="2"] .dlr-box.install rect { stroke: #9a6700; fill: #fff8c5; }
    body.light .dlr[data-step="3"] .dlr-box.base rect, body.light .dlr[data-step="4"] .dlr-box.base rect { stroke: #0969da; fill: #ddf4ff; }
    body.light .dlr[data-step="3"] .dlr-box.base text, body.light .dlr[data-step="4"] .dlr-box.base text { fill: #1f2328; }
    body.light .dlr-n text.hot { fill: #0969da; }
    body.light .dlr-wire.claim { stroke: #9a6700; }
    body.light .dlr-wire.fix { stroke: #0969da; }
    body.light .dlr-card { background: #fffffff5; color: #424a53; }
    body.light .dlr-card h3, body.light .dlr-claim q { color: #1f2328; }
    body.light .dlr-claim { border-color: #9a6700; }
    body.light .dlr-claim q s { background-image: linear-gradient(#cf222e, #cf222e); }
    body.light .dlr-fix { border-color: #0969da; }
    body.light .dlr-fix b { color: #0969da; }
    body.light .dlr-foot { color: #1f2328; }
    body.light .dlr-foot b { color: #0969da; }
    body.light .dlr-foot span { color: #59636e; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    // All PRs labelled self-care:dashboard-language-refactor, in creation order: [number, m merged · c closed, MM-DD opened].
    const PRS = [[1485,"m","09-04"],[1545,"m","09-04"],[1579,"m","09-04"],[1597,"m","09-04"],[1604,"m","09-04"],
      [1649,"m","09-04"],[1663,"m","09-04"],[1754,"m","09-04"],[1852,"m","09-04"],[1940,"m","09-04"],[2136,"c","09-05"],
      [2273,"m","09-05"],[2459,"m","09-05"],[2535,"m","09-05"],[2547,"m","09-05"],[2581,"c","09-05"],[2710,"m","09-05"],
      [2719,"m","09-05"],[2754,"m","09-05"],[2821,"m","09-05"],[2912,"m","09-05"],[2998,"m","09-06"],[3002,"m","09-06"],
      [3126,"m","09-06"],[3199,"m","09-06"],[3222,"c","09-06"],[3648,"m","09-06"],[3711,"m","09-06"],[3804,"c","09-06"],
      [3829,"m","09-06"],[3921,"m","09-06"],[3953,"m","09-06"],[4010,"m","09-06"],[4111,"m","09-07"],[4125,"c","09-07"],
      [4179,"c","09-07"],[4340,"c","09-07"],[4414,"c","09-07"],[4777,"c","09-07"],[4903,"c","09-07"],[5016,"m","09-07"],
      [5658,"c","09-08"],[5915,"c","09-08"],[5997,"m","09-08"],[6068,"c","09-08"],[6098,"c","09-08"],[6293,"c","09-08"],
      [6361,"c","09-08"],[6565,"c","09-08"],[7160,"c","09-09"],[14641,"m","09-29"],[14650,"m","09-29"],[14937,"m","09-29"],
      [15187,"m","09-30"],[15764,"c","10-02"],[16020,"m","10-03"],[18108,"c","10-15"]];
    const merged = PRS.filter(p => p[1] === "m").length;
    const burst = PRS.filter(p => p[2] < "09-10").length;
    // Runs of self-care-dashboard-language-refactor.lock.yml created 2026-11-11 → 2026-12-11T18:50Z, classified by the
    // first agent-job step that failed or was cancelled (Actions jobs API, every run).
    const RUNS = 1704;
    const PIPE = [
      { cls: "install", name: ["Install", "dashboard deps"], n: 4 },
      { cls: "cache", name: ["Cache", "browsers"], n: 0 },
      { cls: "chrome", name: ["Install", "Chromium"], n: 10 },
      { cls: "base", name: ["Validate", "baseline"], n: 1685 },
      { cls: "agent", name: ["Copilot", "agent"], n: 0 },
    ];
    const before = RUNS - PIPE.reduce((a, p) => a + p.n, 0);
    const fmt = n => n.toLocaleString("en-US");

    const claimEv = { evidence: {
      kind: "issue",
      title: "#21533 SelfCare View Reuse fails at Install dashboard dependencies",
      href: "https://github.com/githubnext/gh-cao/issues/21533",
      file: "Issue #21533 body (opened by the AW failures investigator)",
      first: 5,
      mark: [5, 13],
      lines: [
        "**Problem:** `SelfCare / View Reuse` (`self-care-dashboard-language-refactor`) has no successful run in the last 24 hours (35 failed, 35 cancelled). The `agent` job fails at `Install dashboard dependencies` (`.github/workflows/self-care-dashboard-language-refactor.md`, line 121), so the agent does not start. Source issue `#21500` reports `agent_startup_failure` with `Agent execution state: not_started`.",
        "",
        "**Affected runs:**",
        "",
        "- [https://github.com/githubnext/gh-cao/actions/runs/45617505026](https://github.com/githubnext/gh-cao/actions/runs/45617505026)",
        "- [https://github.com/githubnext/gh-cao/actions/runs/45645839793](https://github.com/githubnext/gh-cao/actions/runs/45645839793)",
        "- [https://github.com/githubnext/gh-cao/actions/runs/45668752105](https://github.com/githubnext/gh-cao/actions/runs/45668752105)",
        "",
        "**Evidence:** Job and step metadata only. Job logs are blocked by the integrity policy, so the install error text is not verified. Probable cause: the dependency install cannot complete on the runner.",
      ],
      note: "Opened 2026-11-25 · closed as not planned 2026-12-09 · cites 3 runs: 2 failed at Validate dashboard baseline, 1 at install. The verdict named one step for every run, from three runs whose logs it could not read.",
    } }.evidence;
    const stepsEv = { evidence: {
      kind: "markdown",
      title: "self-care-dashboard-language-refactor.md · pre-agent steps",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-language-refactor.md?plain=1#L121-L140",
      file: ".github/workflows/self-care-dashboard-language-refactor.md",
      first: 121,
      mark: [133, 140],
      lines: [
        "  - name: Install dashboard dependencies",
        "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}",
        "    run: npm ci --prefix dashboard/site --ignore-scripts",
        "  - name: Cache Playwright browsers",
        "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}",
        "    uses: actions/cache@55cc8345863c7cc4c66a329aec7e433d2d1c52a9 # v6.1.0",
        "    with:",
        "      path: ~/.cache/ms-playwright",
        "      key: ${{ runner.os }}-${{ runner.arch }}-playwright-${{ hashFiles('dashboard/site/package-lock.json') }}-chromium-webkit",
        "  - name: Install Chromium and WebKit",
        "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}",
        "    run: npm exec --prefix dashboard/site -- playwright install --with-deps chromium webkit",
        "  - name: Validate dashboard baseline",
        "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}",
        "    run: |",
        "      npm --prefix dashboard/site run typecheck",
        "      npm --prefix dashboard/site run lint",
        "      npm --prefix dashboard/site test",
        "      npm --prefix dashboard/site run validate:corpus",
        "      npm --prefix dashboard/site run test:e2e",
      ],
      note: "Four steps run before the agent. The fourth runs the whole dashboard test suite; if any command fails, the agent never starts.",
    } }.evidence;
    const runEv = {
      kind: "run",
      title: "Run 45645839793 · one of the investigator's cited runs",
      href: "https://github.com/githubnext/gh-cao/actions/runs/45645839793",
      file: "Actions jobs API · agent job steps",
      first: 1,
      mark: [3, 3],
      lines: [
        "Install dashboard dependencies   success",
        "Install Chromium and WebKit      success",
        "Validate dashboard baseline      failure",
        "Execute GitHub Copilot CLI       skipped",
      ],
      note: "Cited by #21533 as an install failure; its install step passed. Step conclusions from the jobs API; the job logs were not read.",
    };
    const lastPrEv = { evidence: {
      kind: "pull",
      title: "#16020 Remove overview-only branch from view-mode selection",
      href: "https://github.com/githubnext/gh-cao/pull/16020",
      file: "Pull request #16020 body",
      first: 1,
      mark: [1, 1],
      lines: [
        "`presenter.js` hardcoded `page.id === 'overview'` in two places to suppress view-mode selection, even though the existing declarative `availableViewModes`/`defaultViewMode` helpers already derive the identical `[]`/`undefined` result from each view's `mark` via `contentViewsForModeSelection`, which excludes any `mark: 'element'` view. Overview's three views (`overview-header`, `overview-floor`, `overview-campaigns`) are all `mark: \"element\"`, so the general path already computed the same result before this change. This refactor removes both page-identity branches so any current or future page composed entirely of `element`-mark views gets the same chrome omission through the general path, with no reference to a built-in page id or name. Rendered behavior for Overview and every other page is unchanged.",
      ],
      note: "Merged 2026-10-03 · 2 files, +32 −2 · the worker's last merged PR. What the worker did when it reached the agent: replace a hard-coded page check with an existing declarative rule.",
    } }.evidence;

    // Left lane: unit chart, ten per row; the Sep 4–9 burst fills five rows, the rest sit on a sixth row.
    const GX = 150, GY = 440, GAP = 40, R = 13;
    const dotXY = i => i < burst ? [GX + (i % 10) * GAP, GY + Math.floor(i / 10) * GAP]
      : [GX + (i - burst) * GAP, GY + 5 * GAP + 28];
    const dots = PRS.map(([n, k, d], i) => {
      const [x, y] = dotXY(i);
      return s("circle", { class: `dlr-dot ${k}`, cx: x, cy: y, r: R, style: `transition-delay:${(i * 18)}ms` },
        s("title", {}, `#${n} opened ${d}: ${k === "m" ? "merged" : "closed unmerged"}`));
    });

    const BX = 860, BW = 172, BG = 22, BY = 470, BH = 92;
    const bx = i => BX + i * (BW + BG);
    const boxes = PIPE.map((p, i) => s("g", { class: `dlr-box ${p.cls}` },
      s("rect", { x: bx(i), y: BY, width: BW, height: BH, rx: 10 }),
      s("text", { x: bx(i) + BW / 2, y: BY + 38, "text-anchor": "middle" }, p.name[0]),
      s("text", { x: bx(i) + BW / 2, y: BY + 66, "text-anchor": "middle" }, p.name[1])));
    const arrows = PIPE.slice(1).map((_, i) => {
      const x1 = bx(i) + BW + 3, x2 = bx(i + 1) - 4, y = BY + BH / 2;
      return s("g", {}, s("line", { class: "dlr-arrow", x1, x2: x2 - 8, y1: y, y2: y }),
        s("path", { class: "dlr-head", d: `M ${x2} ${y} l -10 -6 v 12 z` }));
    });
    const counts = PIPE.map((p, i) => s("text", { class: p.cls === "base" ? "hot" : "", x: bx(i) + BW / 2, y: BY + BH + 58,
      "text-anchor": "middle" }, p.cls === "agent" ? "0 starts" : fmt(p.n)));

    const el = h("section", { class: "slide dlr", "data-step": "0" },
      h("header", {},
        kicker("Dashboard code health · view-reuse worker"),
        h("h2", {}, "An investigator blamed the install step; 1,685 of 1,704 view-reuse runs stop at the baseline check"),
        measured({ window: "runs 11-11 → 12-11", snapshot: "2026-12-11",
          values: [["PRs merged, all time", `${merged}/${PRS.length}`], ["window PRs", 0], ["runs", fmt(RUNS)]] })),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `Left: ${PRS.length} view-reuse pull requests from September 4 to October 15, ${merged} merged. Right: ${fmt(RUNS)} runs from November 11 to December 11 with no pull requests; an investigator said runs fail at Install dashboard dependencies, but step metadata shows 4 stopped there and 1,685 at Validate dashboard baseline, so the agent never started.` },
        s("g", { class: "dlr-left" },
          s("text", { class: "dlr-lab", x: GX - R, y: 392 }, `SEP 4 → OCT 15 · ${PRS.length} PRS · ONE DOT EACH`),
          s("text", { class: "dlr-cap", x: GX + 10 * GAP, y: GY + 2 * GAP + 7 }, `Sep 4–9 · ${burst}`),
          s("text", { class: "dlr-cap", x: GX + 10 * GAP, y: GY + 5 * GAP + 35 }, `Sep 29–Oct 15 · ${PRS.length - burst}`),
          ...dots,
          s("circle", { class: "dlr-dot", cx: GX, cy: 740, r: R }), s("text", { class: "dlr-cap", x: GX + 24, y: 747 }, `merged · ${merged}`),
          s("circle", { class: "dlr-dot c", cx: GX + 220, cy: 740, r: R }), s("text", { class: "dlr-cap", x: GX + 244, y: 747 }, `closed · ${PRS.length - merged}`),
          s("text", { class: "dlr-big", x: GX - R, y: 806 }, "Last merge Oct 3 · last PR Oct 15")),
        s("line", { class: "dlr-rule", x1: 800, x2: 800, y1: 370, y2: 880 }),
        s("g", { class: "dlr-right" },
          s("text", { class: "dlr-lab", x: BX, y: 392 }, `NOV 11 → DEC 11 · ${fmt(RUNS)} RUNS · 0 PRS`),
          s("text", { class: "dlr-cap", x: BX, y: 428 }, "Steps every run must pass before the agent starts"),
          ...arrows, ...boxes,
          s("g", { class: "dlr-n" }, ...counts,
            s("text", { class: "sub", x: BX, y: BY + BH + 92 }, `runs stopped at each step · ${before} more stopped before install`)),
          s("path", { class: "dlr-wire claim", d: `M ${bx(0) + BW / 2} ${BY + BH + 4} L ${bx(0) + BW / 2} 672` }),
          s("path", { class: "dlr-wire fix", d: `M ${bx(3) + BW / 2} ${BY + BH + 100} L ${bx(3) + BW / 2} 672` }))),
      h("div", { class: "dlr-card dlr-claim" },
        h("h3", {}, "Failure investigator · issue #21533, Nov 25"),
        h("q", {}, h("s", {}, "The agent job fails at Install dashboard dependencies.")),
        h("p", {}, "From 3 runs. Logs were blocked, so “the install error text is not verified.”"),
        h("div", { class: "dlr-btns" }, evidenceButton(claimEv))),
      h("div", { class: "dlr-card dlr-fix" },
        h("h3", {}, "Step metadata for all 1,704 runs"),
        h("p", {}, h("b", {}, "1,685"), " stop at Validate dashboard baseline; ", h("b", {}, "4"), " at install. Two of the three cited runs passed install."),
        h("div", { class: "dlr-btns" }, evidenceButton(runEv), evidenceButton(stepsEv))),
      h("p", { class: "dlr-foot" },
        "The fix it asked for targeted the wrong step. ", h("b", {}, "Check where every run stops"), " before naming the cause.",
        h("span", {}, "Limits: step conclusions only, logs not read; why the baseline fails is unknown · no runs Dec 4–8 (credential outage) · runs are not work. ",
          evidenceButton(lastPrEv))));

    const TOTAL = 4;
    let step = 0;
    const left = el.querySelector(".dlr-left");
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.classList.toggle("rm", !!instant || D().reducedMotion());
      el.dataset.step = String(step);
      left.classList.add("on");
    };
    const STEPS = [
      `Before: ${PRS.length} view-reuse pull requests fill in, one dot each. ${burst} came in a Sep 4–9 burst; ${merged} merged in all. The last merge was Oct 3, the last PR Oct 15.`,
      `This month: ${fmt(RUNS)} runs and 0 pull requests. Four pre-agent steps stand between each run and the Copilot agent; none of these runs reached it.`,
      "On Nov 25 the failure investigator filed #21533: the agent job fails at Install dashboard dependencies. It cited 3 runs and could not read their logs.",
      `Step metadata for every run strikes that out: ${PIPE[3].n.toLocaleString("en-US")} stopped at Validate dashboard baseline and only 4 at install. Two of the three cited runs passed install.`,
      "Lesson: check where every run stops before naming a cause. Limits: logs were not read, so why the baseline check fails is still unknown; no runs Dec 4–8; runs are not work.",
    ];
    return {
      id: "dashboard-language-refactor",
      group: "dashboard",
      el,
      notes: `What: Left, the view-reuse worker's ${PRS.length} pull requests since it started; ${merged} merged, the last on Oct 3. Right, this month's ${fmt(RUNS)} runs and the pre-agent step where each one stopped. An automated investigator said install; the step data says the baseline check.\nWhy: The investigator saw three runs and no logs, and generalized. Counting the failing step across every run took one API call per run and reversed the verdict: 1,685 stopped at Validate dashboard baseline, 4 at install.\nWhen: Use this before acting on a failure report: verify the step across the whole window, not a sample, and treat "logs not verified" as a reason to count, not to guess.\nMeasured: PRs labelled self-care:dashboard-language-refactor (all time); runs of self-care-dashboard-language-refactor.lock.yml created 2026-11-11 to 2026-12-11 18:50Z, first failed or cancelled agent-job step from the Actions jobs API; snapshot 2026-12-11. Logs were not read.`,
      reading: {
        summary: `The view-reuse worker merged ${merged} of ${PRS.length} pull requests, the last on 2026-10-03. From 2026-11-11 to 2026-12-11 it opened none: an investigator blamed the install step, but of ${fmt(RUNS)} runs, 1,685 stopped at Validate dashboard baseline and 4 at install, so the agent never started.`,
        blocks: [
          { type: "table", caption: "View-reuse pull requests by outcome (all PRs labelled self-care:dashboard-language-refactor, snapshot 2026-12-11)",
            columns: ["Opened", "Pull requests", "Merged"],
            rows: [["2026-09-04 to 2026-09-09", burst, PRS.slice(0, burst).filter(p => p[1] === "m").length],
              ["2026-09-29 to 2026-10-15", PRS.length - burst, PRS.slice(burst).filter(p => p[1] === "m").length],
              ["2026-11-11 to 2026-12-11", 0, 0]] },
          { type: "table", caption: `Runs 2026-11-11 to 2026-12-11 by the agent-job step where they stopped (${fmt(RUNS)} runs)`,
            columns: ["Step", "Runs stopped there"],
            rows: [["Before install (checkout cancelled or job skipped)", before], ...PIPE.map(p => [p.name.join(" "), p.n])] },
          { type: "text", text: "Issue #21533 (2026-11-25, closed as not planned 2026-12-09) said the agent job fails at Install dashboard dependencies, citing 3 runs whose logs it could not read; 2 of those 3 failed at Validate dashboard baseline. Of the 1,685 baseline stops, 1,317 failed and 368 were cancelled. Logs were not read, so why the baseline check fails is unknown. No runs were created 2026-12-04 to 2026-12-08 during a credential outage. Runs are dispatches, not work." },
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
