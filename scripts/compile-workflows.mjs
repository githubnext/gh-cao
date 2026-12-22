#!/usr/bin/env node
// Compile every workflow with the gh-aw release pinned in .github/workflows/cao.json.

import { execFileSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";

export function compileArguments(argv) {
  let noEmit = false;
  for (const argument of argv) {
    if (argument !== "--no-emit") throw new Error(`Unknown argument: ${argument}`);
    noEmit = true;
  }
  return [
    "aw",
    "compile",
    "--strict",
    ...(noEmit ? ["--no-emit"] : []),
    "--no-check-update",
    "--schedule-seed",
    "githubnext/gh-cao",
    "--action-mode",
    "action",
  ];
}

function main() {
  const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
  execFileSync("gh", compileArguments(process.argv.slice(2)), { cwd: root, stdio: "inherit" });
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main();
  } catch (error) {
    console.error(error.message);
    process.exit(typeof error.status === "number" && error.status > 0 ? error.status : 1);
  }
}
