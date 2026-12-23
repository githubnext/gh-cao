// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { DataRequestWorker } from '../data-request-worker.js';

beforeEach(() => vi.stubGlobal('Worker', DataRequestWorker));
afterEach(() => {
  document.body.replaceChildren();
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
  vi.unstubAllGlobals();
});

/** @param {string} search @param {{ debug: import('vitest').Mock }} output */
async function load(search, output) {
  vi.doMock('../../src/debug.js', async () => {
    const actual = /** @type {typeof import('../../src/debug.js')} */ (await vi.importActual('../../src/debug.js'));
    return {
      ...actual,
      createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => search, output })
    };
  });
  vi.resetModules();
  return import('../../src/components/repository-file-browser.js');
}

/** @param {typeof import('../../src/components/repository-file-browser.js')} module @param {() => Promise<string>} read */
function mount(module, read) {
  const layout = document.createElement('div');
  const pane = document.createElement('article');
  pane.tabIndex = -1;
  layout.append(pane);
  document.body.append(layout);
  const viewer = module.attachRepositoryFilePane(layout, pane, {
    key: 'test-browser', signal: new AbortController().signal, prompt: () => 'Select', error: 'Unable to display.'
  });
  const button = document.createElement('button');
  layout.append(button);
  return { pane, select: () => viewer.select({ path: 'secret/path.json', button, read }) };
}

describe('repository file browser debug logging', () => {
  it('is disabled by default', async () => {
    const output = { debug: vi.fn() };
    const { pane, select } = mount(await load('', output), async () => '{"id":1}');
    select();
    await vi.waitFor(() => expect(pane.querySelector('.memory-file-body pre, .memory-file-body table')).not.toBeNull());
    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs successful reads under its predictable category without file paths or content', async () => {
    const output = { debug: vi.fn() };
    const { pane, select } = mount(await load('?debug=repository-file-browser', output), async () => 'classified-content');
    select();
    await vi.waitFor(() => expect(pane.textContent).toContain('classified-content'));
    expect(output.debug).toHaveBeenCalledWith('[cao:repository-file-browser]', {
      event: 'file-read', status: 'ok', scope: 'test-browser', durationMs: expect.any(Number)
    });
    expect(JSON.stringify(output.debug.mock.calls)).not.toMatch(/classified-content|secret\/path/);
  });

  it('logs only a sanitized error name when a read fails', async () => {
    const output = { debug: vi.fn() };
    const { pane, select } = mount(await load('?debug=repository-file-browser', output),
      async () => { throw new TypeError('token=ghp_leak'); });
    select();
    await vi.waitFor(() => expect(pane.querySelector('[role="alert"]')).not.toBeNull());
    expect(output.debug).toHaveBeenCalledWith('[cao:repository-file-browser]', {
      event: 'file-read', status: 'error', scope: 'test-browser', errorName: 'TypeError', durationMs: expect.any(Number)
    });
    expect(JSON.stringify(output.debug.mock.calls)).not.toContain('ghp_leak');
  });

  it('logs file navigation transitions and honors category exclusion', async () => {
    const output = { debug: vi.fn() };
    const module = await load('?debug=repository-file-browser', output);
    const layout = document.createElement('div');
    document.body.append(layout);
    const controller = new AbortController();
    module.createMobileFileNavigation(layout, 'test-browser', '', () => {}, () => {}, controller.signal);
    window.dispatchEvent(new PopStateEvent('popstate', { state: { caoMemoryViewer: 'test-browser' } }));
    expect(output.debug).toHaveBeenCalledWith('[cao:repository-file-browser]', {
      event: 'file-navigation', source: 'popstate', scope: 'test-browser', active: true
    });
    controller.abort();

    output.debug.mockClear();
    const excluded = await load('?debug=1,-repository-file-browser', output);
    const other = document.createElement('div');
    document.body.append(other);
    excluded.createMobileFileNavigation(other, 'test-browser', '', () => {}, () => {}, new AbortController().signal);
    window.dispatchEvent(new PopStateEvent('popstate', { state: null }));
    expect(output.debug.mock.calls.filter(([prefix]) => prefix === '[cao:repository-file-browser]')).toEqual([]);
  });
});
