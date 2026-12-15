#!/usr/bin/env node

import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";

const REPOSITORY = /^[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+$/;
const BRANCH = "main";
const DEPLOY_JOB = "deploy";
// Documentation Pages lineage: documentation-pages.yml was replaced by docs.yml in #591.
const WORKFLOW_FILES = ["documentation-pages.yml", "docs.yml"];
const MINIMUM_PUBLICATIONS = 5;
const MAXIMUM_JOB_LOOKUPS_PER_WINDOW = 600;
const RUN_LIST_LIMIT = 1_000;

export const definition = {
  schemaVersion: 3,
  slug: "self-care-docs-build-time-investigator",
  repository: "githubnext/gh-cao",
  workflowName: "SelfCare / Docs Build Time",
  sourcePath: ".github/workflows/self-care-docs-build-time-investigator.md",
  adoption: {
    commit: "c292d6c7ef41b31e2281f68f60994db849f45497",
    adoptedAt: "2026-09-02T21:52:28Z",
    baselineCommit: "c27c36f6be7bfb163d374b9933b005cbbe6ee9c1",
    baselineAt: "2026-09-02T21:39:24Z",
  },
  evaluation: {
    mode: "baseline-comparable",
  },
  intent: {
    goal: "Reduce Documentation Pages generation time using bounded Actions evidence.",
  },
  evidence: {
    key: "documentation-pages-publication-time",
    measurementKind: "interval",
    repositories: ["githubnext/gh-cao"],
    opportunity: "A completed Documentation Pages run on main (documentation-pages.yml before #591, docs.yml after) whose latest attempt concluded success with a successful deploy job, i.e. one Pages publication.",
    filters: [
      "Select runs of documentation-pages.yml and docs.yml on main created within [windowStart, windowEnd).",
      "A publication is a successful run whose latest-attempt deploy job concluded success; compose-only, skipped and cancelled runs are excluded.",
      "Publication time is the deploy job completed_at minus the run's latest-attempt run_started_at, in seconds; queue time before start is excluded.",
      "Run failure rate is failed runs divided by successful plus failed completed runs on main in the window.",
      "Fewer than five publications, more than 600 successful runs to inspect, or a truncated run listing records the window unavailable rather than zero.",
    ],
    collection: "List completed Documentation Pages runs per workflow file and window with gh api, then read each successful run's latest-attempt jobs once and derive every window locally.",
    window: {
      durationDays: 7,
      cadenceDays: 7,
      maturationDays: 1,
    },
    zeroRule: "Publication time is never zero; a window with complete evidence and no failed runs records a zero failure rate.",
    missingRule: "Inaccessible Actions evidence fails the collection; truncated listings, oversized populations, or fewer than five publications record the window unavailable.",
  },
  acquisition: {
    requirements: [
      {
        source: "github",
        pool: "core",
        primitive: "github.actions-workflow-run-jobs.v1",
        scope: "githubnext/gh-cao",
        cache: "invocation",
      },
    ],
  },
  model: {
    architecture: "Problem-first repository build-performance measurement from GitHub Actions run and job timestamps, independent of gh-aw issues, recommendations, repo-memory, and runs.",
    recommendation: "Use the median Documentation Pages publication time as the primary outcome, with p90 publication time and the completed-run failure rate as diagnostics so speedups that sacrifice reliability stay visible. Count improvement regardless of actor and describe adoption-timed movement as association.",
    presentation: {
      label: "Documentation Pages publication time",
      betterLabel: "Faster Pages publications without more failed runs",
    },
  },
  summary: {
    nativeLabel: "Median Documentation Pages publication time",
  },
  metricDisposition: {
    retained: [
      "Median publication seconds is the primary repository outcome.",
      "p90 publication seconds is a tail-latency diagnostic.",
      "Completed-run failure rate is the reliability guard retained from the adoption-time grader.",
    ],
    rejected: [
      "The adoption-time grader's clamped 0..1 attainment score is a normalized, assignment-anchored score rather than a native repository measure; its five-run minimum and failure-rate guard are retained.",
      "Whole-run duration of every successful run mixes compose-only no-op runs with publications.",
      "Issues created, recommendation categories, repo-memory evaluations, and investigator runs are gh-aw mechanism signals.",
    ],
  },
  metrics: [
    {
      id: "median-publication-seconds",
      name: "Median publication time",
      role: "primary",
      formula: "Median of deploy completed_at minus run_started_at across Documentation Pages publications in the window",
      direction: "decrease",
      unit: "seconds",
      presentation: {
        name: "Median publication time",
        legendLabel: "Median publish (s)",
        transform: "identity",
      },
    },
    {
      id: "p90-publication-seconds",
      name: "p90 publication time",
      role: "diagnostic",
      formula: "Nearest-rank 90th percentile of publication seconds in the window",
      direction: "decrease",
      unit: "seconds",
      presentation: {
        name: "p90 publication time",
        legendLabel: "p90 publish (s)",
        transform: "identity",
      },
    },
    {
      id: "run-failure-rate",
      name: "Completed-run failure rate",
      role: "diagnostic",
      formula: "100 × failed / (successful + failed) completed Documentation Pages runs on main in the window",
      direction: "decrease",
      unit: "percent",
      presentation: {
        name: "Run failure rate",
        legendLabel: "Failure rate (%)",
        transform: "identity",
      },
    },
  ],
  validationExamples: {
    targetAttained: {
      valid: true,
      publicationSeconds: [90, 95, 100, 110, 120],
      successfulRunCount: 20,
      failedRunCount: 0,
    },
    targetMissed: {
      valid: true,
      publicationSeconds: [240, 260, 268, 300, 520],
      successfulRunCount: 20,
      failedRunCount: 2,
    },
    missing: { valid: false },
    malformed: {
      valid: true,
      publicationSeconds: ["slow", 260, 268, 300, 520],
      successfulRunCount: 20,
      failedRunCount: 2,
    },
  },
};

function nonNegativeInteger(value) {
  return Number.isInteger(value) && value >= 0;
}

function sortedSeconds(evidence) {
  const seconds = evidence?.publicationSeconds;
  if (!Array.isArray(seconds) || seconds.length < MINIMUM_PUBLICATIONS
      || !seconds.every((value) => typeof value === "number" && Number.isFinite(value) && value >= 0)) {
    return null;
  }
  return seconds.toSorted((left, right) => left - right);
}

function median(values) {
  const middle = Math.floor(values.length / 2);
  return values.length % 2 ? values[middle] : (values[middle - 1] + values[middle]) / 2;
}

function nearestRank(values, percentile) {
  return values[Math.max(0, Math.ceil(percentile * values.length) - 1)];
}

export function scoreMetric(id, evidence) {
  if (evidence?.valid !== true
      || !nonNegativeInteger(evidence.successfulRunCount)
      || !nonNegativeInteger(evidence.failedRunCount)) {
    return null;
  }
  const seconds = sortedSeconds(evidence);
  if (seconds === null) return null;
  if (id === "median-publication-seconds") return median(seconds);
  if (id === "p90-publication-seconds") return nearestRank(seconds, 0.9);
  if (id === "run-failure-rate") {
    const completed = evidence.successfulRunCount + evidence.failedRunCount;
    return completed === 0 ? null : Math.round((10_000 * evidence.failedRunCount) / completed) / 100;
  }
  return null;
}

function parseTime(value) {
  const timestamp = Date.parse(value);
  return Number.isFinite(timestamp) ? timestamp : null;
}

function inWindow(run, request) {
  const createdAt = parseTime(run.createdAt);
  return createdAt !== null
    && createdAt >= parseTime(request.windowStart)
    && createdAt < parseTime(request.windowEnd);
}

function unavailable(base, missingReason) {
  return { ...base, valid: false, coverageStatus: "missing", missingReason };
}

/**
 * Derive one window's evidence from acquired run listings and latest-attempt deploy jobs.
 * `listing` is `{ runs, complete }`; `deployJobs` maps run id to the deploy job's
 * `{ conclusion, completedAt }` or null when the run has no deploy job.
 */
export function buildEvidence({ listing, deployJobs, repository, request }) {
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
  };
  if (!listing || !Array.isArray(listing.runs)) return unavailable(base, "actions-run-evidence-malformed");
  if (listing.complete !== true) return unavailable(base, "actions-run-listing-truncated");
  const runs = listing.runs.filter((run) => run.headBranch === BRANCH && inWindow(run, request));
  const successful = runs.filter((run) => run.conclusion === "success");
  const failedRunCount = runs.filter((run) => run.conclusion === "failure").length;
  if (successful.length > MAXIMUM_JOB_LOOKUPS_PER_WINDOW) {
    return unavailable(base, "publication-population-exceeds-bound");
  }
  const publications = [];
  for (const run of successful) {
    if (!deployJobs.has(run.id)) return unavailable(base, "deploy-job-evidence-unavailable");
    const job = deployJobs.get(run.id);
    if (job?.conclusion !== "success") continue;
    const startedAt = parseTime(run.runStartedAt);
    const completedAt = parseTime(job.completedAt);
    if (startedAt === null || completedAt === null || completedAt < startedAt) {
      return unavailable(base, "deploy-job-evidence-malformed");
    }
    publications.push({
      runId: run.id,
      seconds: (completedAt - startedAt) / 1000,
    });
  }
  publications.sort((left, right) => left.runId - right.runId);
  const evidence = {
    ...base,
    publicationRunIds: publications.map(({ runId }) => runId),
    publicationSeconds: publications.map(({ seconds }) => seconds),
    successfulRunCount: successful.length,
    failedRunCount,
    eligibleCount: publications.length,
    populationDigest: createHash("sha256")
      .update(publications.map(({ runId }) => runId).join(","))
      .digest("hex"),
  };
  if (publications.length < MINIMUM_PUBLICATIONS) {
    return { ...evidence, valid: false, coverageStatus: "partial", missingReason: "fewer-than-five-publications" };
  }
  return { ...evidence, valid: true, coverageStatus: "complete" };
}

