// dashboard-data-schema: proofreading marks on specs/dashboard-data.md where the data-schema worker realigned it with code.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/dashboard-data-schema.md.
window.CracktroDeck.slide({
  id: "dashboard-data-schema",
  css: `
    .dds { color: #f0f6fc; }
    .dds header { position: absolute; top: 64px; left: 110px; width: 1700px; }
    .dds h2 { margin: 12px 0 14px; font: 750 58px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; max-width: 1560px; }
    .dds .ck-kicker { color: #58a6ff; }
    .dds header .ck-measured { white-space: normal; max-width: 1500px; line-height: 1.5; }
    .dds > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; pointer-events: none; }
    .dds-cap { fill: #c9d1d9; font: 600 17px var(--mono); letter-spacing: .05em; }
    .dds-card { fill: #0d1117; stroke: #30363d; stroke-width: 1.6; }
    .dds-card.on { stroke: #58a6ff; stroke-width: 2.2; }
    .dds-ct { fill: #f0f6fc; font: 650 19px var(--mono); }
    .dds-cs { fill: #8b949e; font: 500 15px var(--mono); }
    .dds-cv { fill: #cae8ff; font: 700 22px var(--mono); }
    .dds-nl { fill: #8b949e; font: 500 15px var(--mono); text-anchor: middle; }
    .dds .fm-out { --c: #58a6ff; }
    .dds-cmp { fill: none; stroke: #30363d; stroke-width: 2; stroke-dasharray: 6 6; }
    .dds-page { fill: #0d1117; stroke: #30363d; stroke-width: 1.6; }
    .dds-txt { stroke: #30363d; stroke-width: 3; stroke-linecap: round; }
    .dds-mk { opacity: 0; transition: opacity .45s; }
    .dds-mk line { stroke: #58a6ff; stroke-width: 6; stroke-linecap: round; }
    .dds-mk path { fill: none; stroke: #58a6ff; stroke-width: 1.6; }
    .dds-mk circle { fill: #58a6ff; }
    .dds-mk text { fill: #cae8ff; font: 600 17px var(--mono); }
    .dds-mk text tspan.pr { fill: #58a6ff; font-weight: 750; }
    .dds-mk.old line, .dds-mk.old circle { stroke: #6e7681; fill: #6e7681; }
    .dds-mk.old path { stroke: #6e7681; }
    .dds-mk.old text, .dds-mk.old text tspan.pr { fill: #8b949e; }
    .dds[data-step="1"] .dds-mk.m1, .dds[data-step="2"] .dds-mk.m2, .dds[data-step="3"] .dds-mk.m3, .dds[data-step="4"] .dds-mk { opacity: 1; }
    .dds[data-step="2"] .dds-mk.m1, .dds[data-step="3"] .dds-mk.m1, .dds[data-step="3"] .dds-mk.m2 { opacity: .55; }
    .dds-miss { fill: none; stroke: #f0f6fc; stroke-width: 2; stroke-dasharray: 4 5; opacity: 0; transition: opacity .45s; }
    .dds[data-step="2"] .dds-miss { opacity: 1; }
    .dds-facts { position: absolute; left: 1210px; top: 330px; width: 600px; margin: 0; padding: 0; list-style: none; }
    .dds-row { display: grid; grid-template-columns: 150px 1fr; gap: 6px 18px; align-items: baseline; padding: 12px 0 14px;
      border-bottom: 1px solid #30363d; opacity: .35; transition: opacity .45s; }
    .dds-row .v { color: #58a6ff; font: 750 30px/1.1 var(--sans); }
    .dds-row .k { color: #f0f6fc; font: 650 20px/1.3 var(--sans); }
    .dds-row .d { grid-column: 2; color: #8b949e; font: 500 16px/1.4 var(--mono); }
    .dds[data-step="0"] .dds-row.r0, .dds[data-step="1"] .dds-row.r1, .dds[data-step="2"] .dds-row.r2,
    .dds[data-step="3"] .dds-row.r3, .dds[data-step="4"] .dds-row { opacity: 1; }
    .dds[data-step="4"] .dds-row.r0 { opacity: .55; }
    .dds-row.r4 { display: none; }
    .dds[data-step="4"] .dds-row.r4 { display: grid; }
    .dds[data-step="4"] .dds-row.r0 { display: none; }
    .dds-ev { position: absolute; left: 1210px; top: 862px; display: flex; gap: 14px; align-items: center;
      opacity: 0; visibility: hidden; transition: opacity .45s; }
    .dds:not([data-step="0"]) .dds-ev { opacity: 1; visibility: visible; }
    .dds-foot { position: absolute; left: 110px; right: 110px; top: 950px; margin: 0; color: #f0f6fc;
      font: 600 30px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .dds-foot b { color: #58a6ff; }
    .dds[data-step="4"] .dds-foot { opacity: 1; transform: none; }
    body.light .dds { color: #1f2328; }
    body.light .dds .ck-kicker, body.light .dds-row .v, body.light .dds-foot b { color: #0969da; }
    body.light .dds-cap { fill: #424a53; }
    body.light .dds-card, body.light .dds-page { fill: #ffffff; stroke: #d0d7de; }
    body.light .dds-card.on { stroke: #0969da; }
    body.light .dds-ct { fill: #1f2328; }
    body.light .dds-cs, body.light .dds-nl { fill: #59636e; }
    body.light .dds-cv { fill: #0a3069; }
    body.light .dds-cmp, body.light .dds-txt { stroke: #d0d7de; }
    body.light .dds-mk line, body.light .dds-mk path { stroke: #0969da; }
    body.light .dds-mk circle { fill: #0969da; }
    body.light .dds-mk text { fill: #0a3069; }
    body.light .dds-mk text tspan.pr { fill: #0969da; }
    body.light .dds-mk.old line, body.light .dds-mk.old path { stroke: #8c959f; }
    body.light .dds-mk.old circle { fill: #8c959f; }
    body.light .dds-mk.old text, body.light .dds-mk.old text tspan.pr { fill: #59636e; }
    body.light .dds .fm-out { --c: #0969da; }
    body.light .dds .fm-out rect { fill: #ffffff; }
    body.light .dds .fm-out :is(path, use, svg) { fill: #0550ae; }
    body.light .dds-miss { stroke: #1f2328; }
    body.light .dds-row { border-color: #d0d7de; }
    body.light .dds-row .k, body.light .dds-foot { color: #1f2328; }
    body.light .dds-row .d { color: #59636e; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const { aw } = window.CracktroDeck;
    // [PR, opened, merged (UTC), +lines, -lines, spec lines at merge, edited spec lines, code change that drifted, its merge (UTC)].
    // Creation cohort 2026-11-11..2026-12-11, snapshot 2026-12-11T19:20Z. All three merged; each touched only specs/dashboard-data.md.
    const PRS = [
      [20837, "2026-11-13T20:28:16Z", "2026-11-13T20:38:02Z", 10, 10, 5483, [43, 1255, 4716], 19809, "2026-10-27T14:25:21Z"],
      [21306, "2026-11-20T11:57:54Z", "2026-11-20T15:55:27Z", 1, 1, 5772, [2299], 19809, "2026-10-27T14:25:21Z"],
      [21535, "2026-11-25T19:38:48Z", "2026-11-26T05:33:31Z", 1, 1, 5757, [705], 21067, "2026-11-16T11:06:51Z"],
    ];
    const hrs = p => (Date.parse(p[2]) - Date.parse(p[1])) / 36e5;
    const days = p => (Date.parse(p[2]) - Date.parse(p[8])) / 864e5;
    const mh = PRS.map(hrs).sort((a, b) => a - b);
    const median = mh[(mh.length - 1) >> 1];
    const ADD = PRS.reduce((a, p) => a + p[3], 0), DEL = PRS.reduce((a, p) => a + p[4], 0);
    const ONE_LINE = PRS.filter(p => p[3] === 1 && p[4] === 1).length;
    const RUNS = 27, OK_RUNS = 25, FAIL_ISSUES = 2;
    const [A, B, C] = PRS;

    const evMiss = { evidence: {
      kind: "pull", title: "#21306 [self-care:dashboard-data-schema] Align browser schema upgrade versions in dashboard data spec",
      href: "https://github.com/githubnext/gh-cao/pull/21306", first: 1, mark: [1],
      lines: ["This is a single-line documentation correction in `specs/dashboard-data.md`, found by comparing the generated canonical contract against the normative specification."],
      outcome: "Merged 2026-11-20 · 4.0 h after opening · +1 −1 in 1 file",
      note: "The PR body says git blame shows this paragraph was missed when #20837 updated the others a week earlier.",
      source: { kind: "markdown", title: "specs/dashboard-data.md · the paragraph #20837 missed",
        href: `https://github.com/githubnext/gh-cao/blob/9139480b44b6d6d6909b3278a0fa6afbdbd33b3a/specs/dashboard-data.md?plain=1#L2298-L2300`,
        first: 2298, mark: [2299], file: "specs/dashboard-data.md",
        lines: [
          "retain their separate meanings. Browser schema upgrades SHALL follow §5.1,",
          "preserving compatible stores during additive version 44, 45, and 46 upgrades and",
          "rebuilding incompatible projections; PostgreSQL requires a fresh schema matching TypeSpec.",
        ] },
    } }.evidence;
    const evPg = { evidence: {
      kind: "pull", title: "#21535 [self-care:dashboard-data-schema] Correct the documented PostgreSQL canonical model version",
      href: "https://github.com/githubnext/gh-cao/pull/21535", first: 1, mark: [1],
      lines: ["The storage-profile table documents PostgreSQL canonical model version 19, but the current Go model and storage code use version 20. This proposal corrects only that table value in `specs/dashboard-data.md` §5.1. Browser model version 37, IndexedDB version 50, provider-specific boundaries, and runtime behavior remain unchanged."],
      outcome: "Merged 2026-11-26 · 9.9 h after opening · +1 −1 in 1 file",
      note: "server/internal/model/model.go line 3 reads const SchemaVersion = 20 at the merge commit. The PR body says the PostgreSQL conformance test was not executed in the agent sandbox.",
      source: { kind: "markdown", title: "specs/dashboard-data.md §5.1 · the cell after the fix",
        href: `https://github.com/githubnext/gh-cao/blob/93ce1f55c619581e2f9ffda6f43bfabb76921435/specs/dashboard-data.md?plain=1#L705`,
        first: 705, mark: [705], file: "specs/dashboard-data.md",
        lines: ["| Go server Postgres sources | Canonical model 20 | Fresh TypeSpec-defined entity and input tables with query-required native columns, compact presence bits, entity-owned relational child values, and transactional diagnostics/revision state; no stored JSON documents or duplicate scalar row formats |"] 
},
    } }.evidence;

    // Left: code truth (x 110..520) compared with a scale page of specs/dashboard-data.md (x 650..740, y 360..880).
    const PY = 360, PH = 520, PX = 650, PW = 90;
    const at = (line, total) => PY + (line / total) * PH;
    const card = (y, file, sub, value, cls) => s("g", {},
      s("rect", { class: `dds-card ${cls}`, x: 110, y, width: 410, height: 96, rx: 12 }),
      s("text", { class: "dds-ct", x: 130, y: y + 30 }, file),
      s("text", { class: "dds-cs", x: 130, y: y + 54 }, sub),
      s("text", { class: "dds-cv", x: 130, y: y + 82 }, value));
    const texture = [];
    for (let y = PY + 14; y < PY + PH - 8; y += 13) texture.push(s("line", { class: "dds-txt", x1: PX + 12, x2: PX + PW - 12 - ((y * 7) % 23), y1: y, y2: y }));
    const mark = (cls, y, ly, pr, label) => s("g", { class: `dds-mk ${cls}` },
      s("line", { x1: PX - 6, x2: PX + PW + 6, y1: y, y2: y }),
      s("path", { d: `M${PX + PW + 8} ${y} C${PX + PW + 50} ${y} ${PX + PW + 50} ${ly} ${PX + PW + 92} ${ly}` }),
      s("circle", { cx: PX + PW + 92, cy: ly, r: 4 }),
      s("text", { x: PX + PW + 104, y: ly + 6 }, s("tspan", { class: "pr" }, `#${pr} `), label));
    const yA = A[6].map(l => at(l, A[5])), yB = at(B[6][0], B[5]), yC = at(C[6][0], C[5]);
    const svg = s("svg", { viewBox: "0 0 1920 1080", role: "img",
      "aria-label": "Two code facts, IndexedDB upgrades from versions 44, 45 and 46 and the Go model version 20, compared with a scale page of the 5,500-line spec. Marks show where each of three PRs edited it: #20837 three paragraphs, #21306 the one it missed, #21535 one table cell." },
      s("text", { class: "dds-cap", x: 110, y: 352 }, "CODE: WHAT SHIPPED"),
      card(372, "indexeddb.js", "upgrade kept since 2026-10-27", "from [44, 45, 46]", "on"),
      card(492, "model.go (Go server)", "bumped 2026-11-16", "SchemaVersion = 20", "on"),
      aw.box({ cls: "on", x: 190, y: 690, icon: "file", evidence: {
          kind: "yaml", title: "self-care-dashboard-data-schema.md · the code-truth snapshot", file: ".github/workflows/self-care-dashboard-data-schema.md",
          href: `https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-dashboard-data-schema.md?plain=1#L115-L132`, first: 115, mark: [121, 122, 125, 127, 128],
          note: "Before the agent starts, a step imports the browser model and IndexedDB versions straight from source and writes them to one JSON file. The agent compares that file, not sampled data, with the spec.",
          lines: [
            "pre-agent-steps:",
            "  - name: Capture canonical dashboard data contract",
            "    if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}",
            "    run: |",
            "      node --input-type=module <<'EOF'",
            "      import { mkdirSync, writeFileSync } from \"node:fs\";",
            "      import { CANONICAL_SCHEMA_VERSION, ENTITY_KINDS } from \"./dashboard/site/src/data/model/schema.js\";",
            "      import { CANONICAL_DATABASE_SCHEMA, DATABASE_VERSION } from \"./dashboard/site/src/data/storage/indexeddb.js\";",
            "",
            "      mkdirSync(\".cao-self-care\", { recursive: true });",
            "      writeFileSync(\".cao-self-care/dashboard-data-contract.json\", JSON.stringify({",
            "        evidenceKind: \"canonical-source-contract\",",
            "        canonicalSchemaVersion: CANONICAL_SCHEMA_VERSION,",
            "        databaseVersion: DATABASE_VERSION,",
            "        entityKinds: ENTITY_KINDS,",
            "        stores: CANONICAL_DATABASE_SCHEMA,",
            "      }, null, 2) + \"\\n\");",
            "      EOF",
          ],
        } }),
      aw.agent({ cls: "on", x: 410, y: 690, evidence: {
          kind: "markdown", title: "self-care-dashboard-data-schema.md · compare, then edit only what contradicts", file: ".github/workflows/self-care-dashboard-data-schema.md",
          href: `https://github.com/githubnext/gh-cao/blob/4534fb54ec7fae2d2a467b6d0692370fb93335d9/.github/workflows/self-care-dashboard-data-schema.md?plain=1#L141-L146`, first: 141, mark: [141, 143, 144],
          note: "No contradiction means noop. A supported one means editing only the affected paragraphs, in one file.",
          lines: [
            "Read `.cao-self-care/dashboard-data-contract.json`, its canonical model and storage definitions, and the directly corresponding sections of `specs/dashboard-data.md`. This is a deterministic contract comparison, not inference from sampled operational records. Preserve the normative specification and distinguish intended provider-specific limitations from documentation drift.",
            "",
            "- If no concrete documentation contradiction is established, call `noop` once and do not create a pull request.",
            "- If a bounded documentation correction is supported by both the canonical definitions and their focused tests, edit only the affected specification paragraphs, run `git diff --check`, and call `create_pull_request` exactly once describing that evidence.",
            "- Never replace the specification wholesale, generate pseudo schemas from demo rows, or treat a contract snapshot as proof of production ingestion.",
            "- Do not modify any other file.",
          ],
        } }),
      s("text", { class: "dds-nl", x: 190, y: 765 }, "contract.json"),
      s("text", { class: "dds-nl", x: 410, y: 765 }, "schema worker"),
      s("text", { class: "dds-nl", x: 300, y: 800 }, "compares, edits only what contradicts"),
      s("path", { class: "dds-cmp", d: `M520 420 C580 420 590 ${PY + 40} ${PX - 10} ${PY + 40}` }),
      s("path", { class: "dds-cmp", d: `M520 540 C580 540 590 ${PY + 200} ${PX - 10} ${PY + 200}` }),
      s("text", { class: "dds-cap", x: PX - 10, y: 352 }, "SPEC: specs/dashboard-data.md, to scale"),
      s("rect", { class: "dds-page", x: PX, y: PY, width: PW, height: PH, rx: 6 }), ...texture,
      s("text", { class: "dds-nl", x: PX + PW / 2, y: PY + PH + 26 }, `~${(A[5] / 1000).toFixed(1)}k–${(B[5] / 1000).toFixed(1)}k lines`),
      mark("m1 old", yA[0], 378, A[0], "intro: reworded"),
      mark("m3", yC, 430, C[0], "Postgres model 19 → 20"),
      mark("m1", yA[1], 482, A[0], "44 or 45 → 44, 45, and 46"),
      mark("m2", yB, 572, B[0], "44/45 → 44, 45, and 46"),
      s("rect", { class: "dds-miss", x: PX - 14, y: yB - 14, width: PW + 28, height: 28, rx: 6 }),
      mark("m1", yA[2], yA[2], A[0], "§55 upgrades: + 46"));

    const row = (cls, v, k, d) => h("li", { class: `dds-row ${cls}` }, h("span", { class: "v" }, v), h("span", { class: "k" }, k), h("span", { class: "d" }, d));
    const el = h("section", { class: "slide dds", "data-step": "0" },
      h("header", {},
        kicker("Server and data · Dashboard data-schema worker"),
        h("h2", {}, "Schema drift caught early is a one-line fix: two of three were exactly that"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["PRs opened", PRS.length], ["merged", PRS.length], ["lines changed", `+${ADD} −${DEL}`], ["h median to merge", median.toFixed(1)]] })),
      svg,
      h("ul", { class: "dds-facts" },
        row("r0", "2", "code facts the spec must repeat", "The worker reads versions from source, not from demo data, and may edit only the spec."),
        row("r1", "+10 −10", `#${A[0]}: three paragraphs gain v46`, `Merged in ${(hrs(A) * 60).toFixed(0)} min · ${days(A).toFixed(0)} days after the code shipped v46 (#${A[7]})`),
        row("r2", "+1 −1", `#${B[0]}: the paragraph #${A[0]} missed`, `Same worker, a week later · ${days(B).toFixed(0)} days after #${B[7]}`),
        row("r3", "+1 −1", `#${C[0]}: one table cell, 19 → 20`, `${hrs(C).toFixed(1)} h to merge · ${days(C).toFixed(0)} days after the Go bump (#${C[7]})`),
        row("r4", `${RUNS} runs`, `${OK_RUNS} succeeded · ${PRS.length} PRs · ${FAIL_ISSUES} failure issues`, "Runs are not work. No runtime test ran in the agent sandbox; whether the drift would have caused a bug is unknown.")),
      h("div", { class: "dds-ev" }, evidenceButton(evMiss), evidenceButton(evPg)),
      h("p", { class: "dds-foot" },
        `${PRS.length} of ${PRS.length} merged, +${ADD} −${DEL}, median ${median.toFixed(1)} h: `, h("b", {}, `${ONE_LINE} were one-line edits`), ", caught days, not releases, after the code moved."));

    const TOTAL = 4;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      "The code is the truth: IndexedDB accepts upgrades from versions 44, 45 and 46, and the Go model is version 20. A pre-agent step snapshots the browser versions from source; the worker compares code with the spec.",
      `#${A[0]}: three paragraphs of the spec still said 44 or 45; the worker added 46, ${days(A).toFixed(0)} days after the code did, and it merged in ten minutes.`,
      `#${B[0]}: a week later the same worker found the fourth paragraph #${A[0]} missed, and fixed one line.`,
      `#${C[0]}: the storage table still said the Postgres model was 19; the Go code had said 20 for ${days(C).toFixed(0)} days. One cell changed.`,
      `All three merged, +${ADD} −${DEL}, median ${median.toFixed(1)} hours. ${RUNS} runs, ${OK_RUNS} successful; runs are not work, and no runtime test proves a bug was avoided.`,
    ];
    return {
      id: "dashboard-data-schema",
      group: "server",
      el,
      notes: `What: Left, two version facts read from code; right of them, the dashboard data spec drawn to scale, with a mark wherever the data-schema worker edited it. Three PRs, all merged, +${ADD} −${DEL}, median ${median.toFixed(1)} hours.\nWhy: The spec repeats version numbers the code owns, and nobody re-reads a 5,500-line spec after a bump. The worker compares a generated contract with the spec and may only edit that one file. Its first fix missed a paragraph; its next run caught it.\nWhen: Use this pattern wherever docs restate values that code owns.\nMeasured: PRs titled [self-care:dashboard-data-schema], 2026-11-11 to 2026-12-11, snapshot 2026-12-11. ${RUNS} runs, ${OK_RUNS} successful, ${FAIL_ISSUES} failure issues, not counted as work. Small n; no runtime test ran, so an avoided bug is not claimed.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the dashboard data-schema worker opened ${PRS.length} pull requests against specs/dashboard-data.md and all merged (+${ADD} −${DEL}, median ${median.toFixed(1)} h). ${ONE_LINE} were one-line version corrections; the other added v46 to three paragraphs and missed a fourth, which the same worker fixed a week later.`,
        blocks: [
          { type: "table", caption: "Pull requests titled [self-care:dashboard-data-schema] (creation cohort, snapshot 2026-12-11)",
            columns: ["PR", "Hours to merge", "Lines", "Spec lines edited", "Days after the code changed"],
            rows: PRS.map(p => [`#${p[0]}`, hrs(p).toFixed(1), `+${p[3]} −${p[4]}`, p[6].join(", "), `${days(p).toFixed(1)} (#${p[7]})`]) },
          { type: "text", text: `#${A[0]} documented IndexedDB upgrades from version 46 in three paragraphs. #${B[0]} fixed a fourth paragraph that still said "44/45"; its PR body says #${A[0]} missed it. #${C[0]} changed the documented Go server canonical model version from 19 to 20, matching const SchemaVersion = 20 in server/internal/model/model.go.` },
          { type: "text", text: `Limits: three PRs is a small sample. ${RUNS} runs (${OK_RUNS} successful) and ${FAIL_ISSUES} run-failure issues are not counted as work. The PR bodies say focused tests could not run in the agent sandbox, and whether the drift would have caused a bug is unknown.` },
        ],
      },
      enter: dir => show(dir < 0 ? TOTAL : 0),
      still: () => show(TOTAL),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
