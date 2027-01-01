import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import {
  ASSIGNMENT_INPUT,
  WorkQueueError,
  bind,
  enqueue,
  finish,
  maintain,
  queueClient,
  schedule,
} from "../../.github/workflows/shared/work-queue.mjs";
import { condition, interpolate } from "../helpers/actions-runtime/expressions.mjs";
import { root, workflow, workflowsDirectory } from "./workflow-contract.helpers.mjs";

// Workflows run through the control repository's work queue, driven by gh-aw's
// JavaScript work-queue runtime from trusted jobs only.

const DRIVER = "./.cao-work-queue/.github/actions/work-queue";

const REPOSITORY = "githubnext/gh-cao";
const workers = Object.values(JSON.parse(readFileSync(join(root, "self-care/cao.json"), "utf8")).workers).sort();
const LIKEC4 = "likec4-architecture-maintainer";
// The repository-local workflows that queue themselves from their own schedule, with the
// search that skips a run while their earlier pull request is open, if they have one.
const searchGates = {
  [LIKEC4]: 'is:pr is:open "gh-aw-workflow-id: likec4-architecture-maintainer" in:body',
  "wiremap-architecture-maintainer": 'is:pr is:open "gh-aw-workflow-id: wiremap-architecture-maintainer" in:body',
  "dashboard-authoring-corpus": "is:pr is:open label:dashboard-authoring-corpus",
  "java-backend-reimplementation": "is:pr is:open label:java-backend-experiment",
  "docs-explanatory-diagrams": "is:pr is:open label:diagram-generator",
  "multi-device-docs-tester": undefined,
};
const scheduledWorkers = Object.keys(searchGates);
// Every worker of the default pool: the SelfCare workers and the scheduled workflows.
const poolWorkers = [...workers, ...scheduledWorkers];
// The standard dispatch envelope of orchestrator run 77 (run number 5).
const envelope = {
  target_repo: REPOSITORY, safe_output_repo: REPOSITORY, safe_output_mode: "live",
  correlation_id: "77-5", central_repo: REPOSITORY, control_plane_run_url: `https://github.com/${REPOSITORY}/actions/runs/77`,
};
const runContext = { repository: REPOSITORY, serverUrl: "https://github.com", runId: "77", runNumber: "5", pulls: [], log: () => {} };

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
    worker_workflows: workers.map((configured) => ({
      configured, eligible: true, policy_enabled: true, max_mode: "live", skip_reason: null,
    })),
    ...overrides,
  };
}

// A queue client stand-in: records every call and answers from `replies`.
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

test("the enqueue tool names the registered SelfCare workers and the queue profiles add the scheduled workers", async () => {
  const enqueueJob = frontmatter("self-care.md")["safe-outputs"].jobs["enqueue-worker"];
  assert.deepEqual([...enqueueJob.inputs.worker.options].sort(), workers);
  assert.equal(enqueueJob.inputs.worker.type, "choice");
  // gh-aw drops every call past max, which defaults to 1, so one run must be able to request every worker.
  assert.equal(enqueueJob.max, workers.length);
  const collect = parse(workflow("self-care.lock.yml")).jobs.agent.steps.find((step) => step.env?.GH_AW_SAFE_OUTPUTS_CONFIG);
  assert.equal(JSON.parse(collect.env.GH_AW_SAFE_OUTPUTS_CONFIG)["enqueue-worker"].max, workers.length);

  const { cli, calls } = fakeCli();
  await maintain(cli, { repository: REPOSITORY });
  assert.deepEqual(calls, [
    { command: "maintain", request: { pools: ["default"] } },
    {
      command: "dispatch-next",
      request: {
        parameters: {
          pool: "default", max_claims: poolWorkers.length, max_dispatches: poolWorkers.length, concurrency: poolWorkers.length,
          profiles: Object.fromEntries(poolWorkers.map((worker) => [worker, { workflow: `.github/workflows/${worker}.lock.yml` }])),
        },
      },
    },
  ]);
});

