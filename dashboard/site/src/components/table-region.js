/**
 * Reusable GitHub Primer table region wrapper component.
 */

import { h } from '../dom.js';
import { createDebug } from '../debug.js';
import { processRows, processTableSummaries } from '../data-processor.js';
import { effect, state } from '../reactive.js';
import { createFactoryScope } from './factory-elements.js';
import { isStaleContinuationError } from '../data/continuation.js';
import { formatCount } from './count-formatters.js';
import { renderReactiveTableSummaryRow, renderTableSummaryRow } from './table-summary.js';
import { renderEmptyTableRow, renderFilterSelect, renderFilterSelectControl, renderLabeledControl, observeLoadMoreBoundary } from './ui-primitives.js';

// Bounds how often one Load more restarts paging when live ingestion keeps
// invalidating its continuation, so it settles on the retry state instead of looping.
const MAX_CONTINUATION_RESTARTS = 3;

/**
 * @typedef {{ rows: HTMLTableRowElement[], continuationToken?: string }} TableContinuationPage
 * @typedef {{
 *   token: string,
 *   totalRows?: number,
 *   load: (token: string) => Promise<TableContinuationPage>,
 *   restart?: () => Promise<TableContinuationPage>
 * }} TableContinuation
 */

/**
 * @typedef {{ key: string, label: string, allLabel?: string, columnIndex: number, always?: boolean }} TableFilterField
 */

const debugTableRegion = createDebug('table-region');

/** @type {WeakMap<HTMLElement, (count: number) => Promise<number>>} */
const restorers = new WeakMap();
/** @type {WeakMap<HTMLElement, { top: number, changed: boolean }>} */
const restoringScroll = new WeakMap();
const RESTORE_COUNT_ATTRIBUTE = 'data-table-restore-count';

/**
 * Identifies a table region by its owning view and its position among that view's regions,
 * so a re-rendered view can be paired with the region it replaced.
 * @param {HTMLElement} root
 * @returns {Map<string, HTMLElement>}
 */
function tableRegionsByKey(root) {
  /** @type {Map<string, HTMLElement>} */
  const keyed = new Map();
  /** @type {Map<string, number>} */
  const ordinals = new Map();
  for (const region of root.matches('.table-region') ? [root] : root.querySelectorAll('.table-region')) {
    if (!(region instanceof HTMLElement)) continue;
    const viewId = region.closest('[data-view-id]')?.getAttribute('data-view-id') ?? '';
    const ordinal = ordinals.get(viewId) ?? 0;
    ordinals.set(viewId, ordinal + 1);
    keyed.set(`${viewId}:${ordinal}`, region);
  }
  return keyed;
}

/**
 * Restores how many rows a continuation-paged table had loaded after its view re-rendered
 * from a live database revision or navigation. The replacement starts at the first page of
 * the fresh result, so without this every live update would throw away the user's Load more
 * progress and the next page would be appended to the first one again.
 * @param {HTMLElement} previous
 * @param {HTMLElement} replacement
 */
export function restoreTableRegionPagination(previous, replacement) {
  const candidates = tableRegionsByKey(replacement);
  for (const [key, region] of tableRegionsByKey(previous)) {
    const count = Number(region.getAttribute(RESTORE_COUNT_ATTRIBUTE));
    const next = candidates.get(key);
    if (!next || !Number.isSafeInteger(count) || count <= 0) continue;
    const restore = restorers.get(next);
    if (!restore) continue;
    next.setAttribute(RESTORE_COUNT_ATTRIBUTE, String(count));
    const previousScroll = region.querySelector('.table-scroll');
    const nextScroll = next.querySelector('.table-scroll');
    const prior = restoringScroll.get(region);
    const currentTop = previousScroll instanceof HTMLElement ? previousScroll.scrollTop : 0;
    const inherit = prior && !prior.changed && currentTop === 0;
    const saved = { top: inherit ? prior.top : currentTop, changed: false };
    restoringScroll.set(next, saved);
    const onScroll = () => { saved.changed = true; };
    nextScroll?.addEventListener('scroll', onScroll);
    void restore(count).then((loaded) => {
      debugTableRegion({ event: 'restore-finished', restoreCount: count, loaded, restored: loaded >= count });
      if (restoringScroll.get(next) === saved && next.isConnected && !saved.changed && nextScroll instanceof HTMLElement) {
        nextScroll.scrollTop = saved.top;
      }
      nextScroll?.removeEventListener('scroll', onScroll);
      if (restoringScroll.get(next) === saved) restoringScroll.delete(next);
    });
  }
}

