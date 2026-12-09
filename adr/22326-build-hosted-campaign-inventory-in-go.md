# ADR 22326: Build Hosted Campaign Inventory in Go from the Reviewed Control Commit

## Status

Draft

## Context

- Pull request 22326 (`Fixes #22322`) addresses two symptoms. Hosted deployments could generate inventory only for an empty campaign policy, and the dashboard pointed operators to a collection step that could not make campaigns appear. Issue #22322 is cited by the pull request body only; its text is not part of this evidence.
- Before the pull request, `server/kubernetes/review-inventory.mjs` produced the bare inventory. Its `reviewedBareInventory` threw unless `campaigns`, `workflows`, and `operations` were absent or empty. It emitted empty `campaigns`, `repositories`, and `workflows` sources plus one `configuration-policy` row.
- `server/kubernetes/deployment.mjs` checked a supplied inventory by regenerating the bare inventory in JavaScript and requiring `isDeepStrictEqual`. Any declared campaign therefore failed preflight.
- The pull request adds `cao-dashboard build-inventory` (`server/cmd/cao-dashboard/build_inventory.go`). It takes a full 40-character commit SHA and reads `.github/workflows/cao.json` with `git show`. It requires an explicit `campaigns` map and matches each declared campaign to exactly one installed gh-aw package record under `.github/aw/packages/`.
- The builder reads each recorded workflow destination from the same commit and checks its SHA-256 against the package record. Compiled readiness checks only that `<workflow>.lock.yml` exists in that commit (`inventorySourceHasFile`). It does not read or verify the lock file's contents.
- `BuildReviewedInventory` in `server/internal/collectnative/reviewed_inventory.go` builds the inventory from the policy and the installed records. The command emits the inventory and its SHA-256 digest.
- Deployment preflight in `server/kubernetes/deployment.mjs` now validates structure instead of regenerating bytes. It checks source identity, the policy row, per-campaign mode, enabled flag and worker count, and orchestrator and worker workflow roles against the policy.
- `docs/rollout-and-routing.md` states that campaigns are opt-in. Declaring a campaign in `cao.json` makes it eligible for inventory, but does not enable or dispatch it. It also states that inventory pins are immutable within a namespace, so changing the campaign set requires a new inventory and namespace.
- Workflow compilation requires gh-aw v1.4.8 or later; the installed v1.4.4 was insufficient. A workspace-local v1.4.8 compiler subsequently compiled all 90 workflows. No live deployment was performed.

## Decision

1. The hosted campaign inventory is produced by the Go server's `BuildInventory` function from one full commit SHA of the control repository. The command `cao-dashboard build-inventory` exports its Git-backed result; hosted workers may instead select `CAO_COLLECT_NATIVE_INVENTORY_REVISION` and use the App-authenticated GitHub adapter without local executables. The JavaScript producer `server/kubernetes/review-inventory.mjs` is removed.
2. Campaign and workflow membership comes only from the control repository's committed `cao.json` and its installed gh-aw package records. Target repositories do not contribute campaign or workflow membership.
3. Each declared campaign must have exactly one installed package record. Each recorded workflow must exist at the commit with the recorded SHA-256. Any missing record, digest mismatch, or missing workflow fails the build.
4. Campaigns remain opt-in. The builder does not enable campaigns, dispatch workflows, or change rollout policy. An empty `campaigns` map is still a valid inventory, and the Campaigns page explains that campaigns are opt-in.
5. A pinned inventory is immutable within its deployment namespace. Changing the campaign set requires a new inventory and a new namespace.
6. Deployment preflight validates a supplied inventory against the reviewed policy structurally. It does not regenerate the inventory in JavaScript and compare bytes.
7. Hosted source builds share a bounded operational TTL cache keyed by builder version, API/App identity, control repository and immutable revision. A bounded cross-replica lease and cache recheck avoid duplicate acquisition. Only successful validated snapshots are cached; cache hits still require repository visibility validation and the existing immutable PostgreSQL pin. No cache entry grants execution authority or permits an implicit pin replacement.

## Alternatives Considered

- **Extend the JavaScript producer to accept declared campaigns.** This was the pre-pull-request shape, which rejected declared campaigns. The pull request removes the producer and does not explain in its body why it was replaced rather than extended. The reason beyond the replacement is Not inferable from current pull request evidence.
- **Derive campaign membership from target repositories.** The pull request docs reject this: the Go server "does not discover campaigns from target repositories or execute workflow changes", and the inventory is built only from the reviewed control commit. The pull request body does not analyze this option further, so its cost and risks are Not inferable from current pull request evidence.

## Consequences

**Positive**

- Hosted inventory can represent declared campaigns, so the empty-policy-only limit in the pull request description is removed from the code path.
- Each workflow row is bound to its installed package record and a verified SHA-256 at the reviewed commit.
- The builder and the `collectnative` inventory types live in the same Go module, so the producer and the Go consumer share one definition.
- Preflight no longer requires JavaScript to reproduce the Go output byte-for-byte.

**Negative**

- Compiled readiness is presence-only. A `.lock.yml` file that exists but is stale or malformed will still report compiled. The pull request docs describe readiness as "derived from the corresponding committed lock files", which should be read as presence.
- Membership rules now exist in two places: Go in `BuildReviewedInventory` and JavaScript in `server/kubernetes/deployment.mjs`. Drift between them is possible, and the pull request does not add a conformance test across the two.
- Campaign edits after deployment require a new inventory, a new namespace, and a redeploy. This is intentional but operationally heavier.
- Campaign workflows depend on gh-aw v1.4.8 or newer; older installed compilers must be upgraded or an appropriate compiler selected explicitly.
- No live Kubernetes or Azure deployment was performed, so real deployment acceptance is not established by this pull request.
- Any script that still calls `node server/kubernetes/review-inventory.mjs` will fail after removal. The pull request updates `server/kubernetes/README.md` to the new command.
