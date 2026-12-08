// Synthetic enterprise demo data comes from CAO's single simulator, the Go
// enterprise simulator (server/internal/simulator/enterprise) loaded as
// WebAssembly. This module only adapts its raw observations through the
// production session, manifest, inventory and identity normalizers.
import { createDebug } from "../../debug.js";
import {
  simulatorActivity, simulatorConstants, simulatorInventory, simulatorMemory, simulatorRepositories, simulatorRepository,
} from "./simulator.js";
import { buildInventoryDashboardSources } from "../../../../report/inventory-sources.mjs";
import { parsePackageManifest } from "../../../../report/package-manifest.mjs";
import { parseUnifiedSessionDocument } from "../adapters/unified-session.js";
import { operationalValueEvidenceId } from "../model/operational-value-evidence.js";
import { VALUE_COLLECTION_REASONS, workflowValueCollectionId } from "../model/workflow-value-collection.js";

const debugSample = createDebug("sample");
const constants = simulatorConstants();
const sessionPath = "usage/aw_session.jsonl";

export const enterpriseRepositoryVocabulary = Object.freeze(constants.vocabulary);
export const enterpriseBlockedDomains = Object.freeze(constants.blockedDomains);
export const enterpriseWorkflowNames = Object.freeze(constants.workflowNames);
export const enterpriseDemo = Object.freeze(constants.demo);

const syntheticMetadata = {
  "source-kind": "synthetic", "collection-operation": "synthetic-enterprise-demo",
  "collection-reason": "Generated sample enterprise; not observed GitHub activity.",
};

export function enterpriseRepository(index) {
  if (!Number.isSafeInteger(index)) throw new RangeError("Synthetic repository index must be an unsigned 32-bit integer.");
  return simulatorRepository(index);
}

function inventoryFor(index, generatedAt) {
  const { marketplace: { packageManifests, ...marketplace }, ...input } = simulatorInventory(index, generatedAt);
  return buildInventoryDashboardSources({
    ...input,
    marketplace: { ...marketplace, packages: packageManifests.map(({ text, options }) => parsePackageManifest(text, options)) },
  });
}

export function enterpriseRepositorySources(start, count, now) {
  const sources = buildInventoryDashboardSources({
    inventory: {}, generatedAt: new Date(now).toISOString(),
    discoveredRepositories: simulatorRepositories(start, count).map((full_name, offset) => ({
      full_name, visibility: (start + offset) % 2 ? "private" : "internal",
    })),
  });
  return { repositories: { ...sources.repositories, metadata: { ...sources.repositories.metadata, ...syntheticMetadata } } };
}

export function enterpriseMemory(now) {
  return simulatorMemory(now);
}

function normalizeRecord(record) {
  switch (record.kind) {
    case "run": {
      const { session, run } = record;
      const parsed = parseUnifiedSessionDocument(session, sessionPath, { runId: String(run.run_id), attempt: 1 });
      run.cao_unified_session = { version: 1, path: sessionPath, ...parsed };
      delete record.session;
      break;
    }
    case "operational_value_evidence": {
      const packet = record.operational_value_evidence;
      record.operational_value_evidence = {
        schemaVersion: packet.schemaVersion,
        id: operationalValueEvidenceId(packet.repository, packet.workflow, "accepted-repairs", "v1"),
        ...packet,
      };
      break;
    }
    case "workflow_value_collection": {
      const collection = record.workflow_value_collection;
      record.workflow_value_collection = {
        schemaVersion: collection.schemaVersion, id: workflowValueCollectionId(collection.repository, collection.workflow),
        ...collection, reason: VALUE_COLLECTION_REASONS[collection.reasonCode],
      };
      break;
    }
  }
  return record;
}

export function* enterpriseActivityBatches(now, options = {}) {
  for (const batch of simulatorActivity(now, options)) {
    if (batch.plan) {
      debugSample({ event: "activity-plan", ...batch.plan });
      continue;
    }
    batch.records.forEach(normalizeRecord);
    yield batch;
  }
}

export function enterpriseSample(now, {
  start = 0, repositories = enterpriseDemo.activeRepositories, count = repositories - start,
  includeHistory = true, runs = enterpriseDemo.runs,
} = {}) {
  const generatedAt = new Date(now).toISOString();
  const sources = {};
  const records = [];
  let runCount = 0;
  let repositoryCount = 0;
  for (let coordinate = start; coordinate < start + count; coordinate++) {
    const inventory = inventoryFor(coordinate, generatedAt);
    repositoryCount++;
    for (const [name, source] of Object.entries(inventory)) {
      sources[name] ??= { ...source, rows: [], metadata: { ...source.metadata, ...syntheticMetadata } };
      // Catalog and campaign identity is enterprise-wide, not per repository.
      if (["campaigns", "marketplace-packages", "marketplace-registries", "configuration-policy"].includes(name) && repositoryCount > 1) continue;
      sources[name].rows.push(...source.rows);
    }
  }
  if (includeHistory) {
    for (const batch of enterpriseActivityBatches(now, { start, count, runs, repositories })) {
      records.push(...batch.records);
      runCount += batch.runs;
    }
  }
  debugSample({ event: "sample-generated", repositories: repositoryCount, runs: runCount, records: records.length, includeHistory });
  return { generatedAt, sources, records, repositories: repositoryCount, runs: runCount, memory: enterpriseMemory(now) };
}
