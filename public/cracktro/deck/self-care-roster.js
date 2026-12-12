// self-care-roster (selfcare band, Release): stepped cadence columns x crew clusters. The 22 SelfCare workers first
// cluster by crew (the four bands that follow), then slide into the cadence column their gate puts them in while the
// orchestrator's 20-minute clock ticks. Measured 2026-11-11..2026-12-11, snapshot 2026-12-11T18:49Z;
// refresh plan: refresh/self-care-roster.md.
window.CracktroDeck.slide({
  id: "self-care-roster",
  css: `
    .scr { color: #f0f6fc; }
    .scr header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .scr .ck-kicker { color: #d2a8ff; }
    .scr h2 { margin: 12px 0 10px; font: 750 58px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .scr-cap { position: relative; height: 34px; margin: 0; }
    .scr-cap span { position: absolute; left: 0; top: 0; white-space: nowrap; color: #c9d1d9; font: 450 26px/1.3 var(--sans);
      opacity: 0; transform: translateY(8px); transition: opacity .45s, transform .45s; }
    .scr-cap span b { color: #eddeff; font-weight: 700; }
    .scr[data-beat="0"] .scr-cap .c0, .scr[data-beat="1"] .scr-cap .c1, .scr[data-beat="2"] .scr-cap .c2,
    .scr[data-beat="3"] .scr-cap .c3 { opacity: 1; transform: none; }
    .scr-grid { position: absolute; left: 110px; top: 326px; width: 1700px; height: 648px; }
    .scr-col { position: absolute; top: 0; height: 100%; border-left: 1.5px solid #8b949e40; padding-left: 16px; box-sizing: border-box;
      opacity: 0; transition: opacity .5s, background .5s; }
    .scr[data-beat="1"] .scr-col.c0, .scr[data-beat="2"] .scr-col, .scr[data-beat="3"] .scr-col { opacity: 1; }
    .scr-col.c0 { background: linear-gradient(180deg, #a371f71f, #a371f700 85%); }
    .scr-colhead { height: 84px; display: grid; grid-template-columns: 46px 1fr; grid-template-rows: auto auto auto; column-gap: 10px; align-items: center; }
    .scr-colhead svg { grid-row: 1 / 3; width: 46px; height: 46px; overflow: visible; }
    .scr-colhead .t { color: #f0f6fc; font: 700 24px/1.15 var(--sans); }
    .scr-colhead .n { color: #8b949e; font: 600 16px/1.3 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .scr-colhead .runs { grid-column: 1 / 3; display: flex; align-items: center; gap: 10px; margin-top: 4px;
      color: #c9d1d9; font: 600 18px/1 var(--mono); }
    .scr-colhead .runs i { display: block; height: 14px; border-radius: 3px; background: #a371f7; transform-origin: left;
      transform: scaleX(0); transition: transform .8s cubic-bezier(.2,.7,.2,1); }
    .scr[data-beat="1"] .c0 .runs i, .scr[data-beat="2"] .runs i, .scr[data-beat="3"] .runs i { transform: scaleX(1); }
    .scr .runs { opacity: 0; transition: opacity .5s; }
    .scr[data-beat="1"] .c0 .runs, .scr[data-beat="2"] .runs, .scr[data-beat="3"] .runs { opacity: 1; }
    .scr-clock .face { fill: #0d1117; stroke: #d2a8ff; stroke-width: 2.5; }
    .scr-clock .tk { stroke: #8b949e; stroke-width: 2; }
    .scr-clock .hand { stroke: #eddeff; stroke-width: 3; stroke-linecap: round; transform-origin: 23px 23px; transform-box: view-box; }
    .scr-gate { position: absolute; top: -28px; display: flex; align-items: center; gap: 12px; color: #8b949e;
      font: 600 16px/1 var(--mono); letter-spacing: .1em; text-transform: uppercase; opacity: 0; transition: opacity .5s; }
    .scr-gate::before { content: ""; flex: 1; order: 2; height: 0; border-top: 1.5px dashed #8b949e80; }
    .scr-gate .evb { order: 3; }
    .scr[data-beat="2"] .scr-gate, .scr[data-beat="3"] .scr-gate { opacity: 1; }
    .scr-rowhead { position: absolute; left: 0; width: 320px; transition: opacity .5s; }
    .scr-rowhead .t { display: block; color: var(--cc); font: 700 26px/1.15 var(--sans); }
    .scr-rowhead .n { display: block; margin-top: 6px; color: #8b949e; font: 600 16px/1.3 var(--mono); letter-spacing: .08em; text-transform: uppercase; }
    .scr-rowline { position: absolute; left: 0; right: 0; height: 0; border-top: 1px solid #8b949e30; }
    .scr-policy { position: absolute; left: 0; top: 0; width: 320px; display: flex; align-items: center; gap: 12px; flex-wrap: wrap;
      color: #8b949e; font: 600 16px/1.3 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .scr-policy b { color: #eddeff; font: 750 34px/1 var(--mono); letter-spacing: 0; }
    .scr-chip { position: absolute; left: 0; top: 0; width: 304px; height: 27px; box-sizing: border-box; display: flex; align-items: center; gap: 9px;
      padding: 0 10px; border: 1.5px solid color-mix(in srgb, var(--cc) 55%, transparent); border-radius: 6px; background: #0d1117cc;
      color: #e6edf3; font: 550 18px/1 var(--sans); white-space: nowrap; opacity: 0;
      transition: transform .9s cubic-bezier(.2,.75,.2,1), opacity .5s, background .4s, border-color .4s; transition-delay: var(--d, 0s); }
    .scr-chip i { flex: none; width: 10px; height: 10px; border-radius: 50%; background: var(--cc); }
    .scr.on .scr-chip { opacity: 1; }
    .scr.on[data-beat="1"] .scr-chip.gated { opacity: .5; }
    .scr:not([data-beat="0"]) .scr-chip.fast { background: #a371f733; border-color: #d2a8ff; }
    .scr:not([data-beat="0"]) .scr-chip.fast i { background: #d2a8ff; }
    .scr-chip.fast.ping { animation: scr-ping .9s ease-out; }
    @keyframes scr-ping { 0% { box-shadow: 0 0 0 0 #d2a8ffcc; } 100% { box-shadow: 0 0 0 10px #d2a8ff00; } }
    .scr[data-beat="3"] .scr-chip:not(.dash), .scr[data-beat="3"] .scr-rowhead:not(.dash) { opacity: .28; }
    .scr-next { position: absolute; left: 1050px; top: 120px; width: 650px; display: flex; align-items: center; gap: 14px;
      color: #79c0ff; font: 700 24px/1.25 var(--sans); opacity: 0; transform: translateX(-10px); transition: opacity .5s, transform .5s; }
    .scr-next span { color: #c9d1d9; font-weight: 450; }
    .scr-next svg { flex: none; width: 52px; height: 22px; }
    .scr[data-beat="3"] .scr-next { opacity: 1; transform: none; }
    .scr .ck-measured { position: absolute; left: 110px; top: 990px; }
    body.light .scr, body.light .scr-colhead .t { color: #1f2328; }
    body.light .scr-cap span, body.light .scr-colhead .runs { color: #424a53; }
    body.light .scr-cap span b, body.light .scr-policy b { color: #6639ba; }
    body.light .scr .ck-kicker { color: #8250df; }
    body.light .scr-chip { background: #ffffffe6; color: #1f2328; border-color: color-mix(in srgb, var(--cl) 70%, transparent); }
    body.light .scr-chip i { background: var(--cl); }
    body.light .scr:not([data-beat="0"]) .scr-chip.fast { background: #fbefff; border-color: #8250df; }
    body.light .scr:not([data-beat="0"]) .scr-chip.fast i { background: #8250df; }
    body.light .scr-rowhead .t { color: var(--cl); }
    body.light .scr-rowhead .n, body.light .scr-colhead .n, body.light .scr-gate, body.light .scr-policy { color: #59636e; }
    body.light .scr-col { border-left-color: #59636e40; }
    body.light .scr-col.c0 { background: linear-gradient(180deg, #8250df1a, #8250df00 85%); }
    body.light .scr-colhead .runs i { background: #8250df; }
    body.light .scr-clock .face { fill: #ffffff; stroke: #8250df; }
    body.light .scr-clock .hand { stroke: #6639ba; }
    body.light .scr-next { color: #0969da; }
    body.light .scr-next span { color: #424a53; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // Crews = the four bands that follow (grouped by what each worker maintains; policy has no crew field).
    // cad: 0 every orchestrator tick (20 min), 1 six-hour gate, 2 daily gate, 3 seven-day gate (self-care.md L138-156).
    // runs: Actions runs created 2026-11-11..2026-12-11 per worker workflow (.cracktro-work/raw/worker-runs-30d.txt).
    const CREWS = [
      { key: "dash", name: "Dashboard code", band: "next band", cc: "#79c0ff", cl: "#0969da", workers: [
        ["dashboard-debug-logging", 0, 1704], ["reactive-ui-expert", 0, 1703], ["code-improvement", 0, 1704],
        ["dashboard-language-refactor", 0, 1704], ["dashboard-performance", 0, 1706]] },
      { key: "exp", name: "Rendered experience", band: "band 3", cc: "#56d4dd", cl: "#1b7c83", workers: [
        ["pages-health", 1, 116], ["dashboard-review", 0, 1704], ["accessibility-checker", 0, 1705], ["primer-brand-checker", 0, 1705]] },
      { key: "docs", name: "Docs and discoverability", band: "band 4", cc: "#a5d6ff", cl: "#1f6feb", workers: [
        ["docs-maintainer", 2, 28], ["specs-maintainer", 2, 30], ["glossary", 2, 28], ["agent-discoverability", 2, 27],
        ["documentation-discoverability", 3, 6], ["docs-build-time-investigator", 0, 1703]] },
      { key: "srv", name: "Server and data", band: "band 5", cc: "#58a6ff", cl: "#0550ae", workers: [
        ["server-go-logging", 0, 1705], ["data-acquisition-audit", 2, 28], ["calesi-design-principles", 0, 1704],
        ["cli-consistency", 0, 1705], ["server-soc2", 2, 31], ["database-architecture", 2, 35], ["dashboard-data-schema", 2, 27]] },
    ];
    const COLS = [
      { x: 350, w: 330, t: "every 20 min", sub: "ungated", runs: "≈1,704 runs each", max: 1706, hand: 0 },
      { x: 700, w: 300, t: "every 6 h", sub: "gated", runs: "116 runs", max: 116, hand: 180 },
      { x: 1020, w: 330, t: "daily", sub: "gated", runs: "27–35 runs each", max: 35, hand: 270 },
      { x: 1370, w: 330, t: "weekly", sub: "gated", runs: "6 runs", max: 6, hand: 300 },
    ];
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const blob = (file, a, b) => `https://github.com/githubnext/gh-cao/blob/${SHA}/${file}?plain=1#L${a}${b > a ? `-L${b}` : ""}`;
    // cao.json key order at SHA (lines 417-484).
    const WORKER_KEYS = ("accessibility-checker agent-discoverability calesi-design-principles cli-consistency code-improvement " +
      "dashboard-performance dashboard-debug-logging dashboard-data-schema data-acquisition-audit database-architecture " +
      "dashboard-language-refactor dashboard-review docs-build-time-investigator docs-maintainer documentation-discoverability " +
      "glossary pages-health primer-brand-checker reactive-ui-expert server-go-logging server-soc2 specs-maintainer").split(" ");
    const POLICY = {
      kind: "yaml", title: "cao.json declares 22 SelfCare workers, none disabled", file: ".github/workflows/cao.json",
      href: blob(".github/workflows/cao.json", 416, 485), first: 416,
      lines: ['        "workers": {', ...WORKER_KEYS.flatMap(k => {
        const extra = k === "calesi-design-principles" || k === "database-architecture";
        return [`          "${k}": {`, `            "workflow": "self-care-${k}"${extra ? "," : ""}`, ...(extra ? ['            "enabled": true'] : []), "          },"];
      }).map((l, i, a) => i === a.length - 1 ? "          }" : l), "        }"],
      note: "Workers default to enabled (specs/control-architecture.md:399). Crews are this deck's grouping by what each worker maintains; policy has no crew field.",
    };
    const GATES = {
      kind: "markdown", title: "Gates: 24 hours for six, seven days for one, six hours for Pages health", file: ".github/workflows/self-care.md",
      href: blob(".github/workflows/self-care.md", 138, 138), first: 138,
      lines: ["For a selected `live` target, dispatch every enabled non-cadence-limited worker. Require a matching `worker_workflows` entry with `configured` equal to the workflow ID, `policy_enabled == true` and `eligible == true` in `/tmp/gh-aw/agent/control-precompute.json` before each dispatch; missing or disabled entries are ineligible and must be recorded as skipped, never enabled by the agent. Dispatch `self-care-agent-discoverability`, `self-care-dashboard-data-schema`, `self-care-data-acquisition-audit`, `self-care-docs-maintainer`, `self-care-glossary`, and `self-care-specs-maintainer` only when no run of the respective workflow is in progress or started during the preceding 24 hours. Inspect at most the ten most recent runs of each workflow to make this decision. Dispatch `self-care-documentation-discoverability` only when no run of that workflow is queued, in progress, or started during the preceding seven days. Inspect at most its ten most recent runs. Dispatch `self-care-pages-health` only when no run of that workflow is queued, in progress, or started during the preceding six hours. Inspect at most the 20 most recent Pages Health workflow runs to make this decision. If any run history is unavailable or ambiguous, fail closed by not dispatching the affected cadence-limited worker and record the incomplete cadence check. Never dispatch any worker in review mode or for another repository."],
      note: "database-architecture and server-soc2 carry their own 24-hour gates in L142-156, making eight daily workers. Runs 2026-11-11..2026-12-11 (Actions runs API): 12 ungated workers 1,703–1,706 each; daily 27–35; pages-health 116; documentation-discoverability 6. Runs include pre-activation skips and no-ops.",
    };
    const DAILY = {
      kind: "markdown", title: "Two more daily gates: database architecture and SOC 2", file: ".github/workflows/self-care.md",
      href: blob(".github/workflows/self-care.md", 142, 148), first: 142,
      lines: ["Dispatch `self-care-database-architecture` only when no run is queued, in", "progress, or started during the preceding 24 hours. Inspect at most its ten",
        "most recent runs, including failed and cancelled runs. If history is", "unavailable, truncated before the time boundary, or ambiguous, fail closed",
        "by deferring this worker and recording the incomplete cadence check. Its", "pre-activation check skips while its own guide PR is open. Include its daily",
        "eligibility and confirmed dispatch/defer reason in `Outcome`."],
      note: "self-care-server-soc2 has the same 24-hour gate in L150-156.",
    };

    // Row geometry: header row then one row per crew, tall enough for its busiest cadence cell.
    const HEAD = 100, STEP = 31, PAD = 14;
    let y = HEAD;
    CREWS.forEach(c => {
      const per = [0, 0, 0, 0];
      c.workers.forEach(([, cad]) => per[cad]++);
      c.y = y; c.h = Math.max(2, ...per) * STEP + PAD; y += c.h;
    });

    const grid = h("div", { class: "scr-grid" });
    const clocks = [];
    const clock = hand => {
      const svg = s("svg", { class: "scr-clock", viewBox: "0 0 46 46" },
        s("circle", { class: "face", cx: 23, cy: 23, r: 20 }),
        ...[0, 90, 180, 270].map(a => s("line", { class: "tk", x1: 23, y1: 5, x2: 23, y2: 9, transform: `rotate(${a} 23 23)` })));
      const line = s("line", { class: "hand", x1: 23, y1: 23, x2: 23, y2: 8, style: `transform: rotate(${hand}deg)` });
      svg.append(line); clocks.push(line);
      return svg;
    };
    COLS.forEach((c, i) => grid.append(h("div", { class: `scr-col c${i}`, style: `left:${c.x - 16}px;width:${c.w + 16}px` },
      h("div", { class: "scr-colhead" },
        clock(c.hand),
        h("span", { class: "t" }, c.t),
        h("span", { class: "n" }, (n => `${n} worker${n === 1 ? "" : "s"} · ${c.sub}`)(CREWS.reduce((a, k) => a + k.workers.filter(w => w[1] === i).length, 0))),
        h("span", { class: "runs" }, h("i", { style: `width:${Math.max(3, Math.round(c.max / 1706 * 110))}px` }), c.runs)))));
    grid.append(h("div", { class: "scr-gate", style: `left:${COLS[1].x - 16}px;width:${COLS[3].x + COLS[3].w - COLS[1].x + 16}px` },
      "cadence gates", evidenceButton(GATES), evidenceButton(DAILY)));
    grid.append(h("div", { class: "scr-policy" }, h("b", {}, "22"), "workers in policy", evidenceButton(POLICY)));

    const chips = [];
    CREWS.forEach((c, ci) => {
      grid.append(h("div", { class: "scr-rowline", style: `top:${c.y - 8}px` }));
      grid.append(h("div", { class: `scr-rowhead ${c.key}`, style: `top:${c.y}px;--cc:${c.cc};--cl:${c.cl}` },
        h("span", { class: "t" }, c.name), h("span", { class: "n" }, `${c.workers.length} workers · ${c.band}`)));
      const filled = [0, 0, 0, 0];
      c.workers.forEach(([name, cad, runs], wi) => {
        const el = h("div", { class: `scr-chip ${cad === 0 ? "fast" : "gated"} ${c.key}`, style: `--cc:${c.cc};--cl:${c.cl}`,
          title: `self-care-${name} · ${COLS[cad].t} · ${runs.toLocaleString("en")} runs 2026-11-11..2026-12-11` }, h("i", {}), name);
        const lane = filled[cad]++;
        chips.push({ el, cad, ci, wi, lane, slot: [COLS[cad].x, c.y + lane * STEP] });
        grid.append(el);
      });
      // Beat 0 packs each lane left in cadence order (the crew cluster). Every move is then rightward along
      // one lane with order kept, and packed and column x both sit >= chip width apart, so no chip crosses another.
      chips.filter(k => k.ci === ci).forEach(k => {
        const j = chips.filter(o => o.ci === ci && o.lane === k.lane && o.cad < k.cad).length;
        k.cluster = [350 + j * 340, k.slot[1]];
        // Beat 1: gated chips wait right of the fast column, still packed and ordered.
        k.waiting = [350 + (1 + chips.filter(o => o.ci === ci && o.lane === k.lane && o.cad && o.cad < k.cad).length) * 340, k.slot[1]];
      });
    });
    const arrow = s("svg", { viewBox: "0 0 52 22" }, s("path", { d: "M2 11h44M36 3l10 8-10 8", fill: "none", stroke: "currentColor", "stroke-width": 3, "stroke-linecap": "round", "stroke-linejoin": "round" }));
    grid.append(h("div", { class: "scr-next", style: `top:${CREWS[0].y + 40}px` }, arrow,
      h("div", {}, "First crew: dashboard code", h("br"), h("span", {}, "all five run on every tick"))));

    const el = h("section", { class: "slide scr", "data-beat": "0" },
      h("header", {},
        kicker("Self-care · the roster · 22 workers"),
        h("h2", {}, "Twenty-two workers on four crews share one 20-minute clock"),
        h("p", { class: "scr-cap" },
          h("span", { class: "c0" }, "Four crews, by what they maintain."),
          h("span", { class: "c1" }, h("b", {}, "Twelve"), " run on every tick: ≈1,704 runs each."),
          h("span", { class: "c2" }, "Gates hold ", h("b", {}, "ten"), " back. Runs include no-ops."),
          h("span", { class: "c3" }, "Code ticks fastest; docs and data check in ", h("b", {}, "daily"), "."))),
      grid,
      measured({ window: "2026-11-11..2026-12-11", snapshot: "2026-12-11", values: [["workers", "22"], ["every tick", "12"], ["gated", "10"], ["runs each, ungated", "≈1,704"]] }));

    const LAST = 3;
    let beat = 0, still = false, lastTick = -1;
    const place = () => chips.forEach(c => {
      const [x, y] = beat === 0 ? c.cluster : beat === 1 && c.cad ? c.waiting : c.slot;
      c.el.style.transform = `translate(${x}px, ${y}px)`;
      // Beat 0 staggers the entrance fade by crew; moves share one delay so lanes interpolate in lockstep.
      c.el.style.setProperty("--d", beat === 0 ? `${(c.ci * 4 + c.wi) * 0.03}s` : beat === 2 && c.cad ? ".15s" : "0s");
    });
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); el.dataset.beat = String(beat); place(); };
    place();
    return {
      group: "selfcare",
      notes: "What: The SelfCare policy in cao.json declares 22 workers, none disabled. This deck groups them into four crews by what they maintain — dashboard code, rendered experience, docs and discoverability, server and data — and those crews are the next four bands.\n" +
        "How: All 22 hang off the same orchestrator clock. Twelve are dispatched on every 20-minute tick. Gates in the orchestrator prompt hold the other ten back: Pages health to once every six hours, eight workers to once a day, documentation discoverability to once a week; ambiguous history fails closed.\n" +
        "So what: The dashboard-code crew is entirely on the fast clock; docs and server-data mostly check in daily. Fast does not mean productive — the next bands show which crews turned their runs into merged work and which got stuck.\n" +
        "Measured: Actions runs API, 2026-11-11..2026-12-11, snapshot 2026-12-11: ungated workers 1,703–1,706 runs each; daily 27–35; pages-health 116; documentation-discoverability 6. Runs include pre-activation skips and no-ops; a run is not work.",
      el,
      enter: dir => { still = false; el.classList.add("on"); go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; el.classList.add("on"); go(LAST); },
      tick: time => {
        if (still || window.CracktroDeck.reducedMotion()) return;
        // One 20-minute tick every 1.6 s: the fast-column hand sweeps a full turn and its chips ping.
        const u = (time % 1600) / 1600;
        clocks[0].style.transform = `rotate(${u * 360}deg)`;
        const n = Math.floor(time / 1600);
        if (n !== lastTick && beat >= 1) {
          lastTick = n;
          chips.forEach(c => { if (c.cad === 0) { c.el.classList.remove("ping"); void c.el.offsetWidth; c.el.classList.add("ping"); } });
        }
      },
    };
  },
});
