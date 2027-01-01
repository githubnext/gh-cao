import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { execFileSync } from "node:child_process";
import test from "node:test";
import { parse } from "yaml";
import { root, stepBlock, workflow } from "./workflow-contract.helpers.mjs";

// SelfCare workers that audit and improve the dashboard.

test("SelfCare agent discoverability audits bounded access-path routing", () => {
  const source = workflow("self-care-agent-discoverability.md");

  assert.match(source, /worker: agent-discoverability/);
  assert.match(source, /canonical `skills\/central-agentic-ops\/SKILL\.md` entry point/);
  assert.match(source, /explicitly selected snapshot or the authenticated cloud service/);
  assert.doesNotMatch(source, /https:\/\/githubnext\.github\.io\/gh-cao\/cao\//);
  assert.match(source, /unavailable evidence stays unavailable, with no synthetic fallback/);
  assert.match(source, /Start only at/);
  assert.match(source, /at most 25 total HTTP fetches, 8 MCP calls, and 5 local CLI commands/);
  assert.match(source, /`cao_catalog`, then one bounded `cao_query`/);
  assert.match(source, /UI scraping attempted/);
  assert.match(source, /Repository search required/);
  assert.match(source, /create-issue:/);
  assert.match(source, /create-pull-request:/);
  assert.match(source, /Never create both an issue and a pull request/);
  assert.match(source, /draft: true/);
});

test("dashboard view assessment comments only on pull requests", () => {
  const source = workflow("dashboard-views.yml");
  const report = source.slice(source.indexOf("\n  report:"));

  assert.match(report, /always\(\) &&\s+github\.event_name == 'pull_request'/);
  assert.match(report, /github\.rest\.issues\.updateComment/);
  assert.match(report, /github\.rest\.issues\.createComment/);
  assert.doesNotMatch(report, /github\.rest\.issues\.create\(/);
  assert.doesNotMatch(report, /closeIssue/);
  assert.match(source, /typeof summary\.queryUsageGraph === 'string'/);
  assert.match(source, /replaceAll\('```', '` ` `'\)/);
  assert.match(source, /slice\(0, 40_000\)/);
  assert.match(source, /const queryUsageGraphSection = queryUsageGraph/);
  assert.match(source, /<details><summary><b>View-query graph<\/b><\/summary>/);
  assert.match(source, /'```mermaid'/);
  assert.match(source, /queryUsageGraphSection/);
});

test("SelfCare dashboard data schema worker compares canonical contracts without Pages inference", () => {
  const source = workflow("self-care-dashboard-data-schema.md");

  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: dashboard-data-schema/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /CANONICAL_DATABASE_SCHEMA/);
  assert.match(source, /CANONICAL_SCHEMA_VERSION/);
  assert.match(source, /canonical-source-contract/);
  assert.match(source, /Never replace the specification wholesale/);
  assert.doesNotMatch(source, /https:\/\/githubnext\.github\.io|deriveDataHealthSources|curl |manifest\.sources/);
  assert.match(source, /allowed-files:\n\s+- "specs\/dashboard-data\.md"/);
  assert.match(source, /if-no-changes: ignore/);
  assert.match(source, /labels: \[self-care, self-care:dashboard-data-schema\]/);
  assert.doesNotMatch(source, /npm (?:install|ci)|npx /);
});


test("SelfCare Primer brand checker audits the dashboard against retrieved guidance", () => {
  const source = workflow("self-care-primer-brand-checker.md");
  const compiled = workflow("self-care-primer-brand-checker.lock.yml");
  const liveGuard = "if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}";

  assert.match(source, /^name: "SelfCare \/ Primer"$/m);
  assert.match(source, /campaign: self-care/);
  assert.match(source, /worker: primer-brand-checker/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /skip-if-match: 'is:pr is:open "gh-aw-workflow-id: self-care-primer-brand-checker" in:body'/);
  assert.match(source, /@primer\/brand-mcp@0\.74\.0/);
  assert.match(source, /cli-proxy: true/);
  assert.match(source, /dashboard\/site\/src\/styles\.js/);
  assert.match(source, /dashboard\/site\/src\/\*\*\/\*\.js/);
  assert.match(source, /uses: actions\/cache@/);
  assert.match(source, /path: ~\/\.cache\/ms-playwright/);
  assert.match(source, /npm exec --prefix dashboard\/site -- playwright install --with-deps chromium webkit/);
  assert.match(source, /go -C server build -o "\$PWD\/\.tmp\/cao-dashboard" \.\/cmd\/cao-dashboard/);
  assert.match(source, /postgresql postgresql-client/);
  assert.match(source, /bash scripts\/self-care-dashboard-e2e\.sh/);
  assert.match(source, /create-pull-request:\n\s+target-repo:.*\n\s+title-prefix: "Primer branding: "\n\s+draft: true/);
  assert.match(source, /Always finish by calling exactly one safe-output tool/);
  assert.match(source, /no improvement is needed for any other reason, call `noop` once with a concise plain-text reason/);
  assert.match(source, /Never finish with only a textual response/);
  assert.equal(source.split(liveGuard).length - 1, 6);
  assert.match(compiled, /\\"noop\\":\{\\"max\\":2,\\"report-as-issue\\":\\"false\\"\}/);
});

test("SelfCare reactive UI expert applies the local reactive framework skill", () => {
  const source = workflow("self-care-reactive-ui-expert.md");
  const compiled = workflow("self-care-reactive-ui-expert.lock.yml");

  assert.match(source, /^name: "SelfCare \/ Reactive UI Expert"$/m);
  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: reactive-ui-expert/);
  assert.match(source, /skills:\n\s+- \.github\/skills\/reactive-ui/);
  assert.match(source, /\.github\/skills\/migrate-dashboard-view/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /\.github\/skills\/reactive-ui\/SKILL\.md/);
  assert.match(source, /"\.github\/skills\/migrate-dashboard-view\/SKILL\.md"/);
  assert.match(source, /dashboard\/site\/src\/reactive\.js/);
  assert.match(source, /stable keyed rendering/);
  assert.match(source, /state`, `derived`, `effect`, `batch`, `onCleanup`/);
  assert.match(source, /migrate one JavaScript-produced view source to a pure declarative JSON Dashboard Language query and view/);
  assert.match(source, /JavaScript is a last resort/);
  assert.match(source, /pure declarative JSON query-and-view change/);
  assert.match(source, /without adding or changing production JavaScript/);
  assert.match(source, /all selection, filtering, searching, joins, grouping, aggregation, computation, ordering, pagination, and source derivation must be declared in JSON under `dashboard\.queries`/);
  assert.match(source, /Do not implement or preserve JavaScript query callbacks, derived source modules, view-specific projections, main-thread row processing, or test-only JavaScript source synthesis as compatibility paths/);
  assert.match(source, /Define the complete transformation in `dashboard\.queries`/);
  assert.match(source, /do not add a compatibility fallback/);
  assert.match(source, /first record the specific Dashboard Language or shared-presenter limitation/);
  assert.match(source, /Run the focused impacted JavaScript tests/);
  assert.match(source, /npm --prefix dashboard\/site run lint/);
  assert.match(source, /npm run docs:build/);
  assert.match(source, /Call `noop` exactly once when no actionable non-duplicate candidate exists/);
  assert.match(source, /draft: true/);
  assert.match(compiled, /self-care-reactive-ui-expert/);
  assert.match(compiled, /\.github\/skills\/reactive-ui/);
  assert.match(compiled, /\.github\/skills\/migrate-dashboard-view\/SKILL\.md/);
});

test("SelfCare dashboard debug logging worker preserves the logging privacy boundary", () => {
  const source = workflow("self-care-dashboard-debug-logging.md");
  const compiled = workflow("self-care-dashboard-debug-logging.lock.yml");

  assert.match(source, /^name: "SelfCare \/ Dashboard Debug Logging"$/m);
  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: dashboard-debug-logging/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /all-you-can-eat feature grower/);
  assert.match(source, /skip-if-match: 'is:pr is:open "gh-aw-workflow-id: self-care-dashboard-debug-logging" in:body'/);
  assert.match(source, /cache-memory:\n\s+retention-days: 90/);
  assert.match(source, /dashboard-debug-logging-rotation\.json/);
  assert.match(source, /sort their repository-relative paths ascending/);
  assert.match(source, /Begin immediately after `lastPath`, wrapping to the first path/);
  assert.match(source, /Use `createDebug` from `dashboard\/site\/src\/debug\.js`/);
  assert.match(source, /production `\.js` and `\.mjs` files/);
  assert.match(source, /remove the final `\.js` or `\.mjs`, lowercase it/);
  assert.match(source, /source-store\.js` and `source-store\.mjs` use `source-store`/);
  assert.match(source, /Never log secrets, tokens, credentials, prompts, raw records, payload bodies/);
  assert.match(source, /disabled unless the `debug` query argument selects the category/);
  assert.match(source, /must only observe existing values/);
  assert.match(source, /Do not add work solely to feed a disabled logger/);
  assert.match(source, /dashboard\/site\/src\/\*\*\/\*\.js/);
  assert.match(source, /dashboard\/site\/src\/\*\*\/\*\.mjs/);
  assert.match(source, /dashboard\/site\/test\/\*\*\/\*\.mjs/);
  assert.match(source, /npm --prefix dashboard\/site run typecheck/);
  assert.match(source, /Call `noop` exactly once/);
  assert.match(source, /draft: true/);
  assert.match(compiled, /self-care-dashboard-debug-logging/);
  assert.match(compiled, /cache-memory/);
});

