# Experimental Wiremap architecture governance

CAO is experimenting with the upstream Apache-2.0
[Wiremap project](https://github.com/ghostdogpr/wiremap), pinned to **v0.1.0**
at commit `087cb4f3b2bddff1919fd791cf61c7ae5e986061`.
This is a removable developer aid, not a new architecture authority.
[ARCHITECTURE.md](../ARCHITECTURE.md) and current specifications remain the
sources of truth.

All experiment documentation, scripts, tests, replay fixtures and local generated
artifacts live in `wiremap/`. Only the AW sources and generated locks live in
`.github/workflows/`.

**Experimental; live acceptance is pending.**
The initial model has no executable rules: adding them was not authorized.
Native compilation checks syntax and generated jobs, not live reviewer acceptance.
Do not treat the historical CLI replay as live reviewer acceptance.

## Explore the map and evidence

From a Linux x86_64 checkout with Node.js, `tar`, glibc 2.34 or newer and zlib:

```bash
npm --prefix wiremap run install-cli
npm --prefix wiremap run check
npm --prefix wiremap run view
```

Open `wiremap/.tmp/architecture.html` in a browser. This is Wiremap's native
self-contained interactive visualization, including source-snippet panels.
No server, database, hosted viewer or additional frontend is installed.
The generated file is ignored and never committed. Other platforms can install
the matching **v0.1.0** asset from upstream; this experiment's checksum-pinned
installer deliberately supports only the CI platform.

The version-controlled model is [model.txt](model.txt),
with [source evidence](evidence.txt),
[modeling conventions](conventions.md) and
[design-decision references](rule-sources.md).
The bootstrap covers logical ingestion, canonical and operational persistence,
telemetry, server/browser query boundaries, dashboard, webhook infrastructure,
and GitHub/gh-aw/OTLP dependencies. Co-resident components are not separate
deployments: the documented convention deliberately overrides upstream's
workload-only extraction and observability exclusion.

To inspect a change, save the earlier committed model into a temporary directory,
then use upstream commands directly:

```bash
BASE="$(mktemp -d)"
git archive HEAD wiremap | tar -x -C "$BASE"
# Update the working model and evidence for your source change.
wiremap/.tmp/bin/wiremap fmt
wiremap/.tmp/bin/wiremap check
wiremap/.tmp/bin/wiremap report --base "$BASE"
wiremap/.tmp/bin/wiremap view --base "$BASE" --no-open --out wiremap/.tmp/change.html
```

Only create model facts supported by current source; preserve approved rules.
Both the HTML and native reports contain source snippets. Do not publish them
or use `--link` for private evidence: upstream hosted-viewer links carry the
model in their fragment. Local HTML avoids third-party hosting entirely.

## Advisory workflow design

The [PR reviewer](../.github/workflows/wiremap-pr-reviewer.md) uses
`pull_request_target` specifically to execute trusted base-branch tooling.
Automatic PR checkout is disabled; exact head sources are unpacked only as
inert data into a random temporary workspace. The candidate model, conventions
and decision references are overwritten with exact base copies before reasoning.
It incrementally updates candidate model/evidence, runs native `fmt`, `check`
and `report`, and can submit only one **COMMENT** review. Meaningless changes and
duplicate findings produce no visible review. This is not a required status check
and never approves, requests changes or merges.

The [daily maintainer](../.github/workflows/wiremap-architecture-maintainer.md)
uses the pinned default-branch checkout and Git's last model commit as its
incremental evidence window. It repairs stale snippets and missing relationships
without a whole-repository re-extraction. It waits while a maintenance PR is open
and emits at most one draft PR containing the native human-readable diff.
Only `wiremap/model.txt` and `wiremap/evidence.txt` are allowed outputs.
Evidence-only repairs may be meaningful; formatting and incidental line movement
are not. Failed validation or policy conflicts stop publication.

Both workflows declare the upstream skill at the same immutable commit.
GitHub access is read-only; all writes use existing GH-AW safe outputs.
The small helper installs the verified upstream release, prepares inert trees,
and compares trusted rule/convention text. It does **not** implement extraction,
architectural validation, diffing or visualization.

These are repository-local development automations, following the existing
repository-reviewer and Aspire QA pattern, not operational campaigns.
They do not import shared control, discover a fleet, enroll targets, modify
`cao.json`, deploy infrastructure or change GH-AW's compiler/runtime/harness.

## Constraints and limits

- Native `check` verifies grammar, graph rules and snippet presence. It cannot
  prove that a valid snippet actually establishes a dependency, that the model
  is complete, or that authorization and transactions are correct.
- The rule-free bootstrap means **no native policy enforcement**. Humans must
  explicitly approve and implement any future rule additions. Both workflows
  preserve base-branch rule lines and conventions and may never introduce
  rules or exceptions to make a change validate.
- The model initially leaves optional Redis, Blob, ADX, DuckDB and Azure
  deployment details incomplete. The archive boundary is present, but its
  internal connections are not yet modeled. Do not infer absence or readiness.
- Query semantics, privacy, rollout and durability changes can matter without
  new graph edges. The advisory reviewer must compare changed source and existing
  contracts rather than use a clean graph as a clean bill of health.

## Evaluation and activation

Read the [historical evaluation](evaluation.md). Reproduce its scoped
native replay with:

```bash
npm --prefix wiremap run install-cli
npm --prefix wiremap test
npm --prefix wiremap run replay
```

Replay reads pinned historical source from GitHub and never executes it.
The default generated report is `wiremap/.tmp/replay.json`.
The Wiremap package has no npm dependencies. Its explicit `test` command
requires the native CLI and fails rather than skipping when it is absent.

Before activation, compile both sources with the existing policy-pinned GH-AW
compiler and inspect the emitted jobs, trusted checkout and safe-output scopes:

```bash
gh aw compile wiremap-pr-reviewer wiremap-architecture-maintainer \
  --strict --schedule-seed githubnext/gh-cao --action-mode action
```

Commit the generated lock files with the reviewed sources. Compilation is not
runtime acceptance. Perform bounded manual runs, independently label findings,
and collect actual AI Credits and duration before any broader adoption.
Do not add either check to branch protection during this experiment.

Both locks were generated with gh-aw **v1.4.4**. The compiler warns about the
privileged `pull_request_target` trigger and unavailable engine release-age
metadata. Review those warnings and the trusted-base isolation before live use;
they were not suppressed.

## Removal

Remove `wiremap/` and the two workflow sources and their generated locks.
No installed campaign, database migration, persistent service or fleet policy
needs removal. Local generated artifacts are ignored under `wiremap/.tmp/`.
