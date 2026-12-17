// self-care-roster (selfcare band, Release): small multiples, one panel per crew. Each worker row is a measured
// one-day dispatch strip (every Actions run of that worker created on 2026-12-10 UTC, one tick per run) plus its
// 30-day run total. Twelve ungated workers draw a dense comb; gated workers draw one to four ticks or none.
// Measured 2026-11-11..2026-12-11, snapshot 2026-12-11T18:49Z; refresh plan: refresh/self-care-roster.md.
window.CracktroDeck.slide({
  id: "self-care-roster",
  css: `
    .sro { color: #f0f6fc; }
    .sro header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .sro .ck-kicker { color: #d2a8ff; }
    .sro h2 { margin: 12px 0 10px; max-width: 1500px; font: 750 56px/1.06 var(--display, var(--sans)); letter-spacing: -.03em; }
    .sro-cap { position: relative; height: 34px; margin: 0; }
    .sro-cap span { position: absolute; left: 0; top: 0; white-space: nowrap; color: #c9d1d9; font: 450 26px/1.3 var(--sans);
      opacity: 0; transform: translateY(8px); transition: opacity .45s, transform .45s; }
    .sro-cap span b { color: #eddeff; font-weight: 700; }
    .sro[data-beat="0"] .sro-cap .c0, .sro[data-beat="1"] .sro-cap .c1, .sro[data-beat="2"] .sro-cap .c2,
    .sro[data-beat="3"] .sro-cap .c3 { opacity: 1; transform: none; }
    .sro-legend { position: absolute; left: 110px; right: 110px; top: 326px; height: 34px; display: flex; align-items: center; gap: 12px;
      color: #8b949e; font: 600 16px/1.2 var(--mono); letter-spacing: .08em; text-transform: uppercase; }
    .sro-legend b { color: #eddeff; font: 750 30px/1 var(--mono); letter-spacing: 0; }
    .sro-legend .sp { flex: 1; }
    .sro-legend .gate { display: flex; align-items: center; gap: 10px; opacity: 0; transition: opacity .5s; }
    .sro[data-beat="2"] .sro-legend .gate, .sro[data-beat="3"] .sro-legend .gate { opacity: 1; }
    .sro-panel { position: absolute; width: 830px; box-sizing: border-box; border: 1.5px solid #8b949e40; border-radius: 10px;
      background: #0d111799; transition: opacity .5s, border-color .5s, box-shadow .5s; }
    .sro[data-beat="3"] .sro-panel:not(.dash) { opacity: .5; }
    .sro[data-beat="3"] .sro-panel.dash { border-color: #d2a8ff; box-shadow: 0 0 0 4px #a371f726; }
    .sro-ph { position: absolute; left: 18px; right: 18px; top: 12px; display: flex; align-items: baseline; gap: 12px; }
    .sro-ph .t, .sro-ph .b { white-space: nowrap; }
    .sro-ph .t { color: #f0f6fc; font: 700 24px/1.1 var(--sans); }
    .sro-ph .b { color: #8b949e; font: 600 14px/1 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .sro-ph .sp { flex: 1; }
    .sro-ph .dots { display: flex; gap: 5px; align-self: center; }
    .sro-ph .dots i { width: 12px; height: 12px; border-radius: 50%; box-sizing: border-box; border: 1.5px solid #8b949e; transition: background .5s, border-color .5s; }
    .sro:not([data-beat="0"]) .sro-ph .dots i.f { background: #a371f7; border-color: #d2a8ff; }
    .sro-ph .fr { min-width: 196px; color: #c9d1d9; font: 600 16px/1 var(--mono); text-align: right; opacity: 0; transition: opacity .5s; }
    .sro:not([data-beat="0"]) .sro-ph .fr { opacity: 1; }
    .sro-ph .nx { color: #d2a8ff; font: 700 16px/1 var(--mono); letter-spacing: .08em; text-transform: uppercase; opacity: 0; transition: opacity .5s; }
    .sro[data-beat="3"] .sro-panel.dash .sro-ph .nx { opacity: 1; }
    .sro-axis { position: absolute; top: 46px; height: 16px; white-space: nowrap; color: #8b949e; font: 500 13px/16px var(--mono); }
    .sro-axis span { position: absolute; transform: translateX(-50%); }
    .sro-axis .tot { transform: none; text-transform: uppercase; letter-spacing: .08em; }
    .sro-row { position: absolute; left: 18px; height: 30px; display: flex; align-items: center; color: #e6edf3; font: 550 17px/1 var(--sans); white-space: nowrap; }
    .sro-row.g { color: #c9d1d9; }
    .sro-tot { position: absolute; height: 30px; display: flex; align-items: center; gap: 8px; color: #c9d1d9;
      font: 600 16px/1 var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; opacity: 0; transition: opacity .5s; }
    .sro-tot.f { color: #eddeff; }
    .sro-tot em { font-style: normal; color: #8b949e; }
    .sro[data-beat="1"] .sro-tot.f, .sro[data-beat="2"] .sro-tot, .sro[data-beat="3"] .sro-tot { opacity: 1; }
    .sro-strip { position: absolute; overflow: visible; }
    .sro-strip .base { fill: #8b949e14; }
    .sro-strip .hr { stroke: #8b949e40; stroke-width: 1; }
    .sro-strip .ft { stroke: #a371f7; stroke-width: 2; }
    .sro-strip .gt { stroke: #f0f6fc; stroke-width: 3; }
    .sro-strip .none { fill: #8b949e; font: 500 13px var(--mono); }
    .sro-strip .fast { clip-path: inset(0 100% 0 0); transition: clip-path 1.4s cubic-bezier(.3,.6,.3,1); }
    .sro:not([data-beat="0"]) .sro-strip .fast { clip-path: inset(0 0 0 0); }
    .sro-strip .gated { opacity: 0; transition: opacity .6s .2s; }
    .sro[data-beat="2"] .sro-strip .gated, .sro[data-beat="3"] .sro-strip .gated { opacity: 1; }
    .sro-strip .ph { stroke: #eddeff; stroke-width: 1.5; opacity: 0; }
    .sro.play .sro-strip .ph { opacity: .7; }
    .sro .ck-measured { position: absolute; left: 110px; top: 990px; }
    body.light .sro, body.light .sro-ph .t, body.light .sro-row { color: #1f2328; }
    body.light .sro .ck-kicker { color: #8250df; }
    body.light .sro-cap span, body.light .sro-tot, body.light .sro-ph .fr, body.light .sro-row.g { color: #424a53; }
    body.light .sro-cap span b, body.light .sro-legend b, body.light .sro-tot.f { color: #6639ba; }
    body.light .sro-legend, body.light .sro-ph .b, body.light .sro-axis, body.light .sro-tot em { color: #59636e; }
    body.light .sro-panel { background: #ffffffcc; border-color: #59636e40; }
    body.light .sro[data-beat="3"] .sro-panel.dash { border-color: #8250df; box-shadow: 0 0 0 4px #8250df1f; }
    body.light .sro-ph .dots i { border-color: #59636e; }
    body.light .sro:not([data-beat="0"]) .sro-ph .dots i.f { background: #8250df; border-color: #8250df; }
    body.light .sro-ph .nx { color: #8250df; }
    body.light .sro-strip .base { fill: #59636e12; }
    body.light .sro-strip .hr { stroke: #59636e40; }
    body.light .sro-strip .ft { stroke: #8250df; }
    body.light .sro-strip .gt { stroke: #1f2328; }
    body.light .sro-strip .none { fill: #59636e; }
    body.light .sro-strip .ph { stroke: #6639ba; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // Crews = the four bands that follow (grouped by what each worker maintains; policy has no crew field).
    // [name, cad, runs]: cad 0 every orchestrator tick (20 min), 1 six-hour gate, 2 daily gate, 3 seven-day gate
    // (self-care.md L138-156); runs = Actions runs created 2026-11-11..2026-12-11 (.cracktro-work/raw/worker-runs-30d.txt).
    const CREWS = [
      { key: "dash", name: "Dashboard code", band: "next band", workers: [
        ["dashboard-performance", 0, 1706], ["dashboard-debug-logging", 0, 1704], ["code-improvement", 0, 1704],
        ["dashboard-language-refactor", 0, 1704], ["reactive-ui-expert", 0, 1703]] },
      { key: "exp", name: "Rendered experience", band: "band 3", workers: [
        ["accessibility-checker", 0, 1705], ["primer-brand-checker", 0, 1705], ["dashboard-review", 0, 1704], ["pages-health", 1, 116]] },
      { key: "docs", name: "Docs and discoverability", band: "band 4", workers: [
        ["docs-build-time-investigator", 0, 1703], ["specs-maintainer", 2, 30], ["docs-maintainer", 2, 28], ["glossary", 2, 28],
        ["agent-discoverability", 2, 27], ["documentation-discoverability", 3, 6]] },
      { key: "srv", name: "Server and data", band: "band 5", workers: [
        ["server-go-logging", 0, 1705], ["cli-consistency", 0, 1705], ["calesi-design-principles", 0, 1704],
        ["database-architecture", 2, 35], ["server-soc2", 2, 31], ["data-acquisition-audit", 2, 28], ["dashboard-data-schema", 2, 27]] },
    ];
    const GATE = ["", "6 h", "daily", "weekly"];
    // Dispatch minutes (UTC) of every run created 2026-12-10 per worker workflow, from the Actions runs API
    // (.cracktro-work/raw/worker-runs-2026-12-10.txt). The orchestrator itself ran 70 times that day.
    const DAY = {
      "accessibility-checker": "35 65 86 99 115 142 159 173 200 218 232 259 277 292 317 335 351 386 410 439 455 471 501 518 534 558 575 590 617 634 649 676 693 709 743 762 776 796 814 829 857 875 891 917 932 950 978 994 1010 1052 1070 1098 1117 1131 1155 1172 1189 1217 1231 1249 1277 1293 1309 1334 1351 1368 1396 1411 1428",
      "agent-discoverability": "37",
      "calesi-design-principles": "36 65 85 99 116 143 159 173 199 218 232 258 277 293 317 335 350 385 409 438 455 471 500 519 533 558 576 591 617 635 648 675 693 709 743 763 776 797 814 830 857 875 891 917 931 950 979 994 1010 1053 1070 1098 1117 1131 1155 1171 1188 1217 1231 1249 1277 1293 1308 1334 1351 1369 1395 1411 1428",
      "cli-consistency": "35 65 85 99 114 142 159 173 200 218 233 258 276 292 318 334 351 386 410 438 456 470 500 519 533 558 575 591 616 634 649 675 692 709 742 763 777 796 814 829 857 874 891 916 931 951 978 994 1009 1053 1069 1097 1118 1131 1155 1172 1188 1217 1232 1249 1276 1293 1309 1335 1352 1369 1396 1412 1429",
      "code-improvement": "36 65 85 99 115 142 159 173 199 217 232 259 276 292 317 335 351 386 409 438 456 471 499 519 534 558 576 590 617 634 649 675 694 709 742 762 777 796 814 829 857 876 890 917 931 950 978 994 1010 1052 1070 1098 1117 1130 1156 1172 1189 1218 1232 1248 1277 1294 1309 1334 1351 1368 1397 1411 1428",
      "dashboard-performance": "36 66 87 99 115 143 159 173 199 218 232 259 276 293 318 334 350 386 408 439 456 471 500 518 534 558 575 590 617 634 649 675 693 709 742 763 776 797 814 829 858 875 891 917 932 950 979 993 1009 1035 1053 1070 1098 1117 1130 1155 1171 1189 1217 1231 1249 1277 1294 1308 1334 1351 1368 1396 1411 1428",
      "dashboard-debug-logging": "36 66 86 99 115 142 160 173 200 217 232 258 276 292 317 334 351 385 409 438 456 471 500 518 533 558 576 590 618 634 649 676 693 708 742 762 776 797 814 830 857 874 891 916 931 951 978 994 1010 1053 1070 1097 1118 1131 1156 1172 1189 1217 1230 1249 1277 1293 1309 1334 1351 1369 1396 1411 1428",
      "dashboard-data-schema": "37",
      "data-acquisition-audit": "35",
      "database-architecture": "36",
      "dashboard-language-refactor": "36 65 86 100 115 143 159 174 199 217 232 259 277 293 317 334 351 386 409 438 456 471 500 518 534 559 575 590 617 634 649 675 692 710 742 762 776 797 813 829 857 874 892 917 931 950 978 993 1009 1052 1069 1098 1118 1131 1155 1171 1189 1218 1231 1248 1277 1293 1309 1335 1352 1369 1397 1411 1428",
      "dashboard-review": "35 65 86 98 115 143 160 174 200 217 232 258 276 293 318 335 350 386 409 439 456 470 500 518 533 558 575 590 617 634 649 676 693 709 742 762 777 796 813 830 858 875 891 917 931 951 979 994 1009 1053 1069 1098 1117 1131 1156 1171 1188 1217 1231 1249 1277 1293 1309 1334 1351 1368 1396 1412 1428",
      "docs-build-time-investigator": "35 66 86 99 115 143 160 173 200 217 232 259 276 292 318 334 350 386 409 439 456 471 501 519 534 558 576 590 617 634 649 675 693 709 742 763 776 796 814 830 858 875 891 917 932 950 979 994 1009 1053 1069 1098 1118 1130 1155 1172 1188 1218 1231 1249 1276 1293 1309 1335 1351 1369 1396 1411 1428",
      "docs-maintainer": "37",
      "documentation-discoverability": "",
      "glossary": "37",
      "pages-health": "86 455 830 1217",
      "primer-brand-checker": "36 66 86 99 115 143 160 174 200 218 233 258 277 292 317 335 350 386 409 438 456 470 500 519 533 558 576 590 617 635 649 676 693 709 742 763 776 796 814 830 858 875 890 917 932 951 978 993 1009 1053 1069 1098 1117 1131 1155 1171 1188 1218 1231 1248 1277 1293 1309 1335 1352 1369 1396 1412 1428",
      "reactive-ui-expert": "36 66 86 99 115 143 159 174 199 218 232 259 277 293 318 335 351 386 409 438 456 470 500 519 533 559 575 591 617 634 650 676 693 708 742 762 776 797 814 830 857 875 891 917 932 950 978 993 1009 1053 1069 1098 1118 1131 1155 1171 1189 1217 1231 1249 1277 1294 1309 1335 1352 1368 1396 1411 1429",
      "server-go-logging": "36 65 86 100 115 142 160 174 199 218 232 259 276 292 318 335 350 385 409 438 455 471 500 519 534 559 576 591 618 635 649 675 693 709 743 763 776 797 814 830 857 875 891 916 931 951 978 994 1009 1053 1070 1099 1118 1131 1155 1171 1188 1218 1231 1249 1276 1293 1310 1335 1351 1369 1396 1412 1428",
      "server-soc2": "37",
      "specs-maintainer": "37",
    };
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

    const PW = 830, GAP = 40, TOP = 378, HEAD = 66, ROW = 30, NAME = 18, SX = 318, SW = 360, TX = SX + SW + 16;
    const hm = m => `${String(Math.floor(m / 60)).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`;
    const heights = CREWS.map(c => HEAD + c.workers.length * ROW + 12);
    const rowH = [Math.max(heights[0], heights[1]), Math.max(heights[2], heights[3])];
    const heads = [];
    const panels = CREWS.map((c, i) => {
      const col = i % 2, row = Math.floor(i / 2);
      const left = 110 + col * (PW + GAP), top = TOP + (row ? rowH[0] + 22 : 0);
      const fast = c.workers.filter(w => !w[1]).length;
      const panel = h("div", { class: `sro-panel ${c.key}`, style: `left:${left}px;top:${top}px;height:${rowH[row]}px` },
        h("div", { class: "sro-ph" },
          h("span", { class: "t" }, c.name), h("span", { class: "b" }, c.band), h("span", { class: "nx" }, "→ up next"),
          h("span", { class: "sp" }),
          h("span", { class: "dots", "aria-hidden": "true" }, ...c.workers.map(w => h("i", { class: w[1] ? "" : "f" }))),
          h("span", { class: "fr" }, `${fast} of ${c.workers.length} every tick`)),
        h("div", { class: "sro-axis", style: `left:${SX}px;width:${SW}px` },
          ...[0, 6, 12, 18, 24].map(t => h("span", { style: `left:${t / 24 * SW}px` }, String(t).padStart(2, "0")))),
        h("div", { class: "sro-axis", style: `left:${TX}px` }, h("span", { class: "tot" }, "runs · 30 d")));
      const svg = s("svg", { class: "sro-strip", style: `left:${SX}px;top:${HEAD}px`, width: SW, height: c.workers.length * ROW,
        viewBox: `0 0 ${SW} ${c.workers.length * ROW}`, role: "img",
        "aria-label": `${c.name} crew, dispatches on 2026-12-10 UTC: ` + c.workers.map(([n, cad]) =>
          `${n} ${DAY[n] ? DAY[n].split(" ").length : 0}${cad ? ` (${GATE[cad]} gate)` : ""}`).join(", ") + "." });
      const fastG = s("g", { class: "fast" }), gatedG = s("g", { class: "gated" });
      c.workers.forEach(([n, cad, runs], wi) => {
        const y = wi * ROW, mins = DAY[n] ? DAY[n].split(" ").map(Number) : [];
        svg.append(s("rect", { class: "base", x: 0, y: y + 5, width: SW, height: ROW - 10, rx: 3 }));
        [6, 12, 18].forEach(t => svg.append(s("line", { class: "hr", x1: t / 24 * SW, x2: t / 24 * SW, y1: y + 5, y2: y + ROW - 5 })));
        const g = cad ? gatedG : fastG;
        mins.forEach(m => g.append(s("line", { class: cad ? "gt" : "ft", x1: (m + .5) / 1440 * SW, x2: (m + .5) / 1440 * SW, y1: y + 6, y2: y + ROW - 6 },
          s("title", {}, `self-care-${n} dispatched ${hm(m)} UTC, 2026-12-10`))));
        if (!mins.length) gatedG.append(s("text", { class: "none", x: SW / 2, y: y + ROW / 2 + 4, "text-anchor": "middle" }, "no run on Dec 10"));
        panel.append(h("div", { class: `sro-row${cad ? " g" : ""}`, style: `top:${HEAD + y}px` }, n));
        panel.append(h("div", { class: `sro-tot ${cad ? "g" : "f"}`, style: `left:${TX}px;top:${HEAD + y}px`,
          title: `self-care-${n}: ${runs.toLocaleString("en")} runs 2026-11-11..2026-12-11; ${mins.length} on 2026-12-10` },
          runs.toLocaleString("en"), ...(cad ? [h("em", {}, `· ${GATE[cad]}`)] : [])));
      });
      const ph = s("line", { class: "ph", x1: 0, x2: 0, y1: 0, y2: c.workers.length * ROW });
      heads.push(ph);
      svg.append(fastG, gatedG, ph);
      panel.append(svg);
      return panel;
    });

    const el = h("section", { class: "slide sro", "data-beat": "0" },
      h("header", {},
        kicker("Self-care · the roster · one day on the clock"),
        h("h2", {}, "Twelve of 22 workers run every 20 minutes; gates hold the other ten back"),
        h("p", { class: "sro-cap" },
          h("span", { class: "c0" }, "22 workers in policy, in four crews by what they maintain."),
          h("span", { class: "c1" }, h("b", {}, "Twelve"), " ran on every tick: 69–70 times on Dec 10, ≈1,704 in 30 days."),
          h("span", { class: "c2" }, "Gates hold ", h("b", {}, "ten"), " to once a day, every 6 h or weekly: 6–116 runs in 30 days."),
          h("span", { class: "c3" }, "Up next: ", h("b", {}, "dashboard code"), ", the one crew entirely on the clock."))),
      h("div", { class: "sro-legend" }, h("b", {}, "22"), "workers in policy", evidenceButton(POLICY),
        h("span", { class: "sp" }), "one tick per dispatch · Dec 10, 2026 UTC",
        h("span", { class: "gate" }, "· cadence gates", evidenceButton(GATES), evidenceButton(DAILY))),
      ...panels,
      measured({ window: "2026-11-11..2026-12-11", snapshot: "2026-12-11", values: [["workers", "22"], ["every tick", "12"],
        ["ungated runs, 30 d", "≈1,704"]] }));

    const LAST = 3;
    let beat = 0, still = false;
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); el.dataset.beat = String(beat); };
    return {
      group: "selfcare",
      notes: "What: The SelfCare policy in cao.json declares 22 workers, none disabled. This deck groups them into four crews by what they maintain — dashboard code, rendered experience, docs and discoverability, server and data — and those crews are the next four bands. Each row is one worker's real dispatches on one UTC day, December 10, one tick per Actions run.\n" +
        "Why: All 22 hang off the same orchestrator clock, which ran 70 times that day. Twelve workers have no gate and were dispatched on every tick, 69 or 70 times. Gates in the orchestrator prompt hold the other ten back: Pages health ran four times (every six hours), eight daily workers once each, and documentation discoverability not at all (weekly). Ambiguous history fails closed.\n" +
        "When: Use the roster to distinguish a cadence gate from lack of output. Only the dashboard-code crew is entirely on the fast clock; docs is the reverse, one of six. A dense comb is not output — the next bands show which crews turned their runs into merged work.\n" +
        "Measured: Actions runs API. Day strips: runs created 2026-12-10 UTC. Totals: 2026-11-11..2026-12-11, snapshot 2026-12-11: ungated 1,703–1,706 each; daily 27–35; pages-health 116; documentation-discoverability 6. Runs include pre-activation skips and no-ops; Dec 4–8 credential failures kept every worker idle, so 30-day totals sit below 30 × 70.",
      el,
      enter: dir => { still = false; go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; el.classList.remove("play"); },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; el.classList.remove("play"); go(LAST); },
      tick: time => {
        const on = !still && beat >= 1 && !window.CracktroDeck.reducedMotion();
        el.classList.toggle("play", on);
        if (!on) return;
        // A playhead sweeps the day once every 12 s, so the comb's 20-minute rhythm reads as time.
        const x = (time % 12000) / 12000 * SW;
        heads.forEach(l => { l.setAttribute("x1", x); l.setAttribute("x2", x); });
      },
    };
  },
});
