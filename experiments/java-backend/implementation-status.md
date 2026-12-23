# Implementation status

Source SHA: `0d200d0e3be63ad2cb7fed0bcd5e84b8b1390634` (previous slices authored at `7cb5134d…` / `93614994…` / `2fbe39c5…` / `a19872d3…`)
Governing contracts: `specs/control-architecture.md` (working draft v1.0.0) for the policy kernel and orchestrator precompute;
`specs/server-operational-storage.md` (PostgreSQL operational adapter, `AuditLog`) for the storage slice.
`.github/workflows/shared/*`, `server/internal/operational/**` and `server/postgres/operational-grants.sql` are comparison evidence only.

## Implemented and verified (`mvn verify`: 81 tests, 0 failures, 0 skipped; baseline at this SHA was 73)

| Spec reference | Behavior |
| --- | --- |
| CAO-CFG-002/003/004, T-CFG-001/002 | Strict parse: UTF-8, object root, `version` 1, duplicate keys, unknown properties, expressions rejected; Appendix A.1 accepted |
| T-CFG-004, A.2 | Execution fields (`engine`, `permissions`, `safe-outputs`, ...) rejected |
| CAO-CFG-007, T-CFG-005 | `debug` rejected in defaults, campaign, target and worker `max-mode` |
| §5.3 | Wildcard-free owner/repository scope; bounds 1..1000 / 1..100; slug identifiers; unique workflow per campaign |
| §5.4, T-RES-002/003 | Precedence defaults < campaign < exact target < worker ceiling; dispatch narrowing only; widening throws |
| T-ARC-001, T-ARC-003 | Out-of-scope target rejected; deprecated budget validated and ignored |
| §6.4, T-RES-004/005 | `WorkerRevalidator`: current policy intersected with the parent `DispatchEnvelope`; narrowing/revocation honored, broadening never widens; identity/target mismatch fatal |
| §6.3, T-RES-006/007 (worker only) | `EffectiveRecord`: worker/denial record with status, reason, identity, mode, repo, workflow SHA, policy digest, schema version, time, envelope |
| CAO-EXE-004, §6.3, T-EXE-002..005 (evidence-model level) | `ManualDebugAdmission`: single-run debug worker admitted only for `workflow_dispatch`, human non-bot actor equal to triggering actor, write/maintain/admin permission, matching target/output repos, `debug` event mode, no dispatcher correlation inputs; policy resolution (identity, enablement, scope, limits) still applies; record carries `launch_kind: manual-debug`, `debug_actor`, `safe_outputs_staged: true`, empty correlation fields, no envelope, empty candidate/worker lists. Missing evidence fails closed. Expected denials return a plain denial record |
| §7, Appendix B | `campaign-undeclared`, `campaign-disabled`, `worker-disabled` denials; unknown worker fatal; policy SHA-256 digest recorded |
| CAO-EXE-001, §5.3 `inventory`, §6.2 steps 4-7, §6.3 orchestrator record, T-RES-006/007 (orchestrator) | `OrchestratorPlanner` (control-plane subset; no discovery or dispatch): policy is resolved first, and `OrchestratorEvidence` (repositories, workflows, review destination) is consulted only for an authorized resolution, so a denial (`campaign-undeclared`/`campaign-disabled`) discovers nothing and yields an empty-candidate record. `PolicyParser` now accepts `control-plane.inventory` (max-scan 1..100000, cell-count 1..1000, cell-index < cell-count, batch-size 1..100000, batch-index ≥ 0, unknown keys rejected; defaults 1000/1/0/100000/0). Authorized plan: id-sorted de-duplicated inventory, `sha256:` inventory version over the canonical JS `JSON.stringify` lines, cell = `id % cell-count == cell-index`, batch slice with `batch-index` bounds check, `batch_id`, per-candidate `safe_output_mode` (exact-target then request narrowing), worker workflow eligibility with the reference skip reasons, and `effective_max_repos = min(policy cap, ceil(rollout), ⌊dispatch_max / min(eligible, dispatch_max)⌋)`. Fail closed: unavailable/errored inventory, source not matching scope, inventory outside owners/repositories (rejected, not filtered), scan ceiling exceeded, bad batch, non-private non-central review destination, foreign destination owner, widening requests; adapter exception text is never copied. A `control.mjs` run against a mock `gh` generated `orchestrator-vectors.json` (3 scenarios: rollout/dispatch caps, cell + second batch, review narrowing); the Java record fields (including digest bytes for emoji, U+2028, escapes, nulls) are asserted equal. |
| `server/spec/generated/openapi.json` `/api/health`, `/api/readiness` | JDK `HttpServer` on numeric loopback (non-loopback needs `CAO_ALLOW_NON_LOOPBACK=true`); HealthResponse/ReadinessResponse/OperationalState/DataState shapes; 503 when operational store or canonical data is missing (always today: `ServiceState.unconfigured()`); all capabilities `unsupported`; 404/405 otherwise; `Cache-Control: no-store`; 503 once shutdown begins; env config validation |
| `specs/server-operational-storage.md` — PostgreSQL operational adapter, `AuditLog` | `PostgresOperationalStore` implements the audit service over real PostgreSQL (tested against a disposable loopback PostgreSQL 18 started by the tests, never skipped): append serializes on the locked `cao_operational_namespaces` row, gap-free per-namespace sequence, database `clock_timestamp()` truncated to ms, `hash = SHA-256(prev_hash ‖ record)` over the stored canonical record; `list` (filter by event/actor/after-sequence, limit ≤ 1000); `verify` (repeatable-read read-only) detects edits, gaps, broken chain, indexed-column divergence, anchor mismatch and head truncation; anchors before the retained window count as expired |
| Same — canonical record compatibility | `CanonicalAudit` reproduces Go `encoding/json` bytes (HTML-safe escapes, U+2028/2029, UTF-8 key order, shortest RFC 3339 fraction, `omitempty`); a TSV of rows generated by the real `audit.go` at the source SHA is asserted byte- and hash-equal, and rows with those exact bytes inserted into PostgreSQL verify in Java and can be extended by Java |
| Same — input bounds | event name/actor ≤ 1024 bytes, no NUL, outcome ∈ success/denied/failure, ≤ 64 attributes, values ≤ 4096 bytes, record ≤ 64 KiB; lone surrogates rejected |
| Same — runtime/owner separation | `open` runs no DDL and fails closed when the namespace is unprovisioned, at another schema version, or its stored capacity config differs; `OperationalBootstrap` (owner only, `BootstrapMain`) creates the audit subset of the Go schema (append-only trigger, owner-only namespace delete guard, `cao_operational_retain_audit` SECURITY DEFINER with pinned search path, PUBLIC revoked). Tests prove a SELECT/INSERT-only runtime role cannot run DDL, UPDATE/DELETE audit rows, delete namespaces or call retention; retention deletes a contiguous oldest prefix (≤ 512, ≥ 400 days kept, newest row always kept) |
| Same — transport | `PostgresEndpoint`: `postgres://` only, one TCP host, non-loopback requires `sslmode=verify-full` (`require`/`verify-ca`/`prefer` rejected), unknown URL parameters and Unix sockets rejected, password absent from `toString()` and errors |
| `/api/health`, `/api/readiness` with the real store | `PostgresServiceState` probes the store on each request: connected when the namespace is provisioned and reachable; stopping the database flips `operational.connected`/`recoveryReady` to false. Data stays unavailable (503) because canonical storage is not implemented. `Main` opens `CAO_POSTGRES_URL` (namespace `CAO_OPERATIONAL_NAMESPACE`, else `CAO_DATABASE_NAMESPACE`, else `hosted-dashboard`) and exits non-zero for an insecure, invalid or unprovisioned store |
| Packaging (`Dockerfile`) | Non-root uid 10001, env-configured port, shutdown hook. Image NOT built (no Docker); not deployed |

