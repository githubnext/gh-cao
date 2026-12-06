import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import test from "node:test";
import { parse } from "yaml";
import { goTestArea, goTestAreas, goTestPlan } from "../../scripts/ci-test-plan.mjs";

const workflow = parse(readFileSync(new URL("../../.github/workflows/cgo.yml", import.meta.url), "utf8"));
const jobs = workflow.jobs;

function selectedAreas(plan) {
  return [...new Set(plan.matrix.include.map(({ area }) => area))];
}

test("Go CI widens production and unknown changes to every server area", () => {
  for (const file of [
    "server/internal/server/server.go", "server/go.mod", "server/internal/new-package/worker.go",
    "internal/cli/cli.go", "internal/dashboardquery/engine.go", "go.sum",
    ".github/workflows/cgo.yml", "scripts/ci-test-plan.mjs", "unknown-input",
  ]) {
    assert.deepEqual(selectedAreas(goTestPlan([file])), goTestAreas, file);
    assert.equal(goTestPlan([file]).integration, true, file);
  }
  for (const files of [[], ["server/internal/server/server_test.go"]]) {
    assert.deepEqual(selectedAreas(goTestPlan(files, true)), goTestAreas);
    assert.equal(goTestPlan(files, true).query, true);
  }
});

test("Go CI selects test-only areas and unions mixed changes", () => {
  const files = [
    "server/internal/server/server_test.go", "server/internal/hostedcli/catalog_test.go",
    "server/internal/postgresx/schema_test.go", "server/internal/operational/postgres/store_test.go",
  ];
  for (const [index, file] of files.entries()) {
    assert.deepEqual(selectedAreas(goTestPlan([file])), [goTestAreas[index]]);
    assert.equal(goTestPlan([file]).query, false);
    assert.equal(goTestPlan([file]).integration, false);
  }
  assert.deepEqual(selectedAreas(goTestPlan(files.slice(0, 2))), ["http", "hosted-cli"]);
  assert.deepEqual(selectedAreas(goTestPlan([...files.slice(0, 1), "server/internal/model/model.go"])), goTestAreas);
  assert.equal(goTestPlan(["server/internal/simulator/actions_test.go"]).integration, true);
});

test("Aspire AppHost changes select only the AppHost module checks", () => {
  for (const file of ["server/aspire/apphost.go", "server/aspire/collector_test.go", "server/aspire/go.mod"]) {
    const plan = goTestPlan([file]);
    assert.equal(plan.aspire, true, file);
    assert.equal(plan.tests, false, file);
    assert.equal(plan.lint, false, file);
  }
  const inventoryPlan = goTestPlan(["server/aspire/simulator-inventory.json"]);
  assert.equal(inventoryPlan.aspire, true);
  assert.deepEqual(inventoryPlan.matrix.include.map(({ area }) => area), ["core", "core", "core", "core"]);
  for (const file of ["server/internal/server/server.go", "server/internal/server/server_test.go"]) {
    assert.equal(goTestPlan([file]).aspire, false, file);
  }
  // Production server sources run the AppHost end to end; tests and the CLI module do not.
  assert.equal(goTestPlan(["server/internal/server/server.go"]).aspireIntegration, true);
  for (const file of ["server/internal/server/server_test.go", "internal/cli/cli.go", "dashboard/site/src/app.js"]) {
    assert.equal(goTestPlan([file]).aspireIntegration, false, file);
  }
  assert.equal(goTestPlan(["server/aspire/apphost.go"]).aspireIntegration, true);
  for (const file of ["package.json", ".github/workflows/cgo.yml", "unknown-input"]) {
    assert.equal(goTestPlan([file]).aspire, true, file);
  }
  assert.equal(goTestPlan([], true).aspire, true);
  assert.equal(goTestPlan([], true).aspireIntegration, true);
  const integrationSteps = jobs["aspire-integration"].steps;
  assert.equal(integrationSteps.at(-1).run, "npm run dashboard:aspire:integration");
  assert.match(integrationSteps.find((step) => step.name === "Install pinned Aspire CLI").run, /--version 17\.0\.0/);
  const steps = jobs["aspire-apphost"].steps;
  assert.equal(steps.find((step) => step.uses?.startsWith("actions/setup-go@")).with["go-version-file"],
    "server/aspire/go.mod");
  assert.match(steps.find((step) => step.name === "Install pinned Aspire CLI").run, /--version 17\.0\.0/);
  assert.equal(steps.find((step) => step.name === "Restore, vet, and test the AppHost").run,
    "npm run dashboard:aspire:test");
  assert.match(steps.find((step) => step.name === "Generate and check real Aspire deployment bundles").run,
    /go test \.\/internal\/topology -run '\^TestDeploymentSamples\$'/);
  assert.equal(goTestPlan(["internal/topology/assets/aspire-entrypoint.bicep"]).aspire, true);
  assert.equal(steps.find((step) => step.name === "Install golangci-lint").run,
    jobs["server-quality"].steps.find((step) => step.name === "Install golangci-lint").run);
});

