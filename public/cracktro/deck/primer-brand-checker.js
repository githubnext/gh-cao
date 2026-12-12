// Primer-brand-checker: a contact sheet of every run in 2026-11-11..2026-12-11. A canvas grid holds one cell per
// dispatched run (row = UTC day, column = 20-minute slot of created_at; a collision takes the next free slot).
// Steps isolate the cancelled runs, the 32 failure reports (circled on the run that filed them), the one run whose
// PR merged, and the all-time history of "Primer branding:" PRs. Data: Actions runs API for
// self-care-primer-brand-checker.lock.yml, the worker's failure issues and PR #21552
// (see public/cracktro/refresh/primer-brand-checker.md).
window.CracktroDeck.slide({
  id: "primer-brand-checker",
  css: `
    .pb { position: absolute; inset: 0; padding: 56px 96px 0; color: #e6edf3; font-family: var(--sans); }
    .pb header h2 { margin: 10px 0 10px; max-width: 34ch; font: 750 52px/1.06 var(--display, var(--sans)); letter-spacing: -.02em; }
    .pb-sheet { position: absolute; left: 96px; top: 292px; width: 1176px; height: 690px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(6, 26, 31, .82); }
    .pb-sheet canvas { position: absolute; left: 78px; top: 40px; width: 1080px; height: 527px; }
    .pb-sheet svg { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
    .pb-sheet .day { fill: #8b949e; font: 550 13px var(--mono); }
    .pb-sheet .hr { fill: #8b949e; font: 550 14px var(--mono); }
    .pb-sheet .tick { stroke: #1f5f66; stroke-width: 1; }
    .pb-sheet .gapt { fill: #b1bac4; font: 600 17px var(--sans); }
    .pb-sheet .gap { fill: rgba(139, 148, 158, .07); stroke: #6e7681; stroke-dasharray: 4 6; }
    .pb-sheet .ruler { fill: #c9d1d9; font: 550 16px var(--mono); }
    .pb-sheet .ruler b, .pb-sheet .rulerb { fill: #f0f6fc; font-weight: 750; }
    .pb-sheet .key { font: 550 16px var(--mono); }
    .pb-sheet .grease { fill: none; stroke: #ff7b72; stroke-width: 3; stroke-linecap: round; stroke-dasharray: 60; stroke-dashoffset: 60;
      opacity: 0; transition: stroke-dashoffset .5s ease, opacity .2s ease; }
    .pb-sheet .grease.v { stroke: #ffa198; }
    .pb[data-step="2"] .pb-sheet .grease { opacity: 1; stroke-dashoffset: 0; }
    .pb-sheet .loupe { fill: none; stroke: #e3b341; stroke-width: 4; opacity: 0; transition: opacity .4s ease; }
    .pb-sheet .loupet { fill: #e3b341; font: 700 18px var(--mono); opacity: 0; transition: opacity .4s ease; }
    .pb[data-step="3"] .pb-sheet .loupe, .pb[data-step="3"] .pb-sheet .loupet { opacity: 1; }
    .pb-side { position: absolute; left: 1300px; right: 96px; top: 292px; }
    .pb-tally { padding: 14px 18px 12px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(8, 36, 43, .9); }
    .pb-tally .t, .pb-card .t { display: flex; justify-content: space-between; align-items: center; gap: 12px; color: #8fd8de; font: 650 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .pb-row { display: grid; grid-template-columns: 22px 1fr 70px; align-items: center; gap: 10px; margin-top: 9px; color: #c9d1d9; font: 550 19px var(--sans); transition: opacity .35s ease; }
    .pb .sw-s { background: #56d4dd; fill: #56d4dd; } .pb .sw-f { background: #f85149; fill: #f85149; } .pb .sw-c { background: #6e7681; fill: #6e7681; } .pb .sw-k { background: #e3b341; fill: #e3b341; }
    body.light .pb .sw-s { background: #0e8a94; fill: #0e8a94; } body.light .pb .sw-f { background: #cf222e; fill: #cf222e; } body.light .pb .sw-c { background: #8c959f; fill: #8c959f; } body.light .pb .sw-k { background: #bf8700; fill: #bf8700; }
    .pb-row .sw { width: 16px; height: 16px; border-radius: 3px; }
    .pb-row .n { color: #f0f6fc; text-align: right; font: 750 24px var(--mono); font-variant-numeric: tabular-nums; }
    .pb-row.keep { margin-top: 12px; padding-top: 10px; border-top: 1px solid #1f5f66; }
    .pb-row.keep .n { color: #e3b341; }
    .pb[data-step="1"] .pb-row:not(.c), .pb[data-step="2"] .pb-row:not(.f), .pb[data-step="3"] .pb-row:not(.keep) { opacity: .35; }
    .pb-cards { position: relative; margin-top: 16px; height: 474px; }
    .pb-card { position: absolute; inset: 0 0 auto 0; padding: 14px 18px 14px; border: 1px solid #1f5f66; border-radius: 12px; background: rgba(8, 36, 43, .9);
      opacity: 0; visibility: hidden; transform: translateY(12px); transition: opacity .4s ease, transform .4s ease, visibility 0s .4s; }
    .pb[data-step="0"] .pb-c0, .pb[data-step="1"] .pb-c1, .pb[data-step="2"] .pb-c2, .pb[data-step="3"] .pb-c3, .pb[data-step="4"] .pb-c4 {
      opacity: 1; visibility: visible; transform: none; transition: opacity .4s ease, transform .4s ease; }
    .pb.rm .pb-card, .pb.rm .pb-row, .pb.rm .grease, .pb.rm .loupe, .pb.rm .loupet { transition: none; }
    .pb-card p { margin: 10px 0 0; color: #c9d1d9; font: 500 20px/1.32 var(--sans); }
    .pb-card p b { color: #f0f6fc; }
    .pb-card q { display: block; margin: 12px 0 0; padding-left: 12px; border-left: 3px solid #ffa198; color: #f0f6fc; font: 500 italic 19px/1.3 var(--sans); }
    .pb-card q::before, .pb-card q::after { content: ""; }
    .pb-card .src { color: #8b949e; font: 500 15px var(--mono); }
    .pb-code { margin: 10px 0 0; padding: 8px 12px; border-radius: 8px; background: #0d1117; color: #c9d1d9; font: 500 15px/1.5 var(--mono); white-space: pre; overflow: hidden; }
    .pb-code .ln { color: #8b949e; } .pb-code .hot { color: #f0f6fc; background: rgba(227, 179, 65, .22); display: inline-block; width: 100%; }
    .pb-code .del { color: #ffa198; } .pb-code .add { color: #7ee787; }
    .pb-split { display: flex; height: 22px; margin-top: 12px; border-radius: 4px; overflow: hidden; }
    .pb-split span { display: block; }
    .pb-legend { display: grid; grid-template-columns: 1fr 46px; gap: 4px 8px; margin-top: 10px; color: #c9d1d9; font: 500 18px/1.25 var(--sans); }
    .pb-legend .n { text-align: right; color: #f0f6fc; font: 700 19px var(--mono); }
    .pb-legend i { display: inline-block; width: 12px; height: 12px; margin-right: 8px; border-radius: 2px; }
    .pb-hist { display: grid; grid-template-columns: repeat(4, 1fr); align-items: end; gap: 14px; height: 170px; margin-top: 14px; }
    .pb-hist div { display: flex; flex-direction: column; align-items: center; justify-content: flex-end; height: 100%; color: #c9d1d9; font: 550 16px var(--mono); }
    .pb-hist .bar { width: 64px; border-radius: 4px 4px 0 0; background: #56d4dd; }
    .pb-hist .bar.now { background: #e3b341; }
    .pb-hist .v { color: #f0f6fc; font: 750 22px var(--mono); margin-bottom: 4px; }
    .pb-hist .m { margin-top: 6px; }
    body.light .pb { color: #1f2328; }
    body.light .pb-sheet, body.light .pb-tally, body.light .pb-card { background: rgba(255, 255, 255, .92); border-color: #8fd8de; }
    body.light .pb-tally .t, body.light .pb-card .t { color: #0e6b73; }
    body.light .pb-row, body.light .pb-card p, body.light .pb-legend, body.light .pb-hist div { color: #424a53; }
    body.light .pb-row .n, body.light .pb-card p b, body.light .pb-card q, body.light .pb-legend .n, body.light .pb-hist .v { color: #1f2328; }
    body.light .pb-row.keep .n { color: #9a6700; }
    body.light .pb-sheet .day, body.light .pb-sheet .hr, body.light .pb-sheet .gapt, body.light .pb-card .src { fill: #57606a; color: #57606a; }
    body.light .pb-sheet .ruler { fill: #424a53; } body.light .pb-sheet .rulerb { fill: #1f2328; }
    body.light .pb-sheet .tick { stroke: #8fd8de; }
    body.light .pb-sheet .grease, body.light .pb-sheet .grease.v { stroke: #cf222e; }
    body.light .pb-sheet .loupe { stroke: #9a6700; } body.light .pb-sheet .loupet { fill: #9a6700; }
    body.light .pb-code { background: #f6f8fa; color: #24292f; } body.light .pb-code .ln { color: #57606a; } body.light .pb-code .hot { color: #1f2328; }
    body.light .pb-code .del { color: #cf222e; } body.light .pb-code .add { color: #1a7f37; }
    body.light .pb-card q { border-left-color: #cf222e; }
    body.light .pb-hist .bar { background: #0e8a94; } body.light .pb-hist .bar.now { background: #bf8700; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    const D = () => window.CracktroDeck;
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const SRC = ".github/workflows/self-care-primer-brand-checker.md";
    // One string per UTC day (2026-11-11 .. 2026-12-11), one character per 20-minute slot of created_at:
    // s = success, f = failure, c = cancelled, . = no run. A run whose slot was taken moved to the next free slot.
    const ROWS = [
      "..........................................................ssf.ssssssssss",
      ".ssssssssssssssssssssssssssssssssssfsssssssssssssssssssssssfssssssssssss",
      ".ssssssssssfscfssf.ccccfcccsscsccccsfccfccfcssccsssscfccfccsccsccccsfsff",
      ".ffcssssfsssfcfssffccfcsscffcccccsssssfcccsfccccfssfccfcsffcccfcscfcfccc",
      ".cccsfcsfscfccfscffccfsssccfcccssccffsfcfsfffcssccscccssfscfssccfffcfcfs",
      ".f.cssfccfsffsfsccfs.cf.fsc.fcffscccsccfc.fscfsffcccccsfcccfsccfsccssfss",
      ".ffcssccffsfsfscffffcfccfccfcsffssscscsccfcscsccffssscfccscscccsccfscccc",
      ".fcscs.ccfcssccfscscsfccfscssccfsfccffssccfcsfccccfcsccf....ccfscfccssff",
      ".ssccfccfccscccsf..cfsffcfcccfccfccffsfcfcccfccfcsfccfcsfcf.sscccfcccsss",
      ".cccffccfccsccfccf.ccsssfccfs.ccscfsscfcsfscfcfcccccscccsccccfcccccfcscf",
      ".sfscffccssssfcsff.cccsssccsccscsccfcsfscfsssfscf.ccsccsfcsfsfscscccsscf",
      ".ssccfcsfcccsccscfccsccffccscsccfssfccssssccfcccscfsffccsfcccffcccssccff",
      ".scsss.cccccsccscsffsccsfsffccsccccfsccccfcccffccccffssccccsscccsccccscc",
      ".fscsfcssscfcsfcsffscfscscffccscccccssccsssscfcsfccsssscccscccsfccsfsscc",
      ".cccsfccccsccsscff.fscccsfcfccscssccfccsccscsfccfscssfsffscccsfssfcfcccs",
      ".fccffsfsssssssssffcccccfcccccfsssccfcccsffcccccffcsccfccccsccssccfccfcf",
      ".scccsccsccfcffscffcccccfccfccfccfcffcfcccfssfcccccsccccfccccccccccccfcs",
      ".sfscfsffsccsssccffscfcccscfsfcccfcffssfcffsfcccfccfccfffcccccfscsffsfcs",
      ".cfcfcfscscffcccsfffscfsscfscscccfssfsccfffccfccfcffcccccsfsfsffffcffsss",
      ".c.ccsfscsscfscfcsffffccfccsccfcccsffcssscsfcscccffcccssscccscfcsfffcccc",
      "..fs.sffccsfsccfscff.ccf.sccscscsfccfsfscsccsfccfccscsffcfsffcssfsfcffcc",
      ".f.f.ccsfccfscfsccff.ssf.fscscfcffccfs..csffffccccffcfffsffcfffccsffcscf",
      "..ff.cffs.cccccssfsf.fsc.sccsfffsfcsfsssff.ff...........................",
      "........................................................................",
      "........................................................................",
      "........................................................................",
      "........................................................................",
      "........................................................................",
      ".fffcfcss.sfsssfcffsfsfsfcccscfccfccffscccfssffsfcsfccfcccccsfcsscfcfsss",
      ".f.fccfscfccsscsfcsffcsf.fcfcsccsfsfffcfcfsccsccfffscfcsffsssffcssccsfsf",
      ".s.cccscsffcccsfssffsccfccfssfccfssf.sfsccfscfccscffsssfsf..............",
    ];
    // Each failure report (issue number) circled on the run that filed it: [issue, day row, slot, reason], reason
    // v = the agent says the validation gate could not pass, g = Primer guidance unavailable, o = run-level failure.
    const REPORTS = [
      [20684, 1, 35, "o"], [20709, 1, 59, "o"], [20754, 2, 11, "g"], [20880, 3, 12, "v"], [20956, 4, 14, "v"],
      [21039, 5, 11, "o"], [21051, 5, 18, "g"], [21129, 6, 17, "v"], [21197, 7, 21, "v"], [21254, 8, 22, "v"],
      [21263, 8, 36, "o"], [21299, 9, 24, "v"], [21318, 9, 53, "o"], [21325, 9, 61, "o"], [21358, 10, 31, "v"],
      [21400, 11, 32, "v"], [21427, 12, 27, "o"], [21430, 12, 35, "v"], [21471, 13, 35, "v"], [21522, 14, 36, "g"],
      [21573, 15, 36, "v"], [21627, 16, 38, "g"], [21737, 17, 39, "v"], [21868, 18, 40, "g"], [21893, 18, 54, "o"],
      [21985, 19, 35, "o"], [21998, 19, 43, "v"], [22057, 20, 45, "v"], [22115, 21, 46, "v"], [22339, 28, 1, "v"],
      [22422, 29, 49, "o"], [22430, 29, 57, "o"],
    ];
    const KEEP = [15, 8]; // run 45744950711, 2026-11-26 02:49Z, opened PR #21552
    // History of "Primer branding:" PRs by creation month: [month, merged, closed unmerged].
    const HIST = [["Sep", 25, 1], ["Oct", 8, 1], ["Nov", 1, 0], ["Dec", 0, 0]];

    const COLS = 72, NROW = ROWS.length, PX = 15, PY = 17, CW = 12, CH = 13, GX = 78, GY = 40;
    const cells = [];
    ROWS.forEach((row, d) => { for (let k = 0; k < COLS; k++) if (row[k] !== ".") cells.push([d, k, row[k]]); });
    const N = cells.length;
    const tally = c => cells.filter(x => x[2] === c).length;
    const SUC = tally("s"), FAIL = tally("f"), CAN = tally("c");
    const REP = REPORTS.length, rep = c => REPORTS.filter(r => r[3] === c).length;
    const RV = rep("v"), RG = rep("g"), RO = rep("o");
    const ALL = HIST.reduce((a, m) => a + m[1] + m[2], 0), MERGED = HIST.reduce((a, m) => a + m[1], 0);

    const canvas = h("canvas", { width: COLS * PX * 2, height: NROW * PY * 2, "aria-hidden": "true" });
    const ctx = canvas.getContext("2d");
    const pal = () => document.body.classList.contains("light")
      ? { s: "#0e8a94", f: "#cf222e", c: "#8c959f", e: "rgba(31,35,40,.06)" }
      : { s: "#56d4dd", f: "#f85149", c: "#6e7681", e: "rgba(201,209,217,.05)" };
    let shown = 0, step = 0;
    const draw = () => {
      if (!ctx) return;
      const p = pal();
      ctx.setTransform(2, 0, 0, 2, 0, 0);
      ctx.clearRect(0, 0, COLS * PX, NROW * PY);
      ctx.fillStyle = p.e;
      for (let d = 0; d < NROW; d++) for (let k = 0; k < COLS; k++) ctx.fillRect(k * PX, d * PY, CW, CH);
      const focus = step === 1 ? "c" : step === 2 ? "f" : null;
      for (let i = 0; i < shown; i++) {
        const [d, k, c] = cells[i];
        ctx.globalAlpha = step === 3 ? (d === KEEP[0] && k === KEEP[1] ? 1 : .14) : focus && c !== focus ? .16 : 1;
        ctx.fillStyle = step === 1 && c === "c" ? (document.body.classList.contains("light") ? "#57606a" : "#c9d1d9") : p[c];
        ctx.fillRect(k * PX, d * PY, CW, CH);
      }
      ctx.globalAlpha = 1;
    };

    const cx = k => GX + k * PX + CW / 2, cy = d => GY + d * PY + CH / 2;
    const dayLabel = d => (d <= 19 ? `Nov ${11 + d}` : `Dec ${d - 19}`);
    const days = [0, 7, 14, 21, 28, 30].map(d => s("text", { class: "day", x: GX - 10, y: cy(d) + 5, "text-anchor": "end" }, dayLabel(d)));
    const hours = [0, 6, 12, 18, 24].map(hr => [
      s("line", { class: "tick", x1: GX + hr * 3 * PX - 2, x2: GX + hr * 3 * PX - 2, y1: GY - 8, y2: GY + NROW * PY }),
      s("text", { class: "hr", x: GX + hr * 3 * PX - 2, y: GY - 14, "text-anchor": hr === 24 ? "end" : hr === 0 ? "start" : "middle" }, `${String(hr).padStart(2, "0")}:00`)]).flat();
    const g0 = GY + 23 * PY - 2, g1 = GY + 28 * PY - 3;
    const marks = REPORTS.map(([n, d, k, r]) => s("circle", { class: `grease ${r}`, cx: cx(k), cy: cy(d), r: 10, transform: `rotate(-80 ${cx(k)} ${cy(d)})` },
      s("title", {}, `#${n}`)));
    const kx = cx(KEEP[1]), ky = cy(KEEP[0]);
    const sw = (x, c, label) => [s("rect", { class: `sw-${c}`, x, y: 640, width: 14, height: 14, rx: 2 }), s("text", { class: "key", x: x + 22, y: 653, fill: "currentColor" }, label)];
    const sheet = h("div", { class: "pb-sheet" }, canvas,
      s("svg", { viewBox: "0 0 1176 690", role: "img",
        "aria-label": `Contact sheet of ${N} Primer brand-check runs, November 11 to December 11 2026: one cell per run, one row per UTC day, one column per 20-minute slot. ${SUC} succeeded, ${FAIL} failed and ${CAN} were cancelled; no runs December 4 to 8. ${REP} failure reports are circled on the runs that filed them. One run, November 26 at 02:49 UTC, opened the only PR that merged.` },
        ...days, ...hours,
        s("rect", { class: "gap", x: GX - 4, y: g0, width: COLS * PX + 2, height: g1 - g0, rx: 6 }),
        s("text", { class: "gapt", x: GX + COLS * PX / 2, y: (g0 + g1) / 2 + 6, "text-anchor": "middle" }, "Dec 4–8 · no dispatches (orchestrator credential outage)"),
        ...marks,
        s("circle", { class: "loupe", cx: kx, cy: ky, r: 26 }),
        s("line", { class: "loupe", x1: kx + 19, y1: ky + 19, x2: kx + 44, y2: ky + 44 }),
        s("text", { class: "loupet", x: kx + 50, y: ky + 62 }, "Nov 26 02:49 · PR #21552"),
        s("text", { class: "ruler", x: GX, y: 606 }, "1 cell = 1 dispatched run · row = one UTC day · column = 20-minute slot"),
        s("g", { style: "color: var(--pb-key, #c9d1d9)" },
          ...sw(GX, "s", `success ${SUC}`), ...sw(GX + 200, "f", `failure ${FAIL}`), ...sw(GX + 400, "c", `cancelled ${CAN}`),
          s("text", { class: "ruler", x: GX + COLS * PX, y: 653, "text-anchor": "end" }, "runs are dispatches, not work"))));

    const row = (cls, color, label, n) => {
      const v = h("span", { class: "n" }, "0");
      return { v, n, el: h("div", { class: `pb-row ${cls}` }, h("span", { class: `sw sw-${color}` }), h("span", {}, label), v) };
    };
    const rS = row("s", "s", "Succeeded", SUC), rF = row("f", "f", "Failed", FAIL), rC = row("c", "c", "Cancelled", CAN);
    const rK = row("keep", "k", "Merged PRs", 1);
    const counters = [rS, rF, rC];

    const cancelEv = { evidence: {
      kind: "yaml", title: "self-care-primer-brand-checker.md · one run per target; a new dispatch cancels the old", file: ".github/workflows/self-care-primer-brand-checker.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-primer-brand-checker.md?plain=1#L105-L111", first: 105, mark: [105, 108, 109, 111],
      lines: ["timeout-minutes: 25", "tracker-id: self-care-primer-brand-checker",
        "run-name: \"SelfCare Primer brand · ${{ inputs.target_repo }} · ${{ inputs.safe_output_mode || 'review' }}\"",
        "concurrency:", "  group: \"${{ github.workflow }}-${{ inputs.target_repo }}\"", "  job-discriminator: ${{ github.run_id }}", "  cancel-in-progress: true"],
      note: `One concurrency group per target repository, with cancel-in-progress. Runs were dispatched about every 20 minutes and a cancelled run lasted a median 19.2 minutes, consistent with each new dispatch cancelling the run still in progress. The per-run cause of the 723 cancellations is not recorded.`,
    } }.evidence;
    const gateEv = { evidence: {
      kind: "markdown", title: "self-care-primer-brand-checker.md · the five-command validation gate", file: ".github/workflows/self-care-primer-brand-checker.md",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-primer-brand-checker.md?plain=1#L169-L177", first: 169, mark: [175],
      lines: ["2. Run all dashboard validation commands:", "", "   ```bash", "   npm --prefix dashboard/site run typecheck", "   npm --prefix dashboard/site run lint",
        "   npm --prefix dashboard/site test", "   npm --prefix dashboard/site run test:e2e", "   npm --prefix dashboard/site run build", "   ```"],
      note: "Line 204 of the same prompt: \"Do NOT open a pull request when any validation command fails.\" A fix that passes typecheck, lint and build is still dropped when the end-to-end suite cannot run in the runner.",
    } }.evidence;
    const issueEv = { evidence: {
      kind: "issue", title: "#22339 [aw] SelfCare / Primer: reported incomplete result",
      href: "https://github.com/githubnext/gh-cao/issues/22339", first: 9, mark: [12],
      lines: ["> [!WARNING]", "> **Task Could Not Be Completed**: The workflow recorded a `report_incomplete` signal: the task was not completed or completion could not be confirmed.", "", "- **Reported reason (agent-declared, unverified):** `Validation could not pass in this environment, so no PR was opened as required.`"],
      outcome: "Open · filed 2026-12-09",
      note: `16 of the 32 failure reports give this kind of reason: a fix was ready or reverted because the validation gate could not pass in the runner (unit suite killed with exit 137, end-to-end browsers unavailable). 5 say Primer guidance could not be retrieved; 11 are run-level failures (timeouts, no terminal output, startup). Reasons are agent-declared and unverified.`,
    } }.evidence;
    const prEv = { evidence: {
      kind: "pull", title: "#21552 Primer branding: Raise sub-caption type to Primer caption size",
      href: "https://github.com/githubnext/gh-cao/pull/21552", first: 19, mark: [20, 21, 22, 24],
      lines: ["### Validation", "- `typecheck`: pass", "- `lint`: pass", "- `build`: pass", "- `test` (vitest): 4097 passed. `dashboard-current-status.test.js` (\"keeps declared status queries...\") hit its 5s timeout under full-suite load, but passes in isolation (21/21).", "- `test:e2e`: all Chromium and Edge projects passed (261 passed). The `desktop-safari` and `iphone-safari` projects fail because the Playwright WebKit browser is not installed in this runner; a baseline run without my changes fails the same way (`pwa-compatibility.spec.js`, `desktop-safari`). Those projects could not be validated here, so `npm run test:e2e` is not fully green in this environment. Reviewers should confirm in CI."],
      outcome: "Merged · 2026-11-26, 2 h 20 min after opening",
      note: "Opened by run 45744950711 (created 2026-11-26 02:49Z). +8 −8 in 5 files. The one PR that merged in the window shipped by reporting the same environment gap that stopped the others.",
    } }.evidence;

    const cl = (n, text, cls) => h("span", { class: cls || "" }, h("span", { class: "ln" }, `${n}  `), text);
    const c0 = h("div", { class: "pb-card pb-c0" },
      h("div", { class: "t" }, h("span", {}, "The sheet")),
      h("p", {}, "Every cell is one dispatch of the Primer brand worker, about ", h("b", {}, "70 a day"), ". Teal finished, red failed, grey was cancelled."),
      h("p", {}, "Nov 12 is almost all teal. From Nov 13, grey and red take over and never leave."));
    const c1 = h("div", { class: "pb-card pb-c1" },
      h("div", { class: "t" }, h("span", {}, `${CAN} cancelled`), evidenceButton(cancelEv)),
      h("p", {}, "Median life of a cancelled run: ", h("b", {}, "19.2 min"), ". Dispatches arrive every ~20 min, and the config keeps one run per target:"),
      h("pre", { class: "pb-code" }, cl(105, "timeout-minutes: 25"), "\n", cl(108, "concurrency:"), "\n",
        cl(109, "  group: …-${{ inputs.target_repo }}", "hot"), "\n", cl(111, "  cancel-in-progress: true", "hot")),
      h("p", {}, "Consistent with each new dispatch cancelling the one still working. Per-run cause unrecorded."));
    const W = n => `width:${(n / REP) * 100}%`;
    const c2 = h("div", { class: "pb-card pb-c2" },
      h("div", { class: "t" }, h("span", {}, `${REP} failure reports`), h("span", {}, evidenceButton(gateEv), " ", evidenceButton(issueEv))),
      h("div", { class: "pb-split" }, h("span", { style: `${W(RV)};background:#ffa198` }), h("span", { style: `${W(RG)};background:#e3b341` }), h("span", { style: `${W(RO)};background:#6e7681` })),
      h("div", { class: "pb-legend" },
        h("span", {}, h("i", { style: "background:#ffa198" }), "validation gate could not pass"), h("span", { class: "n" }, String(RV)),
        h("span", {}, h("i", { style: "background:#e3b341" }), "Primer guidance unavailable"), h("span", { class: "n" }, String(RG)),
        h("span", {}, h("i", { style: "background:#6e7681" }), "timeout, no output, startup"), h("span", { class: "n" }, String(RO))),
      h("q", {}, "Primer brand fix was ready but the required e2e validation could not pass in this runner."),
      h("div", { class: "src" }, "#22115 · agent-declared, unverified"),
      h("p", {}, "The prompt: ", h("b", {}, "no PR when any validation command fails"), "."));
    const c3 = h("div", { class: "pb-card pb-c3" },
      h("div", { class: "t" }, h("span", {}, "The one keeper"), evidenceButton(prEv)),
      h("p", {}, h("b", {}, "#21552"), " · 8 captions raised to Primer's smallest step · +8 −8, 5 files · merged in 2 h 20 min."),
      h("pre", { class: "pb-code" }, h("span", { class: "del" }, "- font-size: .625rem;"), "\n", h("span", { class: "add" }, "+ font-size: .75rem;"), "\n", h("span", { class: "ln" }, "  /* = --brand-text-caption-size */")),
      h("p", {}, "Its own body: test:e2e ", h("b", {}, "“not fully green in this environment”"), ", WebKit missing. It said so and opened the PR anyway."));
    const maxH = Math.max(...HIST.map(m => m[1]));
    const c4 = h("div", { class: "pb-card pb-c4" },
      h("div", { class: "t" }, h("span", {}, "Merged “Primer branding:” PRs")),
      h("div", { class: "pb-hist" }, ...HIST.map(([m, n], i) => h("div", {},
        h("span", { class: "v" }, String(n)), h("span", { class: `bar${i >= 2 ? " now" : ""}`, style: `height:${Math.max(3, (n / maxH) * 110)}px` }), h("span", { class: "m" }, m)))),
      h("p", {}, `All time: ${ALL} PRs, ${MERGED} merged. In this window, half the failure reports name the runner's test gate.`),
      h("p", {}, h("span", { class: "src" }, "Reasons are agent-declared; cancellation cause inferred from config.")));

    const el = h("section", { class: "slide pb", "data-step": "0" },
      h("header", {},
        kicker("Rendered experience · Primer brand worker"),
        h("h2", {}, `${N.toLocaleString("en-US")} brand-check runs, one merged PR: most give-ups blame the test gate, not the brand`),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11", values: [["runs", N.toLocaleString("en-US")], ["failure reports", REP], ["merged PRs", 1]] })),
      sheet,
      h("div", { class: "pb-side" },
        h("div", { class: "pb-tally" }, h("div", { class: "t" }, h("span", {}, "Runs in the window")), rS.el, rF.el, rC.el, rK.el),
        h("div", { class: "pb-cards" }, c0, c1, c2, c3, c4)));

    const DUR = 3600, TOTAL = 4;
    let start = 0, still = false, done = false;
    const setCounts = () => {
      const seen = cells.slice(0, shown);
      counters.forEach(r => { r.v.textContent = String(seen.filter(x => x[2] === r.el.classList[1]).length); });
      rK.v.textContent = shown >= N ? "1" : "0";
    };
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); draw(); };
    const finish = () => { done = true; shown = N; setCounts(); draw(); };
    const STEPS = [
      `Contact sheet: one cell per run, one row per UTC day, one column per 20-minute slot. ${N} dispatches from November 11 to December 11 (none on December 4 to 8): ${SUC} succeeded, ${FAIL} failed, ${CAN} were cancelled.`,
      `Cancelled runs light up: ${CAN} of them, median 19.2 minutes. The config keeps one run per target with cancel-in-progress, and dispatches come about every 20 minutes, so a new dispatch likely cancels the one still working.`,
      `${REP} failure reports, circled on the runs that filed them. ${RV} say the validation gate could not pass in the runner, ${RG} that Primer guidance was unavailable, ${RO} are timeouts or startup failures. The prompt forbids a PR when any validation command fails.`,
      "The one keeper: run 45744950711 on November 26 opened PR #21552, raising eight 10px captions to Primer's 12px caption size. It merged in 2 hours 20 minutes, and its own body says the end-to-end suite was not fully green in the runner.",
      `Limits: ${ALL} Primer-branding PRs all time, ${MERGED} merged: 25 in September, 8 in October, 1 in November, none in December. Runs are not work; reasons are agent-declared and the cancellation cause is inferred from config.`,
    ];
    return {
      group: "experience",
      el,
      notes: `What: The Primer brand worker was dispatched ${N} times in the window and one run produced a PR that merged (#21552). It filed ${REP} failure reports; ${RV} of them say a fix was ready or reverted because the dashboard validation gate could not pass in the runner.\nWhy: Its prompt forbids a PR when any of five validation commands fails, and the runner kills the unit suite (exit 137) or lacks the WebKit browser for end-to-end tests. The one merged PR said the same gap out loud and shipped anyway; the rest gave up. Brand output fell from 25 merged PRs in September to 1 in November.\nWhen: 2026-11-11 to 2026-12-11. Cancellations start on Nov 13; no dispatches Dec 4–8 during the orchestrator credential outage. #21552 opened 2026-11-26 03:13Z and merged 05:33Z.\nMeasured: ${N} runs of self-care-primer-brand-checker.lock.yml created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:10Z: ${SUC} success, ${FAIL} failure, ${CAN} cancelled (median 19.2 min). ${REP} failure issues (21 report-incomplete; reasons agent-declared, unverified), 30 closed not planned. All-time "Primer branding:" PRs: ${ALL}, ${MERGED} merged. Runs are not work.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the Primer brand worker was dispatched ${N} times: ${SUC} runs succeeded, ${FAIL} failed and ${CAN} were cancelled. One run opened a PR that merged, #21552, which raised eight 10px captions to Primer's 12px caption size. The worker filed ${REP} failure reports; ${RV} of them say the required dashboard validation could not pass in the runner, and the prompt forbids a PR when any validation command fails. The merged PR reported the same end-to-end gap in its body. Merged branding PRs fell from 25 in September to 1 in November.`,
        blocks: [
          { type: "table", caption: `Run outcomes, ${N} runs (2026-11-11..2026-12-11)`, columns: ["Outcome", "Runs", "Median duration"],
            rows: [["Success", String(SUC), "7.7 min"], ["Failure", String(FAIL), "17.2 min"], ["Cancelled", String(CAN), "19.2 min"]] },
          { type: "table", caption: `Failure reports by stated reason (${REP} issues)`, columns: ["Reason (agent-declared)", "Reports"],
            rows: [["Validation gate could not pass in the runner", String(RV)], ["Primer guidance could not be retrieved", String(RG)], ["Timed out, no terminal output, failed at startup or model unavailable", String(RO)]] },
          { type: "code", text: "# .github/workflows/self-care-primer-brand-checker.md\nconcurrency:\n  group: \"${{ github.workflow }}-${{ inputs.target_repo }}\"\n  cancel-in-progress: true\n...\n- Do NOT open a pull request when any validation command fails." },
          { type: "table", caption: "Merged \"Primer branding:\" PRs by month opened (all time)", columns: ["Month", "Merged", "Closed unmerged"],
            rows: HIST.map(([m, a, b]) => [`${m} 2026`, String(a), String(b)]) },
          { type: "text", text: `Limits: runs are dispatches, not work. Failure reasons come from the agent's report_incomplete messages, which are unverified. The cause of individual cancellations is not recorded; the concurrency config and the 19.2-minute median make supersession likely. No dispatches 2026-12-04..08 (orchestrator credential outage). The all-time count excludes #482, which added the workflow and is not prefixed.` },
        ],
      },
      enter: dir => {
        still = false; start = D().now(); done = false;
        el.classList.toggle("rm", D().reducedMotion());
        show(dir < 0 ? TOTAL : 0);
        if (dir < 0 || D().reducedMotion()) finish(); else { shown = 0; setCounts(); draw(); }
      },
      leave: () => { still = false; },
      still: () => { still = true; finish(); show(TOTAL); },
      tick: () => {
        if (done || still) return;
        const p = Math.min(1, (D().now() - start) / DUR);
        shown = Math.round((1 - (1 - p) ** 2) * N); setCounts(); draw();
        if (p >= 1) finish();
      },
      onNext: () => {
        if (!done) { finish(); return true; }
        if (step < TOTAL) { show(step + 1); return true; }
        return false;
      },
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
