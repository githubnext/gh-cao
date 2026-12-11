# ADR 22468: Collect only compact usage artifacts into versioned local dashboard storage

## Status

Accepted

Deciders: SivaKesava1 (PR author)

## Context

- Pull request 22468 (`cao-routing-dashboard-data-02`) changes local `gh cao dashboard` acquisition (issue 22467).
- Before this change, local collection invoked `gh aw logs --artifacts all --audit`, downloading every artifact set, audit evidence, and raw workflow job logs (measured at roughly 70 MB per `github/gh-aw` run). That hit the 256 MiB cache ceiling after a handful of runs, triggered `--prune-older-runs` eviction mid-window, let narrow refreshes drop earlier cached runs, and could mutate operator-owned `--logs-dir` or `.github/aw/logs` directories.
- Mixing older all-artifact local caches with compact `usage`-only snapshots also risks safe-output lifecycle replacement conflicts in PostgreSQL.
- After this change, `internal/cli/dashboard_logs.go` invokes `gh aw logs --artifacts usage` without `--audit` or `--prune-older-runs`, staging each invocation cleanly into a per-invocation directory and disposable JSONL cache before promoting verified `usage` files and merging records into the retained full-window shard.
- `internal/cli/dashboard.go` defines `dashboardStorageVersion = "usage-v1"`, applied to both default and explicit `--cache-dir` storage and to the derived PostgreSQL namespace.
- `internal/cli/dashboard_collect.go` and `internal/cli/dashboard_hydrate.go` verify each archive's exact `(repository, run_id, run_attempt)` identity from its companion `aw_info.json`, rank root `usage/` ahead of prefixed reusable-callee `*-usage/` archives across every source directory, and do not treat a compact fallback without `aw_session.jsonl` as session evidence.
- Operator `--logs-dir` and `.github/aw/logs` are read-only inputs. Overlap with the dashboard cache is rejected before cache writes, non-`usage` files are ignored, and verified `usage` files are copied into managed storage only when managed storage lacks an equal-or-higher-ranked archive.
- Hosted acquisition is unchanged (`ARCHITECTURE.md`).

## Decision

Local `gh cao dashboard` acquires only the compact gh-aw `usage` artifact (`gh aw logs --artifacts usage`, without `--audit` or raw job logs), stages each invocation cleanly, promotes verified `usage` files, and merges new records into a retained full-window JSONL cache.

The following rules also apply:

- CAO-owned local storage and its derived PostgreSQL namespace are versioned as `usage-v1`. Unversioned all-artifact caches are not migrated in place.
- Evidence identity is verified at the exact `(repository, run_id, run_attempt)` before hydration, with root `usage/` outranking prefixed callee archives.
- Operator-supplied log directories (`--logs-dir` and `.github/aw/logs`) are strictly read-only.
- Custom-grader artifacts published in separate `graders` artifacts are excluded locally; built-in graders inside `usage` are retained.
- Hosted acquisition is not changed by this decision.

## Alternatives Considered

1. **Keep collecting every artifact set with audit evidence and raw job logs.** Keeps custom graders and legacy raw-log reconstruction, but downloads roughly 70 MB per run, triggers mid-window eviction, and leaves active repositories unable to populate a 7-day window in a reasonable time. Rejected.
2. **Migrate unversioned local caches in place.** Would preserve old runs across upgrade, but requires reconciling mixed all-artifact and `usage`-only safe-output lifecycle evidence and pruning legacy non-usage bloat. Versioning storage and the PostgreSQL namespace (`usage-v1`) gives clean isolation without migration fragility. Rejected.
3. **Fetch custom-grader artifacts alongside `usage`.** CAO collects "enough but no more" locally; custom-grader artifacts live in separate non-usage artifacts and are outside the local dashboard evidence contract. Keeping local collection to the single `usage` artifact preserves the ~300 KB per-run transfer profile. Rejected.
4. **Use the operator's `.github/aw/logs` or `--logs-dir` as a writable cache.** Mutated directories the operator owns and let narrow refreshes overwrite unrelated evidence. Rejected in favor of read-only inputs with promotion into managed storage.

## Consequences

**Positive**

- Local downloads drop from roughly 70 MB per run to roughly 300 KB (`usage` only), and versioned `usage-v1` storage plus a versioned PostgreSQL namespace prevents upgraded installations from colliding with older all-artifact safe-output lifecycle rows.
- Operator log directories are never mutated, and exact-attempt verification prevents stale archives from hydrating under a newer attempt.
- Earlier in-window runs survive narrow refreshes because the retained cache is merged and pruned only past the window cutoff.

**Negative**

- Local and hosted acquisition collect different artifact sets: local dashboards exclude separate custom-grader artifacts and deep raw-log reconstruction for runs predating `usage/aw_session.jsonl` (emitting no observation or synthetic zero when absent).
- Existing unversioned local caches are not reused after upgrade, so the first run under `usage-v1` re-collects the window.
- The collector owns exact-attempt verification, root-versus-callee ranking, staging promotion, and read-only copy rules, covered by dedicated unit and integration tests.
