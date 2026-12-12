// database-architecture: trace across panels, from one guide claim through two contradicting specs to an 11-file fix.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/database-architecture.md.
window.CracktroDeck.slide({
  id: "database-architecture",
  css: `
    .dba { color: #f0f6fc; }
    .dba header { position: absolute; top: 60px; left: 110px; width: 1700px; }
    .dba h2 { margin: 12px 0 14px; max-width: 1560px; font: 750 56px/1.05 var(--display, var(--sans)); letter-spacing: -.03em; }
    .dba .ck-kicker { color: #58a6ff; }
    .dba-p { position: absolute; top: 318px; height: 486px; box-sizing: border-box; padding: 18px 22px; border: 1.5px solid #30363d;
      border-radius: 16px; background: #0d1117cc; opacity: .28; transition: opacity .5s, border-color .5s; }
    .dba-p.a { left: 110px; width: 500px; }
    .dba-p.b { left: 690px; width: 580px; }
    .dba-p.c { left: 1350px; width: 460px; }
    .dba[data-step="0"] .dba-p.a, .dba[data-step="1"] .dba-p.a, .dba[data-step="2"] .dba-p.a,
    .dba:not([data-step="0"]) .dba-p.b, .dba[data-step="3"] .dba-p.c, .dba[data-step="4"] .dba-p { opacity: 1; }
    .dba[data-step="0"] .dba-p.a { border-color: #58a6ff; }
    .dba-cap { margin: 0 0 12px; color: #8b949e; font: 650 17px/1.2 var(--mono); letter-spacing: .12em; text-transform: uppercase; }
    .dba-cap b { color: #58a6ff; font-weight: 750; }
    .dba-file { margin: 0 0 6px; color: #8b949e; font: 550 17px/1.25 var(--mono); }
    .dba-card { position: relative; border: 1.5px solid #30363d; border-radius: 12px; padding: 14px 16px; background: #161b22; }
    .dba-card + .dba-card { margin-top: 14px; }
    .dba-q { margin: 0; color: #e6edf3; font: 500 23px/1.3 var(--sans); }
    .dba-q.claim { font-size: 27px; font-weight: 600; }
    .dba-q.small { color: #c9d1d9; font-size: 19px; }
    .dba-p.c .dba-card { padding: 10px 14px; }
    .dba-p.c .dba-card + .dba-card { margin-top: 10px; }
    .dba-rule { margin: 0; color: #c9d1d9; font: 500 19px/1.45 var(--mono); }
    .dba-rule b { color: #cae8ff; font-weight: 700; }
    .dba-tag { display: inline-block; margin-top: 10px; padding: 3px 12px; border-radius: 999px; font: 700 16px/1.3 var(--mono);
      letter-spacing: .06em; text-transform: uppercase; opacity: 0; transition: opacity .45s; }
    .dba-tag.ok { color: #0d1117; background: #58a6ff; }
    .dba-tag.no { color: #f0883e; border: 1.5px dashed #f0883e; }
    .dba:not([data-step="0"]) .dba-tag.ok, .dba[data-step="2"] .dba-tag.no, .dba[data-step="3"] .dba-tag.no,
    .dba[data-step="4"] .dba-tag.no { opacity: 1; }
    .dba-card.b2 { opacity: .35; transition: opacity .45s, border-color .45s; }
    .dba[data-step="2"] .dba-card.b2, .dba[data-step="3"] .dba-card.b2, .dba[data-step="4"] .dba-card.b2 { opacity: 1; border-color: #f0883e; border-style: dashed; }
    .dba-ne { position: absolute; left: 935px; top: 519px; width: 54px; height: 54px; border-radius: 50%; display: grid; place-items: center;
      background: #0d1117; border: 2px solid #f0883e; color: #f0883e; font: 800 34px/1 var(--sans); opacity: 0; transform: scale(.4);
      transition: opacity .4s, transform .5s cubic-bezier(.3,1.5,.5,1); }
    .dba[data-step="2"] .dba-ne, .dba[data-step="3"] .dba-ne, .dba[data-step="4"] .dba-ne { opacity: 1; transform: none; }
    .dba-ev { position: absolute; right: 12px; top: 10px; }
    .dba-ev button { transform: scale(.82); transform-origin: top right; }
    .dba-c1 { transition: border-color .45s; }
    .dba[data-step="3"] .dba-c1 { border-color: #58a6ff; }
    .dba-c2 { opacity: 0; transform: translateY(14px); transition: opacity .5s, transform .5s; }
    .dba[data-step="4"] .dba-c2 { opacity: 1; transform: none; border-color: #58a6ff; }
    .dba-who { margin: 0 0 4px; color: #58a6ff; font: 700 18px/1.3 var(--mono); }
    .dba-who span { color: #8b949e; font-weight: 550; }
    .dba-bars { display: grid; grid-template-columns: 182px 1fr; column-gap: 10px; row-gap: 2px; margin-top: 8px; }
    .dba-bars .n { color: #8b949e; font: 500 14px/15px var(--mono); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .dba-bars .n.sp { color: #f0883e; }
    .dba-bars .t { position: relative; height: 15px; }
    .dba-bars .t i { position: absolute; left: 0; top: 3px; height: 9px; width: var(--w); border-radius: 3px; background: #388bfd;
      transform-origin: left; transform: scaleX(0); transition: transform .5s cubic-bezier(.3,1.2,.4,1); transition-delay: calc(.25s + var(--i) * 55ms); }
    .dba-bars .t i.sp { background: #f0883e; }
    .dba-bars .t em { position: absolute; top: 0; left: calc(var(--w) + 6px); color: #8b949e; font: 500 13px/15px var(--mono); font-style: normal;
      opacity: 0; transition: opacity .3s calc(.6s + var(--i) * 55ms); }
    .dba[data-step="4"] .dba-bars .t i { transform: none; }
    .dba[data-step="4"] .dba-bars .t em { opacity: 1; }
    .dba-wires { position: absolute; inset: 0; width: 1920px; height: 1080px; pointer-events: none; }
    .dba-w { fill: none; stroke-width: 3; stroke-dasharray: 600; stroke-dashoffset: 600; transition: stroke-dashoffset .8s ease-out; }
    .dba-w.ok { stroke: #58a6ff; }
    .dba-w.no { stroke: #f0883e; stroke-dasharray: 9 7; stroke-dashoffset: 0; opacity: 0; transition: opacity .5s; }
    .dba:not([data-step="0"]) .dba-w.w1 { stroke-dashoffset: 0; }
    .dba[data-step="2"] .dba-w.w2, .dba[data-step="3"] .dba-w.w2, .dba[data-step="4"] .dba-w.w2 { opacity: 1; animation: dba-march 1.2s linear infinite; }
    .dba[data-step="3"] .dba-w.w3, .dba[data-step="4"] .dba-w.w3 { stroke-dashoffset: 0; }
    @keyframes dba-march { to { stroke-dashoffset: -32; } }
    .dba-stamps { position: absolute; left: 110px; top: 826px; width: 1700px; display: flex; gap: 14px; align-items: stretch;
      opacity: 0; transition: opacity .5s .35s; }
    .dba[data-step="4"] .dba-stamps { opacity: 1; }
    .dba-st { flex: 1; border: 1.5px solid #30363d; border-radius: 10px; padding: 8px 14px; color: #8b949e; font: 500 16px/1.3 var(--mono); }
    .dba-st b { display: block; color: #c9d1d9; font: 700 19px/1.3 var(--sans); }
    .dba-st.hi { border-color: #f0883e; }
    .dba-st.hi b { color: #f0f6fc; }
    .dba-st.med { flex: .8; border-style: dashed; }
    .dba-lim { position: absolute; left: 110px; top: 922px; width: 1700px; margin: 0; color: #8b949e; font: 450 21px/1.4 var(--sans);
      opacity: 0; transition: opacity .5s .55s; }
    .dba[data-step="4"] .dba-lim { opacity: 1; }
    .dba-lim b { color: #c9d1d9; font-weight: 650; }
    @media (prefers-reduced-motion: reduce) { .dba-w.w2 { animation: none !important; } }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // Creation cohort: PRs created 2026-11-11..2026-12-11 titled [self-care:database-architecture] (snapshot 2026-12-11T19:20Z).
    // [number, state, createdAt, mergedAt, additions, deletions, changedFiles, label]
    const PRS = [
      [20834, "merged", "2026-11-13T20:26:21Z", "2026-11-13T20:43:12Z", 15, 3, 1, "query-cache keying"],
      [21426, "merged", "2026-11-23T08:32:42Z", "2026-11-24T19:43:36Z", 101, 156, 11, "snapshot publication conflict"],
      [22156, "merged", "2026-12-03T03:20:08Z", "2026-12-03T12:32:01Z", 33, 23, 1, "Azure mapping labels"],
      [22446, "merged", "2026-12-11T01:16:56Z", "2026-12-11T01:33:13Z", 9, 7, 1, "capacity envelope"],
    ];
    const RUNS = 35, OK_RUNS = 26, FAIL_ISSUES = 8;
    // #21426 commit 2, "Remove obsolete Actions snapshot publication guidance": [file, additions, deletions, isSpec]
    const C2 = [
      ["specs/server-ingestion.md", 23, 26, true], ["specs/dashboard-data.md", 17, 32, true], ["specs/value.md", 6, 8, true],
      ["ARCHITECTURE.md", 16, 25], ["docs/operational-value.md", 12, 37], ["docs/dashboard-data-architecture.md", 14, 25],
      ["docs/deployment-topology.md", 4, 4], ["docs/dashboard-data-ingestion.md", 2, 2], ["docs/deployment.md", 2, 2],
      ["docs/operational-value-how-to.md", 2, 2], ["docs/deployment-azure.md", 1, 1],
    ];
    const C1 = { files: 1, add: 22, del: 12 };
    const hrs = p => (Date.parse(p[3]) - Date.parse(p[2])) / 3.6e6;
    const merged = PRS.filter(p => p[1] === "merged");
    const sorted = merged.map(hrs).sort((a, b) => a - b);
    const median = sorted.length % 2 ? sorted[(sorted.length - 1) / 2] : (sorted[sorted.length / 2 - 1] + sorted[sorted.length / 2]) / 2;
    const c2add = C2.reduce((n, f) => n + f[1], 0), c2del = C2.reduce((n, f) => n + f[2], 0);
    const maxLines = Math.max(...C2.map(f => f[1] + f[2]));
    const conflict = PRS.find(p => p[0] === 21426);

    const limitEv = { evidence: {
      kind: "yaml", title: "self-care-database-architecture.md · safe-outputs",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-database-architecture.md?plain=1#L97-L109", first: 97, mark: [103, 107, 108, 109], file: ".github/workflows/self-care-database-architecture.md",
      note: "One draft PR per run, at most one file, and only the architecture guide.",
      lines: [
        "safe-outputs:",
        "  create-pull-request:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[self-care:database-architecture] \"",
        "    labels: [self-care, self-care:database-architecture]",
        "    draft: true",
        "    max: 1",
        "    if-no-changes: ignore",
        "    fallback-as-issue: false",
        "    protected-files: blocked",
        "    max-patch-files: 1",
        "    allowed-files:",
        "      - \"docs/dashboard-data-architecture.md\"",
      ],
    } }.evidence;
    const specA = { evidence: {
      kind: "markdown", title: "specs/server-ingestion.md §2 · Profiles (frozen SHA 9edb6bb)",
      href: "https://github.com/githubnext/gh-cao/blob/9edb6bbeff137ad4f9832902f67dc8f5e88bf13a/specs/server-ingestion.md?plain=1#L57-L61", first: 57, mark: [59, 60],
      file: "specs/server-ingestion.md", note: "This spec says the default Actions profile publishes a snapshot, as the guide did.",
      lines: [
        "CAO defines two acquisition profiles.",
        "",
        "- The **Actions profile** is the default. Activity publishes an immutable",
        "  snapshot directory, and the server ingests it. It is specified by",
        "  `specs/server-ingestion.md` and is unaffected by this document.",
      ],
    } }.evidence;
    const specB = { evidence: {
      kind: "markdown", title: "specs/dashboard-data.md §3.2.1 (frozen SHA 9edb6bb)",
      href: "https://github.com/githubnext/gh-cao/blob/9edb6bbeff137ad4f9832902f67dc8f5e88bf13a/specs/dashboard-data.md?plain=1#L503-L507", first: 503, mark: [506],
      file: "specs/dashboard-data.md", note: "At the same commit, this spec says no Actions workflow publishes that snapshot.",
      lines: [
        "Native and JavaScript snapshot acquisition SHALL have no default Pages source.",
        "An explicit `DASHBOARD_DATA_URL` or URL argument SHALL name an operational",
        "`payload-hashes.json` directly, not a site root or directory-discovery endpoint.",
        "No Actions workflow publishes an operational snapshot artifact; native",
        "`gh cao dashboard` collection ingests real evidence into PostgreSQL. This contract does not introduce a hosted export API.",
      ],
    } }.evidence;
    const pullEv = { evidence: {
      kind: "pull", title: "#21426 [self-care:database-architecture] Qualify Actions-profile snapshot publication in data architecture guide",
      href: "https://github.com/githubnext/gh-cao/pull/21426", first: 3,
      lines: [
        "The data architecture guide stated as fact that the default Actions profile publishes an immutable dashboard artifact. The authoritative sources disagree, so this PR makes the conflict explicit rather than silently choosing one side. It does not change any specification, source, or policy.",
        "",
        "**Action:** Human maintainer review of the source conflict below. Decide whether the Actions-profile snapshot is specified to exist (and where it is published) or whether the specification should be updated to match the direct-manifest and native-collection path.",
      ],
      outcome: "Merged 2026-11-24 · 35.2 h after opening · +101 −156 in 11 files across 2 commits",
      note: "The worker flagged the conflict and asked; the second commit, outside its one-file limit, resolved it.",
      source: {
        kind: "markdown", title: "self-care-database-architecture.md · evidence review",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-database-architecture.md?plain=1#L166-L172", first: 166, mark: [170, 171, 172], file: ".github/workflows/self-care-database-architecture.md",
        note: "The prompt forbids silently reconciling contradictory sources.",
        lines: [
          "3. Inspect at most 30 relevant implementation/test files under",
          "   `dashboard/site/src/data/`, `server/internal/`, `server/spec/`,",
          "   `server/aspire/`, `server/azure/` and `activity/`",
          "   to verify material changed claims. Trace consumer, owned contract, adapter",
          "   and regression tests before describing a boundary. Normative conflicts",
          "   remain explicit qualifications; do not silently reconcile contradictory",
          "   retention/version statements or invent a policy.",
        ],
      },
    } }.evidence;

    const panelA = h("div", { class: "dba-p a" },
      h("p", { class: "dba-cap" }, h("b", {}, "1 "), "The guide said"),
      h("p", { class: "dba-file" }, "docs/dashboard-data-architecture.md"),
      h("div", { class: "dba-card" },
        h("p", { class: "dba-q claim" }, "The default Actions profile publishes an immutable dashboard artifact."),
        h("p", { class: "dba-file", style: { margin: "10px 0 0" } }, "stated as fact")),
      h("div", { class: "dba-card" },
        h("div", { class: "dba-ev" }, evidenceButton(limitEv)),
        h("p", { class: "dba-who" }, "The worker's write limit"),
        h("p", { class: "dba-rule" }, "max-patch-files: ", h("b", {}, "1")),
        h("p", { class: "dba-rule" }, "allowed: ", h("b", {}, "this guide only")),
        h("p", { class: "dba-rule" }, "specs, code, policy: ", h("b", {}, "never"))));
    const panelB = h("div", { class: "dba-p b" },
      h("p", { class: "dba-cap" }, h("b", {}, "2 "), "Its sources, one frozen commit"),
      h("div", { class: "dba-card b1" },
        h("div", { class: "dba-ev" }, evidenceButton(specA)),
        h("p", { class: "dba-file" }, "specs/server-ingestion.md §2"),
        h("p", { class: "dba-q" }, "“Activity publishes an immutable snapshot directory, and the server ingests it.”"),
        h("span", { class: "dba-tag ok" }, "agrees with the guide")),
      h("div", { class: "dba-card b2", style: { marginTop: "48px" } },
        h("div", { class: "dba-ev" }, evidenceButton(specB)),
        h("p", { class: "dba-file" }, "specs/dashboard-data.md §3.2.1"),
        h("p", { class: "dba-q" }, "“No Actions workflow publishes an operational snapshot artifact.”"),
        h("span", { class: "dba-tag no" }, "contradicts it")));
    const panelC = h("div", { class: "dba-p c" },
      h("p", { class: "dba-cap" }, h("b", {}, "3 "), "One PR, two commits"),
      h("div", { class: "dba-card dba-c1" },
        h("div", { class: "dba-ev" }, evidenceButton(pullEv)),
        h("p", { class: "dba-who" }, "#21426 · worker ", h("span", {}, `${C1.files} file +${C1.add} −${C1.del}`)),
        h("p", { class: "dba-q small" }, "Picked no side: marked the step “publication conflict” and asked a human to decide.")),
      h("div", { class: "dba-card dba-c2" },
        h("p", { class: "dba-who" }, "follow-up ", h("span", {}, `${C2.length} files +${c2add} −${c2del}`)),
        h("p", { class: "dba-q small" }, "Removed the obsolete guidance; specs in orange."),
        h("div", { class: "dba-bars", role: "img",
          "aria-label": `Lines changed per file by the follow-up commit: ${C2.map(f => `${f[0]} ${f[1] + f[2]}`).join(", ")}` },
          ...C2.flatMap((f, i) => [
            h("span", { class: `n${f[3] ? " sp" : ""}` }, f[0].replace(/^docs\//, "").replace(/\.md$/, "")),
            h("span", { class: "t" },
              h("i", { class: f[3] ? "sp" : "", style: { "--w": `${Math.round((f[1] + f[2]) / maxLines * 180)}px`, "--i": i } }),
              h("em", { style: { "--w": `${Math.round((f[1] + f[2]) / maxLines * 180)}px`, "--i": i } }, String(f[1] + f[2]))),
          ]))));

    const wires = s("svg", { class: "dba-wires", viewBox: "0 0 1920 1080", "aria-hidden": "true" },
      s("path", { class: "dba-w ok w1", d: "M610 470 C650 470 650 440 690 440" }),
      s("path", { class: "dba-w no w2", d: "M610 470 C650 470 650 668 690 668" }),
      s("path", { class: "dba-w ok w3", d: "M989 546 C1180 546 1180 420 1350 420" }));

    const stamp = p => h("div", { class: `dba-st${p[0] === 21426 ? " hi" : ""}` },
      h("b", {}, `#${p[0]} · merged · ${hrs(p).toFixed(1)} h`), `${p[6]} file${p[6] > 1 ? "s" : ""} · ${p[7]}`);

    const el = h("section", { class: "slide dba", "data-step": "0" },
      h("header", {},
        kicker("Server and data · self-care-database-architecture"),
        h("h2", {}, "A one-file docs worker caught two specs contradicting each other; the fix touched 11 files"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["PRs opened", PRS.length], ["merged", merged.length], ["h median to merge", median.toFixed(1)]] })),
      panelA, panelB, panelC, wires,
      h("div", { class: "dba-ne", "aria-label": "contradiction" }, "≠"),
      h("div", { class: "dba-stamps" }, ...PRS.map(stamp),
        h("div", { class: "dba-st med" }, h("b", {}, `median ${median.toFixed(1)} h`), `${merged.length} of ${PRS.length} merged, 0 closed`)),
      h("p", { class: "dba-lim" },
        h("b", {}, `${OK_RUNS} of ${RUNS} runs succeeded and ${PRS.length} opened a PR`), "; the rest found nothing material, and ",
        `${FAIL_ISSUES} failures filed issues. The follow-up commit is outside the worker's one-file limit, so it is not the worker's work.`));

    const TOTAL = 4;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      "The architecture guide stated that the default Actions profile publishes an immutable dashboard artifact. The worker that maintains it may change only that one file.",
      "The worker checks the claim against its sources at one frozen commit: the server-ingestion spec agrees.",
      "The dashboard-data spec, at the same commit, says no Actions workflow publishes that artifact. The sources contradict each other.",
      "The worker's PR picked no side: it marked the step as a publication conflict and asked a human to decide, as its prompt requires.",
      `A follow-up commit on the same PR removed the obsolete guidance from ${C2.length} files, three specs among them; it merged after ${hrs(conflict).toFixed(1)} hours. All ${PRS.length} of the worker's PRs merged, median ${median.toFixed(1)} hours.`,
    ];
    return {
      id: "database-architecture",
      group: "server",
      el,
      notes: `What: The database-architecture worker keeps one cloud-architect guide accurate and may change only that file. It opened ${PRS.length} PRs in the month and all ${merged.length} merged, median ${median.toFixed(1)} hours.\nWhy: In #21426, checking the guide's claim that the default Actions profile publishes a snapshot artifact, it found specs/server-ingestion.md and specs/dashboard-data.md contradicting each other at the same commit. Its prompt says conflicts stay explicit, so it picked no side and asked a maintainer to decide.\nWhen: A follow-up commit on the same PR removed the obsolete guidance from ${C2.length} files, three specs included, and it merged ${hrs(conflict).toFixed(1)} hours after opening. That commit exceeds the worker's one-file limit, so it is not the worker's output.\nMeasured: PRs titled [self-care:database-architecture] created 2026-11-11 to 2026-12-11, file counts from GitHub, snapshot 2026-12-11. ${RUNS} runs, ${OK_RUNS} successful, and ${FAIL_ISSUES} run-failure issues are not output; four PRs is a small sample.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the database-architecture worker opened ${PRS.length} pull requests against the data architecture guide and all ${merged.length} merged, median ${median.toFixed(1)} hours. In #21426 it found that specs/server-ingestion.md and specs/dashboard-data.md disagreed, at the same commit, on whether the default Actions profile publishes a snapshot artifact; it marked the conflict for a human instead of choosing, and a follow-up commit on the PR removed the obsolete guidance from ${C2.length} files, three specs included.`,
        blocks: [
          { type: "table", caption: "Pull requests titled [self-care:database-architecture] (creation cohort, snapshot 2026-12-11)",
            columns: ["PR", "Outcome", "Hours open", "Lines", "Files", "Change"],
            rows: PRS.map(p => [`#${p[0]}`, p[1], hrs(p).toFixed(1), `+${p[4]} −${p[5]}`, String(p[6]), p[7]]) },
          { type: "text", text: "The trace: the guide stated as fact that the default Actions profile publishes an immutable dashboard artifact. specs/server-ingestion.md §2 agreed (\"Activity publishes an immutable snapshot directory, and the server ingests it\"); specs/dashboard-data.md §3.2.1 at the same commit said \"No Actions workflow publishes an operational snapshot artifact\". The worker, limited to one file, qualified the guide (+22 −12) and asked a maintainer to decide." },
          { type: "table", caption: "#21426 follow-up commit: lines changed per file",
            columns: ["File", "Added", "Removed"], rows: C2.map(f => [f[0], String(f[1]), String(f[2])]) },
          { type: "text", text: `Limits: ${OK_RUNS} of ${RUNS} runs succeeded and ${FAIL_ISSUES} run failures filed issues; runs are not work. Four PRs is a small sample. The follow-up commit exceeds the worker's one-file limit, so it is not the worker's output; its author is not shown.` },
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
