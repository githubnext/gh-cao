// SelfCare guardrails (results band): Boundary map with travelling packets.
// Measured 2026-11-11..2026-12-11, snapshot 2026-12-11; refresh plan: refresh/self-care-guardrails.md.
window.CracktroDeck.slide({
  id: "self-care-guardrails",
  css: `
    .scg { --ac: #7ee787; color: #f0f6fc; }
    .scg header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .scg h2 { margin: 14px 0 12px; max-width: 1600px; font: 750 60px/1.02 var(--display, var(--sans)); letter-spacing: -.03em; }
    .scg .scg-map { position: absolute; left: 110px; top: 262px; width: 1700px; height: 640px; overflow: visible; }
    .scg text { fill: #c9d1d9; font: 500 21px var(--sans); }
    .scg .t-k { fill: #8b949e; font: 600 15px var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .scg .t-s { fill: #8b949e; font: 500 17px var(--sans); }
    .scg .t-m { fill: #c9d1d9; font: 500 19px var(--mono); }
    .scg .t-n { fill: #f0f6fc; font: 750 30px var(--mono); }
    .scg .t-big { fill: #f0f6fc; font: 750 56px var(--mono); letter-spacing: -.02em; }
    .scg text.scg-ac { fill: #7ee787; }
    .scg .zone { fill: #0d1117b3; stroke: #8b949e55; stroke-width: 2; transition: opacity .5s, stroke .5s; }
    .scg .zone.ctl { stroke: #4493f866; }
    .scg .zone.rev { stroke-dasharray: 10 8; }
    .scg[data-beat="2"] .zone.live { stroke: #7ee787; filter: drop-shadow(0 0 14px #2ea04366); }
    .scg .wall { stroke: #f0f6fc; stroke-width: 3; stroke-dasharray: 3 11; stroke-linecap: round; opacity: .55; }
    .scg .fm-out { --c: #7ee787; }
    .scg .fm-out.rev { --c: #8b949e; }
    .scg .gate { transition: transform .25s; }
    .scg .gate.bump { transform: scale(1.12); }
    .scg .gate.bump rect { stroke: #f0f6fc; }
    .scg .fence { opacity: .14; transition: opacity .5s; }
    .scg:not([data-beat="0"]) .fence { opacity: 1; }
    .scg[data-beat="2"] .fence, .scg[data-beat="3"] .fence { opacity: .55; }
    .scg .fence .dot { fill: #7ee787; }
    .scg .tally { opacity: 0; transform: translateY(10px); transition: opacity .6s, transform .6s; }
    .scg[data-beat="2"] .tally, .scg[data-beat="3"] .tally { opacity: 1; transform: none; }
    .scg[data-beat="3"] .tz { opacity: .4; }
    .scg .tz { transition: opacity .5s; }
    .scg .fail { opacity: 0; transition: opacity .6s; }
    .scg[data-beat="3"] .fail { opacity: 1; }
    .scg .fail .seg { transform-box: fill-box; transform-origin: left; transform: scaleX(0); transition: transform .9s cubic-bezier(.2,.7,.2,1); }
    .scg[data-beat="3"] .fail .seg { transform: scaleX(1); }
    .scg .fail .s0 { fill: #7ee787; } .scg .fail .s1 { fill: #8b949e; }
    .scg .fail .ptr { stroke: #7ee787; stroke-width: 2; stroke-dasharray: 5 5; }
    .scg .lock1 { opacity: 0; transition: opacity .5s; }
    .scg[data-beat="3"] .lock1 { opacity: 1; }
    .scg .route { fill: none; stroke: none; }
    .scg .pkt { fill: #aff5b4; opacity: 0; filter: drop-shadow(0 0 6px #7ee787); }
    .scg .pkt.stop { fill: #f0f6fc; filter: drop-shadow(0 0 6px #f0f6fc); }
    .scg .hov { cursor: help; }
    .scg .scg-ev { position: absolute; left: 470px; top: 300px; display: flex; gap: 12px; align-items: center; font: 500 17px var(--sans); color: #8b949e; opacity: 0; pointer-events: none; transition: opacity .5s; }
    .scg[data-beat="3"] .scg-ev { opacity: 1; pointer-events: auto; }
    .scg .ck-measured { position: absolute; left: 110px; top: 944px; }
    body.light .scg { color: #1f2328; }
    body.light .scg text { fill: #424a53; }
    body.light .scg .t-k, body.light .scg .t-s { fill: #59636e; }
    body.light .scg .t-n, body.light .scg .t-big { fill: #1f2328; }
    body.light .scg text.scg-ac { fill: #1a7f37; }
    body.light .scg .zone { fill: #ffffffcc; stroke: #d0d7de; }
    body.light .scg .zone.ctl { stroke: #0969da66; }
    body.light .scg[data-beat="2"] .zone.live { stroke: #1a7f37; filter: drop-shadow(0 0 10px #1a7f3733); }
    body.light .scg .wall { stroke: #57606a; }
    body.light .scg .fm-out { --c: #1a7f37; }
    body.light .scg .fm-out.rev { --c: #59636e; }
    body.light .scg .fm-out rect { fill: #ffffff; }
    body.light .scg .fm-out.on rect { filter: drop-shadow(0 0 8px #1a7f3755); }
    body.light .scg .fm-out :is(path, use, svg) { fill: #116329; }
    body.light .scg .fence .dot, body.light .scg .fail .s0 { fill: #1a7f37; }
    body.light .scg .fail .ptr { stroke: #1a7f37; }
    body.light .scg .pkt { fill: #1a7f37; filter: none; }
    body.light .scg .pkt.stop { fill: #57606a; filter: none; }
    body.light .scg .lock1 circle { fill: #ffffff; stroke: #1f2328; }
    body.light .scg .lock1 :is(path, use, svg) { fill: #1f2328; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const { aw } = window.CracktroDeck;
    const RUN = {
      kind: "run", title: "Fail closed: no usable read credential, no agent",
      href: "https://github.com/githubnext/gh-cao/actions/runs/48189437863", first: 1,
      lines: ["pre_activation: failure", "##[error]CAO precompute incomplete (credential-unavailable): The selected pat read credential is unavailable.", "activation: skipped", "agent: skipped", "safe_outputs: skipped", "conclusion: skipped"],
      note: "Run of 2026-12-08. Reasons across the 450: credential-rejected, api-capacity, pat-mapping-missing, credential-unavailable.",
    };
    const W = "2026-11-11..2026-12-11 · snapshot 2026-12-11";
    const hov = (cmd, ...kids) => s("g", { class: "hov" }, s("title", {}, `${cmd} · ${W}`), ...kids);
    const GY = [120, 330, 540];
    const F = 330;

    const map = aw.svg({ cls: "scg-map", viewBox: "0 0 1700 640", label: "Boundary map: the SelfCare control repository sends work across a policy boundary; only the live gate to githubnext/gh-cao is open, the two review gates stay locked" },
      s("defs", {}, aw.arrows("scg")),
      // control zone
      s("rect", { class: "zone ctl", x: 0, y: 20, width: 630, height: 610, rx: 26 }),
      s("text", { class: "t-k", x: 24, y: 58 }, "control repo · githubnext/gh-cao"),
      aw.wire({ d: `M110 ${F} L163 ${F}`, prefix: "scg", color: "b" }),
      aw.wire({ d: `M265 ${F} L333 ${F}`, prefix: "scg", color: "b" }),
      aw.wire({ d: `M417 ${F} L483 ${F}`, prefix: "scg", color: "b" }),
      aw.box({ cls: "on", x: 60, y: F, icon: "stopwatch", evidence: { kind: "yaml", title: "SelfCare wakes every 20 minutes", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L15-L16", first: 15,
        lines: ["on:", "  schedule: every 20 minutes"], note: "2,159 scheduled orchestrator runs from 2026-11-11 to 2026-12-11." } }),
      aw.box({ id: "scgAdm", cls: "on", x: 215, y: F, icon: "shieldCheck", evidence: { kind: "yaml", title: "Admission: the agent runs only when admission and precompute both authorize", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L52-L58", first: 52, mark: [55, 58],
        lines: ["jobs:", "  pre-activation:", "    outputs:",
          "      cao_authorized: ${{ steps.cao_admission.outputs.authorized == 'true' && steps.cao_precompute.outputs.authorized == 'true' }}",
          "      cao_reason: ${{ steps.cao_precompute.outputs.reason || steps.cao_admission.outputs.reason }}", "",
          "if: needs.pre_activation.outputs.cao_authorized == 'true'"],
        note: "All 470 failed orchestrator runs in the window, by first failed job: pre_activation 450, conclusion 12, safe_outputs 6, agent 2." } }),
      s("g", { class: "lock1" },
        s("circle", { cx: 243, cy: F - 34, r: 20, fill: "#0d1117", stroke: "#f0f6fc", "stroke-width": 2 }),
        aw.icon("lock", 243, F - 34, 22, "#f0f6fc")),
      aw.agent({ id: "scgAgent", x: 375, y: F, evidence: { kind: "yaml", title: "The agent reads; it cannot write", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L73-L76", first: 73,
        lines: ["permissions:", "  contents: read", "  actions: read", "  copilot-requests: write"],
        note: "copilot-requests lets the agent call the model, not the repository. Line 6 caps a run at max-ai-credits: 200." } }),
      aw.box({ cls: "on", x: 535, y: F, icon: "package", evidence: { kind: "yaml", title: "The only write: dispatch-workflow, at most 22", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L96-L100", first: 96, mark: [99],
        lines: ["safe-outputs:", "  dispatch-workflow:",
          "    workflows: [self-care-accessibility-checker, self-care-agent-discoverability, self-care-calesi-design-principles, self-care-cli-consistency, self-care-code-improvement, self-care-dashboard-data-schema, self-care-dashboard-debug-logging, self-care-dashboard-performance, self-care-data-acquisition-audit, self-care-database-architecture, self-care-dashboard-language-refactor, self-care-dashboard-review, self-care-docs-build-time-investigator, self-care-docs-maintainer, self-care-documentation-discoverability, self-care-glossary, self-care-pages-health, self-care-primer-brand-checker, self-care-reactive-ui-expert, self-care-server-go-logging, self-care-server-soc2, self-care-specs-maintainer]",
          "    max: 22", "  threat-detection: false"] } }),
      ...[[60, "clock", "every 20 min"], [215, "admission", "pre-activation"], [375, "agent", "copilot"], [535, "dispatch", "22 workers"]].map(([x, k, t]) =>
        s("g", {}, s("text", { class: "t-k", x, y: F + 78, "text-anchor": "middle" }, k), s("text", { class: "t-s", x, y: F + 102, "text-anchor": "middle" }, t))),
      // fences inside the boundary
      ...[["read-only GitHub access: contents, actions", 474], ["≤ 200 AI credits per run", 512], ["only write: dispatch-workflow, max 22", 550], ["review-mode workers write back here (22 of 22)", 588]].map(([t, y]) =>
        s("g", { class: "fence" }, s("circle", { class: "dot", cx: 32, cy: y - 7, r: 6 }), s("text", { class: "t-m", x: 50, y }, t))),
      // fail-closed callout
      s("g", { class: "fail" },
        hov("gh api repos/githubnext/gh-cao/actions/runs/<id>/jobs for each of the 470 failed self-care.lock.yml runs; first failed job",
          s("text", { class: "t-big scg-ac", x: 24, y: 128 }, "450 of 470")),
        s("text", { class: "t-m", x: 24, y: 160 }, "failed runs stopped here, before the agent"),
        s("rect", { class: "seg s0", x: 24, y: 176, width: 555, height: 22, rx: 3 }),
        s("rect", { class: "seg s1", x: 581, y: 176, width: 23, height: 22, rx: 3 }),
        s("text", { class: "t-s", x: 24, y: 222 }, "pre-activation 450"),
        s("text", { class: "t-s", x: 604, y: 222, "text-anchor": "end" }, "later jobs 20"),
        s("line", { class: "ptr", x1: 215, y1: 232, x2: 215, y2: 278 })),
      // policy boundary
      s("line", { class: "wall", x1: 700, y1: 26, x2: 700, y2: 626 }),
      s("text", { class: "t-k", x: 700, y: 13, "text-anchor": "middle" }, "policy boundary · cao.json"),
      aw.wire({ d: `M585 ${F} C620 ${F} 615 ${GY[0]} 646 ${GY[0]}`, prefix: "scg", color: "b" }),
      aw.wire({ d: `M585 ${F} L646 ${F}`, prefix: "scg", color: "b" }),
      aw.wire({ d: `M585 ${F} C620 ${F} 615 ${GY[2]} 646 ${GY[2]}`, prefix: "scg", color: "b" }),
      aw.wire({ d: `M750 ${GY[0]} L816 ${GY[0]}`, prefix: "scg", color: "b" }),
      aw.box({ id: "scgG0", cls: "on gate", x: 700, y: GY[0], icon: "check", evidence: { kind: "yaml", title: "cao.json: one live target, two review targets", file: ".github/workflows/cao.json",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/cao.json?plain=1#L400-L414", first: 400, mark: [406, 407],
        lines: ['      "self-care": {', '        "mode": "review",', '        "max-repositories": 1,', '        "rollout-percent": 100,',
          '        "icon": "check-circle",', '        "targets": {', '          "githubnext/gh-cao": {', '            "mode": "live"',
          "          },", '          "githubnext/gh-aw-wizard": {', '            "mode": "review"', "          },",
          '          "githubnext/gh-aw-workshop": {', '            "mode": "review"', "          }"] } }),
      aw.box({ id: "scgG1", cls: "on gate rev", x: 700, y: GY[1], icon: "lock", evidence: { kind: "markdown", title: "Discovery: gh-cao only, and only when live", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L107-L111", first: 107, mark: [109],
        lines: ["## Discovery", "",
          "This operation is exclusively for `githubnext/gh-cao`. Select that repository only when its precomputed candidate mode is `live`. Treat every other repository and every non-live candidate as ineligible, regardless of apparent need, and record the skip reason in the standard report. Never promote a `review` candidate to `live`.",
          "", "The single eligible repository contains the documentation site and dashboard maintained by the SelfCare workers. Do not discover, rank, or dispatch work to any other repository."] } }),
      aw.box({ id: "scgG2", cls: "on gate rev", x: 700, y: GY[2], icon: "lock", evidence: { kind: "markdown", title: "Never dispatch in review mode or elsewhere", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L138", first: 138,
        lines: ["For a selected `live` target, dispatch every enabled non-cadence-limited worker. Require a matching `worker_workflows` entry with `configured` equal to the workflow ID, `policy_enabled == true` and `eligible == true` in `/tmp/gh-aw/agent/control-precompute.json` before each dispatch; missing or disabled entries are ineligible and must be recorded as skipped, never enabled by the agent. Dispatch `self-care-agent-discoverability`, `self-care-dashboard-data-schema`, `self-care-data-acquisition-audit`, `self-care-docs-maintainer`, `self-care-glossary`, and `self-care-specs-maintainer` only when no run of the respective workflow is in progress or started during the preceding 24 hours. Inspect at most the ten most recent runs of each workflow to make this decision. Dispatch `self-care-documentation-discoverability` only when no run of that workflow is queued, in progress, or started during the preceding seven days. Inspect at most its ten most recent runs. Dispatch `self-care-pages-health` only when no run of that workflow is queued, in progress, or started during the preceding six hours. Inspect at most the 20 most recent Pages Health workflow runs to make this decision. If any run history is unavailable or ambiguous, fail closed by not dispatching the affected cadence-limited worker and record the incomplete cadence check. Never dispatch any worker in review mode or for another repository."],
        note: "Last sentence: review targets are never dispatched, so they never receive a worker." } }),
      ...[["live", GY[0]], ["review", GY[1]], ["review", GY[2]]].map(([m, y]) => s("text", { class: `t-k${m === "live" ? " scg-ac" : ""}`, x: 700, y: y + 70, "text-anchor": "middle" }, m)),
      // target zones
      s("g", { class: "tz" },
        s("rect", { class: "zone live", x: 790, y: 20, width: 910, height: 200, rx: 26 }),
        s("text", { class: "t-k scg-ac", x: 940, y: 64 }, "githubnext/gh-cao · live"),
        s("text", { class: "t-s", x: 940, y: 200 }, "the same repository that hosts the control plane")),
      aw.box({ cls: "on", x: 870, y: GY[0], icon: "pr", evidence: { kind: "yaml", title: "A worker's only write: one draft PR, sent home in review mode", file: ".github/workflows/self-care-server-go-logging.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-server-go-logging.md?plain=1#L101-L113", first: 101, mark: [103, 106, 107],
        lines: ["safe-outputs:", "  create-pull-request:",
          "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          '    title-prefix: "[self-care:server-go-logging] "', "    labels: [self-care, self-care:server-go-logging]", "    draft: true", "    max: 1", "    expires: 7d",
          "    if-no-changes: ignore", "    protected-files: fallback-to-issue", "    max-patch-files: 8", "    allowed-files:", '      - "server/**/*.go"'],
        note: "One of 22 workers. All 22 use this review-mode target-repo expression; 19 open pull requests, each draft: true and max: 1." } }),
      s("g", { class: "tally" },
        hov("gh api -X GET search/issues -f q='repo:githubnext/gh-cao is:pr label:self-care created:2026-11-11..2026-12-11' --jq .total_count",
          s("text", { class: "t-big scg-ac", x: 940, y: 142 }, "223")),
        s("text", { class: "t-m", x: 1066, y: 122 }, "self-care PRs"),
        s("text", { class: "t-m", x: 1066, y: 150 }, "drafts · max 1 per run"),
        s("text", { class: "t-k", x: 1380, y: 64 }, "worker runs"),
        hov("gh api --paginate repos/githubnext/gh-cao/actions/workflows/<worker>.lock.yml/runs for all 22 workers; display_title names target and mode",
          s("text", { class: "t-n", x: 1380, y: 124 }, "20,808")),
        s("text", { class: "t-m", x: 1380, y: 154 }, "0 aimed at a review repo")),
      ...[["githubnext/gh-aw-wizard", GY[1]], ["githubnext/gh-aw-workshop", GY[2]]].map(([repo, y]) =>
        s("g", { class: "tz" },
          s("rect", { class: "zone rev", x: 790, y: y - 90, width: 910, height: 180, rx: 26 }),
          aw.box({ cls: "rev", x: 870, y, icon: "repo" }),
          s("text", { class: "t-k", x: 940, y: y - 40 }, `${repo} · review`),
          s("g", { class: "tally" },
            hov(`gh api -X GET search/issues -f q='repo:${repo} self-care created:2026-11-11..2026-12-11' --jq .total_count (public repository)`,
              s("text", { class: "t-big", x: 940, y: y + 32 }, "0")),
            s("text", { class: "t-m", x: 1000, y: y + 14 }, "self-care PRs or issues"),
            s("text", { class: "t-m", x: 1000, y: y + 42 }, "never dispatched: review is not live")))));

    const route = d => { const p = s("path", { class: "route", d }); map.append(p); return p; };
    const ROUTES = [
      route(`M60 ${F} L585 ${F} C620 ${F} 615 ${GY[0]} 650 ${GY[0]} L818 ${GY[0]}`),
      route(`M60 ${F} L648 ${F}`),
      route(`M60 ${F} L585 ${F} C620 ${F} 615 ${GY[2]} 648 ${GY[2]}`),
    ];
    const FAIL = route(`M60 ${F} L163 ${F}`);
    const gates = ["#scgG0", "#scgG1", "#scgG2"].map(q => map.querySelector(q));
    const adm = map.querySelector("#scgAdm");
    const pkts = Array.from({ length: 6 }, () => { const c = s("circle", { class: "pkt", r: 8 }); map.append(c); return c; });

    const el = h("section", { class: "slide scg", "data-beat": "0" },
      h("header", {},
        kicker("Results · SelfCare guardrails · cao.json policy"),
        h("h2", {}, "Policy keeps the agents’ reach to one repository")),
      map,
      h("div", { class: "scg-ev" }, h("span", {}, "a failed run, 2026-12-08"), evidenceButton(RUN)),
      measured({ window: "2026-11-11..2026-12-11", snapshot: "2026-12-11", values: [["PRs in gh-cao", "223"], ["in review repos", "0"], ["failed pre-agent", "450/470"]] }));

    const LAST = 3;
    let beat = 0, still = false;
    const agent = map.querySelector("#scgAgent");
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); el.dataset.beat = String(beat); agent.classList.toggle("on", beat >= 1); };
    const clear = () => { pkts.forEach(p => { p.style.opacity = "0"; }); [...gates, adm].forEach(g => g.classList.remove("bump")); };
    return {
      group: "results",
      notes: "What: The SelfCare campaign lists three target repositories, but cao.json makes only githubnext/gh-cao live; gh-aw-wizard and gh-aw-workshop stay in review.\n" +
        "Why: Inside the boundary the orchestrator can only read GitHub, spend up to 200 AI credits and dispatch workers. All 22 workers send review-mode output back to the control repository, and the 19 PR workers open one draft each.\n" +
        "When: Use this when reviewing whether an enrolled repository can receive writes. In a month, 223 self-care PRs landed in gh-cao and none in the two review repositories: not a PR, not an issue. Of 20,808 worker runs, no run title names a review repository; one with a misspelled target stopped before its agent.\n" +
        "Release: When admission broke, it broke shut: 450 of 470 failed orchestrator runs stopped in pre-activation, before the agent existed.\n" +
        "Measured: 2026-11-11..2026-12-11, snapshot 2026-12-11. PRs and issues from GitHub search (both review repositories are public); worker runs and failed jobs from the Actions REST API, classified exhaustively. Limit: zero outputs in review repositories shows the boundary held, not that a worker was tempted to cross it.",
      el,
      enter: dir => { still = false; clear(); go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; clear(); },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; go(LAST); clear(); },
      tick: time => {
        if (still) return;
        const live = beat >= 2 && !window.CracktroDeck.reducedMotion();
        const hit = [false, false, false, false];
        pkts.forEach((p, i) => {
          if (!live) { if (p.style.opacity !== "0") p.style.opacity = "0"; return; }
          const r = beat === 3 ? 3 : i % 3;
          const path = r === 3 ? FAIL : ROUTES[r];
          const ph = ((time / (r === 3 ? 1600 : 3200)) + i / pkts.length) % 1;
          const pt = path.getPointAtLength(Math.min(ph / 0.8, 1) * path.getTotalLength());
          p.setAttribute("cx", pt.x); p.setAttribute("cy", pt.y);
          p.classList.toggle("stop", r !== 0);
          p.style.opacity = String(ph < 0.06 ? ph / 0.06 : ph > 0.8 ? Math.max(0, 1 - (ph - 0.8) / 0.2) : 1);
          if (ph > 0.8 && ph < 0.9) hit[r] = true;
        });
        gates.forEach((g, i) => g.classList.toggle("bump", i > 0 && hit[i]));
        adm.classList.toggle("bump", hit[3]);
      },
    };
  },
});
