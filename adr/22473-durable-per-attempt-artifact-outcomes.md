# ADR 22473: Persist per-attempt artifact outcomes and retire runs only after confirmed usage absence

## Status

Accepted

Date: 2026-12-11

Deciders: SivaKesava1 (PR author)

## Context

- Pull request 22473 (`cao-routing-dashboard-data-03`, fixes issue 22472) changes local `gh cao dashboard` acquisition. It affects the artifact backlog that enriches completed agentic runs with their compact `usage` artifact, which ADR 22468 introduced.
- Before this change, a run attempt with no `usage` artifact, such as a startup failure, was re-queued on every later discovery pass. On an active repository, once history reached the 7-day cutoff, scheduling fell back to the 5-minute cadence even while completed runs were still queued (pull request body, "Before").
- GitHub Actions artifact listings are scoped to the run, not to the run attempt. For attempts after the first, the diff excludes artifacts whose `created_at` predates that attempt's `startedAt`, so an older attempt's artifact cannot be attributed to a rerun.
- The collector stores durable outcomes beside the artifact backlog. Queue entries represent work still to do; terminal outcomes need to survive after that work leaves the queue, without consuming queue capacity.
- Transient lookup failures back off from 30 seconds, doubling and capped at 30 minutes.
- Absence is decided only by a complete listing check. The check reads up to 20 pages of 100 artifacts, requires `total_count` to stay consistent across pages, and ignores expired artifacts and non-`usage` names. Quota exhaustion or deadline expiry defers the check instead of deciding it.
- Each pass shares one acquisition deadline (2 minutes, clamped to the quota reset time) and one pinned, non-renewing API ceiling across log invocations and artifact lookups.

## Decision

Local `gh cao dashboard` records each run attempt's artifact outcome durably, keyed by `(repository, run_id, run_attempt)`. It retires an attempt as terminal only after a complete, quota-budgeted artifact listing confirms that no unexpired `usage` artifact can belong to that attempt.

The following rules also apply:

- Verified on-disk `usage` evidence for the exact `(repository, run_id, run_attempt)` retires the attempt as acquired. A callee-only archive discovered before completion does not replace a completed fetch for the caller's root usage.
- Confirmed absence for a completed run is persisted as terminal for the active window, so rediscovery does not re-queue it. A newer rerun attempt is still collected normally.
- Unreached runs and incomplete, capped, malformed, or quota-limited lookups stay retryable. An interrupted fetch with no conclusive evidence can defer that attempt so older work gets a turn. A matching summary from an interrupted fetch can advance to a later absence check.
- Fast two-second backfill stays active while history discovery is incomplete or completed runs remain immediately eligible in the backlog. It moves to the normal refresh once only unfinished runs or attempts in backoff remain, or the backlog is empty.
- Queued runs that span already-acquired runs are fetched in date-bounded slices that merge into the retained cache, under the same shared pass budget.

## Alternatives Considered

1. **Re-query every discovered run that lacks a `usage` artifact on each pass.** This was the behavior before the change. It keeps the logic simple, but startup failures are re-queued indefinitely, and scheduling can stall on the normal cadence even when completed runs are waiting. The pull request presents this as the defect it fixes. Rejected.
2. **Treat any listing without `usage` as terminal.** Rejected because pagination changes or ambiguous rerun attribution could permanently hide evidence.

## Consequences

**Positive**

- A confirmed missing-`usage` attempt is queried once per `(run_id, run_attempt)` within the active window. The added tests assert that a terminal attempt is neither re-queried on the next pass nor passed again to `gh aw logs`.
- A rerun attempt with an attributable, unexpired artifact is still collected and retried. It is not inherited from an older attempt's terminal decision.
- Completed, eligible work continues on the fast cadence even after the history scan reaches the cutoff.

**Negative**

- A new durable file, `<repository coordinate>.artifact-state.json`, becomes part of local dashboard state.
- Absence confirmation adds up to 20 paged artifact-listing requests per attempt. These draw on the same quota as log acquisition, and quota exhaustion defers the decision.
- Terminal absence is final within the retained window. A same-attempt artifact published after confirmation is not rediscovered while the decision is retained. A newer attempt is checked independently.
- The state file keeps the latest recorded outcome per run, up to the existing 10,000-run budget, ordered by descending run ID. Beyond that budget, forgotten runs may be checked again rather than growing local state without bound.
- If `startedAt` is missing or unparseable for a rerun, no older artifact is excluded. The attempt then stays retryable rather than terminal. This fails toward retry, but it can keep a rerun in backoff.

Reviewed by the PR author.
