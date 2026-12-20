#!/usr/bin/env node

// Trusted side of the SelfCare work queue. Deterministic jobs (never the agent
// job) run this module to drive gh-aw's JavaScript work-queue CLI,
// work_queue_cli.cjs, which github/gh-aw-actions/setup copies from the gh-aw
// release pinned in .github/workflows/cao.json. The ledger is the `work-queue`
// branch of this repository.
//
//   enqueue   SelfCare safe-output job: submit one Work per requested worker
//             that has no pending Work and no open pull request, then dispatch
//             and launch the default pool.
//   maintain  SelfCare work_queue_maintain job: release abandoned Dispatches,
//             collect garbage, checkpoint, then dispatch and launch the default pool.
//   bind      Worker job before the agent: bind this run to its Dispatch.
//   finish    Worker job after the agent: record the run's outcome.

import { spawnSync } from "node:child_process";
import { appendFileSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

const CAMPAIGN = "self-care";
const POOL = "default";
/**
 * Worker workflow_dispatch input carrying {version, dispatch_id}. gh-aw
 * reserves `work_queue_assignment` for its native queue, so launches use this name.
 */
export const ASSIGNMENT_INPUT = "work_queue_dispatch";
/** Queue profile of every SelfCare worker: the enqueue-worker choices of self-care.md. */
const PROFILES = Object.fromEntries([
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
].map((worker) => [worker, { workflow: `.github/workflows/${worker}.lock.yml` }]));

export class WorkQueueError extends Error {
  constructor(code, message) {
    super(`${code}: ${message}`);
    this.code = code;
  }
}

function env(name) {
  return process.env[name] ?? "";
}

/**
 * Runs one CLI command with a JSON request and returns its result. Every
 * command allows one attempt: a Claim completes its Work or cancels it, and the
 * next orchestrator run resubmits.
 */
export function cliRunner(cliPath = join(env("RUNNER_TEMP"), "gh-aw", "actions", "work_queue_cli.cjs")) {
  return (command, request) => {
    const child = spawnSync(process.execPath, [cliPath, command], {
      input: JSON.stringify({ ...request, attempts: { default: 1 } }),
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

/**
 * Every open pull request of the repository. The token goes only to the API of
 * the run's GitHub server, the host check gh-aw's work-queue CLI applies.
 */
export async function openPullRequests(repository, {
  apiUrl = env("GITHUB_API_URL"),
  serverUrl = env("GITHUB_SERVER_URL"),
  token = env("GH_AW_WORK_QUEUE_TOKEN"),
} = {}) {
  const api = URL.canParse(apiUrl) ? new URL(apiUrl) : null;
  const server = URL.canParse(serverUrl) ? new URL(serverUrl) : null;
  // As gh-aw's trustedGitHubAPIURL: HTTPS without credentials, port, query or
  // fragment; the server URL is a bare origin; the API is its host or api.<host>.
  const bare = (url) => url?.protocol === "https:" && !url.username && !url.password && !url.port && !url.search && !url.hash;
  if (!bare(api) || !bare(server) || server.pathname !== "/" || ![server.hostname, `api.${server.hostname}`].includes(api.hostname)) {
    throw new WorkQueueError("api_untrusted", `GITHUB_API_URL ${apiUrl} is not the HTTPS API of ${serverUrl}`);
  }
  const pulls = [];
  for (let page = 1; ; page += 1) {
    const response = await fetch(`${apiUrl}/repos/${repository}/pulls?state=open&per_page=100&page=${page}`, {
      headers: { accept: "application/vnd.github+json", authorization: `Bearer ${token}` },
    });
    if (!response.ok) throw new WorkQueueError("pulls_unavailable", `listing the open pull requests of ${repository} failed with HTTP ${response.status}`);
    const batch = await response.json();
    pulls.push(...batch);
    if (batch.length < 100) return pulls;
  }
}

/**
 * The workflow_dispatch inputs of a Dispatch's worker: the envelope its Work
 * payload recorded, or an error naming why the Dispatch must not launch.
 */
function launchInputs(state, dispatchId, repository) {
  const dispatch = state.dispatches[dispatchId];
  if (!dispatch) throw new WorkQueueError("dispatch_missing", `unknown Dispatch ${dispatchId}`);
  if (!Object.hasOwn(PROFILES, dispatch.worker_profile) || dispatch.workflow !== PROFILES[dispatch.worker_profile].workflow) {
    throw new WorkQueueError("profile_invalid", `Dispatch ${dispatchId} names no SelfCare worker`);
  }
  const payload = state.works[state.claims[dispatch.claims[0]]?.work_id]?.payload;
  if (payload?.campaign !== CAMPAIGN || payload.worker !== dispatch.worker_profile) {
    throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} has no SelfCare Work for ${dispatch.worker_profile}`);
  }
  const inputs = payload.inputs ?? {};
  // Exactly the standard CAO worker dispatch envelope.
  if (Object.keys(inputs).sort().join() !== "central_repo,control_plane_run_url,correlation_id,safe_output_mode,safe_output_repo,target_repo"
    || !Object.values(inputs).every((value) => typeof value === "string")) {
    throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} carries no standard dispatch envelope`);
  }
  const same = (value) => value.toLowerCase() === repository.toLowerCase();
  if (!same(inputs.target_repo) || !same(inputs.central_repo) || !["review", "live"].includes(inputs.safe_output_mode)) {
    throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} targets another repository or mode`);
  }
  return inputs;
}

/** dispatch-next on the default pool (one open Dispatch per worker), then one launch per minted Dispatch. */
function dispatchAndLaunch(cli, { repository, log }) {
  const limit = Object.keys(PROFILES).length;
  const { dispatches = [] } = cli("dispatch-next", {
    parameters: { pool: POOL, max_claims: limit, max_dispatches: limit, concurrency: limit, profiles: PROFILES },
  });
  if (dispatches.length === 0) return [];
  const { state } = cli("read", {});
  return dispatches.map((dispatchId) => {
    let inputs;
    try {
      inputs = launchInputs(state, dispatchId, repository);
    } catch (error) {
      log(`[work-queue] Not launching ${dispatchId}: ${error.message}`);
      cli("launch", { dispatch_id: dispatchId, failed: true });
      return { dispatch_id: dispatchId, launched: false, reason: error.code };
    }
    const launch = cli("launch", { dispatch_id: dispatchId, assignment_input: ASSIGNMENT_INPUT, inputs });
    return { dispatch_id: dispatchId, worker: state.dispatches[dispatchId].worker_profile, launched: launch.launched === true, reason: launch.reason ?? "", run_id: launch.run_id ?? "" };
  });
}

/**
 * Checks the agent's enqueue requests against the orchestrator precompute,
 * submits one Work per accepted worker that has neither pending Work nor an
 * open pull request (the worker's own `skip-if-match` would skip its run), then
 * dispatches and launches the default pool.
 */
export function enqueue(cli, { precompute, items, pulls, repository, serverUrl, runId, runNumber, staged = false, log = console.log }) {
  const requested = items.filter((item) => item?.type === "enqueue_worker").map(({ worker }) => String(worker));
  if (staged) {
    log(`[work-queue] Staged: would enqueue ${requested.join(", ") || "none"}`);
    return { submitted: [], deferred: [], refused: [], failed: [], launches: [], staged: requested };
  }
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

  // Why an accepted worker waits for a later run.
  const busy = new Map();
  for (const { number, body } of pulls) {
    for (const [, worker] of (body ?? "").matchAll(/gh-aw-workflow-id: ([\w.-]+)/g)) busy.set(worker, `open pull request #${number}`);
  }
  for (const work of Object.values(cli("read", {}).state.works)) {
    if (work.pool === POOL && (work.state === "available" || work.state === "claimed")) busy.set(work.worker_profile, "pending Work");
  }

  const summary = { submitted: [], deferred: [], refused: [], failed: [], launches: [] };
  const accepted = new Set();
  const inputs = {
    target_repo: repository,
    safe_output_repo: repository,
    safe_output_mode: "live",
    correlation_id: `${runId}-${runNumber}`,
    central_repo: repository,
    control_plane_run_url: `${serverUrl}/${repository}/actions/runs/${runId}`,
  };
  for (const worker of requested) {
    const entry = (precompute.worker_workflows ?? []).find(({ configured }) => configured === worker);
    let refusal = "";
    if (!Object.hasOwn(PROFILES, worker)) refusal = "unknown worker";
    else if (accepted.has(worker)) refusal = "duplicate request";
    else if (!entry || entry.eligible !== true || entry.policy_enabled !== true) refusal = entry?.skip_reason ?? "worker not eligible";
    else if (entry.max_mode === "review") refusal = "worker max_mode is review";
    if (refusal) {
      summary.refused.push({ worker, reason: refusal });
      continue;
    }
    accepted.add(worker);
    if (busy.has(worker)) {
      summary.deferred.push({ worker, reason: busy.get(worker) });
      continue;
    }
    try {
      cli("submit", {
        work: { payload: { campaign: CAMPAIGN, worker, inputs }, graph_id: `${CAMPAIGN}-${runId}`, node_key: worker, pool: POOL, worker_profile: worker, priority: 3 },
      });
      summary.submitted.push(worker);
    } catch (error) {
      summary.failed.push({ worker, reason: error.message });
    }
  }
  summary.launches = dispatchAndLaunch(cli, { repository, log });
  return summary;
}

export function maintain(cli, { repository, log = console.log }) {
  const maintenance = cli("maintain", { pools: [POOL] });
  return { maintenance, launches: dispatchAndLaunch(cli, { repository, log }) };
}

/** Binds this run to the Dispatch its work_queue_dispatch input names and returns the dispatch ID. */
export function bind(cli, { assignment, worker }) {
  let value;
  try {
    value = JSON.parse(assignment);
  } catch {
    // Reported below with every other malformed assignment.
  }
  if (Object.keys(Object(value)).sort().join() !== "dispatch_id,version" || value.version !== 6
    || typeof value.dispatch_id !== "string" || !/^[A-Za-z0-9_:.-]{1,256}$/.test(value.dispatch_id)) {
    throw new WorkQueueError("assignment_invalid", `${ASSIGNMENT_INPUT} must be {"version":6,"dispatch_id":"…"}`);
  }
  const claim = cli("bind", { dispatch_id: value.dispatch_id }).assignment?.claims?.[0];
  if (!claim || claim.work?.campaign !== CAMPAIGN || claim.work?.worker !== worker) {
    throw new WorkQueueError("assignment_mismatch", `Dispatch ${value.dispatch_id} assigns no open Claim to ${worker}`);
  }
  return value.dispatch_id;
}

/**
 * Records the Dispatch outcome: completed only when the agent, threat detection
 * and safe outputs all succeeded. A run skipped before its agent
 * (pre-activation, CAO admission) fails its Claim, so the Work settles now
 * instead of waiting for maintenance; the next orchestrator run may submit it again.
 */
export function finish(cli, { dispatchId, activated, authorized, agentResult, detectionResult, safeOutputsResult }) {
  const request = { dispatch_id: dispatchId, outcome: "completed" };
  if (![agentResult, detectionResult, safeOutputsResult].every((result) => result === "success")) {
    request.outcome = "failed";
    request.note = Object.entries({ activated, "cao authorized": authorized, agent: agentResult, detection: detectionResult, "safe outputs": safeOutputsResult })
      .map(([name, value]) => `${name} ${value || "unknown"}`).join(", ");
  }
  cli("finish", request);
  return request.outcome;
}

async function main(command) {
  const cli = cliRunner();
  const repository = env("GITHUB_REPOSITORY");
  if (command === "bind") {
    const worker = /\/\.github\/workflows\/([^/@]+)\.lock\.yml@/.exec(env("GITHUB_WORKFLOW_REF"))?.[1] ?? "";
    const dispatchId = bind(cli, { assignment: env("WORK_QUEUE_DISPATCH"), worker });
    appendFileSync(env("GITHUB_OUTPUT"), `dispatch_id=${dispatchId}\n`);
    console.log(`[work-queue] Bound Dispatch ${dispatchId}`);
    return;
  }
  if (command === "finish") {
    const outcome = finish(cli, {
      dispatchId: env("WORK_QUEUE_DISPATCH_ID"),
      activated: env("ACTIVATED"),
      authorized: env("CAO_AUTHORIZED"),
      agentResult: env("AGENT_RESULT"),
      detectionResult: env("DETECTION_RESULT"),
      safeOutputsResult: env("SAFE_OUTPUTS_RESULT"),
    });
    console.log(`[work-queue] Finished Dispatch ${env("WORK_QUEUE_DISPATCH_ID")} as ${outcome}`);
    return;
  }
  let summary;
  if (command === "enqueue") {
    const staged = env("GH_AW_SAFE_OUTPUTS_STAGED") === "true";
    summary = enqueue(cli, {
      precompute: JSON.parse(readFileSync(env("CAO_PRECOMPUTE"), "utf8")),
      items: JSON.parse(readFileSync(env("GH_AW_AGENT_OUTPUT"), "utf8")).items ?? [],
      pulls: staged ? [] : await openPullRequests(repository),
      repository,
      serverUrl: env("GITHUB_SERVER_URL"),
      runId: env("GITHUB_RUN_ID"),
      runNumber: env("GITHUB_RUN_NUMBER"),
      staged,
    });
  } else if (command === "maintain") {
    summary = maintain(cli, { repository });
  } else {
    throw new WorkQueueError("usage", "usage: self-care-work-queue.mjs <enqueue|maintain|bind|finish>");
  }
  appendFileSync(env("GITHUB_STEP_SUMMARY"), `### SelfCare work queue ${command}\n\n\`\`\`json\n${JSON.stringify(summary, null, 2)}\n\`\`\`\n`);
  for (const { worker, reason } of summary.refused ?? []) console.log(`::warning title=SelfCare work queue::refused ${worker}: ${reason}`);
  console.log(JSON.stringify(summary));
  if (summary.failed?.length > 0 || summary.launches.some(({ launched }) => !launched)) process.exitCode = 1;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    await main(process.argv[2]);
  } catch (error) {
    console.error(`::error title=SelfCare work queue::${error.message}`);
    process.exitCode = 1;
  }
}
