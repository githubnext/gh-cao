// Frozen slide (intro band): change it only on an explicit request naming evolution.
// Redone at the author's request to open with the agentic-ops origin.
window.CracktroDeck.slide({
  id: "evolution",
  css: `
    .cao-history { --cao-gutter: 100px; --cao-top: 186px; --core: #f0f6fc; --gov: #58a6ff; --opt: #d29922; --ori: #a371f7; color: #f0f6fc; }
    .cao-history header { position: absolute; top: 48px; inset-inline: var(--cao-gutter); }
    .cao-top { display: flex; justify-content: space-between; align-items: center; gap: 40px; }
    .cao-kicker { color: #c9d1d9; font: 650 20px/1.2 var(--mono); letter-spacing: .16em; text-transform: uppercase; }
    .cao-legend { display: flex; gap: 26px; margin: 0; padding: 0; list-style: none; font: 550 18px/1.2 var(--sans); color: #c9d1d9; }
    .cao-legend li { display: flex; align-items: center; gap: 9px; }
    .cao-legend i { width: 14px; height: 14px; box-sizing: border-box; }
    .cao-legend .core i { background: #f0f6fc; border-radius: 2px; }
    .cao-legend .gov i { background: #58a6ff; transform: rotate(45deg); }
    .cao-legend .opt i { border: 3px dashed #d29922; border-radius: 50%; width: 16px; height: 16px; }
    .cao-legend .origin i { background: #a371f7; border-radius: 50%; }
    .cao-history h1 { margin: 14px 0 0; font: 750 62px/1 var(--display); letter-spacing: -.03em; }
    .ca-map { position: absolute; top: var(--cao-top); right: var(--cao-gutter); width: 1320px; height: 712px; font-family: var(--sans); }
    .ca-map text { fill: #c9d1d9; }
    .ca-map .label { font: 650 18px/1 var(--mono); letter-spacing: .05em; }
    .ca-map .node-title { font: 650 25px/1 var(--sans); fill: #f0f6fc; }
    .ca-map .detail { font: 450 20px/1 var(--sans); }
    .ca-map .small { font: 450 18px/1 var(--sans); }
    .ca-map .consequence { font: 650 30px/1 var(--sans); fill: #f0f6fc; }
    .ca-map .core-frame { fill: #0d1117f2; stroke: #c9d1d9; stroke-width: 2.5; }
    .ca-map .core-box { fill: #161b22; stroke: #f0f6fc; stroke-width: 2.5; }
    .ca-map .core .label { fill: #f0f6fc; }
    .ca-map .file { fill: #161b22; stroke: #8b949e; stroke-width: 1.5; }
    .ca-map .file-icon { fill: #f0f6fc; }
    .ca-map .filename { font: 600 19px/1 var(--mono); fill: #f0f6fc; }
    .ca-map .edge { fill: none; stroke: #f0f6fc; stroke-width: 3; }
    .ca-map .layer { transition: opacity .35s ease; }
    .ca-map .layer.pending { opacity: 0; visibility: hidden; }
    .ca-map .gov-frame { fill: none; stroke: #58a6ff; stroke-width: 2.5; }
    .ca-map .gov-chip { fill: #0c2d6b; stroke: #58a6ff; stroke-width: 1.5; }
    .ca-map .gov-tie { stroke: #58a6ff; stroke-width: 2.5; }
    .ca-map .gov text { fill: #a5d6ff; }
    .ca-map .gov .label { fill: #79c0ff; }
    .ca-map .opt-frame { fill: none; stroke: #d29922; stroke-width: 2; stroke-dasharray: 8 6; }
    .ca-map .opt-card { fill: #2b2111; stroke: #d29922; stroke-width: 1.5; stroke-dasharray: 8 6; }
    .ca-map .opt-edge { fill: none; stroke: #d29922; stroke-width: 2.5; stroke-dasharray: 7 5; }
    .ca-map .opt text { fill: #f2cc60; }
    .ca-map .opt .label { fill: #e3b341; }
    .ca-map .ori-frame { fill: #0d1117f2; stroke: #a371f7; stroke-width: 2.5; }
    .ca-map .ori-box { fill: #1c1430; stroke: #a371f7; stroke-width: 2; }
    .ca-map .ori-edge { fill: none; stroke: #d2a8ff; stroke-width: 3; }
    .ca-map .ori-snapshot { stroke-dasharray: 8 6; }
    .ca-map .origin text { fill: #e2c5ff; }
    .ca-map .origin .label { fill: #d2a8ff; }
    .ca-map .origin .node-title { fill: #f0f6fc; }
    .ca-map .origin .filename { fill: #f0f6fc; }
    .ca-map .ori-chip { fill: #0d1117; stroke: #a371f7; stroke-width: 1.5; }
    .ca-map .layer.new :is(.gov-frame, .gov-chip, .opt-frame, .opt-card, .ori-box) { stroke-width: 4; }
    .ca-map.synth .layer.gov :is(.gov-frame, .gov-chip) { stroke-width: 4; }
    .ca-map.synth .layer.opt { opacity: .4; }
    .cao-rail { position: absolute; top: var(--cao-top); left: var(--cao-gutter); width: 340px; height: 712px; }
    .cr-note { position: absolute; top: 0; left: 48px; margin: 0; font: 550 16px/1.5 var(--mono); color: #8b949e; }
    .cr-axis, .cr-fill { position: absolute; left: 17px; top: 92px; width: 4px; border-radius: 2px; }
    .cr-axis { height: 576px; background: #f0f6fc24; }
    .cr-fill { height: 0; background: #c9d1d9; }
    .cr-head { position: absolute; left: 8px; top: 81px; width: 22px; height: 22px; border-radius: 50%; background: #f0f6fc;
      box-shadow: 0 0 0 6px #8b949e59; z-index: 1; }
    .cr-list { margin: 0; padding: 0; list-style: none; }
    .cr-ev { position: absolute; left: 0; right: 0; height: 84px; --c: #f0f6fc; }
    .cr-ev.origin { --c: #a371f7; }
    .cr-ev.gov { --c: #58a6ff; }
    .cr-ev.opt { --c: #d29922; }
    .cr-dot { position: absolute; left: 10px; top: 33px; width: 18px; height: 18px; box-sizing: border-box; border-radius: 2px;
      background: #0d1117; border: 3px solid #f0f6fc4d; }
    .cr-ev.gov .cr-dot { transform: rotate(45deg); }
    .cr-ev.opt .cr-dot { border-radius: 50%; border-style: dashed; }
    .cr-ev.origin .cr-dot { border-radius: 50%; }
    .cr-ev.on .cr-dot { border-color: var(--c); background: var(--c); }
    .cr-ev.opt.on .cr-dot { background: #0d1117; }
    .cr-card { position: absolute; left: 48px; right: 0; top: 0; bottom: 0; box-sizing: border-box; display: flex; flex-direction: column;
      justify-content: center; gap: 6px; padding: 8px 16px; border-radius: 12px; background: #161b22f0; opacity: .62;
      border: 1px solid #484f58; border-left: 4px solid var(--c); }
    .cr-ev.on .cr-card { opacity: .86; }
    .cr-ev.cur .cr-card { opacity: 1; border-color: #f0f6fc; border-left-color: var(--c); }
    .cao-rail.synth .cr-ev.gov .cr-card { opacity: 1; }
    .cao-rail.synth .cr-ev:not(.gov) .cr-card { opacity: .62; }
    .cr-card time { font: 600 16px/1 var(--mono); color: #c9d1d9; }
    .cr-card b { font: 700 21px/1.2 var(--sans); color: #f0f6fc; }
    .cao-foot { position: absolute; left: var(--cao-gutter); right: 760px; bottom: 76px; display: flex; flex-wrap: wrap; align-items: baseline; gap: 6px 28px;
      padding-top: 12px; border-top: 1px solid #8b949e55; }
    .cao-foot p { flex-basis: 100%; margin: 0; font: 500 17px/1.3 var(--mono); color: #8b949e; }
    .cao-history a, .cao-controls button { color: #79c0ff; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-foot a { font: 550 20px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { position: absolute; right: var(--cao-gutter); bottom: 84px; display: flex; gap: 12px; align-items: center; }
    .cao-controls button { background: #0d1d33; border: 1px solid #388bfd; border-radius: 8px;
      padding: 9px 16px; font: 650 20px/1.2 var(--sans); cursor: pointer; }
    @media (prefers-reduced-motion: reduce) { .ca-map .layer { transition: none; } }
    :root[data-motion="reduced"] .ca-map .layer { transition: none; }
  `,
  build: ({ h }) => {
    const { aw, deck } = window.CracktroDeck;
    const { events: milestones, end, source } = window.CaoCracktroHistory;
    const kinds = {
      origin: { label: "Before CAO: bundles" },
      core: { label: "Campaign core" },
      gov: { label: "Governance, every run" },
      opt: { label: "Optional, no added authority" },
    };
    // agentic-ops predates this repository, so its two milestones link to githubnext/agentic-ops directly.
    const agenticOps = "https://github.com/githubnext/agentic-ops/commit/";
    const origins = [
      { date: "2026-05-05", title: "agentic-ops: token audit + optimizer", url: `${agenticOps}070816e7055cc05f1c85bfa660405f4040fe937e` },
      { date: "2026-05-16", title: "aw.yml bundles workflows", url: `${agenticOps}49cf6b2b8d56d9a6112bc5529dff61c3544abf16` },
    ];
    const changes = [
      ["2026-05-05", "optimization", "origin", "Two separately scheduled workflows audit and optimize token usage."],
      ["2026-05-16", "bundle", "origin", "aw.yml packages three workflows into one bundle any repo can add."],
      ["2026-07-16", "campaigns", "core", "CAO turns bundles into campaigns run from one control repository."],
      ["2026-09-01", "visibility", "opt", "Declared views read run evidence; they add no authority."],
      ["2026-09-02", "admission", "gov", "Each role's run is admitted before its agent starts."],
      ["2026-10-21", "authority", "gov", "Each role gets an authority envelope that can only narrow."],
      ["2026-12-06", "hosting", "opt", "Azure arrives as an offline bundle; hosted starts face admission."],
    ];
    const events = changes.map(([date, component, layer, consequence]) => {
      const event = [...origins, ...milestones].find((item) => item.date === date);
      return { ...event, component, layer, consequence };
    });
    const dateLabel = new Intl.DateTimeFormat("en", { dateStyle: "medium", timeZone: "UTC" });
    const dayOf = (iso) => Date.parse(`${iso}T00:00:00Z`);
    const dates = events.map(({ date }) => dayOf(date));
    const evidence = h("a", { class: "cao-milestone-source", href: events[0].url });
    const NS = "http://www.w3.org/2000/svg";
    const svg = (tag, attrs = {}, ...kids) => {
      const el = document.createElementNS(NS, tag);
      for (const [key, value] of Object.entries(attrs)) el.setAttribute(key, String(value));
      el.append(...kids);
      return el;
    };
    const text = (cls, x, y, value, anchor = "start") =>
      svg("text", { class: cls, x, y, "text-anchor": anchor }, value);
    const rect = (x, y, width, height, cls, rx = 10) => svg("rect", { class: cls, x, y, width, height, rx });
    const edge = (d, cls, marker) => svg("path", { class: cls, d, "marker-end": `url(#ca-${marker})` });
    const layer = (id, kind, ...children) => svg("g", { class: `layer ${kind}`, "data-component": id }, ...children);
    // Primer Octicons 19.33.0 (MIT) "file" path, copied from dashboard/site/src/octicon-sprite.js.
    const fileIcon = "M2 1.75C2 .784 2.784 0 3.75 0h6.586c.464 0 .909.184 1.237.513l2.914 2.914c.329.328.513.773.513 1.237v9.586A1.75 1.75 0 0 1 13.25 16h-9.5A1.75 1.75 0 0 1 2 14.25Zm1.75-.25a.25.25 0 0 0-.25.25v12.5c0 .138.112.25.25.25h9.5a.25.25 0 0 0 .25-.25V6h-2.75A1.75 1.75 0 0 1 9 4.25V1.5Zm6.75.062V4.25c0 .138.112.25.25.25h2.688l-.011-.013-2.914-2.914-.013-.011Z";
    // One check chip per workflow role: governance applies to each run, never as a hop on the dispatch edge.
    const chip = (x, y, w, value, tie) => svg("g", {},
      svg("line", { class: "gov-tie", x1: x + w / 2, y1: y - tie, x2: x + w / 2, y2: y }),
      rect(x, y, w, 36, "gov-chip", 8), text("small", x + 14, y + 24, value));
    const selected = text("label", 0, 22, "");
    // Before CAO: two independently scheduled daily workflows in agentic-ops, then the aw.yml bundle that lets any repository add them.
    // The optimizer reads the audit's shared snapshots; it is not triggered by the audit.
    const origin = svg("g", { class: "layer origin", "data-component": "optimization", "data-until": "campaigns" },
      rect(44, 146, 792, 294, "ori-frame", 14),
      text("label", 68, 184, "githubnext/agentic-ops"),
      rect(72, 248, 280, 172, "ori-box", 12),
      text("node-title", 92, 300, "Auditor"),
      text("detail", 92, 346, "Weekday token-usage"),
      text("detail", 92, 374, "audit + trends"),
      edge("M354 334H494", "ori-edge ori-snapshot", "ori"),
      text("detail", 424, 320, "reads", "middle"),
      text("small", 424, 362, "snapshots", "middle"),
      rect(500, 248, 280, 172, "ori-box", 12),
      text("node-title", 520, 300, "Optimizer"),
      text("detail", 520, 346, "Weekdays: picks a heavy"),
      text("detail", 520, 374, "workflow, proposes fixes"),
      edge("M782 334H1024", "ori-edge", "ori"),
      text("detail", 904, 320, "files an issue", "middle"),
      rect(1030, 272, 230, 160, "ori-box", 12),
      text("node-title", 1050, 322, "Maintainers"),
      text("small", 1050, 370, "review before"),
      text("small", 1050, 396, "changing workflows"));
    // The third listed workflow keeps its own daily schedule and cache; it has no edge to the audit snapshots.
    const bundle = svg("g", { class: "layer origin", "data-component": "bundle", "data-until": "campaigns" },
      rect(372, 162, 120, 38, "ori-box", 8),
      text("filename", 394, 188, "aw.yml"),
      rect(512, 162, 304, 38, "ori-chip", 8),
      text("small", 528, 188, "+ Subagent optimizer, runs alone"),
      edge("M548 476H700", "ori-edge", "ori"),
      rect(72, 450, 460, 52, "ori-box", 10),
      text("filename", 92, 484, "gh aw add githubnext/agentic-ops"),
      ...["Repo A", "Repo B", "Repo C"].map((name, i) => svg("g", {},
        rect(706 + i * 186, 450, 168, 52, "ori-box", 10), text("detail", 790 + i * 186, 484, name, "middle"))),
      text("small", 72, 540, "aw.yml lists all three workflows. Each repository runs its copy on its own."));
    const consequence = text("consequence", 0, 62, "");
    // From July on, the campaign core is drawn once and never dims, moves or changes shape; layers only add around it.
    const core = svg("g", { class: "layer core", "data-component": "campaigns" },
      rect(44, 146, 792, 294, "core-frame", 14),
      text("label", 68, 184, "CAMPAIGN · CONTROL REPO"),
      rect(372, 162, 120, 38, "file", 8),
      svg("path", { class: "file-icon", d: fileIcon, transform: "translate(384 171) scale(1.25)" }),
      text("filename", 414, 188, "aw.yml"),
      rect(504, 162, 170, 38, "file", 8),
      svg("path", { class: "file-icon", d: fileIcon, transform: "translate(516 171) scale(1.25)" }),
      text("filename", 546, 188, "control.md"),
      text("small", 688, 188, "shared control"),
      rect(72, 248, 280, 172, "core-box", 12),
      text("node-title", 92, 300, "Orchestrator"),
      text("node-title", 92, 330, "run"),
      text("detail", 92, 372, "Selects targets"),
      text("small", 92, 402, "aw.yml includes it"),
      rect(524, 228, 280, 172, "core-box", 12),
      rect(512, 238, 280, 172, "core-box", 12),
      rect(500, 248, 280, 172, "core-box", 12),
      text("node-title", 520, 300, "Worker runs"),
      text("detail", 520, 340, "In Optimization:"),
      text("detail", 520, 368, "Auditor, Optimizer"),
      text("small", 520, 400, "one target each"),
      edge("M354 334H494", "edge", "run"),
      text("detail", 424, 320, "dispatches", "middle"),
      text("small", 424, 362, "1 run / target", "middle"),
      edge("M808 352H1024", "edge", "run"),
      text("detail", 946, 312, "declared", "middle"),
      text("detail", 946, 338, "safe outputs", "middle"),
      rect(1030, 272, 230, 160, "core-box", 12),
      text("node-title", 1050, 322, "Target"),
      text("node-title", 1050, 352, "repositories"),
      text("small", 1050, 400, "receive outputs only"));
    const map = svg("svg", { class: "ca-map", viewBox: "0 0 1260 680", role: "img" },
      svg("defs", {}, ...[["run", "#f0f6fc"], ["opt", "#d29922"], ["ori", "#d2a8ff"]].map(([id, fill]) =>
        svg("marker", { id: `ca-${id}`, viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 5, markerHeight: 5, orient: "auto" },
          svg("path", { d: "M0 0L10 5L0 10z", fill })))),
      selected, consequence, origin, bundle, core,
      layer("visibility", "opt",
        rect(0, 568, 1260, 112, "opt-frame", 14),
        text("label", 22, 612, "OPTIONAL"),
        text("small", 22, 644, "no added authority"),
        edge("M426 442V586", "opt-edge", "opt"),
        rect(286, 592, 280, 76, "opt-card", 10),
        text("detail", 304, 624, "Dashboard Language"),
        text("small", 304, 652, "reads run evidence")),
      layer("admission", "gov",
        rect(20, 90, 840, 462, "gov-frame", 20),
        text("label", 44, 124, "GOVERNANCE · CHECKS EACH RUN, EACH ROLE"),
        chip(72, 456, 280, "Admitted before agent", 36),
        chip(500, 456, 280, "Revalidated before agent", 36)),
      layer("authority", "gov",
        chip(72, 502, 280, "Envelope: only narrows", 10),
        chip(500, 502, 280, "Narrower: one target", 10)),
      layer("hosting", "opt",
        edge("M810 598V556", "opt-edge", "opt"),
        text("small", 1000, 626, "Hosted starts face"),
        text("small", 1000, 652, "the same admission"),
        rect(640, 600, 340, 68, "opt-card", 10),
        text("detail", 658, 630, "Azure offline bundle"),
        text("small", 658, 656, "reviewed before deploying")));
    const describe = (index) => {
      const has = (id) => events.findIndex((item) => item.component === id) <= index;
      if (!has("campaigns")) {
        const parts = ["Before CAO, in githubnext/agentic-ops: two weekday workflows on separate schedules. An Auditor records token usage and trends in shared snapshots; an Optimizer reads them, picks a heavy workflow and files an issue with proposed fixes for maintainers to review."];
        if (has("bundle")) parts.push("An aw.yml manifest lists three workflows: token audit, token optimizer and daily subagent optimizer. gh aw add installs the bundle into any repository, and each repository runs its copy on its own.");
        return parts.join(" ");
      }
      const parts = ["Campaign core, unchanged from July on: the campaign's aw.yml includes its orchestrator workflow, and workflows import shared control.md; an orchestrator run dispatches one separate worker run per target, in Optimization the AI Credit Auditor and Optimizer; declared safe outputs reach target repositories, which receive outputs only."];
      if (has("admission")) parts.push(`Governance surrounds the core and checks each role's run independently: orchestrator and worker are each admitted before their agent${has("authority") ? "; each has an authority envelope that can only narrow, the worker's narrowed to one target" : ""}.`);
      if (has("visibility")) parts.push("Optional, outside: Dashboard Language reads run evidence and adds no authority.");
      if (has("hosting")) parts.push("Optional: an Azure offline bundle is reviewed before deploying; hosted starts face the same admission.");
      return parts.join(" ");
    };
    let currentIndex = -1, currentSynth = false;
    // The history's final end stop, after the last milestone, is the synthesis: same layers, governance emphasized.
    const synthesis = "Governance checks each run; authority can only narrow.";
    const showArch = (date, synth) => {
      const index = Math.max(0, dates.findLastIndex((day) => day <= date));
      if (index === currentIndex && synth === currentSynth) return;
      currentIndex = index;
      currentSynth = synth;
      const event = events[index];
      map.dataset.milestone = synth ? "synthesis" : event.date;
      map.classList.toggle("synth", synth);
      rail.classList.toggle("synth", synth);
      selected.textContent = synth ? `SYNTHESIS / AFTER ${events.length} MILESTONES`
        : `SELECTED / ${dateLabel.format(dates[index]).toUpperCase()} / ${event.layer === "origin" ? "" : "+ "}${kinds[event.layer].label.split(",")[0].toUpperCase()}`;
      consequence.textContent = synth ? synthesis : event.consequence;
      for (const group of map.querySelectorAll("[data-component]")) {
        const introduced = events.findIndex((item) => item.component === group.dataset.component);
        const retired = group.dataset.until ? events.findIndex((item) => item.component === group.dataset.until) : Infinity;
        group.classList.toggle("new", !synth && introduced === index && index > 0);
        group.classList.toggle("pending", introduced > index || index >= retired);
      }
      map.setAttribute("aria-label", synth
        ? `Synthesis after ${events.length} milestones: ${synthesis} Optional layers add no authority. ${describe(index)}`
        : `Selected ${event.date}: ${event.consequence} ${describe(index)}`);
      evNodes.forEach((node, i) => {
        const cur = !synth && i === index;
        node.classList.toggle("cur", cur);
        if (cur) node.setAttribute("aria-current", "step");
        else node.removeAttribute("aria-current");
      });
      // The synthesis summarizes all seven milestones, so no single milestone source is shown.
      evidence.hidden = synth;
      evidence.href = event.url;
      evidence.textContent = `Source: ${event.title}`;
    };
    // aw.history owns the playhead for navigation and autoplay; the rail is ordinal, not time-scaled.
    const label = events.map((event) => `${dateLabel.format(dayOf(event.date))}, ${kinds[event.layer].label}: ${event.title}`).join("; ");
    const pitch = 96, gap = 240;
    const railY = (i) => 92 + i * pitch;
    const fill = h("i", { class: "cr-fill", "aria-hidden": "true" });
    const head = h("i", { class: "cr-head", "aria-hidden": "true" });
    const evNodes = events.map((event, i) => h("li", { class: `cr-ev ${event.layer}`, style: `top:${railY(i) - 42}px` },
      h("i", { class: "cr-dot", "aria-hidden": "true" }),
      h("div", { class: "cr-card" }, h("time", { datetime: event.date }, dateLabel.format(dayOf(event.date))), h("b", {}, event.title))));
    const rail = h("div", { class: "cao-rail", role: "group", "aria-label": `Milestones in order: ${label}` },
      h("p", { class: "cr-note" }, "HISTORY, NOT EXECUTION"),
      h("i", { class: "cr-axis", "aria-hidden": "true" }), fill, h("ol", { class: "cr-list" }, ...evNodes), head);
    let history;
    const showRail = () => {
      const y = railY(currentIndex);
      head.style.top = `${(y - 11).toFixed(1)}px`;
      fill.style.height = `${Math.max(0, y - railY(0)).toFixed(1)}px`;
      evNodes.forEach((node, i) => node.classList.toggle("on", y >= railY(i) - 1));
    };
    history = aw.history({
      events, start: 147, minGap: gap, maxGap: gap, lead: 1, speed: 400, label,
      onProgress(progress, date) { showArch(date, progress >= 1); showRail(); },
    });
    const legend = h("ul", { class: "cao-legend", "aria-label": "Diagram layers" },
      ...Object.entries(kinds).map(([kind, { label }]) => h("li", { class: kind }, h("i", { "aria-hidden": "true" }), label)));
    const controls = h("div", { class: "cao-controls", role: "group", "aria-label": "Timeline controls" },
      h("button", { type: "button", onclick: () => deck().step(-1) }, "Back"),
      h("button", { type: "button", onclick: () => history.play(), title: "Play or pause (A)" }, "Play / pause"),
      h("button", { type: "button", onclick: () => deck().step(1) }, "Next"));
    return {
      id: "evolution",
      group: "intro",
      notes: "Origin: CAO started as githubnext/agentic-ops, about reusing agentic workflows across an organization. Two weekday workflows, a token-usage Auditor and an Optimizer that proposes fixes as issues, are described in the May 7 GitHub blog post Improving token efficiency in GitHub Agentic Workflows; they ran in gh-aw and gh-aw-firewall. They run on separate schedules; the optimizer reads the audit's snapshots, it is not triggered by it. The May 16 aw.yml manifest was the key: it packages more than one workflow, three at first, into a bundle that gh aw add installs anywhere; the third, a daily subagent optimizer, keeps its own schedule and cache and does not read the audit snapshots, but installing is not rollout: each repository runs its copy on its own.\nWhat: The rail is public commit history, not execution stages. From July 16, CAO packages Optimization as a campaign: its aw.yml includes the orchestrator, optimization.md, which dispatches separate AI Credit Auditor and Optimizer worker runs, one per target, under a central rollout mode; declared safe outputs reach target repositories. Other campaigns have other workers. That core never moves or dims; each later milestone adds one labelled layer around it.\nWhy: Blue governance checks each role's run independently, not as a stop on the dispatch edge. Admission runs before each agent; the worker revalidates its one target. Authority envelopes can only narrow, and admission also restricts output destinations, including a review repository when policy requires it. Targets receive outputs, not running control workflows. Amber layers sit outside: Dashboard Language reads evidence; hosted extras can start operations but cannot bypass admission or widen authority.\nSynthesis: the last step, after Dec 6, adds no milestone. It keeps every layer, emphasizes governance and dims the optional layers: governance checks each run and authority can only narrow, as of the latest milestone, not at every earlier one.\nWhen: Dates are UTC commit dates, not release dates. The May 16 manifest commit was merged into main on May 20; CAO milestones are first-parent main commits. Dashboard Language is not the first dashboard. December's Azure milestone generates an offline bundle reviewed before a separate operator-run deployment; it is not the first hosting or a deployed service, and hosted UI and starts are undated context.",
      el: h("section", { class: "slide cao-history" },
        h("header", {},
          h("div", { class: "cao-top" }, h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"), legend),
          h("h1", {}, "From a reusable bundle to a governed control plane")),
        rail, map,
        h("footer", { class: "cao-foot" },
          h("p", {}, "Shows 5 of 10 CAO milestones · UTC commit dates, not releases"),
          evidence,
          h("a", { href: "https://blog.github.com/ai-and-ml/github-copilot/improving-token-efficiency-in-github-agentic-workflows/" }, "Token-efficiency blog"),
          h("a", { href: source }, `Commit history through ${end}`)),
        controls),
      enter: (dir) => history.reset(dir),
      tick: (time) => history.tick(time),
      still: () => history.reset(-1),
      onNext: () => history.next(),
      onPrev: () => history.prev(),
      onKey: (event) => history.key(event),
      steps: () => history.steps(),
    };
  },
});
