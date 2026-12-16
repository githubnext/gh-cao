// cao-dashboard-in-three-commands: Scenario console. A terminal types the three README commands while a
// local-stack column lights each layer they start. Illustrative: the transcript is reconstructed from
// internal/cli/dashboard_output.go at e1f901e0; account, port and namespace are placeholders.
window.CracktroDeck.slide({
  id: "cao-dashboard-in-three-commands",
  css: `
    .c3c { color: #f0f6fc; }
    .c3c header { position: absolute; top: 64px; left: 110px; width: 1180px; }
    .c3c h2 { margin: 12px 0 14px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .c3c .ck-kicker { color: #79c0ff; }
    .c3c-ev { position: absolute; top: 74px; left: 1350px; right: 110px; display: grid; gap: 12px; }
    .c3c-ev > div { display: flex; align-items: center; gap: 14px; color: #c9d1d9; font: 450 20px/1.25 var(--sans);
      opacity: 0; visibility: hidden; transition: opacity .45s; }
    .c3c-ev b { color: #f0f6fc; font-weight: 650; }
    .c3c:not([data-step="0"]) .c3c-ev .e1,
    .c3c[data-step="3"] .c3c-ev .e2, .c3c[data-step="4"] .c3c-ev .e2,
    .c3c[data-step="4"] .c3c-ev .e3 { opacity: 1; visibility: visible; }
    .c3c-term { position: absolute; left: 110px; top: 320px; width: 1180px; height: 690px; box-sizing: border-box;
      border: 1.5px solid #30363d; border-radius: 14px; background: #0b0f14; overflow: hidden;
      box-shadow: 0 24px 60px rgba(0,0,0,.45); }
    .c3c-bar { display: flex; align-items: center; gap: 10px; height: 46px; padding: 0 20px; border-bottom: 1px solid #21262d;
      background: #161b22; color: #8b949e; font: 500 18px var(--mono); }
    .c3c-bar i { width: 13px; height: 13px; border-radius: 50%; background: #30363d; }
    .c3c-bar span { margin-left: 14px; }
    .c3c-out { margin: 0; padding: 18px 26px; font: 500 23px/34px var(--mono); color: #c9d1d9; }
    .c3c-out div { white-space: pre-wrap; padding-left: 2ch; text-indent: -2ch; min-height: 34px; }
    .c3c-out .k-cmd { color: #f0f6fc; font-weight: 650; }
    .c3c-out .k-cmd::before { content: "$ "; color: #79c0ff; }
    .c3c-out .k-ok { color: #7ee787; }
    .c3c-out .k-ac { color: #79c0ff; }
    .c3c-out .k-dim { color: #8b949e; }
    .c3c-out .k-hot { color: #f0f6fc; background: rgba(121,192,255,.14); box-shadow: inset 4px 0 #79c0ff; }
    .c3c-out .k-warn { color: #f0f6fc; background: rgba(210,153,34,.16); box-shadow: inset 4px 0 #d29922; }
    .c3c-out .k-hide { display: none; }
    .c3c-out .k-past { opacity: .5; transition: opacity .45s; }
    .c3c-caret { display: inline-block; width: .6em; height: 1.05em; margin-left: 2px; vertical-align: -3px; background: #79c0ff; }
    .c3c-tag { position: absolute; right: 22px; bottom: 22px; padding: 4px 12px; border: 1.5px solid #d29922; border-radius: 999px;
      color: #f2cc60; font: 650 18px var(--mono); opacity: 0; transition: opacity .45s; }
    .c3c[data-step="4"].c3c-done .c3c-tag { opacity: 1; }
    .c3c-stack { position: absolute; left: 1350px; top: 320px; width: 460px; display: grid; gap: 10px; }
    .c3c-stack h3 { margin: 0 0 4px; color: #8b949e; font: 650 18px var(--mono); letter-spacing: .08em; text-transform: uppercase; }
    .c3c-layer { position: relative; box-sizing: border-box; height: 92px; padding: 12px 18px 12px 70px; border: 1.5px solid #30363d;
      border-radius: 10px; background: #0d1117; opacity: .38; transition: opacity .45s, border-color .45s, background .45s; }
    .c3c-layer b { display: block; color: #f0f6fc; font: 650 23px/1.2 var(--sans); }
    .c3c-layer span { display: block; margin-top: 4px; color: #c9d1d9; font: 450 18px/1.25 var(--sans); }
    .c3c-layer code { font: 500 17px var(--mono); color: #a5d6ff; white-space: nowrap; }
    .c3c-layer em { position: absolute; left: 18px; top: 26px; width: 34px; height: 34px; border-radius: 50%;
      border: 2px solid #484f58; color: #8b949e; font: 700 17px/34px var(--mono); font-style: normal; text-align: center; }
    .c3c-layer.on { opacity: 1; border-color: #79c0ff; background: rgba(56,139,253,.10); }
    .c3c-layer.on em { border-color: #79c0ff; color: #79c0ff; }
    .c3c-layer.ring em { border-style: dashed; animation: c3c-spin 6s linear infinite; }
    .c3c.still .c3c-layer.ring em { animation: none; }
    @media (prefers-reduced-motion: reduce) {
      .c3c .c3c-layer.ring em { animation: none; }
    }
    @keyframes c3c-spin { to { transform: rotate(360deg); } }
  `,
  build: ({ h, kicker, measured, evidenceButton }) => {
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const blob = (path, first, last) => `https://github.com/githubnext/gh-cao/blob/${SHA}/${path}?plain=1#L${first}-L${last}`;
    const evCommands = { kind: "markdown", title: "README.md · get started", file: "README.md", first: 25,
      href: blob("README.md", 25, 27),
      note: "The three commands the README starts from.",
      lines: ["gh auth status", "gh extension install githubnext/gh-cao", "gh cao dashboard --repo OWNER/REPOSITORY"] };
    const evRefresh = { kind: "markdown", title: "docs/setup-reference.md · automatic, bounded refresh", file: "docs/setup-reference.md",
      first: 184, href: blob("docs/setup-reference.md", 184, 191), mark: [190, 191],
      note: "Five-minute passes; seven-day evidence window; at most 48 hours per invocation.",
      lines: [
        "**Automatic, bounded refresh:** The server starts immediately; collection runs",
        "in background passes separated by **five minutes** while the command runs.",
        "Until history discovery reaches the requested window, including on an empty",
        "database, passes run back to back (two seconds apart) to backfill continuously.",
        "Reaching the quota reserve waits for the quota reset; failures keep the normal",
        "cadence.",
        "The recent evidence window defaults to **seven days** (maximum `168h`), while",
        "server lifetime defaults to, and cannot exceed, **48 hours** per invocation.",
      ] };
    const evPartial = { kind: "markdown", title: "docs/setup-reference.md · evidence limits", file: "docs/setup-reference.md",
      first: 200, href: blob("docs/setup-reference.md", 200, 203), mark: [202, 203],
      note: "Uncollected evidence is reported as unavailable, never as zero.",
      lines: [
        "Only agentic `.lock.yml` workflows are included, and runs that never executed",
        "(skipped activations, runs awaiting approval) are excluded. Acquisition budgets, API",
        "access, and artifact availability can leave evidence partial or unavailable;",
        "ordinary Actions jobs and missing evidence must not look like healthy zeros.",
      ] };

    // Transcript: [step, kind, text]. kind "cmd" is typed; other lines print after the command finishes.
    const LINES = [
      [1, "k-cmd", "gh auth status"],
      [1, "k-dim", "github.com"],
      [1, "k-ok", "  ✓ Logged in to github.com account OWNER (keyring)"],
      [2, "k-cmd", "gh extension install githubnext/gh-cao"],
      [2, "k-ok", "✓ Installed extension githubnext/gh-cao"],
      [3, "k-cmd", "gh cao dashboard --repo OWNER/REPOSITORY"],
      [3, "k-ac", "◆ CAO dashboard · OWNER/REPOSITORY"],
      [3, "k-plain", "  Last 7 days of activity · cached artifacts reused · history backfills in the background"],
      [3, "k-dim", "  PostgreSQL namespace: <namespace>"],
      [4, "k-ok", "✓ CAO dashboard is ready"],
      [4, "k-ac", "  Dashboard: http://127.0.0.1:<port>/"],
      [4, "k-hot", "  Refresh: every 5 min"],
      [4, "k-hot", "  Session: 48 hours · Ctrl+C to stop · cache kept"],
      [4, "k-warn", "  Coverage: partial recent activity; uncollected evidence is unavailable"],
    ];
    const rows = LINES.map(([, kind]) => h("div", { class: `${kind} k-hide` }));
    const caret = h("span", { class: "c3c-caret" });
    const prompt = h("div", { class: "k-cmd" }, caret);
    const LAYERS = [
      [1, "1", "Your gh identity", ["Reads GitHub evidence with your own access — online, not a copy"]],
      [2, "2", "gh cao extension", ["One CLI; no CAO cloud, policy or enrollment for a local look"]],
      [3, "3", "Docker or Podman", ["Starts PostgreSQL for you; ", h("code", {}, "--postgres-url"), " skips the container"]],
      [3, "4", "PostgreSQL on your machine", ["Cache kept in ", h("code", {}, ".github/cao/dashboard/")]],
      [4, "5", "Go server on 127.0.0.1", ["Serves the dashboard and runs its queries locally"]],
      [4, "↻", "Collector · every 5 min", ["Last 7 days of evidence; the session ends within 48 hours"]],
    ];
    const layers = LAYERS.map(([, mark, title, body], i) =>
      h("div", { class: `c3c-layer${i === 5 ? " ring" : ""}` }, h("em", { "aria-hidden": "true" }, mark), h("b", {}, title), h("span", {}, ...body)));

    const el = h("section", { class: "slide c3c", "data-step": "0" },
      h("header", {},
        kicker("The product · local dashboard"),
        h("h2", {}, "Three commands put your agentic-workflow evidence in a local dashboard"),
        measured({ illustrative: true, note: "transcript rebuilt from CLI source; placeholders" })),
      h("div", { class: "c3c-ev" },
        h("div", { class: "e1" }, evidenceButton(evCommands), h("span", {}, h("b", {}, "README"), " · the three commands")),
        h("div", { class: "e2" }, evidenceButton(evRefresh), h("span", {}, h("b", {}, "Refresh"), " · 5 min · 7-day window · 48 h cap")),
        h("div", { class: "e3" }, evidenceButton(evPartial), h("span", {}, h("b", {}, "Coverage"), " · missing evidence is not a zero"))),
      h("div", { class: "c3c-term", role: "img",
        "aria-label": "Terminal running gh auth status, gh extension install githubnext/gh-cao and gh cao dashboard --repo OWNER/REPOSITORY, ending with the dashboard ready on a loopback address, refresh every 5 minutes, a 48-hour session and partial coverage." },
        h("div", { class: "c3c-bar", "aria-hidden": "true" }, h("i"), h("i"), h("i"), h("span", {}, "terminal — your machine")),
        h("div", { class: "c3c-tag", "aria-hidden": "true" }, "partial ≠ healthy zero"),
        h("div", { class: "c3c-out", "aria-hidden": "true" }, ...rows, prompt)),
      h("div", { class: "c3c-stack", "aria-label": "What the commands start on your machine" },
        h("h3", {}, "What starts locally"), ...layers));

    const TOTAL = 4, TYPE_MS = 34, LINE_MS = 170, PAUSE_MS = 260;
    let step = 0, t0 = 0, full = true;
    const D = () => window.CracktroDeck;
    // Paint the transcript at `elapsed` ms into the current step; Infinity paints it complete.
    const paint = elapsed => {
      let done = true;
      LINES.forEach(([k, kind, text], i) => {
        const row = rows[i];
        let shown = k < step ? text.length : -1;
        if (k === step) {
          const cmd = LINES.find(([s, c]) => s === k && c === "k-cmd");
          const typed = cmd ? cmd[2].length * TYPE_MS : 0;
          if (kind === "k-cmd") shown = Math.min(text.length, Math.floor(elapsed / TYPE_MS));
          else {
            const order = LINES.filter(([s, c]) => s === k && c !== "k-cmd").findIndex(l => l === LINES[i]);
            shown = elapsed >= typed + PAUSE_MS + order * LINE_MS ? text.length : -1;
          }
          if (shown < text.length) done = false;
        }
        row.classList.toggle("k-hide", shown < 0);
        row.classList.toggle("k-past", step === TOTAL && k < TOTAL);
        const next = shown < 0 ? "" : text.slice(0, shown);
        if (row.textContent !== next) row.textContent = next;
      });
      // The prompt caret waits on its own line until the step finishes typing and printing.
      prompt.classList.toggle("k-hide", !done && step > 0);
      const typing = rows.find((r, i) => LINES[i][0] === step && LINES[i][1] === "k-cmd" && !r.classList.contains("k-hide")
        && r.textContent.length < LINES[i][2].length);
      if (typing) typing.append(caret); else prompt.append(caret);
      el.classList.toggle("c3c-done", done);
      return done;
    };
    const show = (k, instant) => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.dataset.step = String(step);
      layers.forEach((l, i) => l.classList.toggle("on", LAYERS[i][0] <= step));
      full = instant || D().reducedMotion();
      t0 = D().now();
      paint(full ? Infinity : 0);
    };
    const STEPS = [
      "An empty terminal on your machine, and a column of what will start locally, all dim.",
      "gh auth status confirms your GitHub CLI identity; collection reads GitHub evidence with that access.",
      "gh extension install githubnext/gh-cao adds the CAO extension; no cloud deployment or enrollment is needed.",
      "gh cao dashboard --repo OWNER/REPOSITORY starts PostgreSQL through Docker or Podman and prints its namespace.",
      "The dashboard is ready on a loopback URL: it refreshes every 5 minutes for at most 48 hours, and coverage is reported as partial, not zero.",
    ];
    return {
      id: "cao-dashboard-in-three-commands",
      group: "product",
      el,
      notes: "What: Three gh commands — check your login, install the extension, run the dashboard — start PostgreSQL and a Go server on your own machine.\nWhy: Leads can look at real workflow evidence before deciding on shared monitoring; there is no CAO cloud setup.\nWhen: First look at a repository. It is online, not offline: collection uses your gh access, refreshes every 5 minutes over a 7-day window and stops within 48 hours.\nThis transcript is illustrative; coverage is partial, never a healthy zero.",
      reading: {
        summary: "Three commands — gh auth status, gh extension install githubnext/gh-cao and gh cao dashboard --repo OWNER/REPOSITORY — start a local PostgreSQL and Go server that read GitHub with your access, refresh every 5 minutes over the last 7 days and run for at most 48 hours. Illustrative transcript.",
        blocks: [
          { type: "table", caption: "The three commands and what each starts", columns: ["Command", "What it does"],
            rows: [
              ["gh auth status", "Confirms the GitHub CLI identity that collection uses to read evidence"],
              ["gh extension install githubnext/gh-cao", "Installs the CAO extension; no cloud deployment, policy or enrollment"],
              ["gh cao dashboard --repo OWNER/REPOSITORY", "Starts PostgreSQL (Docker, then Podman, or --postgres-url), a Go server on loopback and a collector"],
            ] },
          { type: "table", caption: "Ready-state defaults (docs/setup-reference.md)", columns: ["Setting", "Default"],
            rows: [["Refresh", "every 5 minutes"], ["Evidence window", "7 days (max 168h)"], ["Session", "at most 48 hours; Ctrl-C keeps the cache"], ["Repositories", "up to 20 with --repo"]] },
          { type: "text", text: "Illustrative transcript reconstructed from the CLI's output code; account, port and namespace are placeholders. Coverage is partial: uncollected evidence is shown as unavailable, not as zero." },
        ],
      },
      enter: dir => { el.classList.remove("still"); show(dir < 0 ? TOTAL : 0, dir < 0); },
      still: () => { el.classList.add("still"); show(TOTAL, true); },
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1, true), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
      tick: () => { if (!full) full = paint(D().now() - t0); },
    };
  },
});
