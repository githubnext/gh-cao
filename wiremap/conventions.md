# CAO Wiremap modeling conventions

- This experiment is a logical component map, not a deployment inventory.
  Override upstream's one-node-per-workload extraction convention: a `service`
  is an explicitly owned executable component or domain contract identified in
  `ARCHITECTURE.md`, even when co-resident in the Go server. A `call` includes
  in-process contract invocation. Do not imply an HTTP hop or separate process.
- Model the hosted Go/PostgreSQL path and the synthetic browser worker path
  together, without implying they are concurrent acquisition backends.
  `dashboard` denotes the main-thread presentation/client boundary;
  `data-worker` owns browser ingestion and declarative query execution.
- Include telemetry, overriding upstream's observability exclusion. Its
  configured OTLP destination is `otel-exporter-otlp-endpoint`; enabling it
  remains optional. Never invent a destination hostname from credentials.
- Use package or executable names for component IDs; keep established IDs
  during incremental updates. `traces` denotes the `collectnative.TraceService`
  contract and its selected adapter, not a new deployed service.
- Keep canonical and operational adapters as separate components connected to
  the same `cao_dashboard` store. That store names the documented local
  PostgreSQL database, not a requirement that hosted datasets share a database.
  Do not turn individual SQL tables into invented databases.
- `indexeddb` is disposable browser storage, never hosted fallback or authority.
  `gh-aw` is the installed upstream CLI, not an embedded CAO compiler.
- Anchor declarations and real wiring in repository-owned non-generated source.
  Copy complete, non-sensitive trimmed lines when practical, otherwise a unique
  contiguous identifying snippet. Byte validity alone is not semantic proof.
  Never use `known` for missing repository evidence or fabricate line numbers.
- Keep optional archive and webhook components visible as logical boundaries,
  not claims of deployment or acceptance. Redis, Blob, ADX, DuckDB, Azure and
  the archive's internal relationships are initially incomplete; expand only
  with verified source evidence. This is not a complete dependency inventory.
- Preserve every base-branch `rule` line exactly during review and maintenance.
  The bootstrap contains no executable rules. Neither workflow can introduce
  policy. Proposed and draft ADRs alone cannot establish an enforced rule.
- Changes confined to implementation inside a node may have no graph delta.
  Semantic contract changes still warrant advisory review with source evidence;
  a native "No architecture change" report is not proof of no impact.
