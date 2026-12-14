import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";

export const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");

export function workerDispatchEvidence() {
  const sha = "1".repeat(40);
  return {
    run: {
      id: 123, run_attempt: 1, repository: { full_name: "acme/control" },
      path: ".github/workflows/dependabot.lock.yml", head_sha: sha,
    },
    artifacts: {
      total_count: 1,
      artifacts: [{
        id: 456, name: "cao-control-precompute", expired: false,
        workflow_run: { id: 123, head_sha: sha },
      }],
    },
    precompute: {
      authorized: true, activation_ready: true, control_role: "orchestrator", campaign: "dependabot",
      effective_max_repos: 1, safe_output_mode: "live",
      policy_source: { repository: "acme/control", path: ".github/workflows/cao.json", sha },
      dispatch_source: {
        run_id: "123", run_attempt: "1",
        workflow_ref: "acme/control/.github/workflows/dependabot.lock.yml@refs/heads/main",
      },
      candidate_repositories: ["acme/target", "acme/control", "acme/private-a"].map(full_name => ({
        full_name, safe_output_mode: "live",
      })),
      worker_workflows: [{
        configured: "dependabot-update-planner", worker: "update-planner", eligible: true,
        path: ".github/workflows/dependabot-update-planner.lock.yml", max_mode: null,
      }],
    },
  };
}

// Orchestrator selected at an older default-branch commit; the worker runs at the newer one.
export function olderOrchestratorEvidence(files = [{ filename: "docs/unrelated.md" }], comparison = {}) {
  const evidence = workerDispatchEvidence();
  const older = "2".repeat(40);
  evidence.run.head_sha = older;
  evidence.artifacts.artifacts[0].workflow_run.head_sha = older;
  evidence.precompute.policy_source.sha = older;
  evidence.comparison = { status: "ahead", ahead_by: 1, merge_base_commit: { sha: older }, files, ...comparison };
  return evidence;
}

export function precomputeArchive(precompute) {
  const directory = mkdtempSync(join(tmpdir(), "cao-dispatch-fixture-"));
  try {
    writeFileSync(join(directory, "control-precompute.json"), JSON.stringify(precompute));
    return execFileSync("zip", ["-q", "-", "control-precompute.json"], { cwd: directory });
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
}

export function controlProgram() {
  return join(root, ".github", "workflows", "shared", "control.mjs");
}

export function controlPolicy({
  scope = {},
  inventory = {},
  campaignPolicy = {},
  workerPolicy = {},
} = {}) {
  return JSON.stringify({
    version: 1,
    "gh-aw-version": "v0.89.20",
    "control-plane": {
      scope: { "allowed-owners": ["acme"], ...scope },
      inventory,
      campaigns: {
        dependabot: {
          mode: "review",
          "max-repositories": 1,
          "rollout-percent": 100,
          ...campaignPolicy,
          ...(workerPolicy === null ? {} : {
            workers: {
              "update-planner": {
                workflow: "dependabot-update-planner",
                ...workerPolicy,
              },
            },
          }),
        },
      },
    },
  });
}

export function controlEnvironment(overrides = {}) {
  const values = {
    ...process.env,
    BUNDLE: "dependabot",
    ROLE: "worker",
    WORKER: "update-planner",
    TARGET_REPO: "acme/target",
    REQUESTED_MODE: "review",
    REQUESTED_MAX_REPOS: "",
    REQUESTED_ROLLOUT_PERCENT: "",
    DISPATCH_MAX: "1",
    SAFE_OUTPUT_REPO: "acme/control",
    CORRELATION_ID: "123-1",
    CENTRAL_REPO: "acme/control",
    CONTROL_PLANE_RUN_URL: "https://github.com/acme/control/actions/runs/123",
    ORCHESTRATOR_CREDITS: "250",
    WORKER_CREDITS_PER_TARGET: "600",
    AGGREGATE_CREDIT_LIMIT: "1100",
    MONTHLY_CREDIT_BUDGET: "0",
    GITHUB_REPOSITORY: "acme/control",
    GITHUB_SERVER_URL: "https://github.com",
    WORKFLOW_SHA: "1111111111111111111111111111111111111111",
    GITHUB_WORKFLOW_REF: `acme/control/.github/workflows/${overrides.ROLE === "orchestrator" ? "dependabot" : "dependabot-update-planner"}.lock.yml@main`,
    CONTROL_POLICY: controlPolicy(),
    ...overrides,
  };
  return {
    ...values,
    CAO_CAMPAIGN: overrides.CAO_CAMPAIGN ?? values.BUNDLE,
    CAO_ROLE: overrides.CAO_ROLE ?? values.ROLE,
    CAO_WORKER: overrides.CAO_WORKER ?? (values.ROLE === "orchestrator" ? "" : values.WORKER),
    CAO_TARGET_REPOSITORY: overrides.CAO_TARGET_REPOSITORY ?? values.TARGET_REPO,
    CAO_REQUESTED_MODE: overrides.CAO_REQUESTED_MODE ?? values.REQUESTED_MODE,
    CAO_REQUESTED_MAX_REPOSITORIES: overrides.CAO_REQUESTED_MAX_REPOSITORIES ?? values.REQUESTED_MAX_REPOS,
    CAO_REQUESTED_ROLLOUT_PERCENT: overrides.CAO_REQUESTED_ROLLOUT_PERCENT ?? values.REQUESTED_ROLLOUT_PERCENT,
    CAO_DISPATCH_MAX: overrides.CAO_DISPATCH_MAX ?? values.DISPATCH_MAX,
    CAO_SAFE_OUTPUT_REPOSITORY: overrides.CAO_SAFE_OUTPUT_REPOSITORY ?? values.SAFE_OUTPUT_REPO,
    CAO_CORRELATION_ID: overrides.CAO_CORRELATION_ID ?? values.CORRELATION_ID,
    CAO_CENTRAL_REPOSITORY: overrides.CAO_CENTRAL_REPOSITORY ?? values.CENTRAL_REPO,
    CAO_CONTROL_PLANE_RUN_URL: overrides.CAO_CONTROL_PLANE_RUN_URL ?? values.CONTROL_PLANE_RUN_URL,
    CAO_ORCHESTRATOR_CREDITS: overrides.CAO_ORCHESTRATOR_CREDITS ?? values.ORCHESTRATOR_CREDITS,
    CAO_WORKER_CREDITS_PER_TARGET: overrides.CAO_WORKER_CREDITS_PER_TARGET ?? values.WORKER_CREDITS_PER_TARGET,
    GITHUB_WORKFLOW_SHA: overrides.GITHUB_WORKFLOW_SHA ?? values.WORKFLOW_SHA,
  };
}