---
title: Actions artifacts and the Pages demo
description: Keep operational evidence in bounded Actions artifacts and publish only the synthetic enterprise demo to GitHub Pages.
---

> [!WARNING]
> **Experimental:** Workflow names, payload layouts, and interfaces can change. Review evidence access, retention, and deployment boundaries before using real data.

## About the Actions and Pages boundaries

GitHub Actions runs the control plane and collects operational evidence.
It is not a real-data Pages hosting option:

1. No Actions workflow publishes an operational snapshot or dashboard
   artifact; the legacy CAO Activity and CAO Dashboard workflows are removed.
2. Production dashboards use the same-origin **Go/PostgreSQL** host. Local
   development and analysis use the same Go server with a provisioned
   **PostgreSQL** namespace; `gh cao dashboard` collects evidence natively.
3. The catalog's **Documentation Pages** workflow builds documentation and a
   **Synthetic enterprise demo**. It never downloads operational artifacts.

The demo exercises the production canonical pipeline, Dashboard Language
queries, and shared views through a browser Web Worker and IndexedDB.
It has no live services and is not evidence about any control repository.
See [Deployment options](deployment.md) for operational hosting.

## Choosing a credential profile

Collection credentials are independent of dashboard hosting. Choose the
least-privilege profile that can read the evidence you need. Installing
monitoring does not enable campaigns or grant target-write access.

