# Central Agentic Ops Repositories

For CAO tasks (setup, campaigns and operations, `gh cao`, `gh aw`, `gh`, dashboard analysis, diagnostics), load the [`central-agentic-ops` skill](skills/central-agentic-ops/SKILL.md). It is the only copy of the skill; it routes to one guide under `.github/cao/instructions/`.

## Establish the repository role

- **Catalog source:** A checkout with the root `aw.yml` and top-level campaign directories is the public CAO catalog. Change campaign sources and documentation here. Catalog markers alone do not make the repository a control plane.
- **Control repository:** A repository with installed workflows and `cao.json` under `.github/workflows/` plus campaign records under `.github/aw/campaigns/` runs the control plane. Its workflows operate on explicitly enrolled remote repositories; targets receive only declared safe outputs.
- **Source-managed control repository:** Any repository may run workflows it maintains directly in-tree as a control plane when maintainers explicitly choose that topology and commit `.github/workflows/cao.json` plus the CAO runtime sources. Campaign records are not required for those directly maintained workflows. When the same repository is also a catalog, this is the supported dogfood topology: apply both catalog and control-repository safety rules, and keep campaign source, rollout policy, credentials, and target authority as separate records.
- **Target repository:** A target receives only declared safe outputs. Its files do not grant, narrow, or revoke control-plane authority; live activation is decided by the control repository's policy at the exact workflow SHA.

Apply the guidance for every role that is present. Do not infer a role from the repository name or from catalog files alone.

## Sources of truth