function api(endpoint, fields = []) {
  const output = execFileSync("gh", [
    "api", "--method", "GET", "--paginate", "--slurp", endpoint,
    ...fields.flatMap(([name, value]) => ["-f", `${name}=${value}`]),
  ], {
    encoding: "utf8",
    env: process.env,
    maxBuffer: 128 * 1024 * 1024,
    stdio: ["ignore", "pipe", "pipe"],
  });
  const pages = JSON.parse(output);
  if (!Array.isArray(pages)) throw new Error(`GitHub API returned malformed evidence for ${endpoint}`);
  return pages;
}

function listRuns(repository, request) {
  const runs = [];
  let complete = true;
  for (const workflowFile of WORKFLOW_FILES) {
    const pages = api(`repos/${repository}/actions/workflows/${workflowFile}/runs`, [
      ["branch", BRANCH],
      ["status", "completed"],
      ["created", `${request.windowStart}..${request.windowEnd}`],
      ["per_page", "100"],
    ]);
    if (pages.some((page) => !Array.isArray(page?.workflow_runs))) {
      throw new Error(`GitHub API returned malformed ${workflowFile} runs for ${repository}`);
    }
    const listed = pages.flatMap((page) => page.workflow_runs);
    const total = pages[0]?.total_count ?? 0;
    if (total > RUN_LIST_LIMIT || listed.length < total) complete = false;
    for (const run of listed) {
      runs.push({
        id: run.id,
        workflowFile,
        event: run.event,
        headBranch: run.head_branch,
        conclusion: run.conclusion,
        createdAt: run.created_at,
        runStartedAt: run.run_started_at,
      });
    }
  }
  return { runs: [...new Map(runs.map((run) => [run.id, run])).values()], complete };
}

