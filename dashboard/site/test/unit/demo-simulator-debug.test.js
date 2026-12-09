import { afterEach, describe, expect, it, vi } from 'vitest';

const host = /** @type {any} */ (globalThis);

/** @param {unknown} value */
const ok = (value) => JSON.stringify({ value });

/**
 * @param {string} search
 * @param {unknown[]} batches
 */
async function loadSimulatorWithDebug(search, batches = []) {
  const output = { debug: vi.fn() };
  const queue = [...batches];
  host.__caoSimulator = {
    constants: () => ok({}),
    activityStart: () => ok({ handle: 7, plan: { repositories: 1 } }),
    activityNext: () => ok(queue.shift() ?? null),
    activityClose: vi.fn()
  };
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
  return { ...module, calls, api: host.__caoSimulator };
}

afterEach(() => {
  delete host.__caoSimulator;
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
});

describe('synthetic simulator debug logging', () => {
  const batch = { records: [{ kind: 'run', session: 0, secret: 'contoso/private-repository' }] };

  it('is disabled by default and when the category is excluded or unselected', async () => {
    for (const search of ['', '?debug=sample', '?debug=*,-simulator']) {
      const { simulatorActivity, calls } = await loadSimulatorWithDebug(search, [batch]);
      expect([...simulatorActivity(1, {})]).toHaveLength(2);
      expect(calls()).toEqual([]);
    }
  });

  it('logs activity lifecycle events when the stream drains', async () => {
    const { simulatorActivity, calls, api } = await loadSimulatorWithDebug('?debug=simulator', [batch]);
    expect([...simulatorActivity(1, {})]).toHaveLength(2);
    expect(api.activityClose).toHaveBeenCalledWith(7);
    expect(calls()).toEqual([
      ['[cao:simulator]', { event: 'activity-started' }],
      ['[cao:simulator]', { event: 'activity-closed', drained: true }]
    ]);
  });

  it('reports an early close without logging batch contents', async () => {
    const { simulatorActivity, calls } = await loadSimulatorWithDebug('?debug=simulator', [batch, batch]);
    const stream = simulatorActivity(1, { repositories: 1 });
    stream.next();
    stream.return(undefined);
    const logged = JSON.stringify(calls());
    expect(calls().at(-1)).toEqual(['[cao:simulator]', { event: 'activity-closed', drained: false }]);
    expect(logged).not.toContain('contoso');
    expect(logged).not.toContain('repositories');
  });
});
