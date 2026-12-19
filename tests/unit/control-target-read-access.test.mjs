import assert from "node:assert/strict";
import { existsSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import { APP_PROFILES } from "../../.github/workflows/shared/github-apps.mjs";
import { interpolate } from "../helpers/actions-runtime/expressions.mjs";
import { workflow, workflowsDirectory } from "./workflow-contract.helpers.mjs";

// Control-plane contract: every worker reads its dispatched target's metadata
// (Dependabot alerts, code scanning, secret scanning, checks, statuses, ...)
// through the shared target-scoped read credential minted from the read App.

const TARGET_READ_CREDENTIAL = "${{ steps.cao_target_read_credential.outputs.token }}";
const SECURITY_ALERT_ROUTE = /\/(?:dependabot|code-scanning|secret-scanning)\/alerts\b/;
const TOOLSET_PERMISSIONS = new Map([
  ["dependabot", "read_vulnerability_alerts"],
  ["code_security", "read_security_events"],
  ["secret_protection", "read_secret_scanning_alerts"],
]);

function frontmatter(source, name) {
  const match = /^---\n([\s\S]*?)\n---/.exec(source)?.[1];
  assert.ok(match, `${name} must have frontmatter`);
  return parse(match);
}

const controlSource = workflow("shared/control.md");
const control = frontmatter(controlSource, "shared/control.md");
const readInputs = Object.keys(control["import-schema"])
  .filter((input) => input.startsWith("read_") && input !== "read_repository")
  .sort();
const permissionName = (input) => input.slice("read_".length);
const actionPermission = (input) => `permission-${permissionName(input).replaceAll("_", "-")}`;

const controlledWorkflows = readdirSync(workflowsDirectory)
  .filter((name) => name.endsWith(".md"))
  .map((name) => {
    const source = workflow(name);
    if (!/uses: shared\/control\.md/.test(source)) return null;
    const config = frontmatter(source, name);
    const controlImport = config.imports.find((entry) => entry?.uses === "shared/control.md");
    const lock = parse(workflow(name.replace(/\.md$/, ".lock.yml")));
    return { name, config, controlImport, lock };
  })
  .filter(Boolean);
const workers = controlledWorkflows.filter(({ controlImport }) => controlImport.with.role === "worker");

function agentStep(lock, id) {
  return lock.jobs.agent.steps.find((step) => step.id === id);
}

test("shared control exposes target security metadata as declarable read inputs", () => {
  for (const input of [
    "read_vulnerability_alerts",
    "read_security_events",
    "read_secret_scanning_alerts",
    "read_checks",
    "read_statuses",
  ]) {
    assert.ok(readInputs.includes(input), `shared control must accept ${input}`);
  }
  for (const input of readInputs) {
    assert.equal(control["import-schema"][input].default, "", `${input} must default to no access`);
    assert.ok(
      controlSource.includes(`${actionPermission(input)}: "\${{ github.aw.import-inputs.${input} }}"`),
      `shared control must resolve ${input} at compile time on the target-scoped read App token`,
    );
  }
});

test("read App grants every declarable target read permission without widening read PATs", () => {
  const readApp = APP_PROFILES.find((profile) => profile.role === "read");
  assert.ok(readApp);

  for (const input of readInputs) {
    assert.equal(readApp.permissions[permissionName(input)], "read", `read App must grant ${permissionName(input)}`);
  }
  assert.ok(Object.values(readApp.permissions).every((level) => level === "read"), "read App must stay read-only");

  for (const { name, controlImport } of controlledWorkflows) {
    for (const [input, value] of Object.entries(controlImport.with)) {
      if (!input.startsWith("read_") || input === "read_repository") continue;
      assert.ok(readInputs.includes(input), `${name} declares unknown read input ${input}`);
      assert.equal(value, "read", `${name} must request only read access for ${input}`);
    }
  }
});

test("workers resolve a scoped read credential for their dispatched target", () => {
  assert.ok(workers.length > 0);
  for (const { name, config, controlImport, lock } of workers) {
    // Work-queue workers belong to a self campaign: their target is the control repository.
    const target = config.tools?.["work-queue"]?.worker === true ? "${{ github.repository }}" : "${{ inputs.target_repo }}";
    assert.equal(controlImport.with.read_repository, target, `${name} must read its dispatched target`);

    const scope = agentStep(lock, "cao_target_read_scope");
    const appToken = agentStep(lock, "cao_target_read_app_token");
    const credential = agentStep(lock, "cao_target_read_credential");
    const download = agentStep(lock, "cao_precompute_download");
    assert.ok(scope && appToken && credential && download, `${name} must compile the shared target read credential steps`);
    const steps = lock.jobs.agent.steps;
    assert.ok(steps.indexOf(download) < steps.indexOf(scope), name);
    assert.ok(steps.indexOf(scope) < steps.indexOf(appToken), name);
    assert.ok(steps.indexOf(appToken) < steps.indexOf(credential), name);

    assert.equal(scope.env.CAO_READ_REPOSITORY, target, `${name} read scope must be the target`);
    for (const input of readInputs) {
      const declared = controlImport.with[input] === "read" ? "read" : "";
      assert.equal(
        appToken.with[actionPermission(input)],
        declared,
        `${name} must compile ${input} to "${declared}" on the read App token`,
      );
    }

    assert.match(appToken.uses, /^actions\/create-github-app-token@[0-9a-f]{40}$/, name);
    assert.match(appToken.with["client-id"], /GH_AW_GITHUB_READ_APP_ID/, `${name} must use the read App`);
    assert.match(appToken.with["private-key"], /GH_AW_GITHUB_READ_APP_PRIVATE_KEY/, `${name} must use the read App`);
    assert.doesNotMatch(JSON.stringify(appToken), /WRITE_APP/, `${name} must not read with the write App`);
    assert.equal(appToken.with.owner, "${{ steps.cao_target_read_scope.outputs.owner }}", name);
    assert.equal(appToken.with.repositories, "${{ steps.cao_target_read_scope.outputs.repositories }}", name);

    assert.ok(
      credential.env.CAO_TARGET_READ_TOKEN.includes("steps.cao_target_read_app_token.outputs.token || vars.GH_AW_GITHUB_AUTH_MODE == 'pat' && secrets.GH_AW_GITHUB_READ_PAT"),
      `${name} must prefer the target-scoped read App token, then the current owner's read PAT`,
    );
    assert.doesNotMatch(credential.env.CAO_TARGET_READ_TOKEN, /secrets\[/, `${name} must not select a secret dynamically`);
    assert.doesNotMatch(credential.env.CAO_TARGET_READ_TOKEN, /WRITE/, `${name} must not read with a write credential`);
  }
});

function runReadScope(scope, { role, appEnabled, readRepository, precompute }) {
  const directory = mkdtempSync(join(tmpdir(), "cao-read-scope-"));
  const precomputePath = join(directory, "control-precompute.json");
  const outputPath = join(directory, "github-output");
  writeFileSync(precomputePath, JSON.stringify(precompute));
  try {
    const result = spawnSync("bash", ["-c", scope.run], {
      encoding: "utf8",
      env: {
        ...process.env,
        CAO_ROLE: role,
        CAO_READ_APP_ENABLED: String(appEnabled),
        CAO_READ_REPOSITORY: readRepository,
        CAO_SELF_CAMPAIGN: "false",
        CAO_PRECOMPUTE_PATH: precomputePath,
        GITHUB_OUTPUT: outputPath,
      },
    });
    return {
      ...result,
      outputs: readFileSync(outputPath, "utf8"),
    };
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
}

test("App-auth orchestrators scope read tokens to exactly the precompute candidate set", () => {
  const orchestrator = controlledWorkflows.find(({ name }) => name === "dependabot.md");
  const scope = agentStep(orchestrator.lock, "cao_target_read_scope");
  const result = runReadScope(scope, {
    role: "orchestrator",
    appEnabled: true,
    readRepository: "acme/not-admitted",
    precompute: {
      authorized: true,
      control_role: "orchestrator",
      candidate_repositories: [
        { full_name: "acme/target-a" },
        { full_name: "acme/target-b" },
        { full_name: "acme/target-c" },
      ],
    },
  });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.outputs, /^owner=acme$/m);
  assert.match(result.outputs, /^repositories=target-a,target-b,target-c$/m);
  assert.match(result.outputs, /^full_name=acme\/target-a,acme\/target-b,acme\/target-c$/m);
  assert.doesNotMatch(result.outputs, /not-admitted/);
});

test("worker App read tokens remain scoped to their single dispatched target", () => {
  const worker = controlledWorkflows.find(({ name }) => name === "dependabot-update-planner.md");
  const scope = agentStep(worker.lock, "cao_target_read_scope");
  const result = runReadScope(scope, {
    role: "worker",
    appEnabled: true,
    readRepository: "acme/dispatched-target",
    precompute: {
      authorized: true,
      control_role: "worker",
      candidate_repositories: [{ full_name: "acme/other-target" }],
    },
  });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.outputs, /^owner=acme$/m);
  assert.match(result.outputs, /^repositories=dispatched-target$/m);
  assert.doesNotMatch(result.outputs, /other-target/);
});

test("non-App orchestrator modes retain the control-repository read scope", () => {
  const orchestrator = controlledWorkflows.find(({ name }) => name === "dependabot.md");
  const scope = agentStep(orchestrator.lock, "cao_target_read_scope");
  const result = runReadScope(scope, {
    role: "orchestrator",
    appEnabled: false,
    readRepository: "acme/control",
    precompute: {
      authorized: true,
      control_role: "orchestrator",
      candidate_repositories: [{ full_name: "acme/target" }],
    },
  });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.outputs, /^repositories=control$/m);
});

