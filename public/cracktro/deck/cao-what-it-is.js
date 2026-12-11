// CAO: what it is (product band): Router / hub fan-out from one control repository to the repositories it enrolls.
// Measured 2026-11-11..2026-12-11, snapshot 2026-12-11; refresh plan: refresh/cao-what-it-is.md.
window.CracktroDeck.slide({
  id: "cao-what-it-is",
  css: `
    .cwi { --ac: #79c0ff; color: #f0f6fc; }
    .cwi header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .cwi h2 { margin: 14px 0 0; max-width: 1640px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .cwi .cwi-map { position: absolute; left: 110px; top: 262px; width: 1700px; height: 650px; overflow: visible; }
    .cwi text { fill: #c9d1d9; font: 500 21px var(--sans); }
    .cwi .t-k { fill: #8b949e; font: 600 15px var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .cwi .t-s { fill: #8b949e; font: 500 18px var(--sans); }
    .cwi .t-m { fill: #f0f6fc; font: 600 21px var(--mono); }
    .cwi .t-r { fill: #f0f6fc; font: 650 24px var(--mono); }
    .cwi .t-big { fill: #f0f6fc; font: 750 60px var(--mono); letter-spacing: -.02em; }
    .cwi text.cwi-ac { fill: #79c0ff; }
    .cwi .zone { fill: #0d1117b3; stroke: #8b949e55; stroke-width: 2; transition: stroke .5s, filter .5s; }
    .cwi .zone.hub { stroke: #4493f899; }
    .cwi .zone.rev { stroke-dasharray: 10 8; }
    .cwi .zone.ghost { fill: none; stroke: #8b949e44; stroke-dasharray: 4 10; }
    .cwi .fm-out { --c: #79c0ff; }
    .cwi .fm-out.rev { --c: #8b949e; }
    .cwi .stop { stroke: #8b949e; stroke-width: 4; stroke-linecap: round; }
    .cwi .flow { fill: none; stroke: #79c0ff; stroke-width: 4; stroke-dasharray: 14 12; stroke-linecap: round; }
    .cwi .halt { fill: none; stroke: #8b949e; stroke-width: 3; stroke-dasharray: 6 8; }
    .cwi .seg { transform-box: fill-box; transform-origin: left; transform: scaleX(0); transition: transform 1s cubic-bezier(.2,.7,.2,1); }
    .cwi.b4 .seg { transform: scaleX(1); }
    .cwi .seg.m { fill: #79c0ff; } .cwi .seg.c { fill: #6e7681; } .cwi .seg.o { fill: #c9d1d9; }
    .cwi .s1, .cwi .s2, .cwi .s3, .cwi .s4 { opacity: 0; transition: opacity .6s, transform .6s; }
    .cwi .s4 { transform: translateY(10px); }
    .cwi.b1 .s1, .cwi.b2 .s2, .cwi.b3 .s3, .cwi.b4 .s4 { opacity: 1; transform: none; }
    .cwi.b4 .zone.live { stroke: #79c0ff; filter: drop-shadow(0 0 14px #388bfd66); }
    .cwi.b4 .dim { opacity: .45; }
    .cwi .dim { transition: opacity .6s; }
    .cwi .hov { cursor: help; }
    .cwi .cwi-ev { position: absolute; left: 1080px; top: 900px; display: flex; gap: 12px; align-items: center; font: 500 17px var(--sans); color: #8b949e; opacity: 0; pointer-events: none; transition: opacity .5s; }
    .cwi.b4 .cwi-ev { opacity: 1; pointer-events: auto; }
    .cwi .ck-measured { position: absolute; left: 110px; top: 944px; }
    body.light .cwi { color: #1f2328; }
    body.light .cwi text { fill: #424a53; }
    body.light .cwi .t-k, body.light .cwi .t-s { fill: #59636e; }
    body.light .cwi :is(.t-m, .t-r, .t-big) { fill: #1f2328; }
    body.light .cwi text.cwi-ac { fill: #0969da; }
    body.light .cwi .zone { fill: #ffffffcc; stroke: #d0d7de; }
    body.light .cwi .zone.hub { stroke: #0969da88; }
    body.light .cwi .zone.ghost { fill: none; stroke: #8c959f88; }
    body.light .cwi.b4 .zone.live { stroke: #0969da; filter: drop-shadow(0 0 10px #0969da33); }
    body.light .cwi .fm-out { --c: #0969da; }
    body.light .cwi .fm-out.rev { --c: #59636e; }
    body.light .cwi .fm-out rect { fill: #ffffff; }
    body.light .cwi .fm-out :is(path, use, svg) { fill: #0550ae; }
    body.light .cwi .fm-out.rev :is(path, use, svg) { fill: #59636e; }
    body.light .cwi .flow { stroke: #0969da; }
    body.light .cwi :is(.halt, .stop) { stroke: #8c959f; }
    body.light .cwi .seg.m { fill: #0969da; } body.light .cwi .seg.c { fill: #8c959f; } body.light .cwi .seg.o { fill: #424a53; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const { aw } = window.CracktroDeck;
    const W = "created 2026-11-11..2026-12-11 · snapshot 2026-12-11";
    const hov = (cmd, ...kids) => s("g", { class: "hov" }, s("title", {}, `${cmd} · ${W}`), ...kids);

    const EV_POLICY = { evidence: { kind: "yaml", title: "cao.json enrolls three targets: one live, two review", file: ".github/workflows/cao.json",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/cao.json?plain=1#L400-L414", first: 400, mark: [406, 407],
      lines: ['      "self-care": {', '        "mode": "review",', '        "max-repositories": 1,', '        "rollout-percent": 100,',
        '        "icon": "check-circle",', '        "targets": {', '          "githubnext/gh-cao": {', '            "mode": "live"',
        "          },", '          "githubnext/gh-aw-wizard": {', '            "mode": "review"', "          },",
        '          "githubnext/gh-aw-workshop": {', '            "mode": "review"', "          }"],
      note: "A repository that is not named here is not a target. The campaign default is review; only gh-cao is marked live." } };
    const EV_ORCH = { evidence: { kind: "markdown", title: "The orchestrator selects only the live target", file: ".github/workflows/self-care.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L109-L111", first: 109, mark: [109],
      lines: ["This operation is exclusively for `githubnext/gh-cao`. Select that repository only when its precomputed candidate mode is `live`. Treat every other repository and every non-live candidate as ineligible, regardless of apparent need, and record the skip reason in the standard report. Never promote a `review` candidate to `live`.",
        "", "The single eligible repository contains the documentation site and dashboard maintained by the SelfCare workers. Do not discover, rank, or dispatch work to any other repository."],
      note: "Runs every 20 minutes. Most runs find nothing new to do; a run is not output." } };
    const EV_WORKER = { evidence: { kind: "yaml", title: "A worker proposes one draft pull request; it cannot merge", file: ".github/workflows/self-care-server-go-logging.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-server-go-logging.md?plain=1#L101-L113", first: 101, mark: [106, 107],
      lines: ["safe-outputs:", "  create-pull-request:",
        "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        '    title-prefix: "[self-care:server-go-logging] "', "    labels: [self-care, self-care:server-go-logging]", "    draft: true", "    max: 1", "    expires: 7d",
        "    if-no-changes: ignore", "    protected-files: fallback-to-issue", "    max-patch-files: 8", "    allowed-files:", '      - "server/**/*.go"'],
      note: "One of the 22 self-care workers. Each one does a single job and writes only through declared safe outputs." } };
    const EV_README = { evidence: { kind: "markdown", title: "What CAO does not replace", file: "README.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/README.md?plain=1#L12-L16", first: 12, mark: [14, 16],
      lines: ["Central Agentic Ops (CAO) brings GitHub Agentic Workflow runs, costs, and",
        "outcomes into one dashboard, then adds policy-governed execution when you are",
        "ready. It operates from a control repository across explicitly enrolled",
        "repositories. CAO does not replace repository permissions, branch protection,",
        "or human review."] } };
    const EV_PR = { evidence: { kind: "pull", title: "A self-care draft asks a maintainer to review it",
      href: "https://github.com/githubnext/gh-cao/pull/22456", first: 1, mark: [3],
      lines: ["Refactors `NativeLifecycleService.Refresh` in `server/internal/collect` into three small, testable helpers and adds opt-in debug logging, with no change in behavior.", "", "**Action:** A maintainer should review `server/internal/collect/lifecycle_refresh.go`; accept if `go -C server vet ./...` and `go -C server test ./...` pass and the diff only extracts the cutoff, target-scope and authoritative-source checks."],
      note: "Opened as a draft by the worker 2026-12-11 03:36Z; marked ready 04:06Z and merged by a person account. All 175 merged self-care PRs in the creation cohort were merged by person accounts, never by the agent." } };

    const ROWS = [120, 290, 460];
    const GHOST = 592;
    const PORT = [560, 300];
    const HUB = [[175, "file", "cao.json", "names targets · review or live", EV_POLICY.evidence],
      [305, "stopwatch", "self-care orchestrator", "every 20 min · picks live targets", EV_ORCH.evidence],
      [435, "package", "22 workers", "one job each · draft PRs only", EV_WORKER.evidence]];
    const fan = y => `M${PORT[0]} ${PORT[1]} C630 ${PORT[1]} 630 ${y} 700 ${y}`;

    const flow = s("path", { class: "flow", d: `${fan(ROWS[0])} L762 ${ROWS[0]}` });
    const map = aw.svg({ cls: "cwi-map", viewBox: "0 0 1700 650", label: "Hub and spokes: the control repository githubnext/gh-cao holds cao.json, the self-care orchestrator and 22 workers. It enrolls three repositories: gh-cao itself is live and receives draft pull requests that people review and merge; gh-aw-wizard and gh-aw-workshop are review and receive nothing; any repository not named in cao.json has no connection. Each enrolled repository keeps its own permissions, branch protection and human review." },
      s("defs", {}, aw.arrows("cwi")),
      // hub
      s("g", { class: "dim" },
        s("rect", { class: "zone hub", x: 0, y: 40, width: PORT[0], height: 585, rx: 26 }),
        s("text", { class: "t-k cwi-ac", x: 30, y: 82 }, "control repository"),
        s("text", { class: "t-r", x: 30, y: 116 }, "githubnext/gh-cao"),
        ...HUB.map(([y, icon, t, sub, evidence]) => s("g", {},
          aw.box({ cls: "on", x: 70, y, icon, evidence }),
          s("text", { class: "t-m", x: 126, y: y - 4 }, t),
          s("text", { class: "t-s", x: 126, y: y + 24 }, sub))),
        s("line", { class: "halt", x1: 70, y1: 205, x2: 70, y2: 275 }),
        s("line", { class: "halt", x1: 70, y1: 335, x2: 70, y2: 405 }),
        s("text", { class: "t-s", x: 30, y: 560 }, "one place to read, change and review"),
        s("text", { class: "t-s", x: 30, y: 586 }, "where agents may act")),
      // targets (step 1)
      s("g", { class: "s1" },
        s("rect", { class: "zone live", x: 850, y: 40, width: 850, height: 165, rx: 26 }),
        aw.box({ cls: "on", x: 908, y: ROWS[0], icon: "repo" }),
        s("text", { class: "t-r", x: 960, y: 84 }, "githubnext/gh-cao"),
        s("text", { class: "t-s", x: 960, y: 110 }, "enrolls itself, live"),
        ...[["githubnext/gh-aw-wizard", ROWS[1]], ["githubnext/gh-aw-workshop", ROWS[2]]].map(([repo, y]) => s("g", {},
          s("rect", { class: "zone rev", x: 850, y: y - 75, width: 850, height: 150, rx: 26 }),
          aw.box({ cls: "rev", x: 908, y, icon: "repo" }),
          s("text", { class: "t-r", x: 960, y: y - 20 }, repo),
          s("text", { class: "t-s", x: 960, y: y + 8 }, "enrolled in review"))),
        s("rect", { class: "zone ghost", x: 850, y: GHOST - 38, width: 850, height: 76, rx: 22 }),
        s("text", { class: "t-s", x: 885, y: GHOST + 7 }, "any repository not named in cao.json: no connection, never discovered")),
      // wires (step 2)
      s("g", { class: "s2" },
        s("circle", { cx: PORT[0], cy: PORT[1], r: 8, fill: "#79c0ff" }),
        flow,
        aw.wire({ d: `M818 ${ROWS[0]} L862 ${ROWS[0]}`, prefix: "cwi", color: "b" }),
        ...ROWS.slice(1).map(y => s("g", {},
          s("path", { class: "halt", d: fan(y) }),
          s("line", { class: "stop", x1: 702, y1: y - 18, x2: 702, y2: y + 18 }))),
        ...[["live", ROWS[0], " cwi-ac"], ["not dispatched", ROWS[1], ""], ["not dispatched", ROWS[2], ""]].map(([t, y, c]) =>
          s("text", { class: `t-k${c}`, x: 640, y: y - 26 }, t))),
      // gates (step 3)
      s("g", { class: "s3" },
        aw.box({ cls: "on", x: 790, y: ROWS[0], icon: "lock", evidence: EV_README.evidence }),
        ...ROWS.slice(1).map(y => aw.box({ cls: "rev", x: 790, y, icon: "lock" })),
        s("text", { class: "t-k", x: 790, y: 26, "text-anchor": "middle" }, "repo rules"),
        s("text", { class: "t-s", x: 1665, y: 26, "text-anchor": "end" }, "each lock: the repository’s own permissions, branch protection and human review")),
      // counts (step 4)
      s("g", { class: "s4" },
        hov("gh api -X GET search/issues -f q='repo:githubnext/gh-cao is:pr label:self-care created:2026-11-11..2026-12-11' --jq .total_count",
          s("text", { class: "t-big cwi-ac", x: 1670, y: 102, "text-anchor": "end" }, "223")),
        s("text", { class: "t-m", x: 1545, y: 74, "text-anchor": "end" }, "self-care PRs, all"),
        s("text", { class: "t-m", x: 1545, y: 100, "text-anchor": "end" }, "drafts by workers"),
        hov("gh api graphql search 'repo:githubnext/gh-cao is:pr label:self-care created:2026-11-11..2026-12-11', per PR state and mergedBy.__typename",
          s("rect", { class: "seg m", x: 1080, y: 132, width: 438, height: 20, rx: 3 }),
          s("rect", { class: "seg c", x: 1520, y: 132, width: 110, height: 20, rx: 3 }),
          s("rect", { class: "seg o", x: 1632, y: 132, width: 10, height: 20, rx: 2 })),
        s("text", { class: "t-s", x: 1080, y: 180 }, "175 merged, every one by a person"),
        s("text", { class: "t-s", x: 1642, y: 180, "text-anchor": "end" }, "44 closed · 4 open"),
        ...ROWS.slice(1).map(y => hov("gh api -X GET search/issues -f q='repo:<repo> self-care created:2026-11-11..2026-12-11' --jq .total_count (public repository; label and title variants)",
          s("text", { class: "t-big", x: 1670, y: y + 22, "text-anchor": "end" }, "0"),
          s("text", { class: "t-s", x: 1615, y: y + 8, "text-anchor": "end" }, "self-care PRs or issues"),
          s("text", { class: "t-s", x: 1615, y: y + 34, "text-anchor": "end" }, "review targets receive nothing")))));

    const el = h("section", { class: "slide cwi" },
      h("header", {},
        kicker("The product · what CAO is"),
        h("h2", {}, "One control repository governs agentic work across the repositories you enroll")),
      map,
      h("div", { class: "cwi-ev" }, h("span", {}, "one merged draft, 2026-12-11"), evidenceButton(EV_PR.evidence)),
      measured({ window: "self-care PRs, 2026-11-11 → 2026-12-11", snapshot: "2026-12-11", values: [["gh-cao live", "223"], ["merged by people", "175"], ["review targets", "0"]] }));

    const LAST = 4;
    let beat = 0, still = false;
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); for (let i = 1; i <= LAST; i++) el.classList.toggle(`b${i}`, beat >= i); };
    return {
      group: "product",
      notes: "What: CAO runs from one control repository. In SelfCare, githubnext/gh-cao holds cao.json, an orchestrator and 22 workers, and enrolls three repositories: itself live, two in review.\n" +
        "Why: Authority stays where it was. Workers only open drafts; each repository's permissions, branch protection and human review still decide.\n" +
        "When: Of 223 self-care PRs created 2026-11-11 to 2026-12-11 (snapshot 2026-12-11), people merged 175, 44 closed and 4 stayed open; the review targets got none.",
      el,
      enter: dir => { still = false; go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; go(LAST); flow.style.strokeDashoffset = "0"; },
      tick: time => {
        if (still || beat < 2 || window.CracktroDeck.reducedMotion()) return;
        flow.style.strokeDashoffset = String(-(time / 30) % 26);
      },
    };
  },
});
