#!/usr/bin/env node
// Run release-pinned gh-aw compilation while honoring the reviewed private
// SelfCare gh-aw-main allowlist. When the allowlist is empty, this invokes
// directory mode unchanged so maintenance and slash-command workflows are
// regenerated alongside locks. When allowlisted SelfCare workflows exist,
// mixed-mode compilation targets only release-pinned workflow files (lock-only).

import { execFileSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { ALLOWLIST_PATH, releasePinnedWorkflowSources } from "./self-care-gh-aw-main-allowlist.mjs";

const SCHEDULE_SEED = "githubnext/gh-cao";

export function parseCompileWorkflowsArgs(argv) {
  let noEmit = false;
  for (const argument of argv) {
    if (argument === "--no-emit") {
      noEmit = true;
    } else {
      throw new Error(`Unknown argument: ${argument}`);
    }
  }
  return { noEmit };
}

export function buildReleaseCompilePlan(root, { noEmit = false } = {}) {
  const { hasAllowlistEntries, sources } = releasePinnedWorkflowSources(root);
  const args = [
    "aw",
    "compile",
    "--strict",
    ...(noEmit ? ["--no-emit"] : []),
    "--no-check-update",
    "--schedule-seed",
    SCHEDULE_SEED,
    "--action-mode",
    "action",
  ];

  if (!hasAllowlistEntries) {
    return { args, mixedMode: false, sourceCount: sources.length };
  }

  if (sources.length === 0) {
    throw new Error("No release-pinned workflow sources remain to compile");
  }

  return {
    args: [...args, ...sources],
    mixedMode: true,
    sourceCount: sources.length,
  };
}

function main() {
  const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
  const { noEmit } = parseCompileWorkflowsArgs(process.argv.slice(2));
  const plan = buildReleaseCompilePlan(root, { noEmit });

  if (plan.mixedMode && !noEmit) {
    console.error(
      `Mixed-mode lock-only compilation (${ALLOWLIST_PATH} has entries): regenerating ${plan.sourceCount} release-pinned locks only; directory-level maintenance and command workflows require an empty allowlist.`,
    );
  }

  execFileSync("gh", plan.args, { cwd: root, stdio: "inherit" });
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main();
  } catch (error) {
    console.error(error.message);
    process.exit(typeof error.status === "number" && error.status > 0 ? error.status : 1);
  }
}