test("empty App-auth orchestrator batches skip token minting and keep no-op credential resolution", () => {
  const orchestrator = controlledWorkflows.find(({ name }) => name === "dependabot.md");
  const scope = agentStep(orchestrator.lock, "cao_target_read_scope");
  const appToken = agentStep(orchestrator.lock, "cao_target_read_app_token");
  const credential = agentStep(orchestrator.lock, "cao_target_read_credential");
  const result = runReadScope(scope, {
    role: "orchestrator",
    appEnabled: true,
    readRepository: "acme/control",
    precompute: {
      authorized: true,
      control_role: "orchestrator",
      candidate_repositories: [],
    },
  });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.outputs, /^repositories=$/m);
  assert.match(result.outputs, /^candidate_count=0$/m);
  assert.match(appToken.if, /steps\.cao_target_read_scope\.outputs\.repositories != ''/);
  const directory = mkdtempSync(join(tmpdir(), "cao-empty-read-credential-"));
  const outputPath = join(directory, "github-output");
  try {
    const context = {
      env: orchestrator.lock.env,
      vars: { GH_AW_GITHUB_AUTH_MODE: "", GH_AW_GITHUB_READ_APP_ID: "read-app" },
      secrets: {
        GH_AW_GITHUB_READ_APP_PRIVATE_KEY: "read-key",
        GH_AW_GITHUB_READ_PAT: "read-pat",
        GH_AW_GITHUB_TOKEN: "legacy-pat",
        GITHUB_TOKEN: "workflow-token",
      },
      steps: {
        cao_target_read_scope: { outputs: Object.fromEntries(
          result.outputs.trimEnd().split("\n").map(line => line.split("=")),
        ) },
        cao_target_read_app_token: { outputs: { token: "" } },
      },
    };
    const env = Object.fromEntries(Object.entries(credential.env).map(
      ([key, expression]) => [key, String(interpolate(expression, context))],
    ));
    assert.equal(env.CAO_TARGET_READ_TOKEN, "");
    const resolved = spawnSync("bash", ["-c", credential.run], {
      encoding: "utf8",
      env: { ...process.env, ...env, GITHUB_OUTPUT: outputPath },
    });
    assert.equal(resolved.status, 0, resolved.stderr);
    assert.match(resolved.stdout, /"reason":"no-admitted-candidates"/);
    assert.equal(readFileSync(outputPath, "utf8"), "token=\n");
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
});

