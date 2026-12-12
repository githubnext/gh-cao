// dashboard-review: every issue the dashboard-review worker ever filed as one square, regrouped by three questions.
// Measured all-time to 2026-12-11 plus window 2026-11-11..2026-12-11; refresh plan in ../refresh/dashboard-review.md.
window.CracktroDeck.slide({
  id: "dashboard-review",
  css: `
    .dvr { color: #f0f6fc; }
    .dvr header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .dvr h2 { margin: 12px 0 14px; max-width: 26ch; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .dvr .ck-kicker { color: #56d4dd; }
    .dvr-chart { position: absolute; inset: 0; pointer-events: none; }
    .dvr-c { position: absolute; left: 0; top: 0; width: 22px; height: 22px; padding: 0; border: 0; border-radius: 4px;
      background: #56d4dd; cursor: pointer; pointer-events: auto;
      transition: transform .8s cubic-bezier(.2,.7,.2,1) var(--d, 0ms), opacity .5s, background-color .5s, box-shadow .3s; }
    .dvr-c:hover, .dvr-c.on { box-shadow: 0 0 0 3px #f0f6fc; }
    .dvr:not([data-step="0"]) .dvr-c.k-c, .dvr:not([data-step="0"]) .dvr-c.k-m, .dvr:not([data-step="0"]) .dvr-c.k-e { background: #f0f6fc; }
    .dvr[data-step="2"] .dvr-c.issue, .dvr[data-step="3"] .dvr-c.issue { opacity: .16; }
    .dvr-c.fail { background: transparent; box-shadow: inset 0 0 0 2px #b3f0ff; opacity: 0; pointer-events: none; }
    .dvr-c.fail.other { box-shadow: inset 0 0 0 2px #8b949e; }
    .dvr-c.fail:hover, .dvr-c.fail.on { box-shadow: inset 0 0 0 2px #b3f0ff, 0 0 0 3px #f0f6fc; }
    .dvr[data-step="2"] .dvr-c.fail, .dvr[data-step="3"] .dvr-c.fail { opacity: 1; pointer-events: auto; }
    .dvr-t { position: absolute; color: #c9d1d9; font: 500 18px/1.25 var(--mono); }
    .dvr-t b { color: #f0f6fc; font-weight: 750; }
    .dvr-t.ctr { text-align: center; transform: translateX(-50%); }
    .dvr-t.n { color: #b3f0ff; font: 750 22px var(--mono); }
    .dvr-q { position: absolute; left: 140px; top: 316px; color: #b3f0ff; font: 650 24px var(--mono); letter-spacing: .04em; }
    .dvr-note { position: absolute; color: #c9d1d9; font: 450 22px/1.35 var(--sans); max-width: 640px; }
    .dvr-note b { color: #f0f6fc; }
    .dvr-note code { color: #b3f0ff; font: 600 20px var(--mono); white-space: nowrap; }
    .dvr-ev { display: flex; align-items: center; gap: 14px; margin-top: 16px; font: 450 19px/1.3 var(--sans); color: #c9d1d9; }
    .dvr-big { position: absolute; color: #56d4dd; font: 800 96px/1 var(--display, var(--sans)); letter-spacing: -.04em; }
    .dvr-big span { display: block; margin-top: 8px; color: #c9d1d9; font: 550 22px/1.3 var(--mono); letter-spacing: 0; }
    .dvr-brk { position: absolute; height: 12px; border: 2px solid #b3f0ff; border-bottom: 0; border-radius: 6px 6px 0 0; }
    .dvr-card { position: absolute; top: 300px; right: 110px; width: 440px; padding: 16px 20px; border: 1px solid #30363d;
      border-radius: 10px; background: #0d1117cc; color: #c9d1d9; font: 450 19px/1.35 var(--sans); }
    .dvr-card b { color: #f0f6fc; font: 700 21px var(--mono); }
    .dvr-card a { color: #56d4dd; }
    .dvr-foot { position: absolute; left: 140px; right: 110px; top: 950px; display: flex; align-items: center; gap: 18px;
      color: #c9d1d9; font: 450 22px/1.35 var(--sans); }
    .dvr-foot b { color: #f0f6fc; }
    .dvr .only0, .dvr .only1, .dvr .from1, .dvr .from2, .dvr .from3 { opacity: 0; visibility: hidden; transition: opacity .5s, visibility .5s; }
    .dvr[data-step="0"] .only0, .dvr[data-step="1"] .only1, .dvr:not([data-step="0"]) .from1,
    .dvr[data-step="2"] .from2, .dvr[data-step="3"] .from2, .dvr[data-step="3"] .from3 { opacity: 1; visibility: visible; }
    body.light .dvr { color: #1f2328; }
    body.light .dvr .ck-kicker, body.light .dvr-big { color: #1b7c83; }
    body.light .dvr-c { background: #1b7c83; }
    body.light .dvr:not([data-step="0"]) .dvr-c.k-c, body.light .dvr:not([data-step="0"]) .dvr-c.k-m,
    body.light .dvr:not([data-step="0"]) .dvr-c.k-e { background: #1f2328; }
    body.light .dvr-c:hover, body.light .dvr-c.on { box-shadow: 0 0 0 3px #1f2328; }
    body.light .dvr-c.fail { background: transparent; box-shadow: inset 0 0 0 2px #1b7c83; }
    body.light .dvr-c.fail.other { box-shadow: inset 0 0 0 2px #59636e; }
    body.light .dvr-t, body.light .dvr-note, body.light .dvr-ev, body.light .dvr-foot, body.light .dvr-card, body.light .dvr-big span { color: #424a53; }
    body.light .dvr-t b, body.light .dvr-note b, body.light .dvr-foot b, body.light .dvr-card b { color: #1f2328; }
    body.light .dvr-t.n, body.light .dvr-q, body.light .dvr-note code, body.light .dvr-card a { color: #1b7c83; }
    body.light .dvr-brk { border-color: #1b7c83; }
    body.light .dvr-card { background: #ffffffcc; border-color: #d0d7de; }
  `,
  build: ({ h, kicker, measured, evidenceButton }) => {
    // Every issue labelled self-care:dashboard-review, grouped by creation day (MM-DD, 2026).
    // Suffix: c = completed by a maintainer, m = closed by a maintainer as not planned, e = expired after 14 days;
    // no suffix = closed by close-older-issues within 3 s of the worker's next issue.
    const FILED = {
      "09-03": "952",
      "09-04": "970 1034 1084 1102 1174 1236 1258c 1270 1339 1350 1442 1446 1472c 1594 1648 1685 1740 1763 1848 1881 1937 2030",
      "09-05": "2161 2172 2212 2257 2466 2543 2568 2610 2639 2671 2676 2752 2782 2820 2910 2970 2975 2992",
      "09-06": "3001 3088 3178 3201 3240 3298 3323 3349 3411 3414 3448 3453 3533 3590 3625 3646 3684 3743 3748 3770 3830 3856 3954 3962 3982 4009",
      "09-07": "4049 4124 4129 4209 4251 4330 4341 4367 4434 4435 4492 4523 4572 4586 4619 4692 4697 4705 4855 4881 4888 4914 4981 5044 5051 5070 5103 5108 5175 5188",
      "09-08": "5289 5340 5390 5444 5495 5526 5643 5690 5714 5762 5803 5963 6104 6196 6296 6369 6397 6474 6535 6567",
      "09-09": "6719 6780 6835 6867 6883 6886 6922 6984 7014 7235 7499 7608 7912",
      "09-10": "8033 8056 8089 8207 8278 8284 8350 8412 8451 8492 8530 8636 8679 8703 8748 8847 8869 8927 8966m",
      "10-04": "16311",
      "10-17": "18518e",
    };
    // [aw] failure reports the workflow's own runs filed in the window, grouped by what went wrong.
    const FAILS = [
      ["empty grader output", "in", [22019, 21859, 21699, 21363, 21301, 21177, 21036]],
      ["persona reviewers unavailable", "in", [22145, 21608, 21467]],
      ["browser routing unverified", "in", [22329, 22076]],
      ["failed before the agent started", "other", [22471, 20829, 20711, 20611]],
      ["activation failed", "other", [20957]],
      ["no terminal safe output", "other", [22355]],
    ];
    const CLOSE = {
      s: ["replaced by its own next issue", "closed by close-older-issues within 3 seconds of the worker filing its next issue"],
      c: ["completed by a maintainer", "closed as completed by a maintainer"],
      m: ["closed by a maintainer", "closed as not planned by a maintainer"],
      e: ["expired after 14 days", "closed by the expires: 14d setting"],
    };
    const days = Object.entries(FILED).map(([d, list]) => [d, list.split(" ").map(t => ({ n: +t.replace(/\D/g, ""), k: t.replace(/\d/g, "") || "s", d }))]);
    const issues = days.flatMap(([, list]) => list);
    const byClass = k => issues.filter(i => i.k === k);
    const fails = FAILS.flatMap(([why, grp, ns]) => ns.map(n => ({ n, why, grp })));
    const incomplete = FAILS.filter(f => f[1] === "in").reduce((a, f) => a + f[2].length, 0);
    const md = d => new Intl.DateTimeFormat("en", { month: "short", day: "numeric", timeZone: "UTC" }).format(new Date(`2026-${d}T00:00:00Z`));

    const P = 26, BASE = 840;
    const pos = (x, k, wide) => [x + (k % wide) * P, BASE - 22 - Math.floor(k / wide) * P];
    const top = (n, wide) => BASE - Math.ceil(n / wide) * P;

    // Step 0: one column per creation day; the two October issues sit after a gap.
    const dayX = i => 140 + i * 120 + (i >= 8 ? 90 : 0);
    const at0 = new Map();
    days.forEach(([, list], i) => list.forEach((it, k) => at0.set(it, pos(dayX(i), k, 3))));
    // Step 1+: one column per way the issue closed.
    const CLS = [["s", 620, 10], ["c", 140, 2], ["m", 290, 2], ["e", 440, 2]];
    const SX = CLS[0][1];
    const at1 = new Map();
    // Self-closed squares fill column-major in step-0 x order, so no two squares cross paths during the morph.
    const H = Math.ceil(byClass("s").length / 10);
    const srcX = it => at0.get(it)[0];
    byClass("s").sort((a, b) => srcX(a) - srcX(b) || at0.get(b)[1] - at0.get(a)[1])
      .forEach((it, j) => at1.set(it, [SX + Math.floor(j / H) * P, BASE - 22 - (j % H) * P]));
    CLS.slice(1).forEach(([k, x, w]) => byClass(k).forEach((it, j) => at1.set(it, pos(x, j, w))));
    const failX = i => 1040 + i * 128;
    const atF = new Map();
    FAILS.forEach(([, , ns], i) => ns.forEach((n, j) => atF.set(n, pos(failX(i), j, 2))));

    const card = h("div", { class: "dvr-card", role: "status", "aria-live": "polite" }, "Select any square to see that issue.");
    const pick = (btn, title, detail, n) => {
      card.replaceChildren(h("b", {}, title), h("br"), detail, " · ",
        h("a", { href: `https://github.com/githubnext/gh-cao/issues/${n}`, target: "_blank", rel: "noopener" }, `#${n}`));
      for (const b of el.querySelectorAll(".dvr-c.on")) b.classList.remove("on");
      btn.classList.add("on");
    };
    const cells = issues.map((it, i) => {
      const b = h("button", { type: "button", tabindex: "-1", "aria-label": `#${it.n}`, class: `dvr-c issue k-${it.k}`, style: `--d:0ms` });
      b.addEventListener("click", () => pick(b, `#${it.n} · filed ${md(it.d)}`, CLOSE[it.k][1], it.n));
      return [it, b];
    });
    const fcells = fails.map((f, i) => {
      const b = h("button", { type: "button", tabindex: "-1", "aria-label": `#${f.n}`, class: `dvr-c fail${f.grp === "other" ? " other" : ""}`, style: `--d:${Math.floor(i / 6) * 120}ms` });
      const [x, y] = atF.get(f.n);
      b.style.transform = `translate(${x}px, ${y}px)`;
      b.addEventListener("click", () => pick(b, `#${f.n} · failure report`, f.why, f.n));
      return b;
    });

    const t = (cls, x, y, ...kids) => h("div", { class: `dvr-t ${cls}`, style: `left:${x}px;top:${y}px` }, ...kids);
    const dayLabels = days.flatMap(([d, list], i) => [
      t("ctr only0", dayX(i) + 37, BASE + 12, md(d)),
      t("ctr n only0", dayX(i) + 37, top(list.length, 3) - 36, String(list.length))]);
    const clsLabels = [
      t("n from1", SX, top(byClass("s").length, 10) - 40, `${byClass("s").length}`),
      h("div", { class: "dvr-t from1", style: `left:${SX}px;top:${BASE + 12}px;width:250px` }, CLOSE.s[0]),
      ...CLS.slice(1).flatMap(([k, x]) => [
        t("ctr n from1", x + 24, top(byClass(k).length, 2) - 36, String(byClass(k).length)),
        h("div", { class: "dvr-t ctr from1", style: `left:${x + 24}px;top:${BASE + 12}px;width:140px` }, CLOSE[k][0])])];
    const failLabels = FAILS.flatMap(([why, , ns], i) => [
      t("ctr n from2", failX(i) + 24, top(ns.length, 2) - 36, String(ns.length)),
      h("div", { class: "dvr-t ctr from2", style: `left:${failX(i) + 24}px;top:${BASE + 12}px;width:122px;font-size:16px` }, why)]);
    const brkW = failX(2) + 52 - failX(0);

    const ymlEv = { evidence: {
      kind: "yaml",
      title: "self-care-dashboard-review.md · safe-outputs",
      href: "https://github.com/githubnext/gh-cao/blob/d0772385fdeacaf942456843c2666debd9f6ae81/.github/workflows/self-care-dashboard-review.md?plain=1#L97-L106",
      first: 97,
      file: ".github/workflows/self-care-dashboard-review.md",
      mark: [103, 104],
      note: "close-older-issues closes the worker's previous issue whenever it files a new one; that is how 147 of 151 closed.",
      lines: [
        "safe-outputs:",
        "  create-issue:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    deduplicate-by-title: true",
        "    title-prefix: \"[self-care:dashboard-review] \"",
        "    labels: [self-care, self-care:dashboard-review]",
        "    close-older-issues: true",
        "    close-older-key: self-care-dashboard-review",
        "    max: 1",
        "    expires: 14d",
      ],
    } }.evidence;
    const failEv = { evidence: {
      kind: "issue",
      title: "#22019 [aw] SelfCare / Dashboard: reported incomplete result",
      href: "https://github.com/githubnext/gh-cao/issues/22019",
      first: 10,
      mark: [12, 12],
      lines: [
        "> **Task Could Not Be Completed**: The workflow recorded a `report_incomplete` signal: the task was not completed or completion could not be confirmed.",
        "",
        "- **Reported reason (agent-declared, unverified):** `Dashboard review not completed: grader output empty and persona/Playwright checks not run.`",
      ],
      outcome: "Closed as not planned",
      note: "The most common window failure: the reviewer had no grades to review, so it filed nothing.",
    } }.evidence;
    const ruleEv = { evidence: {
      kind: "markdown",
      title: "self-care-dashboard-review.md · decision rule",
      href: "https://github.com/githubnext/gh-cao/blob/d0772385fdeacaf942456843c2666debd9f6ae81/.github/workflows/self-care-dashboard-review.md?plain=1#L191",
      first: 191,
      file: ".github/workflows/self-care-dashboard-review.md",
      mark: [191, 191],
      note: "No issue is the designed answer both when nothing needs fixing and when the review could not run.",
      lines: ["After the deterministic review and persona assessments complete, call `create_issue` exactly once only when there is at least one screenshot- or data-backed low-hanging improvement. Consolidate verified defects, metric evidence, persona answers, efficiency grades, and focused suggestions. If no focused improvement is supported, the dashboard or browser is unavailable, or fewer than two persona assessments complete after retry, call `noop` with the reason instead."],
    } }.evidence;

    const nS = byClass("s").length;
    const el = h("section", { class: "slide dvr", "data-step": "0" },
      h("header", {},
        kicker("Rendered experience · self-care-dashboard-review"),
        h("h2", {}, `The dashboard reviewer filed ${issues.length} issues and closed ${nS} of them itself`),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["issues all-time", issues.length], ["failure reports in window", fails.length]] })),
      card,
      h("div", { class: "dvr-q only0" }, "1 · HOW MANY ISSUES DID IT FILE?"),
      h("div", { class: "dvr-q only1" }, "2 · WHO CLOSED THEM?"),
      h("div", { class: "dvr-q from2" }, "3 · WHAT HAPPENED THIS MONTH?"),
      h("div", { class: "dvr-chart", "aria-hidden": "true" }, ...cells.map(([, b]) => b), ...fcells),
      h("div", { class: "dvr-chart", role: "img",
        "aria-label": `Unit chart of ${issues.length} dashboard-review issues: ${days.length - 2} September days hold ${issues.length - 2}, two more in October. ${nS} were closed by the worker's own next issue, 2 completed and 1 closed by a maintainer, 1 expired. In the window, 0 issues and ${fails.length} failure reports.` },
        ...dayLabels, ...clsLabels, ...failLabels,
        h("div", { class: "dvr-big only0", style: "left:1260px;top:420px" }, "Sep 3–10",
          h("span", {}, `${issues.length - 2} of ${issues.length} issues in 8 days, then 2 in October`)),
        h("div", { class: "dvr-brk from2", style: `left:${failX(0)}px;top:${top(7, 2) - 58}px;width:${brkW}px` }),
        t("from2", failX(0), top(7, 2) - 90, h("b", {}, `${incomplete} reported incomplete`), " · reasons are agent-declared")),
      h("div", { class: "dvr-note only1", style: "left:1040px;top:420px" },
        h("b", {}, `${nS} of ${issues.length}`), " were closed by the worker itself: ", h("code", {}, "close-older-issues: true"),
        " shuts the previous issue whenever a new one lands. A maintainer closed 3; 1 expired.",
        h("p", { style: "margin:14px 0 0" }, "On Sep 11 the workflow gained ", h("code", {}, "deduplicate-by-title"), "; no issue followed in September."),
        h("div", { class: "dvr-ev" }, evidenceButton(ymlEv), h("span", {}, "safe-outputs, lines 97–106"))),
      h("div", { class: "dvr-note from2", style: "left:140px;top:356px;max-width:820px" },
        h("b", {}, "0 issues"), " filed Nov 11 – Dec 11, while its runs filed ", h("b", {}, `${fails.length} failure reports`), "."),
      h("div", { class: "dvr-note from2", style: `left:${failX(0)}px;top:${top(7, 2) - 150}px;max-width:760px` },
        h("div", { class: "dvr-ev", style: "margin:0" }, evidenceButton(failEv), h("span", {}, "#22019: grader output empty"))),
      h("footer", { class: "dvr-foot from3" }, evidenceButton(ruleEv),
        h("span", {}, h("b", {}, "Quiet is not clean."), " The rule files nothing both when the dashboard is fine and when the review cannot run. 1,704 runs in the window are dispatches, not reviews.")));

    const place = step => {
      for (const [it, b] of cells) {
        const [x, y] = (step === 0 ? at0 : at1).get(it);
        b.style.transform = `translate(${x}px, ${y}px)`;
      }
    };
    const TOTAL = 3;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); place(step); };
    show(0);
    const STEPS = [
      `${issues.length} issues, one square each by creation day: ${issues.length - 2} from September 3 to 10, then one on October 4 and one on October 17.`,
      `The squares regroup by who closed them: ${nS} by the worker's own next issue through close-older-issues, 2 completed and 1 closed by a maintainer, 1 expired after 14 days.`,
      `The issue squares fade: 0 issues in the window. ${fails.length} hollow squares are failure reports: ${incomplete} incomplete (7 empty grader output, 3 persona reviewers unavailable, 2 browser routing unverified), 4 failed before the agent started, 1 activation failure, 1 without a terminal safe output.`,
      "The decision rule files nothing both when the dashboard is fine and when the review cannot run, so quiet is not clean; 1,704 runs are dispatches, not reviews.",
    ];
    return {
      id: "dashboard-review",
      group: "experience",
      el,
      notes: `What: Each square is one issue the dashboard reviewer filed, ${issues.length} in all, almost all in one September week; the squares then regroup by who closed them, and hollow squares show this month's failure reports.\nWhy: "Not planned" looks like rejection, but ${nS} were closed by the worker itself, because each new issue replaces the last. Only a maintainer's 3 closures are human verdicts.\nWhen: Before reading silence as health, check whether the reviewer actually ran: 12 of 18 failure reports this month say it could not finish.\nMeasured: issues all-time and failure reports 2026-11-11 to 2026-12-11, snapshot 2026-12-11. The Sep 11 dedup change coincides with the stop; it is not proven cause.`,
      reading: {
        summary: `The dashboard-review worker filed ${issues.length} issues, ${issues.length - 2} of them from Sep 3 to 10, 2026; ${nS} were closed automatically when it filed its next issue, 3 by a maintainer and 1 by expiry. From 2026-11-11 to 2026-12-11 it filed 0 issues and its runs filed ${fails.length} failure reports, ${incomplete} reporting an incomplete review.`,
        blocks: [
          { type: "table", caption: "Issues filed per creation day (2026)", columns: ["Day", "Issues"],
            rows: days.map(([d, list]) => [`2026-${d}`, list.length]) },
          { type: "table", caption: `How the ${issues.length} issues closed (snapshot 2026-12-11)`, columns: ["Closed", "Issues"],
            rows: CLS.map(([k]) => [CLOSE[k][0], byClass(k).length]) },
          { type: "table", caption: "Failure reports, 2026-11-11 to 2026-12-11 (reasons agent-declared, unverified)", columns: ["Kind", "Reports"],
            rows: FAILS.map(([why, , ns]) => [why, ns.length]) },
          { type: "text", text: "1,704 runs in the window are dispatches, not reviews. deduplicate-by-title was added on 2026-09-11, the day after the last September issue; this is co-occurrence, not proven cause." },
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
