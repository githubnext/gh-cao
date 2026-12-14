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
    .cao-arch { position: absolute; top: 214px; left: 110px; right: 110px; display: flex; flex-direction: column; gap: 10px; font-family: var(--sans); }
    .ca-top { display: flex; align-items: center; gap: 12px; font: 650 22px/1.2 var(--sans); color: #f0f6fc; }
    .ca-top svg { width: 22px; height: 22px; fill: #3fb950; }
    .ca-top p { margin: 0 0 0 auto; font: 500 18px/1.3 var(--sans); color: #8b949e; }
    .ca-top p b { color: #79c0ff; font-weight: 600; }
    .ca-top p i { color: #d2a8ff; font-style: normal; font-weight: 600; }
    .ca-top time { padding: 4px 12px; border: 1px solid #30363d; border-radius: 999px; font: 600 17px/1.2 var(--mono); color: #c9d1d9; background: #161b22; }
    .ca-map { width: 1700px; height: 420px; overflow: visible; font-family: var(--sans); }
    .ca-map .bound { fill: #0d1117d9; stroke: #30363d; stroke-width: 1.5; }
    .ca-map .bound.core { stroke: #2ea04380; }
    .ca-map .bound.host { fill: #bc8cff0d; stroke: #bc8cff; stroke-dasharray: 7 6; }
    .ca-map .blabel { font: 600 15px/1 var(--mono); letter-spacing: .08em; text-transform: uppercase; fill: #8b949e; }
    .ca-map .core .blabel { fill: #3fb950; }
    .ca-map .host .blabel { fill: #d2a8ff; }
    .ca-map .bhead .ico { fill: #3fb950; }
    .ca-map .imports { font: italic 400 15px/1 var(--mono); fill: #8b949e; }
    .ca-map .fchip rect { fill: #161b22; stroke: #3fb950; stroke-width: 1.2; }
    .ca-map .fchip .ico { fill: #e6edf3; }
    .ca-map .fchip .fname { font: 600 15px/1 var(--mono); fill: #e6edf3; }
    .ca-map .node rect { fill: #161b22; stroke: var(--k); stroke-opacity: .75; stroke-width: 1.5; }
    .ca-map .node .ico { fill: var(--k); }
    .ca-map .node text { font: 600 22px/1 var(--sans); fill: #f0f6fc; }
    .ca-map .node.small text { font-size: 18px; }
    .ca-map .edge { fill: none; stroke-width: 2.5; }
    .ca-map .edge.core { stroke: #3fb950; stroke-opacity: .6; }
    .ca-map .edge.ctl { stroke: #3fb950; stroke-dasharray: 6 6; }
    .ca-map .edge.tool { stroke: #d29922; stroke-dasharray: 6 6; }
    .ca-map .edge.read { stroke: #58a6ff; stroke-dasharray: 8 7; animation: ca-flow 1.2s linear infinite; }
    @keyframes ca-flow { to { stroke-dashoffset: -30; } }
    .ca-map .elabel { font: 500 15px/1 var(--mono); fill: #8b949e; }
    .ca-map .part { opacity: 0; transition: opacity .6s; }
    .ca-map .part.on { opacity: 1; }
    .ca-map .part.new .pop { animation: ca-pop 1.1s ease-out; transform-box: fill-box; transform-origin: center; }
    @keyframes ca-pop { 0% { transform: scale(.7); filter: drop-shadow(0 0 0 var(--k)); } 45% { transform: scale(1.08); filter: drop-shadow(0 0 18px var(--k)); } 100% { transform: none; filter: none; } }
    .ca-map .tok { fill: #3fb950; filter: drop-shadow(0 0 7px #3fb950); offset-rotate: 0deg; animation: ca-tok 4s cubic-bezier(.4,0,.6,1) infinite; }
    .ca-map .tok:nth-of-type(2) { animation-delay: .3s; }
    .ca-map .tok:nth-of-type(3) { animation-delay: .6s; }
    @keyframes ca-tok { 0% { offset-distance: 0%; opacity: 0; } 5% { opacity: 1; } 92% { opacity: 1; } 100% { offset-distance: 100%; opacity: 0; } }
    @media (prefers-reduced-motion: reduce) { .ca-map .tok { display: none; } .ca-map .edge.read { animation: none; } }
    .cao-history .hs { position: absolute; top: 676px; left: 0; --c: #2da44e; }
    .cao-history .hs-date { display: none; }
    .cao-history .hs-card { padding: 8px 14px; max-width: 460px; }
    .cao-history .hs-card.big { padding: 9px 16px; max-width: 480px; }
    .cao-history .hs-txt { gap: 3px; }
    .cao-history .hs-txt time { font-size: 15px; }
    .cao-history .hs-txt b, .cao-history .hs-card.big b { font-size: 24px; white-space: nowrap; }
    .cao-history .hs-txt > span { display: none; }
    /* Downward cards start below the month labels under the axis. */
    .cao-history .hs-card.down { top: 42px !important; }
    .cao-history .hs-stem.down { height: 42px !important; }
    .cao-history .hs-txt em { display: flex; align-items: center; gap: 8px; font: 650 14px/1.1 var(--mono); font-style: normal;
      letter-spacing: .1em; text-transform: uppercase; color: light-dark(#e6edf3, #e6edf3); }
    .cao-history .hs-txt em::before { content: ""; width: 10px; height: 10px; border-radius: 2px; background: var(--c); }
    .cao-history .hs-card.big em::before { transform: rotate(45deg); }
    /* Only the current milestone stays fully lit, so the diagram keeps the attention. */
    .cao-history .hs-ev.on:not(.cur) .hs-card { opacity: .5; }
    .cao-history .hs-ev.on:not(.cur) .hs-dot { transform: none; }
    .cao-history .hs-fill { background: linear-gradient(90deg, #2da44e30, #2da44e); }
    .cao-history .hs-head { box-shadow: 0 0 0 6px #2da44e59; }
    .cao-foot { position: absolute; left: 110px; right: 640px; bottom: 60px; display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px 28px;
      padding-top: 14px; border-top: 1px solid #8b949e55; }
    .cao-foot p { margin: 0; font: 500 18px/1.3 var(--mono); color: #c9d1d9; }
    .cao-foot p b { color: #f0f6fc; }
    .cao-history a, .cao-controls button { color: #7ee787; }
    .cao-history :is(a, button):focus-visible { outline: 3px solid currentColor; outline-offset: 5px; }
    .cao-foot a { font: 550 20px/1.25 var(--sans); text-underline-offset: .2em; }
    .cao-controls { position: absolute; right: 110px; bottom: 60px; display: flex; gap: 12px; align-items: center; }
    .cao-controls button { background: #101c16; border: 1px solid #4d805a; border-radius: 8px;
      padding: 9px 16px; font: 650 20px/1.2 var(--sans); cursor: pointer; }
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
    const dayOf = (iso) => Date.parse(`${iso}T00:00:00Z`);
    const dates = events.map(({ date }) => dayOf(date));
    const startDay = dayOf(start);
    const commitCount = h("b", {});
    const evidence = h("a", { class: "cao-milestone-source", href: events[0].url });
    // Component diagram: each component and edge appears when the playhead reaches the milestone that introduced it.
    // Octicons paths: Primer Octicons 19.33.0 (MIT), copied from dashboard/site/src/octicon-sprite.js.
    const OCT = {"file": ["M2 1.75C2 .784 2.784 0 3.75 0h6.586c.464 0 .909.184 1.237.513l2.914 2.914c.329.328.513.773.513 1.237v9.586A1.75 1.75 0 0 1 13.25 16h-9.5A1.75 1.75 0 0 1 2 14.25Zm1.75-.25a.25.25 0 0 0-.25.25v12.5c0 .138.112.25.25.25h9.5a.25.25 0 0 0 .25-.25V6h-2.75A1.75 1.75 0 0 1 9 4.25V1.5Zm6.75.062V4.25c0 .138.112.25.25.25h2.688l-.011-.013-2.914-2.914-.013-.011Z"], "play": ["M8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0ZM1.5 8a6.5 6.5 0 1 0 13 0 6.5 6.5 0 0 0-13 0Zm4.879-2.773 4.264 2.559a.25.25 0 0 1 0 .428l-4.264 2.559A.25.25 0 0 1 6 10.559V5.442a.25.25 0 0 1 .379-.215Z"], "shield-lock": ["m8.533.133 5.25 1.68A1.75 1.75 0 0 1 15 3.48V7c0 1.566-.32 3.182-1.303 4.682-.983 1.498-2.585 2.813-5.032 3.855a1.697 1.697 0 0 1-1.33 0c-2.447-1.042-4.049-2.357-5.032-3.855C1.32 10.182 1 8.566 1 7V3.48a1.75 1.75 0 0 1 1.217-1.667l5.25-1.68a1.748 1.748 0 0 1 1.066 0Zm-.61 1.429.001.001-5.25 1.68a.251.251 0 0 0-.174.237V7c0 1.36.275 2.666 1.057 3.859.784 1.194 2.121 2.342 4.366 3.298a.196.196 0 0 0 .154 0c2.245-.957 3.582-2.103 4.366-3.297C13.225 9.666 13.5 8.358 13.5 7V3.48a.25.25 0 0 0-.174-.238l-5.25-1.68a.25.25 0 0 0-.153 0ZM9.5 6.5c0 .536-.286 1.032-.75 1.3v2.45a.75.75 0 0 1-1.5 0V7.8A1.5 1.5 0 1 1 9.5 6.5Z"], "filter": ["M.75 3h14.5a.75.75 0 0 1 0 1.5H.75a.75.75 0 0 1 0-1.5ZM3 7.75A.75.75 0 0 1 3.75 7h8.5a.75.75 0 0 1 0 1.5h-8.5A.75.75 0 0 1 3 7.75Zm3 4a.75.75 0 0 1 .75-.75h2.5a.75.75 0 0 1 0 1.5h-2.5a.75.75 0 0 1-.75-.75Z"], "workflow": ["M0 1.75C0 .784.784 0 1.75 0h3.5C6.216 0 7 .784 7 1.75v3.5A1.75 1.75 0 0 1 5.25 7H4v4a1 1 0 0 0 1 1h4v-1.25C9 9.784 9.784 9 10.75 9h3.5c.966 0 1.75.784 1.75 1.75v3.5A1.75 1.75 0 0 1 14.25 16h-3.5A1.75 1.75 0 0 1 9 14.25v-.75H5A2.5 2.5 0 0 1 2.5 11V7h-.75A1.75 1.75 0 0 1 0 5.25Zm1.75-.25a.25.25 0 0 0-.25.25v3.5c0 .138.112.25.25.25h3.5a.25.25 0 0 0 .25-.25v-3.5a.25.25 0 0 0-.25-.25Zm9 9a.25.25 0 0 0-.25.25v3.5c0 .138.112.25.25.25h3.5a.25.25 0 0 0 .25-.25v-3.5a.25.25 0 0 0-.25-.25Z"], "hubot": ["M0 8a8 8 0 0 1 16 0v5.25a.75.75 0 0 1-1.5 0V8a6.5 6.5 0 1 0-13 0v5.25a.75.75 0 0 1-1.5 0Zm3-1.25C3 5.784 3.784 5 4.75 5h6.5c.966 0 1.75.784 1.75 1.75v1.5A1.75 1.75 0 0 1 11.25 10h-6.5A1.75 1.75 0 0 1 3 8.25Zm1.47-.53a.75.75 0 0 0 0 1.06l1.5 1.5a.75.75 0 0 0 1.06 0L8 7.81l.97.97a.75.75 0 0 0 1.06 0l1.5-1.5a.749.749 0 0 0-.326-1.275.749.749 0 0 0-.734.215l-.97.97-.97-.97a.75.75 0 0 0-1.06 0l-.97.97-.97-.97a.75.75 0 0 0-1.06 0Zm1.03 6.03a.75.75 0 0 1 .75-.75h3.5a.75.75 0 0 1 0 1.5h-3.5a.75.75 0 0 1-.75-.75Z"], "repo": ["M2 2.5A2.5 2.5 0 0 1 4.5 0h8.75a.75.75 0 0 1 .75.75v12.5a.75.75 0 0 1-.75.75h-2.5a.75.75 0 0 1 0-1.5h1.75v-2h-8a1 1 0 0 0-.714 1.7.75.75 0 1 1-1.072 1.05A2.495 2.495 0 0 1 2 11.5Zm10.5-1h-8a1 1 0 0 0-1 1v6.708A2.486 2.486 0 0 1 4.5 9h8ZM5 12.25a.25.25 0 0 1 .25-.25h3.5a.25.25 0 0 1 .25.25v3.25a.25.25 0 0 1-.4.2l-1.45-1.087a.249.249 0 0 0-.3 0L5.4 15.7a.25.25 0 0 1-.4-.2Z"], "law": ["M8.75.75V2h.985c.304 0 .603.08.867.231l1.29.736c.038.022.08.033.124.033h2.234a.75.75 0 0 1 0 1.5h-.427l2.111 4.692a.75.75 0 0 1-.154.838l-.53-.53.529.531-.001.002-.002.002-.006.006-.006.005-.01.01-.045.04c-.21.176-.441.327-.686.45C14.556 10.78 13.88 11 13 11a4.498 4.498 0 0 1-2.023-.454 3.544 3.544 0 0 1-.686-.45l-.045-.04-.016-.015-.006-.006-.004-.004v-.001a.75.75 0 0 1-.154-.838L12.178 4.5h-.162c-.305 0-.604-.079-.868-.231l-1.29-.736a.245.245 0 0 0-.124-.033H8.75V13h2.5a.75.75 0 0 1 0 1.5h-6.5a.75.75 0 0 1 0-1.5h2.5V3.5h-.984a.245.245 0 0 0-.124.033l-1.289.737c-.265.15-.564.23-.869.23h-.162l2.112 4.692a.75.75 0 0 1-.154.838l-.53-.53.529.531-.001.002-.002.002-.006.006-.016.015-.045.04c-.21.176-.441.327-.686.45C4.556 10.78 3.88 11 3 11a4.498 4.498 0 0 1-2.023-.454 3.544 3.544 0 0 1-.686-.45l-.045-.04-.016-.015-.006-.006-.004-.004v-.001a.75.75 0 0 1-.154-.838L2.178 4.5H1.75a.75.75 0 0 1 0-1.5h2.234a.249.249 0 0 0 .125-.033l1.288-.737c.265-.15.564-.23.869-.23h.984V.75a.75.75 0 0 1 1.5 0Zm2.945 8.477c.285.135.718.273 1.305.273s1.02-.138 1.305-.273L13 6.327Zm-10 0c.285.135.718.273 1.305.273s1.02-.138 1.305-.273L3 6.327Z"], "terminal": ["M0 2.75C0 1.784.784 1 1.75 1h12.5c.966 0 1.75.784 1.75 1.75v10.5A1.75 1.75 0 0 1 14.25 15H1.75A1.75 1.75 0 0 1 0 13.25Zm1.75-.25a.25.25 0 0 0-.25.25v10.5c0 .138.112.25.25.25h12.5a.25.25 0 0 0 .25-.25V2.75a.25.25 0 0 0-.25-.25ZM7.25 8a.749.749 0 0 1-.22.53l-2.25 2.25a.749.749 0 0 1-1.275-.326.749.749 0 0 1 .215-.734L5.44 8 3.72 6.28a.749.749 0 0 1 .326-1.275.749.749 0 0 1 .734.215l2.25 2.25c.141.14.22.331.22.53Zm1.5 1.5h3a.75.75 0 0 1 0 1.5h-3a.75.75 0 0 1 0-1.5Z"], "graph": ["M1.5 1.75V13.5h13.75a.75.75 0 0 1 0 1.5H.75a.75.75 0 0 1-.75-.75V1.75a.75.75 0 0 1 1.5 0Zm14.28 2.53-5.25 5.25a.75.75 0 0 1-1.06 0L7 7.06 4.28 9.78a.751.751 0 0 1-1.042-.018.751.751 0 0 1-.018-1.042l3.25-3.25a.75.75 0 0 1 1.06 0L10 7.94l4.72-4.72a.751.751 0 0 1 1.042.018.751.751 0 0 1 .018 1.042Z"], "pulse": ["M6 2c.306 0 .582.187.696.471L10 10.731l1.304-3.26A.751.751 0 0 1 12 7h3.25a.75.75 0 0 1 0 1.5h-2.742l-1.812 4.528a.751.751 0 0 1-1.392 0L6 4.77 4.696 8.03A.75.75 0 0 1 4 8.5H.75a.75.75 0 0 1 0-1.5h2.742l1.812-4.529A.751.751 0 0 1 6 2Z"], "database": ["M1 3.5c0-.626.292-1.165.7-1.59.406-.422.956-.767 1.579-1.041C4.525.32 6.195 0 8 0c1.805 0 3.475.32 4.722.869.622.274 1.172.62 1.578 1.04.408.426.7.965.7 1.591v9c0 .626-.292 1.165-.7 1.59-.406.422-.956.767-1.579 1.041C11.476 15.68 9.806 16 8 16c-1.805 0-3.475-.32-4.721-.869-.623-.274-1.173-.62-1.579-1.04-.408-.426-.7-.965-.7-1.591Zm1.5 0c0 .133.058.318.282.551.227.237.591.483 1.101.707C4.898 5.205 6.353 5.5 8 5.5c1.646 0 3.101-.295 4.118-.742.508-.224.873-.471 1.1-.708.224-.232.282-.417.282-.55 0-.133-.058-.318-.282-.551-.227-.237-.591-.483-1.101-.707C11.102 1.795 9.647 1.5 8 1.5c-1.646 0-3.101.295-4.118.742-.508.224-.873.471-1.1.708-.224.232-.282.417-.282.55Zm0 4.5c0 .133.058.318.282.551.227.237.591.483 1.101.707C4.898 9.705 6.353 10 8 10c1.646 0 3.101-.295 4.118-.742.508-.224.873-.471 1.1-.708.224-.232.282-.417.282-.55V5.724c-.241.15-.503.286-.778.407C11.475 6.68 9.805 7 8 7c-1.805 0-3.475-.32-4.721-.869a6.15 6.15 0 0 1-.779-.407Zm0 2.225V12.5c0 .133.058.318.282.55.227.237.592.484 1.1.708 1.016.447 2.471.742 4.118.742 1.647 0 3.102-.295 4.117-.742.51-.224.874-.47 1.101-.707.224-.233.282-.418.282-.551v-2.275c-.241.15-.503.285-.778.406-1.247.549-2.917.869-4.722.869-1.805 0-3.475-.32-4.721-.869a6.327 6.327 0 0 1-.779-.406Z"], "server": ["M1.75 1h12.5c.966 0 1.75.784 1.75 1.75v4c0 .372-.116.717-.314 1 .198.283.314.628.314 1v4a1.75 1.75 0 0 1-1.75 1.75H1.75A1.75 1.75 0 0 1 0 12.75v-4c0-.358.109-.707.314-1a1.739 1.739 0 0 1-.314-1v-4C0 1.784.784 1 1.75 1ZM1.5 2.75v4c0 .138.112.25.25.25h12.5a.25.25 0 0 0 .25-.25v-4a.25.25 0 0 0-.25-.25H1.75a.25.25 0 0 0-.25.25Zm.25 5.75a.25.25 0 0 0-.25.25v4c0 .138.112.25.25.25h12.5a.25.25 0 0 0 .25-.25v-4a.25.25 0 0 0-.25-.25ZM7 4.75A.75.75 0 0 1 7.75 4h4.5a.75.75 0 0 1 0 1.5h-4.5A.75.75 0 0 1 7 4.75ZM7.75 10h4.5a.75.75 0 0 1 0 1.5h-4.5a.75.75 0 0 1 0-1.5ZM3 4.75A.75.75 0 0 1 3.75 4h.5a.75.75 0 0 1 0 1.5h-.5A.75.75 0 0 1 3 4.75ZM3.75 10h.5a.75.75 0 0 1 0 1.5h-.5a.75.75 0 0 1 0-1.5Z"], "cloud": ["M2 7.25A5.225 5.225 0 0 1 7.25 2a5.222 5.222 0 0 1 4.767 3.029A4.472 4.472 0 0 1 16 9.5c0 2.505-1.995 4.5-4.5 4.5h-8A3.474 3.474 0 0 1 0 10.5c0-1.41.809-2.614 2.001-3.17Zm1.54.482a.75.75 0 0 1-.556.832c-.86.22-1.484.987-1.484 1.936 0 1.124.876 2 2 2h8c1.676 0 3-1.324 3-3s-1.324-3-3-3a.75.75 0 0 1-.709-.504A3.72 3.72 0 0 0 7.25 3.5C5.16 3.5 3.5 5.16 3.5 7.25c.002.146.014.292.035.436l.004.036.001.008Z"], "shield-check": ["m8.533.133 5.25 1.68A1.75 1.75 0 0 1 15 3.48V7c0 1.566-.32 3.182-1.303 4.682-.983 1.498-2.585 2.813-5.032 3.855a1.697 1.697 0 0 1-1.33 0c-2.447-1.042-4.049-2.357-5.032-3.855C1.32 10.182 1 8.566 1 7V3.48a1.75 1.75 0 0 1 1.217-1.667l5.25-1.68a1.748 1.748 0 0 1 1.066 0Zm-.61 1.429.001.001-5.25 1.68a.251.251 0 0 0-.174.237V7c0 1.36.275 2.666 1.057 3.859.784 1.194 2.121 2.342 4.366 3.298a.196.196 0 0 0 .154 0c2.245-.957 3.582-2.103 4.366-3.297C13.225 9.666 13.5 8.358 13.5 7V3.48a.25.25 0 0 0-.174-.238l-5.25-1.68a.25.25 0 0 0-.153 0ZM11.28 6.28l-3.5 3.5a.75.75 0 0 1-1.06 0l-1.5-1.5a.749.749 0 0 1 .326-1.275.749.749 0 0 1 .734.215l.97.97 2.97-2.97a.751.751 0 0 1 1.042.018.751.751 0 0 1 .018 1.042Z"]};
    const NS = "http://www.w3.org/2000/svg";
    const svg = (tag, attrs = {}, ...kids) => {
      const el = document.createElementNS(NS, tag);
      for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, String(v));
      el.append(...kids.filter(Boolean));
      return el;
    };
    const icon = (name, x, y, size) =>
      svg("g", { class: "ico", transform: `translate(${x} ${y}) scale(${size / 16})` }, ...OCT[name].map((d) => svg("path", { d })));
    const color = { core: kinds.core.color, visibility: kinds.visibility.color, hosting: kinds.hosting.color, tooling: kinds.tooling.color };
    const parts = [];
    const part = (date, name, ...kids) => {
      const el = svg("g", { class: "part" }, ...kids);
      parts.push({ el, day: dayOf(date), name });
      return el;
    };
    const node = (kind, cx, cy, w, ico, label, small = false) => {
      const hgt = small ? 40 : 56, size = small ? 18 : 24, pad = small ? 12 : 16, text = svg("text", {}, label);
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
    const workers = [70, 130, 190];
    const runPath = (wy) => `path("M232 130H1040V${wy}H1350V130H1403")`;
    const map = svg("svg", { class: "ca-map", viewBox: "0 0 1700 420", role: "img" },
      svg("defs", {}, arrow("ca-a-core", "#3fb950"), arrow("ca-a-read", "#58a6ff"), arrow("ca-a-tool", "#d29922")),
      part("2026-07-16", "inside a gh aw workflow that imports control.md, a run flows to the orchestrator, fans out to workers and reaches target repositories through safe outputs",
        svg("g", { class: "core" }, svg("rect", { class: "bound core", x: 10, y: 16, width: 1320, height: 214, rx: 16 }), svg("g", { class: "bhead" }, icon("workflow", 28, 31, 18), text("blabel", 56, 46, "gh aw workflow"),
          text("imports", 222, 46, "imports"),
          svg("g", { class: "fchip" }, svg("rect", { x: 294, y: 27, width: 146, height: 28, rx: 6 }), icon("file", 304, 33, 16), text("fname", 328, 46, "control.md")))),
        edge("core", "M230 130H518", "ca-a-core"),
        edge("core", "M720 130H1040", null),
        ...workers.map((y) => edge("core", `M1040 130V${y}H1098`, "ca-a-core")),
        ...workers.map((y) => edge("core", `M1270 ${y}H1350V130H1401`, "ca-a-core")),
        text("elabel", 1515, 92, "safe outputs", "middle"),
        ...workers.map((y) => svg("circle", { class: "tok", r: 7, cx: 0, cy: 0, style: `offset-path:${runPath(y)}` })),
        node("core", 130, 130, 200, "play", "Run starts"),
        node("core", 620, 130, 200, "workflow", "Orchestrator"),
        ...workers.map((y) => node("core", 1185, y, 170, "hubot", "worker", true)),
        node("core", 1515, 130, 220, "repo", "Target repos")),
      part("2026-09-02", "admission, fed by policy, now gates each run before the orchestrator",
        edge("ctl", "M590 312V270H375V160", "ca-a-core"),
        node("core", 375, 130, 200, "shield-lock", "Admission"),
        node("core", 630, 340, 200, "law", "Policy")),
      part("2026-10-18", "operators use the gh cao CLI",
        edge("tool", "M300 340H528", "ca-a-tool"),
        node("tooling", 200, 340, 200, "terminal", "gh cao CLI")),
      part("2026-10-21", "authority, fed by policy, can only narrow what reaches the workers",
        edge("ctl", "M670 312V270H885V160", "ca-a-core"),
        node("core", 890, 130, 256, "filter", "Authority narrows")),
      part("2026-11-11", "an operations server hosts the optional read side",
        svg("g", { class: "host" }, svg("rect", { class: "bound host", x: 1120, y: 262, width: 570, height: 150, rx: 16 }), text("blabel", 1138, 290, "Ops server"))),
      part("2026-09-01", "dashboards read evidence from the target repositories",
        edge("read", "M1515 158V345H1332", "ca-a-read"),
        node("visibility", 1235, 345, 190, "graph", "Dashboards")),
      part("2026-10-27", "value is computed on the read path",
        node("visibility", 1395, 345, 110, "pulse", "Value", true)),
      part("2026-11-05", "native collection feeds the read path",
        node("visibility", 1560, 345, 200, "database", "Collection")),
      part("2026-12-06", "a generated Azure deployment",
        node("hosting", 1625, 262, 110, "cloud", "Azure", true)));
    const asOf = h("time", {});
    const arch = h("div", { class: "cao-arch" },
      h("div", { class: "ca-top" }, svg("svg", { viewBox: "0 0 16 16", "aria-hidden": "true" }, ...OCT["shield-check"].map((d) => svg("path", { d }))),
        "How a run is governed",
        h("p", {}, "Green carries every run. ", h("b", {}, "Blue"), " and ", h("i", {}, "purple"), " observe and host: they cannot widen a run's authority."),
        asOf),
      map);
    let archDay = NaN;
    const showArch = (date) => {
      const day = Math.floor(date / 864e5) * 864e5;
      if (day === archDay) return;
      archDay = day;
      asOf.textContent = `as of ${dateLabel.format(day)}`;
      const n = Math.max(0, Math.min(counts.length, Math.round((day - startDay) / 864e5) + 1));
      commitCount.textContent = counts.slice(0, n).reduce((sum, c) => sum + c, 0).toLocaleString("en");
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
    let current;
    const evNodes = [];
    const history = aw.history({
      events,
      height: 270,
      axis: 135,
      stems: [20, 20],
      start: 280,
      minGap: 240,
      maxGap: 480,
      speed: 400,
      label: events.map((event) => `${dateLabel.format(dayOf(event.date))}, ${kinds[event.kind].tag}: ${event.title}`).join("; "),
      onProgress(_, date) {
        showArch(date);
        const event = events[dates.findLastIndex((day) => day <= date)];
        if (event !== current) {
          current = event;
          evNodes.forEach((node, i) => node.classList.toggle("cur", events[i] === event));
          evidence.href = event.url;
          evidence.textContent = `Source: ${event.title}`;
        }
      },
    });
    // aw.history renders events in date order; tag each card with its category text so colour is never the only cue.
    evNodes.push(...history.el.querySelectorAll(".hs-ev"));
    evNodes.forEach((node, i) => {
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
      notes: "What: Ten public Git milestones, July to December 2026, in three phases. Before: the first commit ran Dependabot and Optimization campaigns on native gh aw workflows and the shared control.md import. Since: deterministic admission and the authority kernel turned control from prompt guidance into enforcement. Now: governed fleets, with visibility, hosting and operator tooling as optional surrounding layers. The component diagram now fills the centre and the timeline runs along the bottom; control-core cards are green with a diamond, and colour is repeated in each card's text label. The diagram shows CAO as of the playhead date: on day one, inside a native gh aw workflow that imports the control.md file, a run goes from its trigger to the orchestrator, fans out to workers and reaches target repositories through safe outputs. Admission and narrowing authority drop onto those edges on their dates, fed by policy; the CLI points at policy; collection, value and dashboards only read from the targets, later inside an ops server with an Azure deployment, and nothing points back into the core. Hosted extras such as webhook dispatch still start runs through the same admission, so they cannot widen authority.\nWhy: From day one, orchestrators used deterministic precompute to select enrolled repositories and dispatch workers, starting in preview, and gh-aw's compiled limits applied. On 2 September an admission job began gating every run: the agent starts only if policy authorizes it. On 21 October the authority kernel defined a run's authority as the intersection of reviewed policy, the dispatch request, worker ceilings, credential reach and gh-aw's compiled capabilities; any layer can narrow it, none can widen it. Dashboards and hosting observe and serve; they do not authorize.\nWhen: Use this to answer what actually limits an agent fleet today. The footer counter totals first-parent commits on main by UTC committer day up to the playhead, through the snapshot; it does not count all work, measure impact, or imply general availability.",
      el: h("section", { class: "slide cao-history" },
        h("header", {},
          h("div", { class: "cao-top" }, h("div", { class: "cao-kicker" }, "Central Agentic Ops / Project history"), legend),
          h("h1", {}, "From campaign MVP to governed control plane"),
          h("p", {}, "Campaigns ran on gh aw and control.md from day one; ", h("b", {}, "deterministic admission and narrowing authority"), " now govern them.")),
        arch,
        history.el,
        h("footer", { class: "cao-foot" },
          h("p", {}, commitCount, " first-parent commits on main · UTC commit dates, not run dates"),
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
