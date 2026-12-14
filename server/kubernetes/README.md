# Local Kubernetes evaluation

This is an operator-run, **single-node, non-HA local evaluation**, not a new
`gh cao deploy` backend or a production Kubernetes platform. It runs the actual
Go `serve-hosted` application with native GitHub OAuth, direct HTTPS and one
PostgreSQL 16 instance holding both canonical and durable operational tables.
There is no Redis, mock identity, executor, host socket, cloud deployment,
public tunnel or automatic workflow dispatch. An explicitly selected native
collector is an alternative to snapshot ingestion.

By default, the helper selects `--context docker-desktop`; the optional Aspire
workflow below selects a standalone kind context. It owns only `cao-local`
(web/ingestion) and `cao-local-system` (database/owner jobs); it refuses existing
namespaces without its ownership label. Existing roles, policy and other local
repositories are not deployment inputs. The checked-in `policy.json` is the
build-time and mounted runtime policy: one container replica, PostgreSQL, only
`githubnext/gh-cao` evidence and no enabled operations.
Set `CAO_LOCAL_POLICY` to an explicitly reviewed policy path for another authorized
scope, using the same path for build, serve and native activation.

## Prerequisites and preparation

Use Docker Desktop's **kind** Kubernetes provisioner with its
`desktop-control-plane` node, Docker context `desktop-linux`, kubectl, Bash and
OpenSSL supporting `req -addext`, plus Node.js and the root package dependencies
for operator-side policy verification and manifest rendering. Restore those
dependencies through the configured Microsoft-approved npm feed. Neither
application container needs Node.js. A default dynamic StorageClass is required.
Other provisioners deliberately fail image import instead of silently pulling
another image. The importer streams only the two built images into this exact
node's containerd image store; it mounts no host socket or filesystem.

From the repository root:

```sh
bash server/kubernetes/local.sh prepare
bash server/kubernetes/local.sh build
bash server/kubernetes/local.sh database
```

### Optional: kind via Aspire instead of Docker Desktop Kubernetes

If you would rather not enable Docker Desktop's Kubernetes, the shared Go
AppHost can create or reuse a standalone kind cluster named `cao-local` and run the
same `prepare`, `build` and `database` steps against it. Nothing else changes:
the same script, manifests, image checks, TLS, OAuth and readiness rules apply.

