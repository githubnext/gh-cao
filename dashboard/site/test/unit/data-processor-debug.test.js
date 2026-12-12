import { afterEach, describe, expect, it, vi } from 'vitest';

class DebugTestWorker {
  /** @type {DebugTestWorker | undefined} */
  static current;

  constructor() {
    DebugTestWorker.current = this;
    /** @type {Map<string, (event: { data: Record<string, unknown>, message?: string }) => void>} */
    this.listeners = new Map();
    this.terminated = false;
  }

  /** @param {string} type @param {(event: { data: Record<string, unknown>, message?: string }) => void} listener */
  addEventListener(type, listener) {
    this.listeners.set(type, listener);
  }

  postMessage() {}

  /** @param {string} message */
  emitError(message) {
    this.listeners.get('error')?.({ data: {}, message });
  }

  terminate() {
    this.terminated = true;
  }
}

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.doUnmock('../../src/debug.js');
  vi.doUnmock('../../src/notification-service.js');
  vi.resetModules();
});

describe('dashboard data processor debug logging', () => {
  it('forwards database upgrades to active subscribers without changing worker requests', async () => {
    vi.stubGlobal('Worker', DebugTestWorker);
    vi.resetModules();
    const { loadCanonicalDashboardPage, subscribeDatabaseUpgrade } = await import('../../src/data-processor.js');
    const notify = vi.fn();
    const stop = subscribeDatabaseUpgrade(notify);
    const pending = loadCanonicalDashboardPage([], { pages: [], queries: [] }).catch(() => {});
    DebugTestWorker.current?.listeners.get('message')?.({ data: { type: 'database-upgrade' } });
    expect(notify).toHaveBeenCalledOnce();
    stop();
    DebugTestWorker.current?.listeners.get('message')?.({ data: { type: 'database-upgrade' } });
    expect(notify).toHaveBeenCalledOnce();
    DebugTestWorker.current?.emitError('Worker stopped');
    await pending;
  });

  it('is disabled by default (no debug output) when the debug query is absent', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '', output })
      };
    });
    vi.stubGlobal('Worker', DebugTestWorker);
    vi.resetModules();
    const { cancelDataProcessing, processDashboardQueries } = await import('../../src/data-processor.js');

    const pending = processDashboardQueries([], {}).catch(() => {});
    cancelDataProcessing();
    DebugTestWorker.current?.emitError('boom');
    await pending;

    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs worker creation and cancellation metadata under its predictable category', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '?debug=data-processor', output })
      };
    });
    vi.stubGlobal('Worker', DebugTestWorker);
    vi.useFakeTimers();
    vi.resetModules();
    const { cancelDataProcessing, processDashboardQueries } = await import('../../src/data-processor.js');

    const pending = processDashboardQueries([], {});
    const pendingRejection = expect(pending).rejects.toMatchObject({ name: 'DataProcessingCancelledError' });
    expect(output.debug).toHaveBeenCalledWith('[cao:data-processor]', { event: 'worker-created' });

    const cancelledCount = cancelDataProcessing();
    expect(cancelledCount).toBe(1);
    expect(output.debug).toHaveBeenCalledWith('[cao:data-processor]', { event: 'cancel-requested', cancelledCount: 1 });

    for (const call of output.debug.mock.calls) {
      const metadata = call[1];
      expect(Object.values(metadata).every((value) => typeof value !== 'object')).toBe(true);
    }

    await vi.advanceTimersByTimeAsync(251);
    await pendingRejection;
  });

  it('logs worker-failed metadata with the pending request count and no error detail', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '?debug=data-processor', output })
      };
    });
    vi.stubGlobal('Worker', DebugTestWorker);
    vi.resetModules();
    const { processDashboardQueries } = await import('../../src/data-processor.js');

    const pending = processDashboardQueries([], {}).catch(() => {});
    output.debug.mockClear();

    DebugTestWorker.current?.emitError('Worker crashed');
    expect(output.debug).toHaveBeenCalledWith('[cao:data-processor]', { event: 'worker-failed', pendingCount: 1 });

    for (const call of output.debug.mock.calls) {
      const metadata = call[1];
      expect(Object.values(metadata).every((value) => typeof value !== 'object')).toBe(true);
    }

    await pending;
  });

  it('logs ignored loading-progress listener failures and malformed notifications without error text', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '?debug=data-processor', output })
      };
    });
    vi.doMock('../../src/notification-service.js', async () => ({
      ...(await vi.importActual('../../src/notification-service.js')),
      publishNotification: () => { throw new TypeError('SECRET-NOTIFICATION-TEXT'); }
    }));
    vi.stubGlobal('Worker', DebugTestWorker);
    vi.resetModules();
    const { processDashboardQueries, subscribeWorkerLoadingProgress } = await import('../../src/data-processor.js');
    const healthy = vi.fn();
    subscribeWorkerLoadingProgress(() => { throw new RangeError('SECRET-LISTENER-TEXT'); });
    subscribeWorkerLoadingProgress(healthy);

    const pending = processDashboardQueries([], {}).catch(() => {});
    output.debug.mockClear();
    const listener = DebugTestWorker.current?.listeners.get('message');
    listener?.({ data: { type: 'loading-progress', state: { id: 'secret-operation', phase: 'update' } } });
    listener?.({ data: { type: 'notification', notification: { id: 'secret-id', message: 'secret message' } } });

    expect(healthy).toHaveBeenCalledOnce();
    expect(output.debug.mock.calls).toEqual([
      ['[cao:data-processor]', { event: 'loading-progress-listener-failed', phase: 'update', errorName: 'RangeError' }],
      ['[cao:data-processor]', { event: 'worker-notification-ignored', errorName: 'TypeError' }]
    ]);
    expect(JSON.stringify(output.debug.mock.calls)).not.toMatch(/secret/i);

    DebugTestWorker.current?.emitError('Worker stopped');
    await pending;
  });
});
