// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const NOW = 10 * 60 * 60 * 1000;
const ENABLED_KEY = 'central-agentic-ops.dashboard.automatic-data-updates';

describe('dashboard-data-updates debug logging', () => {
  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem(ENABLED_KEY, 'true');
  });

  afterEach(() => {
    vi.doUnmock('../../src/debug.js');
    vi.resetModules();
  });

  /** @param {string} search */
  async function importWithDebug(search) {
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
    const module = await import('../../src/dashboard-data-updates.js');
    return {
      output,
      start: module.startAutomaticDashboardDataUpdates,
      setEnabled: module.setAutomaticDashboardDataUpdatesEnabled
    };
  }

  /** @param {{ permission?: string, connection?: Record<string, unknown>, lastSuccess?: number }} options */
  function environment({ permission = 'granted', connection = undefined, lastSuccess = 0 } = {}) {
    if (lastSuccess) {
      localStorage.setItem('central-agentic-ops.dashboard.automatic-data-update-last-success', String(lastSuccess));
    }
    const worker = {
      state: 'activated',
      scriptURL: 'https://contoso.test/service-worker.js',
      addEventListener() {},
      removeEventListener() {},
      /** @param {{ type?: string }} message @param {MessagePort[]} [ports] */
      postMessage(message, ports = []) {
        if (message.type === 'CANARY') ports[0]?.postMessage({ type: 'CANARY_OK', version: 'test' });
        if (message.type === 'CONFIGURE_BACKGROUND_DATA') ports[0]?.postMessage({ type: 'BACKGROUND_DATA_CONFIGURED' });
        if (message.type === 'CLEAR_BACKGROUND_DATA') ports[0]?.postMessage({ type: 'BACKGROUND_DATA_CLEARED' });
        if (message.type === 'DOWNLOAD_DATA') ports[0]?.postMessage({ type: 'DOWNLOAD_COMPLETE' });
      }
    };
    const registration = Object.assign(new EventTarget(), {
      active: worker,
      waiting: null,
      installing: null,
      scope: 'https://contoso.test/',
      update: vi.fn().mockResolvedValue(undefined),
      periodicSync: {
        register: vi.fn().mockResolvedValue(undefined),
        getTags: vi.fn().mockResolvedValue(['central-agentic-ops-dashboard-data']),
        unregister: vi.fn().mockResolvedValue(undefined)
      }
    });
    return {
      serviceWorkers: /** @type {ServiceWorkerContainer} */ (/** @type {unknown} */ ({
        register: vi.fn().mockResolvedValue(registration)
      })),
      permissions: /** @type {Permissions} */ (/** @type {unknown} */ ({
        query: vi.fn().mockResolvedValue({ state: permission })
      })),
      connection: /** @type {any} */ (connection),
      getBattery: async () => ({ charging: true, level: 1 }),
      online: () => true,
      scriptUrl: new URL('https://contoso.test/service-worker.js'),
      setTimer: /** @type {typeof window.setTimeout} */ (/** @type {unknown} */ (vi.fn())),
      now: () => NOW
    };
  }

  it('stays silent when the debug query is absent', async () => {
    const { output, start } = await importWithDebug('');
    const dependencies = environment({ connection: { saveData: true } });
    const stop = start(['https://contoso.test/payload-hashes.json'], dependencies);
    await vi.waitFor(() => expect(dependencies.setTimer).toHaveBeenCalled());
    stop();
    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs the constraint that defers a download without URLs', async () => {
    const { output, start } = await importWithDebug('?debug=dashboard-data-updates');
    const dependencies = environment({ connection: { saveData: true } });
    const stop = start(['https://contoso.test/payload-hashes.json?token=secret'], dependencies);
    await vi.waitFor(() => expect(output.debug).toHaveBeenCalled());
    stop();
    expect(output.debug).toHaveBeenCalledWith('[cao:dashboard-data-updates]', {
      event: 'download-deferred',
      reason: 'metered connection'
    });
    expect(JSON.stringify(output.debug.mock.calls)).not.toContain('secret');
  });

  it('logs why a recent download is not repeated', async () => {
    const { output, start } = await importWithDebug('?debug=dashboard-data-updates');
    const dependencies = environment({ lastSuccess: NOW - 20 * 60 * 1000 });
    const stop = start(['https://contoso.test/payload-hashes.json'], dependencies);
    await vi.waitFor(() => expect(output.debug).toHaveBeenCalled());
    stop();
    expect(output.debug).toHaveBeenCalledWith('[cao:dashboard-data-updates]', {
      event: 'download-skipped',
      reason: 'recent-success',
      remainingMinutes: 40
    });
  });

  it('logs how many registrations were disabled and which cleanup steps failed, without error details', async () => {
    const { output, start, setEnabled } = await importWithDebug('?debug=dashboard-data-updates');
    const dependencies = environment();
    const register = /** @type {import('vitest').Mock} */ (/** @type {unknown} */ (dependencies.serviceWorkers.register));
    const registration = await register();
    registration.periodicSync.unregister.mockRejectedValue(new Error('secret unregister detail'));
    const stop = start(['https://contoso.test/payload-hashes.json'], dependencies);
    await vi.waitFor(() => expect(registration.periodicSync.register).toHaveBeenCalled());
    setEnabled(false);
    await vi.waitFor(() => expect(output.debug).toHaveBeenCalledWith('[cao:dashboard-data-updates]', {
      event: 'background-updates-disabled',
      registrationCount: 1,
      clearFailedCount: 0,
      unregisterFailedCount: 1
    }));
    stop();
    expect(JSON.stringify(output.debug.mock.calls)).not.toContain('secret unregister detail');
  });

  it('logs only a sanitized error name when background configuration fails', async () => {
    const { output, start } = await importWithDebug('?debug=dashboard-data-updates');
    const dependencies = environment();
    dependencies.permissions = /** @type {Permissions} */ (/** @type {unknown} */ ({
      query: vi.fn().mockRejectedValue(Object.assign(new TypeError('secret permission detail'), { name: 'TypeError' }))
    }));
    vi.spyOn(console, 'error').mockImplementation(() => {});
    const stop = start(['https://contoso.test/payload-hashes.json'], dependencies);
    await vi.waitFor(() => expect(output.debug).toHaveBeenCalled());
    stop();
    expect(output.debug).toHaveBeenCalledWith('[cao:dashboard-data-updates]', {
      event: 'background-configuration-failed',
      errorName: 'TypeError',
      retryable: true
    });
    expect(JSON.stringify(output.debug.mock.calls)).not.toContain('secret permission detail');
  });
});
