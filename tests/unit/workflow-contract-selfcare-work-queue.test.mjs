import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import {
  ASSIGNMENT_INPUT,
  SELF_CARE_WORKERS,
  WorkQueueError,
  bind,
  dispatchParameters,
  enqueue,
  finish,
  finishOutcome,
  maintain,
  parseAssignment,
  requestedWorkers,
} from "../../.github/workflows/shared/self-care-work-queue.mjs";
import {
  WORK_QUEUE_SETUP_DESTINATION,
  WORK_QUEUE_SETUP_SHA,
  WORK_QUEUE_SETUP_USES,
} from "../../scripts/gh-aw-work-queue-pin.mjs";
import { root, workflow, workflowsDirectory } from "./workflow-contract.helpers.mjs";

// SelfCare runs its workers through the repository work queue, driven by gh-aw's
// JavaScript work-queue CLI from trusted jobs only.

const REPOSITORY = "githubnext/gh-cao";
const descriptor = JSON.parse(readFileSync(join(root, "self-care/cao.json"), "utf8"));
const workerSources = readdirSync(workflowsDirectory)
  .filter((name) => name.startsWith("self-care-") && name.endsWith(".md"))
  .map((name) => name.slice(0, -3));

function frontmatter(name) {
  return parse(/^---\n([\s\S]*?)\n---/.exec(workflow(name))[1]);
}

function precompute(overrides = {}) {
  return {
    authorized: true,
    control_role: "orchestrator",
    campaign: "self-care",
    enabled: true,
    repo_error: "",
    candidate_repositories: [{ full_name: REPOSITORY, safe_output_mode: "live", archived: false, disabled: false }],
    worker_workflows: SELF_CARE_WORKERS.map((configured) => ({
      configured, eligible: true, policy_enabled: true, max_mode: "live", skip_reason: null,
    })),
    ...overrides,
  };
}

// A queue CLI stand-in: records every call and answers from `replies`.
function fakeCli(replies = {}) {
  const calls = [];
  const cli = (command, request) => {
    calls.push({ command, request });
    const reply = replies[command];
    if (reply instanceof Error) throw reply;
    return typeof reply === "function" ? reply(request) : reply ?? {};
  };
  return { cli, calls };
}

function queueState({ works = {}, dispatches = {}, claims = {} } = {}) {
  return { works, dispatches, claims };
}

const runContext = { repository: REPOSITORY, serverUrl: "https://github.com", runId: "77", runNumber: "5", log: () => {} };

test("the enqueue tool offers exactly the registered SelfCare workers", () => {
  const workers = Object.values(descriptor.workers).sort();
  const enqueueJob = frontmatter("self-care.md")["safe-outputs"].jobs["enqueue-worker"];
  assert.deepEqual([...SELF_CARE_WORKERS].sort(), workers);
  assert.deepEqual([...enqueueJob.inputs.worker.options].sort(), workers);
  assert.equal(enqueueJob.inputs.worker.type, "choice");
  assert.deepEqual(Object.keys(dispatchParameters().profiles).sort(), workers);
  for (const worker of workers) {
    assert.deepEqual(dispatchParameters().profiles[worker], { workflow: `.github/workflows/${worker}.lock.yml` });
  }
});

test("the orchestrator's agent cannot dispatch and only the enqueue job writes", () => {
  const config = frontmatter("self-care.md");
  assert.equal(config["safe-outputs"]["dispatch-workflow"], undefined);
  assert.deepEqual(config.permissions, { contents: "read", actions: "read", "copilot-requests": "write" });

  const compiled = parse(workflow("self-care.lock.yml"));
  const job = compiled.jobs.enqueue_worker;
  assert.equal(job.needs, "agent");
  assert.match(job.if, /contains\(needs\.agent\.outputs\.output_types, 'enqueue_worker'\)/);
  assert.deepEqual(job.permissions, { actions: "write", contents: "write" });
  const run = job.steps.find((step) => step.name === "Submit and launch SelfCare workers");
  assert.equal(run.run, "node .cao-work-queue/.github/workflows/shared/self-care-work-queue.mjs enqueue");
  assert.equal(run.env.GH_AW_WORK_QUEUE_TOKEN, "${{ github.token }}");
  const precomputeDownload = job.steps.find((step) => step.name === "Download CAO control precompute");
  assert.equal(precomputeDownload.with.name, "cao-control-precompute");
  for (const name of ["agent", "activation", "pre_activation"]) {
    const permissions = compiled.jobs[name].permissions ?? {};
    assert.notEqual(permissions.contents, "write", name);
    assert.notEqual(permissions.actions, "write", name);
  }
});

