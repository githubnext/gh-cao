# ADR 22291: Normalize local gh-aw evidence with native Go instead of an embedded JavaScript bundle

## Status

Draft

## Context

- Pull request 22291 (`pelikhan/go-dashboard-normalize`, head `7dc4c93188d03c379a59eed872bace97a0dbce67`) replaces the `gh cao dashboard` local normalizer. Before the PR, `internal/dashboardingest/normalize.generated.js.gz` was a gzipped JavaScript bundle of `gh-aw-logs.js` and the canonical normalizer. `dashboard_hydrate.go` called `dashboardingest.Hydrate`, which ran the bundle inside `github.com/dop251/goja`. The CLI therefore kept a second JavaScript normalizer and a JavaScript runtime dependency.
- The PR removes the bundle, the goja wrapper and its test, `dashboard/report/hydrate-local-logs.mjs`, and the bundle staleness test. It also removes the `goja` and `goja_nodejs` entries from `go.mod` (6 lines changed in `go.mod`, 16 lines removed from `go.sum`).
- The PR adds `server/internal/collectnative/local.go` (`HydrateLocal`). It projects local gh-aw JSONL and per-run artifacts through the same native session, artifact, canonical and declarative routing projection that hosted collection uses.
- The PR adds a `cao-dashboard normalize` subcommand (`server/cmd/cao-dashboard/normalize.go`). The CLI calls it with `exec.CommandContext`, using the same bounds as before: 128 MiB input, 64 MiB output and a 30-second timeout (`internal/cli/dashboard_hydrate.go`).
- `ARCHITECTURE.md` changes from "trusted generated ingestion bundle … bounded pure-Go JavaScript runtime" to "bundled `cao-dashboard normalize` subcommand … no JavaScript runtime is embedded". `scripts/generate-dashboard-ingest.mjs` now writes only the schema version constant.
- The PR body states that the Go output differs from the old JavaScript hydrator in these known ways. A comparison test over 32 captured inputs masks them:
  - display `sequence`, some timestamps and observed clocks, ordering within one record ID, and some duration fields. The native output follows hosted collection;
  - the `workflow_run_usage` audit ID hash, when run token totals come from a unified session file. Go hashes sorted keys and JavaScript hashes insertion-ordered keys. The Go IDs are kept because hosted PostgreSQL already stores them.
- The PR body records two open items:
  - existing local caches filled by the old normalizer can hold two usage audits for one unified-session run, because local publishing never deletes rows;
  - the old path for runs without a unified session file is not ported, because no captured input exercised it.
- The PR body lists the validation it did not confirm locally: full `npm test` (14 failures not yet compared with main), topology tests, and golangci-lint.
- The PR body and changed files contain no ADR. The prefetched `adr/` directory has no record for PR 22291, and no existing ADR or `specs/` file mentions the goja bundle or `hydrate-local-logs`.

Not inferable from current pull request evidence: the rejected alternatives the author weighed, and any stakeholder constraint behind choosing Go over a retained JavaScript normalizer.

## Decision

Local `gh cao dashboard` normalization of gh-aw evidence uses the native Go projection that hosted collection already uses. The CLI does not embed or execute a JavaScript normalizer.

- `server/internal/collectnative.HydrateLocal` is the single local projection entry point. It does not read files, use the network or open a database.
- The CLI invokes `cao-dashboard normalize` as a bounded subprocess and reads canonical collections from its stdout. The subprocess has the existing 128 MiB / 64 MiB / 30-second limits. The executable is resolved through `CAO_DASHBOARD_EXECUTABLE`, then `PATH`, then the bundled server executable. The bundled path already applied to PostgreSQL access before this PR.
- Local and hosted output share one projection. Differences from the retired JavaScript output are accepted only where the PR body documents them, and the comparison test masks only those fields.

## Alternatives Considered

1. **Keep the gzipped JavaScript bundle run by goja (pre-PR state).** This keeps the normalizer identical to the browser-side JavaScript. It also keeps a second normalizer that can diverge from the hosted Go collector, and a JavaScript runtime dependency in the CLI module graph. The PR removes both.
2. Not inferable from current pull request evidence. The PR records no other rejected option, such as running the JavaScript normalizer through Node, keeping the bundle but regenerating it from Go, or a different subprocess boundary.

## Consequences

**Positive**

- The CLI no longer embeds a JavaScript runtime or a generated bundle. The `go.mod` and `go.sum` entries for goja and its transitive dependencies are removed.
- Local and hosted normalization use one projection, so future canonical-schema changes apply to both paths.
- The subprocess keeps the existing input, output and time bounds, and it reads only stdin and writes only stdout.

**Negative**

- Local output differs from the retired JavaScript output in display sequence, some timestamps and duration fields, and the usage audit ID hash. The comparison test masks these differences, so the masks are a permanent part of the contract.
- Existing local caches can contain two usage audits for one unified-session run. Audit cleanup removes both only when the audit's AIC equals the run's AIC total, so a duplicate can remain when those totals disagree. The PR does not add a migration.
- Runs without a unified session file no longer have a local normalization path. No captured input exercised it, so regressions there are not covered.
- The PR's full `npm test`, topology tests and golangci-lint results are unconfirmed.