test("SelfCare server Go logging worker adds real tests without mocks", () => {
  const source = workflow("self-care-server-go-logging.md");
  const compiled = workflow("self-care-server-go-logging.lock.yml");

  assert.match(source, /^name: "SelfCare \/ Server Go Logging"$/m);
  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: server-go-logging/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /all-you-can-eat feature grower/);
  assert.match(source, /skip-if-match: 'is:pr is:open "gh-aw-workflow-id: self-care-server-go-logging" in:body'/);
  assert.match(source, /server-go-logging-rotation\.json/);
  assert.match(source, /github\.com\/githubnext\/gh-cao\/server\/internal\/logger/);
  assert.match(source, /Do not use mock frameworks, generated mocks, hand-written mocks, fakes, stubs/);
  assert.match(source, /allowed-files:\n\s+- "server\/\*\*\/\*\.go"/);
  assert.match(source, /golangci-lint\/v2\/cmd\/golangci-lint@v2\.14\.0/);
  assert.match(source, /go env GOPATH\)\/bin" >> "\$GITHUB_PATH"/);
  assert.match(source, /working-directory: server/);
  assert.match(source, /test ! -s \/tmp\/golangci-lint-fmt\.diff/);
  assert.match(source, /golangci-lint run \.\/\.\.\./);
  // The agent's security policy blocks suites with tunnels or credential fixtures, so only the setup step runs everything.
  assert.match(source, /run: go -C server test \.\/\.\.\./);
  assert.doesNotMatch(source.slice(source.indexOf("## Validation and output")), /go -C server (?:test|vet) \.\/\.\.\./);
  assert.match(source, /go -C server build \.\/\.\.\./);
  assert.match(source, /make approving and passing CI the acceptance check/);
  assert.match(source, /excluding [^\n]*`server\/cmd\/cao-cli-relay\/` and `server\/internal\/cliegress\/`/);
  assert.match(source, /draft: true/);
  assert.match(compiled, /self-care-server-go-logging/);
  assert.match(compiled, /actions\/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5/);
});

