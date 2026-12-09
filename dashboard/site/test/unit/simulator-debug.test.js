import { afterEach, describe, expect, it, vi } from 'vitest';

const host = /** @type {any} */ (globalThis);

afterEach(() => {
  delete host.__caoSimulator;
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
});

/**
 * @param {string} search debug query string used to enable logging
 * @param {Record<string, unknown> | undefined} api simulator API published before import
 */
async function importSimulatorWithDebug(search, api) {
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
  if (api) host.__caoSimulator = api;
  vi.resetModules();
  const simulator = await import('../../src/data/demo/simulator.js');
  return { ...simulator, output };
}

/** @param {number} batches */
function fakeApi(batches) {
  let remaining = batches;
  return {
    activityStart: () => JSON.stringify({ value: { handle: 7, plan: { secret: 'plan-body' } } }),
    activityNext: () => JSON.stringify({ value: remaining-- > 0 ? { records: [{ kind: 'other', payload: 'raw-record' }] } : null }),
    activityClose: vi.fn()
  };
}

describe('simulator debug logging', () => {
  it('is disabled by default', async () => {
    const { simulatorActivity, output } = await importSimulatorWithDebug('', fakeApi(1));

    expect([...simulatorActivity(0, {})]).toHaveLength(2);

    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs activity lifecycle events under the simulator category without payload data', async () => {
    const api = fakeApi(1);
    const { simulatorActivity, output } = await importSimulatorWithDebug('?debug=simulator', api);

    [...simulatorActivity(0, { repositories: 5 })];

    expect(output.debug.mock.calls).toEqual([
      ['[cao:simulator]', { event: 'activity-started' }],
      ['[cao:simulator]', { event: 'activity-closed', batches: 1, exhausted: true }]
    ]);
    expect(JSON.stringify(output.debug.mock.calls)).not.toMatch(/plan-body|raw-record|repositories/);
    expect(api.activityClose).toHaveBeenCalledWith(7);
  });

  it('logs the activity close when the consumer stops early', async () => {
    const { simulatorActivity, output } = await importSimulatorWithDebug('?debug=simulator', fakeApi(3));

    const iterator = simulatorActivity(0, {});
    iterator.next();
    iterator.return(undefined);

    expect(output.debug).toHaveBeenLastCalledWith('[cao:simulator]', { event: 'activity-closed', batches: 0, exhausted: false });
  });
});
