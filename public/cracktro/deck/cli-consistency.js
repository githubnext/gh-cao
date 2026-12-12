// cli-consistency: three real dispatches of the CLI-consistency worker replayed against its own validation checklist.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/cli-consistency.md.
window.CracktroDeck.slide({
  id: "cli-consistency",
  css: `
    .cc { color: #f0f6fc; }
    .cc header { position: absolute; top: 56px; left: 110px; right: 110px; }
    .cc h2 { margin: 10px 0 12px; max-width: 1700px; font: 750 54px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; }
    .cc .ck-kicker { color: #79c0ff; }
    .cc-box { position: absolute; border: 1.5px solid #30363d; border-radius: 14px; background: #0d1117e6;
      transition: opacity .5s, transform .5s, border-color .5s; }
    .cc-box .pt { position: absolute; left: 20px; right: 20px; top: 10px; display: flex; align-items: center; gap: 12px;
      color: #8b949e; font: 600 16px/1.3 var(--mono); letter-spacing: .06em; }
    .cc-box .pt b { color: #cae8ff; font-weight: 650; }
    .cc-pipe { left: 110px; top: 284px; width: 1700px; height: 150px; }
    .cc-gate { position: absolute; top: 42px; width: 306px; height: 94px; box-sizing: border-box; padding: 8px 12px 8px 14px;
      border: 1.5px solid #30363d; border-radius: 10px; background: #161b22; transition: border-color .35s, background .35s; }
    .cc-gate.hit { border-color: #79c0ff; background: #0c2d6b55; }
    .cc-gate .g { color: #f0f6fc; font: 650 19px/1.2 var(--sans); padding-right: 40px; }
    .cc-gate .g small { display: block; margin-top: 2px; color: #8b949e; font: 500 14px/1.25 var(--mono); }
    .cc-gate .evb { position: absolute; right: 8px; top: 8px; }
    .cc-gate .who { position: absolute; left: 14px; bottom: 8px; color: #6e7681; font: 600 12px var(--mono); letter-spacing: .08em; }
    .cc-arrow { position: absolute; top: 80px; width: 30px; color: #484f58; font: 700 22px var(--mono); text-align: center; }
    .cc-stamp { position: absolute; right: 10px; bottom: 8px; padding: 3px 7px; border: 2px dashed #484f58; border-radius: 6px;
      color: #8b949e; font: 800 14px/1 var(--mono); letter-spacing: .06em; transform: rotate(-3deg); transition: all .3s; }
    .cc-stamp.miss, .cc-stamp.deny, .cc-stamp.stop { border-style: solid; border-color: #f85149; color: #ffa198; background: #2d1214; }
    .cc-stamp.held { border-style: solid; border-color: #79c0ff; color: #cae8ff; background: #0c2d6b66; }
    .cc-stamp.pass { border-style: solid; border-color: #2ea043; color: #7ee787; background: #12261e; }
    .cc-stamp.rep { border-style: solid; border-color: #d29922; color: #e3b341; background: #2b230d; }
    .cc-scen { left: 110px; top: 452px; width: 400px; height: 318px; }
    .cc-card { position: absolute; left: 14px; right: 14px; height: 80px; padding: 8px 12px; box-sizing: border-box;
      border-left: 5px solid #30363d; border-radius: 8px; background: #161b22; opacity: .45; transition: opacity .4s, border-color .4s, background .4s; }
    .cc-card.seen { opacity: .8; }
    .cc-card.on { opacity: 1; border-left-color: #79c0ff; background: #0c2d6b55; }
    .cc-card button.pick { all: unset; cursor: pointer; display: block; width: 300px; }
    .cc-card button.pick:focus-visible { outline: 2px solid #79c0ff; outline-offset: 4px; border-radius: 4px; }
    .cc-card .d { color: #8b949e; font: 600 14px/1.2 var(--mono); letter-spacing: .04em; }
    .cc-card .t { margin-top: 4px; color: #f0f6fc; font: 650 19px/1.2 var(--sans); }
    .cc-card .o { margin-top: 3px; color: #ffa198; font: 600 14px/1.2 var(--mono); }
    .cc-card .evb { position: absolute; right: 8px; top: 8px; }
    .cc-term { left: 530px; top: 452px; width: 1280px; height: 318px; background: #010409f2; }
    .cc-term .pt i { width: 12px; height: 12px; border-radius: 50%; display: inline-block; }
    .cc-term .pt i:nth-child(1) { background: #f85149aa; } .cc-term .pt i:nth-child(2) { background: #d29922aa; } .cc-term .pt i:nth-child(3) { background: #2ea043aa; }
    .cc-term .scr { position: absolute; left: 22px; right: 22px; top: 44px; bottom: 10px; overflow: hidden;
      color: #c9d1d9; font: 500 17px/26px var(--mono); }
    .cc-term .ln { display: block; white-space: pre-wrap; opacity: 0; transform: translateY(4px); transition: opacity .18s, transform .18s; }
    .cc-term .ln.on { opacity: 1; transform: none; }
    .cc-term .cmd { color: #79c0ff; } .cc-term .ok { color: #7ee787; } .cc-term .bad { color: #ffa198; }
    .cc-term .gate { color: #f0f6fc; font-weight: 700; } .cc-term .q { color: #e3b341; padding-left: 2ch; } .cc-term .dim { color: #8b949e; }
    .cc-time { left: 110px; top: 788px; width: 1700px; height: 182px; }
    .cc-time svg { position: absolute; left: 20px; top: 50px; width: 1660px; height: 130px; overflow: visible; }
    .cc-time .u { rx: 3; }
    .cc-time .lint { fill: #e3b341; } .cc-time .gaw { fill: #ffa657; } .cc-time .patch { fill: #f85149; }
    .cc-time .other { fill: #6e7681; } .cc-time .mute { fill: none; stroke: #6e7681; stroke-width: 1.5; }
    .cc-time .axis { stroke: #484f58; stroke-width: 1.5; } .cc-time .tk { stroke: #484f58; }
    .cc-time .dl { fill: #8b949e; font: 500 14px var(--mono); }
    .cc-time .gap { fill: #6e768122; stroke: #6e7681; stroke-dasharray: 4 4; }
    .cc-time .gl { fill: #8b949e; font: 500 13px var(--sans); }
    .cc-time .br { fill: none; stroke-width: 2; } .cc-time .br.lint { stroke: #e3b341; } .cc-time .br.gaw { stroke: #ffa657; }
    .cc-time .bl { font: 650 15px var(--sans); } .cc-time .bl.lint { fill: #e3b341; } .cc-time .bl.gaw { fill: #ffa657; } .cc-time .bl.patch { fill: #ffa198; }
    .cc-time .big { fill: #f0f6fc; font: 800 40px var(--display, var(--sans)); }
    .cc-time .bs { fill: #8b949e; font: 500 14px var(--sans); }
    .cc-key { display: inline-flex; align-items: center; gap: 6px; margin-left: 10px; color: #c9d1d9; font: 500 14px var(--mono); }
    .cc-key i { width: 12px; height: 12px; border-radius: 2px; display: inline-block; }
    .cc-hide { opacity: 0; transform: translateY(14px); visibility: hidden; }
    .cc[data-step="2"] .cc-time, .cc[data-step="3"] .cc-time { opacity: 1; transform: none; visibility: visible; }
    .cc-foot { position: absolute; left: 110px; right: 110px; top: 978px; display: flex; align-items: flex-start; gap: 14px;
      color: #8b949e; font: 500 17px/1.35 var(--mono); opacity: 0; visibility: hidden; transition: opacity .5s; }
    .cc-foot b { color: #c9d1d9; }
    .cc[data-step="3"] .cc-foot { opacity: 1; visibility: visible; }
    @media (prefers-reduced-motion: reduce) { .cc-box, .cc-card, .cc-gate, .cc-stamp, .cc-term .ln, .cc-foot { transition: none; } }
    body.light .cc-box { background: #ffffffee; border-color: #d0d7de; }
    body.light .cc-box .pt b { color: #0969da; }
    body.light .cc-gate, body.light .cc-card { background: #f6f8fa; border-color: #d0d7de; }
    body.light .cc-gate.hit { background: #ddf4ff; border-color: #0969da; }
    body.light .cc-card.on { background: #ddf4ff; border-left-color: #0969da; }
    body.light .cc-gate .g, body.light .cc-card .t { color: #24292f; }
    body.light .cc-gate .g small, body.light .cc-card .d { color: #57606a; }
    body.light .cc-card .o { color: #cf222e; }
    body.light .cc-term { background: #f6f8faf2; }
    body.light .cc-term .scr { color: #24292f; }
    body.light .cc-term .cmd { color: #0550ae; } body.light .cc-term .ok { color: #1a7f37; } body.light .cc-term .bad { color: #cf222e; }
    body.light .cc-term .gate { color: #24292f; } body.light .cc-term .q { color: #9a6700; } body.light .cc-term .dim { color: #57606a; }
    body.light .cc-stamp { color: #57606a; border-color: #afb8c1; }
    body.light .cc-stamp.miss, body.light .cc-stamp.deny, body.light .cc-stamp.stop { color: #cf222e; border-color: #cf222e; background: #ffebe9; }
    body.light .cc-stamp.held { color: #0550ae; border-color: #0969da; background: #ddf4ff; }
    body.light .cc-stamp.pass { color: #1a7f37; border-color: #1a7f37; background: #dafbe1; }
    body.light .cc-stamp.rep { color: #9a6700; border-color: #bf8700; background: #fff8c5; }
    body.light .cc-time .lint { fill: #bf8700; } body.light .cc-time .gaw { fill: #bc4c00; } body.light .cc-time .patch { fill: #cf222e; }
    body.light .cc-time .br.lint { stroke: #bf8700; fill: none; } body.light .cc-time .br.gaw { stroke: #bc4c00; fill: none; }
    body.light .cc-time .bl.lint { fill: #9a6700; } body.light .cc-time .bl.gaw { fill: #bc4c00; } body.light .cc-time .bl.patch { fill: #cf222e; }
    body.light .cc-time .big { fill: #24292f; } body.light .cc-time .dl, body.light .cc-time .gl, body.light .cc-time .bs { fill: #57606a; }
    body.light .cc-key { color: #24292f; }
    body.light .cc-foot b { color: #24292f; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const RUNS = { total: 1705, success: 145 };
    const fmt = n => n.toLocaleString("en-US");
    // The worker's own validation contract, in the order a dispatch meets it; the last check runs in gh-aw's safe_outputs job.
    const GATES = [
      { label: "Baseline tests", sub: "before editing · L181", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · establish a passing baseline first", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L181", first: 181, mark: [181],
        lines: ["Before editing, run the focused existing tests for the selected behavior to establish a passing baseline. After editing, run the same tests plus new regression tests, then all applicable checks:"],
        note: "The prompt makes a passing baseline the first step of every migration." } },
      { label: "golangci-lint", sub: "root + server Go · L184-188", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · Go lint required; missing tooling is a blocker", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L184-L188", first: 184, mark: [184, 185, 188],
        lines: [
          "- Root Go CLI changes: `gofmt` on changed Go files, `golangci-lint run ./cmd/... ./internal/... ./dashboard`, and `make check`. Verify `gh cao` help/version and affected offline commands without Node.js on `PATH`.",
          "- Server Go entry-point changes: `gofmt` on changed Go files; from `server/`, run `golangci-lint run ./...`, `go vet ./...`, and `go test ./...`. Run root Go checks too if moving commands between Go modules.",
          "- Shell changes: `bash -n` and `shellcheck` on changed shell scripts. Documentation changes under `docs/`: `npm run docs:build`. Any Markdown changes: `npm run compile`.",
          "",
          "Missing tooling, incomplete inventory/caller evidence, baseline failures, or failed required checks are blockers, not permission to skip validation. Review the final diff for unrelated edits and secrets."],
        note: "Twelve failure reports from Nov 13 to Nov 27 say golangci-lint was unavailable to the agent, and L188 turns that into a stop." } },
      { label: "npm run compile", sub: "needs the gh-aw compiler · L186", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · any Markdown change requires npm run compile", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L186", first: 186, mark: [186],
        lines: ["- Shell changes: `bash -n` and `shellcheck` on changed shell scripts. Documentation changes under `docs/`: `npm run docs:build`. Any Markdown changes: `npm run compile`."],
        note: "`npm run compile` runs `gh aw compile`, so any migration that touches docs needs the gh-aw compiler. Ten reports from Nov 28 to Dec 9 say it was unavailable or its installation was denied." } },
      { label: "create_pull_request", sub: "complete migration only · L190", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · one draft PR, only for a complete migration", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L190", first: 190, mark: [190],
        lines: ["Call `create_pull_request` exactly once only for a complete migration with passing required checks. Supply an unprefixed subject; the configured `title-prefix` is added automatically. Do not repeat it or add a semantically equivalent category prefix. The draft PR must include the selected ownership boundary, evidence of duplication or misplacement, before/after command map, intentional breaking changes, callers/docs migrated, removed-reference search results, tests and checks, and any remaining inventory gaps. Include a `### Control Plane` section with correlation ID `${{ inputs.correlation_id }}`, central repository `${{ inputs.central_repo }}`, and control plane run `${{ inputs.control_plane_run_url }}`."],
        note: "Otherwise the worker must call noop or report incomplete; a partial migration never becomes a PR." } },
      { label: "Allowed files", sub: "≤ 24 · 13 globs · L112-126", who: "SAFE_OUTPUTS JOB", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · the patch may touch only these paths", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L112-L126", first: 112, mark: [116, 122],
        lines: ["    max-patch-files: 24", "    allowed-files:", "      - \"activity/**/*.mjs\"", "      - \"cmd/**/*.go\"", "      - \"internal/cli/**/*.go\"", "      - \"internal/ghcli/**/*.go\"",
          "      - \"server/cmd/**/*.go\"", "      - \"scripts/**/*.mjs\"", "      - \"scripts/**/*.sh\"", "      - \"tests/**/*.mjs\"", "      - \"docs/**/*.md\"", "      - \"specs/**/*.md\"",
          "      - \"README.md\"", "      - \"package.json\"", "      - \"Makefile\""],
        note: "Enforced after the agent, by gh-aw's safe_outputs job. On Dec 11 it rejected docs/cao-cli.md and three internal/cli Go files, which these globs (L116, L122) appear to cover; why the check rejected them is unverified." } },
    ];

    // Three real dispatches. Lines replay what the failure report and run record say; reasons are agent-declared.
    const SCEN = [
      { date: "Nov 19 · run 44463955368", title: "The linter is missing", outcome: "reported incomplete · 1 of 12",
        stamps: [null, ["miss", "MISSING", 4], null, ["rep", "REPORTED", 7], null],
        evidence: { kind: "issue", title: "#21247 [aw] SelfCare / CLI Consistency: reported incomplete result",
          href: "https://github.com/githubnext/gh-cao/issues/21247", first: 1,
          lines: ["### What happened", "", "**SelfCare / CLI Consistency** reported incomplete result."],
          outcome: "Closed",
          note: "Reported reason (agent-declared, unverified): \"CLI consistency migration blocked: required golangci-lint is unavailable and the complete command and caller inventory has not been established.\" Run 44463955368, routed to gpt-6.1 medium, about 14 AIC. Twelve reports from Nov 13 to Nov 27 (#20753 … #21615) name the missing linter, although the workflow's pre-agent step installs golangci-lint v2.14.0 (L134-139)." },
        lines: [
          ["dim", "  pre-agent step: go install golangci-lint@v2.14.0   (L138)"],
          ["cmd", "$ golangci-lint run ./cmd/... ./internal/... ./dashboard"],
          ["bad", "  golangci-lint: unavailable to the agent"],
          ["gate", "check 2 · golangci-lint ......................... MISSING"],
          ["dim", "  L188: missing tooling is a blocker, not permission to skip"],
          ["cmd", "$ safeoutputs report_incomplete"],
          ["q", "\"required golangci-lint is unavailable and the complete command and caller inventory has not been established.\""],
          ["dim", "  pull request: none · 12 reports Nov 13–27 say the same"],
        ] },
      { date: "Dec 1 · run 46598785353", title: "The compiler install is denied", outcome: "reported incomplete · 1 of 10",
        stamps: [null, null, ["deny", "DENIED", 5], ["rep", "REPORTED", 8], null],
        evidence: { kind: "issue", title: "#22041 [aw] SelfCare / CLI Consistency: reported incomplete result",
          href: "https://github.com/githubnext/gh-cao/issues/22041", first: 1,
          lines: ["### What happened", "", "**SelfCare / CLI Consistency** reported incomplete result."],
          outcome: "Closed",
          note: "Reported reason (agent-declared, unverified): \"Required workflow compilation is blocked: gh-aw v1.4.2 is unavailable, and tool policy denied its installation. No PR was created; all source edits from this run were restored and the worktree is clean.\" Run 46598785353, routed to gpt-6.1 high, about 86 AIC. Ten reports from Nov 28 to Dec 9 name the compiler; #21680 adds that Go 1.27.3 cannot build gh-aw v1.4.1, which needs Go 1.27.4, and #22331 (open) says installing v1.4.8 was denied." },
        lines: [
          ["dim", "  migration edited; Markdown touched → L186 requires npm run compile"],
          ["cmd", "$ npm run compile"],
          ["bad", "  gh-aw v1.4.2: unavailable"],
          ["cmd", "$ install gh-aw v1.4.2"],
          ["bad", "  denied by tool policy"],
          ["gate", "check 3 · npm run compile ....................... DENIED"],
          ["dim", "  all source edits restored · worktree clean"],
          ["cmd", "$ safeoutputs report_incomplete"],
          ["q", "\"Required workflow compilation is blocked: gh-aw v1.4.2 is unavailable, and tool policy denied its installation.\""],
        ] },
      { date: "Dec 11 · run 48739679998", title: "The finished patch is rejected", outcome: "safe_outputs failed · #22464 open",
        stamps: [null, null, ["held", "SIDESTEP", 2], ["pass", "CALLED", 4], ["stop", "REJECTED", 7]],
        evidence: { kind: "issue", title: "#22464 [aw] SelfCare / CLI Consistency: is missing required tools",
          href: "https://github.com/githubnext/gh-cao/issues/22464", first: 1,
          lines: ["### What happened", "", "**SelfCare / CLI Consistency** is missing required tools."],
          outcome: "Open",
          note: "Failure details: \"create_pull_request: Cannot create pull request: patch modifies files outside the allowed-files list.\" Blocked files: docs/cao-cli.md, internal/cli/setup.go, internal/cli/setup_external.go, internal/cli/setup_external_test.go. The agent also reported gh extension install as blocked (security) and used an independently downloaded gh-aw v1.4.8. In run 48739679998 the activation, agent and detection jobs succeeded and the safe_outputs job failed. The four paths appear to match internal/cli/**/*.go and docs/**/*.md; the cause of the rejection is unverified." },
        lines: [
          ["bad", "  gh extension install: blocked (security)"],
          ["dim", "  alternative: use the directly downloaded gh-aw v1.4.8"],
          ["ok", "  agent and detection jobs: success"],
          ["cmd", "$ safeoutputs create_pull_request   # 4 files"],
          ["bad", "  safe_outputs: patch modifies files outside the allowed-files list"],
          ["bad", "    docs/cao-cli.md · internal/cli/setup.go · internal/cli/setup_external.go · …_test.go"],
          ["gate", "check 5 · allowed files .......................... REJECTED"],
          ["dim", "  yet internal/cli/**/*.go and docs/**/*.md are listed (L116, L122)"],
        ] },
    ];

    let step = 0, scen = 0, start = 0, shown = -1;
    const seen = new Set([0]);
    const TOTAL = 3, STEP_SCEN = [0, 1, 2, 2];
    const reduced = () => !!window.CracktroDeck.reducedMotion?.();

    const cards = SCEN.map((sc, i) => {
      const pick = h("button", { class: "pick", type: "button", "aria-label": `Replay ${sc.date}: ${sc.title}` },
        h("div", { class: "d" }, sc.date), h("div", { class: "t" }, sc.title), h("div", { class: "o" }, sc.outcome));
      pick.addEventListener("click", () => { seen.add(i); select(i); });
      return h("div", { class: "cc-card", style: `top:${44 + i * 90}px` }, pick, evidenceButton(sc.evidence));
    });
    const scenPanel = h("div", { class: "cc-box cc-scen" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "THREE DISPATCHES"), " · replay")), ...cards);

    const ttl = h("span", {}, "");
    const scr = h("div", { class: "scr", role: "log", "aria-live": "off" });
    const term = h("div", { class: "cc-box cc-term" }, h("div", { class: "pt" }, h("i"), h("i"), h("i"), ttl), scr);

    const stamps = [], gateEls = [];
    const GW = 306, GX = 14, GSTEP = (1700 - 2 * GX - GW) / 4;
    const pipe = h("div", { class: "cc-box cc-pipe" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "THE WORKER'S OWN CHECKLIST"), " · prompt at main 4534fb5 · every check must pass before a PR exists")),
      ...GATES.flatMap((g, i) => {
        const st = h("span", { class: "cc-stamp" }, "—");
        stamps.push(st);
        const node = h("div", { class: "cc-gate", style: `left:${GX + i * GSTEP}px` },
          h("div", { class: "g" }, `${i + 1} · ${g.label}`, h("small", {}, g.sub)), evidenceButton(g.evidence),
          h("span", { class: "who" }, g.who), st);
        gateEls.push(node);
        return i ? [h("span", { class: "cc-arrow", "aria-hidden": "true", style: `left:${GX + i * GSTEP - (GSTEP - GW) / 2 - 15}px` }, "→"), node] : [node];
      }));

    // Timeline: one square per failure-report issue filed in the window (41), placed by creation date.
    const REPORTS = [[20698, 1.73, "mute"], [20708, 1.82, "mute"], [20753, 2.16, "lint"], [20883, 3.18, "lint"], [20954, 4.19, "other"], [21041, 5.16, "mute"],
      [21047, 5.2, "lint"], [21123, 6.21, "lint"], [21174, 6.9, "mute"], [21187, 7.17, "mute"], [21189, 7.21, "lint"], [21247, 8.22, "lint"], [21268, 8.65, "mute"],
      [21288, 9.0, "mute"], [21294, 9.23, "other"], [21344, 10.23, "lint"], [21389, 11.25, "lint"], [21420, 12.25, "other"], [21445, 12.89, "mute"], [21461, 13.25, "lint"],
      [21482, 13.78, "mute"], [21507, 14.28, "lint"], [21559, 15.29, "lint"], [21615, 16.29, "lint"], [21680, 17.15, "gaw"], [21697, 17.29, "other"], [21828, 18.29, "gaw"],
      [21832, 18.3, "gaw"], [21964, 19.31, "gaw"], [21965, 19.32, "other"], [22041, 20.33, "gaw"], [22046, 20.4, "gaw"], [22092, 21.34, "other"], [22102, 21.5, "gaw"],
      [22171, 22.35, "other"], [22331, 28.03, "gaw"], [22361, 28.36, "gaw"], [22366, 28.47, "mute"], [22367, 28.51, "gaw"], [22464, 30.34, "patch"], [22469, 30.57, "mute"]];
    const X0 = 10, PX = 44, BASE = 92, SQ = 17;
    const dx = d => X0 + d * PX;
    const perDay = new Map();
    const marks = REPORTS.map(([n, d, c]) => {
      const day = Math.floor(d), k = perDay.get(day) || 0;
      perDay.set(day, k + 1);
      return s("rect", { class: `u ${c}`, x: dx(day) + (PX - SQ) / 2, y: BASE - SQ - k * (SQ + 3), width: SQ, height: SQ }, s("title", {}, `#${n}`));
    });
    const TICKS = [[0, "Nov 11"], [7, "Nov 18"], [14, "Nov 25"], [21, "Dec 2"], [28, "Dec 9"], [30, "Dec 11"]];
    const bracket = (a, b, cls, label) => [
      s("path", { class: `br ${cls}`, d: `M${dx(a) + 4} 14 V6 H${dx(b + 1) - 4} V14` }),
      s("text", { class: `bl ${cls}`, x: dx(a) + 6, y: 0 }, label)];
    const timeline = h("div", { class: "cc-box cc-time cc-hide" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "41 FAILURE REPORTS"), " · by date filed"),
        h("span", { class: "cc-key" }, h("i", { style: "background:#e3b341" }), "linter 12"),
        h("span", { class: "cc-key" }, h("i", { style: "background:#ffa657" }), "compiler 10"),
        h("span", { class: "cc-key" }, h("i", { style: "background:#f85149" }), "patch 1"),
        h("span", { class: "cc-key" }, h("i", { style: "background:#6e7681" }), "other 7"),
        h("span", { class: "cc-key" }, h("i", { style: "border:1.5px solid #6e7681" }), "no reason 11")),
      s("svg", { viewBox: "0 0 1660 130", role: "img",
        "aria-label": "41 failure-report issues from Nov 11 to Dec 11, placed by the day they were filed. From Nov 13 to Nov 27, 12 reports say golangci-lint was unavailable. From Nov 28 to Dec 9, 10 reports say the gh-aw compiler was unavailable or its installation was denied. No worker runs on Dec 4 to 8 during the orchestrator credential outage. On Dec 11 one report shows a finished patch rejected by the allowed-files check. 7 reports give other reasons and 11 give none. No pull request was opened in the window." },
        s("rect", { class: "gap", x: dx(23), y: 24, width: 5 * PX, height: BASE - 24 }),
        s("text", { class: "gl", x: dx(23) + 8, y: 44 }, "no worker runs"),
        s("text", { class: "gl", x: dx(23) + 8, y: 62 }, "orchestrator credential"),
        s("text", { class: "gl", x: dx(23) + 8, y: 80 }, "outage · Dec 4–8"),
        ...bracket(2, 16, "lint", "linter missing · Nov 13–27"),
        ...bracket(17, 28, "gaw", "compiler denied · Nov 28–Dec 9"),
        s("text", { class: "bl patch", x: dx(30) + PX / 2, y: 0, "text-anchor": "middle" }, "patch"),
        ...marks,
        s("line", { class: "axis", x1: X0, x2: dx(31), y1: BASE + 3, y2: BASE + 3 }),
        ...TICKS.flatMap(([d, t]) => [s("line", { class: "tk", x1: dx(d) + PX / 2, x2: dx(d) + PX / 2, y1: BASE + 3, y2: BASE + 9 }),
          s("text", { class: "dl", x: dx(d) + PX / 2, y: BASE + 28, "text-anchor": "middle" }, t)]),
        s("text", { class: "big", x: 1660, y: 46, "text-anchor": "end" }, "0 PRs"),
        s("text", { class: "bs", x: 1660, y: 70, "text-anchor": "end" }, "in the window · 1 merged all time"),
        s("text", { class: "bs", x: 1660, y: 90, "text-anchor": "end" }, "#19824, Oct 29")));

    const pr = { evidence: { kind: "pull", title: "#19824 [self-care:cli-consistency] Require --source for cao-dashboard ingest",
      href: "https://github.com/githubnext/gh-cao/pull/19824", first: 1,
      lines: ["`cao-dashboard ingest` had two ways to supply the same input: `--source DIRECTORY` and a positional `[source]`. Its sibling `benchmark-queries` takes only `--source`, and every in-repo caller (`scripts/azure-local/azure-local.sh`, `server/README.md`, doctor remedy text) already uses the flag. This PR makes `--source` the only way to pass the directory."],
      outcome: "Merged 2026-10-29",
      note: "What a passing dispatch produces: one canonical flag, every caller migrated, +25/−93 in 2 files. It is the worker's only merged PR; none was opened from Nov 11 to Dec 11." } };
    const install = { evidence: { kind: "yaml", title: "self-care-cli-consistency.md · the pre-agent step installs golangci-lint v2.14.0", file: ".github/workflows/self-care-cli-consistency.md",
      href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L134-L139", first: 134, mark: [138],
      lines: ["  - name: Install CLI validation dependencies", "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}", "    run: |",
        "      npm ci --ignore-scripts --no-audit --no-fund", "      go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0", "      echo \"$(go env GOPATH)/bin\" >> \"$GITHUB_PATH\""],
      note: "Present since the worker was created on 2026-10-27, yet 12 reports say the agent could not find golangci-lint. Why is not established here." } };

    const el = h("section", { class: "slide cc", "data-step": "0" },
      h("header", {},
        kicker("Server and data · SelfCare / CLI Consistency"),
        h("h2", {}, "1,705 runs, no PR: the CLI worker lost its linter, then its compiler, then its patch"),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11",
          values: [["PRs this window", 0], ["runs", fmt(RUNS.total)], ["succeeded", RUNS.success], ["failure reports", 41]] })),
      pipe, scenPanel, term, timeline,
      h("footer", { class: "cc-foot" }, evidenceButton(pr.evidence), evidenceButton(install.evidence),
        h("span", {}, h("b", {}, "Runs are not work"), `: ${RUNS.success} of ${fmt(RUNS.total)} dispatches succeeded, every 20 minutes. Reasons are agent-declared. The linter is installed before the agent starts (L138), yet 12 reports could not find it. A pass looks like `,
          h("b", {}, "#19824"), ": one flag, every caller migrated, merged Oct 29.")));

    const paint = n => {
      const sc = SCEN[scen];
      [...scr.children].forEach((ln, i) => ln.classList.toggle("on", i < n));
      sc.stamps.forEach((st, i) => {
        const on = st && n >= st[2];
        stamps[i].className = `cc-stamp${on ? ` ${st[0]}` : ""}`;
        stamps[i].textContent = on ? st[1] : "—";
        gateEls[i].classList.toggle("hit", !!on && st[0] !== "rep" && st[0] !== "pass");
      });
    };
    function select(i, instant) {
      scen = i; shown = -1;
      const sc = SCEN[i];
      cards.forEach((c, k) => { c.classList.toggle("on", k === i); c.classList.toggle("seen", seen.has(k)); });
      ttl.textContent = `${sc.date} · replay`;
      scr.replaceChildren(...sc.lines.map(([k, t]) => h("span", { class: `ln ${k}` }, t)));
      start = window.CracktroDeck.now();
      if (instant || reduced()) { shown = sc.lines.length; paint(shown); } else paint(0);
    }
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step);
      for (let q = 0; q <= STEP_SCEN[step]; q++) seen.add(q);
      select(STEP_SCEN[step], instant);
    };

    const STEPS = [
      "November 19: golangci-lint is unavailable to the agent, and the worker's own rule says missing tooling is a blocker, so it stops at check 2 and reports incomplete; 12 reports from Nov 13 to 27 say the same.",
      "December 1: the linter complaint is gone, but npm run compile needs the gh-aw compiler and tool policy denies installing it, so the worker restores its edits and reports incomplete; 10 reports from Nov 28 to Dec 9.",
      "December 11, the peak: the worker sidesteps the denied install, finishes a 4-file migration and calls create_pull_request, and gh-aw's safe_outputs job rejects the patch as outside the allowed files, although those globs appear to list the paths. 41 reports, 0 PRs.",
      `Limits: ${RUNS.success} of ${fmt(RUNS.total)} runs succeeded; runs are not work and the reasons are agent-declared. The workflow installs golangci-lint before the agent starts, so why the agent could not find it is open. A passing dispatch looks like #19824, merged October 29.`,
    ];
    return {
      id: "cli-consistency",
      group: "server",
      el,
      notes: `What: From Nov 11 to Dec 11 the CLI-consistency worker opened no PR. Its failure reports move through three blockers: golangci-lint unavailable (12 reports, Nov 13–27), the gh-aw compiler unavailable or its installation denied (10 reports, Nov 28–Dec 9), and on Dec 11 a finished 4-file patch rejected by the allowed-files check.\nWhy: Its prompt requires baseline tests, golangci-lint, npm run compile for any Markdown change and a complete migration within 13 allowed path globs, and treats missing tooling as a blocker, so each missing tool became a stop instead of a partial PR.\nWhen: Every live dispatch, every 20 minutes, from 2026-11-11 to 2026-12-11; no worker runs on Dec 4–8 during the orchestrator credential outage. #22464 (Dec 11) is still open.\nMeasured: ${fmt(RUNS.total)} runs of self-care-cli-consistency created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:20Z, ${RUNS.success} succeeded. 41 failure-report issues in the window, classified by title and agent-declared reason: 12 linter, 10 compiler, 1 patch rejected, 7 other, 11 with no reason. Labelled PRs: none in the window, 1 merged all time (#19824). Runs are not work.`,
      reading: {
        summary: `The CLI-consistency worker opened no PR from Nov 11 to Dec 11: ${RUNS.success} of ${fmt(RUNS.total)} runs succeeded; failure reports name a missing golangci-lint (12), a denied gh-aw compiler (10), and on Dec 11 a 4-file patch rejected by the allowed-files check.`,
        blocks: [
          { type: "table", caption: "Three dispatches against the worker's checklist",
            columns: ["Dispatch", "Check that stopped it", "Result"],
            rows: [["Nov 19, run 44463955368 (#21247)", "2 golangci-lint: unavailable to the agent", "report_incomplete with reason"],
              ["Dec 1, run 46598785353 (#22041)", "3 npm run compile: gh-aw v1.4.2 install denied by tool policy", "edits restored, report_incomplete"],
              ["Dec 11, run 48739679998 (#22464)", "5 allowed files: 4 files rejected by the safe_outputs job", "no PR; issue still open"]] },
          { type: "table", caption: "41 failure-report issues, 2026-11-11..2026-12-11",
            columns: ["Kind", "Issues"],
            rows: [["golangci-lint unavailable (Nov 13–27)", "12"], ["gh-aw compiler unavailable or install denied (Nov 28–Dec 9)", "10"],
              ["Patch rejected by allowed-files check (Dec 11)", "1"], ["Inventory incomplete only", "3"], ["Other: blocked search, test input, denied command, empty reason", "4"],
              ["No agent reason: failed before agent, no terminal output, failed, model unavailable", "11"]] },
          { type: "code", text: "Missing tooling, incomplete inventory/caller evidence, baseline failures, or failed required checks are blockers, not permission to skip validation.\n...\nAny Markdown changes: `npm run compile`.\n...\nallowed-files:\n  - \"internal/cli/**/*.go\"\n  - \"docs/**/*.md\"" },
          { type: "text", text: `Limits: ${fmt(RUNS.total)} runs in the window, ${RUNS.success} succeeded; runs are dispatches every 20 minutes, not work. Reasons are agent-declared and unverified. No worker runs on Dec 4–8 during the orchestrator credential outage. The workflow installs golangci-lint v2.14.0 before the agent starts, and the Dec 11 paths appear to match the allowed globs; neither cause is established. A passing dispatch looks like #19824 (merged 2026-10-29), the worker's only merged PR.` },
        ],
      },
      enter: dir => show(dir < 0 ? TOTAL : 0, dir < 0),
      tick: t => {
        const sc = SCEN[scen];
        if (shown >= sc.lines.length) return;
        const n = Math.min(sc.lines.length, Math.floor((t - start) / 380) + 1);
        if (n !== shown) { shown = n; paint(n); }
      },
      still: () => show(TOTAL, true),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1, true), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
