import 'fake-indexeddb/auto';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const debug = vi.hoisted(() => vi.fn());
vi.mock('../../src/debug.js', () => ({ createDebug: () => debug }));

const actualStorage = /** @type {typeof import('../../src/data/storage/indexeddb.js')} */ (
  await vi.importActual('../../src/data/storage/indexeddb.js')
);
const upsertCanonicalBatch = vi.fn(
  /** @type {(...parameters: unknown[]) => Promise<unknown>} */ (actualStorage.upsertCanonicalBatch)
);
const upsertCanonicalBatchWithConnection = vi.fn(
  /** @type {(...parameters: unknown[]) => Promise<unknown>} */ (actualStorage.upsertCanonicalBatchWithConnection)
);
const maintainCanonicalDatabase = vi.fn(
  /** @type {(...parameters: unknown[]) => Promise<unknown>} */ (actualStorage.maintainCanonicalDatabase)
);
const readCanonicalBatch = vi.fn(
  /** @type {(...parameters: unknown[]) => Promise<unknown>} */ (actualStorage.readCanonicalBatch)
);
vi.mock('../../src/data/storage/indexeddb.js', async () => ({
  ...actualStorage,
  maintainCanonicalDatabase: (/** @type {unknown[]} */ ...parameters) => maintainCanonicalDatabase(...parameters),
  readCanonicalBatch: (/** @type {unknown[]} */ ...parameters) => readCanonicalBatch(...parameters),
  upsertCanonicalBatch: (/** @type {unknown[]} */ ...parameters) => upsertCanonicalBatch(...parameters),
  upsertCanonicalBatchWithConnection: (/** @type {unknown[]} */ ...parameters) =>
    upsertCanonicalBatchWithConnection(...parameters)
}));

const { ingestDashboardSources, ingestNormalizedJsonl } = await import('../../src/data/ingest/coordinator.js');
const { DATABASE_NAME } = actualStorage;
const { CANONICAL_SCHEMA_VERSION } = await import('../../src/data/model/schema.js');

const metadata = { 'as-of': '2026-09-09T05:00:00Z', 'artifact-generation': 'generation-a' };

/** @param {number} count */
function sourcesWithRuns(count) {
  return {
    repositories: {
      rows: [{ organization: 'githubnext', repository: 'gh-cao', 'observed-at': metadata['as-of'] }],
      metadata
    },
    workflows: {
      rows: [{
        organization: 'githubnext',
        repository: 'gh-cao',
        workflow: '.github/workflows/dashboard.md',
        'workflow-active': 'true',
        'observed-at': metadata['as-of']
      }],
      metadata
    },
    runs: {
      rows: Array.from({ length: count }, (_, index) => ({
        organization: 'githubnext',
        repository: 'gh-cao',
        workflow: '.github/workflows/dashboard.md',
        run: String(1000 + index),
        'run-attempt': 1,
        'run-status': 'completed',
        'run-conclusion': 'success',
        'started-at': new Date(Date.parse('2026-09-09T04:00:00Z') + index * 1000).toISOString(),
        'ended-at': metadata['as-of']
      })),
      metadata
    }
  };
}

/** @returns {Error} */
function quotaExceededError() {
  const error = new Error('The quota has been exceeded.');
  error.name = 'QuotaExceededError';
  return error;
}

beforeEach(async () => {
  vi.spyOn(Date, 'now').mockReturnValue(Date.parse('2026-09-10T00:00:00Z'));
  debug.mockClear();
  readCanonicalBatch.mockClear();
  upsertCanonicalBatch.mockClear();
  upsertCanonicalBatchWithConnection.mockClear();
  upsertCanonicalBatchWithConnection.mockImplementation(
    /** @type {(...parameters: unknown[]) => Promise<unknown>} */ (
      actualStorage.upsertCanonicalBatchWithConnection
    )
  );
  maintainCanonicalDatabase.mockClear();
  maintainCanonicalDatabase.mockImplementation(
    /** @type {(...parameters: unknown[]) => Promise<unknown>} */ (actualStorage.maintainCanonicalDatabase)
  );
  upsertCanonicalBatch.mockImplementation(
    /** @type {(...parameters: unknown[]) => Promise<unknown>} */ (actualStorage.upsertCanonicalBatch)
  );
  await new Promise((resolve, reject) => {
    const request = indexedDB.deleteDatabase(DATABASE_NAME);
    request.onsuccess = () => resolve(undefined);
    request.onerror = () => reject(request.error);
  });
  afterEach(() => vi.restoreAllMocks());
});