test("dashboard inputs retain native fixture coverage without running Go lint", () => {
  for (const file of ["dashboard/site/src/dashboard-app.js", "dashboard/site/dashboard-fragments/overview.json"]) {
    const plan = goTestPlan([file]);
    assert.deepEqual(selectedAreas(plan), goTestAreas);
    assert.equal(plan.query, true);
    assert.equal(plan.lint, false);
  }
});

test("Go CI filters are wired before job setup and retain full manual coverage", () => {
  assert.equal(jobs.changes.steps.find((step) => step.id === "plan").run, "node scripts/ci-test-plan.mjs --go");
  assert.equal(jobs.changes.steps[0].with["fetch-depth"], 0);
  for (const [id, output] of [
    ["server-quality", "lint"], ["server-tests", "tests"], ["shared-query", "query"],
    ["aspire-apphost", "aspire"], ["aspire-integration", "aspire-integration"],
  ]) {
    assert.equal(jobs[id].needs, "changes");
    assert.equal(jobs[id].if, `needs.changes.outputs.${output} == 'true'`);
  }
  assert.equal(jobs["server-quality"].services, undefined);
  assert.equal(jobs["shared-query"].services, undefined);
  assert.equal(jobs["server-tests"].strategy["fail-fast"], false);
  assert.equal(jobs["server-tests"].strategy.matrix, "${{ fromJSON(needs.changes.outputs.matrix) }}");
  assert.match(jobs["server-integration"].if, /event_name != 'pull_request'/);
  assert.equal(jobs["server-checks"].name, "Go format, lint, and tests");
  assert.equal(jobs["server-checks"].if, "always()");
  assert.deepEqual(jobs["server-checks"].needs,
    ["changes", "server-quality", "server-tests", "server-integration", "shared-query", "aspire-apphost",
      "aspire-integration"]);
  for (const event of ["pull_request", "push"]) {
    assert.ok(workflow.on[event].paths.includes("scripts/ci-test-plan.mjs"));
    assert.ok(workflow.on[event].paths.includes("scripts/run-unit-area.mjs"));
    assert.ok(workflow.on[event].paths.includes("scripts/test-aspire-apphost.mjs"));
    assert.ok(workflow.on[event].paths.includes("internal/topology/**"));
  }
});

test("Go unit jobs partition every package exactly once, including future packages", () => {
  const packages = [
    "internal/server", "internal/hostedcli", "internal/postgresx",
    "internal/query", "internal/operational/postgres", "cmd/cao-dashboard",
    "hosting", "postgres", "internal/future-package", "internal/server/child",
  ];
  const prefix = "github.com/githubnext/gh-cao/server/";
  const step = jobs["server-tests"].steps.find((step) => step.name === "Unit tests");
  const covered = [];
  const matrix = goTestPlan([], true).matrix.include.filter(({ area, shard }) => area !== "storage" || shard === 0);
  for (const { area, shard, shards } of matrix) {
    const result = spawnSync("bash", ["-c", `
      go() {
        if [[ "$3" == "list" ]]; then printf '%s\\n' "$MOCK_PACKAGES";
        else shift 7; printf '%s\\n' "$@"; fi
      }
      ${step.run}
    `], {
      encoding: "utf8",
      env: {
        ...process.env, MOCK_PACKAGES: packages.map((name) => prefix + name).join("\n"),
        GO_TEST_AREA: area, GO_TEST_MODE: "-short", TEST_SHARD: String(shard),
        TEST_SHARD_COUNT: area === "core" ? String(shards) : "1",
      },
    });
    assert.equal(result.status, 0, result.stderr);
    const selected = result.stdout.trim().split("\n").map((name) =>
      name.startsWith("./") ? name.slice(2) : name.slice(prefix.length));
    for (const name of selected) assert.equal(goTestArea(`server/${name}/file.go`), area);
    covered.push(...selected);
  }
  assert.deepEqual(covered.sort(), packages.sort());
  assert.match(step.env.POSTGRES_URL, /job\.services\.postgres/);
  assert.match(step.env.CAO_TEST_POSTGRES_URL, /job\.services\.postgres/);
  assert.equal(step.env.GO_TEST_MODE,
    "${{ (github.event_name == 'schedule' || github.event_name == 'workflow_dispatch') && '-count=1' || '-short' }}");
});