test("orchestrator App scope fails closed for mixed-owner and over-limit candidate sets", () => {
  const orchestrator = controlledWorkflows.find(({ name }) => name === "dependabot.md");
  const scope = agentStep(orchestrator.lock, "cao_target_read_scope");
  for (const { candidates, reason } of [
    { candidates: [{ full_name: "acme/target" }, { full_name: "other/target" }], reason: /one candidate owner/ },
    {
      candidates: Array.from({ length: 501 }, (_, index) => ({
        full_name: `acme/repo-${String(index).padStart(3, "0")}`,
      })),
      reason: /token limit of 500 repositories/,
    },
  ]) {
    const directory = mkdtempSync(join(tmpdir(), "cao-read-scope-failure-"));
    const precomputePath = join(directory, "control-precompute.json");
    const outputPath = join(directory, "github-output");
    writeFileSync(precomputePath, JSON.stringify({
      authorized: true,
      control_role: "orchestrator",
      candidate_repositories: candidates,
    }));
    try {
      const result = spawnSync("bash", ["-c", scope.run], {
        encoding: "utf8",
        env: {
          ...process.env,
          CAO_ROLE: "orchestrator",
          CAO_READ_APP_ENABLED: "true",
          CAO_READ_REPOSITORY: "acme/control",
          CAO_SELF_CAMPAIGN: "false",
          CAO_PRECOMPUTE_PATH: precomputePath,
          GITHUB_OUTPUT: outputPath,
        },
      });
      assert.notEqual(result.status, 0);
      assert.match(result.stderr, reason);
      assert.equal(existsSync(outputPath), false);
    } finally {
      rmSync(directory, { recursive: true, force: true });
    }
  }
});

