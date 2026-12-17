#!/usr/bin/env node
// Recompile SelfCare campaign workflows with a gh-aw compiler built from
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
//   node scripts/compile-self-care-gh-aw-main.mjs [--ref main] [--source DIR] [--no-emit] [self-care-workflow-id...]
//
// When one or more self-care* workflow IDs are provided, only those workflows
// are compiled. When omitted, all .github/workflows/self-care*.md workflows are
// compiled. --source reuses an existing github/gh-aw checkout (must be clean for
// emitting runs; dirty checkouts are allowed only with --no-emit).

import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readdirSync, rmSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { SELF_CARE_WORKFLOW_ID_PATTERN, WORKFLOW_DIRECTORY } from "./self-care-gh-aw-main-allowlist.mjs";

const GH_AW_REPOSITORY = "https://github.com/github/gh-aw.git";
const SCHEDULE_SEED = "githubnext/gh-cao";
const SELF_CARE_PATTERN = /^self-care(?:-.+)?\.md$/;

const USAGE =
  "Usage: node scripts/compile-self-care-gh-aw-main.mjs [--ref main] [--source DIR] [--no-emit] [self-care-workflow-id...]";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

export function parseArguments(argv) {
  const options = { ref: "main", source: undefined, noEmit: false, workflowIds: [] };
  for (let index = 0; index < argv.length; index += 1) {
    const argument = argv[index];
    if (argument === "--") {
      throw new Error(
        "Raw compiler pass-through ('--') is not supported; pass wrapper options and self-care* workflow IDs directly.",
      );
    }
    if (argument === "--ref" || argument === "--source") {
      const value = argv[index + 1];
      if (!value || value.startsWith("-")) throw new Error(`${argument} requires a value`);
      options[argument.slice(2)] = value;
      index += 1;
    } else if (argument === "--no-emit") {
      options.noEmit = true;
    } else if (argument === "--help" || argument === "-h") {
      options.help = true;
      return options;
    } else if (argument.startsWith("-")) {
      throw new Error(`Unknown option: ${argument}`);
    } else {
      options.workflowIds.push(argument);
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

export function ensureCleanSource(directory, { noEmit = false } = {}) {
  if (noEmit) return;
  const status = capture("git", ["-C", directory, "status", "--porcelain", "--untracked-files=all"]);
  if (status.length > 0) {
    throw new Error(
      `${directory} has uncommitted or untracked changes; emitting locks requires a clean github/gh-aw checkout (use --no-emit for dirty local validation).`,
    );
  }
}

export function removeLegacyCacheHooksDir(cacheDirectory) {
  rmSync(path.join(cacheDirectory, ".no-hooks"), { recursive: true, force: true });
}

function prepareSource({ ref, source, noEmit }) {
  if (source) {
    const directory = path.resolve(source);
    if (!existsSync(path.join(directory, "cmd", "gh-aw"))) {
      throw new Error(`${directory} is not a github/gh-aw checkout (missing cmd/gh-aw)`);
    }
    ensureCleanSource(directory, { noEmit });
    return directory;
  }
  const directory = path.join(root, ".tmp", "gh-aw-main");
  // Place the empty hooks dir beside the clone so git-lfs hook writes never dirty the working tree.
  const git = ["-c", `core.hooksPath=${path.join(root, ".tmp", "gh-aw-main-no-hooks")}`];
  if (!existsSync(path.join(directory, ".git"))) {
    mkdirSync(path.dirname(directory), { recursive: true });
    run("git", [...git, "clone", "--filter=blob:none", "--no-checkout", GH_AW_REPOSITORY, directory], { env: GIT_ENV });
  }
  run("git", [...git, "-C", directory, "fetch", "--tags", "--force", GH_AW_REPOSITORY, ref], { env: GIT_ENV });
  run("git", [...git, "-C", directory, "checkout", "--detach", "--force", "FETCH_HEAD"], { env: GIT_ENV });
  removeLegacyCacheHooksDir(directory);
  ensureCleanSource(directory, { noEmit });
  return directory;
}

function buildCompiler(directory, repoRoot = root) {
  const tmpRoot = path.join(repoRoot, ".tmp");
  mkdirSync(tmpRoot, { recursive: true });
  const binaryDirectory = mkdtempSync(path.join(tmpRoot, "gh-aw-main-bin-"));
  const binary = path.join(binaryDirectory, process.platform === "win32" ? "gh-aw.exe" : "gh-aw");
  const version = capture("git", ["-C", directory, "describe", "--tags", "--always"]);
  try {
    run("go", ["build", "-ldflags", `-s -w -X main.version=${version}`, "-o", binary, "./cmd/gh-aw"], {
      cwd: directory,
    });
    return { binary, binaryDirectory, version };
  } catch (error) {
    rmSync(binaryDirectory, { recursive: true, force: true });
    throw error;
  }
}

export function resolveSelfCareWorkflows(repoRoot, workflowIds = []) {
  if (workflowIds.length === 0) {
    const workflows = readdirSync(path.join(repoRoot, WORKFLOW_DIRECTORY))
      .filter((name) => SELF_CARE_PATTERN.test(name))
      .sort()
      .map((name) => `${WORKFLOW_DIRECTORY}/${name}`);
    if (workflows.length === 0) throw new Error(`No self-care workflows found under ${WORKFLOW_DIRECTORY}`);
    return workflows;
  }

  const selected = new Set();
  for (const workflowId of workflowIds) {
    if (
      workflowId.includes("/") ||
      workflowId.includes("\\") ||
      workflowId.endsWith(".md") ||
      workflowId.endsWith(".lock.yml")
    ) {
      throw new Error(
        `Invalid workflow target "${workflowId}": pass a self-care* workflow ID (without directory or file extension).`,
      );
    }
    if (!SELF_CARE_WORKFLOW_ID_PATTERN.test(workflowId)) {
      throw new Error(
        `Workflow "${workflowId}" is not a private self-care* workflow ID; only self-care* workflows may be compiled against gh-aw main.`,
      );
    }
    const relativePath = `${WORKFLOW_DIRECTORY}/${workflowId}.md`;
    if (!existsSync(path.join(repoRoot, relativePath))) {
      throw new Error(`Unknown self-care workflow ID "${workflowId}" (missing ${relativePath}).`);
    }
    selected.add(relativePath);
  }

  return [...selected].sort();
}

function main() {
  const options = parseArguments(process.argv.slice(2));
  if (options.help) {
    console.log(USAGE);
    return;
  }
  const workflows = resolveSelfCareWorkflows(root, options.workflowIds);
  const directory = prepareSource(options);
  const sha = capture("git", ["-C", directory, "rev-parse", "HEAD"]);
  const { binary, binaryDirectory, version } = buildCompiler(directory, root);

  try {
    console.error(`Compiling ${workflows.length} self-care workflow(s) with gh-aw ${version} (${sha})`);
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
        ...workflows,
      ],
      { cwd: root },
    );
  } finally {
    rmSync(binaryDirectory, { recursive: true, force: true });
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main();
  } catch (error) {
    console.error(error.message);
    process.exit(typeof error.status === "number" && error.status > 0 ? error.status : 1);
  }
}