const DEFAULT_PAGE_SIZE = 25;
const FACET_LOOKUP_HORIZON = 1_000;

/**
 * Renders a table inside a scroll region. Column sorting is enabled
 * by default whenever `filterLabel` is provided, and can be forced with `sortable`.
 *
 * @param {{
 *   tableClassName: string,
 *   regionClassName?: string,
 *   emptyMessage: string,
 *   emptyAction?: { label: string, onActivate: (event: MouseEvent) => void },
 *   colSpan: number,
 *   headCells: string[],
 *   unsortableColumns?: number[],
 *   compactColumns?: number[],
 *   summaryColumns?: import('../table-summary-data.js').TableSummaryColumn[],
 *   bodyRows: unknown,
 *   filterLabel?: string,
 *   filterId?: string,
 *   filterPlaceholder?: string,
 *   filterFields?: TableFilterField[],
 *   lazyList?: boolean,
 *   continuation?: TableContinuation,
 *   pageSize?: number,
 *   resultNoun?: string,
 *   resultNounPlural?: string,
 *   sortable?: boolean,
 *   tableRole?: string
 * }} options
 * @returns {HTMLElement}
 */
export function renderTableRegion(options) {
  const {
    tableClassName,
    regionClassName,
    emptyMessage,
    emptyAction,
    colSpan,
    headCells,
    unsortableColumns = [],
    compactColumns = [],
    summaryColumns = [],
    bodyRows,
    filterLabel,
    filterId,
    filterPlaceholder = 'Filter rows',
    filterFields = [],
    lazyList = false,
    continuation,
    pageSize = DEFAULT_PAGE_SIZE,
    resultNoun,
    resultNounPlural
  } = options;
  const rowCount = getBodyRowCount(bodyRows);
  const hasRows = rowCount > 0;
  const facetLookupHorizon = lazyList ? FACET_LOOKUP_HORIZON : Number.POSITIVE_INFINITY;
  const facets = getTableFacets(bodyRows, filterFields, rowCount, facetLookupHorizon);
  const sortable = options.sortable ?? Boolean(filterLabel);
  const interactive = hasRows && Boolean(filterLabel);

  /** @param {TableFilterField & { values: string[] }} facet */
  const renderFacet = (facet) => {
    const select = renderFilterSelect(`Filter by ${facet.label}`, facet.label, facet.values);
    select.dataset.tableFacet = facet.key;
    select.dataset.tableColumnIndex = String(facet.columnIndex);
    return renderFilterSelectControl(select);
  };
  const filterControls = interactive
    ? h(
      'div',
      { className: 'table-filter' },
      renderLabeledControl(filterLabel ?? '', h('input', {
        type: 'search',
        placeholder: filterPlaceholder,
        'data-table-filter': ''
      }), { visuallyHiddenLabel: true }),
      h('output', { className: 'table-filter-result', 'aria-live': 'polite' }, formatResultCount(Math.min(rowCount, pageSize), rowCount, resultNoun, resultNounPlural))
    )
    : null;
  const region = h(
    'div',
    {
      className: `table-region${regionClassName ? ` ${regionClassName}` : ''}`,
      ...(lazyList ? { 'data-lazy-list': '' } : {})
    },
    h(
      'div',
      {
        className: 'table-scroll',
        tabIndex: 0,
        ...(filterLabel ? { role: 'region', 'aria-label': `${filterLabel}: controls and results` } : {})
      },
      filterControls,
      h(
        'table',
        {
          className: tableClassName,
          ...(options.tableRole ? { role: options.tableRole } : {}),
          ...(tableClassName === 'custom-table' ? { 'data-custom-view-mark': 'table' } : {})
        },
        h(
          'thead',
          null,
          h(
            'tr',
            null,
            ...headCells.map((cell, columnIndex) => {
              const facet = facets.find((candidate) => candidate.columnIndex === columnIndex);
              const canSort = hasRows && sortable && !unsortableColumns.includes(columnIndex);
              const compactClass = compactColumns.includes(columnIndex) ? 'table-compact-column' : undefined;
              if (!facet) {
                return canSort
                  ? h(
                    'th',
                    { scope: 'col', 'aria-sort': 'none', className: compactClass },
                    h(
                      'button',
                      {
                        type: 'button',
                        className: 'table-sort',
                        'data-table-sort': String(columnIndex)
                      },
                      cell
                    )
                  )
                  : h('th', { scope: 'col', className: compactClass }, cell);
              }
              return h(
                'th',
                {
                  scope: 'col',
                  className: ['table-filter-heading', compactClass].filter(Boolean).join(' '),
                  ...(canSort ? { 'aria-sort': 'none' } : {})
                },
                renderFacet(facet),
                canSort
                  ? h(
                    'button',
                    {
                      type: 'button',
                      className: 'table-sort table-sort-icon',
                      'data-table-sort': String(columnIndex),
                      'aria-label': `Sort by ${cell}`
                    }
                  )
                  : null
              );
            })
          ),
          summaryColumns.length > 0 ? renderDeferredTableSummaryRow(summaryColumns) : null
        ),
        h(
          'tbody',
          null,
          hasRows
            ? bodyRows
            : renderEmptyTableRow(colSpan, emptyMessage, emptyAction)
        )
      )
    ),
    interactive
      ? h('button', { className: 'table-filter-more', type: 'button', 'data-table-more': '' }, lazyList ? 'Load more rows' : 'Show all rows')
      : null
  );

  if (lazyList) {
    const scroll = region.querySelector('.table-scroll');
    const more = region.querySelector('[data-table-more]');
    if (scroll && more) scroll.append(more);
  }

  if (interactive && summaryColumns.length > 0) {
    // Column summaries describe every loaded row: recompute them when a
    // continuation load appends rows, keeping the collapse choice.
    region.addEventListener('table-rows-appended', () => {
      const current = region.querySelector('thead .table-summary-row');
      if (!current) return;
      const next = renderDeferredTableSummaryRow(summaryColumns);
      current.replaceWith(next);
      if (current.classList.contains('table-summary-collapsed')) {
        const toggle = next.querySelector('.table-summary-toggle');
        if (toggle instanceof HTMLButtonElement) toggle.click();
      }
    });
  }

  if (interactive) {
    const rows = [...region.querySelectorAll('tbody > tr')]
      .filter((row) => row instanceof HTMLTableRowElement);
    if (sortable) enableTableSort(region, rows);
    enableTableFilter(region, {
      filterId,
      colSpan,
      lazyList,
      pageSize,
      resultNoun,
      resultNounPlural,
      continuation,
      facetLookupHorizon
    }, rows);
  } else if (hasRows && sortable) {
    enableTableSort(region);
  }
  return region;
}

