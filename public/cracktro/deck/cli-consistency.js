// cli-consistency: how far each blocker phase let the CLI-consistency worker get along its own checklist, with one real dispatch replayed per phase.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/cli-consistency.md.
window.CracktroDeck.slide({
  id: "cli-consistency",
  css: `
    .cc { color: #f0f6fc; }
    .cc header { position: absolute; top: 56px; left: 110px; right: 110px; }
    .cc h2 { margin: 10px 0 12px; max-width: 1700px; font: 750 46px/1.08 var(--display, var(--sans)); letter-spacing: -.03em; white-space: nowrap; }
    .cc-box { position: absolute; border: 1.5px solid #30363d; border-radius: 14px; background: #0d1117e6; }
    .cc-box .pt { position: absolute; left: 20px; right: 20px; top: 12px; display: flex; align-items: center; gap: 12px;
      color: #8b949e; font: 600 16px/1.3 var(--mono); letter-spacing: .06em; }
    .cc-box .pt b { color: #f0f6fc; font-weight: 650; }
    .cc-ev { position: absolute; z-index: 2; }
    .cc-lad { left: 110px; top: 204px; width: 1700px; height: 470px; }
    .cc-col { position: absolute; top: 44px; height: 70px; box-sizing: border-box; padding: 6px 6px 0 12px; border-left: 1.5px solid #30363d; }
    .cc-col .g { color: #f0f6fc; font: 650 18px/1.2 var(--sans); white-space: nowrap; }
    .cc-col small { display: block; margin-top: 4px; color: #8b949e; font: 500 14px/1.2 var(--mono); white-space: nowrap; }
    .cc-col .cc-ev { right: 8px; top: 30px; }
    .cc-after { position: absolute; top: 44px; bottom: 34px; background: #6e768114; border-radius: 0 10px 10px 0; }
    .cc-after span { position: absolute; left: 12px; bottom: 6px; color: #8b949e; font: 600 12px var(--mono); letter-spacing: .08em; }
    .cc-goal { position: absolute; top: 44px; bottom: 34px; border: 2px dashed #484f58; border-radius: 10px; }
    .cc-row { position: absolute; left: 0; right: 0; height: 96px; transition: opacity .5s; }
    .cc-row.off { opacity: 0; visibility: hidden; }
    .cc-row button.pick { all: unset; cursor: pointer; position: absolute; left: 14px; top: 6px; width: 284px; height: 84px;
      box-sizing: border-box; padding: 6px 12px; border-left: 4px solid transparent; border-radius: 8px; }
    .cc-row button.pick:focus-visible { outline: 2px solid #79c0ff; outline-offset: 2px; }
    .cc-row.on button.pick { border-left-color: #f0f6fc; background: #ffffff0d; }
    .cc-row .sp { color: #f0f6fc; font: 700 22px/1.15 var(--sans); }
    .cc-row .sp em { font-style: normal; color: #8b949e; font: 500 16px var(--mono); }
    .cc-row .un { display: flex; gap: 4px; margin: 7px 0 6px; }
    .cc-row .un i { width: 12px; height: 12px; border-radius: 2px; background: #8b949e; }
    .cc-row .wy { color: #8b949e; font: 500 15px/1.2 var(--mono); white-space: nowrap; }
    .cc-row .cc-ev { left: 262px; top: 4px; }
    .cc-track { position: absolute; top: 46px; height: 2px; background: repeating-linear-gradient(90deg, #484f58 0 6px, transparent 6px 12px); }
    .cc-bar { position: absolute; top: 31px; height: 32px; width: 0; border-radius: 6px 0 0 6px; background: #484f58;
      transition: width .9s cubic-bezier(.3,.7,.3,1); }
    .cc-wall { position: absolute; top: 16px; width: 12px; height: 62px; margin-left: -6px; border-radius: 3px; background: #f85149;
      opacity: 0; transform: scaleY(.3); transition: opacity .25s .85s, transform .25s .85s; }
    .cc-wl { position: absolute; top: 0; transform: translateX(calc(-100% - 12px)); color: #ffa198; font: 800 20px var(--mono); letter-spacing: .06em;
      opacity: 0; transition: opacity .25s .95s; }
    .cc-row.go .cc-wall { opacity: 1; transform: none; } .cc-row.go .cc-wl { opacity: 1; }
    .cc-side { position: absolute; top: 4px; color: #8b949e; font: 500 14px var(--mono); white-space: nowrap; opacity: 0; transition: opacity .3s .6s; }
    .cc-row.go .cc-side { opacity: 1; }
    .cc-none { position: absolute; top: 34px; color: #6e7681; font: 600 18px var(--mono); text-align: center; }
    .cc-cap { position: absolute; left: 20px; bottom: 9px; color: #8b949e; font: 500 14px var(--sans); }
    .cc-term { left: 110px; top: 694px; width: 1130px; height: 286px; background: #010409f2; }
    .cc-term .pt i { width: 12px; height: 12px; border-radius: 50%; display: inline-block; }
    .cc-term .pt i:nth-child(1) { background: #f85149aa; } .cc-term .pt i:nth-child(2) { background: #d29922aa; } .cc-term .pt i:nth-child(3) { background: #2ea043aa; }
    .cc-term .scr { position: absolute; left: 22px; right: 22px; top: 44px; bottom: 10px; overflow: hidden;
      color: #c9d1d9; font: 500 16px/23px var(--mono); }
    .cc-term .ln { display: block; white-space: pre-wrap; opacity: 0; transform: translateY(4px); transition: opacity .18s, transform .18s; }
    .cc-term .ln.on { opacity: 1; transform: none; }
    .cc-term .cmd { color: #79c0ff; } .cc-term .ok { color: #7ee787; } .cc-term .bad { color: #ffa198; }
    .cc-term .gate { color: #f0f6fc; font-weight: 700; } .cc-term .q { color: #e3b341; padding-left: 2ch; } .cc-term .dim { color: #8b949e; }
    .cc-out { left: 1260px; top: 694px; width: 550px; height: 286px; }
    .cc-out .big { position: absolute; left: 22px; top: 50px; font: 800 78px/1 var(--display, var(--sans)); letter-spacing: -.03em; }
    .cc-out .big small { margin-left: 12px; color: #8b949e; font: 600 20px var(--sans); letter-spacing: 0; }
    .cc-out .base { position: absolute; left: 22px; right: 22px; top: 136px; color: #c9d1d9; font: 500 16px/1.4 var(--sans); padding-left: 46px; }
    .cc-out .base .cc-ev { left: 0; top: 0; }
    .cc-out .base b, .cc-out .lim b { color: #f0f6fc; }
    .cc-out .lim { position: absolute; left: 22px; right: 22px; top: 196px; padding-left: 46px; color: #8b949e; font: 500 14px/1.4 var(--sans);
      opacity: 0; visibility: hidden; transition: opacity .5s; }
    .cc-out .lim .cc-ev { left: 0; top: 0; }
    .cc[data-step="3"] .cc-out .lim { opacity: 1; visibility: visible; }
    .cc.cc-now * { transition: none !important; }
    @media (prefers-reduced-motion: reduce) { .cc-row, .cc-bar, .cc-wall, .cc-wl, .cc-side, .cc-term .ln, .cc-out .lim { transition: none; } }
    body.light .cc-box { background: #ffffffee; border-color: #d0d7de; }
    body.light .cc-box .pt b, body.light .cc-col .g, body.light .cc-row .sp, body.light .cc-out .base b, body.light .cc-out .lim b { color: #24292f; }
    body.light .cc-col { border-left-color: #d0d7de; }
    body.light .cc-col small, body.light .cc-row .sp em, body.light .cc-row .wy, body.light .cc-side, body.light .cc-cap,
      body.light .cc-after span, body.light .cc-out .big small, body.light .cc-out .lim { color: #57606a; }
    body.light .cc-after { background: #6e76811a; }
    body.light .cc-goal { border-color: #afb8c1; }
    body.light .cc-row .un i { background: #6e7781; }
    body.light .cc-row.on button.pick { border-left-color: #24292f; background: #0000000a; }
    body.light .cc-track { background: repeating-linear-gradient(90deg, #afb8c1 0 6px, transparent 6px 12px); }
    body.light .cc-bar { background: #d0d7de; }
    body.light .cc-wall { background: #cf222e; } body.light .cc-wl { color: #cf222e; }
    body.light .cc-none { color: #6e7781; }
    body.light .cc-out .base { color: #24292f; }
    body.light .cc-term { background: #f6f8faf2; }
    body.light .cc-term .scr { color: #24292f; }
    body.light .cc-term .cmd { color: #0550ae; } body.light .cc-term .ok { color: #1a7f37; } body.light .cc-term .bad { color: #cf222e; }
    body.light .cc-term .gate { color: #24292f; } body.light .cc-term .q { color: #9a6700; } body.light .cc-term .dim { color: #57606a; }
  `,
  build: ({ h, kicker, measured, evidenceButton }) => {
    const RUNS = { total: 1705, success: 145 };
    const fmt = n => n.toLocaleString("en-US");
    const ev = (cfg, style) => h("span", { class: "cc-ev", ...(style && { style }) }, evidenceButton(cfg));
    // The worker's own validation contract, in the order a dispatch meets it; the last check runs in gh-aw's safe_outputs job.
    const GATES = [
      { label: "Baseline tests", sub: "L181", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · establish a passing baseline first", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L181", first: 181, mark: [181],
        lines: ["Before editing, run the focused existing tests for the selected behavior to establish a passing baseline. After editing, run the same tests plus new regression tests, then all applicable checks:"],
        note: "The prompt makes a passing baseline the first step of every migration." } },
      { label: "golangci-lint", sub: "L184-188", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · Go lint required; missing tooling is a blocker", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L184-L188", first: 184, mark: [184, 185, 188],
        lines: [
          "- Root Go CLI changes: `gofmt` on changed Go files, `golangci-lint run ./cmd/... ./internal/... ./dashboard`, and `make check`. Verify `gh cao` help/version and affected offline commands without Node.js on `PATH`.",
          "- Server Go entry-point changes: `gofmt` on changed Go files; from `server/`, run `golangci-lint run ./...`, `go vet ./...`, and `go test ./...`. Run root Go checks too if moving commands between Go modules.",
          "- Shell changes: `bash -n` and `shellcheck` on changed shell scripts. Documentation changes under `docs/`: `npm run docs:build`. Any Markdown changes: `npm run compile`.",
          "",
          "Missing tooling, incomplete inventory/caller evidence, baseline failures, or failed required checks are blockers, not permission to skip validation. Review the final diff for unrelated edits and secrets."],
        note: "Twelve failure reports from Nov 13 to Nov 27 say golangci-lint was unavailable to the agent, and L188 turns that into a stop." } },
      { label: "npm run compile", sub: "needs gh-aw · L186", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · any Markdown change requires npm run compile", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L186", first: 186, mark: [186],
        lines: ["- Shell changes: `bash -n` and `shellcheck` on changed shell scripts. Documentation changes under `docs/`: `npm run docs:build`. Any Markdown changes: `npm run compile`."],
        note: "`npm run compile` runs `gh aw compile`, so any migration that touches docs needs the gh-aw compiler. Ten reports from Nov 28 to Dec 9 say it was unavailable or its installation was denied." } },
      { label: "create_pull_request", sub: "L190", who: "AGENT", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · one draft PR, only for a complete migration", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L190", first: 190, mark: [190],
        lines: ["Call `create_pull_request` exactly once only for a complete migration with passing required checks. Supply an unprefixed subject; the configured `title-prefix` is added automatically. Do not repeat it or add a semantically equivalent category prefix. The draft PR must include the selected ownership boundary, evidence of duplication or misplacement, before/after command map, intentional breaking changes, callers/docs migrated, removed-reference search results, tests and checks, and any remaining inventory gaps. Include a `### Control Plane` section with correlation ID `${{ inputs.correlation_id }}`, central repository `${{ inputs.central_repo }}`, and control plane run `${{ inputs.control_plane_run_url }}`."],
        note: "Otherwise the worker must call noop or report incomplete; a partial migration never becomes a PR." } },
      { label: "Allowed files", sub: "13 globs · L112-126", who: "SAFE_OUTPUTS JOB", evidence: {
        kind: "yaml", title: "self-care-cli-consistency.md · the patch may touch only these paths", file: ".github/workflows/self-care-cli-consistency.md", href: "https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-cli-consistency.md?plain=1#L112-L126", first: 112, mark: [116, 122],
        lines: ["    max-patch-files: 24", "    allowed-files:", "      - \"activity/**/*.mjs\"", "      - \"cmd/**/*.go\"", "      - \"internal/cli/**/*.go\"", "      - \"internal/ghcli/**/*.go\"",
          "      - \"server/cmd/**/*.go\"", "      - \"scripts/**/*.mjs\"", "      - \"scripts/**/*.sh\"", "      - \"tests/**/*.mjs\"", "      - \"docs/**/*.md\"", "      - \"specs/**/*.md\"",
          "      - \"README.md\"", "      - \"package.json\"", "      - \"Makefile\""],
        note: "Enforced after the agent, by gh-aw's safe_outputs job. On Dec 11 it rejected docs/cao-cli.md and three internal/cli Go files, which these globs (L116, L122) appear to cover; why the check rejected them is unverified." } },
    ];

    const SCEN = [
      { date: "Nov 19 · run 44463955368", span: "Nov 13–27", n: 12, why: "golangci-lint unavailable", stop: 2, wall: "MISSING",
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
      { date: "Dec 1 · run 46598785353", span: "Nov 28–Dec 9", n: 10, why: "gh-aw install denied", stop: 3, wall: "DENIED",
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
      { date: "Dec 11 · run 48739679998", span: "Dec 11", n: 1, why: "patch rejected · #22464 open", stop: 5, wall: "REJECTED",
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

    let step = 0, scen = 0, start = 0, shown = -1;
    const TOTAL = 3, STEP_ROWS = [1, 2, 3, 3];
    const reduced = () => !!window.CracktroDeck.reducedMotion?.();

    // Ladder geometry (box px): a label gutter, then five checks and the pull request they guard.
    const LG = 330, CW = (1700 - LG - 20) / 6, colX = i => LG + i * CW;
    const ROW0 = 128, RH = 104;
    const cols = GATES.map((g, i) => h("div", { class: "cc-col", style: `left:${colX(i)}px;width:${CW}px` },
      h("div", { class: "g" }, `${i + 1} · ${g.label}`), h("small", {}, g.sub), ev(g.evidence)));
    const goal = h("div", { class: "cc-goal", style: `left:${colX(5) + 8}px;width:${CW - 12}px` });
    const goalHead = h("div", { class: "cc-col", style: `left:${colX(5)}px;width:${CW}px;border:0` },
      h("div", { class: "g" }, "Pull request"), h("small", {}, "the goal"));
    const after = h("div", { class: "cc-after", style: `left:${colX(4)}px;width:${CW}px` }, h("span", {}, "AFTER THE AGENT"));

    const rows = SCEN.map((sc, i) => {
      const pick = h("button", { class: "pick", type: "button", "aria-label": `Replay ${sc.date}: ${sc.why}` },
        h("div", { class: "sp" }, sc.span, " ", h("em", {}, `× ${sc.n}`)),
        h("div", { class: "un", "aria-hidden": "true" }, ...Array.from({ length: sc.n }, () => h("i"))),
        h("div", { class: "wy" }, sc.why));
      pick.addEventListener("click", () => select(i));
      const end = colX(sc.stop - 1) + CW / 2;
      const bar = h("div", { class: "cc-bar" });
      const row = h("div", { class: "cc-row off", style: `top:${ROW0 + i * RH}px` },
        pick, ev(sc.evidence),
        h("div", { class: "cc-track", style: `left:${colX(0)}px;width:${colX(5) - colX(0)}px` }),
        bar,
        h("div", { class: "cc-wall", style: `left:${end}px` }),
        h("div", { class: "cc-wl", style: `left:${end}px` }, sc.wall),
        sc.stop === 5 ? h("div", { class: "cc-side", style: `left:${colX(2) + 12}px` }, "install sidestepped: downloaded gh-aw v1.4.8") : null,
        h("div", { class: "cc-none", style: `left:${colX(5)}px;width:${CW}px` }, "none"));
      bar.style.left = `${colX(0)}px`;
      return { row, bar, end };
    });
    const ladder = h("div", { class: "cc-box cc-lad" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "HOW FAR EACH BLOCKER LET IT GET"), " · the worker's own checklist, prompt at main 4534fb5")),
      after, goal, ...cols, goalHead, ...rows.map(r => r.row),
      h("div", { class: "cc-cap" }, "Bar: the furthest check a phase's failure reports name. One real dispatch per row replays below; click a row to replay it."));

    const ttl = h("span", {}, "");
    const scr = h("div", { class: "scr", role: "log", "aria-live": "off" });
    const term = h("div", { class: "cc-box cc-term" }, h("div", { class: "pt" }, h("i"), h("i"), h("i"), ttl), scr);

    const out = h("div", { class: "cc-box cc-out" },
      h("div", { class: "pt" }, h("span", {}, h("b", {}, "PULL REQUESTS OPENED"), " · Nov 11 → Dec 11")),
      h("div", { class: "big" }, "0", h("small", {}, `of ${fmt(RUNS.total)} runs`)),
      h("div", { class: "base" }, ev(pr.evidence), "A pass looks like ", h("b", {}, "#19824"), ", merged Oct 29: one flag, every caller migrated. Its only merged PR."),
      h("div", { class: "lim" }, ev(install.evidence),
        h("b", {}, "Limits: "), `${RUNS.success} runs succeeded; runs are dispatches, not work. Reasons are agent-declared. golangci-lint is installed before the agent (L138); why it was missing is open. No runs Dec 4–8 (credential outage); 18 more reports give other reasons or none.`));

    const el = h("section", { class: "slide cc", "data-step": "0" },
      h("header", {},
        kicker("Server and data · SelfCare / CLI Consistency"),
        h("h2", {}, "1,705 runs, no PR: the CLI worker lost its linter, then its compiler, then its patch"),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11",
          values: [["PRs this window", 0], ["runs", fmt(RUNS.total)], ["succeeded", RUNS.success], ["failure reports", 41]] })),
      ladder, term, out);

    const paint = n => [...scr.children].forEach((ln, i) => ln.classList.toggle("on", i < n));
    function select(i, instant) {
      scen = i; shown = -1;
      const sc = SCEN[i];
      rows.forEach((r, k) => r.row.classList.toggle("on", k === i));
      ttl.textContent = `${sc.date} · replay`;
      scr.replaceChildren(...sc.lines.map(([k, t]) => h("span", { class: `ln ${k}` }, t)));
      start = window.CracktroDeck.now();
      if (instant || reduced()) { shown = sc.lines.length; paint(shown); } else paint(0);
    }
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step);
      const now = instant || reduced();
      el.classList.toggle("cc-now", now);
      rows.forEach((r, i) => {
        const on = i < STEP_ROWS[step];
        r.row.classList.toggle("off", !on);
        r.row.classList.toggle("go", on);
        r.bar.style.width = on ? `${r.end - colX(0)}px` : "0px";
      });
      if (now) { void el.offsetWidth; el.classList.remove("cc-now"); }
      select(Math.min(step, 2), instant);
    };

    const STEPS = [
      "Nov 13–27: the first bar stops at check 2. golangci-lint is unavailable to the agent and the worker's own rule makes missing tooling a blocker, so 12 reports end in report_incomplete; the November 19 dispatch replays below.",
      "Nov 28–Dec 9: the second bar gets one check further and hits check 3. npm run compile needs the gh-aw compiler and tool policy denies installing it; 10 reports, edits restored each time.",
      "December 11, the peak: the third bar runs the whole agent checklist, sidestepping the install, and hits the wall after the agent: gh-aw's safe_outputs job rejects the 4-file patch as outside the allowed files, although those globs appear to list the paths. The pull request column stays empty.",
      `Limits: ${RUNS.success} of ${fmt(RUNS.total)} runs succeeded and runs are not work; reasons are agent-declared. The workflow installs golangci-lint before the agent starts, so why it was missing is open. A pass looks like #19824, merged October 29.`,
    ];
    return {
      id: "cli-consistency",
      group: "server",
      el,
      notes: `What: From Nov 11 to Dec 11 the CLI-consistency worker opened no PR. Each blocker phase got it one wall further along its own checklist: golangci-lint unavailable at check 2 (12 reports, Nov 13–27), the gh-aw compiler unavailable or its installation denied at check 3 (10 reports, Nov 28–Dec 9), and on Dec 11 a finished 4-file patch rejected at check 5 by the allowed-files check in the safe_outputs job.\nWhy: Its prompt requires baseline tests, golangci-lint, npm run compile for any Markdown change and a complete migration within 13 allowed path globs, and treats missing tooling as a blocker, so each missing tool became a stop instead of a partial PR. Clearing one wall only exposed the next.\nWhen: Every live dispatch, every 20 minutes, from 2026-11-11 to 2026-12-11; no worker runs on Dec 4–8 during the orchestrator credential outage. #22464 (Dec 11) is still open.\nMeasured: ${fmt(RUNS.total)} runs of self-care-cli-consistency created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:20Z, ${RUNS.success} succeeded. 41 failure-report issues in the window, classified by title and agent-declared reason: 12 linter, 10 compiler, 1 patch rejected, 7 other, 11 with no reason. Bars show the furthest check each phase's reports name, not checks verified as passed. Labelled PRs: none in the window, 1 merged all time (#19824). Runs are not work.`,
      reading: {
        summary: `The CLI-consistency worker opened no PR from Nov 11 to Dec 11 (${RUNS.success} of ${fmt(RUNS.total)} runs succeeded): each blocker got it one wall further, from a missing golangci-lint at check 2 (12 reports) to a denied gh-aw compiler at check 3 (10) to a 4-file patch rejected after the agent at check 5 on Dec 11.`,
        blocks: [
          { type: "table", caption: "How far each blocker phase got along the worker's checklist",
            columns: ["Phase", "Reports", "Wall", "Replayed dispatch"],
            rows: [["Nov 13–27", "12", "2 golangci-lint: unavailable to the agent", "Nov 19, run 44463955368 (#21247): report_incomplete"],
              ["Nov 28–Dec 9", "10", "3 npm run compile: gh-aw install denied by tool policy", "Dec 1, run 46598785353 (#22041): edits restored, report_incomplete"],
              ["Dec 11", "1", "5 allowed files: 4 files rejected by the safe_outputs job", "Dec 11, run 48739679998 (#22464): no PR, issue open"]] },
          { type: "table", caption: "41 failure-report issues, 2026-11-11..2026-12-11",
            columns: ["Kind", "Issues"],
            rows: [["golangci-lint unavailable (Nov 13–27)", "12"], ["gh-aw compiler unavailable or install denied (Nov 28–Dec 9)", "10"],
              ["Patch rejected by allowed-files check (Dec 11)", "1"], ["Inventory incomplete only", "3"], ["Other: blocked search, test input, denied command, empty reason", "4"],
              ["No agent reason: failed before agent, no terminal output, failed, model unavailable", "11"]] },
          { type: "code", text: "Missing tooling, incomplete inventory/caller evidence, baseline failures, or failed required checks are blockers, not permission to skip validation.\n...\nAny Markdown changes: `npm run compile`.\n...\nallowed-files:\n  - \"internal/cli/**/*.go\"\n  - \"docs/**/*.md\"" },
          { type: "text", text: `Limits: ${fmt(RUNS.total)} runs in the window, ${RUNS.success} succeeded; runs are dispatches every 20 minutes, not work. Reasons are agent-declared and unverified; a bar marks the furthest check a phase's reports name, not checks verified as passed. No worker runs on Dec 4–8 during the orchestrator credential outage. The workflow installs golangci-lint v2.14.0 before the agent starts, and the Dec 11 paths appear to match the allowed globs; neither cause is established. A passing dispatch looks like #19824 (merged 2026-10-29), the worker's only merged PR.` },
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
