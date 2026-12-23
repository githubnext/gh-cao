// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { resetSourceStore } from '../../src/source-store.js';
import { DataRequestWorker } from '../data-request-worker.js';

const queue = vi.hoisted(() => vi.fn());
vi.mock('../../src/remote-data-backend.js', async (importOriginal) => ({
  ...await importOriginal(),
  queryRemoteWorkQueue: queue,
  usesRemoteDataBackend: () => true,
}));

/** @param {string} search */
async function loadBrowser(search) {
  const output = { debug: vi.fn() };
  vi.doMock('../../src/debug.js', async () => {
    const actual = /** @type {typeof import('../../src/debug.js')} */ (await vi.importActual('../../src/debug.js'));
    return {
      ...actual,
      createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => search, output })
    };
  });
  vi.resetModules();
  const { renderWorkQueueBrowser } = await import('../../src/components/work-queue-browser.js');
  return { output, renderWorkQueueBrowser };
}

beforeEach(() => {
  vi.stubGlobal('Worker', DataRequestWorker);
});
afterEach(() => {
  resetSourceStore();
  queue.mockReset();
  document.body.replaceChildren();
  vi.unstubAllGlobals();
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
});

describe('work-queue-browser debug logging', () => {
  it('is silent by default', async () => {
    queue.mockResolvedValue(null);
    const { output, renderWorkQueueBrowser } = await loadBrowser('');
    const view = renderWorkQueueBrowser();
    document.body.append(view);
    await vi.waitFor(() => expect(view.textContent).toContain('No work queues are explicitly declared'));
    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs scalar load metadata without queue contents or repository names', async () => {
    queue.mockResolvedValue({
      repository: 'owner/secret-control', declaration: '{"token":"declaration-secret"}',
      ledger: { commit: 'abcdef012345', content: 'ledger-secret' }
    });
    const { output, renderWorkQueueBrowser } = await loadBrowser('?debug=work-queue-browser');
    const view = renderWorkQueueBrowser();
    document.body.append(view);
    await vi.waitFor(() => expect(output.debug).toHaveBeenCalledTimes(1));
    expect(output.debug).toHaveBeenCalledWith(
      '[cao:work-queue-browser]',
      { event: 'evidence-loaded', scope: 'control', declared: true, ledger: true }
    );
    expect(JSON.stringify(output.debug.mock.calls)).not.toMatch(/secret|abcdef/);
  });

  it('logs failures with a sanitized error name and not the message', async () => {
    queue.mockRejectedValue(new TypeError('https://example.test/?token=hunter2'));
    const { output, renderWorkQueueBrowser } = await loadBrowser('?debug=work-queue-browser');
    const view = renderWorkQueueBrowser();
    document.body.append(view);
    await vi.waitFor(() => expect(output.debug).toHaveBeenCalledTimes(1));
    expect(output.debug).toHaveBeenCalledWith(
      '[cao:work-queue-browser]',
      { event: 'evidence-failed', scope: 'control', errorName: 'TypeError' }
    );
    expect(JSON.stringify(output.debug.mock.calls)).not.toContain('hunter2');
  });
});
