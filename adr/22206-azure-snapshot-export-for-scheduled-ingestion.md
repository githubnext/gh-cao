# ADR 22206: Verified snapshot export as the Azure real-data ingestion path

## Status

Draft

## Context

Pull request #22206 adds `gh cao dashboard collect --snapshot-dir` and documents a scheduled refresh path for the Azure Container Apps dashboard. Its body states the motivating gap: Azure deployments could ingest snapshots but had no documented way to produce and refresh real organization activity.

Evidence from the pull request at head `4e6e3ed22cd04a7a9fc5d516dfa4408e9f9c88b6`:

- `internal/cli/dashboard_snapshot_export.go` exports only `inventory-sources.json`, `run-bundles.json` (when present), and canonical shards. Each payload is read through the verified-payload path against the collection manifest, rewritten into a staging directory, re-read, hashed, and recorded in `payload-hashes.json`. The directory is renamed into place only after every step succeeds. Staging is removed on failure or cancellation.
- Export refuses a directory that already exists, a relative path, a parent that does not exist, and any directory that overlaps the dashboard cache. It refuses to run without verified inventory.
- `docs/deployment-azure.md` (§ Scheduled snapshot refresh) states that the runbook does not require an Actions snapshot publisher, a hosted export endpoint, or `CAO_COLLECT_APP_ID` / `CAO_COLLECT_NATIVE` in the Azure web app. Those collector settings stay unset, and `CAO_EXTERNAL_INGESTION=true` remains set.
- The runbook makes the exported directory the only private build context for the `cao-ingest-source` image. It pins the image by `containerimage.digest`, requires an operator-supplied image review gate, and updates the ingestion job to that digest. It states that the collection cache must never be used as a build context.
- The runbook keeps explicit repository scope (at most 20 repositories per pass, round-robin), serialized scheduling, and full-replacement semantics. It states that snapshot ingestion is not a union and that a larger fleet must not be split across snapshots that replace the same namespace.
- `docs/deployment-azure.md` requires a `gh cao` release whose `dashboard collect --help` includes `--snapshot-dir`. v0.3.3 and v0.3.4 are named as lacking it.
- The Azure README template and generated-runbook test were updated to point to this path.
- Tests in `internal/cli/dashboard_snapshot_export_test.go` cover the portable export, optional bundles, rejection of damaged payloads, no publication on failed or canceled collection, rejection of missing manifest entries, cancellation cleanup, early rejection of invalid snapshot directories, and ingestion by the production server.

Relevant existing decisions:

- `adr/server-webhook-driven-ingestion.md` §4 defines the evidence lake as a published-snapshot directory byte-compatible with `internal/ingest`. The exported directory matches that layout, so this PR adds no second projector.
- The same ADR §2 makes the Actions-published snapshot profile and the server-side collector profile mutually exclusive per deployment. This PR keeps the Azure deployment on the existing `features.acquisition: actions` selection, which the runbook says names the existing snapshot profile.

The pull request body and diff do not record a discussion of rejected alternatives. Reasons not stated in the evidence are marked below.

## Decision

1. Azure real-data ingestion consumes only a new, operator-selected directory written by `gh cao dashboard collect --snapshot-dir`, after collection and native ingestion succeed. Successful partial coverage may be exported; failed or canceled collection publishes nothing.
2. The exported directory is the sole build context for the private `cao-ingest-source` image. The collection cache, private checkpoints, raw logs or artifacts, and PostgreSQL state are never exported or used as a build context.
3. Every exported payload is checksummed in `payload-hashes.json`. A reviewed, digest-pinned image is the only thing the ingestion job is updated to run.
4. The Azure web app keeps `CAO_EXTERNAL_INGESTION=true` and leaves the collector settings unset. Scheduling is operator-run and serialized, and each accepted snapshot fully replaces the hosted namespace.
5. No hosted export endpoint, Actions snapshot publisher, or change to the existing acquisition profile is introduced.

## Alternatives Considered

- **Build the ingestion image from the collection cache.** Rejected in the runbook: "Never build from the collection cache: it includes local database credentials and raw evidence." The export boundary exists to prevent this path.
- **Enable server-side collection in the Azure web app (`CAO_COLLECT_APP_ID` / `CAO_COLLECT_NATIVE`).** Not chosen for this path. The runbook keeps these settings unset, and `adr/server-webhook-driven-ingestion.md` §2 makes the two acquisition profiles mutually exclusive per deployment. The specific reason this PR preferred operator-run export over enabling the collector in Azure is Not inferable from current pull request evidence.

## Consequences

**Positive:**

- The hosted app receives no GitHub collection credentials and needs no collector configuration.
- Export is atomic. A failed or canceled collection cannot publish a half-written snapshot directory.
- Payload hashes and the existing `internal/ingest` layout let the ingestion job verify inputs without a second projection path.
- The image contains only exported evidence, and the digest-pinned, reviewed image is the only thing deployed.

**Negative:**

- Freshness depends on an external scheduler and is bounded by the 20-repository limit and round-robin acquisition. Coverage stays explicitly partial.
- Full-replacement semantics mean a large fleet cannot be split across snapshots without losing data.
- Operators must pin a compatible `gh cao` release, compatible gh-aw, and a Buildx builder that emits `containerimage.digest`. Mixing a newer snapshot schema with an older ingestion binary is unsupported.
- Snapshots, image layers, and the exported directory remain sensitive and require operator handling outside the repository.
