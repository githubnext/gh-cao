---
title: Glossary
description: Definitions for Central Agentic Ops terminology.
---

CAO names the work from the operator's point of view and preserves the canonical [GitHub Agentic Workflows terminology](https://github.github.com/gh-aw/reference/glossary/) for its implementation. A **campaign** is the capability being supervised. A **coordinator** selects work for that campaign, a **worker** performs one bounded task, and an **AI agent** reasons within an agentic workflow through a selected engine. An **operator** is always a person.

```text
human operator
  └─ supervises campaign
	  ├─ coordinator (orchestrator workflow)
	  │    └─ dispatches work
	  └─ worker workflow
		  └─ performs one bounded task using an AI agent and engine
```

## Acquisition profile

One of the two mutually exclusive ways a deployment acquires operational evidence into the canonical dataset. A deployment MUST select exactly one. The **snapshot ingestion profile** ingests an explicitly acquired, verified operational snapshot and implies no snapshot publisher or automatic download. The optional **collector profile** acquires evidence directly from a GitHub App through native Go acquisition and fenced publication. Both must produce identical canonical records for the same observation window and underlying GitHub activity. The former default Actions profile is retired. See the [server ingestion specification](https://github.com/githubnext/gh-cao/blob/main/specs/server-ingestion.md#2-profiles).

## Acquisition requirement

A reviewed declaration of a GitHub data source, native Core, Search, or GraphQL quota pool, versioned primitive, exact population scope, and cache lifetime. Workflow registrations for one repository may union identical requirements, and Value collection requests must name one. An exact-response cache hit is valid only for a request that identifies its reviewed requirement and pool; unknown or mismatched identities remain metered. See the [GitHub API capacity specification](https://github.com/githubnext/gh-cao/blob/main/specs/github-api-capacity.md).

## Action level

The shared `explore`, `propose`, or `operate` classification applied to every dashboard-declared action (CLI action, row action, or generated view prompt) independent of its presentation or executor. `explore` is a read-only investigation, `propose` previews a request such as a prompt that can produce a pull request, and `operate` shows the underlying command and requires explicit per-run confirmation. A separate `ui` level covers native dashboard-local and account-session controls (such as resetting local storage or logging out) that carry no operational or repository authority and never generate an agent prompt or CLI command. See the [Dashboard Language specification](dashboard-language-specification.md#111-syntax-and-view-classes).

## Adaptive routing receipt

An AWF record of one adaptive model-routing decision, read only from protected firewall agent-phase `adaptive-selection.jsonl` logs; copies from other sources are ignored. CAO keeps identifier-shaped mode, scope, role and reason, a generation that is either an identifier or gh-aw's full workflow generation (two 64-character lowercase hexadecimal digests joined by `:`), plus `model@effort` pairs, and no costs, prompts or payloads. The final live receipt per run supplies the Run's adaptive role, incumbent, steering and cohort; observe-mode and absent receipts leave those fields unknown. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## Administrator step-up

A hosted-server requirement that every administrator operation comes from a fresh, assured interactive GitHub OAuth authentication. Fresh means within `CAO_ADMIN_REAUTH_MAX_AGE`, which defaults to 15 minutes. Assured means GitHub explicitly reported two-factor authentication, or the user's membership was confirmed in an operator-attested SAML SSO organization. Token refresh never extends step-up. See the [hosted CLI actions specification](https://github.com/githubnext/gh-cao/blob/main/specs/server-hosted-cli.md).

## Admission gate

The optional hosted-server check, served at `POST /api/admission`, that decides whether a participating gh-aw execution may start. It authenticates the isolated admission job with GitHub Actions OIDC, requires reviewed workflow enrollment and fresh AI Credit accounting, and returns policy-defined allowances. It is a cooperative start-time check, not a billing API or reservation system, and it never enables a campaign, widens repository scope, promotes review to live, or grants writes; those remain control-policy decisions. See [Set up the admission gate](admission-gate.md).

## Adoption

The stage at which a delivered safe output satisfies its versioned human-decision rule. Where GitHub exposes no authoritative human-decision channel for an output type, successful delivery is the frozen fallback adoption event. Adoption is distinct from delivery and from attributed contribution. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).

## Agent catalog

The protocol-independent listing of agent-facing dashboard pages and named Dashboard Language queries, derived once from the dashboard page definitions and shared by every agent transport (the `cao` CLI, the read-only CAO MCP server, and WebMCP) so none of them maintains a second catalog. See [Agent analysis](agent-analysis.md).

## AI agent

The reasoning component that interprets an agentic workflow's instructions, uses its configured tools, and generates outputs from repository context. GitHub Actions runs the AI agent through a selected engine. An AI agent is not the campaign itself or the human supervising it. See the canonical gh-aw definition of [AI Agent](https://github.github.com/gh-aw/reference/glossary/#ai-agent).

## AI Credit coverage

The schema-v8 `aic_coverage` declaration on a gh-aw `run` record that states whether its AI Credit (`aic`) value is `available`. CAO keeps `aic` only when coverage is `available` and the value is a finite number, so unavailable or partial coverage is never reported as zero and independently observed unified-session usage remains eligible. During cache overlay, a newer record's coverage never inherits an `aic` value it does not supply. See the [gh-aw JSONL mapping specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-gh-aw-jsonl-mapping.md#local-collector-cache-versions-and-compact-usage-storage).

## Agentic workflow smell

An evidence-backed warning that a workflow may be harder to control, secure, operate, or justify than necessary; a reason to investigate, not proof of a defect. The dashboard classifies each observation as an agent smell, workflow smell, security finding, or control-plane smell based on what the evidence describes, and normalizes all four into unified Home attention signals.

## Architecture Map

The interactive LikeC4 map of CAO components, data flows, and deployment profiles, generated from the `architecture/` model. The model is derived from [ARCHITECTURE.md](https://github.com/githubnext/gh-cao/blob/main/ARCHITECTURE.md) and the specs it cites; when the map and those documents disagree, the documents win and the map is corrected. Each element links to the section it derives from.

## Artifact backlog

The persisted, per-repository queue of discovered agentic runs whose artifacts have not yet been collected, kept newest first, capped at 5,000 runs, and pruned to the collection window. Each collection pass requests artifacts for up to `--count` backlog runs, so runs deferred by the two-minute or quota ceiling still have their safe outputs, including issue references, ingested after the history cursor has moved on. A run attempt whose complete artifact listing confirms no unexpired `usage` artifact is recorded as terminal for the window in a separate per-repository state file, so it does not re-enter the queue; a newer attempt is checked independently. See the [Architecture](https://github.com/githubnext/gh-cao/blob/main/ARCHITECTURE.md) local dashboard collection notes.

## Aspire AppHost

The Aspire Go AppHost in `server/aspire/` that starts the local dashboard stack for development and debugging: PostgreSQL, one-time provisioning, the site build, and `cao-dashboard serve` with its co-resident native collector. It is a development tool only. It does not change hosted deployments, `gh cao dashboard`, or the server's configuration contract, and in publish mode it is the source of the Azure Container Apps infrastructure. See [Local Dashboard with Aspire](aspire.md).

## Attributed contribution

The diagnostic that evaluates a frozen operational-value function around an adoption event, and credits it only when the adopted effect survives the complete post-adoption measurement window. It remains a diagnostic beside the actor-independent primary repository measure. Attribution supports an operational claim, not exclusive causation, and zero and negative measured effects are retained. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).

## Automation

A general description for work performed with limited manual intervention. Automation is not a distinct CAO entity or workflow role. Prefer the specific term **campaign**, **coordinator**, **worker**, or **run** when naming something in the product or documentation.

## Agentic campaign

Continuous centralized agentic work that pursues your goals for your enterprise as a whole.

## Budget-aware recurrence variant

A generated `session-query` form of one of the three recurrence built-in graders (`recurrence-determinism`, `recurrence-laminarity`, and `recurrence-trapping-time`), emitted by `scripts/session-recurrence-query.mjs` for an isolated run with a fresh comparison budget. Past the pinned visit cutoff (4,472 for determinism, 3,162 for the vertical scans), it returns `null` with reason `comparison-budget` instead of a value. The 23 historical replay definitions stay unchanged, and the variant does not reproduce a shared manifest budget. See the [session archive grader queries](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive-grader-queries.md#current-recurrence-queries) specification.

## Bug Bash

The recommended getting-started campaign for a new control repository: it selects at most one target repository, runs one bounded defect investigation, verifies the result adversarially, and hands a maintainer either one reviewable finding or an honest `no-finding`. Nothing is written to the investigated repository; the campaign's `bug-bash` orchestrator and `bug-bash-investigation` worker publish review evidence only to the control repository. See [Bug Bash](https://github.com/githubnext/gh-cao/blob/main/bug-bash/README.md).

## Campaign inventory

The set of installed campaigns and workflows that a hosted deployment shows on its dashboard, built from one exact control-repository commit. `cao-dashboard build-inventory` reads that commit's committed policy and installed campaign files and emits source-bound campaign and workflow rows; `cao-dashboard provision-inventory` validates and pins the result in PostgreSQL. Campaigns are opt-in, so an empty inventory leaves the Campaigns page unavailable. A pin is immutable within a namespace; changing it requires a new inventory under a new `CAO_DATABASE_NAMESPACE`. See [Hosted campaign inventory](rollout-and-routing.md#hosted-campaign-inventory) and the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md#53-maintenance-inventory).

## Canonical data

The consistent entities, identities, and relationships produced by applying the dashboard data model to published activity evidence. Canonical data is source-neutral derived state, not a new source of authority.

## Canonical read contract

The implementation-neutral `dashboardstore` interface (`Store` and transaction-scoped `Reader`) through which the dashboard server reads state, query results, and diagnostics in one bounded, cancellation-aware transaction. PostgreSQL implements it, and storage errors propagate instead of becoming successful empty data. It adds no backend fallback or shared write API, and revisions keep their backend-specific identities.

## CAO Framework Health

The repository-local agentic workflow of the catalog source that runs daily and on manual dispatch to publish one `[cao-framework-health]` report issue per run attempt, with no workflow-level daily run cap. A report leads with the private-preview acceptance contract, then covers core-component claims, behavioral test evidence, CI trends, and bounded Git churn; a pre-publication step rejects a missing or out-of-range `Core claims reviewed: N/16` declaration. It is monitoring evidence, not a launch gate or a readiness score. See [Operations](operations.md#daily-cao-framework-health).

## CAO runtime

The curated production bundle of canonical Activity and Dashboard code that a control repository installs and executes. It is packaged from `runtime/package.json` by `npm run runtime:pack -- DESTINATION REVISION` (see `scripts/build-cao-runtime.mjs`) and built and attested by `.github/workflows/cao-runtime.yml` as a verified exact-SHA artifact. The Release workflow verifies that artifact and attaches it to the draft before immutable publication, providing stable release assets for stable version references; successful Actions artifacts retained for 90 days serve main/SHA references. The trusted materializer verifies GitHub signed build provenance for the catalog, signer workflow, and source and signer SHAs on a GitHub-hosted runner before replacing an installed repository's bounded canonical destinations, failing closed without source or npm fallback when an artifact is missing or unverifiable. Normal installation needs Node.js and authenticated GitHub CLI artifact/attestation access, not npm; explicit local source materialization remains a developer path using npm. See [Repository Layout and Installation](https://github.com/githubnext/gh-cao/blob/main/specs/repository-layout-and-installation.md).

## CAO validation

The Actions-only `cao-validate.yml` workflow, implemented in the shipped JavaScript runtime, that checks policy resolution against the production resolver, the installed gh-aw compiler version, strict compilation and generated-workflow drift, campaign workflow identity and enablement, `gh aw doctor`, and bounded trust-boundary security rules. It reports emitted findings (severity, category, remediation) and never rewrites a workflow artifact; exit code `0` means no errors, `1` means a finding met the requested severity threshold, and `2` means the validator itself could not complete. Request a run with `gh workflow run cao-validate.yml` and inspect its `cao-validation` report artifact. See [Validate the Control Plane](cao-cli.md#validate-the-control-plane).

## CLI command queue

A durable first-in-first-out queue of declared CLI actions, separate from the collection task queue. The Go server owns local maintenance state in the selected PostgreSQL operational namespace; dashboard-confirmed commands execute through the native CLI without terminal prompts. Hosted actions have separate enablement and authorization. Queued commands survive restart; uncertain subprocess termination blocks new starts until reconciled. See the [dashboard README](https://github.com/githubnext/gh-cao/blob/main/dashboard/README.md#cli-command-queue) and the [operational storage specification](https://github.com/githubnext/gh-cao/blob/main/specs/server-operational-storage.md).

## Cold-start seed

The checked-in Value evidence packet that recurring collection uses as its starting point rather than replacing a newer accepted capture on every run. The producer validates the seed's digest and identity, keeps a newer retained packet only after verifying that it preserves the seed's frozen contract and immutable history, and does not advance its clocks. A stale explicit replacement or conflicting seed is still rejected. See the [Dashboard data model](dashboard-data-model.md).

## Collection health

The `collection-health` registered runtime source: a bounded, read-only snapshot of the server-side webhook and collection profile's queue depth, pending tasks, dead letters, backfill state, and recent webhook and collection outcomes. It is exposed only through the authorized Dashboard Language query boundary, never stored in browser IndexedDB, and returns no raw error messages or credentials. See the Dashboard Language Specification, Section 5.4.

## Commit identity override

The optional root `git` object in a CAO policy document (`cao.json`) that sets the author and committer `name` and `email` for local `gh cao dashboard` maintenance commits. When present, it takes precedence over `GIT_AUTHOR_*` and `GIT_COMMITTER_*` environment variables and Git `user.name` and `user.email` configuration. It is non-secret execution metadata: it configures no authentication, grants no repository access, and changes no rollout policy or workflow authority. See CAO-CFG-008 in the [Control Architecture Specification](https://github.com/githubnext/gh-cao/blob/main/specs/control-architecture.md).

## Compact usage artifact

The gh-aw `usage` artifact that local `gh cao dashboard` collection requests with `gh aw logs --artifacts usage`, without `--audit` or raw workflow job logs. Verified usage files are promoted into versioned CAO-owned storage and its matching PostgreSQL namespace, so older all-artifact local caches do not collide with it. Operator-supplied `--logs-dir` and `.github/aw/logs` directories are read-only inputs. See the [gh-aw JSONL mapping specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-gh-aw-jsonl-mapping.md#local-collector-cache-versions-and-compact-usage-storage).

## Coordinator

The CAO operator-facing name for the workflow that selects and dispatches work for a campaign. The canonical gh-aw term is [Orchestrator Workflow](https://github.github.com/gh-aw/reference/glossary/#orchestrator-workflow). Workflow source, policy, campaign manifests, and other technical contracts use the role name `orchestrator`.

## Control plane

The repository that hosts CAO workflows and policy. It coordinates work across explicitly enrolled target repositories. This is CAO's implementation of the gh-aw [Central Control Plane](https://github.github.com/gh-aw/reference/glossary/#central-control-plane) pattern.

## Copilot requests token broker

A separately opt-in, single-replica server endpoint (`POST /api/token-broker`) that exchanges a GitHub Actions OIDC identity for a dedicated organization App installation token limited to `organization_copilot_requests: read`. Only the `copilot-request` capability is issued; known `copilot-task` and `github-app` requests return 501 after identity and enrollment checks. The control repository's `control-plane.token-broker.copilot-requests.workflows` policy must pin the exact owner and repository IDs, workflow reference, and workflow revision; an empty list authorizes nothing. Issuance also requires signed `github-hosted` runner evidence and a signed `ref_type` matching the enrolled branch or tag. The diagnostic `job_id` never selects credentials. The broker grants credential authorization only, never rollout, admission, or repository-write authority.

## Daily partition

A UTC-day partition of a high-volume canonical PostgreSQL table, such as runs. Owner-run bootstrap initializes the partitions and owner-run maintenance keeps historical, current, and 14 upcoming days provisioned, expiring only complete days at each retention cutoff; runtime opens provisioned state without DDL. See [Architecture](architecture.md).

## Dashboard Language

The declarative YAML vocabulary used to define dashboard queries, pages, views, and presentation. It keeps data selection and operational calculations in the dashboard data worker rather than in UI components. See the [Dashboard Language guide](dashboard-language.md) and [specification](dashboard-language-specification.md).

## Dashboard fragment

An authoring-time partial `dashboard` JSON document, listed in a root document's top-level `fragments` array, whose array fields (such as `queries`, `views`, and `pages`) are appended in declaration order to keep a coherent feature slice together. Fragments cannot include other fragments and are fully composed into the single deployed `dashboard.json` and `dashboard-pages/*.json` runtime format before validation and page chunking; a fragment is an authoring convenience, not a distinct runtime artifact. See the [dashboard README](https://github.com/githubnext/gh-cao/blob/main/dashboard/site/README.md).

## Debug mode

A `safe_output_mode: debug` request for exactly one manually launched `workflow_dispatch` worker run, never a persistent policy value, campaign mode, or orchestrator mode. Admission requires the authoritative dispatch event, a matching target and output repository, and a human actor with current write, maintain, or admin access to the control repository; it carries no dispatcher correlation fields and cannot be synthesized. Compiled shared control forces global gh-aw safe-output staging and suppresses automatic activation and failure issues for the run. See [Local Worker Debugging](local-debugging.md) and the control architecture specification's run-scoped debug request definition.

## Declarative query

A reusable result declared in `dashboard.queries` as a closed, structured projection over database tables or earlier queries, using only named clauses (`from`, `joins`, `filter`, `compute`, `aggregate`, `select`, `order-by`, `limit`) rather than SQL text, scripts, callbacks, or templates. Dashboard views must derive their data through declarative queries executed by the canonical data model's query engine and Web Worker; JavaScript-based dashboard views are not permitted. See the Dashboard Language Specification, Section 5.5.

## Delivery

A safe-output operation that completed successfully and created or applied its declared effect. A recorded request, staged preview, deferred output, delegated placeholder, skipped action, or failed handler is not delivery. Delivery is the first of three lifecycle stages, followed by adoption and attributed contribution. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).

## Delivery reservation

The short-lived lock that serializes non-queue delivery admission in the operational store, distinct from the durable delivery marker and from the safe-output **Delivery** stage. Reserving a delivery reports it as already committed when its durable marker exists, as in progress when an unexpired reservation exists, and otherwise records a reservation that expires after the requested time to live. Only the holder's explicit release or expiry ends a reservation; remembering or forgetting the durable marker does not. See [Server operational storage](https://github.com/githubnext/gh-cao/blob/main/specs/server-operational-storage.md).

## Dispatch

The bounded handoff by which a coordinator starts a worker with one selected target and a resolved control envelope. A dispatch is an event within a campaign run, not a campaign or agent.

## Engine

The runtime and provider integration used to execute an AI agent. The engine is selected in workflow frontmatter and is distinct from the agent's reasoning role, the workflow being executed, and the campaign being supervised. See the canonical gh-aw definition of [Engine](https://github.github.com/gh-aw/reference/glossary/#engine).

## Estimated savings

The Model routing estimate of AI Credit saved by routed Runs against their AWF baseline. It sums, over comparable paired main requests, the AWF baseline cost minus the matched main cost, and it is shown only once at least ten pairs qualify, so a below-floor comparison is never displayed as zero. Savings display as US dollars at $0.01 per AI Credit without repricing. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## External hosting

The explicit `generic` HTTP target with `listener: external` that lets a separately owned Go host embed CAO without duplicating its authentication, policy, or ingestion logic. The public `server/hosting/` facade exposes only `New`, `Start`, the complete `http.Handler`, and `Stop`; CAO keeps OAuth, session/CSRF authorization, webhook verification, proxy trust, rate limits, Redis, and background-task cancellation, while the host owns the HTTP listener and must drain it before CAO stops. External hosting introduces no runtime-loaded modules or rollout authority.

## gh cao

The operator-facing `gh cao` extension, installed with `gh extension install githubnext/gh-cao`. The curl installer is a fallback for SAML-token installation failures. It is built from the independent Go module under `cmd/gh-cao/` and `internal/cli/` and published as versioned `gh-cao-OS-ARCH` binaries with SHA-256 checksums. All extension commands, including policy initialization and modes, workflow enablement, campaign installation, onboarding and authentication, lifecycle, read-only analysis, and diagnostics, run natively in Go without Node.js, npm, or the installed CAO runtime. Repository-local maintenance tools use their declared entry points; onboarding and lifecycle commands, including hosted-executor App setup, are not available in Node. No shell launcher is installed. See [GitHub CLI extension](cao-cli.md#github-cli-extension).

## Git readiness

The fail-before-start check that local `gh cao dashboard` `update` and `upgrade` maintenance runs before starting any maintenance command. It verifies that Git is available and that the active `github.com` GitHub CLI authentication is usable, resolves the author and committer identity from the `cao.json` `git` override, `GIT_AUTHOR_*` and `GIT_COMMITTER_*`, existing Git `user.name` and `user.email`, or the authenticated user's public profile, and supplies that identity, the GitHub CLI credential helper, and HTTPS rewrites of GitHub SSH remotes only to the maintenance command tree. A failed check reports an actionable diagnostic and starts nothing. Git readiness is local execution metadata and grants no repository, rollout, or hosted authority. See `specs/dashboard-data.md` §5.2 and [Local dashboard Git readiness](configuration.md#local-dashboard-git-readiness).

## GitHub quota service

The CAO-side authority in `server/internal/githubquota` that coordinates GitHub API rate-limit quota across replicas. A bucket is one independently metered quota identified by GitHub App identity, installation, and rate-limit resource, never by a token; admission requires remaining minus reserved minus cost to stay at or above a requested floor, and administrators read 24-hour peak usage through the `github-quota-usage` runtime source. Existing collection budgets do not use this service yet.

## History campaign

The single campaign selected for historical operational-value reconstruction in one collector invocation, as defined by the operational-value history protocol. Its adapter supplies historical evaluations at earlier scheduled cadence instants in addition to the current observation every campaign adapter provides; the reconstruction orchestrator schedules, validates, retains, deduplicates, retires, and publishes these observations without reinterpreting or recomputing a supplied metric value. See [Operational-Value History Reconstruction Specification](https://github.com/githubnext/gh-cao/blob/main/specs/operational-value-history.md).

## Hosted CLI actions

An experimental hosted-server mode, enabled with `serve-hosted --experimental --hosted-cli-actions`, in which step-up administrators queue declared `cao` actions. A separate `execute-cli` process runs each queued action with a single-use, repository-scoped GitHub App installation token that is revoked when the command finishes. Executor replicas coordinate through a durable, fenced PostgreSQL queue lease. See the [hosted CLI actions specification](https://github.com/githubnext/gh-cao/blob/main/specs/server-hosted-cli.md).

## Item source

A closed, reviewed `archive-*` source in a session-query that flattens one collection of the last agent-phase trajectory event of each complete active trace, such as `archive-objectives`, `archive-actions`, or `archive-tool-calls`. Item sources are approved evidence projections, not raw payload access: they never expose `PayloadJSON`, forbid `first` and real-valued `sum`, and must be accepted against real Kusto before a backend advertises them. See the [session archive specification](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive.md).

## Keyset page

A bounded page of a declarative query output, selected by an ordered stable key rather than an offset. For Value workflow lists the key is the exact stored `(repositoryId, path, id)` tuple under the `utf8-bytewise-v1` comparator, and the keyset predicate is pushed into the canonical read. The boundary reads one extra key to report `has-more` and never computes a fleet-wide total count. Its continuation token binds the resolved query plan and the `workflow-subject-revision`, so an identity-stale continuation fails closed and restarts at page one. See the Dashboard Language Data Specification, Value workflow lists.

## Live authority

The control repository's exclusive right to admit a `live` worker for a campaign and target, decided solely from `.github/workflows/cao.json` at the exact workflow SHA. A target repository's files cannot widen, narrow, or veto this decision.

## Local disable

An explicit, locally approved maintenance action in `gh cao dashboard` that disables a repository's or one exact workflow's future agentic runs. Unlike update and upgrade, it publishes no pull request. It first cancels in-progress gh-aw runs, reads the Markdown inventory and cancellation scope from a private checkout of the approved repository, and requires fresh dashboard confirmation before direct queue execution. Hosted disable is unsupported, and campaign disable remains a policy deactivation that does not cancel active runs. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md) and [ADR 20949](https://github.com/githubnext/gh-cao/blob/main/adr/20949-local-disable-without-publication.md).

## Local PostgreSQL namespace

The canonical and operational PostgreSQL storage used by local Go serving.
`gh cao dashboard` manages a Docker or Podman container and ignored private cache
unless a connection is supplied. Its separate provisioning process owns DDL;
the query server uses non-owner runtime credentials. Verified canonical JSONL
is ingested explicitly, and there is no database-file conversion or fallback.

## Maintenance Governance

The dashboard page for gh-aw compiler defaults at organization, enterprise, or repository scope. It is visible only to an authorized hosted administrator with a current, assured session. Editing stays disabled because hosted repository installation tokens cannot administer organization or enterprise variables; use `gh aw env` with suitable administrative credentials outside the dashboard. It does not change CAO rollout policy or control-plane authority.

## Marketplace

The read-only dashboard catalog of campaign packages resolved from an operator-ordered list of registries declared in `control-plane.marketplace.registries`. It shows normalized package metadata, provenance, and an immutable source coordinate, and only ever offers a copy-only `gh cao add` command; it never installs a package or contacts a registry from the browser. Package rows carry declaratively sorted and filtered verification, maintenance, popularity, installation, and adoption signals, each reported as a known value with its provenance source or `unknown`; these signals describe discovery only and never grant or infer control-plane authority. See [Browse Campaign Packages](marketplace.md).

## Offline workload export

The deterministic, network-free JSONL stream that `gh-cao-dashboard simulate-workload` writes from a simulator scenario with `history`, with one record per synthetic workflow attempt. It projects the history simulator's existing draws rather than using a second sampler, so the same scenario and seed produce byte-identical output. Its modeled quantities are projections fitted to history observations, not live production data. See the [offline simulator workload export specification](https://github.com/githubnext/gh-cao/blob/main/specs/simulator-workload-export.md).

## Operator

A person who configures, supervises, pauses, reviews, or evaluates campaigns. Do not use **operator** as a synonym for coordinator, orchestrator, worker, or agent.

## Orchestrator

The technical workflow role that discovers, filters, ranks, selects, and dispatches work within resolved policy. An orchestrator does not mutate target repositories directly. In operator-facing interfaces, call this workflow the **coordinator**. See the canonical gh-aw definition of [Orchestrator Workflow](https://github.github.com/gh-aw/reference/glossary/#orchestrator-workflow).

## Outcome

A later repository-state observation of what happened to a safe output, such as accepted, rejected, ignored, pending, or closed. An outcome is distinct from the status or conclusion of the workflow run that produced the output.

## Operational value

The degree to which a workflow's intended repository outcome is attained across eligible opportunities, demonstrated by accepted evidence under a frozen measurement contract. Compact observations preserve native repository-scoped metrics at a fixed cadence; richer packets may preserve intent, accepted-change lineage, independent snapshots, quality, and coverage. Operational value counts the outcome regardless of actor and is not inferred from run volume, safe-output count, grader output, or activity alone. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md).

## Operational grader

The run-scoped result produced by gh-aw's upstream `operational-value` grader protocol. The protocol identifier remains `operational-value` for compatibility, but CAO refers to the resulting grader evidence as an operational grader so it is not confused with campaign-defined repository operational value.

## Operational snapshot

A bounded, read-only canonical JSONL dataset with its inventory and `payload-hashes.json` manifest, which an operator explicitly acquires and verifies before ingesting into canonical PostgreSQL for local or hosted analysis. No Actions workflow publishes an operational snapshot, and the synthetic Pages demo is never a snapshot source. Ingestion requires an explicitly selected source; no default or directory-discovery source exists. See the [Dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## Operational store

The provider-neutral storage contract in `server/internal/operational/` that exposes immutable per-feature cache, request-limit, OAuth, quota, collection, coordination, and diagnostic capabilities. PostgreSQL is the default adapter for a selector-free reviewed host, using only its own `cao_operational_*` tables and never the canonical dashboard entity/query schema; explicit Redis configuration remains supported, and an explicit, acknowledged single-process in-memory adapter is a bounded, volatile alternative that loses all operational state on restart. See [Server operational storage](https://github.com/githubnext/gh-cao/blob/main/specs/server-operational-storage.md).

## Output lifecycle

The canonical record of one successful safe output, owned by its producing repository, workflow, and run. It retains delivery, adoption, reversal, and observed survival state for every safe output, whether or not the workflow defines Operational Value, and is retained independently of run-detail expiry. It does not calculate impact, contribution, or Value. See [Safe-output lifecycle](dashboard-data-model.md#safe-output-lifecycle).

## Private-preview acceptance contract

The proposed, reviewable commitment in `.github/cao/private-preview.json` that bounds a monitoring-first private evaluation: profile, candidate release and SHA, decision and support owners, and the operator journeys with their evidence. Null fields are unresolved decisions, not defaults, and the contract does not select a release, admit participants, change CAO policy, or enable execution. See [Private-preview acceptance](private-preview.md).

## Public control repository

A control repository whose own visibility is public, so its policy, workflow runs, operational metadata, dashboard data, and review outputs are also public. Activity and Server Ingestion both fail closed and refuse to collect evidence when a public control repository's credentials can reach any non-public repository, reporting only a rejected-repository count. See [Control Repository Visibility](authentication.md#control-repository-visibility).

## Public-only monitoring

A setup profile for a public control repository that monitors currently public repositories with the workflow `GITHUB_TOKEN` and no App or PAT. Policy records it as `control-plane.activity.public-only: true` with exact repository names, never a wildcard. Activity verifies public visibility and unchanged repository identity before discovery and again before log collection, and blocks publication if either check fails. It grants no campaign activation, safe output, or live authority. See [Public-only monitoring quickstart](authentication.md#public-only-monitoring-quickstart).

## Release update control

The local dashboard's footer control for updating the installed `gh cao` extension to a newer published release. It is offered only when the owning local CLI advertises it, never on hosted or OAuth-authenticated dashboards. The operator chooses the `latest` or `prerelease` channel and explicitly installs a named version, which must still be the newest on that channel. The CLI verifies the release asset's SHA-256 checksum and the downloaded binary's version before atomically replacing the executable, then the dashboard restarts on the same listener address and access token. See CAOD-SHELL-013 through 017 in the [dashboard specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard.md).

## Repair database

File-database repair and conversion commands are removed. PostgreSQL partition and retention maintenance are explicit schema-owner operations; read-only diagnostics never acquire that authority. See the [CLI reference](cao-cli.md).

## Repo memory

The canonical gh-aw capability that persists files with unlimited retention in a dedicated `memory/<campaign-slug>` Git branch, distinct from the 7-day `cache-memory`. CAO campaigns configure it with `repo-memory.branch-name` so a coordinator can read and update bounded, advisory cross-run state through `$GH_AW_MEMORY_DIR` before dispatch selection; workers share the branch only when their work benefits from that shared history. Repo memory is never policy, target authority, credential storage, or a substitute for current repository evidence. See the canonical gh-aw definition of [Repo Memory](https://github.github.com/gh-aw/reference/glossary/#repo-memory).

## Reviewed grader definition

A checked-in, declarative `session-query` under `server/internal/sessionarchive/testdata/graders/` that recomputes one upstream `github/gh-aw` built-in grader over the private session archive. It is accepted only after replay on local DuckDB and real Kusto, must fit the maximum GitHub repository shape, and its results are compared within any declared tolerance rather than inferred. Graders that depend on unavailable or unexpressible state remain unsupported, and recomputed results do not replace the original grader observations. See the [session archive specification](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive.md) and the [grader query feasibility tracker](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive-grader-queries.md).

## Run

One execution of a coordinator, worker, or standalone workflow. A coordinator run may produce many dispatches; each dispatch starts a separate worker run. A run records activity and evidence, but successful completion alone does not prove operational value. Use **run** rather than **session**: a run is the canonical execution entity, and canonical Domain, Tool, Audit, and Issue records link directly to it.

## Run bundle

An explicitly selected `run-bundles` publication of 1-16 uniquely identified Runs, carried in a fixed `run-bundles.json` sidecar. After an initial authoritative snapshot, a bundle updates only accepted Runs, their source-owned children, and supplied structural parents; it never replaces the full canonical snapshot. Each Run-owned collection declares `complete`, `partial`, or `unavailable` coverage, and attempt, observation, and shared-parent fences reject stale or conflicting evidence. Final reconciliation remains a full verified snapshot. See [Dashboard data](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md) §5.2 and [CAO CLI](cao-cli.md).

## Run-linked detail

The Domain, Tool, Skill, Friction, Audit, Issue, experiment assignment, grader observation, and eval observation records attached to a Run. Browser IndexedDB and PostgreSQL expire run-linked detail after a bounded 7-day window by default while retaining Run summaries for 30 days and compact Operational Value records for at least 365 days; the Go server's canonical Postgres schema expires the same run-linked tables independently from run retention on its own configurable window. Rich current Value evidence and collection health remain independent of Run-detail expiry. Expiring run-linked detail MUST NOT remove its retained Run or the Run's structural parents. See `specs/dashboard-data.md`, `specs/value.md`, and [Activity](activity.md).

## Rollout mode

The effective mode in which a campaign runs for an admitted target: `review`, `live`, or `unknown` when retained evidence does not identify the mode. Review mode directs safe outputs to a review destination; live mode requires explicit authority in the control repository's reviewed policy.

## Routing aggregate

The compact per-Run summary of model routing, materialized on the canonical Run during ingestion by the shared Dashboard Language query engine. It holds the run's routing state, pick, health and accounting coverage, recorded job outcome, baseline evidence, identifier-only problem causes, selection provenance and the final adaptive receipt fields. Canonical Run identity owns the aggregate, so a refresh replaces rather than appends it, and the Model routing page reads only these aggregates for its overview views. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## Routing level

The Model routing grouping of routed Runs by their recorded routing mode: Economy, Balanced, or Robust, reported as Unclassified when the mode is missing or unrecognized. The Value and spend view leads with all routed Runs, then the represented levels. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## Safe output

A declared, bounded way for a workflow to produce an external effect, such as creating an issue or dispatching a worker. See the canonical gh-aw definition of [Safe Outputs](https://github.github.com/gh-aw/reference/glossary/#safe-outputs).

## Selection provenance

The recorded source of a model-routing decision, kept as written on Audit records: `selectionSource` with its fallback tier and reason from firewall routing records, and `selection_source` from `model.resolution` records, which accepts only `router` or `tier_fallback`. A Run's source comes from its final proxy selection when one exists. Otherwise a resolved main resolution with `tier_fallback` yields `tier_fallback`, and a failed resolution yields `resolution_failed`, never tier fallback. Other cases stay unknown rather than being inferred. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## Self campaign

A campaign that runs only against its own control repository. Its orchestrator and workers set `self_campaign: true` on their `shared/control.md` import, which requires the target and any safe-output repository to be the control repository and uses the job-scoped `GITHUB_TOKEN` instead of a configured app or PAT. It does not enable a campaign, grant `live` mode, or bypass policy. See [Self campaigns](authentication.md#self-campaigns).

## Session archive

An independently default-off, private analytics store of approved complete unified-session traces, kept as immutable Parquet files (local DuckDB queries) or Blob objects (hosted ADX queries). It adds analytics without changing PostgreSQL schemas, canonical queries, ingestion, retention, or operational state, and cannot authorize collection or widen policy. See the [session archive specification](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive.md).

## Session query

The explicitly named `session-query` analytical operation over the private session archive, accepting only `language-version: "0.2.0"` and one closed Dashboard Language `query` over `archive-events` or an approved item source. It is not the generic `query`, accepts no SQL, scripts, cross-trace joins, or `PayloadJSON`, and must fail rather than clamp or emulate an unsupported operator. Local DuckDB and hosted ADX run it under the same bounded budgets. See the [session archive specification](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive.md).

## Standalone workflow

An agentic workflow that participates directly in CAO without a campaign, orchestrator, or worker. It imports shared control with the `standalone` role, declares its exact compiled workflow slug, and runs only when `control-plane.workflows.<slug>` admits it. It receives the same policy validation, bounded repository admission, and per-target mode and output routing as an orchestrator.

## Statistical runs

The `statistical-runs` source: a separate, bounded, lazy query projection that never replaces exact `runs`, retention, or linked detail. Selection runs inside the canonical storage query boundary, never ingestion, against a recorded logical UTC watermark. A cached Run-summary snapshot retains one frame across consumers; canonical revisions mark it stale until a demand-driven refresh is eligible. The configurable minimum rebuild-attempt interval defaults to five minutes. It draws a deterministic, seeded sample of terminal Runs from the seven days before the watermark, stratified by execution UTC date and outcome, and reports unavailability rather than exact-empty when no recorded clock exists or a sampling input limit is exceeded. Linked detail is not independently archived. See the Dashboard Language Data Specification, Section 5.1.1.

## Survival gate

The check an adopted effect must pass over the half-open post-adoption window `(acceptedAt, windowEnd]`. A human reversal, unknown-actor reversal, resource deletion, content removal, reopened decision, parent rejection, downstream failure, or loss of complete observation coverage prevents positive attributed Value. A reversal after the window is recorded as a post-window reversal and never rewrites a finalized result. See the [Value specification](https://github.com/githubnext/gh-cao/blob/main/specs/value.md#22-delivery-adoption-survival-and-attributed-contribution).

## Synthetic enterprise demo

The public Pages dashboard: a synthetic enterprise sample with no live services, not operational evidence. Its browser data worker generates raw samples on demand with CAO's single Go enterprise simulator (`server/internal/simulator/enterprise`) compiled to WebAssembly, then passes them through production normalization, canonical ingestion, Dashboard Language queries, and shared views. It publishes no operational SQLite snapshot or agent summary. See the [dashboard specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## Target repository

A repository enrolled for a campaign. A target can provide data and receive declared safe outputs, but does not run the control plane's workflows and does not declare live authority in its own files.

## Unified session

gh-aw's version-1 `usage/aw_session.jsonl` evidence for a run. CAO collection validates it against the run's execution identity and stores only a safe projection of allowlisted event metadata, never message bodies, prompts, or tool inputs and outputs. An available unified session replaces legacy MCP, firewall, and skill event projections for that run; when none exists, the legacy parsers remain in use. See the [gh-aw JSONL mapping specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-gh-aw-jsonl-mapping.md).

## Upstream Lean correspondence

Executable, revision-pinned agreement between CAO's session-archive graders and the upstream `github/gh-aw` Lean model. `scripts/verify-session-grader-lean.mjs` fetches the hash-pinned Lean files at a named upstream revision, compiles them unchanged, and compares their values and availability with the production DuckDB replay on synthetic sessions. It covers five built-in graders with full archive definitions, is not a general proof or ADX/Kusto parity check, and CAO ships no Lean sources. See the [session archive grader queries](https://github.com/githubnext/gh-cao/blob/main/specs/session-archive-grader-queries.md#upstream-lean-correspondence) specification and [ADR 22419](https://github.com/githubnext/gh-cao/blob/main/adr/22419-budget-aware-recurrence-and-pinned-lean-correspondence.md).

## Webhook gateway

An opt-in, disabled-by-default GitHub App webhook receiver and durable dispatcher that routes authenticated deliveries to explicitly approved workflow subscriptions in a control repository. It identifies sources and destinations by immutable IDs rather than names, and is separate from the dashboard collector's webhook endpoint. CAO rollout policy and gh-aw capabilities remain independent ceilings; the gateway grants no permission or target authority. See [RFC-033](https://github.com/githubnext/gh-cao/blob/main/specs/rfc-033-webhook-gateway.md).

## Webhook provider

A configured GitHub-compatible signer that a hosted or local dashboard receiver accepts on `POST /api/github/webhook`. The built-in `github` signer comes from `CAO_GITHUB_WEBHOOK_SECRET`, and additional providers come from `CAO_WEBHOOK_PROVIDERS` with their own secrets. Provider identity comes only from the single signer whose HMAC matches the raw body, never from a header or payload claim. Deduplication, retries and queued collection tasks are keyed by provider and delivery ID. A provider grants no enrollment, collection credential, policy or write authority, and the receiver accepts at most eight providers in total. See the [server ingestion specification](https://github.com/githubnext/gh-cao/blob/main/specs/server-ingestion.md#4-event-admission) and [ADR 22581](https://github.com/githubnext/gh-cao/blob/main/adr/22581-scope-webhook-receipts-by-signer-provenance.md).

## WebMCP

The generated, read-only browser tool interface that exposes each agent-facing dashboard page as one `cao_<page id>` tool, so a browser-based AI agent can discover and run dashboard pages the way an operator does. WebMCP tools are generated adapters over the same page definitions and query execution path as human rendering, so there is no second tool catalog to maintain; it is experimental and available only in browsers that implement the underlying API. See [WebMCP](dashboard-webmcp.md).

## Work queue

The `default` pool of the control repository's `work-queue` branch, its one work queue. SelfCare requests workers with the `enqueue_worker` safe-output tool; the trusted `enqueue_worker` job defers a worker that still has available or claimed Work, or an open pull request whose body carries that worker's `gh-aw-workflow-id` marker, and submits Work for the rest. A repository-local scheduled workflow that imports `shared/work-queue.md` and `shared/work-queue-schedule.md`, such as the LikeC4 architecture maintainer, submits its own Work from its scheduled run instead of running its agent. Trusted jobs dispatch, launch, bind and finish Work with gh-aw's JavaScript work-queue runtime from the gh-aw release pinned in `.github/workflows/cao.json`, through `.github/actions/work-queue`. SelfCare's `work_queue_maintain` job recovers abandoned runs. See [Operations](operations.md#queuing-and-resource-exhaustion).

## Work queue declaration

The explicit `work_queue` object in a repository's `.github/workflows/aw.json`, which the Work queue explorer and inventory read at the default-branch commit. A valid file with that object is `declared`, a valid file without it is `not-declared`, and missing or unreadable evidence is `unknown`. A ledger on the `work-queue` branch does not by itself imply a declaration. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md).

## Work queue explorer

The read-only, on-demand dashboard view that shows one repository's explicit work-queue declaration and its retained `work-queue.jsonl` ledger, served by `GET /api/v1/work-queue`. It reads the selected repository through its GitHub App installation, applies the declaration and ledger size limits, and returns `no-store` responses without caching or retaining the raw files. It neither replays nor mutates the queue. Hosted reads outside the control repository require viewer read access. See the [Work queue explorer ADR](https://github.com/githubnext/gh-cao/blob/main/adr/22875-read-work-queue-files-on-demand.md).

## Work queue ledger

The gh-aw protocol v6 `work-queue.jsonl` file retained on a repository's `work-queue` branch. Repository inventory keeps only aggregate counts and elapsed-time sums from it, never its payloads, claim effects or per-item records; a missing, invalid or broken chain is `unavailable`, never an empty queue. See the [dashboard data specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md) and the [ledger snapshots ADR](https://github.com/githubnext/gh-cao/blob/main/adr/22876-read-work-queue-ledger-snapshots.md).

## Workflow Value collection

The current bounded record of whether outcome measurement is registered and healthy for one exact repository and workflow filename stem. It carries the registration (`enabled`, `disabled`, or `unconfigured`), the latest decision and state (such as `never-captured`, `deferred`, `failed`, or `available`), and the last actual collector attempt, each with its own clock. It is retained independently of operational value evidence and does not itself measure outcomes, promote completeness or freshness, or authorize running a target workflow. See [Dashboard data model](dashboard-data-model.md).

## Worker

A workflow that receives one selected target and performs one bounded task for a campaign. Workers revalidate their control envelope and can only narrow the policy they receive. **Worker** is both the operator-facing and technical term; it is not synonymous with AI agent or engine because it describes the workflow's role. See the canonical gh-aw definition of [Worker Workflow](https://github.github.com/gh-aw/reference/glossary/#worker-workflow).
