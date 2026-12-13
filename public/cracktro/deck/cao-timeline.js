// Frozen slide (intro band): change it only on an explicit request naming cao-timeline.
window.CracktroDeck.slide({
  id: "cao-timeline",
  css: `
    .cao-history { color: #f0f6fc; }
    .cao-history header { position: absolute; top: 56px; left: 110px; right: 110px; }
    .cao-top { display: flex; justify-content: space-between; align-items: center; gap: 40px; }
    .cao-kicker { color: #5fed83; font: 650 20px/1.2 var(--mono); letter-spacing: .16em; text-transform: uppercase; }
    .cao-legend { display: flex; gap: 22px; margin: 0; padding: 0; list-style: none; font: 550 18px/1.2 var(--sans); color: #c9d1d9; }
    .cao-legend li { display: flex; align-items: center; gap: 8px; }
    .cao-legend i { width: 14px; height: 14px; border-radius: 3px; background: var(--k); }
    .cao-legend .core i { width: 18px; height: 18px; transform: rotate(45deg); }
    .cao-legend .provenance i { background: none; border: 2px solid var(--k); }
    .cao-history h1 { margin: 14px 0 10px; font: 750 66px/1 var(--display); letter-spacing: -.03em; }
    .cao-history header p { margin: 0; font: 450 24px/1.25 var(--sans); color: #c9d1d9; }
    .cao-history header p b { color: #5fed83; font-weight: 650; }
    .cao-history .hs { position: absolute; top: 210px; left: 0; --c: #2da44e; }
    .cao-history .hs-card { width: 355px; }
    .cao-history .hs-card.big { width: 410px; padding-block: 14px; }
    .cao-history .hs-card.big b { font-size: 32px; }
    .cao-history .hs-txt em { display: flex; align-items: center; gap: 8px; font: 650 15px/1.1 var(--mono); font-style: normal;
      letter-spacing: .1em; text-transform: uppercase; color: light-dark(#e6edf3, #e6edf3); }
    .cao-history .hs-txt em::before { content: ""; width: 11px; height: 11px; border-radius: 2px; background: var(--c); }
    .cao-history .hs-card.big em::before { transform: rotate(45deg); }
    .cao-history .hs-date { top: 36px; left: auto; right: 40px; -webkit-text-stroke-color: #3fb95040; }
    .cao-arch { position: absolute; top: 215px; left: 1250px; right: 110px; height: 680px; display: flex; flex-direction: column; gap: 16px;
      font-family: var(--sans); color: #e6edf3; }
    .cao-arch svg.oct { width: 18px; height: 18px; flex: none; fill: currentColor; }
    .ca-box { border: 1px solid #30363d; border-radius: 12px; background: #0d1117eb; overflow: hidden; }
    .ca-head { display: flex; align-items: center; gap: 10px; padding: 12px 16px; background: #161b22; border-bottom: 1px solid #30363d;
      font: 650 19px/1.2 var(--sans); color: #f0f6fc; }
    .ca-head svg.oct { color: #3fb950; width: 20px; height: 20px; }
    .ca-head time { margin-left: auto; padding: 3px 10px; border: 1px solid #30363d; border-radius: 999px; font: 600 14px/1.2 var(--mono); color: #c9d1d9; }
    .ca-pipe { position: relative; padding: 14px 16px 6px; }
    .ca-pipe::before { content: ""; position: absolute; left: 35px; top: 32px; bottom: 44px; width: 2px; background: #30363d; }
    .ca-token { position: absolute; left: 30px; top: 30px; width: 12px; height: 12px; border-radius: 50%; background: #3fb950;
      box-shadow: 0 0 0 4px #3fb95040, 0 0 16px #3fb950; animation: ca-run 3.2s cubic-bezier(.45,0,.55,1) infinite; }
    @keyframes ca-run { 0% { top: 30px; opacity: 0; } 8% { opacity: 1; } 85% { opacity: 1; } 100% { top: calc(100% - 82px); opacity: 0; } }
    .ca-step { display: grid; grid-template-rows: 0fr; transition: grid-template-rows .7s cubic-bezier(.2,.8,.2,1), opacity .6s; opacity: 0; }
    .ca-step.on { grid-template-rows: 1fr; opacity: 1; }
    .ca-step > div { overflow: hidden; }
    .ca-row { display: flex; gap: 14px; align-items: flex-start; padding: 6px 0 12px; }
    .ca-badge { position: relative; z-index: 1; flex: none; display: grid; place-items: center; width: 40px; height: 40px; border-radius: 50%;
      background: #161b22; border: 1px solid #30363d; color: #8b949e; }
    .ca-step.core .ca-badge { color: #3fb950; border-color: #2ea04366; background: #0f2a18; }
    .ca-row b { display: block; font: 650 20px/1.25 var(--sans); color: #f0f6fc; }
    .ca-row small { display: block; margin-top: 2px; font: 450 16px/1.3 var(--sans); color: #8b949e; }
    .ca-step.new .ca-badge { animation: ca-pop 1.1s ease-out; }
    @keyframes ca-pop { 0% { transform: scale(.6); box-shadow: 0 0 0 0 #3fb950aa; } 45% { transform: scale(1.12); } 100% { transform: none; box-shadow: 0 0 0 14px #3fb95000; } }
    .ca-fleet { display: flex; align-items: center; gap: 8px; margin-top: 8px; font: 600 14px/1 var(--mono); }
    .ca-fleet span { padding: 6px 9px; border-radius: 6px; border: 1px solid #30363d; background: #161b22; color: #c9d1d9; }
    .ca-fleet .orc { border-color: #2ea04399; color: #aff5b4; }
    .ca-fleet i { width: 14px; height: 2px; background: #3fb950; }
    .ca-fleet .wk { animation: ca-work 2.4s ease-in-out infinite; }
    .ca-fleet .wk:nth-of-type(3) { animation-delay: .3s; }
    .ca-fleet .wk:nth-of-type(4) { animation-delay: .6s; }
    @keyframes ca-work { 0%, 60%, 100% { border-color: #30363d; color: #c9d1d9; } 15%, 35% { border-color: #3fb950; color: #aff5b4; background: #0f2a18; } }
    .ca-foot { display: flex; align-items: center; gap: 10px; padding: 11px 16px; border-top: 1px solid #30363d; background: #161b22;
      font: 500 16px/1.3 var(--sans); color: #8b949e; }
    .ca-foot svg.oct { color: #3fb950; }
    .ca-foot b { color: #f0f6fc; font-weight: 650; }
    .ca-opt > p { display: flex; align-items: center; gap: 8px; margin: 0 0 10px; font: 600 14px/1.2 var(--mono); letter-spacing: .08em;
      text-transform: uppercase; color: #8b949e; }
    .ca-opt > p::after { content: ""; flex: 1; height: 1px; background: #30363d; }
    .ca-tiles { display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; }
    .ca-tile { display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-radius: 8px; border: 1px dashed #30363d;
      font: 600 16px/1.2 var(--sans); color: transparent; transition: border-color .5s, background .5s, color .5s; }
    .ca-tile svg.oct { color: #30363d; transition: color .5s; }
    .ca-tile.on { border-style: solid; border-color: color-mix(in srgb, var(--k) 45%, #30363d); background: color-mix(in srgb, var(--k) 10%, #0d1117); color: #e6edf3; }
    .ca-tile.on svg.oct { color: var(--k); }
    .ca-tile.new { animation: ca-tile 1s ease-out; }
    @keyframes ca-tile { 0% { transform: translateY(10px) scale(.92); box-shadow: 0 0 0 0 var(--k); } 100% { transform: none; box-shadow: 0 0 0 10px transparent; } }
    @media (prefers-reduced-motion: reduce) { .ca-token { display: none; } .ca-fleet .wk { animation: none; } }
    .cao-history .hs-fill { background: linear-gradient(90deg, #2da44e30, #2da44e); }
    .cao-history .hs-head { box-shadow: 0 0 0 6px #2da44e59; }
    .cao-foot { position: absolute; left: 110px; right: 700px; bottom: 105px;
      display: grid; grid-template-columns: auto 1fr; align-items: end; gap: 56px;
      padding-top: 27px; border-top: 1px solid #8b949e66; }
    .cao-foot .ac { position: static; }
    .cao-foot .ac-cap { margin-bottom: 0; }
    .cao-foot p { margin: 0; font: 500 20px/1.35 var(--mono); color: #c9d1d9; }
    .cao-history a, .cao-controls button { color: #7ee787; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-links { display: grid; gap: 9px; }
    .cao-links a { width: fit-content; font: 550 23px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { position: absolute; right: 110px; bottom: 105px; display: flex; gap: 12px; align-items: center; }
    .cao-controls button { background: #101c16; border: 1px solid #4d805a; border-radius: 8px;
      padding: 10px 17px; font: 650 21px/1.2 var(--sans); cursor: pointer; }
  `,
  build: ({ h }) => {
    const { aw, deck } = window.CracktroDeck;
    const { events: milestones, start, end, counts, source } = window.CaoCracktroHistory;
    const kinds = {
      core: { label: "Control core", tag: "Control core", color: "#3fb950" },
      visibility: { label: "Visibility", tag: "Optional · visibility", color: "#58a6ff" },
      hosting: { label: "Hosting", tag: "Optional · hosting", color: "#bc8cff" },
      tooling: { label: "Operator tooling", tag: "Operator tooling", color: "#d29922" },
      provenance: { label: "Snapshot", tag: "Snapshot · provenance", color: "#8b949e" },
    };
    const events = milestones.map((event) => ({ ...event, color: kinds[event.kind].color, big: event.kind === "core" }));
    const dateLabel = new Intl.DateTimeFormat("en", { dateStyle: "medium", timeZone: "UTC" });
    const dates = events.map(({ date }) => Date.parse(`${date}T00:00:00Z`));
    const activity = aw.activity({ start, counts, cell: 15, gap: 4, caption: "First-parent commits on main · UTC", unit: "commits" });
    const evidence = h("a", { class: "cao-milestone-source", href: events[0].url });
    const summary = h("p", {}, "UTC commit dates, not run dates · compressed spacing");
    // System panel: each part appears when the playhead reaches the milestone that introduced it.
    // Octicons paths: Primer Octicons 19.33.0 (MIT), copied from dashboard/site/src/octicon-sprite.js.
    const OCT = {"play": ["M8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0ZM1.5 8a6.5 6.5 0 1 0 13 0 6.5 6.5 0 0 0-13 0Zm4.879-2.773 4.264 2.559a.25.25 0 0 1 0 .428l-4.264 2.559A.25.25 0 0 1 6 10.559V5.442a.25.25 0 0 1 .379-.215Z"], "shield-lock": ["m8.533.133 5.25 1.68A1.75 1.75 0 0 1 15 3.48V7c0 1.566-.32 3.182-1.303 4.682-.983 1.498-2.585 2.813-5.032 3.855a1.697 1.697 0 0 1-1.33 0c-2.447-1.042-4.049-2.357-5.032-3.855C1.32 10.182 1 8.566 1 7V3.48a1.75 1.75 0 0 1 1.217-1.667l5.25-1.68a1.748 1.748 0 0 1 1.066 0Zm-.61 1.429.001.001-5.25 1.68a.251.251 0 0 0-.174.237V7c0 1.36.275 2.666 1.057 3.859.784 1.194 2.121 2.342 4.366 3.298a.196.196 0 0 0 .154 0c2.245-.957 3.582-2.103 4.366-3.297C13.225 9.666 13.5 8.358 13.5 7V3.48a.25.25 0 0 0-.174-.238l-5.25-1.68a.25.25 0 0 0-.153 0ZM9.5 6.5c0 .536-.286 1.032-.75 1.3v2.45a.75.75 0 0 1-1.5 0V7.8A1.5 1.5 0 1 1 9.5 6.5Z"], "filter": ["M.75 3h14.5a.75.75 0 0 1 0 1.5H.75a.75.75 0 0 1 0-1.5ZM3 7.75A.75.75 0 0 1 3.75 7h8.5a.75.75 0 0 1 0 1.5h-8.5A.75.75 0 0 1 3 7.75Zm3 4a.75.75 0 0 1 .75-.75h2.5a.75.75 0 0 1 0 1.5h-2.5a.75.75 0 0 1-.75-.75Z"], "dependabot": ["M5.75 7.5a.75.75 0 0 1 .75.75v1.5a.75.75 0 0 1-1.5 0v-1.5a.75.75 0 0 1 .75-.75Zm5.25.75a.75.75 0 0 0-1.5 0v1.5a.75.75 0 0 0 1.5 0v-1.5Z", "M6.25 0h2A.75.75 0 0 1 9 .75V3.5h3.25a2.25 2.25 0 0 1 2.25 2.25V8h.75a.75.75 0 0 1 0 1.5h-.75v2.75a2.25 2.25 0 0 1-2.25 2.25h-8.5a2.25 2.25 0 0 1-2.25-2.25V9.5H.75a.75.75 0 0 1 0-1.5h.75V5.75A2.25 2.25 0 0 1 3.75 3.5H7.5v-2H6.25a.75.75 0 0 1 0-1.5ZM3 5.75v6.5c0 .414.336.75.75.75h8.5a.75.75 0 0 0 .75-.75v-6.5a.75.75 0 0 0-.75-.75h-8.5a.75.75 0 0 0-.75.75Z"], "workflow": ["M0 1.75C0 .784.784 0 1.75 0h3.5C6.216 0 7 .784 7 1.75v3.5A1.75 1.75 0 0 1 5.25 7H4v4a1 1 0 0 0 1 1h4v-1.25C9 9.784 9.784 9 10.75 9h3.5c.966 0 1.75.784 1.75 1.75v3.5A1.75 1.75 0 0 1 14.25 16h-3.5A1.75 1.75 0 0 1 9 14.25v-.75H5A2.5 2.5 0 0 1 2.5 11V7h-.75A1.75 1.75 0 0 1 0 5.25Zm1.75-.25a.25.25 0 0 0-.25.25v3.5c0 .138.112.25.25.25h3.5a.25.25 0 0 0 .25-.25v-3.5a.25.25 0 0 0-.25-.25Zm9 9a.25.25 0 0 0-.25.25v3.5c0 .138.112.25.25.25h3.5a.25.25 0 0 0 .25-.25v-3.5a.25.25 0 0 0-.25-.25Z"], "shield-check": ["m8.533.133 5.25 1.68A1.75 1.75 0 0 1 15 3.48V7c0 1.566-.32 3.182-1.303 4.682-.983 1.498-2.585 2.813-5.032 3.855a1.697 1.697 0 0 1-1.33 0c-2.447-1.042-4.049-2.357-5.032-3.855C1.32 10.182 1 8.566 1 7V3.48a1.75 1.75 0 0 1 1.217-1.667l5.25-1.68a1.748 1.748 0 0 1 1.066 0Zm-.61 1.429.001.001-5.25 1.68a.251.251 0 0 0-.174.237V7c0 1.36.275 2.666 1.057 3.859.784 1.194 2.121 2.342 4.366 3.298a.196.196 0 0 0 .154 0c2.245-.957 3.582-2.103 4.366-3.297C13.225 9.666 13.5 8.358 13.5 7V3.48a.25.25 0 0 0-.174-.238l-5.25-1.68a.25.25 0 0 0-.153 0ZM11.28 6.28l-3.5 3.5a.75.75 0 0 1-1.06 0l-1.5-1.5a.749.749 0 0 1 .326-1.275.749.749 0 0 1 .734.215l.97.97 2.97-2.97a.751.751 0 0 1 1.042.018.751.751 0 0 1 .018 1.042Z"], "graph": ["M1.5 1.75V13.5h13.75a.75.75 0 0 1 0 1.5H.75a.75.75 0 0 1-.75-.75V1.75a.75.75 0 0 1 1.5 0Zm14.28 2.53-5.25 5.25a.75.75 0 0 1-1.06 0L7 7.06 4.28 9.78a.751.751 0 0 1-1.042-.018.751.751 0 0 1-.018-1.042l3.25-3.25a.75.75 0 0 1 1.06 0L10 7.94l4.72-4.72a.751.751 0 0 1 1.042.018.751.751 0 0 1 .018 1.042Z"], "pulse": ["M6 2c.306 0 .582.187.696.471L10 10.731l1.304-3.26A.751.751 0 0 1 12 7h3.25a.75.75 0 0 1 0 1.5h-2.742l-1.812 4.528a.751.751 0 0 1-1.392 0L6 4.77 4.696 8.03A.75.75 0 0 1 4 8.5H.75a.75.75 0 0 1 0-1.5h2.742l1.812-4.529A.751.751 0 0 1 6 2Z"], "database": ["M1 3.5c0-.626.292-1.165.7-1.59.406-.422.956-.767 1.579-1.041C4.525.32 6.195 0 8 0c1.805 0 3.475.32 4.722.869.622.274 1.172.62 1.578 1.04.408.426.7.965.7 1.591v9c0 .626-.292 1.165-.7 1.59-.406.422-.956.767-1.579 1.041C11.476 15.68 9.806 16 8 16c-1.805 0-3.475-.32-4.721-.869-.623-.274-1.173-.62-1.579-1.04-.408-.426-.7-.965-.7-1.591Zm1.5 0c0 .133.058.318.282.551.227.237.591.483 1.101.707C4.898 5.205 6.353 5.5 8 5.5c1.646 0 3.101-.295 4.118-.742.508-.224.873-.471 1.1-.708.224-.232.282-.417.282-.55 0-.133-.058-.318-.282-.551-.227-.237-.591-.483-1.101-.707C11.102 1.795 9.647 1.5 8 1.5c-1.646 0-3.101.295-4.118.742-.508.224-.873.471-1.1.708-.224.232-.282.417-.282.55Zm0 4.5c0 .133.058.318.282.551.227.237.591.483 1.101.707C4.898 9.705 6.353 10 8 10c1.646 0 3.101-.295 4.118-.742.508-.224.873-.471 1.1-.708.224-.232.282-.417.282-.55V5.724c-.241.15-.503.286-.778.407C11.475 6.68 9.805 7 8 7c-1.805 0-3.475-.32-4.721-.869a6.15 6.15 0 0 1-.779-.407Zm0 2.225V12.5c0 .133.058.318.282.55.227.237.592.484 1.1.708 1.016.447 2.471.742 4.118.742 1.647 0 3.102-.295 4.117-.742.51-.224.874-.47 1.101-.707.224-.233.282-.418.282-.551v-2.275c-.241.15-.503.285-.778.406-1.247.549-2.917.869-4.722.869-1.805 0-3.475-.32-4.721-.869a6.327 6.327 0 0 1-.779-.406Z"], "terminal": ["M0 2.75C0 1.784.784 1 1.75 1h12.5c.966 0 1.75.784 1.75 1.75v10.5A1.75 1.75 0 0 1 14.25 15H1.75A1.75 1.75 0 0 1 0 13.25Zm1.75-.25a.25.25 0 0 0-.25.25v10.5c0 .138.112.25.25.25h12.5a.25.25 0 0 0 .25-.25V2.75a.25.25 0 0 0-.25-.25ZM7.25 8a.749.749 0 0 1-.22.53l-2.25 2.25a.749.749 0 0 1-1.275-.326.749.749 0 0 1 .215-.734L5.44 8 3.72 6.28a.749.749 0 0 1 .326-1.275.749.749 0 0 1 .734.215l2.25 2.25c.141.14.22.331.22.53Zm1.5 1.5h3a.75.75 0 0 1 0 1.5h-3a.75.75 0 0 1 0-1.5Z"], "server": ["M1.75 1h12.5c.966 0 1.75.784 1.75 1.75v4c0 .372-.116.717-.314 1 .198.283.314.628.314 1v4a1.75 1.75 0 0 1-1.75 1.75H1.75A1.75 1.75 0 0 1 0 12.75v-4c0-.358.109-.707.314-1a1.739 1.739 0 0 1-.314-1v-4C0 1.784.784 1 1.75 1ZM1.5 2.75v4c0 .138.112.25.25.25h12.5a.25.25 0 0 0 .25-.25v-4a.25.25 0 0 0-.25-.25H1.75a.25.25 0 0 0-.25.25Zm.25 5.75a.25.25 0 0 0-.25.25v4c0 .138.112.25.25.25h12.5a.25.25 0 0 0 .25-.25v-4a.25.25 0 0 0-.25-.25ZM7 4.75A.75.75 0 0 1 7.75 4h4.5a.75.75 0 0 1 0 1.5h-4.5A.75.75 0 0 1 7 4.75ZM7.75 10h4.5a.75.75 0 0 1 0 1.5h-4.5a.75.75 0 0 1 0-1.5ZM3 4.75A.75.75 0 0 1 3.75 4h.5a.75.75 0 0 1 0 1.5h-.5A.75.75 0 0 1 3 4.75ZM3.75 10h.5a.75.75 0 0 1 0 1.5h-.5a.75.75 0 0 1 0-1.5Z"], "cloud": ["M2 7.25A5.225 5.225 0 0 1 7.25 2a5.222 5.222 0 0 1 4.767 3.029A4.472 4.472 0 0 1 16 9.5c0 2.505-1.995 4.5-4.5 4.5h-8A3.474 3.474 0 0 1 0 10.5c0-1.41.809-2.614 2.001-3.17Zm1.54.482a.75.75 0 0 1-.556.832c-.86.22-1.484.987-1.484 1.936 0 1.124.876 2 2 2h8c1.676 0 3-1.324 3-3s-1.324-3-3-3a.75.75 0 0 1-.709-.504A3.72 3.72 0 0 0 7.25 3.5C5.16 3.5 3.5 5.16 3.5 7.25c.002.146.014.292.035.436l.004.036.001.008Z"]};
    const svgNs = "http://www.w3.org/2000/svg";
    const oct = (name) => {
      const svg = document.createElementNS(svgNs, "svg");
      svg.setAttribute("viewBox", "0 0 16 16");
      svg.setAttribute("class", "oct");
      svg.setAttribute("aria-hidden", "true");
      for (const d of OCT[name]) {
        const path = document.createElementNS(svgNs, "path");
        path.setAttribute("d", d);
        svg.append(path);
      }
      return svg;
    };
    const dayOf = (iso) => Date.parse(`${iso}T00:00:00Z`);
    const parts = [];
    const track = (el, date) => (parts.push({ el, day: dayOf(date) }), el);
    const step = (date, icon, title, text, extra) => track(h("div", { class: "ca-step core" }, h("div", {},
      h("div", { class: "ca-row" }, h("span", { class: "ca-badge" }, oct(icon)), h("div", {}, h("b", {}, title), h("small", {}, text), extra)))), date);
    const tile = (kind, date, icon, label) => track(h("div", { class: "ca-tile", style: `--k:${kinds[kind].color}` }, oct(icon), label), date);
    const asOf = h("time", {});
    const pipe = h("div", { class: "ca-pipe" },
      h("i", { class: "ca-token", "aria-hidden": "true" }),
      step("2026-07-16", "play", "A campaign run starts", "Scheduled or dispatched, preview first"),
      step("2026-09-02", "shield-lock", "Admission", "Policy must say yes before the agent starts"),
      step("2026-10-21", "filter", "Authority narrows", "Never wider than policy, request or credentials"),
      step("2026-07-16", "dependabot", "Campaign fleet", "Dependabot and Optimization",
        h("div", { class: "ca-fleet", "aria-hidden": "true" }, h("span", { class: "orc" }, "orchestrator"), h("i"),
          h("span", { class: "wk" }, "worker"), h("span", { class: "wk" }, "worker"), h("span", { class: "wk" }, "worker"))));
    const arch = h("aside", { class: "cao-arch", "aria-label": "How a CAO run is governed at the current timeline date" },
      h("div", { class: "ca-box" },
        h("div", { class: "ca-head" }, oct("shield-check"), "How a run is governed", asOf),
        pipe,
        h("div", { class: "ca-foot" }, oct("workflow"), h("span", {}, "Runs on ", h("b", {}, "gh aw + control.md"), " · no extra runtime"))),
      h("div", { class: "ca-opt" }, h("p", {}, "Optional · grants nothing"),
        h("div", { class: "ca-tiles" },
          tile("visibility", "2026-09-01", "graph", "Dashboards"),
          tile("tooling", "2026-10-18", "terminal", "gh cao CLI"),
          tile("visibility", "2026-10-27", "pulse", "Value"),
          tile("visibility", "2026-11-05", "database", "Collection"),
          tile("hosting", "2026-11-11", "server", "Ops server"),
          tile("hosting", "2026-12-06", "cloud", "Azure"))));
    let archDay = NaN;
    const showArch = (date) => {
      const day = Math.floor(date / 864e5) * 864e5;
      if (day === archDay) return;
      archDay = day;
      asOf.textContent = `as of ${dateLabel.format(day)}`;
      const latest = Math.max(...parts.filter((p) => p.day <= day).map((p) => p.day));
      for (const p of parts) {
        const on = p.day <= day;
        p.el.classList.toggle("on", on);
        p.el.classList.toggle("new", on && p.day === latest && latest > parts[0].day);
        p.el.setAttribute("aria-hidden", on ? "false" : "true");
      }
      // The deck caps ambient loops per visit; restart the run and dispatch loops whenever the system changes.
      for (const animation of pipe.getAnimations({ subtree: true })) {
        if (["ca-run", "ca-work"].includes(animation.animationName)) (animation.currentTime = 0), animation.play();
      }
    };
    let current;
    const history = aw.history({
      events,
      width: 1210,
      height: 590,
      axis: 285,
      stems: [42, 142],
      start: 280,
      minGap: 210,
      maxGap: 460,
      speed: 385,
      label: events.map((event) => `${dateLabel.format(Date.parse(`${event.date}T00:00:00Z`))}, ${kinds[event.kind].tag}: ${event.title}`).join("; "),
      onProgress(_, date) {
        activity.show(date);
        showArch(date);
        const event = events[dates.findLastIndex((day) => day <= date)];
        if (event !== current) {
          current = event;
          evidence.href = event.url;
          evidence.textContent = `Source: ${event.title}`;
        }
      },
    });
    // aw.history renders events in date order; tag each card with its category text so colour is never the only cue.
    history.el.querySelectorAll(".hs-ev").forEach((node, i) => {
      node.querySelector(".hs-txt b").before(h("em", {}, kinds[events[i].kind].tag));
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
      notes: "What: Ten public Git milestones, July to December 2026, in three phases. Before: the first commit ran Dependabot and Optimization campaigns on native gh aw workflows and the shared control.md import. Since: deterministic admission and the authority kernel turned control from prompt guidance into enforcement. Now: governed fleets, with visibility, hosting and operator tooling as optional surrounding layers. Large green cards mark the control core; colour is repeated in each card's text label. The panel on the right shows how a run is governed as of the playhead date: on day one a run goes straight to the campaign fleet on gh aw plus control.md; admission and narrowing authority slide into its path when their milestones are reached, while dashboards, value, collection, the CLI and hosting light up as optional tiles that grant nothing.\nWhy: From day one, orchestrators used deterministic precompute to select enrolled repositories and dispatch workers, starting in preview, and gh-aw's compiled limits applied. On 2 September an admission job began gating every run: the agent starts only if policy authorizes it. On 21 October the authority kernel defined a run's authority as the intersection of reviewed policy, the dispatch request, worker ceilings, credential reach and gh-aw's compiled capabilities; any layer can narrow it, none can widen it. Dashboards and hosting observe and serve; they do not authorize.\nWhen: Use this to answer what actually limits an agent fleet today. The grid counts first-parent commits on main by UTC committer day through the snapshot; it does not count all work, measure impact, or imply general availability.",
      el: h("section", { class: "slide cao-history" },
        h("header", {},
          h("div", { class: "cao-top" }, h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"), legend),
          h("h1", {}, "From campaign MVP to governed control plane"),
          h("p", {}, "Campaigns ran on gh aw and control.md from day one; ", h("b", {}, "deterministic admission and narrowing authority"), " now govern them.")),
        history.el,
        arch,
        h("footer", { class: "cao-foot" },
          activity.el,
          h("div", { class: "cao-links" }, summary, evidence, h("a", { href: source }, `Commit history through ${end}`))),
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
