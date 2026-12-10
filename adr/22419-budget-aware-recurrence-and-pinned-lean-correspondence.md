# ADR 22419: Budget-Aware Recurrence Variants and Pinned Lean Correspondence

## Status

Draft

## Context

Pull request #22419 aligns session-archive recurrence graders with gh-aw behavior: a grader that exceeds its comparison budget withholds its score, while the historical archive queries can still return a number for the same traces.

The pull request records these facts:

- `scripts/session-recurrence-query.mjs` derives budget-aware variants of three existing graders: `recurrence-determinism` (visit cutoff 4,472) and `recurrence-laminarity` and `recurrence-trapping-time` (cutoff 3,162). It reads the historical definitions in `server/internal/sessionarchive/testdata/graders/` without editing them. The 23 accepted definitions and their replay pins are unchanged.
- The cutoffs come from the pinned upstream comparison charges. Beyond them, the generated query returns `null` with reason `comparison-budget`. The generator keeps the inherited archive qualifications and adds the budget gate after them.
- The shared 20-million-comparison manifest budget depends on earlier enabled graders, including a data-dependent LZ scan. The pull request does not reconstruct that shared budget.
- The upstream `github/gh-aw` Lean model and axiom audit at revision `3b9d4f9d` cover ten built-ins. Five have full archive definitions. CAO ships no Lean sources.
- `scripts/verify-session-grader-lean.mjs` fetches both Lean files over HTTPS from that revision, checks their SHA-256 digests, compiles them with Lean 4.24.0, and compares the model's values and availability with 65 DuckDB results (five queries across 13 synthetic scenarios).
- The Go test `TestDuckDBRecurrenceComparisonBudget` checks the generated recurrence queries against upstream values and `null` results on both sides of each cutoff.
- The diff does not wire either check into `package.json` or CI.
- The pull request contains no operator incident, hosted latency requirement, or stakeholder discussion. Those are Not inferable from current pull request evidence.

## Decision

Keep archive grader parity in two separate layers:

1. Historical replay definitions and their pins stay frozen. Budget-aware behavior is a generated variant, produced by `scripts/session-recurrence-query.mjs` and applied to an isolated grader run. It returns a measured value only within the upstream comparison charge.
2. Upstream Lean models are consumed by reference, not vendored. The verification script fetches hash-pinned files from a named upstream revision, compiles them unchanged, and compares their outputs with the production DuckDB replay. This is executable correspondence on the listed synthetic inputs, not a general proof.

## Alternatives Considered

- **Edit the historical definitions in place to add the budget.** The pull request states that the variants leave the historical replay definitions unchanged, and the spec ties replay pins to replaying affected definitions. The pull request does not record a rationale for rejecting an in-place edit beyond these points: Not inferable from current pull request evidence.
- **Reconstruct the shared manifest budget across earlier graders.** The spec states that the variants do not reconstruct a shared budget. Reproducing it would require the execution history of earlier enabled graders, which registry membership does not supply.
- **Vendor the Lean sources into CAO.** The pull request states that CAO ships no Lean sources and fetches the pinned upstream files instead, with digests checked before compilation. Further rationale for preferring this over vendoring is Not inferable from current pull request evidence.

## Consequences

**Positive:**

- The 23 accepted definitions and their replay pins remain valid without re-replay.
- Budget-withheld results appear only on isolated runs that exceed the upstream charge, and each carries an explicit reason.
- Upstream correspondence is tied to a specific revision and digests, so drift fails a hash or value comparison instead of changing silently.

**Negative:**

- The recurrence variants do not reproduce an arbitrary manifest batch. They assume an isolated grader with a fresh budget.
- The Lean check requires Lean 4.24.0, DuckDB, Go, and network access to GitHub raw content. It is not wired into `package.json` or CI in this diff.
- Correspondence covers five archive queries on 13 synthetic scenarios. It is not proof of SQL lowering or ADX/Kusto parity, and the pinned Lean model does not cover recurrence.
- Recurrence semantics now have two representations: the historical definition and the generated variant. The generator must change if the upstream cutoffs change.
