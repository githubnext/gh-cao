import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { reviewedBareInventory, reviewedCampaignInventory } from "../../server/kubernetes/review-inventory.mjs";
import { nativeInputs } from "../../server/kubernetes/deployment.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const script = join(root, "server/kubernetes/review-inventory.mjs");
const sha = "a".repeat(40);
const policy = JSON.stringify({ version: 1, "gh-aw-version": "v1.4.8", "control-plane": {
  campaigns: { security: { enabled: false, mode: "review", workers: {
    audit: { workflow: "security-audit", enabled: false },
  } } },
} });
const files = {
  ".github/workflows/security.md": `---
name: Security
description: Reviewed security campaign
imports:
  - uses: shared/control.md
    with:
      campaign: security
      role: orchestrator
---
# Campaign
`,
  ".github/workflows/security-audit.md": `---
name: Audit
imports:
  - uses: shared/control.md
    with:
      campaign: security
      role: worker
      worker: audit
---
# Worker
`,
  ".github/aw/campaigns/security.json": JSON.stringify({
    package: "octo/catalog/security", source: "octo/catalog/security@main", resolvedCommit: "b".repeat(40),
    files: [{ source: "security.md", destination: ".github/workflows/security.md", sha256: "c".repeat(64) }],
  }),
};

test("campaign inventory retains exact policy, source-bound workflows and honest readiness", () => {
  const content = reviewedCampaignInventory(policy, "Octo/Ops", sha, files);
  const result = JSON.parse(content);
  assert.equal(result.sourceRepository, "octo/ops");
  assert.equal(result.sourceSHA, sha);
  assert.equal(result.policySHA, sha);
  assert.equal(result.sources["configuration-policy"].rows[0].raw, policy);
  assert.equal(result.sources.campaigns.rows[0]["campaign-source"], "octo/catalog/security");
  assert.equal(result.sources.campaigns.rows[0]["campaign-update-state"], "unknown");
  assert.equal(result.sources.campaigns.rows[0]["campaign-enabled"], false);
  assert.equal(result.sources.campaigns.rows[0]["campaign-worker-count"], 1);
  assert.deepEqual(result.sources.workflows.rows.map((row) => row["workflow-role"]), ["worker", "orchestrator"]);
  for (const row of result.sources.workflows.rows) {
    assert.equal(`${row.organization}/${row.repository}`, "octo/ops");
    assert.equal(row.campaign, "security");
    assert.equal(row["inventory-ready"], false);
    assert.equal(row["admission-status"], "unavailable");
  }
  assert.throws(() => reviewedBareInventory(policy, "octo/ops", sha), /Bare monitoring/);
  assert.throws(() => reviewedCampaignInventory(policy, "octo/ops", sha, {}), /Missing source-bound/);
  assert.throws(() => reviewedCampaignInventory(policy, "octo/ops", "main", files), /immutable commit/);
  assert.throws(() => reviewedCampaignInventory(policy, "octo/ops", sha, {
    ...files, ".github/workflows/duplicate.md": files[".github/workflows/security.md"],
  }), /Multiple campaign orchestrators/);
  const unenrolled = JSON.parse(reviewedCampaignInventory(policy, "octo/ops", sha, {
    ...files, ".github/workflows/other.md": files[".github/workflows/security.md"].replace("campaign: security", "campaign: other"),
  }));
  assert.equal(unenrolled.sources.workflows.rows.length, 2);
  assert.throws(() => reviewedCampaignInventory(policy, "octo/ops", sha, {
    ...files, ".github/workflows/security.md": files[".github/workflows/security.md"].replace("campaign: security", "campaign: other"),
  }), /Missing source-bound/);
  const config = [
    "CAO_COLLECT_APP_ID=123", "CAO_COLLECT_CONTROL_REPOSITORY=octo/ops",
    `CAO_COLLECT_NATIVE_INVENTORY_DIGEST=${createHash("sha256").update(content).digest("hex")}`,
    "CAO_COLLECT_INVENTORY_LIMIT=1",
  ].join("\n");
  assert.throws(() => nativeInputs(content, config, policy, ""), /Bare monitoring/);
  const noRevision = JSON.parse(reviewedCampaignInventory(policy, "octo/ops", sha, {
    ...files, ".github/aw/campaigns/security.json": JSON.stringify({
      source: "octo/catalog/security@main",
      files: [{ destination: ".github/workflows/security.md", sha256: "c".repeat(64) }],
    }),
  }));
  assert.equal(noRevision.sources.campaigns.rows[0]["campaign-source"], "octo/catalog/security");
  assert.equal(noRevision.sources.campaigns.rows[0]["campaign-version"], "unknown");
});

