#!/usr/bin/env node
// Recompile SelfCare campaign workflows with a gh-aw compiler built from
// github/gh-aw at the HEAD of a branch (main by default), in dev action mode.
//
// Dev mode is required for work-queue participants: release and --gh-aw-ref
// locks install the queue CLI through github/gh-aw-actions/setup-cli and a
// published release, and neither exists for an unreleased gh-aw commit. Dev-mode
// jobs instead check out github/gh-aw (default branch, unpinned) at run time,
// use its ./actions/setup, and build the queue CLI from that checkout.
//
// Emitting runs also regenerate the repository-level workflows that gh-aw writes
// only in directory mode (agentics-maintenance.yml and the wq-<pool>.yml queue
// dispatchers). They are compiled from a temporary copy of .github/ and copied
// back; release-pinned locks are left untouched. Workflows the main compiler
// rejects are excluded from that copy and reported; a rejected self-care*
// workflow fails the run.
//
// Repository-level workflows are not compiled in dev mode: gh-aw's dev mode is for
// developing gh-aw itself, and those workflows would check out this repository and
// expect its ./actions directory and Go module. They are pinned instead to the
// newest gh-aw release tag the built commit contains, through github/gh-aw-actions,
// and that tag must be recorded as "repository_workflows" in the allowlist.
//
// Usage:
//   node scripts/compile-self-care-gh-aw-main.mjs [--ref main] [--source DIR] [--no-emit] [self-care-workflow-id...]
//
// When one or more self-care* workflow IDs are provided, only those workflows
// are compiled. When omitted, all .github/workflows/self-care*.md workflows are
// compiled. --source reuses an existing github/gh-aw checkout (must be clean for
// emitting runs; dirty checkouts are allowed only with --no-emit).

import { execFileSync, spawnSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, rmSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import {
  ALLOWLIST_PATH,
  RELEASE_TAG_PATTERN,
  REPOSITORY_WORKFLOW_PATTERN,
  SELF_CARE_WORKFLOW_ID_PATTERN,
  WORKFLOW_DIRECTORY,
  readSelfCareGhAwMainRepositoryRelease,
} from "./self-care-gh-aw-main-allowlist.mjs";

const GH_AW_REPOSITORY = "https://github.com/github/gh-aw.git";
const SCHEDULE_SEED = "githubnext/gh-cao";
const SELF_CARE_PATTERN = /^self-care(?:-.+)?\.md$/;
const BASE_COMPILE_ARGUMENTS = ["compile", "--strict", "--no-check-update", "--schedule-seed", SCHEDULE_SEED];
const COMPILE_ARGUMENTS = [...BASE_COMPILE_ARGUMENTS, "--action-mode", "dev"];

export function repositoryCompileArguments(release) {
  if (!RELEASE_TAG_PATTERN.test(release)) {
    throw new Error(`Repository-level workflows need a gh-aw release tag, got ${JSON.stringify(release)}`);
  }
  return [...BASE_COMPILE_ARGUMENTS, "--action-mode", "action", "--action-tag", release];
}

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

export function repositoryWorkflowFiles(directory) {
  return readdirSync(directory).filter((name) => REPOSITORY_WORKFLOW_PATTERN.test(name)).sort();
}

// Returns the workflow files a directory-mode `compile --json` result marks invalid.
// A rejected self-care* workflow is a queue participant candidate, so it cannot be dropped.
export function excludedWorkflows(results) {
  if (!Array.isArray(results)) throw new Error("gh-aw compile --json did not return a result list");
  const failed = results.filter((result) => result?.valid !== true).map((result) => String(result?.workflow ?? ""));
  const selfCare = failed.filter((name) => SELF_CARE_PATTERN.test(name));
  if (selfCare.length > 0) {
    throw new Error(`gh-aw main rejected self-care workflows: ${selfCare.join(", ")}`);
  }
  return failed.sort();
}

// Applies a generated repository-workflow directory to the target: files gh-aw wrote are
// copied, and generated files it no longer writes are removed.
export function syncRepositoryWorkflows(generatedDirectory, targetDirectory) {
  const generated = new Set(repositoryWorkflowFiles(generatedDirectory));
  for (const name of repositoryWorkflowFiles(targetDirectory)) {
    if (!generated.has(name)) rmSync(path.join(targetDirectory, name));
  }
  for (const name of generated) {
    cpSync(path.join(generatedDirectory, name), path.join(targetDirectory, name));
  }
  return [...generated];
}

function generateRepositoryWorkflows(binary, release) {
  const compileArguments = repositoryCompileArguments(release);
  const workspace = mkdtempSync(path.join(root, ".tmp", "gh-aw-main-repo-"));
  try {
    run("git", ["init", "-q", workspace]);
    const origin = spawnSync("git", ["-C", root, "remote", "get-url", "origin"], { encoding: "utf8" });
    if (origin.status === 0 && origin.stdout.trim()) {
      run("git", ["-C", workspace, "remote", "add", "origin", origin.stdout.trim()]);
    }
    // Copy only tracked and unignored files; ignored local caches live under .github/cao/.
    const files = capture("git", ["-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".github"])
      .split("\0")
      .filter((file) => file && existsSync(path.join(root, file)));
    for (const file of files) {
      mkdirSync(path.dirname(path.join(workspace, file)), { recursive: true });
      cpSync(path.join(root, file), path.join(workspace, file));
    }
    const workflowsDirectory = path.join(workspace, WORKFLOW_DIRECTORY);

    const validation = spawnSync(binary, [...compileArguments, "--no-emit", "--json"], {
      cwd: workspace,
      encoding: "utf8",
      maxBuffer: 256 * 1024 * 1024,
    });
    let results;
    try {
      results = JSON.parse(validation.stdout);
    } catch {
      throw new Error(`gh-aw compile --json produced no result list:\n${validation.stderr}`);
    }
    const excluded = excludedWorkflows(results);
    for (const name of excluded) rmSync(path.join(workflowsDirectory, name));
    if (excluded.length > 0) {
      console.error(`Excluding workflows gh-aw main rejects from repository-level generation: ${excluded.join(", ")}`);
    }

    run(binary, compileArguments, { cwd: workspace });
    const written = syncRepositoryWorkflows(workflowsDirectory, path.join(root, WORKFLOW_DIRECTORY));
    console.error(`Regenerated repository workflows pinned to gh-aw ${release}: ${written.join(", ") || "(none)"}`);
    if (readSelfCareGhAwMainRepositoryRelease(root) !== release) {
      console.error(`Record "repository_workflows": "${release}" in ${ALLOWLIST_PATH}.`);
    }
  } finally {
    rmSync(workspace, { recursive: true, force: true });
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
    console.error(`Compiling ${workflows.length} self-care workflow(s) with gh-aw ${version} (${sha}) in dev action mode`);
    run(binary, [...COMPILE_ARGUMENTS, ...(options.noEmit ? ["--no-emit"] : []), ...workflows], { cwd: root });
    if (!options.noEmit) {
      generateRepositoryWorkflows(binary, capture("git", ["-C", directory, "describe", "--tags", "--abbrev=0", "HEAD"]));
    }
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
