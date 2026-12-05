# ADR 22238: Seeded Synthetic UAS Sessions

## Status

Draft

## Context

- Before this pull request, the simulator's historical runs were uniform. `History.Run` always returned `Conclusion: "success"`, and `historyUsageFiles` emitted one fixed ten-event session with a single usage report of 100 input and 25 output tokens and 0.25 AIC. Every run in the fleet therefore looked the same to native UAS collection.
- The same generator backs the fake REST API (runs, artifacts, logs) and the in-process `traceService` used by native collection. `ARCHITECTURE.md` (around lines 1251–1265) describes both paths as sharing one UAS generator.
- Pull request #22238 (`copilot/stochastic-uas-history`, head `9cfc1610`, open, non-draft) says the simulator "previously emitted the same one-turn session for every run". It now generates variable-length sessions with correlated request latency, token usage and paired tool events. The scenario seed and run ID reproduce a trace through either the REST API or the in-process collector, without replaying real trace content.
- Diff evidence: 11 files, +329/−58 (PR metadata). New `server/internal/simulator/history_session.go` (119 lines) and `history_session_test.go` (129 lines). `History.Run` is replaced by `Scenario.HistoricalRun`, which applies scenario defaults and takes the seed. All call sites in the simulator and server tests move to it.
- PR-reported benchmark: median generation time fell from 32.1 to 11.4 µs per session, and allocations from 261 to 81. The benchmark covers session and sidecar generation, not ZIP compression or ingestion. Not verified by this review.
- The PR body states that `golangci-lint` and `gh aw` were unavailable locally, so full server lint and workflow compilation were not verified.

## Decision

1. **One generator per historical run.** `Scenario.HistoricalRun(repository, offset)` is the only source of a run's identity, timestamps and conclusion. The outcome draw uses its own PCG stream keyed by the scenario seed and the unique run ID.
2. **Nullable outcome as a data-shape.** `HistoricalRun.Conclusion` is `*string`. Its values are `success` (50%), `failure` (10%), `skipped` (20%, with usage) and `nil` for unobserved (20%, with neither conclusion nor usage). The REST API serialises unobserved runs as `"conclusion": null`.
3. **Replay keyed by seed and run ID.** `historySession(run, seed)` draws from `PCG(seed, runID)`. Placeholder prose uses a separate `PCG(runID, ^seed)` stream, so text does not depend on timing or tool choices. Pagination, concurrent downloads and adapter choice do not change the bytes.
4. **Session shape.** Most sessions have 2–5 model requests, and a 1-in-16 draw produces 16–32. Each request advances the event clock. A request may lead to a paired tool execution, an HTTP observation and a completion event. The session result carries turns, duration and cost.
5. **Unobserved runs emit identification only.** They emit `session.format` and `workflow.info`, with no `session.start`, usage or `execution.result`.
6. **Failed runs and step logs.** The step-logs endpoint returns the synthetic not-found error for every run. `TestSimulatorUASNativeCollection` expects the `workflow-step-logs-unavailable` gap on failed runs and one log request per failed run.
7. **Closed-vocabulary prose.** Text is generated from a fixed word list, not from recorded prompts or responses.
8. **Weights are scenario assumptions.** The outcome mix and request bounds are not production measurements. `ARCHITECTURE.md` states this explicitly.

## Alternatives Considered

- **Keep the fixed one-turn fixture (status quo).** Not chosen by the PR. The diff removes it. Its single success outcome and constant usage cannot exercise the nil-usage and failure paths that the updated collection tests now assert.
- A second alternative is supported only by implication. The code comment "A local PRNG makes pagination, concurrent downloads and adapter choice irrelevant to replay" suggests that a shared, order-dependent stream was rejected, but the PR does not discuss it. Not inferable from current pull request evidence.
- The encoding of unobserved outcomes (nullable pointer versus a sentinel string) is not compared in the PR. Not inferable from current pull request evidence.

## Consequences

**Positive:**

- The REST API and in-process collector can be compared for the same run, because the bytes depend only on seed and run ID. `TestSimulatorUASNativeCollection` relies on this.
- Mixed outcomes and missing usage exercise nil handling in canonical projection (`aicTotal`, `inputTokens`), which the previous fixture could not reach.
- Outcome choice does not change turn structure for observed runs. The turn draw happens before the conclusion branch, and the conclusion draw uses a separate stream.
- Generation is faster and allocates less, according to the PR-reported benchmark.

**Negative and operational:**

- `ARCHITECTURE.md` describes the outcome weights as scenario weights from "ten equally weighted workflow observations" and the request bounds as modelled on "AW usage artifacts". The observations and artifacts are not part of the PR, so their provenance cannot be verified from this evidence. The PR and `ARCHITECTURE.md` both state that these are not measured production rates.
- This is a breaking change within the simulator package. `History.Run` is removed, and `HistoricalRun.Conclusion` changes from `string` to `*string`. Any consumer of the fake REST fixture now sees `null` for unobserved runs.
- No golden fixture pins the generated bytes. Replay equality is tested within a single process. Changing the seed mapping or PRNG construction would change every replayed session without a failing golden test.
- Full server lint and workflow compilation were not run locally, according to the PR body. This review did not run tests or benchmarks.