test("package coordinates reject long invalid paths without backtracking", () => {
  const recordPath = ".github/aw/campaigns/security.json";
  const makeFiles = (coordinate) => ({
    ...files, [recordPath]: JSON.stringify({
      package: coordinate, resolvedCommit: "b".repeat(40),
      files: [{ destination: ".github/workflows/security.md" }],
    }),
  });
  const nested = JSON.parse(reviewedCampaignInventory(policy, "octo/ops", sha, makeFiles("octo/catalog/a/b")));
  assert.equal(nested.sources.campaigns.rows[0]["campaign-source"], "octo/catalog/a/b");
  const invalid = `0/-/${"-/".repeat(10000)}!`;
  const child = spawnSync(process.execPath, ["--input-type=module", "-e", `
    import { readFileSync } from "node:fs";
    import { reviewedCampaignInventory } from "./server/kubernetes/review-inventory.mjs";
    const { policy, sha, files } = JSON.parse(readFileSync(0, "utf8"));
    const inventory = JSON.parse(reviewedCampaignInventory(policy, "octo/ops", sha, files));
    if (inventory.sources.campaigns.rows[0]["campaign-source"] !== "") process.exitCode = 1;
  `], { cwd: root, encoding: "utf8", input: JSON.stringify({ policy, sha, files: makeFiles(invalid) }), timeout: 5000 });
  assert.equal(child.status, 0, child.error?.message || child.stderr);
});

test("campaign inventory omits workers not bound by reviewed policy", () => {
  const worker = files[".github/workflows/security-audit.md"];
  for (const [description, changed, expectedWorkers] of [
    ["undeclared worker", {
      ...files, ".github/workflows/security-audit.md": worker.replace("worker: audit", "worker: other"),
    }, 0],
    ["mismatched path", {
      ...files, ".github/workflows/other.md": worker,
    }, 1],
    ["missing worker identity", {
      ...files, ".github/workflows/security-audit.md": worker.replace("      worker: audit\n", ""),
    }, 0],
  ]) {
    const inventory = JSON.parse(reviewedCampaignInventory(policy, "octo/ops", sha, changed));
    assert.equal(inventory.sources.campaigns.rows[0]["campaign-worker-count"], 1, description);
    assert.equal(inventory.sources.workflows.rows.filter((row) => row["workflow-role"] === "worker").length,
      expectedWorkers, description);
  }
  const noWorkersPolicy = JSON.parse(policy);
  delete noWorkersPolicy["control-plane"].campaigns.security.workers;
  const noWorkers = JSON.parse(reviewedCampaignInventory(JSON.stringify(noWorkersPolicy), "octo/ops", sha, files));
  assert.equal(noWorkers.sources.campaigns.rows[0]["campaign-worker-count"], 0);
  assert.deepEqual(noWorkers.sources.workflows.rows.map((row) => row["workflow-role"]), ["orchestrator"]);
  const withoutWorker = { ...files };
  delete withoutWorker[".github/workflows/security-audit.md"];
  const inventory = JSON.parse(reviewedCampaignInventory(policy, "octo/ops", sha, withoutWorker));
  assert.equal(inventory.sources.campaigns.rows[0]["campaign-worker-count"], 1);
  assert.equal(inventory.sources.workflows.rows.length, 1);
});

