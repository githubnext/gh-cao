---
title: Data model
description: Understand the canonical entities, relationships, identities, and lifecycle of Central Agentic Ops dashboard data.
agent:
  type: data-model
  prominent: true
---

The data model gives every retained campaign, repository, workflow, run, and
run-owned record a stable identity and explicit relationships. Read this page when you
need to understand what a dashboard record represents or how records connect.
Views query this source-neutral model instead of interpreting upstream formats
directly.

Production and local Go/PostgreSQL namespaces use this same model.
Pages demonstrates it with generated synthetic enterprise evidence through
production normalization, canonical ingestion, queries, and shared views—not
presenter fixtures. The demo has no live services or operational-data input.

For deployment topologies, trust boundaries, consistency and recovery, start
with [Data architecture for cloud architects](dashboard-data-architecture.md).

When changing canonical entities or storage, continue to the
[Dashboard Data Architecture Specification](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md),
then `dashboard/site/src/data/`. See
[Data ingestion](/gh-cao/dashboard-data-ingestion/) for collection, JSONL
publication, retention, browser updates, and PostgreSQL projections.

## Entity map

```mermaid
erDiagram
  accTitle: Canonical execution lineage
  accDescr: Repositories contain workflows and execute runs. Campaign membership is optional. Each run owns Domain, Tool, Skill, Friction, Audit and Issue records. Safe-output lifecycle is retained by repository and workflow independently of run detail.
  CAMPAIGN o|--o{ WORKFLOW : classifies
  REPOSITORY ||--o{ WORKFLOW : contains
  REPOSITORY ||--o{ RUN : executes
  WORKFLOW ||--o{ RUN : defines
  RUN ||--o{ DOMAIN : records
  RUN ||--o{ TOOL : invokes
  RUN ||--o{ SKILL : activates
  RUN ||--o{ FRICTION : records
  RUN ||--o{ AUDIT : records
  RUN ||--o{ ISSUE : creates
  REPOSITORY ||--o{ OUTPUT_LIFECYCLE : retains
  WORKFLOW ||--o{ OUTPUT_LIFECYCLE : produces
```

The map focuses on execution lineage, including all six run-owned record types.
Campaign membership is optional. Operational-value records have separate
repository and workflow relationships, listed with the identities below.

## Entities

| Entity | Canonical identity | Parent relationships | Purpose |
| --- | --- | --- | --- |
| **Campaign** | Namespaced deterministic ID from the stable campaign slug | None | Classifies an installed starter campaign and its maintenance state. |
| **Repository** | `github:repository:<github-id>` | None | Represents one GitHub repository across renames. |
| **Workflow** | `github:workflow:<github-id>` | Repository | Represents one workflow across path or filename changes. |
| **Run** | `github:run:<owner>/<repository>:<run-id>` | Repository and Workflow | Converges observations for one repository-scoped GitHub Actions run while retaining the latest observed attempt. |
| **Domain** | Namespaced deterministic source ID | Run | Records allowed and blocked firewall observations. |
| **Tool** | Namespaced deterministic source ID | Run | Records MCP and Bash calls. |
| **Skill** | Namespaced deterministic source ID | Run | Records extracted skill invocation counts and failures. |
| **Friction** | Namespaced deterministic source ID | Run | Records gh-aw's precomputed friction-cost summary. |
| **Audit** | Namespaced deterministic source ID | Run | Records lifecycle, policy, grader, agent, and other execution observations. |
| **Issue** | `github:issue:<owner>/<repository>:<number>` | Run | Records issue and pull-request safe outputs. |
| **Output Lifecycle** | Deterministic producing Run, safe-output type, and exact target/evidence identity | Repository and Workflow; immutable producing `runId` reference | Records universal delivery, adoption, reversal, and observed survival state independently of Value and run-detail retention. |
| **Operational Value** | Deterministic repository, value ID, and timestamp identity | Repository | Records a campaign-defined numeric repository metric. |
| **Operational Value Evidence** | Deterministic repository, workflow, metric, and metric-version identity | Repository and Workflow | Retains a coherent evidence packet connecting intent, safe outputs, accepted implementations, and independent repository snapshots. |
| **Workflow Value Collection** | Deterministic repository and workflow identity | Repository and Workflow | Retains the reviewed registration and latest collection decision separately from actual attempts and accepted capture/cutoff clocks. |

Names, paths, timestamps, and ingestion order are not canonical identities. Stable upstream IDs take precedence; deterministic source coordinates are used only when an upstream system provides no stable ID.

## Safe-output lifecycle

Every successful `safe_output.result` creates one compact Output Lifecycle row,
whether or not the workflow defines Operational Value. Delivery and adoption
are separate:

