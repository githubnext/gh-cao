import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { parsePolicy } from "../../.github/workflows/shared/policy.mjs";
import { buildProjectsReport, checkProjectsInventory, expectedProjectsInventory, planProjectsPublication, reconcileProjectsPublication } from "../../scripts/projects-report.mjs";

const policy = parsePolicy(readFileSync(new URL("../../.github/workflows/cao.json", import.meta.url), "utf8"));
const settings = { policy, policySha: "a".repeat(40), controlRepository: "githubnext/gh-cao" };
const evaluatedAt = "2026-12-15T09:43:06Z";
const valueQuery = "value-current-measurements";
const costQuery = "cost-by-workflow";
const fresh = { availability: "available", freshness: "current", completeness: "complete" };
const build = (sources = {}) => buildProjectsReport({
  ...settings, response: { revision: 1, evaluatedAt, sources },
});

test("includes both additional repositories in collection without inferring admission", () => {
  const report = build();
  for (const repository of ["githubnext/gh-aw-wizard", "githubnext/gh-aw-workshop"]) {
    assert.ok(report.policy.scope.includes(repository));
    assert.ok(report.policy.collection.includes(repository));
  }
  assert.equal(report.policy.campaigns["self-care"].configuredMode, "review");
  assert.equal(report.policy.campaigns["self-care"].admittedTargets, null);
  assert.deepEqual(report.proposedProjectWrites, []);
});

test("retains coverage and does not present partial, paginated, or missing costs as totals", () => {
  const rows = [{ aic: 15 }];
  for (const partial of [{ metadata: { ...fresh, completeness: "partial" } }, { continuationToken: "next" }]) {
    const report = build({ [costQuery]: { source: costQuery, metadata: fresh, rows, ...partial } });
    assert.equal(report.evidence[costQuery].state, "hold");
    assert.equal(report.evidence[costQuery].rows, null);
  }
  assert.equal(build().evidence[costQuery].state, "unavailable");
  const empty = build({ [costQuery]: { source: costQuery, metadata: { ...fresh, availability: "empty" }, rows: [] } });
  assert.deepEqual(empty.evidence[costQuery].rows, []);
});

test("publishes no movement for incomparable evidence even when the query returns a raw difference", () => {
  const measurement = { "metric-name": "Median publication time", "metric-unit": "seconds" };
  const report = build({ [valueQuery]: {
    source: valueQuery, metadata: fresh, rows: [
      { ...measurement, "comparison-valid": false, "native-change": 573, "movement-state": "Insufficient" },
      { ...measurement, "comparison-valid": true, "native-change": -4, "movement-state": "Improving" },
    ],
  } });
  assert.deepEqual(report.evidence[valueQuery].rows.map(({ state, change, unit }) => [state, change, unit]), [
    ["Not enough data", null, "seconds"],
    ["Improving", -4, "seconds"],
  ]);
});

test("plans stable current rows without calling unknown or unbounded evidence a weekly result", () => {
  const makeSource = (source, rows, metadata = { ...fresh, "as-of": "2026-12-14T00:00:00Z" }) =>
    ({ source, rows, metadata });
  const measurement = {
    "workflow-route": "githubnext/gh-cao:pages", "value-id": "median-seconds",
    "metric-name": "Median publication time", "metric-unit": "seconds",
    "window-end": "2026-12-14T00:00:00Z", "comparison-valid": false, "native-change": 573,
    "movement-state": "Insufficient", "comparison-reason": "Population identity changed",
  };
  const costs = [
    { "workflow-coordinate": "githubnext/gh-cao:b", aic: 0 },
    { "workflow-coordinate": "githubnext/gh-cao:a", aic: 5 },
  ];
  const plan = rows => planProjectsPublication(build({
    [valueQuery]: makeSource(valueQuery, [measurement]),
    [costQuery]: makeSource(costQuery, rows),
    "workflow-list": makeSource("workflow-list", [], { ...fresh, "as-of": "1970-01-01T00:00:00Z" }),
  }), "2026-12-07");
  const draft = plan(costs);
  assert.deepEqual(draft, plan([...costs].reverse()));
  assert.equal(draft.weeklyStatus.weekEndExclusive, "2026-12-14");
  assert.equal(draft.weeklyStatus.state, "hold");
  assert.equal(draft.holds["workflow-list"], "missing or invalid evidence timestamp");
  assert.deepEqual(draft.candidates.filter(row => row.source === costQuery).map(row => row.fields.value), [5, 0]);
  const value = draft.candidates.find(row => row.source === valueQuery);
  assert.equal(value.fields.trend, "Not enough data");
  assert.equal(value.fields.change, null);
  assert.throws(() => plan([costs[0], costs[0]]), /Duplicate candidate identity/);
});

