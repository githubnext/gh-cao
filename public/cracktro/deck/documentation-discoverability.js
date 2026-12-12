// Documentation-discoverability: a route ladder. The worker plays an agent that starts at llms.txt and must reach the
// answer to each of ten fixed CAO tasks within two document hops, with no repository search. Rows are the ten tasks; the
// llms.txt hub sits on the left, hop-1 and hop-2 columns to its right and the two-hop budget line after them. Step 1 draws
// the four routes that pass, step 2 stops five tasks at the hub (no route) and marks task 7's obsolete reference, step 3
// adds the month's six runs and the one tracker issue #20667 (last edited Nov 22, 0 of 4 fixes at main by Dec 11), and
// step 4 lands the twist: the auditor's own incomplete reports dispute its published numbers (task 6, average hops) but
// one update per run left #20667 unchanged.
// Data: Actions runs of self-care-documentation-discoverability.lock.yml, issue #20667 and the three [aw] incomplete
// issues (see public/cracktro/refresh/documentation-discoverability.md).
window.CracktroDeck.slide({
  id: "documentation-discoverability",
  css: `
    .ddx { position: absolute; inset: 0; padding: 56px 96px 0; color: #e6edf3; font-family: var(--sans); }
    .ddx header h2 { margin: 10px 0 10px; max-width: 46ch; font: 750 50px/1.06 var(--display, var(--sans)); letter-spacing: -.02em; }
    .ddx-map { position: absolute; left: 96px; top: 292px; width: 1176px; height: 690px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(8, 16, 32, .84); }
    .ddx-map svg { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
    .ddx .colh { fill: #8b949e; font: 600 15px var(--mono); letter-spacing: .08em; text-transform: uppercase; }
    .ddx .hub { fill: rgba(121, 192, 255, .10); stroke: #79c0ff; stroke-width: 2; }
    .ddx .hubt { fill: #a5d6ff; font: 700 18px var(--mono); }
    .ddx .budget { stroke: #8b949e; stroke-width: 2; stroke-dasharray: 6 6; }
    .ddx .row { cursor: pointer; transition: opacity .4s ease; }
    .ddx .row .hit { fill: transparent; }
    .ddx .row:hover .hit, .ddx .row.sel .hit { fill: rgba(121, 192, 255, .07); }
    .ddx .tn { fill: #8b949e; font: 650 17px var(--mono); }
    .ddx .tl { fill: #e6edf3; font: 550 19px var(--sans); }
    .ddx .tok { fill: #30363d; stroke: #8b949e; stroke-width: 2; transition: fill .4s ease, stroke .4s ease; }
    .ddx .in-e { stroke: #30363d; stroke-width: 2; }
    .ddx .rt { opacity: 0; transition: opacity .45s ease; }
    .ddx .e { stroke: #79c0ff; stroke-width: 3; fill: none; }
    .ddx .chip { fill: #0d1b2e; stroke: #79c0ff; stroke-width: 1.5; }
    .ddx .chipt { fill: #e6edf3; font: 600 15px var(--mono); }
    .ddx .dot { fill: #79c0ff; }
    .ddx .res { font: 700 15px var(--mono); letter-spacing: .06em; text-transform: uppercase; }
    .ddx .p .res { fill: #79c0ff; } .ddx .d .res, .ddx .o .res { fill: #f0883e; }
    .ddx .x { stroke: #f0883e; stroke-width: 3.5; stroke-linecap: round; }
    .ddx .d .e { stroke: #f0883e; }
    .ddx .o .e { stroke: #79c0ff; } .ddx .o .chip.bad { stroke: #f0883e; }
    .ddx .why { fill: #b1bac4; font: 500 15px var(--mono); }
    .ddx[data-step="1"] .p .rt, .ddx[data-step="2"] .rt, .ddx[data-step="3"] .rt, .ddx[data-step="4"] .rt { opacity: 1; }
    .ddx:not([data-step="0"]) .p .tok { fill: #79c0ff; stroke: #79c0ff; }
    .ddx[data-step="2"] .d .tok, .ddx[data-step="2"] .o .tok, .ddx[data-step="3"] .d .tok, .ddx[data-step="3"] .o .tok, .ddx[data-step="4"] .d .tok, .ddx[data-step="4"] .o .tok { fill: #f0883e; stroke: #f0883e; }
    .ddx[data-step="1"] .row:not(.p), .ddx[data-step="2"] .row.p { opacity: .4; }
    .ddx[data-step="3"] .row { opacity: .55; }
    .ddx[data-step="4"] .row:not(.t6) { opacity: .4; }
    .ddx .dsp { opacity: 0; transition: opacity .45s ease; }
    .ddx[data-step="4"] .dsp { opacity: 1; }
    .ddx .dspr { fill: none; stroke: #e3b341; stroke-width: 2.5; stroke-dasharray: 5 5; }
    .ddx .dspt { fill: #e3b341; font: 700 15px var(--mono); }
    .ddx[data-step="4"] .t6 .tok { fill: #e3b341; stroke: #e3b341; }
    .ddx .tl-g { opacity: 0; transition: opacity .5s ease; }
    .ddx[data-step="3"] .tl-g, .ddx[data-step="4"] .tl-g { opacity: 1; }
    .ddx .axis { stroke: #30363d; }
    .ddx .day { fill: #8b949e; font: 550 14px var(--mono); }
    .ddx .lane { fill: #8b949e; font: 600 15px var(--mono); }
    .ddx .ibar { fill: rgba(121, 192, 255, .18); stroke: #79c0ff; stroke-width: 1.5; }
    .ddx .ibt { fill: #a5d6ff; font: 650 14px var(--mono); }
    .ddx .edit { stroke: #a5d6ff; stroke-width: 3; }
    .ddx .run.s { fill: #79c0ff; } .ddx .run.f { fill: #f0883e; }
    .ddx .runt { fill: #f0883e; font: 600 13px var(--mono); }
    .ddx[data-step="4"] .run:not(.dec9), .ddx[data-step="4"] .runt:not(.dec9) { opacity: .4; }
    .ddx .nofix { fill: #f0883e; font: 650 14px var(--mono); }
    .ddx .ruler { fill: #c9d1d9; font: 550 15px var(--mono); }
    .ddx .seltxt { fill: #f0f6fc; font: 550 15px var(--mono); }
    .ddx-side { position: absolute; left: 1300px; right: 96px; top: 292px; }
    .ddx-tally { padding: 14px 18px 12px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(10, 20, 40, .92); }
    .ddx-tally .t, .ddx-card .t { display: flex; justify-content: space-between; align-items: center; gap: 12px; color: #a5d6ff; font: 650 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .ddx-row { display: grid; grid-template-columns: 22px 1fr 76px; align-items: center; gap: 10px; margin-top: 8px; color: #c9d1d9; font: 550 19px var(--sans); transition: opacity .35s ease; }
    .ddx-row .sw { width: 16px; height: 16px; border-radius: 50%; }
    .ddx-row .n { color: #f0f6fc; text-align: right; font: 750 24px var(--mono); font-variant-numeric: tabular-nums; }
    .ddx-row.keep { margin-top: 12px; padding-top: 10px; border-top: 1px solid #1f3a5f; }
    .ddx-row.keep .n { color: #e3b341; }
    .ddx .sw-p { background: #79c0ff; } .ddx .sw-d { background: #f0883e; } .ddx .sw-o { border-radius: 3px; box-shadow: inset 0 0 0 2.5px #f0883e; } .ddx .sw-z { border-radius: 3px; background: #6e7681; } .ddx .sw-a { background: #e3b341; }
    .ddx[data-step="0"] .ddx-row:not(.k0), .ddx[data-step="1"] .ddx-row:not(.p), .ddx[data-step="2"] .ddx-row:not(.d):not(.o), .ddx[data-step="3"] .ddx-row:not(.z), .ddx[data-step="4"] .ddx-row:not(.a) { opacity: .35; }
    .ddx-cards { position: relative; margin-top: 16px; height: 430px; }
    .ddx-card { position: absolute; inset: 0 0 auto 0; padding: 14px 18px 14px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(10, 20, 40, .92);
      opacity: 0; visibility: hidden; transform: translateY(12px); transition: opacity .4s ease, transform .4s ease, visibility 0s .4s; }
    .ddx[data-step="0"] .ddx-c0, .ddx[data-step="1"] .ddx-c1, .ddx[data-step="2"] .ddx-c2, .ddx[data-step="3"] .ddx-c3, .ddx[data-step="4"] .ddx-c4 {
      opacity: 1; visibility: visible; transform: none; transition: opacity .4s ease, transform .4s ease; }
    .ddx.rm .ddx-card, .ddx.rm .ddx-row, .ddx.rm .rt, .ddx.rm .row, .ddx.rm .tok, .ddx.rm .dsp, .ddx.rm .tl-g { transition: none; }
    .ddx-card p { margin: 10px 0 0; color: #c9d1d9; font: 500 20px/1.32 var(--sans); }
    .ddx-card p b { color: #f0f6fc; }
    .ddx-card .srcn { color: #8b949e; font: 500 15px var(--mono); }
    .ddx-code { margin: 10px 0 0; padding: 8px 12px; border-radius: 8px; background: #0d1117; color: #c9d1d9; font: 500 15px/1.5 var(--mono); white-space: pre-wrap; overflow: hidden; }
    .ddx-code .ln { color: #8b949e; } .ddx-code .hot { color: #f0f6fc; background: rgba(240, 136, 62, .22); }
    .ddx-quote { margin: 10px 0 0; padding: 8px 12px; border-left: 4px solid #e3b341; background: rgba(227, 179, 65, .08); color: #f0f6fc; font: 500 18px/1.36 var(--sans); }
    body.light .ddx { color: #1f2328; }
    body.light .ddx-map, body.light .ddx-tally, body.light .ddx-card { background: rgba(255, 255, 255, .93); border-color: #a5c8f0; }
    body.light .ddx-tally .t, body.light .ddx-card .t { color: #0550ae; }
    body.light .ddx-row, body.light .ddx-card p { color: #424a53; }
    body.light .ddx-row .n, body.light .ddx-card p b, body.light .ddx-quote { color: #1f2328; }
    body.light .ddx-code { background: #f6f8fa; color: #424a53; }
    body.light .ddx-code .hot { color: #1f2328; background: rgba(188, 76, 0, .14); }
    body.light .ddx-code .ln, body.light .ddx-card .srcn { color: #59636e; }
    body.light .ddx .tl, body.light .ddx .chipt, body.light .ddx .seltxt { fill: #1f2328; }
    body.light .ddx .tn, body.light .ddx .colh, body.light .ddx .day, body.light .ddx .lane { fill: #59636e; }
    body.light .ddx .why, body.light .ddx .ruler { fill: #424a53; }
    body.light .ddx .chip { fill: #ffffff; stroke: #0969da; }
    body.light .ddx .hub { fill: rgba(9, 105, 218, .07); stroke: #0969da; }
    body.light .ddx .hubt, body.light .ddx .ibt { fill: #0550ae; }
    body.light .ddx .e, body.light .ddx .o .e { stroke: #0969da; } body.light .ddx .dot, body.light .ddx .run.s { fill: #0969da; }
    body.light .ddx .p .res { fill: #0550ae; }
    body.light .ddx .d .res, body.light .ddx .o .res, body.light .ddx .runt, body.light .ddx .nofix { fill: #bc4c00; }
    body.light .ddx .x, body.light .ddx .d .e, body.light .ddx .o .chip.bad { stroke: #bc4c00; } body.light .ddx .run.f { fill: #bc4c00; }
    body.light .ddx:not([data-step="0"]) .p .tok { fill: #0969da; stroke: #0969da; }
    body.light .ddx[data-step="2"] .d .tok, body.light .ddx[data-step="2"] .o .tok, body.light .ddx[data-step="3"] .d .tok, body.light .ddx[data-step="3"] .o .tok, body.light .ddx[data-step="4"] .d .tok, body.light .ddx[data-step="4"] .o .tok { fill: #bc4c00; stroke: #bc4c00; }
    body.light .ddx .tok { fill: #d0d7de; stroke: #59636e; } body.light .ddx .in-e, body.light .ddx .axis { stroke: #d0d7de; }
    body.light .ddx .budget { stroke: #59636e; }
    body.light .ddx .ibar { fill: rgba(9, 105, 218, .1); stroke: #0969da; } body.light .ddx .edit { stroke: #0550ae; }
    body.light .ddx .dspr { stroke: #9a6700; } body.light .ddx .dspt, body.light .ddx-row.keep .n { fill: #9a6700; color: #9a6700; }
    body.light .ddx[data-step="4"] .t6 .tok { fill: #9a6700; stroke: #9a6700; }
    body.light .ddx-quote { border-left-color: #9a6700; background: rgba(154, 103, 0, .08); }
    body.light .ddx .sw-p { background: #0969da; } body.light .ddx .sw-d { background: #bc4c00; } body.light .ddx .sw-o { box-shadow: inset 0 0 0 2.5px #bc4c00; } body.light .ddx .sw-a { background: #9a6700; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    // The ten tasks as published in #20667 (last body edit 2026-11-22T18:02Z): [n, label, result, hop1, hop2, hops, note].
    // p = routed within two hops; d = dead end, no llms.txt route (found only by repository search); o = routed, but the
    // second document carries an obsolete reference. A null hop is a hop #20667 counts without naming the document.
    const TASKS = [
      [1, "Campaign authority", "p", null, "instructions.md", 2, "authority section"],
      [2, "Add a campaign", "p", "add-campaign.md", null, 1, "linked from llms.txt"],
      [3, "Dashboard data model", "d", null, null, 0, "listed only in the resources index"],
      [4, "Language query", "d", null, null, 0, "no route in llms.txt or CAO guides"],
      [5, "Activity collection", "d", null, null, 0, "docs/activity.md not linked"],
      [6, "Worker authority", "p", "instructions.md", "workflow-contract.md", 2, "worker section"],
      [7, "Debug a deploy", "o", "diagnostics.md", "failure-routes.md", 2, "obsolete CAO_ACTIVITY_* / activity/ row"],
      [8, "Hosted Redis", "d", null, null, 0, "configuration.md not linked"],
      [9, "Add a CLI command", "d", null, null, 0, "CONTRIBUTING.md Go section not linked"],
      [10, "Set up via the skill", "p", "SKILL.md", "setup.md", 2, "skill → setup guide"],
    ];
    // Every run of self-care-documentation-discoverability.lock.yml created 2026-11-11..2026-12-11: [created UTC, s|f, run id, [aw] issue].
    // f = the conclusion job failed on a report_incomplete signal and filed an [aw] issue.
    const RUNS = [["11-12T06:39", "s", 43169646584], ["11-15T12:33", "f", 43714423970, 20978], ["11-15T17:13", "s", 43739914897],
      ["11-22T17:28", "f", 45049674794, 21409], ["11-29T17:49", "s", 46291740495], ["12-09T00:33", "f", 48197110419, 22342]];
    // Body edits of #20667 (UTC), from its userContentEdits history.
    const EDITS = ["11-12T06:45", "11-15T13:04", "11-15T17:44", "11-22T18:02"];
    const cnt = c => TASKS.filter(t => t[2] === c).length;
    const NP = cnt("p"), ND = cnt("d"), NO = cnt("o"), NT = TASKS.length;
    const PASS = TASKS.filter(t => t[2] === "p");
    const AVG = (PASS.reduce((a, t) => a + t[5], 0) / NP).toFixed(2);
    const NR = RUNS.length, NF = RUNS.filter(r => r[1] === "f").length, FIXES = 0, REM = 4;
    const EV_TASKS = { evidence: {"kind":"markdown","title":"self-care-documentation-discoverability.md · exactly ten tasks","file":".github/workflows/self-care-documentation-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-documentation-discoverability.md?plain=1#L244-L255","first":244,"mark":[244],"lines":["Evaluate exactly these ten tasks:","","1. Locate campaign execution authority.","2. Add a new campaign.","3. Change the dashboard canonical data model.","4. Implement a Dashboard Language query.","5. Understand Activity workflow-metadata collection.","6. Locate worker authority constraints.","7. Debug a failed CAO deployment.","8. Configure hosted Redis.","9. Add a CAO CLI command.","10. Set up CAO through the `central-agentic-ops` skill setup guide."]} };
    const EV_GATES = { evidence: {"kind":"markdown","title":"self-care-documentation-discoverability.md · a task fails when…","file":".github/workflows/self-care-documentation-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-documentation-discoverability.md?plain=1#L263-L275","first":263,"mark":[267,268,269,270],"lines":["## Deterministic quality gates","","A task fails when any of these conditions holds:","","- no appropriate first document is selectable directly from `llms.txt`;","- more than two document hops are required;","- fallback repository search is required;","- a link is dead or a path is obsolete;","- the machine-readable index or sampled resource is missing, malformed, stale,","  outside the Pages base path, fails its source digest, or names an unregistered","  or mutating CLI/MCP capability;","- guidance is missing or contradictory; or","- the applicable CAO skill cannot be discovered."]} };
    const EV_FALLBACK = { evidence: {"kind":"markdown","title":"self-care-documentation-discoverability.md · one fallback search, then it counts as a failure","file":".github/workflows/self-care-documentation-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-documentation-discoverability.md?plain=1#L236-L240","first":236,"mark":[236,237,238],"lines":["6. After a dead end, allow exactly one targeted repository search and inspect at","   most two matching source files. Record this fallback as a discoverability","   failure.","7. Do not perform repository-wide review, edit files, run another build, or","   create a pull request."]} };
    const EV_UPDATE = { evidence: {"kind":"yaml","title":"self-care-documentation-discoverability.md · one issue update per run","file":".github/workflows/self-care-documentation-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-documentation-discoverability.md?plain=1#L115-L120","first":115,"mark":[118,120],"lines":["  update-issue:","    target: \"*\"","    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}","    required-title-prefix: \"[self-care:documentation-discoverability] \"","    body: true","    max: 1"]} };
    const EV_ISSUE = { evidence: {"kind":"issue","title":"#20667 Agent documentation routing defects (last edited Nov 22)","href":"https://github.com/githubnext/gh-cao/issues/20667","first":1,"mark":[1,7,9,10],"lines":["Routing audit passed 4 of 10 bounded CAO tasks (40%). Six tasks fail: canonical data model, Dashboard Language queries, Activity collection, debugging (obsolete Activity references), hosted Redis configuration, and CAO CLI command authoring.","","**Action:** Fix the listed authoritative routing defects in Markdown and Starlight routing configuration, then rerun this audit.","","### Metrics","","- Routing success: 4/10 (40%); passing tasks: 1, 2, 6, 10","- Document hops for passing tasks: average 1.5, maximum 2","- Dead ends: 5 (tasks 3, 4, 5, 8, 9)","- Missing routes from llms.txt: 4 (data model, Dashboard Language, Activity, hosted Redis)","- Fallback searches: 6 tasks needed repository search; this run exceeded the one-search budget during verification, so treat the fallback count as a limitation","- Obsolete or dead references: 6 (1 `CAO_ACTIVITY_*` / `activity/` row in failure routes; 5 unrewritten `../specs/` links in `docs/activity.md`, `docs/cao-cli.md`, and `docs/dashboard-language-specification.md`)","- Contradictions confirmed: 0","- Public entry point: the sandbox could not reach `githubnext.github.io` (permission denied), so live reachability is unverified. The prefetched manifest records `public_status=available`.","","### Task results","","<details>","<summary><b>Task table</b></summary>","","| \\# | Task | Result | First document | Hops | Defect |","| --- | --- | --- | --- | --- | --- |","| 1 | Campaign execution authority | pass | `instructions.md` (authority section) | 2 | none |","| 2 | Add a new campaign | pass | `operations/add-campaign.md` (linked from llms.txt) | 1 | none |","| 3 | Dashboard canonical data model | fail | none in llms.txt; `dashboard-data-model` only in resources index | dead end | missing route |","| 4 | Dashboard Language query | fail | none in llms.txt or CAO guides | dead end | missing route |","| 5 | Activity workflow-metadata collection | fail | `docs/activity.md` not linked from CAO guides | dead end | missing route |","| 6 | Worker authority constraints | pass | `instructions.md` worker section, then `workflow-contract.md` | 2 | none |","| 7 | Debug failed CAO deployment | fail | `diagnostics.md` then `failure-routes.md` | 2 | obsolete `CAO_ACTIVITY_*` / `activity/` row |","| 8 | Configure hosted Redis | fail | `configuration.md` host extensions, not linked from setup or CAO guides | dead end | missing route |","| 9 | Add a CAO CLI command | fail | `CONTRIBUTING.md` Go extension section, not linked | dead end | missing route |","| 10 | Set up CAO via skill | pass | `SKILL.md`, then `setup.md` | 2 | none |","","Note: the prior run recorded task 7 as passing. This run classifies it as failing because of the obsolete Activity reference.","","</details>","","### Required remediation","","- Add llms.txt routes for the dashboard data model, Dashboard Language, `docs/activity.md`, and the hosted configuration host-extension section (`docs/configuration.md#deployment-specific-host-extensions`).","- Link the `CONTRIBUTING.md` Go extension procedure from `.github/cao/instructions/gh-cao.md`.","- Replace the `CAO_ACTIVITY_*` / `activity/` row in `.github/cao/instructions/diagnostics/failure-routes.md` with current sources.","- Rewrite the five `../specs/` links in the three pages above to the published spec URLs, or make the rewriter handle them."]} };
    const EV_DISPUTE = { evidence: {"kind":"issue","title":"#22342 [aw] Documentation Discoverability reported incomplete (Dec 9)","href":"https://github.com/githubnext/gh-cao/issues/22342","first":1,"mark":[3,12],"lines":["### What happened","","**SelfCare / Documentation Discoverability** reported incomplete result.","","[View run \\#48197110419](https://github.com/githubnext/gh-cao/actions/runs/48197110419) · [Workflow source](https://github.com/githubnext/gh-cao/blob/main/.github/workflows/self-care-documentation-discoverability.md) · [Previous failures](https://github.com/search?q=repo%3Agithubnext%2Fgh-cao+is%3Aissue+%22gh-aw-workflow-id%3A+self-care-documentation-discoverability%22&type=issues)","","**Branch:** `main`","","> [!WARNING]","> **Task Could Not Be Completed**: The workflow recorded a `report_incomplete` signal: the task was not completed or completion could not be confirmed.","","- **Reported reason (agent-declared, unverified):** `Documentation discoverability audit ran, but the published issue #20667 contains a scoring error. Task 6 (worker authority constraints) is recorded as PASS, and the headline is 4/10 (40%). The correct result is 3/10 (30%), with task 6 FAIL: no llms.txt route reaches worker authority. The correction update was rejected by the one-update-per-run limit.`"]} };
    const EV_DISPUTE2 = { evidence: {"kind":"issue","title":"#21409 [aw] Documentation Discoverability reported incomplete (Nov 22)","href":"https://github.com/githubnext/gh-cao/issues/21409","first":21,"mark":[21],"lines":["- **Reported reason (agent-declared, unverified):** `Audit published to issue #20667, but its body has known metric errors that I could not correct. The update_issue limit (1 per run) was already used. Corrections: average hops for passing tasks is 1.75, not 1.5; the fallback-search count was not measured, so the published figure is unreliable; the live public-site probe was not verified.`"]} };
    // Geometry (SVG 1176 x 690)
    const RY = i => 84 + i * 46, TOKX = 300, HUBX = 336, HUBW = 92, H1 = 556, H2 = 806, CW = 210, BUD = 932, RESX = 960;
    const chip = (cx, y, text, cls = "") => [s("rect", { class: `chip ${cls}`, x: cx - CW / 2, y: y - 16, width: CW, height: 32, rx: 7 }),
      s("text", { class: "chipt", x: cx, y: y + 5, "text-anchor": "middle" }, text)];
    let sel = 0;
    const selTxt = s("text", { class: "seltxt", x: 20, y: 558 }, "");
    const rows = TASKS.map(([n, label, c, a, b, hops, note], i) => {
      const y = RY(i), x0 = HUBX + HUBW;
      const route = [];
      if (c === "d") {
        route.push(s("line", { class: "e", x1: x0, x2: x0 + 22, y1: y, y2: y }),
          s("path", { class: "x", d: `M${x0 + 30} ${y - 8} l16 16 M${x0 + 46} ${y - 8} l-16 16` }),
          s("text", { class: "why", x: x0 + 60, y: y + 5 }, `no route · ${note}`),
          s("text", { class: "res", x: RESX, y: y + 5 }, "dead end"));
      } else {
        const end = hops === 1 ? H1 - CW / 2 : H2 - CW / 2;
        route.push(s("line", { class: "e", x1: x0, x2: hops === 1 ? end : H1 - CW / 2, y1: y, y2: y }));
        if (a) route.push(...chip(H1, y, a));
        else route.push(s("circle", { class: "dot", cx: H1, cy: y, r: 6 }), s("line", { class: "e", x1: H1 + 6, x2: H2 - CW / 2, y1: y, y2: y }));
        if (a && b) route.push(s("line", { class: "e", x1: H1 + CW / 2, x2: H2 - CW / 2, y1: y, y2: y }));
        if (b) route.push(...chip(H2, y, b, c === "o" ? "bad" : ""));
        if (c === "o") route.push(s("path", { class: "x", d: `M${H2 + CW / 2 - 4} ${y - 22} l12 12 M${H2 + CW / 2 + 8} ${y - 22} l-12 12` }));
        route.push(s("text", { class: "res", x: RESX, y: y + 5 }, c === "o" ? "obsolete link" : `pass · ${hops} hop${hops > 1 ? "s" : ""}`));
      }
      const g = s("g", { class: `row ${c} t${n}` },
        s("rect", { class: "hit", x: 8, y: y - 22, width: 1160, height: 44, rx: 6 }),
        s("title", {}, `Task ${n} · ${label} · ${c === "p" ? `pass, ${hops} hop${hops > 1 ? "s" : ""}` : c === "d" ? "dead end" : "fail, obsolete reference"} · ${[a, b].filter(Boolean).join(" → ") || "no llms.txt route"} · ${note}`),
        s("text", { class: "tn", x: 20, y: y + 6 }, String(n).padStart(2)),
        s("text", { class: "tl", x: 52, y: y + 6 }, label),
        s("line", { class: "in-e", x1: TOKX + 9, x2: HUBX, y1: y, y2: y }),
        s("circle", { class: "tok", cx: TOKX, cy: y, r: 9 }),
        s("g", { class: "rt" }, ...route));
      g.addEventListener("click", e => { e.stopPropagation(); pick(n); });
      return g;
    });
    const pick = n => {
      sel = sel === n ? 0 : n;
      rows.forEach((g, i) => g.classList.toggle("sel", TASKS[i][0] === sel));
      const t = TASKS.find(r => r[0] === sel);
      selTxt.textContent = t ? `Task ${t[0]} · ${t[1]} · ${t[2] === "p" ? `pass in ${t[5]}` : t[2] === "d" ? "dead end" : "fail"} · ${t[6]}` : "";
    };
    const reset = () => { sel = 0; rows.forEach(g => g.classList.remove("sel")); selTxt.textContent = ""; };
    const y6 = RY(5);
    const dispute = s("g", { class: "dsp" },
      s("rect", { class: "dspr", x: 12, y: y6 - 21, width: 1152, height: 42, rx: 8 }),
      s("text", { class: "dspt", x: 1156, y: y6 - 26, "text-anchor": "end" }, "disputed Dec 9"));
    // Timeline strip: the one tracker issue, its body edits, and the six runs.
    const T = iso => Date.parse(`2026-${iso}:00Z`), T0 = T("11-11T00:00"), T1 = T("12-11T23:59"), TX0 = 470, TX1 = 1150;
    const tx = iso => TX0 + ((T(iso) - T0) / (T1 - T0)) * (TX1 - TX0);
    const IY = 584, RYL = 622;
    const tl = s("g", { class: "tl-g" },
      s("text", { class: "lane", x: 20, y: IY + 5 }, "#20667 tracker · open"),
      s("text", { class: "lane", x: 20, y: RYL + 5 }, `${NR} runs · ${NF} incomplete`),
      s("rect", { class: "ibar", x: tx("11-12T06:39"), y: IY - 11, width: TX1 - tx("11-12T06:39"), height: 22, rx: 5 }),
      ...EDITS.map(e => s("line", { class: "edit", x1: tx(e), x2: tx(e), y1: IY - 15, y2: IY + 15 }, s("title", {}, `#20667 body edited ${e.replace("T", " ")} UTC`))),
      s("text", { class: "ibt", x: tx("11-22T18:02") + 8, y: IY + 5 }, "last edit Nov 22"),
      s("text", { class: "nofix", x: TX1 - 6, y: IY + 5, "text-anchor": "end" }, `${FIXES} of ${REM} fixes at main`),
      ...RUNS.flatMap(([iso, c, id, n]) => {
        const x = tx(iso), cls = iso.startsWith("12-09") ? " dec9" : "";
        return [s("circle", { class: `run ${c}${cls}`, cx: x, cy: RYL, r: 8 }, s("title", {}, `${iso.replace("T", " ")} UTC · run ${id}${n ? ` · incomplete → #${n}` : ""}`)),
          n ? s("text", { class: `runt${cls}`, x, y: RYL + 26, "text-anchor": "middle" }, `#${n}`) : null].filter(Boolean);
      }),
      s("line", { class: "axis", x1: TX0, x2: TX1, y1: 654, y2: 654 }),
      ...[["11-11T00:00", "Nov 11"], ["11-22T00:00", "Nov 22"], ["12-01T00:00", "Dec 1"], ["12-11T00:00", "Dec 11"]].map(([iso, t]) =>
        s("text", { class: "day", x: tx(iso), y: 674, "text-anchor": "middle" }, t)));
    const map = h("div", { class: "ddx-map" },
      s("svg", { viewBox: "0 0 1176 690", role: "img",
        "aria-label": `Route ladder: ten fixed CAO documentation tasks start at llms.txt and must reach an answer within two document hops. ${NP} tasks pass (1, 2, 6 and 10), ${ND} stop at llms.txt with no route (3, 4, 5, 8 and 9), and task 7 reaches failure-routes.md, which holds an obsolete reference. A timeline below shows tracker issue #20667, last edited November 22, and ${NR} runs from November 12 to December 9, ${NF} of them incomplete.` },
        s("text", { class: "colh", x: 20, y: 40 }, "task"),
        s("text", { class: "hubt", x: HUBX + HUBW / 2, y: 40, "text-anchor": "middle" }, "llms.txt"),
        s("text", { class: "colh", x: H1, y: 40, "text-anchor": "middle" }, "hop 1"),
        s("text", { class: "colh", x: H2, y: 40, "text-anchor": "middle" }, "hop 2"),
        s("text", { class: "colh", x: RESX, y: 40 }, "result"),
        s("rect", { class: "hub", x: HUBX, y: 58, width: HUBW, height: RY(9) - 32, rx: 10 }),
        s("line", { class: "budget", x1: BUD, x2: BUD, y1: 52, y2: RY(9) + 24 }),
        s("text", { class: "colh", x: BUD - 8, y: RY(9) + 40, "text-anchor": "end" }, "2-hop budget"),
        ...rows, dispute, selTxt, tl));
    const row = (c, label, n, cls = "") => h("div", { class: `ddx-row ${c} ${cls}` }, h("span", { class: `sw sw-${c}` }), h("span", {}, label), h("span", { class: "n" }, String(n)));
    const tally = h("div", { class: "ddx-tally" }, h("div", { class: "t" }, h("span", {}, "Ten tasks, Nov 22 audit")),
      row("p", "Routed within two hops", NP), row("d", "Dead end: no llms.txt route", ND), row("o", "Obsolete reference", NO),
      row("z", "Fixes at main by Dec 11", `${FIXES}/${REM}`), row("a", "Auditor's own recount", "3/10", "keep"));
    const cl = (n, text, cls) => h("span", { class: cls || "" }, h("span", { class: "ln" }, `${String(n).padStart(4)}  `), text);
    const c0 = h("div", { class: "ddx-card ddx-c0" },
      h("div", { class: "t" }, h("span", {}, "The routing test"), evidenceButton(EV_TASKS.evidence)),
      h("p", {}, "On each dispatch an agent starts at ", h("b", {}, "llms.txt"), " and tries ten fixed CAO tasks. A task fails if it needs ", h("b", {}, "more than two hops"), " or any repository search."),
      h("pre", { class: "ddx-code" }, cl(268, "- more than two document hops are required;", "hot"), "\n", cl(269, "- fallback repository search is required;", "hot")),
      h("p", {}, evidenceButton(EV_GATES.evidence)));
    const c1 = h("div", { class: "ddx-card ddx-c1" },
      h("div", { class: "t" }, h("span", {}, `${NP} of ${NT} routed`), evidenceButton(EV_ISSUE.evidence)),
      h("p", {}, "Campaign authority, adding a campaign, worker authority and skill setup each reach a guide in ", h("b", {}, "one or two hops"), "."),
      h("p", {}, "These are the operator basics the CAO skill already routes."));
    const c2 = h("div", { class: "ddx-card ddx-c2" },
      h("div", { class: "t" }, h("span", {}, `${ND + NO} of ${NT} fail`), evidenceButton(EV_FALLBACK.evidence)),
      h("p", {}, h("b", {}, `${ND} dead ends`), ": the data model, Dashboard Language, Activity, hosted Redis and CLI authoring have ", h("b", {}, "no route from llms.txt"), ". The pages exist; only search finds them."),
      h("p", {}, h("b", {}, "Task 7"), " routes, but failure-routes.md still points at the retired CAO_ACTIVITY_* variables."));
    const c3 = h("div", { class: "ddx-card ddx-c3" },
      h("div", { class: "t" }, h("span", {}, "One tracker, no fixes"), evidenceButton(EV_ISSUE.evidence)),
      h("p", {}, "#20667 holds the result and four remediations. Its body was ", h("b", {}, "last edited Nov 22"), "."),
      h("p", {}, `${NR} runs in the month, ${NF} reported incomplete. At main on Dec 11, `, h("b", {}, `${FIXES} of ${REM}`), " remediations had landed; llms.txt still lacks every missing route."));
    const c4 = h("div", { class: "ddx-card ddx-c4" },
      h("div", { class: "t" }, h("span", {}, "The auditor disputes itself"), evidenceButton(EV_DISPUTE.evidence)),
      h("div", { class: "ddx-quote" }, "“The correct result is 3/10 (30%), with task 6 FAIL… The correction update was rejected by the one-update-per-run limit.”"),
      h("p", {}, "Nov 22 said the average is ", h("b", {}, `${AVG} hops`), ", not 1.5. Neither fix reached #20667. ", evidenceButton(EV_DISPUTE2.evidence)),
      h("pre", { class: "ddx-code" }, cl(120, "max: 1", "hot"), "  ", h("span", { class: "ln" }, "update-issue"), " ", evidenceButton(EV_UPDATE.evidence)),
      h("p", {}, h("span", { class: "srcn" }, "Reasons are agent-declared. Runs are dispatches, not work.")));

    const el = h("section", { class: "slide ddx", "data-step": "0" },
      h("header", {},
        kicker("Docs and discoverability · documentation-discoverability"),
        h("h2", {}, "Four of ten doc tasks route from llms.txt within two hops, and the auditor's own recount says three"),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11", values: [["tasks routed (Nov 22)", `${NP}/${NT}`], ["runs", NR], ["incomplete", NF], ["fixes at main", `${FIXES}/${REM}`]] })),
      map,
      h("div", { class: "ddx-side" }, tally, h("div", { class: "ddx-cards" }, c0, c1, c2, c3, c4)));

    const TOTAL = 4;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      "The test: an agent starts at llms.txt and must reach the answer to each of ten fixed CAO tasks within two document hops, with no repository search. Rows are the tasks; columns are llms.txt, hop 1, hop 2 and the two-hop budget.",
      `${NP} of ${NT} tasks route: campaign authority and worker authority through instructions.md, adding a campaign through add-campaign.md, and setup through SKILL.md and setup.md, all within two hops.`,
      `${ND + NO} fail. ${ND} stop at llms.txt with no route: the dashboard data model, Dashboard Language, Activity collection, hosted Redis and adding a CLI command; the pages exist but only search finds them. Task 7 routes in two hops, but failure-routes.md still lists the obsolete CAO_ACTIVITY_* and activity/ row.`,
      `One tracker issue, #20667, holds the result and four remediations. Its body was last edited November 22. Of ${NR} runs from November 12 to December 9, ${NF} reported incomplete. At main on December 11, ${FIXES} of ${REM} remediations had landed.`,
      `The twist: the auditor disputes its own published numbers. The November 22 run said average hops should be ${AVG}, not 1.5, and the December 9 run said task 6 fails, making the score 3 of 10. Both corrections were rejected because update-issue allows one update per run, so #20667 still says 4 of 10. These reasons are agent-declared and unverified.`,
    ];
    return {
      group: "docs",
      el,
      notes: `What: Each row is one of ten fixed tasks an agent must route from llms.txt within two document hops. ${NP} pass, ${ND} dead-end at llms.txt and one hits an obsolete reference; the strip below is the one tracker issue and the month's runs.\nWhy: Missing routes are cheap to add, yet by Dec 11 none of the four remediations had landed, and the auditor's own corrections never reached the issue because update-issue allows one update per run.\nWhen: Use this before trusting a self-reported score: check whether the worker can correct what it already published.\nMeasured: ${NR} runs of self-care-documentation-discoverability.lock.yml created 2026-11-11..2026-12-11 (${NF} ended incomplete with [aw] issues #20978, #21409, #22342), snapshot 2026-12-11. Task results from #20667, last body edit 2026-11-22T18:02Z. Remediations checked at main 4534fb5 on Dec 11. Dispute reasons are agent-declared. Runs are not work.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the documentation-discoverability worker ran ${NR} times. Its published audit in #20667 (last edited Nov 22) says ${NP} of ${NT} fixed CAO tasks route from llms.txt within two document hops; ${ND} have no llms.txt route and one hits an obsolete reference. None of the four remediations had landed at main by Dec 11. ${NF} runs ended incomplete, and two of them dispute the published numbers (average hops ${AVG}, and task 6 failing for 3 of 10), but update-issue allows one update per run, so the issue still says 4 of 10.`,
        blocks: [
          { type: "table", caption: "Ten tasks as published in #20667 (body last edited 2026-11-22)", columns: ["#", "Task", "Result", "Route", "Note"],
            rows: TASKS.map(([n, l, c, a, b, hops, note]) => [String(n), l, c === "p" ? `pass, ${hops} hop${hops > 1 ? "s" : ""}` : c === "d" ? "dead end" : "fail, obsolete reference", [a, b].filter(Boolean).join(" → ") || "none", note]) },
          { type: "table", caption: `Runs of self-care-documentation-discoverability.lock.yml (${NR}, 2026-11-11..2026-12-11)`, columns: ["Created (UTC)", "Outcome", "Run", "[aw] issue"],
            rows: RUNS.map(([iso, c, id, n]) => [iso.replace("T", " "), c === "s" ? "success" : "incomplete", String(id), n ? `#${n}` : ""]) },
          { type: "code", text: "# .github/workflows/self-care-documentation-discoverability.md\nsafe-outputs:\n  update-issue:\n    required-title-prefix: \"[self-care:documentation-discoverability] \"\n    body: true\n    max: 1" },
          { type: "text", text: `Disputes (agent-declared, unverified): #21409 (Nov 22) says average hops for passing tasks is ${AVG}, not 1.5, and the fallback count was not measured; #22342 (Dec 9) says task 6 fails, so the correct result is 3/10. Both say the correction was rejected by the one-update limit; #20667 has no body edit after Nov 22.` },
          { type: "text", text: "Limits: at main 4534fb5 on 2026-12-11, llms.txt has no route for the data model, Dashboard Language, Activity, Redis or configuration; failure-routes.md still has the CAO_ACTIVITY_* row; gh-cao.md does not link CONTRIBUTING.md. Runs are dispatches, not work." },
        ],
      },
      enter: dir => {
        el.classList.toggle("rm", D().reducedMotion());
        reset();
        show(dir < 0 ? TOTAL : 0);
      },
      leave: () => {},
      still: () => show(TOTAL),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
