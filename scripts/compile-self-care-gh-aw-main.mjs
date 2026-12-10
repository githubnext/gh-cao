#!/usr/bin/env node
// Recompile the SelfCare campaign workflows with a gh-aw compiler built from
// github/gh-aw at the HEAD of a branch (main by default). The generated locks
// pin runtime actions to the same commit through --gh-aw-ref.
//
// --gh-aw-ref implies release mode, so setup resolves to
// github/gh-aw/actions/setup@<sha> instead of the github/gh-aw-actions refs that
// compile:locks emits. This is intentional: github/gh-aw-actions only receives
// release-tag syncs, so an unreleased gh-aw commit does not exist there and
// --action-mode action --action-tag <sha> would emit an unresolvable pin.
//
// Usage:
//   node scripts/compile-self-care-gh-aw-main.mjs [--ref main] [--source DIR] [--no-emit] [-- extra compile args]
//
// --source reuses an existing github/gh-aw checkout as-is (no fetch/checkout).
// Without it, the repository is cached under .tmp/gh-aw-main and reset to the ref.

import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readdirSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const GH_AW_REPOSITORY = "https://github.com/github/gh-aw.git";
const SCHEDULE_SEED = "githubnext/gh-cao";
const WORKFLOW_DIRECTORY = ".github/workflows";
const SELF_CARE_PATTERN = /^self-care(?:-.+)?\.md$/;

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

function parseArguments(argv) {
  const options = { ref: "main", source: undefined, noEmit: false, extra: [] };
  for (let index = 0; index < argv.length; index += 1) {
    const argument = argv[index];
    if (argument === "--") {
      options.extra = argv.slice(index + 1);
      break;
    }
    if (argument === "--ref" || argument === "--source") {
      const value = argv[index + 1];
      if (!value || value.startsWith("--")) throw new Error(`${argument} requires a value`);
      options[argument.slice(2)] = value;
      index += 1;
    } else if (argument === "--no-emit") {
      options.noEmit = true;
    } else if (argument === "--help" || argument === "-h") {
      console.log(
        "Usage: node scripts/compile-self-care-gh-aw-main.mjs [--ref main] [--source DIR] [--no-emit] [-- extra compile args]",
      );
      process.exit(0);
    } else {
      throw new Error(`Unknown argument: ${argument}`);
    }
  }
  return options;
}

function run(command, args, options = {}) {
  console.error(`$ ${command} ${args.join(" ")}`);
  execFileSync(command, args, { stdio: "inherit", ...options });
}

// LFS assets (docs, slides) are not needed to build the compiler.
const GIT_ENV = { ...process.env, GIT_LFS_SKIP_SMUDGE: "1" };

function capture(command, args, options = {}) {
  return execFileSync(command, args, { encoding: "utf8", ...options }).trim();
}

function prepareSource({ ref, source }) {
  if (source) {
    const directory = path.resolve(source);
    if (!existsSync(path.join(directory, "cmd", "gh-aw"))) {
      throw new Error(`${directory} is not a github/gh-aw checkout (missing cmd/gh-aw)`);
    }
    return directory;
  }
  const directory = path.join(root, ".tmp", "gh-aw-main");
  // Avoid git-lfs hooks installed by the clone; the compiler build needs neither.
  const git = ["-c", `core.hooksPath=${path.join(directory, ".no-hooks")}`];
  if (!existsSync(path.join(directory, ".git"))) {
    mkdirSync(path.dirname(directory), { recursive: true });
    run("git", [...git, "clone", "--filter=blob:none", "--no-checkout", GH_AW_REPOSITORY, directory], { env: GIT_ENV });
  }
  run("git", [...git, "-C", directory, "fetch", "--tags", "--force", GH_AW_REPOSITORY, ref], { env: GIT_ENV });
  run("git", [...git, "-C", directory, "checkout", "--detach", "--force", "FETCH_HEAD"], { env: GIT_ENV });
  return directory;
}

function buildCompiler(directory) {
  const binary = path.join(directory, process.platform === "win32" ? "gh-aw.exe" : "gh-aw");
  const version = capture("git", ["-C", directory, "describe", "--tags", "--always"]);
  run("go", ["build", "-ldflags", `-s -w -X main.version=${version}`, "-o", binary, "./cmd/gh-aw"], {
    cwd: directory,
  });
  return { binary, version };
}

function selfCareWorkflows() {
  const workflows = readdirSync(path.join(root, WORKFLOW_DIRECTORY))
    .filter((name) => SELF_CARE_PATTERN.test(name))
    .sort()
    .map((name) => `${WORKFLOW_DIRECTORY}/${name}`);
  if (workflows.length === 0) throw new Error(`No self-care workflows found under ${WORKFLOW_DIRECTORY}`);
  return workflows;
}

function main() {
  const options = parseArguments(process.argv.slice(2));
  const directory = prepareSource(options);
  const sha = capture("git", ["-C", directory, "rev-parse", "HEAD"]);
  const { binary, version } = buildCompiler(directory);
  const workflows = selfCareWorkflows();

  console.error(`Compiling ${workflows.length} self-care workflows with gh-aw ${version} (${sha})`);
  run(
    binary,
    [
      "compile",
      "--strict",
      "--no-check-update",
      "--schedule-seed",
      SCHEDULE_SEED,
      "--gh-aw-ref",
      sha,
      ...(options.noEmit ? ["--no-emit"] : []),
      ...options.extra,
      ...workflows,
    ],
    { cwd: root },
  );
}

try {
  main();
} catch (error) {
  console.error(error.message);
  process.exit(typeof error.status === "number" && error.status > 0 ? error.status : 1);
}