test("rejects non-Monday, normalized invalid dates, and open weekly windows", () => {
  for (const start of ["2026-12-06", "2026-11-31", "2026-12-14"]) {
    assert.throws(() => planProjectsPublication(build(), start), /closed UTC week/);
  }
});

test("reconciles only managed rows, previews field diffs, and does not recreate an applied candidate", () => {
  const plan = planProjectsPublication(build({
    [costQuery]: { source: costQuery, metadata: { ...fresh, "as-of": "2026-12-14T00:00:00Z" },
      rows: [{ "workflow-coordinate": "githubnext/gh-cao:pages", aic: 5 }] },
  }), "2026-12-07");
  const inventory = rows => ({ destination: plan.destination, rows });
  const [create] = reconcileProjectsPublication(plan, inventory([])).actions;
  assert.equal(create.action, "create");
  const applied = { key: create.key, itemId: "managed", asOf: create.asOf, revision: create.revision,
    fields: { ...create.fields, status: "In Progress", targetDate: "2026-12-31" } };
  const absent = { ...applied, key: "retained-but-not-in-response", itemId: "retained" };
  const rows = inventory([absent, applied]);
  const actions = reconcileProjectsPublication(plan, rows).actions;
  assert.deepEqual(actions.map(row => row.action), ["unchanged"]);
  const nextPlan = { ...plan, revision: 2, candidates: plan.candidates.map(row => ({
    ...row, fields: { ...row.fields, value: 6 },
  })) };
  const [update] = reconcileProjectsPublication(nextPlan, rows).actions;
  assert.equal(update.action, "update");
  assert.deepEqual(update.fields, { value: 6 });
  assert.deepEqual(update.expected, { asOf: applied.asOf, revision: 1 });
  assert.equal(reconcileProjectsPublication({ ...plan, revision: 2 }, rows).actions[0].action, "checkpoint");
  assert.equal(reconcileProjectsPublication({ ...nextPlan, revision: 1 }, rows).actions[0].action, "hold");
  assert.equal(reconcileProjectsPublication(nextPlan, inventory([{ ...applied,
    asOf: "2026-12-14T01:00:00Z",
  }])).actions[0].action, "hold");
  assert.throws(() => reconcileProjectsPublication(plan, inventory([applied, applied])), /duplicate/);
  assert.throws(() => reconcileProjectsPublication(plan, { ...rows, destination: "another-project" }), /destination/);
});

test("inventory check flags missing, stale, and unmanaged policy rows without reading evidence", () => {
  const plane = policy["control-plane"];
  const campaign = Object.entries(plane.campaigns).find(([, value]) => value.enabled === false && value.workers);
  const [workflow] = Object.keys(plane.workflows);
  const items = expectedProjectsInventory(policy).map(row => ({
    kind: row.kind, mode: row.mode, health: row.disabled ? "Disabled" : "Failing",
    ...(row.kind === "Campaign" ? { campaign: row.key, "target repos": row.targets.join(", ") } : {}),
    ...(row.kind === "CAO workflow" ? { workflow: row.key } : {}),
    ...(row.kind === "Target repository" ? { title: `Target · ${row.key}` } : {}),
  }));
  assert.ok(!expectedProjectsInventory(policy).some(row => row.key === "activity"));
  assert.deepEqual(checkProjectsInventory(policy, items).findings, []);

  const drifted = items.filter(item => item.workflow !== workflow).map(item =>
    item.campaign === campaign[0] ? { ...item, health: "Healthy", mode: "Live" } : item);
  drifted.push({ kind: "CAO workflow", workflow: "retired-workflow", mode: "Review" }, { kind: "Metric", title: "ignored" });
  assert.deepEqual(checkProjectsInventory(policy, drifted).findings.map(({ key, issue }) => [key, issue]), [
    [workflow, "missing row"], [campaign[0], "mode"], [campaign[0], "disabled"], ["retired-workflow", "not in policy"],
  ]);
});
