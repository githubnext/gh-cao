// @vitest-environment jsdom
import 'fake-indexeddb/auto';
import { afterEach, describe, expect, it, vi } from 'vitest';

/** @param {string} search */
async function loadWithDebug(search) {
  const output = { debug: vi.fn() };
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
  const module = await import('../../src/components/reset-dashboard-control.js');
  return { ...module, output };
}

/** @param {{ debug: import('vitest').Mock }} output */
function ownCalls(output) {
  return output.debug.mock.calls.filter(([prefix]) => prefix === '[cao:reset-dashboard-control]');
}

/** @param {() => void} onRequest */
function fakeIndexedDB(onRequest) {
  return /** @type {IDBFactory} */ (/** @type {unknown} */ ({
    deleteDatabase: () => {
      const request = /** @type {Record<string, any>} */ ({ error: new Error('secret failure detail') });
      queueMicrotask(() => {
        onRequest();
        request.onblocked?.();
        request.onerror?.();
      });
      return request;
    }
  }));
}

afterEach(() => {
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
  localStorage.clear();
});

describe('reset-dashboard-control debug logging', () => {
  it('is disabled by default', async () => {
    const { resetLocalDashboardData, output } = await loadWithDebug('');
    await resetLocalDashboardData(localStorage, indexedDB);
    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs a successful reset under the reset-dashboard-control category', async () => {
    const { resetLocalDashboardData, output } = await loadWithDebug('?debug=reset-dashboard-control');
    await resetLocalDashboardData(localStorage, indexedDB);
    expect(ownCalls(output)).toEqual([
      ['[cao:reset-dashboard-control]', { event: 'reset-finished', status: 'succeeded' }]
    ]);
  });

  it('logs failures by sanitized error name without the message or error object', async () => {
    const { resetLocalDashboardData, output } = await loadWithDebug('?debug=reset-*');
    await expect(resetLocalDashboardData(localStorage, fakeIndexedDB(() => {}))).rejects.toThrow('secret failure detail');
    const failed = ownCalls(output).find(([, payload]) => payload.status === 'failed');
    expect(failed?.[1]).toEqual({ event: 'reset-finished', status: 'failed', errorName: 'Error' });
    expect(JSON.stringify(output.debug.mock.calls)).not.toContain('secret');
  });

  it('logs blocked deletions with only scalar metadata', async () => {
    const { renderResetDashboardControl, output } = await loadWithDebug('?debug=reset-dashboard-control');
    const control = renderResetDashboardControl({ storage: localStorage, indexedDB: fakeIndexedDB(() => {}), reload: vi.fn() });
    document.body.append(control);
    /** @type {HTMLButtonElement} */ (control.querySelector('.reset-dashboard-confirm')).click();
    await vi.waitFor(() => expect(output.debug).toHaveBeenCalledWith(
      '[cao:reset-dashboard-control]', { event: 'delete-blocked', clearApp: false }
    ));
    control.remove();
  });

  it('logs app cache clearing with only the owned-cache count', async () => {
    const { clearDashboardAppCaches, output } = await loadWithDebug('?debug=reset-dashboard-control');
    const cacheStorage = {
      keys: vi.fn(async () => ['central-agentic-ops-dashboard-app-secret-build', 'other-site-cache']),
      delete: vi.fn(async () => true)
    };
    await clearDashboardAppCaches(/** @type {CacheStorage} */ (/** @type {unknown} */ (cacheStorage)));
    await expect(clearDashboardAppCaches(/** @type {CacheStorage} */ (/** @type {unknown} */ (null)))).rejects.toThrow();
    expect(ownCalls(output)).toEqual([
      ['[cao:reset-dashboard-control]', { event: 'app-caches-cleared', status: 'succeeded', deletedCount: 1 }],
      ['[cao:reset-dashboard-control]', { event: 'app-caches-cleared', status: 'unavailable' }]
    ]);
    expect(JSON.stringify(output.debug.mock.calls)).not.toMatch(/secret|other-site/);
  });

  it('logs a failed reset click by sanitized error name without the message', async () => {
    const { renderResetDashboardControl, output } = await loadWithDebug('?debug=reset-dashboard-control');
    const failing = /** @type {IDBFactory} */ (/** @type {unknown} */ ({
      deleteDatabase: () => { throw new TypeError('secret failure detail'); }
    }));
    const control = renderResetDashboardControl({ storage: localStorage, indexedDB: failing, reload: vi.fn() });
    document.body.append(control);
    /** @type {HTMLButtonElement} */ (control.querySelector('.reset-dashboard-confirm')).click();
    await vi.waitFor(() => expect(ownCalls(output).map(([, payload]) => payload)).toContainEqual(
      { event: 'reset-control-failed', clearApp: false, errorName: 'TypeError' }
    ));
    expect(JSON.stringify(output.debug.mock.calls)).not.toContain('secret');
    control.remove();
  });

  it('does not log cache clearing or click failures when disabled', async () => {
    const { clearDashboardAppCaches, output } = await loadWithDebug('');
    await clearDashboardAppCaches(/** @type {CacheStorage} */ (/** @type {unknown} */ ({
      keys: async () => [], delete: async () => true
    })));
    expect(output.debug).not.toHaveBeenCalled();
  });

  it('is excluded by a negative pattern', async () => {
    const { resetLocalDashboardData, output } = await loadWithDebug('?debug=*,-reset-dashboard-control');
    await resetLocalDashboardData(localStorage, indexedDB);
    expect(ownCalls(output)).toEqual([]);
  });
});