/**
 * @param {import('../table-summary-data.js').TableSummaryColumn[]} columns
 * @returns {HTMLTableRowElement}
 */
function renderDeferredTableSummaryRow(columns) {
  const result = processTableSummaries(columns);
  if (!(result instanceof Promise)) {
    return renderTableSummaryRow(result.map((summary, index) => ({
      ...summary,
      label: columns[index]?.label ?? '',
      compact: columns[index]?.compact === true,
      unit: columns[index]?.unit ?? null
    })));
  }
  return renderReactiveTableSummaryRow(columns, result);
}

/**
 * Enables click-to-sort on column headers, cycling ascending then descending.
 *
 * @param {HTMLElement} region
 * @param {HTMLTableRowElement[]} [sourceRows]
 */
function enableTableSort(region, sourceRows) {
  const body = region.querySelector('tbody');
  if (!(body instanceof HTMLTableSectionElement)) return;
  const headers = [...region.querySelectorAll('th[aria-sort]')]
    .filter((header) => header instanceof HTMLTableCellElement);
  let revision = 0;

  /** @type {{ header: HTMLTableCellElement, columnIndex: number, direction: 'ascending' | 'descending' } | null} */
  let active = null;

  /**
   * Orders the loaded rows by the active column and resolves once applied.
   * @returns {Promise<void>}
   */
  const sortRows = () => new Promise((resolve) => {
    if (!active) { resolve(); return; }
    const { columnIndex, direction } = active;
    const requestRevision = ++revision;
    const rows = sourceRows ?? [...body.rows];
    const result = processRows(
      rows.map((row, index) => ({ index, value: cellSortKey(row, columnIndex) })),
      [{ op: 'arrange', by: [{ field: 'value', direction: direction === 'descending' ? 'desc' : 'asc' }] }]
    );
    applyProcessed(result, (processed) => {
      if (requestRevision !== revision) { resolve(); return; }
      const orderedRows = processed.map((item) => rows[Number(item.index)]).filter(Boolean);
      if (sourceRows) sourceRows.splice(0, sourceRows.length, ...orderedRows);
      for (const row of orderedRows) body.append(row);
      resolve();
    });
  });

  // Rows appended by a continuation load must join the active ordering rather
  // than trail the sorted rows while the header still reports a sort.
  region.addEventListener('table-rows-appended', (event) => {
    if (!active) return;
    const pending = /** @type {CustomEvent<{ pending: Promise<void>[] }>} */ (event).detail?.pending;
    if (Array.isArray(pending)) pending.push(sortRows());
  });

  for (const header of headers) {
    const control = header.querySelector('[data-table-sort]');
    if (!(control instanceof HTMLButtonElement)) continue;
    const columnIndex = Number(control.dataset.tableSort);
    control.addEventListener('click', () => {
      const direction = header.getAttribute('aria-sort') === 'ascending' ? 'descending' : 'ascending';
      for (const other of headers) other.setAttribute('aria-sort', 'none');
      header.setAttribute('aria-sort', direction);
      active = { header, columnIndex, direction };
      void sortRows().then(() => {
        region.dispatchEvent(new Event('table-sorted'));
      });
    });
  }
}

