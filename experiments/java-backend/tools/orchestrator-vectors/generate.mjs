// Generates orchestrator precompute parity vectors by running the real .github/workflows/shared/control.mjs
// (admit, then precompute) against an offline `gh` stub. No network, credentials or GitHub APIs are used.
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, mkdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const repoRoot = process.env.CAO_REPO_ROOT;
const control = join(repoRoot, ".github/workflows/shared/control.mjs");
const SHA = "1234567890abcdef1234567890abcdef12345678";
const WORKFLOW_SOURCE = (workers) => `---\nname: Dependabot orchestrator\nsafe-outputs:\n  dispatch-workflow:\n    workflows: [${workers.join(", ")}]\n---\nbody\n`;

const repoMeta = (id, name, extra = {}) => ({
  id, full_name: name, archived: false, disabled: false, private: true,
  pushed_at: "2026-01-02T03:04:05Z", default_branch: "main", ...extra,
});
const wf = (id, slug, state = "active") => ({ id, name: slug, path: `.github/workflows/${slug}.lock.yml`, state });
const planner = { planner: { workflow: "dependabot-planner", "max-mode": "live" } };

const scenarios = [
  {
    name: "basic-rollout-and-worker-skip-reasons",
    policy: { version: 1, "gh-aw-version": "v0.89.15", "control-plane": {
      scope: { "allowed-owners": ["acme"], "allowed-repositories": ["acme/a", "acme/b", "acme/c", "acme/d", "acme/e"] },
      defaults: { "max-repositories": 5, "rollout-percent": 100 },
      campaigns: { dependabot: { mode: "review", "max-repositories": 4, "rollout-percent": 50, workers: {
        planner: { workflow: "dependabot-planner" },
        applier: { workflow: "dependabot-applier", "max-mode": "review" },
        off: { workflow: "dependabot-off", enabled: false },
        ghost: { workflow: "dependabot-ghost" },
        paused: { workflow: "dependabot-paused" } } } } } },
    repositories: [repoMeta(50, "acme/a"), repoMeta(20, "acme/b"), repoMeta(30, "acme/c"), repoMeta(10, "acme/d"), repoMeta(40, "acme/e")],
    configuredWorkers: ["dependabot-planner", "dependabot-applier", "dependabot-off", "dependabot-ghost", "dependabot-paused", "dependabot-foreign"],
    workflows: [wf(1, "dependabot-planner"), wf(2, "dependabot-applier"), wf(3, "dependabot-off"),
      wf(5, "dependabot-paused", "disabled_manually"), wf(6, "dependabot-foreign")],
    env: { CAO_DISPATCH_MAX: "10" },
  },
  {
    name: "cell-and-batch-selection",
    policy: { version: 1, "gh-aw-version": "v0.89.15", "control-plane": {
      scope: { "allowed-owners": ["acme"], "allowed-repositories": ["acme/a", "acme/b", "acme/c", "acme/d", "acme/e", "acme/f", "acme/g"] },
      inventory: { "cell-count": 2, "cell-index": 1, "batch-size": 2, "batch-index": 1 },
      campaigns: { dependabot: { mode: "live", "max-repositories": 9, workers: planner } } } },
    repositories: [101, 102, 103, 104, 105, 106, 107].map((id, i) => repoMeta(id, `acme/${"abcdefg"[i]}`)),
    configuredWorkers: ["dependabot-planner"],
    workflows: [wf(1, "dependabot-planner")],
    env: { CAO_DISPATCH_MAX: "5" },
  },
  {
    name: "exact-target-mode-and-metadata-escaping",
    policy: { version: 1, "gh-aw-version": "v0.89.15", "control-plane": {
      scope: { "allowed-owners": ["acme"], "allowed-repositories": ["acme/a", "acme/b"] },
      campaigns: { dependabot: { mode: "review", "max-repositories": 2,
        targets: { "acme/a": { mode: "live" } }, workers: planner } } } },
    repositories: [repoMeta(2, "acme/b", { archived: true, pushed_at: null }),
      repoMeta(1, "acme/a", { default_branch: "tr\u00e4nk <\"q\"> & \u2028 \u0001 \ud800 \u007f" })],
    configuredWorkers: ["dependabot-planner"],
    workflows: [wf(1, "dependabot-planner")],
    env: { CAO_DISPATCH_MAX: "2" },
  },
  {
    name: "requested-narrowing-of-mode-repositories-and-rollout",
    policy: { version: 1, "gh-aw-version": "v0.89.15", "control-plane": {
      scope: { "allowed-owners": ["acme"], "allowed-repositories": ["acme/a", "acme/b", "acme/c"] },
      campaigns: { dependabot: { mode: "live", "max-repositories": 3,
        targets: { "acme/a": { mode: "live" }, "acme/b": { mode: "review" } }, workers: planner } } } },
    repositories: [repoMeta(1, "acme/a"), repoMeta(2, "acme/b"), repoMeta(3, "acme/c")],
    configuredWorkers: ["dependabot-planner"],
    workflows: [wf(1, "dependabot-planner")],
    env: { CAO_DISPATCH_MAX: "3", CAO_REQUESTED_MODE: "review", CAO_REQUESTED_MAX_REPOSITORIES: "2", CAO_REQUESTED_ROLLOUT_PERCENT: "40" },
  },
  {
    name: "no-eligible-worker-caps-dispatch-to-zero",
    policy: { version: 1, "gh-aw-version": "v0.89.15", "control-plane": {
      scope: { "allowed-owners": ["acme"], "allowed-repositories": ["acme/a"] },
      campaigns: { dependabot: { mode: "review", "max-repositories": 3, workers: { off: { workflow: "dependabot-off", enabled: false } } } } } },
    repositories: [repoMeta(7, "acme/a")],
    configuredWorkers: ["dependabot-off"],
    workflows: [wf(3, "dependabot-off")],
    env: { CAO_DISPATCH_MAX: "3" },
  },
  {
    name: "dispatch-maximum-divides-across-workers",
    policy: { version: 1, "gh-aw-version": "v0.89.15", "control-plane": {
      scope: { "allowed-owners": ["acme"], "allowed-repositories": ["acme/a", "acme/b", "acme/c", "acme/d"] },
      campaigns: { dependabot: { mode: "review", "max-repositories": 10, workers: {
        planner: { workflow: "dependabot-planner" }, applier: { workflow: "dependabot-applier" } } } } } },
    repositories: [repoMeta(1, "acme/a"), repoMeta(2, "acme/b"), repoMeta(3, "acme/c"), repoMeta(4, "acme/d")],
    configuredWorkers: ["dependabot-planner", "dependabot-applier"],
    workflows: [wf(1, "dependabot-planner"), wf(2, "dependabot-applier")],
    env: { CAO_DISPATCH_MAX: "5" },
  },
  {
    name: "batch-index-out-of-range-is-fatal",
    policy: { version: 1, "gh-aw-version": "v0.89.15", "control-plane": {
      scope: { "allowed-owners": ["acme"], "allowed-repositories": ["acme/a", "acme/b"] },
      inventory: { "batch-size": 1, "batch-index": 2 },
      campaigns: { dependabot: { mode: "review", workers: { planner: { workflow: "dependabot-planner" } } } } } },
    repositories: [repoMeta(1, "acme/a"), repoMeta(2, "acme/b")], configuredWorkers: ["dependabot-planner"],
    workflows: [wf(1, "dependabot-planner")],
    env: { CAO_DISPATCH_MAX: "2" },
  },
];

