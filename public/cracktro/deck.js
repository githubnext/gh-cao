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
  // ---------- theme: CAO skin (moodboard in .cracktro-work/theme.md) ----------
  // Hero hue: Primer blue #79c0ff, the docs site's primary and link colour. Canvas: blue-tinted near #0d1117.
  // Purple (#a371f7, the logo sparkle) is reserved for the agent band. Patterns echo the motifs: ruled
  // roster/ledger lines, check-up chart paper, and dots for measured results.
  const BLUE = ["#79c0ff", "#388bfd", "#cae8ff", "#1158c7"];
  const BLUE_INK = [121, 192, 255];
  const THEME = {
    title: { base: [6, 12, 26], pal: ["#071a3b", "#07142e", "#051229", "#0a1e40"], grid: [...BLUE_INK, 0.035, 0.08],
      pattern: "lines", cell: 40, ang: 0, drift: 0.6, accent: BLUE, music: "title", prog: [0] },
    // Frozen band: authored values kept exactly; skins may not recolour it.
    intro: {
      base: [9, 14, 12],
      pal: ["#0a3d1f", "#0a2e1a", "#06331a", "#0b3a24"],
      grid: [140, 242, 166, 0.03, 0.075],
      accent: ["#5fed83", "#0fbf3e", "#bfffd1", "#08872b"],
      cell: 40,
      ang: 0,
      prog: [0],
      fixed: ["base", "pal", "grid", "accent", "cell", "ang"],
    },
    product: { base: [8, 13, 23], pal: ["#071733", "#071226", "#051125", "#091a39"], grid: [...BLUE_INK, 0.03, 0.065],
      pattern: "grid", cell: 32, ang: 0, accent: BLUE, music: "product", prog: [0, 2, 5, 7, 3] },
    inspiration: { base: [17, 14, 8], pal: ["#1e170b", "#181207", "#21190a", "#141007"], grid: [227, 179, 65, 0, 0],
      pattern: "none", cell: 40, ang: 0, glow: 0.9, drift: 0.4, accent: ["#e3b341", "#d29922", "#f8e3a1", "#9e6a03"], music: "inspiration", prog: [0] },
    selfcare: { base: [13, 10, 25], pal: ["#190f35", "#140c2e", "#170c33", "#1e123d"], grid: [210, 168, 255, 0.03, 0.075],
      pattern: "lines", cell: 24, ang: 0, accent: ["#d2a8ff", "#a371f7", "#eddeff", "#6e40c9"], music: "selfcare", prog: [0, 2, 3, 5, 7, 5] },
    dashboard: { base: [6, 14, 24], pal: ["#07192e", "#051729", "#081e35", "#051324"], grid: [...BLUE_INK, 0.035, 0.08],
      pattern: "grid", cell: 24, ang: 0, accent: ["#79c0ff", "#58a6ff", "#cae8ff", "#1f6feb"], music: "dashboard", prog: [0, 2, 5, 3] },
    // Rendered experience, accessibility, Primer brand and Pages health: a calm teal, measured dots.
    experience: { base: [6, 16, 20], pal: ["#08242b", "#071d23", "#0a2a31", "#061a1f"], grid: [86, 212, 221, 0.03, 0.075],
      pattern: "dots", cell: 28, ang: 0, drift: 0.5, accent: ["#56d4dd", "#39c5cf", "#b3f0ff", "#1b7c83"], music: "experience", prog: [0, 2, 4, 2] },
    docs: { base: [10, 13, 21], pal: ["#0c1526", "#0a1222", "#0f182b", "#09101e"], grid: [165, 214, 255, 0.025, 0.06],
      pattern: "lines", cell: 36, ang: 0, drift: 0.5, accent: ["#a5d6ff", "#58a6ff", "#ddf4ff", "#1f6feb"], music: "docs", prog: [0, 3, 5, 2] },
    server: { base: [7, 12, 20], pal: ["#071629", "#071324", "#09192f", "#051122"], grid: [88, 166, 255, 0.025, 0.06],
      pattern: "grid", cell: 48, ang: 0, drift: 0.4, accent: ["#58a6ff", "#388bfd", "#cae8ff", "#0d419d"], music: "server", prog: [0, -2, 3, 5] },
    results: { base: [7, 16, 13], pal: ["#092114", "#071d0f", "#081910", "#05160d"], grid: [126, 231, 135, 0.02, 0.035],
      pattern: "dots", cell: 24, ang: 0, accent: ["#7ee787", "#3fb950", "#aff5b4", "#238636"], music: "results", prog: [0, 2, 5, 7] },
    finale: { base: [6, 12, 26], pal: ["#071a3b", "#07142e", "#051229", "#0a1e40"], grid: [...BLUE_INK, 0.035, 0.08],
      pattern: "lines", cell: 40, ang: 0, drift: 0.6, accent: BLUE, music: "finale", prog: [0] },
  };
  const SKINS = {
    cao: {
      title: "CAO",
      summary: "Primer blue on a blue-black canvas, ruled roster lines",
      tokens: { "--ui-accent": "#79c0ff" },
      lightTokens: { "--ui-accent": "#0969da" },
      loader: { "--ld-bg": "#060c1a", "--ld-accent": "#79c0ff" },
    },
    projector: {
      title: "Projector",
      summary: "quiet dots and still glows for washed-out rooms",
      dark: { pattern: "dots", glow: 0.5, drift: 0, cell: 36 },
      tokens: { "--ui-accent": "#79c0ff" },
      type: { weight: 500 },
    },
    "all-white": {
      title: "All White",
      summary: "solid white canvas with no grid or glows",
      scheme: "light",
      band: { pattern: "none", glow: 0 },
      light: { base: [255, 255, 255] },
      tokens: { "--ui-accent": "#0969da" },
    },
    "all-dark": {
      title: "All Dark",
      summary: "solid charcoal canvas with no grid or glows",
      scheme: "dark",
      band: { pattern: "none", glow: 0 },
      dark: { base: [13, 17, 23] },
      tokens: { "--ui-accent": "#79c0ff" },
    },
  };

  // ---------- sound: calm D dorian at 88 bpm; soft pads, muted plucks and the self-care 20-minute tick ----------
  // One short phrase per band (THEME[*].music), transposed by THEME[*].prog as the band advances; title and finale
  // bookend on the same chord. Volumes stay low; the runtime owns mute (persisted), the per-slide bus and the
  // break-timer clock. Fields: runtime.d.ts SynthDef and SynthEvent. The frozen intro band keeps whoosh only.
  const BEAT = 60 / 88;
  const pluck = (notes, at = 0, vol = 0.03) => notes.map((note, i) => ({ voice: "tone", note, at: at + i * BEAT / 2,
    dur: 0.35, vol, cutoff: 1400, type: "triangle" }));
  const pad = (note, dur = 4 * BEAT, vol = 0.022, at = 0) => ({ voice: "pad", note, at, dur, vol });
  // The orchestrator's heartbeat: a soft, regular tick like a duty roster's clock.
  const tick = (beats, at = 0) => Array.from({ length: beats }, (_, i) => ({ voice: "click", at: at + i * BEAT,
    hz: i % 4 ? 2600 : 3400, vol: i % 4 ? 0.012 : 0.02, q: 8 }));
  const MUSIC = {
    title: [pad([50, 57, 62, 65]), ...pluck([62, 65, 69, 72], BEAT), { voice: "bell", note: 81, at: 3 * BEAT, vol: 0.025 }],
    product: [pad([50, 57, 64]), ...pluck([62, 64, 65, 69], BEAT / 2)],
    inspiration: [pad([53, 60, 64, 69], 5 * BEAT, 0.024), { voice: "bell", note: [76, 81], every: BEAT, at: BEAT, vol: 0.022 }],
    selfcare: [...tick(8), pad([50, 57, 60, 65], 6 * BEAT, 0.018), ...pluck([69, 71, 72], 2 * BEAT, 0.022),
      { voice: "bell", note: 86, at: 4 * BEAT, vol: 0.018 }],
    dashboard: [pad([50, 57, 64, 69], 4 * BEAT, 0.02), ...pluck([62, 69, 64, 71], BEAT / 2, 0.026)],
    experience: [pad([55, 62, 66, 71], 4 * BEAT, 0.02), { voice: "bell", note: [74, 79, 83], every: BEAT / 2, at: BEAT, vol: 0.02 }],
    docs: [pad([48, 55, 62, 67], 4 * BEAT, 0.02), ...pluck([67, 69, 72], BEAT, 0.024)],
    server: [{ voice: "osc", type: "sine", note: 38, dur: 4 * BEAT, vol: 0.03, attack: 0.4 }, pad([50, 57, 60], 4 * BEAT, 0.018),
      ...pluck([62, 60, 57], 2 * BEAT, 0.022)],
    results: [pad([50, 57, 62, 66], 4 * BEAT, 0.024), ...pluck([62, 66, 69, 74], BEAT / 2, 0.03),
      { voice: "bell", note: 78, at: 3 * BEAT, vol: 0.025 }],
    finale: [pad([50, 57, 62, 65, 69], 6 * BEAT, 0.026), ...pluck([74, 72, 69, 65, 62], BEAT, 0.026),
      { voice: "bell", note: [74, 81], every: BEAT, at: 4 * BEAT, vol: 0.025 }],
  };
  const sound = window.CracktroDeck.synth({ muted: true, music: MUSIC, sounds: {} });

  create({
    width: 1920,
    height: 1080,
    css,
    themes: THEME,
    skins: SKINS,
    skin: "cao",
    sound,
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
