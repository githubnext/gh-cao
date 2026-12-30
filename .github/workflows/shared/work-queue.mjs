#!/usr/bin/env node

// Trusted side of the control repository's work queue: the `default` pool of
// its `work-queue` branch. Deterministic jobs (never the agent job) run this
// module through .github/actions/work-queue to drive gh-aw's JavaScript
// work-queue runtime (work_queue.cjs and its Git ledger store), which
// github/gh-aw-actions/setup copies from the gh-aw release pinned in
// .github/workflows/cao.json.
//
//   enqueue   SelfCare safe-output job: submit one Work per requested worker
//             that has no pending Work and no open pull request, then dispatch
//             and launch the default pool.
//   schedule  A scheduled worker's own scheduled run: submit one Work for it
//             unless it has pending Work, then dispatch and launch the default pool.
//   maintain  SelfCare work_queue_maintain job: release abandoned Dispatches,
//             collect garbage, checkpoint, then dispatch and launch the default pool.
//   bind      Worker job before the agent: bind this run to its Dispatch.
//   finish    Worker job after the agent: record the run's outcome.

import { appendFileSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

const SELF_CARE = "self-care";
const POOL = "default";
/**
 * Worker workflow_dispatch input carrying {version, dispatch_id}. gh-aw
 * reserves `work_queue_assignment` for its native queue, so launches use this name.
 */
export const ASSIGNMENT_INPUT = "work_queue_dispatch";
/**
 * Every worker of the default pool by workflow ID. A campaign worker launches
 * with the CAO dispatch envelope its Work recorded; a scheduled worker enqueues
 * itself from its own schedule and launches with the assignment alone.
 * @type {Record<string, {campaign?: string}>}
 */
const WORKERS = {
  ...Object.fromEntries([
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
  ].map((worker) => [worker, { campaign: SELF_CARE }])),
  "likec4-architecture-maintainer": {},
  "wiremap-architecture-maintainer": {},
  "dashboard-authoring-corpus": {},
  "java-backend-reimplementation": {},
  "docs-explanatory-diagrams": {},
  "multi-device-docs-tester": {},
};
/** Queue profile of every worker of the default pool. */
const PROFILES = Object.fromEntries(Object.keys(WORKERS).map((worker) => [worker, { workflow: `.github/workflows/${worker}.lock.yml` }]));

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
 * The REST client gh-aw's runtime helpers call (Octokit's `request` shape),
 * over fetch with the queue token.
 */
function restClient(apiUrl, token) {
  return {
    async request({ method, url, data, headers, request }) {
      const response = await fetch(`${apiUrl}${url}`, {
        method,
        signal: request?.signal,
        headers: {
          ...headers,
          accept: "application/vnd.github+json",
          authorization: `Bearer ${token}`,
          ...(data === undefined ? {} : { "content-type": "application/json" }),
        },
        body: data === undefined ? undefined : JSON.stringify(data),
      });
      const text = await response.text();
      let body = text;
      try {
        body = text === "" ? undefined : JSON.parse(text);
      } catch {
        // A non-JSON body stays text.
      }
      if (!response.ok) {
        throw Object.assign(new Error(`${method} ${url} failed with HTTP ${response.status}`), { status: response.status, response: { status: response.status, data: body } });
      }
      return { status: response.status, data: body };
    },
  };
}

/** A gh-aw work-queue error (code and text) as a WorkQueueError; any other error under `runtime_failed`. */
function queueFailure(error) {
  if (error instanceof WorkQueueError) return error;
  if (typeof error?.code === "string" && typeof error.text === "string") return new WorkQueueError(error.code, error.text);
  return new WorkQueueError("runtime_failed", error instanceof Error ? error.message : String(error));
}

