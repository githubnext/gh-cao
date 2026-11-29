import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { afterEach, describe, expect, it, vi } from 'vitest';

const SECRET = 'secret-token-value';

afterEach(() => {
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
});

/** @param {ReturnType<typeof vi.fn>} debugFn @param {string} search */
function mockDebugModule(debugFn, search) {
  const output = /** @type {Pick<Console, 'debug'>} */ ({ debug: debugFn });
  vi.doMock('../../src/debug.js', async () => {
    const actual = /** @type {typeof import('../../src/debug.js')} */ (
      await vi.importActual('../../src/debug.js')
    );
    return {
      ...actual,
      createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => search, output })
    };
  });
  vi.resetModules();
}

/** @param {string} search */
async function rebuildWithRecords(search) {
  const debugFn = vi.fn();
  mockDebugModule(debugFn, search);
  const { openCanonicalDatabase, upsertCanonicalBatch } = await import('../../src/data/storage/indexeddb.js');
  const { normalize } = await import('../../src/data/normalize/index.js');
  const { rebuildStorageShards } = await import('../../src/data/storage/shards.js');
  const indexedDB = new IDBFactory();
  await upsertCanonicalBatch(indexedDB, { ...normalize([]), repositories: [{ id: `repo:${SECRET}` }] });
  const database = await openCanonicalDatabase(indexedDB);
  try {
    await rebuildStorageShards(database, ['repositories']);
    return { debugFn, database, rebuildStorageShards };
  } finally {
    database.close();
  }
}

/**
 * @param {string} search
 * @param {{ maxDatabaseBytes: number, usageBytes?: number, retentionWindowMs?: number }} options
 */
async function maintainWithRuns(search, options) {
  const debugFn = vi.fn();
  mockDebugModule(debugFn, search);
  const { openCanonicalDatabase, upsertCanonicalBatch, maintainCanonicalDatabase, readCollection } =
    await import('../../src/data/storage/indexeddb.js');
  const { normalize } = await import('../../src/data/normalize/index.js');
  const indexedDB = new IDBFactory();
  await upsertCanonicalBatch(indexedDB, {
    ...normalize([]),
    repositories: [{ id: 'repo:1' }],
    runs: [
      { id: `run:${SECRET}`, startedAt: '2026-10-09T00:00:00Z' },
      { id: 'run:2', startedAt: '2026-10-09T01:00:00Z' }
    ]
  }, { validateRelationships: false });
  const database = await openCanonicalDatabase(indexedDB);
  const readBytes = () => new Promise((resolve, reject) => {
    const request = database.transaction('storageShards').objectStore('storageShards').get('totals');
    request.onsuccess = () => resolve(request.result.bytes);
    request.onerror = () => reject(request.error);
  });
  try {
    const bytesBefore = await readBytes();
    const result = await maintainCanonicalDatabase(indexedDB, {
      now: Date.parse('2026-10-10T12:00:00Z'), ...options
    });
    const bytesAfter = await readBytes();
    return { debugFn, bytesBefore, bytesAfter, result, runs: await readCollection(indexedDB, 'runs') };
  } finally {
    database.close();
  }
}

describe('shards debug logging', () => {
  it('is disabled by default', async () => {
    const { debugFn } = await rebuildWithRecords('');
    expect(debugFn).not.toHaveBeenCalled();
  });

  it('logs a rebuild under the predictable shards category without record content', async () => {
    const { debugFn } = await rebuildWithRecords('?debug=shards');
    expect(debugFn).toHaveBeenCalledWith(
      '[cao:shards]',
      { event: 'rebuilt', storeCount: 1, durationMs: expect.any(Number) }
    );
    expect(JSON.stringify(debugFn.mock.calls)).not.toContain(SECRET);
  });

  it('does not log when the category is excluded', async () => {
    const { debugFn } = await rebuildWithRecords('?debug=*,-shards');
    expect(debugFn).not.toHaveBeenCalledWith('[cao:shards]', expect.anything());
  });

  it('logs an aborted write with a sanitized error name and no message', async () => {
    const debugFn = vi.fn();
    mockDebugModule(debugFn, '?debug=shards');
    const { rebuildStorageShards } = await import('../../src/data/storage/shards.js');
    const transaction = {
      onabort: /** @type {(() => void) | null} */ (null),
      error: null,
      objectStore: () => { throw Object.assign(new Error(`failure ${SECRET}`), { name: 'InvalidStateError' }); },
      abort() { queueMicrotask(() => this.onabort?.()); }
    };
    const failingDatabase = /** @type {IDBDatabase} */ (/** @type {unknown} */ ({ transaction: () => transaction }));
    await expect(rebuildStorageShards(failingDatabase, [])).rejects.toThrow();
    expect(debugFn).toHaveBeenCalledWith(
      '[cao:shards]',
      { event: 'write-aborted', storeCount: 0, errorName: 'InvalidStateError' }
    );
    expect(JSON.stringify(debugFn.mock.calls)).not.toContain(SECRET);
  });
});

describe('shards maintenance debug logging', () => {
  it.each(['', '?debug=shards', '?debug=data:retention', '?debug=*,-shards:maintenance'])(
    'does not log quota eviction for %s',
    async (search) => {
      const { debugFn, runs } = await maintainWithRuns(search, { maxDatabaseBytes: 0 });
      expect(runs).toHaveLength(0);
      expect(debugFn).not.toHaveBeenCalledWith('[cao:shards:maintenance]', expect.anything());
    }
  );

  it.each(['?debug=shards:maintenance', '?debug=shards:*', '?debug=1'])(
    'logs one aggregate quota event for %s without record content',
    async (search) => {
      const { debugFn, bytesBefore, bytesAfter, runs } = await maintainWithRuns(search, { maxDatabaseBytes: 0 });
      expect(runs).toHaveLength(0);
      const events = debugFn.mock.calls.filter(([category]) => category === '[cao:shards:maintenance]');
      expect(events).toEqual([['[cao:shards:maintenance]', {
        event: 'quota-eviction', evictedRuns: 2, targetBytes: 0, bytesBefore, bytesAfter
      }]]);
      expect(bytesBefore).toBeGreaterThan(bytesAfter);
      expect(JSON.stringify(events)).not.toContain(SECRET);
    }
  );

  it('uses the effective usage-based target', async () => {
    const maxDatabaseBytes = 1_000_000;
    const usageBytes = 10_000_000;
    const { debugFn, bytesBefore, bytesAfter } = await maintainWithRuns('?debug=shards:maintenance', {
      maxDatabaseBytes, usageBytes
    });
    expect(debugFn).toHaveBeenCalledWith('[cao:shards:maintenance]', {
      event: 'quota-eviction', evictedRuns: 2,
      targetBytes: Math.floor(Number(bytesBefore) * maxDatabaseBytes / usageBytes * 0.9),
      bytesBefore, bytesAfter
    });
  });

  it('does not log when runs are in budget or removed by age retention', async () => {
    const inBudget = await maintainWithRuns('?debug=shards:maintenance', { maxDatabaseBytes: Number.MAX_SAFE_INTEGER });
    expect(inBudget.runs).toHaveLength(2);
    expect(inBudget.debugFn).not.toHaveBeenCalled();

    const expired = await maintainWithRuns('?debug=shards:maintenance', {
      maxDatabaseBytes: 0, retentionWindowMs: 1
    });
    expect(expired.result.deletedRecords).toBeGreaterThanOrEqual(2);
    expect(expired.runs).toHaveLength(0);
    expect(expired.debugFn).not.toHaveBeenCalled();
  });
});
