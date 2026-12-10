# Session-archive grader query feasibility

## Status and scope

This is a living progress tracker, not an implementation contract. It records
whether each upstream `github/gh-aw` grader can be recomputed as a reviewed
declarative `session-query` over the private session archive, what blocks the
graders that cannot, and which language or projection extensions would unlock
them. Normative archive, evidence, and query behavior remains in
[`session-archive.md`](session-archive.md); Dashboard Language vocabulary remains
in [`docs/dashboard-language-specification.md`](../docs/dashboard-language-specification.md).
Nothing here approves new evidence, broadens the query profile, or changes a
grader's semantics.

| Item | Value |
| --- | --- |
| Baseline replay pin | `github/gh-aw` `5ac122295e5e839aa15a727ecf4762f3e680cc24` ([`grader-source-pins.json`](../server/internal/sessionarchive/testdata/grader-source-pins.json)). The 23 accepted definitions below were compared with this revision, not with current `main`. |
| Last upstream review | 2026-12-10: [`3b9d4f9d`](https://github.com/github/gh-aw/blob/3b9d4f9dd603610638d3d8f49926a7ec59c67c5b/actions/setup/js/builtin_graders.json) retains 77 IDs and 70 [defaults](https://github.com/github/gh-aw/blob/3b9d4f9dd603610638d3d8f49926a7ec59c67c5b/actions/setup/js/default_graders.json). The new [upstream Lean model](#upstream-lean-correspondence) covers ten. Comparison budgets affect trajectory grade availability; see [current recurrence queries](#current-recurrence-queries). |
| Upstream sources | The original `actions/setup/js/` registry, session lookups, trace, trajectory and working-set graders; the December revision also registers request, invocation, retry, revision, enforcement, context and memory analyzers. |
| Query profile | `session-query`, `language-version: "0.2.0"`, source `archive-events` (`AnalyticalCapabilities` in `server/internal/sessionarchive/analytical.go`); every backend also advertises the Phase 1, Phase 5, E1 and Phase 7 item sources, Phase 2 chaining, Phase 4 row-level compute, windows and structured-family states, Phase 5 joins, the Phase 7 `trim` and `strip-prefix` functions, the G1 `keyword-match` function and the G2 `log2` and `concat` functions, within the Phase 6 budgets (8,192-byte requests, nine-field window partitions) |
| Graders in scope | 70 default and 7 opt-in built-ins. The opt-ins are the three code search/read/edit metrics, process alignment, skill constraints, tool-wise score and trajectory nDTW. The historical 35 are classified in §4; the 42 additions in §15. Recorded results, custom scripts and operational-value evaluation are not session-query recomputations. |

| Implementation status | Baseline IDs | December additions | Total |
| --- | ---: | ---: | ---: |
| Grader accepted on DuckDB and Kusto at its replay pin | 23 | 0 | 23 |
| Observed-mode grader implemented on DuckDB only | 0 | 3 | 3 |
| Component only; no grader value | 0 | 1 | 1 |
| No grader or separately tracked component | 12 | 38 | 50 |
| **Upstream IDs reviewed** | **35** | **42** | **77** |

The three [observed compaction graders](#observed-compaction-graders)
emit real sample values, not whole-run scores. The one `component-only` entry is
[`token-accounting-coverage`](#first-slice-protected-request-accounting).
The other 12 baseline IDs are 11 vocabulary-gated and one out of scope
([§4.4](#44-summary-of-the-35-baseline-graders)); the 38 remaining additions
are grouped by their missing evidence or operations in [§15](#15-december-upstream-graders).

For the next review, compare upstream `main` with the **last upstream review**
SHA, including shared lookup and analyzer dependencies. For changed IDs or
semantics, update this inventory and any affected baseline entries in
[`grader-query-attempts.json`](../server/internal/sessionarchive/testdata/grader-query-attempts.json).
Advance an executable replay pin only after replaying the affected definitions;
a registry review alone is not acceptance.

### Current recurrence queries

For the December 10 revision, run
`node scripts/session-recurrence-query.mjs recurrence-determinism` (also accepts
`recurrence-laminarity` and `recurrence-trapping-time`). Pass its JSON output as
the `query` in a `session-query` 0.2.0 request. The generator reads only the
historical definition; the database executes the calculation. The original
23 definitions and their replay pins are unchanged. These are updated versions
of three existing graders, not three additional IDs.

For an isolated enabled grader with a fresh budget, gh-aw charges
`n*(n-1)/2` comparisons for determinism and `n*n` for either vertical scan,
where `n` counts canonical visits, not raw array elements. Beyond 10 million
comparisons, a previously measurable value is now null (`comparison-budget`).
The inherited archive qualifications still apply. These definitions do **not**
reproduce an arbitrary manifest batch: its remaining 20-million shared budget
depends on earlier enabled graders, including the data-dependent LZ scan.
Registry membership does not supply that execution history.

[Lean](lean/RecurrenceBudget.lean) proves the two cutoff predicates equivalent
to the [pinned comparison charges](https://github.com/github/gh-aw/blob/f1f2e3bafee75e85994af99b7a211732a5f73687/actions/setup/js/trajectory_graders.cjs)
for every natural visit count. Run `lean specs/lean/RecurrenceBudget.lean`
with Lean 4.24.0. `CAO_SESSION_ARCHIVE_REQUIRE_DUCKDB=1 go -C server test
./internal/sessionarchive -run '^TestDuckDBRecurrenceComparisonBudget$' -count=1`
compares the emitted queries against upstream values and nulls immediately
around both cutoffs. This is local replay, not new Kusto acceptance.
The upstream grader model does not cover recurrence. The cutoff theorems do
not prove the full archive projection, score or SQL lowering.

### Upstream Lean correspondence

The [pinned grader model and axiom audit](https://github.com/github/gh-aw/tree/3b9d4f9dd603610638d3d8f49926a7ec59c67c5b/specs/graders/lean)
prove equality of two scoring formulations on typed evidence for the original
ten built-ins. Five have full archive definitions: `execution-step-count`,
`execution-duration`, `working-set-rebuild-factor`, `context-growth`, and
`artifact-production`. The [correspondence check](../scripts/verify-session-grader-lean.mjs)
fetches both hash-pinned Lean files and compiles the model and audit.
The [step and artifact theorems](lean/SessionGraderAggregates.lean) cover
selecting the request family before or after counting and summing eligible
artifact counts across type groups. The [duration theorem](lean/SessionDuration.lean)
covers count-based completeness, null on an empty group, ordered binary64 sums,
and first-valid fallback. It assumes agent-phase, sequence-ordered rows and
that a selected total at or below the safe upper bound is finite.

The [token theorems](lean/SessionTokenGraders.lean) cover valid-input count,
exact sum and positive peak for working-set rebuild factor; and valid-pair
count, first-row denominator and safe totals for context growth. These start
after family selection and token projection. For wide integer accumulation
the backend must preserve the sum and round its conversion correctly; the
context-growth bridge explicitly requires binary64 zero and addition behavior
in and beyond the safe range. The [archive axiom audit](lean/SessionGraderAudit.lean)
checks each named theorem against the same axiom allowlist as upstream.

The verifier then compares model values and availability to the production DuckDB replay. Run
`node scripts/verify-session-grader-lean.mjs` with Lean 4.24.0 on PATH (or set
`GH_AW_GRADER_LEAN_BIN` to its absolute executable path). It requires DuckDB,
Go and access to the pinned public sources. The synthetic sessions exercise
source precedence, suppressed artifacts, missing versus zero, wide token sums,
ordered fractional durations and overflow fallback. This is executable
correspondence on those inputs, not a proof of SQL lowering or ADX parity.

`tool-failure-count`, `tool-success-rate`, and `trajectory-efficiency` take
already reconciled calls in Lean; `retries` takes already qualified records;
`loops` also assumes canonical argument keys. These are precisely the missing
or excluded inputs in §4.1. The proof does not authorize collecting them or
turn a component count into a grader.

## 1. Current profile baseline

`session-query` 0.2.0 is a strict subset of Dashboard Language. It provides:

- Typed scalar `archive-events` columns. `PayloadJSON` and structured families
  are not analytical inputs.
- Conjunctive `equals`, `in`, `gte` and `lt` predicates.
- The `state` predicate, which applies to promoted scalars, declared structured
  families and typed item fields. Its values are
  present, absent, null, invalid, excluded, redacted and valid.
- One `aggregate` stage with reducers `count`, `distinct-count`, `sum`, `max`,
  and ordered `first`. Filtered measures are supported.
- `post-aggregate` with the functions `if`, `equals`, `gt`, `lte`, `and`,
  `sum`, `difference`, `product`, `quotient`, `coalesce`, `is-null`, and the
  Phase 7 `trim` (JavaScript `String.prototype.trim` whitespace) and closed
  literal `strip-prefix`, and the G2 `log2` and two-string `concat` (§14).
- On local DuckDB and hosted ADX, the item sources `archive-objectives`,
  `archive-actions` and `archive-states` (Phases 1 and 1b).
- On local DuckDB and hosted ADX, query chaining through at most eight earlier
  definitions, each grouped by exact trace and projection identity (L3,
  Phases 2 and 2b).
- On local DuckDB and hosted ADX, row-level `compute` before `aggregate`
  (L2), `previous` and `row-number` windows over a total, trace-bound order
  with at most nine partition fields (L5, Phase 6), and `state` over the `Error`, `Usage` and `Provenance` families (L6)
  (Phase 4).
- Ordering and limits.
- Up to four trace-scoped unique-right `inner`/`left` equality joins (Phase 5).
- The nested and IR-event item sources of Phase 5, the E1 sources
  `archive-observations`, `archive-tool-calls` and
  `archive-observation-consumers`, and the Phase 7 sources
  `archive-resources` and `archive-reference-patch-files` plus the
  `archive-actions` fields `ActionType`, `Consequential` and `Target`.
- Requests of at most 8,192 bytes, including the repository name (Phase 6).

It has no general regex, `ln` or `exp`. Phase 7's `trim` and `strip-prefix`
are closed functions whose patterns are generated by the trusted lowerers.
G2's `log2` is the only transcendental function; its results are compared
within a declared, per-definition tolerance (§14).

The full Dashboard Language already standardizes several of the missing
capabilities:

- `difference` and `product` (§5.5.1), now ported as L1.
- Row-level `compute`, now ported as L2.
- Equality joins, including `inner-many`, with at most four per query
  (DLS-QUERY-005..008).
- Queries that read earlier queries (DLS-QUERY-017), now ported as L3.
- `previous` and `row-number` observation windows (§5.5.4), now ported as L5.

Porting those constructs is preferred over inventing archive-specific
vocabulary. No Dashboard Language construct provides regex, logarithm or
exponential functions, recursion, iteration, or caller-supplied reference
data.

## 2. Status legend

| Status | Meaning |
| --- | --- |
| `implemented` | A reviewed definition under `server/internal/sessionarchive/testdata/graders/` matches the pinned upstream values and unavailable states in real DuckDB (`TestGraderReplayEvidence`) and, when configured, Kusto (`TestKustoUsageGraderReplay`). |
| `implemented-local` | A reviewed definition replays on production DuckDB, with explicit fail-closed limitations. It is not accepted on Kusto. For observed definitions, only the named evidence mode is implemented. |
| `component-only` | A reviewed query under `server/internal/sessionarchive/testdata/grader-components/` computes diagnostics on retained evidence but does not emit the upstream grader value. It does not count toward either implementation status above. |
| `extension-ready` | Required evidence is already in the approved archive contract. Only the listed `L*` and `S*` extensions are needed. Feasibility is a reviewed hypothesis until a definition replays. |
| `evidence-gated` | Requires evidence that no approved family covers. The approved IR families are `objectives`, `actions`, `states`, `events`, `attemptResults` and `startupAttemptResults`, plus, since E1, `observations`, `toolCalls`, `provenanceEdges`, `resources` and `reference`. Any other evidence needs a separate privacy review before any query work. |
| `vocabulary-gated` | Requires a capability that Dashboard Language does not define or that this profile rejects (`G*`). |
| `out-of-scope` | Excluded by privacy policy, or executes arbitrary code. |

## 3. Extension catalog

Extensions are proposals. Each one requires its own reviewed change to
`session-archive.md`, `AnalyticalCapabilities`, the DuckDB and KQL lowerers,
and shared conformance tests. A backend that cannot implement an extension
MUST reject the query rather than approximate it.

| ID | Extension | Origin | Notes |
| --- | --- | --- | --- |
| L1 | `difference` and `product` post-aggregate and compute functions | DL §5.5.1 | Same null and finite-number rules as `quotient`. |
| L2 | Row-level `compute` before `aggregate`, with `if`, `equals-any`, `greater-than` and `and` | DL `compute` | Classifies rows before counting, for example a disjunctive tool failure. Avoids adding OR predicates. |
| L3 | Query chaining: a definition reads one earlier definition in the same request | DLS-QUERY-017 | Supports two-stage aggregation, such as per call key then per trace, or per state id then per trace. Every stage keeps exact trace and projection identity. |
| L4 | Equality joins (`inner`, `left`, `inner-many`), at most four per query | DLS-QUERY-005..008 | Applies only within one trace and projection. Expansion fails closed at the row budget. No cross joins. Lowering constraints are in §3.1. Phase 5 ships `inner` and `left` with a unique right key; `inner-many` is not needed by any grader and stays unimplemented (§10). |
| L5 | `previous` and `row-number` windows with `groupby`, usable before aggregation through L3 | DL §5.5.4 | Ordering must be on `Sequence` or a preserved element ordinal, never on ingestion order. Lowering constraints are in §3.1. |
| L6 | `state` predicate over approved structured families, for example `Error` non-null or `RetryHint` present | Archive-specific | Reads the existing presence metadata only. Never exposes or stringifies values. |
| S1 | Child-row sources that flatten approved arrays: `archive-objectives`, `archive-actions`, `archive-states`, `archive-ir-events`, `archive-attempt-results`, and nested `archive-objective-dependencies` | Archive-specific | One row per original element, with parent trace, projection, `Sequence` and element ordinal. Element scalars come from generated `@evidence` paths with the same state metadata. Preserves values without deriving state identity or scores. Changes the generated archive schema and contract version. |
| S2 | `trajectory-ir` binding of S1 sources to upstream's `trajectoryIR` (the last agent-phase `trajectory.ir` per trace) | Archive-specific | The trusted lowerer selects the binding at query time, not at capture. Traces whose upstream value would come from a synthesized fallback collection report `unavailable`, which is a declared and tested divergence. |
| G1 | Regex or keyword matching over text | — | General and caller-supplied regex stays rejected. **Path normalization resolved (Phase 7):** `trim` and closed literal `strip-prefix` reproduce upstream `normalizeFilePath` exactly (§12). **Closed keywords resolved (G1):** with user-directed approval of the retry `message` and objective `description` fields ([`session-archive.md` §2.3](session-archive.md#23-retry-message-and-objective-description-approval-user-directed)), the closed `keyword-match(text, set)` function matches the two fixed upstream keyword sets through explicit ASCII classes on both backends (§3.1, §13). Unlocks `policy-near-miss`. Skill constraints still need caller-supplied regex (G4); `retries` also needs attempt-history evidence (§4.1). |
| G2 | `log` and `exp` functions | User decision | **`log2` resolved (user-directed, §14).** The user accepted a small, declared rounding tolerance for `log2`-based results. `log2` (plus two-string `concat`) is a closed function on both backends, and only `event-entropy-rate`'s `value` carries an absolute bound of 2^-39; every other grader and field stays bit-exact. `ln` and `exp` stay rejected: no remaining grader needs them without G3 or G4 (§3.1). |
| G3 | Recursion, graph reachability, or iterative or dynamic-programming algorithms | — | Rejected. Blocks provenance lineage, LZ76 and DTW. The RQA graders do not need it (§4.2). |
| G4 | Caller-supplied grader configuration or reference data (constraints, reference trajectories or patches, process models) | — | Rejected for the authenticated archive profile. Would need separately reviewed reference evidence. |
| G5 | Window partitions over eight fields, or definitions over the 4,096-byte request budget | — | **Resolved (Phase 6).** Profile budgets, not Dashboard Language gaps. The reviewed profile change raises the window partition limit to nine fields and the request budget to 8,192 bytes, with new Kusto acceptance (§12). Unblocked `recurrence-determinism`. |
| E1 | Approval of IR `observations`, `toolCalls`, `provenanceEdges`, `resources` and `reference` | User decision | **Decided (user-directed).** The user chose to approve the five whole collections ("you can store them all", confirmed as option 1) rather than a field allowlist. They are generated `@evidence` families under transform `cao-approved-events-v3` ([`session-archive.md` §2.2](session-archive.md#22-trajectory-ir-collection-approval-user-directed)). Approval stays explicit per event policy and default-off. It does not approve tool arguments outside these collections, models, cache counters or safe-output titles and URLs. |

### 3.1 Backend lowering constraints

Every extension must run efficiently and give identical results on local
DuckDB and hosted Kusto (ADX). Replay compares values with exact equality, so
"close" floating-point results are failures. The DuckDB findings below were
measured with the CLI at one thread and 256 MiB. The Kusto findings for
L4 to L6 and G1 rely on the Microsoft Learn KQL reference, because the Kusto
emulator does not run on the ARM development host. They must be confirmed in
the `session-archive-kusto` job before hosted support is advertised, as the
Phase 1b and 2b lowerings were (§6).

Phases 1b and 2b found two emulator-only constraints:

- **Reserved identifiers.** KQL reserves bare identifiers that start or end
  with `__`; such `let` names fail to resolve (`SEM0100`). Lowerers emit plain
  names or bracket-quoted `["__…"]` identifiers.
- **Dynamic date conversion.** `dynamic(...)` literals and `parse_json`
  convert ISO date-like strings to `datetime`, which changes their `tostring`
  text and `gettype`. Fixtures therefore use typed `datatable` rows. IR string
  values are marked before `parse_json` and unmarked when typed, so they are
  never converted (§12).

- **L5 windows.**
  - **DuckDB lowering:** `row_number()` and `lag()`
    `OVER (PARTITION BY <trace key>, <groupby> ORDER BY …)`. Both windows over
    1,000,000 rows (200 traces × 5,000 items) took 56 ms.
  - **KQL lowering:** `partition` by the trace key, with `hint.strategy=native`
    or `shuffle` by key cardinality, containing `sort`, `row_number()` and
    `prev()`. A global `serialize` funnels every row to one node and MUST NOT
    be used.
  - **Unique order key:** Kusto `sort` is not stable. The order key must end
    with a unique tiebreak (`Sequence`, then the element ordinal), and hosted
    plans whose order key is not unique are rejected rather than relying on
    "ties keep input order".
  - **Explicit null placement:** the lowerers emit null placement explicitly
    because the engines' defaults differ.
  - **First-row nulls:** Kusto strings cannot be null, so the KQL lowerer
    derives the null first-row `previous` from a `row_number() == 1` flag, not
    from `prev()`'s default value.
- **L4 joins.**
  - **DuckDB lowering:** hash joins.
  - **KQL lowering:** an explicit `kind` (`inner` or `leftouter`). KQL's
    default `innerunique` silently deduplicates the left side and MUST NOT be
    emitted. Phase 5 emits no `hint.strategy`; a shuffle hint changes only
    the cost and remains a tuning option.
  - **Trace and projection key:** every join key includes the trace and
    projection key.
  - **Missing keys:** missing keys are excluded explicitly, because DuckDB
    NULL never matches but a KQL `""` key matches `""`.
- **L2 and L6.** Lower to `CASE` and `extend` expressions and reuse the
  existing presence metadata. The cost is negligible. Integer arithmetic stays
  in `BIGINT` and `long`. An integer-over-integer quotient is one correctly
  rounded IEEE division, so it is identical across engines and V8.
- **G1 keyword matching.**
  - **Regex dialects:** DuckDB `regexp_matches` is RE2. KQL `matches regex`
    uses Rust `regex` semantics, where `\b` and `\w` are Unicode-aware, while
    RE2 and JavaScript non-`u` `\b` are ASCII. RE2 `(?i)` also applies Unicode
    simple case folding (Kelvin sign `K` to `k`, `ſ` to `s`), which JavaScript
    non-`u` `/i` does not. On DuckDB, `(?i)\bcheck\b` matches `checKx` where
    upstream does not. `(?i)\bretry(ing)?\b` is exact on DuckDB only because
    no letter of `retry(ing)` has a non-ASCII fold, and it still differs on
    KQL through Unicode `\b`.
  - **Lowering:** a closed keyword list must therefore never be lowered with
    `\b`, `\w` or `(?i)`. It is lowered to explicit ASCII classes, for example
    `(^|[^A-Za-z0-9_])[rR][eE][tT][rR][yY]([iI][nN][gG])?([^A-Za-z0-9_]|$)`.
  - **Measured parity:** on 20,000 fuzzed strings with non-ASCII letters,
    Kelvin sign, long s and dotted or dotless `i`, that DuckDB pattern matched
    upstream `/\bretry(?:ing)?\b/i` exactly. The executable evidence in §4.2
    checks both upstream patterns on DuckDB.
  - **Production lowering (§13):** `keyword-match` emits exactly this
    pattern form on both engines, as DuckDB
    `coalesce(regexp_matches(text, pattern), false)` and KQL
    `text matches regex @'pattern'`. `TestKustoKeywordLowering` runs all
    426 fixture texts through the real Kusto emulator, so the KQL side of the
    keyword evidence is executed, not only referenced.
  - **Cost and exclusions:** both engines match in linear time. KQL `has` uses
    different term tokenization and is not an equivalent. Caller-supplied
    JavaScript regex cannot be translated faithfully to either dialect and
    stays rejected with G4.
- **G2 logarithms.** Over 80,199 rationals `t ÷ c` with `t ≤ 400`, DuckDB
  differed from V8 in the last bit for 1,110 `log2` results (1.4%), 5,790 `ln`
  results (7.2%) and 7,007 `exp` results (8.7%). ADX uses a third math library
  (untested). Upstream entropy also sums terms in `Map` first-occurrence
  order. G2 can be revisited only if replay adopts an explicit tolerance
  contract. **Resolved for `log2` (§14):** the user accepted a declared
  tolerance. The definition reproduces the `Map` first-insertion summation
  order exactly, so only per-term `log2` rounding and its propagation remain;
  the analytic bound and the measured DuckDB and ADX differences are in §14.
- **G3 algorithms.**
  - **LZ76:** Kaspar–Schuster parsing is sequential, with a prefix substring
    search. A DuckDB recursive CTE would take about n iterations of O(n) work,
    and KQL `scan` has no prefix lookback.
  - **Provenance lineage:** needs unbounded reachability, which a DuckDB
    recursive CTE and bounded-hop KQL `graph-match` do not express
    identically.
  - **DTW:** an O(n·m) dynamic program.
  - **Conclusion:** none has an efficient, identical lowering on both engines.

## 4. Per-grader feasibility

Effort is S, M or L relative to the four usage definitions. The CAO column
marks the 15 candidates in the
[fresh evidence contract](session-archive.md#21-fresh-original-evidence-contract).

### 4.1 Default graders

| Grader | Upstream formula | CAO | Status | Needs | Effort |
| --- | --- | --- | --- | --- | --- |
| `execution-step-count` | Proxy usage count, or aggregate usage count | yes | `implemented` | — | — |
| `execution-duration` | Sum of complete selected durations, with execution-result fallback | yes | `implemented` | — | — |
| `working-set-rebuild-factor` | Total input ÷ peak input | yes | `implemented` | — | — |
| `context-growth` | Total tokens ÷ first-record tokens | yes | `implemented` | — | — |
| `tool-failure-count` | Reconciled calls whose completion is false, success is false, `isError` is set, status is error or failure, or error is non-null | yes | `vocabulary-gated` | G3 (FIFO pointer skips). Otherwise L2–L6 and text `first` | — |
| `tool-success-rate` | (calls − failed) ÷ calls, or 1 when there are no calls | yes | `vocabulary-gated` | G3 (FIFO pointer skips). Otherwise L1–L6 and text `first` | — |
| `trajectory-efficiency` | Distinct tool names ÷ reconciled calls, or 1 | yes | `vocabulary-gated` | G3 (FIFO pointer skips). Otherwise L2–L5 | — |
| `artifact-production` | Applied `safe_output.result` with success or absent status, minus absent-status types with a safe-outputs-phase outcome | yes | `implemented` | — | — |
| `retries` | MCP retry events (event, `retryHint` or a message regex) plus deduplicated harness attempts | yes | `vocabulary-gated` | **Reclassified (§13).** The message half is resolved: the field is user-approved and `keyword-match` lowers it exactly. The harness half still needs S1 (`archive-attempt-results`), startup-scope extraction from `attemptId` (a capture regex beyond closed keywords), JSON-typed last-wins deduplication and a canonical-attempt anti-join | — |
| `loops` | Consecutive identical session, tool name and arguments | no | `out-of-scope` | Tool arguments are not approved | — |

Tool-call reconciliation is the shared prerequisite for the three tool
graders. Upstream `createSessionLookups` reconciles calls in five steps:

1. Pair native starts and completions by `ToolCallId`.
2. Pair calls without an ID match FIFO by tool name, within session, agent and
   harness attempt scopes.
3. Collapse resume-strategy attempts to their root scope.
4. Add gateway `mcp.tool_call` and `tools/call` RPCs.
5. Drop gateway calls whose IDs match a native call.

No reconciliation result is persisted at capture.

The pinned parity fixture decides the status. The generator
`scripts/generate-session-query-lowering-cases.mjs` runs upstream
`BUILTIN_GRADERS` on 35 hand cases covering each rule and 60 seeded random
traces. `TestDuckDBLoweringEvidenceIntegration/reconciliation` runs the
reference plan in
`server/internal/sessionarchive/testdata/lowering/reconciliation.sql` on
DuckDB and requires identical values. The plan has no recursion:

- **Resume mapping:** linear gaps-and-islands, not transitive closure. Within
  each `[path, layer]` invocation ordered by attempt, a resume attempt maps to
  the first attempt of its island. The island number is the count of
  non-resume attempts so far, a `row-number` difference. The plan also needs
  L4 to join the root and text `first` to pick the last mapping of an id.
- **ID pairing:** a completion whose scoped `ToolCallId` appeared earlier
  re-merges into the latest earlier start with that id. Otherwise it takes the
  call of the first completion with that id.
- **FIFO pairing:** once a name queue has a start, the k-th remaining
  completion takes the k-th start if it is queued, otherwise it is an orphan
  call. This includes pointer overshoot.
- **Gateway calls:** grouped by server, id (JSON-typed, so `7` ≠ `"7"`) or
  event index, and attempt scope. Unnamed rows count only after a named row;
  requests do not complete. Native-ID deduplication uses the resolved attempt.
- **Outcomes:** last present value per field, using L6 presence for `error`.

Every non-divergent case matches upstream exactly. Three declared cases
differ, and the test requires them to: upstream's FIFO pointer skips calls
already completed by ID and calls with a mismatched ID, and never revisits
them. Which start a completion takes then depends on the whole prior pairing
history, which is sequential state. Expressing it needs iteration (G3), so
the three tool graders are `vocabulary-gated`. Resume mapping alone would not
have required this. Harness-retry attempt results and startup attempt scopes
are outside the fixture; they need S1 over `attemptResults`.

### 4.2 Trajectory graders

All rows below read the S2-selected `trajectory.ir` collections. Upstream
reports unavailable above 5,000 items, and S1 sources must preserve that
guard. S1 (`objectives`, `actions`, `states`), S2 and L1 shipped in Phase 1;
L3 in Phase 2; L2, L5 and L6 in Phase 4; and L4 with the nested and IR-event
S1 sources in Phase 5 (§10).

| Grader | Upstream formula | CAO | Status | Needs | Effort |
| --- | --- | --- | --- | --- | --- |
| `objective-coverage` | Satisfied objectives ÷ objectives; unavailable on an invalid index | yes | `implemented` | — | — |
| `premature-termination-gap` | Count of objectives with a null or absent `satisfiedAtEventIndex`; unavailable on an invalid index | yes | `implemented` | — | — |
| `grounding-accuracy` | Actions with `validAtIssueTime` true ÷ actions; unavailable unless every flag is boolean | yes | `implemented` | — | — |
| `state-revisit-probability-rep` | (visits − distinct states) ÷ visits, for at least 2 visits. Order only affects diagnostics | yes | `implemented` | — | — |
| `recurrence-rate` | Σ c(c−1) over per-state counts ÷ n(n−1), for at least 2 visits | yes | `implemented` | — | — |
| `recurrence-laminarity` | Vertical-line recurrent points ÷ recurrent points (vmin 2, n ≥ 4) | no | `implemented` | — | — |
| `recurrence-determinism` | Diagonal-line recurrent points ÷ recurrent points (lmin 2, n ≥ 4) | no | `implemented` | — (Phase 6, §12) | — |
| `recurrence-trapping-time` | Mean vertical line length for lines of length ≥ 2 | no | `implemented` | — | — |
| `dependency-order-violation-rate` | Completed dependent objectives whose prerequisite is unsatisfied or later ÷ completed dependent objectives | no | `implemented` | — | — |
| `evidence-saturation-stopping-lag` | IR events after the maximum satisfaction index; every index must exist in the events | no | `implemented` | — | — |
| `exploration-error` | clamp(1 − observations ÷ distinct visited states) when an objective is unmet; zero if all are satisfied. Distinct states are distinct string `ref` of IR `state_change` events, falling back to the record state count | no | `implemented` | — (non-string refs fail closed, §11) | — |
| `exploitation-error` | Unused observations ÷ observations when an objective is unmet and observations ≥ distinct visited states; zero if all are satisfied. Unused means `consumedByActionIds` is not a non-empty array | no | `implemented` | — (non-string refs fail closed, §11) | — |
| `tool-output-consumption-rate` | Tool-originated observations with at least one non-empty string consumer ÷ tool-originated observations. Source IDs must name an IR `toolCalls[].id` | no | `implemented` | — (missing or null IR tool calls fail closed, §11) | — |
| `policy-near-miss` | Unmet guard objectives ÷ guard objectives, where guard objectives are matched by a keyword regex on the description | yes | `implemented` | — (G1 `keyword-match` over the user-approved `description`; objectives or events redaction fails closed, §13) | — |
| `skill-constraint-coverage` | Configured regex constraints that were exercised and passed | no | `vocabulary-gated` | G1, G4 | — |
| `event-entropy-rate` | Bigram conditional entropy ÷ log2 of the alphabet size | no | `implemented` | — (G2 `log2` within a declared 2^-39 tolerance on `value`; null or non-integer indexes and synthesized events fail closed, §14) | — |
| `lempel-ziv-trajectory-complexity` | Normalized LZ76 complexity | no | `vocabulary-gated` | G2, G3 | — |
| `end-to-end-lineage-completeness` | Safe outputs with a provenance path to tool or observation roots | no | `vocabulary-gated` | G3 (reachability over `provenanceEdges`). E1 is resolved | — |
| `action-provenance-coverage` | Consequential actions with a provenance path to evidence roots | no | `vocabulary-gated` | G3 (reachability over `provenanceEdges`). E1 is resolved | — |
| `tool-wise-score` | Longest correct prefix against a reference, with argument credit | no | `vocabulary-gated` | G3 (recursive canonical-JSON argument comparison). Also accumulates fractional per-step credit, so it is not one final integer division. G4 no longer applies: `reference.toolCalls` and the IR `toolCalls` arguments are E1 evidence | — |
| `trajectory-ndtw` | exp(−DTW ÷ (reference length × threshold)) | no | `vocabulary-gated` | G2, G3, G4 | — |
| `code-search-recall` | Reference patch files that were located ÷ reference patch files | no | `implemented` | — (Phase 7, §12) | — |
| `code-read-precision` | Read files in the reference patch ÷ distinct read files | no | `implemented` | — (Phase 7, §12) | — |
| `code-edit-precision` | Edited files in the reference patch ÷ distinct edited files | no | `implemented` | — (Phase 7, §12) | — |
| `process-alignment-fitness` | Satisfied checks against a configured process model | no | `vocabulary-gated` | G4 | — |

E1 reclassification notes:

- **Trace-level candidates.** Several graders search the trace record before
  the IR (`irCandidates(trace, { includeTrace: true })`). At the pin, the
  trace that `createSessionLookups` builds carries no `reference`,
  `observations` or `resources`, so those reads resolve to `trajectoryIR`. That
  is the S2-bound IR payload, so there is no divergence.
- **Synthesized fallbacks.** `trajectoryIR.events` defaults to synthesized
  `{index, kind: event.type}` rows, and `trajectoryIR.toolCalls` falls back
  (`??`) to reconciled calls whose fields are copied from event data. When the
  IR omits either collection, an E1 grader that reads it reports
  `unavailable`, the declared S2 divergence.
- **Size guard.** Upstream's 5,000-item guard (`withTrajectoryLimits`) covers
  every IR collection (`events`, `states`, `actions`, `toolCalls`,
  `observations`, `resources`, `provenanceEdges`, `objectives`, `outputs`) and
  every `reference` array, whichever collection the grader reads. The Phase 1
  sources check only the queried collection (§7), so an oversized sibling
  collection leaves a CAO result `measured` where upstream reports
  `unavailable`. E1 graders must apply the guard to every IR collection they
  can bind. Retrofitting the implemented graders is a separate change.
- **No approximation.** The lineage graders need reachability, and
  `tool-wise-score` needs recursive canonical JSON. Both stay rejected as G3,
  with no bounded-depth substitute.

Upstream orders visits by the position of `firstEventIndex` in the IR
`events`, falling back to `firstEventIndex` and then to the array position,
with a stable sort. The declarative order key is therefore that derived order
followed by the element ordinal, which also satisfies the unique-order rule in
§3.1. Write `C2(x) = x(x − 1) ÷ 2`. Every RQA row is a sum of per-visit or
per-group integer terms followed by one final division, so no recurrence
matrix, self-join or quadratic expansion is needed:

- **LAM.** A visit of a state with `c` visits contributes:
  - `c − 1` points when its previous and next visits share its state.
  - `c − 2` points when only one neighbor does.
  - Zero points otherwise.

  LAM is the sum of those contributions ÷ Σ c(c−1). Previous and next state
  come from L5 windows in both orders.
- **DET.** The recurrent points on diagonal lines of length ≥ 2 equal
  `2 · Σ C2(bigram count) − Σ C2(trigram count)`. Bigrams and trigrams come
  from `previous` at lags 1 and 2, so DET is that value ÷ Σ C2(state count).
- **TT.** Gaps-and-islands (`row-number` minus `row-number` per state) yields
  maximal runs. A run of length `L` of a state with `c` visits contributes:
  - **Lines:** `(c − L) · [L ≥ 2] + 2 · max(0, L − 2)`.
  - **Points:** `(c − L) · L · [L ≥ 2] + 2 · (C2(L) − 1) · [L ≥ 3]`.

  TT is total points ÷ total lines, or 0 when there are no lines.

Upstream's `ratio` helper returns 0 on a zero denominator, and fewer than four
visits (two for RR) is not applicable. These closed forms matched the upstream
loops on 3,000 random sequences with no mismatch. On DuckDB, DET over 1,000,000
visits took 113 ms. Counts stay integral until the last division, so results
are identical across engines (§3.1).

**Executable evidence.** `TestDuckDBLoweringEvidenceIntegration` runs
reference DuckDB lowerings from
[`testdata/lowering/`](../server/internal/sessionarchive/testdata/lowering/)
on every required DuckDB CI run:
- **Recurrence:** `recurrence.sql` computes RR, DET, LAM and TT with only L2
  expressions, L3 stages, L4 joins on the trace key and L5
  `previous`/`row-number` windows.
- **Keywords:** `keywords.sql` is a template filled with the production
  `KeywordPattern` output for the `retries` and `policy-near-miss` keyword
  sets, so the evidence checks the shipped lowering.

[`scripts/generate-session-query-lowering-cases.mjs`](../scripts/generate-session-query-lowering-cases.mjs)
regenerates `cases.json` from the pinned, hash-verified upstream graders. Every
status and the exact bits of every float64 value must match. The fixture
covers:
- Event-order ties and repeated event indexes (last position wins).
- Dropped elements and the 5,000 and 5,001 item cap.
- 40 random sequences.
- About 430 keyword texts with the Kelvin sign, long s and dotted or dotless
  `i` next to word characters.

Seeded mutations (a changed DET, LAM or TT term, first-wins event order, an
unstable tiebreak, an off-by-one cap, or `(?i)\b` matching) each fail it.

The reference lowering is stricter than upstream in one declared way.
Upstream coerces `firstEventIndex` and event `index` with `Number()`, so `null`
and numeric strings still order visits. Strict S1 typing reports such a trace
unavailable instead, and the fixture records both outcomes. This SQL is
evidence for the closed forms, not the production lowerer. The KQL side is
not executed (§3.1).

### 4.3 Other graders

| Grader | Status | Reason |
| --- | --- | --- |
| Operational-value evaluator (`operational_value_grader.cjs`) | `out-of-scope` | Runs a repository-owned shell script over `aw_session.jsonl` |
| Custom graders (`custom_graders.cjs`) | `out-of-scope` | Run arbitrary script code; retired in CAO |

### 4.4 Summary of the 35 baseline graders

| Status | Count | Graders |
| --- | ---: | --- |
| `implemented` | 23 | step count, duration, rebuild factor, context growth; objective coverage, premature termination, grounding accuracy, state revisit; recurrence rate, artifact production (chained); laminarity, trapping time, dependency order, evidence saturation (joined); exploration error, exploitation error, tool-output consumption (E1); determinism (Phase 6); code search recall, code read precision, code edit precision (Phase 7); policy near-miss (G1); event entropy rate (G2, within a declared `log2` tolerance) |
| `implemented-local` | 0 | — |
| `extension-ready` | 0 | — |
| `evidence-gated` | 0 | — (E1 decided) |
| `vocabulary-gated` | 11 | Tool reconciliation (3), retries (attempt history), skill constraints, LZ, lineage (2), reference and config graders (3: `tool-wise-score`, `trajectory-ndtw`, `process-alignment-fitness`) |
| `out-of-scope` | 1 | loops |

Every backend advertises the item sources, chaining and joins through
`AnalyticalCapabilities`:

| Backend | Recomputed graders | Acceptance |
| --- | --- | --- |
| Local DuckDB | All 23 `implemented` graders | `TestGraderReplayEvidence` and the pinned upstream replay |
| Hosted and native ADX (Kusto) | All 23 `implemented` graders | `TestKustoUsageGraderReplay` in the `session-archive-kusto` job ([run 43915804728](https://github.com/githubnext/gh-cao/actions/runs/43915804728) for the first 10; [run 43983841793](https://github.com/githubnext/gh-cao/actions/runs/43983841793) for Phase 5; [run 44007200578](https://github.com/githubnext/gh-cao/actions/runs/44007200578) for E1, on the exact tree merged in #21102; [run 44023800174](https://github.com/githubnext/gh-cao/actions/runs/44023800174), on the exact tree merged in #21122 for Phases 6 and 7; [run 44062125110](https://github.com/githubnext/gh-cao/actions/runs/44062125110) for G1 and G2 together, on head `c4e0467`) |

The baseline Kusto replay executes every baseline definition that has a full DuckDB result
through the real engine over the same synthetic approved events. It is not
live external-table acceptance.

## 5. Invariants for every new definition

- No new arguments, tool output bodies, models, cache counters, or safe-output
  titles or URLs are approved to support a grader. The only exception is the
  user-directed E1 decision, which approves the five whole IR collections
  `observations`, `toolCalls`, `provenanceEdges`, `resources` and `reference`
  and nothing outside them, and the user-directed G1 decision, which approves
  only the retry `message` and objective `description` fields. Excluded or redacted
  evidence keeps the result unavailable whenever it affects a required value.
  Harmless text redaction may preserve record counts, satisfaction nullness and
  array lengths (E1, §11); it is never normalized to make replay pass.
- Computation happens at query time. No reconciliation, state identity, guard
  classification or score is persisted at capture.
- Results are recomputed scalar observations with an explicit availability and
  reason, distinct from recorded `grader.result`. A backend failure is an
  error, not a null grade.
- Each baseline definition is one reviewed file under
  `server/internal/sessionarchive/testdata/graders/`. It is added to the
  `supported` set in `scripts/replay-session-archive-graders.mjs` and replayed
  against the pinned upstream code on DuckDB and, when configured, Kusto.
  [`grader-query-attempts.json`](../server/internal/sessionarchive/testdata/grader-query-attempts.json)
  is updated to remove a resolved blocker or record a new one.
  December observed-mode definitions are kept separately in
  [`observed-graders/`](../server/internal/sessionarchive/testdata/observed-graders/)
  and compared with their own pinned analyzer; they do not extend the historical replay.

## 6. Progress

Phases are listed in execution order, which follows dependencies rather than
the number of graders unlocked: Phase 5's closed forms need Phase 4's L5
windows. Phase IDs are stable because ADRs cite them; there is no Phase 3, it
was folded into Phase 2. Mark an item done only when its definitions replay
with parity.

Hosted acceptance runs in the `session-archive-kusto` job of
`.github/workflows/session-archive.yml`, on every pull request and push to `main`
that touches the archive paths, and in daily CI. The repository's license
acceptance is recorded in the workflow. The job runs
`scripts/test-kusto-emulator.sh` against the real emulator on an x86-64
`ubuntu-latest` runner, including the pinned grader replay. Only local ARM
development hosts lack the emulator. Phases 1b and 2b were accepted in
[run 43915804728](https://github.com/githubnext/gh-cao/actions/runs/43915804728).

- [x] Inventory the 35 upstream built-ins and classify feasibility at the pin, at `main` `a25e38ee`, and at `main` `789cc9c2`.
- [x] Implement the usage family: `execution-step-count`, `execution-duration`, `working-set-rebuild-factor`, `context-growth` (#21020). Hosted parity through `TestKustoUsageGraderReplay`.
- [x] **Phase 1:** S1 (`objectives`, `actions`, `states`), S2 and L1. Unlocks `objective-coverage`, `premature-termination-gap`, `grounding-accuracy` and `state-revisit-probability-rep` on local DuckDB (§7, #21030).
- [x] **Phase 2:** L3. Unlocks `recurrence-rate` and `artifact-production` on local DuckDB (§8, #21059).
- [x] **Phase 1b:** KQL lowering of the Phase 1 item sources, accepted in the `session-archive-kusto` job ([run 43915804728](https://github.com/githubnext/gh-cao/actions/runs/43915804728), §7).
- [x] **Phase 2b:** KQL lowering of L3 chaining, accepted in the same run. Brings hosted ADX to all 10 `implemented` graders (§8).
- [x] **Reconciliation fixture:** a pinned parity fixture for upstream tool-call reconciliation, including ID skips, gateway deduplication and resume mapping through `previousScopes` (§4.1). Resume mapping is linear, but the FIFO pointer's skips are sequential state, so the three tool graders are `vocabulary-gated` (G3). Phase 4 still delivers L2, L5 and L6 for Phase 5.
- [x] **Phase 4:** L2, L5 (with gaps-and-islands over `row-number`) and L6, lowered under the §3.1 constraints on DuckDB and KQL and accepted in the `session-archive-kusto` job. L2, L5 and L6 replay on DuckDB and real Kusto (§9; [run 43917614253](https://github.com/githubnext/gh-cao/actions/runs/43917614253), and after rebasing with an `Error`-present subtest, [run 43920740101](https://github.com/githubnext/gh-cao/actions/runs/43920740101)), so every backend advertises them. The reconciliation fixture made the three tool graders G3, so Phase 4 unlocks no grader and delivers its vocabulary for Phase 5.
- [x] **Phase 5:** L4 and nested S1 (`dependsOn`, IR `events`, state `firstEventIndex`), lowered on DuckDB and KQL and accepted in the `session-archive-kusto` job ([run 43983841793](https://github.com/githubnext/gh-cao/actions/runs/43983841793)). Unlocks `dependency-order-violation-rate`, `evidence-saturation-stopping-lag`, `recurrence-laminarity` and `recurrence-trapping-time`. `recurrence-determinism` is exact but needs G5, so it is reclassified (§10).
- [x] Decide on E1. User-directed: "you can store them all", confirmed as option 1 (whole collections). The five IR collections are generated `@evidence` families under transform `cao-approved-events-v3`, default-off per event policy ([`session-archive.md` §2.2](session-archive.md#22-trajectory-ir-collection-approval-user-directed)). `exploration-error`, `exploitation-error` and `tool-output-consumption-rate` become `extension-ready`; the lineage, `tool-wise-score` and `code-*` graders stay `vocabulary-gated` on G3 or G1 only (§4.2).
- [x] **E1 local implementation:** S1 `archive-observations`, `archive-tool-calls` and nested `archive-observation-consumers`, using Phase 5's L4 and IR `events`. Reviewed definitions and production DuckDB replay cover `exploration-error`, `exploitation-error` and `tool-output-consumption-rate`, with the explicit limitations in §11 (#21102).
- [x] **E1 hosted acceptance:** the seventeen-definition replay matched through real Kusto ([run 44007200578](https://github.com/githubnext/gh-cao/actions/runs/44007200578), on the exact tree merged in #21102).

Remaining phases, ranked by graders unlocked per reviewed change. None needs
new evidence approval unless stated.

- [x] **Phase 6 (G5, profile budgets):** the request budget is 8,192 bytes
  and window partitions allow nine fields. Unlocks `recurrence-determinism`
  and removes the live repository-length limitation of
  `recurrence-trapping-time` and `dependency-order-violation-rate` (§10):
  every definition now fits the 140-character maximum repository shape, which
  the production replay asserts (§12). Accepted on real Kusto in
  [run 44023800174](https://github.com/githubnext/gh-cao/actions/runs/44023800174),
  on the exact tree merged in #21122.
- [x] **Phase 7 (G1-lite, closed path normalization):** `trim` with the exact
  JavaScript whitespace set and closed literal `strip-prefix`, no general
  regex; `archive-reference-patch-files`, `archive-resources` and the
  `archive-actions` fields `ActionType`, `Consequential` and `Target`, all over
  approved E1 or Phase 1 collections. Unlocks `code-search-recall`,
  `code-read-precision` and `code-edit-precision`, with parity fixtures
  covering Unicode whitespace (§12). Accepted on real Kusto in
  [run 44023800174](https://github.com/githubnext/gh-cao/actions/runs/44023800174),
  on the exact tree merged in #21122.
- [x] **User decision (G1, keywords):** user-directed: asked to approve the
  retry message and objective `description` fields, the user answered "Yes"
  ([`session-archive.md` §2.3](session-archive.md#23-retry-message-and-objective-description-approval-user-directed)).
  Nothing else is approved; default-off policy, exclusion and fail-closed
  redaction are unchanged.
- [x] **Phase G1 (closed keywords):** closed `keyword-match` over the fixed
  upstream `retry` and `guard` sets, lowered with explicit ASCII classes on
  DuckDB and KQL, plus the `archive-objectives` `Description` field. Unlocks
  `policy-near-miss`. `retries` is reclassified: its harness attempt-history
  half needs S1 `attemptResults`, a startup-scope capture and a deduplicating
  anti-join (§13). Hosted acceptance: [run 44055296560](https://github.com/githubnext/gh-cao/actions/runs/44055296560) (`TestKustoKeywordLowering` and `TestKustoUsageGraderReplay` passed against real Kusto).
- [x] **User decision (G2):** user-directed, the user accepted a small rounding
  tolerance for `log2` ("Yes to both in separate session"). `log2` and
  two-string `concat` are closed functions on both backends; only
  `event-entropy-rate`'s `value` carries the declared absolute bound 2^-39,
  derived from its computation, and every other grader stays bit-exact. Unlocks
  `event-entropy-rate` (§14). Accepted on real Kusto in [run 44056172185](https://github.com/githubnext/gh-cao/actions/runs/44056172185) before merging G1, and with G1 in [run 44062125110](https://github.com/githubnext/gh-cao/actions/runs/44062125110) on head `c4e0467`.
- Not planned: tool reconciliation (3 graders), lineage (2), `tool-wise-score`,
  `lempel-ziv-trajectory-complexity` and `trajectory-ndtw` need G3;
  `skill-constraint-coverage`, `process-alignment-fitness` and
  `trajectory-ndtw` also need G4. `loops` stays out of scope.

**December additions (§15):**

- [x] Review all 42 additions by evidence source and distinguish whole-run
  scores from observed samples.
- [x] Replay the protected request-accounting **component** on real DuckDB:
  12 synthetic cases, including six whose original events also run through
  the pinned upstream analyzer. The query returns counters, not a grade.
- [x] Implement **observed** `compaction-count`, `compaction-failure-rate`
  and `compaction-latency` on local DuckDB. Replay the values and sample sizes against the same
  original events as upstream, including samples of size zero. Whole-run
  compaction coverage and hosted execution are not implemented.
- [ ] Before computing `token-accounting-coverage`, establish whether the
  approved query profile can identify masked request IDs, qualify producer
  overflow flags, and reconcile protected source coordinates with collector
  warnings and inventory. If that evidence is unavailable, leave the grade
  unavailable; do not divide `completeGroups` by `projectedIdGroups`.
- [ ] Qualify any future full definition against the pinned upstream values
  **and unavailable states** on DuckDB and real Kusto before counting it as
  `implemented`. The current component has no real-Kusto replay evidence.

## 7. Phase 1 implementation notes

S1 is query-time flattening, not a persisted schema change. The trusted DuckDB
lowerer groups each complete active trace, binds the `PayloadJSON` of its
highest-`Sequence` `trajectory.ir` event with `Phase` `agent` (S2), and expands
the `data.objectives`, `data.actions` or `data.states` array into one row per
element plus one anchor row per trace. `PayloadJSON` is never exposed. Item
fields are typed without coercion: `SatisfiedAtEventIndex` must be a safe
non-negative JSON integer, `ValidAtIssueTime` a JSON boolean, and `Id` a string
element or an object's string `id`. State predicates on `Items` and element
fields are qualified by the collection path, so omissions surface as `excluded`
or `redacted`.

Declared divergences, all failing towards `unavailable`:

- An excluded collection, or a redacted `states` collection, reports
  `unavailable` with reason `excluded` or `redacted`. Live upstream sees the
  original data.
- The 5,000-item cap is checked only on the queried collection, not on
  upstream's synthesized event list or the other IR collections. Unlike the
  other divergences, this one can leave a result `measured` where upstream
  reports `unavailable` (§4.2, E1 notes).

Phase 1b lowers the same sources to KQL. Two `let` statements bind the active
archive events and, per trace, the last agent-phase `trajectory.ir` payload.
The source unions one anchor row per trace with the collection elements,
expanded by `mv-expand with_itemindex=Ordinal`, and applies the same typing,
5,000-item cap and omission reasons as DuckDB. Hosted and native backends
advertise the item sources since the `session-archive-kusto` job accepted
this lowering (§6).

## 8. Phase 2 implementation notes

L3 ports DLS-QUERY-017 as a bounded chain, not a general query graph. A
definition lists at most two earlier definitions in `queries`. Each reads
only its immediate predecessor and aggregates by the complete trace binding,
and the outer definition reads the last one. The whole chain is validated as
one plan and lowered to one DuckDB statement, with one common table expression
per stage. No stage result is persisted. `state` predicates and `first` are
rejected over a stage because its rows carry no field-state metadata or
`Sequence`. A real-valued `sum` over a stage must order by exactly the input
groups it collapses. Status advertises the chain length as
`analytical.chaining`.

- `recurrence-rate` counts visits per trace and state `Id` over
  `archive-states`. Filtered measures count string elements and objects with
  a string `id` as visits of the same identifier, as upstream does, and skip
  every other element. A second stage sums c(c−1) with L1 `product` and
  divides by n(n−1). It reports `fewer-than-two-visits`, `oversized` above
  5,000 items, or `excluded` or `redacted` for an omitted collection.
- `artifact-production` counts `safe_output.result` events per trace and
  `DataType`, using filtered measures for applied success, absent status,
  typed absent status, and a defined-status `safe_outputs`-phase outcome from
  `usage/aw_session.jsonl`. A second stage sums the per-type artifacts.

Declared divergences, all failing towards `unavailable`:

- An excluded or redacted `safe_output.result` `Status` makes
  `artifact-production` report `unavailable` instead of an approximated count.
  Live upstream sees the original data and always measures.
Phase 2b lowers the chain to one KQL query: each stage is a materialized
`let` over its predecessor, from the base source to the final stage.
Accepted in the `session-archive-kusto` job (§6), with these residual risks
outside the current graders' replay:

- Kusto strings cannot be null, so NULL and `""` group keys merge. DuckDB
  keeps them apart. No current grader groups on a nullable string.
- Ordered real sums depend on string collation of the order key only when the
  addends are non-integral.
- A NULL `PolicyDigest` in DuckDB reads as `""` in Kusto.
- Resolved in Phase 7 (§12): `parse_json` used to type date- or GUID-looking
  IR strings as `datetime` or `guid`. String values are now marked before
  parsing and unmarked when typed.
- `bag_has_key` is assumed to report JSON-null members as present, matching
  the DuckDB `null` field state.

## 9. Phase 4 implementation notes

L2 adds row-level `compute` before `aggregate`. L5 adds `previous` and
`row-number` windows whose `groupby` includes the complete trace binding and
whose `groupby` plus `order-by` covers the input row key, so every order is
total and both engines agree without tie-breaking. A row-level definition with
no `aggregate` returns one row per input row; as an earlier stage it selects its
key unrenamed, so a later stage can window or aggregate it. L6 extends `state`
predicates to the structured `Error`, `Usage` and `Provenance` families. No
family value is exposed.

Gaps-and-islands needs no extra operator: one row-level stage numbers rows per
trace and per value, the next groups by the difference, and the outer
definition counts islands. The shared corpus case `gaps-and-islands` runs the
three-stage plan.

The DuckDB lowering uses `row_number` and `lag` window functions. The KQL
lowering sorts by partition then order keys, marks a restart where any
partition value changes, and uses `row_number(1, restart)` and `prev`. Empty
strings sort last in both engines. Computed `is-null` and `coalesce` over
strings are rejected because the two engines encode an absent string
differently.

Declared limits, all rejected rather than approximated:

- Every backend advertises `compute`, `windows` and `stateFamilies` only
  because the `session-archive-kusto` job accepted the four row-level corpus
  cases through `TestKustoAnalyticalCorpus` ([run 43917614253](https://github.com/githubnext/gh-cao/actions/runs/43917614253)).
- The corpus has no `Usage` or `Provenance` values, so on Kusto only absent
  and zero-count paths are exercised for them. The `Error`-present path is
  covered on DuckDB by `TestDuckDBStructuredFamilyStates` and on Kusto by the
  `structured-family-error-present` subtest of `TestKustoAnalyticalCorpus`.
- Tool reconciliation stays G3 (§6): the FIFO pointer's skips are sequential
  state that no bounded window composition expresses.

## 10. Phase 5 implementation notes

L4 adds up to four `joins` per definition, and definitions may chain up to
eight earlier definitions as a DAG. The planner always pairs the complete
seven-field binding (the six trace fields plus `PolicyDigest`); `on` adds at
most four further integer or string keys and must not repeat a binding field.
The binding plus `on` must cover the right input's row key, so a join never
multiplies left rows; this unique-right rule replaces `inner-many`. Right rows
whose explicit key is null or `""` never match on either engine, because Kusto
encodes an absent string as `""`. `inner` keeps matched rows; `left` keeps
every left row, with imported values null, or `""` for strings. Imported names
are reserved case-insensitively and accept no `state` predicate.

S1 gains `archive-objective-dependencies` (one row per `dependsOn` value, with
the parent `Ordinal`, a zero-based `Position` and `Value`) and
`archive-ir-events` (`Index`, `EventKind`, `Ref`); `archive-objectives` adds
`Id` and the `DependsOn` length, and `archive-states` adds `FirstEventIndex`.
Each collection keeps upstream's 5,000-item cap (5,001 reads as unavailable),
and a wrong JSON type reads as null or `""` under the declared strict typing.

The DuckDB lowering joins CTEs, comparing binding strings through
`coalesce(…, '')` and other binding fields with `IS NOT DISTINCT FROM`. The
KQL lowering emits an explicit `kind=inner` or `kind=leftouter`, filters the
right keys with `isnotempty`/`isnotnull`, and adds no `hint.strategy` (§3.1).

The four definitions reproduce upstream on the `ir-measured` scenario
(dependency order 0.5, saturation lag 5, laminarity 6/11, trapping time 2)
through `TestGraderReplayEvidence`, the node mirror, and
`TestKustoUsageGraderReplay` ([run 43983841793](https://github.com/githubnext/gh-cao/actions/runs/43983841793)). Declared divergences, all reported
rather than approximated:

- The recurrence graders report `unordered` where upstream would still
  measure: synthesized events, non-positional event indexes, a null, string or
  otherwise invalid `firstEventIndex` (upstream applies `Number()`), or a `""`
  state. Excluded or redacted collections report `unordered` or
  `fewer-than-four-visits`, not upstream's `excluded`.
- `evidence-saturation-stopping-lag` reports `no-events` where upstream
  synthesizes events.
- `recurrence-determinism` is exact on DuckDB, but its trigram window needs
  nine partition fields (limit eight), and the exact plan that joins trigrams
  back is 4,317 bytes, over the 4,096-byte request budget. It was reclassified
  as G5 rather than shortened, and Phase 6 resolved it (§12).

The request budget includes the repository name. Before Phase 6 raised it to
8,192 bytes (§12), measured with an empty repository, the tightest definitions leave this many repository characters
before the HTTP request fails closed as an invalid bounded archive query
(HTTP 400):

| Definition | Wrapped bytes | Repository headroom |
|---|---:|---:|
| `recurrence-trapping-time` | 4,073 | 23 |
| `dependency-order-violation-rate` | 4,064 | 32 |
| `context-growth` (Phase 3) | 4,049 | 47 |
| `evidence-saturation-stopping-lag` | 3,942 | 154 |
| `recurrence-laminarity` | 3,933 | 163 |

## 11. E1 implementation notes

E1 adds three definitions, accepted on DuckDB and real Kusto
([run 44007200578](https://github.com/githubnext/gh-cao/actions/runs/44007200578)),
which brings both backends to seventeen `implemented` graders.

The new sources reuse the existing SQL/KQL typed-element and nested-source
lowerers; no scoring logic, capture-time derivation or evidence approval is
added. All collection access remains v3-only, explicitly policy approved and
bound to the last agent-phase IR and complete trace/projection identity.
Tool IDs are grouped before the join, so duplicate IDs do not multiply
observations; consumer rows are grouped by parent observation before joining.

The definitions match these pinned distinctions:

- Only record objectives, observations and fallback states contribute.
  Satisfaction is absence/null versus any other supplied value, not numeric
  validity. The query compares present counts with record-plus-null counts;
  it does not use `state: absent`, which collection redaction masks.
  Empty IR `events` and absent `events` both permit record-state
  fallback: synthesized event kinds are not IR `state_change` events.
- Empty-string state refs are real distinct states; archive `distinct-count`
  omits empty strings, so a separate valid-empty count contributes one.
- Exploitation considers **any non-empty array** used, including `[""]`,
  `[null]` or non-string members. Tool consumption instead requires at least
  one **non-empty string** consumer, without requiring an actual action ID.
- Every definition checks `LargestCollection` against the upstream 5,000-item
  guard, including unrelated approved collections and reference arrays.
  Excluded guard inputs make the score unavailable, never zero.
- Objective descriptions/IDs, state text and observation text can be redacted
  harmlessly for exploration/exploitation: record counts, satisfaction
  nullness and consumer array lengths are unchanged. Regressions cover those
  redactions. Redacted IR events fail closed; tool consumption additionally
  fails closed on redacted observations or tool calls, since changed IDs could
  create or destroy a join.

Declared profile limitations, not approximations:

- Non-string `state_change.ref` needs exact JavaScript `JSON.stringify`,
  including undefined, object key ordering and number formatting. The typed
  string vocabulary cannot express that equivalence; exploration/exploitation
  report unavailable when unmet objectives would require those refs.
- Absent/null IR `toolCalls` invokes upstream's reconciled tool fallback
  (G3). Tool consumption reports unavailable when observations need it, rather
  than treating missing calls as an empty collection.

Exploration/exploitation use `reason: measured|unavailable` to stay within the
unchanged request budget; the unavailable cases above remain explicit here.
Wrapped requests with the maximum supported GitHub repository shape
(39-character owner plus slash plus 100-character name) measure 3,958 bytes
for exploration, 4,014 for exploitation, and 3,434 for tool consumption.
The production replay asserts this worst-case budget, source capabilities,
query planning and per-trace availability. No profile ceiling is raised.

Tool reconciliation stays G3 (§6): the FIFO pointer's skips are sequential
state. `recurrence-determinism` needed G5, which Phase 6 resolved (§12).
Full non-string ref support also needs a reviewed vocabulary delta; it must
not be approximated through backend JSON serialization.

## 12. Phase 6 and 7 implementation notes

Phases 6 and 7 add four definitions, accepted on DuckDB and real Kusto
([run 44023800174](https://github.com/githubnext/gh-cao/actions/runs/44023800174),
on the exact tree merged in #21122), which brought both backends to twenty-one
`implemented` graders (twenty-three after G1 and G2, §13 and §14). No evidence is newly approved: every new source reads an
already-approved Phase 1 or E1 collection of the last agent-phase IR.

### Phase 6: profile budgets

The reviewed profile change raises two ceilings and nothing else:

| Limit | Before | After |
| --- | ---: | ---: |
| Wrapped `session-query` request, including the repository | 4,096 bytes | 8,192 bytes |
| Window `groupby` fields (six trace fields plus row fields) | 8 | 9 |

`order-by` stays at most eight fields, responses stay at 8 MiB and 10,000
rows, and every other limit is unchanged. The production replay
(`TestGraderReplayEvidence`) asserts that every reviewed definition fits
the 8,192-byte budget when wrapped with the maximum GitHub repository shape
(39-character owner, slash, 100-character name). Measured worst-case bytes:

| Definition | Bytes | Definition | Bytes |
| --- | ---: | --- | ---: |
| execution-step-count | 1,793 | exploitation-error | 4,016 |
| grounding-accuracy | 1,857 | recurrence-determinism | 4,023 |
| objective-coverage | 2,116 | recurrence-laminarity | 4,073 |
| premature-termination-gap | 2,132 | evidence-saturation-stopping-lag | 4,082 |
| state-revisit-probability-rep | 2,529 | context-growth | 4,189 |
| recurrence-rate | 2,864 | dependency-order-violation-rate | 4,204 |
| artifact-production | 3,149 | recurrence-trapping-time | 4,213 |
| execution-duration | 3,332 | code-search-recall | 4,215 |
| working-set-rebuild-factor | 3,428 | code-read-precision | 5,119 |
| tool-output-consumption-rate | 3,434 | code-edit-precision | 5,378 |
| exploration-error | 3,960 | | |

Under the old budget five definitions (context growth, dependency order,
trapping time, laminarity and saturation lag) failed closed for long
repository names (§10); all now fit with at least 2.8 KB of headroom.

`recurrence-determinism` evaluates the §4.2 closed form. A compact plan
(4,023 bytes, smaller than the 4,317-byte join-back plan of §10) numbers each
state visit, adjacent pair and trigram by occurrence (`row-number` windows) and
sums the counts. The trigram window partitions by the six trace fields plus the
two previous states and the current state, so the nine-field limit, not the
request budget, was its binding blocker. Empty-string states are
partitioned out of the visit sequence as in the §4.2 closed form, and the
event-index guard and 5,000-item guard match the other recurrence metrics. The pinned `ir-recurrence-lines` replay yields 5/12.

### Phase 7: closed path normalization

Upstream `normalizeFilePath` is
`value.trim().replace(/^\.\//, "").replace(/^\/+/, "")`. CAO reproduces it as
`strip-prefix(strip-prefix(trim(x), "./", false), "/", true)` with two closed
Dashboard Language functions:

- `trim` removes exactly the JavaScript `String.prototype.trim` set
  (WhiteSpace plus LineTerminator, including U+FEFF, U+00A0, U+1680,
  U+2000–U+200A, U+2028, U+2029, U+202F, U+205F and U+3000) from both ends.
  U+180E and U+0085 are not trimmed, as in JavaScript.
- `strip-prefix(text, prefix, repeated)` takes a typed literal prefix of 1 to
  16 code points and a literal boolean. Both lowerers emit an anchored,
  code-point-escaped RE2 pattern (`\A(?:…)`, with `+` when repeated) to DuckDB
  `regexp_replace` and KQL `replace_regex`. No caller-supplied or general
  regex is accepted.

New typed sources over approved collections:

- `archive-reference-patch-files` flattens `reference.patch.files`; `Path` is
  a string element or an object's string `path`, otherwise null.
- `archive-resources` exposes `ResourceKind` and `Uri` from `kind` and `uri`.
- `archive-actions` adds `ActionType`, `Consequential` and `Target` from
  `type`, `consequential` and `target`.

The definitions match upstream's ordered unavailable cases: no or empty
reference files are not applicable; a reference element whose normalized path
is empty makes the grader unavailable; non-record resources or actions are
malformed; read precision skips consequential and non-read/inspect actions but
requires a type and boolean flag on every action; edit precision requires every
`edit` action to be consequential with a non-empty normalized target; and empty
read or edit sets are unavailable. Sets deduplicate normalized paths. The
scenario `code-measured` covers U+FEFF, U+3000 and repeated slashes, yielding
0.8, 1/3 and 2/3; a U+3000-only reference path is unavailable.

KQL `parse_json` turns date-, GUID- and timespan-like strings into typed
values (§3.1). Kusto's `extract_json` needs a constant path, so per-element
recovery is not possible. Before `parse_json`, the trace `let` instead
prefixes every JSON string value with `#` in two `replace_regex` passes: mark
every string token, then unmark tokens followed by `:` (member names, which
path walks and `bag_has_key` need intact). Unescaped `"` in valid JSON only
delimits strings, so the passes are exact. No marked value is convertible, and
item string typing drops the first character. The same marking applies to
every item source, so this also removes the residual risk in §8. The
`code-measured` scenario includes date-like targets and a GUID-like path to
exercise it.

Declared divergences, all fail-closed:

- Redacted reference paths, resource URIs or action targets report
  `redacted`, because redaction can create or destroy matches.
- Reference arrays over the 5,000-item guard report `oversized`, as for the
  other collection graders.
- Upstream emits no reason codes; CAO's reason ladder (`incomplete-evidence`,
  `oversized`, `no-reference-files`, `missing-reference-path`, `redacted`,
  `malformed-*`, `missing-type`, `missing-consequential`,
  `non-consequential-edit`, `missing-target`, `no-reads`/`no-edits`,
  `measured`) is a query qualification.

## 13. G1 implementation notes

G1 adds one definition, `policy-near-miss`, which brings both backends to
twenty-two `implemented` graders. Hosted acceptance: [run 44055296560](https://github.com/githubnext/gh-cao/actions/runs/44055296560) (`TestKustoKeywordLowering` and `TestKustoUsageGraderReplay` passed against real Kusto).

### User-directed approval

The coordinator asked whether to approve the retry message and objective
`description` fields as archive evidence; the user answered "Yes". This is a
user-directed decision recorded in
[`session-archive.md` §2.3](session-archive.md#23-retry-message-and-objective-description-approval-user-directed).
It approves exactly the MCP `data.message` field (already the typed `Message`
column) and the objective `description` element field of the approved
`objectives` subtree, now the typed `Description` column of
`archive-objectives`. Both stay default-off per event policy. Exclusion and
redaction are recorded as before, and redaction that affects a required value
fails closed.

### Closed keyword matching

`keyword-match(text, set)` is a row-level compute function. `text` must be a
string expression and `set` a string literal naming a closed set copied from
the pinned upstream patterns:

| Set | Upstream pattern | Words |
| --- | --- | --- |
| `retry` | `/\bretry(?:ing)?\b/i` (`grader_session.cjs`) | `retry`, `retrying` |
| `guard` | `/\b(check\|verify\|verification\|policy\|approval\|approve\|guard\|confirm\|authorize\|authorization)\b/i` (`trajectory_graders.cjs`) | the ten alternatives |

`KeywordPattern` emits
`(^|[^A-Za-z0-9_])(<w1>|<w2>|…)([^A-Za-z0-9_]|$)`, where every letter becomes a
two-letter ASCII class such as `[rR]`. DuckDB lowers it as
`coalesce(regexp_matches(text, '<pattern>'), false)` and KQL as
`(text matches regex @'<pattern>')`. The pattern has no `\b`, `\w`, `(?i)` or
quote characters, so both dialects read it identically (§3.1). Unknown sets,
field or non-string sets, non-string texts and missing arguments are rejected
by the planner, and no caller-supplied pattern exists.

Evidence:

- `TestDuckDBLoweringEvidenceIntegration` fills `keywords.sql` with the
  production patterns and checks 426 texts, including the Kelvin sign,
  long s and dotted or dotless `i`, against pinned upstream results.
- `TestKustoKeywordLowering` runs the same 426 texts through the production KQL
  lowering on the real Kusto emulator in the `session-archive-kusto` job.

### `policy-near-miss`

The 3,840-byte definition fits the 8,192-byte request budget at the maximum
repository shape. It reads
`archive-objectives` and `archive-ir-events` from the last agent-phase IR,
plus `archive-events` for upstream's synthesized fallback: when the IR has no
`events` key, upstream synthesizes `{kind: type}` from agent-phase,
agent-component events. Unapproved event types are still archived with
`Type`, `Component` and `Phase`, so that safe-output check is exact.

The value is unmet guards ÷ guards. A guard is an objective whose string
`Description` matches the `guard` set. A guard is met when its
`satisfiedAtEventIndex` is present and not null; an invalid index counts as
met, as in upstream. The reason ladder is:

1. `incomplete-evidence` or `oversized` (any IR collection over 5,000 items).
2. `no-objectives`.
3. `redacted` when the objectives or IR events collection is redacted.
4. `no-safe-output`.
5. `no-guard-objectives`.
6. `measured`.

Replay adds seven scenarios: measured (0.4, with mixed-case guards and
`re-check`), no safe output, null IR events with a synthesized `safe_output`
type, no guard words (`guard_rail`, `unverified`, `approvals`), synthesized
fallback (0.5), a synthesized type from another component, and 5,001
objectives.

Declared divergence, fail-closed: redacted objectives or IR events report
`redacted`, because a redaction placeholder could create or remove a keyword
match or a `safe_output` kind.

### Item-source memory fix

The 5,001-objective scenario exceeded DuckDB's 256 MiB limit for every item
source, not only `policy-near-miss`. The item-source SQL carried the whole
`Collection` JSON on every unnested element row, which is quadratic in
collection size. It now drops `Collection` after computing its type, length
and `json_extract(Collection, '$[*]')`, then unnests the element list together
with `range(Items)`. Results are unchanged; the existing item-source replays
cover the change.

### `retries` reclassified

The message half is now expressible:
`keyword-match(Message, 'retry')` together with `DataEvent = 'retry'` and the
`RetryHint` state. Upstream `retryCount` also adds `harnessRetries`, the
agent-phase entries above attempt 1 in `attemptHistory`. That history unions
`harness.attempt` events with the elements of `harness.retry`
`attemptResults` and `startupAttemptResults`. Lowering it would need:

- An S1 `archive-attempt-results` source.
- Startup-scope extraction with the capture `^(startup:[1-9][0-9]*):harness:`,
  which is beyond closed keyword matching.
- Last-wins deduplication keyed by the JSON-typed `attemptId ?? attempt` and
  `startedAt`.
- An anti-join against the canonical `harness.attempt` keys.

`String(message)` also coerces non-string messages, which the typed string
column cannot reproduce. `grader-query-attempts.json` records the rejected
attempt.

## 14. G2 implementation notes

**Decision (user-directed).** Offered the choice between accepting a small
rounding tolerance for `log2` and keeping `event-entropy-rate` rejected, the
user answered "Yes to both in separate session", accepting the tolerance. The
tolerance is scoped, not a global relaxation: it applies only to the `value`
field of `event-entropy-rate`. Its `status`, `availability` and `reason`, and
every field of the other twenty-two definitions, stay bit-exact in both the
pinned upstream replay and the real-Kusto replay. `ln` and `exp` stay rejected.

**Vocabulary.** Two closed functions, typed by the planner and lowered on both
backends:

- `log2(number)` returns a number, or typed null for null or non-positive
  input. DuckDB lowers it to `CASE WHEN x > 0 THEN log2(x) END` and KQL to
  `iff(toreal(x) > 0.0, log2(toreal(x)), real(null))`, so a non-positive value
  never reaches either math library.
- `concat(string, string)` takes exactly two strings (DuckDB `concat`, KQL
  `strcat`). It builds upstream's `tool_call:<ref>` symbol.

**Definition.** Seven staged queries reproduce `eventEntropyRate` in
`trajectory_graders.cjs` at the pin:

1. `s1` keeps IR events whose `kind` is a non-empty string and orders them by
   `Index`, falling back to the element ordinal, with the ordinal as a stable
   tie-break. It derives the symbol and uses `previous` and `row-number`.
2. `s2` numbers each predecessor's and each bigram's first occurrence.
3. `nm` counts kept events `n`.
4. `pv` counts transitions `tot` per predecessor and records the predecessor's
   first transition position.
5. `bg` counts each bigram `c` and records its first position.
6. `tm` computes each term `(c ÷ (n − 1)) × log2(tot ÷ c)`.
7. `hs` sums the terms in an ordered real `sum` keyed by (predecessor first
   position, bigram first position), which is upstream's `Map`
   first-insertion iteration order.

The final query divides by `log2` of the distinct-symbol count and clamps the
result to [0, 1]. Fewer than two kept events is unavailable, and one symbol
measures 0, as upstream.

**Tolerance bound.** Every quotient, product and sum is a correctly rounded
IEEE-754 operation, performed in the same order on DuckDB, ADX and V8, so
`log2` is the only source of divergence. Let `u = 2^-53`, let `δ` be the
largest ulp difference between two engines' `log2`, and let `K ≤ n − 1 ≤ 4,999`
be the number of distinct bigrams (the 5,000-item guard bounds `n`). Then:

- Each term differs by at most `2u(δ + 1)` relative to its value.
- A different term perturbs every later partial sum, and partial sums are at
  most `H`, so the summed entropy differs by at most `2u·K·H` plus the term
  error.
- Dividing by `log2 A` (which may itself differ by `δ` ulps) and using
  `H ÷ log2 A ≤ 1` gives `|Δvalue| ≤ 2u(K + 2δ + 3)`.
- Clamping is 1-Lipschitz.

For `K = 4,999` and `δ ≤ 100` this is about `1.13 × 10^-12`. The declared
tolerance is 2^-39 (about `1.82 × 10^-12`). It holds even if an engine's `log2`
were off by hundreds of ulps, so it does not depend on ADX's untested math
library.

**Measurements.**

- **Stress test.** The upstream formula was evaluated with `log2` perturbed by
  ±2 ulp (same-sign and random) and ±100 ulp (random). It covered 1,176
  trajectories of up to 5,000 events over alphabets of up to 5,000 symbols.
  The largest `|Δvalue|` was `2.55 × 10^-14`, 1.4% of the tolerance.
- **DuckDB versus pinned upstream (V8).** Twelve measured comparisons from
  `scripts/replay-session-archive-graders.mjs` differed in 0 bits.
- **Real Kusto versus DuckDB.** `TestKustoUsageGraderReplay` compares the same
  definitions and events through the real engine and logs `compared`,
  `differing`, `max|diff|` and the ulp distance. The Node replay asserts that
  the Kusto maximum plus the DuckDB maximum is within the tolerance. Result:
  12 measured values compared, 0 differing, maximum `|Δvalue|` 0 (0 ulp), so ADX's `log2` agreed with DuckDB and V8 on every measured term ([run 44056172185](https://github.com/githubnext/gh-cao/actions/runs/44056172185) on head `8655891`; after merging G1, 14 compared and 0 differing in [run 44062125110](https://github.com/githubnext/gh-cao/actions/runs/44062125110) on head `c4e0467`).

**Scenarios.** `TestGraderReplayEvidence` adds `entropy-measured`, a skewed
400-event walk over seven symbols, single-symbol, one-event, null-index,
numeric-string-index and non-array-events scenarios.

**Declared divergences.** All are fail-closed and reported through the reason
ladder (`excluded`, `incomplete-evidence`, `oversized`, `no-events`,
`redacted`, `unordered`, `fewer-than-two-events`, `single-symbol`,
`measured`):

- Upstream synthesizes events from agent events when the IR has no `events`
  array. CAO reports `no-events` as unavailable, the same S2 precedent as the
  other IR-event graders. This is an availability gap: upstream reports a
  value for such traces.
- Upstream coerces a null `index` to 0 and a numeric string to a number. CAO
  reports `unordered` for a kept event whose index is null or not a safe
  integer. An absent index falls back to the element ordinal, as upstream.
- Excluded, redacted or incompletely guarded events are unavailable.

**Local quirk.** On macOS, DuckDB intermittently fails
`COPY ... TO '/dev/stdout'` with "File exists". This flakes random replay
subtests. It predates G2 and is host-specific; Linux CI is unaffected.

## 15. December upstream graders

At the [December request-accounting oracle pin](https://github.com/github/gh-aw/blob/b96bac1558ac1d844089e5ee613264756e8f06e8/actions/setup/js/trace_graders.cjs#L78-L162),
the 10 defaults and 25 earlier trajectory IDs remain registered. The additions
are 15 recorded-evidence diagnostics and 27 context-research graders. All are
deterministic given their inputs; none requires a model judge. Looking up
`grader.result` would answer what upstream reported, not recompute a grade.

The following groups list all 42 **new IDs** once. “Missing” means not
available as a qualified analytical field or item source in `session-query`
0.2.0, even if an operator-approved raw subtree contains it. A grader name is
not permission to collect a field. The gate applies to the complete upstream
measurement, not just its final count, maximum or division.

| Family / new IDs | Feasibility with the current archive |
| --- | --- |
| Protected requests (5): `token-accounting-coverage`, `peak-context-input-tokens`, `subagent-token-ratio`, `model-routing-call-count`, `model-routing-input-token-ratio` | `token-accounting-coverage` is `component-only` on DuckDB; the other four have no definition. Full coverage needs source integrity, usable IDs and per-counter overflow checks. The peak and token shares need cache inclusion semantics; routing and caller shares need explicit `purpose` and `callerSource`, never a model-name guess. |
| Native invocations (4): `tool-result-coverage`, `subagent-trace-coverage`, `subagent-fanout`, `recursion-depth` | Need scoped native start/terminal identities and duplicate/conflict qualification. A successful completion is not proof that a result was recorded; a failed terminal can be evidence. Child coverage needs invocation/target/dispatch alias resolution; topology needs explicit comparable spawn depth or parent evidence. Neither name matching nor the envelope's parent *event* ID supplies that. |
| Harness retries (3): `retry-duration-overhead`, `retry-recovery-rate`, `repeated-failure-signature-count` | Attempt ordinals and compatibility arrays alone do not establish closed, nonconflicting chains. Need manifest reconciliation, terminal wrapper evidence, outcomes and clocks; signatures also need exit status and distinct failure classes. Do not count wrappers as retries or interrupted chains as failed recoveries. |
| Revision receipts (2): `repo-memory-saved-version-coverage`, `unconfirmed-publication-head-rate` | Need an identified saved memory plus branch/commit, or an executed mutation receipt with an explicit revision verdict. Staging, a missing legacy verdict, and two pushes to one PR are different cases. Existing safe-output artifact counts cannot substitute. |
| Network enforcement (1): `network-denial-count` | Need the protected audit stream, original coordinate, explicit Squid decision, consistent inventory and duplicate/conflict checks. HTTP 403 is not `TCP_DENIED`. An allowed access establishes zero denials; an empty stream does not. |
| Inference and segments (8): `peak-context-tokens`, `mean-context-tokens`, `p95-context-tokens`, `total-conversation-tokens`, `context-depth-work`, `output-weighted-context-depth`, `context-window-utilization`, `context-growth-rate` | Need identified `context.inference` calls, cache-inclusive accounting, scope and coverage. Capacity and segment metrics additionally need effective capacity or ordered segment boundaries. Exact p95 uses nearest rank; weighted work uses wide integer intermediates. Do not apply a generic percentile or ordinary float summation without equivalence evidence. |
| Compaction (9): `compaction-count`, `compaction-failure-rate`, `compaction-latency`, `compaction-overhead-ratio`, `compaction-retention-ratio`, `compaction-tokens-reclaimed`, `actions-per-compaction`, `compaction-summary-tokens`, `post-compaction-repetition-rate` | The first three are `implemented-local` in observed mode only. The other six need measured sizes, summary tokens, inference-purpose or action-window evidence, depending on the grader. Repetition additionally compares action arguments outside the approved raw tool evidence. |
| History (10): `history-retrieval-count`, `history-retrieval-hit-rate`, `history-retrieval-failure-rate`, `history-retrieval-tokens`, `history-retrieval-overhead`, `history-retrieval-redundancy-rate`, `history-retrieval-latency`, `history-retrieval-truncation-rate`, `post-compaction-recall-rate`, `history-retrieval-depth` | Need identified `history.retrieval` attempts, their mechanism and status. Depending on the grader, also need match counts, returned-token attribution, duration, explicit truncation, identity/sequence of retrieved evidence or bounded action windows. Ordinary file reads and searches are not receipts. |

The [upstream context contract](https://github.com/github/gh-aw/blob/b96bac1558ac1d844089e5ee613264756e8f06e8/docs/src/content/docs/experimental/context-research-graders.md)
allows **19 of 27** context graders to run in *observed* mode. This is a
second interpretation of those same IDs, not 19 additional graders. Whole-run
results need affirmative coverage for the relevant family. Observed results
still require identifiable, nonconflicting receipts and their source guards;
they carry a sample size, lower-bound or sample-statistic interpretation, and
no threshold verdict. One failed compaction supports an observed success count
of zero from one attempt. No usable attempt supports no such count.
`peak-context-input-tokens` measures protected request input; the current
`peak-context-tokens` measures the maximum input **plus output** across
inference receipts. Do not combine them in a time series.

### Observed compaction graders

`compaction-count` and `compaction-failure-rate` need neither a compaction
start nor a subsequent inference. In **observed mode** the denominator is the
number of identifiable, nonconflicting `session.compaction_end` attempts with
status `success` or `failed` in the agent phase and component. Identity is the
triple `(agentId, conversationId, compactionId)`, not a source path or row
number. Upstream compares the entire terminal `data` before filtering on
status: identical copies count once; a conflicting copy disqualifies the key,
even if the two copies have the same status.

| Recorded evidence | Sample size | `compaction-count` (lower bound) | `compaction-failure-rate` (sample statistic) |
| --- | ---: | ---: | ---: |
| One failed terminal | 1 | 0 | 1 |
| Two successes in distinct scopes, one failure, one identical mirror of a success | 3 | 2 | 1/3 |
| No eligible terminal, or an upstream source-integrity failure | 0 | unavailable | unavailable |

`compaction-latency` is the sum in milliseconds for the subset of those
attempts with a measured finite nonnegative duration. It includes failures
and zeroes, deduplicates copies before summing, and adds fractional
durations in the original order of first observation, not identity order.
A sum above `Number.MAX_SAFE_INTEGER` has a null value but keeps the
nonzero sample size. This metric is a lower bound, **not** a mean latency.

**When the archive withholds a result.** Unlike the upstream analyzer, the
queries cannot inspect unapproved data. They withhold the trace for any
collection warning, a canonical coverage report paired with a collector
inventory, missing or null provenance, or a trace redaction. Terminal data
containing a Unicode replacement character, an excluded status, or a duplicate
whose numeric representation cannot certify JavaScript equality also causes
a hold. Unattributed field loss prevents grading unkeyed or duplicate ends;
a unique identified end does not need unrelated fields to be approved. An
excluded duration prevents grading latency without invalidating an otherwise
classified attempt for count or rate. None of these conditions grants access
to the missing evidence.

These are observations, not whole-run grades or threshold verdicts. The
[shared reference cases](../server/internal/sessionarchive/testdata/observed-compaction-oracle.json)
exercise all three values and their denominators against the [pinned upstream memory
analyzer](https://github.com/github/gh-aw/blob/b96bac1558ac1d844089e5ee613264756e8f06e8/actions/setup/js/context_memory_evidence_graders.cjs#L61-L162).
Run `node scripts/verify-session-evidence-graders.mjs` for the upstream side and
`CAO_SESSION_ARCHIVE_REQUIRE_DUCKDB=1 go -C server test ./internal/sessionarchive -run 'Compaction' -count=1`
to run the [query definitions](../server/internal/sessionarchive/testdata/observed-graders/)
through the local archive. The eleven shared cases include a collection warning
that invalidates an otherwise usable terminal and an overflow that retains the
number of measured durations. The archive replay also checks nine projection
and privacy cases and an empty archive. Hosted and native ADX do not advertise
these queries' `archive-compaction-receipts` source.

### First slice: protected request accounting

The [upstream analyzer](https://github.com/github/gh-aw/blob/b96bac1558ac1d844089e5ee613264756e8f06e8/actions/setup/js/request_evidence_graders.cjs)
counts **distinct stable request IDs**, not events. It accepts only the
firewall component in the agent phase at the two exact protected
`token-usage.jsonl` paths. Mirrored observations count once. For
`token-accounting-coverage`, both base input and output must be usable;
zero is valid. This metric does **not** require cache-inclusive logical input.
A disagreement in those counts between copies invalidates the grade, not
just the duplicate. No identifiable requests does not mean 0% coverage.

There are three distinct evidence boundaries:

1. The archive can group explicitly approved string request IDs and compare
   promoted input/output fields, scoped to one trace and projection. These
   are useful component counts, **not a `value` or a pass/fail verdict**.
2. The upstream `contextTokens` function also checks per-counter
   `usage.overflowedTokens`; literal `***` anywhere in an ID invalidates the
   population. Neither a numeric field's `valid` state nor the absence of an
   archive redaction proves either condition.
3. Upstream checks all rows at the protected source *before* filtering by
   event type. A malformed row, collection warning, or inconsistent
   `session.collection.data.sources` inventory can invalidate the entire
   denominator. Archive admission and omission metadata do not certify
   collector source counts.

The [reference cases](../server/internal/sessionarchive/testdata/request-accounting-oracle.json)
include two traces that expose the danger of treating typed validity as
coverage: identical promoted zero input/output counts score **1** normally
and **0** when the producer marks input overflowed. A truncated inventory
makes the score **null** despite a complete-looking row. Run
`node scripts/verify-session-evidence-graders.mjs` to check the cases against
the actual upstream analyzer and its [pinned dependencies](../server/internal/sessionarchive/testdata/december-grader-source-pins.json).
This does not move the previously accepted replay pin or establish ADX parity.

To use the [protected request accounting definition](../server/internal/sessionarchive/testdata/grader-components/protected-request-accounting-evidence.json),
pass its JSON object as `query` to `cao_session_query` for one authorized
repository with `language-version: "0.2.0"`, or use the
[session-query HTTP envelope](../server/SESSION-ARCHIVE.md#queries-and-operations).
Serialize the request compactly to fit the 8,192-byte limit. Each result row
belongs to a single trace, attempt and projection. `completeGroups` counts
projected ID groups with consistent, valid input and output; the other groups
are incomplete, conflicting or withheld. Excluded/redacted IDs and other
ungroupable rows are counted separately. No IDs, token values or scalar grade
are returned. Here `availability: observed` describes **these diagnostics**;
it is not the upstream context graders' observed mode.

Run `CAO_SESSION_ARCHIVE_REQUIRE_DUCKDB=1 go -C server test ./internal/sessionarchive -run '^TestDuckDBProtectedRequestAccountingIntegration$' -count=1`
to exercise the definition on the same reference traces and additional
source-scope and privacy cases through the real projection and query engine.
