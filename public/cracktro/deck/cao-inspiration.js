// Interlude (inspiration band): Physical metaphor on canvas — a hospital ward round on a fixed rota.
// Illustrative only: no measured values. The rota's 20-minute cadence cites self-care.md L15-L16.
window.CracktroDeck.slide({
  id: "cao-inspiration",
  css: `
    .ci { color: #f8e3a1; }
    .ci header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .ci h2 { margin: 14px 0 10px; max-width: 1560px; font: 750 64px/1.02 var(--display, var(--sans)); letter-spacing: -.03em; color: #fff8e6; }
    .ci .ci-sub { margin: 0; max-width: 1400px; font: 500 28px/1.3 var(--sans); color: #d9c99a; }
    .ci canvas.ci-ward { position: absolute; left: 110px; top: 300px; width: 1700px; height: 560px; border-radius: 18px; }
    .ci .ci-rota { position: absolute; left: 140px; top: 316px; display: flex; gap: 10px; align-items: center;
      font: 600 16px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; color: #e3b341; }
    .ci .ci-legend { position: absolute; right: 140px; top: 318px; display: flex; gap: 26px; font: 600 17px/1.2 var(--mono); color: #b8a874; }
    .ci .ci-legend i { display: inline-block; width: 14px; height: 14px; margin-right: 8px; vertical-align: -1px; border-radius: 3px; }
    .ci .ci-answer { position: absolute; left: 110px; right: 110px; top: 878px; margin: 0; font: 700 38px/1.15 var(--display, var(--sans));
      color: #fff8e6; opacity: 0; transform: translateY(14px); transition: opacity .6s, transform .6s; }
    .ci .ci-answer b { color: #e3b341; font-weight: 800; }
    .ci[data-beat="2"] .ci-answer { opacity: 1; transform: none; }
    .ci .ck-measured { position: absolute; right: 110px; top: 250px; }
    body.light .ci { color: #3d2e00; }
    body.light .ci h2, body.light .ci .ci-answer { color: #1f2328; }
    body.light .ci .ci-sub { color: #5c4a14; }
    body.light .ci .ci-rota, body.light .ci .ci-answer b { color: #9a6700; }
    body.light .ci .ci-legend { color: #6e5a1f; }
  `,
  build: ({ h, kicker, measured, evidenceButton }) => {
    const D = window.CracktroDeck;
    const W = 1700, H = 560;
    const ROTA = {
      kind: "yaml", title: "SelfCare wakes on a fixed rota", file: ".github/workflows/self-care.md", first: 15,
      href: "https://github.com/githubnext/gh-cao/blob/d0772385fdeacaf942456843c2666debd9f6ae81/.github/workflows/self-care.md?plain=1#L15-L16",
      lines: ["on:", "  schedule: every 20 minutes"],
      note: "The rota in the picture is real: the SelfCare orchestrator is scheduled every 20 minutes. The ward, beds and nurse are an illustration.",
    };

    // Ward geometry (canvas coordinates, 1700×560).
    const BEDS = ["docs", "specs", "glossary", "dashboard", "server", "Pages", "a11y", "CLI"]
      .map((name, i) => ({ name, x: 470 + (i % 4) * 230, y: i < 4 ? 150 : 400 }));
    const NOTE_BED = 6;
    const STATION = { x: 1530, y: 280 };
    const CORRIDOR = 275;
    const CYCLE = 10000;
    // Nurse path: from the rota board along the corridor, stopping at each bed, then to the station.
    const STOPS = [{ x: 360, y: CORRIDOR }];
    BEDS.forEach(b => { STOPS.push({ x: b.x, y: CORRIDOR }); STOPS.push({ x: b.x, y: b.y + (b.y < CORRIDOR ? 62 : -62), bed: b }); STOPS.push({ x: b.x, y: CORRIDOR }); });
    STOPS.push({ x: STATION.x - 90, y: CORRIDOR });
    const segLen = STOPS.slice(1).map((p, i) => Math.hypot(p.x - STOPS[i].x, p.y - STOPS[i].y));
    const pathLen = segLen.reduce((a, b) => a + b, 0);

    const canvas = h("canvas", { class: "ci-ward", width: W * 2, height: H * 2, role: "img",
      "aria-label": "Illustration: a nurse walks a ward round past eight beds named after subsystems, ticking each quiet bed; one bed yields a small chart note that a doctor signs at the station. A clipboard rota ticks every 20 minutes." });
    const ctx = canvas.getContext("2d");
    ctx.scale(2, 2);

    const el = h("section", { class: "slide ci", "data-beat": "0" },
      h("header", {},
        kicker("Interlude"),
        h("h2", {}, "A ward round that never misses a shift"),
        h("p", { class: "ci-sub" }, "Every bed is checked, every shift. Most checks find nothing — and that is the point.")),
      canvas,
      h("div", { class: "ci-rota" }, evidenceButton(ROTA), h("span", {}, "Rota · every 20 minutes")),
      h("div", { class: "ci-legend" },
        h("span", {}, h("i", { style: "background:#3fb950" }), "quiet check"),
        h("span", {}, h("i", { style: "background:#e3b341" }), "chart note = draft PR"),
        h("span", {}, h("i", { style: "background:#79c0ff" }), "human signs")),
      h("p", { class: "ci-answer" }, "Small rounds on a fixed rota, ", h("b", {}, "not heroics"), "."),
      measured({ illustrative: true, note: "metaphor, no measured values" }));

    const pal = () => document.body.classList.contains("light")
      ? { bg: "#fff8e6", floor: "#f3e7c4", line: "#d4c08a", bed: "#ffffff", sheet: "#f6efd8", ink: "#1f2328", dim: "#6e5a1f",
          amber: "#bf8700", ok: "#1a7f37", blue: "#0969da", nurse: "#9a6700", board: "#fdf3d2" }
      : { bg: "#1a150b", floor: "#221b0e", line: "#4a3b17", bed: "#2b2312", sheet: "#3a301a", ink: "#fff8e6", dim: "#b8a874",
          amber: "#e3b341", ok: "#3fb950", blue: "#79c0ff", nurse: "#f8e3a1", board: "#2b2312" };

    const rr = (x, y, w, hh, r) => { ctx.beginPath(); ctx.roundRect(x, y, w, hh, r); };
    const at = d => {
      let left = d;
      for (let i = 0; i < segLen.length; i++) {
        if (left <= segLen[i]) { const a = STOPS[i], b = STOPS[i + 1], u = segLen[i] ? left / segLen[i] : 0; return { x: a.x + (b.x - a.x) * u, y: a.y + (b.y - a.y) * u, i }; }
        left -= segLen[i];
      }
      return { ...STOPS[STOPS.length - 1], i: segLen.length };
    };
    const visitedUpTo = i => BEDS.filter((b, k) => STOPS.findIndex(s => s.bed === b) <= i);

    const person = (x, y, c, label, p, cap) => {
      ctx.fillStyle = c;
      ctx.beginPath(); ctx.arc(x, y - 30, 13, 0, Math.PI * 2); ctx.fill();
      rr(x - 15, y - 14, 30, 38, 10); ctx.fill();
      if (cap) { ctx.fillStyle = p.bg; ctx.fillRect(x - 6, y - 43, 12, 4); }
      if (label) { ctx.fillStyle = p.dim; ctx.font = `600 15px ${D.font("mono")}`; ctx.textAlign = "center"; ctx.fillText(label, x, y + 46); }
    };

    const draw = (beat, t, final) => {
      const p = pal();
      const sans = D.font("sans"), mono = D.font("mono");
      ctx.clearRect(0, 0, W, H);
      rr(0, 0, W, H, 18); ctx.fillStyle = p.bg; ctx.fill();
      ctx.fillStyle = p.floor; ctx.fillRect(330, CORRIDOR - 26, STATION.x - 300, 52);
      ctx.strokeStyle = p.line; ctx.setLineDash([10, 10]); ctx.lineWidth = 2;
      ctx.beginPath(); ctx.moveTo(340, CORRIDOR); ctx.lineTo(STATION.x - 70, CORRIDOR); ctx.stroke(); ctx.setLineDash([]);

      // Clipboard rota.
      const cyc = final ? 8 : Math.floor(t / CYCLE), phase = final ? 1 : (t % CYCLE) / CYCLE;
      rr(40, 60, 250, 450, 16); ctx.fillStyle = p.board; ctx.fill(); ctx.strokeStyle = p.line; ctx.lineWidth = 2; ctx.stroke();
      rr(125, 48, 80, 24, 6); ctx.fillStyle = p.line; ctx.fill();
      ctx.textAlign = "left";
      for (let r = 0; r < 8; r++) {
        const y = 110 + r * 50, mins = r * 20, label = `${String(8 + Math.floor(mins / 60)).padStart(2, "0")}:${String(mins % 60).padStart(2, "0")}`;
        const done = r < cyc, now = !final && r === cyc;
        if (now) { rr(56, y - 22, 218, 38, 8); ctx.fillStyle = p.amber + "33"; ctx.fill(); }
        ctx.fillStyle = now ? p.ink : p.dim; ctx.font = `600 20px ${mono}`; ctx.fillText(label, 72, y + 4);
        ctx.font = `500 17px ${sans}`; ctx.fillText(r === 0 && beat >= 1 ? "1 note" : "round", 150, y + 4);
        if (done) { ctx.strokeStyle = p.ok; ctx.lineWidth = 3; ctx.beginPath(); ctx.moveTo(236, y - 4); ctx.lineTo(244, y + 4); ctx.lineTo(260, y - 12); ctx.stroke(); }
      }

      // Nurse position along the round.
      const d = Math.min(1, phase * 1.08) * pathLen, pos = at(d);
      const seen = new Set(visitedUpTo(pos.i).map(b => b.name));
      const allSeen = final;
      const noteDone = final || cyc > 0 || phase >= .95;

      // Beds.
      BEDS.forEach((b, k) => {
        const up = b.y < CORRIDOR;
        rr(b.x - 80, b.y - 55, 160, 110, 14); ctx.fillStyle = p.bed; ctx.fill(); ctx.strokeStyle = p.line; ctx.lineWidth = 2; ctx.stroke();
        rr(b.x - 70, up ? b.y - 45 : b.y + 15, 140, 30, 8); ctx.fillStyle = p.sheet; ctx.fill();
        ctx.fillStyle = p.ink; ctx.font = `700 22px ${sans}`; ctx.textAlign = "center"; ctx.fillText(b.name, b.x, b.y + (up ? 26 : -12));
        const checked = allSeen || seen.has(b.name);
        if (checked && !(beat >= 1 && k === NOTE_BED && !noteDone)) {
          ctx.fillStyle = p.ok; ctx.beginPath(); ctx.arc(b.x + 66, b.y - (up ? 48 : -48), 13, 0, Math.PI * 2); ctx.fill();
          ctx.strokeStyle = p.bg; ctx.lineWidth = 3; ctx.beginPath(); const cx = b.x + 66, cy = b.y - (up ? 48 : -48);
          ctx.moveTo(cx - 6, cy); ctx.lineTo(cx - 1, cy + 5); ctx.lineTo(cx + 7, cy - 5); ctx.stroke();
        }
        if (beat >= 1 && k === NOTE_BED && checked && !noteDone && phase < .75) {
          rr(b.x + 52, b.y + 34, 28, 30, 4); ctx.fillStyle = p.amber; ctx.fill();
        }
      });
      ctx.fillStyle = p.dim; ctx.font = `600 16px ${mono}`; ctx.textAlign = "left";
      ctx.fillText("quiet check → no-op, move on", 400, 40);

      // Station with doctor.
      rr(STATION.x - 70, STATION.y - 120, 170, 240, 16); ctx.fillStyle = p.board; ctx.fill(); ctx.strokeStyle = p.line; ctx.stroke();
      ctx.fillStyle = p.dim; ctx.font = `600 15px ${mono}`; ctx.textAlign = "center"; ctx.fillText("STATION", STATION.x + 15, STATION.y - 92);
      person(STATION.x + 15, STATION.y + 30, p.blue, "human", p, false);

      // Nurse (agent).
      const n = allSeen ? { x: STATION.x - 110, y: CORRIDOR } : pos;
      person(n.x, n.y, p.nurse, "agent", p, true);

      // Chart note travels from the a11y bed to the station and gets signed.
      if (beat >= 1) {
        const nb = BEDS[NOTE_BED], from = { x: nb.x + 66, y: nb.y + 49 }, to = { x: STATION.x - 32, y: STATION.y - 40 };
        const u = noteDone ? 1 : Math.max(0, Math.min(1, (phase - .75) / .2));
        if (u > 0) {
          const x = from.x + (to.x - from.x) * u, y = from.y + (to.y - from.y) * u - Math.sin(u * Math.PI) * 120;
          rr(x - 26, y - 30, 52, 60, 6); ctx.fillStyle = p.amber; ctx.fill();
          ctx.fillStyle = p.bg; ctx.font = `700 13px ${mono}`; ctx.fillText("DRAFT", x, y - 8);
          ctx.fillText("PR", x, y + 10);
          if (u >= 1) {
            ctx.fillStyle = p.blue; ctx.beginPath(); ctx.arc(x + 24, y - 28, 12, 0, Math.PI * 2); ctx.fill();
            ctx.strokeStyle = p.bg; ctx.lineWidth = 3; ctx.beginPath(); ctx.moveTo(x + 18, y - 28); ctx.lineTo(x + 23, y - 23); ctx.lineTo(x + 31, y - 33); ctx.stroke();
            ctx.fillStyle = p.ink; ctx.font = `600 17px ${sans}`; ctx.fillText("signed by a human", STATION.x + 15, STATION.y + 105);
          }
        }
      }

    };

    const LAST = 2;
    let beat = 0, start = 0, still = false;
    const loops = () => D.animationLoops();
    const go = b => { beat = Math.max(0, Math.min(LAST, b)); el.dataset.beat = String(beat); start = D.now(); draw(beat, 0, still || D.reducedMotion()); };

    return {
      group: "inspiration",
      notes: "What: An interlude image, not data. Picture a ward round: a nurse checks every bed on a fixed rota, most checks find nothing, and now and then a small chart note goes to a doctor who signs it.\n" +
        "Why: The self-care campaign works the same way. The orchestrator wakes every 20 minutes; workers check one area each; a quiet check is a no-op; a finding becomes a small draft pull request that a person decides on.\n" +
        "When: Use it to reset the room before the self-care numbers. The next slide shows the rota is real.",
      el,
      enter: dir => { still = false; go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; go(LAST); },
      tick: () => {
        if (still || D.reducedMotion()) return;
        draw(beat, Math.min(D.now() - start, loops() * CYCLE - 1), false);
      },
    };
  },
});
