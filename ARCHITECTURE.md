# Architecture

Central Agentic Ops (CAO) governs agentic workflows and runs them from a
central GitHub repository against an explicitly bounded repository fleet. This
repository is both the public campaign catalog and a source-managed control plane
used to develop and exercise campaigns and standalone workflows.

This document is a map of the stable system boundaries and source tree. The
normative contracts live under `specs/`; operator-facing explanations live
under `docs/`.

## System context

CAO separates the decision to run an operation from the mechanism that executes
it:

- **Catalog:** publishes versioned operation campaigns.
- **Control repository:** owns rollout policy, credentials, installed
  workflows, and workflow runs.
- **Target repository:** supplies source data and may receive a declared safe
  output. It does not run control-plane workflows.
- **GitHub Agentic Workflows (gh-aw):** compiles workflow sources and owns
  execution capabilities, limits, authentication, and safe-output mechanics.

```mermaid
flowchart LR
    Catalog["CAO catalog<br/>campaigns and workflows"]
    Control["Control repository<br/>policy and credentials"]
    Resolver["CAO policy resolver"]
    Orchestrator["Campaign orchestrator"]
    Worker["One-target worker"]
    Review["Review repository"]
    Target["Target repository"]

    Catalog -->|install reviewed release| Control
    Control --> Resolver
    Resolver -->|admit and narrow| Orchestrator
    Orchestrator -->|bounded dispatch| Worker
    Worker -->|review mode| Review
    Worker -->|authorized live mode| Target
```

The effective authority of a run is the intersection of reviewed CAO policy,
the dispatch request, worker ceilings, credential reach, and capabilities
compiled by gh-aw. No one input can widen another.

### Daily core-health priorities

Humans and agents should use the repository-local
[CAO Framework Health workflow](.github/workflows/cao-framework-health.md) and its
daily `[cao-framework-health]` report issues to track our main engineering
priorities: a consistent, stable, lean core whose documented guarantees hold
under behavioral and real-adapter tests, demonstrated through a bounded
operator experience rather than a framework-wide readiness score. The
[private-preview acceptance contract](docs/private-preview.md) is currently a
proposal, not approved launch scope. Reports lead with the pinned candidate,
supported journeys, blockers, owners and closure evidence. They distinguish
workflow source, installed/tested candidate and deployed revision; green CI at
`main` does not validate another release.

The supporting fixed component/claim register
covers authority and execution, acquisition, canonical storage, declarative
queries and presentation, operational state, hosting and access, distribution
and lifecycle, and accepted-outcome evidence.

Reports connect those claims to specifications, implementation, positive and
negative tests, exact-revision execution evidence, component churn and prior
snapshots. Convergence means fewer demonstrated contradictions, preserved or
stronger behavioral coverage and stable supported contracts without authority
or durability regressions, not simply fewer lines, quieter code or more PRs.
Reports use a standardized executive opening, journey scorecard and ranked
decisions, with component health, measured charts and technical evidence behind
progressive disclosure. Deterministic Actions artifacts preserve the contract
digest and collected observations separately from model judgments. Daily work
revisits changed evidence and unresolved blockers against a stable baseline,
not a repeated whole-framework audit. Required acceptance gaps cannot be
averaged away; excluded capabilities are not automatic preview prerequisites.
Missing or skipped evidence stays unknown; proposals and closed reports are not
accepted progress. Use the ranked next increments to guide bounded work, not to
justify a broad rewrite or another layer of infrastructure.

