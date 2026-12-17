// cao-policy-review-to-live: Transform pipeline. A target token travels the rollout ladder from
// docs/rollout-and-routing.md: enrolled → review → reviewed cao.json commit → limited live → scheduled live, then a
// fail-closed chute returns it to review. The bottom lane places SelfCare's real targets (cao.json at e1f901e0).
window.CracktroDeck.slide({
  id: "cao-policy-review-to-live",
  css: `
    .prl { color: #f0f6fc; }
    .prl header { position: absolute; top: 64px; left: 110px; width: 1700px; }
    .prl h2 { margin: 12px 0 14px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; max-width: 1400px; }
    .prl .ck-kicker { color: #79c0ff; }
    .prl-wires { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; pointer-events: none; overflow: visible; }
    .prl-wires .w { fill: none; stroke: #30363d; stroke-width: 3; transition: stroke .45s; }
    .prl-wires .w.on { stroke: #79c0ff; }
    .prl-wires .wl { fill: #8b949e; font: 600 15px var(--mono); text-anchor: middle; transition: fill .45s; }
    .prl-wires .wl.on { fill: #a5d6ff; }
    .prl-wires .chute { fill: none; stroke: #30363d; stroke-width: 3; stroke-dasharray: 10 8; transition: stroke .45s; }
    .prl-wires .chute-head { fill: #30363d; transition: fill .45s; }
    .prl[data-step="4"] .prl-wires .chute { stroke: #d29922; stroke-width: 4; animation: prl-flow 1.2s linear infinite; }
    .prl[data-step="4"] .prl-wires .chute-head { fill: #d29922; }
    .prl.still .prl-wires .chute { animation: none; }
    @media (prefers-reduced-motion: reduce) {
      .prl .prl-wires .chute { animation: none; }
    }
    @keyframes prl-flow { to { stroke-dashoffset: -36; } }
    .prl-node { position: absolute; top: 352px; height: 250px; box-sizing: border-box; padding: 18px 20px 16px; border: 1.5px solid #30363d;
      border-radius: 12px; background: #0d1117; opacity: .42; transition: opacity .45s, border-color .45s, background .45s; }
    .prl-node b { display: block; padding-right: 34px; color: #f0f6fc; font: 700 27px/1.15 var(--sans); }
    .prl-node p { margin: 8px 0 0; color: #c9d1d9; font: 450 20px/1.3 var(--sans); }
    .prl-node code { display: inline-block; margin-top: 10px; padding: 3px 9px; border-radius: 6px; background: #161b22;
      color: #a5d6ff; font: 500 17px var(--mono); }
    .prl-node .ev { position: absolute; right: 12px; top: 12px; }
    .prl-node.seen { opacity: .8; }
    .prl-node.on { opacity: 1; border-color: #79c0ff; background: rgba(56,139,253,.10); }
    .prl-node.gate { border-style: dashed; border-width: 2px; }
    .prl-node.gate.on { border-style: solid; box-shadow: 0 0 0 6px rgba(121,192,255,.12); }
    .prl-node.gate em { display: block; margin-top: 8px; color: #f0f6fc; font: 600 18px/1.25 var(--sans); font-style: normal; }
    .prl-tok { position: absolute; top: 330px; width: 44px; height: 44px; margin-left: -22px; border-radius: 50%; box-sizing: border-box;
      border: 3px solid #0d1117; background: #79c0ff; box-shadow: 0 0 0 4px rgba(121,192,255,.25);
      transition: left .7s cubic-bezier(.5,0,.2,1), background .45s, box-shadow .45s; }
    .prl[data-step="4"] .prl-tok { background: #d29922; box-shadow: 0 0 0 4px rgba(210,153,34,.3); }
    .prl.rm .prl-tok, .prl.rm .prl-node, .prl.rm .w { transition: none; }
    .prl-fail { position: absolute; left: 0; top: 638px; width: 1920px; text-align: center; pointer-events: none; }
    .prl-fail span { display: inline-block; padding: 6px 18px; border-radius: 999px; background: #0d1117; border: 1.5px solid #30363d;
      color: #8b949e; font: 600 21px/1.2 var(--sans); transition: color .45s, border-color .45s; }
    .prl-fail code { color: inherit; font: 600 20px var(--mono); }
    .prl[data-step="4"] .prl-fail span { color: #f2cc60; border-color: #d29922; }
    .prl-lane { position: absolute; left: 110px; top: 760px; width: 1700px; height: 250px; box-sizing: border-box;
      border-top: 1.5px solid #30363d; opacity: 0; visibility: hidden; transition: opacity .45s; }
    .prl[data-step="3"] .prl-lane, .prl[data-step="4"] .prl-lane { opacity: 1; visibility: visible; }
    .prl-lane h3 { position: absolute; left: 0; top: 22px; width: 250px; margin: 0; color: #f0f6fc; font: 700 25px/1.2 var(--sans); }
    .prl-lane h3 small { display: block; margin-top: 8px; color: #8b949e; font: 500 18px/1.3 var(--sans); }
    .prl-lane .ev { position: absolute; left: 0; top: 150px; }
    .prl-chip { position: absolute; box-sizing: border-box; padding: 10px 14px; border-radius: 10px; border: 1.5px solid #30363d;
      background: #0d1117; color: #c9d1d9; font: 500 19px/1.3 var(--sans); }
    .prl-chip b { display: block; color: #f0f6fc; font: 600 20px var(--mono); }
    .prl-chip.live { border-color: #79c0ff; background: rgba(56,139,253,.10); }
    .prl-held { position: absolute; top: 18px; display: flex; gap: 14px; align-items: center; }
    .prl-held b { color: #79c0ff; font: 750 84px/1 var(--display, var(--sans)); }
    .prl-held span { color: #c9d1d9; font: 500 19px/1.3 var(--sans); }
    .prl-chip.none { border-style: dashed; color: #8b949e; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const blob = (path, first, last) => `https://github.com/githubnext/gh-cao/blob/${SHA}/${path}?plain=1#L${first}${last === first ? "" : `-L${last}`}`;
    const ROLL = "docs/rollout-and-routing.md";
    const evStart = { kind: "markdown", title: "README.md · add work when ready", file: "README.md", first: 105,
      href: blob("README.md", 105, 106), note: "Every rollout begins with one repository in review.",
      lines: ["Start with one repository in `review`; live outputs require explicit reviewed",
        "policy and declared safe-output capabilities. Describe the outcome and scope"] };
    const evDefaults = { kind: "markdown", title: `${ROLL} · campaign defaults`, file: ROLL, first: 36,
      href: blob(ROLL, 36, 38), note: "A campaign with no mode is in review, capped at one repository.",
      lines: ["| Output mode | `mode` | `review` |", "| Scheduled absolute cap | `max-repositories` | `1` |",
        "| Rollout percentage | `rollout-percent` | `100` |"] };
    const evReview = { kind: "markdown", title: `${ROLL} · review is real execution`, file: ROLL, first: 6,
      href: blob(ROLL, 6, 8), mark: [6, 8], note: "Review runs for real; its output goes to the private review repository.",
      lines: ["Roll out each campaign independently. Begin with one explicit target in `review`, inspect the proposal in the private review repository, and allow target writes only after that bounded scenario succeeds.",
        "", "Review is real execution, not a no-write simulation. Verify"] };
    const evGate = { kind: "markdown", title: `${ROLL} · live authority check`, file: ROLL, first: 71,
      href: blob(ROLL, 71, 71), note: "cao.json in the control repository is the only live marker.",
      lines: ["The control repository's `.github/workflows/cao.json` is the sole live-activation decision marker. Before promoting a campaign to `live`, operators must declare the campaign mode, worker ceiling, allowed owner or exact repository, and any target-specific mode in that policy. Workers resolve it at the exact workflow SHA, so a target repository cannot widen, narrow, or veto the decision by adding, changing, or removing its own files."] };
    const evNoPromote = { kind: "markdown", title: `${ROLL} · a dispatch cannot promote`, file: ROLL, first: 59,
      href: blob(ROLL, 59, 61), mark: [59, 59], note: "Workers re-resolve policy; manual runs can only narrow; invalid caps fail closed.",
      lines: ["Unmatched repositories retain the campaign mode. Exact targets must remain inside `control-plane.scope`, comparisons are case-insensitive, and duplicate spellings fail validation. The worker re-resolves its own target policy before execution, so a dispatched envelope cannot promote a review target. A manual mode may narrow all selected targets to review but cannot widen any target to live.",
        "",
        "Absolute caps default to `1`, so missing configuration cannot create broad fan-out. Rollout percentages accept integers from `1` through `100` and default to `100`. The control plane rounds the percentage-derived repository count up for a non-empty candidate set, then applies the smallest of that count, `max_repos`, and the target count supported by the declared dispatch budget and eligible worker count. For example, a `10` percent rollout over 25 discovered repositories permits at most 3 selections before stricter caps are applied. Invalid values fail closed."] };
    const evLadder = { kind: "markdown", title: `${ROLL} · promotion at a glance`, file: ROLL, first: 14,
      href: blob(ROLL, 14, 27), mark: [20, 26], note: "The ladder and its way back: uncertainty disables, then review.",
      lines: ["1. Run the installed campaign in `review` against one target.",
        "2. Verify the private review destination changed and the target did not.",
        "3. Run one low-risk target in `live` and verify the resulting output and downstream checks.",
        "4. Enable the scheduled live campaign with `max_repos` kept small.",
        "5. Increase limits only from observed evidence.",
        "",
        "Set the campaign's checked-in `enabled` field to `false` whenever authentication, routing, output quality, cost, or provenance is uncertain. Resume in `review` after correcting the issue.",
        "",
        "```text",
        "review --approve--> limited live --observe--> scheduled live",
        "  ^                       |                         |",
        "  +-----------------------+-------------------------+",
        "                  uncertainty: disable, then review",
        "```"] };
    const evSelfCare = { kind: "yaml", title: "cao.json · self-care targets", file: ".github/workflows/cao.json", first: 400,
      href: blob(".github/workflows/cao.json", 400, 414), mark: [406, 413], note: "One live target, two review targets, cap 1.",
      lines: ['      "self-care": {', '        "mode": "review",', '        "max-repositories": 1,', '        "rollout-percent": 100,',
        '        "icon": "check-circle",', '        "targets": {', '          "githubnext/gh-cao": {', '            "mode": "live"',
        "          },", '          "githubnext/gh-aw-wizard": {', '            "mode": "review"', "          },",
        '          "githubnext/gh-aw-workshop": {', '            "mode": "review"', "          }"] };

    // Stage geometry (1920×1080 canvas): x, width.
    const W = [240, 312, 256, 312, 312], GAP = (1700 - W.reduce((a, b) => a + b, 0)) / 4;
    const X = W.map((w, i) => 110 + W.slice(0, i).reduce((a, b) => a + b, 0) + GAP * i);
    const CX = X.map((x, i) => x + W[i] / 2);
    const TOP = 352, MID = TOP + 125, BOT = TOP + 250;
    const node = (i, cls, title, body, code, ev) => h("div", { class: `prl-node ${cls}`, style: `left:${X[i]}px;width:${W[i]}px` },
      ev ? h("span", { class: "ev" }, evidenceButton(ev)) : null, h("b", {}, title), ...body, code ? h("code", {}, code) : null);
    const nodes = [
      node(0, "", "Enrolled target", [h("p", {}, "Named in cao.json, inside the control-plane scope")], "mode: review (default)", evDefaults),
      node(1, "", "Review", [h("p", {}, "Real execution. Output lands in the private review repo; the target is untouched")], "target writes: none", evReview),
      node(2, "gate", "Reviewed cao.json commit", [h("p", {}, "The only live marker, read at the run’s SHA"),
        h("em", {}, "A dispatch can’t promote; a target can’t veto")], null, evGate),
      node(3, "", "Limited live", [h("p", {}, "One low-risk target writes; check its output and downstream checks")], "max-repositories: 1", evNoPromote),
      node(4, "", "Scheduled live", [h("p", {}, "Runs on a schedule with small caps, raised only from evidence")], "smallest cap wins", evLadder),
    ];
    const LABELS = ["default", "approve", "merge", "observe"];
    const wires = [], wlabels = [];
    for (let i = 0; i < 4; i++) {
      const x1 = X[i] + W[i] + 4, x2 = X[i + 1] - 10;
      wires.push(s("path", { class: "w", d: `M${x1} ${MID} L${x2} ${MID} M${x2 - 12} ${MID - 9} L${x2} ${MID} L${x2 - 12} ${MID + 9}` }));
      wlabels.push(s("text", { class: "wl", x: (x1 + x2) / 2, y: MID - 16 }, LABELS[i]));
    }
    const CY = 655;
    const chute = s("path", { class: "chute", d: `M${CX[3]} ${BOT + 4} L${CX[3]} ${CY} M${CX[4]} ${BOT + 4} L${CX[4]} ${CY} L${CX[1]} ${CY} L${CX[1]} ${BOT + 14}` });
    const head = s("path", { class: "chute-head", d: `M${CX[1] - 11} ${BOT + 18} L${CX[1]} ${BOT + 2} L${CX[1] + 11} ${BOT + 18} Z` });
    const svg = s("svg", { class: "prl-wires", viewBox: "0 0 1920 1080", "aria-hidden": "true" }, ...wires, ...wlabels, chute, head);
    const tok = h("div", { class: "prl-tok", "aria-hidden": "true" });
    const chip = (i, cls, repo, text, dy = 0) => h("div", { class: `prl-chip ${cls}`, style: `left:${X[i] - 110}px;width:${W[i]}px;top:${22 + dy}px` },
      h("b", {}, repo), text);
    const lane = h("div", { class: "prl-lane", "aria-label": "SelfCare targets in cao.json today" },
      h("h3", {}, "SelfCare today", h("small", {}, "cao.json at e1f901e0: one live target, two in review")),
      h("span", { class: "ev" }, evidenceButton(evSelfCare)),
      chip(1, "", "gh-aw-wizard", "mode: review", 0),
      chip(1, "", "gh-aw-workshop", "mode: review", 104),
      h("div", { class: "prl-held", style: `left:${X[3] - 110}px;width:${W[3]}px` }, h("b", {}, "0"),
        h("span", {}, "of 20,808 SelfCare worker runs, Nov 11–Dec 11, were aimed at a review repo")),
      chip(2, "none", "1 commit", "set gh-cao live; the other two stay in review", 0),
      chip(4, "live", "gh-cao", "live for its own repo only · scheduled · max-repositories 1", 0));
    const fail = h("div", { class: "prl-fail", "aria-hidden": "true" },
      h("span", {}, "Uncertain auth, routing, quality, cost or provenance? ", h("code", {}, "enabled: false"), " → resume in review"));

    const el = h("section", { class: "slide prl", "data-step": "0" },
      h("header", {},
        kicker("The product · rollout policy"),
        h("h2", {}, "Every target starts in review; live is a separate, reviewed decision"),
        measured({ window: "2026-11-11..2026-12-11", snapshot: "2026-12-11",
          values: [["live", "1 of 3 targets"], ["review", "2"], ["runs at review repos", "0 of 20,808"]] })),
      svg, ...nodes, tok, fail, lane,
      h("span", { class: "ev-start", style: "position:absolute;right:110px;top:290px" }, evidenceButton(evStart)));

    const TOTAL = 4;
    // Token stop per step: review, gate, limited live, scheduled live, then back to review via the chute.
    const STOP = [1, 2, 3, 4, 1];
    let step = 0;
    const D = () => window.CracktroDeck;
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.dataset.step = String(step);
      el.classList.toggle("rm", !!instant || D().reducedMotion());
      const at = STOP[step];
      nodes.forEach((n, i) => {
        n.classList.toggle("on", i === at || (step === 0 && i === 0));
        n.classList.toggle("seen", step < 4 ? i < at : i > 1);
      });
      wires.forEach((w, i) => w.classList.toggle("on", step < 4 && i < at));
      wlabels.forEach((w, i) => w.classList.toggle("on", step < 4 && i < at));
      tok.style.left = `${CX[at]}px`;
    };
    const STEPS = [
      "An enrolled target enters the pipeline in review by default: real execution, output in the private review repo, target untouched.",
      "The only way forward is a reviewed commit to cao.json, read at the exact workflow SHA; a dispatch cannot promote and a target cannot veto.",
      "Limited live: one low-risk target writes, with max-repositories at 1.",
      "Scheduled live with small caps, raised only from evidence. SelfCare today: gh-cao live for its own repo only; gh-aw-wizard and gh-aw-workshop stay in review, and 0 of 20,808 worker runs in the window were aimed at a review repo.",
      "Any uncertainty sets enabled: false and the target falls back to review through the fail-closed chute.",
    ];
    return {
      id: "cao-policy-review-to-live",
      group: "product",
      el,
      notes: "What: cao.json in the control repository decides where agents may act. Every enrolled target starts in review: the workflow really runs, but output goes to the private review repository and the target is untouched. Going live needs a separate reviewed commit to cao.json; then one low-risk target, then a scheduled campaign with small caps.\n" +
        "Why: Authority sits in one reviewed file read at the exact workflow SHA, so neither a dispatch envelope nor the target repository can widen it. Caps default to 1 and invalid values fail closed.\n" +
        "When: Use this when someone asks how CAO stops agents writing everywhere. SelfCare is the live example: gh-cao is live for its own repo only, with max-repositories 1; gh-aw-wizard and gh-aw-workshop stay in review.\n" +
        "Caveats: The ladder is the documented procedure (docs/rollout-and-routing.md), not a measurement of how often teams promote. Policy entries come from cao.json, unchanged across the window. Measured 2026-11-11..2026-12-11, snapshot 2026-12-11: 0 of 20,808 SelfCare worker runs (all 22 workers, run titles from the Actions API) named a review repository. That is an absence of runs, not blocked attempts; run titles reflect dispatch inputs, not final writes.",
      reading: {
        summary: "One reviewed policy file, cao.json, decides where agents may act: targets start in review, live needs a separate approval, and anything ambiguous fails closed. SelfCare today has one live target (gh-cao, max-repositories 1) and two in review; 0 of 20,808 SelfCare worker runs from 2026-11-11 to 2026-12-11 were aimed at a review repository.",
        blocks: [
          { type: "table", caption: "The rollout ladder (docs/rollout-and-routing.md)", columns: ["Stage", "What happens"],
            rows: [
              ["Enrolled target", "Named in cao.json inside the control-plane scope; mode defaults to review, max-repositories to 1"],
              ["Review", "Real execution; output goes to the private review repository and the target is untouched"],
              ["Reviewed cao.json commit", "The sole live marker, resolved at the exact workflow SHA; a dispatch cannot promote and a target cannot veto"],
              ["Limited live", "One low-risk target writes; verify its output and downstream checks"],
              ["Scheduled live", "Scheduled campaign with small caps; raise limits only from observed evidence"],
              ["Fail closed", "Uncertain authentication, routing, quality, cost or provenance: set enabled to false and resume in review"],
            ] },
          { type: "table", caption: "SelfCare targets in cao.json (e1f901e0, unchanged 2026-11-11..2026-12-11)", columns: ["Target", "Mode"],
            rows: [["githubnext/gh-cao", "live, own repo only, max-repositories 1"], ["githubnext/gh-aw-wizard", "review"], ["githubnext/gh-aw-workshop", "review"]] },
        ],
      },
      enter: dir => { el.classList.remove("still"); show(dir < 0 ? TOTAL : 0, true); },
      still: () => { el.classList.add("still"); show(TOTAL, true); },
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1, true), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