for (const id of workerSources) {
  test(`${id} binds and finishes queue Dispatches outside the agent and still runs directly`, () => {
    const config = frontmatter(`${id}.md`);
    assert.ok(config.imports.includes("shared/self-care-work-queue.md"));
    assert.deepEqual(config.on.workflow_dispatch.inputs[ASSIGNMENT_INPUT], { type: "string" });
    assert.equal(config.on.workflow_dispatch.inputs.work_queue_assignment, undefined);

    const compiled = parse(workflow(`${id}.lock.yml`));
    const bindJob = compiled.jobs.work_queue_bind;
    assert.equal(bindJob.needs, "pre_activation");
    assert.deepEqual(bindJob.permissions, { actions: "read", contents: "write" });
    assert.ok(compiled.jobs.activation.needs.includes("work_queue_bind"));
    const bindStep = bindJob.steps.find((step) => step.id === "bind");
    assert.match(bindStep.run, /if \[ -z "\$WORK_QUEUE_DISPATCH" \]; then[\s\S]*exit 0/);
    assert.equal(bindStep.env.WORK_QUEUE_DISPATCH, "${{ inputs.work_queue_dispatch }}");

    const finishJob = compiled.jobs.work_queue_finish;
    assert.match(finishJob.if, /always\(\)/);
    assert.deepEqual([...finishJob.needs].sort(), ["agent", "detection", "safe_outputs", "work_queue_bind"]);
    assert.deepEqual(finishJob.permissions, { contents: "write" });
    const finishStep = finishJob.steps.find((step) => step.name === "Finish work queue Dispatch");
    assert.equal(finishStep.if, "${{ env.WORK_QUEUE_DISPATCH_ID != '' }}");
    assert.equal(finishStep.env.AGENT_RESULT, "${{ needs.agent.result }}");

    const agentPermissions = compiled.jobs.agent.permissions ?? {};
    assert.notEqual(agentPermissions.contents, "write");
    assert.doesNotMatch(JSON.stringify(compiled.jobs.agent), /self-care-work-queue\.mjs|GH_AW_WORK_QUEUE_TOKEN/);
  });
}

test("every queue CLI use goes through the single pinned gh-aw setup", () => {
  assert.match(WORK_QUEUE_SETUP_SHA, /^[0-9a-f]{40}$/);
  const sources = ["self-care.md", "shared/self-care-work-queue.md", "work-queue.yml"];
  const locks = readdirSync(workflowsDirectory).filter((name) => name.endsWith(".lock.yml"));
  let count = 0;
  for (const name of [...sources, ...locks]) {
    const source = workflow(name);
    for (const match of source.matchAll(/^\s*(?:-\s+)?uses:\s+(github\/gh-aw\/\S+)/gm)) {
      count++;
      assert.equal(match[1], WORK_QUEUE_SETUP_USES, name);
    }
  }
  // The orchestrator, the Work Queue workflow, and two jobs in each worker source and lock.
  assert.equal(count, 1 + 2 + 1 + 1 + 2 * workerSources.length);
  for (const job of Object.values(parse(workflow("self-care-glossary.lock.yml")).jobs)) {
    for (const step of job.steps ?? []) {
      if (step.uses === WORK_QUEUE_SETUP_USES) assert.equal(step.with.destination, WORK_QUEUE_SETUP_DESTINATION);
    }
  }
});

test("the Work Queue workflow recovers and launches the default pool one run at a time", () => {
  const config = parse(workflow("work-queue.yml"));
  assert.deepEqual(config.on.schedule, [{ cron: "11,41 * * * *" }]);
  assert.ok(Object.hasOwn(config.on, "workflow_dispatch"));
  assert.deepEqual(config.permissions, {});
  assert.deepEqual(config.concurrency, { group: "${{ github.workflow }}", "cancel-in-progress": false });
  const job = config.jobs.maintain;
  assert.deepEqual(job.permissions, { actions: "write", contents: "write" });
  const run = job.steps.at(-1);
  assert.equal(run.run, "node .cao-work-queue/.github/workflows/shared/self-care-work-queue.mjs maintain");
  assert.equal(run.env.GH_AW_WORK_QUEUE_TOKEN, "${{ github.token }}");
});

