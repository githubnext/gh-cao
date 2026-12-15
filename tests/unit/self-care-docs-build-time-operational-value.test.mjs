import assert from "node:assert/strict";
import test from "node:test";
import {
  buildEvidence,
  definition,
  scoreMetric,
} from "../../self-care/operational-value/self-care-docs-build-time-investigator.mjs";

const repository = "githubnext/gh-cao";
const request = {
  repository,
  windowStart: "2026-09-10T00:00:00Z",
  windowEnd: "2026-09-17T00:00:00Z",
  observedAt: "2026-09-18T00:00:00Z",
};

let nextId = 1;
function run(overrides = {}) {
  return {
    id: nextId++,
    workflowFile: "docs.yml",
    event: "push",
    headBranch: "main",
    conclusion: "success",
    createdAt: "2026-09-12T00:00:00Z",
    runStartedAt: "2026-09-12T00:00:00Z",
    ...overrides,
  };
}

function deployed(runs, secondsByIndex, conclusion = "success") {
  return new Map(runs.map((item, index) => [item.id, secondsByIndex[index] === undefined ? null : {
    conclusion,
    completedAt: new Date(Date.parse(item.runStartedAt) + secondsByIndex[index] * 1000).toISOString(),
  }]));
}

test("measures repository publication time, not investigator activity", () => {
  assert.equal(definition.evaluation.mode, "baseline-comparable");
  assert.equal(definition.metrics.filter(({ role }) => role === "primary")[0].id, "median-publication-seconds");
  assert.doesNotMatch(definition.metrics.map(({ id }) => id).join(" "), /issue|recommend|memory|investigator/);
});

test("scores only deploying runs in the window and keeps failures as a guard", () => {
  const publishing = Array.from({ length: 5 }, () => run());
  const composeOnly = run();
  const outside = run({ createdAt: "2026-09-17T00:00:00Z" });
  const otherBranch = run({ headBranch: "feature" });
  const failed = run({ conclusion: "failure" });
  const cancelled = run({ conclusion: "cancelled" });
  const deployJobs = deployed(publishing, [100, 300, 200, 500, 400]);
  deployJobs.set(composeOnly.id, { conclusion: "skipped", completedAt: null });
  const evidence = buildEvidence({
    listing: { runs: [...publishing, composeOnly, outside, otherBranch, failed, cancelled], complete: true },
    deployJobs,
    repository,
    request,
  });
  assert.equal(evidence.coverageStatus, "complete");
  assert.equal(evidence.eligibleCount, 5);
  assert.equal(evidence.successfulRunCount, 6);
  assert.equal(scoreMetric("median-publication-seconds", evidence), 300);
  assert.equal(scoreMetric("p90-publication-seconds", evidence), 500);
  assert.equal(scoreMetric("run-failure-rate", evidence), 14.29);
});

test("fewer than five publications is unavailable, not zero", () => {
  const runs = Array.from({ length: 4 }, () => run());
  const evidence = buildEvidence({
    listing: { runs, complete: true }, deployJobs: deployed(runs, [60, 60, 60, 60]), repository, request,
  });
  assert.equal(evidence.valid, false);
  assert.equal(evidence.missingReason, "fewer-than-five-publications");
  for (const { id } of definition.metrics) assert.equal(scoreMetric(id, evidence), null);
});

test("truncated listings and missing deploy-job evidence fail closed", () => {
  const runs = Array.from({ length: 5 }, () => run());
  assert.equal(buildEvidence({
    listing: { runs, complete: false }, deployJobs: deployed(runs, [1, 2, 3, 4, 5]), repository, request,
  }).missingReason, "actions-run-listing-truncated");
  const partialJobs = deployed(runs, [1, 2, 3, 4, 5]);
  partialJobs.delete(runs[0].id);
  assert.equal(buildEvidence({
    listing: { runs, complete: true }, deployJobs: partialJobs, repository, request,
  }).missingReason, "deploy-job-evidence-unavailable");
});
