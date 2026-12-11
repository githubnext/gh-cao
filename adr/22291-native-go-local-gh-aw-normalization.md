# ADR 22291: Normalize local gh-aw evidence with native Go instead of an embedded JavaScript bundle

## Status

Accepted. The local hydration bounds were revised in PR 22462.

Deciders: SivaKesava1 (PR author of the revision)

## Context

- Pull request 22291 replaces the `gh cao dashboard` local normalizer. Before the PR, `internal/dashboardingest/normalize.generated.js.gz` was a gzipped JavaScript bundle of `gh-aw-logs.js` and the canonical normalizer. `dashboard_hydrate.go` called `dashboardingest.Hydrate`, which ran the bundle inside `github.com/dop251/goja`. The CLI therefore kept a second JavaScript normalizer and a JavaScript runtime dependency.
- The PR removes the bundle, the goja wrapper and its test, `dashboard/report/hydrate-local-logs.mjs`, and the bundle staleness test. It also removes the `goja` and `goja_nodejs` entries from `go.mod`.
- The PR adds `server/internal/collectnative/local.go` (`HydrateLocal`). It projects local gh-aw JSONL and per-run artifacts through the same native session, artifact, canonical and declarative routing projection that hosted collection uses.
- The CLI calls the `server/localprojection` Go package directly. The original implementation capped a single input at 128 MiB and its encoded output at 64 MiB. Busy repositories could hit the CLI's earlier 32 MiB repository artifact ceiling or lose in-window runs when the acquisition count also capped cache retention.
- `ARCHITECTURE.md` describes the shared Go projection. `scripts/generate-dashboard-ingest.mjs` now writes only the schema version constant.
- The PR body states that the Go output differs from the old JavaScript hydrator in these known ways. A comparison test over 32 captured inputs masks them:
  - display `sequence`, some timestamps and observed clocks, ordering within one record ID, and some duration fields. The native output follows hosted collection;
  - the `workflow_run_usage` audit ID hash, when run token totals come from a unified session file. Go hashes sorted keys and JavaScript hashes insertion-ordered keys. The Go IDs are kept because hosted PostgreSQL already stores them.
- The PR body records two open items:
  - existing local caches filled by the old normalizer can hold two usage audits for one unified-session run, because local publishing never deletes rows;
  - the legacy artifact timeline for runs without a unified session file is not ported, because no captured input exercised it.
The user requested an in-process Go package instead of a normalizer CLI.

## Decision

Local `gh cao dashboard` normalization of gh-aw evidence uses the native Go projection that hosted collection already uses. The CLI does not embed or execute a JavaScript normalizer.

- The CLI calls `server/localprojection.NewHydrator`, `Add`, and `Finish` in process. Each chunk preserves repository-wide envelope positions. `Finish` converges all projected rows together before the CLI publishes an atomic snapshot. Projection does not read files, use the network or open a database.
- The CLI batches up to 32 MiB of serialized envelopes and 32 MiB of raw artifact data per chunk. Existing per-run limits (32 MiB for each input type and 10,000 artifact entries) and the 16 MiB per-file limit remain. The projection package caps each `Add` at 128 MiB of source input, enforces a cumulative pre-convergence ceiling of 512 MiB estimated projected bytes and 1,000,000 projected rows before retaining each chunk's rows, and caps `Finish` at 256 MiB of encoded repository output regardless of chunk count. The single-batch `Hydrate` helper retains its 64 MiB output ceiling.
- `Add` and `Finish` each have a 30-second cooperative deadline, subject to the caller's context. There is no single 30-second deadline for all chunks.
- `--count` limits recent-run lookup and per-pass artifact acquisition. The local cache retains in-window runs across passes up to the 10,000-run safety limit, so end-of-pass hydration re-reads retained in-window runs up to that cache ceiling.
- Local and hosted output share one projection. Differences from the retired JavaScript output are accepted only where the PR body documents them, and the comparison test masks only those fields.

## Alternatives Considered

1. **Keep the gzipped JavaScript bundle run by goja (pre-PR state).** This keeps the normalizer identical to the browser-side JavaScript. It also keeps a second normalizer that can diverge from the hosted Go collector, and a JavaScript runtime dependency in the CLI module graph. The PR removes both.
2. **Run a native normalizer as a subprocess.** This would reuse hosted projection but require a separate command, executable resolution, and a serialization boundary. The in-process package is simpler.
3. **Spool pre-convergence projections to disk (considered in PR 22462).** Would let unusually duplicate-heavy windows converge without hitting the in-memory pre-convergence ceiling, at the cost of temporary on-disk serialization and cleanup machinery. Deferred unless real local workloads hit the 512 MiB / 1,000,000-row cap.

## Consequences

**Positive**

- The CLI no longer embeds a JavaScript runtime or a generated bundle. The `go.mod` and `go.sum` entries for goja and its transitive dependencies are removed.
- Local and hosted normalization use one projection, so future canonical-schema changes apply to both paths.
- Busy repositories can accumulate and publish more than one acquisition batch without losing older in-window runs or relaxing per-file and per-run safety limits.

**Negative**

- The CLI keeps projected rows in memory until repository-wide convergence, up to the cumulative 512 MiB / 1,000,000-row pre-convergence ceiling. An unusually duplicate-heavy window exceeding that ceiling before convergence fails closed without publishing a partial snapshot, even if it would fit after convergence.
- Per-pass hydration disk and CPU work scales with the number of retained in-window runs (up to 10,000), and more chunks can increase total processing time because each `Add` and `Finish` gets its own 30-second deadline.
- Local output differs from the retired JavaScript output in display sequence, some timestamps and duration fields, and the usage audit ID hash. The comparison test masks these differences, so the masks are a permanent part of the contract.
- Existing local caches can contain two usage audits for one unified-session run. Audit cleanup removes both only when the audit's AIC equals the run's AIC total, so a duplicate can remain when those totals disagree. The PR does not add a migration.
- The legacy artifact timeline for runs without a unified session file is not ported. No captured input exercised it, so regressions there are not covered.
