// Frozen slide (intro band): change it only on an explicit request naming cao-timeline.
window.CracktroDeck.slide({
  id: "cao-timeline",
  css: `
    .cao-history { --cao-gutter: 120px; --cao-top: 262px; color: #f0f6fc; }
    .cao-history header { position: absolute; top: 48px; inset-inline: var(--cao-gutter); }
    .cao-top { display: flex; justify-content: space-between; align-items: center; gap: 40px; }
    .cao-kicker { color: #5fed83; font: 650 20px/1.2 var(--mono); letter-spacing: .16em; text-transform: uppercase; }
    .cao-legend { display: flex; gap: 22px; margin: 0; padding: 0; list-style: none; font: 550 18px/1.2 var(--sans); color: #c9d1d9; }
    .cao-legend li { display: flex; align-items: center; gap: 8px; }
    .cao-legend i { width: 14px; height: 14px; border-radius: 3px; background: var(--k); }
    .cao-legend .core i { width: 18px; height: 18px; transform: rotate(45deg); }
    .cao-history h1 { margin: 14px 0 10px; font: 750 62px/1 var(--display); letter-spacing: -.03em; }
    .cao-history header p { margin: 0; font: 450 24px/1.25 var(--sans); color: #c9d1d9; }
    .cao-history header p b { color: #5fed83; font-weight: 650; }
    .ca-map { position: absolute; top: var(--cao-top); inset-inline-end: var(--cao-gutter); width: 1220px; height: 650px;
      font-family: var(--sans); }
    .ca-map .bound { fill: #0d1117d9; stroke: #30363d; stroke-width: 1.5; }
    .ca-map .bound.core { stroke: #2ea04380; }
    .ca-map .bound.opt { fill: #8b949e0d; stroke: #8b949e; stroke-dasharray: 7 6; }
    .ca-map .blabel { font: 600 15px/1 var(--mono); letter-spacing: .08em; text-transform: uppercase; fill: #8b949e; }
    .ca-map .core .blabel { fill: #3fb950; }
    .ca-map .bhead .ico { fill: #3fb950; }
    .ca-map .imports { font: italic 400 15px/1 var(--mono); fill: #8b949e; }
    .ca-map .fchip rect { fill: #161b22; stroke: #3fb950; stroke-width: 1.2; }
    .ca-map .fchip .ico { fill: #e6edf3; }
    .ca-map .fchip .fname { font: 600 15px/1 var(--mono); fill: #e6edf3; }
    .ca-map .node rect { fill: #161b22; stroke: var(--k); stroke-opacity: .75; stroke-width: 1.5; }
    .ca-map .node .ico { fill: var(--k); }
    .ca-map .node text { font: 600 24px/1 var(--sans); fill: #f0f6fc; }
    .ca-map .node.small text { font-size: 20px; }
    .ca-map .edge { fill: none; stroke-width: 2.5; }
    .ca-map .edge.core { stroke: #3fb950; stroke-opacity: .6; }
    .ca-map .edge.ctl { stroke: #3fb950; stroke-dasharray: 6 6; }
    .ca-map .edge.read { stroke: #8b949e; stroke-dasharray: 8 7; animation: ca-flow 1.2s linear infinite; }
    @keyframes ca-flow { to { stroke-dashoffset: -30; } }
    .ca-map .elabel { font: 500 15px/1 var(--mono); fill: #8b949e; }
    .ca-map .part { opacity: 0; transition: opacity .6s; }
    .ca-map .part.on { opacity: 1; }
    .ca-map:has(.admission.on) .before-admission,
    .ca-map:has(.authority.on) .before-authority { opacity: 0; }
    .ca-map .part.new .pop { animation: ca-pop 1.1s ease-out; transform-box: fill-box; transform-origin: center; }
    @keyframes ca-pop { 0% { transform: scale(.7); filter: drop-shadow(0 0 0 var(--k)); } 45% { transform: scale(1.08); filter: drop-shadow(0 0 18px var(--k)); } 100% { transform: none; filter: none; } }
    .ca-map .tok { fill: #3fb950; filter: drop-shadow(0 0 7px #3fb950); offset-rotate: 0deg; animation: ca-tok 4s cubic-bezier(.4,0,.6,1) infinite; }
    .ca-map .tok:nth-of-type(2) { animation-delay: .3s; }
    .ca-map .tok:nth-of-type(3) { animation-delay: .6s; }
    @keyframes ca-tok { 0% { offset-distance: 0%; opacity: 0; } 5% { opacity: 1; } 92% { opacity: 1; } 100% { offset-distance: 100%; opacity: 0; } }
    @media (prefers-reduced-motion: reduce) { .ca-map .tok { display: none; } .ca-map .edge.read { animation: none; } }
    .cao-rail { position: absolute; top: var(--cao-top); inset-inline-start: var(--cao-gutter); width: 400px; height: 650px; --c: #3fb950; }
    .cr-note { position: absolute; top: 0; left: 0; margin: 0; font: 550 16px/1.2 var(--mono); color: #8b949e; }
    .cr-axis, .cr-fill { position: absolute; left: 17px; top: 92px; width: 4px; border-radius: 2px; }
    .cr-axis { height: 530px; background: #f0f6fc24; }
    .cr-fill { height: 0; background: linear-gradient(#2da44e30, #2da44e); }
    .cr-head { position: absolute; left: 8px; top: 81px; width: 22px; height: 22px; border-radius: 50%; background: #f0f6fc;
      box-shadow: 0 0 0 6px #2da44e59; z-index: 1; }
    .cr-list { margin: 0; padding: 0; list-style: none; }
    .cr-ev { position: absolute; left: 0; right: 0; height: 96px; }
    .cr-dot { position: absolute; left: 10px; top: 39px; width: 18px; height: 18px; box-sizing: border-box; border-radius: 50%;
      background: #0d1117; border: 3px solid #f0f6fc4d; transition: border-color .3s, background .3s; }
    .cr-ev.core .cr-dot { border-radius: 3px; transform: rotate(45deg); }
    .cr-ev.on .cr-dot { border-color: var(--c); background: var(--c); }
    .cr-card { position: absolute; left: 48px; right: 0; top: 0; bottom: 0; box-sizing: border-box; display: flex; flex-direction: column;
      justify-content: center; gap: 6px; padding: 10px 16px; border-radius: 12px; background: #161b22f0; opacity: .62;
      border: 1px solid #484f58; border-left: 4px solid var(--c); transition: opacity .3s, border-color .3s, box-shadow .3s; }
    .cr-ev.on .cr-card { opacity: .86; }
    .cr-ev.cur .cr-card { opacity: 1; border-color: var(--c); box-shadow: 0 0 0 1px var(--c), 0 0 24px -6px var(--c); }
    .cr-card time { font: 600 16px/1 var(--mono); color: #8b949e; }
    .cr-card b { font: 700 22px/1.2 var(--sans); color: #f0f6fc; }
    .cao-foot { position: absolute; left: var(--cao-gutter); right: 760px; bottom: 56px; display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px 28px;
      padding-top: 14px; border-top: 1px solid #8b949e55; }
    .cao-foot p { flex-basis: 100%; margin: 0; font: 500 17px/1.3 var(--mono); color: #8b949e; }
    .cao-history a, .cao-controls button { color: #7ee787; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-foot a { font: 550 20px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { position: absolute; right: var(--cao-gutter); bottom: 56px; display: flex; gap: 12px; align-items: center; }
    .cao-controls button { background: #101c16; border: 1px solid #4d805a; border-radius: 8px;
      padding: 9px 16px; font: 650 20px/1.2 var(--sans); cursor: pointer; }
  `,
  build: ({ h }) => {
    const { aw, deck } = window.CracktroDeck;
    const { events: milestones, end, source } = window.CaoCracktroHistory;
    const kinds = {
      core: { label: "Governs every run", color: "#3fb950" },
      optional: { label: "Optional: cannot widen authority", color: "#8b949e" },
    };
    // Five of the generated milestones: the three control-core steps plus the first dashboard and hosting layers.
    const shown = ["2026-07-16", "2026-09-01", "2026-09-02", "2026-10-21", "2026-12-06"];
    const events = milestones.filter((event) => shown.includes(event.date)).map((event) => {
      const kind = event.kind === "core" ? "core" : "optional";
      return { ...event, kind, color: kinds[kind].color, big: kind === "core" };
    });
    const dateLabel = new Intl.DateTimeFormat("en", { dateStyle: "medium", timeZone: "UTC" });
    const dayOf = (iso) => Date.parse(`${iso}T00:00:00Z`);
    const dates = events.map(({ date }) => dayOf(date));
    const evidence = h("a", { class: "cao-milestone-source", href: events[0].url });
    // Component diagram: each component and edge appears when the playhead reaches the milestone that introduced it.
    // Octicons paths: Primer Octicons 19.33.0 (MIT), copied from dashboard/site/src/octicon-sprite.js.
    const OCT = {"file": ["M2 1.75C2 .784 2.784 0 3.75 0h6.586c.464 0 .909.184 1.237.513l2.914 2.914c.329.328.513.773.513 1.237v9.586A1.75 1.75 0 0 1 13.25 16h-9.5A1.75 1.75 0 0 1 2 14.25Zm1.75-.25a.25.25 0 0 0-.25.25v12.5c0 .138.112.25.25.25h9.5a.25.25 0 0 0 .25-.25V6h-2.75A1.75 1.75 0 0 1 9 4.25V1.5Zm6.75.062V4.25c0 .138.112.25.25.25h2.688l-.011-.013-2.914-2.914-.013-.011Z"], "play": ["M8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0ZM1.5 8a6.5 6.5 0 1 0 13 0 6.5 6.5 0 0 0-13 0Zm4.879-2.773 4.264 2.559a.25.25 0 0 1 0 .428l-4.264 2.559A.25.25 0 0 1 6 10.559V5.442a.25.25 0 0 1 .379-.215Z"], "shield-lock": ["m8.533.133 5.25 1.68A1.75 1.75 0 0 1 15 3.48V7c0 1.566-.32 3.182-1.303 4.682-.983 1.498-2.585 2.813-5.032 3.855a1.697 1.697 0 0 1-1.33 0c-2.447-1.042-4.049-2.357-5.032-3.855C1.32 10.182 1 8.566 1 7V3.48a1.75 1.75 0 0 1 1.217-1.667l5.25-1.68a1.748 1.748 0 0 1 1.066 0Zm-.61 1.429.001.001-5.25 1.68a.251.251 0 0 0-.174.237V7c0 1.36.275 2.666 1.057 3.859.784 1.194 2.121 2.342 4.366 3.298a.196.196 0 0 0 .154 0c2.245-.957 3.582-2.103 4.366-3.297C13.225 9.666 13.5 8.358 13.5 7V3.48a.25.25 0 0 0-.174-.238l-5.25-1.68a.25.25 0 0 0-.153 0ZM9.5 6.5c0 .536-.286 1.032-.75 1.3v2.45a.75.75 0 0 1-1.5 0V7.8A1.5 1.5 0 1 1 9.5 6.5Z"], "filter": ["M.75 3h14.5a.75.75 0 0 1 0 1.5H.75a.75.75 0 0 1 0-1.5ZM3 7.75A.75.75 0 0 1 3.75 7h8.5a.75.75 0 0 1 0 1.5h-8.5A.75.75 0 0 1 3 7.75Zm3 4a.75.75 0 0 1 .75-.75h2.5a.75.75 0 0 1 0 1.5h-2.5a.75.75 0 0 1-.75-.75Z"], "workflow": ["M0 1.75C0 .784.784 0 1.75 0h3.5C6.216 0 7 .784 7 1.75v3.5A1.75 1.75 0 0 1 5.25 7H4v4a1 1 0 0 0 1 1h4v-1.25C9 9.784 9.784 9 10.75 9h3.5c.966 0 1.75.784 1.75 1.75v3.5A1.75 1.75 0 0 1 14.25 16h-3.5A1.75 1.75 0 0 1 9 14.25v-.75H5A2.5 2.5 0 0 1 2.5 11V7h-.75A1.75 1.75 0 0 1 0 5.25Zm1.75-.25a.25.25 0 0 0-.25.25v3.5c0 .138.112.25.25.25h3.5a.25.25 0 0 0 .25-.25v-3.5a.25.25 0 0 0-.25-.25Zm9 9a.25.25 0 0 0-.25.25v3.5c0 .138.112.25.25.25h3.5a.25.25 0 0 0 .25-.25v-3.5a.25.25 0 0 0-.25-.25Z"], "hubot": ["M0 8a8 8 0 0 1 16 0v5.25a.75.75 0 0 1-1.5 0V8a6.5 6.5 0 1 0-13 0v5.25a.75.75 0 0 1-1.5 0Zm3-1.25C3 5.784 3.784 5 4.75 5h6.5c.966 0 1.75.784 1.75 1.75v1.5A1.75 1.75 0 0 1 11.25 10h-6.5A1.75 1.75 0 0 1 3 8.25Zm1.47-.53a.75.75 0 0 0 0 1.06l1.5 1.5a.75.75 0 0 0 1.06 0L8 7.81l.97.97a.75.75 0 0 0 1.06 0l1.5-1.5a.749.749 0 0 0-.326-1.275.749.749 0 0 0-.734.215l-.97.97-.97-.97a.75.75 0 0 0-1.06 0l-.97.97-.97-.97a.75.75 0 0 0-1.06 0Zm1.03 6.03a.75.75 0 0 1 .75-.75h3.5a.75.75 0 0 1 0 1.5h-3.5a.75.75 0 0 1-.75-.75Z"], "repo": ["M2 2.5A2.5 2.5 0 0 1 4.5 0h8.75a.75.75 0 0 1 .75.75v12.5a.75.75 0 0 1-.75.75h-2.5a.75.75 0 0 1 0-1.5h1.75v-2h-8a1 1 0 0 0-.714 1.7.75.75 0 1 1-1.072 1.05A2.495 2.495 0 0 1 2 11.5Zm10.5-1h-8a1 1 0 0 0-1 1v6.708A2.486 2.486 0 0 1 4.5 9h8ZM5 12.25a.25.25 0 0 1 .25-.25h3.5a.25.25 0 0 1 .25.25v3.25a.25.25 0 0 1-.4.2l-1.45-1.087a.249.249 0 0 0-.3 0L5.4 15.7a.25.25 0 0 1-.4-.2Z"], "law": ["M8.75.75V2h.985c.304 0 .603.08.867.231l1.29.736c.038.022.08.033.124.033h2.234a.75.75 0 0 1 0 1.5h-.427l2.111 4.692a.75.75 0 0 1-.154.838l-.53-.53.529.531-.001.002-.002.002-.006.006-.006.005-.01.01-.045.04c-.21.176-.441.327-.686.45C14.556 10.78 13.88 11 13 11a4.498 4.498 0 0 1-2.023-.454 3.544 3.544 0 0 1-.686-.45l-.045-.04-.016-.015-.006-.006-.004-.004v-.001a.75.75 0 0 1-.154-.838L12.178 4.5h-.162c-.305 0-.604-.079-.868-.231l-1.29-.736a.245.245 0 0 0-.124-.033H8.75V13h2.5a.75.75 0 0 1 0 1.5h-6.5a.75.75 0 0 1 0-1.5h2.5V3.5h-.984a.245.245 0 0 0-.124.033l-1.289.737c-.265.15-.564.23-.869.23h-.162l2.112 4.692a.75.75 0 0 1-.154.838l-.53-.53.529.531-.001.002-.002.002-.006.006-.016.015-.045.04c-.21.176-.441.327-.686.45C4.556 10.78 3.88 11 3 11a4.498 4.498 0 0 1-2.023-.454 3.544 3.544 0 0 1-.686-.45l-.045-.04-.016-.015-.006-.006-.004-.004v-.001a.75.75 0 0 1-.154-.838L2.178 4.5H1.75a.75.75 0 0 1 0-1.5h2.234a.249.249 0 0 0 .125-.033l1.288-.737c.265-.15.564-.23.869-.23h.984V.75a.75.75 0 0 1 1.5 0Zm2.945 8.477c.285.135.718.273 1.305.273s1.02-.138 1.305-.273L13 6.327Zm-10 0c.285.135.718.273 1.305.273s1.02-.138 1.305-.273L3 6.327Z"], "graph": ["M1.5 1.75V13.5h13.75a.75.75 0 0 1 0 1.5H.75a.75.75 0 0 1-.75-.75V1.75a.75.75 0 0 1 1.5 0Zm14.28 2.53-5.25 5.25a.75.75 0 0 1-1.06 0L7 7.06 4.28 9.78a.751.751 0 0 1-1.042-.018.751.751 0 0 1-.018-1.042l3.25-3.25a.75.75 0 0 1 1.06 0L10 7.94l4.72-4.72a.751.751 0 0 1 1.042.018.751.751 0 0 1 .018 1.042Z"], "cloud": ["M2 7.25A5.225 5.225 0 0 1 7.25 2a5.222 5.222 0 0 1 4.767 3.029A4.472 4.472 0 0 1 16 9.5c0 2.505-1.995 4.5-4.5 4.5h-8A3.474 3.474 0 0 1 0 10.5c0-1.41.809-2.614 2.001-3.17Zm1.54.482a.75.75 0 0 1-.556.832c-.86.22-1.484.987-1.484 1.936 0 1.124.876 2 2 2h8c1.676 0 3-1.324 3-3s-1.324-3-3-3a.75.75 0 0 1-.709-.504A3.72 3.72 0 0 0 7.25 3.5C5.16 3.5 3.5 5.16 3.5 7.25c.002.146.014.292.035.436l.004.036.001.008Z"]};
    const NS = "http://www.w3.org/2000/svg";
    const svg = (tag, attrs = {}, ...kids) => {
      const el = document.createElementNS(NS, tag);
      for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, String(v));
      el.append(...kids.filter(Boolean));
      return el;
    };
    const icon = (name, x, y, size) =>
      svg("g", { class: "ico", transform: `translate(${x} ${y}) scale(${size / 16})` }, ...OCT[name].map((d) => svg("path", { d })));
    const color = { core: kinds.core.color, optional: kinds.optional.color };
    const parts = [];
    const part = (kind, date, name, ...kids) => {
      const el = svg("g", { class: `part ${kind}` }, ...kids);
      parts.push({ el, day: dayOf(date), name });
      return el;
    };
    const node = (kind, cx, cy, w, ico, label, small = false) => {
      const hgt = small ? 44 : 68, size = small ? 20 : 24, pad = small ? 12 : 16, text = svg("text", {}, label);
      const g = svg("g", { class: `node pop${small ? " small" : ""}`, style: `--k:${color[kind]}` },
        svg("rect", { x: cx - w / 2, y: cy - hgt / 2, width: w, height: hgt, rx: 9 }),
        icon(ico, cx - w / 2 + pad, cy - size / 2, size));
      text.setAttribute("x", cx - w / 2 + pad + size + (small ? 8 : 11));
      text.setAttribute("y", cy + (small ? 6 : 8));
      g.append(text);
      return g;
    };
    const arrow = (id, fill) => svg("marker", { id, viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 6, markerHeight: 6, orient: "auto-start-reverse" },
      svg("path", { d: "M0 0L10 5L0 10z", fill }));
    const edge = (cls, d, marker) => svg("path", { class: `edge ${cls}`, d, ...(marker && { "marker-end": `url(#${marker})` }) });
    const text = (cls, x, y, value, anchor = "start") => { const t = svg("text", { class: cls, x, y, "text-anchor": anchor }); t.textContent = value; return t; };
    // The run path reads top to bottom inside the workflow; workers fan out to the right and safe outputs leave the core.
    const colX = 420, fanX = 600, busX = 830;
    const workers = [440, 510, 580];
    const runPath = (via, wy) => `path("M${colX} 150V${via}H${fanX}V${wy}H${busX}V510H982")`;
    const tokens = (via) => workers.map((y) => svg("circle", { class: "tok", r: 7, cx: 0, cy: 0, style: `offset-path:${runPath(via, y)}` }));
    const map = svg("svg", { class: "ca-map", viewBox: "0 0 1220 650", preserveAspectRatio: "xMidYMid meet", role: "img" },
      svg("defs", {}, arrow("ca-a-core", "#3fb950"), arrow("ca-a-read", "#8b949e")),
      part("workflow", "2026-07-16", "inside a gh aw workflow that imports control.md, a run flows to the orchestrator, fans out to workers and reaches target repositories through safe outputs",
        svg("g", { class: "core" }, svg("rect", { class: "bound core", x: 250, y: 30, width: 600, height: 600, rx: 18 }), svg("g", { class: "bhead" }, icon("workflow", 274, 52, 20), text("blabel", 302, 68, "gh aw workflow"),
          text("imports", 468, 68, "imports"),
          svg("g", { class: "fchip" }, svg("rect", { x: 540, y: 47, width: 146, height: 30, rx: 6 }), icon("file", 550, 54, 16), text("fname", 574, 68, "control.md")))),
        edge("core before-admission", `M${colX} 184V353`, "ca-a-core"),
        ...workers.map((y) => edge("core before-authority", `M535 390H${fanX}V${y}H622`, "ca-a-core")),
        edge("core", `M805 440H${busX}V580H805M805 510H982`, "ca-a-core"),
        text("elabel", 917, 496, "safe outputs", "middle"),
        svg("g", { class: "before-authority" }, ...tokens(390)),
        node("core", colX, 150, 230, "play", "Run starts"),
        node("core", colX, 390, 230, "workflow", "Orchestrator"),
        ...workers.map((y) => node("core", 715, y, 180, "hubot", "worker", true)),
        node("core", 1100, 510, 230, "repo", "Target repos")),
      part("admission", "2026-09-02", "admission, fed by policy, now gates each run before the orchestrator",
        edge("core", `M${colX} 184V233`, "ca-a-core"),
        edge("core", `M${colX} 304V353`, "ca-a-core"),
        edge("ctl", "M220 270H302", "ca-a-core"),
        node("core", colX, 270, 230, "shield-lock", "Admission"),
        node("core", 120, 270, 200, "law", "Policy")),
      part("authority", "2026-10-21", "authority, fed by policy, can only narrow what reaches the workers",
        edge("core", `M${colX} 424V473`, "ca-a-core"),
        ...workers.map((y) => edge("core", `M555 510H${fanX}V${y}H622`, "ca-a-core")),
        edge("ctl", "M120 304V510H282", "ca-a-core"),
        ...tokens(510),
        node("core", colX, 510, 270, "filter", "Authority narrows")),
      part("visibility", "2026-09-01", "optional dashboards only read evidence from the target repositories",
        svg("rect", { class: "bound opt", x: 962, y: 200, width: 256, height: 196, rx: 16 }), text("blabel", 984, 232, "Optional"),
        edge("read", "M1100 476V376", "ca-a-read"),
        text("elabel", 1088, 440, "reads evidence", "end"),
        node("optional", 1100, 350, 220, "graph", "Dashboards", true)),
      part("hosting", "2026-12-06", "optional hosting serves the dashboards and cannot widen a run's authority",
        node("optional", 1100, 280, 220, "cloud", "Hosting", true)));
    let archDay = NaN;
    const showArch = (date) => {
      const day = Math.floor(date / 864e5) * 864e5;
      if (day === archDay) return;
      archDay = day;
      const latest = Math.max(...parts.filter((p) => p.day <= day).map((p) => p.day));
      for (const p of parts) {
        const on = p.day <= day;
        p.el.classList.toggle("on", on);
        p.el.classList.toggle("new", on && p.day === latest && latest > parts[0].day);
      }
      map.setAttribute("aria-label", `CAO components as of ${dateLabel.format(day)}: ${parts.filter((p) => p.day <= day).map((p) => p.name).join("; ")}.`);
      // The deck caps ambient loops per visit; restart the run and read loops whenever the system changes.
      for (const animation of map.getAnimations({ subtree: true })) {
        if (["ca-tok", "ca-flow"].includes(animation.animationName)) (animation.currentTime = 0), animation.play();
      }
    };
    // Vertical milestone rail drawn from aw.history's progress, so its playhead, steps and autoplay stay the source of truth.
    // Milestones are evenly spaced in order (not by elapsed time); core milestones carry a diamond, so colour is never the only cue.
    const label = events.map((event) => `${dateLabel.format(dayOf(event.date))}, ${kinds[event.kind].label}: ${event.title}`).join("; ");
    const pitch = 120, gap = 240, tail = 240, last = gap * (events.length - 1);
    const railY = (i) => 92 + i * pitch;
    const fill = h("i", { class: "cr-fill", "aria-hidden": "true" });
    const head = h("i", { class: "cr-head", "aria-hidden": "true" });
    const evNodes = events.map((event, i) => h("li", { class: `cr-ev ${event.kind}`, style: `top:${railY(i) - 48}px;--c:${event.color}` },
      h("i", { class: "cr-dot", "aria-hidden": "true" }),
      h("div", { class: "cr-card" }, h("time", { datetime: event.date }, dateLabel.format(dayOf(event.date))), h("b", {}, event.title))));
    const rail = h("div", { class: "cao-rail", role: "group", "aria-label": `Milestones in order: ${label}` },
      h("p", { class: "cr-note" }, "Milestone order · not time-scaled"),
      h("i", { class: "cr-axis", "aria-hidden": "true" }), fill, h("ol", { class: "cr-list" }, ...evNodes), head);
    let history;
    const showRail = (progress) => {
      const d = progress * (last + tail);
      const y = !d && (history ? history.at() : -1) < 0 ? railY(0) - 44
        : d <= last ? railY(0) + (d / gap) * pitch : railY(events.length - 1) + ((d - last) / tail) * 50;
      head.style.top = `${(y - 11).toFixed(1)}px`;
      fill.style.height = `${Math.max(0, y - railY(0)).toFixed(1)}px`;
      evNodes.forEach((node, i) => node.classList.toggle("on", y >= railY(i) - 1));
    };
    let current;
    history = aw.history({
      events,
      start: 147,
      minGap: gap,
      maxGap: gap,
      lead: 1,
      speed: 400,
      label,
      onProgress(progress, date) {
        showArch(date);
        showRail(progress);
        const event = events[dates.findLastIndex((day) => day <= date)];
        if (event !== current) {
          current = event;
          evNodes.forEach((node, i) => node.classList.toggle("cur", events[i] === event));
          evidence.href = event.url;
          evidence.textContent = `Source: ${event.title}`;
        }
      },
    });
    const legend = h("ul", { class: "cao-legend", "aria-label": "Milestone categories" },
      ...Object.entries(kinds).map(([kind, { label, color }]) =>
        h("li", { class: kind, style: `--k:${color}` }, h("i", { "aria-hidden": "true" }), label)));
    const controls = h("div", { class: "cao-controls", role: "group", "aria-label": "Timeline controls" },
      h("button", { type: "button", onclick: () => deck().step(-1) }, "Back"),
      h("button", { type: "button", onclick: () => history.play(), title: "Play or pause (A)" }, "Play / pause"),
      h("button", { type: "button", onclick: () => deck().step(1) }, "Next"));

    return {
      id: "cao-timeline",
      group: "intro",
      notes: "What: Five of CAO's public Git milestones, July to December 2026. Green is what governs every run; grey is optional. Before: the first commit already ran Dependabot and Optimization campaigns from native gh aw workflows that import the control.md file. Since: on 2 September an admission job began gating every run, and on 21 October the authority kernel made a run's authority narrow-only. Now: governed fleets, with dashboards and hosting as optional layers around them.\nWhy: The diagram follows the playhead. Inside the gh aw workflow, a run passes admission, reaches the orchestrator, is narrowed by authority, fans out to workers and reaches target repositories only through safe outputs; policy feeds admission and authority. A run's authority is the intersection of reviewed policy, the dispatch request, worker ceilings, credential reach and gh-aw's compiled capabilities: any layer can narrow it, none can widen it. Dashboards read evidence from the targets; hosting serves them, and anything it starts still passes the same admission.\nWhen: Use this to answer what actually limits an agent fleet today. The milestones are first-parent commits on main by UTC commit date, chosen from the full history linked in the footer; they do not imply general availability.",
      el: h("section", { class: "slide cao-history" },
        h("header", {},
          h("div", { class: "cao-top" }, h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"), legend),
          h("h1", {}, "From campaign MVP to governed control plane"),
          h("p", {}, "Campaigns ran on gh aw and control.md from day one; ", h("b", {}, "deterministic admission and narrowing authority"), " now govern them.")),
        rail,
        map,
        h("footer", { class: "cao-foot" },
          h("p", {}, "5 of 10 milestones · first-parent commits on main · UTC commit dates, not run dates"),
          evidence,
          h("a", { href: source }, `Commit history through ${end}`)),
        controls),
      enter: (dir) => history.reset(dir),
      tick: (time) => history.tick(time),
      still: () => history.reset(-1),
      onNext: () => history.next(),
      onPrev: () => history.prev(),
      onKey: (event) => history.key(event),
      steps: () => history.steps(),
    };
  },
});