- `ARCHITECTURE.md` is the human-oriented architecture source of truth. Read it with the relevant files under `specs/` for complete boundaries, relationships, generation locations, validation guidance, and normative contracts; do not treat agent-specific instruction files as architecture sources.
- The LikeC4 model in `architecture/` (the interactive Architecture Map) is derived from `ARCHITECTURE.md`. When a change adds, removes, or renames a system, container, boundary, data flow, deployment profile, or distribution there, update the model, its `ARCHITECTURE.md#section` links, and `npm run architecture:layout` in the same change.
- In the catalog, root and campaign `aw.yml` manifests define campaign contents. The root manifest installs validation; the CAO runtime package supplies shared activity and dashboard modules. The legacy Activity and Dashboard component manifests are removed. Editable gh-aw workflow sources are `.github/workflows/*.md`; shared control is `.github/workflows/shared/control.md` and its dependencies.
- For authoritative information about the dashboard data model, read the checked-out `specs/dashboard-data.md` at the revision being changed or reviewed. Use https://github.com/githubnext/gh-cao/blob/main/specs/dashboard-data.md only when no checkout is available; main may not describe an unmerged feature.
- Hosted dashboards are served by the Go server, not GitHub Pages or a separate static frontend. Keep the built dashboard, assets, OAuth routes, query API, and revision events behind the same hosted handler and origin, including container and external-listener deployments. Azure uses the Container Apps offline review bundle and separate operator-run deployment, with an always-on native collector by default; Azure Functions support is retired. The server-injected `server-http` bootstrap selects server-side PostgreSQL queries; do not fall back to browser IndexedDB, static data shards, or a Pages app when hosted services fail. Local development uses the same Go server; `gh cao dashboard` collects real evidence natively into PostgreSQL.
- Pages is a synthetic enterprise demo only. Generate raw samples through production normalization, canonical ingestion, Dashboard Language queries, and shared views; never add a real-data input or presenter-fixture shortcut. Keep the declarative **Synthetic enterprise demo** callout, `demo-data/` data URLs, `synthetic-demo` storage-key suffix, and `demo` service-worker caches. Publish no SQLite or agent summary and enable no live services. Rebuilds replace current Pages artifacts, not historical deployments or legacy browser data; never automatically delete storage outside the demo scope.
- Operational canonical JSONL snapshots remain bounded, access-controlled read-only inputs for local analysis and hosted ingestion. No CAO Actions workflow publishes a snapshot artifact; acquire real evidence with `gh cao dashboard` native collection or an explicit direct operational `payload-hashes.json` URL. Do not default to Pages or invent a hosted export endpoint. Setup does not configure Pages or request public-publication consent.
- For every dashboard UI change, start with a JSON-only solution in Dashboard Language. Define queries, views, card templates, marks, encodings, layouts, controls, routes, and reusable view references in the dashboard document before changing JavaScript. Reuse or extend the shared declarative renderer when the vocabulary is insufficient; add specialized JavaScript UI only when the behavior cannot be expressed declaratively, and document that limitation in the change.
- Eliminate every JavaScript-based dashboard query. All selection, filtering, searching, joins, grouping, aggregation, computation, ordering, pagination, and source derivation must be declared in Dashboard Language and executed through the data Web Worker for static deployments or the Go server's query engine for local and hosted PostgreSQL deployments. Author consumer queries in dashboard documents, not JavaScript engine modules. Do not implement or preserve presenter/component query callbacks, derived source modules, main-thread row filtering, or test-only JavaScript source synthesis as compatibility paths.
- The `daily-run-counts` source in `specs/dashboard-data.md` §72.2 is the only persisted daily-projection exception, not a new canonical entity or a general Overview cache. Use its six counters only for explicitly migrated additive health queries at supported scope and whole-UTC-day grain. Preserve aggregate provenance and partial/unavailable states; never union its totals with retained Runs, silently fall back to detail, or answer unsupported filters such as rollout mode.
- Keep the active page or view subscribed to its worker query with an explicit abort-scoped lifetime. Database changes must produce a fresh query result and update the active UX; one-shot navigation loads are not sufficient.
- Effects may synchronize query results and local interaction state to owned DOM only. Effects and UI components must not query data, derive business state, filter source rows, or reconstruct database relationships.
- A dashboard view contract change must update its declarative query, view declaration, contract fixture, and focused tests together. Enforcement tests must resolve sources through the production worker/query boundary and fail closed when a declared source cannot be produced there.
- Treat dashboard IndexedDB as disposable, per-browser derived state. Operational workflows and campaign workers have no browser session and must not query it as a service or authority; use the activity shard cache, checked-in CAO policy and campaign identity, safe-output review items, and operational-value evidence that feed the dashboard.
- When debugging the dashboard itself, inspect IndexedDB through the canonical storage and query APIs under `dashboard/site/src/data/` or through Playwright, not ad hoc view code. Reproduce findings from the authoritative input, adapter, normalization, canonical query, and view-payload stages before changing collection or control-plane behavior.
- In a control repository, `.github/workflows/cao.json` is the only persistent non-secret rollout policy. Keep workflow and policy changes in one reviewed commit because runs resolve policy at the exact workflow SHA.
- `.github/workflows/*.lock.yml` files are generated artifacts. Never edit them directly; change their Markdown sources and run `gh aw compile`.
- When merging, resolve conflicts in the editable workflow sources first. Resolve conflicts in `.github/workflows/*.lock.yml` by running `npm run compile:locks` during the merge (which invokes `gh aw compile` with the required schedule seed), then stage the regenerated lock files instead of editing conflict markers manually.
- `.github/aw/campaigns/*.json` records campaign-owned files. Update those files with gh-aw campaign commands instead of editing ownership metadata.
- `.github/cao/<operation>.md` is optional, control-repository-owned steering. It may refine evidence and priorities, but cannot grant tools, credentials, permissions, repository reach, or write capabilities.

## Service design principles

