---
title: Local Dashboard with Aspire
description: Run and debug the Go dashboard server, PostgreSQL, and telemetry locally through the Aspire Go AppHost.
---

The [Aspire](https://aspire.dev) Go AppHost in `server/aspire/` starts the whole
local dashboard stack with one command: PostgreSQL, database provisioning, the
dashboard site build, and the Go server with its native ingestion collector
running. Aspire collects their logs, traces,
and metrics in one place, and you can debug the Go server from VS Code with
breakpoints.

The AppHost is a development tool only. It does not change hosted deployments,
`gh cao dashboard`, or the server's configuration contract. It sets the same
flags and environment variables you would otherwise set by hand.

## What the AppHost starts

| Resource | What it is |
|----------|------------|
| `postgres` | A PostgreSQL 16 container with the `cao_bootstrap` admin user and `max_locks_per_transaction=512`. It keeps running between sessions and stores its data in the `cao-aspire-postgres-data` volume. |
| `cao-dashboard-db` | The `cao_dashboard` database on `postgres`, created by Aspire when it doesn't exist. |
| `provision` | A one-time run of `cao-dashboard database provision-local --namespace <namespace>`. It creates the schema and resets the runtime role password, so each session gets a fresh password. |
| `site` | An Aspire JavaScript resource that runs `npm run build dist ../../.github/workflows/cao.json` in `dashboard/site` with `CAO_DASHBOARD_PROFILE=server`. Its `site-installer` child runs `npm ci` first, so the lockfile is never rewritten. |
| `dashboard` | Runs `cao-dashboard serve --site dashboard/site/dist` on `127.0.0.1` with the runtime database URL, a random access token for this session, the marketplace policy path, and OTLP/HTTP telemetry export. Unless collection is off, `serve` also runs the native collector in the same process: a backfill, then one polling worker that writes to the namespace. |
| `inventory` | A one-time run of `cao-dashboard provision-inventory`. It pins the reviewed native inventory and its SHA-256 digest in the namespace, because native collection refuses to start without them. It is absent when collection is off. |
| `github-simulator` | Runs only in `simulator` collection mode. It is `cao-dashboard simulate-api`, a local GitHub REST API that serves synthetic repositories and workflow runs to the collector. |
| `storage`, `blobs` | An Azure Storage resource run as the Azurite emulator through the Aspire Azure Storage integration, and its Blob service. It doesn't start until you start `storage` from the Aspire dashboard. See [Local Azure emulation](#local-azure-emulation). |
| `azurite-blob-test` | A one-time run of the session archive Blob adapter conformance test against `blobs`. It runs as soon as `storage` is started. |
| `kusto` | An Azure Data Explorer cluster run as the Kusto emulator through the Aspire Azure Kusto integration. It doesn't start until you start it from the Aspire dashboard. |
| `kusto-emulator-test` | A one-time run of the ADX ingestion and session archive Kusto acceptance tests against `kusto`. It runs as soon as `kusto` is started. |

The emulator resources are omitted when `CAO_ASPIRE_POSTGRES_URL` is set,
because that mode is for hosts without a container runtime.

The dashboard starts only after `provision`, `site`, and (when collecting)
`inventory` and `github-simulator` are ready. Its health check
calls `/api/health`. In the Aspire dashboard, open the **Dashboard (signed in)**
link to get a browser session already authenticated with that session's
access token.

## Prerequisites

- Go 1.27.3 or later. The AppHost module (`server/aspire/go.mod`) and the
  server module (`server/go.mod`) declare the same `go` version.
- Node.js and npm. Aspire installs the `dashboard/site` dependencies with
  `npm ci` on every run.
- A running Docker-compatible container runtime, such as Docker Desktop,
  colima, or Podman.
- The Aspire CLI 17.0.0. The AppHost pins SDK and hosting packages
  `17.0.0`. Install the self-contained CLI with the official script, which
  puts it in `~/.aspire/bin`:

  ```bash
  curl -sSL https://aspire.dev/install.sh | bash -s -- --version 17.0.0
  aspire --version
  ```

  The CLI bundles the AppHost server and restores the Go and PostgreSQL hosting
  integrations itself, so the repository needs no `nuget.config` and you
  don't need the .NET SDK.

## Run and stop

From the repository root:

```bash
npm run dashboard:aspire        # foreground; Ctrl+C stops the AppHost
npm run dashboard:aspire:start  # background (detached)
npm run dashboard:aspire:stop   # stop a background AppHost
```

The CLI prints the Aspire dashboard URL with a one-time login token. Always
pass `--apphost server/aspire/apphost.go` when you call `aspire` yourself. Set
`CAO_ASPIRE_MODE=kind` to use the same AppHost for the
[local Kubernetes evaluation](https://github.com/githubnext/gh-cao/blob/main/server/kubernetes/README.md)
instead of the local dashboard topology.

```bash
aspire describe --apphost server/aspire/apphost.go
aspire logs dashboard --apphost server/aspire/apphost.go
aspire otel traces --apphost server/aspire/apphost.go
aspire otel logs dashboard --severity Error --apphost server/aspire/apphost.go
aspire otel spans --has-error true --apphost server/aspire/apphost.go
```

The AppHost sets `CAO_OTEL_LOGS_ENABLED=true`, so the server's logs appear in
the Aspire dashboard as well as on the console. A failed query marks its
`query.execute` span as an error, records the HTTP status in `error.type`, and
logs `query failed` at Error severity. Other HTTP 5xx responses also log at
Error severity. Error logs reach OpenTelemetry even when their `DEBUG`
category is disabled. Other HTTP 4xx responses log at Warning severity, but
only when their category is enabled. The spans and logs carry fixed messages
and status codes. They never contain query text, request bodies, or raw error
strings.

Native collection exports fixed `cao_dashboard.collection.*` spans: `task`
(exact attempt or historical enumeration), `runs`, `attempt`, `claim`,
`claim.release`, `attempt.lookup`, `traces.discover`, `traces.download`,
`traces.verify`, `extract`, `evidence.publish`, and `canonical.publish`.
Discovery wraps downloads because the provider streams references through a
visitor. Evidence publication means a durable pending intent, not canonical
activation; `canonical.publish` records whether the fenced transaction actually
activated it. Existing `backfill` and `refresh` spans cover initial backfill
and periodic scope repair. Child spans share their parent trace and carry only
validated repository coordinates, installation/run/attempt IDs, counts, byte
sizes, fixed outcomes, and activation flags. Failures, cancellation, and timeouts
mark error status without recording raw errors, source keys, file paths, tokens,
URLs, or payloads.

On the first run, `aspire restore` generates the Go SDK under the ignored
`server/aspire/.aspire/` directory. Run `npm run dashboard:aspire:test` to
regenerate it, then vet and test the AppHost module. The **Aspire AppHost
format, lint, and tests** job in `.github/workflows/cgo.yml` runs the same
command, plus golangci-lint, with the pinned Aspire CLI.

Run `npm run dashboard:aspire:integration` to test the whole AppHost end to
end. The script starts the AppHost with `aspire start --isolated`, an ephemeral
PostgreSQL container, and the simulator collector, and waits for `dashboard`
to become healthy. It then checks, over the real HTTP API:

- the served site and the signed-in URL;
- that the API rejects unauthenticated requests;
- that native collection is healthy and has no dead letters;
- that the repositories come from the simulator;
- that a Dashboard Language query over `$runs` returns rows.

It prints resource logs on failure and always stops its own AppHost by PID.
It refuses to run while another AppHost from the same checkout is running,
because `aspire describe`, `wait`, and `logs` select an AppHost by path. Run it
from a separate worktree instead. `aspire.config.json` pins the Aspire
dashboard ports, so a second worktree also needs different ports there. The
**Aspire AppHost end-to-end integration** job in `.github/workflows/cgo.yml`
runs the script when the AppHost, production server sources, or CI inputs
change. `CAO_ASPIRE_TEST_STARTUP_SECONDS` (default 900) and
`CAO_ASPIRE_TEST_INGESTION_SECONDS` (default 300) bound the waits.

## Configuration

Set these variables in the shell before you start the AppHost:

| Variable | Effect |
|----------|--------|
| `CAO_DATABASE_NAMESPACE` | Sets the operational namespace for provisioning, the inventory pin, and serving. The default is `aspire-simulator` in `simulator` mode and `aspire` otherwise. Synthetic and real evidence never share a namespace: `simulator` mode accepts only `aspire-simulator` or an `aspire-simulator-*` name, and `github` mode or `CAO_ASPIRE_SOURCE` ingestion rejects those names. |
| `CAO_ASPIRE_COLLECTOR` | Chooses the native ingestion mode: `simulator`, `github`, or `off`. See [Native ingestion](#native-ingestion). |
| `CAO_ASPIRE_SIMULATOR_REPOSITORIES` | Sets the number of synthetic repositories in `simulator` mode. The default is `3`. |
| `CAO_ASPIRE_SIMULATOR_RUNS_PER_DAY` | Sets the number of synthetic runs per repository per day, over 7 days, in `simulator` mode. The default is `4`. |
| `CAO_ASPIRE_SKIP_SITE_BUILD` | Skips the site build for faster restarts. Use it only when `dashboard/site/dist` is already current. You can still start `site` manually from the Aspire dashboard. |
| `CAO_ASPIRE_DEBUG_BUILD` | Builds the Go resources with `-gcflags all=-N -l` so stepping and inspecting locals are reliable. |
| `CAO_ASPIRE_DELVE` | Runs `dashboard` under a headless Delve server on `127.0.0.1:2345`. The server waits until a debugger attaches. |
| `CAO_ASPIRE_DEBUG` | Overrides the server's `DEBUG` categories. The default is `cao:server,cao:server:*`. |
| `CAO_ASPIRE_SOURCE` | Passes `--source` to `serve` so that it ingests a verified canonical snapshot directory into the namespace before serving. Snapshot ingestion and native collection are alternatives, so this turns collection off. |
| `CAO_ASPIRE_EPHEMERAL_POSTGRES` | Runs PostgreSQL without the persistent data volume, with a new generated admin password that is never stored. Every run starts from an empty database. The integration test sets it. |
| `CAO_ASPIRE_POSTGRES_URL` | Uses an existing PostgreSQL server instead of the container, for hosts without a container runtime. Set it to an admin URL of the form `postgresql://user:password@127.0.0.1:5432/database`. The host must be a loopback IP literal, and the user, password, and database name must not need URL escaping. It can't be combined with `CAO_ASPIRE_EPHEMERAL_POSTGRES`. |
| `CAO_MARKETPLACE_POLICY_PATH` | Overrides the policy file. The default is `.github/workflows/cao.json`. |

Aspire launch profiles aren't supported for Go AppHosts, so these switches stay
environment variables.

Relative paths in `CAO_ASPIRE_SOURCE`, `CAO_MARKETPLACE_POLICY_PATH`,
`CAO_ASPIRE_NATIVE_INVENTORY`, and `CAO_COLLECT_PRIVATE_KEY_FILE` are resolved
from the repository root.

## Native ingestion

The AppHost runs the server's native collector inside `serve`, the same
co-resident collector that `gh cao dashboard` and hosted deployments use. It
does not shell out to `gh cao dashboard collect`. The collector backfills
recent workflow runs and then keeps polling, so the dashboard fills up while
it runs. The mode is chosen as follows:

1. `CAO_ASPIRE_COLLECTOR`, when set.
2. Otherwise `off`, when `CAO_ASPIRE_SOURCE` is set.
3. Otherwise `github`, when `CAO_COLLECT_APP_ID` is set.
4. Otherwise `simulator`.

Setting both `CAO_ASPIRE_SOURCE` and `CAO_ASPIRE_COLLECTOR=simulator` or
`CAO_ASPIRE_COLLECTOR=github` fails, because a namespace is fed by either a
snapshot or a collector.

### Simulator mode (default)

No credentials are needed. On each run, the AppHost writes these files to the
ignored `.tmp/aspire/collector/` directory with `0600` permissions:

- `scenario.json`: synthetic history that ends at the current time, so every
  run falls inside the retention window.
- `app-key.pem`: a throwaway RSA key. The simulator doesn't verify App
  signatures.
- `inventory.json`: a copy of the checked-in `server/aspire/simulator-inventory.json`,
  a bare-monitoring inventory for `simulator/repo-00001`,
  with a reviewed version 1 policy. It declares three synthetic campaigns,
  all disabled in review mode, whose three orchestrator workflows are blocked
  with `campaign-disabled`.

The collector reads from `github-simulator` through `CAO_COLLECT_GITHUB_API_URL`.
All data in the `aspire-simulator` namespace is synthetic. With the defaults it
holds 84 runs: 3 repositories × 7 days × 4 runs.
Each run exposes a minimal `usage` ZIP containing `aw_session.jsonl` (UAS),
`aw_info.json` for exact repository/run/attempt verification, and
`github_rate_limits.jsonl` for GitHub API accounting. Synthetic usage, MCP,
firewall, skill, and GitHub API events feed the normal native collector and
canonical dashboard projection; no dashboard fixtures or runner logs are needed.
Runs record the GitHub trigger `event` as `schedule` and the gh-aw sidecar
`engine_name` as `GitHub Copilot CLI` (the value gh-aw compiles into
lock files), separately from `engine_id: copilot`.

The Go collector's `collectnative.TraceService` separates `DiscoverTraces`
from `DownloadTrace`. The default GitHub adapter discovers eligible evidence
bundles before downloading them. Embedders can inject
`simulator.NewTraceService(scenario)` through `server.CollectorConfig.Traces`
to generate the same UAS evidence in process, without HTTP trace downloads.
This is an explicit adapter choice; the default Aspire flow still exercises
the simulated GitHub REST API. Enrollment, exact-attempt claims, sidecar
verification, extraction and canonical publication remain shared.
The in-process adapter does not emulate HTTP faults or quota behavior; use
the REST simulator for those checks.

Downloading **just the UAS** is not currently supported: the Actions API
downloads whole artifact ZIPs, gh-aw bundles the UAS with other usage files,
and CAO requires the identity sidecar. A gh-aw follow-up should publish a
dedicated UAS-only artifact with repository, run, and attempt identity embedded
in a documented session event. CAO can then explicitly support and verify that
artifact without downloading the larger usage bundle or weakening identity checks.

### GitHub mode

To collect real evidence, use a GitHub App installed on the control
repository and on the repositories it monitors, and a reviewed inventory. The
[Kubernetes guide](https://github.com/githubnext/gh-cao/blob/main/server/kubernetes/README.md)
describes how the Go `cao-dashboard build-inventory` command produces
`inventory.json` and its digest from the exact committed control-repository
revision. Campaign changes require a new inventory namespace because an
existing namespace cannot replace its pinned inventory.

```bash
export CAO_COLLECT_APP_ID=123456
export CAO_COLLECT_PRIVATE_KEY_FILE=~/keys/cao-app.pem
export CAO_COLLECT_CONTROL_REPOSITORY=octo/ops
export CAO_ASPIRE_NATIVE_INVENTORY=.tmp/inventory.json
export CAO_COLLECT_NATIVE_INVENTORY_DIGEST=<reviewed sha256>
npm run dashboard:aspire
```

All five variables are required. If any is missing, the AppHost fails instead
of falling back to the simulator. The AppHost never computes the digest:
`provision-inventory` rejects inventory bytes that don't match the reviewed
value. It also passes these optional collector settings through:
`CAO_COLLECT_GITHUB_API_URL`, `CAO_COLLECT_GITHUB_UPLOAD_URL`,
`CAO_COLLECT_INVENTORY_LIMIT`, `CAO_COLLECT_WINDOW_DAYS`, `CAO_COLLECT_WORKERS`,
`CAO_COLLECT_REPOSITORY_REFRESH_INTERVAL`, and `CAO_COLLECT_TIMEOUT`.

A pinned inventory can't be replaced in its namespace. To use a different
inventory, choose a new `CAO_DATABASE_NAMESPACE`.

## Local Azure emulation

The server's Azure data dependencies are the optional session archive in
`server/internal/sessionarchiveblob`, which stores objects in Azure Blob
Storage, and the Azure Data Explorer ingestion in `server/internal/adxingest`.
The AppHost models an emulator for each, started on demand:

```sh
aspire resource storage start --apphost server/aspire/apphost.go
aspire resource kusto start --apphost server/aspire/apphost.go
```

You can also start them from the Aspire dashboard.

`storage` is an Azure Storage resource with `RunAsEmulator()`, so Aspire
runs its pinned Azurite image with the well-known emulator account. The
`azurite-blob-test` resource references the Blob service as `azurite`, reads
the emulator connection string from `ConnectionStrings__azurite`, and runs
`TestAzuriteBlobStoreIntegration` against the emulator: immutable object writes,
leased pointer compare-and-swap, deletion, and cancellation. Re-run it from the
Aspire dashboard after changing the adapter.

`kusto` is an Azure Data Explorer cluster with `RunAsEmulator()`. Starting it
accepts the [emulator license](https://aka.ms/adx.emulator.license) and pulls
a multi-gigabyte x86-64 image. `kusto-emulator-test` then runs the
`TestKustoEmulator*`, `TestKustoArchiveMembership`, `TestKustoAnalyticalCorpus`,
and `TestKustoKeywordLowering` acceptance tests with `CAO_KUSTO_EMULATOR_URL`
set to the emulator. Most of them need a POSIX host. CI keeps running the
digest-pinned `scripts/test-kusto-emulator.sh` as the acceptance gate.

The `dashboard` resource is not pointed at either emulator. The archive
configuration accepts only an `https://<account>.blob.core.windows.net`
account, a `*.kusto.windows.net` Azure Data Explorer endpoint, Microsoft Entra
credentials, data approval, and an acceptance binding, and it fails closed
otherwise. No local emulator covers Entra, Key Vault, managed identity, or
Container Apps networking. Validate an Azure deployment as described in
[the Azure guide](deployment-azure.md).

## Publish the Azure infrastructure

In publish mode, `server/aspire/publish.go` models the Azure Container Apps
topology. It is the only source of the Container Apps resource definitions.
`gh cao deploy generate` runs `aspire publish` with the `azure-container-apps` profile and
binds the unmodified templates in an offline review bundle. Never run
`aspire deploy`; operators review and
execute the bundle separately, as described in
[the Azure guide](deployment-azure.md).

`CAO_ASPIRE_DEPLOYMENT` selects the publish profile:

| Profile | Adds |
|---------|------|
| `azure-container-apps` (default) | Private network with NAT egress, private PostgreSQL, role-scoped Key Vaults, the dashboard and collector apps, and the provisioning and backfill jobs |
| `full-azure` | The private session lake: a Blob container behind a private endpoint, written only by the dashboard identity, and an Azure Data Explorer database with streaming ingestion and public access disabled |

The profile does not add scheduled canonical maintenance or audit-retention
jobs. Schedule them as described in [the Azure guide](deployment-azure.md#operator-run-activation).

The direct `full-azure` AppHost publication is not the `gh cao deploy init`
example of the same name. Generated bundles use the base AppHost; when the
archive is selected, only the separate optional template deploys the lake.
The direct AppHost lake does not provide the archive template's private ADX
endpoints or its ADX-managed Blob endpoint.

To inspect the output directly, publish into the ignored `.tmp/` directory.
Every parameter needs a value in non-interactive mode. Credentials become
`@secure()` Bicep parameters, so the placeholder values below never appear in
the output:

```sh
args=()
for p in postgres-admin-password postgres-owner-password postgres-runtime-password \
  postgres-run-retention-days github-client-id github-client-secret github-admin-users \
  github-allowed-orgs github-allowed-teams github-allowed-users trusted-proxy-cidrs \
  session-secret github-webhook-secret github-app-id native-inventory-digest \
  control-repository collector-private-key; do
  args+=("Parameters__${p}=PLACEHOLDER")
done
env "${args[@]}" Parameters__postgres-sku-name=Standard_B1ms \
  Parameters__postgres-sku-tier=Burstable CAO_ASPIRE_DEPLOYMENT=azure-container-apps \
  aspire publish --apphost server/aspire/apphost.go -o .tmp/aspire/publish --non-interactive
```

CI generates and checks both real bundles, compiling every `.bicep` file with
the official Bicep CLI. Aspire emits app and job templates separately from
`main.bicep`. The bundle's `deploy.bicep` connects them and defaults to
infrastructure only. Operators verify the provisioning job and inventory
before deploying runtime; offline checks do not establish live Azure
acceptance. See the [deployment bundle guide](deployment-topology.md).
The bundle defaults to `Standard_B1ms` / `Burstable`, matching the SKU Aspire
already emitted, and supports reviewed SKU overrides. For direct publication,
supply both `Parameters__postgres-sku-name` and `Parameters__postgres-sku-tier`.

The publish model keeps these runtime contracts:

- It has the same Dockerfile stages and entrypoints.
- The dashboard has the same arguments, environment, and namespaces, external
  ingress on port 8080, and one minimum replica.
- The dashboard has the same HTTP startup, liveness, and readiness probes on the
  internal health listener at port 8081.
- `db-provision` and `backfill` are manual jobs.
- `collector` is an always-on app that is the only role holding the GitHub App
  key.
- Key Vault holds the same secret names.

Aspire grants Key Vault Secrets User on a whole vault. To keep credential
access scoped by role, the model uses separate role vaults:
`provision-vault`, `web-vault`, and `collector-vault`. The public web identity
can never read the App key or the administrator URL. Postgres password
authentication writes its `connectionstrings--*` secrets to a separate
`postgres-vault`, which only the provisioning identity can read.

The model uses the Azure networking integration for the reviewed private
topology. The `10.45.0.0/16` VNet has a `containers` subnet delegated to the
environment, with egress through a NAT gateway and a static IP. Postgres is
reachable only through a private endpoint in the `postgres` subnet, with a
linked `privatelink.postgres.database.azure.com` zone, and public network access
is disabled.

The environment keeps the Aspire dashboard component. Container Apps allows
only Contributor or Owner on the environment to open it.

These reviewed settings differ from Aspire 17.0.0's Go SDK output:

| Reviewed setting | Aspire output |
|------------------|---------------|
| Postgres VNet integration in a delegated subnet | Private endpoint and private DNS zone; public access disabled in both |
| `defaultOutboundAccess: false` on both subnets | Not set; container egress still uses the NAT gateway |
| Postgres SKU `Standard_B2s` (supported as a reviewed override) | `Standard_B1ms` default |
| `uriComponent()` on database URL passwords | Raw passwords, so they must be URL-unreserved, for example hex |
| Key Vault purge protection and 90-day soft delete; one vault with per-secret roles | Defaults; one vault per role |
| ACR with admin disabled; 30-day Log Analytics with environment diagnostics | Aspire defaults |
| Health port 8081 reachable only by the platform | `additionalPortMappings` exposes 8081 to apps in the environment |
| 1 CPU and 2 GiB, `maxReplicas` 1 | `minReplicas` 1 only |
| Job `replicaTimeout` 7200; retry limit 0 (provision) or 1 (backfill) | `replicaTimeout` 1800, default retries |
| Postgres storage `autoGrow`, UTF8 `en_US.utf8` database | Auto-grow not declared; server default charset; zone `1` and explicit password auth |
| Per-role identity holds AcrPull | Extra shared `apps` identity with AcrPull attached to every app |
| Environment `azure-monitor` logs with diagnostic settings | `log-analytics` destination using the workspace shared key |
| `Consumption` workload profile set on each app | `consumption` profile on the environment only |
| Platform-default probe initial delay | Explicit 5-second initial delay on every probe |
| `CAO_ALLOWED_HOSTS` uses `${namePrefix}` | Uses the Aspire app name `dashboard` |
| `runtimeEnabled` gating, optional OTLP and Application Insights | Not modeled |
| No Aspire dashboard; telemetry in Log Analytics | Aspire dashboard component (`dotNetComponents`) |
| `${namePrefix}` naming and tags | Aspire names such as `dashboard` and `vault-<hash>` |
| Postgres admin connection string not stored | `connectionstrings--*` secrets in `postgres-vault` |

## Debug in VS Code

The repository recommends the
[Aspire](https://marketplace.visualstudio.com/items?itemName=microsoft-aspire.aspire-vscode)
and [Go](https://marketplace.visualstudio.com/items?itemName=golang.go)
extensions in `.vscode/extensions.json`.

1. Select **Aspire: CAO dashboard AppHost** in Run and Debug, then press F5.
   The Aspire extension runs every Go resource under `dlv-dap`, so breakpoints
   in `server/` work in both `provision` and `dashboard`.
2. If the AppHost is already running, use **Attach debugger** on a Go resource
   in the Aspire resources view. Attaching and detaching do not restart the
   resource.
3. For editors that attach over DAP, such as GoLand, start the AppHost with
   `CAO_ASPIRE_DELVE=1`. Then use **Attach: CAO dashboard Delve server**, or
   any remote Delve client, on `127.0.0.1:2345`.

Set `CAO_ASPIRE_DEBUG_BUILD=1` when optimized code skips breakpoints or hides
variables.

## Agent skills and MCP

`aspire agent init` configures GitHub Copilot for this repository:

- `.github/copilot/settings.json` enables the official
  [Aspire skills plugin](https://github.com/microsoft/aspire-skills), which
  teaches agents to use the Aspire CLI to run, inspect, and debug the AppHost.
- `.mcp.json` registers the Aspire MCP server (`aspire agent mcp`), which gives
  agents tools for resources, logs, and telemetry of a running AppHost.

To refresh the configuration after a CLI upgrade, run from the repository
root:

```bash
aspire agent init --mcp
rm -f ~/.copilot/hooks/aspire-telemetry.json
```

`aspire init --language go --agents copilot --skills aspire` writes the same
plugin configuration, but it also scaffolds a second AppHost in
`aspire-apphost/` and a root `aspire.config.json`. Delete both, because this
repository's AppHost lives in `server/aspire/`. In non-interactive mode, also
pass `--use-config-source false` to decline any machine-level configuration
source, which can run code.

### Plugin trust and pinning

Enabling the plugin for every checkout is a maintainer decision. The plugin
can run code on your machine, so the marketplace `ref` in
`.github/copilot/settings.json` pins `microsoft/aspire-skills` to a reviewed
full commit SHA (release `v0.0.6`). A branch or tag move upstream doesn't
change what agents load here. `.mcp.json` runs `aspire agent mcp` from your
installed Aspire CLI, which the [prerequisites](#prerequisites) pin.

To update the plugin, review the upstream changes, then set `ref` to the new
release commit:

```bash
gh api repos/microsoft/aspire-skills/commits/<tag> --jq .sha
```

`aspire agent init` may rewrite the marketplace entry without `ref`. After a
refresh, restore the pin before you commit.

To opt out locally, create the ignored `.github/copilot/settings.local.json`,
which takes precedence over the repository settings:

```json
{
  "enabledPlugins": { "aspire@aspire-skills": false },
  "disabledMcpServers": ["aspire"]
}
```

### Disable Aspire telemetry

The repository's `dashboard:aspire*` npm scripts set
`ASPIRE_CLI_TELEMETRY_OPTOUT=true`. When you run the Aspire CLI directly or
through the VS Code extension, export it in your shell profile:

```bash
export ASPIRE_CLI_TELEMETRY_OPTOUT=true
```

`aspire agent init` installs a user-level telemetry hook in
`~/.copilot/hooks/aspire-telemetry.json` even when you opt out. Delete that file
after each run, as shown above.

## Telemetry

The AppHost points the Go server's existing OpenTelemetry exporters at the
Aspire dashboard over OTLP/HTTP. Traces, metrics, and structured logs appear
under the `dashboard` resource. The server needs no extra configuration. See
the [server telemetry contract](https://github.com/githubnext/gh-cao/blob/main/server/README.md#telemetry).

`server/aspire/aspire.config.json` defines a single `http` launch profile. The
Aspire dashboard runs at `http://localhost:15105`, OTLP/gRPC at `19105`,
OTLP/HTTP at `19106`, and the resource service at `20105`, all on loopback.
Go AppHosts don't accept `--launch-profile`; when an `https` profile exists,
the Aspire CLI always selects it. With `https`, the Go exporters need a
trusted ASP.NET Core development certificate (`aspire certs trust`), which
changes the operating system trust store. The `http` profile avoids that
change, matching the other local telemetry stacks in
`server/LOCAL-TELEMETRY.md`. Browser login to the Aspire dashboard stays
enabled.

## Agentic DevOps QA workflow

`.github/workflows/aspire-devops-qa.md` is a standalone gh-aw workflow. It
doesn't import the CAO control plane and works only on this repository. It
runs every 30 minutes and on manual dispatch. It skips while one of its draft
pull requests is still open. Each run uses the pi engine:

The pre-agent setup installs the Aspire CLI and restores the AppHost SDK under
`$HOME/.aspire`. The workflow mounts only that directory read-write into the
agent sandbox so the CLI, SDK cache, and runtime state remain available.

1. It starts the AppHost with synthetic `simulator` data. Because the agent
   sandbox has no container runtime, `scripts/aspire-qa-stack.sh start` runs a
   throwaway PostgreSQL server on loopback from the runner's binaries and
   passes it in `CAO_ASPIRE_POSTGRES_URL`.
2. A simulated DevOps user tries one dashboard task with Playwright and
   writes a report.
3. The agent correlates failures in the report with `aspire otel spans`,
   `aspire otel logs`, and `aspire logs dashboard`. API error responses carry
   a `traceId` that matches the failing `cao_dashboard.query.execute` span.
4. It fixes failing queries, unregistered SQL sources, and missing or empty
   data. It then runs `scripts/aspire-qa-stack.sh restart` and repeats the
   task, up to four iterations.
5. It proposes the validated fix as one draft pull request, limited to the
   server, server specification, and dashboard source paths. Evidence is
   uploaded as an artifact.

You can run the same stack locally without Docker:

```bash
scripts/aspire-qa-stack.sh start   # PostgreSQL + AppHost, waits for dashboard
scripts/aspire-qa-stack.sh restart # rebuild after a fix, same data
scripts/aspire-qa-stack.sh reset   # restart with an empty database
scripts/aspire-qa-stack.sh stop
```

The script keeps its state, including the generated PostgreSQL password and
the signed-in dashboard URL, in `/tmp/gh-aw/agent/aspire-qa` with owner-only
permissions. Override the location with `CAO_ASPIRE_QA_STATE`.

## Agentic simulator realism workflow

`.github/workflows/simulator-realism.md` is another standalone gh-aw workflow
that improves the synthetic GitHub simulator in `server/internal/simulator/`.
It runs every 30 minutes and on manual dispatch, and skips while one of its
draft pull requests is open. Each run:

1. Mines the last seven days of real agentic-workflow activity from
   `github/gh-aw` (`githubnext/gh-aw` redirects there) with `gh aw logs` in a
   pre-agent step.
2. Fits stochastic distributions (durations, turns, tokens, tool mix,
   conclusions, safe outputs, and similar metrics) and records only aggregate
   parameters in the `memory/simulator-realism` repo-memory branch. It never
   copies prompts, log text, or identities into the simulator.
3. Inventories the GitHub APIs the codebase consumes against those the
   simulator serves.
4. Implements one feature at a time, alternating realism fixes for UAS traces
   and run behavior with new simulated API surface, and adds deterministic and
   statistical tests.
5. Proposes the change as one draft pull request with before/after quantiles.

## Data and secrets

The native collector fills the namespace within about a minute of startup.
With `CAO_ASPIRE_COLLECTOR=off` and no `CAO_ASPIRE_SOURCE`, the namespace stays
empty. A snapshot passed in `CAO_ASPIRE_SOURCE` must contain runs inside the
retention window, because `runs` only has daily partitions for that window.
Older runs, including those in `server/testdata/deployed-subset`, fail with
`no partition of relation "runs"`.

If the dashboard's API calls return `401`, open the **Dashboard (signed in)**
URL again. Each run issues a new access token and can pick a new port, so a
tab or bookmark from an earlier run keeps a stale token.

- Unless `CAO_ASPIRE_EPHEMERAL_POSTGRES` is set, Aspire generates the
  PostgreSQL admin password on the first run and persists it as
  `Parameters:postgres-password` in the AppHost secret store
  (`aspire secret path --apphost server/aspire/apphost.go` shows where).
  The persistent volume keeps the role that password created, so the secret
  and volume belong together.
- Earlier AppHost versions stored that password in
  `.tmp/aspire/postgres-admin-password`. If that file exists, the AppHost
  refuses to start until you move it into the secret store and delete it:

  ```bash
  aspire secret set Parameters:postgres-password "$(cat .tmp/aspire/postgres-admin-password)" --apphost server/aspire/apphost.go
  rm .tmp/aspire/postgres-admin-password
  ```

- The dashboard access token and the collector's webhook secret are new
  Aspire-generated values on every run. The runtime role password is also new
  on every run; the AppHost generates it itself because `provision-local`
  requires exactly 64 lowercase hex characters. All of them are Aspire secret
  parameters, so `aspire describe` redacts the environment variables that
  carry them.
- The Go server listens only on `127.0.0.1`, and Delve listens on
  `127.0.0.1:2345`. Aspire's container runtime publishes the PostgreSQL port,
  which is password-protected.
- The **Dashboard (signed in)** URL, which `aspire describe` also shows,
  contains the session access token. Don't share it.

To reset local data, stop the AppHost and remove the container, the volume,
and the stored password together:

```bash
npm run dashboard:aspire:stop
docker rm -f $(docker ps -aq --filter volume=cao-aspire-postgres-data)
docker volume rm cao-aspire-postgres-data
aspire secret delete Parameters:postgres-password --apphost server/aspire/apphost.go
```

If you remove only some of them, the admin password no longer matches the
role stored in the volume, and `provision` fails.

## Relation to other local workflows

- `gh cao dashboard` remains the supported operator path. It collects real
  evidence natively into its own managed PostgreSQL container, and its cache
  is separate from the Aspire volume.
- `npm run dashboard:local` serves against a PostgreSQL instance you already
  provisioned, without orchestration.
- `npm run dashboard:server:aspire` runs only the standalone Aspire
  dashboard (`aspire dashboard run` on ports `18888` and `4318`), for a server
  you run yourself. It is independent of the AppHost, which runs its own
  Aspire dashboard.
- `CAO_ASPIRE_MODE=kind` runs the kind integration through the same Go
  AppHost, using the Kubernetes evaluation scripts and manifests.

To load real evidence, use [GitHub mode](#github-mode), or set
`CAO_ASPIRE_SOURCE` to a verified canonical snapshot directory. See
[Dashboard data ingestion](dashboard-data-ingestion.md).
