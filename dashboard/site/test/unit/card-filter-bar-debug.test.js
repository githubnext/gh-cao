// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';

const metadata = /** @type {import('../../src/presenter.js').SourceMetadata} */ ({
  'source-id': 'filters', 'source-kind': 'fixture',
  'as-of': '2026-11-18T00:00:00Z', 'retrieved-at': '2026-11-18T00:00:00Z',
  availability: 'available', completeness: 'complete', freshness: 'fresh'
});

afterEach(() => {
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
  document.body.replaceChildren();
});

/** @param {string} search */
async function load(search) {
  const debugFn = vi.fn();
  const output = /** @type {Pick<Console, 'debug'>} */ ({ debug: debugFn });
  vi.doMock('../../src/debug.js', async () => {
    const actual = /** @type {typeof import('../../src/debug.js')} */ (await vi.importActual('../../src/debug.js'));
    return { ...actual, createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => search, output }) };
  });
  vi.resetModules();
  const module = await import('../../src/components/card-filter-bar.js');
  return { debugFn, ...module };
}

/** @param {typeof import('../../src/components/card-filter-bar.js').renderCardFilterBar} render */
function mount(render) {
  const container = document.createElement('div');
  container.append(render({
    pageId: 'page', viewId: 'view',
    controls: [{ id: 'labels', label: 'Labels', groups: [{
      label: 'Status', field: 'status', source: 'options', 'value-field': 'status'
    }] }],
    sources: { options: { source: 'options', rows: [{ status: 'SECRET-open' }], metadata } },
    selected: { status: ['SECRET-open'] },
    onChange: () => {}
  }));
  document.body.append(container);
  return container;
}

/** @param {ReturnType<typeof vi.fn>} debugFn */
const filterBarCalls = (debugFn) => debugFn.mock.calls.filter(([prefix]) => prefix === '[cao:card-filter-bar]');

describe('card-filter-bar debug logging', () => {
  it('is silent without a matching debug query', async () => {
    const { debugFn, renderCardFilterBar, captureCardFilterState, restoreCardFilterState } = await load('');
    const container = mount(renderCardFilterBar);
    restoreCardFilterState(container, captureCardFilterState(container));
    expect(filterBarCalls(debugFn)).toEqual([]);
  });

  it('logs capture and restore counts under its predictable category without selections', async () => {
    const { debugFn, renderCardFilterBar, captureCardFilterState, restoreCardFilterState } = await load('?debug=card-filter-bar');
    const container = mount(renderCardFilterBar);
    const snapshots = captureCardFilterState(container);
    restoreCardFilterState(container, snapshots);
    restoreCardFilterState(container, new Map());
    expect(filterBarCalls(debugFn)).toEqual([
      ['[cao:card-filter-bar]', { event: 'state-captured', snapshotCount: 1 }],
      ['[cao:card-filter-bar]', { event: 'state-restored', snapshotCount: 1, restored: 1 }],
      ['[cao:card-filter-bar]', { event: 'state-restored', snapshotCount: 0, restored: 0 }]
    ]);
    expect(JSON.stringify(debugFn.mock.calls)).not.toMatch(/SECRET/);
  });

  it('is excluded by a negated pattern', async () => {
    const { debugFn, renderCardFilterBar, captureCardFilterState } = await load('?debug=*,-card-filter-bar');
    captureCardFilterState(mount(renderCardFilterBar));
    expect(filterBarCalls(debugFn)).toEqual([]);
  });
});
