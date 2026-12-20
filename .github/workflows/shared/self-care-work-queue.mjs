#!/usr/bin/env node

// Trusted side of the SelfCare work queue. Deterministic jobs (never the agent
// job) run this module to drive gh-aw's JavaScript work-queue CLI,
// work_queue_cli.cjs, which github/gh-aw-actions/setup copies from the gh-aw
// release pinned in .github/workflows/cao.json. The ledger is the `work-queue`
// branch of this repository.
//
//   enqueue   SelfCare safe-output job: submit one Work per requested worker,
//             then dispatch and launch the default pool.
//   maintain  SelfCare work_queue_maintain job: release abandoned Dispatches,
//             collect garbage, checkpoint, then dispatch and launch the default pool.
//   bind      Worker job before the agent: bind this run to its Dispatch.
//   finish    Worker job after the agent: record the run's outcome.

import { spawnSync } from "node:child_process";
import { appendFileSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

export const CAMPAIGN = "self-care";
export const POOL = "default";
/** Every Claim either completes its Work or cancels it: the next orchestrator run resubmits. */
export const MAX_ATTEMPTS = 1;
/** Open Dispatches, Claims and Dispatches per dispatch-next: one per worker. */
export const DISPATCH_LIMIT = 22;
export const PRIORITY = 3;
/** Agent safe-output item type of the orchestrator's enqueue-worker job. */
export const ENQUEUE_ITEM_TYPE = "enqueue_worker";
/**
 * Worker workflow_dispatch input carrying {version, dispatch_id}. gh-aw v1.5.0
 * reserves `work_queue_assignment` for its native queue, so launches use this name.
 */
export const ASSIGNMENT_INPUT = "work_queue_dispatch";
export const PROTOCOL_VERSION = 6;
/** The standard CAO worker dispatch envelope carried in each Work payload. */
export const ENVELOPE_INPUTS = Object.freeze([
  "target_repo",
  "safe_output_repo",
  "safe_output_mode",
  "correlation_id",
  "central_repo",
  "control_plane_run_url",
]);
/** SelfCare worker workflow IDs: the enqueue-worker choices of self-care.md and the queue profiles. */
export const SELF_CARE_WORKERS = Object.freeze([
  "self-care-accessibility-checker",
  "self-care-agent-discoverability",
  "self-care-calesi-design-principles",
  "self-care-cli-consistency",
  "self-care-code-improvement",
  "self-care-dashboard-data-schema",
  "self-care-dashboard-debug-logging",
  "self-care-dashboard-language-refactor",
  "self-care-dashboard-performance",
  "self-care-dashboard-review",
  "self-care-data-acquisition-audit",
  "self-care-database-architecture",
  "self-care-docs-build-time-investigator",
  "self-care-docs-maintainer",
  "self-care-documentation-discoverability",
  "self-care-glossary",
  "self-care-pages-health",
  "self-care-primer-brand-checker",
  "self-care-reactive-ui-expert",
  "self-care-server-go-logging",
  "self-care-server-soc2",
  "self-care-specs-maintainer",
]);

const DISPATCH_ID_PATTERN = /^[A-Za-z0-9_:.-]{1,256}$/;

export class WorkQueueError extends Error {
  constructor(code, message) {
    super(`${code}: ${message}`);
    this.code = code;
  }
}

function env(name) {
  return process.env[name] ?? "";
}

/** Runs one CLI command with a JSON request and returns its result. */
export function cliRunner(cliPath = join(env("RUNNER_TEMP"), "gh-aw", "actions", "work_queue_cli.cjs")) {
  return (command, request) => {
    const child = spawnSync(process.execPath, [cliPath, command], {
      input: JSON.stringify(request),
      encoding: "utf8",
      env: process.env,
      maxBuffer: 64 * 1024 * 1024,
    });
    if (child.error) throw new WorkQueueError("cli_unavailable", child.error.message);
    const line = child.stdout.trim().split("\n").pop() ?? "";
    let reply;
    try {
      reply = JSON.parse(line);
    } catch {
      throw new WorkQueueError("cli_unavailable", `work_queue_cli ${command} exited ${child.status} without a JSON reply`);
    }
    if (reply.ok !== true) {
      const code = reply.error?.code ?? "unknown";
      const message = reply.error?.message ?? "work queue command failed";
      // Protocol errors already start with their code.
      throw new WorkQueueError(code, message.startsWith(`${code}: `) ? message.slice(code.length + 2) : message);
    }
    return reply.result;
  };
}

function common(request) {
  return { ...request, attempts: { default: MAX_ATTEMPTS } };
}

export function workflowPath(worker) {
  return `.github/workflows/${worker}.lock.yml`;
}

export function dispatchParameters() {
  return {
    pool: POOL,
    max_claims: DISPATCH_LIMIT,
    max_dispatches: DISPATCH_LIMIT,
    concurrency: DISPATCH_LIMIT,
    profiles: Object.fromEntries(SELF_CARE_WORKERS.map((worker) => [worker, { workflow: workflowPath(worker) }])),
  };
}

/** Worker profiles with available or claimed Work in the pool. */
export function pendingWorkers(state) {
  const pending = new Set();
  for (const work of Object.values(state?.works ?? {})) {
    if (work.pool === POOL && (work.state === "available" || work.state === "claimed")) pending.add(work.worker_profile);
  }
  return pending;
}

/** The dispatch envelope this orchestrator run hands to a live worker. */
export function liveEnvelope({ repository, serverUrl, runId, runNumber }) {
  return {
    target_repo: repository,
    safe_output_repo: repository,
    safe_output_mode: "live",
    correlation_id: `${runId}-${runNumber}`,
    central_repo: repository,
    control_plane_run_url: `${serverUrl}/${repository}/actions/runs/${runId}`,
  };
}

/**
 * The workflow_dispatch inputs of a Dispatch's worker: the envelope its Work
 * payload recorded, or an error naming why the Dispatch must not launch.
 */
export function launchInputs(state, dispatchId, repository) {
  const dispatch = state?.dispatches?.[dispatchId];
  if (!dispatch) throw new WorkQueueError("dispatch_missing", `unknown Dispatch ${dispatchId}`);
  if (!SELF_CARE_WORKERS.includes(dispatch.worker_profile) || dispatch.workflow !== workflowPath(dispatch.worker_profile)) {
    throw new WorkQueueError("profile_invalid", `Dispatch ${dispatchId} names no SelfCare worker`);
  }
  const claim = state.claims?.[dispatch.claims?.[0]];
  const payload = state.works?.[claim?.work_id]?.payload;
  if (payload?.campaign !== CAMPAIGN || payload.worker !== dispatch.worker_profile) {
    throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} has no SelfCare Work for ${dispatch.worker_profile}`);
  }
  const inputs = payload.inputs ?? {};
  const keys = Object.keys(inputs).sort();
  if (keys.join(",") !== [...ENVELOPE_INPUTS].sort().join(",") || !keys.every((key) => typeof inputs[key] === "string")) {
    throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} carries no standard dispatch envelope`);
  }
  const same = (value) => value.toLowerCase() === repository.toLowerCase();
  if (!same(inputs.target_repo) || !same(inputs.central_repo) || !["review", "live"].includes(inputs.safe_output_mode)) {
    throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} targets another repository or mode`);
  }
  return { ...inputs };
}

/** dispatch-next on the default pool, then one launch per minted Dispatch. */
export function dispatchAndLaunch(cli, { repository, log = console.log } = {}) {
  const { dispatches = [] } = cli("dispatch-next", common({ parameters: dispatchParameters() }));
  const results = [];
  if (dispatches.length === 0) return results;
  const { state } = cli("read", {});
  for (const dispatchId of dispatches) {
    let inputs;
    try {
      inputs = launchInputs(state, dispatchId, repository);
    } catch (error) {
      log(`[work-queue] Not launching ${dispatchId}: ${error.message}`);
      cli("launch", common({ dispatch_id: dispatchId, failed: true }));
      results.push({ dispatch_id: dispatchId, launched: false, reason: error.code });
      continue;
    }
    const launch = cli("launch", common({ dispatch_id: dispatchId, assignment_input: ASSIGNMENT_INPUT, inputs }));
    results.push({ dispatch_id: dispatchId, worker: state.dispatches[dispatchId].worker_profile, launched: launch.launched === true, reason: launch.reason ?? "", run_id: launch.run_id ?? "" });
  }
  return results;
}

/**
 * Validates the orchestrator precompute and the agent's enqueue requests and
 * returns the workers to submit, with the reason each other request was refused.
 */
export function requestedWorkers(precompute, items, repository) {
  if (precompute?.control_role !== "orchestrator" || precompute.campaign !== CAMPAIGN) {
    throw new WorkQueueError("precompute_invalid", "enqueue requires SelfCare orchestrator precompute evidence");
  }
  if (precompute.authorized !== true || precompute.enabled !== true || precompute.repo_error) {
    throw new WorkQueueError("precompute_denied", "the SelfCare campaign is not authorized, enabled and inventoried");
  }
  const target = (precompute.candidate_repositories ?? []).find(({ full_name: name }) => typeof name === "string" && name.toLowerCase() === repository.toLowerCase());
  if (!target || target.safe_output_mode !== "live" || target.archived || target.disabled) {
    throw new WorkQueueError("target_not_live", `${repository} is not a live SelfCare candidate`);
  }
  const requests = items.filter((item) => item?.type === ENQUEUE_ITEM_TYPE);
  if (requests.length > DISPATCH_LIMIT) {
    throw new WorkQueueError("too_many_requests", `at most ${DISPATCH_LIMIT} enqueue requests are allowed`);
  }
  const accepted = [];
  const refused = [];
  for (const { worker } of requests) {
    const entry = (precompute.worker_workflows ?? []).find(({ configured }) => configured === worker);
    if (!SELF_CARE_WORKERS.includes(worker)) refused.push({ worker: String(worker), reason: "unknown worker" });
    else if (accepted.includes(worker)) refused.push({ worker, reason: "duplicate request" });
    else if (!entry || entry.eligible !== true || entry.policy_enabled !== true) refused.push({ worker, reason: entry?.skip_reason ?? "worker not eligible" });
    else if (entry.max_mode === "review") refused.push({ worker, reason: "worker max_mode is review" });
    else accepted.push(worker);
  }
  return { accepted, refused };
}

export function enqueue(cli, { precompute, items, repository, serverUrl, runId, runNumber, staged = false, log = console.log }) {
  if (staged) {
    const requested = items.filter((item) => item?.type === ENQUEUE_ITEM_TYPE).map(({ worker }) => String(worker));
    log(`[work-queue] Staged: would enqueue ${requested.join(", ") || "none"}`);
    return { submitted: [], deferred: [], refused: [], failed: [], launches: [], staged: requested };
  }
  const { accepted, refused } = requestedWorkers(precompute, items, repository);
  const pending = pendingWorkers(cli("read", {}).state);
  const deferred = accepted.filter((worker) => pending.has(worker));
  const submit = accepted.filter((worker) => !pending.has(worker));
  const summary = { submitted: [], deferred, refused, failed: [], launches: [] };
  const inputs = liveEnvelope({ repository, serverUrl, runId, runNumber });
  for (const worker of submit) {
    try {
      cli("submit", common({
        work: {
          payload: { campaign: CAMPAIGN, worker, inputs },
          graph_id: `${CAMPAIGN}-${runId}`,
          node_key: worker,
          pool: POOL,
          worker_profile: worker,
          priority: PRIORITY,
        },
      }));
      summary.submitted.push(worker);
    } catch (error) {
      summary.failed.push({ worker, reason: error.message });
    }
  }
  summary.launches = dispatchAndLaunch(cli, { repository, log });
  return summary;
}

export function maintain(cli, { repository, log = console.log }) {
  const maintenance = cli("maintain", common({ pools: [POOL] }));
  return { maintenance, launches: dispatchAndLaunch(cli, { repository, log }) };
}

/** The dispatch ID of a work_queue_dispatch input, or "" for a direct run. */
export function parseAssignment(text) {
  if (text === "") return "";
  let value;
  try {
    value = JSON.parse(text);
  } catch {
    throw new WorkQueueError("assignment_invalid", `${ASSIGNMENT_INPUT} must be JSON`);
  }
  const keys = value && typeof value === "object" && !Array.isArray(value) ? Object.keys(value).sort().join(",") : "";
  if (keys !== "dispatch_id,version" || value.version !== PROTOCOL_VERSION
    || typeof value.dispatch_id !== "string" || !DISPATCH_ID_PATTERN.test(value.dispatch_id)) {
    throw new WorkQueueError("assignment_invalid", `${ASSIGNMENT_INPUT} must be {"version":${PROTOCOL_VERSION},"dispatch_id":"…"}`);
  }
  return value.dispatch_id;
}

export function bind(cli, { assignment, worker }) {
  const dispatchId = parseAssignment(assignment);
  if (dispatchId === "") return "";
  const result = cli("bind", common({ dispatch_id: dispatchId }));
  const claim = result.assignment?.claims?.[0];
  if (!claim || claim.work?.campaign !== CAMPAIGN || claim.work?.worker !== worker) {
    throw new WorkQueueError("assignment_mismatch", `Dispatch ${dispatchId} assigns no open Claim to ${worker}`);
  }
  return dispatchId;
}

/**
 * The Dispatch outcome: completed only when the agent, threat detection and
 * safe outputs all succeeded. A run skipped before its agent (pre-activation,
 * CAO admission) fails its Claim, so the Work settles now instead of waiting
 * for maintenance; the next orchestrator run may submit it again.
 */
export function finishOutcome({ agentResult, detectionResult, safeOutputsResult }) {
  return [agentResult, detectionResult, safeOutputsResult].every((result) => result === "success") ? "completed" : "failed";
}

export function finishNote(results) {
  return Object.entries(results).map(([name, value]) => `${name} ${value || "unknown"}`).join(", ");
}

export function finish(cli, { dispatchId, activated, authorized, agentResult, detectionResult, safeOutputsResult }) {
  if (!DISPATCH_ID_PATTERN.test(dispatchId)) throw new WorkQueueError("assignment_invalid", "finish requires the bound dispatch ID");
  const outcome = finishOutcome({ agentResult, detectionResult, safeOutputsResult });
  const request = { dispatch_id: dispatchId, outcome };
  if (outcome === "failed") {
    request.note = finishNote({
      activated, "cao authorized": authorized, agent: agentResult, detection: detectionResult, "safe outputs": safeOutputsResult,
    });
  }
  cli("finish", common(request));
  return outcome;
}

/** The workflow ID of this run, from GITHUB_WORKFLOW_REF. */
export function currentWorkflowId() {
  return /\/\.github\/workflows\/([^/@]+)\.lock\.yml@/.exec(env("GITHUB_WORKFLOW_REF"))?.[1] ?? "";
}

function writeOutput(name, value) {
  if (env("GITHUB_OUTPUT")) appendFileSync(env("GITHUB_OUTPUT"), `${name}=${value}\n`);
}

function writeSummary(title, value) {
  if (env("GITHUB_STEP_SUMMARY")) {
    appendFileSync(env("GITHUB_STEP_SUMMARY"), `### ${title}\n\n\`\`\`json\n${JSON.stringify(value, null, 2)}\n\`\`\`\n`);
  }
}

