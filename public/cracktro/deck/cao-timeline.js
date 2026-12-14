// Frozen slide (intro band): change it only on an explicit request naming cao-timeline.
window.CracktroDeck.slide({
  id: "cao-timeline",
  css: `
    .cao-history { --cao-gutter: 120px; --cao-top: 238px; color: #f0f6fc; }
    .cao-history header { position: absolute; top: 48px; inset-inline: var(--cao-gutter); }
    .cao-top { display: flex; justify-content: space-between; align-items: center; gap: 40px; }
    .cao-kicker { color: #5fed83; font: 650 20px/1.2 var(--mono); letter-spacing: .16em; text-transform: uppercase; }
    .cao-legend { display: flex; gap: 22px; margin: 0; padding: 0; list-style: none; font: 550 18px/1.2 var(--sans); color: #c9d1d9; }
    .cao-legend li { display: flex; align-items: center; gap: 8px; }
    .cao-legend i { width: 14px; height: 14px; border-radius: 3px; background: var(--k); }
    .cao-legend .core i { transform: rotate(45deg); }
    .cao-history h1 { margin: 14px 0 10px; font: 750 62px/1 var(--display); letter-spacing: -.03em; }
    .cao-history header p { margin: 0; font: 450 24px/1.25 var(--sans); color: #c9d1d9; }
    .cao-history header p b { color: #5fed83; font-weight: 650; }
    .ca-map { position: absolute; top: var(--cao-top); right: var(--cao-gutter); width: 1260px; height: 680px; font-family: var(--sans); }
    .ca-map .panel { fill: #0d1117ed; stroke: #484f58; stroke-width: 1.5; }
    .ca-map .core-bound { stroke: #3fb95088; }
    .ca-map .optional-bound { stroke-dasharray: 7 6; }
    .ca-map .label { font: 600 17px/1 var(--mono); letter-spacing: .04em; fill: #c9d1d9; }
    .ca-map .comparison .label { fill: #7ee787; }
    .ca-map .now-envelope { fill: #3fb95018; stroke: #3fb950; stroke-width: 2; }
    .ca-map .mini { font: 600 19px/1 var(--sans); fill: #f0f6fc; }
    .ca-map .detail { font: 450 19px/1 var(--sans); fill: #c9d1d9; }
    .ca-map .node-title { font: 650 23px/1 var(--sans); fill: #f0f6fc; }
    .ca-map .small { font: 450 17px/1 var(--sans); fill: #c9d1d9; }
    .ca-map .file { fill: #161b22; stroke: #7ee787; }
    .ca-map .filename { font: 600 18px/1 var(--mono); fill: #f0f6fc; }
    .ca-map .edge { fill: none; stroke: #7ee787; stroke-width: 2; }
    .ca-map .read { stroke: #8b949e; stroke-dasharray: 6 5; }
    .ca-map .change rect { transition: stroke .18s, fill .18s; }
    .ca-map .change, .ca-map .context { opacity: .72; }
    .ca-map .change.changed { opacity: 1; }
    .ca-map .change.changed > rect { stroke: #7ee787; stroke-width: 3; fill: #16271c; }
    .ca-map .change.pending { opacity: .48; }
    .ca-map .change.pending rect { stroke-dasharray: 5 5; }
    .ca-map .consequence { font: 650 27px/1 var(--sans); fill: #7ee787; }
    .cao-rail { position: absolute; top: var(--cao-top); left: var(--cao-gutter); width: 360px; height: 680px; --c: #3fb950; }
    .cr-note { position: absolute; top: 0; left: 48px; margin: 0; font: 550 16px/1.5 var(--mono); color: #8b949e; }
    .cr-axis, .cr-fill { position: absolute; left: 17px; top: 92px; width: 4px; border-radius: 2px; }
    .cr-axis { height: 530px; background: #f0f6fc24; }
    .cr-fill { height: 0; background: #3fb950; }
    .cr-head { position: absolute; left: 8px; top: 81px; width: 22px; height: 22px; border-radius: 50%; background: #f0f6fc;
      box-shadow: 0 0 0 6px #2da44e59; z-index: 1; }
    .cr-list { margin: 0; padding: 0; list-style: none; }
    .cr-ev { position: absolute; left: 0; right: 0; height: 96px; }
    .cr-dot { position: absolute; left: 10px; top: 39px; width: 18px; height: 18px; box-sizing: border-box; border-radius: 50%;
      background: #0d1117; border: 3px solid #f0f6fc4d; }
    .cr-ev.core .cr-dot { border-radius: 3px; transform: rotate(45deg); }
    .cr-ev.on .cr-dot { border-color: var(--c); background: var(--c); }
    .cr-card { position: absolute; left: 48px; right: 0; top: 0; bottom: 0; box-sizing: border-box; display: flex; flex-direction: column;
      justify-content: center; gap: 6px; padding: 10px 16px; border-radius: 12px; background: #161b22f0; opacity: .62;
      border: 1px solid #484f58; border-left: 4px solid var(--c); }
    .cr-ev.on .cr-card { opacity: .86; }
    .cr-ev.cur .cr-card { opacity: 1; border-color: #f0f6fc; }
    .cr-card time { font: 600 16px/1 var(--mono); color: #c9d1d9; }
    .cr-card b { font: 700 22px/1.2 var(--sans); color: #f0f6fc; }
    .cao-foot { position: absolute; left: var(--cao-gutter); right: 760px; bottom: 56px; display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px 28px;
      padding-top: 14px; border-top: 1px solid #8b949e55; }
    .cao-foot p { flex-basis: 100%; margin: 0; font: 500 17px/1.3 var(--mono); color: #8b949e; }
    .cao-history a, .cao-controls button { color: #7ee787; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-foot a { font: 550 20px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { position: absolute; right: var(--cao-gutter); bottom: 56px; display: flex; gap: 12px; align-items: center; }
    .cao-controls button { background: #101c16; border: 1px solid #4d805a; border-radius: 8px;
      padding: 9px 16px; font: 650 20px/1.2 var(--sans); cursor: pointer; }
    @media (prefers-reduced-motion: reduce) { .ca-map .change rect { transition: none; } }
    :root[data-motion="reduced"] .ca-map .change rect { transition: none; }
  `,
  build: ({ h }) => {
    const { aw, deck } = window.CracktroDeck;
    const { events: milestones, end, source } = window.CaoCracktroHistory;
    const kinds = {
      core: { label: "Core evolution", color: "#3fb950" },
      optional: { label: "Optional layers", color: "#8b949e" },
    };
    const changes = [
      ["2026-07-16", "campaigns", "Working campaigns, already on native gh aw."],
      ["2026-09-01", "visibility", "Declarative views make run evidence readable."],
      ["2026-09-02", "admission", "Each run must be admitted before its agent starts."],
      ["2026-10-21", "authority", "Every role gets bounds that can only narrow."],
      ["2026-12-06", "hosting", "Even hosted starts cannot bypass run authority."],
    ];
    const events = changes.map(([date, component, consequence]) => {
      const event = milestones.find((item) => item.date === date);
      const kind = event.kind === "core" ? "core" : "optional";
      return { ...event, component, consequence, kind, color: kinds[kind].color };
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
    const rect = (x, y, width, height, cls = "panel") =>
      svg("rect", { class: cls, x, y, width, height, rx: 10 });
    const edge = (d, read = false) =>
      svg("path", { class: `edge${read ? " read" : ""}`, d, "marker-end": `url(#ca-${read ? "read" : "run"})` });
    const change = (id, ...children) =>
      svg("g", { class: "change", "data-component": id }, ...children);
    const comparison = (x, title, caption, now = false) => svg("g", { class: "comparison", transform: `translate(${x} 0)` },
      rect(0, 0, 615, 146),
      text("label", 22, 30, title),
      ...(now ? [rect(14, 43, 372, 54, "now-envelope")] : []),
      ...[["Orchestrator", 22, 169], ["Workers", 244, 134], ["Targets", 453, 140]].map(([label, left, width]) =>
        svg("g", {}, rect(left, 50, width, 40), text("mini", left + width / 2, 77, label, "middle"))),
      edge("M193 70H240"), edge("M380 70H449"),
      text("small", 22, 123, caption));
    const admissionLabel = text("detail", 42, 323, "");
    const authorityLabel = text("detail", 440, 323, "");
    const workerCheck = text("small", 497, 480, "");
    const selected = text("label", 0, 184, "");
    const consequence = text("consequence", 0, 222, "");
    const future = text("small", 1260, 184, "", "end");
    const map = svg("svg", { class: "ca-map", viewBox: "0 0 1260 680", role: "img" },
      svg("defs", {}, ...[["run", "#7ee787"], ["read", "#8b949e"]].map(([id, fill]) =>
        svg("marker", { id: `ca-${id}`, viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 6, markerHeight: 6, orient: "auto" },
          svg("path", { d: "M0 0L10 5L0 10z", fill })))),
      comparison(0, "AT CREATION / JUL 16", "Native gh aw + imported control.md."),
      comparison(645, "NOW / SAME CAMPAIGN TOPOLOGY", "Added: admission + narrow-only authority.", true),
      selected, future, consequence,
      rect(0, 245, 843, 295, "panel core-bound"),
      text("label", 22, 276, "CONTROL REPOSITORY"),
      text("small", 464, 276, "imports"),
      rect(541, 253, 166, 32, "file"),
      text("filename", 557, 276, "control.md"),
      change("admission", rect(24, 300, 374, 42), admissionLabel),
      change("authority", rect(422, 300, 397, 42), authorityLabel),
      text("small", 24, 365, "Role-independent run controls"),
      change("campaigns",
        rect(24, 388, 291, 115),
        text("node-title", 42, 421, "Orchestrator workflow"),
        text("detail", 42, 464, "Selects within its envelope")),
      edge("M317 444H474"),
      text("detail", 396, 421, "dispatches", "middle"),
      text("small", 396, 474, "separate run / target", "middle"),
      svg("g", { class: "context" },
        rect(478, 388, 341, 115),
        text("node-title", 497, 421, "Worker workflows"),
        text("detail", 497, 454, "One admitted target per run"),
        workerCheck),
      edge("M821 444H1006"),
      text("detail", 914, 421, "safe outputs", "middle"),
      svg("g", { class: "context" },
        rect(1010, 388, 250, 115),
        text("node-title", 1028, 421, "Target repositories"),
        text("detail", 1028, 464, "Declared outputs only")),
      text("small", 1260, 558, "Campaign pattern / same authority for other patterns", "end"),
      rect(0, 589, 1260, 91, "panel optional-bound"),
      text("label", 22, 622, "OPTIONAL"),
      text("small", 22, 650, "No added authority"),
      edge("M240 542V586", true),
      text("small", 258, 573, "run / output evidence"),
      change("visibility", rect(178, 604, 396, 54),
        text("detail", 196, 628, "Dashboard Language"),
        text("small", 196, 650, "Reads evidence")),
      text("small", 600, 637, "Hosted starts: same admission"),
      change("hosting", rect(866, 604, 370, 54),
        text("detail", 884, 637, "Azure offline bundle")));
    let currentIndex = -1;
    const showArch = (date) => {
      const index = Math.max(0, dates.findLastIndex((day) => day <= date));
      if (index === currentIndex) return;
      currentIndex = index;
      const event = events[index];
      map.dataset.milestone = event.date;
      selected.textContent = `RUN FLOW / ${dateLabel.format(dates[index]).toUpperCase()}`;
      consequence.textContent = event.consequence;
      future.textContent = index < 4 ? "Dashed cards: added later" : "";
      for (const group of map.querySelectorAll("[data-component]")) {
        const introduced = events.findIndex((item) => item.component === group.dataset.component);
        group.classList.toggle("changed", introduced === index);
        group.classList.toggle("pending", introduced > index);
      }
      admissionLabel.textContent = index >= 2 ? "Admission before agents start" : "Admission: added later";
      authorityLabel.textContent = index >= 3 ? "Authority: can only narrow" : "Narrow-only authority: added later";
      workerCheck.textContent = index >= 2 ? "Revalidates its envelope" : "Independent gh aw workflow runs";
      map.setAttribute("aria-label", `Persistent comparison: campaigns ran on native gh aw with imported control.md at creation; now each run has deterministic admission and narrow-only authority. Selected ${event.date}: ${event.consequence} Orchestrator workflows dispatch separate single-target worker workflows; declared safe outputs reach target repositories. Governance applies to each run, not as a component in the execution path. Optional layers cannot widen authority.`);
      evNodes.forEach((node, i) => {
        node.classList.toggle("cur", i === index);
        if (i === index) node.setAttribute("aria-current", "step");
        else node.removeAttribute("aria-current");
      });
      evidence.href = event.url;
      evidence.textContent = `Source: ${event.title}`;
    };
    // aw.history owns the playhead for navigation and autoplay; the rail is ordinal, not time-scaled.
    const label = events.map((event) => `${dateLabel.format(dayOf(event.date))}, ${kinds[event.kind].label}: ${event.title}`).join("; ");
    const pitch = 120, gap = 240;
    const railY = (i) => 92 + i * pitch;
    const fill = h("i", { class: "cr-fill", "aria-hidden": "true" });
    const head = h("i", { class: "cr-head", "aria-hidden": "true" });
    const evNodes = events.map((event, i) => h("li", { class: `cr-ev ${event.kind}`, style: `top:${railY(i) - 48}px;--c:${event.color}` },
      h("i", { class: "cr-dot", "aria-hidden": "true" }),
      h("div", { class: "cr-card" }, h("time", { datetime: event.date }, dateLabel.format(dayOf(event.date))), h("b", {}, event.title))));
    const rail = h("div", { class: "cao-rail", role: "group", "aria-label": `Milestones in order: ${label}` },
      h("p", { class: "cr-note" }, "HISTORY / NOT EXECUTION", h("br"), "Order, not elapsed time"),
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
      onProgress(_progress, date) { showArch(date); showRail(); },
    });
    const legend = h("ul", { class: "cao-legend", "aria-label": "Milestone categories" },
      ...Object.entries(kinds).map(([kind, { label, color }]) =>
        h("li", { class: kind, style: `--k:${color}` }, h("i", { "aria-hidden": "true" }), label)));
    const controls = h("div", { class: "cao-controls", role: "group", "aria-label": "Timeline controls" },
      h("button", { type: "button", onclick: () => deck().step(-1) }, "Back"),
      h("button", { type: "button", onclick: () => history.play(), title: "Play or pause (A)" }, "Play / pause"),
      h("button", { type: "button", onclick: () => deck().step(1) }, "Next"));
    return {
      id: "cao-timeline",
      group: "intro",
      notes: "What: The rail is public commit history, not execution stages. The persistent comparison keeps the origin visible: native gh aw campaigns already imported control.md. Green outlines around both roles distinguish today's run controls. The larger diagram selects one milestone; dashed cards mark that specific capability, not the first existence of dashboards or hosting.\nWhy: Admission and narrow-only authority govern orchestrator and worker runs independently, not as execution components. Orchestrators select within their envelope and dispatch separate workflows; each worker revalidates one target. Declared outputs go only to admitted destinations, including a review repository when policy requires it. Dashboards read run and output evidence; hosted extras can start operations but cannot bypass admission or widen authority.\nWhen: Explain governance without changing the campaign handoff. Other patterns use the same role-independent kernel. Dates are first-parent main commit dates in UTC, not availability phases. Dashboard Language is not the first dashboard, and December's Azure bundle is not the first hosting or a deployed service; hosted UI and starts are undated context.",
      el: h("section", { class: "slide cao-history" },
        h("header", {},
          h("div", { class: "cao-top" }, h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"), legend),
          h("h1", {}, "From campaign MVP to governed control plane"),
          h("p", {}, "Native gh aw from day one. Later: ", h("b", {}, "admission + narrow-only authority."))),
        rail, map,
        h("footer", { class: "cao-foot" },
          h("p", {}, "5 of 10 milestones · first-parent commits on main · UTC commit dates, not run dates"),
          evidence,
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
