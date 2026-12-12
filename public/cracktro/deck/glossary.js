// glossary (docs band, build): Clickable explorer. The two-source rule from self-care-glossary.md L141 sits on top;
// below, the 13 merged glossary PRs as rows of term buttons (26 terms). Pick a term to see its definition at the
// pinned SHA and the two sources its PR cited. Footer: the closed attempts and what is not measured.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:07Z); refresh plan in ../refresh/glossary.md.
window.CracktroDeck.slide({
  id: "glossary",
  css: `
    .gls { color: #f0f6fc; }
    .gls header { position: absolute; top: 64px; left: 110px; right: 110px; }
    .gls h2 { margin: 12px 0 14px; max-width: 1640px; font: 750 60px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; }
    .gls .ck-kicker { color: #79c0ff; }
    .gls-panel { position: absolute; border: 1.5px solid #30363d; border-radius: 14px; background: #0d1117e6; }
    .gls-panel .gls-pt { position: absolute; left: 20px; right: 20px; top: 12px; display: flex; align-items: center; gap: 12px;
      color: #8b949e; font: 600 17px/1.3 var(--mono); letter-spacing: .06em; }
    .gls-panel .gls-pt b { color: #cae8ff; font-weight: 650; }
    .gls-panel .gls-pt > :last-child:not(span) { margin-left: auto; }
    .gls-rule { left: 110px; right: 110px; top: 300px; height: 84px; border-color: #79c0ff; }
    .gls-rule .gls-pt { top: 50%; transform: translateY(-50%); gap: 16px; color: #c9d1d9; font: 500 21px/1.3 var(--sans); letter-spacing: 0; }
    .gls-rule .gls-tag { color: #79c0ff; font: 700 17px/1 var(--mono); letter-spacing: .08em; }
    .gls-rule .gls-slot { padding: 5px 12px; border: 1.5px solid #79c0ff; border-radius: 8px; color: #f0f6fc; font-weight: 650; }
    .gls-rule .gls-or { color: #8b949e; font: 600 17px/1 var(--mono); }
    .gls-rule .gls-no { color: #e3b341; }
    .gls-list { left: 110px; top: 404px; width: 1060px; height: 548px; }
    .gls-rows { position: absolute; left: 20px; right: 16px; top: 52px; display: flex; flex-direction: column; gap: 7px; }
    .gls-row { display: flex; align-items: center; gap: 8px; min-height: 30px; transition: opacity .4s; }
    .gls-when { flex: 0 0 170px; color: #8b949e; font: 500 15px/1 var(--mono); white-space: nowrap; }
    .gls-when b { color: #c9d1d9; font-weight: 600; }
    .gls-chip { padding: 4px 12px; border: 1.5px solid #30363d; border-radius: 999px; background: #161b22; color: #c9d1d9;
      font: 600 16px/1.25 var(--sans); white-space: nowrap; cursor: pointer;
      opacity: 0; transform: translateY(8px); transition: opacity .35s, transform .35s, background .2s, border-color .2s; }
    .gls-chip:hover, .gls-chip:focus-visible { border-color: #79c0ff; outline: none; }
    .gls-chip:focus-visible { box-shadow: 0 0 0 3px #79c0ff66; }
    .gls-chip[aria-pressed="true"] { background: #1f6feb40; border-color: #79c0ff; color: #f0f6fc; box-shadow: inset 0 -3px #79c0ff; }
    .gls-chip[aria-pressed="true"]::before { content: "▸ "; color: #79c0ff; }
    .gls-rev { color: #8b949e; font: italic 500 15px/1.2 var(--sans); opacity: 0; transition: opacity .35s; }
    .gls:not([data-step="0"]) .gls-chip, .gls:not([data-step="0"]) .gls-rev { opacity: 1; transform: none; }
    .gls[data-step="0"] .gls-chip { visibility: hidden; }
    .gls-row.gls-hot .gls-when b { color: #79c0ff; }
    .gls-row.gls-hot { box-shadow: inset 4px 0 #79c0ff; padding-left: 8px; margin-left: -8px; }
    .gls-card { left: 1200px; top: 404px; width: 610px; height: 548px; transition: border-color .4s; }
    .gls-card.gls-on { border-color: #79c0ff; }
    .gls-body { position: absolute; left: 24px; right: 24px; top: 54px; bottom: 18px; display: flex; flex-direction: column; gap: 12px; }
    .gls-term { margin: 0; color: #f0f6fc; font: 750 34px/1.1 var(--display, var(--sans)); letter-spacing: -.02em; }
    .gls-def { margin: 0; color: #c9d1d9; font: 450 18px/1.38 var(--sans); max-height: 150px; overflow: hidden; }
    .gls-def code { font: 500 15px/1 var(--mono); color: #a5d6ff; }
    .gls-src { display: grid; grid-template-columns: 1fr; gap: 8px; }
    .gls-src div { padding: 8px 12px; border: 1.5px dashed #484f58; border-radius: 8px; color: #8b949e; font: 500 15px/1.3 var(--mono); }
    .gls-src div b { display: block; margin-bottom: 2px; color: #8b949e; font: 650 13px/1.2 var(--mono); letter-spacing: .1em; text-transform: uppercase; }
    .gls-card.gls-on .gls-src div { border-style: solid; border-color: #79c0ff; color: #f0f6fc; }
    .gls-card.gls-on .gls-src div b { color: #79c0ff; }
    .gls-src div b span { margin-right: 6px; }
    .gls-meta { margin-top: auto; display: flex; align-items: center; gap: 12px; color: #8b949e; font: 500 15px/1.3 var(--mono); }
    .gls-meta > :last-child:not(span) { margin-left: auto; }
    .gls-tries { color: #e3b341; font: 600 16px/1.35 var(--sans); }
    .gls-foot { position: absolute; left: 110px; right: 110px; top: 972px; display: flex; align-items: flex-start; gap: 14px;
      color: #8b949e; font: 500 18px/1.35 var(--mono); opacity: 0; visibility: hidden; transition: opacity .5s; }
    .gls-foot b { color: #c9d1d9; }
    .gls[data-step="3"] .gls-foot { opacity: 1; visibility: visible; }
    @media (prefers-reduced-motion: reduce) {
      .gls-chip, .gls-rev, .gls-row, .gls-card, .gls-foot { transition: none; } }
    body.light .gls-panel { background: #ffffffee; border-color: #d0d7de; }
    body.light .gls-rule, body.light .gls-card.gls-on { border-color: #0969da; }
    body.light .gls-panel .gls-pt b, body.light .gls-rule .gls-tag, body.light .gls-row.gls-hot .gls-when b { color: #0969da; }
    body.light .gls-rule .gls-pt, body.light .gls-def, body.light .gls-when b, body.light .gls-foot b { color: #24292f; }
    body.light .gls-rule .gls-slot { border-color: #0969da; color: #0a3069; }
    body.light .gls-rule .gls-no, body.light .gls-tries { color: #9a6700; }
    body.light .gls-chip { background: #f6f8fa; border-color: #d0d7de; color: #24292f; }
    body.light .gls-chip:hover, body.light .gls-chip:focus-visible { border-color: #0969da; }
    body.light .gls-chip[aria-pressed="true"] { background: #ddf4ff; border-color: #0969da; color: #0a3069; box-shadow: inset 0 -3px #0969da; }
    body.light .gls-chip[aria-pressed="true"]::before { color: #0969da; }
    body.light .gls-row.gls-hot { box-shadow: inset 4px 0 #0969da; }
    body.light .gls-term { color: #1f2328; }
    body.light .gls-def code { color: #0550ae; }
    body.light .gls-card.gls-on .gls-src div { border-color: #0969da; color: #1f2328; }
    body.light .gls-card.gls-on .gls-src div b { color: #0969da; }
  `,
  build: ({ h, kicker, measured, evidenceButton, evidenceOf }) => {
    const SHA = "e1f901e0d787aeea6f51c3172fcecb0ce17ee848";
    const BLOB = path => `https://github.com/githubnext/gh-cao/blob/${SHA}/${path}?plain=1`;
    const WF = ".github/workflows/self-care-glossary.md", DOC = "docs/glossary.md";
    // The 13 merged PRs labelled self-care:glossary (created 2026-11-11..2026-12-11): opened, merged, lines added.
    // Each term: name, PR that added it, heading line and definition line in docs/glossary.md at SHA, and the
    // normative source + implementation use that PR's body cited (all paths exist at SHA).
    const PRS = [{"n":20613,"opened":"2026-11-11T19:38:36Z","merged":"2026-11-12T11:06:20Z","add":8},{"n":20835,"opened":"2026-11-13T20:27:13Z","merged":"2026-11-13T20:39:01Z","add":4},{"n":20996,"opened":"2026-11-15T17:25:25Z","merged":"2026-11-15T20:08:44Z","add":8},{"n":21081,"opened":"2026-11-16T16:29:37Z","merged":"2026-11-17T00:57:35Z","add":20},{"n":21159,"opened":"2026-11-17T16:48:29Z","merged":"2026-11-18T06:52:57Z","add":12},{"n":21351,"opened":"2026-11-21T08:00:24Z","merged":"2026-11-21T21:32:18Z","add":4},{"n":21394,"opened":"2026-11-22T08:27:00Z","merged":"2026-11-24T19:30:17Z","add":1},{"n":21519,"opened":"2026-11-25T09:01:43Z","merged":"2026-11-25T13:35:43Z","add":8},{"n":21567,"opened":"2026-11-26T09:28:16Z","merged":"2026-11-26T21:21:01Z","add":4},{"n":22184,"opened":"2026-12-03T11:30:27Z","merged":"2026-12-03T23:30:08Z","add":8},{"n":22335,"opened":"2026-12-09T00:47:13Z","merged":"2026-12-09T01:59:01Z","add":12},{"n":22394,"opened":"2026-12-10T00:47:13Z","merged":"2026-12-10T02:02:29Z","add":8},{"n":22444,"opened":"2026-12-11T01:16:44Z","merged":"2026-12-11T01:32:20Z","add":8}];
    const TERMS = [
      {"t":"CAO Framework Health","pr":20613,"line":97,"def":"The repository-local agentic workflow of the catalog source that runs daily and on manual dispatch to publish one `[cao-framework-health]` report issue per run attempt, with no workflow-level daily run cap. A report leads with the private-preview acceptance contract, then covers core-component claims, behavioral test evidence, CI trends, and bounded Git churn; a pre-publication step rejects a missing or out-of-range `Core claims reviewed: N/16` declaration. It is monitoring evidence, not a launch gate or a readiness score. See [Operations](operations.md#daily-cao-framework-health).","norm":"docs/operations.md","impl":"workflows/cao-framework-health.md"},
      {"t":"Private-preview acceptance contract","pr":20613,"line":261,"def":"The proposed, reviewable commitment in `.github/cao/private-preview.json` that bounds a monitoring-first private evaluation: profile, candidate release and SHA, decision and support owners, and the operator journeys with their evidence. Null fields are unresolved decisions, not defaults, and the contract does not select a release, admit participants, change CAO policy, or enable execution. See [Private-preview acceptance](private-preview.md).","norm":"docs/private-preview.md","impl":".github/cao/private-preview.json"},
      {"t":"Run bundle","pr":20835,"line":293,"def":"An explicitly selected `run-bundles` publication of 1-16 uniquely identified Runs, carried in a fixed `run-bundles.json` sidecar. After an initial authoritative snapshot, a bundle updates only accepted Runs, their source-owned children, and supplied structural parents; it never replaces the full canonical snapshot. Each Run-owned collection declares `complete`, `partial`, or `unavailable` coverage, and attempt, observation, and shared-parent fences reject stale or conflicting evidence. Final reconciliation remains a full verified snapshot. See [Dashboard data](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md) §5.2 and [CAO CLI](cao-cli.md).","norm":"specs/dashboard-data.md §5.2","impl":"postgresx/run_bundles.go"},
      {"t":"Artifact backlog","pr":20996,"line":57,"def":"The persisted, per-repository queue of discovered agentic runs whose artifacts have not yet been collected, kept newest first, capped at 5,000 runs, and pruned to the collection window. Each collection pass requests artifacts for up to `--count` backlog runs, so runs deferred by the two-minute or quota ceiling still have their safe outputs, including issue references, ingested after the history cursor has moved on. See the [Architecture](https://github.com/githubnext/gh-cao/blob/main/ARCHITECTURE.md) local dashboard collection notes.","norm":"ARCHITECTURE.md","impl":"cli/dashboard_artifact_backlog.go"},
      {"t":"Local disable","pr":20996,"line":209,"def":"An explicit, locally approved maintenance action in `gh cao dashboard` that disables a repository's or one exact workflow's future agentic runs. Unlike update and upgrade, it publishes no pull request. It first cancels in-progress gh-aw runs, reads the Markdown inventory and cancellation scope from a private checkout of the approved repository, and requires fresh dashboard confirmation before direct queue execution. Hosted disable is unsupported, and campaign disable remains a policy deactivation that does not cancel active runs. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md) and [ADR 20949](https://github.com/githubnext/gh-cao/blob/main/adr/20949-local-disable-without-publication.md).","norm":"specs/dashboard-data.md","impl":"cli/dashboard_actions.go"},
      {"t":"Adoption","pr":21081,"line":37,"def":"The stage at which a delivered safe output satisfies its versioned human-decision rule. Where GitHub exposes no authoritative human-decision channel for an output type, successful delivery is the frozen fallback adoption event. Adoption is distinct from delivery and from attributed contribution. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).","norm":"specs/value.md §2.2","impl":"mining/safe_output_adoption.go"},
      {"t":"Attributed contribution","pr":21081,"line":65,"def":"The diagnostic that evaluates a frozen operational-value function around an adoption event, and credits it only when the adopted effect survives the complete post-adoption measurement window. It remains a diagnostic beside the actor-independent primary repository measure. Attribution supports an operational claim, not exclusive causation, and zero and negative measured effects are retained. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).","norm":"specs/value.md §2.2","impl":"mining/safe_output_adoption.go"},
      {"t":"Delivery","pr":21081,"line":157,"def":"A safe-output operation that completed successfully and created or applied its declared effect. A recorded request, staged preview, deferred output, delegated placeholder, skipped action, or failed handler is not delivery. Delivery is the first of three lifecycle stages, followed by adoption and attributed contribution. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).","norm":"specs/value.md §2.2","impl":"mining/output_lifecycle.go"},
      {"t":"Output lifecycle","pr":21081,"line":257,"def":"The canonical record of one successful safe output, owned by its producing repository, workflow, and run. It retains delivery, adoption, reversal, and observed survival state for every safe output, whether or not the workflow defines Operational Value, and is retained independently of run-detail expiry. It does not calculate impact, contribution, or Value. See [Safe-output lifecycle](dashboard-data-model.md#safe-output-lifecycle).","norm":"specs/dashboard-data.md §11.3","impl":"mining/output_lifecycle.go"},
      {"t":"Survival gate","pr":21081,"line":329,"def":"The check an adopted effect must pass over the half-open post-adoption window `(acceptedAt, windowEnd]`. A human reversal, unknown-actor reversal, resource deletion, content removal, reopened decision, parent rejection, downstream failure, or loss of complete observation coverage prevents positive attributed Value. A reversal after the window is recorded as a post-window reversal and never rewrites a finalized result. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).","norm":"specs/value.md §2.2","impl":"mining/output_lifecycle.go"},
      {"t":"Item source","pr":21159,"line":197,"def":"A closed, reviewed `archive-*` source in a session-query that flattens one collection of the last agent-phase trajectory event of each complete active trace, such as `archive-objectives`, `archive-actions`, or `archive-tool-calls`. Item sources are approved evidence projections, not raw payload access: they never expose `PayloadJSON`, forbid `first` and real-valued `sum`, and must be accepted against real Kusto before a backend advertises them. See the [session archive specification](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive.md).","norm":"specs/session-archive.md","impl":"sessionarchive/analytical.go"},
      {"t":"Reviewed grader definition","pr":21159,"line":285,"def":"A checked-in, declarative `session-query` under `server/internal/sessionarchive/testdata/graders/` that recomputes one upstream `github/gh-aw` built-in grader over the private session archive. It is accepted only after replay on local DuckDB and real Kusto, must fit the maximum GitHub repository shape, and its results are compared within any declared tolerance rather than inferred. Graders that depend on unavailable or unexpressible state remain unsupported, and recomputed results do not replace the original grader observations. See the [session archive specification](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive.md) and the [grader query feasibility tracker](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive-grader-queries.md).","norm":"server/SESSION-ARCHIVE.md","impl":"sessionarchive/grader_replay_test.go"},
      {"t":"Session query","pr":21159,"line":317,"def":"The explicitly named `session-query` analytical operation over the private session archive, accepting only `language-version: \"0.2.0\"` and one closed Dashboard Language `query` over `archive-events` or an approved item source. It is not the generic `query`, accepts no SQL, scripts, cross-trace joins, or `PayloadJSON`, and must fail rather than clamp or emulate an unsupported operator. Local DuckDB and hosted ADX run it under the same bounded budgets. See the [session archive specification](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive.md).","norm":"specs/session-archive.md","impl":"server/session_archive.go"},
      {"t":"Commit identity override","pr":21351,"line":121,"def":"The optional root `git` object in a CAO policy document (`cao.json`) that sets the author and committer `name` and `email` for local `gh cao dashboard` maintenance commits. When present, it takes precedence over `GIT_AUTHOR_*` and `GIT_COMMITTER_*` environment variables and Git `user.name` and `user.email` configuration. It is non-secret execution metadata: it configures no authentication, grants no repository access, and changes no rollout policy or workflow authority. See CAO-CFG-008 in the [Control Architecture Specification](https://github.com/githubnext/gh-cao/blob/main/specs/control-architecture.md).","norm":"specs/control-architecture.md §5.2","impl":"cli/dashboard_git.go"},
      {"t":"Acquisition profile","pr":21519,"line":17,"def":"One of the two mutually exclusive ways a deployment acquires operational evidence into the canonical dataset. A deployment MUST select exactly one. The **snapshot ingestion profile** ingests an explicitly acquired, verified operational snapshot and implies no snapshot publisher or automatic download. The optional **collector profile** acquires evidence directly from a GitHub App through native Go acquisition and fenced publication. Both must produce identical canonical records for the same observation window and underlying GitHub activity. The former default Actions profile is retired. See the [server ingestion specification](https://github.com/githubnext/gh-cao/blob/main/specs/server-ingestion.md#2-profiles).","norm":"specs/server-ingestion.md §2","impl":"doctor/checks_collect.go"},
      {"t":"Operational snapshot","pr":21519,"line":249,"def":"A bounded, read-only canonical JSONL dataset with its inventory and `payload-hashes.json` manifest, which an operator explicitly acquires and verifies before ingesting into canonical PostgreSQL for local or hosted analysis. No Actions workflow publishes an operational snapshot, and the synthetic Pages demo is never a snapshot source. Ingestion requires an explicitly selected source; no default or directory-discovery source exists. See the [Dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).","norm":"specs/server-ingestion.md §1","impl":"cao-dashboard/serve_pages.go"},
      {"t":"Git readiness","pr":21567,"line":181,"def":"The fail-before-start check that local `gh cao dashboard` `update` and `upgrade` maintenance runs before starting any maintenance command. It verifies that Git is available and that the active `github.com` GitHub CLI authentication is usable, resolves the author and committer identity from the `cao.json` `git` override, `GIT_AUTHOR_*` and `GIT_COMMITTER_*`, existing Git `user.name` and `user.email`, or the authenticated user's public profile, and supplies that identity, the GitHub CLI credential helper, and HTTPS rewrites of GitHub SSH remotes only to the maintenance command tree. A failed check reports an actionable diagnostic and starts nothing. Git readiness is local execution metadata and grants no repository, rollout, or hosted authority. See `specs/dashboard-data.md` §5.2 and [Local dashboard Git readiness](configuration.md#local-dashboard-git-readiness).","norm":"specs/dashboard-data.md §5.2","impl":"cli/dashboard_git.go"},
      {"t":"Delivery reservation","pr":22184,"line":161,"def":"The short-lived lock that serializes non-queue delivery admission in the operational store, distinct from the durable delivery marker and from the safe-output **Delivery** stage. Reserving a delivery reports it as already committed when its durable marker exists, as in progress when an unexpired reservation exists, and otherwise records a reservation that expires after the requested time to live. Only the holder's explicit release or expiry ends a reservation; remembering or forgetting the durable marker does not. See [Server operational storage](https://github.com/githubnext/gh-cao/blob/main/specs/server-operational-storage.md).","norm":"specs/server-operational-storage.md","impl":"operational/store.go"},
      {"t":"Release update control","pr":22184,"line":273,"def":"The local dashboard's footer control for updating the installed `gh cao` extension to a newer published release. It is offered only when the owning local CLI advertises it, never on hosted or OAuth-authenticated dashboards. The operator chooses the `latest` or `prerelease` channel and explicitly installs a named version, which must still be the newest on that channel. The CLI verifies the release asset's SHA-256 checksum and the downloaded binary's version before atomically replacing the executable, then the dashboard restarts on the same listener address and access token. See CAOD-SHELL-013 through 017 in the [dashboard specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard.md).","norm":"specs/dashboard.md","impl":"cli/extension_update.go"},
      {"t":"Aspire AppHost","pr":22335,"line":61,"def":"The Aspire Go AppHost in `server/aspire/` that starts the local dashboard stack for development and debugging: PostgreSQL, one-time provisioning, the site build, and `cao-dashboard serve` with its co-resident native collector. It is a development tool only. It does not change hosted deployments, `gh cao dashboard`, or the server's configuration contract, and in publish mode it is the source of the Azure Container Apps infrastructure. See [Local Dashboard with Aspire](aspire.md).","norm":"docs/aspire.md","impl":"server/aspire/apphost.go"},
      {"t":"Self campaign","pr":22335,"line":309,"def":"A campaign that runs only against its own control repository. Its orchestrator and workers set `self_campaign: true` on their `shared/control.md` import, which requires the target and any safe-output repository to be the control repository and uses the job-scoped `GITHUB_TOKEN` instead of a configured app or PAT. It does not enable a campaign, grant `live` mode, or bypass policy. See [Self campaigns](authentication.md#self-campaigns).","norm":"docs/authentication.md","impl":"workflows/shared/control.mjs"},
      {"t":"Synthetic enterprise demo","pr":22335,"line":333,"def":"The public Pages dashboard: a synthetic enterprise sample with no live services, not operational evidence. Its browser data worker generates raw samples on demand with CAO's single Go enterprise simulator (`server/internal/simulator/enterprise`) compiled to WebAssembly, then passes them through production normalization, canonical ingestion, Dashboard Language queries, and shared views. It publishes no operational SQLite snapshot or agent summary. See the [dashboard specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).","norm":"specs/dashboard-data.md","impl":"data/demo/sample.mjs"},
      {"t":"Architecture Map","pr":22394,"line":53,"def":"The interactive LikeC4 map of CAO components, data flows, and deployment profiles, generated from the `architecture/` model. The model is derived from [ARCHITECTURE.md](https://github.com/githubnext/gh-cao/blob/main/ARCHITECTURE.md) and the specs it cites; when the map and those documents disagree, the documents win and the map is corrected. Each element links to the section it derives from.","norm":"ARCHITECTURE.md","impl":"docs/pages/architecture-map.astro"},
      {"t":"Campaign inventory","pr":22394,"line":85,"def":"The set of installed campaigns and workflows that a hosted deployment shows on its dashboard, built from one exact control-repository commit. `cao-dashboard build-inventory` reads that commit's committed policy and installed campaign files and emits source-bound campaign and workflow rows; `cao-dashboard provision-inventory` validates and pins the result in PostgreSQL. Campaigns are opt-in, so an empty inventory leaves the Campaigns page unavailable. A pin is immutable within a namespace; changing it requires a new inventory under a new `CAO_DATABASE_NAMESPACE`. See [Hosted campaign inventory](rollout-and-routing.md#hosted-campaign-inventory) and the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md#53-maintenance-inventory).","norm":"specs/dashboard-data.md §5.3","impl":"cao-dashboard/build_inventory.go"},
      {"t":"Budget-aware recurrence variant","pr":22444,"line":77,"def":"A generated `session-query` form of one of the three recurrence built-in graders (`recurrence-determinism`, `recurrence-laminarity`, and `recurrence-trapping-time`), emitted by `scripts/session-recurrence-query.mjs` for an isolated run with a fresh comparison budget. Past the pinned visit cutoff (4,472 for determinism, 3,162 for the vertical scans), it returns `null` with reason `comparison-budget` instead of a value. The 23 historical replay definitions stay unchanged, and the variant does not reproduce a shared manifest budget. See the [session archive grader queries](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive-grader-queries.md#current-recurrence-queries) specification.","norm":"specs/session-archive-grader-queries.md","impl":"scripts/session-recurrence-query.mjs"},
      {"t":"Upstream Lean correspondence","pr":22444,"line":345,"def":"Executable, revision-pinned agreement between CAO's session-archive graders and the upstream `github/gh-aw` Lean model. `scripts/verify-session-grader-lean.mjs` fetches the hash-pinned Lean files at a named upstream revision, compiles them unchanged, and compares their values and availability with the production DuckDB replay on synthetic sessions. It covers five built-in graders with full archive definitions, is not a general proof or ADX/Kusto parity check, and CAO ships no Lean sources. See the [session archive grader queries](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive-grader-queries.md#upstream-lean-correspondence) specification and [ADR 22419](https://github.com/githubnext/gh-cao/blob/main/adr/22419-budget-aware-recurrence-and-pinned-lean-correspondence.md).","norm":"specs/session-archive-grader-queries.md","impl":"scripts/verify-session-grader-lean.mjs"},
    ];
    const OPENED = 16, CLOSED = 3, DEL = 1;
    const median = xs => { const a = [...xs].sort((x, y) => x - y), m = a.length >> 1; return a.length % 2 ? a[m] : (a[m - 1] + a[m]) / 2; };
    const hrs = p => (Date.parse(p.merged) - Date.parse(p.opened)) / 36e5;
    const MED_H = median(PRS.map(hrs)).toFixed(1);
    const ADD = PRS.reduce((a, p) => a + p.add, 0);
    const day = iso => new Date(iso).toLocaleDateString("en-US", { month: "short", day: "numeric", timeZone: "UTC" });
    const plain = md => md.replace(/\[([^\]]+)\]\([^)]+\)/g, "$1").replace(/\*\*/g, "");
    const firstSentence = md => (plain(md).match(/^.*?\.(?=\s|$)/) || [plain(md)])[0];
    const withCode = text => text.split(/(`[^`]+`)/).map(part => part.startsWith("`") ? h("code", {}, part.slice(1, -1)) : part);
    const EX = "Adoption", RETRY = "Synthetic enterprise demo";

    const termEv = t => evidenceOf({
      kind: "markdown", title: `docs/glossary.md · ${t.t} at the pinned SHA`, file: DOC,
      href: `${BLOB(DOC)}#L${t.line}-L${t.line + 2}`, first: t.line, mark: [t.line],
      lines: [`## ${t.t}`, "", t.def],
      note: `Added by #${t.pr}. Its PR body cites ${t.norm} as the normative definition and ${t.impl} as the implementation use.`,
    });
    const prEv = p => evidenceOf({
      kind: "pull", title: `#${p.n} [self-care:glossary] · ${TERMS.filter(t => t.pr === p.n).map(t => t.t).join(", ")}`,
      href: `https://github.com/githubnext/gh-cao/pull/${p.n}`, first: 1,
      lines: ["**Action:** Review the glossary terms and merge only when each cited source supports its definition."],
      outcome: `Draft opened ${day(p.opened)} · merged ${hrs(p).toFixed(1)} h later · +${p.add} lines in docs/glossary.md`,
      note: "Every merged glossary PR carries this action line, an evidence window and a term-by-term list of the merged PRs and current repository paths behind each term.",
    });
    const ruleEv = evidenceOf({
      kind: "markdown", title: "self-care-glossary.md · the two-source rule", file: WF,
      href: `${BLOB(WF)}#L141-L148`, first: 141, mark: [141, 148],
      lines: ["5. Treat a term as evidenced only when its current meaning is supported by either one normative repository definition plus one implementation use, or two independent current repository uses. A pull request title, body, comment, or commit message alone is never sufficient.",
        "", "## Glossary maintenance", "",
        "1. Read `AGENTS.md`, `.github/aw/instructions.md`, `astro.config.mjs`, and the current `docs/glossary.md` before editing.",
        "2. Add or revise only Central Agentic Ops terms whose introduction or meaning materially changed in the evidence window. Exclude generic software terms, transient implementation details, proper names, and speculative terminology.",
        "3. Preserve the existing Astro-compatible YAML frontmatter exactly. Keep one level-two heading per term, sort entries alphabetically case-insensitively, and write concise standalone definitions consistent with current repository usage.",
        "4. Update an existing entry only when current evidence proves it incomplete or inaccurate. Never remove an entry solely because it did not appear in the evidence window."],
      note: "The prompt also says to call create_pull_request only when at least one material, non-duplicate change is supported by this evidence and docs:build passes (line 158).",
    });
    const scopeEv = evidenceOf({
      kind: "yaml", title: "self-care-glossary.md · one draft PR, docs/glossary.md only", file: WF,
      href: `${BLOB(WF)}#L104-L116`, first: 104, mark: [109, 110, 114, 116],
      lines: ["safe-outputs:", "  create-pull-request:", "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
        "    title-prefix: \"[self-care:glossary] \"", "    labels: [self-care, self-care:glossary]", "    draft: true", "    max: 1", "    expires: 7d",
        "    if-no-changes: ignore", "    protected-files: fallback-to-issue", "    max-patch-files: 1", "    allowed-files:", "      - \"docs/glossary.md\""],
      note: `PRs labelled self-care:glossary created 2026-11-11..2026-12-11: ${OPENED} opened, ${PRS.length} merged, ${CLOSED} closed unmerged, 0 open. All merged diffs touch only docs/glossary.md: +${ADD}/−${DEL}.`,
    });
    const closedEv = evidenceOf({
      kind: "pull", title: "#20713 [self-care:glossary] Add container engine and synthetic demo glossary terms",
      href: "https://github.com/githubnext/gh-cao/pull/20713", first: 1, mark: [2],
      lines: ["+## Container engine", "+## Synthetic enterprise demo"],
      outcome: "Closed unmerged 2026-11-13 by a person; reason not recorded on the PR",
      note: "#21218 (closed 2026-11-20) proposed Native collection and Synthetic enterprise demo; #22049 (closed 2026-12-02) proposed Local serving and Native inventory sync. Synthetic enterprise demo landed on the third proposal in #22335. Container engine, Native collection, Local serving and Native inventory sync are not in the glossary at the pinned SHA.",
    });

    const buttons = new Map();
    const rows = PRS.map(p => {
      const terms = TERMS.filter(t => t.pr === p.n);
      return h("div", { class: "gls-row", "data-pr": String(p.n) },
        h("span", { class: "gls-when" }, `${day(p.merged)} · `, h("b", {}, `#${p.n}`)),
        ...(terms.length ? terms.map(t => {
          const b = h("button", { type: "button", class: "gls-chip", "aria-pressed": "false", "aria-label": `${t.t}, added by #${t.pr}` }, t.t);
          b.addEventListener("click", () => pick(t.t));
          b.addEventListener("focus", () => pick(t.t));
          buttons.set(t.t, b);
          return b;
        }) : [h("span", { class: "gls-rev" }, "revised 1 existing definition (Copilot requests token broker)")]));
    });
    const list = h("div", { class: "gls-panel gls-list" },
      h("div", { class: "gls-pt" }, h("span", {}, h("b", {}, `${TERMS.length} TERMS · ${PRS.length} MERGED PRS`), " · merge date · pick a term"), evidenceButton(scopeEv)),
      h("div", { class: "gls-rows", role: "group", "aria-label": "Glossary terms added in the window, by merged PR" }, ...rows));

    const termEl = h("h3", { class: "gls-term" });
    const defEl = h("p", { class: "gls-def" });
    const normEl = h("span", {}), implEl = h("span", {});
    const metaEl = h("span", {});
    const triesEl = h("p", { class: "gls-tries", hidden: true },
      `Third try: proposed in #20713 (Nov 12) and #21218 (Nov 18), both closed; landed in #22335.`);
    const evSlot = h("span", {});
    const card = h("div", { class: "gls-panel gls-card", "aria-live": "polite" },
      h("div", { class: "gls-pt" }, h("span", {}, h("b", {}, "TERM CARD"), " · definition at the pinned SHA")),
      h("div", { class: "gls-body" }, termEl, defEl,
        h("div", { class: "gls-src" },
          h("div", {}, h("b", {}, h("span", { "aria-hidden": "true" }, "1"), "Normative definition"), normEl),
          h("div", {}, h("b", {}, h("span", { "aria-hidden": "true" }, "2"), "Implementation use"), implEl)),
        triesEl,
        h("div", { class: "gls-meta" }, metaEl, evSlot)));

    const evCache = new Map();
    const evFor = (key, make) => { if (!evCache.has(key)) evCache.set(key, make()); return evCache.get(key); };
    let sel = null;
    function render() {
      for (const [name, b] of buttons) b.setAttribute("aria-pressed", String(name === sel));
      for (const r of rows) r.classList.toggle("gls-hot", !!sel && TERMS.find(t => t.t === sel)?.pr === Number(r.dataset.pr));
      const t = TERMS.find(x => x.t === sel);
      card.classList.toggle("gls-on", !!t);
      triesEl.hidden = sel !== RETRY;
      if (!t) {
        termEl.textContent = "Any new term";
        defEl.replaceChildren("Must cite one normative definition plus one implementation use, or two independent current uses. A PR title, body, comment or commit message alone never counts.");
        normEl.textContent = "spec, doc or ADR that defines it";
        implEl.textContent = "code, workflow or page that uses it";
        metaEl.textContent = `${TERMS.length} terms passed in ${PRS.length} merged PRs`;
        evSlot.replaceChildren(evFor("rule", () => evidenceButton(ruleEv)));
        return;
      }
      const p = PRS.find(x => x.n === t.pr);
      termEl.textContent = t.t;
      defEl.replaceChildren(...withCode(firstSentence(t.def)));
      normEl.textContent = t.norm;
      implEl.textContent = t.impl;
      metaEl.replaceChildren(`#${p.n} · merged ${day(p.merged)} · ${hrs(p).toFixed(1)} h `, evFor(`t${t.t}`, () => evidenceButton(termEv(t))));
      evSlot.replaceChildren(evFor(`p${p.n}`, () => evidenceButton(prEv(p))));
    }
    function pick(name) { if (step === 0) return; sel = name; render(); }

    const el = h("section", { class: "slide gls", "data-step": "0" },
      h("header", {},
        kicker("Docs and discoverability · self-care-glossary"),
        h("h2", {}, `${TERMS.length} terms joined the glossary in a month, each cited to two sources`),
        measured({ window: "Nov 11 → Dec 11", snapshot: "2026-12-11",
          values: [["terms added", TERMS.length], ["merged PRs", `${PRS.length} of ${OPENED}`], ["median to merge", `${MED_H} h`]] })),
      h("div", { class: "gls-panel gls-rule" },
        h("div", { class: "gls-pt" },
          h("span", { class: "gls-tag" }, "RULE · L141"),
          h("span", { class: "gls-slot" }, "normative definition"), h("span", {}, "+"), h("span", { class: "gls-slot" }, "implementation use"),
          h("span", { class: "gls-or" }, "OR"), h("span", { class: "gls-slot" }, "two independent uses"),
          h("span", { class: "gls-no" }, "· PR text alone: never"),
          evidenceButton(ruleEv))),
      list, card,
      h("footer", { class: "gls-foot" }, evidenceButton(closedEv),
        h("span", {}, h("b", {}, `${CLOSED} PRs closed unmerged`), " proposed 6 terms; 4 never landed (reasons not read). ",
          h("b", {}, "1 issue"), " closed not planned, ", h("b", {}, "2 failure reports"), ". Nobody measures whether readers use the glossary.")));

    const TOTAL = 3;
    let step = 0;
    const show = k => {
      step = Math.max(0, Math.min(TOTAL, k));
      el.dataset.step = String(step);
      sel = step === 2 ? EX : step === 3 ? RETRY : null;
      render();
    };
    const order = TERMS.map(t => t.t);
    const STEPS = [
      "Rule: line 141 of the worker's prompt admits a term only with a normative definition plus an implementation use, or two independent current uses. PR text alone never counts. The card shows the two empty source slots every term must fill.",
      `Terms: ${PRS.length} merged PRs, one row each by merge date, add ${TERMS.length} terms as buttons, +${ADD}/−${DEL} lines, median ${MED_H} hours from draft to merge. One PR only revised an existing definition. Pick any term to open its card.`,
      `Example: #21081 added five Value terms on November 17. Adoption's card shows its definition at the pinned SHA and the two sources the PR cited: specs/value.md §2.2 and safe_output_adoption.go.`,
      `Limits: Synthetic enterprise demo landed on the third try; #20713 and #21218 proposed it and were closed. ${CLOSED} closed PRs proposed 6 terms and 4 never landed, reasons not read. One issue closed not planned, 2 failure reports, and no measure of glossary readers.`,
    ];
    render();
    return {
      id: "glossary",
      group: "docs",
      el,
      notes: `What: The glossary worker reads a day of merged changes and adds a term only when two repository sources back it. ${TERMS.length} terms landed through ${PRS.length} draft PRs.\nWhy: Specs coin words like Adoption and Survival gate; readers and agents need one place that pins them down, and the two-source rule keeps out terms that exist only in PR text.\nWhen: Click any term; Adoption shows its spec and its Go file. Synthetic enterprise demo took three tries.\nMeasured: PRs labelled self-care:glossary created 2026-11-11..2026-12-11, snapshot 2026-12-11T19:07Z: ${OPENED} opened, ${PRS.length} merged, ${CLOSED} closed, 0 open; ${TERMS.length} new headings in docs/glossary.md, all present at the pinned SHA; +${ADD}/−${DEL} lines; median ${MED_H} h opened→merged. Sources are the paths each PR body cites. Runs are not counted as work.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the glossary worker opened ${OPENED} draft PRs; ${PRS.length} merged, a median ${MED_H} hours after opening, adding ${TERMS.length} terms (+${ADD}/−${DEL} lines, one file). Its prompt admits a term only with a normative definition plus an implementation use, or two independent uses; each merged PR cites both sources per term. ${CLOSED} PRs closed unmerged; Synthetic enterprise demo landed on its third proposal.`,
        blocks: [
          { type: "text", text: "Rule (.github/workflows/self-care-glossary.md line 141): \"Treat a term as evidenced only when its current meaning is supported by either one normative repository definition plus one implementation use, or two independent current repository uses. A pull request title, body, comment, or commit message alone is never sufficient.\"" },
          { type: "table", caption: `The ${TERMS.length} terms added by the ${PRS.length} merged glossary PRs`,
            columns: ["Term", "PR", "Merged", "Normative definition", "Implementation use"],
            rows: TERMS.map(t => [t.t, `#${t.pr}`, day(PRS.find(p => p.n === t.pr).merged), t.norm, t.impl]) },
          { type: "text", text: `Limits: ${CLOSED} PRs closed unmerged (#20713, #21218, #22049) proposed 6 terms; Synthetic enterprise demo later landed in #22335, while Container engine, Native collection, Local serving and Native inventory sync are absent at the pinned SHA. Closure reasons were not read. #21394 revised one existing definition. One glossary issue was closed not planned and 2 failure reports were filed. Nothing measures whether readers or agents use the glossary.` },
        ],
      },
      enter: dir => show(dir < 0 ? TOTAL : 0),
      still: () => show(TOTAL),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      onKey: e => {
        if (step === 0 || (e.key !== "ArrowDown" && e.key !== "ArrowUp")) return false;
        const i = order.indexOf(sel), d = e.key === "ArrowDown" ? 1 : -1;
        const next = order[i < 0 ? (d > 0 ? 0 : order.length - 1) : (i + d + order.length) % order.length];
        sel = next;
        render();
        buttons.get(next).focus({ preventScroll: true });
        return true;
      },
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
