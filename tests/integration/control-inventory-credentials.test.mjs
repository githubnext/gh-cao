import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import { inventoryApi } from "../helpers/inventory-api.mjs";
import { controlPolicy, olderOrchestratorEvidence, root, workerDispatchEvidence } from "../helpers/control-precompute.mjs";
import { condition, interpolate } from "../helpers/actions-runtime/expressions.mjs";
import { credentialFailure, inventoryScope, readProfile, verifyCredentials, withInventoryCredentials } from "../../.github/workflows/shared/inventory-credentials.mjs";
import { main } from "../../.github/workflows/shared/control.mjs";

const shared = parse(readFileSync(join(root, ".github/workflows/shared/control.md"), "utf8").split("---")[1]);
const steps = shared.jobs["pre-activation"]["pre-steps"];
const precomputeStep = steps.find(step => step.id === "cao_precompute");
const policy = (options = {}) => JSON.parse(controlPolicy({
  scope: { "allowed-repositories": ["acme/control", "acme/private-a", "acme/private-b"] },
  campaignPolicy: { mode: "live", "max-repositories": 3 },
  workerPolicy: { "max-mode": "live" },
  ...options,
}));
const AsyncFunction = Object.getPrototypeOf(async function () {}).constructor;

async function scenario({
  document = policy(),
  target = "acme/private-a",
  mode = "app",
  defaultTarget = "",
  eventName = "workflow_dispatch",
  env: extraEnv = {},
  secrets: extraSecrets = {},
  vars: extraVars = {},
  api: options = {},
  role = "orchestrator",
  githubTools = true,
  excludeControl = false,
  selfCampaign = false,
  outputRepository = target,
  requestedMode = "live",
  assignment = "",
  keepEnvelope = false,
  mutateHandoff,
} = {}) {
  const api = await inventoryApi({ policy: document, ...options });
  const directory = mkdtempSync(join(tmpdir(), "cao-inventory-credentials-"));
  const before = { ...process.env }, beforeExit = process.exitCode;
  const globals = Object.fromEntries(["github", "inventoryGithub", "workflowGithub", "core", "getOctokit", "context"].map(name => [name, globalThis[name]]));
  const output = join(directory, "outputs");
  const summary = join(directory, "summary");
  const workflow = role === "direct" ? "direct-audit" : role === "standalone" ? "fleet-audit" : "__none__";
  const campaign = workflow === "__none__" ? "dependabot" : "__none__";
  writeFileSync(output, "");
  writeFileSync(summary, "");
  const context = {
    status: "success",
    env: { CAO_ROLE: role, CAO_SELF_CAMPAIGN: String(selfCampaign) },
    vars: { GH_AW_GITHUB_AUTH_MODE: mode, GH_AW_GITHUB_READ_APP_ID: "read-app", ...extraVars },
    secrets: {
      GH_AW_GITHUB_READ_APP_PRIVATE_KEY: api.privatePem,
      GH_AW_GITHUB_READ_PAT: "github_pat_inventory", GH_AW_GITHUB_WRITE_PAT: "github_pat_output",
      ...extraSecrets,
    },
    inputs: {
      target_repo: target, safe_output_mode: requestedMode,
      ...(outputRepository ? { safe_output_repo: outputRepository } : {}),
      ...(role === "worker" ? {
        ...(requestedMode === "debug" || (assignment && !keepEnvelope) ? {} : {
          correlation_id: "123-1", central_repo: "acme/control",
          control_plane_run_url: "https://github.com/acme/control/actions/runs/123",
        }),
      } : {}),
      ...(assignment ? { work_queue_assignment: assignment } : {}),
    },
    github: {
      token: "workflow-token", repository: "acme/control", workflow_sha: api.sha,
      aw: { "import-inputs": {
        campaign, workflow, role, worker: role === "worker" ? "update-planner" : "__none__",
        dispatch_max: 3, orchestrator_credits: 0, worker_credits_per_target: 0,
        inventory_exclude_control: excludeControl,
        github_tools: githubTools,
        self_campaign: selfCampaign,
      } },
    },
    steps: {
      cao_admission: { outputs: { authorized: "true" } },
      cao_control_source: { outputs: { runtime: join(root, ".github/workflows/shared/control.mjs") } },
      cao_pre_activation_app_token: { outputs: { token: "control-token" } },
    },
  };
  const actions = {
    github: api.getOctokit("workflow-token"),
    getOctokit: api.getOctokit,
    core: { info() {}, setSecret() {} },
    context: { payload: { sender: { login: "developer", type: "User" }, inputs: context.inputs } },
  };
  try {
    Object.assign(process.env, {
      GITHUB_ACTIONS: "true", GITHUB_REPOSITORY: "acme/control",
      GITHUB_SERVER_URL: "https://github.com", GITHUB_WORKFLOW_SHA: api.sha,
      GITHUB_EVENT_NAME: eventName, GITHUB_ACTOR: "developer", GITHUB_TRIGGERING_ACTOR: "developer",
      GITHUB_WORKFLOW_REF: `acme/control/.github/workflows/${workflow === "__none__" ? role === "worker" ? "dependabot-update-planner" : "dependabot" : workflow}.lock.yml@refs/heads/main`,
      GITHUB_RUN_ID: "123", GITHUB_RUN_ATTEMPT: "1",
      GITHUB_OUTPUT: output, GITHUB_STEP_SUMMARY: summary, RUNNER_TEMP: directory,
      CAO_CAMPAIGN: campaign, CAO_WORKFLOW: workflow, CAO_ROLE: role, CAO_WORKER: role === "worker" ? "update-planner" : "",
      CAO_SELF_CAMPAIGN: context.env.CAO_SELF_CAMPAIGN,
      CAO_TARGET_REPOSITORY: target, CAO_REQUESTED_MODE: requestedMode, CAO_SAFE_OUTPUT_REPOSITORY: target,
      CAO_DEFAULT_TARGET_REPOSITORY: defaultTarget,
      CAO_REQUESTED_SAFE_OUTPUT_REPOSITORY: context.inputs.safe_output_repo || "",
      CAO_CORRELATION_ID: context.inputs.correlation_id || "",
      CAO_CENTRAL_REPOSITORY: context.inputs.central_repo || "",
      CAO_CONTROL_PLANE_RUN_URL: context.inputs.control_plane_run_url || "",
    });
    const admissionStep = steps.find(step => step.id === "cao_admission");
    Object.assign(process.env, Object.fromEntries(Object.entries(admissionStep.env)
      .map(([key, value]) => [key, String(interpolate(value, context) ?? "")])));
    process.exitCode = 0;
    await main(actions, ["admit"]);
    const admission = JSON.parse(readFileSync(join(directory, "cao/admission.json"), "utf8"));
    if (admission.authorized) {
      if (mutateHandoff) mutateHandoff(context, directory);
      Object.assign(process.env, Object.fromEntries(Object.entries(precomputeStep.env)
        .map(([key, value]) => [key, String(interpolate(value, context) ?? "")])), extraEnv);
      // Execute the actual github-script body with real Octokit clients, not a gh CLI mock.
      await new AsyncFunction("require", "core", "github", "context", "exec", "io", "getOctokit", precomputeStep.with.script)(
        createRequire(import.meta.url), actions.core, actions.github, actions.context, {}, {}, actions.getOctokit,
      ).catch(error => {
        assert.match(error.message, /control.mjs exited with code 1/);
      });
    }
    const precompute = admission.authorized ? JSON.parse(readFileSync("/tmp/gh-aw/agent/control-precompute.json", "utf8")) : null;
    return {
      admission, precompute, exitCode: process.exitCode,
      output: readFileSync(output, "utf8"), summary: readFileSync(summary, "utf8"),
      calls: api.calls, minted: api.minted, revoked: api.revoked,
    };
  } finally {
    for (const name of Object.keys(process.env)) if (!(name in before)) delete process.env[name];
    Object.assign(process.env, before);
    for (const [name, value] of Object.entries(globals)) {
      if (value === undefined) delete globalThis[name]; else globalThis[name] = value;
    }
    process.exitCode = beforeExit;
    await api.close();
    rmSync(directory, { recursive: true, force: true });
  }
}

