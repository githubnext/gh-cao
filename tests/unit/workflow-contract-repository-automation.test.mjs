import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import { generatedJobs, root, workflow } from "./workflow-contract.helpers.mjs";

// Repository maintenance automation and release workflow contracts.

test("Wiremap maintenance grants matchable rules for native fmt and verify", () => {
  const source = workflow("wiremap-architecture-maintainer.md");
  const config = parse(source.split("---")[1]);
  assert.deepEqual(config.network.allowed, []);
  assert.deepEqual(config["safe-outputs"]["create-pull-request"]["allowed-files"], ["wiremap/model.txt", "wiremap/evidence.txt"]);
  for (const command of ["wiremap/.tmp/bin/wiremap fmt", "node wiremap/scripts/wiremap.mjs verify BASE CANDIDATE"]) {
    assert.ok(source.includes(`\`${command}\``), `missing required validation: ${command}`);
  }
  // Copilot CLI matches only the parsed command, so verify needs the bare `node`
  // grant; argument-scoped entries never match.
  assert.ok(config.tools.bash.includes("node") && config.tools.bash.includes("wiremap/.tmp/bin/wiremap"));
  assert.deepEqual(config.tools.bash.filter((entry) => /^node\b/.test(entry) && entry !== "node"), []);
  // Copilot CLI enforces the compiled --allow-tool rules, so check the lock too.
  const lockGrants = new Set(workflow("wiremap-architecture-maintainer.lock.yml").match(/shell\(node\b[^)]*\)/g));
  assert.deepEqual([...lockGrants], ["shell(node)"]);
});

test("LikeC4 daily maintenance confines draft PRs to architecture sources and docs", () => {
  const source = workflow("likec4-architecture-maintainer.md");
  const config = parse(source.split("---")[1]);
  assert.equal(config.on.schedule, "daily");
  // The queue launches with the job token, so its runs are dispatched by the Actions bot.
  assert.deepEqual(config.on.bots, ["github-actions[bot]"]);
  assert.deepEqual(config.on.workflow_dispatch.inputs.work_queue_dispatch, { type: "string" });
  assert.deepEqual(config.imports, ["shared/work-queue.md", "shared/work-queue-schedule.md"]);
  assert.equal(config.on["skip-if-match"], 'is:pr is:open "gh-aw-workflow-id: likec4-architecture-maintainer" in:body');
  assert.equal(config.if, "github.repository == 'githubnext/gh-cao' && github.ref == format('refs/heads/{0}', github.event.repository.default_branch)");
  assert.deepEqual(config.permissions, {
    contents: "read", "pull-requests": "read", "copilot-requests": "write",
  });
  assert.equal(config.checkout.ref, "${{ github.sha }}");
  assert.equal(config.checkout["pull-request"], false);
  assert.deepEqual(config.network.allowed, []);
  const output = config["safe-outputs"]["create-pull-request"];
  assert.equal(output.draft, true);
  assert.equal(output.max, 1);
  assert.deepEqual(output["allowed-files"], [
    "architecture/*.c4",
    "architecture/README.md",
    "architecture/layouts/index.likec4.snap",
    "ARCHITECTURE.md",
    "docs/**/*.md",
  ]);
  assert.equal(config["safe-outputs"]["report-incomplete"]["create-issue"], false);
  assert.match(source, /git log -100 --since='30 days ago'/);
  for (const command of [
    "npm run architecture:layout",
    "npm run architecture:validate",
    "node --test tests/unit/architecture-model.test.mjs",
    "npm run docs:build",
    "git diff --check",
  ]) {
    assert.ok(source.includes(`\`${command}\``), `missing required validation: ${command}`);
  }
  assert.match(source, /call `report_incomplete` with the exact limitation; do not create a PR/);
  // Copilot CLI matches only the parsed command, so the required validations
  // need the bare `npm run` and `node` grants; argument-scoped entries never match.
  assert.ok(config.tools.bash.includes("npm run") && config.tools.bash.includes("node"));
  assert.deepEqual(config.tools.bash.filter((entry) => /^(npm run|node)\b/.test(entry) && entry !== "npm run" && entry !== "node"), []);
  // Copilot CLI enforces the compiled --allow-tool rules, so check the lock too.
  const lockGrants = new Set(workflow("likec4-architecture-maintainer.lock.yml").match(/shell\((?:npm run|node)\b[^)]*\)/g));
  assert.deepEqual([...lockGrants].sort(), ["shell(node)", "shell(npm run)"]);

  const jobs = parse(workflow("likec4-architecture-maintainer.lock.yml")).jobs;
  assert.equal(jobs.agent.permissions.contents, "read");
  assert.equal(jobs.agent.permissions["pull-requests"], "read");
  assert.equal(jobs.agent.permissions["copilot-requests"], "write");
  // A scheduled run skips the bind job, so activation and the agent do not run;
  // it enqueues Work instead, which a bot-dispatched run binds and performs.
  assert.match(jobs.work_queue_bind.if, /github\.event_name != 'schedule'/);
  const enqueueJob = jobs.work_queue_enqueue;
  assert.match(enqueueJob.if, /needs\.pre_activation\.outputs\.activated == 'true'/);
  assert.doesNotMatch(enqueueJob.if, /github\.event_name/);
  assert.deepEqual([enqueueJob.needs].flat(), ["pre_activation"]);
  assert.deepEqual(enqueueJob.steps.filter((step) => step.uses).map((step) => step.if), ["github.event_name == 'schedule'", "github.event_name == 'schedule'"]);
  assert.deepEqual(enqueueJob.permissions, { actions: "write", contents: "write" });
  assert.deepEqual([jobs.activation.needs].flat().sort(), ["pre_activation", "work_queue_bind", "work_queue_enqueue"]);
  // A skipped dependency skips the agent, so only the bind job may depend on the
  // event: anything else the agent needs must also run on a dispatched run.
  const agentNeeds = new Set();
  const pending = [jobs.agent.needs].flat();
  while (pending.length > 0) {
    const name = pending.pop();
    if (agentNeeds.has(name)) continue;
    agentNeeds.add(name);
    pending.push(...[jobs[name].needs ?? []].flat());
  }
  const eventGated = [...agentNeeds].filter((name) => /github\.event_name/.test(jobs[name].if ?? "")).sort();
  assert.deepEqual(eventGated, ["work_queue_bind"]);
  assert.doesNotMatch(JSON.stringify(jobs.agent), /work-queue\.mjs|GH_AW_WORK_QUEUE_TOKEN/);
});