You need Docker with Buildx, [kind](https://kind.sigs.k8s.io/), kubectl, Bash, OpenSSL,
Node.js with the root dependencies, Go as pinned in `server/aspire/go.mod`,
and the [Aspire CLI](https://aspire.dev) 17.0.0.

On a Microsoft-managed machine, start the Terrapin Go credential provider and
set the proxy address before starting Aspire:

```sh
export CAO_LOCAL_GO_PROXY=http://host.docker.internal:5000
```

Docker Desktop resolves that address to the host. Use a proxy address reachable
from the Docker builder on other hosts; do not put credentials in the URL.
From the repository root:

```sh
export CAO_LOCAL_KIND_CLUSTER=cao-local
CAO_ASPIRE_MODE=kind aspire start --apphost server/aspire/apphost.go
```

Watch `kind`, `prepare`, `build` and `database` in the Aspire
dashboard. In the `database` logs, look for
`CAO database provisioning and explicit grants complete` and a successful
`cao-canonical-maintenance` update. A finished resource can also have failed.

The `kind` step writes the cluster context to your kubeconfig. Set
`KUBECONFIG` to a separate file **before** starting Aspire to keep your
default kubeconfig unchanged. The same setting must be in effect for the
remaining steps:

```sh
bash server/kubernetes/local.sh ingest /private/path/to/artifact
bash server/kubernetes/local.sh serve /private/path/to/oauth.env
bash server/kubernetes/local.sh forward
```

With `CAO_LOCAL_KIND_CLUSTER` set, every command uses context
`kind-cao-local` and node `cao-local-control-plane`, and images are imported
only when that node runs in your current Docker daemon. The cluster is kept
when Aspire stops (`aspire stop --apphost server/aspire/apphost.go`) so the
database survives restarts; remove it explicitly with
`kind delete cluster --name cao-local`, which also deletes its data.

`prepare` generates independent administrator, owner, runtime, session and webhook
secrets plus a 30-day development CA and two server certificates, in the ignored,
owner-only `.tmp/cao-kubernetes-local/`. It refuses to overwrite existing state.
Keep this directory private and preserve it across retries; replacing passwords
does not rotate an initialized database. No credentials enter image layers.
Local Docker npm stages explicitly set and verify the Microsoft-approved feed;
GitHub Actions defaults are unchanged.

The database has a 10Gi PVC, no host port, and requires verified TLS with a
certificate matching `cao-postgres.cao-local-system.svc.cluster.local`.
Bootstrap runs the shared provisioning script as a separate Job, creating
non-login group roles, distinct service logins, existing-state schemas and
explicit grants. The web has no owner/admin secret or bootstrap init-container.
Only the separate owner CronJob maintains canonical partitions, daily at 02:00
UTC (retained history, today and 14 future UTC days). Run it manually after a
long cluster shutdown, before resuming the web:

```sh
kubectl --context docker-desktop -n cao-local-system create job \
  --from=cronjob/cao-canonical-maintenance cao-maintenance-manual
```

For the Aspire kind cluster, use `--context kind-cao-local` instead.

Audit retention/deletion and external evidence delivery are **not enabled**.
No independent audit archive, backup, disaster recovery or production capacity
claim is made. Do not grant the runtime retention authority to reclaim disk.
The fixed retention contract, if separately deployed, is older than 400 days,
at most 512 events per call, under its distinct retention role.

## Local integration test and CI

The **Aspire kind Kubernetes** Actions workflow runs on relevant pull requests,
pushes to `main`, and manual dispatch. It uses this same AppHost and helper to
build/import both images, provision PostgreSQL with verified TLS, and run a real
canonical maintenance Job. It also runs the Kubernetes helper contract tests.

On a **fresh, disposable** Aspire kind installation, after `database` completes,
run the same hosted smoke test locally:

```sh
kind export kubeconfig --name cao-local
CAO_LOCAL_KIND_CLUSTER=cao-local CAO_KUBERNETES_INTEGRATION=1 \
  node --test tests/integration/kubernetes-kind.test.mjs
```

The test refuses an existing web Deployment. It temporarily deploys the actual
hosted application with nonfunctional test-only OAuth settings, verifies HTTPS
against the generated CA, the GitHub OAuth redirect and unauthenticated-session
denial, and checks that healthy operational storage does **not** make missing
canonical data ready. The expected rollout timeout and HTTP 503 are assertions,
not ignored failures. The test also checks that the Kubernetes Service's HTTPS
endpoint is marked unready. It then ingests a deterministic, hash-verified
snapshot fixture through the ephemeral `local.sh ingest` Job, re-runs `serve`,
and verifies that the Service endpoint becomes ready. Finally, it verifies
`/api/readiness`, `/api/health`, `/api/v1/health`, `/llms.txt`,
`cao-dashboard doctor --deep` and canonical `cao-dashboard read` queries
against the populated PostgreSQL database. During the run, an automated
OpenTelemetry OTLP collector and cluster gate verifies exported traces,
`X-Trace-Id` correlation, database/HTTP/runtime metrics, structured logs and
Kubernetes Jobs/Pods, failing if any unexpected error span, exception event,
database error metric, error log or background Job failure occurs. It removes
its maintenance and ingestion Jobs and web Deployment/Service, restores
`database.env` and stops its port-forward; local private state, test-only
Secrets and the database remain until explicitly removed. CI also checks Aspire
resource and OTel status and removes its disposable cluster. Do not run this
against an operator installation.

This credential-free test uses a deterministic test fixture rather than live
operational data, does not contact GitHub for authentication, and does not
validate real login, native App collection, Docker Desktop, HA or production
deployment acceptance.

## Real evidence and native login

Acquire an explicitly authorized operational snapshot separately; no Actions
workflow publishes one. Retain its source, digest and manifest. For example,
from an explicitly configured `payload-hashes.json` URL:

```sh
DASHBOARD_DATA_URL=https://SNAPSHOT-HOST/payload-hashes.json \
  go run ./cmd/gh-cao download --output /private/path/to/artifact
bash server/kubernetes/local.sh ingest /private/path/to/artifact
```

The helper uploads to a bounded ephemeral ingestion Job using **only runtime
database authority**, not web OAuth or owner credentials. Production `ingest`
validates compacted shard hashes and publishes the canonical revision. Keep the
original manifest intact, including `agent-summary.json` when present; direct
ingestion accepts non-shard entries, unlike the Azure copy helper's allowlist.
Non-shard entries are not all verified by the shard validator: the original
artifact provenance/integrity remains an acquisition responsibility.
Do not treat an expired artifact, failed download or empty bootstrap database
as populated evidence. The helper does not manufacture an empty/synthetic
snapshot or automatically start GitHub workflows.

Register a native GitHub OAuth app with homepage `https://localhost:8443` and
callback **`https://localhost:8443/auth/callback`**. Place its values in a private
env file outside the repository (do not paste secrets into chat):

```text
CAO_GITHUB_CLIENT_ID=your-real-app-client-id
CAO_GITHUB_CLIENT_SECRET=your-real-app-client-secret
CAO_GITHUB_ALLOWED_USERS=your-github-login
CAO_GITHUB_ADMIN_USERS=your-github-login
```

```sh
bash server/kubernetes/local.sh serve /private/path/to/oauth.env
bash server/kubernetes/local.sh forward
```

`local.sh` stores OAuth, session, webhook, and PostgreSQL credentials in
Kubernetes Secrets projected as read-only `0440` files under
`/var/run/secrets/cao` (`CAO_SECRET_VAULT_DIR`), never container environment
variables.

Trust the generated development CA in your browser/OS **only by explicit
operator action**, then visit **https://localhost:8443**. The helper does not
modify your trust store. On macOS, if you choose to trust this CA, add it to your
login keychain (not the system-wide trust domain):

```sh
security add-trusted-cert -r trustRoot \
  -k "$HOME/Library/Keychains/login.keychain-db" .tmp/cao-kubernetes-local/ca.crt
```

Remove that trust when this evaluation is finished:

```sh
security remove-trusted-cert .tmp/cao-kubernetes-local/ca.crt
```

Verify HTTPS without disabling certificate validation:

```sh
curl --cacert .tmp/cao-kubernetes-local/ca.crt \
  https://localhost:8443/api/readiness
```

Kubelet HTTPS probes do not verify server certificates; this curl check supplies
that independent check. Liveness is TCP-only to avoid restart storms on database
outages. GitHub OAuth, allowlists, CSRF and administrator assurance stay enabled;
an authenticated page does not establish admin step-up acceptance.

Before a real snapshot is ingested, `/api/readiness` deliberately returns **503**
with canonical data unavailable, even when operational storage and OAuth work.
The web pod remains Running but not Ready, and `serve`'s rollout wait times out.
You may use `forward` independently to verify native login; the authenticated
dashboard reports unavailable data rather than presenting an empty snapshot as
real evidence. Do not weaken the readiness probe to mask this state.

## Lifecycle and limitations

The default web profile uses external ingestion and receives no source directory
or collector credentials.
Ingestion, web and maintenance use stable namespaces/capacity inputs. PostgreSQL
state survives web/database pod replacement while the same PVC exists; deleting
the PVC, cluster or Docker Desktop data can destroy it. This is not a backup.
`database.env` selects the canonical dataset with `CAO_DATABASE_NAMESPACE` and
operational state with `CAO_OPERATIONAL_NAMESPACE`; `database` and `serve`
apply it as the `cao-database` ConfigMap.
The local cluster administrator remains trusted: namespace separation and
disabled ServiceAccount-token mounts are not a complete RBAC/network-security
installation. No enforced NetworkPolicy or egress-isolation claim is made.

`build` records content-addressed image tags and the exact policy SHA-256 in
`.tmp/cao-kubernetes-local/images.env`, and imports those images. The tag suffix
is the local Docker image ID, not a registry manifest digest. Activation checks
the image identity, policy label and policy bytes; a changed policy requires a
rebuild. Re-run `serve` after rebuilding, or `native` for a native installation,
to declaratively roll out the new references. No manual restart is needed for an
image-reference change.

The YAML files in this directory are **input templates**, not supported direct
apply inputs. The helper produces complete JSON manifests under
`.tmp/cao-kubernetes-local/rendered/{snapshot,native}/`, including exact images,
content-bound policy/configuration references and the selected ingestion mode.
Review those files, but activate native collection through the helper so its
preflight and inventory pin cannot be skipped. `serve` preserves the activated
profile recorded on the web Deployment; merely staging a native ConfigMap never
selects it. Existing native installations without that profile annotation must
run `native` once with their original reviewed inputs before using `serve`.

Certificate or Secret updates also require a controlled web restart; TLS files
are loaded at startup, not automatically reloaded. Development certificates expire
after 30 days. Port-forward must remain running, binds only to `127.0.0.1`, and
must be restarted after its selected pod is replaced. Public routing and trusted
public certificates require a separate deployment decision, not a VPN/auth proxy.
Inspect completed/failed Jobs before removing only those named resources.
There is deliberately no cluster-reset or automatic destructive cleanup command.

## Optional native inventory collection

When no retained snapshot exists, a separately authorized GitHub App can collect
real repository/workflow inventory. Native enrollment follows **every repository
in every installation of that App**; policy scope is not an installation-token
allowlist. Verify the complete App installation membership before activation.
The worker inherits the App's granted permissions, even if acquisition only reads.
Use a dedicated App; do not activate an existing broadly installed App accidentally.
OAuth login credentials are separate and do not authorize collection.

Generate the inventory with the Go `cao-dashboard` binary from a local checkout
that contains the exact committed control-repository revision. The command reads
policy, installed campaign records, manifests and workflow files from that Git
commit, not from the checkout's working tree. A declared campaign must have its
gh-aw package ownership record under `.github/aw/packages/`, its materialized
`<slug>/aw.yml` manifest and owned workflow files in the same revision. For
bare monitoring, the policy must declare an explicit
empty `control-plane.campaigns` map and no standalone workflows or operations.
Publishing that policy requires operator authorization; no Actions enablement
or workflow dispatch is necessary.

```sh
cd server
go run ./cmd/cao-dashboard build-inventory \
  --repository OWNER/OPS_REPO \
  --revision COMMIT_SHA \
  --checkout /path/to/control-repository \
  --output /private/path/inventory.json
```

Server-side Go callers can build the same validated snapshot on demand with
`server.BuildInventoryFromGit(ctx, checkout, repository, revision)`. It returns
an immutable `collectnative.InventorySnapshot`; the CLI command is only the
operator-facing file export.

Hosted workers can instead set `CAO_COLLECT_NATIVE_INVENTORY_REVISION` to a
reviewed full commit SHA alongside `CAO_COLLECT_NATIVE=true` and the collection
App/control-repository settings. The Go server calls `BuildInventory` with its
GitHub source adapter, reading the committed policy, package records, manifests
and workflows through the App's quota-governed API. No checkout, Git, Node or
intermediate inventory file is required. If
`CAO_COLLECT_NATIVE_INVENTORY_DIGEST` is also set, it must match the result.
Supplying source revision and programmatic inventory bytes together is rejected.

Successful builds are cached for 24 hours in the shared operational cache,
isolated by API/App, repository, revision and builder version. A two-minute
cross-replica lease bounds a 90-second build, with a cache recheck after locking.
Concurrent initialization reports a retryable build-in-progress error rather
than duplicating acquisition. Failed builds are not cached; invalid cache
entries, capacity errors and acquisition errors fail initialization explicitly.
App repository visibility is still checked on every startup, including cache
hits. Cache expiry never changes the reviewed commit or replaces a PostgreSQL
inventory pin. Existing deployment helpers continue to provision reviewed bytes
and select their digest; source-based initialization is an alternative for
directly configured hosted workers.

The command requires the full immutable commit SHA to exist in the checkout,
validates the installed package records, workflow digests and source paths,
creates the inventory file with owner-only permissions, refuses to overwrite
it, and prints its SHA-256. Deployment preflight also validates the policy with
the production CAO policy resolver and checks that inventory campaign/workflow
membership matches that policy. The collector runtime does not require Git,
Node or GitHub CLI.

An inventory is immutable once pinned in a namespace. To change the declared
campaign set or source revision, build and review a new inventory and deploy it
under a new namespace; an existing namespace cannot replace its pin.
Create a non-secret env file with exactly these four reviewed settings:
Use canonical lowercase `owner/repository` for the control repository. Inventory
generation and App membership verification normalize GitHub's display casing
without changing the original reviewed policy bytes.

```text
CAO_COLLECT_APP_ID=your-real-numeric-app-id
CAO_COLLECT_CONTROL_REPOSITORY=OWNER/OPS_REPO
CAO_COLLECT_NATIVE_INVENTORY_DIGEST=the-printed-sha256
CAO_COLLECT_INVENTORY_LIMIT=the-reviewed-total-installed-repository-count
```

Build with the same reviewed host policy, then select native collection:

```sh
export CAO_LOCAL_POLICY=/private/checkout/.github/workflows/cao.json
bash server/kubernetes/local.sh build
bash server/kubernetes/local.sh native /private/path/inventory.json \
  /private/path/collector.env /private/path/app.private-key.pem
```

Before any activation writes, the helper checks both namespace owners, the
image/policy binding, reviewed inventory/configuration and the App's complete
installation membership against the exact repository scope. Verification uses
short-lived metadata-only tokens and revokes them, including on scope failure;
the collector itself still inherits the App's granted permissions. Pagination
follows terminal Link headers, including across empty pages, rather than trusting
the aggregate repository count. Missing access, extra repositories and token
cleanup failures block activation.

The provisioning Job validates the digest before database access and pins the
source through runtime PostgreSQL authority. Repeating the same pin is safe;
a different existing configuration fails and requires explicit expected-digest
replacement, not automatic rollover. This helper limits inventory to 900000
bytes for Kubernetes ConfigMap transport; the native contract's larger bound is
unchanged.

Configuration is staged under content-bound names without overwriting active
inputs. Only after a successful pin is the separately named App-key Secret
created and mounted by `cao-collector`. It clears its prior readiness marker on
every container start and performs a new successful backfill before becoming
Ready and running the durable worker. The web switches to credential-free native
admission only after that rollout succeeds, retaining HTTPS, OAuth and its
original readiness requirements. A failed preflight or pin does not switch the
active mode, mount the new key or start the collector; staged ConfigMaps/Jobs
may remain for inspection. Kubernetes multi-resource updates are not an atomic
transaction: a later rollout failure requires inspecting the retained resources.
Snapshot ingestion is blocked by an activated native profile or a nonzero
collector Deployment; native activation refuses an active helper-created snapshot
Job. Do not start out-of-band writers concurrently.
This optional path enables neither Value collection, delivery replay nor workflow
execution. New repository copies have no copied Actions run history: populated
inventory with no runs is not a successful historical-run acquisition claim.
