import { afterEach, describe, expect, it, vi } from 'vitest';

afterEach(() => {
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
});

/** @param {string} search */
async function loadViewDefaultsWithDebug(search) {
  const output = { debug: vi.fn() };
  const categories = /** @type {string[]} */ ([]);
  vi.doMock('../../src/debug.js', async () => {
    const actual = /** @type {typeof import('../../src/debug.js')} */ (
      await vi.importActual('../../src/debug.js')
    );
    return {
      ...actual,
      createDebug: (/** @type {string} */ category) => {
        categories.push(category);
        return actual.createDebug(category, { search: () => search, output });
      }
    };
  });
  vi.resetModules();
  const module = await import('../../src/view-defaults.js');
  return { ...module, output, categories };
}

const viewWithRange = (/** @type {unknown} */ range) => ({ data: { time: { range } } });

describe('view-defaults debug logging', () => {
  it('uses the view-defaults category and stays silent unless enabled', async () => {
    const { applyDashboardDefaults, resolveDashboardDefaults, output, categories } = await loadViewDefaultsWithDebug('');

    resolveDashboardDefaults({ time: {} }, '1d', '2026-01-02T00:00:00.000Z');
    applyDashboardDefaults(viewWithRange('bogus'), { time: { end: '2026-01-02T00:00:00.000Z' } });

    expect(categories).toContain('view-defaults');
    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs the resolved window as scalar metadata', async () => {
    const { resolveDashboardDefaults, output } = await loadViewDefaultsWithDebug('?debug=view-defaults');

    const resolved = resolveDashboardDefaults({ time: {} }, '1w', '2026-01-08T00:00:00.000Z');

    expect(resolved.time).toEqual({ start: '2026-01-01T00:00:00.000Z', end: '2026-01-08T00:00:00.000Z' });
    expect(output.debug).toHaveBeenCalledWith('[cao:view-defaults]', {
      event: 'resolve-window',
      range: '1w',
      windowHours: 168
    });
  });

  it('logs why a view range stays unresolved without exposing its value', async () => {
    const { applyDashboardDefaults, output } = await loadViewDefaultsWithDebug('?debug=view-defaults');

    applyDashboardDefaults(viewWithRange('do-not-log-this-secret'), { time: { end: '2026-01-08T00:00:00.000Z' } });
    applyDashboardDefaults(viewWithRange('1d'), { time: {} });
    applyDashboardDefaults(viewWithRange('1d'), { time: { end: 'not-a-date-secret' } });

    expect(output.debug.mock.calls.map(([, payload]) => payload.reason)).toEqual([
      'invalid-view-range',
      'missing-dashboard-end',
      'invalid-dashboard-end'
    ]);
    const serialized = JSON.stringify(output.debug.mock.calls);
    expect(serialized).not.toContain('do-not-log-this-secret');
    expect(serialized).not.toContain('not-a-date-secret');
  });

  it('does not log when the view range resolves normally', async () => {
    const { applyDashboardDefaults, output } = await loadViewDefaultsWithDebug('?debug=view-defaults');

    const view = /** @type {any} */ (applyDashboardDefaults(viewWithRange('1d'), { time: { end: '2026-01-08T00:00:00.000Z' } }));

    expect(view.data.time).toEqual({ start: '2026-01-07T00:00:00.000Z', end: '2026-01-08T00:00:00.000Z' });
    expect(output.debug).not.toHaveBeenCalled();
  });
});
