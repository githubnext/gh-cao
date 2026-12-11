# ADR 22468: Collect only compact usage artifacts into versioned local dashboard storage

## Status

Draft

## Context

- Pull request 22468 (`cao-routing-dashboard-data-02`, head `d8bea50f63347d00b16bc51b430ea713e0fade10`) changes local `gh cao dashboard` acquisition. It fixes issue 22467, as stated in the PR body.
- Before the PR, the local collector called the installed gh-aw log collector with all artifact sets, audit evidence, and raw workflow job logs. The PR body estimates about 70 MB per run. It also states that the collector evicted runs after a few downloads, that narrow refreshes pruned earlier cached runs, and that it could mutate `--logs-dir` or `.github/aw/logs`.
- The PR body also records a risk that local caches written by the all-artifact collector could collide with safe-output lifecycle rows in PostgreSQL.
- After the PR, `internal/cli/dashboard_logs.go` invokes the collector with `--artifacts usage`, without `--audit`, and with a per-invocation staging directory and `--max-storage` budget. The diff also removes the `--prune-older-runs` eviction mid-window, as the PR body describes.
- `internal/cli/dashboard.go` defines `dashboardStorageVersion = "usage-v1"`. The version is applied to both default and explicit `--cache-dir` storage, and to the derived PostgreSQL namespace.
- `internal/cli/dashboard_collect.go` and `internal/cli/dashboard_hydrate.go` verify each archive's exact `(repository, run_id, run_attempt)` identity from its companion `aw_info.json`. They rank root `usage/` ahead of prefixed reusable-callee `*-usage/` archives across every source directory. A compact fallback without `aw_session.jsonl` is not treated as session evidence.
- Operator `--logs-dir` and `.github/aw/logs` are read-only inputs. The code rejects overlap with the CAO cache, ignores non-`usage` files, and copies verified `usage` files into managed storage only when managed storage lacks an equal-or-higher-ranked archive.
- The PR body and diff state two exclusions. Runs that predate `usage/aw_session.jsonl` keep run summaries and structural metadata, not deep legacy log reconstruction. Custom graders published in separate `graders` artifacts are excluded locally. Built-in graders inside `usage` are retained.
- Hosted acquisition is unchanged, according to the PR body and `ARCHITECTURE.md`.

Not inferable from current pull request evidence: whether migrating existing unversioned caches was considered and rejected; the measured size reduction, which the PR body states as an estimate; and the reason custom-grader artifacts were excluded rather than fetched.

## Decision

Local `gh cao dashboard` acquires only the compact gh-aw `usage` artifact, using `gh aw logs --artifacts usage` without `--audit` or raw job logs. It collects into clean per-invocation staging, promotes only verified `usage` files, and merges the new records into a retained full-window JSONL cache.

The following rules also apply:

- CAO-owned local storage and its derived PostgreSQL namespace are versioned as `usage-v1`. Older all-artifact caches are not reused.
- Evidence identity is verified at the exact `(repository, run_id, run_attempt)` before hydration. Root `usage/` outranks prefixed callee archives.
- Operator-supplied log directories are read-only. CAO never writes into them, and it copies verified `usage` evidence into managed storage only when managed storage lacks an equal-or-higher-ranked archive.
- Hosted acquisition is not changed by this decision.

## Alternatives Considered

1. **Keep collecting every artifact set with audit evidence and raw job logs (pre-PR state).** This keeps the richest local evidence, including custom graders and legacy logs. The PR body reports about 70 MB per run, run eviction, and cache pruning, so this option was rejected as the default local path.
2. **Use the operator's `.github/aw/logs` or `--logs-dir` as a writable cache.** This is the pre-PR behavior. It mutates directories the operator owns and lets narrow refreshes change evidence the operator did not request. The PR makes these directories read-only.
Not inferable from current pull request evidence: whether an in-place migration of unversioned caches was considered. The PR chooses a new `usage-v1` namespace and records no rejected migration option.

## Consequences

**Positive**

- Per the PR body, a run downloads about 300 KB instead of about 70 MB, and the versioned PostgreSQL namespace keeps upgraded installations from colliding with older all-artifact safe-output lifecycle rows.
- Operator log directories are never mutated, and exact-attempt verification prevents a stale archive from being hydrated under a new attempt.
- Earlier in-window runs survive narrow refreshes because the retained cache is not pruned mid-window.

**Negative**

- Local and hosted acquisition now collect different artifact sets. Local dashboards lack custom-grader artifacts and legacy raw-log reconstruction for pre-session runs. Missing custom-grader evidence emits no observation or synthetic zero.
- Existing local caches are not reused after upgrade, so the first run under `usage-v1` re-collects the window.
- The collector now carries more logic: exact-attempt verification, root-versus-callee ranking, staging promotion, and read-only copy rules. Regressions in these paths depend on the tests added with the PR.