function deployJob(repository, runId) {
  const jobs = api(`repos/${repository}/actions/runs/${runId}/jobs`, [
    ["filter", "latest"],
    ["per_page", "100"],
  ]).flatMap((page) => {
    if (!Array.isArray(page?.jobs)) throw new Error(`GitHub API returned malformed jobs for run ${runId}`);
    return page.jobs;
  });
  const job = jobs.find(({ name }) => name === DEPLOY_JOB);
  return job ? { conclusion: job.conclusion, completedAt: job.completed_at } : null;
}

function validRequest(request) {
  return request
    && typeof request.windowStart === "string"
    && typeof request.windowEnd === "string"
    && typeof request.observedAt === "string"
    && parseTime(request.windowStart) !== null
    && parseTime(request.windowEnd) !== null
    && parseTime(request.observedAt) !== null
    && parseTime(request.windowStart) < parseTime(request.windowEnd);
}

export async function collectBatch(requests) {
  if (!Array.isArray(requests) || requests.length === 0 || requests.some((request) => !validRequest(request))) {
    throw new Error("collectBatch requires valid observation windows");
  }
  const supported = new Set(definition.evidence.repositories.map((repository) => repository.toLowerCase()));
  const deployJobs = new Map();
  return requests.map((request) => {
    const repository = request.repository ?? definition.evidence.repositories[0];
    if (!REPOSITORY.test(repository) || !supported.has(repository.toLowerCase())) {
      throw new Error(`Unsupported evidence repository: ${repository}`);
    }
    const listing = listRuns(repository, request);
    const successful = listing.runs.filter((run) => run.headBranch === BRANCH
      && run.conclusion === "success" && inWindow(run, request));
    if (listing.complete && successful.length <= MAXIMUM_JOB_LOOKUPS_PER_WINDOW) {
      for (const run of successful) {
        if (!deployJobs.has(run.id)) deployJobs.set(run.id, deployJob(repository, run.id));
      }
    }
    return {
      evidence: buildEvidence({ listing, deployJobs, repository, request }),
      provenance: WORKFLOW_FILES.map((workflowFile) => ({
        repository,
        kind: "actions-workflow-runs",
        ref: `${workflowFile}@${request.windowStart}..${request.windowEnd}`,
      })),
    };
  });
}
