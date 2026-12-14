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

Install the native CAO CLI, the [Aspire CLI](https://aspire.dev/get-started/install-cli/)
17.0.0 and the official standalone
[Bicep CLI](https://learn.microsoft.com/azure/azure-resource-manager/bicep/install)
on `PATH`. Run generation from a gh-cao checkout, or pass `--apphost` pointing
at `server/aspire/apphost.go` in an extracted `cao-azure` release asset:

```sh
gh cao deploy init --deployment azure-container-apps --out /private/operator/containers.yaml
# Replace sample identities, networks, secret names and PostgreSQL secret versions.
gh cao deploy generate --config /private/operator/containers.yaml \
  --out /private/operator/containers-plan
gh cao deploy check /private/operator/containers-plan
```

Generation runs `aspire publish` on the Aspire AppHost, composes the unmodified
infrastructure and workload templates in `deploy.bicep`, and compiles the
result. It produces a hash-bound review bundle
with dependency diagrams, architecture checks, parameter references and an
operator runbook. These commands do not call Azure, create resources, grant
credentials, install GitHub Apps or verify live prerequisites. Operators
separately review and execute the Container Apps templates. See
[deployment bundle generation](deployment-topology.md#azure-container-apps)
for the complete parameter and activation contract.

## Azure resources and boundaries

| Resource | Responsibility |
| --- | --- |
| Container Apps Consumption environment with one minimum Go replica | Managed HTTPS ingress; built dashboard, GitHub OAuth, query API and revision events on one origin |
| Private PostgreSQL Flexible Server | Canonical dashboard data and separately owned PostgreSQL operational state |
| Separate manual provisioning job | Privileged schema provisioning isolated from the runtime |
| Always-on collector app and manual backfill job | Continuous native collection from a read-only GitHub App; the web app only admits its signed webhooks |
| Key Vault and managed identities | Direct HTTPS secret resolution via `Key Vault Secrets User` RBAC (`CAO_SECRET_VAULT_URL` / `*_KEY_VAULT_SECRET_URL`); no secret values in container env vars, policy, parameters, logs or browser payloads |
| Azure Container Registry | Operator-approved, immutable dashboard, provisioning and collector images |
| VNet, delegated subnets and private DNS | Private database connectivity with separately verified ingress proxy peers |
| Log Analytics | Container logs, not canonical data or evidence of application telemetry delivery |

The base profile uses public OAuth ingress and continuous native collection,
the only hosted acquisition path. The collector runs as its own
always-on Container App with one minimum replica, sharing the PostgreSQL
operational queue with the dashboard, so the hosted dashboard stays current
without scheduled Actions snapshots. Its reach is the collection App's
installations and the last 7 days of run history; it never widens CAO rollout policy.
Actions snapshot ingestion is not a hosted option, and requirements that still
set `features.acquisition` are rejected. The profile provisions neither Redis nor Application Insights.
Optional session-lake and webhook-gateway infrastructure remains separately
selected and staged; it grants no runtime activation or broader authority. The
base profile does not support OTLP or base ADX analytics. Unsupported feature
combinations fail closed.

The Aspire publish model enables the environment dashboard but does not
explicitly configure OTLP endpoints or protocols for the dashboard or collector
apps. Whether a deployed Container Apps environment injects OTLP settings has
not been verified; inspect the deployed environment separately. The Go server
supports OTLP/gRPC and OTLP/HTTP with protobuf, but enabling the environment
dashboard does not establish telemetry delivery.

Keep GitHub user/organization/team authorization explicit. The Aspire publish
model sets `CAO_GITHUB_ACCOUNT_SELECTION_FIRST=true`, so unauthenticated
visitors land on CAO's account selection page before GitHub sign-in. Without
it, GitHub can show a 404 to an account that cannot see the App. The browser
never receives database credentials or GitHub tokens and never falls back to Pages,
static operational shards or IndexedDB when hosted services fail. Keep the
dashboard and OAuth on the same origin. Configure independently verified
ingress proxy CIDRs, including Azure's reserved workload-profile ranges where
applicable; do not treat sample CIDRs or forwarded headers as proof of trusted
peers.

## Operator-run activation

Follow the generated runbook for the exact reviewed configuration:

1. Review instance-owned policy, OAuth registration and allowlists, secret
   references, private networking, retention and immutable image references.
   The dashboard and collector images must contain the reviewed `cao.json`
   with `target.module: container` and
   `operational-store.backend: postgres`. Create the read-only collection
   GitHub App and store its private key in the input vault.
2. Review what-if and deploy `deploy.bicep` with the reviewed `principalId`
   and `parameters.json`. The default `infrastructure` phase bootstraps ACR
   without deploying apps or jobs. Build and push the approved images, then
   use the `provisioning` phase with the provisioning image repository and
   SHA-256 digest to deploy the manual job definition. Use the same reviewed
   bundle across phases so its pinned PostgreSQL secret versions cannot drift.
3. Run privileged database provisioning to successful completion, then pin
   the reviewed source inventory with `cao-dashboard provision-inventory`
   using the bundle's `nativeInventoryDigest`. For a campaign-bearing inventory,
   produce it from the exact committed control-repository revision with the Go
   `cao-dashboard build-inventory` command described in
   [hosted campaign rollout](rollout-and-routing.md#hosted-deployments). Pass
   its digest into the reviewed bundle and provision the same inventory file;
   neither ARM dependencies nor bundle checks run or verify these steps. Do
   not silently substitute empty or synthetic demo data.
4. Only after independent verification, review and deploy the `runtime` phase
   with the dashboard and collector image digests. It deploys the
   web app, the always-on collector and the manual backfill job. The web and
   collector apps each have one minimum replica and can scale out. Point the
   collection App webhook at the deployed dashboard. Selecting an earlier
   phase later does not stop or remove previously deployed workloads.
5. Verify configured image digests, the registered OAuth callback, allowed and
   denied sign-in, same-origin API behavior, readiness, trusted proxy handling
   and revision-stream reconnection. With collection, also verify webhook
   admission and `/api/admin/collection/status` progress. Platform probes
   use a health listener on port 8081 mapped only inside the Container Apps environment:
   `/startupz` and `/livez` prove the process serves HTTP, and `/readyz`
   returns the redacted database health. The public port enforces the
   trusted proxy, host and HTTPS policy, which direct pod probes can't meet.
6. Schedule separate database maintenance jobs; the generated bundle does
   not create them. Run canonical maintenance at least daily under the owner
   credential, not a runtime service, using the same retention settings as
   the runtime:

   ```sh
   cao-dashboard database maintain --store canonical --namespace azure-dashboard
   ```

   In a different restricted job, use the retention-role credential, not the
   owner credential, and schedule enough bounded invocations for the audit
   event rate:

   ```sh
   cao-dashboard database retain-audit --store operational --namespace azure-dashboard-operational
   ```

   See
   [PostgreSQL scheduled maintenance](https://github.com/githubnext/gh-cao/blob/main/server/POSTGRES.md#separate-scheduled-maintenance)
   for connection, retention and legal-hold requirements.

Keep schema-owner credentials out of the web runtime and collector, and keep the collection App private key out of the web runtime.
Provisioning, acquisition enrollment and CAO rollout authority are separate:
infrastructure credentials and a successful deployment never authorize new
repositories, operations, safe outputs or live mode.

## Teardown of v0.4.0 private networking

For a v0.4.0 Container Apps deployment, deleting the resource group directly
can time out while the environment's service association link and subnet NAT
associations remain. Use the following operator-run order instead; allow about
30 minutes or longer, mostly for Azure to release the environment subnet.
Later bundles may have a different topology, so inspect the actual resources
and their dependencies rather than assuming this layout.

> [!WARNING]
> This permanently deletes the deployment and, in the final step, **every
> resource in the selected resource group**, including PostgreSQL data. Verify
> the subscription, resource group and resource IDs, retain any required
> backups and evidence, and obtain approval before proceeding. Do not delete a
> shared resource group. Separately review external resources, credentials,
> retention and soft-delete or purge policies; deleting the group does not
> necessarily remove those.

1. Select the intended subscription and inspect the deployment's Container
   Apps, jobs, environment, VNet and subnets. Replace the placeholders below
   with the actual names from the deployed resources:

   ```sh
   az account set --subscription "<subscription-id>"
   az account show --output table
   az containerapp list --resource-group "<resource-group>" --output table
   az containerapp job list --resource-group "<resource-group>" --output table
   az containerapp env list --resource-group "<resource-group>" --output table
   az network vnet list --resource-group "<resource-group>" --output table
   az network vnet subnet list --resource-group "<resource-group>" \
     --vnet-name "<vnet>" --output json
   ```

2. Delete each app and job belonging to the environment, then delete the
   environment. Use the exact resource IDs after verifying ownership, including
   any dependent workloads outside the group. Repeat the first two commands
   for each applicable resource; do not delete unrelated workloads.

   ```sh
   az containerapp delete --ids "<container-app-resource-id>" --yes
   az containerapp job delete --ids "<container-app-job-resource-id>" --yes
   az containerapp env delete --ids "<environment-resource-id>" --yes
   ```

3. Wait for Azure to remove the **Container Apps environment subnet's**
   service association link. Repeat this inspection until
   `serviceAssociationLinks` is absent, `null` or an empty array; a failed
   command is not evidence that the link has cleared. Do not proceed while a
   link remains. The v0.4.0 PostgreSQL delegated subnet's link can remain
   until the resource group is deleted, so do not wait for that link.

   ```sh
   az network vnet subnet show --resource-group "<resource-group>" \
     --vnet-name "<vnet>" --name "<container-apps-subnet>" \
     --query '{name:name,serviceAssociationLinks:serviceAssociationLinks}' --output json
   ```

4. Inspect the subnet list again and detach the NAT gateway from **each**
   subnet in this deployment to which it is attached. Repeat the following
   for each such subnet, then verify the associations are gone with the subnet
   list command above:

   ```sh
   az network vnet subnet update --resource-group "<resource-group>" \
     --vnet-name "<vnet>" --name "<subnet-with-nat>" --nat-gateway null
   ```

5. Once the environment subnet link has cleared and the NAT associations
   have been removed, delete the dedicated resource group and wait for the
   command to finish:

   ```sh
   az group delete --name "<resource-group>" --yes
   ```

If a step fails or Azure does not release the link, stop and investigate the
Azure error and remaining dependencies before retrying. Do not treat a timeout
or an unsuccessful inspection as successful cleanup.

## Acceptance and maintenance

Bundle generation and offline checks are not live Azure acceptance, production
image assurance, backup evidence, OAuth validation or proof of backend parity.
Retain independently reviewed source/image provenance, scan and SBOM results,
deployed digest observations, job outcomes and tenant-specific operational
evidence. The retired Functions deployment receipt and release-evidence receipt
option are not part of this path.

Review database backup/restore, secret rotation, cleanup-debt draining, log
redaction, cost and rollback with the actual tenant and GitHub organization.
Alert on missed or failed canonical maintenance runs and repair partitions
before the 14-day runway is exhausted. Alert on audit-retention job failures
and backlog.
One minimum replica, ACR, Key Vault, PostgreSQL and logs incur costs; this is
not scale-to-zero. Private archives require their own persistent single-owner
publisher and real destination acceptance; an ephemeral container filesystem
is not a durable spool.

For local development use the existing Go/PostgreSQL server and an explicitly
acquired operational snapshot; no Azure Functions emulator, Core Tools harness
or simulated native Azure install journey is maintained. The only local Azure
emulators are the on-demand Azurite (`storage`) and Kusto (`kusto`) resources in
the Aspire AppHost. They run the session archive Blob and ADX adapter tests only
and never point the server at an emulator; see
[Local Azure emulation](aspire.md#local-azure-emulation). See the
[deployment overview](deployment.md) and
[server guide](https://github.com/githubnext/gh-cao/blob/main/server/README.md).