This observer reports priorities and gaps; it does not define architecture,
supersede normative specifications, certify enterprise readiness, admit a cohort,
accept risk, remediate, dispatch work or grant rollout authority. Human approval
and applicable existing release/assessment records remain independent. See
[daily framework health](docs/operations.md#daily-cao-framework-health) for
windows, collection limits and report lifecycle.

## Runtime flows

### Authority envelopes and operating patterns

CAO's authority kernel (`.github/workflows/shared/authority.mjs`) is independent
of workflow roles and orchestration topology. It resolves mode/target ceilings,
checks scope and validates versioned scoped grants. It performs no discovery,
GitHub requests, credential acquisition or workflow dispatch. Existing campaign
and standalone policy adapters use this same resolver while preserving their
legacy output contracts. Campaigns remain first-class, opinionated operating
patterns, not prerequisites for operation execution.

`operations.mjs` provides the direct-operation policy and gh-aw integration
adapter. An exact workflow slug under `control-plane.operations` can import
`shared/operation.md` and request an explicit target or JSON target set without
campaigns, workers, inventory cells or rollout configuration. Identity conflicts
with existing campaign/worker/standalone declarations reject. Multiple targets
are review-only with a common destination; live requires one `target_repo` and
target-bound compiled safe outputs.

The direct operation request, verified execution context and resolved envelope
are distinct contracts. Version 1 binds each scoped target/mode/destination
grant to the control repository, exact policy SHA, workflow reference, run and
attempt. Requests cannot provide verified context or execution capabilities.
The adapter re-resolves exact-revision policy and compares the admitted handoff
before preparing candidates; redirected, archived, disabled or incompletely
observed repositories block execution. Review destination privacy and scope
checks remain independent of target allowlists.

Required enforcement controls are versioned and fail closed when unsupported.
The envelope is neither a credential nor standalone proof of provenance.
Narrowing comparisons require independently verified inputs and cannot grant
delegation. Direct delegation, pooled allowances, runtime-loaded plugins and
additional execution backends are unsupported. Native gh-aw authorization,
credential reach, tools and safe outputs remain cumulative constraints.
See `docs/authority-envelopes.md` for the contracts and authoring example.

### Operation execution

1. A schedule or manual dispatch starts an orchestrator in the control
   repository.
2. `.github/workflows/shared/control.md` and its Node.js support modules load
   `.github/workflows/cao.json` at the exact workflow revision and resolve an
   effective run envelope.
3. The orchestrator discovers, filters, ranks, and selects repositories within
   that envelope.
4. It dispatches one worker run for each selected repository.
5. Before activation, each non-debug dispatched worker verifies its correlation run and
   attempt through the control repository's Actions API. The run must be the
   campaign's orchestrator workflow. Its single unexpired
   `cao-control-precompute` artifact must bind that run, attempt and commit,
   record an authorized and ready selection at the same policy revision, list
   this worker as eligible, and include the dispatched target among its
   candidates with a sufficient mode ceiling. The worker revision must equal
   the orchestrator revision or descend from it without changes to policy, the
   worker workflow or shared control. Admission and precompute independently
   enforce these checks; unavailable, ambiguous, divergent, behind or
   truncated evidence denies. Revision comparisons with 300 or more changed
   files are treated as truncated.
   The worker then analyzes only that target and emits only declared safe outputs.

Orchestrators decide rollout and selection; workers are independent,
single-target enforcement points.

SelfCare replaces step 4 with the repository work queue, the `work-queue`
branch of the control repository. Its agent requests workers only through the
`enqueue_worker` safe-output tool. The trusted `enqueue_worker` job checks each
request against the orchestrator's precompute artifact, skips workers that
still have available or claimed Work or an open pull request carrying their
`gh-aw-workflow-id` marker, submits one Work per remaining worker
with the standard dispatch envelope of the orchestrator run as its payload,
then dispatches the default pool and launches one worker run per Dispatch.
The `work_queue_maintain` job of every activated SelfCare run releases
Dispatches whose runs ended unfinished and launches pending Work. A
queue-launched worker revalidates its envelope as usual; trusted jobs bind its
run before the agent and record
its outcome after it. Every queue write goes through `.github/actions/work-queue`,
which runs gh-aw's JavaScript work-queue runtime from `github/gh-aw-actions/setup`.
The action pins that setup action by commit SHA, at the release named by
`gh-aw-version` in `.github/workflows/cao.json`, and a contract test keeps the
SHA equal to that release's `.github/aw/actions-lock.json` entry. No agent job
holds a queue credential.

This is the control repository's one work queue, its `default` pool. A
repository-local scheduled workflow joins it by importing
`shared/work-queue.md` and `shared/work-queue-schedule.md`: its scheduled run
submits one Work for itself instead of running the agent, and the queue
launches it as a bot-dispatched run carrying only the queue assignment. The
LikeC4 architecture maintainer runs this way.

A standalone agentic workflow may instead import shared control with
`role: standalone` and its exact `workflow` slug. It declares no campaign or
worker and needs no campaign record. `control-plane.workflows.<workflow>` owns
its enablement, mode, optional `max-mode` ceiling, target modes, repository cap,
and rollout percentage. Admission verifies that identity against the actual
compiled workflow reference, loads policy at the exact workflow SHA, and checks
API capacity through the same admission path as campaigns. Precompute reuses
bounded inventory, deterministic cells and batches, excludes archived/disabled
repositories, and admits a deterministic subset capped by repository count and
rollout percentage. Each admitted repository carries its own effective mode and
output destination. The workflow performs its mission directly on that set;
it cannot discover extra targets or dispatch more work. No orchestrator or
downstream workflow inventory is required. Missing inventory evidence fails
closed. Credential reach and safe-output capabilities remain declared by gh-aw;
CAO does not expand them for fleet execution.
Bare setup rejects policies with declared standalone workflows or direct
operations before changing scope or authentication, just as it rejects declared
operational campaigns.

A local debugger may manually launch one worker in request-only `debug` mode.
Admission verifies a human `workflow_dispatch` sender with current write access
to the control repository, retains policy scope, enablement, and limits, and
rejects dispatcher-envelope inputs. The target and proposed-output repository
must match; precompute records the debugger actor and empty dispatcher
correlation. Shared control forces gh-aw safe-output staging and suppresses
automatic activation/failure issues. Debug grants no live authority and cannot
be persisted in policy or selected by an orchestrator. GitHub cannot attest
local CLI origin; repository-memory staging remains owned by gh-aw.

### Activity, computations, and dashboard data

CAO Activity is a separate evidence pipeline. It supports observability but
grants no rollout or write authority.

```mermaid
flowchart LR
    Logs["gh aw logs"]
    Shards["Bounded JSONL shards"]
    Runs["Compact run-information shards"]
    Records["Detailed domain, tool, audit, and issue shards"]
    Publisher["Read-only operational artifacts"]
    Sample["Synthetic enterprise raw samples"]
    Normalize["Production normalization and demo build"]
    Worker["Browser data Web Worker"]
    IndexedDB["IndexedDB projection"]
    Postgres["Postgres dashboard entities<br/>production hosted profile"]
    Redis["Operational caches, queues, sessions<br/>Postgres default, Redis opt-in, or process memory"]
    Query["Dashboard Language queries"]
    GoServer["Go HTTP(S) query server"]
    GitHub["GitHub / gh-aw<br/>authoritative state"]
    Relays["Optional GitHub-compatible webhook providers"]
    Compute["Versioned computations<br/>bounded insights"]
    HostedValue["Hosted Operational Value<br/>reviewed adapters"]
    Results["Materialized computation results<br/>generation-scoped"]
    UI["Shared declarative dashboard views"]
    CLI["cao CLI and agents"]

    Logs --> Shards
    Shards --> Runs
    Shards --> Records
    Runs --> Publisher
    Records --> Publisher
    Sample --> Normalize --> Worker
    Worker --> IndexedDB
    IndexedDB --> Query
    Publisher --> GoServer --> Postgres
    GitHub -->|"webhooks + rebuild input"| GoServer
    Relays -->|"signed webhook hints"| GoServer
    GoServer --> Redis
    Postgres --> GoServer --> Query
    IndexedDB --> Compute --> Results --> Query
    Postgres -->|"bounded repository-scoped<br/>Dashboard Language queries"| HostedValue
    HostedValue -->|"revision-checked canonical publication"| Postgres
    Query --> UI
    Compute --> CLI
```

The legacy Actions Activity publisher, dashboard artifact builder, local Value
workflow, component manifests, and shared cache are removed. Hosted collection
uses the authenticated Go server. Local analysis accepts explicitly prepared,
checksum-verified normalized JSONL artifacts for PostgreSQL ingestion; it never
discovers a legacy dashboard bundle or bootstraps empty operational evidence.

Production uses the same-origin Go/PostgreSQL host. Local development uses the
same Go handler, PostgreSQL adapters and declarative views. Pages is only a
synthetic enterprise demo: raw samples generated on demand in the browser by
CAO's single simulator, the Go enterprise simulator
(`server/internal/simulator/enterprise`) compiled to WebAssembly
(`server/cmd/cao-simulator-wasm`), pass through production normalization, canonical ingestion, worker queries, and the
same views. It has no real-data input option, SQLite download, agent summary, or
live services. Its declarative **Synthetic enterprise demo** Overview callout identifies
the evidence. Synthesis, ingestion, persistence, and queries run in a
dedicated Web Worker, in bounded batches rather than downloading a pregenerated
enterprise snapshot. The sample contains 1,000 repositories, exactly 5,000
runs, three campaigns, and 4,000 installed agentic workflows across all
repositories. A log-normal activity distribution allocates the run budget with
at least one run per repository. Fleet inventory is ingested first, followed by
seeded, activity-weighted sampling without replacement. Randomly positioned
coverage reservations put every repository into the first 3,000 runs, while
busier repositories can recur naturally in partial results.
Raw activity is normalized in batches of at most 100 runs.
Four-word repository names come from a predefined 256-word safe vocabulary through
a collision-free 32-bit permutation. Workflow display names vary across 64 safe
labels while keeping inventory, run, and Value identities aligned. A small
three-day-old coverage cohort guarantees 128 distinct blocked `.invalid` domains
in retained firewall evidence; remaining blocked activity is probabilistic.
Value batches retain daily backlog facts in evidence packets and emit two
weekly native observations per workflow, so the full fleet can compare
adjacent snapshots within the browser's bounded measurement read.
The Value query ranks assessments and resolves predecessor IDs before joining
reference fields for the latest assessments only.
Completed samples are reused within the same UTC day. A new day or incompatible
generator/schema resets only the scoped demo database before regeneration, so
regenerated runs cannot inherit stale outcomes or aggregate receipts. Interrupted
samples resume committed inventory, installation, and activity batches.
The demo source namespace remains under `demo-data/`, not the former
root `payload-hashes.json`; browser storage keys carry `synthetic-demo` and
service-worker caches use `demo`. Changing data URLs as well as storage keys
prevents old same-origin service-worker responses from supplying real evidence.

PostgreSQL and IndexedDB remain independently rebuildable projections, not sources
for one another. Compacted run-information shards load before detailed records;
browser ingestion fails closed rather than falling back to raw Activity JSONL.
Actions and explicitly
selected static Operational Value
reconstruction use the rebuildable PostgreSQL projection. A collector-enabled
hosted server instead runs the same reviewed JavaScript metric definitions
against one repeatable-read, exact-enrollment PostgreSQL revision through the
production Dashboard Language SQL boundary. It does not create, copy, open, or
ingest an intermediate PostgreSQL database. Completed observations replace the
canonical `operationalValues` collection under the namespace writer lock with
an expected-revision check; the accepted JSONL is mirrored only for cold-start
lake recovery and is never the hosted computation input. The hosted Go server
ingests the operational
dashboard artifact into Postgres, keeps database credentials server-side,
compiles hosted Dashboard Language queries to parameterized SQL in the
request's repeatable-read transaction, and returns
only canonical or explicitly registered bounded runtime-source query payloads
to the browser. Operational state is accessed through typed contracts in
`server/internal/operational/`, with PostgreSQL as the default adapter and a bounded,
volatile memory adapter for an explicitly acknowledged single-process server.
The PostgreSQL operational adapter implements durable
deployment-scoped services in separate `cao_operational_*` tables. Operational
adapters never store dashboard entities or execute dashboard queries.

The independent `statistical-runs` query projection selects a deterministic,
seven-day, date/outcome-stratified sample from the current canonical snapshot.
Selection belongs to the data worker and server storage boundary, before
consumer predicates, with separate backend capacities and explicit frame/weight
metadata. It does not change exact sources, retention, or Operational Value.
The Models & Agents composition chart describes sampled observations rather
than population shares; its cost/token summaries continue using exact retained
runs. Sampling is a lazy query projection, never part of canonical ingestion.
The worker and PostgreSQL adapter cache bounded sampled Run summaries, their
structural context, membership and frame as one consistent snapshot. Rebuilds
are single-flight and demand-driven, with a configurable minimum attempt interval
defaulting to five minutes. Ordinary canonical revisions mark the sample stale
without bypassing the throttle; unchanged revisions reuse it indefinitely.
PostgreSQL uses `CAO_STATISTICAL_REFRESH_INTERVAL` (for example `5m`); its cache
and throttle are local to one Store/process, not a deployment-wide lease.
Failures consume the attempt interval and remain explicit. Cached summaries retain
their original evidence revision and weights. Linked detail is not independently
archived: queries read retained detail only at the sample's canonical revision,
otherwise report it unavailable. Active subscriptions recheck dirty samples
after the refresh interval; idle ingestion never starts sampling. Enrollment
withdrawal invalidates cached evidence immediately. Restart discards the cache.
The former private sample tables are no longer populated or queried by this path.
Hot eviction and daily aggregates from the three-tier proposal remain separate
work; lazy sampling does not reduce canonical storage or shard downloads.

The Go server is the unified local and hosted dashboard serving runtime.
Self-contained builds embed the complete built site and declarative query/MCP
resources through `server/internal/dashboardassets/`; serving defaults to those
immutable resources. An explicit `--site` selects a disk-backed build for local
iteration, without fallback to embedded assets on disk errors. Both resource
modes use the same authenticated handler and server-side query bootstrap.
Data snapshots, policy, credentials, and hosted storage remain external inputs.
`npm run dev` and `npm run dashboard:local` build the site and invoke `serve`
against explicitly configured PostgreSQL storage; `serve-hosted` retains the reviewed
PostgreSQL/OAuth host. Explicit `serve-pages` serves a prepared synthetic Pages
artifact unchanged, including repository base paths, so the browser exercises
IndexedDB rather than the hosted HTTP backend. The local Pages preparation
command, `npm run dashboard:pages:build`, builds the Dashboard and its browser
synthesizer without pregenerating sample evidence. Browser synthesis uses
production normalization and canonical ingestion. The builder accepts no
operational snapshot input and publishes neither data shards, SQLite nor agent summaries.
`npm run dashboard:pages` remains a demo-only preview. Daily `docs.yml` builds
refresh the demo independently of operational collection or artifact freshness.

This removes live-data Pages publication and implicit public snapshot acquisition,
not the IndexedDB, Web Worker, service-worker caching, or cross-adapter conformance
cost. Those paths still require isolation, recovery, quota, cancellation, and
semantic-parity testing. Bounded operational artifacts remain necessary for
authorized local analysis and hosted ingestion.

Changing source alone does not scrub an old deployed Pages site or browser
cache. Rebuilding and redeploying Pages replaces the current site artifacts;
operators must separately address historical deployments, downloaded copies,
and exposure. Existing browser real-data databases are unused disposable state.
The demo must not automatically delete databases or caches outside its scoped
namespace; operators can explicitly clear the affected site's legacy storage.
There is no standalone Node dashboard CLI, admin server or process replacement.
The plugin contributes read-only Dashboard Language query and specification tools.
It registers no canvas, requests no GitHub credentials, and starts no dashboard
or command executor. Operators run `gh cao dashboard`
and use the private browser URL. The native CLI owns acquisition, managed
PostgreSQL, and scoped maintenance after dashboard confirmation; the Go server
owns command admission, durable queue state, output, and cancellation.
The Node authoring host, canvas adapter routes, preview reload socket, and local
quota helper are removed. Hosted execution retains its separate reviewed
authentication, admission, and worker contracts.

The focused `CLICommandQueues` / `CLICommandQueue` operational service contracts
also provide PostgreSQL-backed command storage through `OperationalServices.CLICommands`.
This is separate from the collection task queue and does not enable hosted
command execution or replace the local PostgreSQL executor. PostgreSQL stores
queue policy, command history and ordered output in namespace-isolated
`cao_operational_cli_*` tables under protected-state budgets. Database-time leases
and monotonic ownership fences reject stale writers; lease loss retains
uncertain execution claims and blocks new starts until explicit operator
reconciliation. Cancellation and deadlines do not release an execution slot
before subprocess settlement. Bounded maintenance removes only fully expired
terminal UTC weeks and their output. Memory and Redis do not advertise this
restart-durable capability.
The HTTP and MCP query boundary uses a disposable cache-aside layer for
expensive queries with compact output. SHA-256 query identities include the
definitions, parameters, pagination, schema, and current authorization class,
not ingestion revisions for ordinary queries. Value-evidence-dependent queries
also key by the current canonical revision so publication is visible when
subscriptions refresh. Each entry has a fixed five-minute lifetime; ingestion
and data egress do not renew it. Redis-side atomic expiry and
oldest-first eviction bound both allocator-reported result/index memory and
entry count without changing global Redis eviction policy or touching sessions
and queues. Cached payloads retain their original evidence revision and
evaluation time; cache hits report no fresh query-plan work.
All Redis server profiles also have a configurable whole-node Redis memory-pressure
budget, defaulting to 200,000,000 bytes and capped at 80% of provider-reported
`maxmemory`. Providers supporting scripted memory introspection use atomic
query-result, marketplace, and repository-memory admission and reserve outgoing
allocation before serving cache hits. Providers prohibiting that introspection
explicitly disable disposable-cache admission and serving rather than spend
independently sampled headroom; protected storage stays enabled. Startup and
cancellation-scoped 30-second maintenance use provider-compatible pressure
measurement and one namespace-scoped cursor pass to reclaim only disposable
caches. Final pressure reporting always refreshes the memory evidence.
Sessions, queues, quota state, revocation retries, and other namespaces remain
protected. Unreclaimable operational pressure fails startup or is reported by
running maintenance; cache writes decline admission rather than widening the
budget or changing Redis configuration. The budget is not a process-RSS or
persistence-disk cap and cannot bound protected-state growth by cache eviction.
Its local mode remains loopback-only. Its ordinary host-neutral mode uses
GitHub OAuth and explicit organization or team authorization, verifies and
deduplicates GitHub-compatible webhooks, and atomically replaces the current
Postgres sources and state. Direct GitHub and configured third-party signers
share one endpoint and listener service. The unique matching signing secret
identifies the provider. Delivery receipts are provider-scoped, and queued
work keeps the originating provider and delivery ID. These hints never replace
authenticated GitHub acquisition or grant enrollment or dispatch authority.
`server/spec/storage.tsp` owns the fresh-only physical
Postgres contract. Its emitter generates the standalone
`server/internal/postgresx/schema.sql` and matching Go column bindings.
Canonical collections map one-to-one to entity tables containing only
query-consumed fields and identity/storage keys. Scalars use native SQL types;
required structured fields use entity-owned relational child values, not
JSON, JSONB, or serialized row documents. Scalar entity rows are never duplicated
in generic source storage. Compact presence bits preserve missing versus null.
Safe-output delivery and adoption use one compact `output_lifecycles` canonical
entity per successful result, keyed to the producing Repository, Workflow and
immutable Run identity but retained independently of run detail. It records
delivery, adoption, rule, provider provenance, and observed reversal/survival
facts for every workflow without computing Operational Value. Activity evidence
reconstructs delivery; hosted exact-object reads enrich supported dispositions.
The private acquisition outcome table is bounded repair/replay state, never the
dashboard authority, and `operationalValueEvidence` remains a separate consumer.
Operational Value evidence retains one bounded current packet per target
repository, workflow and frozen contribution metric/version. Its acquired
contract, output, acceptance, lineage, independent snapshot, quality and
coverage facts are typed relational children, replaced atomically with their
packet and retained independently of seven-day Run detail. The single
`operational-value-evidence` logical source only normalizes those facts.
Retained source identity materializes observed Repository and Workflow parents,
never registration or activation; packet cutoff/capture provenance supplies
source metadata without asserting complete coverage or current freshness.
Counts, comparisons, movement and report presentation remain declarative
queries; importing evidence grants no target authority and navigation never
acquires evidence.
Separate `workflowValueCollections` records retain reviewed registrations and
bounded collection decisions through the same producer, normalization and
browser/PostgreSQL paths. Decisions do not advance actual-attempt,
accepted-capture or evidence-cutoff clocks. Declarative Value queries expose
enabled, disabled and unconfigured health before a first report; stale/conflicting
decisions and regressed attempt history fail closed.
Explicit `gh cao value publish` writes one validated original packet through
administrator-only `POST /api/v1/value` into PostgreSQL. The namespace writer
lock serializes publication with snapshot replacement; typed ownership metadata
preserves the packet, fact children and required observed parents across
replacement, without another canonical copy. Exact retries preserve the revision;
older/conflicting captures, frozen-contract drift and immutable-history rewrites
fail. Hosted publication requires fresh administrator OAuth assurance and CSRF;
loopback PostgreSQL uses its existing bearer capability. SQLite and static Pages
have no direct-publication endpoint. Upload never executes or registers code.
Recurring acquisition requires reviewed registration for an exact repository and
workflow under `control-plane.campaigns.activity.workflow-values`. After the
frozen function and bounded collector pass verification, the skill stages that
registration automatically with `value enable --if-absent`, preserving existing
registrations and explicit `enabled: false` disables. Mere function presence
never grants execution authority. Reviewed local collectors and policy deploy
together. Remote collectors also declare a reviewed request ceiling.
Missing enforcement, insufficient capacity and exhaustion fail closed without
replacing accepted evidence. Optional hosted App collector
deployments turn verified issue, pull-request, completed-run and default-branch
push deliveries into durable, debounced repository Value invalidations; an
independent daily sweep repairs missed deliveries without treating a webhook as
accepted-outcome proof. A bounded worker intersects reviewed registrations
with current enrollment and frozen cadence, confines the collector to the
exact repository, and enforces shared resource-specific installation quota
before forwarding GitHub API calls. Unknown quota, changed policy or scope,
incomplete evidence and failed acquisition retain the previous capture. Only
validated original packets are published atomically in PostgreSQL; private
proof and per-pair API, time and byte costs survive refreshes and are erased
on withdrawal. Explicit snapshot ingestion does not provide inbound webhooks. Due
collectors run
only within effective collection scope and frozen cadence. They continue from
the retained proof/cutoff, reuse immutable receipts, merged implementations,
snapshots and Git measurements, and refresh only the new discovery/source
interval plus required mutable lifecycle evidence. Failed refreshes retain the
previous capture without reporting a fresh success or zero. Disabling collection retains history.
No dashboard navigation, report upload or workflow discovery creates an opt-in,
and no per-workflow schedule or model call is introduced.
The optional Go ADX add-on (`server/internal/adxingest/`, documented in
`server/ADX-INGEST.md`) exports bounded snapshots of already retained completed
canonical sessions through a neutral `sessionexport.Reader`. PostgreSQL reads
one exact-scope Run and its observations in a repeatable-read transaction,
closed before destination I/O. This is not transactional capture of every
intermediate publication. One immutable approved pending projection/cursor lives
in existing protected operational state, not a second canonical store or queue
platform; oversize/expired delivery records explicit bounded gap summaries.
The existing OAuth host owns one confirmed exporter replica and its
cancellation/drain lifecycle. Default-off means no destination client, token,
worker, capture/state activity, extra GitHub acquisition or changed retention.
The free-compatible destination uses direct streaming HTTP, explicit Entra app
credentials, six typed tables and exact visibility checks before ready-version
publication; curated KQL deduplicates retries and corrections. It does not require
Blob, Event Hubs, ARM provisioning, materialized views or paid ADX features.
`server/spec/adx.tsp` owns the closed data model and canonical source mappings;
the repository-owned emitter generates Go projection metadata and embedded
operator KQL together. Server-spec checks verify reproducibility and canonical
field/type compatibility. No new PostgreSQL schema or HTTP operation is added.
Enablement requires exact repository scope and destination/data suitability
approval. Independent bounded retries, capacity checks, gaps and degraded status
never make dashboard/collection readiness depend on ADX. Static Pages, local
Local bearer profiles, volatile state and per-request workers do not export; v1 does not
propagate deletion/withdrawal or promise physical purge or full-session coverage.
ADX is derived analytics, never enrollment, rollout, billing or query authority.
The local HTTP simulator validates delivery, not Kusto execution or real free
capacity/permissions.

The separately default-off unified trace option (`server/internal/adxtrace/`,
`server/ADX-TRACES.md`) reuses co-resident collection's existing usage-artifact
visit before lossy normalization. A staged metadata cache is committed only
after durable approved trace admission; uncaptured attempts remain eligible
for reacquisition within the same authorized scope. No raw trace content enters
canonical PostgreSQL, public shards or dashboard IndexedDB. A closed versioned
content policy, universal rights/content approval and redaction precede private
durable capture. One file-locked worker uses an operator-verified owner-only
durable spool, atomic fsync-backed ledger, immutable multipart trace versions,
bounded 1 MiB streaming batches and exact deduplicated digest verification before
ready manifests. `server/spec/trace.tsp` owns the additional nine-table contract
and generated Go/KQL. Direct streaming and credentials reuse the existing client;
capacity is configurable without different content models by destination tier.

Full capture or frozen closed-day whole-trace probability sampling retains the
same approved evidence. Frames describe observed acquired repository/run-attempt
cohorts, not complete upstream populations; preserve cutoff, eligibility/source
gaps, N/k, probabilities, weights and delivery readiness. Corrections, late
arrivals, withdrawal and local evidence expiry invalidate frames without refill.
Recorded episode/hop lineage is preserved, never inferred from time; harness
and historical compiled configuration are not inferred from engine IDs or head
SHAs. Curated KQL reconstructs verified ordered JSON and produces evidence-backed
investigation candidates, not causal/savings claims. Offline dataset export
requires separate training-use approval, labelled evidence, tool-schema binding,
source/transform lineage and grouped splits; excludes reasoning by default and
never trains or replays tools. Withdrawal blocks replay, removes private local
content and queues newer destination tombstones and dataset invalidations;
physical purge/backups/external copies require operator reconciliation.
Separately approved, default-off episode/outcome export reads bounded exact-run
canonical PostgreSQL snapshots through `sessionexport.MiningReader`, without new
GitHub acquisition. A source namespace is frozen in the ledger; selected-attempt
membership, exact Audit/output URL provenance and original clocks remain explicit.
Unknown output attempts are not inferred from a selected trace: only approved
correlated successful creation-tool results can attest the same exact URL.
One fair bounded polling/delivery loop persists independent mining versions and
freshness heartbeats, verifies declared fact counts and invalidates mining/dataset
readiness on correction, source loss, expiry or withdrawal. Unrelated canonical
revisions do not rewrite traces or invalidate semantic dataset lineage.
Outcome datasets pin the mining version, cutoff and rule, independently reviewed
quality, exact attempt and mined episode/output split bindings. Lifecycle
disposition is not correctness; partial scopes and run-attempt sampling do not
establish complete episodes or unbiased episode/output rates.
Static, snapshot-only, admission-only, standalone collect/backfill and
per-request hosts cannot capture traces. Destination failures cannot authorize
collection, widen policy or replace ordinary dashboard readiness.

The independently default-off Parquet session archive
(`server/internal/sessionarchive/`, `server/internal/sessionarchiveblob/`,
`specs/session-archive.md`, and `server/SESSION-ARCHIVE.md`) adds private full
approved analytics without changing canonical PostgreSQL schemas, queries, ingestion,
retention, or operational state. It reuses the existing approved `adxtrace`
projection and the authorized pre-normalization acquisition visit. Local
PostgreSQL history namespace access is limited to snapshot-declared repositories and does not
start collection; co-resident hosted workers supply only enrolled authorized
repositories. Archive scope
further narrows those visits. Multiple enabled destinations intersect admitted
metadata-cache membership and fan out capture/withdrawal without another
collector. Failed admission cannot commit an acquisition-cache skip.

The fresh archive event contract is version 3, independently of native ADX
trace version 1; version 2 data is unsupported. TypeSpec owns original scalar bindings, nullable bool/real/
integer columns, physical string values and presence/null/invalid metadata;
approved structured evidence remains on its original event in `PayloadJSON`.
Projection occurs after closed approval/redaction and binds the preservation
transform and Parquet version into immutable identity. Explicit approval can
retain provenance `attemptId`/`startupAttemptId`, but grants neither additional
content scope nor collection authority. Whole top-level data-subtree approvals
retain their actual nested privacy scope. Original tool, usage, retry, receipt
and trajectory observations remain separate and ordered; no scores,
reconciliation, guard labels or inferred state identities are stored.

There are no old-schema readers, legacy adapters or in-place migrations.
Fresh schema/destination provisioning requires new reviewed acceptance because
the archive contract version and `EventSchema()` bind both legacy and native
acceptance. Old contents,
registrations, withdrawal obligations and source-epoch fences are not erased
or bypassed by that contract change; storage retirement is separately scoped.

One private durable owner stages approved complete traces, converts explicit
TypeSpec-generated logical rows through the DuckDB v2.0.0-or-newer CLI (CI-pinned by checksum)
into packed immutable Zstandard Parquet, verifies counts/order/integrity, and
publishes exact projection membership through fenced generations. Local
filesystem generations use locking and durability barriers; hosted generations
use a Blob lease, immutable objects/manifests and conditional active publication.
Staging acknowledgement follows durable publication, never merely conversion
or upload. Query readers pin generations; corrections replace active
membership, while withdrawal/authorization loss overrides pinned access and
preserves bounded replay fences. Retention and recovery grace are independent
of disposable source caches and dashboard detail; logical exclusion is not
physical erasure. Publisher retries, maintenance and shutdown belong to the
existing server's tracked lifecycle, not PostgreSQL archive state.

An explicitly selected native hosted producer instead writes and verifies
bounded Zstandard Parquet in Go memory from the generated logical event schema.
It uses the same Blob lease, immutable-object reservations, manifests, replay
fences, reader horizons and conditional pointer publication, with metadata-only
admission receipts and no POSIX cache, process lock, DuckDB or other subprocess.
Only complete durable publication acknowledges an exact-attempt capture;
unacknowledged input remains eligible for authorized reacquisition. Its
destination acceptance binding is distinct from legacy DuckDB acceptance.
Native server selection additionally requires an explicit PG-backed source
privacy authority (`sessionarchive.NativeAuthority`). Its bounded metadata-only
registration/withdrawal outbox is enlisted in source enrollment transactions,
not used as a physical archive catalog or content store. Dispatch-time source
epochs fence admission; source-tagged Blob membership and locked final-delivery
authorization deny withdrawn/old epochs immediately at the committed PG
boundary. Blob cleanup remains independently retried, with permanent source
tombstones and conservative physical retirement. This is not a cross-backend
transaction: failed or stale publication cannot acknowledge acquisition, and
pending cleanup cannot authorize old content after reenrollment.
The boundary does not activate the distributed collector or permit multiple ADX
exporters. Native collector selection remains fail-closed pending real PG
enrollment/read-lock/outbox composition, Azure acceptance, and the complete
integration gates. Native ADX trace tables remain an independently selected
version 1 physical contract; their approved-evidence identity now binds the
`cao-approved-events-v3` transform and omission metadata. The transform also
binds the native spool fingerprint: incompatible existing ledgers fail closed,
rather than being silently skipped or automatically migrated.

Local trusted queries read authorized Parquet directly without persistent
DuckDB event tables. Hosted trusted ADX queries require verified external-table
layout, exact pinned object hashes and active membership before operations,
and real Azure conformance bound to the destination; simulated protocol success
does not authorize query activation. Existing HTTP authentication is necessary
but insufficient: explicit full-trace-read approval and an exact hosted-reader
allowlist with fresh existing strong-authentication assurance gate the private
timeline/summary and analytical `session-query` endpoints. The shared JSON
analytical profile validates to a typed backend-neutral plan, with separate
DuckDB SQL and ADX KQL lowerers and generated field/capability discovery.
Exact counting, deterministic ordering and disclosed top-N selection have
shared semantics; ADX retains its tighter 4096-row output ceiling and source
privacy fences. Unsupported operators, unavailable exact engine functions, and
resource failures are explicit, never cross-backend fallbacks. Real destination
acceptance independently binds the additional analytical plan version, without
changing capture acceptance or native privacy-ledger destination identity.
The `0.2.0` analytical profile adds filtered numeric reducers, original-sequence
first selection, generated field-state predicates and bounded post-aggregate
scalar expressions, plus row-level compute, trace-bound
`previous`/`row-number` windows and structured-family state predicates, which
both backends advertise after real Kusto accepted their lowering. Four separate reviewed usage queries preserve per-trace
proxy-presence precedence, completeness, duration fallback, and distinct rebuild
versus context overflow behavior. They produce qualified recomputed values,
not persisted scores, recorded grader observations or acquisition proof.
Only typed promoted fields and generated state metadata are reducer inputs.
Pinned upstream comparison runs the complete definitions on real DuckDB;
real Kusto replay and live external-table acceptance remain explicit separate
gates. Previous analytical acceptance cannot grant the new profile.
The server-only `cao_session_query` MCP tool uses this archive contract,
separately from `cao_query` and the canonical dashboard catalog. It preserves
the additional trace-read grant, backend acceptance, exact repository scope,
and withdrawal-aware reader through SDK serialization and final HTTP delivery.
Actions or administrator access alone cannot authorize it. The standalone
canonical-snapshot MCP server and browser tool manifests do not expose it.
Responses recheck authorization, are bounded to
8 MiB/10000 rows and 30 seconds, and never expose arbitrary SQL/KQL, paths,
credentials, or caller-selected generations. Existing dashboard query backends,
frontend and native ADX profiles are unchanged. Persistent single-owner hosts
are required; ephemeral/per-request hosts and distributed ownership
are unsupported. Sampling without existing frozen membership, compaction,
arbitrary queries, training and new acquisition remain deferred or fail closed.
The ADR remains proposed pending its independent local/hosted acceptance gates
and representative capacity evidence.

Owner-run bootstrap initializes this schema and its UTC daily partitions; runtime
opens and validates provisioned state without DDL. Daily owner-run maintenance
keeps historical, current, and 14 upcoming days provisioned, expiring only
complete days at each configured retention cutoff. Weekly layouts require a
fresh canonical schema rebuilt from authoritative inputs without removing
operational audit/queue state. A fixed schema-qualified
ANALYZE capability preserves ingestion statistics without runtime ownership.
Publication refreshes native estimates before daily reconciliation and integrity
checks. Counts, evidence clocks, and capacity accounting use source-local plans
to avoid planner amplification across the daily partition horizon.
Snapshot publication pipelines independent deletion, evidence-clock, count, and
quality statements within its existing transaction, retaining separate SQL plans.
Database telemetry counts individual statements and times each pipelined batch
as one operation rather than inventing per-statement execution durations.
Unchanged ingestion checks publication identity without counting sources, then
curates audits under the namespace writer lock and reads the resulting counts once.
Invocation preservation stages structural and conclusion dependencies only when
the locked namespace actually contains retained invocation Runs. This optimization
does not change the full-snapshot replacement contract or bypass native integrity
checks.
Explicit Run-bundle publication uses a separate bounded contract after the first
authoritative snapshot: typed staging and UPSERTs affect only accepted Runs,
their source-owned children and supplied structural parents. Coverage controls
replacement versus enrichment; attempt, observation and shared-parent version
fences reject stale or conflicting evidence. Full reconciliation establishes a
local-clock epoch, preventing old sidecars from reapplying afterward.
Revision-qualified private accounting locates Run partitions and retains source
counts, ordinals, evidence clocks and expanded-byte footprints. Independent
writers invalidate that acceleration state; authoritative rows reconstruct it.
Daily reconciliation, curation and native ANALYZE are scoped to affected keys or
sources, while capacity ordering still scans compact namespace receipts.
Run-bundle publication marks cached statistical summaries stale without rebuilding
them; sampling remains demand-driven rather than an online reservoir. Independent
admission and conclusion writes retain their stale-sample behavior. The local
collector explicitly negotiates
`run-bundles`, verifies its fixed manifested sidecar and all recovery shards, and
keeps initial/final full reconciliation. It still writes a complete disk snapshot.
The new private bookkeeping requires freshly provisioned canonical storage.
Canonical snapshot, admission, and conclusion writes enforce the same
namespace-local Run-subtree capacity boundary: 200,000 rows per Run-owned source
and 256 MiB of combined logical typed-row bytes. After daily-count reconciliation,
oldest complete subtrees are removed atomically, preserving newest evidence,
structural inventory, independent Operational Value, and operational state.
Execution status does not pin canonical detail; durable operational state
remains independent. An oversized newest subtree fails the write without
changing the published revision.
Eviction marks source coverage partial and invalidates full-population sampling
weights. This is not a physical disk/RSS cap or the full three-tier proposal.
Bootstrap performs no legacy conversion or
backward-compatible import. There are no persistent Postgres generations.
The additive daily run-count projection, compact contribution receipts, and
state in `specs/dashboard-data.md` §72.2 are the only persisted derived-projection
exception; other daily metrics and computation results remain request-scoped.
Redis remains reconstructable
operational state, not an entity
authority. The same server binary provides a read-only diagnostic check-up
that inspects the runtime, Redis operations, Postgres canonical state and
integrity, query definitions, and the optional collection profile. It
produces stable check identifiers as text or versioned JSON, never contacts
GitHub or mutates either store, and requires deep mode to read every source.

Server construction independently resolves an app server target module and an
operational backend (and, for Redis, a declarative provider module), then composes their provider-agnostic
capabilities before configuring authentication or ingestion. Target modules own
authentication, listener ownership, HTTPS, and trusted-proxy requirements.
Redis modules own environment mappings, session semantics, process namespace
isolation, replica constraints, and collection support. Local, host-neutral
container and Upstash are compositions rather than provider
checks in shared request handling.
Startup rejects configurations or services that do not satisfy the selected
per-feature coordination scope and restart-persistence capabilities. Business
services receive narrow cache, OAuth, limiter, quota, collection, and coordination
contracts, never raw commands or concrete adapter assertions. Atomicity, CAS,
namespace isolation, and fail-closed errors are mandatory contract semantics;
they cannot be disabled by a capability flag. Application-owned maintenance
and background work stop before an owned store is closed.

The memory adapter requires mandatory GitHub OAuth, HTTPS, explicit single-process
and volatile-state acknowledgements, and one owning process for HTTP admission,
quota, and snapshot ingestion. Platform listeners and multiple replicas are
rejected. App-backed collection requires durable PostgreSQL ownership and is
not available with the memory adapter.
Its protected state has separate accounting-byte and entry bounds; cache eviction
cannot evict sessions or accepted work. These bounds do not claim to measure RSS.
On restart all CAO sessions and pending login states are invalid, while GitHub
tokens themselves are not expired or revoked. Revocation retry and acknowledged
unfinished deliveries can be lost. Fresh quota observations fail closed.
Snapshot recovery uses the explicitly selected verified input, not a collector
Projector or filesystem collection fallback. Recovery repairs observable
state and available evidence, not every missed event or expired artifact. There
is no memory disk journal, automatic failover, or dual-write path.
`specs/server-operational-storage.md` specifies these guarantees.

The separately opt-in organization Copilot requests broker
(`server/internal/tokenbroker/`, `POST /api/token-broker`) exchanges GitHub
Actions OIDC identities for dedicated organization App installation tokens with
only `organization_copilot_requests: read`. Its protected
`control-plane.token-broker.copilot-requests.workflows` policy pins immutable
owner/repository IDs, workflow reference and revision; signed job context
isolates issuance and invalidation. The gh-aw v2 optional diagnostic `job_id`
does not participate in that binding. Signed branch/tag type and GitHub-hosted
runner evidence are required; self-hosted runner attestation is unsupported.
It never grants rollout, admission, or repository-write authority and does not
issue `copilot-task` or `github-app` credentials. Private keys
are read from Azure Key Vault using managed identity, never from policy or
caller inputs. This initial HTTPS, process-owned, explicitly single-replica
profile keeps a bounded process-local credential registry for revocation;
crashes can lose cleanup state until upstream expiry, bounded to one hour.
Platform/external listeners and overlapping replicas are unsupported. Live
Copilot inference, renewal and cleanup acceptance remains operator-owned.
Identity verification, enrollment, issuance and revocation emit fixed-name
OpenTelemetry spans and correlated operation/outcome logs through the hosted
providers, without requiring debug logging. The HTTP boundary uses a fixed
route, sanitized traceparent-only correlation and no response trace identifiers;
credentials, identities, policy contents and raw upstream errors are excluded.

The optional hosted activation-admission service (`server/internal/admission/`)
implements gh-aw's separate OIDC-only `POST /api/admission` contract, never CAO
rollout authority. Explicit server configuration selects a protected, atomically
published policy/accounting snapshot; immutable signed repository, workflow
revision and original-actor identities gate exact enrollment. Accounting must
be fresh and expressed in AI Credits; missing evidence is an outage, not zero.
The initial GitHub.com/string-audience profile denies ambiguous reusable calls
and never authorizes from an unverified triggering actor or workflow hash.
The service receives a narrow durable decision contract; the PostgreSQL
operational adapter atomically retains the first primary/optional allowances,
a non-sliding five-minute authorization window and permanent expiry/revocation
tombstones within protected capacity. Every retry revalidates policy and usage;
transient failures preserve retained decisions. No cache eviction, financial
mutation, dashboard-session authentication, trace-response identifier or CAO
scope widening is permitted. Redis, memory and local modes cannot enable it.
`server/ADMISSION.md` documents the trust profile, publisher requirements,
capacity/retention lifecycle and cooperative fail-open limitations.
The HTTP contract is pinned to published gh-aw `b2707604dd52732afa66ff7ae270bda96cf6c9fd`;
its activation wire remains unchanged from merged `be70cb4ec4317135a1ab21d5b830b6fae7d5be4a`.
Its isolated admission job relays caller-owned tracing through activation.
Valid incoming traceparent parents the server HTTP span and dependencies;
HTTP instrumentation must consume the sanitized context without re-extracting
global baggage/tracestate or another parent. Invalid/duplicate context starts
a fresh trace without changing authorization, and responses expose no trace ID.
Admission reuses the hosted OTLP providers and bounded shutdown flush, emits
fixed-name identity/JWKS/policy/decision/replay spans, and labels HTTP
duration/status metrics with the fixed admission route even across its separate
authentication path. Raw errors, credentials, identities, allowance values and
denial reasons never enter those signals; exporter failures do not change
operation results.
The compiler's isolated `conclusion_admission` callback uses `POST /api/conclusion`
on the same configured origin/audience and independently verified identity.
Current exact enrollment authorizes completion independently of budget freshness,
spend thresholds or a prior admission record. The receiver validates the strict
64 KiB envelope, compact profile 1 (128 records/16 KiB), six coverage fields and
up to two canonical artifact IDs before atomically recording the immutable
invocation-bound payload and receipt. Before empty 204 it also populates existing
canonical Run/Audit and available grader collections, then durably marks the
receipt populated. Pending retries repair publication; canonical rows and revision
are idempotent across the separate transactions. Conflicts never overwrite facts.
Publication shares ingestion's namespace lock, reuses verified Run/parent identity,
enriches API-only Runs without replacing known facts, and preserves native event
types, observation time, missing-versus-zero measures and explicitly partial quality.
Usage ranking matches the canonical session adapter by phase/dimension; snapshots,
proxy copies and cumulative AIC are not double counted. Unrelated/API-only snapshot
replacement retains compact facts; collected session evidence at the winning
attempt supersedes them and older attempts cannot mix into newer records.
The callback does not fabricate approval or GitHub workflow outcome/timestamps.
Compact request payloads expire after a
fixed 24 hours and bounded operational maintenance removes them; permanent
digest/completion receipts consume protected capacity and prevent late recreation.
There is no public session read, artifact fetch, hydration, billing settlement
or inferred GitHub run-result mutation. Canonical typed facts use ordinary
dashboard evidence retention. Full sessions remain unavailable until an
independently authenticated, invocation-bound consumer exists; compact metadata
and overlapping usage are untrusted evidence, not complete accounting.
The callback shares admission's deadlines, peer limiting, sanitized tracing and
private no-store responses, with no new rollout or credential authority.
Verified successful admission publishes a sparse canonical Run in admitted
state before returning approval; blocked attempts publish nothing. Publication
uses existing canonical IDs, inserts only missing parent identity facts,
advances revision once and never downgrades collected evidence. Namespace
ingestion locks serialize publication with replacement; replacement temporarily
preserves missing admitted runs/parents but authoritative incoming Run evidence
wins. Sparse quality stays partial and no start/completion/spend is inferred.
Canonical publication failure is transient without changing the first durable
decision; retry repairs the idempotent projection, not a financial commitment.
Native `gh cao admission setup/status/disable` commands configure the
selected scope's three managed non-secret variables. `gh cao setup admission`
reuses admission setup without introducing workflow secrets. Setup/disable apply
unless `--dry-run` is supplied; setup defaults to outage block, publishes the URL
last and preserves unrelated defaults. Status resolves available organization
variables beneath repository overrides; disable writes an empty repository URL
rather than deleting an override that could reactivate inheritance. These
commands neither deploy/enroll an authority nor change CAO rollout policy.
Bulk `--all-repos` selects exact repositories from validated global CAO scope
or enumerates allowed organization inventories when no exact list exists.
Explicit repeatable `--org` and `--enterprise` select organization variables
with visibility all; enterprise rollout enumerates organizations, never invents
an enterprise Actions-variable scope. Repository overrides remain authoritative.
Discovery and all variable preflight reads precede mutations; bounded sequential
writes report partial progress and stop without automatic retries or rollback.
Setup reuses an existing target endpoint/audience, or the current control
repository's effective configuration for bulk rollout and disabled-target
recovery, when `--url` is omitted; missing configuration is an error.
The server's read-only `admission validate` command checks protected policy and
current accounting without network calls, mutations or fabricated evidence;
it does not attest live deployment readiness. `docs/admission-gate.md` covers
the operator journey and the independent trusted-publisher requirement.

Hosted CLI actions are an experimental opt-in
`serve-hosted --experimental --hosted-cli-actions` mode. Step-up administrators
enqueue catalog-declared actions into the PostgreSQL CLI command queue after the
server checks their own repository permission. Web replicas share durable
queue state; executor replicas coordinate through one fenced lease and durable
execution claims, so a command is not dispatched twice. A crash with uncertain
subprocess state blocks further claims until an operator confirms termination
and acknowledges recovery; interrupted commands are never automatically
replayed, so external effects are not exactly-once. Command deadlines and queue
state survive process restarts. A separate `execute-cli` process drains the
queue, rechecks the actor's live write permission, and runs each command in an
isolated workspace with a single-use, repository-scoped GitHub App installation
token that is revoked on completion. A bounded broker pre-mints tokens for
backlog.
The Go planner translates the hosted CAO package-update action into a native
`gh-aw update`; it never executes control-repository shell scripts.
The executor runs only `gh` or the Go `gh-aw` CLI in the official digest-pinned
gh-aw container by default, mounting only command-owned workspace and egress
relay/socket resources and passing the
single-use token through a temporary protected environment file. The broker
revokes and rejects any token whose granted scope exceeds the request. Both
processes append credential-free audit events (`server/internal/audit`) to the
hash-chained, append-only PostgreSQL table `cao_operational_audit_events` and
mirror logger-produced events as JSON lines; privileged steps fail closed
when the event cannot be stored. Result commits, claim settlement and
interrupted-command recovery append lifecycle evidence in the same queue
transaction, using state transitions to deduplicate replay. Unconfirmed VM
termination and audit failures retain execution claims. Token cleanup replaces
encrypted ownership with a credential-free terminal receipt independently of
audit availability, then atomically appends its evidence and deletes the
receipt. CAS journal transitions preserve pending failure evidence and terminal
receipts without expiry; capacity exhaustion backpressures issuance rather
than evicting them. Receipt replay never issues or revokes credentials.
External revocation before local receipt persistence remains an explicit
uncertainty window, resolved by a later repeat revoke or expiry observation,
not an exactly-once claim. Complete forwarding consumes committed audit rows,
including storage-owned events absent from the inline mirror.
Local debugging uses the same PostgreSQL operational queue, audit table,
namespace isolation and role separation as production. Explicit
--local-development permits development-only container providers on loopback;
it never selects another storage backend or grants bootstrap authority.
Docker remains the production default and keeps its local-default-context
restriction. Production workloads use `--network none`; a private read-only
Unix socket and SHA-256-verified, architecture-matched relay built from reviewed
server source carry HTTPS CONNECT to an executor-owned exact-host proxy.
Every DNS address is validated before numeric dialing, private GHES needs
exact host/IP approval, and metadata/loopback/link-local reach stays denied.
Policy and verified relay bytes are immutable for the executor lifetime.
Missing production egress configuration fails startup; only explicit local Docker
development with no egress settings retains the previous bridge mode.
The proxy is bounded and canceled with its command; losing egress never proves
workload termination or releases retained claims. No shared host-network
configuration changes or new production runtime providers are introduced.
Linux development may explicitly select local rootless Podman with
`CAO_HOSTED_CLI_CONTAINER_RUNTIME=podman` and `execute-cli --local-development`.
Every Podman invocation forces `--remote=false`; an owned private engine state
directory establishes the `cao-hosted-cli` execution namespace (SQLite Podman
does not support `--namespace`). Remote environment and explicit engine/storage
overrides are rejected. The adapter verifies rootless cgroup-v2 memory/process
controllers, requires the pinned image already present (`--pull=never`), and
reuses the Linux read-only/capability/process/memory/credential-file isolation
with UID-preserving rootless mappings.
The command-owned workspace alone uses Podman `relabel=private`; an enforcing
SELinux host must permit private relabeling or creation fails. Shared labels,
host-directory substitution and `label=disable` are not fallback options.
Its backend-scoped identity binds the host/user, graph/run roots, storage driver,
fixed namespace, stable filesystem directory/database-file identities and durable
private random records in both the store and execution namespace. Replacement
directories cannot prove old-workload absence, even at the same path with copied
markers. Workload commands pin those roots and an owned static directory
with SQLite engine state rather than inheriting an execution-database override;
changed identity cannot reconcile old claims. Podman uses development bridge
networking, rejects production Docker egress settings, and has no Docker,
host-command or production fallback. Host mappings, init helper, controllers
and security labels remain operator prerequisites, not automatically installed
or weakened. Fake lifecycle tests do not establish real Podman kernel isolation.
Apple Silicon development uses Apple's `container` CLI with the
same pinned Linux image, a private VM, dropped capabilities, and an in-guest
no-new-privileges bootstrap. Windows development uses Windows Sandbox and a
separately SHA-256-pinned archive of Windows `gh`, `gh-aw`, and Git tools, not a
Linux-image fallback. Native providers preserve registration before creation,
private workspace isolation, bounded cleanup, and original-runtime recovery.
Guest result receipts or launcher exit never prove VM termination. Windows
Sandbox ownership is exclusive across local executor namespaces; unrelated
user sandboxes must not be reused or stopped. Without a verified Sandbox-to-HCS
VM identity mapping, this conservative profile rejects other HCS-managed VMs
and requires empty host-compute VM inventory before settlement.
These development exceptions do
not enable a new production runtime or exactly-once external effects.
Tokens appear in those events only as GitHub's `hashed_token` digest.
`cao-dashboard audit verify` checks the chain against external head anchors
and `audit export` writes rows as JSON Lines. Logger-produced audit events are also OTLP log
records carrying the active trace ID, and the executor and broker emit
command and token spans and metrics without tokens or actors.
Every hosted administrator operation requires a fresh, assured interactive
OAuth authentication (2FA or attested SSO) within a bounded maximum age.
`specs/server-hosted-cli.md` and `specs/tla/HostedCLIActions.tla` specify and
model these guarantees.

The PostgreSQL operational adapter is independent of `postgresx` canonical
storage and the TypeSpec-generated entity schema. It implements narrow cache,
OAuth, request-limit, quota, collection, coordination, and diagnostic contracts.
Each namespace has a row lock serializing atomic transitions and protected
accounting across replicas. Cache bounds are independent, and session admission
reserves logout/revocation capacity. All replicas must use identical capacity
settings. Database time governs expiry; blocking queue reads release transactions
between cancellation-aware polling attempts. Application-owned maintenance
reclaims only bounded expired state. Sessions, accepted work, enrollment,
checkpoints, and pending revocations survive process restart under the database's
configured durability. Backend selection comes from reviewed host policy, with PostgreSQL as the
selector-free default and Redis available only through the explicit
`operational-store` selector.
This is not an operational-state migration, fallback, or campaign rollout change.
The read-only doctor opens existing
operational state without initializing it.
PostgreSQL bootstrap, runtime, audit retention, and evidence-reader credentials
are separate authorities. Runtime uses audit SELECT/INSERT and namespace budget
updates, not namespace destruction or DDL. Audit retention runs only through a
separately granted owner-defined function with a pinned search path and fixed
400-day/512-row limits; ordinary maintenance never deletes audit history.
`server/POSTGRES.md` specifies migration order, grants, and operator schedules.

Hosted server observability uses the same vendor-neutral OTLP contract as
agentic workflows. Standard `OTEL_*` runtime environment variables select the
collector; exporter endpoints and headers remain deployment secrets and never
enter policy, browser state, or logs. Server debug and error logs may also be
exported through OTLP when `CAO_OTEL_LOGS_ENABLED=true` and a log endpoint are
configured; the existing `DEBUG` namespace patterns select which logs are sent.
When tracing is active, every API response
has W3C trace and span headers. JSON failures repeat those identifiers, the
browser exposes the trace ID as a request ID, and bounded server error logs emit
the same identifiers so operators and agents can correlate client failures,
server logs, query and ingestion spans, and Postgres child spans. An
observability backend is diagnostic infrastructure only: it cannot become
dashboard data authority, policy, or rollout authority.

#### Local PostgreSQL serving

The local Go `serve` command requires PostgreSQL, selected by `--postgres-url`
or `CAO_POSTGRES_URL`. Local and hosted servers use the same canonical schema,
bounded SQL planner, repeatable-read transactions, HTTP query API, diagnostics,
revision subscriptions, and optional MCP boundary. There is no file-database
backend, automatic conversion, compatibility adapter, or fallback.
Owner-run database bootstrap provisions canonical and operational namespaces;
runtime credentials open existing state without DDL. An explicit `--source`
ingests verified canonical JSONL artifacts before serving. Acquisition remains
an explicit operator action, never a Pages download or inferred hosted export.

The implementation-neutral `dashboardstore` package owns the `Store` and
transaction-scoped `Reader` interfaces together with `State`, `Page`,
`ResourceLimits`, and `ExecutionOptions`. It depends only on the shared model
and query vocabulary, never on a storage adapter or driver. PostgreSQL
implements that contract; legacy PostgreSQL type names are reverse
aliases for source compatibility, not the contract's owner. HTTP queries and
the canonical API consume the neutral reader. State, query results, and
diagnostics share one bounded, cancellation-aware read transaction; callback
and storage errors propagate rather than turning unavailable storage into
successful empty data. Revisions retain their backend-specific identities.
PostgreSQL compiles declarative plans to bounded SQL. This boundary does not add
backend fallback or shared write/ingestion APIs.
Conformance tests exercise the real adapter, including concurrent
publication and next-read revision visibility; dependency tests keep contract
ownership and production dependencies independent of the implementations.

Acquisition requires `DASHBOARD_DATA_URL` or an explicit URL naming an operational
`payload-hashes.json` directly. Site-root and `cao/` discovery are not supported;
the synthetic Pages site is not an operational snapshot source.
No Actions workflow publishes a snapshot artifact; `gh cao dashboard` collects
real evidence natively. An authorized operator ingests a downloaded snapshot's
canonical shards into the selected PostgreSQL namespace. This introduces no
hosted snapshot-export API.
Manifest SHA-256 verification and canonical-version validation precede atomic
publication; failed ingestion preserves the prior committed state.
The profile is loopback-only and bearer-authenticated. Database credentials
stay in the server process, never in the browser. Externally
committed revisions notify active subscriptions through the ordinary query
boundary. Local storage does not grant hosted collection or execution authority.

`gh cao dashboard` is a separately selected native operator acquisition profile
that also owns local PostgreSQL setup unless a connection is supplied. It
tries Docker then Podman unless `--container-engine` or `CAO_CONTAINER_ENGINE`
selects one engine exclusively, verifies an
owned loopback-only container, and bind-mounts its persistent data beneath the
ignored `.github/cao/dashboard/<scope>/postgres/` cache. The operator invokes
separate provisioning with owner credentials, then passes only a non-owner
runtime login to ingestion and the query server. An explicit connection bypasses
both container management and provisioning. Image layers remain engine-owned;
the container and cache persist across dashboard sessions.

The acquisition profile runs
for investigations lasting at most 48 hours per invocation, retaining up to seven
days of evidence. The dashboard collects up to 101 exact repositories approved
in the UI or selected with `--repo`, enough for a control repository and 100
targets. It calls the installed gh-aw log collector
with `--artifacts usage` (without `--audit` or raw job logs) into clean per-invocation
staging under versioned CAO-owned storage (with a versioned PostgreSQL
namespace), promotes exact-attempt verified `usage` artifacts, merges new records into
the retained full-window JSONL cache, and combines that evidence with fresh
bounded GitHub workflow/run reads. Operator `--logs-dir` and `.github/aw/logs`
directories are read-only inputs whose non-`usage` files are ignored. It publishes
verified canonical JSONL in the scope-keyed `.github/cao/dashboard/` cache and ingests
it into PostgreSQL, never a browser database or writable server overlay. The CLI projects supplied
gh-aw evidence by calling the Go package `server/localprojection` directly. It
uses the native projection and routing (`server/internal/collectnative`) shared
with hosted collection; no normalizer subprocess or JavaScript runtime is
required. Selected matching-attempt artifact reads use an OS-rooted directory boundary, reject
symlinks/nonregular files, and admit at most 16 MiB per file and 32 MiB per
run (and 32 MiB of serialized envelopes per run), batched into 32 MiB chunks
with repository-wide envelope positions preserved across chunks. Each `Add`
chunk has a 128 MiB source-data bound and a 30-second cooperative deadline,
enforces a cumulative pre-convergence ceiling of 512 MiB estimated projected
bytes and 1,000,000 projected rows before retaining rows, and `Finish` runs
repository-wide convergence under its own 30-second deadline with a fixed
256 MiB encoded output bound independent of chunk count (single-batch `Hydrate`
retains its 64 MiB encoded output bound). `--count` limits recent-run lookup
and per-pass artifact acquisition, while the local cache retains in-window runs
across passes up to the 10,000-run budget.
`npm run generate:dashboard-ingest` regenerates the embedded canonical schema
version; release checks reject stale artifacts.
Acquisition names exact remote workflow IDs from the observed Actions inventory,
not local lock files. Background passes rotate through the selected repositories,
persist fixed-interval page checkpoints, and split intervals exceeding GitHub's
1000-result search ceiling. Each pass reads a whole interval of up to 1000 runs
(at most ten 100-run pages) unless quota pauses it. Incremental publication retains earlier pages inside
the evidence window and commits the discovery checkpoint with the evidence.
All discovery and embedded collectors share a 500-point core API pass ceiling
counting only the pass's own requests, so other consumers of the same token
cannot exhaust it, and reserve at least 1000 points or 20% of the
core limit. Quota is required; exhausted headroom pauses acquisition.
Until discovery reaches the requested window, including on an empty database,
the local server runs passes back to back; every request still rechecks the
reserve, reserve exhaustion waits for the quota reset, and failed passes keep
the normal refresh delay. A failed repository keeps its history checkpoint
but yields its rotation slot. Once watching, the refresh delay is divided
across repositories, with a two-second minimum between passes.
Discovered agentic runs without artifacts enter a persisted per-repository
artifact backlog (newest first, at most 5000, pruned to the window). Each pass
requests artifacts for up to `--count` backlog runs, so runs left by the
two-minute or quota ceiling are retried and their safe outputs, including issue
references, are ingested even after the history cursor has moved on.
Its shared count and two-minute limits produce explicitly reported partial
artifact coverage. Analyses and artifacts are reusable, but discovery lists are
refreshed. Optional Node-based Markdown report parsing is disabled;
canonical parsing uses the embedded runtime above.
The ordinary declarative database
queries, Go evaluator, HTTP handler, and revision subscriptions serve them.
It reconciles the canonical daily Run projection with compact receipts in the
same transaction, independently of the rolling detail window. Replay, attempt
corrections and UTC-week retention follow the shared daily contract. Counts
describe partial admitted observations, not complete upstream history.
It never fabricates campaign policy, queue backlog, accepted outcomes, or
uncollected event evidence. The CLI binds ingestion to `serve --source DIRECTORY`, which uses
the standard server dashboard document, canonical queries, HTTP API and revision
subscriptions with a PostgreSQL backend. There is no separate immediate/local
presentation model, query-source aliasing, or `local-preview` route. The standard
Overview, navigation, templates, controls and drill-downs render through the same
server pipeline; ordinary declarative capability requirements gate unavailable
administration and actions. Legacy campaign dashboard bundles are not discovered.
Valid missing canonical sources in an explicit
local snapshot produce typed unavailable results; unknown sources, corrupt
evidence and execution errors still fail. Available cached jobs, sessions,
tools, domains, skills, friction, safe outputs, experiments, evals and graders
hydrate their ordinary canonical stores instead of a separate UI projection.

One local collection lock serializes refreshes. A successful transaction upserts
only that profile's observations and checkpoint, removes expired detail and
stale prior-attempt children, and preserves earlier history pages. Failed
acquisition preserves evidence and its checkpoint while publishing a separate
failure status. Acquisition progress, scanned repository-hours and observed
quota are exposed through a bounded `transactions` receipt and a declarative
shell data-status binding, rendered in the header tooltip with ordinary
abort-scoped query/revision subscriptions. Discovery
completion never implies complete artifact or upstream coverage.
The server starts before acquisition. The CLI refreshes outside the server lifecycle
and closes its owned server on interruption or expiry. Release binaries embed
their platform's existing `cao-dashboard` executable and built site; extraction
is private and temporary, with no install-time Node, Go, service, or container.
Source builds select existing server/site paths explicitly. The command only
serves the dashboard, with automatic collection and refresh; it has no
public subcommands or remote run mutations and grants no rollout authority or
hosted CLI execution. A private native adapter enables only declared
repository maintenance commands in an exact scope: built-in and CAO-managed
repositories for publishing updates/upgrades, and explicitly selected repositories
for destructive disable. There is mandatory
pull-request publication for updates/upgrades and explicit dashboard confirmation
before queue admission. Commands execute directly without terminal prompts.
The exact upstream repository `github/gh-aw` is excluded from all local operations,
regardless of configuration or explicit selection. Declarative operation queries,
queue admission, enrollment and native execution enforce the exclusion; read-only
evidence and sibling repositories are unaffected.
Explicit local disable actions are the only publication
exception: they cancel in-progress runs before disabling future runs in the
approved repository or individual workflow. The adapter prepares that exact
repository's private checkout for gh-aw's inventory and ambient cancellation
scope; it does not extend the hosted executor's allowlist.
The existing operational PostgreSQL command queue owns IDs, idempotency, output,
cancel/retry and fail-closed recovery, separately from canonical evidence.
The ordinary bearer-authenticated server owns that queue, requires same-origin
mutation requests, and proxies validated execution plans to
the native CLI; only the CLI holds credentials and invokes the installed gh-aw
maintenance commands. Subprocess completion must be confirmed before settlement.
Execution does not require an interactive terminal. Cancellation remains scoped
to the owned process tree; unsupported platforms fail closed. Ordinary local
serving and hosted administration are unchanged.

Before local update/upgrade publication, the native adapter checks Git and the
active GitHub CLI authentication, resolves author/committer identity from an
explicit non-secret root `git.name`/`git.email` pair in `cao.json`, existing Git
settings, or the authenticated user's public profile and GitHub noreply address,
in that order, and validates it through Git. Identity and the host-scoped
`gh auth git-credential` helper and GitHub SSH-to-HTTPS URL rewrites are passed
only to the maintenance command tree;
no Git configuration or credential is persisted. Failure blocks maintenance
with actionable diagnostics. This is local execution metadata, not rollout
authority, and does not change the hosted App bot identity contract.

The native owner watches local `cao.json` configuration, validates complete
documents, and republishes exact configured repository identities through the
existing inventory snapshot and canonical ingestion boundary. The checkout and
explicitly selected repositories are permanent built-ins for that session.
Snapshot publication and ingestion are serialized with collection; the active
browser view refreshes through normal database revision subscriptions.
Configuration is local observability input, not deployed rollout authority:
reload does not widen explicit collection or disable scope, activate
workflows, or reconfigure authentication/storage. Publishing updates/upgrades
recheck current validated policy at admission and native execution; canonical
repository observations never grant that access. Exact managed targets must
satisfy owner/repository bounds, and owner-only bounds never trigger discovery.
Invalid input is reported and
the previous validated configuration remains published.

Local requests use the production PostgreSQL SQL planner and resource limits.
The local profile retains a 300-unit/minute weighted admission bucket while
preserving explicit overrides and other request policies. Revision subscriptions
observe external PostgreSQL publications without a stale local result cache.

#### Hosted storage boundary

The hosted dashboard has one strict storage split:

| Store | Owns | Must not own |
| --- | --- | --- |
| PostgreSQL canonical adapter (`postgresx`) | Current dashboard entities, quality metadata, diagnostics, revision state, and Dashboard Language query execution | Operational records, sessions, queues, and transient resolver caches |
| PostgreSQL operational adapter (default) | Deployment-scoped durable operational services in separate `cao_operational_*` tables and namespace | Canonical entities, canonical schema changes, Dashboard Language execution, automatic migration, or fallback |
| Redis | Sessions, rate limits, webhook and collection queues, delivery deduplication, distributed coordination, GitHub quota state, pending token revocations, and bounded runtime caches | Dashboard entity rows, canonical source documents, query indexes, persistent query projections, or dashboard query execution |
| In-process memory (explicit opt-in) | The same operational contracts within one owning process, with bounded volatile state and restart recovery limitations | Dashboard entity storage, query execution, cross-process coordination, restart durability, or fallback for a failed Redis deployment |

The Go HTTP(S) server serves the hosted dashboard itself, including its built
HTML, JavaScript and other assets, OAuth routes, query API, and revision events
on one origin. Container and externally owned listeners all
expose the complete CAO handler, not an API behind a separately hosted Pages
application. Hosted startup requires a readable, non-empty built `index.html`.
The server injects the `server-http` backend bootstrap into dashboard entry
responses; the browser uses server-side PostgreSQL queries rather than static
shard ingestion or IndexedDB query execution. Hosted failures do not fall back
to the separate Pages deployment.

The browser communicates only with the Go HTTP(S) server. It never connects to
either store. Artifact ingestion and rebuilds transactionally replace the
current PostgreSQL data; Redis failure may make protected operations
unavailable, but Redis is never a fallback dashboard database. PostgreSQL
failure makes dashboard data unavailable even when Redis is healthy.

An externally owned HTTP host is a separate, explicit `generic` target with
`listener: external`, not an alias for Azure's platform listener. The public
`server/hosting/` facade constructs the same hosted CAO application from the
reviewed host policy, starts its artifact projection and optional collection,
and exposes only the complete `http.Handler`. The host owns transport and
graceful HTTP draining; CAO owns OAuth, session/CSRF authorization, webhook
verification, proxy trust, rate limits, Redis, and background-task cancellation.
Requests fail closed before startup and after shutdown. The host must preserve
streaming and response deadline control for revision events, and must not apply
a finite whole-request timeout to that route. External hosting introduces no
runtime-loaded modules, rollout authority, or dependency on a particular
HTTP framework.

Hosted startup may compile that profile and its generic Redis connection from
the non-secret `control-plane.web.host` section of
`.github/workflows/cao.json`. The policy names environment variables rather
than storing connection URLs, credentials, server-name overrides, or CA
certificates. Managed-provider modules map provider conventions into the same
generic URL and verified-TLS configuration; they do not create provider-specific
runtime paths. Hosted startup requires the reviewed host section and rejects
environment-only host configuration.

Modules are compiled registry entries, not dynamically loaded code. Policy
selects one target and one operational backend; Redis selection also resolves one provider module. Unknown names, attempts to
override fixed module capabilities, incompatible compositions, and runtime
clients that do not satisfy the composed profile fail before serving traffic.

The host-neutral server also has a constrained Upstash profile for a provider
that guarantees causal ordering only within one TCP session. That profile runs
exactly one application replica, serializes all Redis operations through one
non-reconnecting connection, and uses a fresh internal namespace on every
process start. A lost connection fails closed until restart. Restart rebuilds
from the verified artifact and invalidates prior sessions. Its encrypted
pending-revocation queue alone retains a stable deployment prefix so token
revocation retries survive restart; server-side collection is not available in
this profile. The default hosted and Azure
profiles retain their ordinary pooled Redis behavior.

The Go server profile acquires evidence through exactly one of two mutually
exclusive ingestion profiles. By default the server ingests an explicitly
acquired, verified operational snapshot; the legacy Activity publisher is retired.
As an alternative, the server itself collects evidence from GitHub App
installations through bounded native Go acquisition and epoch-fenced PostgreSQL
publication. It does not execute `gh cao`, stage an Activity lake,
or schedule snapshot replacement. Native recovery replays durable PostgreSQL
publications; explicit snapshot ingestion independently validates its selected
input. The separately selected `NativeValueService` owns reviewed
Value execution without a snapshot Projector or its dirty-generation lifecycle.
Native UAS acquisition consumes a separate `collectnative.TraceService` for
source discovery and download. The composition root selects the GitHub adapter
by default or an explicitly supplied adapter through `CollectorConfig.Traces`.
The in-process simulator shares the fake REST API's UAS generator. The scenario
seed and unique historical run ID reproduce a session independently of download
order. Most sessions have 2–5 model requests; a 1-in-16 long-session draw has
16–32. Requests advance the event clock and may lead to a paired tool execution
and HTTP observation. These bounds model the short and long tool loops seen in
AW usage artifacts, not a fitted production distribution. The synthetic fleet
uses a separate seeded outcome draw: 50% success, 10% failure, 20% skipped
with usage, and 20% with neither conclusion nor usage recorded. These are
scenario weights from ten equally weighted workflow observations, not measured
production fleet rates. No trace content is replayed. Source keys,
HTTP/ZIP handling and credentials stay behind adapters. Shared collector
identity verification, bounded extraction, durable claims and canonical
publication are unchanged.
Configuring both profiles fails at startup: a canonical
database has one writer. The collection profile also persists allowlisted
Redis-backed operational counters and exposes a read-only health status API.
Verified GitHub issue and pull-request lifecycle deliveries for enrolled target
repositories enqueue target-repository-keyed lifecycle refresh through the
durable operational queue. The lifecycle row remains owned by its producing
repository, workflow, and Run even when the exact attributed object belongs to
another enrolled repository. Delivery IDs are deduplicated and pending target
repository work is coalesced. Webhook payloads and receipt clocks remain hints,
not entity evidence: a bounded worker holds a per-target-repository lease and
re-reads exact attributed objects with that target's current installation and
enrollment epoch through the shared quota service before updating canonical
lifecycle rows. Target withdrawal or authority change removes provider-derived
adoption, reversal, survival, and supporting Audit evidence while retaining the
producing delivery lifecycle at its registry-derived state.
Hourly scope repair queues only state older than one day, so missed deliveries
receive daily repair without per-workflow polling or another acquisition profile.
Authorized operators receive the registered `collection-health` runtime source
through the Dashboard Language query boundary; it is not published or stored in
browser IndexedDB. The Ingestion page renders that bounded snapshot alongside
the rest of the operational dashboard. Delivery-recovery pagination checkpoints
are durable and separate from the processed-delivery high-water mark; a failed
redelivery request cannot advance that mark. Enrollment mutations are
serialized; withdrawal enqueues durable repository erasure before removing the
same enrollment snapshot, and workers serialize deletion with collection under
the repository lease, rechecking scope before collection.
The main thread receives only bounded view payloads in either profile.
Versioned computations transform canonical evidence into partitioned measures
and actionable insights so consumers do not repeatedly scan the full Activity
corpus. Computation results remain derived evidence:
they preserve source quality and provenance and grant no operational authority.
The `cao computation runtime-health` command executes the first production
measure through declarative canonical queries. Future CLI measures extend the
same `computation` namespace.
The native Go extension is the only CLI entry point. Dashboard build normalization lives under `dashboard/report/`; reviewed policy and Value acquisition contracts live under their domain owners. No Activity CLI or compatibility runtime is packaged.
Native `gh cao api-cost` executes the deterministic planning model in
`internal/apicost`. It keeps sustained quota, synchronized burst, reviewed
collector grants and serialized runner time separate, supports declarative
custom acquisition scenarios, and ships a Daily File Diet profile. The retained
profile reads only canonical Value evidence through one Dashboard Language
query against local PostgreSQL or the Go server's PostgreSQL query boundary; it has
no Activity-workspace, checked-in evidence-file or population-default fallback.
It predicts capacity only; runtime admission and per-request accounting remain
authoritative. With `--server URL --calibrate`, the retained profile reads
administrator-authorized daily acquisition-cost aggregates from PostgreSQL and
uses observed per-pool requests, GraphQL points, and maximum wall time while
keeping the reviewed grant as the guaranteed upper bound.
`specs/github-api-capacity.md` defines this contract.
Successful-Run value computations keep produced safe outputs, native
operational-grader measurements, and efficiency evidence separate; they do not
turn runtime success or output creation into accepted value.
Package-level `operational-value.mjs` programs compute repository-scoped metric
records through `cao operational-value`. Automatic remote acquisition remains
bounded by shared per-request API admission; separate workers are not separate
quota. Each recurring collector freezes acquisition requirements in its
definition, and `value enable` copies their normalized source, quota pool,
versioned primitive, population scope and cache lifetime into reviewed policy.
The hosted repository worker compiles those requirements under its existing
repository lease. Workflows that declare an identical invocation-cacheable
GitHub requirement share byte-identical successful REST, Search, artifact and
GraphQL reads through the repository-confined proxy. Every reusable request is
labelled with the exact reviewed requirement digest and checked against its
native quota pool; unlabelled or mismatched calls remain isolated. Reuse never crosses a
repository, installation, API origin, policy snapshot or collection invocation;
each collector keeps its own request grant, proof, timeout, starting-packet
check and publication CAS. Legacy registrations without a manifest remain
isolated. Hosted cycles use shared quota services and count cache hits separately
from metered requests. Accepted remote proof is stored as bounded private
PostgreSQL files keyed by the exact repository/workflow deployment, restored
into an invocation-local workspace, and replaced in the same transaction as
accepted evidence publication. Daily PostgreSQL cost aggregates retain Core,
Search, GraphQL, GraphQL-point, cache-hit, wall-time, byte, and bounded failure
observations without storing credentials or payloads. The fleet scheduler round-robins due
repositories across installations, permits at most one concurrent acquisition
per installation in a worker process, and retains a global concurrency bound;
repository leases and shared quota services remain authoritative across
replicas. Health reconciles
the latest decision and actual attempt independently of arrival order; unknown
attempts never erase known history.
The canonical workflow inventory and collection-health projection enumerate
standalone workflows, campaign orchestrators, and workers even before a Value
contract exists. Such deployments remain explicitly `unconfigured`; the system
does not fabricate a generic Value metric. Adding enterprise coverage means
adding reviewed workflow-specific contracts and database-local evaluators, not
deriving outcome claims from runtime success.
Bounded cache-only/local computation remains independent. The hosted worker
uses its own single-owner lease and verified private snapshot. It uses the
reviewed local-only standard adapter, explicit local-capability
modules or exact versioned cache reuse, no target credentials or automatic
backfill, and a two-minute batch/thirty-second adapter budget. Scope, explicit
disables, fast, public-only and API-limited gates remain enforced. Optional work
does not acquire the projection lease, hold a long core evidence lock, or initiate a
compute/publication retry loop. Hosted final publication rechecks enrollment
and the starting generation, manifest, policy and retained-result identities;
changed inputs defer publication rather than overwrite concurrent evidence.
Normalized timestamped records then rebuild
the canonical Operational Value collection in every storage profile.
Package-level `problem-clustering.mjs` programs read a private Activity canonical evidence
snapshot and emit bounded problem records with actionable fix prompts through
`cao cluster-problems`.
Activity validates their output and atomically replaces only the contributing
package's rows in the disposable `cao_problems` PostgreSQL projection; a failed
package computation retains its prior rows and cannot mutate canonical evidence,
while removing a package removes its rows on the next clustering run. Package
computations run as bounded, timed, cancelable subprocesses so one worker fault
does not block other contributors.

The read-only campaign marketplace is another trusted-resolution flow. An
ordered registry list in `cao.json` identifies gh-aw package repositories and
references secret names, never secret values. Activity resolves registries
during static precomputation and publishes safe normalized package metadata into
the canonical IndexedDB path. The hosted Go server resolves the same contract
on demand and caches safe results in Redis. Registry credentials remain in the
trusted resolver in both profiles. The on-demand local dashboard delegates
resolution through its private native operator adapter to a short-lived resolver
subprocess; its web server receives only safe catalog metadata, never registry
credentials. The adapter invalidates its TTL-bound catalog cache when local
policy changes or becomes unavailable. Marketplace package cards consume the
existing data-worker query boundary. The local operator adapter separately
checks the control checkout and runs explicitly approved `gh cao setup runtime`
and `gh cao add` commands; a hosted dashboard only provides a terminal handoff.
Browsers never fetch registries or install packages directly.
The browser materializes bounded runtime and failure-scope results by
generation, computes detailed audit causes only for selected or prioritized
partitions, and discards every result safely because canonical evidence remains
reconstructable.

### Optional webhook gateway

`server/cmd/cao-webhook-gateway/` is a standalone, opt-in receiver/dispatcher,
distinct from dashboard webhook reconciliation and collection. Consumer-owned
contracts and pure subscription, bounded generic filter, authorization, and
outcome decisions live in `server/internal/webhookgateway/`; infrastructure
adapters live in `server/internal/webhookgatewayhost/`. Event names and
compiler-declared identity constraints are data, not event-specific routing code.
The host reuses existing `githubapp` authentication, `githubquota`, operational
request limits, and OpenTelemetry rather than creating parallel frameworks.
The explicit `webhook-gateway-runtime` target in `server/Dockerfile` is a lean,
non-root image without Node or dashboard dependencies; the default final
dashboard target is unchanged. Production startup requires an explicit role and policy path.
Receive permits plaintext only on numeric loopback; non-loopback listeners
require both TLS certificate and key.

The explicit `local` role uses a private, dedicated PostgreSQL queue adapter under
`server/internal/operational/postgres/` and a read-only repository Events API
polling adapter under `server/internal/webhookgatewaylocal/`. It passes signed
in-process HTTP requests through the real ingress and runs the real fenced
worker; only authorization evidence and dispatch acceptance are synthetic.
It requires an exact repository and absolute database file, rejects production
credentials/policy options, cannot issue GitHub writes, and never activates
reviewed policy. Atomic receipts, revisions, rate tokens, CAS versions, and
uncertain-dispatch recovery survive restart. The feed is bounded/best-effort,
not a lossless webhook source or Projects integration. Polling recognizes known
event IDs through committed retained receipts, without re-signing mutable feed
payloads or weakening ingress digest-conflict rejection. RFC-034 defines this
non-authoritative profile, its TLA+ model, and executable conformance traces.

Receive and dispatch are separate processes and credential domains. Receive
verifies bounded raw deliveries with source-specific HMAC secrets (or Azure
service-hook HTTPS Basic credentials) and holds no App private keys.
Dispatch holds independent receiving-App and dispatch-App private keys, but
no ingress credentials. Receiving access is read-only except independently reviewed
source label-consumption grants. It primes 30-second admission authorization proofs in the existing
operational `StateStore`, even with an empty queue. One primer loop retains a
rotating cursor across deadline-limited rounds so slow or failed subscriptions
cannot always starve later routes. Egress independently rechecks
live GitHub installation/repository grants, identities, visibility, current root
scope, and approved revision; an admission proof never authorizes sending.

Fresh `control-plane.webhook-gateway` policy in `.github/workflows/cao.json`
binds exact-SHA compiler artifacts and digests separately from administrative
grants. Missing or invalid policy/evidence fails closed without stale fallback.
The gateway is not installed or enabled by default and cannot widen campaign
scope, enablement, or live authority. Repository and owner allowlists intersect
when both are declared. Production source/destination repositories must be
private; public/internal, archived, disabled, or inaccessible repositories fail
closed. An omitted source repository ID binds organization-only deliveries,
never a wildcard over organization repositories; repository-bearing events
require exact source repository identity at admission and egress.
Static source-route additions, adding/removing managed discovery,
deployment identity and capacity changes require restart; root-scope changes
require a new gateway revision.
Monotonic persisted queue revisions reject
stale callers and serialize observed revocation with the irreversible dispatch
reservation; they cannot recall an in-flight request or guarantee instantaneous
remote revocation.

The existing PostgreSQL operational adapter extends its own namespace with
`cao_operational_webhook_*` tables, not canonical dashboard schema or collection
jobs. Atomic bounded batch admission reserves deduplication and protected
capacity together. Database-time leases, ownership fences and version CAS guard
claims and completion; HTTP and backoff remain outside database transactions.
Outbound handlers always consume batches of one event kind. Compiler v2 carries
distinct projected deliveries in `aw_context.webhook.deliveries` and derives
the unique affected-resource array at `aw_context.items`; incoming item lists
and extra provenance fields are forbidden. Durable immutable provenance binds
the approved artifact revision passed out of band through CompilerDispatcher;
missing capability/evidence blocks sending. Generic approved routes instead
carry a nonempty unique-projection `aw_context` array, sorted delivery provenance,
and runtime batch identity. Full subscription, artifact/queue revision and
immutable source identities must agree; distinct activity history must not be
discarded or replaced with inferred latest state. The two-second long-running coalescing threshold flushes
singletons; local one-shot flushes immediately. At most 64 jobs and both gateway/
compiler byte ceilings bound each batch; overflow stays Ready. Persisted
tenant/subscription cursor rotation balances workflow routes across replicas,
whose concurrency counts claim groups rather than member rows.
Every member fence and fresh claim-bound authorization must pass one atomic
all-member dispatch reservation with one rate/quota charge per request.
Quota-observation persistence failures before the outbound POST block sending;
post-send failures cannot overwrite known HTTP acceptance or cause replay.
Compatible members may share newly fetched GitHub authority facts, never
admission proofs. Completion is atomic across all member fences; lost/unknown
acceptance makes every reserved member ambiguous, never per-event replay.
Workflow-dispatch metadata must explicitly attest all five batch inputs with
both gatewayInput and batchInput. Legacy singleton wire transport is rejected.
Uncertain acceptance or expired dispatch leases become terminal `ambiguous`,
never automatic replay. Acceptance is not workflow success or operational value.
Cancellation joins owned workers before storage closes.

`specs/rfc-033-webhook-gateway.md` specifies the safety contract and bounded model.
The offline `discover` role builds a bounded, deterministic event-to-workflow
mapping from the compiled `.lock.yml` single-line `gh-aw-manifest` header's
`webhook_subscriptions`, preserving typed conditions, complete paired `any_of`
groups, dispatch/context routes and limits, and whole-artifact digests. It never
interprets steps/frontmatter or activates subscriptions. This tracks the
inspected github/gh-aw#69772 proposal, not a claim about the installed compiler.
Reviewed `discovery.repositories` binds at most 64 exact repository names/IDs
and separate receiving/dispatch installation IDs. The dispatch role backfills
and periodically scans only those repositories with fresh repository-restricted
read tokens, regular top-level locks pinned to one default-branch SHA, bounded
file/byte inventories, and a final head recheck. The fixed HMAC compiler route
durably invalidates on lock-update/repository-change hints, without exposing
App keys to the receiver. A protected PostgreSQL operational record publishes
inventory CAS and effective queue-revision changes in one transaction; every
hint fences earlier scans, including already-dirty inventories. Routing changes
cancel old ready/claimed work, while timestamp-only refreshes retain the queue
revision. Reviewed control revisions remain a separate monotonic ceiling.

Explicit `activateSecurity` delegates only compiler-supported Dependabot and
code-scanning repository events with batch-capable declaration v2 to compiler
routes, with private-only live checks,
event/contents-read permission checks, bounded grants expiring at inventory
freshness, and minimal security notifications under required
`dispatch.payload_projection: {"policy":"resource-url-types-filters/v2"}`. Missing or
unknown policies and legacy projections fail closed, without a native-body
fallback. Original deliveries are authenticated, classified, and filtered before
projection; GitHub `type` contains exactly the original action, bound to durable
event identity. Optional `filters` contains only observed matching literals for
every shared condition and one complete matching alternative, never unselected
array elements, nested source objects, or cross-combined transition pairs.
Azure selected lifecycle matches additionally carry exactly one matching
`filters["closed-states"]` terminal name, not a source-path condition: entered for
closed, departed for reopened. Otherwise that key is absent. Without predicates
or a selected Azure lifecycle match, filters are omitted except for the explicit
command event/token or label evidence described below. Both old
`resource-url-types/v1` and `resource-url-types-filters/v1` policies are nonactivating.
All additional data must be resolved inside the workflow through
configured provider-authenticated readers; notification URLs never grant access.
Canonical HTTPS api.github.com
alert URLs must agree with signed source repository/number at ingress and
authenticated current source repository at egress; other API origins are unsupported.
Optional declaration `repos` is a nonempty bounded lowercase/sorted/unique list
of exact `owner/repo` or literal `owner/*` selectors. It intersects reviewed
enrollment and root scope without enumerating App inventory or granting
authority; omission preserves same-repository activation. Both source and
declaring workflow need clean fresh private inventories. A missing workflow
directory may count as an empty source-only inventory only after authenticated
private repository checks and successful initial/final head checks. Each source
has its own tenant, receiving installation, subscription, grant and batch;
destination installation/repository and approved head/lock digest remain the
declaring workflow's. Grants expire at the earlier inventory freshness bound.
Source selectors and URL identity are checked again against live receiving-App
access; workflow revision approval uses the dispatch App and destination
identity. Invalidating either inventory fences affected queued authority.
Secret-scanning declarations are not emitted/supported by this compiler contract.
Missing/invalid/dirty/expired inventories cannot remain active. Both receiving
authority and independent final egress preflight re-fetch the current head and
whole-lock digest. This does not guarantee immutable default-branch execution
across a subsequent remote mutation; deployment must establish trust in the
reviewed/protected default branch. `projectAssignments` binds each project node
and organization to one enrolled repository and constrains separately approved
subscriptions; discovery does not autoactivate Projects. Hand-authored fixtures,
mock GitHub tests, and separate bounded registry, source-selection and dispatch-batch TLA+ models
demonstrate local contracts, not installed-compiler or live GitHub acceptance.
Legacy compiler declaration v1 remains discovery-only. Declaration-v2 fixed
context paths, same-event/delivery-ID batching, minimal URL/type/matching-filter policy,
and optional source selectors match github/gh-aw#69772 commit fe4f420f. Gateway
`aw_context` contains only `webhook`, never supplied items, provenance, or resource
details. Context resource identities are derived from canonical URLs. Discovery
supports Projects, both security families, Jira, Linear, Azure DevOps, ten GitHub
notification families, and synthetic slash/label-command declarations. Custom
`webhook` declarations and enrollments reject. Projects remain discovery-only. Reviewed, expiring
`externalSources` independently binds each external route's family, canonical
HTTPS resource prefix, provider scope/collection,
receive-only secret environment name, and explicitly enrolled
private destination IDs. Enrollment is required even when security delegation is
disabled; declarations alone never register sources. Source additions require
restart. Current enrollment plus native authentication establishes external source
authority, not a live provider resource-access or visibility probe. External
references are conservatively restricted; current private GitHub destination
identity, head and whole-lock digest are still independently checked. Source-local
delivery IDs are namespaced.
Native bodies and normalization evidence are never persisted or forwarded.
Incompatible persisted inventories remain nonactivating at the current
policy revision. A higher reviewed gateway policy revision atomically discards
them, fences old ready/claimed work, and permits bounded rediscovery without
reinterpreting old payloads or expanding authority.
Upstream authoring places all declarations under `on.gateway-dispatch`, with
shared `repos` selecting notifications, code-scanning/Dependabot and command sources.
The repository's `.github/workflows/aw.json` opt-in `{"gateway-dispatch":true}`
remains independently required. Gateway dispatch is exclusive of all other
workflow triggers; non-trigger settings such as roles/bots remain allowed. These compilation
gates never grant activation or dispatch authority; flat triggers, trigger-local
`repos`, the former workflow `on.webhook-gateway` flag, obsolete `on.gateway`,
singular Projects/security spellings, and explicit workflow/repository-dispatch co-declarations
are rejected. Custom `webhooks` arrays and synthetic `event:"webhook"` admission
are excluded; the separate manually approved route contract does not provide a
compiler fallback.
Optional compiler `orgs` is a lowercase/sorted/unique bounded list of GitHub
organization names or `*` patterns. It intersects `repos`, project scopes and
reviewed source enrollment, never widens scope or enumerates App inventory.
Registry activation and live source preflight require authenticated Organization
owner type/ID, not merely matching URL owner text; commands also intersect these
GitHub organization selectors, while external families reject this
GitHub-only metadata and retain their mandatory native scopes.
Jira/Linear HMAC and Azure HTTPS Basic authentication are source-specific; Linear
also checks signed timestamps within one minute and acknowledges durable success
with HTTP 200. Receiver and admission policy
revisions must agree. Native normalization derives all established activities,
including edited on updates, but projection and durable activity identity retain
only their intersection with the subscription's selected types. An empty
intersection or contradictory closed/reopened evidence cannot qualify. Every
forwarded type must be selected. Azure closure/reopening requires complete
delivered old/new state evidence and forwards only the applicable configured
terminal name, never the nonterminal side or the entire configured set.
Optional runtime interoperability executes that source's actual validator/
normalizer, including exact/wildcard sources and whole-batch selector rejection,
not a hosted workflow or an installed compiler.

GitHub notifications require separately reviewed `discovery.activateNotifications`,
absent/false by default, fresh private source/destination inventories, read-only
source-category permissions, shared repos/orgs selectors and independently approved
routes. The embedded semantic catalog mirrors the pinned upstream
`github_notification_webhooks.json`; conformance compares every semantic field.
The receiver filters original actions, typed catalog conditions and the strict
absent-versus-object `issue.pull_request` split before projection. Canonical HTML
URLs bind original repository, parent number/commit SHA and comment/review ID to
the reviewed GitHub server and exact Enterprise base path. Review threads require
the first delivered comment's URL and ID; missing evidence never triggers hydration.
Only selected singleton actions and actual declared matching filter literals
persist. Bodyless notifications, reviews and commit comments do not widen the
seven-source command catalog or confer label writes. Source registration and
workflow-trigger exclusivity are separate compiler/enrollment concerns.

Native gateway slash/label commands follow the exact catalog and actual runtime
at `github/gh-aw@fe4f420f3f4f40bb1ebbcca85af0903d3a967bf3`. Independent reviewed
`discovery.activateCommands` is absent/false by default. Shared source selectors,
private source/destination inventories, immutable approved routes, fresh App
authority, and the existing numeric-v2/projection-v2 fences still apply.
The receiver alone splits issue versus PR comments, checks original actions and
body paths, parses position-zero tokens with native exact/catch-all/trailing-star
semantics, and matches exact labels. It forwards only the canonical original HTML
item/comment URL, selected singleton action, and exact `filters.event` plus
`filters.command` or `filters.label`; bodies and arguments never persist.
Only the seven native comment/body sources qualify; reviews and bodyless actions
do not. Comment anchors must match the selected source and positive original ID.
The reviewed `discovery.serverUrl` (public GitHub by default), including a clean
base path, must agree with the receiving API client and resource origin/path.
URLs cannot register a server or confer access. Compiler prompt `gateway.events`
is local normalized-delivery sugar, not an extra payload channel.

Gateway label commands require `remove_label:true` metadata; false is rejected,
not a read-only activation mode, matching the published contract.
Label consumption additionally requires the source's independently reviewed
`allowLabelRemoval` grant and current receiving-App issues/pull_requests/discussions
write permission, never just `remove_label` metadata. Only the dispatch role has
this capability; receive and local simulation remain mutation-free. Each write
rechecks source authority and occurs after atomic durable batch admission, under
the existing fenced deadline and shared quota. A protected atomic attempt marker
and expiring success receipt outlive the maximum job TTL. Confirmed receipts
survive restart and suppress duplicate writes; unknown outcomes cannot be replayed
against later reapplied labels. Unconfirmed consumption makes the batch terminal
ambiguous without dispatch. Minimal REST issue/PR and GraphQL discussion reads
and removal remain authenticated and never hydrate notification payloads.

## Source tree

| Path | Responsibility |
| --- | --- |
| `aw.yml` | Root catalog manifest and default CAO installation bundle. |
| `<operation>/aw.yml` | Campaign boundary and installation manifest for an operation. User-facing operations include `cao-evolution/`, `dependabot/`, `eu-cra-compliance/`, `optimization/`, `repo-assist/`, `self-care/`, `software-development-practices/`, and `uk-ai-advisory/`. |
| `<operation>/operational-value.mjs` | Optional deterministic repository-scoped operational-value computation installed with its package. |
| `<operation>/problem-clustering.mjs` | Optional bounded problem computation installed with its package. |
| `activity/` | Deterministic Activity collection, JSONL ingestion, PostgreSQL projection, and the `cao` CLI. |
| `cmd/gh-cao/`, `internal/cli/`, `internal/ghcli/`, `dashboard/catalog.go` | Entirely Go operator-facing `gh cao` executable, including onboarding, policy management, PostgreSQL-backed queries, computations and MCP; embeds the authoritative JSON contracts and uses the bundled server's canonical read boundary. Actions packaging remains Node-owned. |
| `internal/dashboardquery/` | Independent Go module owning bounded native Dashboard Language evaluation and the canonical read-session contract; PostgreSQL reads stay behind the server-owned adapter. |
| `dashboard/` | Dashboard campaign, report/source adapters and shared browser UI served operationally by Go or as a synthetic-only Pages demo. |
| `server/` | Optional host-neutral Go HTTP(S) service, deployed-artifact ingester, authenticated canonical API, webhook/rebuild control, Postgres entity storage and default operational state, explicit Redis or single-process memory alternatives, server-side Dashboard Language query engine, externally hosted handler facade, container image, and Azure Container Apps deployment templates. |
| `server/cmd/cao-webhook-gateway/`, `server/internal/webhookgateway/`, `server/internal/webhookgatewayhost/` | Optional isolated gateway entry point, consumer contracts and pure decisions, and host adapters; durable state extends the existing PostgreSQL operational adapter. |
| `server/spec/` | Editable TypeSpec HTTP/SSE, fresh Postgres storage and optional ADX export contracts; generates OpenAPI 3.1, wire JSON Schemas, standalone SQL DDL, Go bindings and ADX setup KQL; checks routes, payloads and canonical field coverage. |
| `dashboard/site/src/data/` | Canonical browser data model, adapters, normalization, storage, and declarative query engine. |
| `research/` | Executable notebooks and experimental reference runtimes used to validate proposed computation semantics against canonical data; these are not dashboard production code. |
| `specs/computations.md` | Versioned computation, bounded insight, provenance, quality, and measure contracts. |
| `specs/repository-layout-and-installation.md` | Normative canonical runtime layout, ownership, materialization, and installation lifecycle contract. |
| `.github/workflows/*.md` | Editable gh-aw workflow sources. |
| `.github/workflows/*.lock.yml` | Generated workflow artifacts; never edit these directly. |
| `.github/workflows/shared/` | Shared policy resolution, control admission, checkout, review-bundle, and observability components. |
| `.github/workflows/cao.json` | Sole persistent, non-secret rollout policy for this source-managed control plane. |
| `.github/aw/` | gh-aw instruction, package, and generated campaign-ownership metadata only; CAO executable resources stay at their canonical catalog source paths. |
| `.github/cao/instructions.md` | CAO-specific operator and authoring guidance; it does not grant rollout authority or execution capabilities. |
| `.github/cao/instructions/` | Task guides (setup, operations, gh cao, gh aw, gh, dashboard analysis, diagnostics) loaded on demand by the `central-agentic-ops` skill; guidance only, never authority. |
| `skills/` | The portable `central-agentic-ops` Agent Plugin router. gh-aw installs it into control repositories at `.github/skills/central-agentic-ops/`. The gh-aw-provided `agentic-workflows` skill lives at `.github/skills/agentic-workflows/`. |
| `specs/` | Normative control, Activity, dashboard, and data contracts. |
| `docs/` | Explanatory and operator-facing documentation site. |
| `architecture/` | LikeC4 model rendered as the interactive Architecture Map; derived from this document, never authoritative. |
| `adr/` | Durable architectural decision history; normative contracts remain in `specs/` and specification-style documentation. |
| `tests/` | Unit, integration, load, and workflow-contract tests. |
| `scripts/` | Repository validation and maintenance utilities. |

The extension's root `go.mod` is separate from `server/go.mod`.
`cmd/gh-cao/` owns process lifecycle and depends on `internal/cli/`, which
depends on `internal/ghcli/` and the declarative assets embedded by
`dashboard/catalog.go`. Namespace-based logging uses the standard Go logger;
GitHub CLI execution uses
`github.com/cli/go-gh/v2`, the same helper used by gh-aw. The Go command layer
owns all extension implementation, argument validation and help. Campaign installation, policy
initialization, campaign mode changes, and workflow enablement run natively in Go.
`gh cao add` delegates package ownership and workflow generation to
`gh aw add`, preserves its option vector, then materializes only the selected
campaign from its installed full `resolvedCommit` SHA or a local catalog's
Git-tracked files. Archive extraction rejects escaping paths and links; staged
resources and declarations are checked before replacing the campaign directory.
Intelligence metadata is refreshed, generated auto-upgrade Actions are pinned
using the installed setup Action, and worker declarations are merged without
widening scope, modes, enablement, or worker ceilings. Missing policy initializes
only the exact current control repository. Initialization refuses
replacement, preview maps to review, and campaign declarations are fully checked
before workflow enablement/disablement. The extension groups guided setup at
`gh cao setup` and independent credential profiles under
`gh cao setup auth github-app|enterprise-app|hosted-cli|token`, with no root-level
`setup-auth` command. Native authentication preserves the `setup-auth` result
contract, options, credential prompts, consent, and read/write scope boundaries.
PAT authentication uses one repository-secret pair, `GH_AW_GITHUB_READ_PAT`
and `GH_AW_GITHUB_WRITE_PAT`, for the control repository's owner only.
Setup and runtime inventory reject cross-owner PAT access; multi-org access
requires GitHub Apps. Workflow generation references that pair directly, with
no PAT slots, repository-to-token routing or separate dispatch PAT.
Dedicated hosted-executor App setup also runs natively in Go, using the shared
manifest callback and App-authenticated installation helpers. It requests exactly
actions, contents, pull requests and workflows write plus metadata read, requires
explicit same-owner repositories and browser approval, rejects all-repository
installations and verifies every requested target. Its private key is written
exclusively to a new mode-0600 temporary bootstrap file for import into the executor's
secret manager, never printed or passed in arguments. Hosted credentials remain
separate from dashboard login and Actions read/write credentials. Setup never
changes policy, authentication mode or hosted-feature gates. The retired Node
profile fails before side effects; unreferenced Node App-creation administration is
removed while Actions credential profiles and inspection remain in
`.github/workflows/shared/github-apps.mjs`.
Repository enrollment (`gh cao repos add OWNER/REPO`),
updates, onboarding, downloads, computations, and all evidence commands in `gh cao`
run entirely in Go. No extension command invokes Node.js, npm, or JavaScript
modules; `CAO_RUNTIME_ROOT` is no longer an extension input. The default reviewed
catalog, fragments, canonical source projections, and MCP contract are embedded
directly from the dashboard's JSON documents, not duplicated as a second catalog.
An explicit `--dashboard` reads a JSON document with directory-confined fragments.
The Go Dashboard Language evaluator resolves those declarations through the
bundled server's transaction-scoped PostgreSQL canonical reader. It performs
no schema migration or file import. JavaScript parity oracles are test-only.
Catalog-only standalone tests enforce independence from Node and services;
data-backed analysis explicitly requires PostgreSQL.
Execution never changes the working directory or grants policy authority.
Help, version, and catalog discovery work without Node or GitHub access. Native Go
`doctor` performs bounded read-only GitHub CLI, gh-aw version, authentication,
and basic local policy structure/compiler-pin checks, with text or JSON results
and nonzero status for failed or skipped checks. Authentication may contact
GitHub; raw authentication output and subprocess errors are never reported.
Doctor does not replace production policy/workflow validation, grant authority,
or bootstrap database storage. There is no Node.js CLI or shell launcher.
`gh cao deploy` owns offline bundle generation (`init`, `generate`, `check`).
`internal/topology/` owns the TOSCA requirement graph and provider parameter
contract; it resolves its generated profile without a TOSCA-specific Go library
and does not parse arbitrary TOSCA or cloud archives. Container Apps bundles
take their baseline infrastructure from `aspire publish` of the Aspire AppHost
(`server/aspire/`); examples, scripts, runbooks and separately staged optional
host templates are embedded in Go. Bundle generation requires the official
Bicep compiler and grants no deployment authority. There is no native Azure
apply command; operators separately review and execute deployments.
Aspire emits the dashboard, collector and job templates separately from its
root infrastructure template. The generated `deploy.bicep` entry point binds
their inputs to reviewed parameters and infrastructure outputs without defining
resources. Infrastructure is the default deployment phase; operators explicitly
select provisioning, verify the job and inventory, then select runtime.
The same Go AppHost's opt-in kind mode starts or reuses a local Kubernetes
cluster and orchestrates the existing evaluation helper in
`server/kubernetes/local.sh`. The helper and its manifests remain the
Kubernetes deployment source for both kind and Docker Desktop.
Node `cao` owns the Actions runtime, `gh cao` owns the operator interface, and
`cao-dashboard` owns the server. Node onboarding and lifecycle implementations
and exports are removed: `init`, `setup`, `setup-auth`, campaign `add`, `mode`,
`enable`, `disable`, `update`, and `upgrade-gh-aw` fail with native replacement
guidance before option parsing, stdin, or legacy two-argument ingestion.
There are no Node compatibility wrappers or native-to-Node bridges.
Node evidence APIs remain supported for agents inside agentic workflows.
The registered `queries`, `query-info`, `prompt`, `query`, `gh runs|issues|prs`,
`computation`, `mcp`, and `download` commands and their dependencies must remain
available in the installed runtime. Similar reads in the operator extension are
intentional; the workflow APIs are neither deprecated duplicates nor test-only
parity implementations. They preserve canonical Dashboard Language execution,
bounded evidence/output contracts and existing authentication boundaries, without
granting policy authority or GitHub writes.
Root runtime upgrades remove only
content-verified retired launchers; consumer-owned files, links, and directories
are preserved. Verified older archives may contain the retired launcher but
never install it.
Human/operator commands belong in the Go extension; server hosting and
administration belong to `cao-dashboard`. Actions execution support, including
workflow-agent evidence APIs, belongs in the shipped JavaScript runtime under
`dashboard/` and the shared control resources.
Agentic workflow execution and agent evidence preparation must not build,
install, or invoke the native extension. Copilot setup stages dashboard evidence
with `gh cao download`. Dedicated extension build, release, and
operator-installer compatibility tests remain separate from agent runtime.
Control-plane validation is
Actions-only, with one implementation invoked directly as
and production policy resolver. The extension exposes no `validate` command.
Native policy parsing still guards operator construction
and mutation; it is not a second control-plane validator. The workflow does not
build or download the Go extension or require consumer npm metadata. Runtime
tests preserve report and exit-code contracts. The JSON report remains under `RUNNER_TEMP`, outside
the checkout, so creating it cannot trigger a dirty-working-tree warning.
Dashboard CAO actions and marketplace copy commands use the Go hierarchy;
their executor launches `gh cao` without invoking repository shell scripts.
From the repository root, `make build` creates the ignored local extension
binary and `make check` runs formatting checks, `go vet`, race-enabled unit
tests, and a build. Go checks are scoped to `cmd/`, `internal/`, and the root
`dashboard` embedding package, excluding
npm dependency sources and the independent server module.
`scripts/build-release.sh VERSION [OUTPUT_DIRECTORY]` cross-compiles standalone
Linux, macOS, and Windows binaries for amd64 and arm64 with CGO disabled and the
exact stable release tag embedded in `main.version`, then creates SHA-256
checksums. `make release VERSION=vX.Y.Z` writes these assets to an empty
`dist/gh-cao/` directory.
The root installer downloads the matching platform asset and `checksums.txt`,
requires one exact SHA-256 entry and the expected embedded version, then
atomically replaces the binary in GitHub CLI's `gh-cao` extension data directory.
It honors `XDG_DATA_HOME` and Windows `LOCALAPPDATA`, refuses linked/source
installations, and never replaces a working binary on download or verification
failure. An explicit stable-format catalog tag selects the same extension
release; other catalog refs use the latest published version-tagged extension,
including prereleases but excluding drafts, independently of the runtime
revision. Before changing tools or CAO files, the installer requires a complete
six-platform asset set and checksums. It accepts the legacy `OS-ARCH` naming set
as well as `gh-cao-OS-ARCH`, preferring the latter when both are complete, without
mixing names or retrying another asset after verification failure.
For a newly initialized policy only, it aligns the former catalog's schema URI
from an older extension with the installed catalog's canonical schema URI,
rejecting unknown mismatches without rewriting authority fields or existing policy.
Initialization and setup invoke `gh cao`. Node.js remains a legacy-installer/pipeline
prerequisite, not a dependency of native setup or other Go extension commands.

Campaign manifests are the catalog's source of truth for installed workflows and
the trusted materializer bootstrap. The materializer copies executable resources
from the package's immutable full `resolvedCommit` SHA to the same top-level
paths they occupy in the catalog, replacing each bounded campaign-owned
destination so removed files cannot survive an update. Activity and Dashboard
have no component manifests: installing the root package makes `gh cao`
materialize the verified CAO runtime archive, which supplies their modules. A
legacy focused Dashboard package record from an existing installation retains
ownership of its directory when root materialization runs; all selected
revisions are preflighted before replacement. Source-managed and installed
control repositories therefore execute one layout. `.github/aw/` remains
exclusively gh-aw-owned.

Activity and Dashboard use the standard npm `files` contract in the dedicated
`runtime/package.json`, rather than copying their development directories
wholesale. The producer-side `npm run runtime:pack -- DESTINATION REVISION`
command packs with lifecycle scripts disabled, bundles the YAML parser with
esbuild and its dependency license notices, and seals an exact-revision inventory
and checksums. Neither published nor developer-packed runtimes include retired
Node onboarding or lifecycle administration modules.
Filesystem-relative CLI modules, workers, and build inputs remain at their
canonical paths rather than being forced into a single-file executable.
The conventional `cao-runtime.yml` pipeline builds on main pushes. Read-only
build/test and source-free attestation use separate jobs, producing exact-SHA
Actions artifacts retained for 90 days. The Release workflow creates a draft
stable tag at an exact main SHA, waits for that SHA's successful runtime push
run, verifies the checksum and signed provenance of both the runtime archive
and the Azure deployment-asset bundle (`cao-azure-<sha>.tgz`: an allowlisted
Docker build context for the Azure image targets, the compiled ARM template,
and a per-file SHA-256 manifest, with no adopter policy, which builds supply
through the `cao-policy` named context), and attaches
both archives and checksums together with the six extension binaries and their
checksum manifest.
The extension build runs in a separate read-only job at the exact release SHA
with Go caching disabled, runs extension checks, and verifies the embedded tag.
The source-free attachment job checks the complete binary checksum manifest;
publication requires the exact eleven-asset set before publishing the completed
draft as an immutable prerelease. A maintainer reviews the completed notes and
promotes the prerelease to stable. Publication locks
the tag and assets through immutable releases; no workflow mutates release
assets afterward. Stable tag sources use release assets; main/SHA sources use
the successful, unexpired Actions artifacts. The operator materializer verifies GitHub signed provenance bound
to the catalog, signer workflow, source SHA and signer SHA on a GitHub-hosted
runner before extraction, then checks the inventory, checksums and ownership.
When the exact main/SHA runtime build is queued or running, materialization
waits for it for at most five minutes; failed, missing, expired, timed-out, or
unverifiable artifacts fail closed without source/npm packing or latest-release
fallback. Runtime packaging from a catalog checkout belongs to
`scripts/build-cao-runtime.mjs`; local source materialization is not an
installation path. Normal operator installation needs Node.js and authenticated GitHub CLI
artifact/attestation access, not npm.
The materializer installs only owned canonical destinations from the archive
and does not replace consumer-owned root package metadata. Installed control
repositories keep the
repository-local pipeline CLI, collection and query runtime,
dashboard production sources, build inputs, and dependency manifests. Tests,
fixtures, screenshots, contributor tooling, and catalog-only component
manifests stay in the catalog. Dashboard workflow builds install production
dependencies only.

The Agent Plugin is a separate distribution: the control-plane installer does
not copy its manifest, Copilot extension, bundled specification documents, or
repository-only dashboard authoring skills. Materialization preserves
pre-existing plugin resources outside its owned runtime destinations. The
installer adds the repository-root `aw.yml` package. That manifest explicitly
composes only the Activity, dashboard, and validation workflows, seven shared
control-plane resources, two control-repository skills (the gh-aw-provided
Agentic Workflows skill and the `central-agentic-ops` task router), and the
gh-aw project settings. The Agentic Workflows skill is installed by
`gh aw init` at its default location and routes to upstream guidance; it
replaces the custom agent gh-aw retired. Version-sensitive behavior remains
constrained by the control repository's policy-pinned `gh aw` CLI. The manifest
declares no `agents`, so gh-aw auto-scans `agents/` and `.github/agents/`; the
repository keeps neither directory, and its repository-only customizations are
skills. gh-aw v0.91.5 still auto-scans the root `skills/` directory after
resolving explicit skill declarations, so that directory contains only the
portable CAO skill intended for control repositories and a contract test locks
its exact inventory.
Operational campaign manifests contain only their owned workflows and catalog
resources; they do not import the root catalog package. `gh cao add` is the
supported lifecycle boundary after control-plane installation and materializes
the selected campaign's canonical runtime without reinstalling control-plane or
Agent Plugin resources.

`gh cao add WORKFLOW_OR_CAMPAIGN` is the single workflow/campaign installation
command, without a campaign-add subcommand or repository enrollment. Bare catalog
workflow names, explicit `.md` sources, GitHub blob URLs and the published
Daily Repo Status qualified shorthands select standalone installation; campaign
coordinates and existing local directories select campaign installation with
unchanged gh-aw options. There is no failure-driven fallback between installation kinds.
Standalone installation delegates installation and compilation to gh-aw, verifies the exact standalone
identity and CAO admission gate, and registers new workflows in review mode without
widening existing policy. Repository enrollment is separate: `gh cao repos add
OWNER/REPO` verifies one exact repository and stages review-safe policy.

`npm run test:runtime-install` builds the actual producer archive and validates
its installation commit from a fresh
checkout, including the operator CLI, local runtime and policy verification,
the bundled YAML parser without node_modules, and a dashboard build using only
production dependencies. The test requires npm
registry access, but does not create credentials or dispatch workflows.

### Operator onboarding

The primary path uses `gh extension install githubnext/gh-cao`, then runs
`gh cao setup` from an existing GitHub control checkout. Documentation presents
the curl installer in a troubleshooting callout for SAML-token installation
failures, not as the default installation path.
The fallback installer uses upstream `github/gh-aw`'s `install-gh-aw.sh` for gh-aw and
downloads the native gh-cao extension. Public tool release discovery and downloads
are anonymous and ignore curl authentication configuration; only the upstream
installer's child process loses token variables and the Actions `INPUT_VERSION`
override. Stored credentials and authenticated control-repository and runtime
provenance operations remain intact. Repository creation and cloning remain
explicit `gh repo create` and `gh repo clone` operations or the installer's
`--create-repo`, not native setup effects. Native
`internal/cli/native_setup.go` owns guided scope and authentication; runtime
preparation lives in `internal/cli/setup_runtime.go`. Setup distinguishes absent
policy from malformed policy, constructs only a missing exact campaign-free
baseline with the same helper as policy-only `gh cao init`, and saves it after
configuration succeeds, before optional publication.
After approval and before credential changes, missing runtime is
prepared by gh-aw in an isolated checkout at the selected stable release, then
materialized from the exact-SHA attested runtime using shared acquisition,
extraction, and verification helpers. All destinations are preflighted; matching
files are retained, missing files added, conflicts rejected, and unrelated
files preserved. Complete installations are reused rather than upgraded.
Missing gh-aw is installed at the release manifest's minimum version; existing
older or broken extensions require explicit repair. Native setup needs no local
Node.js and never changes the process working directory. Failures can leave
prepared runtime files but never claim policy or external settings were rolled
back. Repository creation, commits, pushes, campaign enrollment and execution
are never implicit setup effects.

After configuration, native `internal/cli/setup_publish.go` may offer interactive
publication with separate default-No confirmation. An isolated Git index
provides the file summary, policy diff and temporary full-diff file without
changing real staging. Eligible files are exact runtime/package destinations
prepared by this setup plus policy, not broad runtime directories. Publication
requires an empty real index, one matching origin push destination, the remote
default branch, and equal local/remote HEADs (or both unborn). It rechecks
reviewed files, Git state and destination before staging only reviewed changes,
and verifies the resulting commit's tree, branch and parent before normal push.
Existing local commits, feature branches or uncommitted earlier runtime require
manual publication. Hooks, identity and branch protections remain effective;
no force, additional tags or submodule pushes are allowed. Failed pushes retain
the local commit and report recovery guidance. Declining/cancelling publication,
headless mode and CI leave configuration local. Successful push returns Actions
links marked monitoring pending, never dispatching, polling
or waiting for collection/deployment.

The root `install-gh-cao.sh` checks required tools, Node.js 24+, GitHub sign-in, and checkout-root
readiness before installing or upgrading anything. Repository creation and
cloning are private-only and require an explicit `--create-repo OWNER/NAME`;
existing clone directories are never overwritten. Bare installation ends with
the explicit `gh cao setup` next step. `--setup` attaches guided setup directly
to the controlling terminal after control-plane installation when one is
available. Without a terminal or when `CI` is set, setup applies only an exact
public-control-repository profile: self-only read and Activity scope, no
campaigns, no Pages configuration, and repository workflow-token
authentication. Private/internal repositories, broader existing policy, or
installed campaigns fail closed. Headless repository creation still requires
an exact `--create-repo OWNER/NAME`, and missing prerequisites fail rather than
appearing successful. Streamed bootstrap children otherwise retain null stdin.

Native setup owns terminal presentation, cancellation, explicit scope,
authentication and review/apply confirmation. It neither configures Pages nor
asks for public-publication consent. `setup --json` retains
structured stdout. Native setup/authentication and lifecycle tests exercise the
supported operator paths without a local Node installation; Actions runtime
tests separately enforce retired-command rejection and unchanged files.

Campaign installation and execution are separate operator actions through
`gh cao add` and `gh aw run`. Operators review and commit workflows
and bounded review-mode policy together before dispatching work. Campaign
installation never commits, pushes or dispatches; setup's separately approved
publication is monitoring-only.
Enabling an orchestrator
also resumes its schedule; operators may pause it with `gh workflow disable`
without cancelling requested work. Validation records a manually paused
orchestrator with active workers as a pause note rather than recommending
scheduled re-enablement. Runtime success is not proof of a proposal, applied
change, or operational value.

The policy may declare `control-plane.activity.repositories` as an exact,
nonempty subset of globally allowed repositories. This separates evidence
collection scope from campaign rollout authority without silently narrowing
either. Authentication planning uses the declared subset when present and
otherwise preserves its existing fail-closed behavior. Repository-local
workflow-token collection remains bounded to the control repository and does
not authorize cross-repository evidence access.

## Architectural boundaries

### Authority and execution

- CAO controls **whether and where** an operation runs; gh-aw controls **how**
  the admitted workflow runs.
- `.github/workflows/cao.json` is policy, not a credential store. Credentials
  stay in GitHub Actions secrets and are resolved inside a run.
- Review mode is the default. Live operation requires explicit standalone
  workflow or campaign/worker policy, scope, and target authority.
- Target repository files cannot grant, narrow, or revoke control-plane
  authority.
- GitHub tools available to agents are read-only. Repository changes use only
  safe-output capabilities declared by the workflow.
- Missing policy, authority, credentials, access, or required evidence fails
  closed.

### Orchestrators and workers

- Orchestrators may discover and select only within resolved policy. They do not
  mutate target repositories.
- A worker processes exactly one dispatched target, cannot discover additional
  targets or dispatch more work, and cannot widen its mode.
- Dispatch envelopes carry repository identity, mode, review destination, and
  provenance. They never carry credentials.
- Standalone workflows use their own policy identity and bounded precomputed
  targets, not synthetic campaigns, workers, or dispatcher envelopes.

### Evidence and presentation

- Activity records bounded evidence; it does not determine rollout, outcomes,
  or operational value.
- JSONL snapshots are authoritative inputs. Actions caches, SQLite, IndexedDB,
  are disposable transport or query projections; hosted Postgres holds current
  dashboard entities, not rollout authority.
- Missing, stale, partial, and zero evidence are distinct states.
- Computations consume canonical evidence, preserve its quality and provenance,
  and emit bounded, versioned results; they do not create authority or convert
  runtime success into verified outcomes or operational value.
- Overview counters use IndexedDB-native counts or request-scoped declarative
  queries over canonical records. A separate daily run-count projection and
  compact per-Run contribution receipts support explicitly migrated additive
  health queries; receipts survive detail eviction and replacement updates
  subtract old contributions before adding new ones atomically. Its dimensions
  are namespace, UTC run-start date, repository, and workflow. Existing detail
  storage and retention are unchanged. Daily buckets and receipts retain the
  current UTC Monday-start week and its two preceding weeks independently of
  detail-retention overrides; backfill cannot recover already-evicted history.
  Other daily metrics and computation-result projections are not persisted.
  Changes to this projection, reconciliation, retention, source, or migrated
  consumers require `POSTGRES_URL=... npm run test:conformance:daily-run-counts`
  against an isolated PostgreSQL database whose test role can create schemas,
  with native Chromium installed. Skipped backends or browser emulation alone
  are not conformance; `npm run check` does not run this additional gate.
  Failure clustering and audit diagnosis execute in
  bounded, selected-partition queries. Runtime facts evaluate orchestrators first
  and enumerate worker targets only when orchestration is eligible. Worker facts
  use one evaluation partition per target so success on one target cannot mask
  failure on another.
- Dashboard selection, filtering, joins, grouping, aggregation, ordering, and
  pagination are declared in Dashboard Language. They execute in the data Web
  Worker for static deployment and as SQL over PostgreSQL for server deployment.
  Redis may cache bounded server query results but never executes dashboard
  queries or stores canonical dashboard entities.
- UI effects and components render query results; they do not reconstruct
  business relationships or query source data.
- The local Redis profile binds to loopback and serves HTTP for local debugging
  or HTTPS only with operator-supplied certificate files.
- The hosted Redis profile runs behind an explicitly trusted HTTPS proxy,
  authenticates users through GitHub OAuth plus explicit user, organization, or team
  authorization, limits rebuild control to explicit administrators, verifies
  webhook signatures, deduplicates deliveries, and coordinates bounded
  request-independent rebuilds through Redis so multiple stateless replicas
  cannot replace the projection concurrently. Its client exposes the active
  GitHub login and supports explicit account switching through a fresh OAuth
  account-selection flow without combining account authority. Hosted transport
  is fail-closed: Redis uses TLS by default when selected and always in Azure; a deployment-managed
  Redis service may use private plaintext only through an explicit opt-in and a
  private address. A public listener terminates TLS directly, while a private
  container listener may rely on proxy TLS only when the direct proxy peer belongs
  to an explicit private CIDR allow-list. Forwarded hosts must still match the
  public host allow-list and forwarded protocol must be HTTPS. Logout atomically removes active session
  authority before remote token revocation; transient GitHub failures retain
  encrypted credentials only in the selected operational revocation queue
  (restart-persistent with Redis or PostgreSQL, process-lifetime with opted-in memory), drained by a
  bounded maintenance worker. Encrypted records identify their key so controlled
  rotation can retain the previous key until sessions and revocations drain.
  Refreshed sessions use an atomic compare-and-swap so logout cannot be undone
  by a concurrent OAuth refresh.
- The `azure-container-apps` topology (`internal/topology/`) uses the
  existing process-owned container host with PostgreSQL operational state,
  managed HTTPS ingress and explicitly verified private proxy peers. It reuses
  private PostgreSQL and the separate provisioning job module, but uses Log
  Analytics without Application Insights or Redis.
  Hosted acquisition is always continuous native collection: the Aspire AppHost publish model (`server/aspire/publish.go`) deploys an
  always-on collector Container App and manual backfill job beside the
  admission-only web app, sharing the PostgreSQL operational queue. The
  collection App's installations bound reach, discovery is windowed to the last
  seven days, and only collector identities receive the App key. Compact VM
  profiles run the same workers co-resident with `serve-hosted`. Actions
  snapshot ingestion is not a hosted deployment option; builds never download
  a catalog-owned dataset implicitly. Instance policy,
  credentials, collection App installations and target enrollment remain
  adopter-owned inputs, not public deployment defaults; collection never
  widens rollout policy.
  Web and collector activation is default-off until independently verified
  provisioning and inventory pinning (or explicit ingestion) succeed. `deploy init --deployment azure-container-apps`,
  `deploy generate` and `deploy check` produce an offline review bundle;
  operators separately execute reviewed Container Apps templates. Generation
  does not deploy or establish runtime acceptance. Azure Functions runtime,
  deployment commands and local harness support are retired.
- Explicit `CAO_GITHUB_LOCAL_USER` development OAuth replaces membership
  authorization with one configured GitHub login and a valid numeric account
  ID. Classic login requests `read:user` without `read:org`; GitHub App clients
  retain `offline_access`. It requires a process-owned loopback TLS listener,
  one matching allowed host and exact callback authority/path, and loopback
  request peers. Proxy trust, external/platform hosting, CORS, and simultaneous
  user/organization/team/SSO policy are rejected. Sessions are bound to the mode and
  developer and cannot cross into ordinary hosted authorization. Administrator
  allowlisting, recent OAuth assurance, CSRF, explicit classic `repo` consent,
  and live target writer checks are unchanged. Operators must not expose this
  development listener through tunnels or proxies.
- In the durable PostgreSQL or Redis server-collection profiles, delivery deduplication, repository debounce,
  and task append are one atomic admission. Memory provides the same
  atomic admission within one process lifetime, not restart durability. Queue transitions append
  replacements or dead letters before ACK in one operational operation; completed
  entries are ACKed and deleted atomically. The task stream applies backpressure
  at its configured capacity and never trims recoverable work, so worker crashes
  and ambiguous client failures may repeat collection but cannot silently lose
  admitted work. Delivery recovery preserves both its delivery boundary and
  pagination progress, and advances the boundary only after redelivery requests
  succeed. Enrollment changes are serialized while withdrawal persists erasure
  for the exact membership snapshot before removing it; workers serialize
  erasure with collection and reject or erase stale queued collection tasks.
  Workers persist not-before retries in a separate due-time set and promote
  ready tasks without sleeping on delayed work; scheduled tasks count toward
  backpressure and queue depth. Shutdown preserves leased work, and
  repository-lock contention backs off without consuming collection attempts.
- `server/internal/githubquota` is the CAO-side authority for GitHub API quota.
  A bucket is one independently metered quota identified by GitHub App
  identity, installation, and rate-limit resource, never by a token. Redis
  keeps GitHub's last authoritative observation separate from expiring
  reservations. Admission requires remaining minus reserved minus cost to stay at
  or above the requested floor. Same-window observations never raise remaining
  quota, and parking never discards the primary quota state. A non-secret
  provider registry lists the candidate buckets for a workload, and selection
  prefers the unparked, known bucket with the most headroom. Each accepted
  observation also merges the bucket's peak usage into a 15-minute Redis slot
  retained for 24 hours; administrators read it through
  `GET /api/v1/github-quota/usage` and the `github-quota-usage` runtime source
  that the Ingestion page charts. Existing collection budgets do not use this
  service yet.
- Signed repository lifecycle deliveries are durably queued as independent
  discovery hints. Workers reconcile complete authenticated installation
  coverage, exclude archived repositories, persist erasure work before removing
  absent coordinates from enrollment, and queue collection for verified active
  repositories. Archive, deletion, rename, and transfer evict old repository
  evidence and retained inventory through the existing erasure/projection path.
  Delayed deliveries cannot restore obsolete coordinates or lifecycle states;
  legacy lifecycle metadata cannot recreate absent canonical repositories.
  Workers also reconcile active installation lists on startup and every hour by
  default, configurable with `CAO_COLLECT_REPOSITORY_REFRESH_INTERVAL`,
  coordinating replicas with an operational lease and persisted
  admission timestamp. `cao-dashboard backfill --repositories-only` forces the
  same repair without replaying history or scanning workflow runs; unchanged
  repositories are not recollected by list refresh alone.
- The ingestion reliability simulator uses strict, seeded JSON scenarios to
  generate up to 50,000 synthetic repositories and 1,000,000 workflow and
  optional issue events combined.
  Signed webhook traffic uses the production endpoint and queue admission path;
  a bounded fake GitHub REST API supplies timed latency, outage, rate-limit, and
  transient-error windows to the normal collection subprocess. The simulator is
  a local reliability exercise, not a complete GitHub API emulator or a
  production-capacity guarantee.
- The deployment-neutral CAO server package builds the dashboard and Go server
  together, runs as a non-root user, and mounts the authoritative artifact
  read-only from an externally populated named volume whose complete payload is
  hash-verified and atomically installed. Its workflow publishes
  `ghcr.io/githubnext/gh-cao/cao-server` on pushes to `main` and published
  releases after protected-main ancestry validation, source tests, Dockerfile
  and workflow security linting, independent Trivy and Grype high/critical CVE
  gates, a Dockle hardening check, and Syft SPDX SBOM generation. Lint, test,
  and image build/scanning run as separate jobs with no package-write
  authority. Raw static-check outputs are retained in a short-lived artifact
  even when a lint gate fails. The protected-main
  `.github/workflows/cao-package-publish.yml` reusable publisher revalidates
  caller authority, exact source metadata, the checksummed image archive, and
  OCI labels before publishing the exact digest and attaching GitHub SLSA
  provenance and SBOM attestations. Privacy-preserving
  non-nested step summaries report only check scope, policy, and outcome. The
  workflow also admits manual branch builds only when both original and rerun
  actors have maintain or admin permission, the executing workflow is current
  protected `main`, and the requested source branch resolves to its current
  head. Those packages use a separate immutable dispatch identity and cannot
  redefine main or release identities. The
  single image exposes the multi-role server binary so downstream Docker
  Compose deployments select `serve-hosted`, `collect`, `backfill`, or `doctor`
  per service without rebuilding the package. Canonical identities are
  immutable commit or release identities, never mutable channel tags.
  Host-neutral source builds use `server/Dockerfile` with explicit version and
  revision build arguments; deployment promotion and rollback belong to the
  application host. The source build
  produces a lean admission-only dashboard target and a private Go collector
  target with Git for the reviewed Value Git transport, but no Node, GitHub CLI,
  gh-aw or Activity projection catalog. PostgreSQL retains the exact reviewed
  inventory configuration and source-epoch-bound evidence; collector and
  backfill roles share these durable stores rather than an evidence volume.
  The internet-facing dashboard holds the webhook secret but no collection
  private key. Unexposed collector and idempotent backfill services hold the
  read-only GitHub App key. The collection profile leaves
  `CAO_SOURCE_DIRECTORY` unset; separately selected snapshot ingestion
  can still mount a verified operational snapshot read-only.
  Locally source-built images are not admitted through the package workflow's vulnerability scans,
  hardening check, SBOM, or artifact attestations; those guarantees continue
  to apply only to published packages.
- The independently executable native collection service in
  `server/internal/collectnative/` acquires scoped Actions artifacts, projects
  metadata-only sessions and compacts JSONL without subprocesses or Activity
  files. PostgreSQL owns exact-attempt acquisition leases, scope epochs and
  bounded safe publication intents. Canonical projection executes the embedded
  authoritative routing queries through the Go SQL engine, then commits the
  graph, revision and consumed intent atomically. Approved trace admission can
  use a private PostgreSQL object/ledger transaction and completes before safe
  publication. Native historical tasks bind their admission epoch and use
  receipt-fenced queue acknowledgement. A bounded database ownership transaction
  serializes authenticated enrollment changes and atomically withdraws safe
  intents, canonical evidence, daily contributions and configured shared trace
  objects; statistical caches become unavailable. Operational indexes
  cannot grant native scope, and reenrollment does not reapprove withdrawn
  traces. These are shared durable boundaries, not filesystem caches.
  The existing backfill API can use paginated native enrollment and publication
  recovery without a lake. Historical queries freeze their window before API
  access and carry workflow/run-page cursors through receipt-fenced queue
  replacement. Separate discovery/attempt capacities permit work to drain;
  running native roles also replay orphaned publication intents after ACK.
  The opt-in hosted composition selects this boundary for admission, workers,
  rebuild, cold start and explicit repository repair without constructing a
  filesystem lake, Runner or legacy projection lifecycle. Source-bound immutable
  inventory bytes replace packaged inventory paths; PostgreSQL retains the exact
  reviewed document so a replica can restore it by its explicitly selected
  digest, and checks current target/control inventory inside canonical activation.
  Webhook/control deliveries carry source epochs and fresh queue receipts.
  Universal output lifecycle survives run-detail expiry and run reprojection;
  webhook deliveries and durable Value invalidations remain hints, not acquired
  adoption or Value evidence.
  The separately selected `NativeValues` lane evaluates the reviewed Value
  policy and supported collector in Go, using Git only for its declared Git
  acquisition requirements. Optimization uses the canonical PostgreSQL query
  boundary; the separately registered Dependabot collector acquires bounded
  alert and pull-request lifecycles through the shared native quota bridge
  and publishes three atomic cutoff packets. The local evaluator consumes
  their canonical facts; incomplete cutoffs remain missing, never zero. Its
  private invocation scratch is disposable: PostgreSQL restores the original
  source-epoch-bound packet/proof snapshot, fences publication against that
  starting packet, and erases private proof/publication ownership atomically on
  withdrawal. Those selected-feature dependencies are not dependencies of native
  run acquisition, projection or trace admission; local query execution has
  its separate owned canonical PostgreSQL boundary.
  Native archive admission binds the original dispatch epoch before lossy
  normalization. Its PostgreSQL metadata-only privacy ledger withdraws visibility
  with source ownership and durably retries epoch-specific Blob retirement;
  physical Blob deletion is deliberately not a cross-backend transaction.
  Shared trace withdrawal still commits with source enrollment, and does not
  relax ADX's single-exporter activation restriction.
  `CollectorConfig.NativeAcquisition` explicitly selects the hosted native
  profile; environment deployments use `CAO_COLLECT_NATIVE=true` and an exact
  provisioned inventory digest or an explicitly reviewed full control commit
  (`CAO_COLLECT_NATIVE_INVENTORY_REVISION`). Hosted source resolution invokes
  the shared Go `BuildInventory` function through an App-authenticated GitHub
  adapter, not Git or Node. Successful immutable builds use the operational TTL
  cache and a bounded cross-replica lease, isolated by builder version, API/App,
  repository and revision. Cache hits retain visibility checks; failed builds,
  incomplete source trees and cache/lease errors never become empty inventory.
  `Acquisition.PinInventoryConfiguration` provisions
  reviewed bytes once; replacement requires an explicit expected-digest CAS.
  Default audit adapters cover Copilot, Claude, Codex, Pi and Gemini. Unsupported
  custom engines, expanded-report requests, external baselines, training and
  intelligence semantics reject rather than lose findings. Source-specific
  missing evidence still produces honest partial/unavailable results. Optional
  Value dependencies are validated only when selected. Public-constructor tests
  exercise real PostgreSQL, replica restoration and worker execution without an
  executable PATH or legacy files. Doctor shares native setting and selected
  Value dependency validation, and does not probe legacy lakes or projection
  locks for native deployments. App-backed collection without native selection
  now fails at startup; without an App, snapshot ingestion requires an explicitly
  selected source. Unsupported Value collector registrations fail closed rather than
  launching the former JavaScript runtime.
  See `specs/server-ingestion.md` section 2.4.
- Browsers and external clients never receive Redis or Postgres endpoints or
  credentials. Dashboard source replacement is transactional in Postgres; a
  failed replacement leaves the previous committed data available. An empty
  Postgres store is not ready until loaded from authoritative inputs.

### Source and generated artifacts

- Edit `.github/workflows/*.md`, then compile with `gh aw compile`; do not edit
  `.lock.yml` files by hand.
- Keep executable campaign resource destinations aligned with their catalog
  source paths; do not add a parallel installed-runtime tree under `.github/aw/`.
- Update installed campaign records through gh-aw campaign commands rather than
  editing `.github/aw/campaigns/*.json`.
- Keep policy and workflow changes together because admission resolves policy
  at the exact workflow SHA.
- `.github/workflows/cao.json` remains the only rollout policy. Optional
  `.github/workflows/cao.<deployment>.json` profiles may extend it only with
  `control-plane.web.host`; composition is relative, directory-confined,
  cycle-bounded, duplicate-key rejecting, and validated after merging. A
  deployment profile cannot alter scope, campaign enablement, modes, targets,
  workers, credentials, or any other control-plane authority.

## Technology choices

- **GitHub Actions and gh-aw** provide the execution environment, workflow
  compiler, agent harness, authentication, and safe-output processing.
- **Node.js 24 and ECMAScript modules** implement dependency-light control,
  collection, data, and local tooling.
- **JSONL** is the bounded evidence interchange; **IndexedDB** supports the
  synthetic Pages demo; **Postgres** stores and queries local and hosted data through the canonical
  adapter and implements default durable operational services; **Redis** is
  an explicit alternative operational adapter for caches, queues, coordination, rate limits,
  and sessions, with bounded volatile memory available only for an explicitly
  acknowledged single-process hosted deployment.
- **Go** serves the hosted dashboard HTML and assets with its same-origin
  authentication, ingestion, reconciliation, rebuild, query, and revision-event
  service, plus the independent native GitHub CLI extension scaffold.
- **Dashboard Language** keeps data operations declarative and off the browser
  main thread.
- **Astro/Starlight** builds the documentation site. The dashboard has a
  separately bundled browser UI shared by operational Go serving and the
  synthetic-only Pages demo. Documentation and demo publication never consume
  operational artifacts.

## Where to read next

- `specs/control-architecture.md` defines authority, admission, and execution
  invariants.
- `specs/server-ingestion.md` defines evidence collection and snapshot semantics.
- `specs/github-api-capacity.md` defines deterministic GitHub acquisition-cost
  and fleet-capacity modeling.
- `specs/value.md` defines the cross-subsystem Value contract, including
  measurement meaning, collection lanes, retention, webhook hints, archive
  linkage, and bounded failure diagnostics.
- `specs/dashboard-data.md` defines the canonical data architecture.
- `specs/dashboard.md` defines the dashboard product contract.
- `specs/repository-layout-and-installation.md` defines canonical runtime layout and installation conformance.
- `docs/architecture.md` explains the control plane for operators.
- `architecture/` holds the LikeC4 model behind the interactive
  [Architecture Map](https://githubnext.github.io/gh-cao/architecture-map/);
  this document remains authoritative when they differ. Model elements link the
  sections they derive from; tests fail when a linked heading is renamed.
- `AGENTS.md` records repository conventions and focused validation commands.

Update this file when a top-level subsystem, dependency direction, authority
boundary, or source-of-truth location changes. Record narrower design rationale
in `adr/`, but put current requirements and conformance rules in the relevant
normative specification.
