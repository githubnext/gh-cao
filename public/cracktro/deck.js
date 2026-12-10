(() => {
  const { aw, create, deck } = window.CracktroDeck;
  const { events, start, end, counts, source } = window.CaoCracktroHistory;
  const dateLabel = new Intl.DateTimeFormat("en", { dateStyle: "medium", timeZone: "UTC" });
  const dates = events.map(({ date }) => Date.parse(`${date}T00:00:00Z`));
  const css = `
    .cao-history { color: #f0f6fc; }
    .cao-history header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .cao-kicker { color: #5fed83; font: 650 20px/1.2 var(--mono); letter-spacing: .16em; text-transform: uppercase; }
    .cao-history h1 { margin: 14px 0; font: 750 87px/.98 var(--display); letter-spacing: -.035em; }
    .cao-history p { margin: 0; font: 450 28px/1.25 var(--sans); color: #c9d1d9; }
    .cao-history .hs { position: absolute; top: 236px; left: 0; --c: #2da44e; }
    .cao-history .hs-card { width: 355px; }
    .cao-history .hs-date { top: 6px; left: auto; right: 110px; -webkit-text-stroke-color: #3fb95040; }
    .cao-history .hs-fill { background: linear-gradient(90deg, #2da44e30, var(--c)); }
    .cao-history .hs-head { box-shadow: 0 0 0 6px #2da44e59; }
    .cao-foot { position: absolute; left: 110px; right: 110px; bottom: 105px;
      display: grid; grid-template-columns: auto 1fr auto; align-items: end; gap: 56px;
      padding-top: 27px; border-top: 1px solid #8b949e66; }
    .cao-foot .ac { position: static; }
    .cao-foot .ac-cap { margin-bottom: 0; }
    .cao-foot p { font: 500 20px/1.35 var(--mono); }
    .cao-history a, .cao-controls button { color: #7ee787; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-links { display: grid; gap: 9px; }
    .cao-links a { width: fit-content; font: 550 23px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { display: flex; gap: 12px; align-items: center; }
    .cao-controls button { background: #101c16; border: 1px solid #4d805a; border-radius: 8px;
      padding: 10px 17px; font: 650 21px/1.2 var(--sans); cursor: pointer; }
  `;
  const theme = {
    base: [9, 14, 12],
    pal: ["#0a3d1f", "#0a2e1a", "#06331a", "#0b3a24"],
    grid: [140, 242, 166, 0.03, 0.075],
    accent: ["#5fed83", "#0fbf3e", "#bfffd1", "#08872b"],
    cell: 40,
    ang: 0,
    prog: [0],
  };

  create({
    width: 1920,
    height: 1080,
    css,
    themes: { intro: theme },
    type: {
      sans: '"Mona Sans", -apple-system, "Segoe UI", sans-serif',
      mono: '"Monaspace Neon", ui-monospace, Menlo, monospace',
      faces: [
        { family: "Mona Sans", src: 'url("fonts/MonaSansVF.woff2") format("woff2")', weight: "200 900", stretch: "100% 125%", display: "block" },
        { family: "Monaspace Neon", src: 'url("fonts/MonaspaceNeonVF.woff") format("woff")', weight: "200 800", display: "block" },
      ],
    },
    captions: window.CracktroCaptions,
    slides: ({ h }) => {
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
      const controls = h("div", { class: "cao-controls", role: "group", "aria-label": "Timeline controls" },
        h("button", { type: "button", onclick: () => deck().step(-1) }, "Back"),
        h("button", { type: "button", onclick: () => history.play(), title: "Play or pause (A)" }, "Play / pause"),
        h("button", { type: "button", onclick: () => deck().step(1) }, "Next"));

      return [
        {
          id: "cao-timeline",
          group: "intro",
          notes: "What: Selected CAO milestones, linked to public commits or tags.\nWhy: The project grew from reusable workflows into a governed control plane with an operator CLI and a separate operational data path.\nWhen: The adjacent grid counts only first-parent commits by UTC committer date at the pinned snapshot. It does not count all work, measure impact, or imply general availability.",
          el: h("section", { class: "slide cao-history" },
            h("header", {},
              h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"),
              h("h1", {}, "From bundles to a control plane"),
              h("p", {}, "How CAO learned where to act, what to observe, and how to operate at scale.")),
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
        },
      ];
    },
  });
})();
