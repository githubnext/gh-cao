# ADR 22876: Read work queue ledger snapshots directly from the work-queue branch

## Status

Draft

## Context

- Pull request 22876 (`pelikhan/work-queue-activity`, head `4a07468442b6a76b5eed74f44a7565eedf61a17a`) adds a Work queues dashboard page. It shows totals for each repository's queue, work items, claims and finished items, plus averages of admission-to-claim wait and claim-to-completion processing.
- `server/workqueue/activity.go` (new, 161 lines) reads a repository's `work-queue.jsonl` as gh-aw protocol v6. It returns aggregate counts and elapsed-time sums. The package has no gh-aw imports.
- Two collectors call it with the same endpoint, `repos/{repo}/contents/work-queue.jsonl?ref=work-queue`, and the media type `application/vnd.github.raw+json`:
  - the local collector in `internal/cli/dashboard_collect.go`, through `gh api`;
  - the hosted collector in `server/internal/collectnative/inventory_github.go`, through a new `getMedia` helper in `github.go`.
- The reader fails closed. A non-v6 record, a broken `previous` chain, a duplicate transaction, an unknown operation, or a checkpoint for another repository returns an error. The snapshot is then stored as `unavailable`, not as an empty queue.
- Storage changes add seven optional `workQueue*` fields to `repositories` in `server/spec/storage.tsp`, `server/internal/postgresx/schema.sql` and the generated `schema.gen.go`. `specs/dashboard-data.md` (repository inventory, §3549) states the contract. Incompatible PostgreSQL storage must be reprovisioned.
- SelfCare's own queue runs through gh-aw's JavaScript work-queue runtime, loaded in-process (`adr/22774-selfcare-gh-aw-work-queue.md`). gh-aw v1.5.4 removed `work_queue_cli.cjs`. The dashboard reader does not use that runtime.
- `adr/21979-invoke-gh-aw-through-cli-boundary.md` records that CAO must not import gh-aw Go packages and must implement narrow replacements itself. This PR does not import gh-aw, but it adds a second CAO-owned reader of gh-aw's ledger format.

Not inferable from current pull request evidence: why the dashboard reads the `work-queue` branch directly instead of using gh-aw's runtime; whether protocol v6 matches the writer at the pinned gh-aw v1.5.4 (the PR reports only a replay of the public gh-cao ledger); and any rejected alternative beyond those below.

## Decision

CAO's collectors read gh-aw's retained `work-queue.jsonl` from each enrolled repository's `work-queue` branch through the GitHub Contents API. A CAO-owned Go reader in `server/workqueue` projects protocol v6 records into aggregate counters.

- Repository inventory stores only those counters and elapsed-time sums. It stores no payloads, handles, claim effects, or per-item records.
- Missing, invalid, oversized, or inaccessible ledgers are stored as `unavailable`, never as an empty queue.
- Local and hosted collectors share one reader, so both judge the same ledger the same way.

## Alternatives Considered

1. **Drive the dashboard reader through gh-aw's work-queue runtime or CLI, as SelfCare does.** The SelfCare driver loads gh-aw's Node runtime modules in-process (`adr/22774-selfcare-gh-aw-work-queue.md`), and gh-aw v1.5.4 removed the CLI wrapper. The PR does not discuss running that runtime from the Go collectors. Reason for rejection: Not inferable from current pull request evidence.
2. **Retain the raw ledger or its transactions in canonical storage and derive counts in the query layer.** The PR body states that "No raw ledger payloads are persisted by this change." `specs/dashboard-data.md` states "Never retain payloads, handles or effects." Reason for rejection: Not inferable from current pull request evidence.

## Consequences

**Positive**

- Only aggregates are stored, and the storage change is seven optional columns on `repositories`.
- Fail-closed reading means an unreadable or unsupported ledger cannot appear as an idle queue.
- Local and hosted collectors share one reader and one contract fixture (`dashboard/site/test/fixtures/work-queue-contract.json`).

**Negative**

- The projection duplicates part of gh-aw's ledger format. If the writer changes shape, CAO reports `unavailable` until the reader is updated. This is the same trade-off `adr/21979-invoke-gh-aw-through-cli-boundary.md` records for CAO's own frontmatter parser.
- Each enrolled repository adds one GitHub contents request per inventory refresh on both collectors.
- Wait and processing averages depend on ledger `at` milliseconds and checkpoint `admitted_at`. Reversed or missing clocks drop the timing sample but keep the work in the counts.
- Incompatible PostgreSQL storage must be reprovisioned before the fields are populated.
