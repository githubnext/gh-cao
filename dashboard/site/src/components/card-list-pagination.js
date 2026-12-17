import { h } from '../dom.js';
import { CONTINUATION_PAGE_SIZE } from '../data/continuation.js';
import { createDebug } from '../debug.js';
import { effect, state } from '../reactive.js';
import { createFactoryScope } from './factory-elements.js';
import { observeLoadMoreBoundary } from './ui-primitives.js';

const debug = createDebug('card-list-pagination');
/** @type {WeakMap<HTMLElement, (count: number) => Promise<number>>} */
const restorers = new WeakMap();
/** @type {WeakMap<HTMLElement, { top: number, bottom: boolean, changed: boolean }>} */
const restoringScroll = new WeakMap();

/** @param {HTMLElement} list */
const scrolledToBoundary = list => list.clientHeight > 0 && list.scrollTop > 0
  && list.scrollHeight - list.clientHeight - list.scrollTop <= 200;

/**
 * Progressively appends already-ordered query pages without rebuilding existing cards.
 * @param {HTMLElement} section
 * @param {{
 *   rows: Array<Record<string, unknown>>,
 *   renderItems: (rows: Array<Record<string, unknown>>, offset: number) => HTMLElement[],
 *   continuation?: import('./data-view.js').DataViewContext['continuation']
 * }} options
 */
export function enableCardListPagination(section, { rows, renderItems, continuation }) {
  const list = section.querySelector('.entity-card-list');
  if (!list) return;
  const scope = createFactoryScope();
  scope.bind(section);
  const button = /** @type {HTMLButtonElement} */ (h('button', { type: 'button', className: 'entity-card-list-load-more' }, 'Load more'));
  const status = h('span', { className: 'entity-card-list-load-status', role: 'status' });
  const boundary = h('li', { className: 'entity-card-list-boundary', 'data-card-list-boundary': '' }, button, status);
  if (rows.length > CONTINUATION_PAGE_SIZE || continuation?.token) list.append(boundary);
  const buffer = [...rows];
  let offset = Math.min(rows.length, CONTINUATION_PAGE_SIZE);
  let token = continuation?.token;
  const total = continuation ? continuation.totalRows : rows.length;
  /** @type {Promise<void> | undefined} */
  let fetching;
  const consumed = new Set();
  const fetchNext = () => {
    if (fetching) return fetching;
    if (!token || !continuation) return Promise.resolve();
    const requested = token;
    fetching = (async () => {
      if (consumed.has(requested)) throw new Error('The query returned a repeated continuation token.');
      const next = await continuation.load(requested);
      if (scope.signal.aborted) throw new DOMException('The list was detached.', 'AbortError');
      if (next.metadata && (next.metadata.availability !== 'available'
        || !['complete', 'partial'].includes(next.metadata.completeness))) {
        throw new Error('The next query page is unavailable or has unknown completeness.');
      }
      if (next.continuationToken === requested || next.rows.length === 0 && next.continuationToken) {
        throw new Error('The query continuation made no progress.');
      }
      consumed.add(requested);
      buffer.push(...next.rows);
      token = next.continuationToken;
    })().finally(() => { fetching = undefined; });
    return fetching;
  };
  const progress = state({
    phase: /** @type {'idle'|'loading'|'error'|'complete'} */ ('idle'),
    count: offset
  });
  effect(() => {
    const { phase, count } = progress.get();
    boundary.dataset.loadState = phase;
    boundary.dataset.renderedCount = String(count);
    section.dataset.cardListRestoreCount = String(Math.max(count, Number(section.dataset.cardListRestoreCount) || 0));
    button.disabled = phase === 'loading';
    button.hidden = phase === 'complete';
    button.textContent = phase === 'loading' ? 'Loading...' : phase === 'error' ? 'Try again' : 'Load more';
    status.textContent = phase === 'error'
      ? 'Could not load more items. Try again.'
      : Number.isSafeInteger(total)
        ? `Showing ${count} of ${total} items`
        : `Showing ${count} items`;
  }, { signal: scope.signal });

  const appendNext = async () => {
    const current = progress.get();
    if (scope.signal.aborted || current.phase === 'loading' || current.phase === 'complete') return;
    const requestedCount = Number.isSafeInteger(total)
      ? Math.min(current.count + CONTINUATION_PAGE_SIZE, /** @type {number} */ (total))
      : current.count + CONTINUATION_PAGE_SIZE;
    section.dataset.cardListRestoreCount = String(Math.max(requestedCount, Number(section.dataset.cardListRestoreCount) || 0));
    progress.set({ ...current, phase: 'loading' });
    let fetchedPage = false;
    try {
      if (offset >= buffer.length && token && continuation) {
        fetchedPage = true;
        await fetchNext();
        if (scope.signal.aborted) return;
      }
      const nextRows = buffer.slice(offset, offset + CONTINUATION_PAGE_SIZE);
      boundary.before(...renderItems(nextRows, current.count));
      offset += nextRows.length;
      const complete = offset >= buffer.length && !token;
      progress.set({ phase: complete ? 'complete' : 'idle', count: current.count + nextRows.length });
      debug({ event: 'page-appended', source: fetchedPage ? 'continuation' : 'buffer', appended: nextRows.length, rendered: current.count + nextRows.length, complete });
      if (complete) observer?.disconnect();
    } catch (error) {
      if (scope.signal.aborted) return;
      debug({ event: 'continuation-failed', errorName: error instanceof Error ? error.name : 'unknown' });
      if (Number(section.dataset.cardListRestoreCount) === requestedCount) {
        section.dataset.cardListRestoreCount = String(current.count);
      }
      progress.set({ ...current, phase: 'error' });
    }
  };
  /** @type {Promise<void> | undefined} */
  let pending;
  const loadMore = () => {
    pending ??= appendNext().finally(() => { pending = undefined; });
    return pending;
  };
  button.addEventListener('click', () => void loadMore(), { signal: scope.signal });
  const observer = observeLoadMoreBoundary(section.ownerDocument.defaultView?.IntersectionObserver, boundary, () => {
    if (progress.get().phase === 'idle') void loadMore();
  }, { rootMargin: '200px 0px' });
  restorers.set(section, async (count) => {
    while (!scope.signal.aborted && progress.get().count < count) {
      const previous = progress.get().count;
      await loadMore();
      if (progress.get().count === previous) break;
    }
    return progress.get().count;
  });
  scope.signal.addEventListener('abort', () => {
    observer?.disconnect();
    restorers.delete(section);
  }, { once: true });
  return {
    async collectAll() {
      while (token) {
        if (scope.signal.aborted) throw new DOMException('The list was detached.', 'AbortError');
        await fetchNext();
      }
      if (total !== undefined && buffer.length !== total) {
        debug({ event: 'collect-all', status: 'count-mismatch', collected: buffer.length, total });
        throw new Error('The complete query result count changed. Refresh the list before selecting all.');
      }
      debug({ event: 'collect-all', status: 'complete', collected: buffer.length });
      return [...buffer];
    }
  };
}