- delivery is established by the successful result and its event clock;
- proposal outputs remain pending until authoritative human lifecycle evidence;
- output types with a reviewed fallback adopt at delivery time;
- infrastructure and diagnostic outputs are not applicable;
- custom or unknown types remain unknown.

The current row carries the output, producing Workflow and Run identities,
safe-output type, delivery/adoption clocks and signals, registry version,
provenance, and any observed reversal or survival evidence. It does not calculate
impact, contribution, before/after windows, or Value. `operationalValueEvidence`
may reference lifecycle facts but is never their source of truth.

Hosted webhooks only request a target-repository refresh. Workers re-read exact
attributed provider objects using the target repository's current enrollment,
installation, and source epoch before changing adoption state. Created issues
and pull requests may live in a different enrolled repository from the
producing workflow; the Output Lifecycle remains owned by the producing
Repository, Workflow, and Run. Target withdrawal or authority change removes
provider-derived adoption, reversal, survival, and supporting Audit evidence
while preserving delivery and restoring registry-derived adoption. Other
provider event families remain explicitly deferred. Delivery and fail-closed
registry state remain available for every safe-output type.

The Campaigns page projects this lifecycle twice so the selected dashboard
horizon follows the authoritative event clock: delivery events use
`delivered-at`, while accepted events use `adoption-at`. Campaign inventory is
the left-hand population, so campaigns without retained outputs remain visible
and unattributed workflows are not assigned to a synthetic campaign. Pending,
rejected/lifecycle, and unknown/not-applicable counts diagnose the
delivery-horizon cohort. Delivered and accepted counts are separate evidence
populations, not a conversion rate or an Operational Value result. Partial,
unavailable, stale, or retention-bounded source metadata continues to qualify
every displayed zero.

The current dashboard publication does not include immutable GitHub repository or workflow IDs. Its compatibility adapter therefore uses namespaced deterministic source coordinates for those entities. These IDs are explicitly transitional and MUST be replaced by immutable GitHub IDs when publication supplies them.

## Maintenance inventory

The Updates page under Maintenance separates operations into **Compiler
upgrades** (the default tab) and **Workflow updates**. Both tabs retain the
Updates navigation indicator, and each has a directly addressable route:

- **Campaign packages** use Campaign records and compare `campaign-version`
  with `campaign-current-version`. Update commands use the exact retained
  `campaign-source` package coordinate rather than deriving a source from the
  campaign slug.
- **Standalone workflows** remain Workflow records with no synthetic Campaign
  membership. Source-managed rows compare retained installed/current source
  revisions and may expose an update action. Local rows without source
  provenance remain visible and non-actionable.
- **Agentic Workflow compilers** use workflow inventory and compare
  `gh-aw-version` with `gh-aw-current-version` for each repository.

Compiler upgrades opens at `#page-maintenance`; Workflow updates opens at
`#page-maintenance-campaigns` for deep-link compatibility. Repository enrollment
and compiler upgrade actions remain in Compiler upgrades, while campaign package
and standalone source-update actions remain in Workflow updates.
Compiler rows explain unavailable evidence by distinguishing missing installed
compiler metadata, missing latest stable release evidence, and conflicting or
mixed retained evidence. Upgrade actions remain hidden unless known evidence
establishes that a repository is outdated.
Switching sibling tabs, including browser back and forward, cross-fades only the
tab content. The shared navigation and tab bar stay outside the full-page
transition used when opening a different dashboard view.

The **Sync inventory** control on the Updates pages requests a server-side
refresh of repository and campaign inventory through
`POST /api/admin/collection/sync`. It sends no body, acquires no GitHub
evidence inline, and changes no enrollment, rollout, or workflow state. A `202`
response with `queued: true` confirms admission only; results appear as
collection publishes them. Outstanding requests for the same repository scope
coalesce until that task settles. A `503` response means live collection is
unavailable or admission failed, and the static demo never offers the control.
The periodic repository-list reconciliation defaults to one hour and cannot be
configured above 24 hours through `CAO_COLLECT_REPOSITORY_REFRESH_INTERVAL`.

These records do not constitute an inventory of vendored agents or project
skills. Runtime skill calls are retained as Skill records, but a call
observation does not prove
that a skill is installed, pinned, or updateable. A future agent-assets view
must publish explicit scope and provenance (for example, a `gh skill` source,
revision, or lock record) before it can report maintenance state.

## Run-owned records

