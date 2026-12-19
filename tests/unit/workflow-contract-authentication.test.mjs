import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import {
  REPOSITORY_WORKFLOW_PATTERN,
  readSelfCareGhAwMainRepositoryRelease,
} from "../../scripts/self-care-gh-aw-main-allowlist.mjs";
import { interpolate } from "../helpers/actions-runtime/expressions.mjs";
import {
  controlPrecompute,
  root,
  workflow,
  workflowsDirectory,
} from "./workflow-contract.helpers.mjs";

// Authentication, credential, and action pinning contracts.

function withoutWritePatMetadata(job) {
  const expected = parse(workflow("shared/control.md").split("---")[1])
    .jobs["pre-activation"]["pre-steps"].find(step => step.id === "cao_precompute").env;
  const copy = structuredClone(job);
  for (const step of copy.steps ?? []) {
    for (const key of ["CAO_WRITE_AUTH_MODE", "CAO_WRITE_PAT_VALID"]) {
      if (!Object.hasOwn(step.env ?? {}, key)) continue;
      assert.equal(step.env[key], expected[key], "only reviewed non-secret write PAT metadata may cross pre-activation");
      delete step.env[key];
    }
  }
  return copy;
}

test("write PAT admission metadata reveals only profile and format, never the credential", () => {
  const expected = parse(workflow("shared/control.md").split("---")[1])
    .jobs["pre-activation"]["pre-steps"].find(step => step.id === "cao_precompute").env;
  for (const mode of ["pat", "", "app", "workflow-token"]) {
    for (const token of ["github_pat_never_disclose", "ghp_never_disclose", ""]) {
      const context = {
        env: { CAO_ROLE: "worker", CAO_SELF_CAMPAIGN: "false" }, inputs: {},
        vars: { GH_AW_GITHUB_AUTH_MODE: mode },
        secrets: { GH_AW_GITHUB_WRITE_PAT: token, GH_AW_GITHUB_TOKEN: token },
        github: { repository: "acme/control" },
      };
      assert.ok(["", "pat"].includes(interpolate(expected.CAO_WRITE_AUTH_MODE, context)));
      assert.equal(interpolate(expected.CAO_WRITE_PAT_VALID, context),
        ["pat", ""].includes(mode) && token.startsWith("github_pat_"));
    }
  }
});

