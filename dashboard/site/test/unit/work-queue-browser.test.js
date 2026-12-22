// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderWorkQueueBrowser } from '../../src/components/work-queue-browser.js';
import { resetSourceStore } from '../../src/source-store.js';
import { DataRequestWorker } from '../data-request-worker.js';

const queue = vi.hoisted(() => vi.fn());
vi.mock('../../src/remote-data-backend.js', async (importOriginal) => ({
  ...await importOriginal(),
  queryRemoteWorkQueue: queue,
  usesRemoteDataBackend: () => true,
}));

beforeEach(() => {
  vi.stubGlobal('Worker', DataRequestWorker);
});
afterEach(() => {
  resetSourceStore();
  queue.mockReset();
  document.body.replaceChildren();
  vi.unstubAllGlobals();
});

describe('work queue explorer', () => {
  it('uses the current inventory when a standalone view is mounted again', () => {
    queue.mockResolvedValue(null);
    const mount = (/** @type {string} */ repository) => renderWorkQueueBrowser({
      pageId: 'work-queue-explorer', title: 'Work queue explorer', headingTag: 'h3', contextDetails: [],
      sourceNames: ['work-queue-repositories'],
      sources: {
        'work-queue-repositories': {
          source: 'work-queue-repositories',
          rows: [{ 'repository-coordinate': repository, 'work-queue-declaration': 'declared' }],
          metadata: {
            'source-id': 'inventory', 'source-kind': 'fixture',
            'as-of': '2026-12-01T00:00:00Z', 'retrieved-at': '2026-12-01T00:00:00Z',
            completeness: 'complete', freshness: 'fresh', availability: 'available'
          }
        }
      }
    });
    const first = mount('owner/old');
    document.body.append(first);
    first.remove();
    const next = mount('owner/new');
    document.body.append(next);
    expect(next.querySelector('select')?.textContent).toContain('owner/new');
    expect(next.querySelector('select')?.textContent).not.toContain('owner/old');
  });

  it('displays declared settings and retained queue records as data in the shared file viewer', async () => {
    const declaration = '{"pools":{"daily":{"concurrency":2}}}';
    const content = '{"operation":"checkpoint","message":"<script>unexpected()</script>"}\n';
    queue.mockResolvedValue({ repository: 'owner/control', declaration, ledger: { commit: 'abcdef012345', content } });
    const view = renderWorkQueueBrowser();
    document.body.append(view);

    await vi.waitFor(() => expect(view.textContent).toContain('work-queue at abcdef0'));
    /** @type {HTMLButtonElement | null} */ (view.querySelector('button[aria-label="Queue configuration"]'))?.click();
    await vi.waitFor(() => expect(view.querySelector('pre')?.textContent).toBe(JSON.stringify(JSON.parse(declaration), null, 2)));
    /** @type {HTMLButtonElement | null} */ (view.querySelector('button[aria-label="Queue ledger"]'))?.click();
    await vi.waitFor(() => expect(view.querySelector('pre')?.textContent).toBe(`${JSON.stringify(JSON.parse(content), null, 2)}\n`));
    expect(view.querySelector('script')).toBeNull();
    /** @type {HTMLButtonElement | null} */ (view.querySelector('button[data-tab-value="table"]'))?.click();
    await vi.waitFor(() => expect(view.querySelector('tbody')?.textContent).toContain('checkpoint'));
    expect(queue).toHaveBeenCalledTimes(1);
  });

  it('distinguishes no declaration, no branch, and unavailable evidence', async () => {
    queue.mockResolvedValueOnce(null)
      .mockResolvedValueOnce({ repository: 'owner/control', declaration: '{}', ledger: null })
      .mockRejectedValueOnce(new Error('Collector unavailable.'));
    const undeclared = renderWorkQueueBrowser();
    const uninitialized = renderWorkQueueBrowser();
    const unavailable = renderWorkQueueBrowser();
    document.body.append(undeclared, uninitialized, unavailable);
    await vi.waitFor(() => expect(undeclared.textContent).toContain('No work queues are explicitly declared'));
    expect(uninitialized.textContent).toContain('No work-queue branch has been published');
    expect(uninitialized.querySelector('button[aria-label="Queue ledger"]')).toBeNull();
    expect(unavailable.querySelector('[role="alert"]')?.textContent).toContain('Collector unavailable.');
  });

  it('aborts the evidence request when the view is removed', async () => {
    queue.mockReturnValue(new Promise(() => {}));
    const view = renderWorkQueueBrowser();
    document.body.append(view);
    const [signal] = queue.mock.calls[0];
    expect(signal.aborted).toBe(false);
    view.remove();
    await vi.waitFor(() => expect(signal.aborted).toBe(true));
  });
});
