---
title: CAO Commands
description: Configure, inspect, and query CAO with the native Go extension.
agent:
  type: cli-reference
  prominent: true
---

Use the compiled Go extension as `gh cao` for operator commands and
read-only evidence analysis. The former Activity JavaScript runtime and its
Node-only commands have been removed; there is no shell launcher or compatibility
entry point. Workflow agents may use an explicitly installed `gh cao`, or the
bounded read-only GitHub and agentic-workflow tools already available to them.
Server hosting and administration belong to `cao-dashboard`.

Agents follow the `central-agentic-ops` skill's [gh cao guide](https://github.com/githubnext/gh-cao/blob/main/.github/cao/instructions/gh-cao.md)
for command ownership and its [dashboard analysis guide](https://github.com/githubnext/gh-cao/blob/main/.github/cao/instructions/dashboard-analysis.md)
for evidence interpretation. Run policy commands from the control repository
root. Use `gh cao --help` and `gh cao COMMAND --help` for the supported surface.
Failures exit nonzero without substituting a retired runtime.

## Operator evidence

### On-demand local dashboard

Use the installed extension to choose repositories in the dashboard or name
them explicitly. The explicit `--repo` path does not require local CAO setup
or an Actions installation:

```bash
gh cao dashboard
gh cao dashboard --repo octo/api
gh cao dashboard --repo octo/api --repo octo/web
```

Release binaries embed the existing Go server and built dashboard. Collection
uses the installed gh-aw extension with `gh aw logs --format jsonl` support.
`gh cao` requires GitHub CLI v2.68.0 or newer and gh-aw v1.5.2 or newer;
`install-gh-cao.sh` installs gh-aw when missing and asks before upgrading an
older version, and an older campaign manifest or policy pin cannot lower these
minimums. Both `gh cao dashboard` and `gh cao dashboard collect` validate the
GitHub CLI version, then check gh-aw before workflow discovery. In a control
repository they install the exact `gh-aw-version` pinned in
`.github/workflows/cao.json` (raised to v1.5.2 if the pin is older); elsewhere
they install this build's minimum, v1.5.2, when gh-aw is missing, older, or lacks
streaming support. They never change workflows or CAO policy. If installation
fails, check `gh auth status --hostname github.com`, run
`gh extension install github/gh-aw --pin VERSION --force` with the reported
version, then retry. The dashboard server requires PostgreSQL 16 or newer and
DuckDB v2.0.0 or newer for session archives; it fails closed at startup when an
older server or binary is selected.
Use an authenticated GitHub CLI and
Docker or Podman; no Node.js, npm, or Redis setup is needed. Without an explicit
`--postgres-url` or `CAO_POSTGRES_URL`, the command pulls and starts an owned
PostgreSQL container and provisions separate owner/runtime roles. Its private
state lives under the ignored `.github/cao/dashboard/<scope>/postgres/` cache.
On macOS and Linux its data is bind-mounted there; on Windows it is kept in an
owner-labelled engine volume, `gh-cao-postgres-<id>-data`, because Windows file
sharing cannot preserve PostgreSQL's ownership and permission requirements.
Windows restricts the cache's state and credential files to the current user
with an access-control list.
Docker is tried first, then Podman; `--container-engine docker|podman` (or
`CAO_CONTAINER_ENGINE`) selects one engine exclusively. An explicit
connection bypasses container management and requires pre-provisioned storage.

If neither engine is usable, the CLI reports each failed check and gives
OS-specific installation and startup guidance. These checks only suggest
commands; they do not download or install dependencies. **A separate PostgreSQL
installation is not needed** with Docker or Podman.
The engine preflight runs before the command creates dashboard cache files or
prints startup status. Interactive terminals receive a compact colored status,
actionable per-engine recovery commands, and a scannable ready summary. Pipes,
`NO_COLOR`, `ACCESSIBLE`, and CI receive the same content without ANSI escapes.

| OS | Install a container engine with a package manager | Start/check it |
| --- | --- | --- |
| Windows 11+ (Command Prompt or PowerShell) | `winget install --exact --id Docker.DockerDesktop` or `winget install --exact --id RedHat.Podman` | Start Docker Desktop with the WSL 2 backend and Linux containers; check `docker info`. For Podman, initialize a machine once with `podman machine init`, then `podman machine start` and `podman info`. |
| macOS | `brew install --cask docker-desktop` or `brew install podman` | Start Docker Desktop and check `docker info`; or initialize/start a Podman machine as above. |
| Linux | Debian/Ubuntu: `sudo apt update && sudo apt install podman`; Fedora/RHEL: `sudo dnf install podman`; Arch: `sudo pacman -S podman`; openSUSE: `sudo zypper install podman` | Check `podman info`. Docker users should follow their distribution's [package-repository installation instructions](https://docs.docker.com/engine/install/), start the daemon, and check `docker info` without running CAO as root. |

**Windows 11+ has two routes; it does not include Docker or a Linux container
engine by default.** The native route is the shortest from Command Prompt.
Docker Desktop requires a paid subscription for larger organizations; Podman is
a free alternative. If WinGet is unavailable, update **App Installer** through
Microsoft Store. Both routes require hardware virtualization enabled and may
require administrator approval. In **Turn Windows features on or off**, enable
**Windows Subsystem for Linux** and **Virtual Machine Platform**, then restart
Windows. Enable hardware virtualization in BIOS/UEFI if it is disabled.

1. **Run CAO natively in Windows with a configured engine.** Use the
   WinGet Docker Desktop or Podman commands in the table above. Install WSL
   with `winget install --exact --id Microsoft.WSL` if missing, and restart
   if prompted. Start Docker Desktop, enable its WSL 2 backend, select
   **Linux containers**, and wait until `docker info` succeeds. For Podman,
   use its WSL provider, initialize a machine once, start it, and check
   `podman info`. Then rerun the original command in Command Prompt or PowerShell, using
   `--container-engine podman` if selecting Podman.
2. **Run CAO inside WSL 2.** In Command Prompt or PowerShell, install WSL and Ubuntu with
   `winget install --exact --id Microsoft.WSL` and
   `winget install --exact --id Canonical.Ubuntu.2404`. Restart if prompted,
   run `wsl --set-default-version 2` before launching Ubuntu, then complete
   Ubuntu's first-run setup. In the Ubuntu terminal, run
   `sudo apt update && sudo apt install gh podman`,
   `gh auth login`, then `gh extension install githubnext/gh-cao`.
   Run `gh cao dashboard --container-engine podman --repo OWNER/REPO`
   from your Linux home directory. This route needs neither Docker Desktop
   nor a separate PostgreSQL installation. Inside WSL, use the Linux
   GitHub CLI and CAO extension installed there, not the Windows `.exe` files.

After installing an engine, reopen the terminal to refresh `PATH` and rerun the
original dashboard command. An installed engine that is stopped, inaccessible,
using Windows containers, or pointed at a remote endpoint needs configuration,
not reinstallation; the CLI retains the underlying check failure.

For Podman, inspect `podman system connection list`: managed PostgreSQL accepts
`unix://`, `npipe://`, or endpoints using numeric loopback addresses
(`127.0.0.1` or `[::1]`). Hostnames, including `ssh://localhost`, are rejected
even when a local Podman machine reports them. Configure that local machine's
connection to use its numeric loopback address, preserving the connection's
port, identity and socket path; do not substitute a remote endpoint.

To deliberately use native PostgreSQL instead, install it through a package
manager: Windows `winget install --exact --id PostgreSQL.PostgreSQL.16`,
macOS `brew install postgresql@16`, or your Linux distribution's PostgreSQL
packages. Start its service and follow the [database provisioning instructions](https://github.com/githubnext/gh-cao/blob/main/server/POSTGRES.md)
before supplying `--postgres-url` or `CAO_POSTGRES_URL`; installing the
server alone is not sufficient.

By default, all dashboard code, static assets, query contracts, and the canonical
artifact normalizer come from the installed extension binary, not a CAO checkout
or separately installed runtime files. Existing GitHub CLI configuration and
authentication are honored, as are optional local gh-aw artifact caches and
explicit source-development overrides described below; none requires installing
separate CAO runtime files. The command extracts its bundled resources
to a private temporary directory and removes them on shutdown; only the local
evidence cache is retained. Release installation checks start the dashboard from
an empty directory with the required native executables and exercise its
installed collector, HTTP assets, and PostgreSQL queries.
Without `--repo`, the dashboard starts with no monitored repositories on first
launch. Pick repositories in the UI; the current checkout is suggested but
not monitored without confirmation. Later launches reuse approved selections.
Pass `--repo` to start collecting immediately for up to 101 exact GitHub.com
repositories. UI-managed monitoring has the same total limit. Include the
control repository to see centrally executed campaigns; add the 100 targets
only if you also need their own agentic workflow activity.

The private DuckDB/Parquet [session archive](https://github.com/githubnext/gh-cao/blob/main/server/SESSION-ARCHIVE.md)
for agentic session logs requires explicit `--repo` targets. It is enabled automatically when DuckDB v2.0.0 or newer
is on `PATH` and an explicitly approved, versioned content policy exists at
`.github/cao/session-archive-policy.json` (or `--session-archive-policy`); the
command never fabricates approval. If DuckDB is found but the version or policy
does not match, startup explains why the archive is off. `--no-session-archive`
disables it; `--session-archive` (or an explicit `--duckdb`/policy path) makes a
missing prerequisite an error. When enabled, startup collects the
repository inventory once before the server opens the archive. After each pass,
completed runs with a cached `run-<id>` artifact directory are captured from
`aw_session.jsonl`; runs without an approved session log are recorded as gaps.
The archive lives under `.github/cao/dashboard/<scope>/session-archive/` and is
queried with `POST /api/v1/session-archive/query` using the dashboard bearer token.

The evidence window defaults to **seven days** (maximum `168h`); server lifetime
defaults to **48 hours**, which remains its maximum per invocation. The command
stays in the foreground, selects an available loopback port, prints the access
URL, and collects in background passes. Once history and artifact backfill
finish, `--refresh` divides five minutes of idle time by default across the
rotation (minimum two seconds per pass). At 101 repositories this is about
three seconds between passes, not a five-minute freshness guarantee.
Collection time and quota pauses are additional. A failed repository keeps
its discovery checkpoint and yields to the next after the full refresh delay.
The server starts without waiting for artifact downloads. Startup displays a clearly
labelled browser URL, repository scope, canonical cache path, refresh interval, and
session lifetime using human-readable durations. The ready message also reminds you that Ctrl-C stops the
server without deleting the cache. If repository access fails, check
`gh auth status --hostname github.com` in the same terminal that runs the command.
Ctrl-C closes its server and stops collection. `--listen 127.0.0.1:8443`,
`--window 12h`, `--duration 2h`, `--refresh 2m`, and `--count 100` narrow or adjust
the session. The count caps each repository's recent-run lookup and per-pass
artifact acquisition (maximum 1000); historical pages contain at most 100 runs,
and cached in-window runs remain retained across passes up to the local
10,000-run cache budget.
One repository is processed per pass in round-robin order. Fixed date intervals
and saved page checkpoints let later passes reach older history rather than
repeatedly sampling only the newest runs. Dense intervals are split before
reaching GitHub's 1000-result filtered-search ceiling. Earlier pages remain in
PostgreSQL until they age out of the selected window; restarting reuses the saved
checkpoint. Discovery completion is not a guarantee of complete artifacts or
upstream coverage.

The local dashboard footer checks hourly whether a newer `gh cao` release is
published. Choose **Latest** for full releases or **Pre-release** to also accept
newer prereleases; the choice is remembered in the browser. When an update is
available, **Update to vX.Y.Z** downloads the platform binary and
`checksums.txt` from that release. It verifies the SHA-256 checksum and the
binary's reported version, then replaces the installed extension atomically.
After that, the dashboard restarts on the same address and access token, and the
page reloads once the server is healthy. Updates never downgrade. A failed
download or verification leaves the installed extension unchanged. In-place
update is unavailable on Windows, in development builds and for symlinked or
source-checkout executables; the footer then links to the release instead.
When releases cannot be listed, for example while offline, the footer shows
**Release check unavailable** and offers no update. Hosted dashboards never offer this control.

The header's **data-status card** uses one status label and offers its start
action only while idle. It shows a history progress bar, compact API
headroom and a retry countdown. On mobile, tap the labeled menu button to open
its popup; desktop keeps a hover tooltip. **Details** expands diagnostics and
timestamps. This status updates
through the ordinary server revision subscription without navigation, and
ignores page filters. Scanned hours measure completed history-discovery intervals,
not the percentage of runs or artifacts acquired. Acquisition shares a ceiling
of 500 core API points per pass and reserves at least 1000 points or 20% of the
reported core limit, whichever is greater. Exhausted headroom pauses acquisition
instead of spending the reserve; later passes recheck quota and resume.
GitHub clients using the same credentials share this quota, so concurrent
external traffic can reduce the available headroom. Unknown quota fails closed.
Each completed run attempt's `usage` outcome is stored durably by repository, run and
attempt. An attempt is treated as having no `usage` artifact only after a complete
artifact listing confirms that none can belong to it; quota or deadline limits defer
that check, and other failures retry with backoff from 30 seconds up to 30 minutes.
Terminal attempts are not re-queried, while a newer rerun attempt is evaluated on its own.

The CLI binds verified canonical JSONL to the ordinary
`cao-dashboard serve --source DIRECTORY` mode. It uses the
standard built-in dashboard, server HTTP/query API, and PostgreSQL backend, without
a separate local presentation model, query aliases, or `local-preview` routing.
It does not discover or load legacy campaign dashboard bundles. Acquisition
and canonical publication use the production Go ingestion boundary; the HTTP
server reads consistent PostgreSQL transactions and observes committed revisions.
The landing page remains the standard **Overview**, with the existing factory
header, factory stations, normal navigation and drill-downs. The shared Runs page presents recent
executions and daily observations through canonical PostgreSQL and revision subscriptions,
not browser IndexedDB. Its local daily projection reconciles observed logical
Runs by UTC execution-start day in the same atomic publication transaction.
Replays and reruns do not double count, and compact receipts retain observations
independently of the seven-day detail window under the canonical three-week
retention policy. Undated evidence is excluded and reported as incomplete;
whole-day counts are partial observations, not exhaustive or exact sub-day totals.
It combines fresh Actions status with cached gh-aw evidence and collects the
compact `usage` artifact (without `--audit` or raw workflow job logs) into
versioned CAO-owned storage and PostgreSQL namespaces. The existing
production gh-aw adapter and canonical normalizer hydrate sessions, tool calls,
firewall domains, skills, friction, safe outputs, experiments, evals and
built-in graders from verified `usage` artifacts when available (legacy
pre-session raw logs and standalone custom-grader artifacts outside `usage` are
excluded locally). Only agentic `.lock.yml` workflows are included.
The normal operational dashboard remains available, including repository, workflow
and run drill-downs. Ordinary server capability checks govern administration and
maintenance; no local-specific pages or query substitutions are installed.
Rich artifact views remain available, with explicit partial or unavailable evidence when artifacts are
missing. Campaign policy, fleet queue backlog, accepted outcomes and Operational
Value are not inferred from run success. **Coverage is partial:** uncollected
evidence must never appear as healthy zeros.
Successful executions are not verified outcomes.

Canonical artifacts and per-repository caches are retained under the ignored
`.github/cao/dashboard/` directory, keyed by exact repository scope and storage
version (`usage-v2`). `--cache-dir PATH` selects another private directory; do
not point it at an existing Activity database. `--repo` may target any
accessible github.com repository from any folder. When the single explicitly
selected repository is the current checkout's repository, verified `usage`
artifacts in an existing `.github/aw/logs` cache are read without modifying
that directory; `--logs-dir PATH` likewise provides a read-only input for one
`--repo` target while all collector downloads stay in versioned CAO-owned storage.
cache. Select an external cache explicitly with `--logs-dir PATH` and one `--repo` target. Existing gh-aw artifacts and matching cached JSONL
records are reused by the same gh-aw collector. Only profile-owned artifact
caches receive the 256 MiB storage budget; existing external gh-aw caches are
not pruned by this command.
Collection selects remote workflow paths from the Actions inventory and observed runs,
combining them in one JSONL command rather than restarting collection per workflow,
so it does not depend on workflow files in the current folder. For each download,
the dashboard sets `GH_REPO` to match `--repo` only in the `gh aw logs` process.
This lets it look up job names and conclusions for the selected run attempt
outside a Git checkout without changing your shell's `GH_REPO`. Failed lookups
still produce warnings and leave job evidence unavailable, not zero.
The rich-run budget is shared across those observed workflows under one two-minute deadline
and the pass's API ceiling;
reaching this acquisition limit is reported and publishes partial collected evidence.
The first accepted JSONL run is published promptly; subsequent runs are grouped
on a one-second cadence or at 16 records, with pending evidence flushed at EOF
or a collection error. They pass through the production canonical normalizer and
are ingested into PostgreSQL while collection continues. One owned ingestion
process reuses its connection pool for the session instead of restarting for each
record. After initial full ingestion, streamed groups use explicit Run-bundle
deltas: only accepted Runs, supplied children and structural parents are
updated, rather than replacing every canonical row. Streamed child coverage is
partial, so missing same-attempt evidence is retained; newer attempts replace
older-attempt details. Replays are idempotent and older observations cannot undo
newer accepted evidence. Final reconciliation remains a full verified snapshot.
The private cache still contains a complete canonical recovery snapshot. Its
immutable, content-addressed shards group at most 16 Runs and target 1 MiB per
JSONL file (an individual record is never truncated to fit). A checksum-covered
private index locates changed Runs, globally identified Issues and expiring
detail. Streamed publications rewrite those groups and shared inventory, not
the retained Run history; a legacy cache is repartitioned once. Manifest/index
bookkeeping still scales with retained identities. Every manifested canonical
shard remains subject to server integrity verification; this optimization does
not remove server-side verification or statistical costs.
The updated physical layout requires fresh,
provisioned canonical storage, not automatic migration of an existing database.
Database commits and normal revision subscriptions update the open data
status dialog and active views; its run count and latest-run timestamp remain
canonical query results, not estimates from CLI progress events. The normal revision
subscription refreshes the active dashboard. The final summary reconciles those
provisional records by run identity, rather than counting them twice. Stream
completion and the command exit status are checked separately; a summary alone
does not establish successful collection.
Refresh reuses analyses and artifacts, but fetches fresh run-discovery lists
rather than replaying a stale open-ended cached listing. Older profile-owned
run directories may be pruned to enforce the artifact budget; external caches
are never pruned. Canonical parsing runs inside the native CLI, without invoking
gh-aw's optional Node-based Markdown report parsers.
Artifact normalization reads only selected matching-attempt run directories,
rejects symlinks and nonregular files, and limits each admitted file to 16 MiB
and each repository's artifact input to 32 MiB. Oversized or malformed evidence
fails the refresh rather than publishing a truncated success. Cache files can
contain private repository evidence; protect directory ACLs on Windows, where
POSIX mode bits are not sufficient.
A failed refresh preserves previously published evidence, including already
admitted streamed runs, without advancing its history checkpoint. A separate
status update reports the failure rather than replacing evidence with empty data.
It updates only the inventory checkpoint, preserving canonical shards and their
index. The manifest selects the committed checkpoint; on restart the CLI repairs
an interrupted fixed-name inventory/bundle replacement from private,
checksum-verified checkpoint bytes. Full reconciliations also collect unreferenced
immutable preparations, without putting a directory scan on the streaming path.

The focused scaling benchmark can be repeated with:

```bash
go test ./internal/cli -run '^$' -bench '^BenchmarkDashboardSmallPublication$' \
  -benchmem -benchtime=20x -count=3
```

In one Linux/amd64 run, median fixed 16-Run updates over 10,000 retained Runs
and their Tool records fell from 129 ms / 39.6 MB allocated with whole-history
rewriting to 14.4 ms / 5.28 MB with incremental shards. At 100 retained Runs the
medians were 2.17 ms / 565 KB and 6.35 ms / 302 KB respectively: file durability
flushes add fixed overhead, so this is a scaling improvement, not a
claim that every tiny cache is faster. These are local publication measurements,
not end-to-end PostgreSQL or acquisition latency guarantees.

`gh cao dashboard` collects and refreshes automatically while serving.
To force one bounded collection and PostgreSQL ingestion pass without serving:

```bash
gh cao dashboard collect --repo OWNER/REPOSITORY --json
```

This uses the same streaming path, cache, history checkpoints and API limits.
It never bypasses an active collection lock. For benchmarks, use a separate
`--cache-dir` to obtain an independent managed PostgreSQL instance; do not point
an explicit database connection at the live namespace. JSON reports retained
record counts, publication/ingestion counts, setup time, total collection time,
and exclusive wall-time attribution for GitHub CLI discovery, gh-aw logs,
normalization, snapshot writing and PostgreSQL ingestion. Logs time excludes
downstream processing; concurrent acquisition may overlap it. Coverage remains
partial, including after a successful pass. `--timeout` defaults to five minutes.
The ingester's connection setup is included in `setup_ms`; the PostgreSQL phase
measures requests to that persistent process.

Maintenance
controls use a separate private, durable command queue, not the canonical snapshot.
They accept only declared gh-aw maintenance actions. Repository **Update** runs
`gh aw upgrade --repo OWNER/REPO --create-pull-request` for every exact CAO-managed
repository or built-in repository, even without retained version/source evidence.
Workflow-specific updates still run `gh aw update`. Publishing updates and upgrades
require pull-request publication and execute directly after confirmation in the
dashboard. No additional terminal prompt is required. The gh-aw maintenance commands run as `gh aw` through the
operator's installed gh-aw extension, using the operator's GitHub CLI identity; credentials never reach the
read-only Go dashboard host. Closing output only detaches; canceling a command
terminates its owned process tree. Retries require fresh dashboard confirmation.
An interactive terminal is not required. Native execution
is currently supported on Unix. On Windows these actions are copy-only: the
dashboard shows each command for you to paste into the terminal.
No maintenance command runs merely because the dashboard starts, and this mode
does not mutate remote runs, dispatch workflows or enable hosted execution.
Campaign row controls run the native `gh cao campaigns mode live|preview CAMPAIGN`
and `gh cao campaigns enable|disable CAMPAIGN` commands for exactly one declared
campaign after dashboard confirmation. Mode changes edit only the local
`.github/workflows/cao.json` and are never committed or pushed; review and commit
them like any other policy change. Enable and disable act on the control
repository's own campaign workflows through the operator's GitHub CLI identity
and never reach target repositories.
The native adapter uses the ordinary local server. Its
endpoints require bearer authentication and same-origin mutation requests in
addition to explicit dashboard confirmation.

`github/gh-aw` is a protected upstream source, excluded case-insensitively from
all local dashboard operations even when configured or explicitly selected.
Repository/workflow operation lists and bulk targets omit it; admission and the
native executor enforce the same restriction. Repository enrollment rejects its
exact name and skips it in wildcard matches. Read-only evidence remains available,
and sibling repositories such as `github/gh-aw-actions` are not excluded.

The local dashboard watches `.github/workflows/cao.json` for configuration
changes. Valid exact repository entries refresh through canonical inventory
ingestion and the existing revision subscription, including after **Add repositories**.
In explicit `--repo` sessions, the current checkout and selected repositories
remain in the inventory even when omitted from policy. In the interactive
session, the monitoring list contains only repositories approved in the dashboard.
Configured repositories with no collected workflows
remain visible with unavailable compiler evidence. Invalid changes retain the
last validated configuration and report a reload error. Editing policy does not
widen collection scope. Update/upgrade admission and native
execution each recheck the current validated CAO configuration: exact configured
repositories and explicit campaign/workflow/operation targets must satisfy owner
and repository bounds. Owner-wide bounds alone grant no discovery or arbitrary
repository access. Revoked or invalid policy rejects queued work before execution.
This grants no workflow activation, credential or hosted execution authority. Authentication
and storage settings still require an explicit server restart.

For source development, build the server and site and pass both
`--server-executable PATH` and `--site PATH`. Release builds package these assets
automatically; source builds deliberately do not fetch or build tools at runtime.

### Release evidence

`gh cao evidence` groups read-only operator evidence collection. The initial
`release` subcommand reuses existing package/promotion workflow runs and optional
Azure deployment receipts; it does not build, publish, promote, deploy, change
authority, or configure evidence retention. It runs entirely in Go with no Node.js
or repository checkout required:

```bash
gh cao evidence release \
  --repo githubnext/gh-cao \
  --revision FULL_40_CHARACTER_SOURCE_SHA \
  --image ghcr.io/githubnext/gh-cao/cao-server@sha256:EXACT_64_CHARACTER_DIGEST \
  --package-run PACKAGE_RUN_ID \
  --output /secure/evidence/release-evidence.json
```

Optionally add `--promotion-run RUN_ID` or
`--verify-provenance`. The last option invokes `gh attestation verify` with exact
source/image/reusable-publisher constraints and requires the package run attempt
to match. Existing GitHub/registry read authentication is required; do not put
credentials in arguments. The new output uses mode `0600` where supported and
is never overwritten; operators must restrict destination-directory ACLs,
especially on Windows where POSIX mode bits do not enforce private access.
GitHub.com/GHCR are currently supported. Errors exit nonzero; optional unavailable
evidence stays unknown in the JSON.

The report always remains `incomplete`: approval references do not establish
independent approval, configured Azure image read-back is not measured running
image identity, and local source-built Azure images remain development-only.
Owners must retain original artifacts, signed bundles and verification receipts
through their approved evidence channel and supply independent retention,
governance and examination-period evidence. See the
[release evidence boundaries](https://github.com/githubnext/gh-cao/blob/main/server/README.md#owner-selected-release-evidence-collection).
This command requires an extension release containing it; merging source alone
does not update an installed binary.

## GitHub CLI extension

Install the extension with GitHub CLI, then run guided setup from an existing
control-repository checkout's root:

```bash
gh extension install githubnext/gh-cao
gh cao --version
gh cao setup
```

:::tip[SAML-token installation failure]
If `gh extension install` fails because your token lacks cross-organization
SAML authorization, use the [curl installer](#control-plane-installer):

```bash
curl -fsSL https://raw.githubusercontent.com/githubnext/gh-cao/main/install-gh-cao.sh | bash -s -- --setup
```

This fallback requires Bash, curl, Git, Node.js 24+, and GitHub CLI 2.68+ signed
in for the control repository. Public tool downloads are anonymous; stored
credentials remain available for control-repository and runtime-provenance access.
:::

### GitHub CLI release discovery

CAO releases include native binaries for GitHub CLI discovery.
There is intentionally no root executable script:
CAO ships a standalone Go binary, not a source-building or Node.js launcher.
GitHub CLI classifies the extension using `releases/latest` before selecting a
`--pin` tag, so maintainers must keep complete native assets in the latest stable
release. Do not modify immutable historical releases to repair discovery.

Refresh a GitHub-CLI-managed extension with:

```bash
gh extension upgrade gh-cao
gh cao --version
```

Rerun `install-gh-cao.sh` only for an installer-managed extension.

Extension installation alone does not install the control-repository runtime
or `gh-aw`. `gh cao setup` prepares them as needed. Upgrade the extension to
receive new commands and fixes; merging source does not update an installed binary.

### Guided runtime preparation

`gh cao setup` runs from an existing GitHub checkout's root. It prepares missing
monitoring runtime files and missing baseline policy, then configures exact
repository scope and authentication. It does not configure Pages or ask for
public-publication consent. It stages the root
package with gh-aw in an isolated checkout, verifies the selected stable
release's exact runtime provenance and file checksums, and checks all
destinations before adding files. Existing policy is read, not replaced with a
baseline. Invalid policy and conflicting runtime files fail closed. Complete
runtime installs are reused; use `gh cao update --campaign root` for upgrades.

Run `gh cao setup runtime` from the intended control checkout to prepare only
the bare files and local tooling. It uses the same installer as guided setup,
but does not create or change CAO policy, configure credentials or monitoring,
change GitHub settings, add an operation, commit, push, or run workflows.
Review and publish those files separately before relying on them in Actions.
Guided setup will not publish policy alone when runtime from an earlier
invocation is still unpublished.

Control repositories receive the reviewed dashboard and shared control resources,
`dashboard/`, and `.github/`, not tests, screenshots, contributor tooling, or
plugin files. Normal materialization downloads a prebuilt exact-SHA archive,
without install-time npm. Stable versions use release assets; main/SHA installs
use successful Actions artifacts retained for 90 days, waiting at most five
minutes for an already active exact-SHA runtime build. Artifact and attestation
access needs authenticated GitHub CLI even when public tool downloads are
anonymous. See the [runtime provenance contract](https://github.com/githubnext/gh-cao/blob/main/specs/repository-layout-and-installation.md#41-provenance).
Dashboard builds still install their production npm dependencies.

Missing `gh-aw` is installed at the selected catalog's minimum version. Setup
never silently upgrades an existing older or broken extension. It does not need
Node.js locally. `gh cao init` remains an optional, policy-only local preparation
command for scripting; it is not a prerequisite and does not configure remote
settings. Both paths construct the same exact, campaign-free baseline policy.

Create or clone repositories explicitly with `gh repo create` or `gh repo clone`
before setup. Setup never creates repositories, enrolls campaigns, or dispatches
workflows. A failed or cancelled setup can leave prepared runtime files and
already applied credential settings; inspect them before retrying.
After approval, brief progress lines identify each setup step before it starts,
including release download, workflow preparation, authentication, and
policy saving. Progress goes to stderr, keeping `--json` stdout machine-readable.

Interactive setup offers a separate **“Commit and push these CAO monitoring
changes? [y/N]”** after configuration. It shows a one-line change summary,
with additions in green and deletions in red when terminal color is enabled.
The complete diff is in a temporary file available while the prompt is open;
file-by-file statistics and the policy patch are not printed inline.
Review uses an isolated Git index and does not stage your files. Only the exact
runtime/package files prepared by this setup and policy are eligible, never
unrelated files, including files alongside the runtime.

Approval requires an empty real index, a matching single origin push destination,
and a default-branch checkout exactly synchronized with the remote (or both
unborn for an empty repository). Setup rechecks Git/file state after review,
commits the reviewed changes, and pushes normally without force, extra tags,
submodule pushes, or protection bypasses. Existing local commits, staged changes,
feature branches, or uncommitted runtime from an earlier setup require manual
publication. Commit failures leave staging for inspection; push failures retain
the local commit with recovery guidance.

Success reports Actions and known dashboard URLs as **deployment pending** and
returns immediately: no workflow dispatch, polling, or deployment wait.
Interactive color output separates the success message from the prompt, highlights
the link labels, and underlines the URLs. Redirected, no-color, and accessible
output stays plain.
`--json` includes `publication.status` and, after a push, its commit, links, and
`deploymentStatus: "pending"`. Declining or cancelling publication leaves
configuration local. Unattended/CI setup never commits or pushes.

### Linear, Jira, and Azure DevOps webhook setup

`gh cao setup linear`, `gh cao setup jira`, and `gh cao setup ado`
(`azure-devops` is an alias) prepare an existing webhook gateway to receive
issue-service events. These native commands work offline and print service
configuration instructions and a secret-free gateway enrollment fragment.
They do not provision a gateway, register a webhook with the provider, modify
policy, upload credentials, or activate workflows.

Supply your existing public HTTPS gateway URL, a unique source route, the
provider's canonical resource prefix and native scope, exact destination
**GitHub numeric repository IDs**, and an explicit future expiry:

```bash
gh cao setup linear \
  --gateway-url https://hooks.contoso.com \
  --source-id linear-acme \
  --resource-url-prefix https://linear.app/acme/issue/ \
  --scope LINEAR_ORGANIZATION_ID \
  --destination-repository-id 123456789 \
  --expires-at 2030-01-01T00:00:00Z

gh cao setup jira \
  --gateway-url https://hooks.contoso.com \
  --source-id jira-app \
  --resource-url-prefix https://example.atlassian.net/rest/api/3/issue/ \
  --scope APP \
  --destination-repository-id 123456789 \
  --expires-at 2030-01-01T00:00:00Z

gh cao setup ado \
  --gateway-url https://hooks.contoso.com \
  --source-id ado-app \
  --resource-url-prefix https://dev.azure.com/acme/_apis/wit/workItems/ \
  --scope AZURE_PROJECT_ID \
  --collection-id AZURE_COLLECTION_ID \
  --destination-repository-id 123456789 \
  --expires-at 2030-01-01T00:00:00Z \
  --json --output /secure/deployment/ado-webhook-setup.json
```

Replace all example identities and choose a suitably bounded expiry. Repeat
`--destination-repository-id` for multiple explicitly approved destinations.
`--json` emits the preparation report for automation; `--output` saves it to
a new mode-`0600` file without overwriting files or symlinks. Its parent directory
must exist; restrict directory ACLs too, especially on Windows.
`--dry-run` never creates that file. No provider API token or webhook secret is
accepted as a flag or included in the report.

Complete the printed instructions in the provider's administration interface:

| Service | Webhook configuration | gh-aw trigger | Matching safe outputs |
| --- | --- | --- | --- |
| Linear | Workspace settings → API → Webhooks; select Issue events and the intended workspace/team scope. Use the generated receiver URL. Preserve `Linear-Signature`, `Linear-Delivery` and the signed `webhookTimestamp`; the receiver requires timestamp freshness within one minute. | `linear_issue`, scoped by `organization-id` | `linear-create-issue`, `linear-update-issue`, `linear-add-comment` |
| Jira | Jira administration → System → WebHooks; select issue created/updated/deleted events and restrict the project. Configure a webhook secret and ensure signed deliveries include `X-Hub-Signature: sha256=…` and `X-Atlassian-Webhook-Identifier`. Unsigned webhook configurations are unsupported. | `jira_issue`, scoped by `project` | `jira-create-issue`, `jira-update-issue`, `jira-add-comment`, `jira-add-label` |
| Azure DevOps | Project settings → Service hooks → Web Hooks; create subscriptions for `workitem.created`, `workitem.updated`, and `workitem.deleted` in the intended project. Configure HTTPS Basic authentication with username `cao` and a dedicated receive-only password. | `azure_devops_issue`, scoped by `project_id` | `ado-create-work-item`, `ado-update-work-item`, `ado-comment-on-work-item`, `ado-assign-work-item`, `ado-link-work-items`, `ado-upload-workitem-attachment` |

Store the provider signing secret (or Azure hook password), 32–512 bytes, only
in the **receive deployment's secret manager** under the generated
`CAO_GATEWAY_SOURCE_…` name. `--secret-env` selects another valid receive-only
name. Optional rotation uses the corresponding `_PREVIOUS` environment name.
Never reuse outbound API credentials or place secret values in policy, generated
reports, command arguments, workflow inputs, or committed files.

Review and merge the generated source entry into the gateway policy's
`externalSources`, preserving existing entries, choosing unique source IDs and
secret names, and advancing the reviewed policy revision. This is gateway
enrollment, **not** a replacement for `.github/workflows/cao.json`. Enroll each
destination independently in managed discovery; the gateway requires fresh,
approved compiled workflow inventory and private destinations. Restart the
receiver after adding a source. Deploy the receiver and dispatch roles with
their separately scoped credentials and durable operational storage before
testing delivery. GitHub Pages is not a webhook receiver.

In the destination workflow, declare the matching scoped gh-aw trigger and
only the safe outputs required by its mission. Configure outbound credentials
separately in GitHub Actions secrets:

- **Linear:** `LINEAR_API_KEY`; issue creation also needs a trusted `team-id`
  or `LINEAR_TEAM_ID` secret. An optional project can be fixed by `project-id`
  or the `LINEAR_PROJECT_ID` variable.
- **Jira:** `JIRA_USER_EMAIL` and `JIRA_API_TOKEN`. Explicitly set your own
  trusted `JIRA_BASE_URL` through `safe-outputs.env`; never rely on an upstream
  example tenant.
- **Azure DevOps:** `AZURE_DEVOPS_EXT_PAT` by default, or an explicitly configured
  supported `SYSTEM_ACCESSTOKEN`. Fix the intended organization/project and
  output targets in reviewed workflow configuration.

These names map to gh-aw v0.92.0; consult your installed compiler's
[safe-output reference](https://github.github.com/gh-aw/reference/safe-outputs/)
for destination options and limits. Compile changed workflows, review the
generated locks, and keep rollout in review mode unless separately authorized.
Neither receiving a webhook nor possessing a provider token grants CAO authority.
Test a real scoped event, check provider delivery status and gateway admission,
then verify the intended workflow and declared output. Setup reports preparation
only, never successful delivery or live provider access. See the
[external-source gateway contract](https://github.com/githubnext/gh-cao/blob/main/specs/rfc-033-webhook-gateway.md#622-independently-enrolled-external-sources)
for authentication, normalization, expiry and dispatch requirements.

### Optional ADX destination setup

`gh cao setup adx` prepares the existing hosted server's **snapshot-only** ADX
integration. It runs offline without Node.js, Azure CLI, a checkout, or GitHub
authentication. Supply an existing public-cloud Kusto query endpoint/database,
Entra application identity and exact canonical repository IDs already collected
in your CAO namespace, not repository names to resolve or wildcard scope:

```bash
gh cao setup adx \
  --endpoint https://CLUSTER.REGION.kusto.windows.net \
  --database CaoAnalytics \
  --tenant-id 11111111-1111-1111-1111-111111111111 \
  --client-id 22222222-2222-2222-2222-222222222222 \
  --repository-id EXACT_CANONICAL_REPOSITORY_ID \
  --data-approved --single-replica \
  --output /secure/deployment/adx-environment.json
```

Replace the example identity and scope with reviewed values. Repeat
`--repository-id` for up to 1,000 unique IDs. Explicit `--data-approved`
acknowledges that the corpus/use and actual destination meet applicable service
terms, privacy and governance; `--non-personal-data` is the alternative approval
for non-personal, non-regulated data. `--single-replica` confirms exactly one
exporter, durable operational state and a persistent worker lifecycle.
These acknowledgments do not verify suitability, authority, topology or access.

Stdout is always a JSON environment object with string values, including
`CAO_ADX_ENABLED=true` and explicit trace/mining disables. `--output` additionally
creates that object as a new mode-`0600` file, never overwriting existing files
or symlinks; its parent directory must exist. Restrict directory ACLs as well,
especially on Windows where POSIX modes do not enforce private access.
`--dry-run` prints the same settings but never creates the output file.
No ambient ADX settings or credentials are read. Optional `--interval` defaults
to `30s` (range `1s`–`1h`) and `--max-storage-bytes` defaults to 50,000,000,000
(range 1 MiB–1 TiB).

Review and apply `cao-dashboard adx schema` to the destination separately before
deployment. Map the JSON keys to environment settings in your existing
single-replica hosted PostgreSQL deployment; this is not a shell script or
deployment-bundle configuration file, and setup does not apply it.
Inject the omitted `CAO_ADX_CLIENT_SECRET` directly from the deployment secret
manager, never a flag, reviewed policy, or committed document. The generated
profile intentionally disables any existing traces/mining when applied; separate
trace enablement requires its own reviewed scope, content/rights approvals and
durable spool configuration. No resources, schema, credentials, policy,
collection, deployment, live traces, mining or model training are changed by
this command. See the [ADX operator contract](https://github.com/githubnext/gh-cao/blob/main/server/ADX-INGEST.md)
and [trace contract](https://github.com/githubnext/gh-cao/blob/main/server/ADX-TRACES.md).

### Control-plane installer

Use the root installer as a fallback when SAML-restricted tokens prevent
GitHub CLI extension installation:

```bash
curl -fsSL https://raw.githubusercontent.com/githubnext/gh-cao/main/install-gh-cao.sh | bash
```

The installer registers `gh cao` directly in GitHub CLI's data directory,
following the gh-aw installer pattern, without requiring Go or a repository
rename. It honors `XDG_DATA_HOME` and Windows `LOCALAPPDATA`, defaulting to
`~/.local/share/gh/extensions/gh-cao`. Rerun the installer to update this
manually installed extension; `gh extension upgrade` does not manage it.
Linked/source installations are not overwritten. Release binaries use the
`gh-cao-OS-ARCH` naming convention, with `.exe` for Windows, and cover Linux,
macOS, and Windows on amd64 and arm64. `checksums.txt` contains their SHA-256
digests. Downloads fail closed unless the asset's exact checksum and embedded
version match. Verification finishes before replacing an existing binary.
It installs `gh aw` using the upstream
[`install-gh-aw.sh`](https://github.com/github/gh-aw/blob/main/install-gh-aw.sh),
passing the required version and keeping upstream checksum verification enabled.
The upstream installer runs without token environment variables or the Actions
`INPUT_VERSION` override that would select authenticated extension installation.
Public CAO release metadata, binaries, checksums, and the upstream installer
are fetched anonymously, ignoring curl configuration that could inject
authentication. No credentials are cleared from the parent environment,
GitHub CLI configuration, or keychain. Authenticated control-repository
creation and setup retain the operator's sign-in.
Anonymous API rate limits or network errors fail closed; they do not trigger
an authenticated download fallback.
An explicit catalog source `githubnext/gh-cao@vX.Y.Z` selects the same
extension tag, including a published prerelease with that tag; otherwise the
installer selects the latest published CAO `vX.Y.Z` release, including prereleases
but excluding drafts. Main/SHA and local catalog
sources still select their own runtime revision independently.
Node.js 24+ is required by this installer, but not by native setup
or the other Go operator commands.

### Command reference

For local development, build with `make build` and use `./gh-cao` directly, or follow the
[local extension installation guide](https://github.com/githubnext/gh-cao/blob/main/CONTRIBUTING.md#go-extension-development)
to invoke it as `gh cao`.

| Surface | Commands | Execution |
| --- | --- | --- |
| Policy and workflow controls | `init`, `campaigns mode`, `campaigns enable`, `campaigns disable` | Native Go; `init` is optional local policy-only preparation, not runtime, Pages, or credential setup. |
| Standalone workflow installation | `add WORKFLOW [--force] [--engine ENGINE] [--publish]` | gh-aw installs and compiles; CAO registers the standalone workflow in policy. Interactive publication and first run require separate approvals. |
| Standalone review dispatch | `run WORKFLOW --target OWNER/REPO` | Native Go verifies published workflow and current policy, then dispatches one exact target in review mode. |
| Campaign installation | `add CAMPAIGN [GH_AW_ADD_OPTIONS...]` | Native Go; gh-aw owns installation records and workflow generation, Go materializes campaign resources and merges policy. No Node runtime required. |
| Onboarding and authentication | `setup`, `setup auth github-app\|enterprise-app\|hosted-cli\|token` | Native Go; setup prepares missing monitoring runtime and policy, scope, and authentication, preserving separate read/write and hosted-executor credentials. It does not configure Pages. |
| Issue-service webhook setup | `setup linear`, `setup jira`, `setup ado` (alias `setup azure-devops`) | Native Go; offline enrollment preparation and provider instructions, with separate receive secrets and outbound safe-output credentials. |
| Cooperative admission | `setup admission`, `admission status`, `admission disable` | Native Go; configure admission with `setup admission`. Configures or inspects non-secret Actions variables, not server deployment or enrollment authority. |
| Deployment bundles | `deploy init`, `deploy generate`, `deploy check` | Native Go; offline resolution of generated TOSCA 1.3 requirement graphs, review-only Container Apps bundles from `aspire publish`, Mermaid manifests and dependency/drift checking. No deployment or App changes. See [bundle generation](deployment-topology.md). |
| Lifecycle | `repos add OWNER/REPO`, `update`, `upgrade-gh-aw` | Native Go; gh-aw still owns workflow generation and campaign installation records. |
| Read-only analysis | `download`, `pages`, `queries`, `query-info`, `prompt`, `query`, `gh runs\|issues\|prs`, `computation intelligence\|runtime-health`, `api-cost`, `mcp` | Native Go using PostgreSQL canonical read sessions, hosted queries where declared, and declarative Dashboard Language evaluation. |
| Workflow value | `value publish`, `value enable`, `value disable` | Publish prepared evidence to a hosted dashboard, or edit reviewed local policy for recurring collection of one workflow. |
| Operator evidence | `evidence release` | Native Go; bounded read-only GitHub references, optional provenance verification and development Azure receipt summaries. No Node runtime or checkout required. |
| On-demand dashboard | `dashboard` | Native Go; bounded collection with automatically managed local Docker/Podman PostgreSQL unless a connection is specified. No remote mutations, policy, Actions, or runtime installation. |
| Installation diagnostics | `doctor`, `version` | Native Go. `doctor` checks GitHub CLI, gh-aw, authentication, and basic local policy structure and compiler pin. |
| Workflow-agent evidence APIs | `download`, `pages`, `queries`, `query-info`, `prompt`, `query`, `gh runs\|issues\|prs`, `computation intelligence\|runtime-health`, `mcp` | Supported `gh cao COMMAND` APIs inside agentic workflows, including their installed runtime dependencies; intentional overlap with operator reads, not deprecated duplicates. |
| Canonical artifact import | `cao-dashboard ingest --source DIRECTORY` | Explicit verified canonical JSONL ingestion into provisioned PostgreSQL; no raw-log database conversion. |
| Dashboard maintenance | `scripts/dashboard-query-complexity.mjs`, `scripts/prune-dashboard.mjs` | Repository-local analysis of authored Dashboard Language documents, not a second database backend. |

This table groups commands by responsibility, not by interchangeable executables.
Inspect the executable trees with `gh cao --help`,
`gh cao --help`, and `cao-dashboard --help`; use native
subcommand help to inspect each registered child and its flags. `help` is built-in
discovery, not another operation. `pages` remains dashboard-page discovery in both
the operator and Node runtimes.

`cao-dashboard` owns server hosting and administration, including
`serve`, `serve-hosted`, `serve-pages`, `ingest`, `collect`,
`backfill`, `execute-cli`, `hosted-cli queue`, `database`, `admission validate`,
`audit`, `doctor`, `app-key-check`, `compile-queries`, `benchmark-queries`,
`otel-smoke`, `simulate-api`, and `simulate-webhooks`. Its read-only `doctor`
checks server state, data, queries, and collection; it is distinct from the
operator installation `doctor`. File-database repair commands are removed.
See the [server reference](https://github.com/githubnext/gh-cao/blob/main/server/README.md)
for deployment and administration contracts.

Other server binaries are separate process boundaries, not `gh cao` subcommands:
`cao-webhook-gateway` selects isolated receive, dispatch, local, or discover roles;
`cao-cli-relay` wraps a hosted workload inside its network-isolated container.
The npm `cao` bin and `npm run dashboard:data -- <command>` invoke the same
Node entry point, not additional command registrations. npm dashboard serving
scripts wrap `cao-dashboard`; they do not move server operations into Node.

The extension is **entirely Go** and does not execute Node.js, npm, or installed
JavaScript modules. Its default reviewed dashboard catalog, canonical source
projections, and MCP contract are embedded from the same JSON documents used by
the dashboard. `pages`, `queries`, `query-info`, and definition-only `prompt`
work outside an installed control repository. Use `--dashboard FILE` to read
an explicit dashboard document and its directory-confined fragments.

Evidence queries use a consistent PostgreSQL read session through the bundled
Go server. They do not bootstrap schemas, migrate storage or repair files.
Acquire verified canonical JSONL with `gh cao download --url URL`, then
ingest into the selected PostgreSQL namespace; no Actions workflow publishes a
snapshot artifact. `gh cao dashboard` manages its own local database by default.
Policy mutations still operate on the current
control checkout; the executable does not grant rollout authority.

```bash
gh cao setup
gh cao setup --repository 'my-monalisa-org/*'
gh cao setup auth github-app --help
gh cao setup auth enterprise-app --help
gh cao setup auth hosted-cli --help
gh cao setup auth token --help
gh cao add daily-repo-status
gh cao add githubnext/gh-cao/dependabot
gh cao repos add acme/example-service
gh cao run daily-repo-status --target acme/example-service
gh cao campaigns mode preview dependabot
gh cao campaigns enable dependabot
gh cao campaigns disable dependabot
gh cao doctor --json
gh cao pages --json
gh cao query campaign-runs --param campaign=dependabot
```

All help works offline, including `gh cao setup --help` and
`gh cao campaigns --help`. Campaign mode and enablement controls are available
under `campaigns`. Workflow and campaign installation use `gh cao add`.
Repository enrollment uses `gh cao repos add OWNER/REPO`; root-level `add`
installs standalone workflows or campaign packages, not repositories.
Standalone workflow registration and its optional first run require
`github/gh-aw` v1.5.2 or newer for `gh aw parse`. Install a compatible
extension before retrying if parsing fails; CAO does not change policy or fall
back to a local metadata parser if parsing or import resolution fails.
First-run metadata comes from the published commit, while imports resolve from
the local workflow directory; unavailable imports prevent the offer.
Authentication is grouped under `gh cao setup auth`; there is no root-level
`gh cao setup-auth` command. Run `gh cao setup` without a subcommand for guided
control-plane setup, or configure credentials independently with
`gh cao setup auth github-app`, `gh cao setup auth enterprise-app`, or
`gh cao setup auth token`. Each authentication profile retains its existing
options, dry-run behavior, credential prompts, and separate read/write scope.
The token profile uses one read/write PAT pair for the control repository's
owner. Read scope is the control repository plus exact policy enrollment;
write scope defaults to the control repository and `--write-repository`
replaces it. Cross-owner PAT scope is rejected; use Apps for multi-org access.
Preview with `gh cao setup auth token --repo OWNER/CONTROL --dry-run` before
configuring the pair through secure prompts.
New `github-app` installations on github.com preselect the read App's control
repository plus exact allowlist, and the write App's control repository or
explicit `--write-repository` replacement scope. Review and approve the
preselected repositories on GitHub. Existing installations retain **Configure**;
GHES/data-residency hosts retain manual selection. Missing/invalid IDs, failed
lookups, or more than 100 repositories stop preselection without widening or
truncating access; see [limits and recovery](control-plane-authentication.md#configure-private-github-apps).
Installation coverage is still verified, `--dry-run --repo OWNER/REPO` stays
offline, and `--no-open` prints browser URLs.
After wildcard expansion, guided setup skips authentication prompts when every
remote target is confirmed public, using Actions' built-in token for public-only
monitoring. The control repository itself may be private or internal: its own
job token can read it without an App or PAT. Fresh setup leaves the authentication
mode unset and stores no credentials. An existing conflicting repository or
inherited organization mode receives an explicit `workflow-token` override.
Review still requires confirmation; setup has no Pages publication step.
Nonpublic remote targets or unknown visibility
never qualify; lookup failures stop setup. For authenticated operations, use
`gh cao setup auth`. Its unattended monitoring shortcut is to repeat
`--repository OWNER/REPO` or pass a quoted `OWNER/*` to snapshot
currently public repositories. This public monitoring quickstart does not
publish evidence to Pages; exact private/internal remote inputs fail. It enables no agent execution or
campaigns. Review and publish the resulting exact policy. Public evidence is
marked partial when logs/artifacts or authenticated enrichments cannot be
guaranteed; it is not reported as complete zero activity.
The dedicated hosted-executor App profile also runs natively, without a Node
runtime or installed control checkout:

```bash
gh cao setup auth hosted-cli --repo OWNER/CONTROL \
  --target-repository OWNER/TARGET --private-key-out /secure/bootstrap.pem
```

It creates a separate private App with exactly actions, contents, pull requests,
and workflows write plus metadata read. Targets are explicit same-owner
repositories, never inferred from policy. GitHub's browser flow requires creation
and installation approval with **Only select repositories**. New github.com
installations preselect only the control repository for review; repository-admin
additions to an approved installation retain their browser fallback when denied.
`--app-name`, repeatable `--target-repository`, `--no-open`, and `--dry-run` are
supported. Dry-run prints the manifest, targets, and executor environment names
without contacting GitHub or requiring a key destination.

The private key is written to a new mode-`0600` temporary bootstrap file, never
overwritten or printed. Import it into the `execute-cli` deployment's secret
manager, then securely remove the file. A failed post-creation verification keeps
the downloaded key for recovery but does not print success configuration.
Keep it separate from dashboard login and Actions read/write credentials.
Setup does not change policy, Actions secrets, authentication mode, or enable
hosted execution. The retired Node profile fails before any side effects and
directs operators to `gh cao setup auth hosted-cli`; it does not wrap Go.
The native JSON result for authentication retains `command: "setup-auth"`.
`gh cao setup auth token --help` also works offline. Campaign installation through
`add` and package updates through `update` retain gh-aw option passthrough.
JSON output, repeatable query parameters, stdin queries, interactive
secret prompts, and command exit codes retain their existing contracts.
`gh cao run WORKFLOW --target OWNER/REPO` is a bounded native route for a
published standalone workflow. It requires the control checkout's local
default-branch HEAD to match the remote, an active `workflow_dispatch` workflow with an
explicit `safe_output_mode` input, and an exact target inside current CAO
policy. It dispatches one target in `review` mode with safe outputs routed to
the control repository. Each additional target requires a separate explicit
command; campaigns and bulk fleet dispatch are not accepted by this command.
The dashboard action additionally requires a clean checkout before invoking the
command. The run can spend Actions minutes and AI credits.

### `gh cao add WORKFLOW_OR_CAMPAIGN`

`gh cao add` is the single native command for installing a standalone CAO workflow
or a campaign package. There is no campaign-installation subcommand.
Both installation kinds use gh-aw;
CAO verifies and registers standalone workflows or materializes and merges
declared campaign workers without widening policy.

| Operation | Command |
| --- | --- |
| Install one standalone workflow | `gh cao add WORKFLOW [--force] [--engine ENGINE] [--publish]` |
| Install a campaign package | `gh cao add CAMPAIGN [GH_AW_ADD_OPTIONS...]` |
| Enroll one exact repository | `gh cao repos add OWNER/REPO` |

```bash
gh cao add daily-repo-status
gh cao add daily-repo-status@FULL_COMMIT_SHA
gh cao add githubnext/gh-cao/.github/workflows/daily-repo-status.md@main
gh cao add https://github.com/githubnext/gh-cao/blob/main/.github/workflows/daily-repo-status.md
gh cao add ./my-report.md --force
gh cao add githubnext/gh-cao/dependabot@FULL_COMMIT_SHA
gh cao add ./dependabot --force
```

Bare catalog workflow names resolve to CAO's
`.github/workflows/` directory, not gh-aw's implicit `workflows/` directory.
The published `githubnext/gh-cao/daily-repo-status` and `repo-status` shorthands
remain workflow sources. Explicit `.md` sources and GitHub blob URLs also select
workflow installation. Campaigns use `OWNER/REPO[/PATH][@REF]` coordinates or
existing local directories; trailing options are passed unchanged to gh-aw.
Missing explicit local directories fail rather than resolving remotely.
Standalone workflows accept only `--force` and `--engine`; custom install
directories, renames and gh-aw publication flags are not accepted because the
source must retain its exact standalone CAO identity.

After gh-aw succeeds, CAO verifies the installed standalone import and compiled
lock, then atomically registers the workflow in `control-plane.workflows`.
New entries set `mode: review`, `max-mode: review`, and `max-repositories: 1`.
Existing entries (including disables and live settings), defaults, campaign
policy and scope are preserved. Missing policy gets the same exact-current-
repository baseline as `init`; prepare the runtime separately with `setup`.
Failed installs do not mutate policy; files left by a partial installation are
reported for inspection. Repeating with `--force` never resets policy.

Interactive standalone workflow additions offer commit/push of only the installation changes using
the same review safeguards as setup. Pre-existing edits to an installation file,
a staged index, a non-default branch or unsynchronized remote block automated
publication. Unrelated work is never staged. After successful publication, a
separate default-No confirmation can request a first review run through `gh aw
run` on the published default branch, with target/required inputs and explicit-scope
checks. CAO verifies the branch still points at the published commit before
dispatch, then checks the returned run's workflow and SHA against that commit.
This can spend AI credits and create outputs; CAO admission still applies.
Unavailable remote workflows and unknown dispatch outcomes are reported without
automatic retries. A branch race or unverifiable run is reported for inspection,
not treated as success. Declining, CI/noninteractive use and unchanged repeated
additions never cause implicit publication or execution.
Run verification needs a GitHub CLI version that returns the native dispatch
URL (2.87+). CAO never substitutes gh-aw's latest-run tracking fallback for the
activated run's identity; missing identity requires manual inspection, not a retry.

This command requires an extension release containing it; merging source does
not update an already installed binary. Review and publish source, lock and
policy together. Daily Repo Status explicitly selects `gpt-5.3-codex`; override
it by changing `model:` in the installed Markdown source and recompiling the
lockfile. See the [Daily Repo Status quickstart](setup/quickstart.md).

Campaign installation fetches only the installed package's full `resolvedCommit`
SHA from the official catalog, or copies only Git-tracked campaign files from a
local catalog checkout. It replaces the selected campaign's resources, refreshes
its intelligence metadata, and merges declared workers while preserving existing
enablement, mode ceilings, campaign settings, and repository scope. It does not
reinstall the control-plane runtime or plugin. Missing policy is initialized for
the exact current control repository. Campaign installation never commits, pushes
or dispatches work. Prepare the root runtime with `gh cao setup`, not `gh cao add`;
review and commit generated workflows and policy together.

The optional `--publish` flag is a separate, explicit consent to commit and
push the standalone workflow, generated lock, and policy to the control
repository's default branch. It is unavailable in CI. The dashboard starter
action uses this flag only for `daily-repo-status` and presents a confirmation
before execution; its first review run remains a separate action.

an unsupported file-database repair operation. Neither Activity nor
Dashboard Actions is switched to the Go executable.

### Publish and refresh workflow value

Run the [operational-value skill](operational-value-how-to.md) first. It defines
the measurement contract and produces validated `*-evidence.jsonl`; publishing
does not collect evidence, run an evaluator or enable recurring work.
Campaign membership is not required: campaign workers and standalone workflows
use the same canonical Value display path. Their source stays in the owning
repository, while the evaluator, collector and publication machinery may live
in the CAO control repository. Daily File Diet, for example, is sourced from
`github/gh-aw` and measured by tooling in `githubnext/gh-cao`.

Native schema-v2 `operational_value` envelopes carry compact measurements;
richer schema-v2 `operational_value_evidence` envelopes carry report facts and
drilldowns. After either form enters canonical storage through its supported
publication path, Dashboard Language selects the latest primary result without
workflow-specific dashboard JSON or code.

```bash
gh cao value publish github/gh-aw daily-file-diet \
  --server https://dashboard.contoso.com \
  --input daily-file-diet-pulse-evidence.jsonl
```

Convert a reviewed native `gh aw value` schema-1 report into the same envelope
before publishing it. The command is offline; `--reviewed-measure` attests human
review of the exact measure, and a report with an unavailable measure produces
no evidence rather than a zero outcome:

```bash
gh cao value import github/gh-aw schema-feature-coverage \
  --report schema-feature-coverage.json --reviewed-measure \
  --output schema-feature-coverage-evidence.jsonl
```


The server must support value publication and already contain the observed
repository and workflow. Hosted publication requires an authorized
administrator's current, stepped-up OAuth session: supply its cookie value in
`CAO_SERVER_SESSION` and its session-bound CSRF value in `CAO_SERVER_CSRF` through
your private credential environment. These are credentials; never put their
values in policy, report files, URLs, commits or shared command history.
`CAO_SERVER_TOKEN` is accepted only for a loopback server with PostgreSQL, not
as a remote PAT or hosted authentication fallback.

One original schema-v2 envelope is accepted, up to 8 MiB. The response confirms
its identity, original capture time and database revision. Exact retries leave
the revision unchanged. Stale captures, changed frozen contracts and rewritten
immutable measurements fail rather than replace accepted evidence.
Evidence timestamps use UTC and at most microsecond precision; finer nonzero
fractions are rejected rather than silently rounded.
Activity replacement retains directly published evidence. The synthetic Pages demo and
the synthetic Pages demo have no direct-publication endpoint. Pages contains
only generated sample evidence, not Activity's operational transport.

**Collection is wired automatically by the skill** once its frozen function and
repository-local recurring collector pass verification. It stages the exact
pair with `value enable ... --if-absent`, preserving existing registrations and
explicit disables. Review, commit and deploy those files to publish the reviewed
registration; registration does not bypass collection admission.
For manual registration or an intentional re-enable, replace `COLLECTOR_PATH.mjs`
with that collector's actual path; an evidence file or renderer is not a
collector:

```bash
gh cao value enable github/gh-aw daily-file-diet \
  --collector COLLECTOR_PATH.mjs --api-requests 700
gh cao value disable github/gh-aw daily-file-diet
```

These commands edit local `.github/workflows/cao.json`; review, commit and deploy
that policy and collector together. They do not enable the measured workflow,
enroll repositories, upload executable code or immediately start a collection.
In particular, a standalone workflow's existence does not cause CAO to discover
or schedule its evaluator; recurring collection requires this exact opt-in.
`--api-requests` is required by the reviewed design for a collector that issues
GitHub API requests and is omitted for a local-only collector. Activity admits
the full ceiling only after ordinary collection and above its protected reserve;
missing or insufficient admission publishes the actual deferral reason.
Bounded local-only computations run outside its publication path.

When the collector exports `definition.acquisition.requirements`, `value enable`
normalizes and copies them into the exact reviewed registration. Each
requirement freezes a source, quota pool, versioned primitive, selected
population scope and cache lifetime. Hosted collection rejects a collector when
that manifest no longer matches policy. For one repository collection, multiple
workflows declaring the same invocation-cacheable GitHub requirement can reuse
byte-identical successful API responses; each workflow still keeps its own
request ceiling, proof and publication checks. The manifest does not grant
credentials, repository scope or additional quota.
A failed refresh retains the last accepted capture without changing
its timestamp or inventing a zero. Disable stops future collection, not history.
An explicit disable persists even if the skill is used again.
See the [collector contract](operational-value.md#recurring-collection-after-opt-in).

A reviewed native `gh aw value` outcome measure registers its declaration
instead of a `.mjs` collector. Commit the declaration byte-for-byte at
`.github/value-measures/WORKFLOW.json`; committing it is the review attestation.
`--start` is the reviewed first measured date:

```bash
gh cao value enable github/gh-aw schema-feature-coverage \
  --collector .github/value-measures/schema-feature-coverage.json --start 2026-03-05
```

The registration freezes three immutable Git reads (first-parent history, commit
inventory and blob measurement) and takes no `--api-requests`. Hosted collection
backfills weekly readings at noon UTC from `--start` in bounded batches, reuses
readings already published for the same measure, and continues the series that
`value import` started for that workflow. Readings the evaluator cannot produce
stay unavailable rather than zero. Changing the declaration digest fails closed;
register a changed measure as a new series.

### Diagnose the installation

Run `gh cao doctor` from the control repository root, or use
`gh cao doctor --json` for machine-readable results. No Node.js runtime is
required. Checks cover:

- The GitHub CLI executable and installed gh-aw version.
- Authentication reported by `gh auth status --hostname HOST`, which may
  contact GitHub. Doctor uses `GH_HOST` when set and otherwise checks
  `github.com`; it does not infer a host from Git remotes or check other hosts.
- The local `.github/workflows/cao.json` file's basic structure and exact
  `gh-aw-version` pin, including agreement with the installed compiler.

Text output labels each check `PASS`, `FAIL`, or `SKIP` and provides remediation
for failures. JSON output contains `command`, `ok`, and `checks`; each check has
`name`, `status`, `message`, and optional `remediation`. Results are still emitted
when checks fail; the command exits nonzero on any failed or skipped check.
External checks have a 15-second timeout (the local GitHub CLI version probe
has a shorter five-second limit). Cancellation stops the diagnostic.

The command is read-only: it does not install extensions, log in, modify policy,
repair databases, or change remote settings. Raw authentication output and
subprocess errors are not included in reports. A passing basic policy check
does not establish rollout authority or full schema validity; use the
[CAO validation workflow](#validate-the-control-plane) for full policy and workflow validation.

CAO and gh-aw have separate jobs:

- **`gh cao`** configures CAO policy, authentication, installed campaigns, workflow enablement, and queries evidence.
- **`gh aw run`** starts a compiled agentic workflow.
- **`gh run`** lists, watches, and inspects the resulting GitHub Actions runs.

## Common Operator Loop

```bash
# Add a campaign and merge its workers into CAO policy.
gh cao add githubnext/gh-cao/dependabot

# Keep the campaign review-only and enable its workflows.
gh cao campaigns mode preview dependabot
gh cao campaigns enable dependabot

# Review and commit the workflow and policy changes together.
git diff -- .github
git add .github
git commit -m "Configure Dependabot campaign"
git push

# Run one bounded review.
gh aw run dependabot --ref main \
  --raw-field target_repo="acme/example-service" \
  --raw-field max_repos="1" \
  --raw-field rollout_percent="100" \
  --raw-field safe_output_mode="review"
```

`gh cao campaigns mode preview` writes `mode: review` to `.github/workflows/cao.json`. The word *preview* distinguishes this operator command from a live promotion; campaign execution still reports `review` mode.

## Configure the Control Plane

| Command | Use it to |
| --- | --- |
| `gh cao setup` | Prepare missing bare runtime and baseline policy, then guide scope and authentication without configuring Pages. No prior `init` is required. |
| `gh cao setup linear\|jira\|ado ... [--json] [--dry-run]` | Prepare secret-free external-source enrollment and service-specific webhook instructions; does not deploy or activate the receiver. |
| `gh cao init` | Optionally create only a local minimal review-safe policy for scripting. No runtime installation or remote configuration; refuses existing policy. |
| `gh cao setup admission --repo OWNER/REPO --url HTTPS_URL [--dry-run]` | Configure non-secret admission variables (OIDC requires no workflow secret); `--dry-run` previews changes. |
| `gh cao admission status --repo OWNER/REPO [--json]` | Read effective admission settings, including repository overrides of inherited organization variables. |
| `gh cao admission disable --repo OWNER/REPO [--dry-run]` | Disable the cooperative gate by setting an empty repository URL, without deleting the override and reactivating organization defaults; `--dry-run` previews changes. |
| `gh cao setup admission --all-repos --url HTTPS_URL [--dry-run]` | Configure all repositories selected by the current control repository's validated global CAO scope. |
| `gh cao setup admission --org ORG [--org ORG...] --url HTTPS_URL [--dry-run]` | Configure organization defaults with visibility all, including future repositories; preserve repository overrides. |
| `gh cao setup admission --enterprise SLUG --url HTTPS_URL [--dry-run]` | Enumerate enterprise organizations and configure their organization variables, with enterprise read and per-organization Variables write access. |
| `gh cao setup auth github-app ...` | Configure organization-owned read and write Apps. |
| `gh cao setup auth enterprise-app ...` | Configure existing enterprise-owned Apps with policy-derived read scope and explicit `--write-repository` output scope. |
| `gh cao setup auth hosted-cli ...` | Create the dedicated least-privilege App that the dashboard server's optional `execute-cli` worker uses for single-use, repository-scoped command tokens. |
| `gh cao setup auth token ...` | Configure explicitly consented owner-scoped fine-grained PAT pairs when an App is unavailable. |
| `gh cao add OWNER/REPO/CAMPAIGN` | Install one campaign and merge its declared workers into policy without broadening rollout or enabling live mode. |
| `gh cao repos add OWNER/REPO` | Verify GitHub CLI read access and stage one exact repository in local control-plane policy, with review-mode overrides for existing campaigns. |
| `gh cao deploy init --deployment azure-container-apps --out FILE` | Prepare requirements for an offline Container Apps review bundle; follow with `deploy generate` and `deploy check`. Operators deploy reviewed templates separately. See [Azure deployment](deployment-azure.md). |
| `gh cao update` | Upgrade gh-aw when required, update installed campaigns, and refresh worker declarations while preserving operator-owned settings. |
| `gh cao update --campaign SLUG` | Update exactly one installed campaign, retaining runtime materialization and worker-declaration refresh. Use `root` for the CAO root package. |
| `gh cao upgrade-gh-aw VERSION` | Install an exact gh-aw release, upgrade local Agentic Workflow files, and update the pinned policy version after the upgrade succeeds. |

### Update and enrollment details

Omit `--campaign` to update all installed CAO packages. Selection also works with
refs and update options, for example `gh cao update main --campaign dependabot`.
The slug is the last component of the installed package name (`root` for
`githubnext/gh-cao`). Unknown, ambiguous, empty, unsafe, or repeated selections
fail before updates or gh-aw upgrades. Campaign selection does not narrow a
required gh-aw compiler upgrade, which may refresh shared workflow files.

Enroll a repository explicitly with `gh cao repos add OWNER/REPO`, or quote a
wildcard pattern such as `gh cao repos add 'owner/service-*'` or
`gh cao repos add 'owner/*'`. Patterns resolve current accessible matches to exact
policy entries, not future matches. Incomplete discovery, no matches, more than
100 matches, or any failed exact access check leaves policy unchanged.
Repositories and Updates declare an **Add repositories** selector, but a selector
does not grant command authority. The native dashboard's maintenance service
does not execute enrollment; run the reviewed command explicitly at the CLI.
No canvas execution or search server is provided. Enrollment
requires existing exact owner and repository allowlists and does not rewrite a
broad discovery policy. An already enrolled repository is unchanged. New targets
stay in review mode even when a campaign defaults to live. The command neither
commits nor pushes, enables campaigns, changes rollout limits, configures
credentials, nor expands an explicitly narrowed Activity scope. Review and commit
the policy before activation at a reviewed workflow SHA.

Repository enrollment runs entirely in the Go extension and does not require
Node.js or installed Activity runtime files.

### Setup and manual campaign execution

Use `gh cao setup` for review-before-apply configuration and optional separately
approved publication. Setup installs no campaign or agentic execution; a push
starts normal monitoring Actions asynchronously. To add automation
afterward, follow the manual [Repo Assist walkthrough](repo-assist-quickstart.md)
using `gh cao add` and `gh aw run`.

Without an interactive terminal or when `CI` is set, `gh cao setup` applies
only the agent-safe public profile: exact current-repository read and Activity
scope, no campaigns, no Pages configuration, and repository
`GITHUB_TOKEN` (`workflow-token`) authentication. It refuses private/internal
control repositories, broader existing policy, or installed campaigns.
`gh cao setup --json` returns the applied profile with
`"nonInteractive": true`. Bare installation remains usable before setup with
exact control-repository scope, no operational campaigns, and
repository-local workflow-token Activity access.

## Control Campaigns

```bash
# Map the campaign to review mode in policy.
gh cao campaigns mode preview dependabot

# Promote only after review and explicit approval.
gh cao campaigns mode live dependabot

# Enable or disable every installed workflow declared by the campaign.
gh cao campaigns enable dependabot
gh cao campaigns disable dependabot
```

These commands accept multiple campaign slugs:

```bash
gh cao campaigns disable dependabot repo-assist
```

`mode live` does not widen repository scope, grant target consent, or create credential access. Complete the [live rollout gates](rollout-and-routing.md) separately.
It also checks whether the control repository has a selected GitHub App or PAT with write credentials configured. If CI can confirm they are missing, it suggests `gh cao setup`; lack of permission to inspect Actions settings does not block the mode change. This check does not verify installation access or token permissions.

`disable` prevents new starts for the campaign's installed workflows. It does not cancel an active run or replace the [control-plane emergency stop](operations.md#emergency-stop).

## Validate the Control Plane

Control-plane validation is Actions-only. Publish reviewed configuration changes
to the control repository's default branch and inspect **CAO validation** in
Actions. To request another validation run:

```bash
gh workflow run cao-validate.yml
gh run list --workflow cao-validate.yml --limit 5
```

Validation checks the policy with the production resolver, the installed gh-aw compiler version, strict compilation and generated workflow drift, campaign workflow identity and enablement, `gh aw doctor`, and bounded trust-boundary security rules. GitHub workflow state is reported as unknown when API access is unavailable. Warnings do not fail the workflow by default.

JavaScript runtime at the installed revision. This is the sole implementation;
`gh cao` does not expose `validate`. CI does not build or download
the Go extension or require consumer npm metadata. The internal runtime command
retains `--strict-warnings` for Actions callers that require warnings to fail.

Strict compilation runs against a committed temporary snapshot of the current
workflow files in the Actions checkout, without rewriting generated artifacts.
A monitoring-only installation with no top-level `.github/workflows/*.md`
sources skips compilation, but still checks for orphaned `.lock.yml` artifacts
and runs the other validation checks above. Existing Markdown sources always
undergo strict compilation, even when their frontmatter is missing or malformed.

CI writes its JSON report under `RUNNER_TEMP`, outside the checkout, before
uploading the `cao-validation` artifact. This keeps report creation from
triggering a false `gh aw doctor` warning and validation issue on a fresh
installation. Download the structured report with
`gh run download RUN_ID --name cao-validation`.

Exit code `0` means no validation errors, `1` means validation findings failed the requested threshold, and `2` means the validator itself could not complete. Validation never rewrites workflow artifacts; run `npm run compile:locks` to regenerate stale locks.

## Run and Watch a Campaign

There is intentionally no `cao run` command. gh-aw owns workflow execution:

```bash
gh aw run CAMPAIGN --ref BRANCH \
  --raw-field target_repo="OWNER/REPOSITORY" \
  --raw-field max_repos="1" \
  --raw-field rollout_percent="100" \
  --raw-field safe_output_mode="review"
```

The legacy Activity and dashboard artifact workflows are removed. Operational
analysis uses an explicitly prepared snapshot or the authenticated hosted service.

Then use GitHub CLI to find and watch the orchestrator:

```bash
gh run list --workflow CAMPAIGN.lock.yml --event workflow_dispatch --limit 5
gh run watch RUN_ID --exit-status
```

Manual inputs may narrow checked-in policy for one run; they never widen it.

## Operate the Hosted CLI Backend

The server binary includes a privileged operator interface for the hosted CLI
queue. Run it in the trusted executor environment with the same operational
store configuration as `execute-cli`:

```bash
cao-dashboard hosted-cli queue list --status queued --limit 50
cao-dashboard hosted-cli queue list --status queued --limit 50 \
  --continuation-token TOKEN_FROM_PREVIOUS_PAGE
cao-dashboard hosted-cli queue show COMMAND_ID
cao-dashboard hosted-cli queue cancel COMMAND_ID --actor OPERATOR_LOGIN
```

Queue output contains command summaries, not invocation values or process
output. List responses include `limit`, `hasMore`, and, when another page is
available, `nextContinuationToken`. Pass that opaque token to
`--continuation-token` with the same status filters to retrieve the next page.
The cursor follows command IDs and does not count or skip preceding rows.
Cancellation is an operator override that bypasses the dashboard
requester's live repository-permission check; it requires a durable audit store
and records the supplied operator login as a self-reported identity, not proof
of the caller's identity. Restrict database and executor environment access
accordingly. See
[Hosted CLI actions](../server/README.md#hosted-cli-actions) for the operator
workflow and local development limitation.

For a single-worker development loop without a dispatcher, use
[Local Worker Debugging](local-debugging.md). Its request-only `debug` mode
is not a `gh cao campaigns mode` command or a campaign configuration.

CLI failures print one actionable message by default. Set `CAO_DEBUG=1` only
when diagnosing the CLI itself and an internal stack trace is needed.

## Inspect Activity

Use `gh cao dashboard --repo OWNER/REPO` to collect and inspect real evidence
with a managed local database. Alternatively, download an explicitly configured
operational snapshot:

```bash
gh cao download --url https://SNAPSHOT-HOST/payload-hashes.json
```

This supplies normalized canonical JSONL for explicit PostgreSQL ingestion.
Production and local dashboards share the Go/PostgreSQL query boundary:

```bash
npm run dashboard:local -- --source ../.cao --postgres-url "$CAO_POSTGRES_URL"
```

The npm command runs from a catalog checkout; relative Go paths resolve from
`server/`. Existing caches serve offline without another download.

Alternatively, if an operator already provides a trusted operational payload
location, select its manifest:

```bash
gh cao download --url https://evidence.example/operational/payload-hashes.json
```

This illustrative URL is not a CAO hosted export endpoint. Native and
JavaScript download commands require `--url` or `DASHBOARD_DATA_URL` ending
in `/payload-hashes.json`. There is no implicit Pages source or site-directory
discovery. Local Go serving likewise needs an explicit operational source when
its cache is absent or refresh is requested. Synthetic manifests and manifests
without canonical shard and inventory checksums are rejected.

Pages is only a generated synthetic enterprise demo. It exports neither SQLite
nor an operational agent summary and must not be used for operational analysis.
The download remains local under `.cao/`; it is evidence, not rollout authority.
Use a trusted HTTPS source; redirects cannot downgrade HTTPS to HTTP.
For independent manifest integrity, pass `--manifest-sha256 SHA256` (or set
`DASHBOARD_MANIFEST_SHA256`) with a digest obtained through a separate trusted channel.
Checksums fetched alongside the snapshot detect corruption, not a compromised publisher
or TLS trust authority.

Use the gh-like query surface for common questions:

```bash
gh cao gh runs --repo OWNER/REPOSITORY --status failure --limit 20
gh cao gh issues --repo OWNER/REPOSITORY --since 2026-09-01
gh cao gh prs --repo OWNER/REPOSITORY --workflow WORKFLOW --limit 10
```

Check runtime health or query canonical records:

```bash
gh cao computation intelligence
gh cao computation intelligence --campaign dependabot --previous prior-intelligence.json --feedback decision-feedback.json
gh cao computation runtime-health --campaign dependabot
gh cao computation runtime-health --campaign dependabot --diagnose

gh cao query \
  --collection runs \
  --where conclusion=failure \
  --limit 20
```

For the computation model and result semantics, see
[Intelligence](intelligence.md),
[Runtime Health Computation](computation-runtime-health.md), and
[Portfolio Intelligence Computation](computation-intelligence.md).

The `intelligence` computation fingerprints canonical runtime-health evidence,
correlates matching failure signals, suppresses ineligible or recovering
candidates, and emits advisory Decisions. It never dispatches workers or grants
execution authority. Passing a prior result with `--previous` reuses unchanged
nonterminal Decisions. A versioned `--feedback` file binds dispositions to a
Decision ID and input fingerprint; unchanged terminal Decisions are suppressed,
while stale feedback remains inspectable and cannot affect changed evidence.

The result also includes partial Campaign intelligence contracts compiled from
declared canonical inventory. Undeclared problem, outcome, schedule, overlap,
attention, and operational-value fields remain `null`; descriptions and READMEs
are not reinterpreted as those contracts.

Feedback uses this shape:

```json
{
  "contractVersion": "1.0.0",
  "records": [{
    "decisionId": "runtime-health-decision:...",
    "inputFingerprint": "sha256:...",
    "disposition": "deferred",
    "observedAt": "2026-10-01T11:00:00Z",
    "actor": "operator:octocat",
    "authority": "control-repository-review"
  }]
}
```

Allowed dispositions are `accepted`, `rejected`, `deferred`, `superseded`,
`recovered`, `expired`, and `unresolved`. Feedback never grants execution
authority.

Render a named dashboard query as an editable agent prompt with the same template as the UI:

```bash
gh cao prompt cost-by-campaign
gh cao prompt campaign-runs --param campaign=dependabot --postgres-url "$CAO_POSTGRES_URL"
```

Without an explicit PostgreSQL connection, definition-only prompts need no database and include no evidence rows. With `--postgres-url`, the command can include a bounded preview from that provisioned namespace; this does not grant rollout authority. Use `--dashboard FILE` to experiment with a different dashboard definition.

There is no file-database repair, backup conversion or compatibility command.
PostgreSQL retention and partition maintenance remain explicit schema-owner
operations through `cao-dashboard database maintain --store canonical --namespace NAME`.
Native `gh cao doctor` and `cao-dashboard doctor` remain read-only diagnostics.
They are different from `gh aw doctor`, which validates workflow installation
and repository setup.

## Evaluate and Evolve

The CLI also exposes evidence used to improve campaigns:

| Command | Purpose |
| --- | --- |
| `gh cao api-cost --profile daily-file-diet` | Estimate GitHub quota, collector-grant, and runner bottlenecks from retained canonical Daily File Diet evidence. |
| `gh cao api-cost --profile daily-file-diet --server URL --calibrate` | Calibrate the Daily File Diet model from hosted PostgreSQL request-pool and wall-time observations. |
| `gh cao api-cost --input SCENARIO.json` | Simulate another declarative data-acquisition request profile. |

Without `--database`, `dashboard-complexity` normalizes every canonical database table to weight one. With `--database FILE`, it weights tables by their deployed row counts (normalized to the largest table) read from that downloaded snapshot, giving a more realistic computation-pressure ranking.

`api-cost` is a planning model, not admission. It reports sustained and peak
core, Search, and GraphQL demand; the modeled and full-grant-guaranteed fleet
limits; and serialized runner capacity. The built-in Daily File Diet retained
scenario queries the canonical `operational-value-evidence` source from the
local PostgreSQL namespace, or from hosted PostgreSQL through `--server URL`. It has
no checked-in evidence-file or hard-coded population fallback; missing database
evidence is unavailable. Use `CAO_SERVER_TOKEN` for a loopback server, or the
same `CAO_SERVER_SESSION` and `CAO_SERVER_CSRF` administrator session values as
hosted Value publication. `--scenario hard-bound` tests the collector's
declared pagination and population ceilings without requiring retained data.
`--calibrate` requires `--server`; it uses bounded private daily cost aggregates
from the last 30 days across the hosted Daily File Diet fleet and fails when
none exist. PostgreSQL reduces detailed repository accounting to a bounded
workflow-level series before Dashboard Language aggregates it. Observed costs
affect modeled capacity, while guaranteed capacity continues to reserve the
collector's full reviewed request grant.
Use `--collection-window-hours` to compare one synchronized hourly batch with a
webhook- or queue-spread collection window. See the [GitHub API Capacity
Specification](../specs/github-api-capacity.md).

Data-pipeline and dashboard-maintainer commands are listed by `gh cao --help`. For the full data workflow, see [Dashboard data ingestion](dashboard-data-ingestion.md#use-local-postgresql).

## Review What Each Command Changed

`init`, `add`, `update`, `upgrade-gh-aw`, and `campaigns mode` can change checked-in control-plane files. Review those changes and commit workflow sources, generated locks, and `.github/workflows/cao.json` together:

```bash
git status --short
git diff -- .github
```

Never edit generated `.github/workflows/*.lock.yml` files by hand. Never treat a successful command as permission to widen scope or enable live output.
