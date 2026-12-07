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
const pins = read("request-accounting-source-pins.json");
const fixture = read("request-accounting-oracle.json");
assert.equal(fixture.upstreamRevision, pins.upstreamRevision);
const directory = mkdtempSync(join(tmpdir(), "cao-request-accounting-"));
try {
  stagePinnedSources(pins, directory);
  const require = createRequire(import.meta.url);
  const { createSessionLookups } = require(join(directory, "grader_session.cjs"));
  const { analyzeRequestEvidence } = require(join(directory, "request_evidence_graders.cjs"));
  for (const { name, events, expected } of fixture.cases) {
    const { value, diagnostics: { recordedRequests, unidentifiedRows, duplicateRows } } =
      analyzeRequestEvidence(createSessionLookups(events))[fixture.grader];
    assert.deepEqual({ value, recordedRequests, unidentifiedRows, duplicateRows }, expected, name);
  }
  console.log(`${fixture.cases.length} ${fixture.grader} reference cases matched ${pins.upstreamRepository}@${pins.upstreamRevision}`);
} finally {
  rmSync(directory, { recursive: true, force: true });
}