## Partial

- Operational adapter covers only the `AuditLog` service and its tables. Capabilities in health/readiness remain `unsupported` because no other operational service (cache, limiter, sessions, revocations, leases, queue, quota, CLI commands) exists; the Go `Audit` capability has no field in the OpenAPI `OperationalCapabilities`.
- Audit: no `admin.rebuild.*` lifecycle callers, no atomic audited operations, no evidence-reader/retention role provisioning (`operational-grants.sql` is only mirrored for the audit grants in tests), no `RetainAudit` Java wrapper (retention SQL is exercised directly), no connection pool (bounded per-call connections, max 4), no cancellation propagation beyond JDBC query timeouts, and the fixed default capacity config is the only accepted one.
- Schema owner DDL is an audit-only subset of `server/internal/operational/postgres/schema.sql`; the Go store's full contract (records, cache, queues, webhook tables) is not reproduced, so a database provisioned by Go and one by Java are not interchangeable beyond the audit tables.
- Real TLS to a remote PostgreSQL was not exercised (only URL validation); the packaged-jar smoke (BootstrapMain → Main → Java HTTP client on 127.0.0.1) used trust auth on numeric loopback and observed 503 with `operational.connected=true`; an unprovisioned namespace exited 1. A curl smoke was denied by the sandbox, so a Java client was used.