test("workers exposing GitHub security toolsets declare the matching target read permission", () => {
  for (const { name, config, controlImport } of workers) {
    const toolsets = config.tools?.github?.toolsets ?? [];
    for (const [toolset, input] of TOOLSET_PERMISSIONS) {
      if (!toolsets.includes(toolset)) continue;
      assert.equal(controlImport.with[input], "read", `${name} exposes ${toolset} tools and must declare ${input}`);
    }
  }
});

test("worker steps that prefetch target security alerts use the target-scoped read credential", () => {
  const prefetching = [];
  for (const { name, controlImport, lock } of workers) {
    const steps = lock.jobs.agent.steps;
    const credentialIndex = steps.findIndex((step) => step.id === "cao_target_read_credential");
    for (const [index, step] of steps.entries()) {
      const script = step.with?.script;
      if (typeof script !== "string" || !SECURITY_ALERT_ROUTE.test(script)) continue;
      prefetching.push(name);
      assert.equal(step.with["github-token"], TARGET_READ_CREDENTIAL, `${name}: ${step.name} must read through the read App`);
      assert.ok(credentialIndex >= 0 && credentialIndex < index, `${name}: ${step.name} must run after credential resolution`);
      if (/\/dependabot\/alerts\b/.test(script)) {
        assert.equal(controlImport.with.read_vulnerability_alerts, "read", `${name} must declare read_vulnerability_alerts`);
      }
      if (/\/code-scanning\/alerts\b/.test(script)) {
        assert.equal(controlImport.with.read_security_events, "read", `${name} must declare read_security_events`);
      }
      if (/\/secret-scanning\/alerts\b/.test(script)) {
        assert.equal(controlImport.with.read_secret_scanning_alerts, "read", `${name} must declare read_secret_scanning_alerts`);
      }
    }
  }
  assert.ok(prefetching.includes("dependabot-update-planner.md"), "Dependabot planner must prefetch target alerts");
});