test("every SelfCare worker has a cadence limit", () => {
  // Workers have no daily AI credit cap, so one without a limit could restart on every 20-minute run.
  const rules = workflow("self-care.md").match(/Dispatch `self-care-[^.]*? only when no run [^.]*?during the\s+preceding/g);
  assert.deepEqual(rules.flatMap((rule) => rule.match(/self-care-[\w-]+/g)).sort(), workers);
});

test("the orchestrator's agent cannot dispatch and only the enqueue job writes", () => {
  const config = frontmatter("self-care.md");
  assert.equal(config["safe-outputs"]["dispatch-workflow"], undefined);
  assert.deepEqual(config.permissions, { contents: "read", actions: "read", "copilot-requests": "write" });

  const compiled = parse(workflow("self-care.lock.yml"));
  const job = compiled.jobs.enqueue_worker;
  assert.equal(job.needs, "agent");
  assert.match(job.if, /contains\(needs\.agent\.outputs\.output_types, 'enqueue_worker'\)/);
  assert.deepEqual(job.permissions, { actions: "write", contents: "write", "pull-requests": "read" });
  const run = job.steps.find((step) => step.name === "Submit and launch SelfCare workers");
  assert.equal(run.uses, DRIVER);
  assert.equal(run.with.command, "enqueue");
  assert.equal(run.env.GH_AW_WORK_QUEUE_TOKEN, "${{ github.token }}");
  assert.equal(run.env.CAO_PRECOMPUTE, "${{ runner.temp }}/cao-work-queue-precompute/control-precompute.json");
  const precomputeDownload = job.steps.find((step) => step.name === "Download CAO control precompute");
  assert.equal(precomputeDownload.with.name, "cao-control-precompute");
  for (const name of ["agent", "activation", "pre_activation"]) {
    const permissions = compiled.jobs[name].permissions ?? {};
    assert.notEqual(permissions.contents, "write", name);
    assert.notEqual(permissions.actions, "write", name);
  }
});

for (const id of poolWorkers) {
  test(`${id} binds and finishes queue Dispatches outside the agent and still runs directly`, () => {
    const config = frontmatter(`${id}.md`);
    assert.ok(config.imports.includes("shared/work-queue.md"));
    assert.deepEqual(config.on.workflow_dispatch.inputs[ASSIGNMENT_INPUT], { type: "string" });
    assert.equal(config.on.workflow_dispatch.inputs.work_queue_assignment, undefined);

    const compiled = parse(workflow(`${id}.lock.yml`));
    const bindJob = compiled.jobs.work_queue_bind;
    assert.equal(bindJob.needs, "pre_activation");
    assert.deepEqual(bindJob.permissions, { actions: "read", contents: "write" });
    assert.ok(compiled.jobs.activation.needs.includes("work_queue_bind"));
    const bindStep = bindJob.steps.find((step) => step.id === "bind");
    assert.equal(bindStep.uses, DRIVER);
    assert.equal(bindStep.with.command, "bind");
    // A direct run never reaches the driver.
    assert.equal(bindStep.if, "inputs.work_queue_dispatch != ''");
    assert.deepEqual(bindStep.env, { GH_AW_WORK_QUEUE_TOKEN: "${{ github.token }}", WORK_QUEUE_DISPATCH: "${{ inputs.work_queue_dispatch }}" });
    // The safe-outputs job reads the bound Work and Claim for gh-aw's attribution footer.
    assert.equal(bindJob.outputs.work_id, "${{ steps.bind.outputs.work_id }}");
    assert.equal(bindJob.outputs.claim_id, "${{ steps.bind.outputs.claim_id }}");
    assert.ok(compiled.jobs.safe_outputs.needs.includes("work_queue_bind"));
    const publish = compiled.jobs.safe_outputs.steps.find((step) => step.id === "process_safe_outputs");
    assert.equal(publish.env.GH_AW_WORK_QUEUE_WORK_ID, "${{ needs.work_queue_bind.outputs.work_id }}");
    assert.equal(publish.env.GH_AW_WORK_QUEUE_CLAIM_ID, "${{ needs.work_queue_bind.outputs.claim_id }}");

    const finishJob = compiled.jobs.work_queue_finish;
    assert.match(finishJob.if, /always\(\)/);
    assert.deepEqual([...finishJob.needs].sort(), ["agent", "detection", "safe_outputs", "work_queue_bind"]);
    assert.deepEqual(finishJob.permissions, { contents: "write" });
    const finishStep = finishJob.steps.find((step) => step.name === "Finish work queue Dispatch");
    assert.equal(finishStep.if, "env.WORK_QUEUE_DISPATCH_ID != ''");
    assert.equal(finishStep.uses, DRIVER);
    assert.equal(finishStep.with.command, "finish");
    assert.equal(finishStep.env.AGENT_RESULT, "${{ needs.agent.result }}");

    const agentPermissions = compiled.jobs.agent.permissions ?? {};
    assert.notEqual(agentPermissions.contents, "write");
    assert.notEqual(agentPermissions.actions, "write");
    assert.doesNotMatch(JSON.stringify(compiled.jobs.agent), /work-queue\.mjs|GH_AW_WORK_QUEUE_TOKEN/);

    if (!scheduledWorkers.includes(id)) return;
    assert.deepEqual(config.imports, ["shared/work-queue.md", "shared/work-queue-schedule.md"]);
    // The queue launches with the job token, so its runs are dispatched by the Actions bot.
    assert.deepEqual(config.on.bots, ["github-actions[bot]"]);
    // A worker run must not cancel the scheduled run that launched it.
    assert.equal(compiled.concurrency["cancel-in-progress"], false);
    // A scheduled run skips the bind job, so activation and the agent do not run;
    // it enqueues Work instead, which a bot-dispatched run binds and performs.
    assert.match(bindJob.if, /github\.event_name != 'schedule'/);
    const enqueueJob = compiled.jobs.work_queue_enqueue;
    assert.match(enqueueJob.if, /needs\.pre_activation\.outputs\.activated == 'true'/);
    assert.doesNotMatch(enqueueJob.if, /github\.event_name/);
    assert.deepEqual([enqueueJob.needs].flat(), ["pre_activation"]);
    assert.deepEqual(enqueueJob.permissions, { actions: "write", contents: "write" });
    const enqueueSteps = enqueueJob.steps.filter((step) => step.uses);
    assert.deepEqual(enqueueSteps.map((step) => step.if), ["github.event_name == 'schedule'", "github.event_name == 'schedule'"]);
    assert.equal(enqueueSteps[1].uses, DRIVER);
    assert.equal(enqueueSteps[1].with.command, "schedule");
    assert.deepEqual([compiled.jobs.activation.needs].flat().sort(), ["pre_activation", "work_queue_bind", "work_queue_enqueue"]);

    const preActivation = compiled.jobs.pre_activation;
    const search = preActivation.steps.find((step) => step.id === "check_skip_if_match");
    assert.equal(config.on["skip-if-match"], searchGates[id]);
    assert.equal(search?.env.GH_AW_SKIP_QUERY, searchGates[id]);
    assert.equal(/steps\.check_skip_if_match\.outputs\.skip_check_ok == 'true'/.test(preActivation.outputs.activated), search !== undefined);
  });
}

// Runs the emitted conditions of a scheduled worker's jobs for one event and
// returns each job's result and the queue commands its steps would run.
function simulate({ jobs, on }, { event, assignment = "", ref = "refs/heads/main", repository = REPOSITORY, eventRepository = { default_branch: "main" }, actor = "octocat", searchOk = true, binds = true }) {
  const inputs = event === "schedule" ? {} : { work_queue_dispatch: assignment };
  // The queue launches with the assignment alone; only a direct run may set a focus.
  if (event !== "schedule" && assignment === "" && on.workflow_dispatch.inputs.focus) inputs.focus = "architecture";
  const github = { event_name: event, repository, ref, actor, event: { repository: eventRepository }, token: "token-1" };
  const needs = {};
  const commands = [];
  const run = (name, execute = () => ({ result: "success" })) => {
    const satisfied = [jobs[name].needs ?? []].flat().every((need) => needs[need].result === "success");
    const context = { github, inputs, needs, status: satisfied ? "success" : "skipped" };
    if (!condition(jobs[name].if, context)) {
      needs[name] = { result: "skipped", outputs: {} };
      return;
    }
    const env = { WORK_QUEUE_DISPATCH_ID: interpolate(jobs[name].env?.WORK_QUEUE_DISPATCH_ID, context) };
    const stepContext = { ...context, env, status: "success" };
    for (const step of jobs[name].steps) {
      if (step.uses === DRIVER && condition(step.if, stepContext)) commands.push(step.with.command);
    }
    needs[name] = { outputs: {}, ...execute(stepContext) };
  };

  run("pre_activation", (context) => {
    const steps = {
      check_membership: { outputs: { is_team_member: "true" } },
      check_skip_if_match: { outputs: { skip_check_ok: String(searchOk) } },
    };
    const outputs = { activated: String(interpolate(jobs.pre_activation.outputs.activated, { ...context, steps })) };
    const scope = jobs.pre_activation.steps.find((step) => step.name === "Check queued documentation test scope");
    if (!scope || !condition(scope.if, context)) return { result: "success", outputs };
    const { status } = spawnSync("bash", ["-c", scope.run], {
      env: { PATH: process.env.PATH, GITHUB_REPOSITORY: repository, GITHUB_REF: ref, DEFAULT_BRANCH: interpolate(scope.env.DEFAULT_BRANCH, context) },
    });
    return { result: status === 0 ? "success" : "failure", outputs };
  });
  run("work_queue_bind", () => ({ result: assignment !== "" && !binds ? "failure" : "success", outputs: { dispatch_id: assignment !== "" && binds ? "d_1" : "" } }));
  for (const name of ["work_queue_enqueue", "activation", "agent", "detection", "safe_outputs", "work_queue_finish"]) run(name);
  return { commands, results: Object.fromEntries(Object.entries(needs).map(([name, { result }]) => [name, result])) };
}

const BOT = "github-actions[bot]";
const assigned = { event: "workflow_dispatch", actor: BOT, assignment: '{"version":6,"dispatch_id":"d_1"}' };

for (const id of scheduledWorkers) {
  const compiled = parse(workflow(`${id}.lock.yml`));

  test(`${id} queues on its schedule, runs when assigned, and touches the ledger only from the default branch`, () => {
    const scheduled = simulate(compiled, { event: "schedule" });
    assert.deepEqual(scheduled.commands, ["schedule"]);
    assert.equal(scheduled.results.work_queue_bind, "skipped");
    assert.equal(scheduled.results.activation, "skipped");
    assert.equal(scheduled.results.agent, "skipped");

    // An open pull request suppresses the submission; a workflow without that search still submits.
    assert.deepEqual(simulate(compiled, { event: "schedule", searchOk: false }).commands, searchGates[id] ? [] : ["schedule"]);

    const launched = simulate(compiled, assigned);
    assert.deepEqual(launched.commands, ["bind", "finish"]);
    assert.deepEqual([...new Set(Object.values(launched.results))], ["success"]);

    const unbound = simulate(compiled, { ...assigned, binds: false });
    assert.deepEqual(unbound.commands, ["bind"]);
    assert.equal(unbound.results.activation, "skipped");
    assert.equal(unbound.results.agent, "skipped");

    for (const scope of [{ ref: "refs/heads/feature" }, { repository: "octo/fork" }, { eventRepository: {} }]) {
      for (const trigger of [{ event: "schedule" }, assigned]) {
        const refused = simulate(compiled, { ...trigger, ...scope });
        const label = JSON.stringify({ ...trigger, ...scope });
        assert.notEqual(refused.results.pre_activation, "success", label);
        assert.deepEqual(refused.commands, [], label);
        assert.equal(refused.results.agent, "skipped", label);
      }
    }
  });

  test(`${id} keeps its direct manual run off the queue`, () => {
    const direct = simulate(compiled, { event: "workflow_dispatch" });
    assert.deepEqual(direct.commands, []);
    assert.equal(direct.results.agent, "success");

    const defaultBranchOnly = [LIKEC4, "wiremap-architecture-maintainer"].includes(id);
    const feature = simulate(compiled, { event: "workflow_dispatch", ref: "refs/heads/feature" });
    assert.deepEqual(feature.commands, []);
    assert.equal(feature.results.agent, defaultBranchOnly ? "skipped" : "success");

    // The Actions bot is admitted for queue launches, so without an assignment it gets no other branch.
    const bot = simulate(compiled, { event: "workflow_dispatch", actor: BOT, ref: "refs/heads/feature" });
    assert.deepEqual(bot.commands, []);
    assert.equal(bot.results.agent, "skipped");
  });
}

test("every workflow that imports the schedule side of the queue is a tested scheduled worker", () => {
  const importers = readdirSync(workflowsDirectory)
    .filter((name) => name.endsWith(".md") && frontmatter(name)?.imports?.includes?.("shared/work-queue-schedule.md"))
    .map((name) => name.slice(0, -".md".length));
  assert.deepEqual(importers.sort(), [...scheduledWorkers].sort());
});

test("scheduled workers with a manual focus keep it an optional string", () => {
  for (const id of ["dashboard-authoring-corpus", "docs-explanatory-diagrams"]) {
    const { focus } = parse(workflow(`${id}.lock.yml`)).on.workflow_dispatch.inputs;
    assert.equal(focus.type, "string", id);
    assert.equal(focus.required, false, id);
  }
});

test("queue jobs get the gh-aw runtime only through the work-queue action", () => {
  for (const name of ["self-care.md", "shared/work-queue.md", "shared/work-queue-schedule.md"]) {
    assert.doesNotMatch(workflow(name), /github\/gh-aw-actions\//, name);
  }
});

test("the work-queue action forwards every ID that bind writes to GITHUB_OUTPUT", async () => {
  const action = parse(readFileSync(join(root, ".github/actions/work-queue/action.yml"), "utf8"));
  // The bind command writes each member of bind()'s result as one output.
  const { cli } = fakeCli({ bind: { assignment: { claims: [{ claim_id: "c_1", work_id: "w_1", work: { campaign: "self-care", worker: "self-care-glossary" } }] } } });
  const bound = await bind(cli, { assignment: '{"version":6,"dispatch_id":"d_1"}', worker: "self-care-glossary" });
  assert.deepEqual(Object.keys(action.outputs).sort(), Object.keys(bound).sort());
  for (const name of Object.keys(bound)) assert.equal(action.outputs[name].value, `\${{ steps.driver.outputs.${name} }}`);
});

test("each activated SelfCare run maintains the queue after the agent and the enqueue job, whatever their results", () => {
  const job = frontmatter("self-care.md").jobs.work_queue_maintain;
  // After enqueue_worker, so the two never launch the same Dispatch.
  assert.deepEqual(job.needs, ["activation", "agent", "enqueue_worker"]);
  assert.equal(job.if, "${{ !cancelled() && needs.activation.result == 'success' }}");
  assert.deepEqual(job.permissions, { actions: "write", contents: "write" });
  const run = job.steps.at(-1);
  assert.equal(run.uses, DRIVER);
  assert.equal(run.with.command, "maintain");
  assert.equal(run.env.GH_AW_WORK_QUEUE_TOKEN, "${{ github.token }}");
});

// gh-aw runtime modules as github/gh-aw-actions/setup lays them out, recording
// into globalThis.caoQueue what the client asks of them.
const RUNTIME_STUBS = {
  "work_queue.cjs": `
    class WorkQueueError extends Error {
      constructor(code, text) { super(code + ": " + text); this.code = code; this.text = text; }
    }
    const record = globalThis.caoQueue;
    module.exports = {
      LAUNCH_UNVERIFIED: "work_queue_launch_unverified",
      openQueue(options) {
        record.opened = { attempts: options.attempts, actor: options.actor };
        return {
          read: async () => ({ head: "h", state: record.state }),
          submitWork: async (work, { actor }) => { record.calls.push(["submit", actor.role, work]); return { work_ids: ["w_1"] }; },
          dispatchNext: async (parameters, preferred, { actor }) => { record.calls.push(["dispatch-next", actor.role, parameters, preferred]); return { dispatches: ["d_1"] }; },
          launch: async (id, launch, { actor }) => { record.calls.push(["launch", actor.role, id, launch]); return {}; },
          maintain: async ({ runStatus, pools }, { actor }) => {
            record.calls.push(["maintain", actor.role, pools, await runStatus(record.state.dispatches.d_1)]);
            return { released: 1, cancelled: 0, checkpointed: false, warnings: ["w"], extra: true };
          },
          bind: async (id, run, { actor }) => { record.calls.push(["bind", actor.role, id, run]); return { assignment: { claims: [] } }; },
          finish: async () => { throw new WorkQueueError("dispatch_missing", "requested Dispatch does not exist"); },
        };
      },
    };`,
  "work_queue_git_store.cjs": `module.exports = { createGitStore(options) { globalThis.caoQueue.store = options; return { close() { globalThis.caoQueue.closed = true; } }; } };`,
  "work_queue_schema.cjs": `module.exports = { VERSION: 6, DEFAULT_BRANCH: "work-queue" };`,
  "work_queue_projection.cjs": `module.exports = { openClaim: (state, dispatch) => state.claims[dispatch.claims[0]] ?? null };`,
  "work_queue_reconcile.cjs": `module.exports = { abandonedReason: async (github, owner, repo, dispatch) => { globalThis.caoQueue.calls.push(["abandoned", typeof github.request, owner, repo, dispatch]); return "run_terminal"; } };`,
  // The rules of gh-aw v1.5.6's work_queue_host.cjs: an https URL with no
  // credentials, port, query or fragment, a bare server origin (default
  // https://github.com), and an API on the server host or api.<host>.
  "work_queue_host.cjs": `
    const HOST = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*$/;
    function httpsAuthority(raw) {
      if (typeof raw !== "string" || /[\\x00-\\x1f\\x7f?#]/.test(raw) || !/^https:\\/\\//i.test(raw)) return null;
      const rest = raw.slice("https://".length);
      const slash = rest.indexOf("/");
      const authority = slash < 0 ? rest : rest.slice(0, slash);
      const path = slash < 0 ? "" : rest.slice(slash);
      if (/%(?![0-9a-fA-F]{2})/.test(path) || authority === "" || !HOST.test(authority.toLowerCase())) return null;
      return { hostname: authority, path };
    }
    function expectedGitHubHost(serverURL) {
      const server = httpsAuthority(serverURL || "https://github.com");
      if (!server || (server.path !== "" && server.path !== "/")) throw new Error("Work queue requires a valid GITHUB_SERVER_URL");
      return server.hostname.toLowerCase();
    }
    function trustedGitHubAPIURL(serverURL, apiURL) {
      const host = expectedGitHubHost(serverURL);
      const api = httpsAuthority(apiURL);
      if (!api) throw new Error("Work queue requires a valid GITHUB_API_URL");
      const apiHost = api.hostname.toLowerCase();
      return apiHost === host || apiHost === "api." + host;
    }
    module.exports = { expectedGitHubHost, trustedGitHubAPIURL };`,
  "work_queue_dispatcher.cjs": `
    module.exports = {
      async postQueueDispatch(client, destination, inputs) {
        globalThis.caoQueue.calls.push(["post", destination, inputs]);
        if (globalThis.caoQueue.postFails) throw Object.assign(new Error("HTTP 422"), { status: 422 });
        return { workflow_run_id: 900 };
      },
      launchedRunEvidence: async () => ({ runID: "900", revision: "abc" }),
      launchFailureReason: (error) => (error.status === 422 ? "http_4xx" : "transport"),
      readWorkflowRun: async (github, owner, repo, runID) => ({ id: Number(runID), owner, repo }),
      verifyLaunchedRun(run, expected) {
        globalThis.caoQueue.calls.push(["verify", run, expected]);
        if (globalThis.caoQueue.verifyFails) throw Object.assign(new Error("mismatch"), { code: "work_queue_launch_unverified", text: "the workflow run's revision does not match the dispatcher's launch" });
      },
    };`,
};

const queueEnvironment = {
  GITHUB_REPOSITORY: REPOSITORY,
  GITHUB_SERVER_URL: "https://github.com",
  GITHUB_API_URL: "https://api.github.com",
  GH_AW_WORK_QUEUE_TOKEN: "token-1",
  GITHUB_WORKFLOW_REF: `${REPOSITORY}/.github/workflows/self-care.lock.yml@refs/heads/main`,
  GITHUB_RUN_ID: "77",
  GITHUB_RUN_ATTEMPT: "2",
  GITHUB_REF: "refs/heads/main",
  GITHUB_SHA: "abc",
};

function stubRuntime(t, state = { works: {}, claims: {}, dispatches: {} }) {
  const actionsDir = mkdtempSync(join(tmpdir(), "cao-work-queue-"));
  t.after(() => rmSync(actionsDir, { recursive: true, force: true }));
  for (const [name, source] of Object.entries(RUNTIME_STUBS)) writeFileSync(join(actionsDir, name), source);
  globalThis.caoQueue = { calls: [], state };
  t.after(() => delete globalThis.caoQueue);
  return actionsDir;
}

test("the queue client allows one attempt per Work, publishes as this run's role, and reports runtime errors by code", async (t) => {
  const actionsDir = stubRuntime(t);
  const record = globalThis.caoQueue;
  const cli = queueClient({ actionsDir, environment: queueEnvironment });
  assert.deepEqual(await cli("submit", { work: { node_key: "n" } }), { work_ids: ["w_1"] });
  assert.deepEqual(record.store, { remote: REPOSITORY, branch: "work-queue", host: "github.com", token: "token-1" });
  assert.deepEqual(record.opened.attempts, { default: 1, pools: {} });
  assert.deepEqual(record.calls, [["submit", "producer", { node_key: "n" }]]);
  await assert.rejects(
    cli("finish", { dispatch_id: "d_1", outcome: "completed" }),
    (error) => error instanceof WorkQueueError && error.code === "dispatch_missing" && error.message === "dispatch_missing: requested Dispatch does not exist",
  );
  cli.close();
  assert.equal(record.closed, true);

  const untrusted = queueClient({ actionsDir, environment: { ...queueEnvironment, GITHUB_API_URL: "https://attacker.example" } });
  await assert.rejects(untrusted("read", {}), (error) => error.code === "api_untrusted");
  const missing = queueClient({ actionsDir: join(actionsDir, "absent"), environment: queueEnvironment });
  await assert.rejects(missing("read", {}), (error) => error instanceof WorkQueueError && error.code === "runtime_unavailable");
});

test("the queue client launches a reserved Dispatch with its assignment input and records the run or the failure", async (t) => {
  const dispatch = { state: "reserved", workflow: ".github/workflows/self-care-glossary.lock.yml", claims: ["c"] };
  const actionsDir = stubRuntime(t, { works: {}, claims: {}, dispatches: { d_1: dispatch, d_2: { ...dispatch, state: "started" } } });
  const record = globalThis.caoQueue;
  const cli = queueClient({ actionsDir, environment: queueEnvironment });
  const launched = await cli("launch", { dispatch_id: "d_1", assignment_input: ASSIGNMENT_INPUT, inputs: envelope });
  assert.deepEqual(launched, { launched: true, run_id: "900", revision: "abc" });
  assert.deepEqual(record.calls, [
    ["post", { owner: "githubnext", repo: "gh-cao", workflow: dispatch.workflow, ref: "refs/heads/main" }, { ...envelope, [ASSIGNMENT_INPUT]: '{"version":6,"dispatch_id":"d_1"}' }],
    ["launch", "dispatcher", "d_1", { run_id: "900", revision: "abc" }],
  ]);

  record.postFails = true;
  assert.deepEqual(await cli("launch", { dispatch_id: "d_1", assignment_input: ASSIGNMENT_INPUT, inputs: envelope }), { launched: false, reason: "http_4xx" });
  assert.deepEqual(record.calls.at(-1), ["launch", "dispatcher", "d_1", null]);
  assert.deepEqual(await cli("launch", { dispatch_id: "d_2", assignment_input: ASSIGNMENT_INPUT, inputs: envelope }), { launched: false, reason: "not_reserved" });
});

test("the queue client binds only the run the dispatcher recorded launching", async (t) => {
  const dispatch = { state: "started", workflow: ".github/workflows/self-care-glossary.lock.yml", claims: ["c"], launch: { run_id: "76", revision: "abc" } };
  const actionsDir = stubRuntime(t, { works: {}, claims: { c: { work_id: "w" } }, dispatches: { d_1: dispatch, d_2: { ...dispatch, launch: { run_id: "77", revision: "abc" } } } });
  const cli = queueClient({ actionsDir, environment: queueEnvironment });
  await assert.rejects(cli("bind", { dispatch_id: "d_1" }), (error) => error.code === "work_queue_launch_unverified");
  const other = queueClient({ actionsDir, environment: { ...queueEnvironment, GITHUB_SHA: "def" } });
  await assert.rejects(other("bind", { dispatch_id: "d_2" }), (error) => error.code === "work_queue_launch_unverified");
  const record = globalThis.caoQueue;
  const verified = ["verify", { id: 77, owner: "githubnext", repo: "gh-cao" }, { owner: "githubnext", repo: "gh-cao", runID: "77", workflow: dispatch.workflow, revision: "abc" }];
  record.calls.length = 0;
  record.verifyFails = true;
  await assert.rejects(cli("bind", { dispatch_id: "d_2" }), (error) => error.code === "work_queue_launch_unverified");
  assert.deepEqual(record.calls, [verified]);
  record.calls.length = 0;
  record.verifyFails = false;
  assert.deepEqual(await cli("bind", { dispatch_id: "d_2" }), { assignment: { claims: [] } });
  assert.deepEqual(record.calls, [verified, ["bind", "worker", "d_2", { run_id: "77", run_attempt: 2 }]]);
});

test("the queue client dispatches as the dispatcher and maintains as the reconciler with run status from the reconciler module", async (t) => {
  const dispatch = { state: "started", workflow: ".github/workflows/self-care-glossary.lock.yml", claims: ["c"] };
  const actionsDir = stubRuntime(t, { works: {}, claims: {}, dispatches: { d_1: dispatch } });
  const record = globalThis.caoQueue;
  const cli = queueClient({ actionsDir, environment: queueEnvironment });
  const parameters = { pool: "default", max_claims: 2, max_dispatches: 2, concurrency: 2, profiles: { p: {} } };
  assert.deepEqual(await cli("dispatch-next", { parameters }), { dispatches: ["d_1"] });
  assert.deepEqual(await cli("maintain", { pools: ["default"] }), { released: 1, cancelled: 0, checkpointed: false, warnings: ["w"] });
  assert.deepEqual(record.calls, [
    ["dispatch-next", "dispatcher", parameters, []],
    ["abandoned", "function", "githubnext", "gh-cao", dispatch],
    ["maintain", "reconciler", ["default"], "run_terminal"],
  ]);
});

test("open pull requests are read page by page and a failed read is an error", async (t) => {
  const actionsDir = stubRuntime(t);
  const pages = [Array.from({ length: 100 }, (_, index) => ({ number: index + 1, body: "" })), [{ number: 101, body: null }]];
  const urls = [];
  t.mock.method(globalThis, "fetch", async (url, { headers }) => {
    urls.push(url);
    assert.equal(headers.authorization, "Bearer token-1");
    return Response.json(pages[urls.length - 1]);
  });
  const { pulls } = await queueClient({ actionsDir, environment: queueEnvironment })("pulls", {});
  assert.equal(pulls.length, 101);
  assert.equal(pulls.at(-1).number, 101);
  assert.deepEqual(urls, [1, 2].map((page) => `https://api.github.com/repos/${REPOSITORY}/pulls?state=open&per_page=100&page=${page}`));

  t.mock.method(globalThis, "fetch", async () => new Response("{}", { status: 403 }));
  await assert.rejects(
    queueClient({ actionsDir, environment: queueEnvironment })("pulls", {}),
    (error) => error instanceof WorkQueueError && error.code === "pulls_unavailable",
  );
});

test("the queue token is sent only to the HTTPS API of the run's GitHub server", async (t) => {
  const actionsDir = stubRuntime(t);
  const urls = [];
  t.mock.method(globalThis, "fetch", async (url, { headers }) => {
    urls.push(url);
    assert.equal(headers.authorization, "Bearer token-1");
    return Response.json([]);
  });
  const client = (apiUrl, serverUrl) =>
    queueClient({ actionsDir, environment: { ...queueEnvironment, GITHUB_API_URL: apiUrl, GITHUB_SERVER_URL: serverUrl } });
  for (const [apiUrl, serverUrl] of [
    ["https://api.github.com", "https://github.com"],
    ["https://GHE.example.com/api/v3", "https://ghe.example.com"],
    ["https://api.tenant.ghe.com", "https://tenant.ghe.com"],
    // gh-aw reads an unset server URL as https://github.com; Actions always sets it.
    ["https://api.github.com", ""],
  ]) {
    assert.deepEqual(await client(apiUrl, serverUrl)("pulls", {}), { pulls: [] }, `${apiUrl} for ${serverUrl}`);
  }
  for (const [apiUrl, serverUrl] of [
    ["https://attacker.example", "https://github.com"],
    ["https://api.github.com.attacker.example", "https://github.com"],
    ["http://api.github.com", "https://github.com"],
    ["https://user:secret@api.github.com", "https://github.com"],
    ["https://api.github.com:8443", "https://github.com"],
    ["https://ghe.example.com:8443/api/v3", "https://ghe.example.com:8443"],
    ["https://api.github.com?host=attacker.example", "https://github.com"],
    ["https://api.github.com", "https://github.com/octo"],
    ["https://api.github.com", "http://github.com"],
    ["", "https://github.com"],
  ]) {
    await assert.rejects(
      async () => client(apiUrl, serverUrl)("pulls", {}),
      (error) => error instanceof WorkQueueError && error.code === "api_untrusted",
      `${apiUrl} for ${serverUrl}`,
    );
  }
  assert.deepEqual(urls, [
    `https://api.github.com/repos/${REPOSITORY}/pulls?state=open&per_page=100&page=1`,
    `https://GHE.example.com/api/v3/repos/${REPOSITORY}/pulls?state=open&per_page=100&page=1`,
    `https://api.tenant.ghe.com/repos/${REPOSITORY}/pulls?state=open&per_page=100&page=1`,
    `https://api.github.com/repos/${REPOSITORY}/pulls?state=open&per_page=100&page=1`,
  ]);
});

test("enqueue defers workers with pending Work or an open pull request, submits the rest, then launches minted Dispatches", async () => {
  const dispatchId = "d_1";
  const pending = { pool: "default", state: "claimed", worker_profile: "self-care-glossary" };
  const state = {
    works: {
      w_old: pending,
      w_new: {
        pool: "default", state: "claimed", worker_profile: "self-care-docs-maintainer",
        payload: { campaign: "self-care", worker: "self-care-docs-maintainer", inputs: envelope },
      },
    },
    claims: { c_1: { work_id: "w_new" } },
    dispatches: { [dispatchId]: { worker_profile: "self-care-docs-maintainer", workflow: ".github/workflows/self-care-docs-maintainer.lock.yml", claims: ["c_1"] } },
  };
  // Before submission the queue holds only the older glossary Work.
  let reads = 0;
  const { cli, calls } = fakeCli({
    read: () => ({ state: reads++ === 0 ? { works: { w_old: pending }, claims: {}, dispatches: {} } : state }),
    "dispatch-next": { dispatches: [dispatchId] },
    launch: { launched: true, run_id: "900" },
  });
  const marker = (worker) => `Summary.\n\n<!-- gh-aw-workflow-id: ${worker} -->\n`;
  const pulls = [
    { number: 41, body: marker("self-care-server-go-logging") },
    // Another workflow's pull request, one without a body, and a longer ID that only starts like a requested worker.
    { number: 42, body: marker("simulator-realism") },
    { number: 43, body: null },
    { number: 44, body: marker("self-care-docs-maintainer-v2") },
  ];
  const items = [
    { type: "enqueue_worker", worker: "self-care-glossary" },
    { type: "enqueue_worker", worker: "self-care-server-go-logging" },
    { type: "enqueue_worker", worker: "self-care-docs-maintainer" },
    { type: "noop", message: "ignored" },
  ];
  const summary = await enqueue(cli, { precompute: precompute(), items, ...runContext, pulls });

  assert.deepEqual(summary.deferred, [
    { worker: "self-care-glossary", reason: "pending Work" },
    { worker: "self-care-server-go-logging", reason: "open pull request #41" },
  ]);
  assert.deepEqual(summary.submitted, ["self-care-docs-maintainer"]);
  assert.deepEqual(calls.filter(({ command }) => command === "submit").map(({ request }) => request), [{
    work: {
      payload: { campaign: "self-care", worker: "self-care-docs-maintainer", inputs: envelope },
      graph_id: "self-care-77",
      node_key: "self-care-docs-maintainer",
      pool: "default",
      worker_profile: "self-care-docs-maintainer",
      priority: 3,
    },
  }]);
  assert.deepEqual(calls.at(-1), { command: "launch", request: { dispatch_id: dispatchId, assignment_input: "work_queue_dispatch", inputs: envelope } });
  assert.deepEqual(summary.launches, [{ dispatch_id: dispatchId, worker: "self-care-docs-maintainer", launched: true, reason: "", run_id: "900" }]);
});

test("enqueue refuses unknown, duplicate, ineligible, and review-only workers", async () => {
  const workflows = precompute().worker_workflows.map((entry) => {
    if (entry.configured === "self-care-glossary") return { ...entry, eligible: false, skip_reason: "worker workflow disabled" };
    if (entry.configured === "self-care-pages-health") return { ...entry, max_mode: "review" };
    return entry;
  });
  const request = (worker) => ({ type: "enqueue_worker", worker });
  const { cli } = fakeCli({ read: { state: { works: {}, claims: {}, dispatches: {} } } });
  const summary = await enqueue(cli, {
    precompute: precompute({ worker_workflows: workflows }),
    items: [request("self-care-specs-maintainer"), request("self-care-specs-maintainer"), request("evil"), request("docs-explanatory-diagrams"), request("self-care-glossary"), request("self-care-pages-health")],
    ...runContext,
  });
  assert.deepEqual(summary.submitted, ["self-care-specs-maintainer"]);
  assert.deepEqual(summary.refused, [
    { worker: "self-care-specs-maintainer", reason: "duplicate request" },
    { worker: "evil", reason: "unknown worker" },
    { worker: "docs-explanatory-diagrams", reason: "unknown worker" },
    { worker: "self-care-glossary", reason: "worker workflow disabled" },
    { worker: "self-care-pages-health", reason: "worker max_mode is review" },
  ]);
});

test("enqueue writes nothing unless the precompute authorizes a live control-repository target", async () => {
  const items = [{ type: "enqueue_worker", worker: "self-care-glossary" }];
  const review = precompute({ candidate_repositories: [{ full_name: REPOSITORY, safe_output_mode: "review" }] });
  for (const [evidence, code] of [
    [review, "target_not_live"],
    [precompute({ enabled: false }), "precompute_denied"],
    [precompute({ repo_error: "inventory unavailable" }), "precompute_denied"],
    [precompute({ control_role: "worker" }), "precompute_invalid"],
  ]) {
    const { cli, calls } = fakeCli();
    await assert.rejects(enqueue(cli, { precompute: evidence, items, ...runContext }), (error) => error instanceof WorkQueueError && error.code === code);
    assert.deepEqual(calls, []);
  }
  const { cli, calls } = fakeCli();
  assert.deepEqual((await enqueue(cli, { precompute: review, items, ...runContext, staged: true })).staged, ["self-care-glossary"]);
  assert.deepEqual(calls, []);
});

test("a Dispatch whose Work carries no SelfCare envelope for the control repository is recorded as a failed launch", async () => {
  const state = {
    works: { w: { payload: { campaign: "self-care", worker: "self-care-glossary", inputs: { ...envelope, target_repo: "octo/elsewhere" } } } },
    claims: { c: { work_id: "w" } },
    dispatches: { d: { worker_profile: "self-care-glossary", workflow: ".github/workflows/self-care-glossary.lock.yml", claims: ["c"] } },
  };
  const { cli, calls } = fakeCli({ maintain: { released: 1 }, "dispatch-next": { dispatches: ["d"] }, read: { state } });
  const summary = await maintain(cli, { repository: REPOSITORY, log: () => {} });
  assert.deepEqual(calls.at(-1), { command: "launch", request: { dispatch_id: "d", failed: true } });
  assert.deepEqual(summary, { maintenance: { released: 1 }, launches: [{ dispatch_id: "d", launched: false, reason: "payload_invalid" }] });
});

test("a Dispatch missing from state, or whose Claim or Work is missing, is recorded as a failed launch with its reason", async () => {
  const glossary = { worker_profile: "self-care-glossary", workflow: ".github/workflows/self-care-glossary.lock.yml" };
  const state = {
    works: {},
    claims: { c: { work_id: "gone" } },
    dispatches: { "no-claim": { ...glossary, claims: ["absent"] }, "no-work": { ...glossary, claims: ["c"] } },
  };
  const { cli, calls } = fakeCli({ maintain: {}, "dispatch-next": { dispatches: ["absent", "no-claim", "no-work"] }, read: { state } });
  const summary = await maintain(cli, { repository: REPOSITORY, log: () => {} });
  assert.deepEqual(calls.filter(({ command }) => command === "launch").map(({ request }) => request), [
    { dispatch_id: "absent", failed: true },
    { dispatch_id: "no-claim", failed: true },
    { dispatch_id: "no-work", failed: true },
  ]);
  assert.deepEqual(summary.launches, [
    { dispatch_id: "absent", launched: false, reason: "dispatch_missing" },
    { dispatch_id: "no-claim", launched: false, reason: "payload_invalid" },
    { dispatch_id: "no-work", launched: false, reason: "payload_invalid" },
  ]);
});

for (const worker of scheduledWorkers) {
  test(`${worker}'s schedule submits its Work, then launches it with the assignment alone`, async () => {
    const state = {
      works: { w: { pool: "default", state: "claimed", worker_profile: worker, payload: { worker, inputs: {} } } },
      claims: { c: { work_id: "w" } },
      dispatches: { d: { state: "reserved", worker_profile: worker, workflow: `.github/workflows/${worker}.lock.yml`, claims: ["c"] } },
    };
    let reads = 0;
    const { cli, calls } = fakeCli({
      read: () => ({ state: reads++ === 0 ? { works: {}, claims: {}, dispatches: {} } : state }),
      "dispatch-next": { dispatches: ["d"] },
      launch: { launched: true, run_id: "901" },
    });
    const summary = await schedule(cli, { worker, repository: REPOSITORY, runId: "77", log: () => {} });
    assert.deepEqual(calls.map(({ command }) => command), ["read", "submit", "dispatch-next", "read", "launch"]);
    assert.deepEqual(calls[1].request, {
      work: { payload: { worker, inputs: {} }, graph_id: "schedule-77", node_key: worker, pool: "default", worker_profile: worker, priority: 3 },
    });
    assert.deepEqual(calls.at(-1).request, { dispatch_id: "d", assignment_input: "work_queue_dispatch", inputs: {} });
    assert.deepEqual(summary, {
      submitted: [worker], deferred: [], launches: [{ dispatch_id: "d", worker, launched: true, reason: "", run_id: "901" }],
    });
  });
}

test("a schedule defers while the worker's Work is pending and accepts only scheduled workers", async () => {
  for (const state of ["available", "claimed"]) {
    const pending = { works: { w: { pool: "default", state, worker_profile: LIKEC4 } }, claims: {}, dispatches: {} };
    const { cli, calls } = fakeCli({ read: { state: pending } });
    const summary = await schedule(cli, { worker: LIKEC4, repository: REPOSITORY, runId: "77", log: () => {} });
    assert.deepEqual(summary.deferred, [{ worker: LIKEC4, reason: "pending Work" }], state);
    assert.equal(calls.some(({ command }) => command === "submit"), false, state);
  }

  for (const worker of ["self-care-glossary", "evil", ""]) {
    const refused = fakeCli();
    await assert.rejects(
      schedule(refused.cli, { worker, repository: REPOSITORY, runId: "77" }),
      (error) => error instanceof WorkQueueError && error.code === "worker_invalid",
      worker,
    );
    assert.deepEqual(refused.calls, [], worker);
  }
});

test("a scheduled worker's Dispatch whose Work carries inputs or a campaign is recorded as a failed launch", async () => {
  for (const payload of [{ worker: LIKEC4, inputs: { x: "1" } }, { campaign: "self-care", worker: LIKEC4, inputs: {} }, { worker: LIKEC4, inputs: [] }]) {
    const state = {
      works: { w: { payload } },
      claims: { c: { work_id: "w" } },
      dispatches: { d: { state: "reserved", worker_profile: LIKEC4, workflow: `.github/workflows/${LIKEC4}.lock.yml`, claims: ["c"] } },
    };
    const { cli, calls } = fakeCli({ maintain: {}, "dispatch-next": { dispatches: ["d"] }, read: { state } });
    const summary = await maintain(cli, { repository: REPOSITORY, log: () => {} });
    assert.deepEqual(calls.at(-1), { command: "launch", request: { dispatch_id: "d", failed: true } }, JSON.stringify(payload));
    assert.deepEqual(summary.launches, [{ dispatch_id: "d", launched: false, reason: "payload_invalid" }], JSON.stringify(payload));
  }
});

test("maintenance does not launch again a Dispatch this run's enqueue job already launched", async () => {
  const state = {
    works: { w: { payload: { campaign: "self-care", worker: "self-care-glossary", inputs: envelope } } },
    claims: { c: { work_id: "w" } },
    dispatches: { d: { state: "started", worker_profile: "self-care-glossary", workflow: ".github/workflows/self-care-glossary.lock.yml", claims: ["c"] } },
  };
  const { cli, calls } = fakeCli({ maintain: {}, "dispatch-next": { dispatches: ["d"] }, read: { state } });
  const summary = await maintain(cli, { repository: REPOSITORY, log: () => {} });
  assert.deepEqual(summary.launches, []);
  assert.equal(calls.some(({ command }) => command === "launch"), false);
});

test("workers accept only a version 6 assignment and bind only their own Claim", async () => {
  const valid = '{"version":6,"dispatch_id":"d_1"}';
  for (const text of ["", "d_1", "null", '{"version":5,"dispatch_id":"d_1"}', '{"version":6,"dispatch_id":"d 1"}', '{"version":6,"dispatch_id":"d","x":1}']) {
    const { cli, calls } = fakeCli();
    await assert.rejects(bind(cli, { assignment: text, worker: "self-care-glossary" }), /assignment_invalid/, text);
    assert.deepEqual(calls, [], text);
  }
  const assignment = (worker) => ({ assignment: { claims: [{ claim_id: "c_1", work_id: "w_1", work: { campaign: "self-care", worker } }] } });
  const own = fakeCli({ bind: assignment("self-care-glossary") });
  assert.deepEqual(await bind(own.cli, { assignment: valid, worker: "self-care-glossary" }), { dispatch_id: "d_1", work_id: "w_1", claim_id: "c_1" });
  assert.deepEqual(own.calls, [{ command: "bind", request: { dispatch_id: "d_1" } }]);
  // The bound IDs become GITHUB_OUTPUT lines, so a missing or multi-line ID is refused.
  for (const ids of [{ claim_id: "c_1" }, { claim_id: "c_1\nwork_id=w_2", work_id: "w_1" }]) {
    const malformed = fakeCli({ bind: { assignment: { claims: [{ ...ids, work: { campaign: "self-care", worker: "self-care-glossary" } }] } } });
    await assert.rejects(bind(malformed.cli, { assignment: valid, worker: "self-care-glossary" }), /assignment_invalid/, JSON.stringify(ids));
  }
  const other = fakeCli({ bind: assignment("self-care-docs-maintainer") });
  await assert.rejects(bind(other.cli, { assignment: valid, worker: "self-care-glossary" }), /assignment_mismatch/);

  // A scheduled worker's Work names no campaign.
  const scheduled = fakeCli({ bind: { assignment: { claims: [{ claim_id: "c_1", work_id: "w_1", work: { worker: LIKEC4 } }] } } });
  assert.deepEqual(await bind(scheduled.cli, { assignment: valid, worker: LIKEC4 }), { dispatch_id: "d_1", work_id: "w_1", claim_id: "c_1" });
  const campaign = fakeCli({ bind: assignment(LIKEC4) });
  await assert.rejects(bind(campaign.cli, { assignment: valid, worker: LIKEC4 }), /assignment_mismatch/);
  const unknown = fakeCli({ bind: { assignment: { claims: [{ claim_id: "c_1", work_id: "w_1", work: { worker: "evil" } }] } } });
  await assert.rejects(bind(unknown.cli, { assignment: valid, worker: "evil" }), /assignment_mismatch/);
});

test("finish completes the Claim only when the agent, detection, and safe outputs succeeded", async () => {
  const success = { dispatchId: "d_1", activated: "true", authorized: "true", agentResult: "success", detectionResult: "success", safeOutputsResult: "success" };
  const completed = fakeCli();
  assert.equal(await finish(completed.cli, success), "completed");
  assert.deepEqual(completed.calls, [{ command: "finish", request: { dispatch_id: "d_1", outcome: "completed" } }]);
  for (const [field, result] of [["agentResult", "failure"], ["agentResult", "skipped"], ["detectionResult", "failure"], ["safeOutputsResult", "cancelled"]]) {
    assert.equal(await finish(fakeCli().cli, { ...success, [field]: result }), "failed", `${field}=${result}`);
  }
  const skipped = fakeCli();
  assert.equal(await finish(skipped.cli, { ...success, activated: "false", agentResult: "skipped", detectionResult: "skipped", safeOutputsResult: "skipped" }), "failed");
  assert.deepEqual(skipped.calls, [{
    command: "finish",
    request: { dispatch_id: "d_1", outcome: "failed", note: "activated false, cao authorized true, agent skipped, detection skipped, safe outputs skipped" },
  }]);
  // A workflow without CAO admission reports no authorization.
  const unadmitted = fakeCli();
  assert.equal(await finish(unadmitted.cli, { ...success, authorized: "", agentResult: "failure" }), "failed");
  assert.equal(unadmitted.calls[0].request.note, "activated true, agent failure, detection success, safe outputs success");
});
