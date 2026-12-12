// Docs-maintainer: a transform pipeline (merged code PR -> agent -> docs drift -> validate -> one draft PR) over a
// 31-day timeline. Each of the 28 dispatched runs is a dot; open docs-maintainer PRs are bars above them. Step 1 sorts
// the dots into outcome rows, and the six skipped runs fall exactly under the two PRs that were still open, which is
// the skip-if-match gate at work. Step 2 follows #20651 -> #21158 (drift lived 5.2 days); step 3 shows all 14 PRs
// merged, median +6/-2, median 7.2 h. Data: Actions runs and jobs for self-care-docs-maintainer.lock.yml, PRs labelled
// self-care:docs-maintainer (see public/cracktro/refresh/docs-maintainer.md).
window.CracktroDeck.slide({
  id: "docs-maintainer",
  css: `
    .dmx { position: absolute; inset: 0; padding: 56px 96px 0; color: #e6edf3; font-family: var(--sans); }
    .dmx header h2 { margin: 10px 0 10px; max-width: 40ch; font: 750 52px/1.06 var(--display, var(--sans)); letter-spacing: -.02em; }
    .dmx-map { position: absolute; left: 96px; top: 292px; width: 1176px; height: 690px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(8, 16, 32, .84); }
    .dmx-map svg { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
    .dmx .fm-out, .dmx .fm-task { --c: #79c0ff; }
    .dmx .stage { fill: #c9d1d9; font: 600 18px var(--sans); }
    .dmx .stage2 { fill: #8b949e; font: 500 15px var(--mono); }
    .dmx .lane { fill: #8b949e; font: 600 16px var(--mono); letter-spacing: .06em; }
    .dmx .rowl { font: 600 17px var(--sans); opacity: 0; transition: opacity .5s ease; }
    .dmx .rowg { stroke: #1f3a5f; stroke-dasharray: 2 6; opacity: 0; transition: opacity .5s ease; }
    .dmx:not([data-step="0"]) .rowl, .dmx:not([data-step="0"]) .rowg { opacity: 1; }
    .dmx .day { fill: #8b949e; font: 550 14px var(--mono); }
    .dmx .axis { stroke: #30363d; }
    .dmx .gap { fill: rgba(139, 148, 158, .07); stroke: #6e7681; stroke-dasharray: 4 6; }
    .dmx .gapt { fill: #b1bac4; font: 600 15px var(--sans); }
    .dmx .bar { fill: #79c0ff; opacity: .85; transition: opacity .4s ease; }
    .dmx .span { fill: rgba(121, 192, 255, .1); stroke: #79c0ff; stroke-dasharray: 3 5; opacity: 0; transition: opacity .5s ease; }
    .dmx[data-step="1"] .span { opacity: 1; }
    .dmx .tok { opacity: 0; fill: #6e7681; transition: transform .7s cubic-bezier(.3,1.2,.4,1), fill .5s ease, opacity .3s ease; }
    .dmx .tok.in { opacity: 1; }
    .dmx:not([data-step="0"]) .tok.m { fill: #79c0ff; } .dmx:not([data-step="0"]) .tok.n { fill: #a5d6ff; fill-opacity: .45; stroke: #a5d6ff; stroke-width: 2; }
    .dmx:not([data-step="0"]) .tok.s { fill: #e3b341; } .dmx:not([data-step="0"]) .tok.f { fill: #f85149; }
    .dmx[data-step="2"] .tok:not(.ex), .dmx[data-step="2"] .bar:not(.ex) { opacity: .18; }
    .dmx[data-step="3"] .tok:not(.m) { opacity: .18; }
    .dmx .drift, .dmx .driftt, .dmx .src { opacity: 0; transition: opacity .4s ease; }
    .dmx .drift { stroke: #e3b341; stroke-width: 3; fill: none; }
    .dmx .driftt { fill: #e3b341; font: 700 17px var(--mono); }
    .dmx .src { fill: #e3b341; }
    .dmx[data-step="2"] .drift, .dmx[data-step="2"] .driftt, .dmx[data-step="2"] .src { opacity: 1; }
    .dmx .ruler { fill: #c9d1d9; font: 550 15px var(--mono); }
    .dmx-side { position: absolute; left: 1300px; right: 96px; top: 292px; }
    .dmx-tally { padding: 14px 18px 12px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(10, 20, 40, .92); }
    .dmx-tally .t, .dmx-card .t { display: flex; justify-content: space-between; align-items: center; gap: 12px; color: #a5d6ff; font: 650 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .dmx-row { display: grid; grid-template-columns: 22px 1fr 96px; align-items: center; gap: 10px; margin-top: 8px; color: #c9d1d9; font: 550 19px var(--sans); transition: opacity .35s ease; }
    .dmx-row .sw { width: 16px; height: 16px; border-radius: 50%; }
    .dmx-row .n { color: #f0f6fc; text-align: right; font: 750 24px var(--mono); font-variant-numeric: tabular-nums; }
    .dmx-row.keep { margin-top: 12px; padding-top: 10px; border-top: 1px solid #1f3a5f; }
    .dmx-row.keep .n { color: #7ee787; }
    .dmx .sw-m { background: #79c0ff; } .dmx .sw-n { background: rgba(165, 214, 255, .45); box-shadow: inset 0 0 0 2px #a5d6ff; } .dmx .sw-s { background: #e3b341; } .dmx .sw-f { background: #f85149; } .dmx .sw-k { background: #7ee787; }
    .dmx[data-step="1"] .dmx-row.m, .dmx[data-step="1"] .dmx-row.n, .dmx[data-step="1"] .dmx-row.f, .dmx[data-step="2"] .dmx-row:not(.m), .dmx[data-step="3"] .dmx-row:not(.m):not(.keep) { opacity: .35; }
    .dmx-cards { position: relative; margin-top: 16px; height: 474px; }
    .dmx-card { position: absolute; inset: 0 0 auto 0; padding: 14px 18px 14px; border: 1px solid #1f3a5f; border-radius: 12px; background: rgba(10, 20, 40, .92);
      opacity: 0; visibility: hidden; transform: translateY(12px); transition: opacity .4s ease, transform .4s ease, visibility 0s .4s; }
    .dmx[data-step="0"] .dmx-c0, .dmx[data-step="1"] .dmx-c1, .dmx[data-step="2"] .dmx-c2, .dmx[data-step="3"] .dmx-c3, .dmx[data-step="4"] .dmx-c4 {
      opacity: 1; visibility: visible; transform: none; transition: opacity .4s ease, transform .4s ease; }
    .dmx.rm .dmx-card, .dmx.rm .dmx-row, .dmx.rm .tok, .dmx.rm .span, .dmx.rm .drift, .dmx.rm .driftt, .dmx.rm .src, .dmx.rm .rowl, .dmx.rm .rowg { transition: none; }
    .dmx-card p { margin: 10px 0 0; color: #c9d1d9; font: 500 20px/1.32 var(--sans); }
    .dmx-card p b { color: #f0f6fc; }
    .dmx-card ul { margin: 8px 0 0; padding-left: 22px; color: #c9d1d9; font: 500 19px/1.35 var(--sans); }
    .dmx-card .srcn { color: #8b949e; font: 500 15px var(--mono); }
    .dmx-code { margin: 10px 0 0; padding: 8px 12px; border-radius: 8px; background: #0d1117; color: #c9d1d9; font: 500 15px/1.5 var(--mono); white-space: pre-wrap; overflow: hidden; }
    .dmx-code .ln { color: #8b949e; } .dmx-code .hot { color: #f0f6fc; background: rgba(227, 179, 65, .22); }
    .dmx-code .del { color: #ffa198; } .dmx-code .add { color: #7ee787; }
    .dmx-strip { display: block; width: 100%; height: 150px; margin-top: 8px; overflow: visible; }
    .dmx-strip .ax { stroke: #30363d; } .dmx-strip .tk { fill: #8b949e; font: 550 13px var(--mono); }
    .dmx-strip .pt { fill: #79c0ff; } .dmx-strip .med { stroke: #7ee787; stroke-width: 3; } .dmx-strip .medt { fill: #7ee787; font: 700 15px var(--mono); }
    .dmx-strip .day1 { stroke: #8b949e; stroke-dasharray: 4 5; } .dmx-strip .day1t { fill: #8b949e; font: 550 13px var(--mono); }
    body.light .dmx { color: #1f2328; }
    .dmx .fm-out { --c: #79c0ff; }
    .dmx .fm-out rect { fill: #0d1b2e; }
    body.light .dmx .fm-out { --c: #0969da; }
    body.light .dmx .fm-out rect { fill: #ffffff; }
    body.light .dmx .fm-out.on rect { filter: drop-shadow(0 0 8px #0969da44); }
    body.light .dmx .fm-out :is(path, use, svg) { fill: #0550ae; }
    body.light .dmx-map, body.light .dmx-tally, body.light .dmx-card { background: rgba(255, 255, 255, .93); border-color: #a5c8f0; }
    body.light .dmx-tally .t, body.light .dmx-card .t { color: #0550ae; }
    body.light .dmx-row, body.light .dmx-card p, body.light .dmx-card ul { color: #424a53; }
    body.light .dmx-row .n, body.light .dmx-card p b { color: #1f2328; } body.light .dmx-row.keep .n { color: #1a7f37; }
    body.light .dmx .stage, body.light .dmx .ruler { fill: #424a53; }
    body.light .dmx .stage2, body.light .dmx .lane, body.light .dmx .day, body.light .dmx .gapt, body.light .dmx-card .srcn { fill: #57606a; color: #57606a; }
    body.light .dmx .bar { fill: #0969da; } body.light .dmx .span { stroke: #0969da; fill: rgba(9, 105, 218, .08); }
    body.light .dmx:not([data-step="0"]) .tok.m { fill: #0969da; } body.light .dmx:not([data-step="0"]) .tok.n { fill: #54aeff; stroke: #0969da; }
    body.light .dmx:not([data-step="0"]) .tok.s { fill: #bf8700; } body.light .dmx:not([data-step="0"]) .tok.f { fill: #cf222e; }
    body.light .dmx .sw-m { background: #0969da; } body.light .dmx .sw-s { background: #bf8700; } body.light .dmx .sw-f { background: #cf222e; } body.light .dmx .sw-k { background: #1a7f37; }
    body.light .dmx .drift { stroke: #9a6700; } body.light .dmx .driftt, body.light .dmx .src { fill: #9a6700; }
    body.light .dmx .rowg { stroke: #a5c8f0; }
    body.light .dmx-code { background: #f6f8fa; color: #24292f; } body.light .dmx-code .ln { color: #57606a; } body.light .dmx-code .hot { color: #1f2328; }
    body.light .dmx-code .del { color: #cf222e; } body.light .dmx-code .add { color: #1a7f37; }
    body.light .dmx-strip .pt { fill: #0969da; } body.light .dmx-strip .med { stroke: #1a7f37; } body.light .dmx-strip .medt { fill: #1a7f37; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    const { aw } = D();

    // Every run of self-care-docs-maintainer.lock.yml created 2026-11-11..2026-12-11: [created_at UTC, outcome, PR].
    // m = opened a PR (the PR footer names this run id), n = agent ran and opened nothing, s = agent job skipped by
    // skip-if-match while the worker's own PR was open, f = agent job failed.
    const RUNS = [
      ["11-11T19:30", "m", 20614], ["11-12T19:49", "n"], ["11-13T20:15", "m", 20841], ["11-14T20:30", "f"], ["11-15T12:32", "f"],
      ["11-15T17:12", "m", 20997], ["11-16T16:18", "m", 21082], ["11-17T16:32", "m", 21158], ["11-18T16:49", "m", 21228],
      ["11-19T17:15", "s"], ["11-20T11:50", "s"], ["11-21T07:50", "m", 21353], ["11-22T08:18", "s"], ["11-23T08:23", "s"],
      ["11-23T18:19", "s"], ["11-24T18:31", "s"], ["11-25T18:51", "m", 21532], ["11-26T15:14", "m", 21580], ["11-27T15:30", "m", 21631],
      ["11-28T15:48", "n"], ["11-29T11:30", "n"], ["11-30T11:49", "n"], ["12-01T12:25", "n"], ["12-02T13:20", "m", 22109],
      ["12-03T13:39", "m", 22192], ["12-09T00:32", "n"], ["12-10T00:37", "m", 22396], ["12-11T01:05", "m", 22445],
    ];
    // Every PR labelled self-care:docs-maintainer created in the window: [number, opened, merged, additions, deletions, files].
    const PRS = [
      [20614, "11-11T19:38", "11-12T13:31", 4, 2, 1], [20841, "11-13T20:36", "11-13T20:42", 10, 10, 1], [20997, "11-15T17:26", "11-15T19:34", 19, 0, 1],
      [21082, "11-16T16:30", "11-17T00:57", 3, 2, 1], [21158, "11-17T16:46", "11-18T06:44", 11, 9, 3], [21228, "11-18T17:01", "11-20T15:53", 3, 12, 2],
      [21353, "11-21T08:03", "11-24T20:43", 7, 4, 1], [21532, "11-25T19:02", "11-26T05:34", 4, 2, 1], [21580, "11-26T15:26", "11-26T21:23", 8, 2, 1],
      [21631, "11-27T15:42", "11-27T16:38", 5, 1, 1], [22109, "12-02T13:34", "12-02T14:33", 11, 0, 1], [22192, "12-03T13:51", "12-03T23:29", 2, 2, 1],
      [22396, "12-10T00:50", "12-10T02:02", 8, 8, 3], [22445, "12-11T01:16", "12-11T01:32", 2, 2, 1],
    ];
    const T = iso => Date.parse(`2026-${iso}:00Z`);
    const T0 = T("11-11T00:00"), DAY = 864e5;
    const median = a => { const v = [...a].sort((x, y) => x - y), m = v.length >> 1; return v.length % 2 ? v[m] : (v[m - 1] + v[m]) / 2; };
    const N = RUNS.length, cnt = c => RUNS.filter(r => r[1] === c).length;
    const CM = cnt("m"), CN = cnt("n"), CS = cnt("s"), CF = cnt("f"), NP = PRS.length;
    const HRS = PRS.map(p => (T(p[2]) - T(p[1])) / 36e5);
    const MED_H = median(HRS), MED_A = median(PRS.map(p => p[3])), MED_D = median(PRS.map(p => p[4]));
    const IN24 = HRS.filter(x => x <= 24).length, MAXF = Math.max(...PRS.map(p => p[5]));
    const ADD = PRS.reduce((a, p) => a + p[3], 0), DEL = PRS.reduce((a, p) => a + p[4], 0);
    const fmtH = x => (x < 10 ? x.toFixed(1) : String(Math.round(x)));

    // Timeline geometry (SVG 1176 x 690)
    const X0 = 250, X1 = 1150, PXD = (X1 - X0) / 31, LANE = 300, BAR = 222;
    const ROW = { m: 352, n: 412, s: 472, f: 532 };
    const dx = t => X0 + ((t - T0) / DAY) * PXD;

    const EV_GATE = { evidence: { kind: "yaml", title: "self-care-docs-maintainer.md · skip while its own PR is open", file: ".github/workflows/self-care-docs-maintainer.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-maintainer.md?plain=1#L28-L31", first: 28, mark: [30],
      lines: ["      batch_label:", "        type: string", "  skip-if-match: 'is:pr is:open \"gh-aw-workflow-id: self-care-docs-maintainer\" in:body'", "  permissions:"],
      note: `Before the agent starts, the pre-activation job searches for an open PR carrying this worker's marker. 6 of 28 runs in the window stopped here; each fell while #21228 or #21353 was still open.` } };
    const EV_WINDOW = { evidence: { kind: "markdown", title: "self-care-docs-maintainer.md · read merged PRs, not their descriptions", file: ".github/workflows/self-care-docs-maintainer.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-maintainer.md?plain=1#L138-L149", first: 138, mark: [141, 142, 144, 145],
      lines: ["## Evidence window", "",
        "1. Read `/tmp/gh-aw/cache-memory/evidence-watermark.json` when it exists and is valid. It records a composite pull request `(merged_at, number)` cursor, the last completely inspected default-branch commit SHA, and any evidence pending a documentation pull request. Treat GitHub and git history as authoritative and use this state only for resumption and retry.",
        "2. Find open pull requests with the configured `[self-care:docs-maintainer]` title prefix. Treat one as workflow-owned only when its body contains the exact `gh-aw-workflow-id: self-care-docs-maintainer` marker, its head repository is the target repository, and its author is `github-actions[bot]` or `cao-githubnext-gh-aw-cao-write[bot]`. Ignore copyable markers from every other author. If a verified workflow-owned pull request is open, call `noop` and stop.",
        "3. Reconcile pending evidence next. Clear it when a merged, provenance-verified `self-care-docs-maintainer` pull request cites every pending pull request number and commit SHA. If no such merged pull request exists, re-evaluate only the pending evidence. When current authoritative files prove the documentation was fixed independently or the correction is no longer necessary, clear the pending evidence while retaining its advanced cursors; otherwise retry the documentation change. Do not inspect newer evidence until reconciliation completes.",
        "4. On a cache miss, query pull requests merged during the preceding seven days. Otherwise query inclusively from the pull request cursor timestamp, sort by the complete composite key, and discard only keys less than or equal to the saved key. This preserves items that share a timestamp with the cursor.",
        "5. Inspect at most 30 pull requests merged into the default branch, ordered by `(merged_at, number)` oldest first so overflow remains queued for the next run.",
        "6. For every candidate pull request, inspect its changed-file list and bounded diff. Verify relevant behavior against the current default-branch files. Do not rely on the pull request title, description, comments, or commit messages.",
        "7. Resolve the current default-branch head SHA. On a cache miss, inspect at most its 100 most recent reachable commits in oldest-first topological order. Otherwise require the saved commit SHA to be an ancestor of the current head and inspect at most the first 100 commits from `saved_sha..current_head` in oldest-first topological order. This ancestry range, not author or committer timestamps, detects newly pushed older commits and leaves overflow queued. Fail closed without advancing state when the saved SHA is no longer an ancestor.",
        "8. From that commit batch, inspect ADR files under `adr/` added or changed by direct pushes. Do not inspect a pull request merge commit twice. Verify each active decision against current implementation or normative specifications before using it.",
        "9. Read `AGENTS.md`, `ARCHITECTURE.md`, `adr/README.md`, `astro.config.mjs`, and only the documentation, specification, and implementation files needed to evaluate a candidate.",
        "10. Advance each cursor only through fully inspected evidence. Before calling `create_pull_request`, save the supporting pull request numbers and commit SHAs as pending along with the advanced pull request cursor and last inspected commit SHA; a safe-output failure will therefore be retried on the next run. Before calling `noop` for an entirely reviewed batch that needs no documentation change, save the advanced cursors with no pending evidence. Do not advance either cursor when a query is incomplete, evidence evaluation is interrupted, or validation fails."],
      note: "Each run resumes from a (merged_at, number) cursor, inspects at most 30 merged PRs and 100 commits, and checks their diffs against current files, never their descriptions." } };
    const EV_SELECT = { evidence: { kind: "markdown", title: "self-care-docs-maintainer.md · one coherent update, at most three docs files", file: ".github/workflows/self-care-docs-maintainer.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-maintainer.md?plain=1#L151-L157", first: 151, mark: [154],
      lines: ["## Select and update", "",
        "1. Identify documentation that is materially inaccurate, incomplete, or missing because of the evidenced changes.",
        "2. Prefer the highest-impact user-facing gap. Make one coherent update touching at most three Markdown files under `docs/`.",
        "3. Treat current implementation and normative specifications as authoritative. ADRs explain decisions and tradeoffs but do not replace normative requirements.",
        "4. Preserve existing Astro-compatible frontmatter, terminology, links, structure, and style. Do not rewrite accurate content, speculate about future behavior, or duplicate material already documented elsewhere.",
        "5. Do not modify ADRs, source code, workflow files, generated files, dependencies, configuration, or assets."],
      note: "In the window no PR touched more than 3 files; 14 PRs changed +97/−56 lines in total." } };
    const EV_VALIDATE = { evidence: { kind: "markdown", title: "self-care-docs-maintainer.md · validate, or noop", file: ".github/workflows/self-care-docs-maintainer.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-maintainer.md?plain=1#L159-L170", first: 159, mark: [163, 164, 166, 170],
      lines: ["## Validate and output", "", "After editing, run:", "", "1. `git diff --check`", "2. `npm run docs:build`", "",
        "Review the final diff and scan every changed file for secrets. Call `create_pull_request` exactly once only when the evidence supports a material documentation correction and both validations pass.", "",
        "Provide only the unprefixed subject because the configured `title-prefix` is added automatically; do not repeat it or add a semantically equivalent category prefix. The pull request body must begin with a concise unheaded executive summary followed immediately by `**Action:** Review the documentation changes and merge only when each cited source supports the correction.` Keep only critical findings visible, use `###` for headings, place secondary evidence and every table in clearly named `<details>` sections, and use GitHub alert syntax for callouts. List the exact supporting merged pull request numbers and ADR commit SHAs plus current repository paths, report validation results, and include a `### Control Plane` section with correlation ID `${{ inputs.correlation_id }}`, central repository `${{ inputs.central_repo }}`, and control plane run `${{ inputs.control_plane_run_url }}`. Do not cite pull request descriptions as evidence.", "",
        "Call `noop` exactly once with a short reason when there are no qualifying merged changes or ADR updates, documentation is already accurate, evidence is insufficient or conflicting, a matching pull request is open, validation fails, or the required correction exceeds the allowed file boundary."],
      note: `6 runs ran the agent and opened nothing, consistent with these noop conditions; the per-run reason is not published.` } };
    const EV_OUT = { evidence: { kind: "yaml", title: "self-care-docs-maintainer.md · one draft PR, docs/ only, three files", file: ".github/workflows/self-care-docs-maintainer.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-docs-maintainer.md?plain=1#L106-L119", first: 106, mark: [111, 112, 116, 118, 119],
      lines: ["safe-outputs:", "  create-pull-request:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        '    title-prefix: "[self-care:docs-maintainer] "', "    labels: [self-care, self-care:docs-maintainer]", "    draft: true", "    max: 1", "    expires: 7d",
        "    if-no-changes: ignore", "    protected-files: fallback-to-issue", "    max-patch-files: 3", "    allowed-files:", '      - "docs/*.md"', '      - "docs/**/*.md"'],
      note: "The only write the worker can make: one draft PR per run, Markdown under docs/ only, at most three files, expiring after seven days." } };
    const EV_PR = { evidence: { kind: "pull", title: "#21158 Describe native collection instead of retired Activity workflow",
      href: "https://github.com/githubnext/gh-cao/pull/21158", first: 1, mark: [1, 12, 21, 22],
      lines: ["The Activity Actions workflow that collected operational snapshots was retired in #20651, but three pages still describe it as a live, scheduled collector. This corrects them to describe native collection (`gh cao dashboard` locally, the authenticated Go server when hosted).",
        "", "**Action:** Review the documentation changes and merge only when each cited source supports the correction.", "", "### Changes",
        "- `docs/architecture-at-a-glance.md`: \"Observe activity\" no longer links to a removed CAO Activity workflow.",
        "- `docs/dashboard-data-ingestion.md`: data-flow and completeness passages describe native collection instead of a scheduled Activity workflow.",
        "- `docs/dashboard.md`: the collector step names native collection rather than a separate Activity workflow.", "",
        "<details><summary><b>Evidence</b></summary>", "",
        "- Supporting merged pull request: #20651 (Remove the legacy Activity publication chain). Its own docs changes already describe the retirement.",
        "- Supporting commit: `3bd066dd1f825f6178c002e23615a02c429316e8`.",
        "- Current repository state: `.github/workflows/cao-activity.yml` does not exist; `docs/activity.md` states the Activity runtime, scheduled publisher, and cache are removed; `ARCHITECTURE.md` states the legacy Actions Activity publisher is removed.",
        "- Stale passages were located by grep over `docs/` for `CAO Activity`, `Activity workflow`, and `cao-activity`.", "", "</details>", "",
        "<details><summary><b>Validation</b></summary>", "", "- `git diff --check`: passed.", "- `npm run docs:build`: passed, including the agent documentation validation (5/5 tests)."],
      outcome: "Merged · 2026-11-18, 14 h after opening",
      note: "Opened by run 44126998927 (its footer names the run). #20651 merged 2026-11-12 02:27Z, so the stale passages lived 5.2 days before this fix opened. +11 −9 in 3 files." } };

    // Pipeline strip
    const PY = 72, NX = [110, 340, 570, 800, 1030];
    const pipe = [
      ["merge", "code PR merges", "e.g. #20651", null],
      [null, "docs-maintainer", "≤30 merged PRs / run", EV_WINDOW],
      ["file", "drift in docs/", "≤3 Markdown files", EV_SELECT],
      ["check", "docs:build passes", "else noop", EV_VALIDATE],
      ["pr", "1 draft PR", "a person merges", EV_OUT],
    ];
    const pipeG = pipe.map(([icon, t, sub, ev], i) => s("g", {},
      icon ? aw.box({ cls: "on", x: NX[i], y: PY, icon, evidence: ev?.evidence }) : aw.agent({ cls: "on", x: NX[i], y: PY, evidence: ev?.evidence }),
      s("text", { class: "stage", x: NX[i], y: PY + 66, "text-anchor": "middle" }, t),
      s("text", { class: "stage2", x: NX[i], y: PY + 88, "text-anchor": "middle" }, sub)));
    const wires = NX.slice(0, -1).map((x, i) => aw.wire({ d: `M${x + 52} ${PY} L${NX[i + 1] - 52} ${PY}`, prefix: "dmx", color: i ? "p" : "b" }));

    // Timeline
    const ticks = [0, 7, 14, 21, 28].map(d => [
      s("line", { class: "axis", x1: X0 + d * PXD, x2: X0 + d * PXD, y1: 566, y2: 576 }),
      s("text", { class: "day", x: X0 + d * PXD, y: 596, "text-anchor": "middle" }, d < 20 ? `Nov ${11 + d}` : `Dec ${d - 19}`)]).flat();
    const gx0 = dx(T("12-04T00:00")), gx1 = dx(T("12-09T00:00"));
    const bars = PRS.map(([n, o, m]) => s("rect", { class: `bar${n === 21158 ? " ex" : ""}`, x: dx(T(o)), y: BAR - 10, width: Math.max(4, dx(T(m)) - dx(T(o))), height: 20, rx: 4 },
      s("title", {}, `#${n}`)));
    const spans = [21228, 21353].map(n => { const p = PRS.find(q => q[0] === n); const a = dx(T(p[1])), b = dx(T(p[2]));
      return s("rect", { class: "span", x: a, y: BAR - 16, width: b - a, height: ROW.s + 20 - (BAR - 16), rx: 6 }); });
    const toks = RUNS.map(([iso, c, pr]) => {
      const el = s("circle", { class: `tok ${c}${pr === 21158 ? " ex" : ""}`, cx: dx(T(iso)), cy: LANE, r: 10 }, s("title", {}, `${iso.replace("T", " ")} UTC${pr ? ` → #${pr}` : ""}`));
      return { el, c };
    });
    const rowLabels = [["m", "opened a PR", CM], ["n", "ran, no change", CN], ["s", "skipped: own PR open", CS], ["f", "agent failed", CF]];
    const rows = rowLabels.map(([c, t, n]) => [
      s("line", { class: "rowg", x1: X0 - 6, x2: X1, y1: ROW[c], y2: ROW[c] }),
      s("text", { class: `rowl l-${c}`, x: 24, y: ROW[c] + 6, fill: "currentColor" }, `${t} · ${n}`)]).flat();
    const srcX = dx(T("11-12T02:27")), exX = dx(T("11-17T16:46"));
    const drift = [
      s("path", { class: "src", d: `M${srcX} ${BAR - 12} l9 12 l-9 12 l-9 -12z` }),
      s("path", { class: "drift", d: `M${srcX} ${BAR - 22} L${srcX} ${BAR - 34} L${exX} ${BAR - 34} L${exX} ${BAR - 16}` }),
      s("text", { class: "driftt", x: (srcX + exX) / 2, y: BAR - 42, "text-anchor": "middle" }, "#20651 merged → 5.2 days of drift → #21158"),
    ];
    const map = h("div", { class: "dmx-map" },
      s("svg", { viewBox: "0 0 1176 690", role: "img",
        "aria-label": `Transform pipeline: a merged code PR feeds the docs-maintainer agent, which finds drift in at most three docs files, validates with docs:build, and opens one draft PR. Below, a timeline from November 11 to December 11 2026 shows ${N} dispatched runs as dots and the ${NP} docs-maintainer PRs as bars from open to merge. The dots sort into ${CM} runs that opened a PR, ${CN} that ran and changed nothing, ${CS} skipped while the worker's own PR was still open (all under the bars of #21228 and #21353), and ${CF} failed. No runs December 4 to 8. All ${NP} PRs merged, median ${fmtH(MED_H)} hours after opening.` },
        s("defs", {}, aw.arrows("dmx")),
        ...wires, ...pipeG,
        s("rect", { class: "gap", x: gx0, y: BAR - 30, width: gx1 - gx0, height: 566 - (BAR - 30), rx: 6 }),
        s("text", { class: "gapt", x: (gx0 + gx1) / 2, y: LANE - 30, "text-anchor": "middle" }, "Dec 4–8"),
        s("text", { class: "gapt", x: (gx0 + gx1) / 2, y: LANE - 10, "text-anchor": "middle" }, "no runs"),
        s("text", { class: "lane", x: 24, y: BAR + 6 }, "PR open → merged"),
        s("text", { class: "lane", x: 24, y: LANE + 6 }, `${N} dispatched runs`),
        ...spans, ...bars, ...drift, ...rows, ...toks.map(t => t.el),
        s("line", { class: "axis", x1: X0 - 6, x2: X1, y1: 566, y2: 566 }), ...ticks,
        s("text", { class: "ruler", x: 24, y: 640 }, "1 dot = 1 dispatched run · bar = one docs-maintainer PR, open → merged"),
        s("text", { class: "ruler", x: 24, y: 666 }, "PR ↔ run linked by the run id in each PR footer · runs are dispatches, not work")));

    const row = (c, label, n) => { const v = h("span", { class: "n" }, String(n));
      return h("div", { class: `dmx-row ${c}` }, h("span", { class: `sw sw-${c}` }), h("span", {}, label), v); };
    const tally = h("div", { class: "dmx-tally" }, h("div", { class: "t" }, h("span", {}, "Runs in the window")),
      row("m", "Opened a draft PR", CM), row("n", "Ran, no change", CN), row("s", "Skipped: own PR open", CS), row("f", "Agent job failed", CF),
      h("div", { class: "dmx-row keep" }, h("span", { class: "sw sw-k" }), h("span", {}, "PRs merged"), h("span", { class: "n" }, `${NP}/${NP}`)));

    const cl = (n, text, cls) => h("span", { class: cls || "" }, h("span", { class: "ln" }, `${n}  `), text);
    const c0 = h("div", { class: "dmx-card dmx-c0" },
      h("div", { class: "t" }, h("span", {}, "The proofreader"), evidenceButton(EV_OUT.evidence)),
      h("p", {}, "Reads what merged, checks the docs against the code, and fixes the gap in ", h("b", {}, "one small draft PR"), "."),
      h("pre", { class: "dmx-code" }, cl(111, "draft: true"), "\n", cl(112, "max: 1", "hot"), "\n", cl(116, "max-patch-files: 3", "hot"), "\n", cl(118, "- \"docs/*.md\"")),
      h("p", {}, "It cannot touch code, specs, workflows or config: only Markdown under ", h("b", {}, "docs/"), "."));
    const c1 = h("div", { class: "dmx-card dmx-c1" },
      h("div", { class: "t" }, h("span", {}, `${CS} runs held back`), evidenceButton(EV_GATE.evidence)),
      h("p", {}, "Every skipped run sits ", h("b", {}, "under an open PR"), ": #21228 (Nov 18–20) and #21353 (Nov 21–24)."),
      h("pre", { class: "dmx-code" }, cl(30, "skip-if-match: 'is:pr is:open")), h("pre", { class: "dmx-code" }, "   \"gh-aw-workflow-id: self-care-docs-maintainer\" in:body'"),
      h("p", {}, "No queue of stacked fixes: one PR waits for a person, then the next run resumes from its cursor."));
    const c2 = h("div", { class: "dmx-card dmx-c2" },
      h("div", { class: "t" }, h("span", {}, "One fix, start to finish"), evidenceButton(EV_PR.evidence)),
      h("p", {}, h("b", {}, "#20651"), " retired the Activity workflow. Three pages still described it. ", h("b", {}, "5.2 days"), " later #21158 opened:"),
      h("pre", { class: "dmx-code" }, h("span", { class: "del" }, "- The Activity workflow collects a bounded\n- snapshot into read-only operational artifacts."), "\n",
        h("span", { class: "add" }, "+ Native collection, either `gh cao dashboard`\n+ locally or the authenticated Go server when\n+ hosted, reads a bounded slice of that evidence\n+ into canonical records.")),
      h("p", {}, "+11 −9 in 3 files · ", h("b", {}, "docs:build passed"), " · merged 14 h later."));
    const LX = x => 24 + ((Math.log10(x) + 1) / 3) * 440;
    const strip = s("svg", { class: "dmx-strip", viewBox: "0 0 488 150", role: "img", "aria-label": `Hours from open to merge for ${NP} PRs on a log scale from 0.1 to 100 hours; median ${fmtH(MED_H)} hours; ${IN24} merged within a day.` },
      s("line", { class: "ax", x1: 24, x2: 464, y1: 96, y2: 96 }),
      ...[0.1, 1, 10, 100].map(v => s("text", { class: "tk", x: LX(v), y: 120, "text-anchor": "middle" }, `${v} h`)),
      s("line", { class: "day1", x1: LX(24), x2: LX(24), y1: 30, y2: 100 }), s("text", { class: "day1t", x: LX(24) + 6, y: 40 }, "1 day"),
      ...HRS.map((x, i) => s("circle", { class: "pt", cx: LX(x), cy: 86 - (i % 3) * 16, r: 7 }, s("title", {}, `#${PRS[i][0]} · ${fmtH(x)} h`))),
      s("line", { class: "med", x1: LX(MED_H), x2: LX(MED_H), y1: 20, y2: 100 }),
      s("text", { class: "medt", x: LX(MED_H) - 6, y: 16, "text-anchor": "end" }, `median ${fmtH(MED_H)} h`),
      s("text", { class: "tk", x: 24, y: 144 }, "hours from open to merge (log)"));
    const c3 = h("div", { class: "dmx-card dmx-c3" },
      h("div", { class: "t" }, h("span", {}, `${NP} of ${NP} merged`)),
      strip,
      h("p", {}, h("b", {}, `${IN24} of ${NP}`), " merged within a day. Median diff ", h("b", {}, `+${MED_A} −${MED_D}`), `, never more than ${MAXF} files.`),
      h("p", {}, "Each diff is small enough for a person to review in one sitting."));
    const c4 = h("div", { class: "dmx-card dmx-c4" },
      h("div", { class: "t" }, h("span", {}, "What this does not show")),
      h("ul", {},
        h("li", {}, "Whether readers found the docs better: no reader metric."),
        h("li", {}, "How much drift it missed: docs coverage is not measured."),
        h("li", {}, "Later reverts of these edits were not checked."),
        h("li", {}, `Why ${CN} runs opened nothing: noop reasons are not published; ${CF} runs failed in the agent job.`)),
      h("p", {}, h("span", { class: "srcn" }, "Runs are dispatches, not work. Merged is a human decision, not proof of value.")));

    const el = h("section", { class: "slide dmx", "data-step": "0" },
      h("header", {},
        kicker("Docs and discoverability · docs-maintainer"),
        h("h2", {}, `Every docs-maintainer PR merged this month: ${NP} of ${NP}, median ${MED_A === 6 ? "six" : MED_A} lines added`),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11", values: [["runs", N], ["draft PRs", NP], ["merged", `${NP}/${NP}`], ["median to merge", `${fmtH(MED_H)} h`]] })),
      map,
      h("div", { class: "dmx-side" }, tally, h("div", { class: "dmx-cards" }, c0, c1, c2, c3, c4)));

    const DUR = 2400, TOTAL = 4;
    let start = 0, still = false, done = false, step = 0, shown = 0;
    const place = () => toks.forEach((t, i) => {
      t.el.classList.toggle("in", i < shown);
      t.el.style.transform = step > 0 ? `translateY(${ROW[t.c] - LANE}px)` : "";
    });
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); place(); };
    const finish = () => { done = true; shown = N; place(); };
    const STEPS = [
      `The pipeline: a merged code PR, the docs-maintainer agent, drift found in at most three docs files, a docs:build check, then one draft PR a person merges. Below, ${N} dispatched runs from November 11 to December 11 appear as dots on the timeline, and the ${NP} PRs as bars from open to merge.`,
      `The runs sort into outcomes: ${CM} opened a PR, ${CN} ran and changed nothing, ${CF} failed in the agent job, and ${CS} were skipped. Every skipped run sits under an open PR, #21228 or #21353: skip-if-match holds the worker back while its own PR waits for review.`,
      "One fix start to finish: #20651 retired the Activity workflow on November 12, but three docs pages still described it. 5.2 days later run 44126998927 opened #21158, replacing the Activity workflow with native collection in 3 files; docs:build passed and it merged 14 hours later.",
      `All ${NP} PRs merged. Median ${fmtH(MED_H)} hours from open to merge, ${IN24} of ${NP} within a day; median diff +${MED_A} −${MED_D} lines and never more than ${MAXF} files.`,
      `Limits: no reader metric, docs coverage is not measured, later reverts were not checked, and noop reasons for ${CN} runs are not published. Runs are dispatches, not work; a merge is a human decision, not proof of value.`,
    ];
    return {
      group: "docs",
      el,
      notes: `What: The docs-maintainer was dispatched ${N} times in the window, opened ${NP} draft docs PRs and all ${NP} merged: median +${MED_A} −${MED_D} lines, never more than ${MAXF} files, median ${fmtH(MED_H)} hours from open to merge.\nWhy: Its only write is one draft PR per run with at most three Markdown files under docs/, validated by docs:build; skip-if-match stops it while its own PR is open, so ${CS} runs waited instead of stacking fixes. Small, sourced diffs are easy for a person to merge.\nWhen: 2026-11-11 to 2026-12-11. Example: #20651 retired the Activity workflow on Nov 12; #21158 corrected three pages 5.2 days later and merged on Nov 18. No dispatches Dec 4–8 during the orchestrator credential outage.\nMeasured: ${N} runs of self-care-docs-maintainer.lock.yml created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:07Z: ${CM} opened a PR (linked by run id in each PR footer), ${CN} ran with no PR, ${CS} skipped at the agent job, ${CF} failed at the agent job. ${NP} PRs labelled self-care:docs-maintainer created in the window, all merged; +${ADD}/−${DEL} lines. Runs are not work; no reader or coverage metric.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the docs-maintainer was dispatched ${N} times and opened ${NP} draft PRs; all ${NP} merged, a median ${fmtH(MED_H)} hours after opening, with a median diff of +${MED_A} −${MED_D} lines and no more than ${MAXF} files each. ${CS} runs were skipped because the worker's own PR was still open, ${CN} ran and changed nothing, and ${CF} failed. Example: #20651 retired the Activity workflow on Nov 12 and #21158 corrected three docs pages 5.2 days later.`,
        blocks: [
          { type: "table", caption: `Run outcomes, ${N} runs (2026-11-11..2026-12-11)`, columns: ["Outcome", "Runs"],
            rows: [["Opened a draft PR", String(CM)], ["Agent ran, no PR", String(CN)], ["Skipped: own PR still open", String(CS)], ["Agent job failed", String(CF)]] },
          { type: "table", caption: `Docs-maintainer PRs (${NP}, all merged)`, columns: ["PR", "Lines", "Files", "Hours to merge"],
            rows: PRS.map((p, i) => [`#${p[0]}`, `+${p[3]} −${p[4]}`, String(p[5]), fmtH(HRS[i])]) },
          { type: "code", text: "# .github/workflows/self-care-docs-maintainer.md\nskip-if-match: 'is:pr is:open \"gh-aw-workflow-id: self-care-docs-maintainer\" in:body'\nsafe-outputs:\n  create-pull-request:\n    draft: true\n    max: 1\n    max-patch-files: 3\n    allowed-files: [\"docs/*.md\", \"docs/**/*.md\"]" },
          { type: "text", text: `Limits: runs are dispatches, not work. There is no reader metric and docs coverage is not measured; later reverts were not checked. Noop reasons for the ${CN} runs without a PR are not published. No dispatches 2026-12-04..08 (orchestrator credential outage).` },
        ],
      },
      enter: dir => {
        still = false; start = D().now(); done = false;
        el.classList.toggle("rm", D().reducedMotion());
        if (dir < 0 || D().reducedMotion()) { finish(); show(dir < 0 ? TOTAL : 0); } else { shown = 0; show(0); }
      },
      leave: () => { still = false; },
      still: () => { still = true; finish(); show(TOTAL); },
      tick: () => {
        if (done || still) return;
        const p = Math.min(1, (D().now() - start) / DUR);
        const k = Math.round(p * N);
        if (k !== shown) { shown = k; place(); }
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