function dependabotPrefetch() {
  const { lock } = workers.find(({ name }) => name === "dependabot-update-planner.md");
  const step = lock.jobs.agent.steps.find((entry) => entry.name === "Fetch target Dependabot alert evidence");
  assert.ok(step, "missing Dependabot alert prefetch step");
  return step;
}

async function runDependabotPrefetch({
  target = "acme/service",
  control = "acme/control",
  targetPrivate = false,
  controlPrivate = true,
  precompute,
  pages = [[]],
  links = [],
  failure,
  failurePage = 0,
}) {
  const files = new Map([
    ["/tmp/gh-aw/agent/control-precompute.json", JSON.stringify(precompute ?? {
      authorized: true, control_role: "worker", target_repo: target,
    })],
  ]);
  const fs = {
    readFileSync: (path) => {
      if (!files.has(path)) throw new Error(`unexpected read ${path}`);
      return files.get(path);
    },
    writeFileSync: (path, value) => files.set(path, value),
    mkdirSync: () => {},
  };
  const readRequests = [];
  const actionRequests = [];
  let alertPage = 0;
  const github = {
    request: async (route, parameters) => {
      readRequests.push({ route, ...parameters });
      if (route === "GET /repos/{owner}/{repo}") return { data: { private: targetPrivate } };
      assert.equal(parameters.page, undefined, "Dependabot alerts reject page-based pagination");
      const index = alertPage++;
      if (failure && index === failurePage) throw failure;
      return { data: pages[index] ?? [], headers: { link: links[index] } };
    },
  };
  const getOctokit = (token) => ({
    request: async (route, parameters) => {
      actionRequests.push({ token, route, ...parameters });
      return { data: { private: controlPrivate } };
    },
  });
  const warnings = [];
  const core = { info: () => {}, warning: (message) => warnings.push(message) };
  const run = new Function(
    "require", "process", "github", "getOctokit", "core",
    `return (async () => {\n${dependabotPrefetch().with.script}\n})();`,
  );
  await run(
    (id) => {
      assert.equal(id, "node:fs");
      return fs;
    },
    { env: { TARGET_REPO: target, CONTROL_REPO: control, GITHUB_ACTION_TOKEN: "workflow-token" } },
    github,
    getOctokit,
    core,
  );
  const evidence = files.get("/tmp/gh-aw/agent/dependabot-alerts.json");
  return { evidence: evidence && JSON.parse(evidence), readRequests, actionRequests, warnings };
}

test("Dependabot planner reads complete target alert evidence through the target read credential", async () => {
  const step = dependabotPrefetch();
  assert.equal(step.with["github-token"], TARGET_READ_CREDENTIAL);

  const alert = {
    number: 7,
    html_url: "https://github.com/acme/service/security/dependabot/7",
    dependency: { package: { ecosystem: "npm", name: "lodash" }, manifest_path: "package-lock.json", scope: "runtime" },
    security_advisory: { ghsa_id: "GHSA-xxxx-yyyy-zzzz", severity: "high", description: "omitted" },
    security_vulnerability: { vulnerable_version_range: "< 4.17.21", first_patched_version: { identifier: "4.17.21" } },
  };
  const { evidence, readRequests, actionRequests } = await runDependabotPrefetch({
    pages: [Array.from({ length: 100 }, () => alert), [alert]],
    links: ['<https://api.github.com/repositories/123/dependabot/alerts?state=open&per_page=100&after=cursor%2B1>; rel="next"'],
  });

  assert.deepEqual(readRequests.map(({ route, owner, repo, state, after }) => ({ route, owner, repo, state, after })), [
    { route: "GET /repos/{owner}/{repo}", owner: "acme", repo: "service", state: undefined, after: undefined },
    { route: "GET /repos/{owner}/{repo}/dependabot/alerts", owner: "acme", repo: "service", state: "open", after: undefined },
    { route: "GET /repos/{owner}/{repo}/dependabot/alerts", owner: "acme", repo: "service", state: "open", after: "cursor+1" },
  ]);
  assert.deepEqual(
    actionRequests.map(({ token, route, owner, repo }) => ({ token, route, owner, repo })),
    [{ token: "workflow-token", route: "GET /repos/{owner}/{repo}", owner: "acme", repo: "control" }],
    "the workflow token may only read control repository visibility",
  );
  assert.equal(evidence.target_repo, "acme/service");
  assert.equal(evidence.complete, true);
  assert.equal(evidence.alerts.length, 101);
  assert.deepEqual(evidence.alerts[0].security_advisory, { ghsa_id: "GHSA-xxxx-yyyy-zzzz", severity: "high" });
  assert.equal(evidence.alerts[0].dependency.manifest_path, "package-lock.json");
});

