#!/usr/bin/env node

import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const REPOSITORY = /^[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+$/;
const LOGGER_IMPORT = "\"github.com/githubnext/gh-cao/server/internal/logger\"";
const GENERATED = /^\/\/ Code generated .* DO NOT EDIT\.$/m;
const REFS = ["origin/main", "main"];

export const localCollection = true;

export const definition = {
  schemaVersion: 3,
  slug: "self-care-server-go-logging",
  repository: "githubnext/gh-cao",
  workflowName: "SelfCare / Server Go Logging",
  sourcePath: ".github/workflows/self-care-server-go-logging.md",
  adoption: {
    commit: "dd2a3fb139c772f80dead185d769d78e4748386a",
    adoptedAt: "2026-09-25T19:25:39Z",
    baselineCommit: "4f50324e89b16198fc558f1a040e51d76f775a06",
    baselineAt: "2026-09-25T19:22:57Z",
  },
  evaluation: {
    mode: "baseline-comparable",
  },
  intent: {
    goal: "Give production server Go subsystems a privacy-preserving diagnostic boundary through server/internal/logger, with focused real unit tests.",
  },
  evidence: {
    key: "server-go-internal-logger-adoption",
    measurementKind: "snapshot",
    repositories: ["githubnext/gh-cao"],
    opportunity: "A production Go source file under server/ at the cutoff commit: not *_test.go, not generated (\"// Code generated ... DO NOT EDIT.\"), not under a vendor/ directory and not in server/internal/logger/ — the workflow's adoption-time rotation population.",
    filters: [
      "Cutoff commit is the last first-parent commit of main whose committer time is at or before windowEnd.",
      "A file attains the outcome when its content imports github.com/githubnext/gh-cao/server/internal/logger.",
      "A package is the directory of an eligible file; it has tests when that directory contains at least one *_test.go file at the cutoff.",
      "Counts every actor's changes; no workflow output, pull request or run is read.",
    ],
    collection: "Resolve each cutoff in a local immutable checkout of githubnext/gh-cao, list server/ at that commit once and read the candidate blobs in one git cat-file batch.",
    window: {
      durationDays: 7,
      cadenceDays: 7,
      maturationDays: 0,
    },
    zeroRule: "An available cutoff with eligible files and no logger imports records 0 percent.",
    missingRule: "A missing checkout, an unresolvable cutoff, a main tip older than windowEnd (possibly stale) or no eligible files records the snapshot unavailable, never zero.",
  },
  acquisition: {
    requirements: [
      {
        source: "git",
        pool: "git",
        primitive: "git.tree-blob-snapshot.v1",
        scope: "githubnext/gh-cao/server-go",
        cache: "immutable",
      },
    ],
  },
  model: {
    architecture: "Problem-first repository-state measurement of server Go source at immutable main commits, independent of gh-aw pull requests, rotation state and runs.",
    recommendation: "Use the share of eligible production server Go files that import the internal logger as the primary outcome, with the share of eligible packages that have unit tests as a diagnostic. Count adoption regardless of actor and describe adoption-timed movement as association.",
    presentation: {
      label: "Server Go internal logger adoption",
      betterLabel: "More production server code with a privacy-preserving diagnostic boundary",
    },
  },
  summary: {
    nativeLabel: "Production server Go files using the internal logger",
  },
  metricDisposition: {
    retained: [
      "Logger adoption share is the primary repository outcome over the workflow's own rotation population.",
      "Tested package share is a diagnostic for the required focused unit tests; it cannot prove tests are mock-free.",
    ],
    rejected: [
      "Log call counts: the workflow caps additions at three per change, so more calls are not better.",
      "Pull requests opened, rotation state and worker runs are gh-aw mechanism signals.",
      "Behavior preservation and logging privacy are quality gates verified by review and tests, not measurable from source state.",
    ],
  },
  metrics: [
    {
      id: "logger-file-share",
      name: "Internal logger adoption",
      role: "primary",
      formula: "100 × eligible production server Go files importing server/internal/logger ÷ eligible production server Go files at the cutoff",
      direction: "increase",
      unit: "percent",
      presentation: {
        name: "Files using the internal logger",
        legendLabel: "Logger files (%)",
        transform: "identity",
      },
    },
    {
      id: "tested-package-share",
      name: "Tested package share",
      role: "diagnostic",
      formula: "100 × packages of eligible files whose directory contains a *_test.go file ÷ packages of eligible files at the cutoff",
      direction: "increase",
      unit: "percent",
      presentation: {
        name: "Packages with unit tests",
        legendLabel: "Tested packages (%)",
        transform: "identity",
      },
    },
  ],
  validationExamples: {
    targetAttained: {
      valid: true,
      eligibleFileCount: 40,
      loggerFileCount: 20,
      packageCount: 10,
      testedPackageCount: 10,
    },
    targetMissed: {
      valid: true,
      eligibleFileCount: 40,
      loggerFileCount: 0,
      packageCount: 10,
      testedPackageCount: 6,
    },
    missing: { valid: false },
    malformed: {
      valid: true,
      eligibleFileCount: 40,
      loggerFileCount: "many",
      packageCount: 10,
      testedPackageCount: 6,
    },
  },
};

const share = (part, whole) => Math.round((10_000 * part) / whole) / 100;
const count = (value) => Number.isInteger(value) && value >= 0;

export function scoreMetric(id, evidence) {
  if (evidence?.valid !== true) return null;
  const { eligibleFileCount, loggerFileCount, packageCount, testedPackageCount } = evidence;
  if (![eligibleFileCount, loggerFileCount, packageCount, testedPackageCount].every(count)
      || eligibleFileCount === 0 || packageCount === 0
      || loggerFileCount > eligibleFileCount || testedPackageCount > packageCount) {
    return null;
  }
  if (id === "logger-file-share") return share(loggerFileCount, eligibleFileCount);
  if (id === "tested-package-share") return share(testedPackageCount, packageCount);
  return null;
}

export function eligiblePath(file) {
  return file.startsWith("server/") && file.endsWith(".go") && !file.endsWith("_test.go")
    && !file.split("/").includes("vendor") && !file.startsWith("server/internal/logger/");
}

/**
 * Derive one snapshot from the files present at a cutoff commit.
 * `paths` lists every server/ path at the commit; `contents` maps each candidate path to its source.
 */
export function buildEvidence({ repository, commit, paths, contents }) {
  const base = {
    maturityStatus: "matured",
    dubious: false,
    key: definition.evidence.key,
    repositories: [repository],
    opportunity: definition.evidence.opportunity,
    filters: definition.evidence.filters,
    collection: definition.evidence.collection,
    measurementKind: definition.evidence.measurementKind,
    window: definition.evidence.window,
    commit,
  };
  const eligible = paths.filter(eligiblePath).filter((file) => {
    const source = contents.get(file);
    if (typeof source !== "string") throw new Error(`Missing source for ${file} at ${commit}`);
    return !GENERATED.test(source);
  }).sort();
  if (eligible.length === 0) {
    return { ...base, valid: false, coverageStatus: "missing", missingReason: "no-eligible-server-go-files" };
  }
  const loggerFileCount = eligible.filter((file) => contents.get(file).includes(LOGGER_IMPORT)).length;
  const tests = new Set(paths.filter((file) => file.endsWith("_test.go")).map((file) => path.posix.dirname(file)));
  const packages = [...new Set(eligible.map((file) => path.posix.dirname(file)))].sort();
  return {
    ...base,
    valid: true,
    coverageStatus: "complete",
    eligibleFileCount: eligible.length,
    loggerFileCount,
    packageCount: packages.length,
    testedPackageCount: packages.filter((directory) => tests.has(directory)).length,
    untestedPackages: packages.filter((directory) => !tests.has(directory)),
    eligibleCount: eligible.length,
    populationDigest: createHash("sha256").update(eligible.join("\n")).digest("hex"),
  };
}

function git(checkout, args, input) {
  return execFileSync("git", ["-C", checkout, ...args], {
    encoding: "utf8",
    input,
    maxBuffer: 256 * 1024 * 1024,
    stdio: [input === undefined ? "ignore" : "pipe", "pipe", "pipe"],
  });
}

function tryGit(checkout, args) {
  try {
    return git(checkout, args).trim();
  } catch {
    return null;
  }
}

function readBlobs(checkout, commit, files) {
  const output = execFileSync("git", ["-C", checkout, "cat-file", "--batch"], {
    input: files.map((file) => `${commit}:${file}\n`).join(""),
    maxBuffer: 256 * 1024 * 1024,
    stdio: ["pipe", "pipe", "pipe"],
  });
  const contents = new Map();
  let offset = 0;
  for (const file of files) {
    const newline = output.indexOf(10, offset);
    const [, type, size] = output.subarray(offset, newline).toString("utf8").split(" ");
    if (type !== "blob") throw new Error(`Unreadable blob ${file} at ${commit}`);
    const start = newline + 1;
    contents.set(file, output.subarray(start, start + Number(size)).toString("utf8"));
    offset = start + Number(size) + 1;
  }
  return contents;
}

function validRequest(request) {
  return request
    && ["windowStart", "windowEnd", "observedAt"].every((field) => typeof request[field] === "string"
      && Number.isFinite(Date.parse(request[field])))
    && Date.parse(request.windowStart) < Date.parse(request.windowEnd);
}

export async function collectBatch(requests, context = {}) {
  if (!Array.isArray(requests) || requests.length === 0 || requests.some((request) => !validRequest(request))) {
    throw new Error("collectBatch requires valid observation windows");
  }
  const checkout = context.checkout ?? process.env.CAO_VALUE_CHECKOUT
    ?? path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");
  const supported = new Set(definition.evidence.repositories.map((repository) => repository.toLowerCase()));
  const usable = existsSync(checkout)
    && tryGit(checkout, ["cat-file", "-e", `${definition.adoption.commit}^{commit}`]) !== null;
  const ref = usable ? REFS.find((name) => tryGit(checkout, ["rev-parse", "--verify", "--quiet", name])) : undefined;
  const tipAt = ref ? Date.parse(tryGit(checkout, ["log", "-1", "--format=%cI", ref])) : NaN;
  const snapshots = new Map();
  return requests.map((request) => {
    const repository = request.repository ?? definition.evidence.repositories[0];
    if (!REPOSITORY.test(repository) || !supported.has(repository.toLowerCase())) {
      throw new Error(`Unsupported evidence repository: ${repository}`);
    }
    const unavailable = (missingReason) => ({
      evidence: {
        maturityStatus: "matured", dubious: false, key: definition.evidence.key, repositories: [repository],
        opportunity: definition.evidence.opportunity, filters: definition.evidence.filters,
        collection: definition.evidence.collection, measurementKind: definition.evidence.measurementKind,
        window: definition.evidence.window, valid: false, coverageStatus: "missing", missingReason,
      },
      provenance: [{ repository, kind: "git-main-cutoff", ref: `main@${request.windowEnd}` }],
    });
    if (!ref) return unavailable("immutable-checkout-unavailable");
    if (!(tipAt >= Date.parse(request.windowEnd))) return unavailable("checkout-not-current-at-cutoff");
    const commit = tryGit(checkout, ["rev-list", "-1", "--first-parent", `--before=${request.windowEnd}`, ref]);
    if (!commit) return unavailable("cutoff-commit-unresolved");
    if (!snapshots.has(commit)) {
      const paths = git(checkout, ["ls-tree", "-r", "--name-only", commit, "--", "server"]).split("\n").filter(Boolean);
      const candidates = paths.filter(eligiblePath);
      snapshots.set(commit, buildEvidence({ repository, commit, paths, contents: readBlobs(checkout, commit, candidates) }));
    }
    return {
      evidence: snapshots.get(commit),
      provenance: [{ repository, kind: "git-tree", ref: commit }],
      commit,
    };
  });
}