/** The queue commands, each over an opened runtime (see openRuntime). */
const COMMANDS = {
  async read({ queue }) {
    const { head, state } = await queue.read();
    return { head, state };
  },
  async submit({ queue, as }, { work }) {
    const { work_ids: workIds } = await queue.submitWork(work, as("producer"));
    return { work_ids: workIds };
  },
  async "dispatch-next"({ queue, as }, { parameters }) {
    const { dispatches } = await queue.dispatchNext(parameters, [], as("dispatcher"));
    return { dispatches };
  },
  /**
   * Launches a reserved Dispatch's worker with workflow_dispatch and records
   * the verified run, or records a failed launch (the Dispatch is released).
   */
  async launch(runtime, { dispatch_id: dispatchId, failed = false, assignment_input: assignmentInput, inputs }) {
    const { queue, as, github, owner, repo, ref, version, dispatcher } = runtime;
    const by = as("dispatcher");
    if (failed) {
      await queue.launch(dispatchId, null, by);
      return { launched: false };
    }
    const dispatch = (await queue.read()).state.dispatches[dispatchId];
    if (!dispatch) throw new WorkQueueError("dispatch_missing", `unknown Dispatch ${dispatchId}`);
    if (dispatch.state !== "reserved") {
      await queue.launch(dispatchId, null, by);
      return { launched: false, reason: "not_reserved" };
    }
    const destination = { owner, repo, workflow: dispatch.workflow, ref };
    let launch = null;
    let reason = "";
    try {
      const response = await dispatcher.postQueueDispatch(github, destination, { ...inputs, [assignmentInput]: JSON.stringify({ version, dispatch_id: dispatchId }) });
      const { runID, revision } = await dispatcher.launchedRunEvidence(github, destination, response);
      launch = { run_id: runID, revision };
    } catch (error) {
      reason = dispatcher.launchFailureReason(error);
    }
    await queue.launch(dispatchId, launch, by);
    return launch ? { launched: true, ...launch } : { launched: false, reason };
  },
  /**
   * Proves this run is the run the dispatcher launched for the Dispatch at the
   * recorded revision, binds the Dispatch to it and returns the assignment.
   */
  async bind(runtime, { dispatch_id: dispatchId }) {
    const { queue, as, github, owner, repo, sha, dispatcher, openClaim, launchUnverified } = runtime;
    const worker = as("worker");
    const run = { run_id: worker.actor.run_id, run_attempt: worker.actor.run_attempt };
    const { state } = await queue.read();
    const dispatch = state.dispatches[dispatchId];
    if (dispatch && dispatch.state !== "reserved" && openClaim(state, dispatch)) {
      if (dispatch.launch?.run_id !== run.run_id) {
        throw new WorkQueueError(launchUnverified, "this run is not the run the dispatcher recorded launching");
      }
      const launched = await dispatcher.readWorkflowRun(github, owner, repo, run.run_id);
      dispatcher.verifyLaunchedRun(launched, { owner, repo, runID: run.run_id, workflow: dispatch.workflow, revision: dispatch.launch.revision });
      if (sha !== dispatch.launch.revision) {
        throw new WorkQueueError(launchUnverified, "this job is not running the revision the dispatcher launched");
      }
    }
    const { assignment } = await queue.bind(dispatchId, run, worker);
    return { assignment };
  },
  async finish({ queue, as }, { dispatch_id: dispatchId, outcome, note }) {
    await queue.finish(dispatchId, { outcome, note }, as("worker"));
    return {};
  },
  /** Releases Dispatches whose runs ended without finishing, collects garbage and checkpoints. */
  async maintain({ queue, as, github, owner, repo, abandonedReason }, { pools }) {
    const { released, cancelled, checkpointed, warnings } = await queue.maintain({ runStatus: (dispatch) => abandonedReason(github, owner, repo, dispatch), pools }, as("reconciler"));
    return { released, cancelled, checkpointed, warnings };
  },
  /** Every open pull request of the repository. */
  async pulls({ github, owner, repo }) {
    const pulls = [];
    for (let page = 1; ; page += 1) {
      let batch;
      try {
        ({ data: batch } = await github.request({ method: "GET", url: `/repos/${owner}/${repo}/pulls?state=open&per_page=100&page=${page}` }));
      } catch (error) {
        throw new WorkQueueError("pulls_unavailable", `listing the open pull requests of ${owner}/${repo} failed: ${error.message}`);
      }
      pulls.push(...batch);
      if (batch.length < 100) return { pulls };
    }
  },
};

/**
 * Opens the work-queue branch through gh-aw's runtime modules in actionsDir.
 * Every command allows one attempt: a Claim completes its Work or cancels it,
 * and the next orchestrator or scheduled run resubmits.
 */