test("Dependabot planner uses next links rather than alert counts to determine completeness", async () => {
  for (const count of [0, 100]) {
    const { evidence, readRequests } = await runDependabotPrefetch({
      pages: [Array.from({ length: count }, () => ({ number: 1 }))],
    });
    assert.equal(evidence.complete, true);
    assert.equal(evidence.alerts.length, count);
    assert.equal(readRequests.length, 2);
  }

  const { evidence, readRequests } = await runDependabotPrefetch({
    pages: [[{ number: 1 }], [{ number: 2 }]],
    links: ['<https://api.github.com/repos/acme/service/dependabot/alerts?after=next>; rel="next"'],
  });
  assert.equal(evidence.complete, true);
  assert.deepEqual(evidence.alerts.map(({ number }) => number), [1, 2]);
  assert.equal(readRequests.at(-1).after, "next");
});

test("Dependabot planner rejects invalid or repeated alert cursors", async () => {
  for (const links of [
    ['<not-a-url>; rel="next"'],
    ['<https://api.github.com/repos/acme/service/dependabot/alerts?page=2>; rel="next"'],
    Array(2).fill('<https://api.github.com/repos/acme/service/dependabot/alerts?after=same>; rel="next"'),
  ]) {
    const { evidence } = await runDependabotPrefetch({ pages: [[{ number: 1 }]], links });
    assert.equal(evidence.complete, false);
    assert.equal(evidence.alerts, null);
    assert.equal(evidence.unavailable_reason, "invalid_pagination_cursor");
  }
});

test("Dependabot planner keeps pagination bounded and discards partial alert evidence", async () => {
  const links = Array.from({ length: 100 }, (_, index) =>
    `<https://api.github.com/repos/acme/service/dependabot/alerts?after=cursor-${index}>; rel="next"`);
  const limited = await runDependabotPrefetch({ links });
  assert.equal(limited.evidence.complete, false);
  assert.equal(limited.evidence.alerts, null);
  assert.equal(limited.evidence.unavailable_reason, "pagination_limit_exceeded");
  assert.equal(limited.readRequests.length, 101);

  const failed = await runDependabotPrefetch({
    pages: [[{ number: 1 }]], links,
    failure: Object.assign(new Error("API rate limit exceeded"), { status: 403 }),
    failurePage: 1,
  });
  assert.equal(failed.evidence.complete, false);
  assert.equal(failed.evidence.alerts, null);
  assert.equal(failed.evidence.unavailable_reason, "api_rate_limit");
});

test("Dependabot planner records incomplete evidence when the read credential cannot read alerts", async () => {
  const failure = Object.assign(new Error("Resource not accessible by integration"), { status: 403 });
  const { evidence, warnings } = await runDependabotPrefetch({ failure });

  assert.equal(evidence.complete, false);
  assert.equal(evidence.alerts, null);
  assert.equal(evidence.unavailable_reason, "api_request_failed");
  assert.equal(warnings.length, 1);
});