test("actual github-script uses target-scoped inventory tokens and control-only source reads", async () => {
  const result = await scenario();
  assert.equal(result.exitCode, 0);
  assert.equal(result.admission.authorized, true);
  assert.equal(result.precompute.activation_ready, true);
  assert.deepEqual(result.precompute.candidate_repositories.map(repo => repo.full_name), ["acme/private-a"]);
  assert.deepEqual(result.minted.map(entry => entry.repositories), [["acme/private-a"]]);
  assert.deepEqual(result.revoked, ["inventory-1"]);
  const source = result.calls.filter(call => call.path.includes("/contents/") || call.path.endsWith("/actions/workflows"));
  assert.ok(source.every(call => ["workflow-token", "control-token"].includes(call.token)));
  assert.ok(source.filter(call => call.path.includes("/contents/")).every(call => call.query.ref === "1".repeat(40)));
  assert.ok(source.filter(call => call.path.endsWith("/actions/workflows")).every(call => call.token === "workflow-token"));
  assert.equal(result.calls.find(call => call.path === "/repos/acme/private-a").token, "inventory-1");
  assert.deepEqual(result.precompute.dispatch_source, {
    run_id: "123", run_attempt: "1",
    workflow_ref: "acme/control/.github/workflows/dependabot.lock.yml@refs/heads/main",
  });
});

