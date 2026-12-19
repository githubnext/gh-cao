// SelfCare orchestrator (selfcare band, Peak): Router / hub fan-out with a 31-day dispatch ledger.
// Measured 2026-11-18..2026-12-18, snapshot 2026-12-18T06:19Z; refresh plan: refresh/self-care-orchestrator.md.
window.CracktroDeck.slide({
  id: "self-care-orchestrator",
  css: `
    .sco { --ac: #d2a8ff; color: #f0f6fc; }
    .sco header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .sco h2 { margin: 14px 0 12px; max-width: 1500px; font: 750 60px/1.02 var(--display, var(--sans)); letter-spacing: -.03em; }
    .sco .sco-map { position: absolute; left: 110px; top: 290px; width: 1700px; height: 470px; overflow: visible; }
    .sco text { fill: #c9d1d9; font: 500 21px var(--sans); }
    .sco .t-k { fill: #8b949e; font: 600 16px var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .sco .t-b { fill: #f0f6fc; font: 700 24px var(--sans); }
    .sco .t-n { fill: #f0f6fc; font: 750 26px var(--mono); }
    .sco .t-m { font: 500 19px var(--mono); fill: #c9d1d9; }
    .sco .card { fill: #0d1117; stroke: #8b949e66; stroke-width: 2; }
    .sco .dim, .sco .tier, .sco .pol-row { transition: opacity .5s; }
    .sco .pol-row.review { opacity: .9; }
    .sco .pol-row .strike { stroke: #8b949e; stroke-width: 3; stroke-dasharray: 260; stroke-dashoffset: 260; transition: stroke-dashoffset .6s; }
    .sco[data-beat="1"] .pol-row .strike, .sco[data-beat="2"] .pol-row .strike, .sco[data-beat="3"] .pol-row .strike, .sco[data-beat="4"] .pol-row .strike { stroke-dashoffset: 0; }
    .sco .pol-row.review text { transition: fill .5s; }
    .sco:not([data-beat="0"]) .pol-row.review text { fill: #6e7681; }
    .sco .pol-row.live .live-dot { fill: #6e7681; transition: fill .5s; }
    .sco:not([data-beat="0"]) .pol-row.live .live-dot { fill: #d2a8ff; filter: drop-shadow(0 0 8px #a371f7); }
    .sco .tier { opacity: .14; }
    .sco .fm-out { --c: #a371f7; }
    body.light .sco .fm-out rect, body.light .sco .fm-pill rect { fill: #ffffff; }
    body.light .sco .fm-out.on rect { filter: drop-shadow(0 0 8px #8250df55); }
    body.light .sco .fm-out :is(path, use, svg) { fill: #6639ba; }
    body.light .sco .fm-pill text { fill: #1f2328; }
    .sco .tier .bar { fill: #a371f7; transform-box: fill-box; transform-origin: left; transform: scaleX(0); transition: transform .8s cubic-bezier(.2,.7,.2,1); }
    .sco .tier .wd { fill: #30363d; }
    .sco .tier.on { opacity: 1; }
    .sco .tier.on .bar { transform: scaleX(1); }
    .sco .tier.on .wd { fill: #a371f7; }
    .sco .tier.on .wd.hit { fill: #eddeff; }
    .sco .fm-wire.hot { opacity: 1; stroke-width: 3; }
    .sco .pkt { fill: #eddeff; opacity: 0; transition: none; filter: drop-shadow(0 0 6px #d2a8ff); }
    .sco .hub-lock { opacity: 0; transition: opacity .5s; }
    .sco[data-beat="4"] .hub-lock { opacity: 1; }
    .sco .ledger { position: absolute; left: 110px; right: 110px; top: 830px; opacity: 0; transform: translateY(16px); transition: opacity .6s, transform .6s; }
    .sco[data-beat="4"] .ledger { opacity: 1; transform: none; }
    .sco .ledger > svg { display: block; width: 1700px; height: 80px; overflow: visible; }
    .sco .ledger .ok { fill: #a371f7; }
    .sco .ledger .ko { fill: #8b949e; }
    .sco .ledger .out { fill: none; stroke: #eddeff; stroke-width: 2; stroke-dasharray: 6 5; }
    .sco .ledger .t-k { font-size: 15px; }
    .sco .sco-note { position: absolute; left: 0; right: 0; top: -54px; display: flex; gap: 18px; align-items: center; justify-content: flex-end;
      font: 600 21px/1.2 var(--sans); color: #eddeff; }
    .sco .sco-note b { font-family: var(--mono); }
    .sco .sco-key { margin-right: auto; color: #8b949e; font: 600 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .sco .sco-key i { display: inline-block; width: 14px; height: 14px; margin: 0 8px 0 18px; vertical-align: -1px; border-radius: 2px; }
    .sco .ck-measured { position: absolute; left: 110px; top: 944px; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const { aw } = window.CracktroDeck;
    const OUTAGE = {
        kind: "run", title: "Fail closed: no usable read credential, no dispatch",
        href: "https://github.com/githubnext/gh-cao/actions/runs/48186322958", first: 1,
        lines: ["pre_activation: failure", "CAO precompute incomplete (credential-unavailable): The selected pat read credential is unavailable.", "agent, activation, safe_outputs, conclusion: skipped"],
        note: "Run of 2026-12-08. Full window: 393 of 410 failed orchestrator runs stopped at pre_activation before agent activation. On 2026-12-04..08, all 352 runs failed closed there after CAO precompute lacked a usable read credential (pat-mapping-missing, then credential-unavailable); no SelfCare worker ran.",
      };

    // Daily orchestrator outcomes, 2026-11-18..2026-12-18 (UTC); Dec 18 is partial at the snapshot.
    const OK = [65, 68, 69, 69, 71, 69, 71, 69, 70, 71, 69, 69, 70, 66, 65, 38, 0, 0, 0, 0, 0, 69, 69, 69, 70, 70, 66, 70, 71, 71, 16];
    const KO = [6, 3, 2, 2, 0, 1, 0, 2, 1, 0, 2, 2, 0, 1, 2, 28, 69, 71, 71, 70, 71, 1, 1, 1, 1, 0, 2, 0, 0, 0, 1];
    const TIERS = [
      { k: "every run", n: 12, runs: 1723, label: "≈1,723 each", y: 40 },
      { k: "daily gate", n: 8, runs: 28.25, label: "26–34 each", y: 170 },
      { k: "6-hour gate", n: 1, runs: 116, label: "116", y: 280 },
      { k: "7-day gate", n: 1, runs: 5, label: "5", y: 390 },
    ];
    const HUB = { x: 600, y: 235 };
    const TX = 1010, BAR = 260, BX = 1270;
    const tierCountScale = window.CracktroPlot.linear([0, 1723], [0, BAR]);

    const wires = [], tiers = [];
    const map = aw.svg({ cls: "sco-map", viewBox: "0 0 1700 470", label: "SelfCare orchestrator fan-out: clock and policy feed one read-only agent that dispatches to four worker tiers" },
      s("defs", {}, aw.arrows("sco")),
      // clock
      s("rect", { class: "card", x: 0, y: 30, width: 330, height: 150, rx: 16 }),
      aw.box({ cls: "on", x: 62, y: 105, icon: "stopwatch", evidence: { kind: "yaml", title: "SelfCare wakes every 20 minutes", file: ".github/workflows/self-care.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L15-L16", first: 15,
        lines: ["on:", "  schedule: every 20 minutes"], note: "2,121 orchestrator runs from 2026-11-18 to 2026-12-18; Dec 18 is partial." } }),
      s("text", { class: "t-k", x: 118, y: 78 }, "trigger"),
      s("text", { class: "t-b", x: 118, y: 112 }, "every 20 min"),
      s("text", { class: "t-m", x: 118, y: 144 }, "2,121 wake-ups"),
      // policy
      s("rect", { class: "card", x: 0, y: 220, width: 390, height: 230, rx: 16 }),
      aw.box({ cls: "on", x: 62, y: 290, icon: "shieldCheck", evidence: { kind: "yaml", title: "cao.json: one live target, two review targets", file: ".github/workflows/cao.json",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/cao.json?plain=1#L400-L414", first: 400, mark: [406, 407],
        lines: ['      "self-care": {', '        "mode": "review",', '        "max-repositories": 1,', '        "rollout-percent": 100,',
          '        "icon": "check-circle",', '        "targets": {', '          "githubnext/gh-cao": {', '            "mode": "live"',
          "          },", '          "githubnext/gh-aw-wizard": {', '            "mode": "review"', "          },",
          '          "githubnext/gh-aw-workshop": {', '            "mode": "review"', "          }"] } }),
      s("text", { class: "t-k", x: 118, y: 268 }, "cao.json · self-care"),
      s("text", { class: "t-b", x: 118, y: 302 }, "max 1 repository"),
      ...[["githubnext/gh-cao", "live", 352], ["githubnext/gh-aw-wizard", "review", 386], ["githubnext/gh-aw-workshop", "review", 420]].map(([repo, mode, y]) =>
        s("g", { class: `pol-row ${mode}` },
          mode === "live" ? s("circle", { class: "live-dot", cx: 32, cy: y - 7, r: 8 }) : null,
          s("text", { class: "t-m", x: 52, y }, `${repo} · ${mode}`),
          mode === "review" ? s("line", { class: "strike", x1: 50, y1: y - 7, x2: 372, y2: y - 7 }) : null)),
      // wires into the hub
      aw.wire({ id: "scoW0", d: `M330 105 C440 105 470 ${HUB.y - 20} ${HUB.x - 50} ${HUB.y - 20}`, prefix: "sco", color: "b" }),
      aw.wire({ id: "scoW1", d: `M390 300 C470 300 480 ${HUB.y + 20} ${HUB.x - 50} ${HUB.y + 20}`, prefix: "sco", color: "b" }),
      // hub
      aw.agent({ id: "scoHub", x: HUB.x, y: HUB.y, w: 300, label: "SelfCare orchestrator", evidence: { kind: "markdown", title: "Discovery: gh-cao only, and only when live", file: ".github/workflows/self-care.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L107-L111", first: 107,
        lines: ["## Discovery", "",
          "This operation is exclusively for `githubnext/gh-cao`. Select that repository only when its precomputed candidate mode is `live`. Treat every other repository and every non-live candidate as ineligible, regardless of apparent need, and record the skip reason in the standard report. Never promote a `review` candidate to `live`.",
          "", "The single eligible repository contains the documentation site and dashboard maintained by the SelfCare workers. Do not discover, rank, or dispatch work to any other repository."] } }),
      s("text", { class: "t-m", x: HUB.x - 34, y: HUB.y + 82 }, "read-only: contents, actions"),
      s("g", { class: "hub-lock" },
        s("circle", { cx: HUB.x + 28, cy: HUB.y - 30, r: 22, fill: "#0d1117", stroke: "#eddeff", "stroke-width": 2 }),
        aw.icon("lock", HUB.x + 28, HUB.y - 30, 24, "#eddeff")),
      aw.box({ cls: "on", x: HUB.x + 30, y: HUB.y + 150, icon: "package", evidence: { kind: "yaml", title: "The only write: dispatch-workflow, at most 22", file: ".github/workflows/self-care.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L96-L100", first: 96, mark: [99, 99],
        lines: ["safe-outputs:", "  dispatch-workflow:",
          "    workflows: [self-care-accessibility-checker, self-care-agent-discoverability, self-care-calesi-design-principles, self-care-cli-consistency, self-care-code-improvement, self-care-dashboard-data-schema, self-care-dashboard-debug-logging, self-care-dashboard-performance, self-care-data-acquisition-audit, self-care-database-architecture, self-care-dashboard-language-refactor, self-care-dashboard-review, self-care-docs-build-time-investigator, self-care-docs-maintainer, self-care-documentation-discoverability, self-care-glossary, self-care-pages-health, self-care-primer-brand-checker, self-care-reactive-ui-expert, self-care-server-go-logging, self-care-server-soc2, self-care-specs-maintainer]",
          "    max: 22", "  threat-detection: false"] } }),
      s("text", { class: "t-k", x: HUB.x + 88, y: HUB.y + 144 }, "only write"),
      s("text", { class: "t-m", x: HUB.x + 88, y: HUB.y + 170 }, "dispatch-workflow · max 22"),
      // gate node
      aw.box({ cls: "on", x: 1640, y: 300, icon: "calendar", evidence: { kind: "markdown", title: "Cadence gates thin the fan-out", file: ".github/workflows/self-care.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L138", first: 138,
        lines: ["For a selected `live` target, dispatch every enabled non-cadence-limited worker. Require a matching `worker_workflows` entry with `configured` equal to the workflow ID, `policy_enabled == true` and `eligible == true` in `/tmp/gh-aw/agent/control-precompute.json` before each dispatch; missing or disabled entries are ineligible and must be recorded as skipped, never enabled by the agent. Dispatch `self-care-agent-discoverability`, `self-care-dashboard-data-schema`, `self-care-data-acquisition-audit`, `self-care-docs-maintainer`, `self-care-glossary`, and `self-care-specs-maintainer` only when no run of the respective workflow is in progress or started during the preceding 24 hours. Inspect at most the ten most recent runs of each workflow to make this decision. Dispatch `self-care-documentation-discoverability` only when no run of that workflow is queued, in progress, or started during the preceding seven days. Inspect at most its ten most recent runs. Dispatch `self-care-pages-health` only when no run of that workflow is queued, in progress, or started during the preceding six hours. Inspect at most the 20 most recent Pages Health workflow runs to make this decision. If any run history is unavailable or ambiguous, fail closed by not dispatching the affected cadence-limited worker and record the incomplete cadence check. Never dispatch any worker in review mode or for another repository."],
        note: "database-architecture and server-soc2 carry their own daily gates (lines 142-156)." } }),
      s("text", { class: "t-k", x: 1640, y: 374, "text-anchor": "middle" }, "gates"));
    const wireLayer = s("g", {});
    map.insertBefore(wireLayer, map.querySelector("#scoHub"));
    TIERS.forEach((t, i) => {
      const y = t.y + 28;
      const d = `M${HUB.x + 300} ${HUB.y} C${HUB.x + 400} ${HUB.y} ${TX - 150} ${y} ${TX - 18} ${y}`;
      const w = aw.wire({ id: `scoT${i}`, d, prefix: "sco" });
      wireLayer.append(w); wires.push(w);
      const dots = Array.from({ length: t.n }, (_, j) => s("circle", { class: "wd", cx: TX + 10 + j * 19, cy: y, r: 7 }));
      const bw = Math.max(3, tierCountScale.position(t.runs));
      const g = s("g", { class: "tier" },
        s("text", { class: "t-k", x: TX, y: t.y }, `${t.k} · ${t.n} worker${t.n > 1 ? "s" : ""}`),
        ...dots,
        s("rect", { class: "bar", x: BX, y: y - 13, width: bw, height: 26, rx: 4 }),
        s("text", { class: "t-n", x: BX + bw + 12, y: y + 9 }, t.label));
      map.append(g); tiers.push({ g, dots, w });
    });
    map.append(s("text", { class: "t-k", x: BX, y: 10 }, "worker runs in 31 days"));
    const pkts = Array.from({ length: 6 }, () => { const c = s("circle", { class: "pkt", r: 7 }); map.append(c); return c; });

    // ledger: orchestrator outcome per day
    const dayScale = window.CracktroPlot.linear([0, 31], [0, 1700]);
    const dailyCountScale = window.CracktroPlot.linear([0, 72], [0, 34]);
    const ledger = s("svg", { viewBox: "0 0 1700 80", role: "img", "aria-label": "Daily orchestrator runs: dispatching (up) and failed closed (down), 2026-11-18 to 2026-12-18; Dec 4 to 8 all failed closed" },
      s("rect", { class: "out", x: dayScale.position(16) - 3, y: 0, width: dayScale.position(21) - dayScale.position(16) + 6, height: 80, rx: 6 }),
      ...OK.map((v, i) => {
        const height = dailyCountScale.position(v);
        return s("rect", { class: "ok", x: dayScale.position(i) + 6, y: 38 - height,
          width: dayScale.position(i + 1) - dayScale.position(i) - 12, height });
      }),
      ...KO.map((v, i) => s("rect", { class: "ko", x: dayScale.position(i) + 6, y: 42,
        width: dayScale.position(i + 1) - dayScale.position(i) - 12, height: dailyCountScale.position(v) })),
      s("line", { x1: 0, x2: 1700, y1: 40, y2: 40, stroke: "#30363d", "stroke-width": 2 }),
      s("text", { class: "t-k", x: 0, y: 102 }, "Nov 18"),
      s("text", { class: "t-k", x: 1700, y: 102, "text-anchor": "end" }, "Dec 18 (partial)"),
      s("text", { class: "t-k", x: dayScale.position(16), y: 102 }, "Dec 4–8"));
    const ledgerEl = h("div", { class: "ledger" },
      h("div", { class: "sco-note" },
        h("span", { class: "sco-key" }, "orchestrator runs per UTC day", h("i", { style: "background:#a371f7" }), "succeeded", h("i", { style: "background:#8b949e" }), "failed"),
        h("span", {}, "Policy unreadable → ", h("b", {}, "352"), " runs failed closed, ", h("b", {}, "0"), " workers dispatched"),
        evidenceButton(OUTAGE)),
      ledger);

    const el = h("section", { class: "slide sco", "data-beat": "0" },
      h("header", {},
        kicker("Self-care · SelfCare orchestrator · every 20 min · copilot"),
        h("h2", {}, "Every 20 minutes one read-only agent dispatches up to 22 workers — to one repository"),
        ),
      map, ledgerEl,
      measured({ window: "2026-11-18..2026-12-18", snapshot: "2026-12-18", values: [["orchestrator runs", "2,121"], ["worker runs", "21,025"], ["failed closed", "393/410"]] }));

    const LAST = 4;
    let beat = 0, still = false, lastHit = -1;
    const hub = map.querySelector("#scoHub");
    const show = () => {
      el.dataset.beat = String(beat);
      hub.classList.add("on");
      map.querySelector("#scoW0").classList.toggle("hot", beat === 0);
      map.querySelector("#scoW1").classList.toggle("hot", beat === 1);
      tiers.forEach((t, i) => {
        const on = (i === 0 && beat >= 2) || (i > 0 && beat >= 3);
        t.g.classList.toggle("on", on);
        t.w.classList.toggle("hot", on && beat < 4);
      });
    };
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); show(); };
    return {
      group: "selfcare",
      notes: "What: One scheduled agent with read-only GitHub access decides, every 20 minutes, which SelfCare workers to dispatch. Its only write is dispatch-workflow, capped at 22.\n" +
        "Why: Policy in cao.json lists three targets but only gh-cao is live, so every dispatch lands on one repository. Twelve workers run on every wake-up; ten more are held back by daily, six-hour and seven-day gates.\n" +
        "When: Use this when diagnosing whether a quiet worker was held by its cadence or never dispatched.\n" +
        "Peak: From Dec 4 to Dec 8 CAO precompute in the pre-activation job had no usable read credential, so all 352 orchestrator runs stopped before the agent and no worker ran — fail closed, not fail open.\n" +
        "Measured: 2026-11-18..2026-12-18 (Dec 18 partial), snapshot 2026-12-18T06:19Z, from the Actions runs API: 2,121 orchestrator runs (1,710 succeeded, 410 failed, 1 cancelled); 21,025 worker runs across 22 workers, about 12.3 worker runs per successful orchestrator run; 393 of 410 failures stopped at pre_activation. Runs are dispatches, not finished work.",
      el,
      enter: dir => { still = false; go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; go(LAST); pkts.forEach(p => p.style.opacity = "0"); },
      tick: time => {
        if (still) return;
        const live = beat >= 2 && beat < 4 && !window.CracktroDeck.reducedMotion();
        pkts.forEach((p, i) => {
          if (!live) { if (p.style.opacity !== "0") p.style.opacity = "0"; return; }
          const tier = beat >= 3 ? tiers[i % 4] : tiers[0];
          const len = tier.w.getTotalLength();
          const u = ((time / 1400) + i / pkts.length) % 1;
          const pt = tier.w.getPointAtLength(u * len);
          p.setAttribute("cx", pt.x); p.setAttribute("cy", pt.y);
          p.style.opacity = String(Math.sin(u * Math.PI));
        });
        const hit = live ? Math.floor(time / 240) % 12 : -1;
        if (hit !== lastHit) { lastHit = hit; tiers[0].dots.forEach((d, j) => d.classList.toggle("hit", j === hit)); }
      },
    };
  },
});
