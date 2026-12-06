---
title: Deployment bundle generator
description: Generate and check review-only Azure deployment bundles using native Go and the TOSCA standard.
---

`gh cao deploy init`, `generate` and `check` provide native Go, offline
configuration generation within the deployment command. A small YAML file
selects features and backend parameters. The solver derives its bounded component
graph from the generated **TOSCA Simple Profile 1.3** node-template requirements,
validates closure and cycles, and applies a deterministic standard-library
topological sort. It does not parse arbitrary TOSCA or cloud archives and needs
no TOSCA or graph Go library. There is no Node.js runtime, cloud call or automatic
deployment.

Container Apps generation (`azure-container-apps`, including the full-azure
example) requires the [Aspire CLI](https://aspire.dev/get-started/install-cli/) 17.0.0
and a gh-cao checkout or extracted `cao-azure` release asset that contains
`server/aspire/apphost.go` (pass it with `--apphost`; the default is
`server/aspire/apphost.go` under the current directory or Git root).
`deploy generate` runs `aspire publish` with placeholder parameter values and
`CAO_ASPIRE_DEPLOYMENT` set to `full-azure` when `sessionDataLake` is selected,
otherwise `azure-container-apps`, and places the output under `aspire/`. The
AppHost is the only source of Container Apps infrastructure. See
[Publish the Azure infrastructure](aspire.md#publish-the-azure-infrastructure).

Every generation also requires [Microsoft's official Bicep CLI](https://learn.microsoft.com/azure/azure-resource-manager/bicep/install)
on `PATH`. Every emitted `.bicep` file is compiled with
[`bicep build --no-restore --stdout`](https://learn.microsoft.com/azure/azure-resource-manager/bicep/bicep-cli#build),
using the established compiler, type checker and built-in linter. Diagnostics
are surfaced; compiler errors or a missing tool fail generation without
publishing the output folder. Validation uses a private temporary directory,
disables automatic module restore and makes no Azure calls. It does not prove
subscription permissions, regional availability or live deployment acceptance.
`init` and offline dependency/drift `check` require neither the Aspire nor the Bicep CLI.
The standalone `bicep` executable must be on `PATH`; installing only the
`az bicep` wrapper is not sufficient. No compiler is downloaded automatically.

```sh
gh cao deploy init --deployment azure-container-apps --out /private/operator/requirements.yaml
# Edit the example's identities, feature choices and references.
gh cao deploy generate --config /private/operator/requirements.yaml \
  --out /private/operator/azure-plan
gh cao deploy check /private/operator/azure-plan
```

## Deployment samples

The same input samples are shipped by the command and exercised by Go tests:

| `init --deployment` | Hosting | PostgreSQL | Additional managed services |
| --- | --- | --- | --- |
| `single-vm` | One persistent VM; hosted Go + OAuth + direct TLS | On that same VM, socket/loopback only | Existing external Key Vault; no new managed database |
| `minimal-azure` | One persistent hosted Go VM | Private Azure Flexible Server | Private DNS; existing external Key Vault |
| `azure-container-apps` | One hosted Go replica plus an always-on collector on Container Apps Consumption, managed HTTPS | Private Azure Flexible Server | ACR, target vault, provisioning/backfill jobs and Log Analytics |
| `full-azure` | Container Apps plus separate staged archive/receive/dispatch hosts | Private Azure Flexible Server | Private Blob session lake, separate lake ADX destination and gateway; activation requires independent review |

```sh
gh cao deploy init --deployment single-vm --out /private/operator/vm.yaml
gh cao deploy generate --config /private/operator/vm.yaml --out /private/operator/vm-plan
```

Samples use synthetic identities, PUBLIC test keys, documentation-only networks
and secret names. Replace them before any separately approved deployment.
Even the single-VM profile keeps hosted OAuth, persistent PostgreSQL operational
state, distinct database authorities and vault-backed credentials; it does not
silently substitute SQLite or volatile memory. VM runtime activation, disk
setup, schema bootstrap, TLS and evidence ingestion are explicit runbook steps.
Existing vaults are external prerequisites, not free or verified resources.

Every profile uses continuous native collection, the only hosted acquisition
path: a read-only GitHub App's webhooks are admitted by the hosted
dashboard and collection workers keep PostgreSQL current. Container Apps runs
the workers as a separate always-on app; VM profiles run them co-resident with
`serve-hosted`. Actions snapshot ingestion is not a hosted option, and
requirements that still set `features.acquisition` are rejected. Container Apps may additionally stage explicitly selected
archive and gateway infrastructure; the base profile does not support OTLP or
base ADX analytics.
Incompatible combinations fail rather than carrying hidden full-stack services.
These are explicitly acquired operational inputs, not
the public synthetic Pages demo. Production serves the complete Go/PostgreSQL
application on one origin; local Go/PostgreSQL uses the same views over a real
read-only snapshot. No topology uses Pages as an operational data host.

### Azure Container Apps

```sh
gh cao deploy init --deployment azure-container-apps --out /private/operator/containers.yaml
gh cao deploy generate --config /private/operator/containers.yaml \
  --out /private/operator/containers-plan
gh cao deploy check /private/operator/containers-plan
```

This profile uses a Container Apps **Consumption** environment. The
same Go `serve-hosted` process serves built assets, OAuth, server-side PostgreSQL
queries and revision events on one origin, and admits signed collection App
webhooks without holding the App key. A separate always-on collector Container
App (one minimum replica) runs the `collect` role against the same PostgreSQL
queue, and a manual backfill job handles explicit cold-start repopulation.
Private PostgreSQL, a separate privileged provisioning identity, a
runtime-only collector identity, scoped Key Vault references and
managed-identity ACR pulls remain. Log Analytics receives
container logs; Application Insights and Redis are not provisioned.

`aspire publish` builds the `server/Dockerfile` images, creates the container
registry and names the role-scoped Key Vaults, so `containerRegistryName`,
`keyVaultName`, the image references, `runtimeEnabled` and the PostgreSQL SKU
parameters are rejected. Supply `deploymentName` (the resource group name),
`location`, OAuth allowlists, administrators, explicit retention and the
collection parameters above. Seven input-vault secret references are required, including
`githubWebhookSecret` for webhook admission and `collectorPrivateKey`, which is
granted only to the collector identities. The collector windows historical
discovery to the last 7 days. The dashboard and
collector images must contain the operator's reviewed `cao.json` with `target.module: container`,
`target.replicas: 1` and `operational-store.backend: postgres`.

The fixed VNet is `10.45.0.0/16`, with separate Container Apps and PostgreSQL
delegated subnets and private database DNS. `trustedProxyCidrs` must identify
independently verified ingress peers, not clients. Azure reserves
`100.100.0.0/17`, `100.100.128.0/19`, `100.100.160.0/19` and
`100.100.192.0/19` for workload-profile environments; ingress peers have been
observed in `100.100.0.0/17`, as illustrated by the sample. See
[Azure subnet restrictions](https://learn.microsoft.com/azure/container-apps/custom-virtual-networks#restrictions-for-subnet-address-ranges).
Sample CIDRs are not live peer evidence: trust only verified ranges needed and
ensure untrusted sources cannot reach the listener from those ranges. Verify
peer behavior and spoofed-header rejection. Managed ingress requires HTTPS,
forwarding privately to HTTP port 8080. No trust bypass or alternate public
container port is provided. Verify revision-stream reconnection.

The default `runtimeEnabled: false` stages infrastructure and manual job
definitions without creating the web or collector apps. Separately bootstrap
ACR and build approved images; deploy infrastructure, run provisioning to
successful completion, then pin the reviewed inventory with
`cao-dashboard provision-inventory`. Only then regenerate and approve
a bundle with `runtimeEnabled: true` and point the collection App webhook at
the `githubAppWebhookUrl` output. ARM dependencies
do not execute or verify jobs. Follow the generated runbook for exact outputs,
OAuth callback registration, deployed digest checks and application readiness;
HTTP platform probes on the internal port 8081 establish process liveness and
redacted database health only.

This profile currently supports public OAuth ingress only.
Unsupported optional features fail closed. Azure Functions runtime, deployment
commands, receipts and local harness support are retired; there is no native
apply command. Operators execute the reviewed templates separately.
Consumption with one minimum
replica, ACR, Key Vault, PostgreSQL and logs still incur costs; this is neither
scale-to-zero nor production acceptance.

## Architecture rule checker

Generation and `deploy check` apply deterministic rules based on the validated
profile's declared capabilities and requirements. `RULES.md` and `rules.json`
are included in the hash-bound bundle; CLI output reports errors and warnings.
Strict errors block generation. Warnings record explicit tradeoffs.

Strict rules require valid Key Vault references for all required role secrets,
no literal secret parameters, hosted OAuth/allowlists, TLS 1.2+ and no public
PostgreSQL endpoint. All optional host credentials/certificates also require
vault references; the generator grants no secret access automatically.

Advisories cover public services without VNet isolation, public edge controls,
managed identity, single-VM failure domains, missing database HA, disks without
backups, vault governance/purge protection and duplicate paid ADX destinations.
They follow [Azure Well-Architected security](https://learn.microsoft.com/azure/well-architected/security/checklist),
[secret-management](https://learn.microsoft.com/azure/well-architected/security/application-secrets)
and [reliability](https://learn.microsoft.com/azure/well-architected/reliability/checklist)
guidance. Severity is this generator's policy, not a Microsoft certification.
Paid-destination tradeoffs also reference the framework's
[cost guidance](https://learn.microsoft.com/azure/well-architected/cost-optimization/checklist).

This is a bounded checker for generated CAO profiles, not a generic arbitrary
Bicep/TOSCA scanner or a live Azure assessment. It does not prove vault existence,
grants, certificate delivery, backups, actual TLS configuration or runtime
effectiveness. Existing-vault and activation prerequisites remain unverified.

The destination's parent must exist; generation never overwrites an existing
file or folder. Files are owner-only. Requirements contain non-secret
parameters and names in an existing input Key Vault, never secret values.
Only Azure is implemented; unknown backends, fields, features, parameters and
unmet requirements fail instead of silently choosing another implementation.

## Generated folder

| File | Purpose |
| --- | --- |
| `MANIFEST.md` | Mermaid architecture and resolved dependency diagrams, with credential boundaries and external/staged gates |
| `topology.yaml` | Generated TOSCA 1.3 types, requirements and service topology |
| `topology.json` | Deterministic projection of the TOSCA requirement graph and bootstrap order |
| `manifest.json` | SHA-256 bindings for the output and TOSCA graph/profile identity |
| `RULES.md`, `rules.json` | Strict architecture failures and advisory tradeoffs with Microsoft guidance |
| `requirements.yaml`, `parameters.json` | Normalized feature choices and Azure parameters with Key Vault references |
| `aspire/` | Container Apps: `aspire publish` output (`main.bicep` and modules), hash-bound in `manifest.json` |
| `*.bicep` | Compact VM profiles: byte-identical copies of the embedded baseline |
| `README.md`, `TODO.md`, `GITHUB-APPS.md` | Operator instructions, evidence gates and application configuration |
| `AGENT-MCP.md` | GitHub Actions agents' bearer-token plus OIDC flow, permissions, repository/default-branch checks and host activation limits |
| `scripts/` | Bicep validation and read-only what-if; no apply |
| `optional/`, `OPTIONAL-FEATURES.md` | Additional infrastructure and activation guidance when selected |

TOSCA is the deployment representation, not a new authorization source or ARM
scheduler. The CLI supports its generated CAO profile; it does not accept or
execute arbitrary imported TOSCA, CSARs, lifecycle operations or user scriptlets.
The dependency diagram and JSON report derive from TOSCA requirement assignments. The architecture
view additionally marks optional trust flows and external activation gates;
these reference paths do not add enabled resources or capabilities.

### GitHub Actions agents and MCP

Every manifest includes the optional Actions agent -> OIDC issuer -> hosted MCP
path. The current hosted contract requires **both** `Authorization: Bearer
GITHUB_TOKEN` and `X-GitHub-OIDC-Token`. Mint provenance with `id-token: write`
for audience `https://cao.githubnext.com`; the job token needs Actions,
contents, issues and pull-request read permissions.

`AGENT-MCP.md` documents the exact issuer, signature/time validation, live
repository identity/default-branch and permission probes, runner connectivity,
read-only scope and rejection tests. Short-lived job credentials stay in
process memory/environment, not bootstrap secret files or vaults.

Compatible `serve-hosted` deployments must separately opt in with
`--mcp-enabled` and `CAO_MCP_ACTIONS_REPOSITORY`. A generated topology or
diagram does not enable MCP. MCP grants no admission, token-broker, dispatch
or write authority.

## Feature choices

```yaml
version: 1
backend: azure
features:
  deployment: azure-container-apps # single-vm | minimal-azure | azure-container-apps
  ingress: public # public OAuth for Container Apps
  analytics: none
  telemetry: none
  sessionDataLake: false # dedicated persistent host + private Blob + paid ADX
  webhookGateway: false # isolated receive and dispatch hosts
```

The example supplies the required Azure section. Every non-secret parameter in
the embedded compiled Azure contract is available under `azure.parameters`.
Types, ranges and allowed values are checked. Bicep owns omitted defaults,
including ARM expressions. Resource names, image tag, OAuth client ID and
explicit retention are required. The callback host and an empty organization
list are supplied when omitted; allow at least one organization, team or user.
`azure.secrets` maps secure parameter names to secret names under
`azure.secretVaultId`. Optional secure parameters use the same mechanism.

Continuous collection requires `githubAppId` (the read-only collection App),
`nativeInventoryDigest` (lowercase SHA-256 of the reviewed source inventory),
`controlRepository` (`owner/name`) and a `collectorPrivateKey` entry in
`azure.secrets`; Container Apps also requires an immutable `collectorImage`.
Missing or malformed values fail generation rather than falling back to
snapshots. The Container Apps profile
supports public OAuth ingress, not private ingress, OTLP or base ADX analytics.
Optional archive/gateway infrastructure has its own explicit activation gates
and does not broaden this runtime contract.

## Additional feature infrastructure

When selecting the lake or gateway, add:

```yaml
azure:
  hosts:
    sshPublicKey: "ssh-ed25519 YOUR_REAL_PUBLIC_SSH_KEY"
    archiveAllowedSourceCidrs: [203.0.113.0/24]
    archiveRepositories: [your-org/your-repo]
    gatewayAllowedSourceCidrs: [192.0.2.0/24]
```

Merge these fields into the example; replace documentation-only CIDRs and
the public key. Include archive fields only with `sessionDataLake`, and gateway
CIDRs only with `webhookGateway`. Optional `administrator` and `vmSize` override
`caoadmin` and `Standard_B2s`. Explicit location is required.

The lake uses one persistent VM/managed disk, dedicated private Blob and paid
managed-identity ADX. The gateway has separate TLS receiver and private
dispatcher VMs/identities. A separate peered VNet, deny-by-default role subnets,
PostgreSQL private DNS link and explicit NAT egress preserve baseline subnets.
Review the fixed `10.43.0.0/16` network for overlap.

Hosts remain **staged**, not running with invented approvals. Archive
native-collector integration, source/content/reader authority and real Blob/ADX
acceptance remain independent gates. The current Blob runtime needs explicit
Entra application credentials; VM/ADX managed identities do not replace them.
Gateway Apps, reviewed exact-revision policy and credential isolation remain
separate activation prerequisites. Turning switches off is not teardown,
revocation or evidence deletion.

## Checking and embedded source maintenance

Checking re-solves the TOSCA requirement graph, verifies the dependency
contract/order/cycles, feature/parameter/secret consistency and file hashes,
and rejects stale/orphaned outputs and symlinks. External prerequisites remain
unverified; a valid template is not live readiness, deployment acceptance,
compliance or authorization.

Keep the generating CLI release when checking older bundles. The CLI embeds
deterministic, reviewable snapshots of every bundled template, example,
script and runbook, including the compact Bicep sources and the Container Apps
parameter contract. Container Apps infrastructure comes from the Aspire AppHost
at generation time. It never needs a source checkout or downloads resources at runtime.
The YAML bundles are review-only outputs, not executable apply plans.
No native Azure preflight, plan, apply or receipt command remains. The separate `topology` command
has been removed; use `deploy init`, `deploy generate` and `deploy check`.
After changing the compact profile templates, run
`go generate ./internal/topology`. A parity test rejects stale embedded sources;
the generator never maintains a second baseline resource implementation.
Asset regeneration also compiles the compact ARM parameter contract,
so it requires the official Bicep CLI on `PATH`. `TestDeploymentSamples` compiles
all four shipped samples with the actual compiler and checks VM/database/
Container Apps resource definitions (including activation-gated definitions).
Missing Bicep fails those tests; CI installs a checksum-pinned
official compiler. Static rule and bad-configuration regressions run separately.
