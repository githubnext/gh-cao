---
title: Central Agentic Ops Value Specification
description: Normative cross-subsystem contract for defining, collecting, retaining, enriching, and presenting workflow Value.
version: 1.0.0
status: Working Draft
editors:
  - GitHub Next
---

# Central Agentic Ops Value Specification

**Version:** 1.0.0  
**Status:** Working Draft  
**Latest Version:** https://github.com/githubnext/gh-cao/blob/main/specs/value.md

## 1. Scope and conformance

This specification defines the cross-subsystem contract for **Value** in Central
Agentic Ops. Value is the degree to which a workflow's intended repository
outcome is attained across eligible opportunities, demonstrated by accepted
evidence under a frozen measurement contract.

Value measures repository outcomes, not workflow execution, output volume,
runtime success, an operational grader result, or an agent's assessment. The
same repository outcome attained by a person or another system MUST count under
the same contract.

Sections 2 through 11 are normative. The key words "MUST", "MUST NOT",
"REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED",
"NOT RECOMMENDED", "MAY", and "OPTIONAL" are interpreted as in RFC 2119.

This specification owns the integration invariants between the detailed
contracts below:

- [`activity.md`](server-ingestion.md) owns the ordinary Activity snapshot boundary.
- [`operational-value-history.md`](operational-value-history.md) owns compact
  observation reconstruction, cadence compaction, and publication.
- [`dashboard-data.md`](dashboard-data.md) owns canonical entities, logical
  sources, retention, Dashboard Language queries, rich evidence packets, and
  collection-health records.
- [`session-archive.md`](session-archive.md) owns the independently enabled
  private unified-session archive.

Those specifications remain authoritative for their internal formats and
algorithms. This specification is authoritative when connecting their
authority, clocks, retention, collection lanes, and evidence meanings.
Contradictory requirements are specification defects and MUST NOT be resolved
by silently weakening authority, completeness, freshness, or privacy.

## 2. Value contract

Every Value measure MUST freeze, before outcome inspection:

- the exact repository and workflow identity;
- the intended repository outcome;
- the eligible-opportunity population;
- the accepted-evidence rule;
- metric identifier, version, native unit, direction, role, and formula;
- interval or snapshot grain, duration, cadence, and maturation;
- coverage and zero-versus-missing behavior; and
- evaluator and evidence provenance.

Exactly one metric is primary. Additional metrics are diagnostics and MUST NOT
be averaged into an invented composite. Native values MUST NOT be normalized,
clamped, or converted to a dimensionless score merely for presentation.

Value MUST count the repository outcome regardless of actor. Workflow-produced
issues, pull requests, reports, traces, recommendations, and runs are mechanism
or lineage evidence; their creation alone is not accepted Value. A linked
contribution MUST follow explicit output-to-implementation lineage and evaluate
the repository-native condition at the accepted revision after any frozen
maturation period.

Missing, partial, interim, stale, unavailable, zero, pending, rejected, and
unknown are distinct states. A newer unavailable assessment MUST remain visible
and MUST NOT reveal an older numeric assessment as current.

### 2.1 Value interfaces: inputs, transfer, and outputs

The interfaces below connect the frozen measurement to the three canonical
populations in Section 3. They are separate exchanges, not one interchangeable
Value payload. Field-level validation and scheduling are owned by the linked
contracts; this section defines which boundary supplies each input and what
the next boundary receives.

