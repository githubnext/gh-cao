import { existsSync, readdirSync, readFileSync } from "node:fs";
import path from "node:path";

export const ALLOWLIST_PATH = "self-care/gh-aw-main-locks.json";
export const WORKFLOW_DIRECTORY = ".github/workflows";
export const SELF_CARE_WORKFLOW_ID_PATTERN = /^self-care(?:-[a-z0-9-]+)?$/;
export const COMMIT_SHA_PATTERN = /^[0-9a-f]{40}$/;

function isPlainObject(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

/**
 * Reads and strictly validates the reviewed private SelfCare gh-aw-main lock allowlist.
 * Returns an empty object when the allowlist file does not exist (for example in
 * isolated fixtures or installed consumer control repositories).
 */
export function readSelfCareGhAwMainAllowlist(root) {
  const fullPath = path.join(root, ALLOWLIST_PATH);
  if (!existsSync(fullPath)) return {};

  let parsed;
  try {
    parsed = JSON.parse(readFileSync(fullPath, "utf8"));
  } catch (error) {
    throw new Error(`Unable to parse ${ALLOWLIST_PATH}: ${error.message}`);
  }

  if (!isPlainObject(parsed)) {
    throw new Error(`${ALLOWLIST_PATH} must be a JSON object`);
  }

  const extraKeys = Object.keys(parsed).filter((key) => key !== "workflows");
  if (extraKeys.length > 0 || !isPlainObject(parsed.workflows)) {
    throw new Error(`${ALLOWLIST_PATH} must contain only a "workflows" object`);
  }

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

/**
 * Returns sorted `.github/workflows/<id>.md` paths that remain compiled by the
 * release-pinned gh-aw compiler in cao.json.
 */
export function releasePinnedWorkflowSources(root, allowlist = readSelfCareGhAwMainAllowlist(root)) {
  const allowlistedIds = new Set(Object.keys(allowlist));
  const sources = readdirSync(path.join(root, WORKFLOW_DIRECTORY))
    .filter((name) => name.endsWith(".md"))
    .sort()
    .filter((name) => !allowlistedIds.has(name.slice(0, -".md".length)))
    .map((name) => `${WORKFLOW_DIRECTORY}/${name}`);

  return {
    hasAllowlistEntries: allowlistedIds.size > 0,
    sources,
  };
}