/**
 * @param {HTMLTableRowElement} row
 * @param {number} columnIndex
 * @returns {string} The raw sort value when present, otherwise the displayed text.
 */
function cellSortKey(row, columnIndex) {
  const cell = row.cells[columnIndex];
  const sortValue = cell?.dataset.sortValue?.trim();
  return sortValue || (cell?.textContent?.trim() ?? '');
}

/**
 * @param {string} left
 * @param {string} right
 * @returns {number}
 */
/**
 * @param {HTMLElement} region
 * @param {{ filterId?: string, colSpan: number, lazyList: boolean, pageSize: number, resultNoun?: string, resultNounPlural?: string, facetLookupHorizon: number, continuation?: TableContinuation }} options
 * @param {HTMLTableRowElement[]} rows
 */
function enableTableFilter(region, options, rows) {
  const input = region.querySelector('[data-table-filter]');
  const output = region.querySelector('.table-filter-result');
  const more = region.querySelector('[data-table-more]');
  const body = region.querySelector('tbody');
  const scroll = region.querySelector('.table-scroll');
  const facets = [...region.querySelectorAll('[data-table-facet]')]
   .filter((facet) => facet instanceof HTMLSelectElement);
  if (
   !(input instanceof HTMLInputElement)
   || !(output instanceof HTMLOutputElement)
   || !(more instanceof HTMLButtonElement)
   || !(body instanceof HTMLTableSectionElement)
  ) return;

  const window = region.ownerDocument.defaultView;
  const hash = window?.location.hash ?? '';
  const hashQueryIndex = hash.indexOf('?');
  const parameters = new URLSearchParams(hashQueryIndex === -1 ? '' : hash.slice(hashQueryIndex + 1));
  /** @param {string} name */
  const parameterName = (name) => options.filterId ? `${options.filterId}.${name}` : null;
  const queryParameter = parameterName('q');
  if (queryParameter) input.value = parameters.get(queryParameter) ?? '';
  for (const facet of facets) {
   const facetParameter = parameterName(facet.dataset.tableFacet ?? '');
   const value = facetParameter ? parameters.get(facetParameter) : null;
   if (value && [...facet.options].some((option) => option.value === value)) {
     facet.value = value;
   }
  }
  const refreshFacets = () => {
    for (const facet of facets) {
      const selected = facet.value;
      const allOption = facet.options[0];
      const columnIndex = Number(facet.dataset.tableColumnIndex);
      if (!allOption || !Number.isInteger(columnIndex)) continue;
      facet.replaceChildren(
        allOption,
        ...getFacetValues(rows, columnIndex, options.facetLookupHorizon).map((value) => h('option', { value }, value))
      );
      facet.value = [...facet.options].some((option) => option.value === selected) ? selected : '';
    }
  };

  // A filter that matches no loaded row would otherwise leave an empty body
  // with no explanation; this owned row states the outcome in the table.
  const noMatchRow = /** @type {HTMLTableRowElement} */ (renderEmptyTableRow(options.colSpan, 'No rows match the current filter.'));
  /** @param {number} matched */
  const syncNoMatchRow = (matched) => {
    if (matched > 0 || rows.length === 0) {
      noMatchRow.remove();
      return;
    }
    const cell = noMatchRow.cells[0];
    if (cell) {
      cell.textContent = continuationToken
        ? 'No loaded rows match the current filter; load more rows to search further.'
        : 'No rows match the current filter.';
    }
    if (noMatchRow.parentNode !== body) body.append(noMatchRow);
  };

  let limit = options.pageSize;
  let revision = 0;
  let lazyWindowStart = 0;
  let lazyMatchedRows = /** @type {HTMLTableRowElement[]} */ ([]);
  let lazyShown = 0;
  let continuationToken = options.continuation?.token;
  /** @param {number} count */
  const noteLoadedRows = (count) => {
    const recorded = Number(region.getAttribute(RESTORE_COUNT_ATTRIBUTE)) || 0;
    region.setAttribute(RESTORE_COUNT_ATTRIBUTE, String(Math.max(recorded, count)));
  };

  // `more`'s busy/label/error-flag state and the filter result readout are
  // this control's entire visible result/continuation-load state; the
  // effects below are the only places that write them onto the owned `more`
  // and `output` nodes, matching the `createCopyControl`/
  // `reset-dashboard-control.js` state/effect/createFactoryScope shape for
  // owned interactive DOM driven by an async flow.
  const continuationScope = createFactoryScope();
  continuationScope.bind(region);
  const continuationBusy = state(false);
  const continuationLoadFailed = state(false);
  const moreHidden = state(more.hidden);
  const resultText = state(output.textContent ?? '');
  effect(() => {
    more.disabled = continuationBusy.get();
    more.textContent = continuationLoadFailed.get()
      ? 'Retry loading rows'
      : options.lazyList ? 'Load more rows' : 'Show all rows';
    if (continuationLoadFailed.get()) more.dataset.loadError = '';
    else delete more.dataset.loadError;
  }, { signal: continuationScope.signal });
  effect(() => {
    more.hidden = moreHidden.get();
  }, { signal: continuationScope.signal });
  effect(() => {
    output.textContent = resultText.get();
  }, { signal: continuationScope.signal });
  /**
   * @param {HTMLTableRowElement[]} matchedRows
   * @param {number} shown
   * @param {boolean} reset
   * @param {number} [requestedStart]
   */
  const renderLazyWindow = (matchedRows, shown, reset, requestedStart) => {
    const windowSize = options.pageSize * 2;
    const lastWindowStart = Math.max(0, shown - windowSize);
    const windowStart = reset
      ? 0
      : Math.min(requestedStart ?? lastWindowStart, lastWindowStart);
    const nextRows = matchedRows.slice(windowStart, Math.min(shown, windowStart + windowSize));
    const anchor = reset ? null : nextRows.find((row) => row.parentNode === body);
    const anchorTop = anchor?.getBoundingClientRect().top ?? null;

    const nextRowSet = new Set(nextRows);
    for (const row of rows) row.hidden = !nextRowSet.has(row);
    body.replaceChildren(...nextRows);
    lazyWindowStart = windowStart;
    lazyMatchedRows = matchedRows;
    lazyShown = shown;

    if (anchor && anchorTop !== null && scroll instanceof HTMLElement) {
      scroll.scrollTop += anchor.getBoundingClientRect().top - anchorTop;
    }
  };

  const apply = (reset = false) => {
   if (reset) {
     limit = options.pageSize;
     if (options.lazyList && scroll instanceof HTMLElement) scroll.scrollTop = 0;
   }
   region.classList.toggle('table-region-expanded', !Number.isFinite(limit));
   const query = input.value.trim().toLocaleLowerCase('en');
   const requestRevision = ++revision;
   const predicates = facets
     .filter((facet) => facet.value !== '')
     .map((facet) => ({ field: `column-${facet.dataset.tableColumnIndex}`, equals: facet.value }));
   const result = processRows(
     rows.map((row, index) => ({
       index,
       search: row.textContent ?? '',
       ...Object.fromEntries([...row.cells].map((cell, columnIndex) => [`column-${columnIndex}`, cell.textContent?.trim() ?? '']))
     })),
     [{ op: 'filter', search: { fields: ['search'], query }, predicates }]
   );
   applyProcessed(result, (processed) => {
     if (requestRevision !== revision) return;
     const matchedIndexes = new Set(processed.map((item) => Number(item.index)));
     let shown = 0;
     if (options.lazyList) {
       const matchedRows = processed.map((item) => rows[Number(item.index)]).filter(Boolean);
       shown = Math.min(matchedRows.length, limit);
       renderLazyWindow(matchedRows, shown, reset);
     } else {
       for (const [index, row] of rows.entries()) {
         const visible = matchedIndexes.has(index) && shown < limit;
         row.hidden = !visible;
         if (visible) shown += 1;
       }
     }
     syncNoMatchRow(processed.length);
     const unfiltered = query === '' && predicates.length === 0;
     const continuationTotal = options.continuation?.totalRows;
     const total = unfiltered && typeof continuationTotal === 'number' && Number.isSafeInteger(continuationTotal)
       ? continuationTotal
       : processed.length;
     // Search and facet filters only see rows already loaded; while a continuation
     // remains, a filtered count must not claim to cover the complete result set.
     const filteredLoadedOnly = !unfiltered && Boolean(continuationToken);
     // Column sorting orders only the rows already loaded; while a continuation
     // remains, the readout must say so rather than imply a global ordering.
     const sortedLoadedOnly = Boolean(continuationToken)
       && region.querySelector('th[aria-sort="ascending"], th[aria-sort="descending"]') !== null;
     resultText.set(formatResultCount(shown, total, options.resultNoun, options.resultNounPlural, filteredLoadedOnly, sortedLoadedOnly));
     moreHidden.set(!continuationToken && shown >= processed.length);
   });
  };

  const syncUrl = () => {
   if (!window || !options.filterId || !['http:', 'https:'].includes(window.location.protocol)) return;
   const currentHash = window.location.hash;
   const queryIndex = currentHash.indexOf('?');
   const route = queryIndex === -1 ? currentHash : currentHash.slice(0, queryIndex);
   const currentParameters = new URLSearchParams(queryIndex === -1 ? '' : currentHash.slice(queryIndex + 1));
   const values = [
     ['q', input.value.trim()],
     ...facets.map((facet) => [facet.dataset.tableFacet ?? '', facet.value])
   ];
   for (const [name, value] of values) {
     const key = parameterName(name);
     if (!key) continue;
     if (value) currentParameters.set(key, value);
     else currentParameters.delete(key);
   }
   const query = currentParameters.toString();
   window.history.replaceState(
     null,
     '',
     `${window.location.pathname}${window.location.search}${route || '#'}${query ? `?${query}` : ''}`
   );
  };

  for (const control of [input, ...facets]) {
   control.addEventListener('input', () => {
     syncUrl();
     apply(true);
   });
  }
  /**
   * Loads the page after `token`. Live ingestion can change the database
   * between pages, which fails the continuation closed; the rows read so far
   * then describe an older revision, so restart from the first page at the
   * current revision and replace them rather than leave Retry stuck on a
   * token that can never succeed. Pages are replayed until the table is as
   * deep as the user had loaded it, so continuous ingestion cannot reset
   * paging to the first pages on every Load more.
   * @param {TableContinuation} continuation
   * @param {string} token
   * @returns {Promise<TableContinuationPage>}
   */
  const loadNextPage = async (continuation, token) => {
    let restarts = 0;
    let requested = token;
    // Rows the user had loaded before the first stale rejection; zero until a
    // restart replaces them.
    let depth = 0;
    for (;;) {
      try {
        const page = await continuation.load(requested);
        if (depth === 0 || !page.continuationToken || rows.length + page.rows.length > depth) return page;
        // Still shallower than before the restart: keep the replayed page and
        // continue, so the page finally appended extends what the user had.
        rows.push(...page.rows);
        if (!options.lazyList) body.append(...page.rows);
        continuationToken = page.continuationToken;
        requested = page.continuationToken;
      } catch (error) {
        if (continuationScope.signal.aborted || !continuation.restart || !isStaleContinuationError(error)
            || restarts >= MAX_CONTINUATION_RESTARTS) throw error;
        restarts += 1;
        debugTableRegion({ event: 'continuation-load', filterId: options.filterId, outcome: 'restarting', restarts });
        depth = Math.max(depth, rows.length);
        const first = await continuation.restart();
        if (continuationScope.signal.aborted) throw error;
        for (const row of rows.splice(0, rows.length, ...first.rows)) row.remove();
        if (!options.lazyList) body.append(...first.rows);
        continuationToken = first.continuationToken;
        if (!first.continuationToken) return { rows: [], continuationToken: undefined };
        requested = first.continuationToken;
      }
    }
  };
  const loadMore = async () => {
   if (continuationBusy.get()) return;
   if (continuationToken && options.continuation) {
     // Disabling the control while rows load blurs it; return keyboard focus
     // to it afterwards so the user can keep paging without re-tabbing.
     const restoreFocus = more.ownerDocument.activeElement === more;
     const settle = () => {
       if (restoreFocus && more.isConnected && !more.hidden && !more.disabled) more.focus();
     };
     continuationBusy.set(true);
     debugTableRegion({ event: 'continuation-load', filterId: options.filterId, outcome: 'requested' });
     try {
       const next = await loadNextPage(options.continuation, continuationToken);
       if (continuationScope.signal.aborted) return;
       rows.push(...next.rows);
       const pendingOrdering = /** @type {Promise<void>[]} */ ([]);
       region.dispatchEvent(new CustomEvent('table-rows-appended', { detail: { pending: pendingOrdering } }));
       if (pendingOrdering.length > 0) {
         await Promise.all(pendingOrdering);
         if (continuationScope.signal.aborted) return;
       }
       refreshFacets();
       continuationToken = next.continuationToken;
       noteLoadedRows(rows.length);
       continuationLoadFailed.set(false);
       debugTableRegion({
         event: 'continuation-load',
         filterId: options.filterId,
         outcome: 'succeeded',
         loadedCount: next.rows.length,
         hasMore: Boolean(next.continuationToken)
       });
     } catch (error) {
       if (continuationScope.signal.aborted) return;
       continuationLoadFailed.set(true);
       debugTableRegion({
         event: 'continuation-load',
         filterId: options.filterId,
         outcome: 'failed',
         errorName: error instanceof Error ? error.name : 'unknown'
       });
       return;
     } finally {
       if (!continuationScope.signal.aborted) {
         continuationBusy.set(false);
         settle();
       }
     }
     limit = options.lazyList ? limit + options.pageSize : Number.POSITIVE_INFINITY;
     apply();
     settle();
     return;
   }
   limit = options.lazyList ? limit + options.pageSize : Number.POSITIVE_INFINITY;
   apply();
  };
 more.addEventListener('click', () => void loadMore());
 if (options.continuation) {
   restorers.set(region, async (count) => {
     while (!continuationScope.signal.aborted && continuationToken && rows.length < count) {
       const previous = rows.length;
       await loadMore();
       if (rows.length <= previous) break;
     }
     return rows.length;
   });
   continuationScope.signal.addEventListener('abort', () => restorers.delete(region), { once: true });
 }
 region.addEventListener('table-sorted', () => apply(true));
 apply();
 const Observer = region.ownerDocument.defaultView?.IntersectionObserver;
 if (options.lazyList) {
  scroll?.addEventListener('scroll', () => {
    if (!(scroll instanceof HTMLElement) || scroll.scrollHeight <= scroll.clientHeight) return;
    const windowSize = options.pageSize * 2;
    if (scroll.scrollTop <= 1 && lazyWindowStart > 0) {
      renderLazyWindow(lazyMatchedRows, lazyShown, false, Math.max(0, lazyWindowStart - options.pageSize));
    } else if (
      scroll.scrollTop + scroll.clientHeight >= scroll.scrollHeight - 1
      && lazyWindowStart + windowSize < lazyShown
    ) {
      renderLazyWindow(lazyMatchedRows, lazyShown, false, lazyWindowStart + options.pageSize);
    }
  });
  observeLoadMoreBoundary(Observer, more, () => {
    if (!more.hidden) void loadMore();
  }, { root: region.querySelector('.table-scroll'), rootMargin: '200px 0px' });
 }
}

