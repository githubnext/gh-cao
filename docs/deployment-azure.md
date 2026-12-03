---
title: Deploying the dashboard to Azure
description: Prepare a review-only Azure Container Apps deployment bundle for the hosted Go dashboard and private PostgreSQL.
---

Azure Container Apps is the supported Azure hosting path. Azure Functions
runtime, deployment commands, receipts and the local Core Tools harness are
retired. There is no native Azure apply command or replacement deployment
automation.

> [!WARNING]
> The templates are an experimental review baseline, not production acceptance.
> Complete your organization's security, privacy, network, load, cost,
> monitoring, backup, incident-response and rollback reviews before live use.

## Prepare an offline review bundle

Install the native CAO CLI and the official standalone
[Bicep CLI](https://learn.microsoft.com/azure/azure-resource-manager/bicep/install)
on `PATH`, then:

```sh
gh cao deploy init --deployment azure-container-apps --out /private/operator/containers.yaml
# Replace sample identities, networks, image references and secret names.
gh cao deploy generate --config /private/operator/containers.yaml \
  --out /private/operator/containers-plan
gh cao deploy check /private/operator/containers-plan
```

Generation compiles the emitted Bicep and produces a hash-bound review bundle
with dependency diagrams, architecture checks, parameter references and an
operator runbook. These commands do not call Azure, create resources, grant
credentials, install GitHub Apps or verify live prerequisites. Operators
separately review and execute the Container Apps templates. See
[deployment bundle generation](deployment-topology.md#azure-container-apps)
for the complete parameter and activation contract.

## Azure resources and boundaries

| Resource | Responsibility |
| --- | --- |
| Container Apps Consumption environment and one hosted Go replica | Managed HTTPS ingress; built dashboard, GitHub OAuth, query API and revision events on one origin |
| Private PostgreSQL Flexible Server | Canonical dashboard data and separately owned PostgreSQL operational state |
| Separate manual provisioning and ingestion jobs | Privileged schema provisioning isolated from runtime-only evidence ingestion |
| Key Vault and managed identities | Scoped secret resolution; no secret values in reviewed policy, parameters, logs or browser payloads |
| Azure Container Registry | Operator-approved, immutable dashboard, provisioning and ingestion images |
| VNet, delegated subnets and private DNS | Private database connectivity with separately verified ingress proxy peers |
| Log Analytics | Container logs, not canonical data or evidence of application telemetry delivery |

The base profile uses public OAuth ingress and explicitly selected verified
snapshots. It provisions neither Redis nor Application Insights. Optional
session-lake and webhook-gateway infrastructure remains separately selected
and staged; it grants no runtime activation or broader authority. The base
profile does not support in-process collector acquisition, OTLP or base ADX analytics.
Unsupported feature combinations fail closed.

For real organization activity, use the supported
[scheduled snapshot refresh](#scheduled-snapshot-refresh) below. Collection runs
on a private operator-managed runner, not in the web container.

Keep GitHub user/organization/team authorization explicit. The browser never
receives database credentials or GitHub tokens and never falls back to Pages,
static operational shards or IndexedDB when hosted services fail. Keep the
dashboard and OAuth on the same origin. Configure independently verified
ingress proxy CIDRs, including Azure's reserved workload-profile ranges where
applicable; do not treat sample CIDRs or forwarded headers as proof of trusted
peers.

## Operator-run activation

Follow the generated runbook for the exact reviewed configuration:

1. Review instance-owned policy, OAuth registration and allowlists, secret
   references, private networking, retention and immutable image references.
   The dashboard image must contain the reviewed `cao.json` with
   `target.module: container`, `target.replicas: 1` and
   `operational-store.backend: postgres`.
2. Bootstrap ACR and prepare approved images independently. Deploy reviewed
   infrastructure with `runtimeEnabled: false`, the default; this stages
   infrastructure and manual job definitions without creating the web app.
3. Run privileged database provisioning to successful completion, then run
   runtime-only ingestion with an explicitly verified operational snapshot or
   explicit empty evidence. Neither ARM dependencies nor bundle checks run or
   verify these jobs. Do not silently substitute empty or synthetic demo data.
4. Only after independent job verification, regenerate and approve a bundle
   with `runtimeEnabled: true`, then deploy it explicitly.
5. Verify configured image digests, the registered OAuth callback, allowed and
   denied sign-in, same-origin API behavior, readiness, trusted proxy handling
   and revision-stream reconnection. TCP platform probes prove listener
   availability only.

Keep schema-owner credentials out of the web runtime and ingestion job.
Provisioning, acquisition enrollment and CAO rollout authority are separate:
infrastructure credentials and a successful deployment never authorize new
repositories, operations, safe outputs or live mode.

## Scheduled snapshot refresh

This is the supported real-data path for this profile: **collect → export a
verified snapshot → build a private ingestion image → run the ingestion job**.
It does not require an Actions snapshot publisher, a hosted export endpoint,
or `CAO_COLLECT_APP_ID` / `CAO_COLLECT_NATIVE` in the Azure web app. Keep those
collector settings unset. The web app keeps `CAO_EXTERNAL_INGESTION=true` and
observes committed PostgreSQL revisions without restarting. Keep the topology's
`features.acquisition: actions` selection: this names the existing snapshot
profile, not a requirement for an Actions snapshot publisher.

Use a `gh cao` release whose `dashboard collect --help` includes `--snapshot-dir`;
v0.3.3 and v0.3.4 do not include this export option. Pin the CLI, Azure asset
bundle and policy to a reviewed compatible revision. Existing deployments may
keep their infrastructure, but must review compatible images/schema before
upgrading. Do not mix a newer snapshot schema with an older ingestion binary.

### Scope, credentials and runner

1. Review an exact repository list from the control repository's enrollment.
   For example, collect `msr-central/service-a` and `msr-central/service-b`
   only if both are enrolled and approved for evidence acquisition. An OAuth
   organization allowlist controls dashboard **viewers**, not acquisition.
   `--repo` does not read CAO enrollment or discover an organization; the
   operator must reconcile the list when enrollment changes.
2. Authenticate GitHub CLI on a private runner with read access to those exact
   repositories, including Actions runs/artifacts and repository contents.
   Use an approved selected-repository read App installation token or suitable
   fine-grained PAT, supplied by the runner's secret manager as `GH_TOKEN`.
   Renew expiring tokens before each pass. No write App is needed. Dashboard
   OAuth credentials do not grant collection access; an App ID alone is not a
   GitHub CLI credential. See [authentication profiles](control-plane-authentication.md).
3. Install the pinned CAO CLI, compatible gh-aw, Docker with Buildx, Azure CLI,
   `jq`, and `flock`. Allow GitHub API/artifact access, approved image feeds,
   and Azure management/ACR access. Use a persistent private state directory
   and Docker-managed local PostgreSQL, separate from Azure's database.
   Do not set `CAO_POSTGRES_URL` to the hosted database on this runner.
   The Buildx builder must emit `containerimage.digest` on push; use a reviewed
   `docker-container` builder if your default driver does not.
4. Give its Azure identity only the reviewed ACR push and ingestion-job
   read/update/start/execution-read permissions. Use workload identity or
   another approved Azure login. The runner needs neither hosted PostgreSQL
   credentials nor schema-owner, vault-admin or subscription-owner rights.
   The existing ingestion identity continues resolving only the runtime
   PostgreSQL URL through Key Vault.

The CLI accepts at most **20 explicit repositories**. A pass processes one
repository in round-robin order and reuses history checkpoints in the same
cache. With N repositories and a 15-minute schedule, a full rotation takes at
least N × 15 minutes, plus runtime and quota deferrals. Choose a cadence that
meets your freshness objective; initial population takes multiple passes.
Coverage remains explicitly partial even after a successful pass. This is
bounded gh-aw activity collection, not an exhaustive organization audit.
Do not split a larger fleet into snapshots that alternately replace the same
hosted namespace: snapshot ingestion is full replacement, not a union.

### One refresh cycle

After provisioning and initial activation, put the following sequence in an
operator-owned Bash job, for example `/private/operator/refresh-dashboard.sh`.
Replace the sample repository names and configure the required environment
variables through the runner. `CAO_AZURE_ASSETS` is the absolute directory of
the verified, unpacked Azure release bundle; `CAO_POLICY_CONTEXT` contains the
reviewed `cao.json` and `cao.azure.json`. The image repository must be in the
deployment's existing private ACR. `CAO_IMAGE_REVIEW` must name your existing
executable image-assurance gate: it receives the immutable image reference and
cycle directory, verifies the approved provenance, scan/SBOM and policy, and
exits nonzero on rejection. Configure it before scheduling; the example does
not supply or bypass that approval. Never enable shell tracing or log tokens.

```bash
set -euo pipefail
umask 077
: "${CAO_REFRESH_STATE:?private persistent directory}"
: "${CAO_AZURE_ASSETS:?verified Azure build context}"
: "${CAO_POLICY_CONTEXT:?reviewed policy build context}"
: "${CAO_ACR_NAME:?existing registry name}"
: "${CAO_INGEST_IMAGE:?registry.azurecr.io/cao-ingest}"
: "${CAO_AZURE_SUBSCRIPTION:?reviewed subscription ID}"
: "${CAO_AZURE_RESOURCE_GROUP:?existing resource group}"
: "${CAO_INGEST_JOB:?ingestionJobName from the deployment outputs}"
: "${CAO_SOURCE_REVISION:?full source SHA matching the Azure bundle}"
: "${CAO_IMAGE_REVIEW:?absolute path to the approved executable image gate}"
unset CAO_POSTGRES_URL
mkdir -p "$CAO_REFRESH_STATE"
cycle=$(mktemp -d "$CAO_REFRESH_STATE/refresh.XXXXXXXX")

# Refuse overlap, including an execution left running after a runner crash.
active=$(az containerapp job execution list \
  --subscription "$CAO_AZURE_SUBSCRIPTION" \
  --resource-group "$CAO_AZURE_RESOURCE_GROUP" --name "$CAO_INGEST_JOB" \
  --query "[?properties.status!='Succeeded' && properties.status!='Failed' && properties.status!='Stopped' && properties.status!='Degraded'] | length(@)" \
  --output tsv)
test "$active" = 0

gh cao dashboard collect \
  --repo msr-central/service-a --repo msr-central/service-b \
  --cache-dir "$CAO_REFRESH_STATE/cache" --container-engine docker \
  --window 168h --count 200 --timeout 30m \
  --snapshot-dir "$cycle/snapshot" --json > "$cycle/collection.json"

az acr login --subscription "$CAO_AZURE_SUBSCRIPTION" \
  --name "$CAO_ACR_NAME" --output none
docker buildx build "$CAO_AZURE_ASSETS" \
  --file "$CAO_AZURE_ASSETS/server/Dockerfile" \
  --target azure-ingest-runtime \
  --build-context "cao-policy=$CAO_POLICY_CONTEXT" \
  --build-context "cao-ingest-source=$cycle/snapshot" \
  --build-arg CAO_PROFILE=cao.azure.json \
  --build-arg "REVISION=$CAO_SOURCE_REVISION" \
  --tag "$CAO_INGEST_IMAGE:$(basename "$cycle")" \
  --metadata-file "$cycle/image.json" --push
digest=$(jq -er '."containerimage.digest" | select(test("^sha256:[0-9a-f]{64}$"))' \
  "$cycle/image.json")
image="$CAO_INGEST_IMAGE@$digest"

"$CAO_IMAGE_REVIEW" "$image" "$cycle"
az containerapp job update --subscription "$CAO_AZURE_SUBSCRIPTION" \
  --resource-group "$CAO_AZURE_RESOURCE_GROUP" \
  --name "$CAO_INGEST_JOB" --container-name ingest --image "$image" --output none
execution=$(az containerapp job start \
  --subscription "$CAO_AZURE_SUBSCRIPTION" \
  --resource-group "$CAO_AZURE_RESOURCE_GROUP" --name "$CAO_INGEST_JOB" \
  --query name --output tsv)
test -n "$execution"
printf '%s\n' "$execution" > "$cycle/execution.txt"

# Starting a job is not success. Bound waiting and retain the exact execution.
for attempt in {1..480}; do
  status=$(az containerapp job execution show \
    --subscription "$CAO_AZURE_SUBSCRIPTION" \
    --resource-group "$CAO_AZURE_RESOURCE_GROUP" \
    --name "$CAO_INGEST_JOB" --job-execution-name "$execution" \
    --query properties.status --output tsv)
  case "$status" in
    Succeeded) exit 0 ;;
    Failed|Stopped|Degraded) exit 1 ;;
  esac
  sleep 15
done
exit 1
```

`--snapshot-dir` must name a new directory outside the cache. It exports
`payload-hashes.json`, inventory, normalized JSONL shards and any run bundle,
not the cache's PostgreSQL files, credentials, raw logs or private checkpoints.
It verifies checksums before publishing the directory; failed collection or
export stops the cycle before image build. **Never pass the cache itself as
`cao-ingest-source`**, or use it as the Docker build context. The exported
evidence and resulting image are still sensitive: keep snapshots, image layers,
build caches, collection reports and execution logs private and retention-bounded.

### Schedule, verification and recovery

For example, invoke the reviewed job every 15 minutes from the same private
Linux runner, after creating the state directory with owner-only permissions:

```cron
*/15 * * * * flock -n /private/operator/state/refresh.lock /bin/bash /private/operator/refresh-dashboard.sh >> /private/operator/state/refresh.log 2>&1
```

Supply the environment and short-lived credentials through your scheduler;
cron does not inherit an interactive login. Serialize the **whole cycle**, not
just collection. Keep one scheduler/writer per deployment; the local lock
does not coordinate multiple machines. Alert on failures, skipped cycles,
stale observations, partial/rate-limited coverage and timeouts. Do not regard
an empty dashboard, readiness, or a successful image build as fresh data.
Verify the exact job execution succeeded, the deployed digest matches the
recorded digest, and an authenticated dashboard shows the expected repository
scope, recent known run IDs, observation times and a new revision.

Each snapshot replaces the hosted namespace. Preserve the last successful
snapshot/image and review rollback against retention and schema compatibility.
An ingestion error must not trigger an empty-image fallback. Inspect the exact
execution before retrying; after a timeout, wait for or explicitly stop the
outstanding execution before another refresh. Reuse the collection cache to
resume bounded acquisition, but use a fresh export directory and image digest
for every retry. Never rerun privileged schema provisioning as a refresh step.
Record each approved digest in the deployment's `ingestionImage` configuration
and regenerate/check its offline bundle before the next infrastructure apply,
so a later deployment cannot silently restore the initial empty image.
Enrollment removal requires a reviewed scope/cache transition and verification
that removed repositories are absent after replacement, not merely loss of a
credential. Retain per-cycle manifest, source/policy revision, collection
report, image assurance/digest and exact execution outcome as private evidence.

## Acceptance and maintenance

Bundle generation and offline checks are not live Azure acceptance, production
image assurance, backup evidence, OAuth validation or proof of backend parity.
Retain independently reviewed source/image provenance, scan and SBOM results,
deployed digest observations, job outcomes and tenant-specific operational
evidence. The retired Functions deployment receipt and release-evidence receipt
option are not part of this path.

Review database backup/restore, secret rotation, cleanup-debt draining, log
redaction, cost and rollback with the actual tenant and GitHub organization.
One minimum replica, ACR, Key Vault, PostgreSQL and logs incur costs; this is
not scale-to-zero. Private archives require their own persistent single-owner
publisher and real destination acceptance; an ephemeral container filesystem
is not a durable spool.

For local development use the existing Go/PostgreSQL server and an explicitly
acquired operational snapshot; no Azure Functions emulator, Azurite/Core Tools
harness or simulated native Azure install journey is maintained. See the
[deployment overview](deployment.md) and
[server guide](https://github.com/githubnext/gh-cao/blob/main/server/README.md).
