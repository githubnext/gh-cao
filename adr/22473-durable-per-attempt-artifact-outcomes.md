# ADR 22473: Persist per-attempt artifact outcomes and retire runs only after confirmed usage absence

## Status

Draft

## Context

- Pull request 22473 (`cao-routing-dashboard-data-03`, fixes issue 22472) changes local `gh cao dashboard` acquisition. It affects the artifact backlog that enriches completed agentic runs with their compact `usage` artifact, which ADR 22468 introduced.
- Before this change, a run attempt with no `usage` artifact, such as a startup failure, was re-queued on every later discovery pass. On an active repository, once history reached the 7-day cutoff, scheduling fell back to the 5-minute cadence even while completed runs were still queued (pull request body, "Before").
- GitHub Actions artifact listings are scoped to the run, not to the run attempt. For attempts after the first, the diff excludes artifacts whose `created_at` predates that attempt's `startedAt`, so an older attempt's artifact cannot be attributed to a rerun.
- The diff adds a durable local file, `<repository coordinate>.artifact-state.json`, beside the artifact backlog. Entries are keyed by `run_id:run_attempt` and carry `terminal_no_usage`, `needs_absence_check`, `next_retry_at`, and `failures`. On write, entries outside the window are dropped, non-terminal entries without pending state are dropped, and the list is capped at `dashboardRetainedRunBudget` (10,000) sorted by descending run ID.
- Transient lookup failures back off from 30 seconds, doubling and capped at 30 minutes.
- Absence is decided only by a complete listing check. The check reads up to 20 pages of 100 artifacts, requires `total_count` to stay consistent across pages, and ignores expired artifacts and non-`usage` names. Quota exhaustion or deadline expiry defers the check instead of deciding it.
- Each pass shares one acquisition deadline (2 minutes, clamped to the quota reset time) and one pinned, non-renewing API ceiling across log invocations and artifact lookups.
- Measured from the prefetched diff: 951 core additions across 10 changed files, with no ADR in the diff.
- `specs/data-acquisition-audit.md` and `ARCHITECTURE.md` describe the artifact backlog. A text search at the prefetched head found no reference to `artifact-state` or `terminal_no_usage` in `specs/`, `ARCHITECTURE.md`, or `docs/`.
- The pull request does not state why outcomes are stored in a separate file rather than in the existing `artifact-backlog.json`. Rationale: Not inferable from current pull request evidence.

## Decision

Local `gh cao dashboard` records each run attempt's artifact outcome durably, keyed by `(repository, run_id, run_attempt)`. It retires an attempt as terminal only after a complete, quota-budgeted artifact listing confirms that no unexpired `usage` artifact can belong to that attempt.

The following rules also apply:

- Verified on-disk `usage` evidence for the exact `(repository, run_id, run_attempt)` retires the attempt as acquired.
- Confirmed absence for a completed run is persisted as terminal for the active window, so rediscovery does not re-queue it. A newer rerun attempt is still collected normally.
- In-progress runs, unreached runs, and incomplete, capped, malformed, or quota-limited lookups stay retryable, with backoff on transient failures.
- Fast two-second backfill stays active while history discovery is incomplete or completed runs remain eligible in the backlog. It moves to the normal refresh once only in-progress runs remain, or the backlog is empty.
- Queued runs that span already-acquired runs are fetched in date-bounded slices that merge into the retained cache, under the same shared pass budget.

## Alternatives Considered

1. **Re-query every discovered run that lacks a `usage` artifact on each pass.** This was the behavior before the change. It keeps the logic simple, but startup failures are re-queued indefinitely, and scheduling can stall on the normal cadence even when completed runs are waiting. The pull request presents this as the defect it fixes. Rejected.
2. **Treat any artifact listing without a `usage` artifact as terminal, without checking completeness or attempt attribution.** The pull request does not discuss this option. The diff's rules exclude it: incomplete, capped, or malformed listings never produce a terminal decision, and a rerun excludes only artifacts that provably predate its start. The pull request does not record a rejection rationale beyond those rules.

## Consequences

**Positive**

- A confirmed missing-`usage` attempt is queried once per `(run_id, run_attempt)` within the active window. The added tests assert that a terminal attempt is neither re-queried on the next pass nor passed again to `gh aw logs`.
- A rerun attempt with an attributable, unexpired artifact is still collected and retried. It is not inherited from an older attempt's terminal decision.
- Scheduling reaches the 5-minute steady-state refresh once only in-progress runs remain, rather than waiting on the 7-day cutoff while completed runs drain.

**Negative**

- A new durable file, `<repository coordinate>.artifact-state.json`, becomes part of local dashboard state. Its fields are not yet recorded in `specs/data-acquisition-audit.md` or `ARCHITECTURE.md`.
- Absence confirmation adds up to 20 paged artifact-listing requests per attempt. These draw on the same quota as log acquisition, and quota exhaustion defers the decision.
- Terminal absence is final for that attempt within the window. A `usage` artifact that appears for the same attempt after confirmation is not collected unless the window or attempt changes. The pull request does not discuss late-published artifacts.
- The state file keeps at most 10,000 entries, sorted by descending run ID. The diff truncates beyond that cap. Inferred from the code: attempts whose terminal entries are dropped would be checked again on a later pass. The pull request does not discuss this trade-off.
- If `startedAt` is missing or unparseable for a rerun, no older artifact is excluded. The attempt then stays retryable rather than terminal. This fails toward retry, but it can keep a rerun in backoff.