/**
 * Handles the synchronous fallback and asynchronous worker result uniformly.
 * @param {Array<Record<string, unknown>>|Promise<Array<Record<string, unknown>>>} result
 * @param {(rows: Array<Record<string, unknown>>) => void} apply
 */
function applyProcessed(result, apply) {
  if (result instanceof Promise) {
   result.then(apply).catch((/** @type {Error} */ error) => {
     debugTableRegion({ event: 'row-operations-failed', reason: error?.message ?? String(error) });
   });
  } else {
   apply(result);
  }
}

/**
 * @param {number} shown
 * @param {number} matched
 * @returns {string}
 * @param {string} [noun]
 * @param {string} [pluralNoun]
 * @param {boolean} [loadedOnly] The matches cover only rows loaded so far; more remain unloaded.
 * @param {boolean} [sortedLoadedOnly] The active column sort orders only the loaded rows.
 */
function formatResultCount(shown, matched, noun = 'result', pluralNoun = `${noun}s`, loadedOnly = false, sortedLoadedOnly = false) {
  const sortNote = sortedLoadedOnly ? '; sorted within loaded rows, load more to order the rest' : '';
  if (loadedOnly) return `Showing ${formatCount(shown)} of ${formatCount(matched)} loaded ${matched === 1 ? noun : pluralNoun}, more not yet loaded${sortNote}`;
  return `Showing ${formatCount(shown)} of ${formatCount(matched)} ${matched === 1 ? noun : pluralNoun}${sortNote}`;
}