describe('canonical ingestion termination', () => {
  it('does not start storage after ingestion is cancelled', async () => {
    const controller = new AbortController();
    controller.abort();

    await expect(ingestDashboardSources(indexedDB, sourcesWithRuns(5), {
      signal: controller.signal
    })).rejects.toMatchObject({ name: 'AbortError' });
    expect(upsertCanonicalBatch).not.toHaveBeenCalled();
  });

  it('reports storage progress so long writes never look stalled', async () => {
    /** @type {{ storedRecords: number, totalRecords: number }[]} */
    const progress = [];

    await ingestDashboardSources(indexedDB, sourcesWithRuns(5), {
      onWriteProgress: (written) => progress.push(written)
    });

    expect(progress.length).toBeGreaterThan(0);
    const last = progress.at(-1);
    expect(last?.storedRecords).toBe(last?.totalRecords);
    expect(last?.totalRecords).toBe(7);
    expect(progress.map((entry) => entry.storedRecords))
      .toEqual([...progress.map((entry) => entry.storedRecords)].sort((left, right) => left - right));
    expect(readCanonicalBatch).not.toHaveBeenCalled();
  });

  it('stops retrying an exhausted quota after a bounded number of attempts', async () => {
    upsertCanonicalBatch.mockRejectedValue(quotaExceededError());

    await expect(ingestDashboardSources(indexedDB, sourcesWithRuns(64)))
      .rejects.toMatchObject({ name: 'CanonicalIngestionError', code: 'QUOTA_EXCEEDED' });
    expect(upsertCanonicalBatch.mock.calls.length).toBeLessThanOrEqual(5);
  });

  it('refreshes reconciliation state after a quota failure with partial writes', async () => {
    let attempt = 0;
    upsertCanonicalBatch.mockImplementation(async (...parameters) => {
      const [factory, incoming, options] = /** @type {Parameters<typeof actualStorage.upsertCanonicalBatch>} */ (
        parameters
      );
      attempt += 1;
      if (attempt === 1) {
        const partial = structuredClone(incoming);
        partial.runs = partial.runs.slice(0, 1);
        await actualStorage.upsertCanonicalBatch(factory, partial, options);
        throw quotaExceededError();
      }
      expect(await actualStorage.readCollection(factory, 'runs')).toHaveLength(1);
      return actualStorage.upsertCanonicalBatch(factory, incoming, options);
    });

    await expect(ingestDashboardSources(indexedDB, sourcesWithRuns(64)))
      .resolves.toMatchObject({ updated: true });
    expect(attempt).toBe(2);
    expect(debug).toHaveBeenCalledWith(
      'retrying canonical write after quota pressure',
      expect.objectContaining({ attempt: 1 })
    );
  });

  it('reclaims storage and retries streamed writes after quota errors', async () => {
    upsertCanonicalBatchWithConnection.mockImplementationOnce(async (...parameters) => {
      const [database, batch, options] =
        /** @type {Parameters<typeof actualStorage.upsertCanonicalBatchWithConnection>} */ (parameters);
      await actualStorage.upsertCanonicalBatchWithConnection(database, {
        ...batch,
        runs: batch.runs.slice(0, 2)
      }, options);
      throw quotaExceededError();
    });
    const storage = /** @type {StorageManager} */ (/** @type {unknown} */ ({
      estimate: vi.fn().mockResolvedValue({
        usage: 1_000_000,
        quota: 2_000_000,
        usageDetails: { indexedDB: 1_000_000 }
      })
    }));
    async function* chunks() {
      yield `${JSON.stringify({
        kind: 'metadata',
        schemaVersion: CANONICAL_SCHEMA_VERSION,
        ingestionVersion: 4,
        phase: 'runs',
        records: 4
      })}\n`;
      for (let index = 0; index < 4; index += 1) {
        yield `${JSON.stringify({
          kind: 'record',
          collection: 'runs',
          record: { id: `run:${index}`, startedAt: '2026-10-09T00:00:00Z' }
        })}\n`;
      }
    }

    await expect(ingestNormalizedJsonl(indexedDB, chunks(), {
      payloadIdentity: 'a'.repeat(64),
      payloadScope: 'https://contoso.test/gh-aw-logs-runs/quota.jsonl',
      expectedPhase: 'runs',
      now: Date.parse('2026-10-10T00:00:00Z'),
      storage,
      deferMaintenance: true
    })).resolves.toMatchObject({ updated: true, committedRecords: 4 });

    expect(maintainCanonicalDatabase).toHaveBeenCalledWith(indexedDB, expect.objectContaining({
      maxDatabaseBytes: 900_000,
      usageBytes: 1_000_000
    }));
    expect(upsertCanonicalBatchWithConnection).toHaveBeenCalledTimes(2);
    expect(upsertCanonicalBatchWithConnection.mock.calls[1]?.[2]).toEqual(
      expect.objectContaining({ batchSize: 2 })
    );
    expect(await actualStorage.readCollection(indexedDB, 'runs')).toHaveLength(4);
  });

  it('stops rewriting when reported database usage never drops below the cap', async () => {
    const storage = /** @type {StorageManager} */ (/** @type {unknown} */ ({
      estimate: vi.fn().mockResolvedValue({
        usage: 4_000_000_000,
        quota: 8_000_000_000,
        usageDetails: { indexedDB: 4_000_000_000 }
      }),
      persist: vi.fn().mockResolvedValue(true)
    }));

    await expect(ingestDashboardSources(indexedDB, sourcesWithRuns(64), {
      storage,
      maxDatabaseBytes: 1_000_000
    })).resolves.toMatchObject({ updated: true });
    expect(upsertCanonicalBatch.mock.calls.length).toBeLessThanOrEqual(5);
    expect(debug).toHaveBeenCalledWith(
      'shrinking canonical batch after storage usage check',
      expect.objectContaining({
        attempt: 1,
        databaseUsage: 4_000_000_000,
        maxDatabaseBytes: 1_000_000
      })
    );
  });
});