test("Copilot branch cleaner limits weekly discovery and starts in dry-run mode", () => {
  const source = workflow("copilot-branch-cleaner.yml");
  const cleanerStart = source.indexOf("const dryRun");
  assert.ok(cleanerStart >= 0);
  const cleaner = source.slice(cleanerStart);

  assert.match(source, /cron: "23 3 \* \* 1"/);
  assert.match(source, /COPILOT_BRANCH_CLEANER_DRY_RUN != 'false'/);
  assert.match(source, /refPrefix = 'refs\/heads\/'/);
  assert.match(source, /branchNamePrefix = 'copilot\/'/);
  assert.match(source, /deleteDelayMs = 1000/);
  assert.match(source, /\$branchNamePrefix: String!/);
  assert.match(source, /query: \$branchNamePrefix/);
  assert.match(source, /refPrefix,\n\s+branchNamePrefix,\n\s+cursor/);
  assert.match(source, /ref\.name\.startsWith\(branchNamePrefix\)/);
  assert.match(source, /terminal: associatedPullRequests\([\s\S]*?states: \[MERGED, CLOSED\]/);
  assert.match(source, /open: associatedPullRequests\(first: 1, states: \[OPEN\]\)/);
  assert.match(source, /ref\.open\.totalCount === 0 && ref\.terminal\.totalCount > 0/);
  assert.match(source, /mutation DeleteCopilotBranches/);
  assert.match(source, /updateRefs\(input: \$input\)/);
  assert.match(source, /beforeOid: candidate\.oid/);
  assert.match(source, /afterOid: zeroOid/);
  assert.match(source, /for \(const \[index, candidate\] of candidates\.entries\(\)\)/);
  assert.match(source, /catch \{[\s\S]*?failed\.push\(candidate\)/);
  assert.match(source, /await new Promise\(resolve => setTimeout\(resolve, deleteDelayMs\)\)/);
  assert.match(cleaner, /\$\{failed\.length\} eligible branch\$\{failed\.length === 1 \? " was" : "es were"\} not deleted/);
  assert.doesNotMatch(cleaner, /core\.setFailed/);
  assert.match(source, /core\.info\('Branches eligible for deletion \(dry run\)'\)/);
  assert.match(source, /core\.info\('Deleted branches'\)/);
  assert.match(source, /core\.info\('Branches not deleted'\)/);
  assert.doesNotMatch(source, /core\.summary/);
  assert.doesNotMatch(source, /deleteRef/);
  assert.doesNotMatch(source, /github\.rest|gh api/);
});

test("Actions lint failures create new pull request comments without comment lookup", () => {
  const source = workflow("action-lint.yml");
  const pullRequestReporter = source.slice(source.indexOf("- name: Create pull request comment"));

  assert.match(pullRequestReporter, /needs\.lint\.outputs\.failed == 'true'/);
  assert.match(pullRequestReporter, /github\.rest\.issues\.createComment/);
  assert.match(pullRequestReporter, /### GitHub Actions lint failures/);
  assert.doesNotMatch(pullRequestReporter, /['"`]#{1,2} /);
  assert.doesNotMatch(pullRequestReporter, /listComments|updateComment|deleteComment/);
});

test("workflow linters exclude gh-aw package manifests", () => {
  for (const name of ["action-lint.yml", "cao-package.yml"]) {
    const source = workflow(name);
    const scans = source.match(/find \.github\/workflows -type f/g) ?? [];
    const exclusions = source.match(/! -name 'aw\.yml'/g) ?? [];
    assert.ok(scans.length > 0, `${name} must scan checked-in workflows`);
    assert.equal(exclusions.length, scans.length, `${name} must exclude each gh-aw package manifest`);
  }
});

test("comment-writing workflow actions are explicitly inventoried", () => {
  const commentWriters = readdirSync(join(root, ".github", "workflows"))
    .filter((name) => name.endsWith(".yml"))
    .filter((name) => workflow(name).includes("github.rest.issues.createComment"))
    .toSorted();

  assert.deepEqual(commentWriters, [
    "action-lint.yml",
    "actions.yml",
    "backfill-stress.yml",
    "cgo.yml",
    "cid.yml",
    "dashboard-deployed-integration.yml",
    "dashboard-views.yml",
    "svg-contrast-check.yml",
  ]);
  for (const name of commentWriters) {
    const source = workflow(name);
    if (/'<\/details>',\n(?!\s*'',)/.test(source)) {
      assert.match(
        source,
        /sections\.join\('\\n\\n'\)/,
        `${name} must leave an empty line after each closing details element`,
      );
    }
  }
  assert.match(workflow("svg-contrast-check.yml"), /### Affected files/);
  assert.doesNotMatch(workflow("svg-contrast-check.yml"), /\? '## Affected files/);
});

test("Actions lint issue reporter uses GraphQL issue APIs", () => {
  const source = workflow("action-lint.yml");
  const issueReporter = source.slice(
    source.indexOf("- name: Update lint issue"),
    source.indexOf("- name: Create pull request comment"),
  );

  assert.match(issueReporter, /github\.graphql/);
  assert.match(issueReporter, /closeIssue\(input: \$input\)/);
  assert.match(issueReporter, /createIssue\(input: \$input\)/);
  assert.doesNotMatch(issueReporter, /github\.rest\.issues/);
});

test("workflow contracts isolate authenticated campaign lifecycle checks", () => {
  const campaignScripts = JSON.parse(readFileSync(join(root, "package.json"), "utf8")).scripts;
  const campaignLifecycleTest = readFileSync(join(root, "tests", "integration", "campaign-lifecycle.test.mjs"), "utf8")
    .replaceAll("\r\n", "\n");
  assert.match(campaignScripts["test:integration"], /control-failure\.test\.mjs/);
  assert.doesNotMatch(campaignScripts["test:integration"], /campaign-lifecycle/);
  assert.match(campaignScripts["test:campaign-lifecycle"], /campaign-lifecycle\.test\.mjs/);
  assert.match(campaignScripts["test:campaign-root"], /--test-name-pattern=.\^root campaign bootstraps/);
  assert.match(campaignScripts["test:campaign-root"], /campaign-lifecycle\.test\.mjs/);
  assert.doesNotMatch(campaignScripts.test, /campaign-lifecycle/);

  const source = workflow("workflow-contracts.yml");
  const jobs = generatedJobs(source);
  const unit = jobs.get("unit")?.block ?? "";
  const contracts = jobs.get("fast-contracts")?.block ?? "";
  const aggregate = jobs.get("test")?.block ?? "";
  const fullContracts = jobs.get("full-contracts")?.block ?? "";
  const operationalValue = jobs.get("dependabot-operational-value")?.block ?? "";
  const campaignLifecycle = jobs.get("campaign-lifecycle")?.block ?? "";

  assert.match(source, /pull_request:\n    paths-ignore:\n      - \.github\/workflows\/cid\.yml\n      - dashboard\/site\/\*\*/);
  assert.match(source, /push:\n    branches: \[main\]\n    paths-ignore:\n      - \.github\/workflows\/cid\.yml\n      - dashboard\/site\/\*\*/);
  assert.match(unit, /matrix: \$\{\{ fromJSON\(needs\.changes\.outputs\.matrix\) \}\}/);
  assert.match(unit, /uses: \.\/\.github\/actions\/setup-gh-aw/);
  assert.match(unit, /npm run test:unit:area -- "\$UNIT_AREA"/);
  assert.doesNotMatch(unit, /GH_TOKEN|CENTRAL_AGENTIC_OPS_CAMPAIGN_SOURCE|test:campaign-lifecycle/);
  assert.doesNotMatch(contracts, /needs:/);
  assert.match(aggregate, /needs: \[changes, unit, fast-contracts, docs-media\]/);
  assert.match(aggregate, /if: always\(\)/);
  assert.match(aggregate, /RESULTS: \$\{\{ toJSON\(needs\) \}\}/);
  for (const command of ["lint", "typecheck:cao", "typecheck:copilot", "compile"]) {
    assert.ok(contracts.includes(`npm run ${command}\n`), `missing ${command} from contract checks`);
  }
  assert.doesNotMatch(contracts, /test:integration|test:load|check:svg|docs:build|dashboard:server:spec:check/);
  assert.match(fullContracts, /if: github\.event_name != 'pull_request'/);
  assert.match(fullContracts, /- name: Build and validate documentation\n\s+if: \$\{\{ !cancelled\(\) && needs\.changes\.outputs\.documentation == 'true' \}\}\n\s+run: \|\n\s+npm run check:svg\n\s+npm run docs:build/);
  for (const command of ["test:integration", "test:load", "check:svg", "docs:build", "dashboard:server:spec:check"]) {
    assert.ok(fullContracts.includes(`npm run ${command}\n`), `missing ${command} from full contract checks`);
  }
  assert.doesNotMatch(contracts, /npm run (?:check|test:unit)(?:\s|$)/);
  assert.doesNotMatch(contracts, /GH_TOKEN|CENTRAL_AGENTIC_OPS_CAMPAIGN_SOURCE|test:campaign-lifecycle/);
  assert.match(operationalValue, /name: Dependabot operational value integration/);
  assert.match(operationalValue, /permissions:\n\s+contents: read\n\s+issues: read/);
  assert.match(operationalValue, /uses: actions\/setup-go@[a-f0-9]{40}/);
  assert.match(operationalValue, /go -C server test -race \.\/internal\/collect \.\/internal\/operationalvalue/);
  assert.match(operationalValue, /TestDependabot\|TestHostedDependabot\|TestNativeLocalValueNumericDependabot/);
  assert.match(operationalValue, /-count=1 -timeout=3m -v/);
  assert.doesNotMatch(operationalValue, /activity\/cao\.mjs|GH_TOKEN|continue-on-error/);
  const nativeValueJob = parse(source).jobs["dependabot-operational-value"];
  assert.equal(nativeValueJob.services.postgres.env.POSTGRES_DB, "cao_value_test");
  assert.equal(nativeValueJob.steps.find((step) => step.name === "Verify native Dependabot operational value")
    .env.CAO_TEST_POSTGRES_URL,
  "postgres://postgres@127.0.0.1:${{ job.services.postgres.ports['5432'] }}/cao_value_test?sslmode=disable");
  assert.match(campaignLifecycle, /gh api rate_limit --jq '\.resources\.core\.remaining'/);
  assert.match(campaignLifecycle, /remaining < 500/);
  assert.match(campaignLifecycle, /max-parallel: 1/);
  assert.match(campaignLifecycle, /if: steps\.campaign-api\.outputs\.ready == 'true'/);
  assert.match(campaignLifecycle, /GH_TOKEN: \$\{\{ github\.token \}\}/);
  assert.deepEqual(parse(source).jobs["campaign-lifecycle"].permissions, {
    contents: "read", actions: "read", attestations: "read",
  });
  assert.match(
    campaignLifecycle,
    /export CENTRAL_AGENTIC_OPS_CAMPAIGN_SOURCE="\$\{GITHUB_REPOSITORY\}@\$\{GITHUB_SHA\}"/,
  );
  assert.match(campaignLifecycle, /npm run test:campaign-lifecycle/);
  assert.match(campaignLifecycle, /grep -Fq "API rate limit exceeded for installation"/);
  assert.match(campaignLifecycle, /exit "\$status"/);
  assert.match(campaignLifecycleTest, /const campaignUpdateSource = "https:\/\/github\.com\/githubnext\/gh-cao"/);
  assert.match(campaignLifecycleTest, /"update",\n\s+campaignUpdateSource,/);
});
