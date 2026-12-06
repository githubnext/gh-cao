# ADR 22207: Continuous Native Collection for Hosted Deployments

## Status

Draft

**Current scope:** The `single-vm` and `minimal-azure` deployment profiles
have since been retired. References to those profiles and their VM runbooks
below describe the historical decision, not supported deployment options.

## Context

- Issue #22205 reports that hosted Azure Container Apps deployments from the v0.3.3 bundle had no supported way to load or refresh real organization activity. The base profile accepted only an explicitly verified operational snapshot or explicit empty evidence. `azure-ingest-runtime` could bake a snapshot in through `CAO_INGEST_SOURCE`, but nothing documented how to produce or refresh that snapshot. Native collection (`CAO_COLLECT_APP_ID`) worked only in the local `cao-dashboard serve` path.
- Before this pull request, `specs/server-ingestion.md` and §1 of `adr/server-webhook-driven-ingestion.md` kept the Actions snapshot profile as the default. Native collection was an optional alternative selected by configuration, so a hosted topology could be provisioned without a collector.
- Pull request #22207 (`pelikhan/azure-dashboard-org-data`, head `4cd09b2c`) says it makes the native GitHub App collector "a continuously running cloud component of every hosted topology" and that this is done "rather than add scheduled Actions snapshot ingestion". It also removes Actions snapshot acquisition from hosted topologies.
- Diff evidence:
  - `server/azure/collector.bicep` is a reusable module. It deploys an always-on collector Container App (no ingress, `collect` role) and a manual backfill job that share the PostgreSQL operational queue.
  - The web app runs with `CAO_COLLECT_ADMIT_ONLY=true`, verifies collection App webhooks, and does not receive the App private key.
  - VM profiles run collection workers co-resident with `serve-hosted`.
  - `internal/topology` rejects generation unless the collection App ID, lowercase SHA-256 `nativeInventoryDigest`, `owner/name` control repository, and vault-referenced `collectorPrivateKey` are present. Container Apps also requires an immutable `collectorImage`.
  - Hosted bundles set `CAO_COLLECT_WINDOW_DAYS=7`.
  - The snapshot-ingestion topology node, `server/azure/ingestion.bicep`, `empty-ingest-task.yaml`, `empty-data/`, and the Dockerfile ingest stages are deleted.
  - Requirements that set `features.acquisition` are rejected with a migration error.
  - Local `cao-dashboard ingest --source`, `gh cao dashboard`, the Kubernetes local snapshot profile, and server `CAO_EXTERNAL_INGESTION` are preserved.

## Decision

1. Every generated hosted topology (`azure-container-apps`, `minimal-azure`, `single-vm`, `full-azure`) uses continuous native GitHub App collection as its only acquisition path. Actions snapshot ingestion is not a hosted option.
2. In Container Apps, the always-on `collect` role is separate from the internet-facing web process. The web process is admission-only and verifies collection App webhooks. Only collector identities receive the runtime URL and App key from Key Vault.
3. VM profiles run collection workers co-resident with `serve-hosted`.
4. Generation fails closed, with no snapshot fallback, when the collection App ID, inventory digest, control repository, vault-referenced key, or (Container Apps) collector image is missing.
5. Hosted discovery is windowed to seven days of run history. The server-side window limit is unchanged.
6. The collection App's installations bound reach. The deployment grants no rollout, dispatch, or write authority, and `cao.json` remains rollout policy.
7. Activation order is: provision, pin the reviewed inventory with `cao-dashboard provision-inventory`, enable the runtime, point the App webhook at the `githubAppWebhookUrl` output, then verify `/api/admin/collection/status`.

## Alternatives Considered

- **Scheduled Actions snapshot ingestion (issue #22205, option 2).** Not chosen. The pull request author rejected the issue's proposed scheduled-snapshot solution during review: the hosted service should run continuously in the cloud rather than wait for a scheduled snapshot. The repository also has no producer for such a path. `ARCHITECTURE.md` states that no Actions workflow publishes a snapshot artifact, and the `cao-activity.yml` workflow described by the earlier ADR is no longer in the tree. A scheduled path would therefore need a new publisher plus the image rebuild or dataset step that left v0.3.3 hosted dashboards empty. It would also keep the discovery-cost and freshness bounds that the earlier ADR records for scheduled acquisition.
- **Keep the per-topology choice, with snapshot ingestion as a selectable hosted option (status quo).** Not chosen. The author chose to default to continuous collection, as new Container Apps bundles do, and directed that hosted Actions snapshot ingestion (`features.acquisition: actions`) be deleted rather than kept as an option. With no snapshot producer, a selectable snapshot profile would let generation produce a hosted dashboard that shows only empty evidence. The Actions-free local paths (`gh cao dashboard` and `cao-dashboard ingest --source`) remain for operators without hosted infrastructure.
- **A configurable or longer hosted history window.** Not chosen. The author fixed the hosted history window at seven days. Container Apps bundles pass `collectionWindowDays: 7` to both the collector app and the backfill job, and the compact VM runbook sets `CAO_COLLECT_WINDOW_DAYS=7`, so hosted bundles do not expose a longer window.

## Consequences

**Positive:**

- Hosted dashboards stay current from webhook-admitted collection. Operators no longer need a snapshot publication step, a dataset build, or an image rebuild to refresh data.
- Generation fails closed. Missing inputs stop generation rather than producing a hosted dashboard that silently shows empty evidence.
- The internet-facing web process never holds the collection App private key.
- Reach is bounded by the collection App's installations. The deployment grants no rollout, dispatch, or write authority.

**Negative and operational:**

- Container Apps gains an always-on collector container. Snapshot-only deployments did not carry this runtime cost.
- Activation requires a reviewed inventory pinned by digest before the runtime is enabled. Operators must follow four ordered steps.
- Hosted deployments ingest only the last seven days of run history. The manual backfill job repopulates within the same window after a cold start; it does not reach older history.
- This is a breaking change for existing requirements that set `features.acquisition`. They are rejected and must be edited.
- **Divergence from the earlier ADR.** `adr/server-webhook-driven-ingestion.md` §1 says the Actions profile "remains the default" and that a deployment without collector configuration "behaves exactly as it does today". For hosted topologies this pull request removes that default. That section now carries a note that, for hosted topologies, it is superseded by this ADR.
- The offline bundle and local tests do not establish real Azure, managed-identity, or webhook acceptance. The pull request states that the local `npm run check` unit failures are environmental.
- The collection App's read-only permissions are documented from its subscribed events but are not enforced in server code.
