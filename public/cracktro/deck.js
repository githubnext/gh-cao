(() => {
  const { create, evidence } = window.CracktroDeck;
  // Shared kit styles; each slide's own styles live in its deck/<id>.js `css`.
  const css = `
    .ck-kicker { color: var(--ac, #79c0ff); font: 650 22px/1.2 var(--mono); letter-spacing: .14em; text-transform: uppercase; }
    .ck-measured { margin: 0; white-space: nowrap; color: #c9d1d9; font: 550 20px/1.3 var(--mono); letter-spacing: .06em; }
    .ck-measured b { color: #f0f6fc; font-weight: 750; }
    .ck-measured.ck-illustrative { color: #e3b341; }
    .ck-stub { position: absolute; inset: 0; padding: 150px 160px; display: flex; flex-direction: column; justify-content: center; gap: 30px; color: #f0f6fc; }
    .ck-stub h2 { margin: 0; max-width: 24ch; font: 750 76px/1.02 var(--display, var(--sans)); letter-spacing: -.03em; }
    .ck-stub .ck-title { max-width: 20ch; font-size: 104px; }
    .ck-stub p { margin: 0; max-width: 54ch; font: 450 32px/1.3 var(--sans); color: #c9d1d9; }
    .ck-stub .ck-repo { color: #8b949e; font: 550 26px/1.2 var(--mono); }
    .ck-stub .ck-placeholder { align-self: flex-start; padding: 6px 14px; border: 1px dashed #8b949e; border-radius: 6px;
      color: #8b949e; font: 600 18px/1.2 var(--mono); letter-spacing: .12em; text-transform: uppercase; }
  `;

  // ---------- slide kit ----------
  // Each slide lives in deck/<id>.js and registers itself:
  //   window.CracktroDeck.slide({ id, css?, build: services => ({ group, el, notes, ...hooks }) })
  // index.html loads those files (deferred, in slide order) before this one; create() below takes no `slides`.
  // build() receives the runtime services (h, s, head, card, reveal, keys, sound, connect, ...) plus kit():
  //   kicker(text)                     div.ck-kicker: the band-accent mono label above a heading.
  //   measured({ window, snapshot, values: [[label, value], ...] })  CracktroMeasurements-backed label and values.
  //                                    "MEASURED · <window> · snapshot <YYYY-MM-DD> · <value> <label> · ..." (2-4 values).
  //   measured(null) / measured({ illustrative: true, note })        p.ck-measured.ck-illustrative "ILLUSTRATIVE[ · note]".
  //   measuredReading(el)                                             shared metric table for slides without authored reading blocks.
  //   evidenceOf({ kind, title, href, lines, first, mark?, file?, note?, outcome?, source? })  a validated Evidence
  //                                    config for a flow node's `evidence` or evidenceButton(); kinds: yaml, markdown,
  //                                    issue, pull, comment, review, discussion, diff, run. yaml/markdown hrefs must be
  //                                    code-view blob permalinks at a 40-hex SHA with ?plain=1#L<first>-L<last>.
  //   evidenceButton(cfg)              CracktroDeck.evidence(evidenceOf(cfg)): the Show evidence button beside a claim.
  //   stub({ id, kicker, heading, summary, repo? })  placeholder section; producers replace it with the real slide.
  const KINDS = ["yaml", "markdown", "issue", "pull", "comment", "review", "discussion", "diff", "run"];
  const kit = ({ h }) => {
    const measurements = new WeakMap();
    const kicker = text => h("div", { class: "ck-kicker" }, text);
    const measured = spec => {
      if (!spec || spec.illustrative) {
        return h("p", { class: "ck-measured ck-illustrative" }, spec?.note ? `ILLUSTRATIVE · ${spec.note}` : "ILLUSTRATIVE");
      }
      const { window: span, snapshot, values } = spec;
      if (!span || !/^\d{4}-\d{2}-\d{2}$/.test(snapshot || "")) throw new Error("measured: window and snapshot YYYY-MM-DD required");
      if (!Array.isArray(values) || values.length < 2 || values.length > 4) throw new Error("measured: give 2-4 [label, value] pairs");
      const entries = values.map(([label, raw]) => {
        if (typeof raw === "number" && Number.isFinite(raw)) return { metric: { label, value: raw }, approximate: false };
        const source = String(raw).trim();
        const approximate = source.startsWith("≈");
        const value = approximate ? source.slice(1) : source;
        const change = /^(\+?\d[\d,]*)[ /]+([−-]\d[\d,]*)$/.exec(value);
        const ratio = /^(-?(?:\d{1,3}(?:,\d{3})+|\d+))\/(\d[\d,]*)$/.exec(value);
        const match = /^(-?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?)(?:\s*(%|[^\d].*))?$/.exec(value);
        const number = change?.[1] ?? ratio?.[1] ?? match?.[1];
        if (!number) throw new TypeError(`measured: unsupported metric value for "${label}": ${value}`);
        const fraction = /\.(\d+)$/.exec(number)?.[1];
        const unit = change ? `added; ${change[2]} deleted` : ratio ? `of ${ratio[2]}` : match?.[2]?.trim();
        return {
          metric: {
            label,
            value: Number(number.replaceAll(",", "")),
            ...(unit ? { unit } : {}),
            ...(fraction ? { digits: fraction.length } : {}),
          },
          approximate,
        };
      });
      const report = window.CracktroMeasurements.create({
        kind: "measured", snapshot, window: span, metrics: entries.map(entry => entry.metric),
      });
      const rows = report.rows.map(([label, value], index) =>
        [label, `${entries[index].approximate ? "≈" : ""}${value}`]);
      const reading = {
        blocks: report.reading.blocks.map(block => block.type === "table" ? { ...block, rows } : block),
      };
      const el = h("p", { class: "ck-measured" },
        `MEASURED · ${span} · snapshot ${snapshot}`,
        ...rows.flatMap(([label, value]) => [" · ", h("b", {}, value), ` ${label}`]));
      measurements.set(el, reading);
      return el;
    };
    const measuredReading = el => {
      const blocks = Array.from(el.querySelectorAll(".ck-measured"))
        .flatMap(node => measurements.get(node)?.blocks ?? []);
      return blocks.length ? { blocks } : undefined;
    };
    const evidenceOf = cfg => {
      if (!KINDS.includes(cfg?.kind)) throw new Error(`evidenceOf: kind must be one of ${KINDS.join(", ")}`);
      if (!cfg.title || !Array.isArray(cfg.lines) || !cfg.lines.length || !Number.isInteger(cfg.first)) {
        throw new Error("evidenceOf: title, lines and first are required");
      }
      if ((cfg.kind === "yaml" || cfg.kind === "markdown")) {
        const last = cfg.first + cfg.lines.length - 1;
        const range = cfg.first === last ? `#L${cfg.first}` : `#L${cfg.first}-L${last}`;
        if (!/\/blob\/[0-9a-f]{40}\/[^?#]+\?plain=1#L\d+(-L\d+)?$/.test(cfg.href || "") || !cfg.href.endsWith(range)) {
          throw new Error(`evidenceOf: ${cfg.kind} href must be a blob permalink at a 40-hex SHA ending ?plain=1${range}`);
        }
      } else if (!/^https:\/\//.test(cfg.href || "")) {
        throw new Error("evidenceOf: href must be an https link to the item");
      }
      return cfg;
    };
    const evidenceButton = cfg => evidence(evidenceOf(cfg));
    const stub = ({ id, kicker: label, heading, summary, repo }) => h("section", { class: `slide ck-stub ck-stub-${id}` },
      kicker(label),
      h("h2", { class: id === "cao-title" ? "ck-title" : "" }, heading),
      repo ? h("p", { class: "ck-repo" }, repo) : null,
      h("p", {}, summary),
      h("span", { class: "ck-placeholder" }, "Placeholder"));
    return { kicker, measured, measuredReading, evidenceOf, evidenceButton, stub };
  };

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

  // ---------- bands, solo groups and tours ----------
  // Header-bearing bands only; title and finale are solo, and the frozen intro band keeps its single
  // slide without a header. Header ids must match the band-header sections in .github/cracktro/slides.md.
  const BANDS = {
    product: {
      title: "One file decides where agents write", kicker: "The product", id: "the-product", icon: "repoLocked",
      subtitle: "A reviewed policy file, not the agent, sets every target, and new targets start in review.",
      question: "Who decides where an agent may write?",
    },
    selfcare: {
      title: "CAO does its own chores", kicker: "Self-care", id: "self-care", icon: "stopwatch",
      subtitle: "Read-only agents, running through CAO's own control plane, now propose a real share of its upkeep.",
      question: "How much of its own upkeep can CAO hand to agents?",
    },
    dashboard: {
      title: "Checked work ships, or nothing does", kicker: "Dashboard code health", id: "dashboard-code-health", icon: "pr",
      subtitle: "When a worker cannot pass its baseline check, it stops and reports instead of guessing.",
      question: "When a worker ships nothing, is it broken or being honest?",
    },
    experience: {
      title: "What tests can see, agents fix", kicker: "Rendered experience", id: "rendered-experience", icon: "globe",
      subtitle: "Fixes land where a test can check the page; judging how it looks still comes back incomplete.",
      question: "Can a headless agent judge what a reader sees?",
    },
    docs: {
      title: "Docs stay current, but not better", kicker: "Docs and discoverability", id: "docs-and-discoverability", icon: "file",
      subtitle: "Agents keep docs in step with the code; making them easier to find or faster to build has not landed.",
      question: "Agents keep docs current; can they make docs better?",
    },
    server: {
      title: "Caught early, drift stays small", kicker: "Server and data", id: "server-and-data", icon: "shieldCheck",
      subtitle: "Workers compare the server with its contracts, specs and security rules and close gaps before they grow.",
      question: "Does catching drift early keep server fixes small?",
    },
    results: {
      title: "Agents draft; people decide", kicker: "Results", id: "results", icon: "merge",
      subtitle: "Every agent change arrives as a draft, and only a reviewer's merge turns it into work.",
      question: "What turns a month of agent runs into merged work?",
    },
  };
  const SOLO = { title: "Title", intro: "Project history", finale: "Finale" };
  const TOURS = {
    evolution: {
      title: "Evolution",
      summary: "Seven slides: where CAO started and how its campaigns gained per-run governance, then evidence, review-first rollout, orchestrators and workers, and the guardrails.",
      slides: [
        "cao-title", "evolution", "cao-orchestrators-and-workers", "cao-policy-review-to-live",
        "cao-evidence-not-run-success", "self-care-guardrails", "cao-finale",
      ],
    },
    short: {
      title: "Short tour",
      summary: "Twelve slides: what CAO is, how self-care runs, one worker per band, and the guardrails.",
      slides: [
        "cao-title", "cao-what-it-is", "cao-evidence-not-run-success", "cao-policy-review-to-live",
        "self-care-activity", "self-care-orchestrator", "dashboard-debug-logging", "accessibility-checker",
        "docs-maintainer", "server-go-logging", "self-care-guardrails", "cao-finale",
      ],
    },
    full: {
      title: "Full deck",
      summary: "Every slide: where CAO started, the product, and each self-care band through the results.",
      slides: [
        "cao-title", "evolution", "cao-what-it-is", "cao-dashboard-in-three-commands", "cao-evidence-not-run-success",
        "cao-policy-review-to-live", "cao-orchestrators-and-workers",
        "self-care-activity", "self-care-pain-points", "self-care-orchestrator", "self-care-roster",
        "dashboard-debug-logging", "reactive-ui-expert", "code-improvement", "dashboard-language-refactor",
        "dashboard-performance", "pages-health", "dashboard-review", "accessibility-checker", "primer-brand-checker",
        "docs-maintainer", "specs-maintainer", "glossary", "agent-discoverability", "documentation-discoverability",
        "docs-build-time-investigator", "server-go-logging", "data-acquisition-audit", "calesi-design-principles",
        "cli-consistency", "server-soc2", "database-architecture", "dashboard-data-schema", "self-care-hand-offs",
        "self-care-guardrails", "self-care-results", "cao-finale",
      ],
    },
  };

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
    kit,
    bands: BANDS,
    solo: SOLO,
    tours: TOURS,
    last: "finale",
  });
})();
