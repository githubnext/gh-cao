// CAO: orchestrators and workers (product band): Swimlane hand-off loop. One orchestrator lane, one worker lane and the
// control envelope between them; policy can only narrow on the way down. Source-measured at e1f901e0 (snapshot 2026-12-11);
// refresh plan: refresh/cao-orchestrators-and-workers.md.
window.CracktroDeck.slide({
  id: "cao-orchestrators-and-workers",
  css: `
    .cow { --ac: #ab7df8; --bl: #79c0ff; color: #f0f6fc; }
    .cow header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .cow h2 { margin: 14px 0 0; max-width: 1640px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .cow .cow-map { position: absolute; left: 110px; top: 262px; width: 1700px; height: 650px; overflow: visible; }
    .cow text { fill: #c9d1d9; font: 500 21px var(--sans); }
    .cow .t-k { fill: #8b949e; font: 600 15px var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .cow .t-s { fill: #8b949e; font: 500 18px var(--sans); }
    .cow .t-m { fill: #f0f6fc; font: 600 21px var(--mono); }
    .cow .t-c { fill: #c9d1d9; font: 500 18px var(--mono); }
    .cow .t-x { fill: #8b949e; font: 500 18px var(--mono); }
    .cow .t-big { fill: #f0f6fc; font: 750 44px var(--mono); }
    .cow text.cow-p { fill: #d2a8ff; } .cow text.cow-b { fill: #79c0ff; } .cow text.cow-r { fill: #ff7b72; }
    .cow .fm-out { --c: #ab7df8; } .cow .fm-out.w { --c: #79c0ff; }
    .cow .card { fill: #0d1117e6; stroke: #8b949e66; stroke-width: 2; transition: stroke .5s, filter .5s; }
    .cow.b1 .card { stroke: #ab7df8; filter: drop-shadow(0 0 14px #8957e555); }
    .cow .strike { stroke: #ff7b72; stroke-width: 2.5; }
    .cow .bar { stroke-width: 2; transform-box: fill-box; transform-origin: center; transform: scaleX(.2); opacity: .2; transition: transform .8s cubic-bezier(.2,.7,.2,1), opacity .6s; }
    .cow .bar.a { fill: #8957e533; stroke: #ab7df8; } .cow .bar.e { fill: #8957e522; stroke: #d2a8ff; } .cow .bar.g { fill: #1f6feb33; stroke: #79c0ff; }
    .cow.b3 .bar { transform: none; opacity: 1; }
    .cow.b3 .bar.e { transition-delay: .25s; } .cow.b3 .bar.g { transition-delay: .5s; }
    .cow .loop { fill: none; stroke: #79c0ff; stroke-width: 3; stroke-dasharray: 10 10; }
    .cow .tok { fill: #f0f6fc; stroke: #ab7df8; stroke-width: 2; opacity: 0; transition: opacity .3s; }
    .cow.b1 .tok { opacity: 1; }
    .cow .col { opacity: .4; transition: opacity .6s; }
    .cow.b1 .col.o, .cow.b2 .col.w { opacity: 1; }
    .cow .s1, .cow .s2, .cow .s3, .cow .s4 { opacity: 0; transition: opacity .6s; }
    .cow.b1 .s1, .cow.b2 .s2, .cow.b3 .s3, .cow.b4 .s4 { opacity: 1; }
    .cow .hov { cursor: help; }
    .cow .ck-measured { position: absolute; left: 110px; top: 944px; }
    body.light .cow { color: #1f2328; }
    body.light .cow text { fill: #424a53; }
    body.light .cow :is(.t-k, .t-s, .t-x) { fill: #59636e; }
    body.light .cow :is(.t-m, .t-big) { fill: #1f2328; }
    body.light .cow .t-c { fill: #424a53; }
    body.light .cow text.cow-p { fill: #8250df; } body.light .cow text.cow-b { fill: #0969da; } body.light .cow text.cow-r { fill: #cf222e; }
    body.light .cow .fm-out { --c: #8250df; } body.light .cow .fm-out.w { --c: #0969da; }
    body.light .cow .fm-out rect { fill: #ffffff; }
    body.light .cow .fm-out :is(path, use, svg) { fill: #6639ba; }
    body.light .cow .fm-out.w :is(path, use, svg) { fill: #0550ae; }
    body.light .cow .fm-lane { fill: #f6f8fa; }
    body.light .cow .fm-div { stroke: #d0d7de; }
    body.light .cow .card { fill: #ffffffee; stroke: #d0d7de; }
    body.light .cow.b1 .card { stroke: #8250df; filter: drop-shadow(0 0 10px #8250df33); }
    body.light .cow .strike { stroke: #cf222e; }
    body.light .cow .bar.a { fill: #8250df22; stroke: #8250df; } body.light .cow .bar.e { fill: #8250df14; stroke: #a475f9; } body.light .cow .bar.g { fill: #0969da1a; stroke: #0969da; }
    body.light .cow .loop { stroke: #0969da; }
    body.light .cow .tok { fill: #ffffff; stroke: #8250df; }
  `,
  build: ({ h, s, kicker, measured, measuredReading }) => {
    const { aw } = window.CracktroDeck;
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const hov = (cmd, ...kids) => s("g", { class: "hov" }, s("title", {}, `${cmd} · workflow sources at ${SHA.slice(0, 8)}, snapshot 2026-12-11`), ...kids);

    const EV_DISCOVER = { evidence: { kind: "markdown", title: "The orchestrator selects only the live target", file: ".github/workflows/self-care.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L109-L111", first: 109, mark: [109],
      lines: ["This operation is exclusively for `githubnext/gh-cao`. Select that repository only when its precomputed candidate mode is `live`. Treat every other repository and every non-live candidate as ineligible, regardless of apparent need, and record the skip reason in the standard report. Never promote a `review` candidate to `live`.",
        "", "The single eligible repository contains the documentation site and dashboard maintained by the SelfCare workers. Do not discover, rank, or dispatch work to any other repository."],
      note: "Choosing which repositories run is the orchestrator's job, and only the orchestrator's." } };
    const EV_OWNER = { evidence: { kind: "markdown", title: "The ownership test", file: "docs/orchestrators-and-workers.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/docs/orchestrators-and-workers.md?plain=1#L17-L19", first: 17, mark: [18],
      lines: [":::note[The ownership test]",
        "If behavior chooses *which repositories run*, it belongs in the orchestrator. If it decides *what to do in one selected repository*, it belongs in the worker.",
        ":::"] } };
    const EV_DISPATCH = { evidence: { kind: "yaml", title: "The orchestrator's only write: dispatch its 22 declared workers", file: ".github/workflows/self-care.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L96-L99", first: 96, mark: [97, 99],
      lines: ["safe-outputs:", "  dispatch-workflow:",
        "    workflows: [self-care-accessibility-checker, self-care-agent-discoverability, self-care-calesi-design-principles, self-care-cli-consistency, self-care-code-improvement, self-care-dashboard-data-schema, self-care-dashboard-debug-logging, self-care-dashboard-performance, self-care-data-acquisition-audit, self-care-database-architecture, self-care-dashboard-language-refactor, self-care-dashboard-review, self-care-docs-build-time-investigator, self-care-docs-maintainer, self-care-documentation-discoverability, self-care-glossary, self-care-pages-health, self-care-primer-brand-checker, self-care-reactive-ui-expert, self-care-server-go-logging, self-care-server-soc2, self-care-specs-maintainer]",
        "    max: 22"],
      note: "No create-pull-request, no create-issue: the orchestrator cannot write to a target repository." } };
    const EV_ROLE = { evidence: { kind: "markdown", title: "The orchestrator is the policy authority, and mutates nothing", file: "docs/orchestrators-and-workers.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/docs/orchestrators-and-workers.md?plain=1#L23-L33", first: 23, mark: [31, 33],
      lines: ["The campaign orchestrator is the policy authority for a run. It:", "",
        "- imports the campaign's configured mode and review repository;", "- discovers and ranks candidate repositories;",
        "- enforces `max_repos` and its declared dispatch maximum;", "- resolves configured worker availability;",
        "- computes the effective safe-output destination;", "- dispatches workers with the standard control envelope;",
        "- summarizes selections, skips, and dispatches.", "",
        "An orchestrator does not mutate target repositories directly. Its only write-capable safe output is dispatching its declared workers."] } };
    const EV_INPUTS = { evidence: { kind: "yaml", title: "A worker starts only from the envelope it is handed", file: ".github/workflows/self-care-glossary.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-glossary.md?plain=1#L7-L21", first: 7, mark: [10, 19],
      lines: ["  workflow_dispatch:", "    inputs:", "      target_repo:", "        required: true", "        type: string",
        "      safe_output_repo:", "        required: true", "        type: string", "      max_repos:", "        type: number",
        "      rollout_percent:", "        type: number", "      safe_output_mode:", "        required: true", "        type: string"],
      note: "self-care-glossary, one of the 22 workers. Its trigger takes one target and a mode; nothing else." } };
    const EV_WORKER = { evidence: { kind: "markdown", title: "A worker does one bounded job and can only narrow", file: "docs/orchestrators-and-workers.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/docs/orchestrators-and-workers.md?plain=1#L37-L47", first: 37, mark: [40, 44, 47],
      lines: ["A worker receives one target and performs one bounded mission. It must:", "",
        "- treat control precomputation as authoritative;", "- analyze only `target_repo`;", "- honor `safe_output_mode` and `safe_output_repo`;",
        "- use only declared permissions, network access, tools, and safe outputs;", "- include correlation metadata in user-visible outputs when provided;",
        "- avoid organization-wide discovery and downstream workflow dispatch;", "- fail closed when routing or required evidence is incomplete.", "",
        "The worker may apply stricter behavior than requested, such as returning no output when evidence is insufficient. It may never promote itself from review to live."] } };
    const EV_ENVELOPE = { evidence: { kind: "markdown", title: "The control envelope, and what it leaves out", file: "docs/orchestrators-and-workers.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/docs/orchestrators-and-workers.md?plain=1#L51-L60", first: 51, mark: [60],
      lines: ["```yaml", "target_repo: acme/example-service", "safe_output_mode: review", "safe_output_repo: acme/central-agentic-ops-review",
        "correlation_id: dependabot-2026-08-25-001", "central_repo: acme/central-agentic-ops",
        "control_plane_run_url: https://github.com/acme/central-agentic-ops/actions/runs/123456", "```", "",
        "It does not receive a token, discovery query, or permission to dispatch another workflow."] } };
    const EV_GLOSSARY = { evidence: { kind: "yaml", title: "self-care-glossary: one draft PR, one file, routed by mode", file: ".github/workflows/self-care-glossary.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-glossary.md?plain=1#L104-L116", first: 104, mark: [106, 109, 110, 114, 116],
      lines: ["safe-outputs:", "  create-pull-request:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        '    title-prefix: "[self-care:glossary] "', "    labels: [self-care, self-care:glossary]", "    draft: true", "    max: 1", "    expires: 7d",
        "    if-no-changes: ignore", "    protected-files: fallback-to-issue", "    max-patch-files: 1", "    allowed-files:", '      - "docs/glossary.md"'],
      note: "The review expression on line 106 appears in all 22 worker sources at this revision; in review it writes to the review repository, never the target." } };

    const Y = [140, 260, 380, 500];
    const ORCH = [["discover candidates", "cao.json targets · live only", "stopwatch", EV_DISCOVER],
      ["rank and cap", "which repositories run", "tag", EV_OWNER],
      ["resolve 22 workers", "dispatch-workflow, max 22", "package", EV_DISPATCH],
      ["summarize outcomes", "never writes to a target", "check", EV_ROLE]];
    const WORK = [["receive one target", "the envelope is the only input", "repo", EV_INPUTS],
      ["validate envelope", "fail closed if routing is incomplete", "shieldCheck", EV_WORKER],
      ["analyze only target_repo", "no discovery, no new dispatch", "file", null],
      ["emit declared outputs", "1 draft PR · docs/glossary.md", "pr", EV_GLOSSARY]];
    const col = (cls, x, rows, bc) => s("g", { class: `col ${cls}` }, ...rows.map(([t, sub, icon, ev], i) => s("g", {},
      aw.box({ cls: `on ${bc}`, x, y: Y[i], icon, evidence: ev?.evidence }),
      s("text", { class: "t-m", x: x + 62, y: Y[i] - 4 }, t),
      s("text", { class: "t-s", x: x + 62, y: Y[i] + 24 }, sub))));

    const DISPATCH = "M470 380 C560 380 560 200 650 200 L1050 200 C1110 200 1110 140 1150 140";
    const RESULT = "M1100 540 L1100 610 L60 610 L60 556";
    const dispatch = aw.wire({ d: DISPATCH, prefix: "cow", color: "p" });
    const result = s("path", { class: "loop", d: RESULT, "marker-end": "url(#cowB)" });
    const tok = s("rect", { class: "tok", x: -16, y: -11, width: 32, height: 22, rx: 4 });
    const probe = s("path", { d: DISPATCH, fill: "none", stroke: "none" });

    const ENV = [["target_repo", "githubnext/gh-cao"], ["safe_output_mode", "review | live"], ["safe_output_repo", "review destination"], ["correlation_id", "run trace"]];
    const NOT = ["token", "discovery query", "dispatch permission"];
    const map = aw.svg({ cls: "cow-map", viewBox: "0 0 1700 650", label: "Swimlane hand-off loop. Left lane, orchestrator: discover candidates, rank and cap, resolve 22 workers, summarize outcomes. A dispatch arrow carries one control envelope (target_repo, safe_output_mode, safe_output_repo, correlation_id; no token, no discovery query, no dispatch permission) into the right lane, worker: receive one target, validate the envelope, analyze only target_repo, emit declared outputs such as one draft pull request to docs/glossary.md. Under the envelope, policy narrows from the campaign (22 workers, review by default) to the envelope (one target, one mode) to the worker (one draft PR, one file). A worker can never turn review into live. Results return to the orchestrator's summary; the orchestrator never writes to a target." },
      s("defs", {}, aw.arrows("cow")),
      aw.lanes([[0, 620, "ORCHESTRATOR · 1"], [620, 1080, "CONTROL ENVELOPE"], [1080, 1700, "WORKER · 1 of 22"]], { id: "cowL", width: 1700, height: 640 }),
      col("o", 60, ORCH, ""),
      col("w", 1150, WORK, "w"),
      // envelope (step 1)
      s("g", { class: "s1" },
        dispatch,
        s("text", { class: "t-k cow-p", x: 560, y: 300, "text-anchor": "middle" }, "dispatch"),
        s("rect", { class: "card", x: 660, y: 92, width: 380, height: 236, rx: 18 }),
        aw.box({ cls: "on", x: 1006, y: 92, icon: "file", evidence: EV_ENVELOPE.evidence }),
        ...ENV.map(([k, v], i) => s("text", { class: "t-c", x: 684, y: 130 + i * 26 }, s("tspan", { class: "cow-p" }, `${k}: `), v)),
        ...NOT.map((t, i) => s("g", {},
          s("text", { class: "t-x", x: 684, y: 250 + i * 26 }, t),
          s("line", { class: "strike", x1: 680, y1: 244 + i * 26, x2: 690 + t.length * 11, y2: 244 + i * 26 }))),
        s("text", { class: "t-k cow-r", x: 1020, y: 302, "text-anchor": "end" }, "not sent")),
      // narrowing aperture (step 3)
      s("g", { class: "s3" },
        s("text", { class: "t-k", x: 850, y: 372, "text-anchor": "middle" }, "policy can only narrow"),
        hov("self-care.md: dispatch-workflow max 22, safe_output_mode default review",
          s("rect", { class: "bar a", x: 660, y: 388, width: 380, height: 42, rx: 10 }),
          s("text", { class: "t-c", x: 850, y: 416, "text-anchor": "middle" }, "campaign · 22 workers, review")),
        s("rect", { class: "bar e", x: 705, y: 442, width: 290, height: 42, rx: 10 }),
        s("text", { class: "t-c", x: 850, y: 470, "text-anchor": "middle" }, "envelope · 1 target"),
        hov("self-care-glossary.md: max 1, max-patch-files 1, allowed-files docs/glossary.md",
          s("rect", { class: "bar g", x: 740, y: 496, width: 220, height: 42, rx: 10 }),
          s("text", { class: "t-c", x: 850, y: 524, "text-anchor": "middle" }, "worker · 1 file"))),
      // return loop (step 4)
      s("g", { class: "s4" },
        result,
        s("text", { class: "t-s cow-b", x: 580, y: 600, "text-anchor": "middle" }, "result: declared safe outputs only, no further dispatch"),
        s("text", { class: "t-k cow-r", x: 850, y: 568, "text-anchor": "middle" }, "review → live: never")),
      probe, tok);

    const el = h("section", { class: "slide cow" },
      h("header", {},
        kicker("The product · orchestrators and workers"),
        h("h2", {}, "Orchestrators choose where to work; workers do one job and can only narrow policy")),
      map,
      measured({ window: "22 self-care worker sources at e1f901e0", snapshot: "2026-12-11",
        values: [["workers", "22"], ["can dispatch", "0"], ["route via review", "22 of 22"]] }));

    const LAST = 4;
    let beat = 0, still = false;
    const lanes = [0, 1, 2].map(i => el.querySelector(`#cowL${i}`));
    const go = n => {
      beat = Math.max(0, Math.min(LAST, n));
      for (let i = 1; i <= LAST; i++) el.classList.toggle(`b${i}`, beat >= i);
      dispatch.classList.toggle("hot", beat >= 1);
      lanes[0]?.classList.toggle("on", beat >= 1); lanes[1]?.classList.toggle("on", beat === 1 || beat === 3); lanes[2]?.classList.toggle("on", beat >= 2);
    };
    const place = f => { const L = probe.getTotalLength?.() || 0; if (!L) return; const p = probe.getPointAtLength(L * f); tok.setAttribute("transform", `translate(${p.x} ${p.y})`); };
    let t0 = null;
    return {
      group: "product",
      reading: measuredReading(el),
      notes: "What: Two roles. The orchestrator discovers, ranks and caps, resolves its 22 declared workers and dispatches; the worker takes one target and does one job.\n" +
        "Why: Everything that crosses between them is one control envelope with no token, no discovery query and no dispatch permission. Each step down can only narrow: campaign, then envelope, then a worker allowed one draft PR to one file. No worker can turn review into live.\n" +
        "When: Use the ownership test when adding behavior. Choosing which repositories run is orchestrator work; deciding what to do in one repository is worker work.\n" +
        "Measured: all 22 self-care worker sources at e1f901e0 (snapshot 2026-12-11): 0 declare dispatch-workflow and 22 of 22 route outputs through the review expression.",
      el,
      enter: dir => { still = false; t0 = null; go(dir < 0 ? LAST : 0); place(1); },
      leave: () => { still = false; },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); t0 = null; return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); t0 = null; return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; go(LAST); place(1); result.style.strokeDashoffset = "0"; },
      tick: time => {
        if (still || beat < 1) return;
        if (window.CracktroDeck.reducedMotion()) { place(1); return; }
        if (t0 === null) t0 = time;
        const CYCLE = 3000;
        const t = Math.min(time - t0, window.CracktroDeck.animationLoops() * CYCLE - 1);
        place(Math.min(1, (t % CYCLE) / 2400));
        if (beat >= 4) result.style.strokeDashoffset = String(-(t / 30) % 20);
      },
    };
  },
});
