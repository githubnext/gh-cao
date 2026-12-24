# CAO architecture map (LikeC4)

This directory holds the [LikeC4](https://likec4.dev) model behind the
interactive [Architecture Map](https://githubnext.github.io/gh-cao/architecture-map/).
It is derived from [`ARCHITECTURE.md`](../ARCHITECTURE.md) and the specs it
cites. When the map and those documents disagree, the documents win: fix the map.

## Files

| File | Contents |
| --- | --- |
| `likec4.config.json` | Project id `cao`, used by the `likec4:webcomponents/cao` import. |
| `specification.c4` | Element, relationship, deployment-node kinds, and tags. |
| `model.c4` | Core CAO and its context. Every element links to the source or spec that implements it. |
| `extensions.c4` | Extensions and separate distributions: operational campaigns, the Agent Plugin, and the optional webhook gateway. |
| `views.c4` | Responsibility-oriented overview (`index`), distribution/install view, and one drill-down per major system in `Core /` and `Extensions /` folders. |
| `flows.c4` | Dynamic views animated by the walkthrough: dispatch to safe output (with a nested one-target worker flow) and Activity evidence to query. Use the viewer's built-in sequence toggle instead of separate sequence views. |
| `deployment.c4` | Deployment profiles: GitHub Actions, local, generic hosted, Azure Container Apps, and the Pages demo. |

## Layers and distributions

[`specs/repository-layout-and-installation.md`](../specs/repository-layout-and-installation.md)
defines the boundary. The control-plane installer (root `aw.yml`) provides core:
the control plane, Activity, and Dashboard. It must not install the Agent Plugin
manifest, its Copilot extension, bundled specifications, or repository-only
authoring skills. Operational campaigns are added afterwards with `gh cao add`.

| Layer tag | Top-level elements | Distribution |
| --- | --- | --- |
| `#core` | `control`, `dashboard`, `ghCao` | Control-plane installer; `gh cao` is the required CLI, installed as a GitHub CLI extension. |
| `#extension` | `campaigns`, `agentPlugin`, `gateway` | Per-campaign `aw.yml`, Agent Plugin, or opt-in server binary. |
| `#tooling` | `docsSite`, `pagesDemo` | Non-runtime documentation and synthetic demo. |
| `#context` | `operator`, `catalog`, `ghaw`, `webhookProviders`, `reviewRepo`, `targetRepo` | Actors, platforms, and repositories CAO acts on. |

Every top-level element carries exactly one layer tag, and nested elements
inherit it. Core elements live in `model.c4` and extensions in `extensions.c4`.
Extension systems declare `distribution` and `installedBy` metadata. Extensions
may depend on core; core never depends on an extension. For example, the gateway
reads policy at the exact SHA, rather than policy pointing at the gateway.
`tests/unit/architecture-model.test.mjs` enforces these rules through the LikeC4
model API.

The `index` view groups by runtime responsibility: operator interface, control
plane, execution plane, observability, and output repositories. It deliberately
does not group by packaging. The `distribution` view shows the different
installation boundaries: the root `aw.yml` installer, the separately installed
CLI extension, per-campaign packages, the Agent Plugin, and the optional
webhook gateway. Extension and optional tags are cross-cutting annotations,
not runtime planes.

A single LikeC4 project is used deliberately. LikeC4 multi-project imports
expose only top-level elements and would split the embedded web component, so
the boundary is expressed with tags, metadata, separate source files, view
groups, and view folders.

## Tags

| Tag | Meaning |
| --- | --- |
| `#optional` | Opt-in component or profile, not installed or enabled by default (webhook gateway, Azure, hosted Value). |
| `#alternative` | Explicit replacement for a default (Redis or memory state instead of PostgreSQL; standalone or direct operations instead of orchestrator/worker). |
| `#demo` | Part of the synthetic Pages demo path only (the demo data worker and the Pages system). It has no real-data input or live services. The IndexedDB adapter itself is not tagged: it also carries cross-adapter conformance obligations. |
| `#generated` | Compiled artifact; never edit directly (lock files). |

## Dashboard storage profiles

The deployment view follows the checked-out
[`specs/dashboard-data.md`](../specs/dashboard-data.md) (§3.2.1 and §25) and
implementation:

| Profile | Storage and query execution | Evidence input | Evidence |
| --- | --- | --- | --- |
| Hosted (production) | PostgreSQL; Go query engine; one same-origin handler | Native collector or verified canonical JSONL | `server/`, `server/hosting/` |
| Local development | PostgreSQL through the same Go handler and adapters | `gh cao dashboard` native collection or `cao-dashboard ingest --source` | `package.json` `dashboard:local`, `server/internal/collectnative/` |
| GitHub Pages | Browser IndexedDB and data Web Worker | Synthetic samples generated in the browser only | `scripts/simulate-dashboard-pages.mjs`, `server/cmd/cao-dashboard/serve_pages.go` |

IndexedDB is a canonical storage adapter that the Pages demo and adapter
conformance tests use. At this revision it is not a live operational serving
mode, and no local SQLite backend exists.

## Edit and preview

```sh
npx likec4 start architecture        # live preview with hot reload
npm run architecture:validate        # strict validation and overview-layout check
npm run architecture:layout          # regenerate the overview layout snapshot
node --test tests/unit/architecture-model.test.mjs  # every link resolves in the checkout
npm run docs:build                   # validates, then builds the docs page
```

The docs site loads the model through `LikeC4VitePlugin` in `astro.config.mjs`.
`docs/pages/architecture-map.astro` registers the `<cao-architecture-view>` web
component. Inline diagrams fit the frame by default. Uncheck **Fit whole diagram**
to read labels at full size, then scroll or swipe inside the diagram (or focus
it and use the arrow keys). Selecting the diagram opens the interactive browser
with drill-down navigation and the step-through walkthrough for dynamic views.
Expand **Using the map** for help and the tag legend.

## Rules

- Add elements and relationships only with repository evidence, and link them
  with `link https://github.com/githubnext/gh-cao/blob/main/<path>` (or `tree`
  for directories). The unit test fails when a linked path does not exist.
- Tag optional, alternative, and demo-only parts; never present them as defaults.
- Give each new top-level element one layer tag. Put extensions in
  `extensions.c4` with `distribution` and `installedBy` metadata.
- Keep the runtime overview at system level and group by responsibility rather
  than distribution. Keep package ownership and install relationships in the
  `distribution` view.
- Use layer tags as annotations across these views; do not make `#core` and
  `#extension` the primary runtime grouping.
- Keep secondary and optional runtime paths in the focused drill-downs.
- Keep the view set lean: one overview, one distribution view, one drill-down
  per system with meaningful internals, the key flows, and one deployment view.
  Do not add views that duplicate another view's scope or only toggle a
  presentation variant; the unit test pins the set.

## Keeping the map current

The map is coupled to its sources in two ways:

1. **Section links.** Every `#core` and `#extension` system links the
   `ARCHITECTURE.md#section` it derives from. The unit test resolves each
   anchor against the checked-out headings, so renaming or removing a section
   fails CI until the model follows.
2. **Same-change updates.** `AGENTS.md` requires updating the model whenever a
   change adds, removes, or renames a system, container, boundary, data flow,
   deployment profile, or distribution.

The repository-local
[LikeC4 Architecture Maintainer](../.github/workflows/likec4-architecture-maintainer.md)
also checks daily (or on manual dispatch) for source-backed drift in the model,
derived diagrams, and related architecture documentation. It proposes at most
one validated draft PR at a time; it does not replace same-change updates or
human architectural decisions. Its history window is bounded to the latest
100 commits from 30 days, and it performs source/build checks, not rendered
visual inspection. Standalone SVG generation and Wiremap evidence maintenance
remain separate workflows.

## Overview layout

The `index` view uses a manual layout to keep the runtime roles visually
distinct: the operator and `gh cao` interface sit above and to the left of the
control plane; GitHub Actions + gh-aw is the execution plane to its right;
observability is a separate side channel; review and target repositories are
below the control plane. The dashboard sits level with the operator and is
explicitly marked as having no rollout authority. All overview boxes share one
size. Edges use orthogonal paths with rounded corners and attach at box-side
midpoints; the generator rejects any other anchor. The two output arrows share a
centered stem before branching. Other views keep Graphviz auto-layout, so their
edge anchors are not constrained.

Element text uses the larger `lg` scale. LikeC4 has no relationship text-size
property, so `styles.css`, which `styles.customCss` in `likec4.config.json`
loads, enlarges edge labels from 14px to 20px in every view and embed. The
generator scales overview label boxes by the same `LABEL_SCALE`; keep the two
in sync.

`scripts/architecture-layout.mjs` owns the geometry. Its `centres` table places
nodes on the grid, and its `routes` table defines the edge paths and label
positions. The script takes the auto-layouted view and keeps its labels, styles,
links, and hash. It then writes `layouts/index.likec4.snap`, which
`manualLayouts.outDir` in `likec4.config.json` points at. Never edit the
snapshot by hand.

```sh
npm run architecture:layout   # regenerate after model, view, or layout edits
```

`npm run architecture:validate` runs the script with `--check`. The check fails
when the snapshot is stale, when a node has no position, or when an edge has no
route. Drill-down and flow views keep automatic layout.
- Keep authority semantics intact: evidence and the dashboard grant no rollout
  or write authority, and targets receive only declared safe outputs.

## Known discrepancies

- `ARCHITECTURE.md` lists an `activity/` source directory that does not exist in
  the checkout. The map models Activity through `dashboard/report/`, the native
  collector in `server/`, and `specs/server-ingestion.md`.
- The Azure profile follows `docs/deployment-azure.md` (Container Apps, a
  separate collector app, and private PostgreSQL Flexible Server). Azure
  supporting services (Key Vault, registry, networking, logs) are not modeled.
- The dashboard data specification served by the installed CAO plugin
  (v1.8.3) still describes a production static Pages/IndexedDB deployment and
  SQLite for local/headless consumers. The checked-out specification (v1.8.6)
  and `serve_pages.go` retire both, so the map follows the checkout. Update the
  storage profiles if a later contract reintroduces either backend.