test("SelfCare dashboard reviewer checks deployments through stakeholder personas", () => {
  const source = workflow("self-care-dashboard-review.md");
  const compiled = workflow("self-care-dashboard-review.lock.yml");

  assert.match(source, /name: "SelfCare \/ Dashboard"/);
  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: dashboard-review/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /Reviewed policy and workflow declarations: `\.github\/workflows\/cao\.json` and the checked-out workflow sources/);
  assert.doesNotMatch(source, /expected-inventory\.json|activity\/inventory\.mjs/);
  assert.match(source, /githubnext\.github\.io\/gh-cao\/cao\//);
  assert.match(source, /Never compare its displayed values to real Actions or policy values/);
  assert.match(source, /not operational records/);
  assert.match(source, /operational freshness and completeness as not assessed/);
  assert.match(source, /^  playwright:\s*$/m);
  assert.match(source, /version: "0\.1\.18"/);
  assert.match(source, /browsers: \[chromium\]/);
  assert.match(compiled, /npm install -g @playwright\/cli@0\.1\.18/);
  assert.match(compiled, /install_playwright_browsers\.sh" chromium/);
  assert.match(compiled, /PLAYWRIGHT_BROWSERS_PATH: \$\{\{ runner\.temp \}\}\/gh-aw\/playwright-browsers/);
  assert.doesNotMatch(source.match(/^env:\n(?:  .*\n)+/m)?.[0] ?? "", /PLAYWRIGHT_BROWSERS_PATH/);
  assert.match(source, /name: Playwright browser launch preflight[\s\S]*?PLAYWRIGHT_BROWSERS_PATH: \$\{\{ runner\.temp \}\}\/gh-aw\/playwright-browsers/);
  assert.doesNotMatch(compiled, /npx --yes playwright@.* install --with-deps chromium/);
  assert.match(source, /playwright-cli -s=preflight-chrome open about:blank[\s\S]*--browser=chromium/);
  assert.match(source, /toolsets: \[repos, issues, actions\]/);
  assert.match(source, /githubnext\.github\.io/);
  assert.match(source, /Record the checked-out commit as contract provenance/);
  assert.match(source, /overview, dispatches, campaigns, repositories, workflows, runs, and coverage routes/);
  assert.match(source, /title-prefix: "\[self-care:dashboard-review\] "/);
  assert.match(source, /close-older-key: self-care-dashboard-review/);
  assert.match(source, /labels: \[self-care, self-care:dashboard-review\]/);
  const dashboardArtifact = stepBlock(source, "Build and grade the checked-out dashboard contract");
  const targetGuard = /^\s+if: \$\{\{ inputs\.target_repo == 'githubnext\/gh-cao' \}\}$/m;
  assert.match(dashboardArtifact, targetGuard);
  assert.doesNotMatch(source, /central-agentic-ops-dashboard|actions\/artifacts|gh run download/);
  assert.match(source, /view-grader\.mjs/);
  assert.match(source, /dashboard-contract/);
  assert.doesNotMatch(dashboardArtifact, /sources\.json/);
  assert.match(dashboardArtifact, /npm --prefix dashboard\/site run build/);
  // npm --prefix runs the script from dashboard/site, so the policy path must be absolute.
  assert.match(dashboardArtifact, /"\$PWD\/\.github\/workflows\/cao\.json"/);
  assert.match(dashboardArtifact, /--dashboard "\$review_dir\/dashboard-contract\/dashboard\.json"/);
  assert.match(source, /normalized Shannon entropy/);
  assert.match(source, /Reject major page, navigation, information-architecture, or view redesigns/);
  assert.match(source, /<details><summary><b>Agent prompt<\/b><\/summary>/);
  assert.match(source, /Use `\$\{\{ github\.run_id \}\}` as the reproducible random seed/);
  assert.match(source, /Launch the `cfo-dashboard-reviewer`, `cso-dashboard-reviewer`, and `cto-dashboard-reviewer` agents in parallel/);
  assert.match(source, /unique Playwright session name/);
  assert.match(source, /3–5 non-repeating routes and visible interactions per persona/);
  assert.match(source, /representative question/);
  assert.match(source, /grade task efficiency as `efficient`, `workable`, `inefficient`, or `blocked`/);
  assert.match(source, /evidence-backed suggestions for dashboard structure or usability/);
  for (const persona of ["cfo", "cso", "cto"]) {
    assert.match(source, new RegExp(`## agent: \\\`${persona}-dashboard-reviewer\\\``));
  }
  assert.equal(source.match(/^model: small$/gm)?.length, 3);
  assert.doesNotMatch(source, /^\s+(create-pull-request|add-comment|create-discussion|push-to-pull-request-branch):/m);
});

test("SelfCare dashboard performance worker selects one highest-ROI small win", () => {
  const source = workflow("self-care-dashboard-performance.md");
  const liveGuard = "if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}";
  assert.match(source, /^name: "SelfCare \/ Dashboard Performance"$/m);
  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: dashboard-performance/);
  assert.match(source, /^engine:\n +id: pi$/m);
  assert.match(source, /^model: router$/m);
  assert.match(source, /safe_output_mode` is `live`/);
  const noopGate = stepBlock(source, "Emit noop for unsupported dashboard performance dispatch");
  assert.match(
    noopGate,
    /if: \$\{\{ inputs\.target_repo != 'githubnext\/gh-cao' \|\| \(inputs\.safe_output_mode \|\| 'review'\) != 'live' \}\}[\s\S]*\{"type":"noop","message":"Dashboard performance runs only in live mode for githubnext\/gh-cao\."\}[\s\S]*>> "\$GH_AW_SAFE_OUTPUTS"/,
  );
  for (const name of [
    "Set up Go",
    "Build dashboard test host",
    "Install dashboard dependencies",
    "Cache Playwright browsers",
    "Install Chromium and WebKit",
    "Ensure disposable PostgreSQL tooling",
    "Collect baseline performance evidence",
  ]) {
    assert.ok(stepBlock(source, name).includes(liveGuard), `${name} must remain live-only`);
  }
  assert.match(source, /skip-if-match: 'is:pr is:open "gh-aw-workflow-id: self-care-dashboard-performance" in:body'/);
  assert.match(source, /cache-memory:\n\s+retention-days: 30\n\s+allowed-extensions: \["\.json"\]/);
  assert.match(source, /dashboard-performance-rotation\.json/);
  assert.match(source, /initialize .* without reporting missing data/);
  assert.match(source, /Rank candidates by highest evidence-backed impact per unit of effort/);
  assert.match(source, /Select exactly one highest-ranked actionable candidate/);
  assert.match(source, /at most three production files plus focused tests/);
  assert.match(source, /DASHBOARD_PERFORMANCE_OUTPUT_DIR="\$evidence_root\/before"/);
  assert.match(source, /upload-artifact:[\s\S]*?self-care-dashboard-performance-evidence\/\*\*/);
  assert.match(source, /labels: \[self-care, self-care:dashboard-performance\]/);
  assert.match(source, /title-prefix: "\[self-care:dashboard-performance\] "/);
  assert.match(source, /draft: true/);
  assert.match(source, /dashboard\/site\/index\.html/);
  assert.doesNotMatch(source, /allowed-files:[\s\S]*dashboard\/site\/test\/performance/);
  for (const persona of ["CFO", "CTO", "CSO"]) {
    assert.match(source, new RegExp(persona));
  }
  assert.doesNotMatch(source, /^evals:/m);
  assert.doesNotMatch(source, /^graders:/m);
});

test("SelfCare dashboard performance submits safe outputs through executable CLI examples", () => {
  const source = workflow("self-care-dashboard-performance.md");
  const delivery = source.split("### Safe-output delivery\n")[1]?.split("{{#runtime-import?")[0];
  assert.ok(delivery);
  assert.match(delivery, /Writing `Result: noop` in the final response does not submit a safe output/);
  assert.match(delivery, /safeoutputs create_pull_request \./);
  assert.match(delivery, /Submit exactly one terminal decision: `create_pull_request` or `noop`/);
  assert.match(delivery, /Confirm that the CLI accepted the submission/);
  assert.match(delivery, /an evidence upload alone is not a terminal decision/);
  assert.match(source, /Do not pass `name`; the tool schema does not accept it/);

  const examples = [...delivery.matchAll(/```bash\n([\s\S]*?)\n```/g)].map((match) => match[1]);
  assert.equal(examples.length, 3);
  const [shrink, ...submissions] = examples;
  const workspace = mkdtempSync(join(tmpdir(), "cao-performance-evidence-"));
  try {
    const run = join(workspace, "self-care-dashboard-performance-evidence", "before");
    mkdirSync(run, { recursive: true });
    for (const name of ["trace.json", "playwright-trace.zip", "lighthouse.report.html", "lighthouse.report.json", "summary.json"]) {
      writeFileSync(join(run, name), "{}");
    }
    execFileSync("bash", ["-c", shrink.replaceAll("${{ github.workspace }}", workspace)]);
    assert.deepEqual(readdirSync(run).sort(), ["lighthouse.report.json.gz", "summary.json"]);
  } finally {
    rmSync(workspace, { recursive: true, force: true });
  }
  const calls = submissions.map((example) => {
    const output = execFileSync("bash", ["-c", `
safeoutputs() { printf '%s\\n' "$1" "$2"; }
${example}
`], { encoding: "utf8" }).trim().split("\n");
    assert.equal(output.length, 2);
    return { tool: output[0], payload: JSON.parse(output[1]) };
  });
  assert.deepEqual(calls, [
    {
      tool: "upload_artifact",
      payload: {
        path: "${{ github.workspace }}/self-care-dashboard-performance-evidence",
      },
    },
    {
      tool: "noop",
      payload: { message: "No measurable improvement was demonstrated; no pull request was created." },
    },
  ]);
});

test("SelfCare no longer dispatches the obsolete experimental views worker", () => {
  const orchestrator = workflow("self-care.md");

  assert.doesNotMatch(orchestrator, /self-care-experimental-views/);
  assert.doesNotMatch(orchestrator, /experimental-views/);
});

test("SelfCare Pages health worker audits every deployed view on three profiles", () => {
  const source = workflow("self-care-pages-health.md");
  assert.match(source, /^name: "SelfCare \/ Pages Health"$/m);
  assert.match(source, /^\s+workflow_dispatch:$/m);
  assert.doesNotMatch(source, /^\s+schedule:/m);
  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: pages-health/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /https:\/\/githubnext\.github\.io\/gh-cao\/cao\//);
  assert.match(source, /synthetic demo UI health, accessibility, and browser performance evidence/);
  assert.match(source, /operational freshness and completeness were not assessed/);
  assert.doesNotMatch(source, /close-older-issues: true/);
  assert.doesNotMatch(source, /close-older-key: self-care-pages-health/);
  assert.match(source, /create-pull-request:/);
  assert.match(source, /labels: \[self-care, self-care:pages-health\]/);
  assert.match(source, /"dashboard\/site\/test\/performance\/\*\*\/\*\.mjs"/);
  assert.match(source, /self-care-pages-health-evidence\/\*\*/);
  assert.match(source, /each of the `desktop`, `mobile`, and `low-bandwidth` profiles/);
  assert.match(source, /scrolls every deployed dashboard view/i);
  assert.match(source, /executive summary/i);
  assert.match(source, /containing exactly three numbered, evidence-backed, small JavaScript improvements/);
  assert.match(source, /Call `create_pull_request` exactly once/);
  assert.match(source, /Fix only the selected quick wins/);
  assert.doesNotMatch(source, /^evals:/m);
  assert.doesNotMatch(source, /^graders:/m);
});

test("SelfCare Pages health bounds collection and records failures before agent execution", () => {
  const source = workflow("self-care-pages-health.md");
  const config = parse(source.split("---")[1]);
  const collector = config["pre-agent-steps"].find(
    (step) => step.name === "Collect deployed Pages health evidence",
  );
  assert.match(collector.run, /timeout --kill-after=30s 80m node dashboard\/site\/test\/performance\/pages-health\.mjs/);
  assert.equal(config["timeout-minutes"], 120);
  assert.match(source, /missing or nonzero \(including timeout codes 124 and 137\)/);
  assert.match(source, /call `noop` exactly once.*stop without requiring `summary\.json`/);

  for (const [program, expectedStatus] of [
    ["process.exit(0)", "0"],
    ["process.exit(1)", "1"],
    ["setInterval(() => {}, 1000)", "124"],
    ["process.on('SIGTERM', () => {}); setInterval(() => {}, 1000)", "137"],
  ]) {
    const directory = mkdtempSync(join(tmpdir(), "pages-health-"));
    const outputDirectory = join(directory, "evidence");
    try {
      execFileSync("bash", ["-c", `
timeout() { command timeout --kill-after=0.2s 0.2s node -e "$COLLECTOR_PROGRAM"; }
${collector.run}
`], {
        env: { ...process.env, PAGES_HEALTH_OUTPUT_DIR: outputDirectory, COLLECTOR_PROGRAM: program },
        timeout: 5_000,
        stdio: "pipe",
      });
      assert.equal(readFileSync(join(outputDirectory, "collector-exit-code"), "utf8").trim(), expectedStatus);
    } finally {
      rmSync(directory, { recursive: true, force: true });
    }
  }
});

function assertDashboardE2EEnvironment(source) {
  const steps = parse(source.split("---\n")[1])["pre-agent-steps"];
  const cache = steps.find(step => step.with?.path === "~/.cache/ms-playwright");
  assert.match(cache.uses, /^actions\/cache@/);
  assert.match(cache.with.key, /-chromium-webkit$/);
  const install = steps.findIndex(step => step.run === "npm exec --prefix dashboard/site -- playwright install --with-deps chromium webkit");
  const e2e = steps.findIndex(step => /^bash scripts\/self-care-dashboard-e2e\.sh$/m.test(step.run));
  assert.ok(install >= 0 && install < e2e, "Install Chromium and WebKit before the full dashboard E2E suite");
  const setup = steps.slice(0, e2e).map(step => step.run).join("\n");
  assert.match(setup, /go -C server build -o "\$PWD\/\.tmp\/cao-dashboard" \.\/cmd\/cao-dashboard/);
  assert.match(setup, /postgresql postgresql-client/);
  assert.match(source.split("---\n")[2], /bash (?:\.\.\/\.\.\/)?scripts\/self-care-dashboard-e2e\.sh/);
}

test("SelfCare code improvement preserves its focused dashboard component mission", () => {
  const source = workflow("self-care-code-improvement.md");
  const liveGuard = "if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}";

  assert.match(source, /^name: "SelfCare \/ Code Quality"$/m);
  assert.match(source, /campaign: self-care/);
  assert.match(source, /worker: code-improvement/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /allowed-files:\n\s+- "dashboard\/site\/src\/\*\*\/\*\.js"\n\s+- "dashboard\/site\/test\/\*\*\/\*\.js"/);
  assertDashboardE2EEnvironment(source);
  assert.equal(source.split(liveGuard).length - 1, 7);
});

test("SelfCare view reuse worker generalizes one Dashboard Language view", () => {
  const source = workflow("self-care-dashboard-language-refactor.md");
  const liveGuard = "if: ${{ inputs.target_repo == 'githubnext/gh-cao' && (inputs.safe_output_mode || 'review') == 'live' }}";

  assert.match(source, /^name: "SelfCare \/ View Reuse"$/m);
  assert.match(source, /campaign: self-care\n\s+role: worker\n\s+worker: dashboard-language-refactor/);
  assert.match(source, /safe_output_mode` is `live`/);
  assert.match(source, /branches on a built-in page identity, route, view ID, or one-off element name/);
  assert.match(source, /dashboard\/site\/dashboard\.json/);
  assert.match(source, /docs\/dashboard-language-specification\.md/);
  assert.match(source, /dashboard\/site\/src\/specification\.js/);
  assert.match(source, /at least one additional existing or test-fixture composition/);
  assert.match(source, /Update the runtime manifest only when a new runtime file must be bundled/);
  assert.match(source, /npm --prefix dashboard\/site run validate:corpus/);
  assertDashboardE2EEnvironment(source);
  assert.match(source, /labels: \[self-care, self-care:dashboard-language-refactor\]/);
  assert.match(source, /title-prefix: "\[self-care:dashboard-language-refactor\] "/);
  assert.equal(source.split(liveGuard).length - 1, 8);
});
