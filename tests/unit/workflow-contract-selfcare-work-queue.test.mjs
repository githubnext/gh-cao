import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import {
  ASSIGNMENT_INPUT,
  WorkQueueError,
  bind,
  cliRunner,
  enqueue,
  finish,
  maintain,
  openPullRequests,
} from "../../.github/workflows/shared/self-care-work-queue.mjs";
import { root, workflow } from "./workflow-contract.helpers.mjs";

// SelfCare runs its workers through the repository work queue, driven by gh-aw's
// JavaScript work-queue CLI from trusted jobs only.

const REPOSITORY = "githubnext/gh-cao";
const workers = Object.values(JSON.parse(readFileSync(join(root, "self-care/cao.json"), "utf8")).workers).sort();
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

test("the enqueue tool and the queue profiles name exactly the registered SelfCare workers", () => {
  const enqueueJob = frontmatter("self-care.md")["safe-outputs"].jobs["enqueue-worker"];
  assert.deepEqual([...enqueueJob.inputs.worker.options].sort(), workers);
  assert.equal(enqueueJob.inputs.worker.type, "choice");

  const { cli, calls } = fakeCli();
  maintain(cli, { repository: REPOSITORY });
  assert.deepEqual(calls, [
    { command: "maintain", request: { pools: ["default"] } },
    {
      command: "dispatch-next",
      request: {
        parameters: {
          pool: "default", max_claims: workers.length, max_dispatches: workers.length, concurrency: workers.length,
          profiles: Object.fromEntries(workers.map((worker) => [worker, { workflow: `.github/workflows/${worker}.lock.yml` }])),
        },
      },
    },
  ]);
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

for (const id of workers) {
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
    // A direct run never reaches the driver.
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

test("the queue CLI comes from the gh-aw release pinned in cao.json", () => {
  const version = JSON.parse(workflow("cao.json"))["gh-aw-version"];
  const counts = { "self-care.md": 2, "shared/self-care-work-queue.md": 2 };
  for (const [name, count] of Object.entries(counts)) {
    const uses = [...workflow(name).matchAll(/^\s*(?:-\s+)?uses:\s+(github\/gh-aw\S*)/gm)].map((match) => match[1]);
    assert.deepEqual(uses, Array(count).fill(`github/gh-aw-actions/setup@${version}`), name);
  }
});

test("each activated SelfCare run maintains the queue after the agent, whatever its result", () => {
  const job = frontmatter("self-care.md").jobs.work_queue_maintain;
  assert.deepEqual(job.needs, ["activation", "agent"]);
  assert.equal(job.if, "${{ !cancelled() && needs.activation.result == 'success' }}");
  assert.deepEqual(job.permissions, { actions: "write", contents: "write" });
  const run = job.steps.at(-1);
  assert.equal(run.run, "node .cao-work-queue/.github/workflows/shared/self-care-work-queue.mjs maintain");
  assert.equal(run.env.GH_AW_WORK_QUEUE_TOKEN, "${{ github.token }}");
});

test("every queue command allows one attempt and reports a CLI failure by its code", (t) => {
  const directory = mkdtempSync(join(tmpdir(), "self-care-work-queue-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const stub = join(directory, "cli.cjs");
  // Echoes its command and request; `finish` answers like a failed queue command.
  writeFileSync(stub, `
    const request = JSON.parse(require("node:fs").readFileSync(0, "utf8"));
    const command = process.argv[2];
    const failed = command === "finish";
    console.log(JSON.stringify(failed
      ? { ok: false, error: { code: "dispatch_missing", message: "dispatch_missing: requested Dispatch does not exist" } }
      : { ok: true, result: { command, request } }));
    process.exitCode = failed ? 1 : 0;
  `);
  const cli = cliRunner(stub);
  assert.deepEqual(cli("read", {}), { command: "read", request: { attempts: { default: 1 } } });
  assert.deepEqual(cli("bind", { dispatch_id: "d_1" }), { command: "bind", request: { dispatch_id: "d_1", attempts: { default: 1 } } });
  assert.throws(
    () => cli("finish", { dispatch_id: "d_1", outcome: "completed" }),
    (error) => error instanceof WorkQueueError && error.code === "dispatch_missing" && error.message === "dispatch_missing: requested Dispatch does not exist",
  );
});

test("open pull requests are read page by page and a failed read is an error", async (t) => {
  const pages = [Array.from({ length: 100 }, (_, index) => ({ number: index + 1, body: "" })), [{ number: 101, body: null }]];
  const urls = [];
  t.mock.method(globalThis, "fetch", async (url, { headers }) => {
    urls.push(url);
    assert.equal(headers.authorization, "Bearer token-1");
    return Response.json(pages[urls.length - 1]);
  });
  const github = { apiUrl: "https://api.github.com", serverUrl: "https://github.com", token: "token-1" };
  const pulls = await openPullRequests(REPOSITORY, github);
  assert.equal(pulls.length, 101);
  assert.equal(pulls.at(-1).number, 101);
  assert.deepEqual(urls, [1, 2].map((page) => `https://api.github.com/repos/${REPOSITORY}/pulls?state=open&per_page=100&page=${page}`));

  t.mock.method(globalThis, "fetch", async () => new Response("{}", { status: 403 }));
  await assert.rejects(openPullRequests(REPOSITORY, github), (error) => error instanceof WorkQueueError && error.code === "pulls_unavailable");
});

test("the queue token is sent only to the HTTPS API of the run's GitHub server", async (t) => {
  const urls = [];
  t.mock.method(globalThis, "fetch", async (url) => {
    urls.push(url);
    return Response.json([]);
  });
  for (const [apiUrl, serverUrl] of [
    ["https://api.github.com", "https://github.com"],
    ["https://GHE.example.com/api/v3", "https://ghe.example.com"],
    ["https://api.tenant.ghe.com", "https://tenant.ghe.com"],
  ]) {
    assert.deepEqual(await openPullRequests(REPOSITORY, { apiUrl, serverUrl, token: "token-1" }), [], apiUrl);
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
    ["", "https://github.com"],
    ["https://api.github.com", ""],
  ]) {
    await assert.rejects(
      openPullRequests(REPOSITORY, { apiUrl, serverUrl, token: "token-1" }),
      (error) => error instanceof WorkQueueError && error.code === "api_untrusted",
      `${apiUrl} for ${serverUrl}`,
    );
  }
  assert.equal(urls.length, 3);
});

test("enqueue defers workers with pending Work or an open pull request, submits the rest, then launches minted Dispatches", () => {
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
  const summary = enqueue(cli, { precompute: precompute(), items, ...runContext, pulls });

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

test("enqueue refuses unknown, duplicate, ineligible, and review-only workers", () => {
  const workflows = precompute().worker_workflows.map((entry) => {
    if (entry.configured === "self-care-glossary") return { ...entry, eligible: false, skip_reason: "worker workflow disabled" };
    if (entry.configured === "self-care-pages-health") return { ...entry, max_mode: "review" };
    return entry;
  });
  const request = (worker) => ({ type: "enqueue_worker", worker });
  const { cli } = fakeCli({ read: { state: { works: {}, claims: {}, dispatches: {} } } });
  const summary = enqueue(cli, {
    precompute: precompute({ worker_workflows: workflows }),
    items: [request("self-care-specs-maintainer"), request("self-care-specs-maintainer"), request("evil"), request("self-care-glossary"), request("self-care-pages-health")],
    ...runContext,
  });
  assert.deepEqual(summary.submitted, ["self-care-specs-maintainer"]);
  assert.deepEqual(summary.refused, [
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
  const state = {
    works: { w: { payload: { campaign: "self-care", worker: "self-care-glossary", inputs: { ...envelope, target_repo: "octo/elsewhere" } } } },
    claims: { c: { work_id: "w" } },
    dispatches: { d: { worker_profile: "self-care-glossary", workflow: ".github/workflows/self-care-glossary.lock.yml", claims: ["c"] } },
  };
  const { cli, calls } = fakeCli({ maintain: { released: 1 }, "dispatch-next": { dispatches: ["d"] }, read: { state } });
  const summary = maintain(cli, { repository: REPOSITORY, log: () => {} });
  assert.deepEqual(calls.at(-1), { command: "launch", request: { dispatch_id: "d", failed: true } });
  assert.deepEqual(summary, { maintenance: { released: 1 }, launches: [{ dispatch_id: "d", launched: false, reason: "payload_invalid" }] });
});

test("a Dispatch missing from state, or whose Claim or Work is missing, is recorded as a failed launch with its reason", () => {
  const glossary = { worker_profile: "self-care-glossary", workflow: ".github/workflows/self-care-glossary.lock.yml" };
  const state = {
    works: {},
    claims: { c: { work_id: "gone" } },
    dispatches: { "no-claim": { ...glossary, claims: ["absent"] }, "no-work": { ...glossary, claims: ["c"] } },
  };
  const { cli, calls } = fakeCli({ maintain: {}, "dispatch-next": { dispatches: ["absent", "no-claim", "no-work"] }, read: { state } });
  const summary = maintain(cli, { repository: REPOSITORY, log: () => {} });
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

test("workers accept only a version 6 assignment and bind only their own Claim", () => {
  const valid = '{"version":6,"dispatch_id":"d_1"}';
  for (const text of ["", "d_1", "null", '{"version":5,"dispatch_id":"d_1"}', '{"version":6,"dispatch_id":"d 1"}', '{"version":6,"dispatch_id":"d","x":1}']) {
    const { cli, calls } = fakeCli();
    assert.throws(() => bind(cli, { assignment: text, worker: "self-care-glossary" }), /assignment_invalid/, text);
    assert.deepEqual(calls, [], text);
  }
  const assignment = (worker) => ({ assignment: { claims: [{ work: { campaign: "self-care", worker } }] } });
  const own = fakeCli({ bind: assignment("self-care-glossary") });
  assert.equal(bind(own.cli, { assignment: valid, worker: "self-care-glossary" }), "d_1");
  assert.deepEqual(own.calls, [{ command: "bind", request: { dispatch_id: "d_1" } }]);
  const other = fakeCli({ bind: assignment("self-care-docs-maintainer") });
  assert.throws(() => bind(other.cli, { assignment: valid, worker: "self-care-glossary" }), /assignment_mismatch/);
});

test("finish completes the Claim only when the agent, detection, and safe outputs succeeded", () => {
  const success = { dispatchId: "d_1", activated: "true", authorized: "true", agentResult: "success", detectionResult: "success", safeOutputsResult: "success" };
  const completed = fakeCli();
  assert.equal(finish(completed.cli, success), "completed");
  assert.deepEqual(completed.calls, [{ command: "finish", request: { dispatch_id: "d_1", outcome: "completed" } }]);
  for (const [field, result] of [["agentResult", "failure"], ["agentResult", "skipped"], ["detectionResult", "failure"], ["safeOutputsResult", "cancelled"]]) {
    assert.equal(finish(fakeCli().cli, { ...success, [field]: result }), "failed", `${field}=${result}`);
  }
  const skipped = fakeCli();
  assert.equal(finish(skipped.cli, { ...success, activated: "false", agentResult: "skipped", detectionResult: "skipped", safeOutputsResult: "skipped" }), "failed");
  assert.deepEqual(skipped.calls, [{
    command: "finish",
    request: { dispatch_id: "d_1", outcome: "failed", note: "activated false, cao authorized true, agent skipped, detection skipped, safe outputs skipped" },
  }]);
});