| Profile | Best for | Credentials | Limitations |
| --- | --- | --- | --- |
| [Built-in workflow token](authentication.md#public-only-monitoring-quickstart) | Monitor the control repository and confirmed public remote targets | Actions `GITHUB_TOKEN`; no App/PAT setup | Remote scope must be explicitly public-only; restricted evidence remains partial. No cross-repository writes. |
| [GitHub Apps](control-plane-authentication.md#configure-private-github-apps) | Durable private/internal and cross-repository access | Separate private read and write Apps | Approved, selected-repository installations; write access remains limited to approved outputs. |
| [Fine-grained PATs](control-plane-authentication.md#configure-a-fine-grained-token) | Evaluation when suitable Apps are unavailable | Owner-scoped read/write tokens | User-bound, expiring, manually rotated, API-limited; tokens from the same user share quota. |

Explicit App and PAT modes fail closed when selected credentials or mappings
are missing. They do not silently switch profiles. See
[runtime credential selection](authentication.md#runtime-credential-selection).

## Preparing operational evidence

Complete [Set Up CAO](setup-quickstarts.md), review exact collection scope and
authentication, and publish reviewed monitoring files. Setup does not configure
Pages or ask for public-publication consent. Keep a private control repository
when evidence is non-public.

Failed or cancelled collection does not publish an invalid replacement.
Capacity-limited collection may publish explicitly partial coverage; missing
selected credentials, failed visibility checks, or invalid data remain failures.
Partial coverage is not proof that remote repositories have no activity.

### Reading a snapshot locally

Collect and serve real evidence with a managed local PostgreSQL database:

```bash
gh cao dashboard --repo OWNER/REPO
```

For an explicitly configured snapshot, download it and serve it from a catalog
checkout:

```bash
gh cao download --url https://SNAPSHOT-HOST/payload-hashes.json
npm run dashboard:local -- --source ../.cao --postgres-url "$CAO_POSTGRES_URL"
```

Relative Go paths resolve from `server/`. The selected snapshot is served read-only. For native CLI queries,
use `gh cao query --postgres-url "$CAO_POSTGRES_URL" ...`.

For recurring Azure Container Apps ingestion, use the
[scheduled snapshot refresh runbook](deployment-azure.md#scheduled-snapshot-refresh).
It collects an explicit repository list on a private operator-managed runner,
exports a verified snapshot with `gh cao dashboard collect --snapshot-dir`,
and runs the existing runtime-only ingestion job. It does not restore an
Actions snapshot publisher or publish real data to Pages.

If an operator already provides a trusted operational payload location,
`DASHBOARD_DATA_URL` or `gh cao download --url` must name its
`payload-hashes.json` directly. There is no default Pages source, directory
discovery, or implied hosted export endpoint. See
[Download and query a snapshot](dashboard-data-ingestion.md#use-local-postgresql).

## Building the synthetic Pages demo

```bash
npm run dashboard:pages:build
npm run dashboard:pages -- --base-path /gh-cao/
```

The builder publishes the dashboard and synthesizer without pregenerating sample
inventory or run/detail files. The browser data worker generates raw synthetic
enterprise samples on demand, using production normalization and canonical
IndexedDB ingestion in bounded batches. Compatible completed browser samples
are reused within the same UTC day; interrupted samples resume from committed
batches. A new day or incompatible generator/schema resets only the scoped demo
database and regenerates the sample, avoiding stale activity and outcomes.
The builder accepts no real-data input option.
The output includes no SQLite snapshot or operational agent summary. A
declarative **Synthetic enterprise demo** callout identifies the sample, and
the demo source namespace remains under `demo-data/`, not a root manifest. Browser storage keys use
the `synthetic-demo` suffix and service-worker caches use `demo`.
New data URLs prevent old same-origin service-worker caches from returning
previous real-data payloads.

The enterprise sample includes 1,000 repositories, three campaigns, and 4,000
installed agentic workflows across all repositories, with a reproducible
probabilistic allocation of exactly 5,000 runs spanning three weeks. Log-normal
repository activity rates produce a busy minority while reserving at least one run
per repository. Fleet inventory is ingested first, then seeded, activity-weighted
sampling interleaves runs without replacement. Randomly positioned coverage
reservations put every repository into the first 3,000 runs, while busier
repositories can recur naturally in partial results.
Repository-specific activity rates, weekday/weekend seasonality and
bursty Poisson run arrivals produce quiet periods and busy services. Each
repository/workflow pair has persistent activity, failure, output, acceptance,
and resolution traits. Some workflows produce no outputs over the sample
window; others produce batches of findings. Review workflows favor issues,
while repair and documentation workflows favor pull requests. Tool-call counts,
skill use and evaluation coverage vary rather than appearing once per run.
Log-normal workload complexity drives long-tailed durations, tokens and illustrative
model-relative credit costs; model selection, failures and friction depend on
that workload, with a shared two-day incident increasing failure risk.
Experiment variants are assigned independently of the day. Output resolution
and Value acceptance have variable delays, while daily backlogs reflect new
findings and accepted repairs. These are illustrative distributions, not fitted
enterprise telemetry or provider price quotations. It exercises mixed outcomes,
dispatches, models and token costs, tool and skill calls, firewall decisions,
issues and pull requests, experiments, graders/evals, accepted Value evidence,
collection deferrals, catalog updates, and synthetic repository-memory files.
All observations pass through the production adapters and canonical ingestion;
none are presenter fixtures. Missing hosted-only commands, administration, or
live telemetry remain unavailable rather than being fabricated for the demo.

`docs.yml` rebuilds the documentation and demo daily, independently of
operational collection freshness. Its deployment uses the ordinary
Pages environment and OIDC permissions; agents receive no deployment authority.
The legacy dashboard artifact workflow is removed, and there is no
`control-plane.campaigns.dashboard.deploy` setting.

This removes live-data publication and implicit acquisition paths, not the
IndexedDB, Web Worker, service-worker cache, or cross-adapter test burden.
Isolation, offline recovery, quota behavior, and query conformance still matter.

## Monitoring and retention

- Inspect collection logs for integrity and coverage failures; inspect
  Documentation Pages separately for demo failures.
- Keep operational snapshots bounded and access-controlled. They remain needed
  for authorized local analysis and hosted ingestion.
- Actions caches are evictable and artifacts expire. Neither is an archive or
  evidence of complete collection. GitHub history and retained source evidence
  remain authoritative.
- Demo build time is not operational freshness. A healthy demo says nothing
  about collection or hosted service health.

## Migrating an older Pages deployment

Updating source or stopping its old publisher does not scrub the deployed site.
Rebuild and redeploy the synthetic demo to replace current Pages artifacts, or
unpublish the old site. Review historical deployment artifacts, downloaded
copies, and any sensitive-data exposure separately.

The separate demo namespace does not use former real-data browser databases.
Those databases remain disposable but are not automatically deleted, nor are
caches outside the demo's scope. Explicitly clear affected site data when
required; do not treat a namespace change as secure erasure.

## Further reading

- [Deployment options](deployment.md)
- [CAO Activity](activity.md)
- [Data ingestion](dashboard-data-ingestion.md)
- [Monitor and recover](operations.md)