Model routing uses one compact aggregate on each canonical Run, derived at
ingestion from `usage/aw_session.jsonl` with the shared Dashboard Language
queries. The five overview views read those aggregates, not per-request rows.
Run-scoped Audit facts remain for request, attribution and resolution drill-downs;
inventory and generic proxy events are discarded. Complete paired main-request
costs can be compared to a named, explicitly estimated baseline, separately from
total accounting. Missing costs remain unknown; partial runs do not
enter cost quantiles. The canonical model is version 38; IndexedDB version 51
preserves versions 44, 45, and 46 through an additive upgrade because Campaign
and Workflow source-maintenance provenance is optional enrichment. Hosted PostgreSQL
requires a fresh generated schema.

A Run owns ordered Domain, Tool, Skill, Friction, Audit, and Issue records combining observations
from agents, tools, MCP servers, gateways, firewalls, policy engines,
safe-output processing, GitHub APIs, and the workflow runtime. These records
remain independently addressable rather than being stored in one growing
array. Issues and pull requests share the Issue type and use `isPullRequest` to
distinguish them.

Run-owned records use a source sequence when one exists. Otherwise, source timestamp plus a deterministic ID tie-breaker defines order. Related calls, policy checks, responses, and results share a `correlationId` where available.

The activity collector requests the compact gh-aw `usage` artifact with audit generation enabled. The offline adapter prefers authoritative agent `events.jsonl`, MCP Gateway `gateway.jsonl` or `rpc-messages.jsonl`, and firewall `audit.jsonl` records when an older cache contains them; otherwise it derives tool records from `run_summary.json`. It also retains normalized audit aggregates and `aw_info.json` agent, model, runtime, compiler, firewall, and gateway versions. Run evidence is scanned once, checkout and prompt trees are excluded, and raw messages, prompts, arguments, response bodies, and artifact bodies are excluded from the canonical dashboard projection. No real operational records are shipped to Pages.

SQL uses the versioned `gh-aw-cao.dashboard-sql-export` interchange contract.
Database owners map their schema to the contract and export JSON for authorized
canonical ingestion, not real-data Pages publication. All profiles use the same
contract, validator, adapter, and canonical queries; the demo never opens a
database connection.

## Update and retain browser data

The browser rules below apply to the synthetic demo and adapter conformance.
Operational artifacts feed local PostgreSQL or hosted PostgreSQL, not Pages.

Observations can arrive at different times and enrich an existing entity. Explicit source precedence and observation time resolve conflicting fields; arrival order alone never decides the result.

The demo generates raw synthetic samples on demand in the browser data worker,
then uses production normalization and bounded canonical IndexedDB ingestion.
It retains the isolated `demo-data/` source namespace without publishing a
pregenerated enterprise snapshot, and reuses compatible completed browser data.
For operational artifacts and adapter conformance, normalized
run-information and record shards are JSONL streams: a metadata envelope is
followed by one canonical record envelope per line. The normalized importer processes every
run-information stream before downloading larger record streams and writes
bounded batches as bytes arrive; it never parses a normalized shard as one JSON
object. Run records include immutable agent, model, duration, firewall, MCP,
operational-grader, and audit-priority aggregates; every Domain, Tool, Audit,
and Issue includes its owning `runId`. Run queries may refresh between phases,
but that intermediate state is not complete and record-dependent queries remain
stale until record ingestion succeeds. Schema-v2 JSONL remains an adapter input,
not a Pages raw-shard fallback. `github_api_rate_limit` envelopes create Audits
only when explicit collection context identifies their owning run; browser
ingestion does not fabricate ownership. Unknown kinds and unsupported non-empty
schema versions fail explicitly.

The complete normative [cached gh-aw JSONL mapping](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-gh-aw-jsonl-mapping.md) describes source fields, canonical entities, identity, ownership, and accounting.

The canonical model is version 38. The browser database is
`gh-aw-cao-dashboard-data`, IndexedDB version 51. Its canonical stores are
`campaigns`, `repositories`, `workflows`, `runs`, `domains`, `tools`, `skills`,
`friction`, `audits`, `issues`, `outputLifecycles`, `operationalValues`, `operationalValueEvidence`, `workflowValueCollections`, `marketplacePackages`,
`experiments`, `experimentAssignments`, `graders`, `graderObservations`,
`evals`, and `evalObservations`;
all use `id` as the key.

Storage keeps facts, not recomputable display fields. Workflow campaign
metadata and the campaign slug come from an optional `campaignId` foreign
key and Campaign joins; version labels are computed in Dashboard
Language. Grader/eval source IDs come from their definitions independently of
display names, and each result
stores one timestamp. Repository coordinates, Audit target coordinates, and
Eval model metadata are reconstructed from retained components or the owning
Run. Identity, integrity keys, provenance, and independently observed historical
facts remain stored.