test("Go unit selection propagates package-list and test failures", () => {
  const step = jobs["server-tests"].steps.find((step) => step.name === "Unit tests");
  for (const area of [...goTestAreas, "unknown"]) {
    const result = spawnSync("bash", ["-c", `go() { return 23; }\n${step.run}`], {
      encoding: "utf8",
      env: {
        ...process.env, GO_TEST_AREA: area, GO_TEST_MODE: "-short",
        TEST_SHARD: "0", TEST_SHARD_COUNT: "1",
      },
    });
    assert.equal(result.status, area === "unknown" ? 1 : 23);
  }
});

test("core and storage select four shards while other areas retain a single job", () => {
  const shards = [0, 1, 2, 3].map((shard) => ({ area: "storage", shard, shards: 4 }));
  assert.deepEqual(goTestPlan(["server/internal/postgresx/schema_test.go"]).matrix.include, shards);
  const matrix = goTestPlan([], true).matrix.include;
  assert.deepEqual(matrix.filter(({ area }) => area === "storage"), shards);
  const core = shards.map((shard) => ({ ...shard, area: "core" }));
  assert.deepEqual(goTestPlan(["server/internal/query/query_test.go"]).matrix.include, core);
  assert.deepEqual(matrix.filter(({ area }) => area === "core"), core);
  assert.deepEqual(matrix.filter(({ area }) => !["storage", "core"].includes(area)),
    ["http", "hosted-cli"].map((area) => ({ area, shard: 0, shards: 1 })));
  const step = jobs["server-tests"].steps.find((step) => step.name === "Unit tests");
  assert.equal(step.env.TEST_SHARD, "${{ matrix.shard }}");
  assert.equal(step.env.TEST_SHARD_COUNT, "${{ matrix.shards }}");
  assert.ok(jobs["server-tests"].services.postgres);
});

test("core shards partition packages without compiling or listing other shards' tests", () => {
  const step = jobs["server-tests"].steps.find((step) => step.name === "Unit tests");
  const prefix = "github.com/githubnext/gh-cao/server/";
  const packages = [
    "cmd/cao-dashboard", "internal/collect", "internal/ingest", "internal/query",
    "internal/operational/postgres", "internal/future-package", "internal/server/child",
    "internal/simulator", "internal/webhookgateway",
  ].map((name) => prefix + name);
  const excluded = ["internal/server", "internal/hostedcli", "internal/postgresx"]
    .map((name) => prefix + name);
  const mock = `
    go() {
      if [[ "$3" == "list" ]]; then printf '%s\\n' "$MOCK_PACKAGES";
      else
        [[ "$*" != *" -list "* ]] || return 42
        [[ "$*" == *" -p 1 $GO_TEST_MODE -v "* ]] || return 43
        shift 7
        printf '%s\\n' "$@"
      fi
    }
  `;
  for (const mode of ["-short", "-count=1"]) {
    const covered = [];
    for (const { shard, shards } of goTestPlan(["server/internal/ingest/ingest_test.go"]).matrix.include) {
      const env = {
        ...process.env, GO_TEST_AREA: "core", GO_TEST_MODE: mode,
        TEST_SHARD: String(shard), TEST_SHARD_COUNT: String(shards),
        MOCK_PACKAGES: [...packages, ...excluded].toReversed().join("\n"),
      };
      const result = spawnSync("bash", ["-c", `${mock}\n${step.run}`], { encoding: "utf8", env });
      assert.equal(result.status, 0, result.stderr);
      const selected = result.stdout.trim().split("\n");
      assert.deepEqual(selected, [...packages].sort().filter((_, index) => index % shards === shard));
      covered.push(...selected);
      const reordered = spawnSync("bash", ["-c", `${mock}\n${step.run}`], {
        encoding: "utf8", env: { ...env, MOCK_PACKAGES: [...packages, ...excluded].join("\n") },
      });
      assert.equal(reordered.status, 0, reordered.stderr);
      assert.equal(reordered.stdout, result.stdout);
    }
    assert.deepEqual(covered.sort(), [...packages].sort());
  }
});