function openRuntime(actionsDir, environment) {
  const load = (name) => {
    try {
      return createRequire(import.meta.url)(join(actionsDir, `${name}.cjs`));
    } catch (error) {
      throw new WorkQueueError("runtime_unavailable", `gh-aw work-queue module ${name}.cjs did not load from ${actionsDir}: ${error.message}`);
    }
  };
  const { openQueue, LAUNCH_UNVERIFIED: launchUnverified } = load("work_queue");
  const { createGitStore } = load("work_queue_git_store");
  const { VERSION: version, DEFAULT_BRANCH: branch } = load("work_queue_schema");
  const { openClaim } = load("work_queue_projection");
  const { abandonedReason } = load("work_queue_reconcile");
  const dispatcher = load("work_queue_dispatcher");
  const { expectedGitHubHost, trustedGitHubAPIURL } = load("work_queue_host");

  const repository = environment.GITHUB_REPOSITORY ?? "";
  const [owner = "", repo = ""] = repository.split("/");
  const apiUrl = environment.GITHUB_API_URL ?? "";
  const serverUrl = environment.GITHUB_SERVER_URL ?? "";
  // Queue and API credentials go only to the run's GitHub host.
  let host = "";
  try {
    if (trustedGitHubAPIURL(serverUrl, apiUrl)) host = expectedGitHubHost(serverUrl);
  } catch {
    // Reported below with an API of another host.
  }
  if (!host) throw new WorkQueueError("api_untrusted", `GITHUB_API_URL ${apiUrl} is not the HTTPS API of ${serverUrl}`);
  const token = environment.GH_AW_WORK_QUEUE_TOKEN ?? "";
  // As gh-aw's runtime: the publishing actor is this job's repository, workflow and run.
  const actor = { repository, run_id: environment.GITHUB_RUN_ID ?? "", run_attempt: Number(environment.GITHUB_RUN_ATTEMPT) };
  const prefix = `${repository}/`;
  const ref = environment.GITHUB_WORKFLOW_REF ?? "";
  if (ref.toLowerCase().startsWith(prefix.toLowerCase())) actor.workflow = ref.slice(prefix.length).split("@")[0];

  const store = createGitStore({ remote: repository, branch, host, token });
  const queue = openQueue({ store, repository, branch, actor: { ...actor, role: "observer" }, attempts: { default: 1, pools: {} } });
  return {
    queue,
    as: (role) => ({ actor: { ...actor, role } }),
    github: restClient(apiUrl, token),
    owner,
    repo,
    ref: environment.GITHUB_REF ?? "",
    sha: environment.GITHUB_SHA ?? "",
    version,
    dispatcher,
    openClaim,
    abandonedReason,
    launchUnverified,
    close: () => store.close(),
  };
}

/**
 * The queue client `(command, request) => Promise<result>` over gh-aw's
 * work-queue runtime, which github/gh-aw-actions/setup copies to
 * RUNNER_TEMP/gh-aw/actions. The runtime opens on the first command; close()
 * removes its temporary Git repository.
 */
export function queueClient({ actionsDir = join(env("RUNNER_TEMP"), "gh-aw", "actions"), environment = process.env } = {}) {
  let runtime = null;
  const cli = async (command, request) => {
    if (!Object.hasOwn(COMMANDS, command)) throw new WorkQueueError("usage", `unknown queue command ${command}`);
    try {
      runtime ??= openRuntime(actionsDir, environment);
      return await COMMANDS[command](runtime, request);
    } catch (error) {
      throw queueFailure(error);
    }
  };
  cli.close = () => {
    runtime?.close();
    runtime = null;
  };
  return cli;
}

/**
 * The workflow_dispatch inputs of a Dispatch's worker: none for a scheduled
 * worker, the envelope its Work payload recorded for a campaign worker, or an
 * error naming why the Dispatch must not launch.
 */
