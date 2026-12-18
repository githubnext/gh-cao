import { existsSync, readdirSync, readFileSync } from "node:fs";
import path from "node:path";

export const ALLOWLIST_PATH = "self-care/gh-aw-main-locks.json";
export const WORKFLOW_DIRECTORY = ".github/workflows";
export const SELF_CARE_WORKFLOW_ID_PATTERN = /^self-care(?:-[a-z0-9-]+)?$/;
export const COMMIT_SHA_PATTERN = /^[0-9a-f]{40}$/;
export const RELEASE_TAG_PATTERN = /^v\d+\.\d+\.\d+$/;
// Repository-level workflows gh-aw writes only in directory mode.
export const REPOSITORY_WORKFLOW_PATTERN = /^(?:agentics-maintenance|wq-[A-Za-z0-9_-]+)\.yml$/;

function isPlainObject(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function readAllowlistFile(root) {
  const fullPath = path.join(root, ALLOWLIST_PATH);
  if (!existsSync(fullPath)) return null;

  let parsed;
  try {
    parsed = JSON.parse(readFileSync(fullPath, "utf8"));
  } catch (error) {
    throw new Error(`Unable to parse ${ALLOWLIST_PATH}: ${error.message}`);
  }

  if (!isPlainObject(parsed)) {
    throw new Error(`${ALLOWLIST_PATH} must be a JSON object`);
  }

  const extraKeys = Object.keys(parsed).filter((key) => key !== "workflows" && key !== "repository_workflows");
  if (extraKeys.length > 0 || !isPlainObject(parsed.workflows)) {
    throw new Error(`${ALLOWLIST_PATH} must contain only a "workflows" object and an optional "repository_workflows" release`);
  }
  return parsed;
}

/**
 * Returns the gh-aw release tag recorded as "repository_workflows": the release that
 * pins the repository-level workflows (agentics-maintenance.yml, wq-<pool>.yml) that
 * compile:self-care:gh-aw-main regenerates. Returns null when it is not recorded.
 */
export function readSelfCareGhAwMainRepositoryRelease(root) {
  const release = readAllowlistFile(root)?.repository_workflows;
  if (release === undefined) return null;
  if (typeof release !== "string" || !RELEASE_TAG_PATTERN.test(release)) {
    throw new Error(`${ALLOWLIST_PATH}: "repository_workflows" must be a gh-aw release tag such as v1.2.3`);
  }
  return release;
}

/**
 * Reads and strictly validates the reviewed private SelfCare gh-aw-main lock allowlist.
 * Returns an empty object when the allowlist file does not exist (for example in
 * isolated fixtures or installed consumer control repositories).
 */
export function readSelfCareGhAwMainAllowlist(root) {
  const parsed = readAllowlistFile(root);
  if (!parsed) return {};

  const allowlist = Object.create(null);
  for (const [workflowId, sha] of Object.entries(parsed.workflows)) {
    if (!SELF_CARE_WORKFLOW_ID_PATTERN.test(workflowId)) {
      throw new Error(
        `${ALLOWLIST_PATH}: "${workflowId}" is not a valid private self-care* workflow ID`,
      );
    }
    if (typeof sha !== "string" || !COMMIT_SHA_PATTERN.test(sha)) {
      throw new Error(
        `${ALLOWLIST_PATH}: "${workflowId}" must map to a 40-character lowercase hex gh-aw commit SHA`,
      );
    }
    const sourcePath = path.join(root, WORKFLOW_DIRECTORY, `${workflowId}.md`);
    if (!existsSync(sourcePath)) {
      throw new Error(
        `${ALLOWLIST_PATH}: "${workflowId}" does not match an existing workflow source (${WORKFLOW_DIRECTORY}/${workflowId}.md)`,
      );
    }
    allowlist[workflowId] = sha;
  }

  return allowlist;
}

function hasWorkflowFrontmatter(filePath) {
  const firstLine = readFileSync(filePath, "utf8").split(/\r?\n/, 1)[0] ?? "";
  return firstLine.trim() === "---";
}

/**
 * Returns `null` when the allowlist is empty (signaling unchanged directory-mode
 * compilation), or the sorted release-pinned `.github/workflows/<id>.md` paths
 * matching gh-aw's directory-mode discovery rules (excluding README.md and
 * Markdown without YAML frontmatter).
 */
export function releasePinnedWorkflowSources(root, allowlist = readSelfCareGhAwMainAllowlist(root)) {
  const allowlistedIds = new Set(Object.keys(allowlist));
  if (allowlistedIds.size === 0) return null;

  const workflowsDir = path.join(root, WORKFLOW_DIRECTORY);
  const sources = readdirSync(workflowsDir)
    .filter((name) => name.endsWith(".md") && name.toLowerCase() !== "readme.md")
    .sort()
    .filter((name) => !allowlistedIds.has(name.slice(0, -".md".length)))
    .filter((name) => hasWorkflowFrontmatter(path.join(workflowsDir, name)))
    .map((name) => `${WORKFLOW_DIRECTORY}/${name}`);

  if (sources.length === 0) {
    throw new Error("No release-pinned workflow sources remain to compile");
  }

  return sources;
}