test("core shards fail closed on package-list errors, empty selections, and test failures", () => {
  const step = jobs["server-tests"].steps.find((step) => step.name === "Unit tests");
  for (const [mock, expected] of [
    ["go() { return 23; }", 23],
    ["go() { echo github.com/githubnext/gh-cao/server/internal/server; }", 1],
    ['go() { if [[ "$3" == "list" ]]; then echo example/core; else return 24; fi; }', 24],
  ]) {
    const result = spawnSync("bash", ["-c", `${mock}\n${step.run}`], {
      encoding: "utf8",
      env: {
        ...process.env, GO_TEST_AREA: "core", GO_TEST_MODE: "-short",
        TEST_SHARD: "0", TEST_SHARD_COUNT: "4",
      },
    });
    assert.equal(result.status, expected, result.stderr);
  }
});

test("storage shards execute every discovered test exactly once with existing test modes", () => {
  const step = jobs["server-tests"].steps.find((step) => step.name === "Unit tests");
  const names = [
    "TestOne", "TestTwo", "TestThree", "TestFour", "TestFive", "TestSix",
    "ExampleStore", "Example", "FuzzParser", "TestSeven", "TestEight",
  ];
  const mock = `
    go() {
      if [[ "$*" == *" -list "* ]]; then printf '%s\\n' "$MOCK_LIST";
      else
        [[ "$*" == *" $GO_TEST_MODE "* ]] || return 42
        [[ "\${!#}" == "./internal/postgresx" ]] || return 43
        printf '%s\\n' "$9"
      fi
    }
  `;
  for (const mode of ["-short", "-count=1"]) {
    const coverage = new Map(names.map((name) => [name, 0]));
    for (const { shard, shards } of goTestPlan(["server/internal/postgresx/schema_test.go"]).matrix.include) {
      const env = {
        ...process.env, GO_TEST_AREA: "storage", GO_TEST_MODE: mode,
        TEST_SHARD: String(shard), TEST_SHARD_COUNT: String(shards),
        MOCK_LIST: [...names.toReversed(), names[0], "ok example/postgresx"].join("\n"),
      };
      const result = spawnSync("bash", ["-c", `${mock}\n${step.run}`], { encoding: "utf8", env });
      assert.equal(result.status, 0, result.stderr);
      const pattern = new RegExp(result.stdout.trim());
      for (const name of names) {
        if (pattern.test(name)) coverage.set(name, coverage.get(name) + 1);
        assert.equal(pattern.test(`${name}Suffix`), false);
      }
      const reordered = spawnSync("bash", ["-c", `${mock}\n${step.run}`], {
        encoding: "utf8", env: { ...env, MOCK_LIST: names.join("\n") },
      });
      assert.equal(reordered.status, 0, reordered.stderr);
      assert.equal(reordered.stdout, result.stdout);
    }
    assert.deepEqual([...coverage.values()], names.map(() => 1));
  }
});

test("storage shards fail closed on discovery errors, empty selections, and test failures", () => {
  const step = jobs["server-tests"].steps.find((step) => step.name === "Unit tests");
  for (const [mock, expected] of [
    ["go() { return 23; }", 23],
    ["go() { printf '%s\\n' 'ok example/postgresx'; }", 1],
    ['go() { if [[ "$*" == *" -list "* ]]; then echo TestOne; else return 24; fi; }', 24],
  ]) {
    const result = spawnSync("bash", ["-c", `${mock}\n${step.run}`], {
      encoding: "utf8",
      env: {
        ...process.env, GO_TEST_AREA: "storage", GO_TEST_MODE: "-short",
        TEST_SHARD: "0", TEST_SHARD_COUNT: "4",
      },
    });
    assert.equal(result.status, expected, result.stderr);
  }
});

test("the stable Go check accepts intentional skips but rejects failures and cancellation", () => {
  const step = jobs["server-checks"].steps[0];
  for (const status of ["success", "skipped", "failure", "cancelled"]) {
    const result = spawnSync("bash", ["-c", step.run], {
      encoding: "utf8",
      env: {
        ...process.env,
        RESULTS: JSON.stringify({ changes: { result: "success" }, tests: { result: status } }),
      },
    });
    assert.equal(result.status, ["success", "skipped"].includes(status) ? 0 : 1);
  }
  const result = spawnSync("bash", ["-c", step.run], {
    encoding: "utf8",
    env: { ...process.env, RESULTS: JSON.stringify({ changes: { result: "skipped" } }) },
  });
  assert.equal(result.status, 1);
});
