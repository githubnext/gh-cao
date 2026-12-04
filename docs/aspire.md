---
title: Local Dashboard with Aspire
description: Run and debug the Go dashboard server, PostgreSQL, and telemetry locally through the Aspire Go AppHost.
---

The [Aspire](https://aspire.dev) Go AppHost in `server/aspire/` starts the whole
local dashboard stack with one command: PostgreSQL, database provisioning, the
dashboard site build, and the Go server. Aspire collects their logs, traces,
and metrics in one place, and you can debug the Go server from VS Code with
breakpoints.

The AppHost is a development tool only. It does not change hosted deployments,
`gh cao dashboard`, or the server's configuration contract. It sets the same
flags and environment variables you would otherwise set by hand.

## What the AppHost starts

| Resource | What it is |
|----------|------------|
| `postgres` | A PostgreSQL 16 container with the `cao_bootstrap` admin user, the `cao_dashboard` database, and `max_locks_per_transaction=512`. It keeps running between sessions and stores its data in the `cao-aspire-postgres-data` volume. |
| `provision` | A one-time run of `cao-dashboard database provision-local --namespace <namespace>`. It creates the schema and resets the runtime role password, so each session gets a fresh password. |
| `site` | Runs `npm --prefix dashboard/site run build -- dist ../../.github/workflows/cao.json` with `CAO_DASHBOARD_PROFILE=server`. |
| `dashboard` | Runs `cao-dashboard serve --site dashboard/site/dist` on `127.0.0.1` with the runtime database URL, a random access token for this session, the marketplace policy path, and OTLP/HTTP telemetry export. |

The dashboard starts only after `provision` and `site` finish. Its health check
calls `/api/health`. In the Aspire dashboard, open the **Dashboard (signed in)**
link to get a browser session already authenticated with that session's
access token.

## Prerequisites

- Go, matching `server/go.mod`.
- Node.js, with dependencies installed in `dashboard/site` (`npm ci`).
- A running Docker-compatible container runtime, such as Docker Desktop,
  colima, or Podman.
- The Aspire CLI 17.0.0. The AppHost pins SDK and hosting packages
  `17.0.0`. Install it from npm, which uses the approved feed in `.npmrc`:

  ```bash
  npm install -g @microsoft/aspire-cli@17.0.0
  aspire --version
  ```

  The AppHost's `server/aspire/nuget.config` restores packages only from the
  Microsoft-approved feed, `https://packagefeedproxy.microsoft.io/nuget/v3/index.json`.

## Run and stop

From the repository root:

```bash
npm run dashboard:aspire        # foreground; Ctrl+C stops the AppHost
npm run dashboard:aspire:start  # background (detached)
npm run dashboard:aspire:stop   # stop a background AppHost
```

The CLI prints the Aspire dashboard URL with a one-time login token. Always
pass `--apphost server/aspire/apphost.go` when you call `aspire` yourself. The
repository has a second AppHost, `server/kubernetes/aspire/apphost.cs`, for
the kind cluster integration.

```bash
aspire describe --apphost server/aspire/apphost.go
aspire logs dashboard --apphost server/aspire/apphost.go
aspire otel traces --apphost server/aspire/apphost.go
```

On the first run, `aspire restore` generates the Go SDK under the ignored
`server/aspire/.aspire/` directory. Run `npm run dashboard:aspire:test` to
regenerate it, then vet and test the AppHost module.

## Configuration

Set these variables in the shell before you start the AppHost:

| Variable | Effect |
|----------|--------|
| `CAO_DATABASE_NAMESPACE` | Sets the operational namespace for both provisioning and serving. The default is `aspire`. |
| `CAO_ASPIRE_SKIP_SITE_BUILD` | Skips the site build for faster restarts. Use it only when `dashboard/site/dist` is already current. You can still start `site` manually from the Aspire dashboard. |
| `CAO_ASPIRE_DEBUG_BUILD` | Builds the Go resources with `-gcflags all=-N -l` so stepping and inspecting locals are reliable. |
| `CAO_ASPIRE_DELVE` | Runs `dashboard` under a headless Delve server on `127.0.0.1:2345`. The server waits until a debugger attaches. |
| `CAO_ASPIRE_DEBUG` | Overrides the server's `DEBUG` categories. The default is `cao:server,cao:server:*`. |
| `CAO_ASPIRE_SOURCE` | Passes `--source` to `serve` so that it ingests a verified canonical snapshot directory into the namespace before serving. |
| `CAO_MARKETPLACE_POLICY_PATH` | Overrides the policy file. The default is `.github/workflows/cao.json`. |

Relative paths in `CAO_ASPIRE_SOURCE` and `CAO_MARKETPLACE_POLICY_PATH` are
resolved from the repository root.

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

The plugin loads from `microsoft/aspire-skills` and can run code on your
machine, so review it before you trust it.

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

## Data and secrets

The AppHost provisions an empty namespace, and `serve` doesn't collect
evidence. The dashboard shows no data, and `/api/health` reports `data=false`,
until you ingest a snapshot with `CAO_ASPIRE_SOURCE`. The snapshot must
contain runs inside the retention window, because `runs` only has daily
partitions for that window. Older runs, including those in
`server/testdata/deployed-subset`, fail with `no partition of relation "runs"`.

If the dashboard's API calls return `401`, open the **Dashboard (signed in)**
URL again. Each run issues a new access token and can pick a new port, so a
tab or bookmark from an earlier run keeps a stale token.

- The PostgreSQL admin password is created on the first run in
  `.tmp/aspire/postgres-admin-password` with owner-only `0600` permissions.
  The persistent volume keeps the role that password created, so the file and
  volume belong together. The AppHost refuses to start if the file is
  malformed or readable by group or others.
- The runtime role password and the dashboard access token are new random
  values on every run. They are Aspire secret parameters, so `aspire describe`
  redacts the environment variables that carry them.
- The Go server listens only on `127.0.0.1`, and Delve listens on
  `127.0.0.1:2345`. Aspire's container runtime publishes the PostgreSQL port,
  which is password-protected.
- The **Dashboard (signed in)** URL, which `aspire describe` also shows,
  contains the session access token. Don't share it.

To reset local data, stop the AppHost and remove the container, the volume,
and the password file together:

```bash
npm run dashboard:aspire:stop
docker rm -f $(docker ps -aq --filter volume=cao-aspire-postgres-data)
docker volume rm cao-aspire-postgres-data
rm .tmp/aspire/postgres-admin-password
```

If you remove only some of them, the admin password no longer matches the
role stored in the volume, and `provision` fails.

## Relation to other local workflows

- `gh cao dashboard` remains the supported operator path. It collects real
  evidence natively into its own managed PostgreSQL container, and its cache
  is separate from the Aspire volume.
- `npm run dashboard:local` serves against a PostgreSQL instance you already
  provisioned, without orchestration.
- `npm run dashboard:server:aspire-up` starts only the standalone Aspire
  dashboard container (ports `18888` and `4318`), for a server you run
  yourself. It is independent of the AppHost, which runs its own Aspire
  dashboard.
- `server/kubernetes/aspire/apphost.cs` is the C# AppHost behind the kind
  cluster integration test.

To load real evidence, set `CAO_ASPIRE_SOURCE` to a verified canonical
snapshot directory. See [Dashboard data ingestion](dashboard-data-ingestion.md).
