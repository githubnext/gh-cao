// self-care-hand-offs (results band, Establisher): swimlane hand-off loop worker -> draft PR -> human review,
// then the fate of every self-care draft opened in the window, split by merge speed.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T18:49Z); refresh plan: ../refresh/self-care-hand-offs.md.
window.CracktroDeck.slide({
  id: "self-care-hand-offs",
  css: `
    .sch { color: #f0f6fc; }
    .sch header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .sch h2 { margin: 14px 0 0; max-width: 1500px; font: 750 60px/1.02 var(--display, var(--sans)); letter-spacing: -.03em; }
    .sch .sch-map { position: absolute; left: 110px; top: 262px; width: 1700px; height: 600px; overflow: visible; }
    .sch text { fill: #c9d1d9; font: 500 21px var(--sans); }
    .sch .lane { fill: #ffffff08; stroke: #ffffff14; stroke-width: 1; }
    .sch .t-k { fill: #8b949e; font: 600 16px var(--mono); letter-spacing: .12em; text-transform: uppercase; }
    .sch .t-n { fill: #f0f6fc; font: 750 26px var(--mono); }
    .sch .t-big { fill: #aff5b4; font: 800 56px var(--display, var(--sans)); letter-spacing: -.03em; }
    .sch .t-m { fill: #c9d1d9; font: 500 19px var(--mono); }
    .sch .t-s { fill: #8b949e; font: 500 18px var(--sans); }
    .sch .fm-out { --c: #3fb950; }
    .sch .fm-wire.g { stroke: #3fb950; }
    .sch .fm-wire.hot { opacity: 1; stroke-width: 3; }
    .sch .fade { opacity: 0; transition: opacity .55s; }
    .sch .wk { fill: #30363d; transition: fill .5s; }
    .sch:not([data-beat="0"]) .wk.dr, .sch[data-beat="0"] .wk.dr { fill: #3fb950; }
    .sch .wk.is { fill: #484f58; }
    .sch .seg { transform-box: fill-box; transform-origin: left; transform: scaleX(0); transition: transform .8s cubic-bezier(.2,.7,.2,1), fill .5s, opacity .5s; }
    .sch .seg.m { fill: #3fb950; } .sch .seg.c { fill: #6e7681; } .sch .seg.o { fill: none; stroke: #c9d1d9; stroke-width: 2; }
    .sch[data-beat="1"] .seg, .sch[data-beat="2"] .seg, .sch[data-beat="3"] .seg { transform: none; }
    .sch .spd { opacity: 0; transition: opacity .5s; }
    .sch .spd.s0 { fill: #aff5b4; } .sch .spd.s1 { fill: #7ee787; } .sch .spd.s2 { fill: #3fb950; } .sch .spd.s3 { fill: #238636; }
    .sch[data-beat="2"] .spd, .sch[data-beat="3"] .spd { opacity: 1; }
    .sch .gap { stroke: #0d1117; stroke-width: 3; }
    .sch .med { stroke: #f0f6fc; stroke-width: 3; }
    .sch .med-l { fill: #f0f6fc; font: 700 22px var(--mono); }
    .sch[data-beat="1"] .b1, .sch[data-beat="2"] .b1, .sch[data-beat="3"] .b1 { opacity: 1; }
    .sch[data-beat="2"] .b2, .sch[data-beat="3"] .b2 { opacity: 1; }
    .sch[data-beat="3"] .b3 { opacity: 1; }
    .sch[data-beat="2"] .b1.mute, .sch[data-beat="3"] .b1.mute { opacity: .45; }
    .sch .loopw { stroke: #3fb950; stroke-dasharray: 8 7; }
    .sch .pkt { fill: #aff5b4; opacity: 0; filter: drop-shadow(0 0 6px #3fb950); }
    .sch .sch-note { position: absolute; left: 110px; right: 110px; top: 878px; display: flex; gap: 16px; align-items: center;
      color: #c9d1d9; font: 500 22px/1.3 var(--sans); opacity: 0; transition: opacity .55s; }
    .sch .sch-note b { color: #f0f6fc; }
    .sch .sch-src { color: #7ee787; white-space: nowrap; }
    .sch[data-beat="3"] .sch-note { opacity: 1; }
    .sch .ck-measured { position: absolute; left: 110px; top: 950px; }
    body.light .sch .fm-out rect, body.light .sch .fm-pill rect { fill: #ffffff; }
    body.light .sch .fm-out :is(path, use, svg) { fill: #1a7f37; }
    body.light .sch .fm-pill text, body.light .sch .t-n, body.light .sch .med-l { fill: #1f2328; }
    body.light .sch text, body.light .sch .t-m { fill: #3d444d; }
    body.light .sch .t-k, body.light .sch .t-s { fill: #59636e; }
    body.light .sch .t-big { fill: #1a7f37; }
    body.light .sch .lane { fill: #1f232808; stroke: #1f232814; }
    body.light .sch .med { stroke: #1f2328; }
    body.light .sch .gap { stroke: #ffffff; }
    body.light .sch .wk { fill: #d0d7de; } body.light .sch .wk.dr { fill: #1a7f37; } body.light .sch .wk.is { fill: #8c959f; }
    body.light .sch .seg.o { stroke: #3d444d; }
    body.light .sch .seg.m { fill: #2da44e; }
    body.light .sch .spd.s0 { fill: #aceebb; } body.light .sch .spd.s1 { fill: #6fdd8b; } body.light .sch .spd.s2 { fill: #2da44e; } body.light .sch .spd.s3 { fill: #116329; }
    body.light .sch .sch-note, body.light .sch .sch-note b { color: #1f2328; }
    body.light .sch .sch-src { color: #1a7f37; }
  `,
  build: ({ h, s, kicker, measured }) => {
    const { aw } = window.CracktroDeck;
    const COHORT = "https://github.com/githubnext/gh-cao/pulls?q=is%3Apr+label%3Aself-care+created%3A2026-11-11..2026-12-11";

    // Lanes: worker agent / draft PR / human review.
    const LA = [0, 170], LB = [186, 356], LC = [372, 600];
    const X0 = 780, X1 = 1700, U = (X1 - X0) / 223;
    const OUT = [["m", 175], ["c", 44], ["o", 4]];
    const SPEED = [["s0", 50, "under 1 h"], ["s1", 51, "1–4 h"], ["s2", 65, "4–24 h"], ["s3", 9, "over a day"]];
    const MED = X0 + 87 * U; // 88th of 175 merge times, 2.94 h
    const BY = 446, BH = 52;

    let x = X0;
    const segs = OUT.map(([k, n]) => { const r = s("rect", { class: `seg ${k}`, x: x + (k === "o" ? 1 : 0), y: BY, width: n * U - (k === "o" ? 2 : 0), height: BH, rx: 3 }); x += n * U; return r; });
    x = X0;
    const spd = SPEED.map(([k, n, t], i) => {
      const g = s("g", {}, s("rect", { class: `spd ${k}`, x, y: BY, width: n * U, height: BH }),
        i ? s("line", { class: "gap spd", x1: x, x2: x, y1: BY, y2: BY + BH }) : null,
        s("text", { class: "t-m fade b2", x: i === 3 ? x : x + 8, y: BY - 14 }, `${n} · ${t}`));
      x += n * U; return g;
    });
    const workers = Array.from({ length: 22 }, (_, i) => s("rect", { class: i < 19 ? "wk dr" : "wk is", x: X0 + i * 42, y: 54, width: 34, height: 34, rx: 7 }));

    const map = aw.svg({ cls: "sch-map", viewBox: "0 0 1700 600", label: "Swimlanes: a SelfCare worker opens a labelled draft PR, a human reviewer decides; of 223 drafts opened in 31 days, 175 merged (half within 2.9 hours), 44 closed, 4 open" },
      s("defs", {}, aw.arrows("sch")),
      s("rect", { class: "lane", x: -20, y: LA[0], width: 1740, height: LA[1] - LA[0], rx: 16 }),
      s("rect", { class: "lane", x: -20, y: LB[0], width: 1740, height: LB[1] - LB[0], rx: 16 }),
      s("rect", { class: "lane", x: -20, y: LC[0], width: 1740, height: LC[1] - LC[0], rx: 16 }),
      s("text", { class: "t-k", x: 0, y: LA[0] + 30 }, "worker agent"),
      s("text", { class: "t-k", x: 0, y: LB[0] + 30 }, "draft PR · GitHub"),
      s("text", { class: "t-k", x: 0, y: LC[0] + 30 }, "human review"),
      // hand-off wires
      aw.wire({ id: "schW0", d: "M340 92 C400 92 420 276 512 276", prefix: "sch" }),
      aw.wire({ id: "schW1", d: "M588 276 C660 276 640 482 694 482", prefix: "sch", color: "b" }),
      s("path", { id: "schW2", class: "fm-wire loopw fade b3", d: "M720 520 C520 590 120 600 70 430 C40 330 60 200 96 128", "marker-end": "url(#schP)" }),
      aw.agent({ id: "schAgent", cls: "on", x: 130, y: 92, w: 210, label: "SelfCare worker", evidence: { kind: "yaml", title: "A worker may only open a draft PR, labelled with its name", file: ".github/workflows/self-care-dashboard-debug-logging.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-debug-logging.md?plain=1#L101-L108", first: 101, mark: [105, 106],
        lines: ["safe-outputs:", "  create-pull-request:",
          "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          "    title-prefix: \"[self-care:debug-logging] \"", "    labels: [self-care, self-care:dashboard-debug-logging]", "    draft: true", "    max: 1", "    expires: 7d"],
        note: "19 of the 22 SelfCare workers declare create-pull-request with draft: true and a self-care:<worker> label; dashboard-review, docs-build-time-investigator and documentation-discoverability file issues only." } }),
      aw.box({ id: "schPr", cls: "on", x: 550, y: 276, icon: "pr", evidence: { kind: "pull", title: "#22328 [self-care:specs-maintainer] Specify trusted proxy CIDR admission for rate limiting", href: "https://github.com/githubnext/gh-cao/pull/22328", first: 1,
        lines: ["`specs/server-rate-limiting.md` §4 was silent on how the trusted proxy boundary is configured. This PR specifies the `CAO_TRUSTED_PROXY_CIDRS` admission rules, including the Azure Container Apps reserved ingress ranges the server now accepts.",
          "", "**Action:** Review the specification changes and merge only when each cited merged pull request supports the correction."],
        outcome: "Merged · 2.9 h after opening",
        note: "Timeline: opened as a draft with both labels 00:40 UTC Dec 9; marked ready for review 01:03; merged 03:37. A median hand-off." } }),
      s("text", { class: "t-s", x: 550, y: 346, "text-anchor": "middle" }, "draft · labelled"),
      aw.maintainer({ id: "schRev", cls: "on", x: 730, y: 482, w: 0, evidence: { kind: "markdown", title: "The agent never merges; the decision stays with a person", file: ".github/workflows/self-care-dashboard-debug-logging.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-debug-logging.md?plain=1#L159", first: 159,
        lines: ["Call `noop` exactly once when no actionable candidate exists, evidence is insufficient, the required change exceeds the allowed boundary, or validation fails. Do not create more than one pull request, merge it, or modify an existing contributor pull request."] } }),
      s("text", { class: "t-s", x: 730, y: 548, "text-anchor": "middle" }, "merge or close"),
      s("g", { class: "fade b3" },
        aw.box({ id: "schHold", cls: "on", x: 200, y: 276, icon: "lock", evidence: { kind: "yaml", title: "One open draft per worker: the next one waits for a decision", file: ".github/workflows/self-care-dashboard-debug-logging.md", href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-dashboard-debug-logging.md?plain=1#L30", first: 30,
        lines: ["  skip-if-match: 'is:pr is:open \"gh-aw-workflow-id: self-care-dashboard-debug-logging\" in:body'"],
        note: "Every SelfCare worker carries the same skip-if-match on its own open PR, so a dispatch is skipped until the reviewer merges or closes the previous draft." } }),
        s("text", { class: "t-m", x: 250, y: 252 }, "skip-if-match:"),
        s("text", { class: "t-m", x: 250, y: 280 }, "one open draft"),
        s("text", { class: "t-m", x: 250, y: 308 }, "per worker")),
      // lane A: the 22 workers
      ...workers,
      s("text", { class: "t-m", x: X0, y: 128 }, "19 of 22 workers may only open drafts"),
      s("text", { class: "t-s", x: X1, y: 128, "text-anchor": "end" }, "3 file issues only"),
      // lane B: drafts opened
      s("text", { class: "t-big", x: X0, y: 290 }, "223"),
      s("text", { class: "t-m", x: X0 + 120, y: 262 }, "drafts opened in 31 days"),
      s("text", { class: "t-s", x: X0 + 120, y: 292 }, "each labelled self-care + self-care:<worker>"),
      // lane C: outcomes
      ...segs, ...spd,
      s("g", { class: "fade b1 mute" },
        s("text", { class: "t-n", x: X0, y: BY + BH + 36 }, "175 merged"),
        s("text", { class: "t-n", x: X0 + 175 * U + 6, y: BY + BH + 36 }, "44 closed")),
      s("text", { class: "t-s fade b1", x: X1, y: BY + BH + 72, "text-anchor": "end" }, "4 open"),
      s("g", { class: "fade b2" },
        s("line", { class: "med", x1: MED, x2: MED, y1: BY - 4, y2: BY + BH + 50 }),
        s("text", { class: "med-l", x: MED + 10, y: BY + BH + 70 }, "median 2.9 h"),
        s("text", { class: "t-s", x: MED + 190, y: BY + BH + 70 }, "p25 0.9 h · p75 8.5 h")),
      s("text", { class: "t-k fade b1", x: X0, y: LC[0] + 30 }, "fate of every draft opened · 1 px ≈ 0.24 PR"));
    const pkts = Array.from({ length: 3 }, () => { const c = s("circle", { class: "pkt", r: 8 }); map.append(c); return c; });

    const el = h("section", { class: "slide sch", "data-beat": "0" },
      h("header", {},
        kicker("Results · SelfCare hand-offs"),
        h("h2", {}, "Humans merge agent drafts in a median three hours")),
      map,
      h("div", { class: "sch-note" }, h("a", { class: "sch-src", href: COHORT }, "223-PR query"),
        h("span", {}, h("b", {}, "Merged is not adopted:"), " no revert scan yet, closures are not classified by reason, and labels are a lower bound.")),
      measured({ window: "2026-11-11..2026-12-11", snapshot: "2026-12-11", values: [["drafts opened", "223"], ["merged", "175"], ["closed", "44"], ["median to merge", "2.9 h"]] }));

    const LAST = 3;
    const STEPS = [
      "A SelfCare worker can only open a draft pull request, labelled with its name; 19 of 22 workers do, 3 file issues only.",
      "Of 223 self-care drafts opened in 31 days, reviewers merged 175 and closed 44; 4 were still open at the snapshot.",
      "Half the merges came within 2.9 hours of opening: 50 within an hour, 9 took more than a day.",
      "Each decision frees the worker: skip-if-match holds every worker to one open draft. Merged is not adopted; no revert scan yet.",
    ];
    let beat = 0, still = false;
    const wires = ["schW0", "schW1", "schW2"].map(id => map.querySelector(`#${id}`));
    const show = () => {
      el.dataset.beat = String(beat);
      wires[0].classList.toggle("hot", beat === 0 || beat === 3);
      wires[1].classList.toggle("hot", beat === 1 || beat === 3);
      wires[2].classList.toggle("hot", beat === 3);
    };
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); show(); };
    return {
      group: "results",
      el,
      notes: "What: Every SelfCare change reaches the repository the same way: a worker opens a draft PR labelled with its own name, and a person decides.\n" +
        "Why: The worker's safe outputs allow only a draft and forbid merging, so review is the only path to main.\n" +
        "When: Use this when deciding whether a worker can propose another change or is waiting on review.\n" +
        "Peak: Of 223 drafts opened in the month, 175 were merged and half of those within 2.9 hours of opening; only 9 waited more than a day.\n" +
        "Release: skip-if-match keeps one open draft per worker, so each merge or close is what lets that worker propose again. Merged is not the same as adopted: nothing here checks for later reverts, and the 44 closures are not classified.\n" +
        "Measured: GitHub search, PRs labelled self-care created 2026-11-11..2026-12-11, snapshot 2026-12-11T18:49Z: 223 opened, 175 merged, 44 closed unmerged, 4 open; created-to-merged hours for the 175: p25 0.9, median 2.9, p75 8.5.",
      reading: {
        summary: "From 2026-11-11 to 2026-12-11 SelfCare workers opened 223 labelled draft PRs; reviewers merged 175 (median 2.9 hours after opening), closed 44, and 4 were open at the snapshot.",
        blocks: [
          { type: "table", caption: "Fate of self-care PRs opened 2026-11-11..2026-12-11 (snapshot 2026-12-11)", columns: ["Outcome", "PRs"],
            rows: [["merged within 1 h", 50], ["merged in 1–4 h", 51], ["merged in 4–24 h", 65], ["merged after more than a day", 9], ["closed unmerged", 44], ["open", 4]] },
          { type: "text", text: "19 of 22 workers may open only draft PRs labelled self-care and self-care:<worker>, never merge them, and hold at most one open draft each (skip-if-match). Merged is not adopted: no revert scan; closures are not classified." },
        ],
      },
      enter: dir => { still = false; go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      describe: k => STEPS[k],
      still: () => { still = true; go(LAST); pkts.forEach(p => { p.style.opacity = "0"; }); },
      tick: time => {
        if (still) return;
        const live = !window.CracktroDeck.reducedMotion();
        const route = beat === 3 ? wires : beat === 1 ? [wires[1]] : beat === 0 ? [wires[0]] : [];
        pkts.forEach((p, i) => {
          const w = route[i];
          if (!live || !w) { if (p.style.opacity !== "0") p.style.opacity = "0"; return; }
          const u = ((time / 1600) + i / 3) % 1, len = w.getTotalLength(), pt = w.getPointAtLength(u * len);
          p.setAttribute("cx", pt.x); p.setAttribute("cy", pt.y);
          p.style.opacity = String(Math.sin(u * Math.PI));
        });
      },
    };
  },
});