test("Dependabot planner refuses to read alerts for a target other than the admitted worker target", async () => {
  await assert.rejects(
    runDependabotPrefetch({
      precompute: { authorized: true, control_role: "worker", target_repo: "acme/other" },
    }),
    /does not match the authorized worker target/,
  );
  await assert.rejects(
    runDependabotPrefetch({
      precompute: { authorized: true, control_role: "orchestrator", target_repo: "acme/service" },
    }),
    /does not match the authorized worker target/,
  );
});

test("Dependabot planner reads non-public target alerts only for a private control plane", async () => {
  const privateControl = await runDependabotPrefetch({ targetPrivate: true, controlPrivate: true, pages: [[{ number: 1 }]] });
  assert.equal(privateControl.evidence.complete, true);
  assert.equal(privateControl.evidence.alerts.length, 1);

  const publicTargetPublicControl = await runDependabotPrefetch({ controlPrivate: false, pages: [[{ number: 2 }]] });
  assert.equal(publicTargetPublicControl.evidence.complete, true);

  for (const visibility of [{ controlPrivate: false }, { controlPrivate: null }]) {
    const { evidence, readRequests, warnings } = await runDependabotPrefetch({ targetPrivate: true, ...visibility });
    assert.equal(evidence.complete, false);
    assert.equal(evidence.alerts, null);
    assert.equal(evidence.unavailable_reason, "non_public_target_requires_private_control_plane");
    assert.ok(readRequests.every(({ route }) => !route.endsWith("/dependabot/alerts")), "must not read private alerts");
    assert.equal(warnings.length, 1);
  }

  const unknownTarget = await runDependabotPrefetch({ targetPrivate: null, controlPrivate: false });
  assert.equal(unknownTarget.evidence.unavailable_reason, "non_public_target_requires_private_control_plane");
});

function resiliencePrefetch() {
  const { lock } = workers.find(({ name }) => name === "uk-ai-advisory-operational-resilience.md");
  const step = lock.jobs.agent.steps.find((entry) => entry.name === "Pre-compute recent changes governance context");
  assert.ok(step, "missing UK AI resilience prefetch step");
  return step;
}

const RESILIENCE_DEPENDABOT_ROUTE = "GET /repos/{owner}/{repo}/dependabot/alerts";

async function runResiliencePrefetch({ dependabotPages = [[]], dependabotLinks = [], dependabotFailure } = {}) {
  const files = new Map();
  const fs = {
    existsSync: () => false,
    writeFileSync: (path, value) => files.set(path, value),
    mkdirSync: () => {},
  };
  const requests = [];
  let dependabotPage = 0;
  const github = {
    request: async (route, parameters) => {
      requests.push({ route, ...parameters });
      if (route === "GET /repos/{owner}/{repo}") return { status: 200, data: { private: false } };
      if (route !== RESILIENCE_DEPENDABOT_ROUTE) return { status: 200, data: [] };
      if (parameters.page !== undefined) {
        throw Object.assign(new Error("Pagination using the `page` parameter is not supported."), { status: 400 });
      }
      if (dependabotFailure) throw dependabotFailure;
      const index = dependabotPage++;
      return { status: 200, data: dependabotPages[index] ?? [], headers: { link: dependabotLinks[index] } };
    },
  };
  const warnings = [];
  const core = { info: () => {}, warning: (message) => warnings.push(message) };
  const run = new Function(
    "require", "process", "github", "core",
    `return (async () => {\n${resiliencePrefetch().with.script}\n})();`,
  );
  await run(
    (id) => {
      if (id === "fs") return fs;
      if (id === "path") return { join: (...parts) => parts.join("/") };
      throw new Error(`unexpected require ${id}`);
    },
    { env: { TARGET_REPOSITORY: "acme/service" } },
    github,
    core,
  );
  const evidence = JSON.parse(files.get("/tmp/gh-aw/agent/uk-ai-advisory-operational-resilience/prefetch.json"));
  return { evidence, requests, warnings };
}