| Boundary | Required inputs | Transfer | Output and owner |
| --- | --- | --- | --- |
| Measurement design | Workflow Markdown at its adoption revision, target repository, eligible opportunities, accepted-evidence rule, native metric formula and unit, direction, evidence window, cadence, maturation and missing-data rule | Reviewed `definition` (`schemaVersion: 3`) in an importable value module; `definition.acquisition.requirements` declares recurring evidence families when needed | Frozen metric identities and evidence contract. Neither this file nor its presence registers a collector. |
| Compact evaluation | Requested `{windowStart, windowEnd, observedAt}` windows, supported repository, frozen `definition`, and an authoritative canonical database or preserved immutable evidence | `collectBatch(requests, context)` returns one `{evidence, provenance, commit?}` per request in the same order; `scoreMetric(metricId, evidence)` returns a finite native-unit number or `null` | Package adapter emits a definition and metric assessments as JSONL on stdout. The Activity reconstruction orchestrator validates them and publishes schema-v2 `operational_value` envelopes into `operationalValues`. See [history §4](operational-value-history.md#4-campaign-adapter-exchange). |
| Recurring rich acquisition | Exact enabled repository/workflow registration in reviewed control policy, frozen `definition` and acquisition manifest, observation time, canonical query access, previous accepted packet(s) if any, and a bounded private proof workspace; remote GitHub reads also require a reviewed request ceiling and a quota grant | `collectValueEvidence({repository, workflow, observedAt, database, previous, workspace, archive?})` returns one original schema-v2 `operational_value_evidence` envelope; `collectValueEvidenceBatch` instead receives all previous packets and returns one atomic bounded array. A `null` batch means no update is due. | After full validation, a newer packet atomically replaces the exact identity in `operationalValueEvidence`; hosted private proof commits with it. A failure retains the previous packet and clocks. See [dashboard data §31.2](dashboard-data.md#312-native-operational-value-report-evidence). |
| One-time rich publication | One previously collected original schema-v2 `operational_value_evidence` envelope, already observed repository/workflow parents, and administrator authorization | `POST /api/v1/value` on the hosted Go origin with JSON or NDJSON (at most 8 MiB), or reviewed Activity input for static publication | `{id, revision, updated, observedAt}` on hosted success; exact retries return `updated: false`. Publication never acquires evidence, registers execution or enrolls a target. See [server TypeSpec](../server/spec/value.tsp). |
| Collection health | Effective reviewed registration and scope, latest decision time, actual attempt (if known), and policy digest | Schema-v2 `workflow_value_collection` JSONL envelope through Activity and canonical ingestion | One current `workflowValueCollections` record per repository/workflow. Decision and attempt times stay separate from accepted capture and evidence cutoff. See [dashboard data §31.3](dashboard-data.md#313-workflow-value-collection-health). |
| Presentation | Scoped canonical `operationalValues`, `operationalValueEvidence`, and `workflowValueCollections` sources | Dashboard Language queries through the data Web Worker (static) or Go query engine (local/hosted); active views subscribe to query revisions | Native-unit result, coverage and maturity, evidence drilldown, and separately labelled collection health. UI code does not fetch or score repository evidence. |

The data inputs are **repository facts**, not a workflow's self-reported result.
The `definition` fixes which facts are needed and how to score them; the
acquisition manifest names their source, native quota pool, versioned primitive,
exact population scope and cache lifetime. Only reviewed policy grants an exact
collector invocation; recurring remote reads require admitted transport.
Canonical query access is read-only. Private proof and credentials MUST NOT be
included in public envelopes or sent to dashboard components.

### 2.2 Delivery, adoption, survival, and attributed contribution

Delivery and adoption are universal operational lifecycle facts retained for
every successful safe output, including workflows with no Value definition.
The canonical `outputLifecycles` population owns those current facts;
Operational Value consumes but MUST NOT recreate or replace them. Value-specific
evidence packets remain separate and add frozen measurement, contribution, and
window semantics only after lifecycle identity is established.

Value SHALL distinguish three stages:

1. **Delivery** means a safe-output handler created or applied its declared
   effect. It happens once, at the end of the workflow run: gh-aw applies safe
   outputs only in the `safe_outputs` job, after the agent job and successful
   threat detection, and only the reporting `conclusion` job follows. Its clock
   is the successful `safe_output.result` event from that job, not the later
   run `completed_at`. A later `conclusion` failure does not retract it. A
   `noop` result, a failed or skipped handler, a recorded request, staged
   preview, deferred output, or delegated placeholder is not delivery.
2. **Adoption** means an actor accepted the delivered item. It MAY happen at
   any time after delivery and is never inferred from delivery time unless the
   registry declares a fallback. The accepting actor MAY be a human, bot, agent,
   GitHub Action, or other automation; the actor class is recorded as an
   unpooled tier (`accepted-human`, `accepted-automation`,
   `accepted-delivery-fallback`) rather than merged into one count. The
   versioned registry below defines what acceptance means for each safe-output
   type. When GitHub exposes no authoritative acceptance channel for a type,
   successful delivery is the frozen fallback adoption event.
3. **Attributed contribution** means the frozen operational-value function was
   evaluated around the adoption event and the adopted effect survived the
   complete post-adoption measurement window.

The implementation registry is
`server/internal/mining/safe_output_adoption.go`, versioned as
`gh-aw-v1.2.3-adoption-v1`. It covers all 51 tools shipped in gh-aw v1.2.3 plus
the dynamic `dispatch_workflow`, `dispatch_repository`, `call_workflow`, and
processor-owned `comment_memory` types. Unknown, custom, action-mounted, or
connector-owned types MUST fail closed until a reviewed provider rule is added.

The registry groups the complete tool inventory as follows:

| Effect class | Safe-output types | Adoption rule |
| --- | --- | --- |
| Proposal | `create_issue`, `create_pull_request`, `create_discussion`, `create_security_advisory`, `create_code_scanning_alert` | Wait for an authoritative acceptance marker from a human or automation. Do not fall back merely because the proposal exists. |
| Publication | `add_comment`, `add_security_advisory_comment`, `create_check_run`, `create_project`, `create_project_status_update`, `create_pull_request_review_comment`, `reply_to_pull_request_review_comment`, `submit_pull_request_review`, `update_release`, `upload_artifact`, `upload_asset` | Use a verified human marker when available; otherwise adoption falls back to successful delivery. |
| Mutation | `add_labels`, `add_reviewer`, `assign_milestone`, `assign_to_user`, `autofix_code_scanning_alert`, `close_discussion`, `close_issue`, `close_pull_request`, `dismiss_pull_request_review`, `hide_comment`, `link_sub_issue`, `mark_pull_request_as_ready_for_review`, `merge_pull_request`, `push_to_pull_request_branch`, `remove_labels`, `replace_label`, `resolve_pull_request_review_thread`, `set_issue_field`, `set_issue_type`, `unassign_from_user`, `update_discussion`, `update_issue`, `update_project`, `update_pull_request` | Approved issue suggestions or parent-resource decisions take precedence; without one, successful application is fallback adoption. |
| Delegation | `approve_workflow_run`, `assign_to_agent`, `call_workflow`, `create_agent_session`, `dispatch_repository`, `dispatch_workflow` | Delivery is fallback adoption, but downstream failure, cancellation, timeout, an unmerged produced pull request, or missing lineage fails the survival gate. |
| Infrastructure or diagnostics | `comment_memory`, `ledger_append`, `ledger_request_compaction`, `push_repo_memory`, `report_incomplete`, `report_missing_data`, `report_missing_tool`, `upload_code_coverage` | Ineligible for attributed Value because they establish no independently observable repository outcome. `noop` creates nothing and is not a delivery. |

The authoritative acceptance markers are:

| Delivered output | Accepted | Rejected or reversed | Event clock |
| --- | --- | --- | --- |
| Created issue | Closure as completed by a human (`accepted-human`) or bot/App (`accepted-automation`), or closure by an explicitly linked merged pull request | Human closure as not planned or duplicate; deletion; later reopening. Bot closure other than completed is workflow lifecycle, not rejection. | `ClosedEvent.createdAt` or authoritative `closed_at`, never webhook receipt |
| Created pull request | Merge by a human (`accepted-human`, including human-enabled auto-merge or approval followed by merge) or by a bot/App such as a merge queue (`accepted-automation`) | Closed without merge; reverted accepted change; forced head rewrite that removes the delivered change. Bot closure without merge is workflow lifecycle. | `merged_at` or the authoritative decision event |
| Created discussion | Human-selected answer or human resolution | Duplicate/outdated resolution, deletion, removed answer | `answer_chosen_at`, `closed_at`, or the authoritative event |
| Draft security advisory | Human publication | Closure or later withdrawal | `published_at`, `closed_at`, or `withdrawn_at` |
| Code-scanning alert | Fix tied to an accepted commit or pull request | Human dismissal; later reopening | `fixed_at`, `dismissed_at`, or reopening event |
| Suggested issue mutation | Human approval of the exact pending suggestion | Human dismissal or invalidation | Suggestion `updated_at` and `resolved_by` |
| Pull-request child output | Applied suggestion, human-resolved review thread, or adoption of the parent pull request | Thread unresolved, review dismissed, parent closed unmerged, or delivered commit removed | Exact review/thread/commit event, then parent merge time |
| Comment or review publication | Human pin, reply, reaction, applied suggestion, or resolved thread when that marker is part of the frozen rule | Deletion, minimization, dismissal, unresolved thread, or parent rejection | Exact event time; bounded polling is explicit when GitHub exposes no webhook timestamp |

An actor SHALL count as human only when the observed identity is a GitHub
`User`, is not any recorded safe-output publisher identity, and has the
authorization required for that decision. A PAT or machine user MUST NOT count
as human merely because GitHub reports `type: User`. Acceptance by a `Bot`
identity is adoption with `explicit_automation` evidence and the
`accepted-automation` tier; it is never reported as human acceptance. The
retained provider evidence records only the actor type, so automation
acceptance cannot yet exclude a bot that is also the publisher identity.
Attributed contribution windows currently credit only `accepted-human`
adoptions; automation adoptions remain visible but uncredited until a reviewed
rule admits them.

Every adopted effect SHALL pass a survival gate over the half-open post-event
window `(acceptedAt, windowEnd]`. A human reversal, unknown-actor reversal,
resource deletion, content removal, reopened decision, parent rejection,
downstream failure, or loss of complete observation coverage prevents positive
attributed Value. Workflow lifecycle cleanup and configured expiry are not human
rejection, but they end survival; they support Value only when they occur after
`windowEnd`. A later reversal after the window remains visible as
`post_window_reversal` and MUST NOT rewrite the finalized historical result.

For an interval metric with duration `D`, maturation `M`, and adoption time `T`,
the contribution diagnostic evaluates the frozen rule over `[T-D,T)` and
`[T+M,T+M+D)`. Snapshot metrics instead compare the immutable state immediately
before the accepted revision with that revision after maturation. Webhooks only
invalidate and schedule collection; the collector MUST re-read authoritative
state and use the decision timestamp, not delivery receipt time. Overlapping
adoptions MUST be grouped or marked shared/ambiguous rather than receiving
exclusive duplicate credit.

Attributed contribution remains a diagnostic alongside the actor-independent
primary repository measure. Event alignment supports an operational attribution
claim, not exclusive causation. Zero and negative measured effects SHALL be
retained.

The compact adapter exchange is one UTF-8 JSON request on stdin and JSONL
records on stdout. For example, an orchestrator requests one observation:

```json
{"schemaVersion":1,"timestamp":"2026-09-24T10:00:00.000Z","repositories":["githubnext/gh-cao"]}
```

The adapter first declares the workflow's namespaced metric IDs, then emits
one assessment per supported repository and metric:

```jsonl
{"kind":"operational_value_definition","workflowSlug":"example-worker","adoptedAt":"2026-09-15T10:00:00.000Z","evaluationMode":"baseline-comparable","cadenceDays":1,"repositories":["githubnext/gh-cao"],"valueIds":["example-worker.backlog"]}
{"timestamp":"2026-09-24T10:00:00.000Z","repository":"githubnext/gh-cao","valueId":"example-worker.backlog","value":3,"metricRole":"primary","metricName":"Open backlog","metricUnit":"items","metricDirection":"decrease","maturityStatus":"matured","windowStart":"2026-09-23T10:00:00.000Z","windowEnd":"2026-09-24T10:00:00.000Z","measurementKind":"snapshot","coverageStatus":"complete","eligibleCount":3,"evidenceDigest":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
```

`value: 0` is an observed zero, not a missing value. If evidence cannot be
scored, a period-bearing assessment instead has `value: null`,
`maturityStatus: "unavailable"`, an explicit `coverageStatus`, and a non-empty
`missingReason`; it MUST NOT be silently omitted or replaced with the last
numeric result. The adapter MUST preserve the requested observation timestamp,
period cutoffs and evidence identity. Activity wraps each validated assessment
as `{"schema_version":2,"kind":"operational_value","operational_value":{...}}`
with snake-case transport fields; ingestion normalizes it to the canonical
source. The definition record is adapter metadata, not a scored observation.

Rich evidence is **not** an extension of the compact adapter row. Its transfer
envelope is
`{"schema_version":2,"kind":"operational_value_evidence","operational_value_evidence":{...}}`;
the inner packet requires `schemaVersion: 1`, stable `id`, `repository`,
`workflow`, `sourcePath`, `observedAt`, `windowStart`, `windowEnd`,
`contractDigest`, and bounded `facts` including exactly one contract header
and coverage. Identity, fact types, accepted lineage and bounds are validated
by the [canonical packet contract](dashboard-data.md#312-native-operational-value-report-evidence).
A batch MUST validate as a whole before publication. A packet's observation
time is its original capture, not its upload or collection decision time.

Invalid input, incomplete acquisition, a changed frozen contract, an exhausted
grant, or a stale/conflicting packet MUST fail or defer explicitly without
advancing accepted evidence or its timestamps. Missing evidence MAY produce an
explicit unavailable compact assessment only under its frozen missing-data
rule; collector failures MUST NOT masquerade as unavailable outcome evidence.
Neither health nor rich lineage may be substituted for an independent compact
primary measurement.

## 3. Canonical Value populations

The canonical model contains three separate Value populations:

1. `operationalValues`: compact repository-scoped native metric assessments at
   the frozen cadence.
2. `operationalValueEvidence`: one bounded current rich packet per exact target
   repository, workflow filename stem, contribution metric identifier, and
   metric version.
3. `workflowValueCollections`: the latest reviewed registration and collection
   decision, with independently reconciled actual-attempt facts.

Run-scoped gh-aw operational-grader metrics are a fourth, distinct population.
They MUST NOT be relabeled or aggregated as repository-scoped Value.

Rich evidence packets MAY contain the frozen contract, intent sources, outputs,
accepted implementations, lineage, independent snapshots, snapshot items,
quality checks, coverage, and limitations. A packet replacement MUST be atomic.
Facts from different packet revisions MUST NOT be merged. Imports and
publication MUST NOT enroll a repository, register a collector, execute code,
or grant rollout authority.

Collection health MUST NOT promote evidence completeness or freshness. A
registration decision, deferral, failure, or webhook hint is not a measurement.

## 4. Clocks, retention, and storage tiers

Implementations MUST preserve these clocks independently:

- policy/collection decision observation;
- actual collector attempt;
- accepted packet capture;
- evidence window end or snapshot cutoff;
- opportunity creation;
- implementation acceptance and maturation; and
- private archive generation and observation.

No clock MAY be substituted for another. Replaying retained evidence MUST NOT
advance its capture or cutoff.

Default canonical retention is:

- run-linked detail: seven days;
- Run summaries: 30 days;
- compact `operationalValues`: at least 365 days, independently of Run and
  run-detail retention; and
- rich evidence and collection health: their bounded current canonical records,
  independently of Run-detail eviction.

Explicitly longer historical PostgreSQL namespaces MUST preserve the corresponding
longer compact Value history. Shortening Run or detail retention MUST NOT
shorten compact Value retention. The seven-day `statistical-runs` frame is an
independent frozen statistical sample; it does not replace exact sources,
extend historical evidence, or change Value retention.

The private Parquet session archive has independent retention, authority, and
recovery. It is not a warm or cold tier for canonical Value, Run, or dashboard
storage.

## 5. Collection and publication lanes

Value has separate lanes with different authority:

### 5.1 Explicit evaluation and publication

An operator MAY evaluate a verified frozen function and publish its original
schema-v2 evidence. Hosted publication requires the authenticated Value API;
static publication uses the reviewed Activity input boundary. Publication does
not register or schedule a collector.

### 5.1.1 Importing native `gh aw value` reports

An operator MAY convert one native `gh aw value` schema-1 report with
`gh cao value import OWNER/REPO WORKFLOW --report FILE --reviewed-measure`.
The offline conversion writes one schema-v2 `operational_value_evidence`
envelope for §5.1 publication; it never measures, acquires, approves a measure
or registers a collector.

- `--reviewed-measure` is the caller's attestation that a human reviewed the
  exact frozen measure. Generated measure proposals are not approved.
- A report whose `measurement_status` is not `configured` produces no evidence.
  The workflow outcome stays unavailable rather than zero, while CAO's own
  output lifecycles continue to show delivery and adoption.
- The measure maps to the contract: `metric-version` is the measure digest and
  `higher_is_better` / `lower_is_better` map to `increase` / `decrease`.
- Each delivered lifecycle record inside the window becomes an output fact.
  Its `status` keeps the adoption tier unpooled: `accepted-human`,
  `accepted-automation`, `accepted-delivery-fallback`, `rejected`, `pending`
  or `unknown`. Safe-output-manifest delivery is receipt-verified; other
  delivery is corroborated.
- Weekly readings inside the window become snapshot facts at immutable commits.
  A pre-window baseline is omitted and labelled.
- Only `attributed` pull request windows become implementation facts. The
  direction-adjusted credit `d(a-b)` is stored as the native signed change, and
  an output-implementation edge is added when the window names a delivered
  output. Unavailable windows become labelled limitations and are never zero.
- One coverage fact spans the report window; a retained-subset lifecycle is
  `partial`. Native report limitations become limitation facts.

Campaign Value composes these packets exactly like other rich evidence: each
declared worker counts once, orchestrators are excluded, and a worker without
current evidence stays in missing evidence (§10; dashboard data §31.1). Imported
packets do not produce compact `operational_value` rows, so they do not yet
contribute to repository-deduplicated campaign movement counts. Grouped
attribution remains outside the native report and is not imported.

### 5.2 Compact current and historical observations

Current compact collection evaluates the latest frozen cadence observation.
Historical reconstruction is an explicit bounded action governed by
`operational-value-history.md`; it is never triggered by dashboard navigation.
Expired source evidence remains missing unless a contemporaneous accepted
snapshot or immutable reconstruction is available.

### 5.3 Recurring remote collection

Recurring remote collection requires an exact reviewed repository/workflow
registration and a confined collector deployed with the same reviewed policy.
It runs only inside effective Activity scope and the frozen cadence. Function or
collector presence alone grants no execution authority.

A recurring collector SHOULD freeze a bounded acquisition manifest with one or
more requirements. Each requirement identifies its source, quota pool,
versioned primitive, exact population scope, and permitted cache lifetime.
Registration MUST copy that normalized manifest into reviewed policy, and
execution MUST fail closed when the deployed collector's manifest differs.
The manifest describes required evidence; it does not grant credentials,
repository reach, request capacity, archive access, mutation, or publication
authority.

Hosted collection MUST compile all enabled manifests for one repository under
the repository lease before invoking their collectors. Identical requirements
MAY be unioned for planning. When at least two workflows declare the same
invocation-cacheable GitHub requirement, the repository-confined quota bridge
MAY return one byte-identical successful REST, Search, artifact, or GraphQL
response to later collectors in that repository collection. Each collector
MUST retain its own request ceiling, timeout, proof workspace, starting-evidence
check, output validation, publication CAS, and failure state.
Every reusable request MUST identify the exact reviewed requirement that
produced it. The bridge MUST partition responses by that requirement identity
and native quota pool. Missing, unknown, or pool-incompatible identities MUST
remain metered and isolated rather than borrowing another requirement's cache.

The hosted collector MUST keep accepted reusable proof in private PostgreSQL
storage rather than relying on one worker's filesystem. Proof is partitioned by
the exact repository/workflow deployment, bounded by file count and bytes,
restored only into a private invocation workspace, and atomically replaced only
in the transaction that accepts a valid evidence packet. A failed acquisition,
proof write, or publication MUST retain both the previous accepted packet and
the previous database proof. Repository withdrawal MUST erase both the
canonical evidence and its private proof. Proof bytes are neither a Dashboard
Language source nor accepted outcome evidence.

Every hosted attempt MUST also append a credential-free daily cost aggregate in
PostgreSQL. The aggregate separates Core, Search, and GraphQL request counts,
GraphQL points, exact-response cache hits, quota preflights, wall time, output
bytes, transport bytes, success/failure counts, and a bounded failure class.
These private aggregates MAY be exposed to authorized operators for capacity
calibration; they MUST NOT expose credentials, request bodies, response bodies,
proof content, or arbitrary stderr.

The native hosted acquisition profile MAY separately select Value execution
with `CollectorConfig.NativeValues`. That lane MUST resolve the reviewed
catalog and policy and execute supported acquisition and local computation in
Go; it MUST reject unsupported collector registrations rather than invoke a
Node program. Git subprocesses MAY be used only for reviewed Git transport
requirements. An unselected Value execution lane MUST NOT inspect its catalog
or policy assets.

The Go operational-value package does not launch campaign
`operational-value.mjs` programs or reconstruct history by replaying them.
Node.js is not a runtime requirement of native hosted Value evaluation.
Independent JavaScript equivalence tests and Node-based build tooling still
require Node.js, as does the separate Activity CLI campaign-adapter path.
Retained observations and accepted-evidence publication keep their existing
contracts; removing adapter execution does not discard that history.

The Go hosted local evaluator supports the reviewed Optimization canonical-query
measurement and consumes Dependabot lifecycle evidence only after the separately
registered, quota-admitted Go remote collector publishes three complete
cutoff-aligned metric packets atomically. The Dependabot collector is restricted
to `github/gh-aw`, at most 100 alert pages and ten pull-request search pages,
with a reviewed ceiling of 111 requests per attempt, including one optional
Search-quota preflight. It MUST reject incomplete
pagination, inaccessible evidence and malformed lifecycles, preserving all
previously accepted packets and proof. A selected Dependabot measurement
without three complete packets for its cutoff MUST publish explicit
missing/unavailable measurements, not omit them or infer zero.

Selected native remote invocations MUST restore the starting packet and proof
from one PostgreSQL snapshot pinned to their original installation and enrollment
epoch. Private per-invocation scratch and local transport sockets are disposable
implementation details, never recovery or coordination authorities. Publication
MUST check that same epoch and starting packet under the canonical writer
transaction before replacing packet and proof together. An identical committed
packet/proof retry MAY succeed idempotently; it MUST NOT replace different proof.
Withdrawal MUST erase private proof and publication ownership with the canonical
graph, and reenrollment MUST NOT let an old invocation read or publish against
the new owner's proof. Concurrent invalidations MUST remain pending when an
invocation acknowledges only its original dirty generation.

### 5.4 Local-only collection

A separately admitted local-only lane MAY query an already published canonical
snapshot through the production Dashboard Language boundary. It MUST NOT use
target credentials, perform remote acquisition, backfill history
automatically, or delay ordinary evidence ingestion.

### 5.5 Hosted webhook-hinted collection

Only the explicitly selected hosted GitHub App profile MAY turn verified,
deduplicated issue, pull-request, completed-run, and default-branch push
deliveries into durable Value refresh hints. Section 7 defines the additional
requirements.

No lane MAY introduce a per-workflow schedule, model reassessment, navigation
side effect, or implicit registration.

## 6. Admission, budgets, and failure safety

A remote collector MUST declare a reviewed integer `api-requests` ceiling from
1 through 1,000. Admission MUST preserve the selected credential's protected
core reserve.

A reviewed `gh aw value` outcome measure is registered as
`.github/value-measures/<workflow>.json` with a reviewed `start` date and MUST
NOT declare `api-requests`. Its acquisition MUST be exactly the immutable Git
first-parent-history, commit-inventory and blob-measurement reads. Each
collection MUST measure a bounded batch of weekly noon-UTC readings, reuse
readings already published under the same evidence id, keep unproducible
readings unavailable, and fail closed when the declaration digest changes.

The admitted collector MUST receive a bounded secret-free durable grant.
One unit MUST be durably consumed before every uncached REST, Search, artifact,
or GraphQL request. Cached reads consume no new unit. A failed request MAY
remain counted, but no request may execute before its count is persisted.
Git transport remains under separate bounded immutable-object controls.

Shared response reuse MUST remain bounded to one repository, installation, API
origin, policy snapshot, and collection invocation. The bridge MUST validate
the later collector's endpoint or GraphQL scope before reading the cache. It
MUST NOT cache transport failures, responses without authoritative quota
metadata, GraphQL results with errors or unverified point cost, or HTTP server
errors. Cache saturation MUST reduce reuse rather than fail collection or
silently widen memory.

Hosted fleet scheduling MUST preserve installation boundaries in addition to
repository leases. Due repositories SHOULD be interleaved across installations,
and one worker process MUST NOT run more than one remote Value acquisition at a
time for the same installation. Global worker parallelism remains bounded, and
the shared quota services remain authoritative even when multiple worker
processes or replicas are present.

Hosted collectors MUST keep installation credentials outside the collector
process and forward requests only through the repository-confined shared quota
bridge. Core, Search, and GraphQL resources MUST retain their native quota
semantics; GraphQL points MUST NOT be treated as request count.

Missing enforcement, insufficient or unknown capacity, exhausted grants,
changed policy or enrollment, superseded starting evidence, timeout, invalid
output, incomplete evidence, or publication conflict MUST fail or defer closed.
They MUST retain the previous accepted packet, proof, immutable facts, capture,
and cutoff. They MUST NOT publish partial evidence, fabricate zero, or make
retained evidence appear fresh.

Optional Value work MUST NOT delay or invalidate ordinary evidence ingestion.
A separate process or worker is not separate quota.

## 7. Webhook semantics

A webhook is a prompt to inspect evidence. It is not accepted evidence,
registration, cadence satisfaction, freshness, or proof that the intended
outcome occurred.

Hosted refresh hints MUST:

- be accepted only for verified event types and enrolled repositories;
- remain separate from Run and inventory collection;
- preserve a newer generation arriving during acquisition;
- be repaired by an independent daily sweep;
- use bounded worker concurrency and a distributed single-owner repository
  lease;
- recheck enrollment, registration, policy, cadence, starting evidence, and
  canonical revision before publication; and
- erase private proof and pending hint state on withdrawal.

Explicit snapshot ingestion has no inbound webhook receiver. Missed, delayed,
duplicated, or reordered deliveries MUST NOT create false freshness or prevent
the daily repair path from revisiting a due registration.

## 8. Private archive linkage

The independently default-off session archive MAY provide approved retained
session context for exact producer references. It MUST NOT become the outcome
database, canonical Value history, Git baseline, accepted-output receipt,
quality proof, or freshness authority.

A registered collector MAY receive a bounded capability equivalent to:

```js
request.archive.link([{ outputId, runId, attempt }])
```

Each producer MUST name an exact output identifier and Run identifier. A known
attempt MUST be an exact positive integer; a missing or unknown attempt remains
unknown and MUST NOT be queried or inferred. The capability MUST be fixed to the
registration's exact repository, MUST NOT enumerate repositories, and MUST NOT
accept arbitrary SQL, KQL, paths, or caller-selected historical generations.
It returns linkage availability and bounded metadata only; raw session payloads
MUST NOT enter public shards or canonical Value packets.

Archive linkage requires separate operator approval, exact repository
allowlisting, archive availability, and the archive service's own full-trace
read authorization. `disabled`, `unavailable`, `no-exact-producer`, `partial`,
and `available` describe linkage availability, not outcome acceptance or
historical completeness. Failure or denial MUST remain explicit and MUST NOT
trigger a GitHub recollection fallback.

## 9. Diagnostics and private cost evidence

Collector failures MUST expose a bounded non-sensitive category without
exposing credentials, raw stderr, evidence payloads, private URLs, or archive
content.

The cross-runtime worker marker is one UTF-8 stderr line:

```text
CAO_WORKFLOW_VALUE_FAILURE {JSON}
```

The JSON object MUST contain `reasonCode` equal to one of:

- `api-budget`: the admitted request grant was exhausted;
- `budget-unavailable`: required grant state could not be verified;
- `timeout`: the collector command exceeded its time budget; or
- `collector-failed`: another bounded collector failure occurred.

An optional worker `detail` MUST be static, non-sensitive, and no longer than
160 characters. A host MAY ignore it and generate fixed host-owned text.
Malformed markers, unknown reason codes, and arbitrary stderr MUST map to
`collector-failed`; they MUST NOT be forwarded to users.

The host MAY additionally classify `output-budget` when its own stdout or
stderr bound is exceeded. Host-owned timeout and output-budget evidence takes
precedence over a child marker.

Private per-pair cost history MAY retain the allowlisted failure category,
actual metered API requests, capacity checks, observed GraphQL points and
unknown-point counts, wall time, and received/output bytes. It MUST distinguish
unknown from zero and MUST NOT call wall time CPU or billing cost. Unknown
failure categories MUST be rejected or normalized to `collector-failed`.

Diagnostics do not alter accepted evidence. Decision, attempt, capture, and
cutoff clocks remain independent.

## 10. Query and presentation

All Value selection, filtering, grouping, comparison, aggregation, movement,
and presentation state MUST be expressed in Dashboard Language and executed
through the production browser worker or server query engine. UI components and
effects MUST NOT acquire evidence or derive business state.

The latest period and assessment MUST be selected before considering numeric
value or coverage. Recent movement requires complete mature evidence for the
latest period and its immediately preceding equal-duration compatible period.
Interval periods must abut; snapshot comparisons use declared cutoffs.
Changing the display horizon MUST NOT change the frozen evaluator.

Value presentation MUST:

- preserve native units and direction;
- distinguish outcome state from linked contribution diagnostics;
- expose coverage, maturity, population, evidence, and evaluator identity;
- keep collection health separate from result cards;
- describe temporal movement as observed association, not causation; and
- retain unavailable or stale latest evidence rather than presenting an older
  all-clear.

## 11. Required conformance coverage

Implementations MUST retain automated coverage for:

- 365-day compact Value retention independent of seven-day detail and 30-day
  Run retention;
- atomic rich-packet replacement and stale/conflicting capture rejection;
- independent decision, attempt, capture, and cutoff clocks;
- exact-pair registration, explicit disable, and effective-scope enforcement;
- full remote grant admission above the protected reserve and durable
  per-request consumption;
- prior-evidence retention after capacity failure, exhaustion, timeout, output
  overflow, invalid evidence, superseded input, or publication conflict;
- webhook deduplication, generation preservation, cadence gating, and daily
  repair;
- archive-link authority, response bounds, unavailable states, and raw-content
  isolation;
- allowlisted worker diagnostics and raw-stderr isolation; and
- equivalent declarative Value results across supported canonical query
  backends.

## 12. References

- [Operational-Value History Reconstruction Specification](operational-value-history.md)
- [Dashboard Data Architecture Specification](dashboard-data.md)
- [CAO Activity Specification](server-ingestion.md)
- [Private Unified-Session Archive](session-archive.md)
- [Dashboard Product Specification](dashboard.md)
