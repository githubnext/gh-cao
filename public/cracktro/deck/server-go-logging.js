// server-go-logging: the Go logging worker's 58 pull requests on one timeline lane, one open at a time.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/server-go-logging.md.
window.CracktroDeck.slide({
  id: "server-go-logging",
  css: `
    .sgl { color: #f0f6fc; }
    .sgl header { position: absolute; top: 64px; left: 110px; width: 1700px; }
    .sgl h2 { margin: 12px 0 18px; font: 750 62px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .sgl .ck-kicker { color: #58a6ff; }
    .sgl > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; }
    .sgl-cap { fill: #c9d1d9; font: 600 19px var(--mono); letter-spacing: .04em; }
    .sgl-cap b, .sgl-cap tspan.b { fill: #f0f6fc; font-weight: 800; }
    .sgl-track { fill: #0d1117aa; stroke: #30363d; stroke-width: 1.5; }
    .sgl-span { fill: #6e7681; stroke: #0d1117; stroke-width: 1.5; transition: fill .45s, opacity .45s, stroke .45s; }
    .sgl:not([data-step="0"]) .sgl-span.M { fill: #388bfd; }
    .sgl:not([data-step="0"]) .sgl-span.C { fill: #6e768140; stroke: #8b949e; stroke-dasharray: 4 3; }
    .sgl:not([data-step="0"]) .sgl-span.O { fill: none; stroke: #cae8ff; stroke-width: 2.5; }
    .sgl[data-step="3"] .sgl-span { opacity: .4; }
    .sgl[data-step="3"] .sgl-span.hot { opacity: 1; fill: #f0f6fc; }
    .sgl-pin { fill: none; stroke: #f0f6fc; stroke-width: 2; opacity: 0; transition: opacity .45s; }
    .sgl[data-step="3"] .sgl-pin { opacity: 1; }
    .sgl-tick { stroke: #30363d; stroke-width: 1.5; }
    .sgl-day { fill: #8b949e; font: 500 17px var(--mono); }
    .sgl-gap { fill: none; stroke: #cae8ff; stroke-width: 2; }
    .sgl-ann { fill: #c9d1d9; font: 450 21px var(--sans); }
    .sgl-ann tspan.b { fill: #f0f6fc; font-weight: 750; }
    .sgl-s1, .sgl-s2, .sgl-s3 { opacity: 0; transition: opacity .5s; }
    .sgl:not([data-step="0"]) .sgl-s1, .sgl[data-step="2"] .sgl-s2, .sgl[data-step="3"] .sgl-s2, .sgl[data-step="3"] .sgl-s3 { opacity: 1; }
    .sgl-sw { stroke-width: 1.6; }
    .sgl-sw.m { fill: #388bfd; stroke: #58a6ff; }
    .sgl-sw.c { fill: #6e768140; stroke: #8b949e; stroke-dasharray: 4 3; }
    .sgl-sw.o { fill: none; stroke: #cae8ff; stroke-width: 2.4; }
    .sgl-leg { fill: #c9d1d9; font: 500 19px var(--mono); }
    .sgl-src, .sgl-test { stroke-width: 1.6; transition: opacity .45s; }
    .sgl-src { fill: #388bfd; stroke: #58a6ff; }
    .sgl-test { fill: #0d419d; stroke: #58a6ff; }
    .sgl-tile.C .sgl-src, .sgl-tile.C .sgl-test { fill: none; stroke: #8b949e; stroke-dasharray: 4 3; }
    .sgl-tile.O .sgl-src, .sgl-tile.O .sgl-test { fill: none; stroke: #cae8ff; stroke-width: 2.4; }
    .sgl[data-step="3"] .sgl-tile { opacity: .35; }
    .sgl[data-step="3"] .sgl-tile.hot { opacity: 1; }
    .sgl-hot { fill: none; stroke: #f0f6fc; stroke-width: 2.5; }
    .sgl-pkg { fill: #c9d1d9; font: 550 16px var(--mono); }
    .sgl-pkg tspan.n { fill: #58a6ff; font-weight: 800; font-size: 22px; }
    .sgl-slot { fill: none; stroke: #6e7681; stroke-width: 1.6; stroke-dasharray: 5 4; }
    .sgl-slot.used { fill: #388bfd; stroke: #58a6ff; stroke-dasharray: none; }
    .sgl-slot.test { fill: #0d419d; stroke: #58a6ff; stroke-dasharray: none; }
    .sgl-slotl { fill: #f0f6fc; font: 600 16px var(--mono); }
    .sgl-slotl.dim { fill: #8b949e; font-weight: 500; }
    .sgl-ev { position: absolute; right: 110px; top: 196px; display: flex; gap: 12px; align-items: center; }
    .sgl-foot { position: absolute; left: 110px; right: 110px; top: 940px; margin: 0; color: #f0f6fc;
      font: 600 32px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .sgl-foot b { color: #58a6ff; }
    .sgl[data-step="3"] .sgl-foot { opacity: 1; transform: none; }
    body.light .sgl { color: #1f2328; }
    body.light .sgl .ck-kicker, body.light .sgl-foot b { color: #0969da; }
    body.light .sgl-cap, body.light .sgl-ann, body.light .sgl-pkg, body.light .sgl-leg { fill: #424a53; }
    body.light .sgl-cap tspan.b, body.light .sgl-ann tspan.b, body.light .sgl-slotl { fill: #1f2328; }
    body.light .sgl-pkg tspan.n { fill: #0969da; }
    body.light .sgl-day, body.light .sgl-slotl.dim { fill: #59636e; }
    body.light .sgl-track { fill: #f6f8fa; stroke: #d0d7de; }
    body.light .sgl-tick { stroke: #d0d7de; }
    body.light .sgl-span { fill: #8c959f; stroke: #f6f8fa; }
    body.light .sgl:not([data-step="0"]) .sgl-span.M { fill: #0969da; }
    body.light .sgl:not([data-step="0"]) .sgl-span.C { fill: #8c959f33; stroke: #6e7781; }
    body.light .sgl:not([data-step="0"]) .sgl-span.O { stroke: #0a3069; }
    body.light .sgl[data-step="3"] .sgl-span.hot { fill: #1f2328; }
    body.light .sgl-pin, body.light .sgl-hot, body.light .sgl-gap { stroke: #1f2328; }
    body.light .sgl-src, body.light .sgl-sw.m, body.light .sgl-slot.used { fill: #0969da; stroke: #0969da; }
    body.light .sgl-test, body.light .sgl-slot.test { fill: #b6e3ff; stroke: #0969da; }
    body.light .sgl-slot { stroke: #8c959f; }
    body.light .sgl-slot.test + .sgl-slotl, body.light .sgl-slotl.ontest { fill: #0a3069; }
    body.light .sgl-tile.C .sgl-src, body.light .sgl-tile.C .sgl-test { fill: none; stroke: #6e7781; }
    body.light .sgl-sw.c { fill: #8c959f33; stroke: #6e7781; }
    body.light .sgl-tile.O .sgl-src, body.light .sgl-tile.O .sgl-test, body.light .sgl-sw.o { fill: none; stroke: #0a3069; }
    body.light .sgl-foot { color: #1f2328; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // [PR, state M/C/O, opened, merged or closed (hours after 2026-11-11T00:00Z; open ends at snapshot), package].
    // Every PR changed exactly two files: one production .go file and one _test.go file in the same directory.
    const PRS = [
      [20616, "M", 19.73, 39.28, "adxtrace"], [20694, "C", 39.7, 48.85, "cao-dashboard"], [20743, "C", 49.12, 52.97, "cao-dashboard"],
      [20764, "C", 53.72, 53.86, "cao-dashboard"], [20782, "M", 54.57, 61.01, "cao-cli-quota"], [20802, "M", 61.45, 61.66, "cao-cli-quota"],
      [20804, "M", 62.06, 62.91, "cao-dashboard"], [20809, "M", 63.45, 64.2, "cao-cli-quota"], [20813, "M", 64.52, 66.07, "cao-cli-quota"],
      [20821, "C", 66.73, 68.72, "cao-dashboard"], [20843, "C", 69.05, 69.09, "cao-cli-relay"], [20849, "M", 69.43, 72.84, "cao-dashboard"],
      [20872, "M", 73.09, 88.54, "cao-dashboard"], [20912, "C", 89.03, 101.63, "cao-dashboard"], [20958, "M", 102.02, 105.23, "cao-dashboard"],
      [20965, "M", 105.45, 106.93, "cao-dashboard"], [20973, "M", 107.44, 109.26, "cao-dashboard"], [20981, "M", 109.69, 110.26, "cao-dashboard"],
      [20985, "M", 110.66, 116.09, "cao-dashboard"], [21007, "C", 116.7, 121.95, "cao-dashboard"], [21035, "M", 122.81, 129.24, "cao-cli-relay"],
      [21065, "M", 129.56, 145.2, "cao-dashboard"], [21113, "M", 145.69, 146.61, "cao-cli-relay"], [21117, "M", 147.06, 147.24, "cao-dashboard"],
      [21119, "M", 147.52, 151.84, "cao-dashboard"], [21133, "M", 152.07, 152.27, "cao-dashboard"], [21137, "C", 152.75, 174.79, "cao-webhook-gateway"],
      [21194, "C", 175.08, 175.36, "cliegress"], [21200, "C", 175.77, 231.89, "adxtrace"], [21316, "M", 232.48, 235.28, "cao-dashboard"],
      [21334, "M", 239.71, 241.39, "cao-dashboard"], [21339, "M", 241.72, 341.08, "adxtrace"], [21504, "M", 341.52, 342.76, "adxtrace"],
      [21510, "C", 343.09, 373.3, "adxtrace"], [21578, "M", 373.76, 381.33, "admission"], [21592, "M", 381.71, 382.5, "cliegress"],
      [21597, "M", 383.04, 399.48, "cao-dashboard"], [21632, "M", 399.73, 400.63, "cao-dashboard"], [21637, "M", 401.05, 401.2, "admission"],
      [21638, "M", 401.44, 404.49, "adxtrace"], [21646, "M", 404.73, 404.95, "adxtrace"], [21650, "M", 405.46, 407.06, "collect"],
      [21661, "M", 407.43, 407.69, "collect"], [21664, "M", 408.02, 408.47, "cao-dashboard"], [21673, "M", 409.17, 410.59, "admission"],
      [21991, "M", 468.61, 468.95, "admission"], [21994, "M", 469.49, 479.41, "collect"], [22022, "C", 479.69, 518.5, "collect"],
      [22112, "M", 519.13, 524.38, "cao-dashboard"], [22140, "M", 524.83, 525.44, "collect"], [22144, "M", 525.82, 535.11, "adxtrace"],
      [22167, "C", 535.33, 551.96, "collect"], [22332, "C", 672.76, 674.07, "cao-cli-relay"], [22346, "M", 674.5, 676.42, "cao-dashboard"],
      [22427, "M", 714.06, 721.49, "collect"], [22451, "M", 721.89, 723.35, "cao-dashboard"], [22456, "M", 723.61, 724.11, "collect"],
      [22459, "O", 724.52, 739.33, "adxingest"],
    ];
    const HOT = 21991;
    const merged = PRS.filter(p => p[1] === "M");
    const closed = PRS.filter(p => p[1] === "C").length;
    const open = PRS.filter(p => p[1] === "O").length;
    const hours = merged.map(p => p[3] - p[2]).sort((a, b) => a - b);
    const median = (hours[(hours.length - 1) >> 1] + hours[hours.length >> 1]) / 2;
    const under2 = hours.filter(x => x < 2).length;
    const overlaps = PRS.slice(1).filter((p, i) => p[2] < PRS[i][3]).length;

    // Timeline lane: Nov 11 00:00 to Dec 12 00:00 UTC across 1700px.
    const LX = 110, LW = 1700, LY = 336, LH = 80, SPAN = 744;
    const xt = t => LX + t / SPAN * LW;
    const DAYS = [["Nov 11", 0], ["Nov 18", 168], ["Nov 25", 336], ["Dec 2", 504], ["Dec 9", 672]];
    const gap = [551.96, 672.76];
    const hotPr = PRS.find(p => p[0] === HOT);
    const lane = s("g", {},
      s("text", { class: "sgl-cap", x: LX, y: LY - 18 },
        "EACH BAR = ONE PR, OPENED → MERGED OR CLOSED · ", s("tspan", { class: "b" }, `${overlaps} OVERLAPS`)),
      s("rect", { class: "sgl-track", x: LX, y: LY, width: LW, height: LH, rx: 8 }),
      ...PRS.map(([n, st, a, b]) => s("rect", { class: `sgl-span ${st}${n === HOT ? " hot" : ""}`,
        x: xt(a), y: LY + 10, width: Math.max(3, xt(b) - xt(a)), height: LH - 20, rx: 2 },
        s("title", {}, `#${n}: ${st === "M" ? "merged" : st === "C" ? "closed" : "open"} after ${(b - a).toFixed(1)} h`))),
      s("path", { class: "sgl-pin", d: `M${xt(hotPr[2]) + 1.5},${LY + LH + 2} V${LY + LH + 16}` }),
      ...DAYS.flatMap(([d, t]) => [
        s("line", { class: "sgl-tick", x1: xt(t), x2: xt(t), y1: LY + LH, y2: LY + LH + 10 }),
        s("text", { class: "sgl-day", x: xt(t) + 4, y: LY + LH + 30 }, d)]),
      s("g", { class: "sgl-s1" },
        s("path", { class: "sgl-gap", d: `M${xt(gap[0])},${LY - 6} v-10 H${xt(gap[1])} v10` }),
        s("text", { class: "sgl-ann", x: xt(gap[1]), y: LY - 28, "text-anchor": "end" },
          s("tspan", { class: "b" }, `${Math.round(gap[1] - gap[0])} h`), " none open · Dec 4–8 outage"),
        s("text", { class: "sgl-ann", x: LX, y: LY + LH + 76 },
          "median ", s("tspan", { class: "b" }, `${median.toFixed(1)} h`), " from open to merge · ",
          s("tspan", { class: "b" }, `${under2} of ${merged.length}`), " within 2 h"),
        s("g", { transform: `translate(${LX + LW - 560} ${LY + LH + 58})` },
          s("rect", { class: "sgl-sw m", x: 0, y: 2, width: 22, height: 18, rx: 3 }),
          s("text", { class: "sgl-leg", x: 32, y: 18 }, `${merged.length} merged`),
          s("rect", { class: "sgl-sw c", x: 190, y: 2, width: 22, height: 18, rx: 3 }),
          s("text", { class: "sgl-leg", x: 222, y: 18 }, `${closed} closed`),
          s("rect", { class: "sgl-sw o", x: 380, y: 2, width: 22, height: 18, rx: 3 }),
          s("text", { class: "sgl-leg", x: 412, y: 18 }, `${open} open`))));

    // Package grid: one tile per PR, production file over its test, four tiles high.
    const CLUSTERS = [
      { label: "cao-dashboard", pkgs: ["cao-dashboard"] },
      { label: "collect", pkgs: ["collect"] },
      { label: "adxtrace", pkgs: ["adxtrace"] },
      { label: "admission", pkgs: ["admission"] },
      { label: "cli-relay", pkgs: ["cao-cli-relay"] },
      { label: "cli-quota", pkgs: ["cao-cli-quota"] },
      { label: "3 more", pkgs: ["cliegress", "adxingest", "cao-webhook-gateway"] },
    ];
    const TW = 40, CH = 25, TH = CH * 2 + 3, GX = 110, GY = 600, ROWS = 4;
    const PK_PITCH = 54, PK_ROW = 60, PK_GAP = 70;
    const tiles = [], pkgLabels = [];
    let cx = GX;
    CLUSTERS.forEach(c => {
      const members = PRS.filter(p => c.pkgs.includes(p[4]));
      members.forEach(([n, st, , , pkg], k) => {
        const x = cx + Math.floor(k / ROWS) * PK_PITCH, y = GY + (k % ROWS) * PK_ROW;
        tiles.push(s("g", { class: `sgl-tile ${st}${n === HOT ? " hot" : ""}`, transform: `translate(${x} ${y})` },
          s("title", {}, `#${n} · ${pkg} · ${st === "M" ? "merged" : st === "C" ? "closed" : "open"} · 1 source file + 1 test`),
          s("rect", { class: "sgl-src", x: 0, y: 0, width: TW, height: CH, rx: 4 }),
          s("rect", { class: "sgl-test", x: 0, y: CH + 3, width: TW, height: CH, rx: 4 }),
          n === HOT ? s("rect", { class: "sgl-hot sgl-s3", x: -6, y: -6, width: TW + 12, height: TH + 12, rx: 8 }) : null));
      });
      const by = GY + (ROWS - 1) * PK_ROW + TH + 26;
      pkgLabels.push(s("text", { class: "sgl-pkg", x: cx, y: by }, s("tspan", { class: "n" }, String(members.length))),
        s("text", { class: "sgl-pkg", x: cx, y: by + 22 }, c.label));
      cx += Math.ceil(members.length / ROWS) * PK_PITCH - (PK_PITCH - TW) + PK_GAP;
    });

    // Key tile: what the contract allowed against what #21991 (and every PR) used.
    const KX = 1300, KY = 600, SW = 116, SG = 12;
    const key = s("g", { class: "sgl-s3" },
      s("text", { class: "sgl-cap", x: KX, y: KY - 22 }, "CONTRACT ALLOWED ", s("tspan", { class: "b" }, "4"), " · #21991 USED ", s("tspan", { class: "b" }, "1")),
      ...[0, 1, 2, 3].map(i => s("rect", { class: `sgl-slot${i === 0 ? " used" : ""}`, x: KX + i * (SW + SG), y: KY, width: SW, height: 64, rx: 6 })),
      s("text", { class: "sgl-slotl", x: KX + SW / 2, y: KY + 38, "text-anchor": "middle" }, "policy.go"),
      ...[1, 2, 3].map(i => s("text", { class: "sgl-slotl dim", x: KX + i * (SW + SG) + SW / 2, y: KY + 38, "text-anchor": "middle" }, "unused")),
      s("rect", { class: "sgl-slot test", x: KX, y: KY + 76, width: 4 * SW + 3 * SG, height: 46, rx: 6 }),
      s("text", { class: "sgl-slotl ontest", x: KX + 18, y: KY + 106 }, "policy_readiness_test.go"),
      s("text", { class: "sgl-ann", x: KX, y: KY + 162 },
        s("tspan", { class: "b" }, "3"), " log calls · merged in ", s("tspan", { class: "b" }, "20 min")));

    const gate = { evidence: { kind: "yaml", title: "self-care-server-go-logging.md · skip-if-match",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-server-go-logging.md?plain=1#L30", first: 30, mark: [30, 30],
      file: ".github/workflows/self-care-server-go-logging.md",
      note: "Before the agent starts, the run is skipped while any PR from this worker is still open: one in flight, never two.",
      lines: ["  skip-if-match: 'is:pr is:open \"gh-aw-workflow-id: self-care-server-go-logging\" in:body'"] } }.evidence;
    const contract = { evidence: { kind: "markdown", title: "self-care-server-go-logging.md · change contract",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-server-go-logging.md?plain=1#L158-L164", first: 158, mark: [158, 159],
      file: ".github/workflows/self-care-server-go-logging.md",
      note: "The contract allows up to four production files per PR; every one of the 58 used exactly one plus its test.",
      lines: [
        "1. Refactor one cohesive behavior only. Keep public APIs stable and touch at most four production Go files in one package plus focused `_test.go` files in that package.",
        "2. Use `github.com/githubnext/gh-cao/server/internal/logger`; reuse an existing package logger or add one predictable `cao:<package>` namespace. Add at most three log calls at meaningful operation boundaries or state transitions, never in per-record, polling, retry, or other hot loops.",
        "3. Logging must be disabled by default and only observe already-computed scalar metadata. Never log secrets, tokens, credentials, authorization data, cookies, headers, request or response bodies, raw records, repository contents, user-authored text, full URLs, stack traces, or unconstrained error messages.",
        "4. Logging must not change control flow, mutate state, perform I/O beyond the logger call, add timers, catch or suppress errors, or compute expensive metadata solely for logging.",
        "5. Add focused unit tests for the refactored behavior and important error or boundary cases. Use real concrete values and standard-library facilities such as temporary directories, buffers, and `httptest` only when they exercise the actual production boundary. Do not use mock frameworks, generated mocks, hand-written mocks, fakes, stubs, monkey patches, or expectation-based test doubles.",
        "6. Prefer same-package tests when needed to exercise an unexported unit. Do not weaken, remove, skip, or broadly rewrite existing tests. Do not add dependencies, edit generated files, change external behavior, or combine unrelated cleanup.",
        "7. Every pull request must include both a production refactor that uses the logging package and new or materially expanded unit tests. If either part cannot be justified for the same behavior, advance the rotation and call `noop`.",
      ] } }.evidence;
    const example = { evidence: {
      kind: "pull", title: "#21991 [self-care:server-go-logging] Extract admission policy readiness validation with diagnostic logging",
      href: "https://github.com/githubnext/gh-cao/pull/21991", first: 1,
      lines: ["`FilePolicy.ValidateCurrent` in `server/internal/admission` now delegates to small, directly testable helpers, and the readiness outcome is observable through the existing `cao:admission` debug logger. Behavior is unchanged."],
      outcome: "Merged 2026-11-30 · 20 min after opening · +160 −10 in 2 files",
      note: "policy.go plus policy_readiness_test.go: one source file, one test, three log calls.",
      source: { kind: "yaml", title: "self-care-server-go-logging.md · safe-outputs",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-server-go-logging.md?plain=1#L101-L113", first: 101, mark: [106, 113],
        file: ".github/workflows/self-care-server-go-logging.md",
        note: "One draft PR per run, Go files under server/ only; protected files fall back to an issue instead.",
        lines: [
          "safe-outputs:",
          "  create-pull-request:",
          "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          "    title-prefix: \"[self-care:server-go-logging] \"",
          "    labels: [self-care, self-care:server-go-logging]",
          "    draft: true",
          "    max: 1",
          "    expires: 7d",
          "    if-no-changes: ignore",
          "    protected-files: fallback-to-issue",
          "    max-patch-files: 8",
          "    allowed-files:",
          "      - \"server/**/*.go\"",
        ] } } }.evidence;

    const el = h("section", { class: "slide sgl", "data-step": "0" },
      h("header", {},
        kicker("Server and data · Go server logging worker"),
        h("h2", {}, "One logging PR at a time: 58 in a month, none overlapping"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["PRs opened", PRS.length], ["merged", merged.length], ["h median to merge", median.toFixed(1)]] })),
      h("div", { class: "sgl-ev" }, evidenceButton(gate), evidenceButton(contract), evidenceButton(example)),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": `Timeline of ${PRS.length} pull requests from the Go server logging worker, ${overlaps} overlapping: ${merged.length} merged with a median of ${median.toFixed(1)} hours, ${closed} closed, ${open} open; below, the same ${PRS.length} as tiles of one source file over one test, grouped by package.` },
        lane,
        s("g", { class: "sgl-s2" },
          s("text", { class: "sgl-cap", x: GX, y: GY - 22 }, "THE SAME 58 BY PACKAGE · EACH TILE = ", s("tspan", { class: "b" }, "1 .go FILE"), " OVER ", s("tspan", { class: "b" }, "ITS TEST")),
          ...tiles, ...pkgLabels),
        key),
      h("p", { class: "sgl-foot" },
        "The contract allowed four files a PR; it sent ", h("b", {}, "one and its test"), ", 58 times."));

    const TOTAL = 3;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      `${PRS.length} pull requests on one lane, each a bar from opened to merged or closed: ${overlaps} overlap, so only one was ever open at a time.`,
      `${merged.length} merged, ${closed} closed, ${open} open; median ${median.toFixed(1)} h to merge, ${under2} of ${merged.length} within two hours; a ${Math.round(gap[1] - gap[0])}-hour gap with none open spans the Dec 4 to 8 orchestrator outage.`,
      `The same ${PRS.length} grouped by package: every one is one production Go file over its test; 26 changed the dashboard command, 8 each the collector and ADX trace packages.`,
      "#21991: the contract allowed four production files; it used one, policy.go, and its test, with three log calls, merged in 20 minutes. Every PR had that shape.",
    ];
    return {
      id: "server-go-logging",
      group: "server",
      el,
      notes: `What: The Go server logging worker opened ${PRS.length} draft pull requests in the month, one at a time; ${merged.length} merged with a median of ${median.toFixed(1)} hours, and every one changed exactly one production Go file and one test.\nWhy: Its skip-if-match gate holds the next run while a PR from this worker is open, and its contract allows up to four production files; the worker always chose one, so each review stayed small.\nWhen: The ${Math.round(gap[1] - gap[0])}-hour gap from Dec 3 to Dec 9 coincides with the Dec 4 to 8 orchestrator outage, when no worker ran; the 14 closed PRs were all closed within 56 hours.\nMeasured: PRs titled [self-care:server-go-logging] created 2026-11-11 to 2026-12-11 (creation cohort), files from GitHub, snapshot 2026-12-11. Not counted as output: 150 issues from this worker closed as not planned (likely protected-file fallbacks) and 1,705 runs, mostly no-ops. Whether the logs help in incidents is unmeasured.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the Go server logging worker opened ${PRS.length} pull requests one at a time, none overlapping; each changed one production Go file and one test; ${merged.length} merged (median ${median.toFixed(1)} h to merge), ${closed} closed, ${open} open.`,
        blocks: [
          { type: "table", caption: "Pull requests by changed package (creation cohort, snapshot 2026-12-11)", columns: ["Package", "PRs", "Merged"],
            rows: [...new Set(PRS.map(p => p[4]))].map(pkg => [pkg, PRS.filter(p => p[4] === pkg).length, PRS.filter(p => p[4] === pkg && p[1] === "M").length])
              .sort((a, b) => b[1] - a[1]) },
          { type: "text", text: `Every PR changed exactly 2 files. Merged PRs added 4,406 and removed 478 lines. ${under2} of ${merged.length} merged within 2 hours. Gaps between one PR closing and the next opening ranged from 12 minutes (median 24 minutes) to 121 hours (Dec 3 to Dec 9). 150 issues labelled for this worker were closed as not planned and are not counted as work.` },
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
