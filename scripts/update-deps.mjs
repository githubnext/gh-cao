import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import path from "node:path";

const root = path.resolve(import.meta.dirname, "..");
const npm = process.env.npm_execpath;

if (!npm) throw new Error("Run this script with npm run update-deps.");

const manifests = execFileSync("git", [
  "ls-files", "--cached", "--others", "--exclude-standard", "-z", "--",
  "package.json", ":(glob)**/package.json",
], { cwd: root, encoding: "utf8" })
  .split("\0")
  .filter((file) => file && existsSync(path.join(root, file)))
  .sort();

function runNpm(args, cwd = root) {
  execFileSync(process.execPath, [npm, ...args], { cwd, stdio: "inherit" });
}

for (const manifest of manifests) {
  runNpm([
    "exec", "--yes", "--package=npm-check-updates@23.1.1", "--",
    "ncu", "--cooldown", "3", "-u", "--install", "never",
    "--packageFile", path.join(root, manifest),
  ]);
}

for (const manifest of manifests) {
  const directory = path.dirname(path.join(root, manifest));
  if (!["package-lock.json", "npm-shrinkwrap.json"].some((file) => existsSync(path.join(directory, file)))) continue;
  const before = new Date(Date.now() - 3 * 24 * 60 * 60 * 1000).toISOString();
  runNpm(["update", `--before=${before}`], directory);
}

if (manifests.includes("server/spec/package.json")) {
  const directory = path.join(root, "server/spec");
  runNpm(["run", "generate"], directory);
  runNpm(["test"], directory);
}
