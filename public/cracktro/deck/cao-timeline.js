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
    .cao-history .hs { position: absolute; top: 210px; left: 0; --c: #2da44e; }
    .cao-history .hs-card { width: 355px; }
    .cao-history .hs-card.big { width: 410px; padding-block: 14px; }
    .cao-history .hs-card.big b { font-size: 32px; }
    .cao-history .hs-txt em { display: flex; align-items: center; gap: 8px; font: 650 15px/1.1 var(--mono); font-style: normal;
      letter-spacing: .1em; text-transform: uppercase; color: light-dark(#e6edf3, #e6edf3); }
    .cao-history .hs-txt em::before { content: ""; width: 11px; height: 11px; border-radius: 2px; background: var(--c); }
    .cao-history .hs-card.big em::before { transform: rotate(45deg); }
    .cao-history .hs-date { top: 36px; left: auto; right: 40px; -webkit-text-stroke-color: #3fb95040; }
    .cao-arch { position: absolute; top: 215px; left: 1250px; right: 110px; height: 680px; display: flex; flex-direction: column; gap: 10px;
      font-family: var(--sans); color: #e6edf3; }
    .ca-cap { display: flex; justify-content: space-between; align-items: baseline; font: 650 16px/1.2 var(--mono);
      letter-spacing: .12em; text-transform: uppercase; color: #8b949e; }
    .ca-cap b { color: #f0f6fc; font-weight: 650; letter-spacing: .04em; }
    .ca-layer { border: 1px solid color-mix(in srgb, var(--k) 45%, transparent); border-radius: 10px; padding: 8px 10px 10px;
      background: color-mix(in srgb, var(--k) 7%, transparent); }
    .ca-layer > span { display: block; margin-bottom: 7px; font: 650 13px/1.1 var(--mono); letter-spacing: .1em; text-transform: uppercase;
      color: light-dark(#c9d1d9, #c9d1d9); }
    .ca-row { display: flex; gap: 8px; }
    .ca-row > * { flex: 1; }
    .ca-el { position: relative; border-radius: 7px; border: 1.5px dashed #8b949e55; background: transparent; padding: 7px 10px;
      transition: background .5s, border-color .5s, box-shadow .8s, transform .5s; }
    .ca-el > * { opacity: 0; transition: opacity .5s; }
    .ca-el.on { border-style: solid; border-color: var(--k); background: color-mix(in srgb, var(--k) 20%, #0d1117); }
    .ca-el.on > * { opacity: 1; }
    .ca-el.new { box-shadow: 0 0 0 4px color-mix(in srgb, var(--k) 40%, transparent), 0 0 28px color-mix(in srgb, var(--k) 55%, transparent); transform: scale(1.02); }
    .ca-el b { display: block; font: 650 18px/1.2 var(--sans); color: #f0f6fc; }
    .ca-el small { display: block; margin-top: 2px; font: 450 14.5px/1.25 var(--sans); color: #c9d1d9; }
    .ca-el time { position: absolute; top: 7px; right: 9px; font: 600 12px/1 var(--mono); color: #8b949e; }
    .ca-down { height: 14px; margin: -3px auto; width: 2px; background: #3fb950; opacity: .25; transition: opacity .5s; position: relative; }
    .ca-down::after { content: ""; position: absolute; left: -5px; bottom: -2px; border: 6px solid transparent; border-top-color: #3fb950; border-bottom: 0; }
    .ca-down.on { opacity: 1; }
    .ca-core { border-width: 2px; display: flex; flex-direction: column; gap: 6px; }
    .ca-fleet .ca-flow { display: flex; align-items: center; gap: 10px; margin-top: 6px; }
    .ca-fleet .ca-orc, .ca-fleet .ca-wk i { border-radius: 6px; border: 1.5px solid #3fb950; background: #0d1117; font: 600 13px/1 var(--mono); color: #aff5b4; }
    .ca-fleet .ca-orc { padding: 6px 8px; }
    .ca-fleet .ca-wk { display: flex; gap: 6px; flex: 1; position: relative; }
    .ca-fleet .ca-wk i { flex: 1; padding: 6px 0; text-align: center; font-style: normal; }
    .ca-fleet .ca-arrow { color: #3fb950; font: 700 18px/1 var(--mono); }
    .ca-fleet.on .ca-wk i { animation: ca-dispatch .9s ease-out both; }
    .ca-fleet.on .ca-wk i:nth-child(2) { animation-delay: .15s; }
    .ca-fleet.on .ca-wk i:nth-child(3) { animation-delay: .3s; }
    @keyframes ca-dispatch { from { opacity: 0; transform: translateX(-26px); } to { opacity: 1; transform: none; } }
    .ca-note { font: 500 13.5px/1.25 var(--mono); color: #8b949e; text-align: center; }
    @media (prefers-reduced-motion: reduce) { .ca-el.new { transform: none; } }
    .cao-history .hs-fill { background: linear-gradient(90deg, #2da44e30, #2da44e); }
    .cao-history .hs-head { box-shadow: 0 0 0 6px #2da44e59; }
    .cao-foot { position: absolute; left: 110px; right: 700px; bottom: 105px;
      display: grid; grid-template-columns: auto 1fr; align-items: end; gap: 56px;
      padding-top: 27px; border-top: 1px solid #8b949e66; }
    .cao-foot .ac { position: static; }
    .cao-foot .ac-cap { margin-bottom: 0; }
    .cao-foot p { margin: 0; font: 500 20px/1.35 var(--mono); color: #c9d1d9; }
    .cao-history a, .cao-controls button { color: #7ee787; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-links { display: grid; gap: 9px; }
    .cao-links a { width: fit-content; font: 550 23px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { position: absolute; right: 110px; bottom: 105px; display: flex; gap: 12px; align-items: center; }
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
    const summary = h("p", {}, "UTC commit dates, not run dates · compressed spacing");
    // Architecture panel: each part appears when the playhead reaches the milestone that introduced it.
    const dayOf = (iso) => Date.parse(`${iso}T00:00:00Z`);
    const short = new Intl.DateTimeFormat("en", { month: "short", day: "numeric", timeZone: "UTC" });
    const parts = [];
    const part = (kind, date, cls, ...children) => {
      const el = h("div", { class: `ca-el ${cls}`, style: `--k:${kinds[kind].color}` },
        h("time", { datetime: date }, short.format(dayOf(date))), ...children);
      parts.push({ el, day: dayOf(date) });
      return el;
    };
    const arrows = [];
    const down = (date) => {
      const el = h("i", { class: "ca-down", "aria-hidden": "true" });
      arrows.push({ el, day: dayOf(date) });
      return el;
    };
    const asOf = h("b", {});
    const layer = (kind, label, cls, ...children) =>
      h("div", { class: `ca-layer ${cls}`, style: `--k:${kinds[kind].color}` }, h("span", {}, label), ...children);
    const arch = h("aside", { class: "cao-arch", "aria-label": "CAO architecture at the current timeline date" },
      h("div", { class: "ca-cap" }, h("span", {}, "System as of"), asOf),
      layer("hosting", "Hosting · optional", "ca-host", h("div", { class: "ca-row" },
        part("hosting", "2026-11-11", "", h("b", {}, "Ops server"), h("small", {}, "Pages stays synthetic")),
        part("hosting", "2026-12-06", "", h("b", {}, "Azure bundle"), h("small", {}, "Aspire, offline review")))),
      layer("visibility", "Visibility · optional · reads evidence, grants nothing", "ca-vis", h("div", { class: "ca-row" },
        part("visibility", "2026-09-01", "", h("b", {}, "Dashboards"), h("small", {}, "Dashboard Language")),
        part("visibility", "2026-10-27", "", h("b", {}, "Value"), h("small", {}, "on PostgreSQL")),
        part("visibility", "2026-11-05", "", h("b", {}, "Collection"), h("small", {}, "native Go")))),
      part("tooling", "2026-10-18", "ca-ops", h("b", {}, "gh cao CLI"), h("small", {}, "Operators install and review policy")),
      layer("core", "Control core · every run passes down", "ca-core",
        part("core", "2026-09-02", "", h("b", {}, "Admission gate"), h("small", {}, "Policy authorizes the run before the agent starts")),
        down("2026-09-02"),
        part("core", "2026-10-21", "", h("b", {}, "Authority can only narrow"), h("small", {}, "policy ∩ request ∩ ceilings ∩ credentials ∩ gh-aw")),
        down("2026-10-21"),
        part("core", "2026-07-16", "ca-fleet", h("b", {}, "Campaign fleets"),
          h("div", { class: "ca-flow" }, h("span", { class: "ca-orc" }, "orchestrator"), h("span", { class: "ca-arrow" }, "→"),
            h("span", { class: "ca-wk" }, h("i", {}, "worker"), h("i", {}, "worker"), h("i", {}, "worker"))),
          h("small", {}, "Dependabot · Optimization, preview first")),
        part("core", "2026-07-16", "", h("b", {}, "gh aw + control.md"), h("small", {}, "Native workflows, compiled limits, no extra runtime"))));
    let archDay = NaN;
    const showArch = (date) => {
      const day = Math.floor(date / 864e5) * 864e5;
      if (day === archDay) return;
      archDay = day;
      asOf.textContent = dateLabel.format(day);
      const latest = Math.max(...parts.filter((p) => p.day <= day).map((p) => p.day));
      for (const p of parts) {
        const on = p.day <= day;
        p.el.classList.toggle("on", on);
        p.el.classList.toggle("new", on && p.day === latest);
        p.el.setAttribute("aria-hidden", on ? "false" : "true");
      }
      for (const a of arrows) a.el.classList.toggle("on", a.day <= day);
    };
    let current;
    const history = aw.history({
      events,
      width: 1210,
      height: 590,
      axis: 285,
      stems: [42, 142],
      start: 280,
      minGap: 210,
      maxGap: 460,
      speed: 385,
      label: events.map((event) => `${dateLabel.format(Date.parse(`${event.date}T00:00:00Z`))}, ${kinds[event.kind].tag}: ${event.title}`).join("; "),
      onProgress(_, date) {
        activity.show(date);
        showArch(date);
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
      notes: "What: Ten public Git milestones, July to December 2026, in three phases. Before: the first commit ran Dependabot and Optimization campaigns on native gh aw workflows and the shared control.md import. Since: deterministic admission and the authority kernel turned control from prompt guidance into enforcement. Now: governed fleets, with visibility, hosting and operator tooling as optional surrounding layers. Large green cards mark the control core; colour is repeated in each card's text label. The panel on the right shows the system as of the playhead date: each part appears, dated, when its milestone is reached, so the audience sees the core grow from gh aw plus control.md upwards while visibility and hosting stay outside it.\nWhy: From day one, orchestrators used deterministic precompute to select enrolled repositories and dispatch workers, starting in preview, and gh-aw's compiled limits applied. On 2 September an admission job began gating every run: the agent starts only if policy authorizes it. On 21 October the authority kernel defined a run's authority as the intersection of reviewed policy, the dispatch request, worker ceilings, credential reach and gh-aw's compiled capabilities; any layer can narrow it, none can widen it. Dashboards and hosting observe and serve; they do not authorize.\nWhen: Use this to answer what actually limits an agent fleet today. The grid counts first-parent commits on main by UTC committer day through the snapshot; it does not count all work, measure impact, or imply general availability.",
      el: h("section", { class: "slide cao-history" },
        h("header", {},
          h("div", { class: "cao-top" }, h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"), legend),
          h("h1", {}, "From campaign MVP to governed control plane"),
          h("p", {}, "Campaigns ran on gh aw and control.md from day one; ", h("b", {}, "deterministic admission and narrowing authority"), " now govern them.")),
        history.el,
        arch,
        h("footer", { class: "cao-foot" },
          activity.el,
          h("div", { class: "cao-links" }, summary, evidence, h("a", { href: source }, `Commit history through ${end}`))),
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