The `transactions` store records ingestion outcomes and is indexed by
`createdAt`; `storageShards` holds disposable storage accounting. Three separate
projection stores, also keyed by `id` and without secondary indexes, implement
[additive daily run counts](https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md#722-additive-daily-run-counts):
`dailyRunCounts` holds UTC day/Repository/Workflow counters,
`runCountContributions` holds one compact reconciliation receipt per logical
Run, and `dailyRunCountState` holds coverage, readiness, backfill checkpoints,
and retention state. This is not an additional canonical entity or a general
persisted Overview cache. Other Overview metrics remain request-scoped queries.

Upgrades from version 44 or 45 with a `runs` store create only missing stores,
preserving existing records and projection state. A newly created daily state
starts resumable, bounded backfill from retained Runs with partial coverage;
already-evicted history cannot be recovered. Other older databases rebuild from
authoritative inputs. Daily counts and receipts retain the current UTC
Monday-start week and two preceding weeks independently of detail retention;
missing or incomplete projection state is not an empty population.

For each ingestion, the worker reads the existing canonical batch, merges the incoming records, expires run-linked detail outside the browser's 7-day window (while retaining available Run summaries for 30 days and compact Output Lifecycle and Operational Value records for at least 365 days), and prunes orphaned descendants and unreferenced structural parents. Rich current Value evidence and collection-health records remain independent of Run-detail expiry. The effective retention horizon is the later of the browser clock and the newest incoming observation, so a browser with a slow clock cannot prune current producer data. The worker then reconciles each canonical collection: it deletes records absent from the retained batch and writes changed records. This makes expired records disappear while allowing fresh partial collections to retain compatible history.

Browser storage remains disposable derived state rather than a generation-atomic
authority. Writes use bounded transactions, so interruption can leave a
partially updated database; transaction identities cause the missing shards to
retry, and record-dependent subscriptions remain on their prior result until a
complete record phase succeeds. Storage capping drops complete run subtrees,
including run-owned detail whose owning run was evicted. Removing a published shard
does not itself tombstone an indefinitely retained Run; source retractions need
an explicit deletion contract or a schema rebuild.

Every merged batch must satisfy these mandatory relationships:

- Workflow → Repository
- Run → Repository and Workflow
- Domain, Tool, Audit, and Issue → Run
- Output Lifecycle → Repository and Workflow

Work items and ordinary outcomes are projected from Output Lifecycle, with Issue
and Audit records supplying optional short-lived detail. Findings remain
projected from Audit evidence. Independent logical sources, such as usage,
admissions, security, and MCP evidence, retain their published schemas in worker
memory rather than being forced into unrelated entity tables. They are
reconstructable from the static source artifact and are selected only when a
page requests them.

Source download, adaptation, normalization, IndexedDB writes, and page queries
run in a dedicated Web Worker, keeping large object graphs and conversions off
the rendering thread. Successful inputs write content-addressed ingestion
receipts with their ingestion version, payload identity, and retained or
committed record counts. Failures write a diagnostic receipt when possible.
Because canonical writes use bounded transactions, a later failure may leave
already committed records; it never writes a successful receipt, and the shard
remains retryable. The audit trail is diagnostic derived state, not an
authoritative log.

The browser path fully replaces the legacy data system. Worker errors abort the update instead of rerunning ingestion through an older path, and an unusable source raises an explicit loading error. There is no shadow, dual-read, alias, or fallback route. Views render only after the worker returns that page's query projection.

Before ingestion, the browser inspects its storage estimate and requests persistent storage when the API is available. Either request may be denied or fail without affecting correctness.

Ingestion diagnostics use stable categories such as `NORMALIZATION_FAILED`,
`TRANSACTION_ABORTED`, and `QUOTA_EXCEEDED`. A failed update never becomes
current merely because an earlier bounded transaction committed.

IndexedDB stores this canonical data as disposable derived state. Clearing browser storage triggers reconstruction from authorized published inputs; it does not delete authoritative information.

## Query the model locally

Provision PostgreSQL and ingest a verified canonical JSONL artifact using the
[local PostgreSQL procedure](dashboard-data-ingestion.md#use-local-postgresql).
Native gh cao queries lists reviewed Dashboard Language queries; gh cao query
QUERY_ID executes one through a consistent PostgreSQL canonical read session.
Database credentials remain in the native server process. Browser IndexedDB is
used only by the synthetic demo and is not a local operational backend.

PostgreSQL persists Campaign as a first-class namespace-scoped table, including
campaigns with no Workflows or Runs. Typed storage columns and relational child
values are generated from server/spec/storage.tsp; there are no IndexedDB-emulation
metadata tables or duplicate serialized row mirrors. Missing evidence remains
partial or unavailable rather than becoming an empty successful result.