test("deterministic workflows pin third-party actions by commit SHA", () => {
  for (const relativePath of [
    join(".github", "workflows", "actions-runtime.yml"),
    join(".github", "workflows", "workflow-contracts.yml"),
    join(".github", "workflows", "copilot-setup-steps.yml"),
    join(".github", "workflows", "enterprise-canary.yml"),
    join(".github", "workflows", "enterprise-stress.yml"),
    join(".github", "workflows", "review-smoke.yml"),
    join(".github", "workflows", "target-read-access-probe.yml"),
  ]) {
    const source = readFileSync(join(root, relativePath), "utf8");
    for (const action of source.matchAll(/^\s*uses:\s+([^./\s][^@\s]+)@([^\s#]+)/gm)) {
      assert.match(action[2], /^[0-9a-f]{40}$/, `${relativePath}: ${action[1]} is mutable`);
    }
  }
});

test("generated workflows and compiler setup pin gh-aw actions to the policy version's immutable revisions", () => {
  const policy = JSON.parse(readFileSync(join(workflowsDirectory, "cao.json"), "utf8"));
  const cache = JSON.parse(readFileSync(join(root, ".github", "aw", "actions-lock.json"), "utf8"));
  const version = policy["gh-aw-version"];
  // With allowlisted SelfCare locks, compile:self-care:gh-aw-main pins the repository-level
  // workflows to the recorded gh-aw release, which the action cache does not hold.
  const repositoryRelease = readSelfCareGhAwMainRepositoryRelease(root);
  const repositoryPins = new Set();
  const files = readdirSync(workflowsDirectory)
    .filter((name) => name.endsWith(".lock.yml") || REPOSITORY_WORKFLOW_PATTERN.test(name)
      || ["agentic-auto-upgrade.yml", "agentic_commands.yml"].includes(name))
    .map((name) => [name, workflow(name)]);
  const setupAction = readFileSync(join(root, ".github", "actions", "setup-gh-aw", "action.yml"), "utf8");
  assert.match(setupAction, /^\s*uses:\s+github\/gh-aw-actions\/setup-cli@/m);
  files.push([".github/actions/setup-gh-aw/action.yml", setupAction]);
  let count = 0;
  for (const [name, source] of files) {
    for (const match of source.matchAll(/^\s*uses:\s+github\/gh-aw-actions\/(setup(?:-cli)?)@([^\s#]+)\s*#\s*(\S+)/gm)) {
      count++;
      const [, action, sha, comment] = match;
      const repositoryLevel = repositoryRelease && REPOSITORY_WORKFLOW_PATTERN.test(name);
      assert.equal(comment, repositoryLevel ? repositoryRelease : version, `${name}: action version`);
      assert.match(sha, /^[0-9a-f]{40}$/, `${name}: mutable action`);
      if (repositoryLevel) {
        repositoryPins.add(sha);
      } else {
        assert.equal(sha, cache.entries[`github/gh-aw-actions/${action}@${version}`]?.sha, `${name}: action pin`);
      }
    }
    assert.doesNotMatch(source, /^\s*uses:\s+github\/gh-aw-actions\/(?:setup|setup-cli)@[^\s#]+(?![^\n]*#)/gm,
      `${name}: gh-aw action is missing a version comment`);
  }
  assert.ok(count > 0, "expected generated gh-aw action references");
  // setup and setup-cli come from one github/gh-aw-actions commit per release.
  assert.ok(repositoryPins.size <= 1, `repository-level workflows pin one ${repositoryRelease} commit`);
});

test("Copilot setup uses Node 24", () => {
  const source = readFileSync(join(root, ".github", "workflows", "copilot-setup-steps.yml"), "utf8");

  assert.match(source, /actions\/setup-node@[0-9a-f]{40}[\s\S]*?node-version: 24[\s\S]*?cache: npm[\s\S]*?run: npm ci/);
});

test("Copilot setup stages explicitly configured evidence with the native downloader", () => {
  const setup = parse(workflow("copilot-setup-steps.yml"));
  const steps = setup.jobs["copilot-setup-steps"].steps;
  const stage = steps.find((step) => step.name === "Stage CAO dashboard evidence");
  assert.equal(stage.run, "go run ./cmd/gh-cao download");
  assert.ok(steps.find((step) => step.uses?.startsWith("actions/setup-go@")));
  assert.equal(stage.env.DASHBOARD_DATA_URL, "${{ vars.CAO_DASHBOARD_DATA_URL }}");
  assert.equal(stage.if, "vars.CAO_DASHBOARD_DATA_URL != ''");
  const unavailable = steps.find((step) => step.name === "Report unconfigured operational evidence");
  assert.equal(unavailable.if, "vars.CAO_DASHBOARD_DATA_URL == ''");
  assert.match(unavailable.run, /explicitly acquired verified snapshot in \.cao/);
  assert.match(unavailable.run, /Pages is synthetic demo data, not a fallback/);
  assert.doesNotMatch(stage.run, /github\.io|--fixture/);
  assert.doesNotMatch(steps.map((step) => step.run ?? "").join("\n"),
    /\bgh[ \t]+extension[ \t]+(?:install|upgrade)|\bmake[ \t]+build\b|\bgo[ \t]+build\b|activity\/cao\.mjs/);
});

test("agentic and deterministic CAO workflows never invoke the retired JavaScript CLI", () => {
  const sources = readdirSync(workflowsDirectory).filter((name) => name.endsWith(".md"));
  const names = [
    ...sources,
    ...sources.map((name) => name.replace(/\.md$/, ".lock.yml")),
    ...readdirSync(join(workflowsDirectory, "shared")).filter((name) => name.endsWith(".md")).map((name) => `shared/${name}`),
    "cao-validate.yml",
  ];
  for (const name of names) {
    assert.doesNotMatch(workflow(name),
      /\bnode[ \t]+(?:[^\s]*\/)?activity\/|activity\/commands\//m,
      `${name} must not invoke the retired JavaScript agent runtime`);
  }
});

test("agent guidance documents prepared native queries without runtime installation fallbacks", () => {
  for (const file of [
    ".github/cao/instructions.md",
    ".github/cao/instructions/gh-cao.md",
    ".github/cao/instructions/dashboard-analysis.md",
    ".github/cao/instructions/gh-cao/workflow-runtime.md",
  ]) {
    const source = readFileSync(join(root, file), "utf8");
    assert.match(source, /gh cao/);
    assert.match(source, /(?:[Nn]ever|not|Do not)[\s\S]*?(?:build|install)[\s\S]*?(?:gh cao|extension)/);
    assert.doesNotMatch(source, /activity\/cao\.mjs|activity\/commands\/|under `activity\/`/);
  }
});

test("Copilot setup installs and caches every npm package's locked dependencies", () => {
  const setup = parse(readFileSync(join(root, ".github", "workflows", "copilot-setup-steps.yml"), "utf8"));
  const steps = setup.jobs["copilot-setup-steps"].steps;
  const node = steps.find((step) => step.uses?.startsWith("actions/setup-node@"));
  const lockfiles = node.with["cache-dependency-path"].trim().split("\n");
  assert.deepEqual(lockfiles.sort(), [
    "dashboard/site/package-lock.json",
    "package-lock.json",
    "server/spec/package-lock.json",
  ]);
  for (const directory of [".", "dashboard/site", "server/spec"]) {
    const install = steps.find((step) =>
      (step["working-directory"] ?? ".") === directory && step.run === "npm ci"
    );
    assert.ok(install, `missing locked dependency install in ${directory}`);
    assert.ok(steps.indexOf(node) < steps.indexOf(install));
  }
});

test("Copilot setup installs the Go lint tooling used by server CI", () => {
  const setup = parse(readFileSync(join(root, ".github", "workflows", "copilot-setup-steps.yml"), "utf8"));
  const ci = parse(readFileSync(join(root, ".github", "workflows", "cgo.yml"), "utf8"));
  const steps = setup.jobs["copilot-setup-steps"].steps;
  const ciSteps = ci.jobs["server-quality"].steps;
  const go = steps.find((step) => step.name === "Set up Go");
  const lint = steps.find((step) => step.name === "Install golangci-lint");
  const ciGo = ciSteps.find((step) => step.uses?.startsWith("actions/setup-go@"));

  assert.ok(go);
  assert.ok(lint);
  assert.equal(go.uses, ciGo.uses);
  assert.equal(go.with["go-version"], ciGo.with["go-version"]);
  const ciModuleDownload = ciSteps.find((step) => step.name === "Download Go modules");
  assert.notEqual(ciGo.with.cache, false, "CI reuses the server compiler and module cache");
  assert.match(ciGo.with["cache-dependency-path"], /server\/go\.sum/);
  assert.equal(ciModuleDownload?.run, "go -C server mod download");
  assert.ok(ciSteps.indexOf(ciGo) < ciSteps.indexOf(ciModuleDownload));
  assert.equal(lint.run, ciSteps.find((step) => step.name === "Install golangci-lint").run);
  assert.ok(steps.indexOf(go) < steps.indexOf(lint));
});

test("root CAO workflows use organization-billed Copilot authentication", () => {
  const rootCampaignWorkflowIds = [
    "cao-evolution-failures-investigator",
    "cao-evolution-compiler-security",
    "cao-evolution",
    "cao-evolution-efficiency",
    "cao-evolution-integrity",
    "cao-evolution-reliability",
    "dependabot-update-planner",
    "dependabot",
    "optimization-token-auditor",
    "optimization-token-optimizer",
    "optimization",
  ];
  const rootManifest = readFileSync(join(root, "aw.yml"), "utf8");

  assert.doesNotMatch(rootManifest, /COPILOT_GITHUB_TOKEN/);

  for (const workflowId of rootCampaignWorkflowIds) {
    const source = workflow(`${workflowId}.md`);
    const lock = workflow(`${workflowId}.lock.yml`);

    assert.match(source, /copilot-requests: write/, `${workflowId}.md must use organization billing`);
    assert.doesNotMatch(source, /COPILOT_GITHUB_TOKEN/, `${workflowId}.md must not use PAT inference`);
    assert.match(lock, /copilot-requests: write/, `${workflowId}.lock.yml must grant Copilot requests`);
    assert.match(lock, /COPILOT_GITHUB_TOKEN: \$\{\{ github\.token \}\}/, `${workflowId}.lock.yml must use the workflow token`);
    assert.doesNotMatch(lock, /secrets\.COPILOT_GITHUB_TOKEN/, `${workflowId}.lock.yml must not declare the Copilot PAT secret`);
  }
});

test("repository-local SelfCare uses organization-billed Copilot authentication", () => {
  const rootManifest = readFileSync(join(root, "aw.yml"), "utf8");
  const selfCareManifest = readFileSync(join(root, "self-care", "aw.yml"), "utf8");
  const workflowIds = [
    "self-care-accessibility-checker",
    "self-care-agent-discoverability",
    "self-care-cli-consistency",
    "self-care-code-improvement",
    "self-care-dashboard-data-schema",
    "self-care-dashboard-debug-logging",
    "self-care-dashboard-performance",
    "self-care-data-acquisition-audit",
    "self-care-dashboard-language-refactor",
    "self-care-dashboard-review",
    "self-care-docs-build-time-investigator",
    "self-care-docs-maintainer",
    "self-care-glossary",
    "self-care-pages-health",
    "self-care-primer-brand-checker",
    "self-care-reactive-ui-expert",
    "self-care-server-go-logging",
    "self-care-specs-maintainer",
    "self-care",
  ];

  assert.doesNotMatch(rootManifest, /\.github\/workflows\/self-care(?:-[\w-]+)?\.md/);
  assert.match(selfCareManifest, /description: Repository-local/);
  assert.match(selfCareManifest, /\.github\/workflows\/self-care\.md/);
  assert.match(selfCareManifest, /\.github\/workflows\/self-care-data-acquisition-audit\.md/);
  assert.match(selfCareManifest, /\.github\/workflows\/self-care-docs-build-time-investigator\.md/);
  assert.match(selfCareManifest, /\.github\/workflows\/self-care-docs-maintainer\.md/);
  for (const workflowId of workflowIds) {
    const source = workflow(`${workflowId}.md`);
    const lock = workflow(`${workflowId}.lock.yml`);

    assert.match(source, /copilot-requests: write/, `${workflowId}.md must use organization billing`);
    assert.doesNotMatch(source, /COPILOT_GITHUB_TOKEN/, `${workflowId}.md must not mix auth profiles`);
    assert.match(lock, /copilot-requests: write/, `${workflowId}.lock.yml must grant Copilot requests`);
    assert.match(lock, /COPILOT_GITHUB_TOKEN: \$\{\{ github\.token \}\}/, `${workflowId}.lock.yml must use the workflow token`);
  }
});

test("compiled self-campaign jobs select the workflow token rather than configured fleet credentials", () => {
  for (const name of readdirSync(workflowsDirectory).filter(name => /^self-care(?:-[\w-]+)?\.md$/.test(name))) {
    const source = parse(workflow(name).split("---")[1]);
    const lock = parse(workflow(name.replace(/\.md$/, ".lock.yml")));
    assert.equal(source.imports.find(entry => entry.uses === "shared/control.md").with.self_campaign, true, name);
    assert.equal(lock.env.CAO_SELF_CAMPAIGN, "true", name);
    assert.equal(source.tools.github.mode, "gh-proxy", name);
    assert.equal(source.checkout["github-token"], "${{ github.token }}", name);
    for (const job of [lock.jobs.agent, lock.jobs.safe_outputs]) {
      const checkouts = job?.steps?.filter(step => step.uses?.startsWith("actions/checkout@")) ?? [];
      for (const checkout of checkouts) {
        if (checkout.with.repository === "github/gh-aw") {
          // Locks compiled by a gh-aw development build fetch its public actions folder without credentials.
          assert.match(checkout.name, /^(?:Checkout|Restore) actions folder$/, name);
          assert.match(checkout.with["sparse-checkout"], /^actions(?:\/setup)?$/m, name);
          assert.equal(checkout.with.token, undefined, name);
          assert.equal(checkout.with["persist-credentials"], false, name);
          continue;
        }
        assert.equal(checkout.with.repository, undefined, name);
        assert.equal(checkout.with.token, "${{ github.token }}", name);
      }
    }
    const steps = Object.values(lock.jobs).flatMap(job => job.steps ?? []);
    const precompute = steps.find(step => step.id === "cao_precompute");
    const read = steps.find(step => step.id === "cao_target_read_credential");
    const write = steps.filter(step => step.with?.["github-token"]?.includes("steps.safe-outputs-app-token.outputs.token"));
    const appSteps = steps.filter(step => step.uses?.startsWith("actions/create-github-app-token@"));
    assert.ok(write.length > 0 && appSteps.length > 0, name);
    for (const mode of ["app", "pat", ""]) {
      const context = {
        env: { ...lock.env, CAO_GITHUB_APP_ID: "app-id", CAO_GITHUB_APP_PRIVATE_KEY: "app-key", CAO_GITHUB_TOOLS: "true" },
        github: { repository: "acme/control", token: "workflow-token" },
        vars: { GH_AW_GITHUB_AUTH_MODE: mode, GH_AW_GITHUB_READ_APP_ID: "read-app", GH_AW_GITHUB_WRITE_APP_ID: "write-app" },
        secrets: {
          GH_AW_GITHUB_READ_APP_PRIVATE_KEY: "read-key", GH_AW_GITHUB_WRITE_APP_PRIVATE_KEY: "write-key",
          GH_AW_GITHUB_READ_PAT: "read-pat", GH_AW_GITHUB_WRITE_PAT: "write-pat", GH_AW_GITHUB_TOKEN: "legacy-pat",
        },
        steps: { cao_admission: { outputs: { authorized: "true" } } },
      };
      assert.equal(interpolate(precompute.env.CAO_AUTH_MODE, context), "workflow-token", name);
      assert.equal(interpolate(read.env.CAO_TARGET_READ_TOKEN, context), "workflow-token", name);
      for (const step of appSteps) {
        if (step.id.startsWith("cao_")) {
          assert.ok(!interpolate(step.if, context), `${name}: ${step.id}`);
        } else {
          assert.equal(interpolate(step.env.GH_AW_IGNORE_IF_MISSING_PRIVATE_KEY, context), "", `${name}: ${step.id}`);
        }
      }
      for (const step of write) assert.equal(interpolate(step.with["github-token"], context), "workflow-token", name);
    }
  }
});

test("Repo Assist uses configured CAO GitHub authentication and organization-billed Copilot", () => {
  const workflowIds = [
    "repo-assist",
    "repo-assist-issue-triage",
    "repo-assist-issue-fix",
    "repo-assist-maintenance",
    "repo-assist-pr-upkeep",
  ];

  for (const workflowId of workflowIds) {
    const source = workflow(`${workflowId}.md`);
    const lock = workflow(`${workflowId}.lock.yml`);
    const precomputeStep = /\n\s+- name: Run CAO control precompute\n[\s\S]*?(?=\n\s+- name: )/.exec(lock)?.[0];

    assert.match(source, /uses: shared\/control\.md/, `${workflowId}.md must use shared CAO authentication`);
    assert.match(source, /engine: copilot/, `${workflowId}.md must use Copilot`);
    assert.match(source, /copilot-requests: write/, `${workflowId}.md must use organization billing`);
    assert.doesNotMatch(source, /COPILOT_GITHUB_TOKEN/, `${workflowId}.md must not select token billing`);

    assert.ok(precomputeStep, `${workflowId}.lock.yml must include CAO precompute`);
    assert.match(precomputeStep, /CAO_CONTROL_READ_TOKEN:.*steps\.cao_pre_activation_app_token\.outputs\.token/);
    assert.match(precomputeStep, /github-token: \$\{\{ github\.token \}\}/);
    assert.match(precomputeStep, /CAO_READ_APP_PRIVATE_KEY:/);
    assert.match(precomputeStep, /CAO_READ_PAT:/);
    assert.match(precomputeStep, /GH_AW_GITHUB_AUTH_MODE == 'pat'/);
    assert.match(precomputeStep, /GH_AW_GITHUB_READ_PAT/);
    const precompute = parse(lock).jobs.pre_activation.steps.find(step => step.id === "cao_precompute");
    assert.doesNotMatch(JSON.stringify(withoutWritePatMetadata({ steps: [precompute] })),
      /secrets\.GH_AW_GITHUB_WRITE_PAT/, `${workflowId}.lock.yml precompute must not receive write PATs`);
    assert.doesNotMatch(
      precomputeStep,
      /GH_AW_GITHUB_AUTH_MODE != 'pat' && secrets\.GH_AW_GITHUB_READ_PAT/,
      `${workflowId}.lock.yml must not fall back from App mode to a PAT`,
    );
    assert.match(
      lock,
      /Start CLI Proxy[\s\S]*?GH_TOKEN: \$\{\{ steps\.cao_target_read_credential\.outputs\.token \}\}/,
      `${workflowId}.lock.yml CLI discovery must use the shared target read credential`,
    );
    assert.match(
      lock,
      /GITHUB_MCP_SERVER_TOKEN: \$\{\{ steps\.cao_target_read_credential\.outputs\.token \}\}/,
      `${workflowId}.lock.yml GitHub tools must use the shared target read credential`,
    );

    assert.match(lock, /copilot-requests: write/, `${workflowId}.lock.yml must grant Copilot requests`);
    assert.match(lock, /COPILOT_GITHUB_TOKEN: \$\{\{ github\.token \}\}/, `${workflowId}.lock.yml must use the workflow token`);
    assert.doesNotMatch(lock, /secrets\.COPILOT_GITHUB_TOKEN/, `${workflowId}.lock.yml must not use a Copilot token secret`);
  }
});

test("public read-only operation uses the built-in token without widening access", () => {
  const authentication = readFileSync(join(root, "docs", "authentication.md"), "utf8");
  const configuration = readFileSync(join(root, "docs", "configuration.md"), "utf8");
  const controlSource = readFileSync(join(root, ".github", "workflows", "shared", "control.mjs"), "utf8");
  const control = workflow("shared/control.md");
  const precompute = controlPrecompute();

  assert.match(control, /CAO_READ_PAT:.*GH_AW_GITHUB_READ_PAT/);
  assert.match(control, /CAO_LEGACY_READ_TOKEN:.*secrets\.GH_AW_GITHUB_READ_PAT.*secrets\.GH_AW_GITHUB_TOKEN/);
  assert.match(control, /CAO_WORKFLOW_TOKEN: \$\{\{ github\.token \}\}/);
  assert.match(precompute, /\{id, full_name, archived, disabled, private, pushed_at, default_branch\}/);
  assert.match(authentication, /App or PAT is not required for a bounded `review` run when every target repository is public/);
  assert.match(authentication, /use `review` mode and keep safe outputs in the current control repository/);
  assert.match(authentication, /configure an App or eligible fine-grained PAT for private targets, and use an App when internal-repository access or a required API is unsupported by the host's PAT implementation/);
  assert.match(authentication, /report incomplete and produce no speculative result/);
  assert.match(authentication, /conditional requests/);
  assert.match(authentication, /`ETag`/);
  assert.match(authentication, /`If-None-Match`/);
  assert.match(authentication, /GraphQL/);
  assert.match(controlSource, /const GITHUB_API_CACHE_DURATION = "60s";/);
  assert.match(controlSource, /const args = \["api", "--cache", GITHUB_API_CACHE_DURATION\];/);
  assert.match(configuration, /Configure a GitHub App or fine-grained PAT profile for cross-repository access/);
  assert.match(control, /cannot read target evidence required by the importing workflow, stop that analysis and report it as incomplete/);
  assert.match(control, /persist response `ETag` values and send them as `If-None-Match`/);
  assert.match(control, /prefer one bounded GraphQL query/);
  assert.match(control, /do not silently reduce the requested analysis to the subset the token can read/);
});

test("authentication preserves explicit credential boundaries and informed PAT consent", () => {
  const authentication = readFileSync(join(root, "docs", "authentication.md"), "utf8");
  const normalizedAuthentication = authentication.replace(/\s+/g, " ");
  const control = workflow("shared/control.md");
  const precompute = controlPrecompute();

  assert.match(control, /github-app:\n\s+client-id: .*?\(vars\.GH_AW_GITHUB_AUTH_MODE == 'app' \|\| vars\.GH_AW_GITHUB_AUTH_MODE == ''\) && vars\.GH_AW_GITHUB_READ_APP_ID/);
  assert.match(control, /private-key: .*?\(vars\.GH_AW_GITHUB_AUTH_MODE == 'app' \|\| vars\.GH_AW_GITHUB_AUTH_MODE == ''\) && secrets\.GH_AW_GITHUB_READ_APP_PRIVATE_KEY/);
  assert.match(control, /safe-outputs:\n\s+github-app:\n\s+client-id: .*?\(vars\.GH_AW_GITHUB_AUTH_MODE == 'app' \|\| vars\.GH_AW_GITHUB_AUTH_MODE == ''\) && vars\.GH_AW_GITHUB_WRITE_APP_ID/);
  assert.match(control, /private-key: .*?\(vars\.GH_AW_GITHUB_AUTH_MODE == 'app' \|\| vars\.GH_AW_GITHUB_AUTH_MODE == ''\) && secrets\.GH_AW_GITHUB_WRITE_APP_PRIVATE_KEY/);
  assert.match(control, /^github-token: .*?vars\.GH_AW_GITHUB_AUTH_MODE == 'pat' && secrets\.GH_AW_GITHUB_READ_PAT.*?GH_AW_GITHUB_AUTH_MODE == '' && secrets\.GH_AW_GITHUB_READ_PAT/m);
  assert.doesNotMatch(control, /GH_AW_GITHUB_AUTH_MODE != 'pat' && secrets\.GH_AW_GITHUB_(?:READ|WRITE)_PAT/);
  assert.match(
    control,
    /safe-outputs:[\s\S]*?github-token: .*?env\.CAO_ROLE == 'orchestrator' && \(\(inputs\.safe_output_mode.*?== github\.repository && github\.token \|\| vars\.GH_AW_GITHUB_AUTH_MODE == 'pat'.*?GH_AW_GITHUB_WRITE_PAT.*?GH_AW_GITHUB_AUTH_MODE == '' && secrets\.GH_AW_GITHUB_WRITE_PAT/,
  );
  assert.match(control, /ignore-if-missing: true/);
  assert.doesNotMatch(control, /repositories: \["\*"\]/);
  assert.match(
    control,
    /safe-outputs:\n\s+github-app:\n\s+client-id:[\s\S]*?ignore-if-missing: true\n\s+repositories:\n\s+- \$\{\{ env\.CAO_ROLE == 'direct' && inputs\.safe_output_mode == 'live' && inputs\.target_repo \|\| inputs\.safe_output_repo \|\| github\.repository \}\}/,
  );
  assert.doesNotMatch(control, /PAT_SLOTS|CAO_(?:READ|WRITE)_PAT_\d/);
  assert.match(control, /CAO_LEGACY_READ_TOKEN: .*?vars\.GH_AW_GITHUB_AUTH_MODE == '' && \(secrets\.GH_AW_GITHUB_READ_PAT \|\| secrets\.GH_AW_GITHUB_TOKEN\)/);
  assert.match(control, /CAO_WORKFLOW_TOKEN: \$\{\{ github\.token \}\}/);
  assert.match(control, /name: Resolve CAO GitHub read scope[\s\S]*?CAO_READ_REPOSITORY: \$\{\{ github\.aw\.import-inputs\.read_repository \}\}/);
  assert.match(control, /name: Generate CAO target-scoped read App token[\s\S]*?owner: \$\{\{ steps\.cao_target_read_scope\.outputs\.owner \}\}/);
  assert.match(control, /permission-vulnerability-alerts: "\$\{\{ github\.aw\.import-inputs\.read_vulnerability_alerts \}\}"/);
  assert.match(control, /name: Resolve CAO target read credential[\s\S]*?GH_AW_GITHUB_READ_PAT/);
  assert.match(control, /tools:\n\s+github:[\s\S]*?github-token: \$\{\{ steps\.cao_target_read_credential\.outputs\.token \}\}/);
  assert.match(authentication, /Select a profile explicitly rather than relying on legacy precedence/);
  assert.match(authentication, /In `pat` mode,[\s\S]*?do\s+not fall through to App credentials or legacy PAT secrets/);
  assert.match(authentication, /Missing PAT secrets and cross-owner targets fail closed/);
  assert.match(authentication, /`app` mode,[\s\S]*?fail closed instead of borrowing PAT credentials/);
  assert.match(authentication, /A PAT is not a substitute for repository or organization access/);
  assert.match(normalizedAuthentication, /PAT-authenticated runs can target and read repositories and route safe outputs only within that owner, even if `allowed-owners` includes others; cross-owner runs require GitHub App authentication/);
  assert.match(normalizedAuthentication, /only fine-grained PATs with the `github_pat_` prefix; classic and unrecognized token formats fail closed/);
  assert.match(authentication, /Every endpoint required by the installed campaign supports the chosen token/);
  assert.match(authentication, /\[creating a check run\]\([^)]+\) requires a GitHub App, while reading checks is a different operation/);
  assert.match(authentication, /Do not substitute a classic PAT to work around an\s+endpoint gap/);
  assert.match(authentication, /Obtain explicit confirmation to proceed/);
  assert.match(authentication, /presence of an existing PAT secret, is not consent/);
  assert.match(authentication, /CAO installation does not require Copilot organization billing/);
  assert.match(authentication, /verifying it up front is completely optional/);
  assert.match(authentication, /most user tokens cannot read organization billing/);
  assert.match(authentication, /Customers may author workflows with another gh-aw-supported engine\/provider/);
  assert.match(authentication, /does not support `COPILOT_GITHUB_TOKEN` inference fallback/);
});

test("CAO workflows bind GitHub tools to exact declared read permissions", () => {
  const permissionInputs = new Map([
    ["actions", "read_actions"],
    ["checks", "read_checks"],
    ["contents", "read_contents"],
    ["issues", "read_issues"],
    ["packages", "read_packages"],
    ["pull-requests", "read_pull_requests"],
    ["secret-scanning-alerts", "read_secret_scanning_alerts"],
    ["security-events", "read_security_events"],
    ["statuses", "read_statuses"],
    ["vulnerability-alerts", "read_vulnerability_alerts"],
  ]);

  for (const name of readdirSync(workflowsDirectory).filter((entry) => entry.endsWith(".md"))) {
    const source = workflow(name);
    if (!/uses: shared\/control\.md/.test(source)) continue;

    const frontmatter = /^---\n([\s\S]*?)\n---/.exec(source)?.[1];
    assert.ok(frontmatter, `${name} must have frontmatter`);
    const config = parse(frontmatter);
    const controlImport = config.imports.find((entry) => entry?.uses === "shared/control.md");
    assert.ok(controlImport, `${name} must import shared control`);

    const expected = [...permissionInputs]
      .filter(([permission]) => config.permissions?.[permission] === "read")
      .map(([, input]) => input)
      .sort();
    const actual = Object.entries(controlImport.with)
      .filter(([input, value]) => input.startsWith("read_") && value === "read")
      .map(([input]) => input)
      .sort();
    assert.deepEqual(actual, expected, `${name} must pass its exact read permission set`);

    const lock = workflow(name.replace(/\.md$/, ".lock.yml"));
    assert.match(lock, /name: Resolve CAO target read credential/, `${name} must resolve shared target authentication`);
    if (config.tools?.github === false) {
      assert.equal(controlImport.with.github_tools, false, `${name} must disable unused shared GitHub authentication`);
      continue;
    }
    if (name === "modernization-system.md") {
      assert.equal(controlImport.with.role, "standalone");
      assert.equal(config.tools.github["github-token"], "${{ steps.modernization_system_read.outputs.token }}");
      const steps = parse(lock).jobs.agent.steps;
      const scope = steps.find(step => step.id === "modernization_system_scope");
      const app = steps.find(step => step.id === "modernization_system_app");
      assert.match(scope.with.script, /runtime\.systemContext\(\)/);
      assert.equal(app.with.owner, "${{ steps.modernization_system_scope.outputs.owner }}");
      assert.equal(app.with.repositories, "${{ steps.modernization_system_scope.outputs.repositories }}");
      assert.ok(Object.entries(app.with).filter(([key]) => key.startsWith("permission-")).every(([, value]) => value === "read"));
      assert.match(lock, /GITHUB_MCP_SERVER_TOKEN: \$\{\{ steps\.modernization_system_read\.outputs\.token \}\}/);
      continue;
    }
    assert.match(
      lock,
      /(?:GH_TOKEN|GITHUB_MCP_SERVER_TOKEN): \$\{\{ steps\.cao_target_read_credential\.outputs\.token \}\}/,
      `${name} GitHub tools must use shared target authentication`,
    );
    assert.doesNotMatch(lock, /permission-[a-z-]+: null/, `${name} App permissions must be valid action inputs`);
  }
});









test("Dependabot planner scopes its read token to the dispatched target", () => {
  const source = workflow("dependabot-update-planner.md");
  const generated = workflow("dependabot-update-planner.lock.yml");
  const scopeStep = /\n\s+- name: Resolve CAO GitHub read scope\n\s+id: cao_target_read_scope[\s\S]*?(?=\n\s+- name: )/.exec(generated)?.[0];
  const appTokenStep = /\n\s+- name: Generate CAO target-scoped read App token\n\s+id: cao_target_read_app_token[\s\S]*?(?=\n\s+- name: )/.exec(generated)?.[0];
  const credentialStep = /\n\s+- name: Resolve CAO target read credential\n\s+id: cao_target_read_credential[\s\S]*?(?=\n\s+- name: )/.exec(generated)?.[0];

  assert.ok(scopeStep, "missing target read scope step");
  assert.ok(appTokenStep, "missing target-scoped App token step");
  assert.ok(credentialStep, "missing target-scoped credential selection step");
  assert.match(source, /read_vulnerability_alerts: read/);
  assert.match(appTokenStep, /owner: \$\{\{ steps\.cao_target_read_scope\.outputs\.owner \}\}/);
  assert.match(appTokenStep, /repositories: \$\{\{ steps\.cao_target_read_scope\.outputs\.repositories \}\}/);
  assert.match(appTokenStep, /permission-vulnerability-alerts: "?read"?/);
  assert.doesNotMatch(appTokenStep, /github\.repository_(owner|name)|github\.event\.repository\.name/);
  assert.match(
    credentialStep,
    /GH_AW_GITHUB_AUTH_MODE == 'pat' && secrets\.GH_AW_GITHUB_READ_PAT/,
  );
  assert.match(generated, /GITHUB_MCP_SERVER_TOKEN: \$\{\{ steps\.cao_target_read_credential\.outputs\.token \}\}/);
});

test("safe-output write App token scopes to the admitted safe-output repository", () => {
  const generated = workflow("dependabot-update-planner.lock.yml");
  const writeAppTokenStep = /\n\s+- name: Generate GitHub App token\n\s+id: safe-outputs-app-token[\s\S]*?(?=\n\s+- name: )/.exec(generated)?.[0];

  assert.ok(writeAppTokenStep, "missing safe-outputs App token step");
  assert.match(writeAppTokenStep, /owner: \$\{\{ github\.repository_owner \}\}/);
  assert.match(writeAppTokenStep, /repositories: \$\{\{ env\.CAO_ROLE == 'direct' && inputs\.safe_output_mode == 'live' && inputs\.target_repo \|\| inputs\.safe_output_repo \|\| github\.repository \}\}/);
  assert.doesNotMatch(writeAppTokenStep, /github\.event\.repository\.name/);
  assert.doesNotMatch(writeAppTokenStep, /repositories: \["\*"\]|repositories: \*/);
});

test("PAT checkout expressions select only the read PAT and fail closed when it is absent", () => {
  const context = {
    vars: { GH_AW_GITHUB_AUTH_MODE: "pat" },
    github: { repository: "acme/control", token: "workflow-token", job: "safe_outputs" },
    inputs: { target_repo: "acme/target", safe_output_repo: "acme/control", safe_output_mode: "review" },
    secrets: { GITHUB_TOKEN: "never-fallback", GH_AW_GITHUB_WRITE_PAT: "never-read-write" },
    steps: {},
  };
  let count = 0;
  for (const name of readdirSync(workflowsDirectory).filter(name => name.endsWith(".md"))) {
    const source = parse(workflow(name).split("---")[1]);
    const checkouts = Array.isArray(source.checkout) ? source.checkout : [source.checkout];
    for (const checkout of checkouts) {
      const expression = checkout?.["github-token"];
      if (!expression?.includes("GH_AW_GITHUB_AUTH_MODE == 'pat'")) continue;
      count++;
      assert.ok(!interpolate(expression, context), `${name} missing read PAT must not select another credential`);
      assert.equal(interpolate(expression, {
        ...context, secrets: { ...context.secrets, GH_AW_GITHUB_READ_PAT: "read-pat" },
      }), "read-pat", name);
    }
  }
  assert.ok(count > 0);
});

test("PAT credentials use a single read/write pair, no environments, and write PATs only in safe-output jobs", () => {
  const files = readdirSync(workflowsDirectory).filter(name => name.endsWith(".lock.yml") || name === "cao-validate.yml");
  const control = workflow("shared/control.md");
  assert.match(control, /checkout:\n\s+pull-request: false/, "agent PR checkout must not receive the safe-output write token");
  assert.ok(files.length > 0);
  for (const name of files) {
    const source = workflow(name);
    assert.doesNotMatch(source, /secrets\[/, `${name} must not index the secrets context dynamically`);
    assert.doesNotMatch(source, /CAO_(?:CONTROL|TARGET)_(?:READ|WRITE)_PAT\b(?!:)|secrets\.CAO_PAT_/, `${name} must use the current owner PAT pair`);
    for (const [jobName, job] of Object.entries(parse(source).jobs ?? {})) {
      assert.equal(job.environment, undefined, `${name} ${jobName} must not require a deployment environment`);
      const body = JSON.stringify(job);
      assert.doesNotMatch(body, /PAT_SLOTS|secrets\.CAO_(READ|WRITE)_PAT_\d/, `${name} ${jobName} must not route PAT slots`);
      if (["pre_activation", "activation", "agent", "detection"].includes(jobName)) {
        assert.doesNotMatch(JSON.stringify(withoutWritePatMetadata(job)),
          /CAO_WRITE_PAT_\d|GH_AW_GITHUB_WRITE_PAT\b/, `${name} ${jobName} must not receive a write PAT`);
      }
    }
  }
});