/**
 * @param {unknown} bodyRows
 * @param {TableFilterField[]} filterFields
 * @param {number} rowCount
 * @param {number} lookupHorizon
 * @returns {Array<TableFilterField & { values: string[] }>}
 */
function getTableFacets(bodyRows, filterFields, rowCount, lookupHorizon) {
  if (!Array.isArray(bodyRows)) return [];
  return filterFields.flatMap((field) => {
   const values = getFacetValues(bodyRows, field.columnIndex, lookupHorizon);
   return ((values.length > 1 && values.length < rowCount && values.length <= 10) || (field.always && values.length > 0))
     ? [{ ...field, values }]
     : [];
  });
}

/**
 * @param {HTMLTableRowElement[]} rows
 * @param {number} columnIndex
 * @param {number} [lookupHorizon]
 * @returns {string[]}
 */
function getFacetValues(rows, columnIndex, lookupHorizon = Number.POSITIVE_INFINITY) {
  return [...new Set(rows
    .slice(0, lookupHorizon)
    .map((row) => row.cells[columnIndex]?.textContent?.trim() ?? '')
    .filter(Boolean))]
    .sort((left, right) => left.localeCompare(right));
}

/**
 * @param {unknown} bodyRows
 * @returns {number}
 */
function getBodyRowCount(bodyRows) {
  if (Array.isArray(bodyRows)) {
    return bodyRows.length;
  }
  if (typeof bodyRows === 'object' && bodyRows !== null && 'items' in bodyRows) {
    const keyedBodyRows = /** @type {{ items?: unknown[] }} */ (bodyRows);
    return Array.isArray(keyedBodyRows.items) ? keyedBodyRows.items.length : 0;
  }
  if (typeof bodyRows === 'object' && bodyRows !== null && 'length' in bodyRows) {
    const collection = /** @type {{ length?: number }} */ (bodyRows);
    return typeof collection.length === 'number' ? collection.length : 0;
  }
  return bodyRows ? 1 : 0;
}
