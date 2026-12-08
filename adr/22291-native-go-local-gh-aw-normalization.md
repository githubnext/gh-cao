# ADR 22291: Normalize local gh-aw evidence with native Go instead of an embedded JavaScript bundle

## Status

Draft

## Context

- Pull request 22291 replaces the `gh cao dashboard` local normalizer. Before the PR, `internal/dashboardingest/normalize.generated.js.gz` was a gzipped JavaScript bundle of `gh-aw-logs.js` and the canonical normalizer. `dashboard_hydrate.go` called `dashboardingest.Hydrate`, which ran the bundle inside `github.com/dop251/goja`. The CLI therefore kept a second JavaScript normalizer and a JavaScript runtime dependency.
- The PR removes the bundle, the goja wrapper and its test, `dashboard/report/hydrate-local-logs.mjs`, and the bundle staleness test. It also removes the `goja` and `goja_nodejs` entries from `go.mod`.
- The PR adds `server/internal/collectnative/local.go` (`HydrateLocal`). It projects local gh-aw JSONL and per-run artifacts through the same native session, artifact, canonical and declarative routing projection that hosted collection uses.
- The CLI calls the `server/localprojection` Go package directly. The package bounds source data to 128 MiB, encoded output to 64 MiB, and processing with a 30-second context deadline.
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

- `server/localprojection.Hydrate` is the local projection entry point. It calls `server/internal/collectnative.HydrateLocal` and does not read files, use the network or open a database.
- The CLI calls that package in-process. Source data is bounded to 128 MiB, encoded output to 64 MiB, and processing to a 30-second context deadline. Cancellation is cooperative.
- Local and hosted output share one projection. Differences from the retired JavaScript output are accepted only where the PR body documents them, and the comparison test masks only those fields.

## Alternatives Considered

1. **Keep the gzipped JavaScript bundle run by goja (pre-PR state).** This keeps the normalizer identical to the browser-side JavaScript. It also keeps a second normalizer that can diverge from the hosted Go collector, and a JavaScript runtime dependency in the CLI module graph. The PR removes both.
2. **Run a native normalizer as a subprocess.** This would reuse hosted projection but require a separate command, executable resolution, and a serialization boundary. The in-process package is simpler.

## Consequences

**Positive**

- The CLI no longer embeds a JavaScript runtime or a generated bundle. The `go.mod` and `go.sum` entries for goja and its transitive dependencies are removed.
- Local and hosted normalization use one projection, so future canonical-schema changes apply to both paths.
- The in-process package retains explicit input, output and time bounds without a normalizer subprocess.

**Negative**

- Local output differs from the retired JavaScript output in display sequence, some timestamps and duration fields, and the usage audit ID hash. The comparison test masks these differences, so the masks are a permanent part of the contract.
- Existing local caches can contain two usage audits for one unified-session run. Audit cleanup removes both only when the audit's AIC equals the run's AIC total, so a duplicate can remain when those totals disagree. The PR does not add a migration.
- The legacy artifact timeline for runs without a unified session file is not ported. No captured input exercised it, so regressions there are not covered.
