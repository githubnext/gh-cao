import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { parseDocument } from "yaml";
import { parsePolicy } from "../../.github/workflows/shared/policy.mjs";

function validateIdentity(repository, revision) {
  if (!/^[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+$/.test(repository) ||
      repository.length > 256 || !/^[a-f0-9]{40}$/.test(revision)) {
    throw new Error("An explicit GitHub repository and immutable commit SHA are required.");
  }
}

export function reviewedBareInventory(raw, repository, revision) {
  validateIdentity(repository, revision);
  repository = repository.toLowerCase();
  const document = parsePolicy(raw);
  const control = document["control-plane"];
  for (const name of ["campaigns", "workflows", "operations"]) {
    const entries = control?.[name];
    if (entries === undefined && name !== "campaigns") continue;
    if (!entries || Array.isArray(entries) || typeof entries !== "object" || Object.keys(entries).length) {
      throw new Error("Bare monitoring requires explicit empty campaigns and no declared workflows or operations.");
    }
  }
  const sources = Object.fromEntries(["campaigns", "repositories", "workflows"].map((source) => [
    source, { source, rows: [] },
  ]));
  sources["configuration-policy"] = {
    source: "configuration-policy",
    rows: [{
      path: ".github/workflows/cao.json", raw, document,
      diagnostics: [{ severity: "valid", title: "Production CAO policy validation passed" }],
    }],
  };
  return `${JSON.stringify({
    version: 1, sourceRepository: repository, sourceSHA: revision, policySHA: revision,
    controlRepository: repository, policyResolution: "available", sources,
  })}\n`;
}

// Files must be acquired from the same immutable revision as the policy.
export function reviewedCampaignInventory(raw, repository, revision, files) {
  validateIdentity(repository, revision);
  repository = repository.toLowerCase();
  const document = parsePolicy(raw);
  const control = document["control-plane"];
  const policies = Object.fromEntries(Object.entries(control?.campaigns ?? {})
    .filter(([slug]) => !["activity", "dashboard"].includes(slug)));
  if (!Object.keys(policies).length) return reviewedBareInventory(raw, repository, revision);
  const [organization, name] = repository.split("/");
  const workflows = [];
  const campaigns = new Map();
  const ownership = new Map();
  for (const [path, content] of Object.entries(files).sort(([a], [b]) => a.localeCompare(b))) {
    if (!/^\.github\/aw\/(?:campaigns|packages)\/[^/]+\.json$/.test(path)) continue;
    const record = JSON.parse(content);
    if (!record || typeof record !== "object" || Array.isArray(record)) throw new Error(`Invalid package record: ${path}`);
    const coordinate = String(record.package || record.campaign || record.source || "").split("@")[0];
    if (!/^[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+(?:\/[A-Za-z0-9._/-]+)*$/.test(coordinate)) continue;
    const revision = /^[a-f0-9]{40}$/i.test(record.resolvedCommit || "") ? record.resolvedCommit.toLowerCase() : "";
    for (const file of Array.isArray(record.files) ? record.files : []) {
      const destination = typeof file === "string" ? file : file?.destination;
      if (!/^\.github\/workflows\/[^/]+\.md$/.test(destination || "")) continue;
      const source = { coordinate, revision };
      if (ownership.has(destination) && JSON.stringify(ownership.get(destination)) !== JSON.stringify(source)) {
        throw new Error(`Conflicting package ownership: ${destination}`);
      }
      ownership.set(destination, source);
    }
  }
  for (const [path, content] of Object.entries(files).sort(([a], [b]) => a.localeCompare(b))) {
    if (!/^\.github\/workflows\/[^/]+\.md$/.test(path)) continue;
    const frontmatter = content.match(/^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/);
    if (!frontmatter) continue;
    const parsed = parseDocument(frontmatter[1], { uniqueKeys: true });
    if (parsed.errors.length) throw new Error(`Invalid workflow frontmatter: ${path}`);
    const workflow = parsed.toJS({ maxAliasCount: 100 });
    if (!workflow || typeof workflow !== "object" || !Array.isArray(workflow.imports)) continue;
    const imports = workflow.imports.filter((entry) => entry?.uses === "shared/control.md" && entry.with?.campaign);
    if (!imports.length) continue;
    if (imports.length !== 1) throw new Error(`Ambiguous campaign declaration: ${path}`);
    const declaration = imports[0].with;
    const slug = declaration.campaign;
    if (typeof slug !== "string") throw new Error(`Invalid campaign declaration: ${path}`);
    if (!Object.hasOwn(policies, slug)) continue;
    if (!["orchestrator", "worker"].includes(declaration.role)) {
      throw new Error(`Unreviewed campaign declaration: ${path}`);
    }
    const policy = policies[slug];
    if (declaration.role === "worker") {
      const workers = policy.workers ?? {};
      if (typeof declaration.worker !== "string" || !Object.hasOwn(workers, declaration.worker) ||
          path !== `.github/workflows/${workers[declaration.worker].workflow}.md`) {
        continue;
      }
    }
    const source = ownership.get(path);
    const row = {
      organization, repository: name, workflow: path,
      "workflow-name": typeof workflow.name === "string" && workflow.name ? workflow.name : path.split("/").at(-1),
      "workflow-role": declaration.role,
      "workflow-source-kind": source ? "source-managed" : "local",
      campaign: slug,
      "inventory-ready": false,
      "admission-status": "unavailable",
      "admission-reason": "readiness-not-evaluated",
      "rollout-mode": policy.mode || control.defaults?.mode || "review",
      "gh-aw-version": "unknown",
    };
    if (declaration.role === "worker") row.worker = declaration.worker;
    if (source) {
      row["workflow-source"] = source.coordinate;
      row["workflow-source-version"] = source.revision.slice(0, 12) || "unknown";
      row["workflow-source-current-version"] = "unknown";
      row["workflow-source-update-state"] = "unknown";
    }
    workflows.push(row);
    if (declaration.role === "orchestrator") {
      if (campaigns.has(slug)) throw new Error(`Multiple campaign orchestrators: ${slug}`);
      campaigns.set(slug, { row, workflow, source });
    }
  }
  const rows = Object.keys(policies).sort().map((slug) => {
    const entry = campaigns.get(slug);
    if (!entry) throw new Error(`Missing source-bound campaign orchestrator: ${slug}`);
    const policy = policies[slug];
    return {
      campaign: slug,
      "campaign-name": entry.row["workflow-name"],
      "campaign-description": typeof entry.workflow.description === "string" ? entry.workflow.description : "",
      "campaign-icon": policy.icon || "goal",
      "campaign-mode": policy.mode || control.defaults?.mode || "review",
      "campaign-enabled": policy.enabled !== false,
      "campaign-worker-count": Object.keys(policy.workers ?? {}).length,
      "campaign-source": entry.source?.coordinate || "",
      "campaign-version": entry.source?.revision.slice(0, 12) || "unknown",
      "campaign-current-version": "unknown",
      "campaign-update-state": "unknown",
    };
  });
  const sources = {
    campaigns: { source: "campaigns", rows },
    repositories: { source: "repositories", rows: [] },
    workflows: { source: "workflows", rows: workflows },
    "configuration-policy": { source: "configuration-policy", rows: [{
      path: ".github/workflows/cao.json", raw, document,
      diagnostics: [{ severity: "valid", title: "Production CAO policy validation passed" }],
    }] },
  };
  return `${JSON.stringify({
    version: 1, sourceRepository: repository, sourceSHA: revision, policySHA: revision,
    controlRepository: repository, policyResolution: "available", sources,
  })}\n`;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [repository, revision, output] = process.argv.slice(2);
  if (!output || process.argv.length !== 5) {
    throw new Error("Usage: node server/kubernetes/review-inventory.mjs OWNER/REPO COMMIT_SHA OUTPUT_JSON");
  }
  validateIdentity(repository, revision);
  let fetchedBytes = 0;
  let requests = 0;
  const api = (path) => {
    if (++requests > 1002) throw new Error("Inventory source request bound exceeded.");
    const result = execFileSync("gh", [
      "api", "--hostname", "github.com", "-H", "Accept: application/vnd.github.raw+json", path,
    ], { encoding: "utf8", maxBuffer: 16 << 20 });
    fetchedBytes += Buffer.byteLength(result);
    if (fetchedBytes > 16 << 20) throw new Error("Inventory source byte bound exceeded.");
    return result;
  };
  const raw = api(`repos/${repository}/contents/.github/workflows/cao.json?ref=${revision}`);
  const policy = parsePolicy(raw);
  let content;
  if (!Object.keys(policy["control-plane"]?.campaigns ?? {}).length) {
    content = reviewedBareInventory(raw, repository, revision);
  } else {
    const tree = JSON.parse(api(`repos/${repository}/git/trees/${revision}?recursive=1`));
    if (tree.truncated !== false || !Array.isArray(tree.tree)) throw new Error("Incomplete source tree.");
    const paths = tree.tree.filter((entry) => entry.type === "blob" &&
      (/^\.github\/workflows\/[^/]+\.md$/.test(entry.path) ||
       /^\.github\/aw\/(?:campaigns|packages)\/[^/]+\.json$/.test(entry.path)))
      .map((entry) => entry.path).sort();
    if (paths.length > 1000 || new Set(paths).size !== paths.length) throw new Error("Invalid or oversized inventory source tree.");
    const files = {};
    for (const path of paths) {
      files[path] = api(`repos/${repository}/contents/${path.split("/").map(encodeURIComponent).join("/")}?ref=${revision}`);
    }
    content = reviewedCampaignInventory(raw, repository, revision, files);
    if (Buffer.byteLength(content) > 16 << 20) throw new Error("Inventory exceeds the native transport bound.");
  }
  writeFileSync(output, content, { flag: "wx", mode: 0o600 });
  console.log(JSON.stringify({ sourceRepository: repository.toLowerCase(), sourceSHA: revision,
    inventoryDigest: createHash("sha256").update(content).digest("hex") }));
}
