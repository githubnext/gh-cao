import { afterEach, describe, expect, it, vi } from 'vitest';

const ok = (/** @type {unknown} */ value) => JSON.stringify({ value });

/** Stand-in for the Go WASM host API that the module reads from globalThis. */
function installHost() {
  /** @type {any} */ (globalThis).__caoSimulator = {
    repositories: () => JSON.stringify({ error: { type: 'RangeError', message: 'secret-repository-detail' } }),
    activityStart: () => ok({ handle: 7, plan: {} }),
    activityNext: vi.fn().mockReturnValueOnce(ok({ records: [] })).mockReturnValue(ok(null)),
    activityClose: vi.fn()
  };
}

/** @param {string} search */
async function loadSimulatorWithDebug(search) {
  installHost();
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
  const module = await import('../../src/data/demo/simulator.js');
  const calls = () => output.debug.mock.calls.filter(([prefix]) => prefix === '[cao:simulator]');
  return { ...module, calls };
}

/** @param {Generator<unknown>} generator */
function drain(generator) {
  for (const batch of generator) void batch;
}

afterEach(() => {
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
  delete (/** @type {any} */ (globalThis).__caoSimulator);
});

describe('synthetic simulator debug logging', () => {
  it('is disabled by default and when another category is selected or excluded', async () => {
    for (const search of ['', '?debug=sample', '?debug=*,-simulator']) {
      const { simulatorActivity, simulatorRepositories, calls } = await loadSimulatorWithDebug(search);
      drain(simulatorActivity(0, {}));
      expect(() => simulatorRepositories(0, 1)).toThrow(RangeError);
      expect(calls()).toEqual([]);
    }
  });

  it('logs activity lifecycle and error type under the simulator category', async () => {
    const { simulatorActivity, simulatorRepositories, calls } = await loadSimulatorWithDebug('?debug=simulator');
    drain(simulatorActivity(0, {}));
    expect(calls()).toEqual([
      ['[cao:simulator]', { event: 'activity-started' }],
      ['[cao:simulator]', { event: 'activity-closed' }]
    ]);

    expect(() => simulatorRepositories(0, 1)).toThrow(RangeError);
    expect(calls().at(-1)).toEqual(['[cao:simulator]', { event: 'result-error', errorType: 'RangeError' }]);
  });

  it('never logs the simulator error message or other payload content', async () => {
    const { simulatorRepositories, calls } = await loadSimulatorWithDebug('?debug=simulator');
    expect(() => simulatorRepositories(0, 1)).toThrow();
    expect(JSON.stringify(calls())).not.toContain('secret');
  });
});