test("worker admission and precompute verify run-bound selection with the job token only", async () => {
  const result = await scenario({ role: "worker" });
  assert.equal(result.admission.authorized, true);
  assert.equal(result.precompute.authorized, true);
  const calls = result.calls.filter(call => /\/actions\/(runs|artifacts)\//.test(call.path));
  assert.equal(calls.length, 6, "admission and precompute independently verify provenance");
  assert.ok(calls.every(call => call.token === "workflow-token"));
  const debug = await scenario({ role: "worker", requestedMode: "debug" });
  assert.equal(debug.admission.authorized, true);
  assert.ok(!debug.calls.some(call => /\/actions\/(runs|artifacts)\//.test(call.path)));
  const dispatchEvidence = workerDispatchEvidence();
  const changed = await scenario({
    role: "worker", api: { dispatchEvidence },
    mutateHandoff() { dispatchEvidence.run.head_sha = "2".repeat(40); },
  });
  assert.equal(changed.admission.authorized, true);
  assert.equal(changed.precompute.activation_ready, false);
  assert.match(changed.precompute.repo_error, /worker dispatch provenance/);
  assert.match(changed.output, /authorized=false/);
});

for (const [name, mutate] of [
  ["wrong campaign workflow", evidence => { evidence.run.path = ".github/workflows/other.lock.yml"; }],
  ["different run", evidence => { evidence.run.id = 999; }],
  ["different attempt", evidence => { evidence.run.run_attempt = 2; }],
  ["different repository", evidence => { evidence.run.repository.full_name = "other/control"; }],
  ["orchestrator SHA without matching artifact", evidence => { evidence.run.head_sha = "2".repeat(40); }],
  ["missing artifact", evidence => { evidence.artifacts = { total_count: 0, artifacts: [] }; }],
  ["ambiguous artifacts", evidence => { evidence.artifacts.total_count = 2; }],
  ["expired artifact", evidence => { evidence.artifacts.artifacts[0].expired = true; }],
  ["artifact from another run", evidence => { evidence.artifacts.artifacts[0].workflow_run.id = 999; }],
  ["artifact from another SHA", evidence => { evidence.artifacts.artifacts[0].workflow_run.head_sha = "2".repeat(40); }],
  ["unbound artifact", evidence => { delete evidence.precompute.dispatch_source; }],
  ["replayed attempt artifact", evidence => { evidence.precompute.dispatch_source.run_attempt = "2"; }],
  ["unready selection", evidence => { evidence.precompute.activation_ready = false; }],
  ["denied selection", evidence => { evidence.precompute.authorized = false; }],
  ["wrong artifact campaign", evidence => { evidence.precompute.campaign = "other"; }],
  ["wrong artifact policy", evidence => { evidence.precompute.policy_source.sha = "2".repeat(40); }],
  ["zero dispatch capacity", evidence => { evidence.precompute.effective_max_repos = 0; }],
  ["unselected target", evidence => { evidence.precompute.candidate_repositories = []; }],
  ["ineligible worker", evidence => { evidence.precompute.worker_workflows[0].eligible = false; }],
  ["wrong worker", evidence => { evidence.precompute.worker_workflows[0].worker = "other"; }],
  ["wrong worker workflow", evidence => { evidence.precompute.worker_workflows[0].path = ".github/workflows/other.lock.yml"; }],
  ["wider target mode", evidence => { evidence.precompute.candidate_repositories.forEach(candidate => { candidate.safe_output_mode = "review"; }); }],
  ["wider worker mode", evidence => { evidence.precompute.worker_workflows[0].max_mode = "review"; }],
]) {
  test(`worker admission denies dispatch provenance with ${name}`, async () => {
    const dispatchEvidence = workerDispatchEvidence();
    mutate(dispatchEvidence);
    const result = await scenario({ role: "worker", api: { dispatchEvidence } });
    assert.equal(result.admission.authorized, false);
    assert.match(result.admission.reason, /worker dispatch provenance/);
    assert.equal(result.admission.failed_check, "Dispatch provenance");
    assert.equal(result.precompute, null);
    assert.equal(result.minted.length, 0);
    assert.doesNotMatch(JSON.stringify(result.admission), /never-disclose/);
  });
}

test("worker admission accepts an orchestrator revision behind the worker when governing files are unchanged", async () => {
  const result = await scenario({ role: "worker", api: { dispatchEvidence: olderOrchestratorEvidence() } });
  assert.equal(result.admission.authorized, true);
  assert.equal(result.precompute.authorized, true);
  assert.equal(result.calls.filter(call => call.path.startsWith("/repos/acme/control/compare/")).length, 2);
});

for (const [name, evidence] of [
  ["changed policy", () => olderOrchestratorEvidence([{ filename: ".github/workflows/cao.json" }])],
  ["changed worker workflow", () => olderOrchestratorEvidence([{ filename: ".github/workflows/dependabot-update-planner.lock.yml" }])],
  ["changed shared control", () => olderOrchestratorEvidence([{ filename: ".github/workflows/shared/control.mjs" }])],
  ["renamed shared control", () => olderOrchestratorEvidence([{ filename: "moved.mjs", previous_filename: ".github/workflows/shared/policy.mjs" }])],
  ["truncated comparison", () => olderOrchestratorEvidence(Array.from({ length: 300 }, (_, index) => ({ filename: `docs/${index}.md` })))],
  ["diverged revision", () => olderOrchestratorEvidence(undefined, { status: "diverged" })],
  ["worker behind orchestrator", () => olderOrchestratorEvidence(undefined, { status: "behind" })],
  ["foreign merge base", () => olderOrchestratorEvidence(undefined, { merge_base_commit: { sha: "3".repeat(40) } })],
  ["unavailable comparison", () => { const value = olderOrchestratorEvidence(); delete value.comparison; return value; }],
]) {
  test(`worker admission denies an older orchestrator revision with ${name}`, async () => {
    const result = await scenario({ role: "worker", api: { dispatchEvidence: evidence() } });
    assert.equal(result.admission.authorized, false);
    assert.match(result.admission.reason, /worker dispatch provenance/);
    assert.equal(result.admission.failed_check, "Dispatch provenance");
  });
}

for (const dispatchFailure of ["run", "artifacts", "archive", "malformed-archive"]) {
  test(`worker admission fails closed when dispatcher ${dispatchFailure} is unavailable`, async () => {
    const result = await scenario({ role: "worker", api: { dispatchFailure } });
    assert.equal(result.admission.authorized, false);
    assert.match(result.admission.reason, /worker dispatch provenance/);
  });
}

test("worker mode can narrow a live selection or use an explicit per-target live override", async () => {
  const review = await scenario({ role: "worker", requestedMode: "review", outputRepository: "acme/control" });
  assert.equal(review.admission.authorized, true);
  assert.equal(review.precompute.safe_output_mode, "review");
  const dispatchEvidence = workerDispatchEvidence();
  dispatchEvidence.precompute.safe_output_mode = "review";
  const liveOverride = await scenario({ role: "worker", api: { dispatchEvidence } });
  assert.equal(liveOverride.admission.authorized, true, "candidate mode includes the reviewed target override");
});

test("artifact redirects do not forward the workflow token to signed download storage", async () => {
  const result = await scenario({ role: "worker", api: { dispatchRedirect: true } });
  assert.equal(result.admission.authorized, true);
  assert.equal(result.precompute.authorized, true);
  const downloads = result.calls.filter(call => call.path === "/signed-precompute");
  assert.equal(downloads.length, 2);
  assert.ok(downloads.every(call => call.token === ""));
});

test("scheduled exact fleet excludes the control repository before token minting", async () => {
  const result = await scenario({
    target: "", excludeControl: true, document: policy({ inventory: { "max-scan-repositories": 2 } }),
  });
  assert.equal(result.exitCode, 0);
  assert.deepEqual(result.minted.map(entry => entry.repositories), [["acme/private-a", "acme/private-b"]]);
  assert.deepEqual(result.precompute.candidate_repositories.map(repo => repo.full_name), ["acme/private-a", "acme/private-b"]);
  assert.ok(!result.calls.some(call => /\/(?:orgs|users)\//.test(call.path)));
  assert.equal(result.precompute.effective_max_repos, 2);
  const explicit = await scenario({ document: policy({ inventory: { "max-scan-repositories": 1 } }) });
  assert.equal(explicit.precompute.activation_ready, true, "only the selected target consumes the scan bound");
});

test("self campaigns use only the job token, even under the repository App or PAT profile", async () => {
  const source = parse(readFileSync(join(root, ".github/workflows/self-care.md"), "utf8").split("---")[1]);
  const selfCampaign = source.imports.find(entry => entry.uses === "shared/control.md").with.self_campaign;
  assert.equal(selfCampaign, true);
  const document = policy({
    campaignPolicy: { mode: "review", targets: { "acme/control": { mode: "live" } } },
  });
  for (const mode of ["app", "pat"]) {
    const result = await scenario({ document, target: "", eventName: "schedule", requestedMode: "", mode, selfCampaign });
    assert.equal(result.exitCode, 0);
    assert.equal(result.admission.authorized, true);
    assert.equal(result.precompute.activation_ready, true);
    assert.deepEqual(result.precompute.candidate_repositories.map(repo => repo.full_name), ["acme/control"]);
    assert.equal(result.precompute.candidate_repositories[0].safe_output_mode, "live");
    assert.ok(result.calls.every(call => call.token === "workflow-token"));
    assert.ok(!result.calls.some(call => /\/repos\/acme\/private-/.test(call.path)));
    assert.equal(result.minted.length, 0);
  }
  const worker = await scenario({ target: "acme/control", role: "worker", selfCampaign });
  assert.equal(worker.admission.authorized, true);
  assert.equal(worker.precompute.authorized, true);
  assert.equal(worker.precompute.safe_output_repo, "acme/control");
  assert.equal(worker.output.split("\n").filter(line => line === "authorized=true").length, 2);
  assert.equal(worker.exitCode, 0);
  assert.ok(worker.calls.every(call => call.token === "workflow-token"));
  const review = await scenario({ document, target: "", requestedMode: "review", selfCampaign });
  assert.equal(review.precompute.candidate_repositories[0].safe_output_mode, "review");
});

test("self campaign scope is denied before quota checks or credential resolution", async () => {
  for (const [target, outputRepository, field] of [
    ["acme/private-a", "acme/control", "target_repo"],
    ["acme/control", "acme/private-a", "safe_output_repo"],
  ]) {
    for (const role of ["orchestrator", "worker"]) {
      const result = await scenario({ selfCampaign: true, target, outputRepository, role });
      assert.equal(result.admission.authorized, false);
      assert.equal(result.admission.reason, `${field} must be the control repository for a self campaign`);
      assert.ok(result.calls.every(call => call.path.endsWith("/contents/.github/workflows/cao.json")));
    }
  }
  const excluded = await scenario({
    selfCampaign: true, target: "acme/control",
    document: policy({ scope: { "allowed-repositories": ["acme/private-a"] } }),
  });
  assert.equal(excluded.admission.authorized, false);
  assert.match(excluded.admission.reason, /target_repo is not allowed/);
  const missingTarget = await scenario({ selfCampaign: true, target: "", defaultTarget: "acme/control", role: "worker" });
  assert.equal(missingTarget.admission.authorized, false);
  assert.match(missingTarget.admission.reason, /target_repo must be the control repository/);
});

test("work-queue assigned self-campaign workers resolve target and mode from policy", async () => {
  const assignment = '{"version":6,"dispatch_id":"d_test"}';
  const queued = { assignment, role: "worker", target: "", outputRepository: "", requestedMode: "" };
  const live = await scenario({
    ...queued,
    selfCampaign: true,
    document: policy({ campaignPolicy: { mode: "review", targets: { "acme/control": { mode: "live" } } } }),
  });
  assert.equal(live.exitCode, 0);
  assert.equal(live.admission.authorized, true);
  assert.equal(live.admission.target_repository, "acme/control");
  assert.equal(live.precompute.target_repo, "acme/control");
  assert.equal(live.precompute.safe_output_repo, "acme/control");
  assert.equal(live.precompute.central_repo, "acme/control");
  assert.equal(live.precompute.safe_output_mode, "live");
  assert.equal(live.precompute.launch_kind, "work-queue");
  assert.equal(live.precompute.correlation_id, "");
  assert.equal(live.precompute.control_plane_run_url, "");
  assert.match(live.output, /^safe_output_mode=live$/m);
  assert.ok(live.calls.every(call => call.token === "workflow-token"));

  const review = await scenario({ ...queued, selfCampaign: true, document: policy({ campaignPolicy: { mode: "review" } }) });
  assert.equal(review.admission.authorized, true);
  assert.match(review.output, /^safe_output_mode=review$/m);

  const foreign = await scenario({ ...queued, selfCampaign: false });
  assert.equal(foreign.admission.authorized, false);
  assert.equal(foreign.admission.reason, "work queue assignments require a self campaign worker");
  assert.equal(foreign.precompute, null);

  const enveloped = await scenario({ ...queued, selfCampaign: true, keepEnvelope: true });
  assert.equal(enveloped.admission.authorized, false);
  assert.equal(enveloped.admission.reason, "work queue assignments must not carry a dispatcher envelope");
});

test("shared control supports scheduled same-owner PAT fleet inventory", async () => {
  assert.equal(shared.env.CAO_DEFAULT_TARGET_REPOSITORY, undefined);
  const env = {
    CAO_READ_PAT: "github_pat_inventory",
  };
  const result = await scenario({
    target: "", eventName: "schedule", mode: "pat", env,
  });
  assert.equal(result.exitCode, 0);
  assert.equal(result.precompute.activation_ready, true);
  assert.deepEqual(result.precompute.candidate_repositories.map(repo => repo.full_name), ["acme/control", "acme/private-a", "acme/private-b"]);
  assert.equal(result.minted.length, 0);
});

test("Dependabot scheduled inventory stays repository-local without changing manual discovery", async () => {
  const source = parse(readFileSync(join(root, ".github/workflows/dependabot.md"), "utf8").split("---")[1]);
  const defaultTarget = eventName => interpolate(source.env.CAO_DEFAULT_TARGET_REPOSITORY, {
    github: { repository: "acme/control", event_name: eventName },
  });
  assert.equal(defaultTarget("schedule"), "acme/control");
  assert.equal(defaultTarget("workflow_dispatch"), "");
  const env = {
    CAO_READ_PAT: "github_pat_control",
  };
  const result = await scenario({
    target: "", defaultTarget: defaultTarget("schedule"), eventName: "schedule", mode: "pat", env,
  });
  assert.equal(result.exitCode, 0);
  assert.equal(result.admission.authorized, true);
  assert.equal(result.precompute.activation_ready, true);
  assert.deepEqual(result.precompute.candidate_repositories.map(repo => repo.full_name), ["acme/control"]);
  assert.ok(!result.calls.some(call => /\/repos\/acme\/private-/.test(call.path)));
  assert.equal(result.minted.length, 0);
});

test("PAT inventory rejects cross-owner read and output scope before credential use", async () => {
  for (const output of [false, true]) {
    const document = policy();
    document["control-plane"].scope["allowed-owners"].push("other");
    document["control-plane"].scope["allowed-repositories"].push("other/target");
    const result = await scenario({
      document, target: output ? "acme/private-a" : "other/target", mode: "pat",
      env: {
        CAO_READ_PAT: "github_pat_inventory", CAO_LEGACY_READ_TOKEN: "never-disclose-legacy",
        ...(output ? { CAO_WRITE_PAT_REPOSITORY: "other/target" } : {}),
      },
    });
    if (output) {
      // The write destination is resolved in precompute, which fails closed before inventory.
      assert.equal(result.admission.authorized, true);
      assert.equal(result.precompute.activation_ready, false);
      assert.equal(result.precompute.reason, "pat-owner-unsupported");
      assert.deepEqual(result.precompute.candidate_repositories, []);
    } else {
      assert.equal(result.admission.authorized, false);
      assert.equal(result.precompute, null);
      assert.match(result.admission.reason, /only the control repository's owner/);
    }
    assert.doesNotMatch(JSON.stringify(result.precompute) + result.summary, /github_pat_inventory|never-disclose/);
    assert.ok(!result.calls.some(call => call.token === "github_pat_inventory"));
    assert.equal(result.minted.length, 0);
  }
});

test("admission enforces fine-grained read and output PATs, including legacy fallback", async () => {
  for (const mode of ["pat", ""]) {
    for (const secret of ["GH_AW_GITHUB_READ_PAT", "GH_AW_GITHUB_WRITE_PAT"]) {
      const result = await scenario({
        mode, role: "worker", vars: { GH_AW_GITHUB_READ_APP_ID: "" },
        secrets: { GH_AW_GITHUB_READ_APP_PRIVATE_KEY: "", [secret]: "ghp_never_disclose" },
      });
      assert.equal(result.admission.authorized, false);
      assert.match(result.admission.reason, /fine-grained PAT/);
      assert.doesNotMatch(JSON.stringify(result.admission), /ghp_never_disclose/);
      assert.ok(result.calls.every(call => call.path.includes("/contents/.github/workflows/cao.json")));
    }
  }
  const legacy = await scenario({
    mode: "", vars: { GH_AW_GITHUB_READ_APP_ID: "" },
    secrets: { GH_AW_GITHUB_READ_APP_PRIVATE_KEY: "", GH_AW_GITHUB_READ_PAT: "", GH_AW_GITHUB_WRITE_PAT: "", GH_AW_GITHUB_TOKEN: "ghp_never_disclose" },
  });
  assert.equal(legacy.admission.authorized, false);
  assert.match(legacy.admission.reason, /fine-grained PAT/);
  const document = policy();
  document["control-plane"].scope["allowed-owners"].push("other");
  document["control-plane"].scope["allowed-repositories"].push("other/target");
  const crossOrgPolicy = await scenario({ mode: "pat", document, env: { CAO_READ_PAT: "github_pat_inventory" } });
  assert.equal(crossOrgPolicy.admission.authorized, true,
    "a multi-owner policy admits PAT runs whose requested target stays under the control owner");
  assert.equal(crossOrgPolicy.precompute.activation_ready, true);
  const mixed = await scenario({
    document, mode: "", role: "worker",
    secrets: { GH_AW_GITHUB_WRITE_PAT: "github_pat_output" },
  });
  assert.equal(mixed.admission.authorized, true, "legacy App reads with a same-owner fine-grained output PAT remain admitted");
  const crossOutput = await scenario({
    document, mode: "", role: "worker", outputRepository: "other/target",
    secrets: { GH_AW_GITHUB_WRITE_PAT: "github_pat_output" },
  });
  assert.equal(crossOutput.admission.authorized, false, "legacy App reads do not exempt cross-owner PAT outputs");
});

test("PAT inventory uses one read token for the same-owner fleet and control", async () => {
  const env = { CAO_READ_PAT: "github_pat_inventory" };
  const targeted = await scenario({ mode: "pat", env });
  assert.equal(targeted.exitCode, 0);
  assert.equal(targeted.precompute.activation_ready, true);
  assert.equal(targeted.calls.find(call => call.path === "/repos/acme/private-a").token, "github_pat_inventory");
  const fleet = await scenario({ target: "", eventName: "workflow_dispatch", mode: "pat", env });
  assert.equal(fleet.exitCode, 0);
  assert.equal(fleet.precompute.activation_ready, true);
  assert.deepEqual(fleet.precompute.candidate_repositories.map(repo => repo.full_name), ["acme/control", "acme/private-a", "acme/private-b"]);
  assert.equal(fleet.minted.length, 0);
  const missing = await scenario({ mode: "pat", env: { CAO_READ_PAT: "", CAO_LEGACY_READ_TOKEN: "github_pat_inventory" } });
  assert.equal(missing.precompute.reason, "credential-unavailable");
  assert.equal(missing.precompute.activation_ready, false);
});

test("explicit inventory targets take precedence over workflow defaults and remain policy checked", async () => {
  const result = await scenario({ defaultTarget: "acme/control" });
  assert.equal(result.precompute.activation_ready, true);
  assert.deepEqual(result.precompute.candidate_repositories.map(repo => repo.full_name), ["acme/private-a"]);
  const denied = await scenario({ target: "", defaultTarget: "acme/not-enrolled" });
  assert.equal(denied.precompute.activation_ready, false);
  assert.equal(denied.minted.length, 0);
});

for (const [name, options, reason] of [
  ["missing App key", { env: { CAO_READ_APP_PRIVATE_KEY: "" } }, "app-credential-unavailable"],
  ["missing control App token", { env: { CAO_CONTROL_READ_TOKEN: "", CAO_LEGACY_READ_TOKEN: "github_pat_inventory" } }, "control-credential-unavailable"],
  ["insufficient App permissions", { api: { mintFailure: 403 } }, "permission-denied"],
  ["inaccessible target", { api: { failures: { "acme/private-a": { status: 404 } } } }, "repository-inaccessible"],
  ["expired credential", { api: { failures: { "acme/private-a": { status: 401 } } } }, "credential-rejected"],
  ["rate capacity", { api: { failures: { "acme/private-a": { status: 403, headers: { "x-ratelimit-remaining": "0" } } } } }, "api-capacity"],
  ["service failure", { api: { failures: { "acme/private-a": { status: 503 } } } }, "service-unavailable"],
  ["workflow token cannot read private targets", { mode: "workflow-token" }, "repository-inaccessible"],
  ["no installation reach", { api: { repositories: ["acme/control"] } }, "repository-inaccessible"],
  ["malformed metadata", { api: { metadata: { "acme/private-a": { id: null } } } }, "inventory-response-invalid"],
  ["renamed metadata", { api: { metadata: { "acme/private-a": { full_name: "acme/other" } } } }, "inventory-response-invalid"],
  ["failed cleanup", { api: { revokeFailure: 503 } }, "credential-cleanup-failed"],
]) {
  test(`inventory blocks activation and retains admission for ${name}`, async () => {
    const result = await scenario(options);
    assert.equal(result.admission.authorized, true);
    assert.equal(result.precompute.authorized, true);
    assert.equal(result.precompute.activation_ready, false);
    assert.equal(result.precompute.inventory_status, "incomplete");
    assert.equal(result.precompute.reason, reason);
    assert.deepEqual(result.precompute.candidate_repositories, []);
    assert.match(result.output, /authorized=false/);
    assert.match(result.summary, /Activation and dispatch: \*\*blocked\*\*/);
    assert.doesNotMatch(JSON.stringify(result.precompute) + result.summary, /never-disclose|inventory-\d|BEGIN PRIVATE KEY/);
    assert.equal(result.exitCode, 1);
  });
}

test("a later fleet failure never permits partial dispatch", async () => {
  const result = await scenario({ target: "", api: { failures: { "acme/private-b": { status: 404 } } } });
  assert.equal(result.precompute.effective_max_repos, 0);
  assert.deepEqual(result.precompute.candidate_repositories, []);
  assert.deepEqual(result.revoked, ["inventory-1"]);
});

test("cleanup failure retains the original inventory failure and both sanitized diagnostics", async () => {
  const result = await scenario({ api: { failures: { "acme/private-a": { status: 404 } }, revokeFailure: 503 } });
  assert.equal(result.precompute.reason, "repository-inaccessible");
  assert.deepEqual(result.precompute.diagnostics.map(diagnostic => diagnostic.code), ["repository-inaccessible", "credential-cleanup-failed"]);
  assert.doesNotMatch(JSON.stringify(result.precompute), /never-disclose/);
});

test("repository redirects cannot forward an inventory token into the control boundary", async () => {
  const result = await scenario({ api: { failures: {
    "acme/private-a": { status: 301, headers: { location: "/repos/acme/control" } },
  } } });
  assert.equal(result.precompute.activation_ready, false);
  assert.ok(!result.calls.some(call => call.path === "/repos/acme/control" && call.token === "inventory-1"));
});

for (const role of ["standalone", "direct"]) {
  test(`actual github-script isolates private ${role} inventory and retains its output contract`, async () => {
    const document = policy();
    document["control-plane"][role === "direct" ? "operations" : "workflows"] = {
      [role === "direct" ? "direct-audit" : "fleet-audit"]: { mode: "live", "max-repositories": 2 },
    };
    const result = await scenario({ role, document });
    assert.equal(result.exitCode, 0);
    assert.equal(result.precompute.activation_ready, true);
    assert.equal(result.precompute.control_role, role);
    assert.deepEqual(result.minted.map(entry => entry.repositories), [["acme/private-a"]]);
    assert.equal(result.precompute.candidate_repositories[0].safe_output_repo, "acme/private-a");
    assert.deepEqual(result.precompute.worker_workflows, []);
    if (role === "direct") {
      const tampered = await scenario({ role, document, mutateHandoff(context, directory) {
        const path = join(directory, "cao/effective-policy.json");
        const effective = JSON.parse(readFileSync(path, "utf8"));
        effective.authority_envelope.binding.policySha = "2".repeat(40);
        writeFileSync(path, JSON.stringify(effective));
      } });
      assert.equal(tampered.precompute.activation_ready, false);
      assert.equal(tampered.precompute.reason, "precompute-contract-invalid");
      assert.equal(tampered.minted.length, 0);
    }
  });
}

test("a genuine empty partition is complete, not a credential failure", async () => {
  const options = { target: "", document: policy({ inventory: { "cell-count": 10, "cell-index": 9 } }) };
  const result = await scenario({ ...options, mode: "", secrets: { GH_AW_GITHUB_TOKEN: "github_pat_legacy" } });
  assert.equal(result.exitCode, 0);
  assert.equal(result.admission.authorized, true);
  assert.equal(result.precompute.authorized, true);
  assert.equal(result.precompute.inventory_status, "complete");
  assert.equal(result.precompute.activation_ready, false);
  assert.equal(result.precompute.reason, "no-admitted-candidates");
  assert.equal(result.precompute.effective_max_repos, 0);
  assert.deepEqual(result.precompute.candidate_repositories, []);
  assert.match(result.summary, /CAO orchestrator no-op/);

  const lock = parse(readFileSync(join(root, ".github/workflows/dependabot.lock.yml"), "utf8"));
  const outputs = Object.fromEntries(result.output.trimEnd().split("\n").map(line => line.split("=")));
  const authorized = interpolate(lock.jobs.pre_activation.outputs.cao_authorized, {
    steps: { cao_admission: { outputs: { authorized: "true" } }, cao_precompute: { outputs } },
  });
  assert.equal(authorized, false);
  assert.equal(condition(lock.jobs.activation.if, {
    status: "success",
    needs: { pre_activation: { outputs: { activated: "true", cao_authorized: String(authorized) } } },
  }), false);

  const withoutGitHubTools = await scenario({ ...options, githubTools: false });
  assert.equal(withoutGitHubTools.precompute.activation_ready, true);
});

test("unenrolled targets and unsupported owner discovery do not mint inventory tokens", async () => {
  for (const options of [
    { target: "acme/not-enrolled" },
    { target: "", document: policy({ scope: { "allowed-repositories": [] } }) },
    { target: "acme/control", excludeControl: true },
  ]) {
    const result = await scenario(options);
    assert.equal(result.precompute.activation_ready, false);
    assert.equal(result.minted.length, 0);
    assert.ok(!result.calls.some(call => call.path.endsWith("/installation")));
  }
});

test("disabled campaigns remain denied before credential resolution", async () => {
  const result = await scenario({ document: policy({ campaignPolicy: { enabled: false } }) });
  assert.equal(result.admission.authorized, false);
  assert.equal(result.precompute, null);
  assert.equal(result.minted.length, 0);
});

test("scope validation rejects malformed enrollment and never broadens authentication profiles", () => {
  assert.throws(() => inventoryScope({ allowed_owners: ["acme"], allowed_repositories: ["acme/*"] }), /exact OWNER/);
  assert.throws(() => inventoryScope({ allowed_owners: ["acme"], allowed_repositories: ["acme/.."] }), /exact OWNER/);
  assert.throws(() => readProfile({ CAO_AUTH_MODE: "other", CAO_LEGACY_READ_TOKEN: "fallback" }), /must select/);
  assert.equal(credentialFailure({ status: 404 }).code, "repository-inaccessible");
  assert.match(credentialFailure({ status: 404 }).message, /404 alone does not establish/);
});

test("worker live routing and staged human debug preserve their existing envelope contracts", async () => {
  const live = await scenario({ role: "worker" });
  assert.equal(live.exitCode, 0);
  assert.equal(live.precompute.safe_output_repo, "acme/private-a");
  assert.equal(live.precompute.correlation_id, "123-1");
  assert.equal(live.minted.length, 0, "workers do not mint fleet inventory credentials");
  const debug = await scenario({ role: "worker", requestedMode: "debug" });
  assert.equal(debug.exitCode, 0);
  assert.equal(debug.precompute.safe_outputs_staged, true);
  assert.equal(debug.precompute.launch_kind, "manual-debug");
  assert.equal(debug.precompute.correlation_id, "");
  const invalid = await scenario({ role: "worker", mutateHandoff(context) { context.inputs.correlation_id = "other"; } });
  assert.equal(invalid.precompute.activation_ready, false);
  assert.equal(invalid.precompute.reason, "precompute-contract-invalid");
  assert.match(invalid.precompute.repo_error, /correlation_id/);
});

test("missing worker enablement and mode ceilings cannot borrow inventory credentials", async () => {
  for (const options of [
    { role: "worker", document: policy({ workerPolicy: { enabled: false } }) },
    { document: policy({ campaignPolicy: { mode: "review" } }) },
  ]) {
    const result = await scenario(options);
    assert.equal(result.admission.authorized, false);
    assert.equal(result.minted.length, 0);
  }
});

test("App inventory scopes group owners and split tokens without an installation-wide grant", async () => {
  const repositories = ["acme/control", ...Array.from({ length: 501 }, (_, index) => `acme/private-${index}`), "octo/other"];
  const api = await inventoryApi({ policy: policy(), repositories });
  try {
    await withInventoryCredentials({
      repositories: repositories.slice(1), controlRepository: "acme/control", getOctokit: api.getOctokit,
      core: { setSecret() {} },
      env: {
        CAO_AUTH_MODE: "app", CAO_CONTROL_READ_TOKEN: "control-token",
        CAO_READ_APP_ID: "read-app", CAO_READ_APP_PRIVATE_KEY: api.privatePem,
      },
    }, async ({ inventory }) => {
      await inventory.request("GET /repos/acme/private-500");
      await inventory.request("GET /repos/octo/other");
    });
    assert.deepEqual(api.minted.map(entry => entry.repositories.length), [500, 1, 1]);
    assert.deepEqual(api.minted.flatMap(entry => entry.repositories), repositories.slice(1));
    assert.equal(api.revoked.length, 3);
  } finally {
    await api.close();
  }
});

test("PAT resolution reuses the owner read token and rejects cross-owner access", async () => {
  const env = {
    CAO_AUTH_MODE: "pat", CAO_READ_PAT: "github_pat_inventory",
    CAO_WORKFLOW_TOKEN: "workflow-token",
  };
  const api = await inventoryApi({ policy: policy() });
  try {
    const invoke = (repositories, changes = {}, operation = async () => {}) => withInventoryCredentials({
      repositories, controlRepository: "acme/control", getOctokit: api.getOctokit,
      core: { setSecret() {} }, env: { ...env, ...changes },
    }, operation);
    await invoke(["acme/private-a"], {}, async ({ control, inventory, workflow }) => {
      await control.request("GET /repos/acme/control/actions/workflows");
      await inventory.request("GET /repos/acme/private-a");
      await workflow.request("GET /repos/acme/control/actions/workflows");
    });
    assert.deepEqual(api.calls.filter(call => call.path.endsWith("/actions/workflows")).map(call => call.token),
      ["github_pat_inventory", "workflow-token"]);
    assert.equal(api.calls.find(call => call.path === "/repos/acme/private-a").token, "github_pat_inventory");
    await invoke(["acme/private-a", "acme/private-b"]);
    await invoke(["ACME/private-a"]);
    await assert.rejects(invoke(["other/target"]), /only the control repository's owner/);
    await assert.rejects(invoke(["other/target"], {
      CAO_AUTH_MODE: "", CAO_LEGACY_READ_TOKEN: "github_pat_inventory",
    }), /only the control repository's owner/);
    await assert.rejects(invoke(["acme/private-a"], { CAO_READ_PAT: "", CAO_WORKFLOW_TOKEN: "workflow-token" }), /credential is unavailable/);
    await assert.rejects(invoke(["acme/private-a"], { CAO_WRITE_PAT_REPOSITORY: "other/reviews" }), /only the control repository's owner/);
    await invoke(["acme/private-a"], { CAO_ROLE: "worker", CAO_WRITE_PAT_REPOSITORY: "acme/control" });
    await invoke(["acme/private-a"], { CAO_ROLE: "orchestrator", CAO_WRITE_PAT_REPOSITORY: "acme/control" });
    assert.equal(api.minted.length, 0);
  } finally {
    await api.close();
  }
});

test("write prerequisite failures and token profiles remain explicitly incomplete, not publication proof", async () => {
  for (const mode of ["app", "workflow-token"]) {
    const api = await inventoryApi({ policy: policy(), outputPermission: "read" });
    try {
      const report = await verifyCredentials({
        settings: { allowed_owners: ["acme"], allowed_repositories: ["acme/control"] },
        controlRepository: "acme/control", workflowSha: api.sha, getOctokit: api.getOctokit,
        core: { setSecret() {} },
        env: {
          CAO_AUTH_MODE: mode, CAO_CONTROL_READ_TOKEN: "control-token", CAO_WORKFLOW_TOKEN: "workflow-token",
          CAO_READ_APP_ID: "read-app", CAO_READ_APP_PRIVATE_KEY: api.privatePem,
          CAO_WRITE_APP_ID: "write-app", CAO_WRITE_APP_PRIVATE_KEY: api.privatePem,
        },
      });
      assert.equal(report.ok, false);
      assert.equal(report.output_checks[0].code, mode === "app" ? "output-permission-missing" : "output-permission-unverified");
      assert.equal(report.issue_publication, "unverified");
    } finally {
      await api.close();
    }
  }
});

test("read-only verification reuses runtime credentials and checks write-App prerequisites without publication", async () => {
  const api = await inventoryApi({ policy: policy() });
  try {
    const report = await verifyCredentials({
      settings: { allowed_owners: ["acme"], allowed_repositories: ["acme/private-a", "acme/private-b"] },
      controlRepository: "acme/control", workflowSha: api.sha, getOctokit: api.getOctokit,
      core: { setSecret() {} },
      env: {
        CAO_AUTH_MODE: "app", CAO_CONTROL_READ_TOKEN: "control-token",
        CAO_READ_APP_ID: "read-app", CAO_READ_APP_PRIVATE_KEY: api.privatePem,
        CAO_WRITE_APP_ID: "write-app", CAO_WRITE_APP_PRIVATE_KEY: api.privatePem,
        CAO_VERIFY_OUTPUT_MODE: "live",
      },
    });
    assert.equal(report.ok, true);
    assert.equal(report.issue_publication, "unverified");
    assert.equal(report.output_checks.length, 2);
    assert.ok(api.calls.every(call => call.method === "GET" || call.path === "/installation/token" || /\/access_tokens$/.test(call.path)));
    assert.ok(api.calls.filter(call => call.method === "POST").every(call => call.token === "app:read-app"));
    assert.equal(api.revoked.length, api.minted.length);
  } finally {
    await api.close();
  }
});

test("inventory facade cannot use control, unenrolled, or write endpoints", async () => {
  const api = await inventoryApi({ policy: policy() });
  try {
    await withInventoryCredentials({
      repositories: ["acme/private-a"], controlRepository: "acme/control", getOctokit: api.getOctokit,
      core: { setSecret() {} },
      env: {
        CAO_AUTH_MODE: "app", CAO_CONTROL_READ_TOKEN: "control-token",
        CAO_READ_APP_ID: "read-app", CAO_READ_APP_PRIVATE_KEY: api.privatePem,
      },
    }, async ({ inventory }) => {
      for (const route of ["GET /repos/acme/control", "GET /repos/acme/not-enrolled", "POST /repos/acme/private-a/issues"]) {
        await assert.rejects(inventory.request(route), /outside its exact admitted/);
      }
    });
  } finally {
    await api.close();
  }
});

test("repository evidence credentials add only explicitly requested read permissions", async () => {
  const permissions = { actions: "read", contents: "read", issues: "read", pull_requests: "read", checks: "read", statuses: "read" };
  const api = await inventoryApi({ policy: policy(), readPermissions: permissions });
  const options = {
    repositories: ["acme/private-a"], controlRepository: "acme/control", getOctokit: api.getOctokit,
    core: { setSecret() {} },
    env: {
      CAO_AUTH_MODE: "app", CAO_CONTROL_READ_TOKEN: "control-token",
      CAO_READ_APP_ID: "read-app", CAO_READ_APP_PRIVATE_KEY: api.privatePem,
    },
  };
  try {
    await withInventoryCredentials({ ...options, readPermissions: ["issues", "pull_requests", "checks", "statuses"] }, async ({ inventory }) => {
      await assert.rejects(inventory.request("POST /repos/acme/private-a/issues"), /outside its exact admitted/);
    });
    assert.deepEqual(api.minted[0].permissions, permissions);
    assert.deepEqual(api.revoked, ["inventory-1"]);
    await assert.rejects(withInventoryCredentials({ ...options, readPermissions: ["administration"] }, async () => {}),
      /Unsupported repository evidence/);
    assert.equal(api.minted.length, 1);
  } finally {
    await api.close();
  }
});

test("credential verification is opt-in and cannot reach the validation issue reporter", () => {
  const workflow = parse(readFileSync(join(root, ".github/workflows/cao-validate.yml"), "utf8"));
  assert.equal(workflow.on.workflow_dispatch.inputs["verify-credentials"].default, false);
  assert.match(workflow.jobs.credentials.if, /github.event_name == 'workflow_dispatch'.*inputs.verify-credentials == true/);
  assert.ok(Object.values(workflow.jobs.credentials.permissions).every(permission => permission === "read"));
  assert.equal(workflow.jobs.report, undefined);
  for (const job of Object.values(workflow.jobs)) {
    assert.ok(Object.values(job.permissions).every(permission => permission === "read"));
    assert.ok(job.steps.every(step => !/createIssue|issues\.create|gh issue create/.test(step.with?.script ?? step.run ?? "")));
  }
  const token = steps.find(step => step.id === "cao_pre_activation_app_token");
  assert.equal(token.with.repositories, "${{ github.event.repository.name }}");
  assert.match(token.if, /cao_admission.outputs.authorized == 'true'/);
  assert.ok(steps.indexOf(token) > steps.findIndex(step => step.id === "cao_admission"));
  assert.ok(condition(precomputeStep.if, { status: "success", steps: { cao_admission: { outputs: { authorized: "true" } } } }));
});

test("verification wiring selects only the single read PAT without serializing other secrets", () => {
  const source = readFileSync(join(root, ".github/workflows/cao-validate.yml"), "utf8");
  const workflow = parse(source);
  const step = workflow.jobs.credentials.steps.find(step => step.name === "Verify runtime credential boundaries");
  for (const mode of ["pat", "app", "workflow-token"]) {
    const env = Object.fromEntries(Object.entries(step.env).map(([name, value]) => [name, interpolate(value, {
      vars: {
        GH_AW_GITHUB_AUTH_MODE: mode,
      },
      secrets: { GH_AW_GITHUB_READ_PAT: "github_pat_control", GH_AW_GITHUB_WRITE_PAT: "never-expose-write", UNRELATED: "never-expose-unrelated" },
      github: { repository: "acme/control", token: "workflow-token" },
      steps: { "control-token": { outputs: { token: "control-token" } } },
      inputs: {},
    })]));
    assert.equal(env.CAO_READ_PAT, mode === "pat" ? "github_pat_control" : "");
    assert.doesNotMatch(JSON.stringify(env), /never-expose/);
  }
  assert.doesNotMatch(source, /toJSON\s*\(\s*secrets\s*\)/i);
});
