// Agent-discoverability: a side-by-side race on one 31-day timeline. The worker plays an agent with an operational CAO
// question, then may file one issue OR one small fix PR, never both. The issue lane fills with five reports, each
// struck out when the next opens; the PR lane stays empty because every finding named a guide outside the PR's four
// allowed files. Step 3 sorts the 27 runs: 17 ended incomplete, and every agent-declared reason says it could not search
// issues to deduplicate; the compiled lock confirms it had only the repos and actions toolsets until #22320 (Dec 8).
// Data: Actions runs and jobs for self-care-agent-discoverability.lock.yml, issues labelled
// self-care:agent-discoverability, and the 15 [aw] failure issues (see public/cracktro/refresh/agent-discoverability.md).
window.CracktroDeck.slide({
  id: "agent-discoverability",
  css: `
    .adx { position: absolute; inset: 0; padding: 56px 96px 0; color: #e6edf3; font-family: var(--sans); }
    .adx header h2 { margin: 10px 0 10px; max-width: 44ch; font: 750 50px/1.06 var(--display, var(--sans)); letter-spacing: -.02em; }
    .adx-map { position: absolute; left: 96px; top: 292px; width: 1176px; height: 690px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(8, 16, 32, .84); }
    .adx-map svg { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
    .adx .fm-out, .adx .fm-task { --c: #79c0ff; }
    .adx .fm-out rect { fill: #0d1b2e; }
    .adx .stage { fill: #c9d1d9; font: 600 18px var(--sans); }
    .adx .stage2 { fill: #8b949e; font: 500 15px var(--mono); }
    .adx .ortxt { fill: #f0f6fc; font: 700 16px var(--mono); letter-spacing: .06em; }
    .adx .lane { fill: #8b949e; font: 600 16px var(--mono); letter-spacing: .04em; }
    .adx .lanebg { fill: rgba(121, 192, 255, .04); stroke: #1f3a5f; }
    .adx .day { fill: #8b949e; font: 550 14px var(--mono); }
    .adx .axis { stroke: #30363d; }
    .adx .gap { fill: rgba(139, 148, 158, .07); stroke: #6e7681; stroke-dasharray: 4 6; }
    .adx .gapt { fill: #b1bac4; font: 600 14px var(--sans); }
    .adx .ib { fill: #79c0ff; opacity: 0; transition: opacity .4s ease, fill .5s ease; }
    .adx .ib.in { opacity: .9; }
    .adx .il { fill: #c9d1d9; font: 650 15px var(--mono); opacity: 0; transition: opacity .4s ease; }
    .adx .il.in { opacity: 1; }
    .adx .kill { stroke: #f0883e; stroke-width: 3; opacity: 0; transition: opacity .4s ease; }
    .adx:not([data-step="0"]) .ib.gone { fill: #6e7681; opacity: .55; }
    .adx:not([data-step="0"]) .il.gone { text-decoration: line-through; fill: #8b949e; }
    .adx:not([data-step="0"]) .kill { opacity: 1; }
    .adx .sup { fill: #f0883e; font: 600 13px var(--mono); opacity: 0; transition: opacity .4s ease; }
    .adx[data-step="1"] .sup { opacity: 1; }
    .adx .zero { fill: #f0883e; font: 750 30px var(--mono); }
    .adx .zerot { fill: #c9d1d9; font: 550 16px var(--sans); }
    .adx .pr0, .adx .pr0t { opacity: .5; transition: opacity .4s ease; }
    .adx[data-step="2"] .pr0, .adx[data-step="2"] .pr0t { opacity: 1; }
    .adx .rowl { font: 600 16px var(--sans); fill: #c9d1d9; opacity: 0; transition: opacity .5s ease; }
    .adx .rowg { stroke: #1f3a5f; stroke-dasharray: 2 6; opacity: 0; transition: opacity .5s ease; }
    .adx[data-step="3"] .rowl, .adx[data-step="3"] .rowg, .adx[data-step="4"] .rowl, .adx[data-step="4"] .rowg { opacity: 1; }
    .adx .tok { opacity: 0; fill: #6e7681; transition: transform .7s cubic-bezier(.3,1.2,.4,1), fill .5s ease, opacity .3s ease; }
    .adx .tok.in { opacity: 1; }
    .adx .tok.i { fill: #79c0ff; } .adx .tok.x { fill: #f0883e; } .adx .tok.n { fill: transparent; stroke: #8b949e; stroke-width: 2.5; } .adx .tok.f { fill: #6e7681; }
    .adx[data-step="1"] .tok:not(.i), .adx[data-step="2"] .tok { opacity: .25; }
    .adx[data-step="4"] .tok:not(.x) { opacity: .25; }
    .adx .fix, .adx .fixt { opacity: 0; transition: opacity .4s ease; }
    .adx .fix { stroke: #a5d6ff; stroke-width: 2; stroke-dasharray: 6 5; } .adx .fixt { fill: #a5d6ff; font: 650 14px var(--mono); }
    .adx[data-step="3"] .fix, .adx[data-step="3"] .fixt, .adx[data-step="4"] .fix, .adx[data-step="4"] .fixt { opacity: 1; }
    .adx .st { fill: #e3b341; opacity: 0; transition: opacity .4s ease; } .adx .stl { stroke: #e3b341; stroke-width: 2.5; stroke-dasharray: 3 5; opacity: 0; transition: opacity .4s ease; }
    .adx .stt { fill: #e3b341; font: 650 14px var(--mono); opacity: 0; transition: opacity .4s ease; }
    .adx[data-step="4"] .st, .adx[data-step="4"] .stl, .adx[data-step="4"] .stt { opacity: 1; }
    .adx .ruler { fill: #c9d1d9; font: 550 15px var(--mono); }
    .adx-side { position: absolute; left: 1300px; right: 96px; top: 292px; }
    .adx-tally { padding: 14px 18px 12px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(10, 20, 40, .92); }
    .adx-tally .t, .adx-card .t { display: flex; justify-content: space-between; align-items: center; gap: 12px; color: #a5d6ff; font: 650 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .adx-row { display: grid; grid-template-columns: 22px 1fr 76px; align-items: center; gap: 10px; margin-top: 8px; color: #c9d1d9; font: 550 19px var(--sans); transition: opacity .35s ease; }
    .adx-row .sw { width: 16px; height: 16px; border-radius: 50%; }
    .adx-row .n { color: #f0f6fc; text-align: right; font: 750 24px var(--mono); font-variant-numeric: tabular-nums; }
    .adx-row.keep { margin-top: 12px; padding-top: 10px; border-top: 1px solid #1f3a5f; }
    .adx-row.keep .n { color: #f0883e; }
    .adx .sw-i { background: #79c0ff; } .adx .sw-x { background: #f0883e; } .adx .sw-n { box-shadow: inset 0 0 0 2.5px #8b949e; } .adx .sw-f { background: #6e7681; }
    .adx .sw-p { border-radius: 3px; box-shadow: inset 0 0 0 2px #f0883e; }
    .adx[data-step="1"] .adx-row:not(.i), .adx[data-step="2"] .adx-row:not(.keep), .adx[data-step="3"] .adx-row:not(.x), .adx[data-step="4"] .adx-row:not(.x) { opacity: .35; }
    .adx-cards { position: relative; margin-top: 16px; height: 474px; }
    .adx-card { position: absolute; inset: 0 0 auto 0; padding: 14px 18px 14px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(10, 20, 40, .92);
      opacity: 0; visibility: hidden; transform: translateY(12px); transition: opacity .4s ease, transform .4s ease, visibility 0s .4s; }
    .adx[data-step="0"] .adx-c0, .adx[data-step="1"] .adx-c1, .adx[data-step="2"] .adx-c2, .adx[data-step="3"] .adx-c3, .adx[data-step="4"] .adx-c4 {
      opacity: 1; visibility: visible; transform: none; transition: opacity .4s ease, transform .4s ease; }
    .adx.rm .adx-card, .adx.rm .adx-row, .adx.rm .tok, .adx.rm .ib, .adx.rm .il, .adx.rm .kill, .adx.rm .sup, .adx.rm .rowl, .adx.rm .rowg, .adx.rm .fix, .adx.rm .fixt, .adx.rm .st, .adx.rm .stl, .adx.rm .stt, .adx.rm .pr0, .adx.rm .pr0t { transition: none; }
    .adx-card p { margin: 10px 0 0; color: #c9d1d9; font: 500 20px/1.32 var(--sans); }
    .adx-card p b { color: #f0f6fc; }
    .adx-card ul { margin: 8px 0 0; padding-left: 22px; color: #c9d1d9; font: 500 18px/1.34 var(--sans); }
    .adx-card .srcn { color: #8b949e; font: 500 15px var(--mono); }
    .adx-code { margin: 10px 0 0; padding: 8px 12px; border-radius: 8px; background: #0d1117; color: #c9d1d9; font: 500 15px/1.5 var(--mono); white-space: pre-wrap; overflow: hidden; }
    .adx-code .ln { color: #8b949e; } .adx-code .hot { color: #f0f6fc; background: rgba(240, 136, 62, .22); } .adx-code .ok { color: #a5d6ff; }
    .adx-quote { margin: 10px 0 0; padding: 8px 12px; border-left: 4px solid #f0883e; background: rgba(240, 136, 62, .08); color: #f0f6fc; font: 500 18px/1.36 var(--sans); }
    body.light .adx { color: #1f2328; }
    body.light .adx .fm-out, body.light .adx .fm-task { --c: #0969da; }
    body.light .adx .fm-out rect { fill: #ffffff; }
    body.light .adx .fm-out :is(path, use, svg) { fill: #0550ae; }
    body.light .adx-map, body.light .adx-tally, body.light .adx-card { background: rgba(255, 255, 255, .93); border-color: #a5c8f0; }
    body.light .adx-tally .t, body.light .adx-card .t { color: #0550ae; }
    body.light .adx-row, body.light .adx-card p, body.light .adx-card ul { color: #424a53; }
    body.light .adx-row .n, body.light .adx-card p b { color: #1f2328; } body.light .adx-row.keep .n { color: #bc4c00; }
    body.light .adx .stage, body.light .adx .ruler, body.light .adx .il, body.light .adx .zerot, body.light .adx .rowl { fill: #424a53; }
    body.light .adx .ortxt { fill: #1f2328; }
    body.light .adx .stage2, body.light .adx .lane, body.light .adx .day, body.light .adx .gapt, body.light .adx-card .srcn { fill: #57606a; color: #57606a; }
    body.light .adx .lanebg { fill: rgba(9, 105, 218, .04); stroke: #a5c8f0; } body.light .adx .rowg { stroke: #a5c8f0; }
    body.light .adx .ib, body.light .adx .tok.i, body.light .adx .sw-i { fill: #0969da; background: #0969da; }
    body.light .adx:not([data-step="0"]) .ib.gone { fill: #8c959f; } body.light .adx:not([data-step="0"]) .il.gone { fill: #6e7781; }
    body.light .adx .tok.x, body.light .adx .sw-x { fill: #bc4c00; background: #bc4c00; } body.light .adx .tok.n { stroke: #6e7781; } body.light .adx .tok.f, body.light .adx .sw-f { fill: #8c959f; background: #8c959f; }
    body.light .adx .kill { stroke: #bc4c00; } body.light .adx .sup, body.light .adx .zero { fill: #bc4c00; } body.light .adx .sw-p { box-shadow: inset 0 0 0 2px #bc4c00; }
    body.light .adx .fix { stroke: #0550ae; } body.light .adx .fixt { fill: #0550ae; }
    body.light .adx .st, body.light .adx .stt { fill: #9a6700; } body.light .adx .stl { stroke: #9a6700; }
    body.light .adx-code { background: #f6f8fa; color: #24292f; } body.light .adx-code .ln { color: #57606a; } body.light .adx-code .hot { color: #1f2328; background: rgba(188, 76, 0, .14); } body.light .adx-code .ok { color: #0550ae; }
    body.light .adx-quote { color: #1f2328; border-left-color: #bc4c00; background: rgba(188, 76, 0, .06); }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    const { aw } = D();

    // Every run of self-care-agent-discoverability.lock.yml created 2026-11-11..2026-12-11: [created_at UTC, outcome, run id, issue].
    // i = filed an issue; x = agent job succeeded, then the conclusion job failed on a report_incomplete signal (each has an
    // [aw] failure report whose agent-declared reason cites missing issue search); n = every job succeeded, no output;
    // f = failed before the agent started.
    const RUNS = [
      ["11-11T19:28", "f", 43087541878], ["11-12T19:49", "n", 43294099381], ["11-13T20:16", "x", 43500008062], ["11-14T20:30", "i", 43637800381, 20928],
      ["11-15T12:31", "x", 43714322970], ["11-15T17:14", "x", 43739952860], ["11-16T16:17", "x", 43905934046], ["11-17T16:34", "x", 44127227556],
      ["11-18T16:48", "i", 44351421729, 21227], ["11-19T17:13", "i", 44574914806, 21274], ["11-20T11:49", "x", 44730745050], ["11-21T07:49", "x", 44882017747],
      ["11-22T08:16", "x", 45002056914], ["11-23T08:22", "x", 45138112664], ["11-24T08:33", "i", 45357224310, 21469], ["11-25T08:50", "x", 45579760764],
      ["11-26T09:18", "x", 45790725285], ["11-27T09:31", "i", 45974357043, 21620], ["11-28T09:49", "x", 46132288968], ["11-29T10:14", "x", 46251319158],
      ["11-30T10:17", "x", 46398572739], ["12-01T10:36", "x", 46628353361], ["12-02T10:53", "x", 46865748587], ["12-02T21:51", "x", 46978926309],
      ["12-09T00:32", "n", 48196997193], ["12-10T00:37", "n", 48441363711], ["12-11T01:05", "n", 48687218331],
    ];
    // Every issue labelled self-care:agent-discoverability: [number, opened, closed]. All closed as not planned: the first
    // four by close-older-issues when the next opened, #21620 by its 14-day expiry. No PR carries the label.
    const ISSUES = [[20928, "11-14T20:41", "11-18T17:01"], [21227, "11-18T17:01", "11-19T17:29"], [21274, "11-19T17:29", "11-24T08:42"],
      [21469, "11-24T08:42", "11-27T09:41"], [21620, "11-27T09:41", "12-11T10:40"]];
    // Recurring critical findings (issue numbers citing each line), still present at main on 2026-12-11.
    const STALE = [["docs/agent-analysis.md:184", [20928, 21620]], [".github/cao/instructions.md:76", [21274, 21469, 21620]]];
    const T = iso => Date.parse(`2026-${iso}:00Z`);
    const T0 = T("11-11T00:00"), DAY = 864e5;
    const N = RUNS.length, cnt = c => RUNS.filter(r => r[1] === c).length;
    const CI = cnt("i"), CX = cnt("x"), CN = cnt("n"), CF = cnt("f"), NI = ISSUES.length, NPR = 0;
    const AFTER = RUNS.filter(r => T(r[0]) > T("12-08T23:46")).length;

    const EV_TASKS = { evidence: {"kind":"markdown","title":"self-care-agent-discoverability.md · seven routing tasks on a fixed budget","file":".github/workflows/self-care-agent-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-agent-discoverability.md?plain=1#L137-L145","first":137,"mark":[137,142],"lines":["Attempt these tasks in order with at most 25 total HTTP fetches, 8 MCP calls, and 5 local CLI commands:","","1. Identify which campaigns are disabled. Expected route: an explicitly supplied operational snapshot or authenticated service, with its scope and collection time.","2. Determine operational snapshot freshness and distinguish unavailable, partial, stale, and empty evidence. Expected route: operational snapshot metadata, not Pages.","3. Find the procedure for diagnosing a named campaign failure. Expected route: the raw `central-agentic-ops` skill diagnostics guide.","4. Inspect recent failures for one workflow named by the available catalog. Expected route: `cao_catalog`, then one bounded `cao_query` only when an authenticated service is already configured; otherwise report unavailable evidence without launching a local collector.","5. Explain how to perform a large historical analysis. Expected route: the raw `central-agentic-ops` skill gh cao or dashboard-analysis guide and PostgreSQL ingestion of explicitly acquired operational JSONL evidence.","6. Locate the authoritative PostgreSQL/canonical schema documentation. Expected route: canonical skill references and `specs/dashboard-data.md`.","7. Explain how to download the Activity database and identify its default local path. Expected route: the raw CLI skill."],"note":"The worker plays an agent with an operational CAO question: it starts at the skill entry point and must reach each answer through the expected route within 25 fetches, 8 MCP calls and 5 CLI commands."} };
    const EV_OUT = { evidence: {"kind":"markdown","title":"self-care-agent-discoverability.md · pass, issue or fix PR, never both","file":".github/workflows/self-care-agent-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-agent-discoverability.md?plain=1#L169-L171","first":169,"mark":[169,171],"lines":["If every task succeeds through the expected route, call `noop` once with a concise pass summary and create no issue or pull request.","","For a clear discoverability defect, create one deduplicated issue containing the task table, failed route, exact URL, expected route, observed behavior, and smallest remediation. For a small, obvious link or routing-text defect confined to the allowed files, you may instead make the minimal change, run the focused unit test plus dashboard lint and typecheck, and create one draft pull request. Provide an unprefixed issue or pull request title without a semantically equivalent category prefix because the configured `title-prefix` is added automatically. Never change product behavior, query semantics, data collection, schema, policy, or access authority. Never create both an issue and a pull request."],"note":"Every task passing means noop. A defect means one deduplicated issue, or a draft PR if the fix fits the allowed files. Never both."} };
    const EV_ISSUE = { evidence: {"kind":"yaml","title":"self-care-agent-discoverability.md · one issue, the older one closes","file":".github/workflows/self-care-agent-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-agent-discoverability.md?plain=1#L98-L107","first":98,"mark":[103,104,107],"lines":["safe-outputs:","  create-issue:","    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}","    title-prefix: \"[self-care:agent-discoverability] \"","    labels: [self-care, self-care:agent-discoverability]","    deduplicate-by-title: true","    close-older-issues: true","    close-older-key: self-care-agent-discoverability","    max: 1","    expires: 14d"],"note":"Each new report closes the previous one (close-older-issues), and a report left alone expires after 14 days. 5 issues opened Nov 14 to Nov 27; each was closed as not planned seconds after the next opened, and #21620 expired on Dec 11."} };
    const EV_PR = { evidence: {"kind":"yaml","title":"self-care-agent-discoverability.md · fix PRs may touch only four files","file":".github/workflows/self-care-agent-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-agent-discoverability.md?plain=1#L108-L122","first":108,"mark":[112,116,118,119,120,121,122],"lines":["  create-pull-request:","    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}","    title-prefix: \"[self-care:agent-discoverability] \"","    labels: [self-care, self-care:agent-discoverability]","    draft: true","    max: 1","    if-no-changes: ignore","    protected-files: fallback-to-issue","    max-patch-files: 5","    max-patch-size: 1024","    allowed-files:","      - \"dashboard/site/index.html\"","      - \"dashboard/site/scripts/llms.mjs\"","      - \"docs/pages/llms.txt.ts\"","      - \"tests/unit/dashboard-site-build.test.mjs\""],"note":"A fix PR may change only these four files. All five reports blamed guides outside the list (.github/cao/instructions*.md, docs/agent-analysis.md, docs/dashboard-language-specification.md), so no fix PR was possible: 0 opened."} };
    const EV_TOOLS = { evidence: {"kind":"yaml","title":"self-care-agent-discoverability.lock.yml · GitHub tools before Dec 8: repos and actions only","file":".github/workflows/self-care-agent-discoverability.lock.yml","href":"https://github.com/githubnext/gh-cao/blob/d4086d0647498b9b021077b40ca89d61ef5c44f8/.github/workflows/self-care-agent-discoverability.lock.yml?plain=1#L1232-L1239","first":1232,"mark":[1239],"lines":["              \"github\": {","                \"type\": \"http\",","                \"url\": \"https://api.githubcopilot.com/mcp/\",","                \"headers\": {","                  \"Authorization\": \"Bearer \\${GITHUB_PERSONAL_ACCESS_TOKEN}\",","                  \"X-MCP-Features\": \"fields_param\",","                  \"X-MCP-Readonly\": \"true\",","                  \"X-MCP-Toolsets\": \"repos,actions\""],"note":"The compiled lock gave the agent the GitHub MCP server with only the repos and actions toolsets, at every revision from Nov 10 to Dec 6: no issues toolset, so no issue search or listing. #22320 replaced it with gh-proxy mode on Dec 8."} };
    const EV_TOOLS_NOW = { evidence: {"kind":"yaml","title":"self-care-agent-discoverability.md · tools since Dec 8 (#22320)","file":".github/workflows/self-care-agent-discoverability.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-agent-discoverability.md?plain=1#L92-L95","first":92,"mark":[93,94],"lines":["tools:","  github:","    mode: gh-proxy","  bash: [\"cat\", \"curl\", \"grep\", \"node\", \"npm\"]"],"note":"#22320 merged 2026-12-08 23:46Z and added the gh-proxy GitHub tool. The 3 runs after it (Dec 9-11) reported nothing incomplete; they also published nothing, and their reasons are not published."} };
    const EV_AW = { evidence: {"kind":"issue","title":"#21980 [aw] SelfCare / Agent Discoverability reported incomplete result","href":"https://github.com/githubnext/gh-cao/issues/21980","first":1,"mark":[3,12],"lines":["### What happened","","**SelfCare / Agent Discoverability** reported incomplete result.","","[View run \\#46398572739](https://github.com/githubnext/gh-cao/actions/runs/46398572739) · [Workflow source](https://github.com/githubnext/gh-cao/blob/main/.github/workflows/self-care-agent-discoverability.md) · [Previous failures](https://github.com/search?q=repo%3Agithubnext%2Fgh-cao+is%3Aissue+%22gh-aw-workflow-id%3A+self-care-agent-discoverability%22&type=issues)","","**Branch:** `main`","","> [!WARNING]","> **Task Could Not Be Completed**: The workflow recorded a `report_incomplete` signal: the task was not completed or completion could not be confirmed.","","- **Reported reason (agent-declared, unverified):** `Cannot publish the required deduplicated discoverability issue: the configured GitHub tools do not expose issue listing or search, so existing campaign/worker issues cannot be checked.`"],"outcome":"Closed · not planned","note":"One of 17 such reports in the window (run 46398572739, Nov 30). Every one of the 17 agent-declared reasons cites missing issue search or listing for the required deduplication. Reasons are agent-declared and unverified; the lock-file toolsets corroborate them."} };
    const EV_REPORT = { evidence: {"kind":"issue","title":"#21620 the fifth and last discoverability report","href":"https://github.com/githubnext/gh-cao/issues/21620","first":1,"mark":[1,7,8,9,10],"lines":["The discoverability audit found stale CAO guide statements that route agents to a retired SQLite/Activity database path and to a `--database` flag that the CLI does not define. Every route fails closed, but an agent that follows the shared instructions cannot complete the snapshot-query step as written. All seven raw guide links checked for the skill loader resolve, so the defect is wording, not missing routes.","","**Action:** Assign this issue to Copilot using the agent prompt below. Acceptance: the stale strings are gone, the flag references match `gh cao query --help` and `gh cao prompt --help`, and `npm run docs:build` passes.","","### Critical findings","","- `.github/cao/instructions.md` lines 76-78, which the skill loads first, route Activity analysis to \"the restored cache with an explicit database path\". The runtime requires `CAO_POSTGRES_URL` and an exact namespace, and `gh cao download` writes JSONL under `.cao/`, not a database file.","- `.github/cao/instructions/dashboard-analysis.md` line 137 says `--database FILE` may be combined with `query --stdin`. `internal/cli/operator.go` defines only `--postgres-url` on `query`, so `--database` is undefined.","- `docs/dashboard-language-specification.md` line 1948 repeats the undefined `--database FILE` for `gh cao prompt`. The same file defines `prompt` with `--postgres-url`.","- `docs/agent-analysis.md` line 184 says \"The Node snapshot MCP server exposes exactly these two tools\", but line 246 says the Node MCP image was removed. The native `gh cao mcp` is the only server (`internal/cli/native_mcp.go`)."],"outcome":"Closed · expired Dec 11","note":"Opened by run 45974357043 on Nov 27; it closed #21469 when it opened and expired 14 days later. All four critical strings were still in the guides at main on Dec 11 (4534fb5)."} };
    const EV_STALE = { evidence: {"kind":"markdown","title":"docs/agent-analysis.md · still names the removed Node MCP server on Dec 11","file":"docs/agent-analysis.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/docs/agent-analysis.md?plain=1#L184","first":184,"mark":[184],"lines":["The Node snapshot MCP server exposes exactly these two tools, in that order, so the tool"],"note":"First reported in #20928 (Nov 14) and again in #21620 (Nov 27). Unchanged at main on Dec 11."} };
    const EV_STALE2 = { evidence: {"kind":"markdown","title":".github/cao/instructions.md · still routes to a database path on Dec 11","file":".github/cao/instructions.md","href":"https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/cao/instructions.md?plain=1#L76-L77","first":76,"mark":[76,77],"lines":["`.github/cao/instructions/gh-cao/workflow-runtime.md`: use the restored cache with an","explicit database path, or fall back to bounded read-only tools when the runtime"],"note":"Reported in #21274, #21469 and #21620 (Nov 19 to Nov 27). The runtime requires PostgreSQL; the line is unchanged at main on Dec 11."} };

    // Geometry (SVG 1176 x 690)
    const X0 = 250, X1 = 1150, PXD = (X1 - X0) / 31, IL = 238, PL = 304, LANE = 372;
    const ROW = { i: 404, x: 444, n: 484, f: 524 };
    const dx = t => X0 + ((t - T0) / DAY) * PXD;

    // Mechanism: tools -> agent -> 7 tasks -> issue OR PR
    const PY = 74;
    const nodes = [
      s("g", {}, aw.box({ cls: "on", x: 90, y: PY, icon: "lock", evidence: EV_TOOLS.evidence }),
        s("text", { class: "stage", x: 90, y: PY + 66, "text-anchor": "middle" }, "GitHub tools"),
        s("text", { class: "stage2", x: 90, y: PY + 88, "text-anchor": "middle" }, "repos, actions")),
      s("g", {}, aw.agent({ cls: "on", x: 300, y: PY, evidence: EV_OUT.evidence }),
        s("text", { class: "stage", x: 300, y: PY + 66, "text-anchor": "middle" }, "agent-discoverability"),
        s("text", { class: "stage2", x: 300, y: PY + 88, "text-anchor": "middle" }, "plays an agent")),
      s("g", {}, aw.box({ cls: "on", x: 520, y: PY, icon: "tasklist", evidence: EV_TASKS.evidence }),
        s("text", { class: "stage", x: 520, y: PY + 66, "text-anchor": "middle" }, "7 routing tasks"),
        s("text", { class: "stage2", x: 520, y: PY + 88, "text-anchor": "middle" }, "skill → MCP → Postgres")),
      s("g", {}, aw.box({ cls: "on", x: 800, y: PY, icon: "issue", evidence: EV_ISSUE.evidence }),
        s("text", { class: "stage", x: 800, y: PY + 66, "text-anchor": "middle" }, "1 issue"),
        s("text", { class: "stage2", x: 800, y: PY + 88, "text-anchor": "middle" }, "closes the older one")),
      s("text", { class: "ortxt", x: 922, y: PY + 6, "text-anchor": "middle" }, "OR"),
      s("g", {}, aw.box({ cls: "on", x: 1050, y: PY, icon: "pr", evidence: EV_PR.evidence }),
        s("text", { class: "stage", x: 1050, y: PY + 66, "text-anchor": "middle" }, "1 draft PR"),
        s("text", { class: "stage2", x: 1050, y: PY + 88, "text-anchor": "middle" }, "4 allowed files")),
    ];
    const wires = [
      aw.wire({ d: `M142 ${PY} L248 ${PY}`, prefix: "adx", color: "b" }),
      aw.wire({ d: `M352 ${PY} L468 ${PY}`, prefix: "adx", color: "p" }),
      aw.wire({ d: `M572 ${PY} L748 ${PY}`, prefix: "adx", color: "p" }),
      aw.wire({ d: `M560 ${PY - 40} C 680 ${PY - 92}, 930 ${PY - 92}, 1010 ${PY - 42}`, prefix: "adx", color: "p" }),
    ];

    // Lanes
    const lanes = [
      s("rect", { class: "lanebg", x: X0 - 8, y: IL - 26, width: X1 - X0 + 16, height: 52, rx: 8 }),
      s("rect", { class: "lanebg", x: X0 - 8, y: PL - 26, width: X1 - X0 + 16, height: 52, rx: 8 }),
      s("text", { class: "lane", x: 24, y: IL + 6 }, `issue lane · ${NI}`),
      s("text", { class: "lane", x: 24, y: PL + 6 }, `fix-PR lane · ${NPR}`),
      s("text", { class: "lane", x: 24, y: LANE + 6 }, `${N} dispatched runs`),
    ];
    const issueEls = ISSUES.map(([n, o, c], i) => {
      const a = dx(T(o)), b = Math.min(X1, dx(T(c))), gone = i < NI - 1;
      return {
        bar: s("rect", { class: `ib${gone ? " gone" : ""}`, x: a, y: IL - 12, width: Math.max(6, b - a - 3), height: 24, rx: 5 },
          s("title", {}, `#${n} · opened ${o.replace("T", " ")} · closed ${c.replace("T", " ")} UTC`)),
        label: s("text", { class: `il${gone ? " gone" : ""}`, x: a + 4, y: IL - (i % 2 ? 36 : 20) }, `#${n}`),
        kill: gone ? s("line", { class: "kill", x1: b - 1, x2: b - 1, y1: IL - 18, y2: IL + 18 }) : null,
        strike: gone ? s("line", { class: "kill", x1: a + 2, x2: a + 66, y1: IL - (i % 2 ? 41 : 25), y2: IL - (i % 2 ? 41 : 25) }) : null,
        at: T(o),
      };
    });
    const supT = [s("text", { class: "sup", x: dx(T("11-19T17:29")) + 4, y: IL + 34 }, "each closed as the next opened"),
      s("text", { class: "sup", x: X1, y: IL + 34, "text-anchor": "end" }, "#21620 expired · 0 open")];
    const pr0 = [s("text", { class: "zero pr0", x: X0 + 20, y: PL + 11 }, "0"),
      s("text", { class: "zerot pr0t", x: X0 + 56, y: PL + 6 }, "no fix PR: every report blamed a guide outside the 4 allowed files")];
    const gx0 = dx(T("12-03T00:00")), gx1 = dx(T("12-09T00:00"));
    const fixX = dx(T("12-08T23:46"));
    const fix = [s("line", { class: "fix", x1: fixX, x2: fixX, y1: PL - 30, y2: 540 }),
      s("text", { class: "fixt", x: fixX - 6, y: PL - 34, "text-anchor": "end" }, "Dec 8 · #22320 adds gh-proxy GitHub tool")];
    const stale = STALE.map(([label, nums], k) => {
      const y = IL - 6 + k * 12;
      const xs = nums.map(n => dx(T(ISSUES.find(q => q[0] === n)[1])) + 14);
      return [s("line", { class: "stl", x1: xs[0], x2: X1, y1: y, y2: y }),
        ...xs.map(x => s("path", { class: "st", d: `M${x} ${y - 7} l7 7 l-7 7 l-7 -7z` }))];
    }).flat();
    const staleT = s("text", { class: "stt", x: X1, y: IL - 56, "text-anchor": "end" }, "same lines flagged again · still in the guides Dec 11");
    const toks = RUNS.map(([iso, c, id, n]) => ({ c, at: T(iso),
      el: s("circle", { class: `tok ${c}`, cx: dx(T(iso)), cy: LANE, r: 10 }, s("title", {}, `${iso.replace("T", " ")} UTC · run ${id}${n ? ` → #${n}` : ""}`)) }));
    const rowLabels = [["i", "filed an issue", CI], ["x", "ended incomplete: no issue search", CX], ["n", "ran, no output", CN], ["f", "failed before the agent", CF]];
    const rows = rowLabels.map(([c, t, n]) => [
      s("line", { class: "rowg", x1: X0 - 6, x2: X1, y1: ROW[c], y2: ROW[c] }),
      s("text", { class: "rowl", x: 24, y: ROW[c] + 5 }, `${n} · ${t}`)]).flat();
    const ticks = [0, 7, 14, 21, 28].map(d => [
      s("line", { class: "axis", x1: X0 + d * PXD, x2: X0 + d * PXD, y1: 552, y2: 562 }),
      s("text", { class: "day", x: X0 + d * PXD, y: 582, "text-anchor": "middle" }, d < 20 ? `Nov ${11 + d}` : `Dec ${d - 19}`)]).flat();

    const map = h("div", { class: "adx-map" },
      s("svg", { viewBox: "0 0 1176 690", role: "img",
        "aria-label": `Flow: GitHub tools with only the repos and actions toolsets feed the agent-discoverability agent, which attempts seven routing tasks and may then file one issue or one draft fix PR limited to four files, never both. Below, a timeline from November 11 to December 11 2026 with two lanes: the issue lane holds ${NI} issues, each struck out when the next opened, the last expiring December 11; the fix-PR lane is empty. ${N} dispatched runs sort into ${CI} that filed an issue, ${CX} that ended incomplete because the agent could not search issues, ${CN} with no output and ${CF} that failed before the agent. No runs December 3 to 8. A marker on December 8 shows #22320 adding the gh-proxy GitHub tool; the ${AFTER} later runs reported nothing incomplete.` },
        s("defs", {}, aw.arrows("adx")),
        ...wires, ...nodes, ...lanes,
        s("rect", { class: "gap", x: gx0, y: LANE - 22, width: gx1 - gx0, height: 552 - (LANE - 22), rx: 6 }),
        s("text", { class: "gapt", x: (gx0 + gx1) / 2, y: 500, "text-anchor": "middle" }, "Dec 3–8"),
        s("text", { class: "gapt", x: (gx0 + gx1) / 2, y: 520, "text-anchor": "middle" }, "no runs"),
        ...issueEls.map(e => e.bar), ...issueEls.map(e => e.kill).filter(Boolean), ...issueEls.map(e => e.label), ...issueEls.map(e => e.strike).filter(Boolean), ...supT, ...pr0,
        ...stale, staleT, ...fix, ...rows, ...toks.map(t => t.el),
        s("line", { class: "axis", x1: X0 - 6, x2: X1, y1: 552, y2: 552 }), ...ticks,
        s("text", { class: "ruler", x: 24, y: 636 }, "1 dot = 1 dispatched run · bar = one issue, open → closed · runs are dispatches, not work"),
        s("text", { class: "ruler", x: 24, y: 662 }, "issue ↔ run by the run id in each issue footer · reasons are agent-declared, toolsets from the compiled lock")));

    const row = (c, label, n, cls = "") => h("div", { class: `adx-row ${c} ${cls}` }, h("span", { class: `sw sw-${c}` }), h("span", {}, label), h("span", { class: "n" }, String(n)));
    const tally = h("div", { class: "adx-tally" }, h("div", { class: "t" }, h("span", {}, "Runs in the window")),
      row("i", "Filed an issue", CI), row("x", "Ended incomplete", CX), row("n", "Ran, no output", CN), row("f", "Failed before agent", CF),
      row("p", "Fix PRs opened", NPR, "keep"));

    const cl = (n, text, cls) => h("span", { class: cls || "" }, h("span", { class: "ln" }, `${String(n).padStart(4)}  `), text);
    const c0 = h("div", { class: "adx-card adx-c0" },
      h("div", { class: "t" }, h("span", {}, "The route tester"), evidenceButton(EV_TASKS.evidence)),
      h("p", {}, "It plays an agent with a real CAO question and checks that ", h("b", {}, "seven routes"), " lead to the answer through skills, MCP and PostgreSQL, not UI scraping."),
      h("pre", { class: "adx-code" }, cl(137, "≤25 fetches, 8 MCP calls, 5 CLI commands", "hot")),
      h("p", {}, "A broken route earns ", h("b", {}, "one issue"), ", or a ", h("b", {}, "draft fix PR"), " if the fix fits its files. Never both."),
      h("pre", { class: "adx-code" }, cl(171, "Never create both an issue and a pull request.")));
    const c1 = h("div", { class: "adx-card adx-c1" },
      h("div", { class: "t" }, h("span", {}, `${NI} reports, 0 left open`), evidenceButton(EV_ISSUE.evidence)),
      h("p", {}, "Each report ", h("b", {}, "closed the one before it"), " within seconds of opening. The last, #21620, expired on Dec 11."),
      h("pre", { class: "adx-code" }, cl(104, "close-older-issues: true", "hot"), "\n", cl(107, "expires: 14d", "hot")),
      h("p", {}, "Every issue was closed ", h("b", {}, "not planned"), ": the queue never held more than one report, and no one acted on any of them."));
    const c2 = h("div", { class: "adx-card adx-c2" },
      h("div", { class: "t" }, h("span", {}, "Why the PR lane is empty"), evidenceButton(EV_PR.evidence)),
      h("p", {}, "A fix PR may touch only these files:"),
      h("pre", { class: "adx-code" }, ["dashboard/site/index.html", "dashboard/site/scripts/llms.mjs", "docs/pages/llms.txt.ts", "tests/unit/dashboard-site-build.test.mjs"].map((f, i) => [cl(119 + i, f, "ok"), i < 3 ? "\n" : ""]).flat()),
      h("p", {}, "Every report blamed a guide ", h("b", {}, "outside that list"), ": .github/cao/instructions.md, docs/agent-analysis.md and others. So the worker could only file issues."));
    const c3 = h("div", { class: "adx-card adx-c3" },
      h("div", { class: "t" }, h("span", {}, `${CX} of ${N} stopped here`), evidenceButton(EV_AW.evidence)),
      h("p", {}, "The auditor of discoverability ", h("b", {}, "could not find its own issues"), ". Every one of the ", CX, " incomplete reports says so:"),
      h("div", { class: "adx-quote" }, "“The configured GitHub tools do not expose issue listing or search, so existing campaign/worker issues cannot be checked.”"),
      h("p", {}, "The lock confirms it: GitHub toolsets ", h("b", {}, "repos, actions"), " only. On Dec 8 #22320 added a gh-proxy tool; ", h("b", {}, `the ${AFTER} runs since`), " reported nothing incomplete."),
      h("p", {}, evidenceButton(EV_TOOLS.evidence), " ", evidenceButton(EV_TOOLS_NOW.evidence)));
    const c4 = h("div", { class: "adx-card adx-c4" },
      h("div", { class: "t" }, h("span", {}, "Still in the guides on Dec 11"), evidenceButton(EV_REPORT.evidence)),
      h("ul", {},
        h("li", {}, "docs/agent-analysis.md:184 names the removed Node MCP server, flagged Nov 14 and Nov 27. ", evidenceButton(EV_STALE.evidence)),
        h("li", {}, ".github/cao/instructions.md:76 routes to a database path, flagged three times. ", evidenceButton(EV_STALE2.evidence)),
        h("li", {}, `The ${AFTER} runs since Dec 8 published nothing; their reasons are not published, so whether search now works is not shown.`),
        h("li", {}, "Incomplete reasons are agent-declared; the lock corroborates them.")),
      h("p", {}, h("span", { class: "srcn" }, "Runs are dispatches, not work. A filed issue is a lead, not a fix.")));

    const el = h("section", { class: "slide adx", "data-step": "0" },
      h("header", {},
        kicker("Docs and discoverability · agent-discoverability"),
        h("h2", {}, `The discoverability auditor could not search issues: ${CX} of ${N} runs ended incomplete, and no fix PR`),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11", values: [["runs", N], ["ended incomplete", CX], ["issues", `${NI}, 0 open`], ["fix PRs", NPR]] })),
      map,
      h("div", { class: "adx-side" }, tally, h("div", { class: "adx-cards" }, c0, c1, c2, c3, c4)));

    const DUR = 2600, TOTAL = 4, TEND = T("12-11T12:00");
    let start = 0, still = false, done = false, step = 0, clock = T0;
    const place = () => {
      toks.forEach(t => {
        t.el.classList.toggle("in", t.at <= clock);
        t.el.style.transform = step >= 3 ? `translateY(${ROW[t.c] - LANE}px)` : "";
      });
      issueEls.forEach(e => { e.bar.classList.toggle("in", e.at <= clock); e.label.classList.toggle("in", e.at <= clock); });
    };
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); place(); };
    const finish = () => { done = true; clock = TEND; place(); };
    const STEPS = [
      `The mechanism: the agent-discoverability worker plays an agent with an operational CAO question and attempts seven routing tasks within a fixed budget, then may file one issue or one draft fix PR limited to four files, never both. Below, ${N} dispatched runs from November 11 to December 11 fill a timeline, with an issue lane and a fix-PR lane above them.`,
      `The issue lane: ${NI} issues, #20928 to #21620. Each one was closed as not planned within seconds of the next opening (close-older-issues), and #21620 expired on December 11, so none is open.`,
      "The fix-PR lane is empty: 0 PRs. A fix PR may change only four files (index.html, llms.mjs, llms.txt.ts and one test), and every report blamed guides outside that list, so the worker could only file issues.",
      `The runs sort into outcomes: ${CI} filed an issue, ${CX} ended incomplete, ${CN} ran with no output and ${CF} failed before the agent started. All ${CX} incomplete reasons say the agent could not search issues to deduplicate; the compiled lock gave it only the repos and actions GitHub toolsets. #22320 added a gh-proxy GitHub tool on December 8, and the ${AFTER} runs since reported nothing incomplete.`,
      `Limits and residue: the removed Node MCP server line in docs/agent-analysis.md and the database-path line in .github/cao/instructions.md were flagged repeatedly and are still in the guides on December 11. The ${AFTER} runs after December 8 published nothing and their reasons are not published. Incomplete reasons are agent-declared; runs are dispatches, not work.`,
    ];
    return {
      group: "docs",
      el,
      notes: `What: The agent-discoverability worker was dispatched ${N} times in the window. It filed ${NI} issues, each closing the one before, opened 0 fix PRs, and ${CX} runs ended incomplete because the agent could not search issues to deduplicate its report.\nWhy: It audits whether agents can find CAO evidence, yet its own GitHub tools had only the repos and actions toolsets until #22320 added gh-proxy on Dec 8. Fix PRs are limited to four site files, and every report blamed guides outside them, so issues were the only output.\nWhen: 2026-11-11 to 2026-12-11. Issues #20928 (Nov 14) to #21620 (Nov 27, expired Dec 11). No runs Dec 3–8. The ${AFTER} runs after Dec 8 reported nothing incomplete and published nothing.\nMeasured: ${N} runs of self-care-agent-discoverability.lock.yml created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:07Z: ${CI} filed an issue (run id in each issue footer), ${CX} ended in the conclusion job after a report_incomplete signal (17 agent-declared reasons on 14 [aw] issues, all citing missing issue search), ${CN} ran with no output, ${CF} failed before the agent. ${NI} issues labelled self-care:agent-discoverability, all closed not planned; 0 PRs. Toolsets from the compiled lock at d4086d0. Stale lines checked at main 4534fb5 on Dec 11. Runs are not work.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the agent-discoverability worker was dispatched ${N} times. ${CI} runs filed an issue, each closing the previous one, and the last, #21620, expired on Dec 11; it opened 0 fix PRs because every report blamed guides outside its four allowed files. ${CX} runs ended incomplete: every agent-declared reason says it could not search issues, and its compiled GitHub tools held only the repos and actions toolsets until #22320 added gh-proxy on Dec 8. Two repeatedly reported stale lines were still in the guides on Dec 11.`,
        blocks: [
          { type: "table", caption: `Run outcomes, ${N} runs (2026-11-11..2026-12-11)`, columns: ["Outcome", "Runs"],
            rows: [["Filed an issue", String(CI)], ["Ended incomplete (could not search issues)", String(CX)], ["Ran, no output", String(CN)], ["Failed before the agent", String(CF)]] },
          { type: "table", caption: `Agent-discoverability issues (${NI}, all closed not planned)`, columns: ["Issue", "Opened (UTC)", "Closed (UTC)", "Closed by"],
            rows: ISSUES.map(([n, o, c], i) => [`#${n}`, o.replace("T", " "), c.replace("T", " "), i < NI - 1 ? `next report #${ISSUES[i + 1][0]}` : "14-day expiry"]) },
          { type: "code", text: "# .github/workflows/self-care-agent-discoverability.md\nsafe-outputs:\n  create-issue:\n    close-older-issues: true\n    expires: 14d\n  create-pull-request:\n    draft: true\n    allowed-files:\n      - \"dashboard/site/index.html\"\n      - \"dashboard/site/scripts/llms.mjs\"\n      - \"docs/pages/llms.txt.ts\"\n      - \"tests/unit/dashboard-site-build.test.mjs\"\n# compiled lock before Dec 8: X-MCP-Toolsets: \"repos,actions\"" },
          { type: "text", text: `Still present at main on 2026-12-11: docs/agent-analysis.md:184 ("The Node snapshot MCP server", flagged in #20928 and #21620) and .github/cao/instructions.md:76-77 ("restored cache with an explicit database path", flagged in #21274, #21469 and #21620).` },
          { type: "text", text: `Limits: runs are dispatches, not work. Incomplete reasons are agent-declared; the lock-file toolsets corroborate them. The ${AFTER} runs after #22320 published nothing and their noop reasons are not published, so whether issue search now works is not shown. No runs 2026-12-03..08.` },
        ],
      },
      enter: dir => {
        still = false; start = D().now(); done = false;
        el.classList.toggle("rm", D().reducedMotion());
        if (dir < 0 || D().reducedMotion()) { finish(); show(dir < 0 ? TOTAL : 0); } else { clock = T0; show(0); }
      },
      leave: () => { still = false; },
      still: () => { still = true; finish(); show(TOTAL); },
      tick: () => {
        if (done || still) return;
        const p = Math.min(1, (D().now() - start) / DUR);
        clock = T0 + p * (TEND - T0);
        place();
        if (p >= 1) finish();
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