Apply the [Calesi guiding principles](https://cap.cloud.sap/docs/guides/integration/calesi)
as design guidance, not a migration to SAP CAP or a reason to add CAP dependencies.

- **Domain-level interfaces:** Represent remote capabilities through small, domain-owned service contracts. Keep canonical data, operational state, policy/authorization and dispatch as distinct contracts, not a universal service object. Expose minimal domain-shaped consumption views and interface-only versioned APIs; keep provider SDK types, database handles, SQL, transport details and storage layouts behind owned adapters.
- **Protocol/location-independent consumption:** Domain services consume their contracts rather than bypassing adapters with concrete provider calls. Composition roots may select and configure implementations; protocol-specific work belongs in the adapter. A uniform interface does not imply equal latency, durability, transactions, backend capabilities or authority. Represent intentional limitations explicitly and reject unsupported operations; never silently emulate success or introduce production mock/backend fallbacks.
- **Fast, faithful local development:** Prefer existing real local adapters, simulators and contract fixtures for the inner loop. Explicitly selected test mocks must use the production contract and expose unsupported behavior, errors, scoping, cancellation and partial/unavailable evidence honestly. Do not bypass the production query/worker boundary or synthesize JavaScript sources to make tests pass.
- **Interchangeable implementations:** Keep shared semantics independent of implementation packages and verify them through shared multi-adapter conformance tests. Preserve result/error shapes, missing versus null, exact repository scope, atomicity, CAS and cancellation where promised. Test relevant real adapters; skipped or unavailable backends are incomplete evidence, not proof of parity. Preserve deliberate backend limitations rather than forcing identical capabilities.
- **Deliberate extensibility:** Use existing explicit extension/event-handler boundaries without bypassing policy, authorization, declared safe outputs, durability or idempotency. Preserve reliable outboxed delivery where required; an in-memory callback is not durable delivery. Do not invent an event bus, hook platform or enforcement framework merely to satisfy the principle.

Before changing a boundary, trace the consumer, owned contract, adapter and tests
at the current revision. Cite concrete evidence and counter-evidence, distinguish
intentional provider limitations from violations, and pair bounded fixes with
directly related regression tests. Preserve Dashboard Language and worker/server
query execution; do not move queries, source joins or business-state derivation
into main-thread components. Interface reuse grants no new mutation, dispatch,
credential or rollout authority.

## Authority and safety

- CAO policy controls whether and where an operation may run. gh-aw controls how an authorized workflow executes. Neither authority substitutes for the other.
- Orchestrators discover, rank, and dispatch within resolved policy. Workers handle one dispatched target and must not discover more repositories, dispatch more work, or widen the requested mode.
- `review` is the default mode. Do not broaden scope, rollout, campaign or worker enablement, or promote an operation to `live` unless the requested policy change explicitly requires it.
- Live work requires explicit scope and mode in the control repository's reviewed policy. Credential reach alone does not widen that policy.
- GitHub tools exposed to agents are read-only. Repository writes must use safe-output capabilities already declared by the workflow.
- Keep credentials in Actions secrets. Never place tokens, private keys, or other secrets in policy, workflow inputs, steering files, dispatch envelopes, commits, or chat.
- Preserve fail-closed behavior. Missing policy, authority, credentials, repository access, or required evidence must fail, skip, no-op, or report incomplete rather than infer broader authority.

## Building and testing

### Installing npm dependencies

From the package directory, use the lockfile with `npm ci`. The root, dashboard site, and server specification packages configure the Microsoft-approved npm feed, `https://packagefeedproxy.microsoft.io/npm/`, in their `.npmrc` files:

```sh
npm ci
```

Keep these configurations aligned with [githubnext.com](https://github.com/githubnext/githubnext.com/blob/main/.npmrc). npm reroutes default npmjs lockfile URLs through the configured registry; do not rewrite lockfile URLs. Load the [npm skill](.github/skills/npm/SKILL.md) before troubleshooting dependency installation, registry, proxy, or certificate failures. If a pinned release is unavailable, check the approved feed for a compatible available release and use it when compatibility can be verified. Update dependency constraints or overrides as needed and regenerate the lockfile with npm; do not hand-edit lockfile URLs or integrity values. Verify with `npm ci` and the affected tests or build. Report a blocker only when no compatible release is available or access itself fails.

### Full validation

Run `npm run check` for complete repository validation. It executes, in order: `typecheck:cao`, `test` (unit + integration), `test:load`, `check:svg`, `compile`, and `docs:build`.

### Root campaign commands

| Command | Purpose |
|---------|---------|
| `npm run typecheck:cao` | TypeScript type-check for the control modules in `.github/workflows/shared/` (ES2022, NodeNext) |
| `npm test` | Unit tests (`tests/unit/`) then integration tests (`tests/integration/control-*.test.mjs`) via the Node.js built-in test runner |
| `npm run test:unit` | Unit tests only |
| `npm run test:integration` | Integration tests only (serial) |
| `npm run test:campaign-lifecycle` | Clean-room `gh aw add`/`update` tests; requires `GH_TOKEN` and a GitHub App |
| `npm run test:campaign-root` | Clean-room install of the root `aw.yml` campaign only; requires `GH_TOKEN` and a GitHub App |
| `npm run test:load` | Synthetic enterprise-scale load tests (100 000 repos) |
| `npm run check:svg` | SVG visual-language compliance via `scripts/check-svg-visual-language.mjs` |
| `npm run dashboard:local` | Build and serve provisioned PostgreSQL through Go; optionally ingest a verified canonical JSONL directory with `--source` |
| `npm run dashboard:aspire` | Run PostgreSQL, provisioning, the site build, and the Go server with its co-resident native collector (synthetic `simulate-api` data by default, or a GitHub App) through the Aspire Go AppHost in `server/aspire/` (see `docs/aspire.md`) |
| `npm run dashboard:pages:build` | Generate the synthetic enterprise demo through production normalization; no real-data input options |
| `npm run dashboard:pages -- --base-path /gh-cao/` | Preview the prepared synthetic demo through Go with browser IndexedDB |
| `npm run compile` | Dry-run compile of workflow `.md` sources with `gh aw compile` (no lock-file writes) |
| `npm run compile:locks` | Compile and update `.lock.yml` files |
| `npm run compile:self-care:gh-aw-main` | Build gh-aw from `github/gh-aw@main` HEAD (Go required) and recompile all `self-care*` locks or specific `self-care*` workflow IDs passed as positional args in dev action mode, so jobs check out `github/gh-aw` (default branch, unpinned) at run time, use its `./actions/setup`, and build the work-queue CLI from source (`github/gh-aw-actions` and releases carry no unreleased commit). Emitting runs also regenerate `agentics-maintenance.yml` and the `wq-<pool>.yml` queue dispatchers from a directory-mode compile of a temporary copy, excluding and reporting workflows the main compiler rejects; those repository-level workflows are pinned through `github/gh-aw-actions` to the newest gh-aw release the built commit contains, never dev mode (which expects this repository to be gh-aw), and that release is recorded as `repository_workflows` in the allowlist; accepts `--ref`, `--source DIR` (clean checkout required for emitting runs; dirty allowed only with `--no-emit`), and `--no-emit`. Record any committed `gh-aw` `main` SelfCare locks in `self-care/gh-aw-main-locks.json` so version and compile checks accept them while keeping every other workflow strictly on `cao.json`'s release pin; validate edits to allowlisted workflows locally with `--no-emit` |
| `npm run docs:build` | Build the Astro/Starlight documentation site |
| `npm run architecture:validate` | Strictly validate the LikeC4 architecture model in `architecture/` (also run by `docs:build`) |

Always pass `--schedule-seed githubnext/gh-cao` when running `gh aw compile` manually (the `compile` script already includes it); omitting the seed causes non-deterministic cron scattering in lock files.

### Azure hosting validation

- Azure hosting uses `gh cao deploy init --deployment azure-container-apps`, offline bundle generation/checking, and separately reviewed operator-run deployment. See [the Azure guide](docs/deployment-azure.md).
- Exercise the existing Go/PostgreSQL server for local development. Azure Functions runtime, Core Tools local harness and native Azure installation simulators are retired. The only local Azure emulators are the on-demand Azurite (`storage`) and Kusto (`kusto`) resources in the Aspire AppHost, which run the session archive Blob and ADX adapter tests only and never point the server at an emulator (see [Local Azure emulation](docs/aspire.md#local-azure-emulation)).
- Run focused topology/template and hosted Go tests for the changed boundary. Offline checks and local server tests do not establish real Azure, managed-identity, OAuth, private-network or deployment acceptance; retain deployment-specific evidence separately.

### Dashboard site (`dashboard/site/`)

Run these commands from the `dashboard/site/` directory:

| Command | Purpose |
|---------|---------|
| `npm test` | Unit tests via Vitest with jsdom |
| `npm run test:e2e` | Playwright end-to-end tests (use `--shard=N/M` for CI parallelism) |
| `npm run test:performance` | CFO, CTO, and CSO Lighthouse scenarios with retained performance traces |
| `npm run lint` | ESLint |
| `npm run typecheck` | TypeScript strict-mode check |
| `npm run validate:corpus` | Dashboard authoring corpus validation |

After UI changes, when Playwright loads the full website, capture and include desktop and mobile screenshots in the PR using an artifact or PR attachment; never commit screenshots to the repository. Wait for the affected page to render before capturing; do not present screenshots of a mocked page as full-site screenshots. Do not view screenshots before posting them in a PR comment; viewing images can consume too much context.

### Dashboard debug logging

- Create a category logger with `createDebug(category)` from `dashboard/site/src/debug.js`; call it with structured, non-sensitive metadata only.
- Logging is off by default. Enable all categories with `?debug=1` or `?debug=*`, or filter with comma-separated names and wildcards, such as `?debug=data,render:*`. Prefix a pattern with `-` to exclude it.
- Use stable lowercase categories, adding `:` for subcategories. Never log secrets, tokens, prompts, raw records, payloads, or URLs containing credentials.
- Preserve the existing `?debug=1` DOM-provenance behavior and `dashboard-data` / `dashboard-render` custom events when adding logging.

### Dashboard performance testing

- Measure page-level regressions with `npm run test:performance` from `dashboard/site/`; it builds the site and runs the CFO, CTO, and CSO Lighthouse scenarios, retaining traces for inspection.
- Profile browser queries with `npm run dashboard:pages:build` followed by `npm run dashboard:pages`, then open the synthetic demo with `?debug=data:query` for query-stage timings. Profile real operational snapshots through Go/PostgreSQL via `npm run dashboard:local`, not a real-data Pages build.
- Narrow noisy sessions with category filters such as `?debug=data:query,-render:*`, and use `?debug-shard-limit=N` to profile with fewer activity shards.
- Attribute a slow page to its declarative queries before changing view code; query cost belongs to the query engine in the data Web Worker, not to components.
- Detect expensive queries headlessly with `npm run test:performance:dashboard-query-cost` against an explicitly acquired operational canonical JSONL snapshot. `npm run dashboard:data:download` requires `DASHBOARD_DATA_URL` naming a trusted operational `payload-hashes.json` directly; Pages supplies no SQLite. After building `.tmp/cao-dashboard` and starting local Postgres (numeric loopback or Unix socket only) with `CAO_POSTGRES_URL` set, run `npm run test:performance:dashboard-query-cost-postgres` to measure the same statically ranked candidates through production Go ingestion and query execution. Each Postgres run uses a random namespace and removes its data afterward. SQLite results are written to `test-results/dashboard-query-cost/`; Postgres results (wall time including source reads, Go row operations, output rows, working rows, and retained bytes) are written to `test-results/dashboard-query-cost/postgres/`. The `query-cost-comment` job posts both reports on pull requests. Missing or empty deployed evidence and failed queries fail the Postgres benchmark.

### Dashboard data-worker memory testing

- Guard data-worker heap regressions with `npm run test:memory:dashboard-overview` from the repository root. It loads the Overview page and asserts the worker's isolated heap against the budgets in `specs/dashboard-data.md` §72.10. Override budgets with `DASHBOARD_OVERVIEW_MAX_WORKER_HEAP_MB`, `..._MAX_RETAINED_WORKER_HEAP_MB`, and `..._MAX_INGESTION_WORKER_HEAP_MB`. Any explicitly selected operational benchmark input remains private test evidence, never Pages publication; there is no implicit operational Pages download.
- Dedicated workers expose neither `performance.memory` nor `performance.measureUserAgentSpecificMemory`, and Playwright's `newCDPSession(page)` targets the page. Worker heap must be read by launching Chromium with `--remote-debugging-port`, finding the `type: "worker"` target, and calling `Runtime.getHeapUsage`; `tests/e2e/dashboard-worker-memory.mjs` encapsulates this.
- Attribute a heap regression with `npm run debug:dashboard-worker-memory`, which prints a heap timeline, the worker's own debug output, and every canonical collection read labelled `scoped` or `WHOLE-DATABASE`.
- Canonical ingestion writes incrementally and applies retention with cursor scans. Daily run-count backfill scans retained Runs in bounded, checkpointed batches; ordinary writes reconcile old/new contributions atomically instead of rebuilding aggregates. A whole-database collection read is a defect.
- Measure page budgets against a fully ingested database by adding `?debug-eager-ingest=1`, which ingests every shard up front, ignores `debug-shard-limit`, and suppresses run-phase-first publication.

### CI workflows

| Workflow file | Scope | Trigger |
|---------------|-------|---------|
| `workflow-contracts.yml` | `npm run check` + `test:campaign-lifecycle` | PR / push |
| `cid.yml` | Dashboard site lint, typecheck, unit tests, sharded E2E | PR / push to `dashboard/site/**` |
| `svg-contrast-check.yml` | Playwright SVG WCAG contrast validation | PR / push to SVG files |
| `csh.yml` | ShellCheck (warning severity) on all tracked `.sh` files | PR / push to `.sh` files |
| `docs.yml` | Documentation and synthetic-only demo build, independent of operational freshness | Daily schedule / push to main |

### Choosing which tests to run

- Editing control-plane sources under `.github/workflows/shared/` → `npm run typecheck:cao && npm test`
- Editing dashboard site under `dashboard/site/` → from that directory: `npm test && npm run test:e2e && npm run test:performance && npm run lint && npm run typecheck`
- Editing dashboard ingestion, canonical storage, or the query engine → also run `npm run test:memory:dashboard-overview` from the repository root
- Editing the daily run-count projection, reconciliation, retention, source, or migrated consumers → also run `POSTGRES_URL=... npm run test:conformance:daily-run-counts` from the repository root against an isolated PostgreSQL database whose test role can create schemas, with native Chromium installed. The gate requires passing evidence for every declared backend/test; skipped backends, browser emulation alone, and `npm run check` do not substitute for it.
- Debugging operational data → use `gh cao dashboard` for an automatically managed Docker/Podman PostgreSQL container with an ignored `.github/cao/dashboard/<scope>/postgres/` bind-mounted cache. Explicit `--postgres-url` or `CAO_POSTGRES_URL` bypasses management and requires provisioned storage. Verified canonical JSONL from a trusted direct manifest can be ingested with `cao-dashboard ingest --source`; there is no database-file import or Pages source.
- Editing shared snapshot normalization under `dashboard/report/` -> run the focused normalization tests and `npm run compile`.
- Editing the Aspire Go AppHost under `server/aspire/` → `npm run dashboard:aspire:test` (requires the Aspire CLI: `curl -sSL https://aspire.dev/install.sh | bash -s -- --version 17.0.0`)
- Editing workflow `.md` files → `npm run compile` (add `compile:locks` if lock files should update)
- Editing Azure hosting/service boundaries → run focused topology/template and hosted Go tests; separately verify changed deployment assumptions in the target Azure environment
- Editing SVGs → `npm run check:svg`
- Editing documentation under `docs/` → `npm run docs:build`
- Editing the LikeC4 model under `architecture/`, or renaming an `ARCHITECTURE.md` heading it links → `npm run architecture:layout && npm run architecture:validate && node --test tests/unit/architecture-model.test.mjs`, then `npm run docs:build`
- Editing the PostgreSQL schema (`server/spec/storage.tsp`, `server/spec/postgres-emitter.mjs`, or generated `server/internal/postgresx/schema.*`) → from `server/spec/`, run `npm run generate` and `npm test`, commit all changed generated files (including `generated/openapi.json`), then run `npm run check` as a required gate. The check compares generated artifacts against the commit, so it cannot pass before those changes are committed.
- Unsure what's affected → `npm run check`

## Working changes

- Read the relevant workflow source, its imports, its campaign manifest, and the effective policy before changing behavior.
- When Playwright was used, the dashboard was populated with data, and frontend code changed, capture screenshots of the populated dashboard and publish them with the pull request using an available artifact or PR attachment mechanism; never commit screenshots to the repository. Screenshot publication is required only when all three conditions are met.
- Always run the applicable lint and type-check commands for code changes before committing.
- Always run `gh aw compile` if any `.md` file is modified.
- In the catalog, follow the relevant skill under `.github/skills/` and run the narrowest tests plus `npm run compile`.
- In a control repository, validate policy JSON after editing it, reject unresolved placeholders, run `gh aw compile` after workflow-source changes, and review generated lock-file diffs.
- Do not modify unrelated campaigns, generated files, or consumer-owned steering while updating an installed campaign.