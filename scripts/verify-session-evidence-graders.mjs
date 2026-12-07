// Verify the synthetic reference values with the upstream implementation, not
// with a local copy of its scoring rules. This is separate from the legacy pin.
import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { stagePinnedSources } from "./replay-session-archive-graders.mjs";

const testdata = new URL("../server/internal/sessionarchive/testdata/", import.meta.url);
const read = (file) => JSON.parse(readFileSync(new URL(file, testdata), "utf8"));
const pins = read("december-grader-source-pins.json");
const requests = read("request-accounting-oracle.json");
const compactions = read("observed-compaction-oracle.json");
assert.equal(requests.upstreamRevision, pins.upstreamRevision);
assert.equal(compactions.upstreamRevision, pins.upstreamRevision);
const directory = mkdtempSync(join(tmpdir(), "cao-evidence-graders-"));
try {
  stagePinnedSources(pins, directory);
  const require = createRequire(import.meta.url);
  const { createSessionLookups } = require(join(directory, "grader_session.cjs"));
  const { analyzeRequestEvidence } = require(join(directory, "request_evidence_graders.cjs"));
  const { collectContextEvidence } = require(join(directory, "context_evidence_graders.cjs"));
  const { analyzeObservedContextMemory } = require(join(directory, "context_memory_evidence_graders.cjs"));
  for (const { name, events, expected } of requests.cases) {
    const { value, diagnostics: { recordedRequests, unidentifiedRows, duplicateRows } } =
      analyzeRequestEvidence(createSessionLookups(events))[requests.grader];
    assert.deepEqual({ value, recordedRequests, unidentifiedRows, duplicateRows }, expected, name);
  }
  for (const { name, events, expected } of compactions.cases) {
    const lookups = createSessionLookups(events);
    const { observedInferences, sourceIncomplete } = collectContextEvidence(lookups);
    const scored = analyzeObservedContextMemory(lookups, observedInferences, sourceIncomplete);
    for (const [id, value, sampleSize, interpretation] of [
      ["compaction-count", expected.count, expected.sampleSize, "lower-bound"],
      ["compaction-failure-rate", expected.failureRate, expected.sampleSize, "sample-statistic"],
      ["compaction-latency", expected.latency ?? null, expected.latencySampleSize ?? 0, "lower-bound"],
    ]) {
      assert.equal(scored[id].value, value, `${name}: ${id}`);
      assert.deepEqual(scored[id].evidence, { mode: "observed", interpretation, sampleSize }, `${name}: ${id} evidence`);
    }
  }
  console.log(`${requests.cases.length} request and ${compactions.cases.length} observed compaction cases matched ${pins.upstreamRepository}@${pins.upstreamRevision}`);
} finally {
  rmSync(directory, { recursive: true, force: true });
}
