// SelfCare pain points (selfcare band, build): ranked unit chart (overview) + docs owners (detail).
// Source-backed, not measured: the worker list in .github/workflows/self-care.md L115-136 at e1f901e; the
// seven-way grouping is this deck's reading of each worker's one-line job. Counts are of named workers, not runs.
window.CracktroDeck.slide({
  id: "self-care-pain-points",
  css: `
    .scp { --ac: #d2a8ff; color: #f0f6fc; }
    .scp header { position: absolute; top: 72px; left: 110px; right: 110px; }
    .scp h2 { margin: 14px 0 0; max-width: 1600px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .scp h2 em { font-style: normal; color: #d2a8ff; }
    .scp .scp-board { position: absolute; left: 110px; top: 300px; width: 1700px; height: 560px; overflow: visible; }
    .scp text { fill: #c9d1d9; font: 500 20px var(--sans); }
    .scp .scp-k { fill: #8b949e; font: 600 16px var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .scp .scp-l { fill: #f0f6fc; font: 700 26px var(--sans); }
    .scp .scp-n { fill: #f0f6fc; font: 750 28px var(--mono); }
    .scp .scp-row { transition: opacity .4s; }
    .scp .scp-row .fm-out { --c: #a371f7; }
    .scp .scp-slot { fill: none; stroke: #30363d; stroke-width: 1.5; stroke-dasharray: 3 4; }
    .scp .scp-u { fill: #a371f7; opacity: 0; transform-box: fill-box; transform-origin: center; transform: scale(.2);
      transition: opacity .35s, transform .35s cubic-bezier(.2,.7,.2,1); }
    .scp .scp-n { opacity: 0; transition: opacity .4s; }
    .scp:not([data-beat="0"]) .scp-u { opacity: 1; transform: none; }
    .scp:not([data-beat="0"]) .scp-n { opacity: 1; }
    .scp .scp-row.peak .scp-u { fill: #d2a8ff; }
    .scp .scp-row.low .scp-u { stroke: #eddeff; stroke-width: 0; transition: opacity .35s, transform .35s, stroke-width .35s; }
    .scp[data-beat="3"] .scp-row.low .scp-u { stroke-width: 4; }
    .scp[data-beat="2"] .scp-row:not(.peak) { opacity: .3; }
    .scp .scp-hero, .scp .scp-link { opacity: 0; transition: opacity .5s; }
    .scp:is([data-beat="2"], [data-beat="3"]) :is(.scp-hero, .scp-link) { opacity: 1; }
    .scp .scp-link { fill: none; stroke: #d2a8ff; stroke-width: 2.5; }
    .scp .scp-hero .scp-k { fill: #d2a8ff; }
    .scp .scp-chip rect { fill: #a371f71f; stroke: #a371f7; stroke-width: 1.5; }
    .scp .scp-chip .scp-w { fill: #f0f6fc; font: 700 22px var(--mono); }
    .scp .scp-chip .scp-h { fill: #9198a1; font: 500 18px var(--sans); }
    .scp .scp-chip { opacity: 0; transform: translateX(-12px); transition: opacity .35s, transform .35s; }
    .scp:is([data-beat="2"], [data-beat="3"]) .scp-chip { opacity: 1; transform: none; }
    .scp .scp-msg { position: absolute; left: 110px; right: 110px; top: 894px; margin: 0; font: 650 30px/1.2 var(--sans); color: #eddeff; opacity: 0; transition: opacity .4s; }
    .scp[data-beat="3"] .scp-msg { opacity: 1; }
    .scp .scp-msg b { color: #d2a8ff; }
    .scp .ck-measured { position: absolute; left: 110px; top: 988px; color: #9198a1; }
    body.light .scp .fm-out rect { fill: #ffffff; }
    body.light .scp .fm-out :is(path, use, svg) { fill: #6639ba; }
    body.light .scp text { fill: #424a53; }
    body.light .scp :is(.scp-l, .scp-n) { fill: #1f2328; }
    body.light .scp .scp-k { fill: #59636e; }
    body.light .scp .scp-slot { stroke: #d1d9e0; }
    body.light .scp .scp-u { fill: #8250df; }
    body.light .scp .scp-row.peak .scp-u { fill: #6639ba; }
    body.light .scp .scp-row.low .scp-u { stroke: #3e1f79; }
    body.light .scp .scp-link { stroke: #8250df; }
    body.light .scp .scp-hero .scp-k { fill: #6639ba; }
    body.light .scp .scp-chip rect { fill: #8250df14; stroke: #8250df; }
    body.light .scp .scp-chip .scp-w { fill: #1f2328; }
    body.light .scp .scp-chip .scp-h { fill: #59636e; }
    body.light .scp .scp-msg { color: #1f2328; }
    body.light .scp .scp-msg b, body.light .scp h2 em { color: #6639ba; }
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
      { k: "Docs and specs fall behind", icon: "file", rows: [125, 136, 127, 122, 129, 128, 116, 126], evidence: { kind: "markdown", title: "Docs and specs fall behind: 8 named owners", file: ".github/workflows/self-care.md",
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
      { k: "Accessibility and UX regress", icon: "globe", rows: [115, 132, 123], evidence: { kind: "markdown", title: "Accessibility and UX regress: 3 named owners", file: ".github/workflows/self-care.md",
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
      { k: "Pages and builds slow down", icon: "stopwatch", rows: [120, 124, 131], evidence: { kind: "markdown", title: "Pages and builds slow down: 3 named owners", file: ".github/workflows/self-care.md",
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
      { k: "Imperative UI creeps in", icon: "package", rows: [119, 130, 133], evidence: { kind: "markdown", title: "Imperative UI creeps in: 3 named owners", file: ".github/workflows/self-care.md",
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
      { k: "Logging goes dark", icon: "comment", rows: [121, 134], evidence: { kind: "markdown", title: "Logging goes dark: 2 named owners", file: ".github/workflows/self-care.md",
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
      { k: "Boundaries and SOC 2 slip", icon: "shieldCheck", rows: [117, 135], evidence: { kind: "markdown", title: "Boundaries and SOC 2 slip: 2 named owners", file: ".github/workflows/self-care.md",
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
      { k: "CLI commands duplicate", icon: "tasklist", rows: [118], evidence: { kind: "markdown", title: "CLI commands duplicate: 1 named owner", file: ".github/workflows/self-care.md",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care.md?plain=1#L118", first: 118, mark: [118],
        note: "The marked workers are the ones this slide groups under this drift; the grouping is the deck’s reading of their one-line jobs, not measured prevalence.",
        lines: [
          "- `self-care-cli-consistency`: inventories every CLI command and continuously removes one evidenced duplication or ownership violation per draft PR across the Actions runtime, native operator CLI, server starter, and microservices, without legacy support.",
        ] } },
    ];
    const TOTAL = DRIFTS.reduce((n, d) => n + d.rows.length, 0);
    if (TOTAL !== 22 || LINES.length !== 22) throw new Error("self-care-pain-points: expected 22 workers");

    // What each docs owner keeps current, paraphrased from its job line above.
    const HINT = { "docs-maintainer": "docs vs merged PRs", "specs-maintainer": "normative specs", glossary: "terms vs merged code",
      "dashboard-data-schema": "data-model spec", "database-architecture": "architecture guide",
      "data-acquisition-audit": "acquisition audit", "agent-discoverability": "/cao/ agent routes",
      "documentation-discoverability": "llms.txt routing" };
    const PITCH = 78, RH = 64, UX = 520, US = 40, UG = 8, HX = 1030, CH = 52, CP = 60;
    const board = aw.svg({ cls: "scp-board", viewBox: "0 0 1700 560",
      label: `Unit chart, one square per SelfCare worker, ranked by drift: ${DRIFTS.map(d => `${d.k}, ${d.rows.length}`).join("; ")}. Detail: the eight documentation owners.` },
      s("text", { class: "scp-k", x: 0, y: -14 }, "drift · what goes wrong"),
      s("text", { class: "scp-k", x: UX, y: -14 }, "named owners · one square per worker"));
    DRIFTS.forEach((d, i) => {
      const y0 = i * PITCH, cy = y0 + RH / 2;
      const slots = d.rows.map((_, j) => s("rect", { class: "scp-slot", x: UX + j * (US + UG), y: cy - US / 2, width: US, height: US, rx: 6 }));
      const units = d.rows.map((_, j) => s("rect", { class: "scp-u", x: UX + j * (US + UG), y: cy - US / 2, width: US, height: US, rx: 6, style: `transition-delay: ${(i * 3 + j) * 28}ms` }));
      board.append(s("g", { class: `scp-row${i === 0 ? " peak" : i === DRIFTS.length - 1 ? " low" : ""}` },
        aw.box({ cls: "on", x: 28, y: cy, icon: d.icon, evidence: d.evidence }),
        s("text", { class: "scp-l", x: 76, y: cy + 9 }, d.k),
        ...slots, ...units,
        s("text", { class: "scp-n", x: UX + d.rows.length * (US + UG) + 8, y: cy + 10 }, String(d.rows.length))));
    });
    const docs = DRIFTS[0], hy = 34;
    const rowEnd = UX + docs.rows.length * (US + UG) + 52;
    board.append(s("path", { class: "scp-link", d: `M${rowEnd} ${RH / 2} H${HX - 40} V${hy + CH / 2} H${HX - 8}` }));
    board.append(s("g", { class: "scp-hero" },
      s("text", { class: "scp-k", x: HX, y: -14 }, `the peak · ${docs.rows.length} of ${TOTAL} keep docs current`),
      ...docs.rows.map((n, j) => {
        const w = name(LINES[n - FIRST]), y = hy + j * CP;
        return s("g", { class: "scp-chip", style: `transition-delay: ${120 + j * 60}ms` },
          s("rect", { x: HX, y, width: 670, height: CH, rx: 10 }),
          s("text", { class: "scp-w", x: HX + 20, y: y + 34 }, w),
          s("text", { class: "scp-h", x: HX + 650, y: y + 33, "text-anchor": "end" }, HINT[w]));
      })));

    const el = h("section", { class: "slide scp", "data-beat": "0" },
      h("header", {},
        kicker("Self-care · why a campaign · prompt worker list"),
        h("h2", {}, h("em", {}, "Eight of 22 workers guard the docs"), " — no other drift has more than three")),
      board,
      h("p", { class: "scp-msg" }, "Every drift has a named owner — ", h("b", {}, "CLI duplication has exactly one.")),
      h("p", { class: "ck-measured" }, `SOURCE · self-care.md L115–136 @ ${SHA.slice(0, 7)} · seven-way grouping is this deck's reading · intent, not measured prevalence`));

    const LAST = 3;
    let beat = 0;
    const go = n => { beat = Math.max(0, Math.min(LAST, n)); el.dataset.beat = String(beat); };
    return {
      group: "selfcare",
      notes: "What: Each row is one kind of drift the SelfCare prompt assigns an owner to; each square is one of its 22 workers. The docs row is the peak, and the panel names its eight owners and what each keeps current. Click a row icon to see the marked worker lines from the prompt.\n" +
        "Why: A busy repository decays in several directions at once, and documentation decays fastest because every merged change can make it wrong. That is why eight workers watch docs, specs, the glossary and discoverability while no other drift has more than three, and CLI duplication has one. The seven-way grouping is ours; this is intent, not measured prevalence.\n" +
        "When: Use this map when you add a worker: name the drift it owns, then check whether that row already has enough owners.",
      el,
      enter: dir => go(dir < 0 ? LAST : 0),
      onNext: () => { if (beat >= LAST) return false; go(beat + 1); return true; },
      onPrev: () => { if (beat <= 0) return false; go(beat - 1); return true; },
      steps: () => [beat, LAST],
      still: () => go(LAST),
    };
  },
});
