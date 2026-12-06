import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import { workflow } from "./workflow-contract.helpers.mjs";

const source = workflow("aspire-devops-qa.md");
const config = parse(/^---\n([\s\S]*?)\n---/.exec(source)[1]);
const compiled = workflow("aspire-devops-qa.lock.yml");

test("Aspire QA keeps PR changes scoped and requests review for protected files", () => {
  const proposal = config["safe-outputs"]["create-pull-request"];
  assert.equal(proposal["protected-files"], "request-review");
  assert.deepEqual(proposal["allowed-files"], [
    "server/README.md",
    "server/internal/**",
    "server/cmd/**",
    "server/spec/*.tsp",
    "server/spec/*.mjs",
    "server/spec/generated/**",
    "server/aspire/simulator-inventory.json",
    "dashboard/site/src/**",
    "dashboard/site/test/unit/**",
    "dashboard/report/**",
  ]);
  const handler = parse(compiled).jobs.safe_outputs.steps.find(
    (step) => step.env?.GH_AW_SAFE_OUTPUTS_HANDLER_CONFIG);
  assert.ok(handler);
  const pr = JSON.parse(handler.env.GH_AW_SAFE_OUTPUTS_HANDLER_CONFIG).create_pull_request;
  assert.equal(pr.protected_files_policy, "request-review");
  assert.deepEqual(pr.allowed_files, proposal["allowed-files"]);
  assert.ok(pr.protected_files.includes("README.md"));
  assert.equal(pr.draft, true);
  assert.equal(pr.max, 1);
  assert.equal(pr.max_patch_files, 20);
});

test("Aspire QA exposes its installed CLI and SDK cache without mounting the runner home", () => {
  assert.equal(config.strict, true);
  assert.deepEqual(config.sandbox, {
    agent: { mounts: ["${{ env.ASPIRE_HOME }}:${{ env.ASPIRE_HOME }}:rw"] },
  });
  const install = config["pre-agent-steps"].find((step) =>
    step.name === "Install the Aspire CLI and restore the AppHost SDK");
  assert.match(install.run, /https:\/\/aspire\.dev\/install\.sh/);
  assert.match(install.run, /export PATH="\$HOME\/\.aspire\/bin:\$PATH"/);
  assert.match(install.run, /aspire restore --apphost server\/aspire\/apphost\.go/);
  assert.match(install.run, /echo "ASPIRE_HOME=\$HOME\/\.aspire" >> "\$GITHUB_ENV"/);
  assert.match(source, /export PATH="\$HOME\/\.aspire\/bin:\$PATH"/);
});

test("compiled Aspire QA passes the writable Aspire directory mount to AWF", (t) => {
  const jobs = parse(compiled).jobs;
  const execution = jobs.agent.steps.find((step) => step.id === "agentic_execution");
  assert.match(execution.run, /awf --config/);
  const mount = execution.run.match(/--mount ("\$\{\{ env\.ASPIRE_HOME \}\}:\$\{\{ env\.ASPIRE_HOME \}\}:rw")/);
  assert.ok(mount);
  assert.doesNotMatch(execution.run, /--mount '\$HOME/);
  assert.doesNotMatch(execution.run, /--mount ["']?\$HOME:\$HOME(?::|\/)/);

  const install = config["pre-agent-steps"].find((step) =>
    step.name === "Install the Aspire CLI and restore the AppHost SDK");
  const publish = install.run.split("\n").find((line) => line.includes("GITHUB_ENV"));
  const directory = mkdtempSync(join(tmpdir(), "cao-aspire-qa-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const home = join(directory, "runner home");
  const environmentFile = join(directory, "env");
  execFileSync("bash", ["-c", publish], {
    env: { ...process.env, HOME: home, GITHUB_ENV: environmentFile },
  });
  const published = readFileSync(environmentFile, "utf8").trim();
  assert.equal(published, `ASPIRE_HOME=${home}/.aspire`);
  const resolved = mount[1].replaceAll("${{ env.ASPIRE_HOME }}", published.slice("ASPIRE_HOME=".length));
  assert.equal(execFileSync("bash", ["-c", `printf '%s' ${resolved}`], { encoding: "utf8" }),
    `${home}/.aspire:${home}/.aspire:rw`);
});