test("checked-in Dependabot sources and bare inventory pass real provision-inventory validation", { timeout: 180_000 }, (t) => {
  mkdirSync(join(root, ".tmp"), { recursive: true });
  const directory = mkdtempSync(join(root, ".tmp/review-inventory-provision-"));
  t.after(() => rmSync(directory, { force: true, recursive: true }));
  const git = (...args) => execFileSync("git", args, { cwd: root, encoding: "utf8" });
  const revision = git("rev-parse", "HEAD").trim();
  const actualPolicy = git("show", `${revision}:.github/workflows/cao.json`);
  const paths = git("ls-tree", "-r", "--name-only", revision, ".github/workflows").trim().split("\n")
    .filter((path) => /^\.github\/workflows\/[^/]+\.md$/.test(path));
  const checkedInFiles = Object.fromEntries(paths.map((path) => [path, git("show", `${revision}:${path}`)]));
  const campaign = reviewedCampaignInventory(actualPolicy, "githubnext/gh-cao", revision, checkedInFiles);
  const parsed = JSON.parse(campaign);
  assert.equal(parsed.sources["configuration-policy"].rows[0].raw, actualPolicy);
  assert.deepEqual(parsed.sources.workflows.rows.filter((row) => row.campaign === "dependabot")
    .map((row) => row["workflow-role"]).sort(), ["orchestrator", "worker"]);
  const barePolicy = JSON.stringify({ version: 1, "gh-aw-version": "v1.4.8", "control-plane": { campaigns: {} } });
  const bare = reviewedBareInventory(barePolicy, "githubnext/gh-cao", sha);
  const binary = join(directory, "cao-dashboard");
  const env = { ...process.env, TMPDIR: join(root, ".tmp") };
  const build = spawnSync("go", ["build", "-o", binary, "./cmd/cao-dashboard"], {
    cwd: join(root, "server"), env, encoding: "utf8", timeout: 150_000,
  });
  assert.equal(build.status, 0, build.stderr);
  function provision(content, digest) {
    const source = join(directory, "inventory.json");
    writeFileSync(source, content);
    return spawnSync(binary, ["provision-inventory", "--source", source, "--sha256", digest,
      "--namespace", "test", "--postgres-url", "invalid"], { cwd: root, env, encoding: "utf8" });
  }
  for (const content of [campaign, bare]) {
    const digest = createHash("sha256").update(content).digest("hex");
    const valid = provision(content, digest);
    assert.notEqual(valid.status, 0);
    assert.match(valid.stderr, /postgres|connection|database/i);
    assert.doesNotMatch(valid.stderr, /native inventory|inventory snapshot/i);
    const invalid = provision(content, "0".repeat(64));
    assert.notEqual(invalid.status, 0);
    assert.match(invalid.stderr, /inventory snapshot digest mismatch/);
    assert.doesNotMatch(invalid.stderr, /postgres|connection|database/i);
  }
});

test("CLI fetches every source at the requested immutable SHA and refuses incomplete trees", (t) => {
  mkdirSync(join(root, ".tmp"), { recursive: true });
  const directory = mkdtempSync(join(root, ".tmp/review-inventory-"));
  t.after(() => rmSync(directory, { force: true, recursive: true }));
  const fixture = join(directory, "fixture.json");
  const log = join(directory, "calls.jsonl");
  const output = join(directory, "inventory.json");
  writeFileSync(fixture, JSON.stringify({ policy, files }));
  const fake = join(directory, "gh");
  writeFileSync(fake, `#!${process.execPath}
const fs = require("node:fs");
const path = process.argv.at(-1);
fs.appendFileSync(process.env.TEST_LOG, JSON.stringify(path) + "\\n");
const fixture = JSON.parse(fs.readFileSync(process.env.TEST_FIXTURE));
if (path.includes("/git/trees/")) {
  console.log(JSON.stringify({ truncated: process.env.TRUNCATED === "1", tree:
    Object.keys(fixture.files).map(path => ({ path, type: "blob" })) }));
} else {
  const name = decodeURIComponent(path.split("/contents/")[1].split("?")[0]);
  const content = name === ".github/workflows/cao.json" ? fixture.policy : fixture.files[name];
  process.stdout.write(content + (process.env.TEST_LARGE === "1" && name.endsWith(".md") ? "x".repeat(9 << 20) : ""));
}
`, { mode: 0o700 });
  const env = { ...process.env, PATH: `${directory}:${process.env.PATH}`, TEST_FIXTURE: fixture, TEST_LOG: log };
  const run = (extra = {}) => spawnSync(process.execPath, [script, "octo/ops", sha, output], {
    cwd: root, encoding: "utf8", env: { ...env, ...extra },
  });
  const result = run();
  assert.equal(result.status, 0, result.stderr);
  assert.equal(JSON.parse(readFileSync(output)).sources.campaigns.rows.length, 1);
  const calls = readFileSync(log, "utf8").trim().split("\n").map(JSON.parse);
  assert.equal(calls.length, 2 + Object.keys(files).length);
  assert.ok(calls.every((path) => path.includes(`/git/trees/${sha}?`) || path.endsWith(`?ref=${sha}`)));
  assert.notEqual(run().status, 0, "exclusive output must not overwrite reviewed bytes");
  rmSync(output);
  const incomplete = run({ TRUNCATED: "1" });
  assert.notEqual(incomplete.status, 0);
  assert.match(incomplete.stderr, /Incomplete source tree/);
  assert.throws(() => readFileSync(output), /ENOENT/);
  const oversized = run({ TEST_LARGE: "1" });
  assert.notEqual(oversized.status, 0);
  assert.match(oversized.stderr, /source byte bound exceeded/);
  assert.throws(() => readFileSync(output), /ENOENT/);
});