const results = [];
for (const scenario of scenarios) {
  const dir = mkdtempSync(join(tmpdir(), "cao-vectors-"));
  const fixturePath = join(dir, "fixture.json");
  writeFileSync(fixturePath, JSON.stringify({
    files: {
      ".github/workflows/cao.json": JSON.stringify(scenario.policy),
      ".github/workflows/dependabot.md": WORKFLOW_SOURCE(scenario.configuredWorkers),
    },
    workflows: scenario.workflows,
    repositories: scenario.repositories,
  }));
  mkdirSync("/tmp/gh-aw/agent", { recursive: true });
  rmSync("/tmp/gh-aw/agent/control-precompute.json", { force: true });
  const env = {
    PATH: `${join(here, "bin")}:${process.env.PATH}`,
    CAO_STUB_FIXTURE: fixturePath,
    RUNNER_TEMP: dir,
    GITHUB_REPOSITORY: "acme/control",
    GITHUB_WORKFLOW_SHA: SHA,
    GITHUB_WORKFLOW_REF: "acme/control/.github/workflows/dependabot.lock.yml@refs/heads/main",
    GITHUB_EVENT_NAME: "schedule",
    CAO_ROLE: "orchestrator", CAO_CAMPAIGN: "dependabot", CAO_WORKFLOW: "__none__", CAO_WORKER: "__none__",
    CAO_SAFE_OUTPUT_REPOSITORY: "acme/control",
    ...scenario.env,
  };
  const run = (command) => spawnSync(process.execPath, [control, command], { env, encoding: "utf8" });
  const admit = run("admit");
  const precompute = admit.status === 0 ? run("precompute") : admit;
  let output = null;
  try { output = JSON.parse(readFileSync("/tmp/gh-aw/agent/control-precompute.json", "utf8")); } catch { output = null; }
  results.push({
    name: scenario.name,
    policy: scenario.policy,
    repositories: scenario.repositories,
    configuredWorkers: scenario.configuredWorkers,
    workflows: scenario.workflows,
    dispatchMax: Number(scenario.env.CAO_DISPATCH_MAX),
    requestedMode: scenario.env.CAO_REQUESTED_MODE ?? null,
    requestedMaxRepositories: scenario.env.CAO_REQUESTED_MAX_REPOSITORIES ? Number(scenario.env.CAO_REQUESTED_MAX_REPOSITORIES) : null,
    requestedRolloutPercent: scenario.env.CAO_REQUESTED_ROLLOUT_PERCENT ? Number(scenario.env.CAO_REQUESTED_ROLLOUT_PERCENT) : null,
    safeOutputRepository: env.CAO_SAFE_OUTPUT_REPOSITORY,
    workflowSha: SHA,
    exitCode: precompute.status,
    stderr: precompute.stderr.split("\n").filter((l) => l.includes("[CAO failure]")),
    expected: precompute.status === 0 ? output : null,
  });
  rmSync(dir, { recursive: true, force: true });
}
writeFileSync(process.argv[2], `${JSON.stringify({ source: "control.mjs run offline with a stubbed gh", scenarios: results }, null, 2)}\n`);
process.stdout.write(results.map((r) => `${r.name}: exit=${r.exitCode} ${r.stderr.join(" | ")}`).join("\n") + "\n");
