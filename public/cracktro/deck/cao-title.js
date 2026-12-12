// cao-title: hero title as a concept manifesto. The name lands, three verbs state what CAO is for, and a quiet
// 20-minute dial on the right foreshadows the self-care band: 22 worker marks a sweep passes on every tick.
// Schedule, worker count and README claim are source-backed (pinned below); the sweep speed is illustrative.
window.CracktroDeck.slide({
  id: "cao-title",
  css: `
    .ctt { color: #f0f6fc; --lg: #79c0ff; }
    .ctt-copy { position: absolute; left: 110px; top: 118px; width: 960px; }
    .ctt .ck-kicker { color: #79c0ff; }
    .ctt-title { margin: 26px 0 22px; font: 700 150px/1.02 var(--display, var(--sans)); }
    .ctt-title .line { display: block; }
    .ctt.active .ctt-title .ch { animation: settle .9s cubic-bezier(.2,.9,.25,1) both calc(var(--i) * 32ms + .15s); }
    .ctt-tag { margin: 0 0 40px; max-width: 24ch; font: 520 46px/1.18 var(--sans); color: #c9d1d9; }
    .ctt-tag em { font-style: normal; color: #79c0ff; }
    .ctt-verbs { display: grid; gap: 18px; margin: 0; padding: 0; list-style: none; }
    .ctt-verbs li { display: grid; grid-template-columns: 170px 1fr; align-items: baseline; gap: 22px;
      transition: opacity .5s, transform .5s; }
    .ctt-verbs b { color: #79c0ff; font: 700 40px/1.1 var(--sans); }
    .ctt-verbs span { color: #c9d1d9; font: 450 27px/1.3 var(--sans); }
    .ctt .cr-reveal-item.cr-reveal-future { opacity: 0; }
    .ctt .cr-reveal-item.cr-reveal-current { outline: none; transform: none; }
    .ctt-verbs li.cr-reveal-previous { opacity: .62; }
    .ctt-self { margin: 34px 0 0; padding-top: 22px; border-top: 1px solid #79c0ff40; color: #f0f6fc;
      font: 560 31px/1.3 var(--sans); transition: opacity .5s, transform .5s; }
    .ctt-self b { color: #79c0ff; }
    .ctt-foot { position: absolute; left: 110px; right: 110px; bottom: 74px; display: flex; align-items: center; gap: 28px; }
    .ctt-cue { color: #8b949e; font: 550 22px/1.2 var(--mono); letter-spacing: .06em; }
    .ctt-foot .ck-measured { margin-left: auto; font-size: 18px; }
    .ctt-dial { position: absolute; left: 1150px; top: 150px; width: 660px; height: 660px; overflow: visible; }
    .ctt-ring { fill: none; stroke: #79c0ff33; stroke-width: 2; }
    .ctt-min { stroke: #79c0ff59; stroke-width: 2; }
    .ctt-min.major { stroke: #79c0ffb3; stroke-width: 4; }
    .ctt-lbl { fill: #8b949e; font: 550 20px var(--mono); }
    .ctt-lbl.top { fill: #cae8ff; font-weight: 650; }
    .ctt-wedge { fill: url(#cttSweep); }
    .ctt-hand { stroke: #cae8ff; stroke-width: 4; stroke-linecap: round; }
    .ctt-w { fill: #0d1117; stroke: #79c0ff; stroke-width: 2.5; opacity: .18; transition: opacity .6s; }
    .ctt-w.hit { fill: #79c0ff; }
    .ctt[data-step="4"] .ctt-w { opacity: calc(.45 + var(--p, 0) * .55); }
    .ctt-cap { fill: #c9d1d9; font: 500 22px var(--sans); opacity: 0; transition: opacity .6s; }
    .ctt-cap b, .ctt-cap tspan.k { fill: #79c0ff; font-weight: 700; }
    .ctt[data-step="4"] .ctt-cap { opacity: 1; }
    .ctt .fm-out { --c: #79c0ff; }
    body.light .ctt { color: #1f2328; }
    body.light .ctt .ck-kicker, body.light .ctt-tag em, body.light .ctt-verbs b, body.light .ctt-self b { color: #0550ae; }
    body.light .ctt-tag, body.light .ctt-verbs span, body.light .ctt-cap { color: #424a53; fill: #424a53; }
    body.light .ctt-self { color: #1f2328; border-top-color: #0550ae40; }
    body.light .ctt-cue, body.light .ctt-lbl { color: #59636e; fill: #59636e; }
    body.light .ctt-lbl.top, body.light .ctt-cap tspan.k { fill: #0550ae; }
    body.light .ctt-ring { stroke: #0550ae33; }
    body.light .ctt-min { stroke: #0550ae59; }
    body.light .ctt-min.major { stroke: #0550aeb3; }
    body.light .ctt-hand { stroke: #0550ae; }
    body.light .ctt-w { fill: #ffffff; stroke: #0550ae; }
    body.light .ctt-w.hit { fill: #0550ae; }
    body.light .ctt .fm-out { --c: #0550ae; }
    body.light .ctt .fm-out rect:not(.fm-halo) { fill: #ffffff; }
    body.light .ctt .fm-out g { fill: #0550ae; }
  `,
  build: ({ h, s, letters, resetIndex, reveal, kicker, measured, evidenceButton }) => {
    const { aw, now, reducedMotion, animationLoops } = window.CracktroDeck;
    const WORKFLOWS = ["accessibility-checker", "agent-discoverability", "calesi-design-principles", "cli-consistency",
      "code-improvement", "dashboard-data-schema", "dashboard-debug-logging", "dashboard-performance",
      "data-acquisition-audit", "database-architecture", "dashboard-language-refactor", "dashboard-review",
      "docs-build-time-investigator", "docs-maintainer", "documentation-discoverability", "glossary", "pages-health",
      "primer-brand-checker", "reactive-ui-expert", "server-go-logging", "server-soc2", "specs-maintainer"];

    // Dial geometry (viewBox 660×660): 20 minute marks, 22 worker marks, a sweep hand.
    const C = 330, R = 290, RW = 232, CYCLE = 15000, N = WORKFLOWS.length;
    const pt = (deg, r) => [C + r * Math.sin(deg * Math.PI / 180), C - r * Math.cos(deg * Math.PI / 180)];
    const mins = Array.from({ length: 20 }, (_, i) => {
      const [x1, y1] = pt(i * 18, R - (i % 5 ? 14 : 26)), [x2, y2] = pt(i * 18, R);
      return s("line", { class: `ctt-min${i % 5 ? "" : " major"}`, x1, y1, x2, y2 });
    });
    const labels = [[0, "20 min"], [90, "5"], [180, "10"], [270, "15"]].map(([deg, t]) => {
      const [x, y] = pt(deg, R + 34);
      return s("text", { class: `ctt-lbl${deg ? "" : " top"}`, x, y: y + 7, "text-anchor": "middle" }, t);
    });
    const angles = WORKFLOWS.map((_, i) => i * 360 / N + 360 / N / 2);
    const dots = angles.map((deg, i) => {
      const [cx, cy] = pt(deg, RW);
      return s("circle", { class: "ctt-w", cx, cy, r: 13 }, s("title", {}, `self-care-${WORKFLOWS[i]}`));
    });
    const [wx, wy] = pt(-48, R - 4);
    const hand = s("g", { class: "ctt-sweep" },
      s("path", { class: "ctt-wedge", d: `M${C} ${C} L${wx} ${wy} A${R - 4} ${R - 4} 0 0 1 ${C} ${C - R + 4} Z` }),
      s("line", { class: "ctt-hand", x1: C, y1: C, x2: C, y2: C - R + 18 }));
    const dial = h("svg", { class: "ctt-dial", viewBox: "0 0 660 760", role: "img",
      "aria-label": "A 20-minute dial. A hand sweeps once per 20-minute tick of the SelfCare orchestrator; 22 marks around it are the self-care workers it may dispatch. The sweep is sped up for the slide." },
      s("defs", {}, s("linearGradient", { id: "cttSweep", x1: "0", y1: "1", x2: "1", y2: "0" },
        s("stop", { offset: "0", "stop-color": "#79c0ff", "stop-opacity": "0" }),
        s("stop", { offset: "1", "stop-color": "#79c0ff", "stop-opacity": ".22" }))),
      s("circle", { class: "ctt-ring", cx: C, cy: C, r: R }),
      s("circle", { class: "ctt-ring", cx: C, cy: C, r: RW }),
      ...mins, ...labels, hand, ...dots,
      aw.box({ id: "cttClock", cls: "on", x: C, y: C, icon: "stopwatch", evidence: { kind: "yaml", title: "The SelfCare orchestrator runs every 20 minutes",
        file: ".github/workflows/self-care.md", href: "https://github.com/githubnext/gh-cao/blob/5f22c3c7042ff66305debd1574c6b18dcc8b8edf/.github/workflows/self-care.md?plain=1#L15-L16", first: 15,
        lines: ["on:", "  schedule: every 20 minutes"],
        note: "Most passes dispatch nothing: cadence gates and the live-only rule leave workers idle until they are due." } }),
      aw.box({ id: "cttWorkers", cls: "on", x: C, y: 712, icon: "tasklist", evidence: { kind: "yaml", title: "Its only write: dispatch one of 22 workers",
        file: ".github/workflows/self-care.md", href: "https://github.com/githubnext/gh-cao/blob/5f22c3c7042ff66305debd1574c6b18dcc8b8edf/.github/workflows/self-care.md?plain=1#L96-L100", first: 96, mark: [99, 99],
        lines: ["safe-outputs:", "  dispatch-workflow:",
          "    workflows: [self-care-accessibility-checker, self-care-agent-discoverability, self-care-calesi-design-principles, self-care-cli-consistency, self-care-code-improvement, self-care-dashboard-data-schema, self-care-dashboard-debug-logging, self-care-dashboard-performance, self-care-data-acquisition-audit, self-care-database-architecture, self-care-dashboard-language-refactor, self-care-dashboard-review, self-care-docs-build-time-investigator, self-care-docs-maintainer, self-care-documentation-discoverability, self-care-glossary, self-care-pages-health, self-care-primer-brand-checker, self-care-reactive-ui-expert, self-care-server-go-logging, self-care-server-soc2, self-care-specs-maintainer]",
          "    max: 22", "  threat-detection: false"] } }),
      s("text", { class: "ctt-cap", x: C + 64, y: 706 }, s("tspan", { class: "k" }, "22 self-care workers"), " · 1 orchestrator"),
      s("text", { class: "ctt-cap", x: C + 64, y: 736 }, "most ticks change nothing"));

    resetIndex();
    const el = h("section", { class: "slide ctt" },
      h("div", { class: "ctt-copy" },
        kicker("githubnext presents · a research prototype"),
        h("h1", { class: "ctt-title" }, letters("Central", "l-grad"), letters("Agentic Ops", "l-grad")),
        h("p", { class: "ctt-tag" }, "Agentic workflows you can ", h("em", {}, "see, govern and trust"), "."),
        h("ul", { class: "ctt-verbs" },
          h("li", { "data-step": 1 }, h("b", {}, "See"), h("span", {}, "every run, cost and outcome in one dashboard.")),
          h("li", { "data-step": 2 }, h("b", {}, "Govern"), h("span", {}, "a reviewed policy decides where agents may act.")),
          h("li", { "data-step": 3 }, h("b", {}, "Trust"), h("span", {}, "permissions, branch protection and review stay."))),
        h("p", { class: "ctt-self", "data-step": 4 }, "And CAO maintains itself: ", h("b", {}, "22 workers"), ", on a ", h("b", {}, "20-minute"), " tick.")),
      dial,
      h("div", { class: "ctt-foot" },
        h("span", { class: "ctt-cue" }, "Press → to start"),
        evidenceButton({ kind: "markdown", title: "What CAO is, in its own README", file: "README.md",
          href: "https://github.com/githubnext/gh-cao/blob/5f22c3c7042ff66305debd1574c6b18dcc8b8edf/README.md?plain=1#L12-L16", first: 12, lines: [
            "Central Agentic Ops (CAO) brings GitHub Agentic Workflow runs, costs, and",
            "outcomes into one dashboard, then adds policy-governed execution when you are",
            "ready. It operates from a control repository across explicitly enrolled",
            "repositories. CAO does not replace repository permissions, branch protection,",
            "or human review."] }),
        measured({ illustrative: true, note: "sweep sped up; schedule and worker count from source" })));

    // Sweep: one turn per CYCLE ms, at most animationLoops() turns per visit, then hold.
    let start = 0, held = null;
    const draw = deg => {
      hand.setAttribute("transform", `rotate(${deg} ${C} ${C})`);
      angles.forEach((a, i) => {
        const behind = (deg - a + 360) % 360;
        const p = behind < 60 ? 1 - behind / 60 : 0;
        dots[i].style.setProperty("--p", p.toFixed(2));
        dots[i].classList.toggle("hit", behind < 12);
      });
    };
    const steps = reveal(el, 4);
    return {
      group: "title",
      notes: "What: Central Agentic Ops brings agentic-workflow runs, costs and outcomes into one dashboard, then adds policy-governed execution from one control repository. It leaves repository permissions, branch protection and human review in place.\nWhy: Agents now open pull requests across many repositories; a platform team needs to see that work, decide where it may run and keep people in the loop.\nWhen: This talk follows CAO's own self-care campaign, which maintains this repository. The dial is its rhythm: an orchestrator wakes every 20 minutes and may dispatch any of 22 workers, but most ticks change nothing. Illustrative: the sweep on the slide is sped up; the schedule and worker count come from .github/workflows/self-care.md.",
      el,
      ...steps,
      enter(dir) { steps.enter(dir); start = now(); held = reducedMotion() ? 300 : null; if (held !== null) draw(held); },
      tick(t) {
        if (held !== null) return;
        const e = Math.min(t - start, animationLoops() * CYCLE - 1);
        draw((e % CYCLE) / CYCLE * 360);
      },
      still() { held = 300; draw(held); },
    };
  },
});