test("enqueue defers workers with pending Work, submits the rest, then launches minted Dispatches", () => {
  const dispatchId = "d_1";
  const state = queueState({
    works: {
      w_old: { pool: "default", state: "claimed", worker_profile: "self-care-glossary" },
      w_new: {
        pool: "default", state: "claimed", worker_profile: "self-care-docs-maintainer",
        payload: {
          campaign: "self-care",
          worker: "self-care-docs-maintainer",
          inputs: {
            target_repo: REPOSITORY, safe_output_repo: REPOSITORY, safe_output_mode: "live",
            correlation_id: "77-5", central_repo: REPOSITORY, control_plane_run_url: `https://github.com/${REPOSITORY}/actions/runs/77`,
          },
        },
      },
    },
    claims: { c_1: { work_id: "w_new" } },
    dispatches: { [dispatchId]: { worker_profile: "self-care-docs-maintainer", workflow: ".github/workflows/self-care-docs-maintainer.lock.yml", claims: ["c_1"] } },
  });
  // Before submission the queue holds only the older glossary Work.
  const before = queueState({ works: { w_old: state.works.w_old } });
  let reads = 0;
  const { cli, calls } = fakeCli({
    read: () => ({ state: reads++ === 0 ? before : state }),
    submit: {},
    "dispatch-next": { dispatches: [dispatchId] },
    launch: { launched: true, run_id: "900" },
  });
  const items = [
    { type: "enqueue_worker", worker: "self-care-glossary" },
    { type: "enqueue_worker", worker: "self-care-docs-maintainer" },
    { type: "noop", message: "ignored" },
  ];
  const summary = enqueue(cli, { precompute: precompute(), items, ...runContext });

  assert.deepEqual(summary.deferred, ["self-care-glossary"]);
  assert.deepEqual(summary.submitted, ["self-care-docs-maintainer"]);
  const submit = calls.find(({ command }) => command === "submit").request;
  assert.deepEqual(submit.work, {
    payload: { campaign: "self-care", worker: "self-care-docs-maintainer", inputs: state.works.w_new.payload.inputs },
    graph_id: "self-care-77",
    node_key: "self-care-docs-maintainer",
    pool: "default",
    worker_profile: "self-care-docs-maintainer",
    priority: 3,
  });
  assert.deepEqual(submit.attempts, { default: 1 });
  const launch = calls.find(({ command }) => command === "launch").request;
  assert.equal(launch.dispatch_id, dispatchId);
  assert.equal(launch.assignment_input, "work_queue_dispatch");
  assert.deepEqual(launch.inputs, state.works.w_new.payload.inputs);
  assert.deepEqual(summary.launches, [{ dispatch_id: dispatchId, worker: "self-care-docs-maintainer", launched: true, reason: "", run_id: "900" }]);
});

test("enqueue refuses unknown, duplicate, ineligible, and review-only workers", () => {
  const workflows = precompute().worker_workflows.map((entry) => {
    if (entry.configured === "self-care-glossary") return { ...entry, eligible: false, skip_reason: "worker workflow disabled" };
    if (entry.configured === "self-care-pages-health") return { ...entry, max_mode: "review" };
    return entry;
  });
  const request = (worker) => ({ type: "enqueue_worker", worker });
  const { accepted, refused } = requestedWorkers(
    precompute({ worker_workflows: workflows }),
    [request("self-care-specs-maintainer"), request("self-care-specs-maintainer"), request("evil"), request("self-care-glossary"), request("self-care-pages-health")],
    REPOSITORY,
  );
  assert.deepEqual(accepted, ["self-care-specs-maintainer"]);
  assert.deepEqual(refused, [
    { worker: "self-care-specs-maintainer", reason: "duplicate request" },
    { worker: "evil", reason: "unknown worker" },
    { worker: "self-care-glossary", reason: "worker workflow disabled" },
    { worker: "self-care-pages-health", reason: "worker max_mode is review" },
  ]);
});

