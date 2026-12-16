import { readdirSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const unitDirectory = join(root, "tests", "unit");

export const unitTestAreas = {
  activity: [/^activity-/, /^workflow-value-publication\./, /^workflow-values-recurring\./, /^actions-log\./, /^github-api-budget\./, /^github-telemetry\./],
  dashboard: [/^dashboard-/, /^cli-action-/, /^server-azure-/],
  workflows: [
    /^workflow-contract-/, /^control-/, /^campaign-/, /^contoso-/, /^modernization\./,
    /^github-apps\./, /^gh-aw-version-/, /^release-workflow\./, /^release-schedule\./, /^build-release\./,
    /^add-operational-value-skill\./, /^token-intervention-lifecycle\./,
  ],
  tooling: [
    /^cao-/, /^ops-publish/, /^optimization-/, /^dependabot-/, /^self-care-/, /^container-engine\./, /^podman-ci\./,
    /^eslint-rules-/, /^actions-context\./, /^actions-runtime\./, /^agent-plugin\./, /^central-agentic-ops-skill\./,
    /^install-script\./, /^installer-canary\./, /^repository-/, /^no-hardcoded-github-actions-url\./,
    /^token-optimization-data-contract\./, /^unit-area-selection\./, /^update-deps\./,
    /^backfill-stress-report\./, /^company-stress\./, /^source-map-compat\./,
    /^maintainer-simulation\./, /^local-artifacts\./,
    /^kubernetes-local\./,
    /^(?:native-value-import|value-session-archive)\./,
    /^session-archive-grader-source-pins\./,
    /^projects-report\./,
  ],
  documentation: [
    /^docs-/, /^landing-page-/, /^catalog-page\./,
    /^agent-docs-validation\./, /^architecture-model\./, /^svg-visual-language\./,
  ],
};

export function partitionUnitTests(files) {
  const partition = Object.fromEntries(Object.keys(unitTestAreas).map((area) => [area, []]));
  for (const file of files) {
    const matches = Object.entries(unitTestAreas)
      .filter(([, patterns]) => patterns.some((pattern) => pattern.test(file)))
      .map(([area]) => area);
    if (matches.length !== 1) {
      throw new Error(`Unit test ${file} must belong to exactly one area (found: ${matches.join(", ") || "none"})`);
    }
    partition[matches[0]].push(file);
  }
  for (const [area, selected] of Object.entries(partition)) {
    if (selected.length === 0) throw new Error(`Unit test area ${area} has no tests`);
  }
  return partition;
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const area = process.argv[2];
  if (!Object.hasOwn(unitTestAreas, area) || process.argv.length !== 3) {
    throw new Error(`Expected one unit test area: ${Object.keys(unitTestAreas).join(", ")}`);
  }
  const files = readdirSync(unitDirectory).filter((file) => file.endsWith(".test.mjs")).sort();
  const selected = partitionUnitTests(files)[area].map((file) => join(unitDirectory, file));
  let template;
  let result;
  try {
    if (area === "dashboard" && process.env.POSTGRES_URL) {
      // Provision partitions once; each dashboard fixture still owns a private database.
      const { prepareDashboardPostgresTemplate } = await import("../tests/helpers/dashboard-snapshot.mjs");
      template = await prepareDashboardPostgresTemplate();
    }
    result = spawnSync(process.execPath, ["--test",
      ...(process.env.POSTGRES_URL ? ["--test-concurrency=4"] : []), ...selected], {
      stdio: "inherit",
      env: { ...process.env, ...(template ? { CAO_TEST_POSTGRES_TEMPLATE: template.postgresURL } : {}) },
    });
  } finally {
    await template?.close();
  }
  if (result.error) throw result.error;
  if (result.signal) process.kill(process.pid, result.signal);
  process.exitCode = result.status ?? 1;
}
