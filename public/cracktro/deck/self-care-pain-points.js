// SelfCare pain points (selfcare band, build): Guide board, ring-loop variant.
// Source-backed, not measured: the worker list in .github/workflows/self-care.md L115-136 at e1f901e; the
// seven-way grouping is this deck's reading of each worker's one-line job. Counts are of named workers, not runs.
window.CracktroDeck.slide({
  id: "self-care-pain-points",
  css: `
    .scp { --ac: #d2a8ff; color: #f0f6fc; }
    .scp header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .scp h2 { margin: 14px 0 0; max-width: 1560px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .scp h2 em { font-style: normal; color: #d2a8ff; }
    .scp .scp-board { position: absolute; left: 110px; top: 300px; width: 1700px; height: 560px; overflow: visible; }
    .scp text { fill: #c9d1d9; font: 500 20px var(--sans); }
    .scp .t-k { fill: #8b949e; font: 600 16px var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .scp .t-b { fill: #f0f6fc; font: 700 25px var(--sans); }
    .scp .t-m { fill: #9198a1; font: 500 18px var(--mono); }
    .scp .t-n { fill: #f0f6fc; font: 750 24px var(--mono); }
    .scp .t-c { fill: #f0f6fc; font: 750 30px var(--display, var(--sans)); }
    .scp .ring { fill: none; stroke: #a371f733; stroke-width: 3; stroke-dasharray: 4 10; }
    .scp .core { fill: #0d1117; stroke: #a371f7; stroke-width: 2; }
    .scp .row rect.bg { fill: #0d1117; stroke: #30363d; stroke-width: 1.5; transition: fill .25s, stroke .25s; }
    .scp .row { transition: opacity .4s; }
    .scp .row.on rect.bg { fill: #a371f71f; stroke: #a371f7; }
    .scp .wd { fill: #a371f7; opacity: 0; transform-box: fill-box; transform-origin: center; transform: scale(.2);
      transition: opacity .35s, transform .35s cubic-bezier(.2,.7,.2,1); }
    .scp .cnt, .scp .tile-n { opacity: 0; transition: opacity .4s; }
    .scp:not([data-beat="0"]) .wd { opacity: 1; transform: none; }
    .scp:not([data-beat="0"]) .cnt, .scp:not([data-beat="0"]) .tile-n { opacity: 1; }
    .scp[data-beat="2"] .row:not(.peak) { opacity: .32; }
    .scp[data-beat="2"] .tile:not(.peak) { opacity: .32; }
    .scp .tile { transition: opacity .4s; }
    .scp .tile .fm-out { opacity: .72; transition: opacity .3s; }
    .scp .tile.on .fm-out { opacity: 1; }
    .scp .tile.on .fm-out rect { stroke: #eddeff; stroke-width: 3; }
    .scp .fm-out { --c: #a371f7; }
    .scp .rover { fill: #eddeff; filter: drop-shadow(0 0 8px #d2a8ff); }
    .scp .peak-mark { opacity: 0; transition: opacity .5s; }
    .scp[data-beat="2"] .peak-mark { opacity: 1; }
    .scp .peak-mark text { fill: #eddeff; font: 750 26px var(--mono); }
    .scp .strip { position: absolute; left: 110px; right: 110px; top: 878px; }
    .scp .owners { margin: 0; min-height: 52px; color: #c9d1d9; font: 500 19px/1.35 var(--mono); }
    .scp .owners b { color: #eddeff; font-family: var(--sans); font-weight: 700; }
    .scp .msg { margin: 8px 0 0; min-height: 34px; font: 650 27px/1.2 var(--sans); color: #eddeff; opacity: 0; transition: opacity .4s; }
    .scp:is([data-beat="2"], [data-beat="3"]) .msg { opacity: 1; }
    .scp .ck-measured { position: absolute; left: 110px; top: 988px; color: #9198a1; }
    body.light .scp .fm-out rect { fill: #ffffff; }
    body.light .scp .fm-out :is(path, use, svg) { fill: #6639ba; }
    body.light .scp .row rect.bg, body.light .scp .core { fill: #ffffff; }
    body.light .scp .row.on rect.bg { fill: #8250df1a; stroke: #8250df; }
    body.light .scp text { fill: #424a53; }
    body.light .scp :is(.t-b, .t-n, .t-c) { fill: #1f2328; }
    body.light .scp .t-m, body.light .scp .t-k { fill: #59636e; }
    body.light .scp .wd { fill: #8250df; }
    body.light .scp .rover { fill: #8250df; }
    body.light .scp .tile.on .fm-out rect { stroke: #8250df; }
    body.light .scp .peak-mark text { fill: #6639ba; }
    body.light .scp :is(.owners, .msg) { color: #1f2328; }
    body.light .scp .owners b, body.light .scp h2 em { color: #6639ba; }
  `,
  build: ({ h, s, kicker }) => {
    const { aw } = window.CracktroDeck;
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const FIRST = 115;
    // .github/workflows/self-care.md L115-136 at SHA: one line per worker, verbatim.
    const LINES = [
      "- `self-care-accessibility-checker`: audits the rendered documentation site with axe-core, keyboard traversal, and browser evidence, then publishes one prioritized accessibility issue.",
      "- `self-care-agent-discoverability`: starts from the published `/cao/` route and verifies that procedural, bounded metric, targeted query, and bulk-analysis tasks choose skills, Activity artifacts, MCP, and PostgreSQL without UI scraping.",
      "- `self-care-calesi-design-principles`: checks domain-owned contracts, adapter isolation, faithful local implementations, multi-adapter conformance and governed extension delivery, then proposes one tested bounded Go fix. Dispatch only if the precomputed worker policy explicitly enables it.",
      "- `self-care-cli-consistency`: inventories every CLI command and continuously removes one evidenced duplication or ownership violation per draft PR across the Actions runtime, native operator CLI, server starter, and microservices, without legacy support.",
      "- `self-care-code-improvement`: extracts one evidenced duplicated dashboard UI construct into a tested reusable component and opens one focused draft pull request.",
      "- `self-care-dashboard-performance`: rotates through trace-backed CFO, CTO, and CSO Lighthouse bottlenecks and opens one focused draft pull request.",
      "- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.",
      "- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.",
      "- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.",
      "- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.",
      "- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.",
      "- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.",
      "- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.",
      "- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.",
      "- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.",
      "- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.",
      "- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.",
      "- `self-care-primer-brand-checker`: audits the dashboard against retrieved Primer brand guidance and opens one focused draft pull request when an evidenced presentational fix is available.",
      "- `self-care-reactive-ui-expert`: maintains the reactive UI skill, migrates JavaScript-produced view sources to request-scoped dashboard queries, reviews recent dashboard JavaScript changes, and replaces evidenced imperative DOM updates with owned reactive elements, data binding, and effects.",
      "- `self-care-server-go-logging`: refactors one Go server subsystem with privacy-preserving internal logging and focused unit tests that use real code without mocks, then opens one focused draft pull request.",
      "- `self-care-server-soc2`: reassesses bounded Go server SOC 2 readiness daily when no PR from this worker remains open, publishes evidence, and proposes at most three compatible verified code fixes in one focused draft PR.",
      "- `self-care-specs-maintainer`: scans recently merged pull requests for behavior changes missing from the normative specifications and opens one focused draft pull request that fixes them in W3C specification style.",
    ];
    const name = line => line.match(/self-care-([a-z0-9-]+)/)[1];
    // Seven drifts; each worker sits in exactly one, by the job its prompt line describes.
    const DRIFTS = [
      { k: "Docs and specs fall behind", sym: "docs, specs, glossary, guides lag merged code", icon: "file", rows: [125, 136, 127, 122, 129, 128, 116, 126], evidence: { kind: "markdown", title: "Docs and specs fall behind: 8 named owners", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L116-L136", first: 116, mark: [116, 122, 125, 126, 127, 128, 129, 136],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-agent-discoverability`: starts from the published `/cao/` route and verifies that procedural, bounded metric, targeted query, and bulk-analysis tasks choose skills, Activity artifacts, MCP, and PostgreSQL without UI scraping.",
          "- `self-care-calesi-design-principles`: checks domain-owned contracts, adapter isolation, faithful local implementations, multi-adapter conformance and governed extension delivery, then proposes one tested bounded Go fix. Dispatch only if the precomputed worker policy explicitly enables it.",
          "- `self-care-cli-consistency`: inventories every CLI command and continuously removes one evidenced duplication or ownership violation per draft PR across the Actions runtime, native operator CLI, server starter, and microservices, without legacy support.",
          "- `self-care-code-improvement`: extracts one evidenced duplicated dashboard UI construct into a tested reusable component and opens one focused draft pull request.",
          "- `self-care-dashboard-performance`: rotates through trace-backed CFO, CTO, and CSO Lighthouse bottlenecks and opens one focused draft pull request.",
          "- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.",
          "- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.",
          "- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.",
          "- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.",
          "- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.",
          "- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.",
          "- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.",
          "- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.",
          "- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.",
          "- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.",
          "- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.",
          "- `self-care-primer-brand-checker`: audits the dashboard against retrieved Primer brand guidance and opens one focused draft pull request when an evidenced presentational fix is available.",
          "- `self-care-reactive-ui-expert`: maintains the reactive UI skill, migrates JavaScript-produced view sources to request-scoped dashboard queries, reviews recent dashboard JavaScript changes, and replaces evidenced imperative DOM updates with owned reactive elements, data binding, and effects.",
          "- `self-care-server-go-logging`: refactors one Go server subsystem with privacy-preserving internal logging and focused unit tests that use real code without mocks, then opens one focused draft pull request.",
          "- `self-care-server-soc2`: reassesses bounded Go server SOC 2 readiness daily when no PR from this worker remains open, publishes evidence, and proposes at most three compatible verified code fixes in one focused draft PR.",
          "- `self-care-specs-maintainer`: scans recently merged pull requests for behavior changes missing from the normative specifications and opens one focused draft pull request that fixes them in W3C specification style.",
        ] } },
      { k: "Accessibility and UX regress", sym: "keyboard, contrast, Primer brand, journeys", icon: "globe", rows: [115, 132, 123], evidence: { kind: "markdown", title: "Accessibility and UX regress: 3 named owners", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L115-L132", first: 115, mark: [115, 123, 132],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-accessibility-checker`: audits the rendered documentation site with axe-core, keyboard traversal, and browser evidence, then publishes one prioritized accessibility issue.",
          "- `self-care-agent-discoverability`: starts from the published `/cao/` route and verifies that procedural, bounded metric, targeted query, and bulk-analysis tasks choose skills, Activity artifacts, MCP, and PostgreSQL without UI scraping.",
          "- `self-care-calesi-design-principles`: checks domain-owned contracts, adapter isolation, faithful local implementations, multi-adapter conformance and governed extension delivery, then proposes one tested bounded Go fix. Dispatch only if the precomputed worker policy explicitly enables it.",
          "- `self-care-cli-consistency`: inventories every CLI command and continuously removes one evidenced duplication or ownership violation per draft PR across the Actions runtime, native operator CLI, server starter, and microservices, without legacy support.",
          "- `self-care-code-improvement`: extracts one evidenced duplicated dashboard UI construct into a tested reusable component and opens one focused draft pull request.",
          "- `self-care-dashboard-performance`: rotates through trace-backed CFO, CTO, and CSO Lighthouse bottlenecks and opens one focused draft pull request.",
          "- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.",
          "- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.",
          "- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.",
          "- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.",
          "- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.",
          "- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.",
          "- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.",
          "- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.",
          "- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.",
          "- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.",
          "- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.",
          "- `self-care-primer-brand-checker`: audits the dashboard against retrieved Primer brand guidance and opens one focused draft pull request when an evidenced presentational fix is available.",
        ] } },
      { k: "Pages and builds slow down", sym: "Lighthouse traces, Pages demo, docs build", icon: "stopwatch", rows: [120, 124, 131], evidence: { kind: "markdown", title: "Pages and builds slow down: 3 named owners", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L120-L131", first: 120, mark: [120, 124, 131],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-dashboard-performance`: rotates through trace-backed CFO, CTO, and CSO Lighthouse bottlenecks and opens one focused draft pull request.",
          "- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.",
          "- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.",
          "- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.",
          "- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.",
          "- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.",
          "- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.",
          "- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.",
          "- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.",
          "- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.",
          "- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.",
          "- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.",
        ] } },
      { k: "Imperative UI creeps in", sym: "one-off DOM code instead of reusable views", icon: "package", rows: [119, 130, 133], evidence: { kind: "markdown", title: "Imperative UI creeps in: 3 named owners", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L119-L133", first: 119, mark: [119, 130, 133],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-code-improvement`: extracts one evidenced duplicated dashboard UI construct into a tested reusable component and opens one focused draft pull request.",
          "- `self-care-dashboard-performance`: rotates through trace-backed CFO, CTO, and CSO Lighthouse bottlenecks and opens one focused draft pull request.",
          "- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.",
          "- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.",
          "- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.",
          "- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.",
          "- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.",
          "- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.",
          "- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.",
          "- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.",
          "- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.",
          "- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.",
          "- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.",
          "- `self-care-primer-brand-checker`: audits the dashboard against retrieved Primer brand guidance and opens one focused draft pull request when an evidenced presentational fix is available.",
          "- `self-care-reactive-ui-expert`: maintains the reactive UI skill, migrates JavaScript-produced view sources to request-scoped dashboard queries, reviews recent dashboard JavaScript changes, and replaces evidenced imperative DOM updates with owned reactive elements, data binding, and effects.",
        ] } },
      { k: "Logging goes dark", sym: "dashboard JS and Go server lack safe logs", icon: "comment", rows: [121, 134], evidence: { kind: "markdown", title: "Logging goes dark: 2 named owners", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L121-L134", first: 121, mark: [121, 134],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.",
          "- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.",
          "- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.",
          "- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.",
          "- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.",
          "- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.",
          "- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.",
          "- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.",
          "- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.",
          "- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.",
          "- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.",
          "- `self-care-primer-brand-checker`: audits the dashboard against retrieved Primer brand guidance and opens one focused draft pull request when an evidenced presentational fix is available.",
          "- `self-care-reactive-ui-expert`: maintains the reactive UI skill, migrates JavaScript-produced view sources to request-scoped dashboard queries, reviews recent dashboard JavaScript changes, and replaces evidenced imperative DOM updates with owned reactive elements, data binding, and effects.",
          "- `self-care-server-go-logging`: refactors one Go server subsystem with privacy-preserving internal logging and focused unit tests that use real code without mocks, then opens one focused draft pull request.",
        ] } },
      { k: "Boundaries and SOC 2 slip", sym: "adapters leak past contracts; controls drift", icon: "shieldCheck", rows: [117, 135], evidence: { kind: "markdown", title: "Boundaries and SOC 2 slip: 2 named owners", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L117-L135", first: 117, mark: [117, 135],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-calesi-design-principles`: checks domain-owned contracts, adapter isolation, faithful local implementations, multi-adapter conformance and governed extension delivery, then proposes one tested bounded Go fix. Dispatch only if the precomputed worker policy explicitly enables it.",
          "- `self-care-cli-consistency`: inventories every CLI command and continuously removes one evidenced duplication or ownership violation per draft PR across the Actions runtime, native operator CLI, server starter, and microservices, without legacy support.",
          "- `self-care-code-improvement`: extracts one evidenced duplicated dashboard UI construct into a tested reusable component and opens one focused draft pull request.",
          "- `self-care-dashboard-performance`: rotates through trace-backed CFO, CTO, and CSO Lighthouse bottlenecks and opens one focused draft pull request.",
          "- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.",
          "- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.",
          "- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.",
          "- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.",
          "- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.",
          "- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.",
          "- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.",
          "- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.",
          "- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.",
          "- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.",
          "- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.",
          "- `self-care-primer-brand-checker`: audits the dashboard against retrieved Primer brand guidance and opens one focused draft pull request when an evidenced presentational fix is available.",
          "- `self-care-reactive-ui-expert`: maintains the reactive UI skill, migrates JavaScript-produced view sources to request-scoped dashboard queries, reviews recent dashboard JavaScript changes, and replaces evidenced imperative DOM updates with owned reactive elements, data binding, and effects.",
          "- `self-care-server-go-logging`: refactors one Go server subsystem with privacy-preserving internal logging and focused unit tests that use real code without mocks, then opens one focused draft pull request.",
          "- `self-care-server-soc2`: reassesses bounded Go server SOC 2 readiness daily when no PR from this worker remains open, publishes evidence, and proposes at most three compatible verified code fixes in one focused draft PR.",
        ] } },
      { k: "CLI commands duplicate", sym: "runtime, operator CLI, server, services", icon: "tasklist", rows: [118], evidence: { kind: "markdown", title: "CLI commands duplicate: 1 named owner", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L118", first: 118, mark: [118],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-cli-consistency`: inventories every CLI command and continuously removes one evidenced duplication or ownership violation per draft PR across the Actions runtime, native operator CLI, server starter, and microservices, without legacy support.",
        ] } },
    ];
    const TOTAL = DRIFTS.reduce((n, d) => n + d.rows.length, 0);
    if (TOTAL !== 22 || LINES.length !== 22) throw new Error("self-care-pain-points: expected 22 workers");

    const CX = 290, CY = 280, R = 205, RX = 640, RW = 1060, RH = 66, DX = 1330;
    const ang = i => -Math.PI / 2 + (i * 2 * Math.PI) / DRIFTS.length;
    const tiles = [], rows = [];
    const board = aw.svg({ cls: "scp-board", viewBox: "0 0 1700 560",
      label: `Seven kinds of drift around the gh-cao repository, each with named SelfCare workers: ${DRIFTS.map(d => `${d.k}, ${d.rows.length}`).join("; ")}` },
      s("circle", { class: "ring", cx: CX, cy: CY, r: R }),
      s("circle", { class: "core", cx: CX, cy: CY, r: 92 }),
      aw.icon("repo", CX, CY - 34, 34, "#d2a8ff"),
      s("text", { class: "t-c", x: CX, y: CY + 14, "text-anchor": "middle" }, "gh-cao"),
      s("text", { class: "t-m", x: CX, y: CY + 44, "text-anchor": "middle" }, "one live repo"),
      s("text", { class: "t-k", x: RX, y: -12 }, "drift · what goes wrong"),
      s("text", { class: "t-k", x: DX, y: -12 }, "named owners"));
    DRIFTS.forEach((d, i) => {
      const x = CX + R * Math.cos(ang(i)), y = CY + R * Math.sin(ang(i));
      const g = s("g", { class: `tile${i === 0 ? " peak" : ""}` },
        aw.box({ cls: "on", x, y, icon: d.icon, evidence: d.evidence }),
        s("text", { class: "t-n tile-n", x: x + (Math.cos(ang(i)) >= -0.01 ? 44 : -44), y: y + 8, "text-anchor": Math.cos(ang(i)) >= -0.01 ? "start" : "end" }, String(d.rows.length)));
      board.append(g); tiles.push({ g, a: ang(i) });
      const y0 = 8 + i * 79;
      const dots = d.rows.map((_, j) => s("circle", { class: "wd", cx: DX + 12 + j * 27, cy: y0 + RH / 2, r: 10, style: `transition-delay: ${(i * 3 + j) * 18}ms` }));
      const r = s("g", { class: `row${i === 0 ? " peak" : ""}` },
        s("rect", { class: "bg", x: RX, y: y0, width: RW, height: RH, rx: 10 }),
        aw.icon(d.icon, RX + 36, y0 + RH / 2, 28, "#d2a8ff"),
        s("text", { class: "t-b", x: RX + 70, y: y0 + 29 }, d.k),
        s("text", { class: "t-m", x: RX + 70, y: y0 + 54 }, d.sym),
        ...dots,
        s("text", { class: "t-n cnt", x: DX + 12 + d.rows.length * 27 + 4, y: y0 + RH / 2 + 8 }, String(d.rows.length)));
      board.append(r); rows.push(r);
    });
    board.append(s("g", { class: "peak-mark" },
      s("text", { x: DX + 12 + 8 * 27 + 50, y: 8 + RH / 2 + 9 }, "of 22")));
    const rover = s("circle", { class: "rover", r: 9 });
    board.append(rover);

    const owners = h("p", { class: "owners" });
    const msg = h("p", { class: "msg" });
    const MSG = {
      2: "Eight of the 22 owners guard documentation; CLI duplication has exactly one.",
      3: "19 of 22 owners are told to open one focused draft PR, issue or fix at a time — never a batch.",
    };
    const el = h("section", { class: "slide scp", "data-beat": "0" },
      h("header", {},
        kicker("Self-care · why a campaign · prompt worker list"),
        h("h2", {}, "Seven kinds of drift, each with a named owner — ", h("em", {}, "eight of 22 guard the docs"))),
      board,
      h("div", { class: "strip" }, owners, msg),
      h("p", { class: "ck-measured" }, `SOURCE · self-care.md L115–136 @ ${SHA.slice(0, 7)} · seven-way grouping is this deck's reading · intent, not measured prevalence`));

    const LAST = 3;
    let beat = 0, still = false, active = -1;
    const setActive = i => {
      if (i === active) return;
      active = i;
      rows.forEach((r, j) => r.classList.toggle("on", j === i));
      tiles.forEach((t, j) => t.g.classList.toggle("on", j === i));
      const d = DRIFTS[i];
      owners.replaceChildren(h("b", {}, `${d.k}: `), d.rows.map(n => name(LINES[n - FIRST])).join(" · "));
    };
    const park = a => { rover.setAttribute("cx", CX + (R - 54) * Math.cos(a)); rover.setAttribute("cy", CY + (R - 54) * Math.sin(a)); };
    const show = () => {
      el.dataset.beat = String(beat);
      msg.textContent = MSG[beat] || "";
      if (beat === 2 || still || window.CracktroDeck.reducedMotion()) { setActive(0); park(tiles[0].a); }
    };
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); show(); };
    setActive(0); park(tiles[0].a);
    return {
      group: "selfcare",
      notes: "What: The ring is one round of the repository: seven kinds of drift sit around gh-cao, and the list on the right names the SelfCare workers that own each one. Click any ring tile to see the marked worker lines from the prompt.\n" +
        "Why: A busy repository decays in several directions at once — docs lag code, pages slow down, UI turns imperative — and nobody owns all of it. The prompt gives each of 22 workers exactly one job; documentation alone gets eight owners, CLI duplication one. The seven-way grouping is ours, and this is intent, not measured prevalence.\n" +
        "When: Use this map when you add a worker: name the drift it owns, then check it is not already covered.",
      el,
      enter: dir => { still = false; go(dir < 0 ? LAST : 0); },
      leave: () => { still = false; },
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => { still = true; go(LAST); },
      tick: time => {
        if (still || beat === 2 || window.CracktroDeck.reducedMotion()) return;
        const turn = (time / 14000) % 1;
        const a = -Math.PI / 2 + turn * 2 * Math.PI;
        park(a);
        setActive(Math.round(turn * DRIFTS.length) % DRIFTS.length);
      },
    };
  },
});