/**
 * Restores presentation depth from fresh query pages after navigation or a live update.
 * @param {HTMLElement} previous
 * @param {HTMLElement} replacement
 */
export function restoreCardListPagination(previous, replacement) {
  const candidates = [replacement, ...replacement.querySelectorAll('[data-view-id]')];
  for (const view of [previous, ...previous.querySelectorAll('[data-view-id]')]) {
    if (!(view instanceof HTMLElement)) continue;
    const viewId = view.getAttribute('data-view-id');
    const count = Number(view.getAttribute('data-card-list-restore-count'));
    if (!viewId || !Number.isSafeInteger(count) || count <= CONTINUATION_PAGE_SIZE) continue;
    const next = candidates.find((candidate) => candidate.getAttribute('data-view-id') === viewId);
    if (next instanceof HTMLElement) {
      debug({ event: 'restore-requested', restoreCount: count, restorable: restorers.has(next) });
      next.dataset.cardListRestoreCount = String(count);
      const restore = restorers.get(next);
      const list = next.querySelector('.entity-card-list');
      if (!restore || !(list instanceof HTMLElement)) continue;
      const previousList = view.querySelector('.entity-card-list');
      const currentTop = previousList instanceof HTMLElement ? previousList.scrollTop : 0;
      const prior = restoringScroll.get(view);
      const inherit = prior && !prior.changed && currentTop === 0;
      const saved = {
        top: inherit ? prior.top : currentTop,
        bottom: inherit ? prior.bottom : previousList instanceof HTMLElement && scrolledToBoundary(previousList),
        changed: false
      };
      restoringScroll.set(next, saved);
      const onScroll = () => { saved.changed = true; saved.bottom = scrolledToBoundary(list); };
      list.addEventListener('scroll', onScroll);
      void restore(count).then((renderedCount) => {
        debug({ event: 'restore-finished', restoreCount: count, rendered: renderedCount, restored: renderedCount >= count });
        if (restoringScroll.get(next) === saved && next.isConnected && (!saved.changed || saved.bottom)) {
          list.scrollTop = saved.bottom ? list.scrollHeight : saved.top;
        }
        list.removeEventListener('scroll', onScroll);
        if (restoringScroll.get(next) === saved) restoringScroll.delete(next);
      });
    }
  }
}