export async function main(argv = process.argv.slice(2)) {
  const cli = cliRunner();
  const repository = env("GITHUB_REPOSITORY");
  const [command] = argv;
  if (command === "enqueue") {
    const items = JSON.parse(readFileSync(env("GH_AW_AGENT_OUTPUT"), "utf8")).items ?? [];
    const precompute = JSON.parse(readFileSync(env("CAO_PRECOMPUTE"), "utf8"));
    const summary = enqueue(cli, {
      precompute, items, repository,
      serverUrl: env("GITHUB_SERVER_URL"), runId: env("GITHUB_RUN_ID"), runNumber: env("GITHUB_RUN_NUMBER"),
      staged: env("GH_AW_SAFE_OUTPUTS_STAGED") === "true",
    });
    writeSummary("SelfCare work queue", summary);
    for (const { worker, reason } of summary.refused) console.log(`::warning title=SelfCare work queue::refused ${worker}: ${reason}`);
    console.log(JSON.stringify(summary));
    if (summary.failed.length > 0 || summary.launches.some(({ launched }) => !launched)) process.exitCode = 1;
  } else if (command === "maintain") {
    const summary = maintain(cli, { repository });
    writeSummary("Work queue maintenance", summary);
    console.log(JSON.stringify(summary));
    if (summary.launches.some(({ launched }) => !launched)) process.exitCode = 1;
  } else if (command === "bind") {
    const dispatchId = bind(cli, { assignment: env("WORK_QUEUE_DISPATCH"), worker: currentWorkflowId() });
    writeOutput("dispatch_id", dispatchId);
    console.log(dispatchId ? `[work-queue] Bound Dispatch ${dispatchId}` : "[work-queue] Direct run; no Dispatch to bind");
  } else if (command === "finish") {
    const outcome = finish(cli, {
      dispatchId: env("WORK_QUEUE_DISPATCH_ID"),
      activated: env("ACTIVATED"),
      authorized: env("CAO_AUTHORIZED"),
      agentResult: env("AGENT_RESULT"),
      detectionResult: env("DETECTION_RESULT"),
      safeOutputsResult: env("SAFE_OUTPUTS_RESULT"),
    });
    console.log(`[work-queue] Finished Dispatch ${env("WORK_QUEUE_DISPATCH_ID")} as ${outcome}`);
  } else {
    throw new WorkQueueError("usage", "usage: self-care-work-queue.mjs <enqueue|maintain|bind|finish>");
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    await main();
  } catch (error) {
    console.error(`::error title=SelfCare work queue::${error.message}`);
    process.exitCode = 1;
  }
}
