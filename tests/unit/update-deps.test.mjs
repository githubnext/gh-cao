import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const updater = fileURLToPath(new URL("../../scripts/update-deps.mjs", import.meta.url));

function fixture(t) {
  const root = realpathSync(mkdtempSync(path.join(os.tmpdir(), "cao-update-deps-")));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const write = (file, content = "{}\n") => {
    const target = path.join(root, file);
    mkdirSync(path.dirname(target), { recursive: true });
    writeFileSync(target, content);
  };

  write(".gitignore", "node_modules/\ndist/\n");
  for (const file of [
    "package.json",
    "package-lock.json",
    "dashboard/site/package.json",
    "dashboard/site/package-lock.json",
    "dashboard/site/packages/local/package.json",
    "server/spec/package.json",
    "server/spec/package-lock.json",
  ]) write(file);
  execFileSync("git", ["init", "--quiet"], { cwd: root });
  execFileSync("git", ["add", "."], { cwd: root });
  write("new package/package.json");
  write("node_modules/ignored/package.json");
  write("dashboard/site/dist/package.json");
  mkdirSync(path.join(root, "scripts"));
  copyFileSync(updater, path.join(root, "scripts/update-deps.mjs"));

  const fakeNpm = path.join(root, "fake-npm.cjs");
  writeFileSync(fakeNpm, `
const fs = require("node:fs");
const args = process.argv.slice(2);
fs.appendFileSync(process.env.TEST_LOG, JSON.stringify({ cwd: process.cwd(), args }) + "\\n");
if (process.env.FAIL_MANIFEST && args.at(-1)?.endsWith(process.env.FAIL_MANIFEST)) process.exit(23);
`);
  const log = path.join(root, "npm.log");
  return {
    root,
    log,
    run(extra = {}) {
      execFileSync(process.execPath, [path.join(root, "scripts/update-deps.mjs")], {
        cwd: root,
        env: { ...process.env, npm_execpath: fakeNpm, TEST_LOG: log, ...extra },
        stdio: "pipe",
      });
    },
    calls() {
      return readFileSync(log, "utf8").trim().split("\n").map((line) => JSON.parse(line));
    },
  };
}

test("updates all repository manifests before refreshing lockfiles and server contracts", (t) => {
  const repo = fixture(t);
  repo.run();
  const calls = repo.calls();
  const updates = calls.filter(({ args }) => args[0] === "exec");
  assert.deepEqual(updates.map(({ args }) => path.relative(repo.root, args.at(-1)).replaceAll(path.sep, "/")), [
    "dashboard/site/package.json",
    "dashboard/site/packages/local/package.json",
    "new package/package.json",
    "package.json",
    "server/spec/package.json",
  ]);
  for (const { args } of updates) {
    assert.deepEqual(args.slice(0, -1), [
      "exec", "--yes", "--package=npm-check-updates@23.1.1", "--",
      "ncu", "--cooldown", "3", "-u", "--install", "never", "--packageFile",
    ]);
  }

  const installs = calls.filter(({ args }) => args[0] === "update");
  assert.deepEqual(installs.map(({ cwd }) => path.relative(repo.root, cwd).replaceAll(path.sep, "/")), [
    "dashboard/site", "", "server/spec",
  ]);
  for (const { args } of installs) {
    const cutoff = Date.parse(args[1].slice("--before=".length));
    assert.ok(args[1].startsWith("--before="));
    assert.ok(Math.abs(Date.now() - cutoff - 3 * 24 * 60 * 60 * 1000) < 60_000);
  }
  assert.ok(calls.indexOf(installs[0]) > calls.indexOf(updates.at(-1)));
  assert.deepEqual(calls.slice(-2).map(({ cwd, args }) => [path.relative(repo.root, cwd), args]), [
    [path.join("server", "spec"), ["run", "generate"]],
    [path.join("server", "spec"), ["test"]],
  ]);
});

test("stops before refreshing lockfiles if a manifest update fails", (t) => {
  const repo = fixture(t);
  assert.throws(() => repo.run({ FAIL_MANIFEST: path.join("packages", "local", "package.json") }));
  assert.ok(repo.calls().every(({ args }) => args[0] === "exec"));
});
