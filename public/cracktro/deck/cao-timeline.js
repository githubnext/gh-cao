// Frozen slide (intro band): change it only on an explicit request naming cao-timeline.
window.CracktroDeck.slide({
  id: "cao-timeline",
  css: `
    .cao-history { color: #f0f6fc; }
    .cao-history header { position: absolute; top: 56px; left: 110px; right: 110px; }
    .cao-top { display: flex; justify-content: space-between; align-items: center; gap: 40px; }
    .cao-kicker { color: #5fed83; font: 650 20px/1.2 var(--mono); letter-spacing: .16em; text-transform: uppercase; }
    .cao-legend { display: flex; gap: 22px; margin: 0; padding: 0; list-style: none; font: 550 18px/1.2 var(--sans); color: #c9d1d9; }
    .cao-legend li { display: flex; align-items: center; gap: 8px; }
    .cao-legend i { width: 14px; height: 14px; border-radius: 3px; background: var(--k); }
    .cao-legend .core i { width: 18px; height: 18px; transform: rotate(45deg); }
    .cao-legend .provenance i { background: none; border: 2px solid var(--k); }
    .cao-history h1 { margin: 14px 0 10px; font: 750 66px/1 var(--display); letter-spacing: -.03em; }
    .cao-history header p { margin: 0; font: 450 24px/1.25 var(--sans); color: #c9d1d9; }
    .cao-history header p b { color: #5fed83; font-weight: 650; }
    .cao-history .hs { position: absolute; top: 240px; left: 0; --c: #2da44e; }
    .cao-history .hs-card { width: 355px; }
    .cao-history .hs-card.big { width: 410px; }
    .cao-history .hs-card.big b { font-size: 32px; }
    .cao-history .hs-txt em { display: flex; align-items: center; gap: 8px; font: 650 15px/1.1 var(--mono); font-style: normal;
      letter-spacing: .1em; text-transform: uppercase; color: light-dark(#e6edf3, #e6edf3); }
    .cao-history .hs-txt em::before { content: ""; width: 11px; height: 11px; border-radius: 2px; background: var(--c); }
    .cao-history .hs-card.big em::before { transform: rotate(45deg); }
    .cao-history .hs-date { top: 6px; left: auto; right: 110px; -webkit-text-stroke-color: #3fb95040; }
    .cao-history .hs-fill { background: linear-gradient(90deg, #2da44e30, #2da44e); }
    .cao-history .hs-head { box-shadow: 0 0 0 6px #2da44e59; }
    .cao-foot { position: absolute; left: 110px; right: 110px; bottom: 105px;
      display: grid; grid-template-columns: auto 1fr auto; align-items: end; gap: 56px;
      padding-top: 27px; border-top: 1px solid #8b949e66; }
    .cao-foot .ac { position: static; }
    .cao-foot .ac-cap { margin-bottom: 0; }
    .cao-foot p { margin: 0; font: 500 20px/1.35 var(--mono); color: #c9d1d9; }
    .cao-history a, .cao-controls button { color: #7ee787; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-links { display: grid; gap: 9px; }
    .cao-links a { width: fit-content; font: 550 23px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { display: flex; gap: 12px; align-items: center; }
    .cao-controls button { background: #101c16; border: 1px solid #4d805a; border-radius: 8px;
      padding: 10px 17px; font: 650 21px/1.2 var(--sans); cursor: pointer; }
  `,
  build: ({ h }) => {
    const { aw, deck } = window.CracktroDeck;
    const { events: milestones, start, end, counts, source } = window.CaoCracktroHistory;
    const kinds = {
      core: { label: "Control core", tag: "Control core", color: "#3fb950" },
      visibility: { label: "Visibility", tag: "Optional · visibility", color: "#58a6ff" },
      hosting: { label: "Hosting", tag: "Optional · hosting", color: "#bc8cff" },
      tooling: { label: "Operator tooling", tag: "Operator tooling", color: "#d29922" },
      provenance: { label: "Snapshot", tag: "Snapshot · provenance", color: "#8b949e" },
    };
    const events = milestones.map((event) => ({ ...event, color: kinds[event.kind].color, big: event.kind === "core" }));
    const dateLabel = new Intl.DateTimeFormat("en", { dateStyle: "medium", timeZone: "UTC" });
    const dates = events.map(({ date }) => Date.parse(`${date}T00:00:00Z`));
    const activity = aw.activity({ start, counts, cell: 15, gap: 4, caption: "First-parent commits on main · UTC", unit: "commits" });
    const evidence = h("a", { class: "cao-milestone-source", href: events[0].url });
    const summary = h("p", {}, `${dateLabel.formatRange(dates[0], dates.at(-1))} · selected milestones`);
    let current;
    const history = aw.history({
      events,
      height: 560,
      axis: 255,
      stems: [42, 142],
      start: 280,
      minGap: 210,
      maxGap: 460,
      speed: 385,
      label: events.map((event) => `${dateLabel.format(Date.parse(`${event.date}T00:00:00Z`))}, ${kinds[event.kind].tag}: ${event.title}`).join("; "),
      onProgress(_, date) {
        activity.show(date);
        const event = events[dates.findLastIndex((day) => day <= date)];
        if (event !== current) {
          current = event;
          evidence.href = event.url;
          evidence.textContent = `Source: ${event.title}`;
        }
      },
    });
    // aw.history renders events in date order; tag each card with its category text so colour is never the only cue.
    history.el.querySelectorAll(".hs-ev").forEach((node, i) => {
      node.querySelector(".hs-txt b").before(h("em", {}, kinds[events[i].kind].tag));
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
      notes: "What: Ten public Git milestones from July to December 2026. The large green cards are the control core: the first campaign fleets, the pre-activation admission gate, and the authority kernel. Blue and purple cards are optional visibility and hosting layers, amber is operator tooling, and grey marks the history snapshot.\nWhy: CAO went from an empty repository to running agentic campaigns in its first commit, built only from native gh aw workflows and the shared control.md import: installable Dependabot and Optimization campaigns whose orchestrators used deterministic precompute to pick enrolled repositories and dispatch workers, starting in preview with review and live modes. gh-aw's compiled limits, such as the dispatch max, applied from the start and still do. What changed was deterministic enforcement around them. On 2 September a pre-activation admission job began gating each run: the agent job starts only when policy authorizes it. The 21 October authority kernel made a run's authority the intersection of reviewed policy, the dispatch request, worker ceilings, credential reach and gh-aw's compiled capabilities: any layer can narrow it, none can widen it. Dashboards and hosting observe and serve; they do not authorize.\nWhen: Use this when someone asks what actually limits an agent fleet. The grid counts first-parent commits on main by UTC committer day through the snapshot; it does not count all work, measure impact, or imply general availability.",
      el: h("section", { class: "slide cao-history" },
        h("header", {},
          h("div", { class: "cao-top" }, h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"), legend),
          h("h1", {}, "From working fleets to enforceable authority"),
          h("p", {}, "Working fleets gained ", h("b", {}, "deterministic policy and admission gates"), ". gh-aw limits remain; visibility and hosting are optional.")),
        history.el,
        h("footer", { class: "cao-foot" },
          activity.el,
          h("div", { class: "cao-links" }, summary, evidence, h("a", { href: source }, `Commit history through ${end}`)),
          controls)),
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