- Health/readiness: no per-client rate limiting (429), no authorized `revision`/`counts` details. curl smoke of the packaged jar was denied by the sandbox; only startup (`listening on 127.0.0.1:18080`) was observed. HTTP behavior is verified by in-process tests over real loopback sockets.

- Debug mode: admission logic takes caller-supplied `ManualDebugEvidence`; nothing yet reads the authoritative GitHub event or checks permission live (T-RES-008 recheck at precompute is the caller's duty), and gh-aw staging (T-GHA-004) is out of scope. Ordinary `PolicyResolver` still rejects `debug`; persistent debug policy stays invalid.
- Policy schema: only `scope`, `inventory`, `defaults`, `campaigns` (mode, caps, targets, workers). Not a full JSON Schema validation.
- Orchestrator planner: no GitHub adapter implements `OrchestratorEvidence` (tests use a counting stub and reference-generated vectors only); worker-workflow slugs are supplied by the caller instead of being parsed from the compiled workflow source at the exact SHA; no API-capacity check, no pagination limits (`loadBoundedInventory`), no `dispatch`, no `max-mode` of standalone workflows, no work-queue self-campaign handling; record omits reference-only fields (`bundle`, credits, `policy_source`, `activation_ready`, `inventory_status`, `organization`) and is not written to `/tmp/gh-aw/agent/control-precompute.json`. Archived/disabled candidates are listed as the reference does (orchestrators do not filter them; only standalone does).

## Not implemented

Standalone effective records, standalone workflows and operations,
`inventory`, `web.host`, host extensions, `target-authority`, authority envelopes,
exact-SHA policy fetch, canonical ingestion/storage (PostgreSQL), Dashboard Language
execution, all other HTTP routes, authentication, operational state beyond `AuditLog` (sessions, revocations, leases, queues, quota, rate limiting, CLI commands), canonical PostgreSQL adapter, container image build verification.

## Blocked

None. Environment note: the sandbox JDK truststore was empty and `~/.m2` unwritable, so Maven ran with a truststore built from the system CA bundle (`MAVEN_OPTS=-Djavax.net.ssl.trustStore=…`) and `-Dmaven.repo.local` under /tmp (local only). PostgreSQL server binaries (`/usr/lib/postgresql/<n>/bin` or `CAO_TEST_POSTGRES_BIN`) are required for `verify`; their absence fails the build rather than skipping.

## Next bounded slice

Canonical PostgreSQL storage: read `server/spec/storage.tsp` and `specs/dashboard-data.md` §§ on ingestion,
bring up a separate canonical namespace/adapter, ingest a synthetic canonical JSONL fixture through a Java ingestion
contract, and drive `data.available`/`evaluatedAt` from the published revision. Alternatively, standalone
effective records (control-architecture §4.5/§6.3), reusing the inventory partitioning added here, or a GitHub-backed
`OrchestratorEvidence` adapter with API-capacity checks.
