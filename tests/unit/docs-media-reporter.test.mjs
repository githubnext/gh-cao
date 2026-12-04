import assert from "node:assert/strict";
import test from "node:test";
import DocsMediaReporter from "../playwright/reporters/docs-media.mjs";

function outcome(browsers, status = "passed", options = {}) {
  const reporter = new DocsMediaReporter(options);
  reporter.onBegin({}, {
    allTests: () => browsers.map(browserName => ({
      parent: { project: () => ({ use: { browserName } }) },
      expectedStatus: "passed",
      results: [{ status }],
    })),
  });
  return reporter.onEnd({ status: "passed" });
}

test("documentation media requires successful execution in both browser engines", () => {
  assert.equal(outcome(["chromium", "webkit"]), undefined);
  assert.deepEqual(outcome(["chromium"]), { status: "failed" });
  assert.deepEqual(outcome([]), { status: "failed" });
});

test("documentation media cannot pass skipped or interrupted tests", () => {
  for (const status of ["skipped", "interrupted", "failed", "timedOut"]) {
    assert.deepEqual(outcome(["chromium", "webkit"], status), { status: "failed" });
  }
});

test("dashboard source capture requires its configured browser without missing or skipped executions", () => {
  const options = { browsers: ["chromium"] };
  assert.equal(outcome(["chromium"], "passed", options), undefined);
  assert.deepEqual(outcome([], "passed", options), { status: "failed" });
  assert.deepEqual(outcome(["chromium"], "skipped", options), { status: "failed" });
});
