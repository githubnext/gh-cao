import { readFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { isDeepStrictEqual } from "node:util";
import { parsePolicy, controlSettings } from "../.github/workflows/shared/policy.mjs";

export const sources = [
  "overview-factory-health-presentation", "workflow-list", "runs-daily-conclusions",
  "cost-by-workflow", "cost-per-workflow-run", "overview-review-attention",
  "overview-delivery-summary", "campaign-delivery-evidence", "campaign-adoption-evidence",
  "value-current-measurements",
];

const repositoryPattern = /^[\w.-]+\/[\w.-]+$/;
const weekMs = 7 * 24 * 60 * 60 * 1000;

const rowProjections = {
  "overview-factory-health-presentation": row => ({
    identity: ["factory"],
    fields: { health: row["factory-health"], detail: row["factory-health-detail"] },
  }),
  "workflow-list": row => ({
    identity: [row.repository, row.workflow],
    fields: { workflow: row["workflow-name"], latestRun: row["latest-run-at"],
      latestRunStatus: row["latest-run-status"], runId: row["has-observed-run"] === true ? row["latest-run"] : null },
  }),
  "cost-by-workflow": row => ({
    identity: [row["workflow-coordinate"]],
    fields: { metric: "Observed cost", value: row.aic, unit: "AI Credits" },
  }),
  "cost-per-workflow-run": row => ({
    identity: [row["workflow-coordinate"]],
    fields: { metric: "Observed cost per positive-cost attempt", value: row["aic-per-run"],
      unit: "AI Credits per attempt", denominator: row["aic-runs"] },
  }),
  "campaign-delivery-evidence": row => ({
    identity: [row.campaign],
    fields: { delivered: row.delivered, pending: row.pending,
      rejectedOrLifecycle: row["rejected-lifecycle"], unknownOrNotApplicable: row["unknown-not-applicable"] },
  }),
  "campaign-adoption-evidence": row => ({
    identity: [row.campaign],
    fields: { accepted: row.accepted },
  }),
  "value-current-measurements": row => ({
    identity: [row.workflow, row.measureId],
    fields: { metric: row.measure, unit: row.unit, cutoff: row.cutoff, change: row.change, reason: row.reason,
      trend: { Improving: "Improved", Worsening: "Worsened" }[row.state] ?? row.state },
  }),
};

export function planProjectsPublication(report, weekStart) {
  const start = Date.parse(weekStart);
  if (!/^\d{4}-\d{2}-\d{2}$/.test(weekStart) || !Number.isFinite(start) ||
      new Date(start).toISOString().slice(0, 10) !== weekStart || new Date(start).getUTCDay() !== 1 ||
      start + weekMs > Date.parse(report.evaluatedAt)) {
    throw new Error("Select a closed UTC week by its Monday date (YYYY-MM-DD)");
  }
  const candidates = [];
  const holds = {};
  const keys = new Set();
  for (const [source, project] of Object.entries(rowProjections)) {
    const evidence = report.evidence[source];
    const asOf = evidence.metadata?.["as-of"];
    if (evidence.state !== "ready") {
      holds[source] = evidence.state;
      continue;
    }
    if (typeof asOf !== "string" || !(Date.parse(asOf) > 0) ||
        Date.parse(asOf) > Date.parse(report.evaluatedAt)) {
      holds[source] = "missing or invalid evidence timestamp";
      continue;
    }
    for (const row of evidence.rows) {
      const { identity, fields } = project(row);
      if (identity.some(value => typeof value !== "string" || !value.trim())) {
        throw new Error(`Missing stable row identity for ${source}`);
      }
      const key = JSON.stringify([report.policy.controlRepository, source, ...identity]);
      if (keys.has(key)) throw new Error(`Duplicate candidate identity for ${source}`);
      keys.add(key);
      candidates.push({ key, source, asOf, fields });
    }
  }
  candidates.sort((a, b) => a.key < b.key ? -1 : a.key > b.key ? 1 : 0);
  return {
    destination: "https://github.com/orgs/githubnext/projects/156",
    mode: "dry-run",
    revision: report.revision,
    evaluatedAt: report.evaluatedAt,
    policySha: report.policy.sha,
    candidates,
    holds,
    weeklyStatus: {
      weekStart,
      weekEndExclusive: new Date(start + weekMs).toISOString().slice(0, 10),
      state: "hold",
      reason: "The response does not attest scope and bounds for every weekly query.",
      missingEvidence: ["collector coverage", "effective rollout and admission", "closed-week conclusions",
        "closed-week cost", "closed-week delivery and adoption"],
    },
  };
}

export function reconcileProjectsPublication(plan, inventory) {
  if (inventory?.destination !== plan.destination || !Array.isArray(inventory.rows)) {
    throw new Error("Managed row inventory must match the dry-run destination");
  }
  const existing = new Map();
  const itemIds = new Set();
  for (const row of inventory.rows) {
    if (typeof row?.key !== "string" || !row.key || typeof row.itemId !== "string" || !row.itemId ||
        !Number.isSafeInteger(row.revision) || row.revision < 0 ||
        typeof row.asOf !== "string" || !(Date.parse(row.asOf) > 0) ||
        !row.fields || typeof row.fields !== "object" || Array.isArray(row.fields)) {
      throw new Error("Invalid managed row inventory entry");
    }
    if (existing.has(row.key) || itemIds.has(row.itemId)) {
      throw new Error("Managed row inventory contains duplicate keys or item IDs");
    }
    existing.set(row.key, row);
    itemIds.add(row.itemId);
  }

  const actions = plan.candidates.map(({ key, source, asOf, fields }) => {
    const basis = { key, source, asOf, revision: plan.revision };
    const current = existing.get(key);
    const proposed = Object.entries(fields).filter(([, value]) => value !== undefined);
    if (!current) return { ...basis, action: "create", fields: Object.fromEntries(proposed) };

    const item = { ...basis, itemId: current.itemId };
    const change = Object.fromEntries(proposed.filter(([field, value]) =>
      !Object.hasOwn(current.fields, field) || !isDeepStrictEqual(current.fields[field], value)));
    const timeDelta = Date.parse(asOf) - Date.parse(current.asOf);
    if (timeDelta < 0 || plan.revision < current.revision) {
      return { ...item, action: "hold", reason: "Older evidence than the existing managed row" };
    }
    if (Object.keys(change).length === 0) {
      return { ...item, action: timeDelta > 0 || plan.revision > current.revision ? "checkpoint" : "unchanged" };
    }
    if (timeDelta === 0 && plan.revision === current.revision) {
      return { ...item, action: "hold", reason: "Fields differ at the same evidence version" };
    }
    return { ...item, action: "update", fields: change,
      expected: { asOf: current.asOf, revision: current.revision } };
  });
  return { ...plan, actions };
}

export function buildProjectsReport({ response, policy, policySha, controlRepository }) {
  if (!/^[0-9a-f]{40}$/.test(policySha) || !repositoryPattern.test(controlRepository)) {
    throw new Error("An exact policy commit SHA and control repository are required");
  }
  if (!Number.isSafeInteger(response.revision) || response.revision < 0 ||
      typeof response.evaluatedAt !== "string" || !Number.isFinite(Date.parse(response.evaluatedAt))) {
    throw new Error("A canonical query revision and evaluation timestamp are required");
  }
  const settings = controlSettings(policy, controlRepository);
  const scope = settings.allowed_repositories.length ? settings.allowed_repositories : null;
  const collection = settings.activity_repositories ?? scope;
  const comparable = new Set(["Improving", "Worsening", "Unchanged"]);
  const evidence = Object.fromEntries(sources.map((name) => {
    const source = response.sources?.[name];
    if (!source) return [name, { state: "unavailable", rows: null }];
    if (source.source !== name || !Array.isArray(source.rows) || !source.metadata ||
        typeof source.metadata !== "object" || Array.isArray(source.metadata)) {
      throw new Error(`Invalid canonical query source: ${name}`);
    }
    const { metadata } = source;
    const ready = (metadata.availability === "available" ||
      (metadata.availability === "empty" && source.rows.length === 0)) &&
      metadata.completeness === "complete" &&
      ["fresh", "current"].includes(metadata.freshness) && !source.continuationToken;
    let rows = ready ? source.rows : null;
    if (rows && name === "value-current-measurements") {
      rows = rows.map((row) => {
        const valid = row["comparison-valid"] === true && comparable.has(row["movement-state"]) &&
          Number.isFinite(row["native-change"]);
        return {
          repository: row.repository,
          workflow: row["workflow-route"],
          measureId: row["value-id"],
          measure: row["metric-name"],
          unit: row["metric-unit"],
          cutoff: row["window-end"],
          state: valid ? row["movement-state"] : "Not enough data",
          change: valid ? row["native-change"] : null,
          reason: row["comparison-reason"],
        };
      });
    }
    return [name, { state: ready ? "ready" : "hold", metadata, rows }];
  }));
  const campaigns = Object.fromEntries(Object.entries(settings.campaigns).map(([name, campaign]) => [name, {
    enabled: campaign.enabled,
    configuredMode: campaign.mode,
    configuredRolloutPercent: campaign["rollout-percent"],
    maxRepositories: campaign["max-repositories"],
    targetOverrides: campaign.target_policies ?? {},
    workerPolicies: campaign.worker_policies,
    admittedTargets: null,
  }]));
  return {
    schemaVersion: 1,
    mode: "preview",
    authority: "none",
    policy: { controlRepository, sha: policySha, scope, collection, campaigns },
    revision: response.revision,
    evaluatedAt: response.evaluatedAt,
    evidence,
    proposedProjectWrites: [],
  };
}

const modeLabel = mode => ({ live: "Live", review: "Review" })[mode] ?? "Default";
const modeRank = { Default: 0, Review: 1, Live: 2 };

// Policy-derived inventory rows. Health, runs and cost are evidence, not policy, so only
// the Disabled state is checked: it must match `enabled: false` exactly.
export function expectedProjectsInventory(policy) {
  const plane = policy["control-plane"] ?? {};
  const rows = [];
  const targets = new Map();
  for (const [name, campaign] of Object.entries(plane.campaigns ?? {})) {
    for (const [repository, target] of Object.entries(campaign.targets ?? {})) {
      const mode = modeLabel(target?.mode);
      if ((modeRank[mode] ?? 0) >= (modeRank[targets.get(repository)] ?? -1)) targets.set(repository, mode);
    }
    if (!campaign.workers || !Object.keys(campaign.workers).length) continue;
    rows.push({ kind: "Campaign", key: name, mode: modeLabel(campaign.mode), disabled: campaign.enabled === false,
      targets: Object.entries(campaign.targets ?? {}).map(([repository, target]) =>
        `${repository} (${modeLabel(target?.mode).toLowerCase()})`).sort() });
  }
  for (const [name, workflow] of Object.entries(plane.workflows ?? {})) {
    rows.push({ kind: "CAO workflow", key: name, mode: modeLabel(workflow?.mode), disabled: workflow?.enabled === false });
  }
  for (const [repository, mode] of targets) rows.push({ kind: "Target repository", key: repository, mode });
  return rows.sort((a, b) => `${a.kind}\0${a.key}` < `${b.kind}\0${b.key}` ? -1 : 1);
}

const inventoryKey = item => item.kind === "Campaign" ? item.campaign
  : item.kind === "CAO workflow" ? item.workflow
  : item.kind === "Target repository" ? item.title?.replace(/^Target · /, "") : undefined;

export function checkProjectsInventory(policy, items) {
  if (!Array.isArray(items)) throw new Error("Project items must be an array");
  const expected = expectedProjectsInventory(policy);
  const kinds = new Set(expected.map(row => row.kind).concat(["Campaign", "CAO workflow", "Target repository"]));
  const actual = new Map();
  const findings = [];
  for (const item of items) {
    if (!kinds.has(item?.kind)) continue;
    const key = inventoryKey(item);
    const id = `${item.kind}\0${key}`;
    if (typeof key !== "string" || !key) findings.push({ kind: item.kind, title: item.title, issue: "missing identity" });
    else if (actual.has(id)) findings.push({ kind: item.kind, key, issue: "duplicate row" });
    else actual.set(id, item);
  }
  for (const row of expected) {
    const item = actual.get(`${row.kind}\0${row.key}`);
    actual.delete(`${row.kind}\0${row.key}`);
    if (!item) { findings.push({ kind: row.kind, key: row.key, issue: "missing row" }); continue; }
    if (item.mode !== row.mode) findings.push({ kind: row.kind, key: row.key, issue: "mode", expected: row.mode, actual: item.mode ?? null });
    if (row.disabled !== undefined && (item.health === "Disabled") !== row.disabled) {
      findings.push({ kind: row.kind, key: row.key, issue: "disabled", expected: row.disabled, actual: item.health ?? null });
    }
    if (row.targets) {
      const listed = String(item["target repos"] ?? "").split(",").map(value => value.trim()).filter(Boolean).sort();
      if (!isDeepStrictEqual(listed, row.targets)) {
        findings.push({ kind: row.kind, key: row.key, issue: "targets", expected: row.targets, actual: listed });
      }
    }
  }
  for (const item of actual.values()) findings.push({ kind: item.kind, key: inventoryKey(item), issue: "not in policy" });
  return { expected: expected.length, findings };
}

if (import.meta.main && process.argv[2] === "inventory") {
  const [, policySha, itemsFile, ...extra] = process.argv.slice(2);
  try {
    if (!/^[0-9a-f]{40}$/.test(policySha ?? "") || !itemsFile || extra.length) {
      throw new Error("Usage: node scripts/projects-report.mjs inventory POLICY_SHA PROJECT_ITEMS_JSON");
    }
    const policy = parsePolicy(execFileSync("git", ["show", `${policySha}:.github/workflows/cao.json`], { encoding: "utf8" }));
    const parsed = JSON.parse(readFileSync(itemsFile, "utf8"));
    const result = checkProjectsInventory(policy, parsed.items ?? parsed);
    process.stdout.write(`${JSON.stringify({ policySha, ...result }, null, 2)}\n`);
    if (result.findings.length) process.exitCode = 2;
  } catch (error) {
    console.error(`Projects inventory: ${error.message}`);
    process.exitCode = 1;
  }
} else if (import.meta.main) {
  const [controlRepository, policySha, queryFile, weekStart, managedRowsFile, ...extra] = process.argv.slice(2);
  try {
    if (!queryFile || !/^[0-9a-f]{40}$/.test(policySha) || extra.length) {
      throw new Error("Usage: node scripts/projects-report.mjs OWNER/REPO POLICY_SHA QUERY_RESPONSE_JSON [WEEK_START [MANAGED_ROWS_JSON]]");
    }
    const policy = parsePolicy(execFileSync("git", ["show", `${policySha}:.github/workflows/cao.json`], { encoding: "utf8" }));
    const response = JSON.parse(readFileSync(queryFile, "utf8"));
    const report = buildProjectsReport({ response, policy, controlRepository, policySha });
    let output = report;
    if (weekStart !== undefined) output = planProjectsPublication(report, weekStart);
    if (managedRowsFile !== undefined) {
      output = reconcileProjectsPublication(output, JSON.parse(readFileSync(managedRowsFile, "utf8")));
    }
    process.stdout.write(`${JSON.stringify(output, null, 2)}\n`);
  } catch (error) {
    console.error(`Projects report: ${error.message}`);
    process.exitCode = 1;
  }
}