test("enqueue writes nothing unless the precompute authorizes a live control-repository target", () => {
  const items = [{ type: "enqueue_worker", worker: "self-care-glossary" }];
  const review = precompute({ candidate_repositories: [{ full_name: REPOSITORY, safe_output_mode: "review" }] });
  for (const [evidence, code] of [
    [review, "target_not_live"],
    [precompute({ enabled: false }), "precompute_denied"],
    [precompute({ repo_error: "inventory unavailable" }), "precompute_denied"],
    [precompute({ control_role: "worker" }), "precompute_invalid"],
  ]) {
    const { cli, calls } = fakeCli();
    assert.throws(() => enqueue(cli, { precompute: evidence, items, ...runContext }), (error) => error instanceof WorkQueueError && error.code === code);
    assert.deepEqual(calls, []);
  }
  const { cli, calls } = fakeCli();
  assert.deepEqual(enqueue(cli, { precompute: review, items, ...runContext, staged: true }).staged, ["self-care-glossary"]);
  assert.deepEqual(calls, []);
});

test("a Dispatch whose Work carries no SelfCare envelope for the control repository is recorded as a failed launch", () => {
  const inputs = {
    target_repo: "octo/elsewhere", safe_output_repo: "octo/elsewhere", safe_output_mode: "live",
    correlation_id: "1-1", central_repo: REPOSITORY, control_plane_run_url: "x",
  };
  const state = queueState({
    works: { w: { payload: { campaign: "self-care", worker: "self-care-glossary", inputs } } },
    claims: { c: { work_id: "w" } },
    dispatches: { d: { worker_profile: "self-care-glossary", workflow: ".github/workflows/self-care-glossary.lock.yml", claims: ["c"] } },
  });
  const { cli, calls } = fakeCli({ maintain: { released: 1 }, "dispatch-next": { dispatches: ["d"] }, read: { state } });
  const summary = maintain(cli, { repository: REPOSITORY, log: () => {} });
  assert.deepEqual(calls[0], { command: "maintain", request: { pools: ["default"], attempts: { default: 1 } } });
  assert.deepEqual(calls.at(-1), { command: "launch", request: { dispatch_id: "d", failed: true, attempts: { default: 1 } } });
  assert.deepEqual(summary.launches, [{ dispatch_id: "d", launched: false, reason: "payload_invalid" }]);
});

test("workers accept only a version 6 assignment and bind only their own Claim", () => {
  assert.equal(parseAssignment(""), "");
  assert.equal(parseAssignment('{"version":6,"dispatch_id":"d_1"}'), "d_1");
  for (const text of ["d_1", '{"version":5,"dispatch_id":"d_1"}', '{"version":6,"dispatch_id":"d 1"}', '{"version":6,"dispatch_id":"d","x":1}']) {
    assert.throws(() => parseAssignment(text), /assignment_invalid/);
  }
  const assignment = (worker) => ({ assignment: { claims: [{ work: { campaign: "self-care", worker } }] } });
  const direct = fakeCli();
  assert.equal(bind(direct.cli, { assignment: "", worker: "self-care-glossary" }), "");
  assert.deepEqual(direct.calls, []);
  const own = fakeCli({ bind: assignment("self-care-glossary") });
  assert.equal(bind(own.cli, { assignment: '{"version":6,"dispatch_id":"d_1"}', worker: "self-care-glossary" }), "d_1");
  assert.deepEqual(own.calls, [{ command: "bind", request: { dispatch_id: "d_1", attempts: { default: 1 } } }]);
  const other = fakeCli({ bind: assignment("self-care-docs-maintainer") });
  assert.throws(() => bind(other.cli, { assignment: '{"version":6,"dispatch_id":"d_1"}', worker: "self-care-glossary" }), /assignment_mismatch/);
});

test("finish completes the Claim only when the agent, detection, and safe outputs succeeded", () => {
  const success = { agentResult: "success", detectionResult: "success", safeOutputsResult: "success" };
  assert.equal(finishOutcome(success), "completed");
  for (const [field, result] of [["agentResult", "failure"], ["agentResult", "skipped"], ["detectionResult", "failure"], ["safeOutputsResult", "cancelled"]]) {
    assert.equal(finishOutcome({ ...success, [field]: result }), "failed", `${field}=${result}`);
  }
  const { cli, calls } = fakeCli();
  assert.equal(finish(cli, { dispatchId: "d_1", activated: "false", authorized: "true", agentResult: "skipped", detectionResult: "skipped", safeOutputsResult: "skipped" }), "failed");
  assert.deepEqual(calls, [{
    command: "finish",
    request: {
      dispatch_id: "d_1", outcome: "failed", attempts: { default: 1 },
      note: "activated false, cao authorized true, agent skipped, detection skipped, safe outputs skipped",
    },
  }]);
});