function launchInputs(state, dispatchId, repository) {
  const dispatch = state.dispatches[dispatchId];
  if (!dispatch) throw new WorkQueueError("dispatch_missing", `unknown Dispatch ${dispatchId}`);
  const worker = dispatch.worker_profile;
  if (!Object.hasOwn(PROFILES, worker) || dispatch.workflow !== PROFILES[worker].workflow) {
    throw new WorkQueueError("profile_invalid", `Dispatch ${dispatchId} names no queue worker`);
  }
  const { campaign } = WORKERS[worker];
  const payload = state.works[state.claims[dispatch.claims[0]]?.work_id]?.payload;
  if (!payload || payload.worker !== worker || payload.campaign !== campaign) {
    throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} has no Work for ${worker}`);
  }
  if (campaign === undefined) {
    if (payload.inputs !== undefined && JSON.stringify(payload.inputs) !== "{}") {
      throw new WorkQueueError("payload_invalid", `Dispatch ${dispatchId} carries inputs for scheduled worker ${worker}`);
    }
    return {};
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

/**
 * dispatch-next on the default pool (one open Dispatch per worker), then one
 * launch per minted Dispatch that is still reserved. A repeated dispatch-next
 * (same run, role and parameters) returns the Dispatches the first one minted;
 * the earlier job of this run already launched those.
 */
async function dispatchAndLaunch(cli, { repository, log }) {
  const limit = Object.keys(WORKERS).length;
  const { dispatches = [] } = await cli("dispatch-next", {
    parameters: { pool: POOL, max_claims: limit, max_dispatches: limit, concurrency: limit, profiles: PROFILES },
  });
  if (dispatches.length === 0) return [];
  const { state } = await cli("read", {});
  const launches = [];
  for (const dispatchId of dispatches) {
    const current = state.dispatches[dispatchId]?.state;
    if (current !== undefined && current !== "reserved") {
      log(`[work-queue] ${dispatchId} is already ${current}; not launching it again`);
      continue;
    }
    let inputs;
    try {
      inputs = launchInputs(state, dispatchId, repository);
    } catch (error) {
      log(`[work-queue] Not launching ${dispatchId}: ${error.message}`);
      await cli("launch", { dispatch_id: dispatchId, failed: true });
      launches.push({ dispatch_id: dispatchId, launched: false, reason: error.code });
      continue;
    }
    const launch = await cli("launch", { dispatch_id: dispatchId, assignment_input: ASSIGNMENT_INPUT, inputs });
    launches.push({ dispatch_id: dispatchId, worker: state.dispatches[dispatchId].worker_profile, launched: launch.launched === true, reason: launch.reason ?? "", run_id: launch.run_id ?? "" });
  }
  return launches;
}

/**
 * Checks the agent's enqueue requests against the orchestrator precompute,
 * submits one Work per accepted worker that has neither pending Work nor an
 * open pull request (the worker's own `skip-if-match` would skip its run), then
 * dispatches and launches the default pool.
 */
export async function enqueue(cli, { precompute, items, pulls, repository, serverUrl, runId, runNumber, staged = false, log = console.log }) {
  const requested = items.filter((item) => item?.type === "enqueue_worker").map(({ worker }) => String(worker));
  if (staged) {
    log(`[work-queue] Staged: would enqueue ${requested.join(", ") || "none"}`);
    return { submitted: [], deferred: [], refused: [], failed: [], launches: [], staged: requested };
  }
  if (precompute?.control_role !== "orchestrator" || precompute.campaign !== SELF_CARE) {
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
  for (const worker of await pendingWorkers(cli)) busy.set(worker, "pending Work");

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
    if (!Object.hasOwn(WORKERS, worker) || WORKERS[worker].campaign !== SELF_CARE) refusal = "unknown worker";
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
      await cli("submit", {
        work: { payload: { campaign: SELF_CARE, worker, inputs }, graph_id: `${SELF_CARE}-${runId}`, node_key: worker, pool: POOL, worker_profile: worker, priority: 3 },
      });
      summary.submitted.push(worker);
    } catch (error) {
      summary.failed.push({ worker, reason: error.message });
    }
  }
  summary.launches = await dispatchAndLaunch(cli, { repository, log });
  return summary;
}

/** Workers of the default pool with available or claimed Work. */
async function pendingWorkers(cli) {
  const pending = new Set();
  for (const work of Object.values((await cli("read", {})).state.works)) {
    if (work.pool === POOL && (work.state === "available" || work.state === "claimed")) pending.add(work.worker_profile);
  }
  return pending;
}

/**
 * A scheduled worker's own scheduled run: submits one Work for it unless its
 * earlier Work is still pending, then dispatches and launches the default pool.
 */
export async function schedule(cli, { worker, repository, runId, log = console.log }) {
  if (!Object.hasOwn(WORKERS, worker) || WORKERS[worker].campaign !== undefined) {
    throw new WorkQueueError("worker_invalid", `${worker} is not a scheduled queue worker`);
  }
  const summary = { submitted: [], deferred: [], launches: [] };
  if ((await pendingWorkers(cli)).has(worker)) {
    summary.deferred.push({ worker, reason: "pending Work" });
  } else {
    await cli("submit", {
      work: { payload: { worker, inputs: {} }, graph_id: `schedule-${runId}`, node_key: worker, pool: POOL, worker_profile: worker, priority: 3 },
    });
    summary.submitted.push(worker);
  }
  summary.launches = await dispatchAndLaunch(cli, { repository, log });
  return summary;
}

export async function maintain(cli, { repository, log = console.log }) {
  const maintenance = await cli("maintain", { pools: [POOL] });
  for (const warning of maintenance.warnings ?? []) log(`::warning title=CAO work queue::${warning}`);
  return { maintenance, launches: await dispatchAndLaunch(cli, { repository, log }) };
}

/** A queue identifier this driver accepts as input and writes to GITHUB_OUTPUT. */
const QUEUE_ID = /^[A-Za-z0-9_:.-]{1,256}$/;

/** Binds this run to the Dispatch its work_queue_dispatch input names and returns the Dispatch, Work and Claim IDs. */
export async function bind(cli, { assignment, worker }) {
  let value;
  try {
    value = JSON.parse(assignment);
  } catch {
    // Reported below with every other malformed assignment.
  }
  if (Object.keys(Object(value)).sort().join() !== "dispatch_id,version" || value.version !== 6
    || typeof value.dispatch_id !== "string" || !QUEUE_ID.test(value.dispatch_id)) {
    throw new WorkQueueError("assignment_invalid", `${ASSIGNMENT_INPUT} must be {"version":6,"dispatch_id":"…"}`);
  }
  const claim = (await cli("bind", { dispatch_id: value.dispatch_id })).assignment?.claims?.[0];
  if (!claim || !Object.hasOwn(WORKERS, worker) || claim.work?.worker !== worker || claim.work?.campaign !== WORKERS[worker].campaign) {
    throw new WorkQueueError("assignment_mismatch", `Dispatch ${value.dispatch_id} assigns no open Claim to ${worker}`);
  }
  if (![claim.work_id, claim.claim_id].every((id) => typeof id === "string" && QUEUE_ID.test(id))) {
    throw new WorkQueueError("assignment_invalid", `Dispatch ${value.dispatch_id} assigns a Claim without valid Work and Claim IDs`);
  }
  return { dispatch_id: value.dispatch_id, work_id: claim.work_id, claim_id: claim.claim_id };
}

/**
 * Records the Dispatch outcome: completed only when the agent, threat detection
 * and safe outputs all succeeded. A run skipped before its agent
 * (pre-activation, CAO admission) fails its Claim, so the Work settles now
 * instead of waiting for maintenance; the next orchestrator or scheduled run may submit it again.
 */
export async function finish(cli, { dispatchId, activated, authorized, agentResult, detectionResult, safeOutputsResult }) {
  const request = { dispatch_id: dispatchId, outcome: "completed" };
  if (![agentResult, detectionResult, safeOutputsResult].every((result) => result === "success")) {
    request.outcome = "failed";
    // A workflow without CAO admission has no authorized output.
    request.note = Object.entries({ activated, ...(authorized ? { "cao authorized": authorized } : {}), agent: agentResult, detection: detectionResult, "safe outputs": safeOutputsResult })
      .map(([name, value]) => `${name} ${value || "unknown"}`).join(", ");
  }
  await cli("finish", request);
  return request.outcome;
}

async function main(command, cli) {
  const repository = env("GITHUB_REPOSITORY");
  const worker = /\/\.github\/workflows\/([^/@]+)\.lock\.yml@/.exec(env("GITHUB_WORKFLOW_REF"))?.[1] ?? "";
  if (command === "bind") {
    const bound = await bind(cli, { assignment: env("WORK_QUEUE_DISPATCH"), worker });
    appendFileSync(env("GITHUB_OUTPUT"), Object.entries(bound).map(([name, value]) => `${name}=${value}\n`).join(""));
    console.log(`[work-queue] Bound Dispatch ${bound.dispatch_id}`);
    return;
  }
  if (command === "finish") {
    const outcome = await finish(cli, {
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
    summary = await enqueue(cli, {
      precompute: JSON.parse(readFileSync(env("CAO_PRECOMPUTE"), "utf8")),
      items: JSON.parse(readFileSync(env("GH_AW_AGENT_OUTPUT"), "utf8")).items ?? [],
      pulls: staged ? [] : (await cli("pulls", {})).pulls,
      repository,
      serverUrl: env("GITHUB_SERVER_URL"),
      runId: env("GITHUB_RUN_ID"),
      runNumber: env("GITHUB_RUN_NUMBER"),
      staged,
    });
  } else if (command === "schedule") {
    summary = await schedule(cli, { worker, repository, runId: env("GITHUB_RUN_ID") });
  } else if (command === "maintain") {
    summary = await maintain(cli, { repository });
  } else {
    throw new WorkQueueError("usage", "usage: work-queue.mjs <enqueue|schedule|maintain|bind|finish>");
  }
  appendFileSync(env("GITHUB_STEP_SUMMARY"), `### CAO work queue ${command}\n\n\`\`\`json\n${JSON.stringify(summary, null, 2)}\n\`\`\`\n`);
  for (const { worker, reason } of summary.refused ?? []) console.log(`::warning title=CAO work queue::refused ${worker}: ${reason}`);
  console.log(JSON.stringify(summary));
  if (summary.failed?.length > 0 || summary.launches.some(({ launched }) => !launched)) process.exitCode = 1;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const cli = queueClient();
  try {
    await main(process.argv[2], cli);
  } catch (error) {
    console.error(`::error title=CAO work queue::${error.message}`);
    process.exitCode = 1;
  } finally {
    cli.close();
  }
}