const dependabotLink = (cursor) =>
  `<https://api.github.com/repositories/123/dependabot/alerts?state=open&per_page=100&after=${cursor}>; rel="next"`;

test("UK AI resilience reads Dependabot alerts by cursor without the unsupported page parameter", async () => {
  assert.equal(resiliencePrefetch().with["github-token"], TARGET_READ_CREDENTIAL);
  const { evidence, requests } = await runResiliencePrefetch({
    dependabotPages: [[{ number: 1, security_advisory: { severity: "high" } }], [{ number: 2 }]],
    dependabotLinks: [dependabotLink("cursor%2B1")],
  });

  const dependabot = requests.filter(({ route }) => route === RESILIENCE_DEPENDABOT_ROUTE);
  assert.deepEqual(dependabot.map(({ page, after, state, per_page }) => ({ page, after, state, per_page })), [
    { page: undefined, after: undefined, state: "open", per_page: 100 },
    { page: undefined, after: "cursor+1", state: "open", per_page: 100 },
  ]);
  assert.deepEqual(evidence.source_access.dependabot_alerts, { accessible: true, status: 200 });
  assert.deepEqual(evidence.open_dependabot_alerts.map(({ number }) => number), [1, 2]);
  assert.equal(evidence.open_dependabot_alerts[0].severity, "high");
});

test("UK AI resilience keeps the two-page Dependabot bound when following cursors", async () => {
  const { evidence, requests } = await runResiliencePrefetch({
    dependabotPages: [[{ number: 1 }], [{ number: 2 }], [{ number: 3 }]],
    dependabotLinks: [dependabotLink("one"), dependabotLink("two"), undefined],
  });

  const dependabot = requests.filter(({ route }) => route === RESILIENCE_DEPENDABOT_ROUTE);
  assert.deepEqual(dependabot.map(({ after }) => after), [undefined, "one"]);
  assert.deepEqual(evidence.source_access.dependabot_alerts, { accessible: true, status: 200 });
  assert.deepEqual(evidence.open_dependabot_alerts.map(({ number }) => number), [1, 2]);
});

test("UK AI resilience treats malformed or repeated Dependabot cursors as inaccessible", async () => {
  for (const dependabotLinks of [
    ['<not-a-url>; rel="next"'],
    ['<https://api.github.com/repos/acme/service/dependabot/alerts?page=2>; rel="next"'],
  ]) {
    const { evidence } = await runResiliencePrefetch({ dependabotPages: [[{ number: 1 }]], dependabotLinks });
    assert.equal(evidence.source_access.dependabot_alerts.accessible, false);
    assert.deepEqual(evidence.open_dependabot_alerts, []);
  }
});

test("UK AI resilience records Dependabot alerts as inaccessible with the failing status", async () => {
  const { evidence, warnings } = await runResiliencePrefetch({
    dependabotFailure: Object.assign(new Error("Resource not accessible by integration"), { status: 403 }),
  });

  assert.deepEqual(evidence.source_access.dependabot_alerts, { accessible: false, status: 403 });
  assert.deepEqual(evidence.open_dependabot_alerts, []);
  assert.equal(warnings.length, 1);
});

test("UK AI resilience leaves the other prefetch sources on page pagination", async () => {
  const { evidence, requests } = await runResiliencePrefetch();

  for (const route of [
    "GET /repos/{owner}/{repo}/commits",
    "GET /repos/{owner}/{repo}/issues",
    "GET /repos/{owner}/{repo}/code-scanning/alerts",
    "GET /repos/{owner}/{repo}/secret-scanning/alerts",
  ]) {
    const calls = requests.filter((request) => request.route === route);
    assert.deepEqual(calls.map(({ page, per_page }) => ({ page, per_page })), [{ page: 1, per_page: 100 }], route);
  }
  for (const source of ["commits", "security_issues", "code_scanning_alerts", "secret_scanning_alerts", "dependabot_alerts"]) {
    assert.deepEqual(evidence.source_access[source], { accessible: true, status: 200 }, source);
  }
});
