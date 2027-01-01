// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { renderTableRegion, restoreTableRegionPagination } from '../../src/components/table-region.js';
import { DataRequestWorker } from '../data-request-worker.js';
import { h } from '../../src/dom.js';

describe('renderTableRegion', () => {
  beforeEach(() => {
    vi.stubGlobal('Worker', DataRequestWorker);
  });

  it('renders headers and provided body rows', () => {
    const rendered = renderTableRegion({
      tableClassName: 'runs-table',
      emptyMessage: 'No runs available.',
      colSpan: 2,
      headCells: ['Run', 'Status'],
      bodyRows: [
        h('tr', null, h('td', null, '1001'), h('td', null, 'completed'))
      ]
    });

    expect(rendered.querySelectorAll('thead th')).toHaveLength(2);
    expect(rendered.querySelector('thead')?.textContent).toContain('Run');
    expect(rendered.querySelector('tbody')?.textContent).toContain('1001');
    expect(rendered.className).toBe('table-region');
  });

  it('adds reusable data summaries to the table header', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No rows available.',
      colSpan: 2,
      headCells: ['Status', 'Score'],
      summaryColumns: [
        { label: 'Status', type: 'nominal', values: ['open', 'open', 'closed'] },
        { label: 'Score', type: 'quantitative', values: [1, 2, 3] }
      ],
      bodyRows: [
        h('tr', null, h('td', null, 'open'), h('td', null, '1'))
      ]
    });

    expect(rendered.querySelectorAll('thead tr')).toHaveLength(2);
    await vi.waitFor(() => expect(rendered.querySelector('.table-summary-categories')?.textContent).toContain('open66.7%'));
    expect(rendered.querySelector('.table-summary-histogram')).not.toBeNull();
  });

  it('renders the empty row when no body rows are provided', () => {
    const rendered = renderTableRegion({
      tableClassName: 'findings-table',
      emptyMessage: 'No findings available.',
      colSpan: 3,
      headCells: ['Summary', 'Severity', 'Status'],
      bodyRows: []
    });

    const emptyCell = rendered.querySelector('tbody td');
    expect(emptyCell?.getAttribute('colspan')).toBe('3');
    expect(emptyCell?.textContent).toBe('No findings available.');
  });

  it('renders an accessible empty-state action button when provided', () => {
    const onActivate = vi.fn();
    const rendered = renderTableRegion({
      tableClassName: 'runs-table',
      emptyMessage: 'No runs observed. 0 rows match the current time window filter.',
      emptyAction: { label: 'Clear time filter', onActivate },
      colSpan: 2,
      headCells: ['Run', 'Status'],
      bodyRows: []
    });

    const emptyCell = rendered.querySelector('tbody td');
    expect(emptyCell?.getAttribute('aria-live')).toBe('polite');
    expect(emptyCell?.textContent).toBe('No runs observed. 0 rows match the current time window filter.Clear time filter');
    const button = /** @type {HTMLButtonElement} */ (emptyCell?.querySelector('button.table-empty-action'));
    expect(button?.type).toBe('button');
    button?.click();
    expect(onActivate).toHaveBeenCalledTimes(1);
  });

  it('preserves the custom table view data attribute', () => {
    const table = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No rows available.',
      colSpan: 1,
      headCells: ['Column'],
      bodyRows: []
    });

    expect(table.querySelector('table')?.getAttribute('data-custom-view-mark')).toBe('table');
  });

  it('accepts keyed-list descriptors as populated body rows', async () => {
    const { keyed } = await import('../../src/dom.js');
    const rendered = renderTableRegion({
      tableClassName: 'evals-definitions-table',
      emptyMessage: 'No eval definitions available.',
      colSpan: 2,
      headCells: ['Eval', 'Results'],
      bodyRows: keyed(
        [{ key: 'release-risk' }],
        /** @param {unknown} item */
        (item) => {
          const keyedItem = /** @type {{ key: string }} */ (item);
          return h('tr', { 'data-key': keyedItem.key }, h('td', null, keyedItem.key), h('td', null, 'YES: 1'));
        },
        /** @param {unknown} item */
        (item) => /** @type {{ key: string }} */ (item).key
      )
    });

    expect(rendered.querySelectorAll('tbody tr')).toHaveLength(1);
    expect(rendered.querySelector('tbody')?.textContent).toContain('release-risk');
    expect(rendered.querySelector('tbody')?.textContent).not.toContain('No eval definitions available.');
  });

  it('filters rows and announces the visible result count', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 2,
      headCells: ['Repository', 'Status'],
      filterLabel: 'Filter recent runs',
      bodyRows: [
        h('tr', null, h('td', null, 'alpha'), h('td', null, 'success')),
        h('tr', null, h('td', null, 'bravo'), h('td', null, 'failure'))
      ]
    });

    const input = /** @type {HTMLInputElement} */ (rendered.querySelector('[data-table-filter]'));
    const rows = [...rendered.querySelectorAll('tbody tr')];
    expect(input.closest('label')?.textContent).toBe('Filter recent runs');
    expect(input.closest('label')?.querySelector('span')?.classList.contains('sr-only')).toBe(true);
    await vi.waitFor(() => expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 2 of 2 results'));

    input.value = 'failure';
    input.dispatchEvent(new Event('input'));

    await vi.waitFor(() => expect(rows.map((row) => row.hasAttribute('hidden'))).toEqual([true, false]));
    expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 1 of 1 result');
  });

  it('explains a filter that matches no rows and clears the message when matches return', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 2,
      headCells: ['Repository', 'Status'],
      filterLabel: 'Filter recent runs',
      lazyList: true,
      bodyRows: [
        h('tr', null, h('td', null, 'alpha'), h('td', null, 'success')),
        h('tr', null, h('td', null, 'bravo'), h('td', null, 'failure'))
      ]
    });
    const input = /** @type {HTMLInputElement} */ (rendered.querySelector('[data-table-filter]'));
    const body = /** @type {HTMLTableSectionElement} */ (rendered.querySelector('tbody'));
    await vi.waitFor(() => expect(body.rows).toHaveLength(2));

    input.value = 'zzzz';
    input.dispatchEvent(new Event('input'));
    await vi.waitFor(() => expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 0 of 0 results'));
    expect(body.rows).toHaveLength(1);
    expect(body.rows[0]?.textContent).toBe('No rows match the current filter.');
    expect(body.rows[0]?.cells[0]?.getAttribute('colspan')).toBe('2');

    input.value = 'bravo';
    input.dispatchEvent(new Event('input'));
    await vi.waitFor(() => expect(body.rows[0]?.textContent).toBe('bravofailure'));
    expect(body.rows).toHaveLength(1);
  });

  it('says more rows may match while a no-match filter has an unloaded continuation', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      filterLabel: 'Filter runs',
      lazyList: true,
      continuation: { token: 'next', totalRows: 9, load: async () => ({ rows: [], continuationToken: undefined }) },
      bodyRows: [h('tr', null, h('td', null, 'alpha'))]
    });
    const input = /** @type {HTMLInputElement} */ (rendered.querySelector('[data-table-filter]'));
    input.value = 'zzzz';
    input.dispatchEvent(new Event('input'));
    await vi.waitFor(() => expect(rendered.querySelector('tbody')?.textContent)
      .toBe('No loaded rows match the current filter; load more rows to search further.'));
  });

  it('renders facets as field headers and restores hash URL state', async () => {
    window.history.replaceState(null, '', '/#page-workflows?workflow-catalog.mode=live');
    const rows = Array.from({ length: 60 }, (_, index) => h(
      'tr',
      null,
      h('td', null, `workflow-${index + 1}`),
      h('td', null, index % 2 === 0 ? 'review' : 'live')
    ));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No workflows.',
      colSpan: 2,
      headCells: ['Workflow', 'Mode'],
      bodyRows: rows,
      filterLabel: 'Filter workflows',
      filterId: 'workflow-catalog',
      filterFields: [{ key: 'mode', label: 'Mode', columnIndex: 1 }]
    });

    document.body.append(rendered);

    const mode = /** @type {HTMLSelectElement} */ (rendered.querySelector('[data-table-facet="mode"]'));
    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    expect(mode.closest('th')).not.toBeNull();
    expect(mode.getAttribute('aria-label')).toBe('Filter by Mode');
    expect([...mode.options].map((option) => option.textContent)).toEqual(['Mode', 'live', 'review']);
    expect(mode.value).toBe('live');
    expect(more.textContent).toBe('Show all rows');
    await vi.waitFor(() => expect(rows.filter((row) => !row.hidden)).toHaveLength(25));
    expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 25 of 30 results');
    expect(rendered.querySelector('.table-filter')?.querySelector('select')).toBeNull();

    more.click();
    await vi.waitFor(() => expect(rows.filter((row) => !row.hidden)).toHaveLength(30));
    expect(more.hidden).toBe(true);
    expect(rendered.classList.contains('table-region-expanded')).toBe(true);

    mode.value = 'review';
    mode.dispatchEvent(new Event('input'));
    await vi.waitFor(() => expect(rows.filter((row) => !row.hidden)).toHaveLength(25));
    expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 25 of 30 results');
    expect(rendered.classList.contains('table-region-expanded')).toBe(false);
    expect(window.location.hash).toBe('#page-workflows?workflow-catalog.mode=review');
    expect(window.location.search).toBe('');

    window.history.replaceState(null, '', '/');
  });

  it('supports report-style filter labels, placeholders, and always-visible facets', () => {
    const rendered = renderTableRegion({
      tableClassName: 'dispatch-table',
      emptyMessage: 'No dispatches.',
      colSpan: 2,
      headCells: ['Campaign', 'Status'],
      bodyRows: [
        h('tr', null, h('td', null, 'Dependabot'), h('td', null, 'success')),
        h('tr', null, h('td', null, 'Dependabot'), h('td', null, 'failure'))
      ],
      filterLabel: 'Search dispatches',
      filterPlaceholder: 'Run, campaign, worker, status, or repository',
      filterFields: [{ key: 'campaign', label: 'Campaign', allLabel: 'All campaigns', columnIndex: 0, always: true }],
      resultNoun: 'dispatch',
      resultNounPlural: 'dispatches'
    });

    expect(rendered.querySelector('input')?.getAttribute('placeholder')).toBe('Run, campaign, worker, status, or repository');
    expect([...rendered.querySelectorAll('select option')].map((option) => option.textContent)).toEqual(['Campaign', 'Dependabot']);
    expect(rendered.querySelector('output')?.textContent).toBe('Showing 2 of 2 dispatches');
  });

  it('constrains height with an inner scroll container', () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      filterLabel: 'Filter runs',
      bodyRows: [h('tr', null, h('td', null, '1001'))]
    });

    const scroll = rendered.querySelector('.table-scroll');
    expect(scroll?.getAttribute('role')).toBe('region');
    expect(scroll?.getAttribute('aria-label')).toBe('Filter runs: controls and results');
    expect(scroll?.getAttribute('tabindex')).toBe('0');
    expect(scroll?.querySelector('table')).toBeTruthy();
    expect(scroll?.querySelector(':scope > .table-filter')).toBeTruthy();
    expect([...rendered.children].some((child) => child.classList.contains('table-filter'))).toBe(false);
  });

  it('sorts rows numerically and temporally when a column header is activated', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 2,
      headCells: ['Run', 'Started at'],
      filterLabel: 'Filter runs',
      bodyRows: [
        h('tr', null, h('td', null, '9'), h('td', null, '2026-08-27T10:00:00Z')),
        h('tr', null, h('td', null, '10'), h('td', null, '2026-08-29T10:00:00Z')),
        h('tr', null, h('td', null, '2'), h('td', null, '2026-08-28T10:00:00Z'))
      ]
    });

    const headers = [...rendered.querySelectorAll('th[aria-sort]')];
    const runSort = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-sort="0"]'));
    const startedSort = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-sort="1"]'));
    const runValues = () => [...rendered.querySelectorAll('tbody tr')]
      .map((row) => /** @type {HTMLTableRowElement} */ (row).cells[0]?.textContent);

    runSort.click();
    await vi.waitFor(() => expect(runValues()).toEqual(['2', '9', '10']));
    expect(headers[0]?.getAttribute('aria-sort')).toBe('ascending');

    runSort.click();
    await vi.waitFor(() => expect(runValues()).toEqual(['10', '9', '2']));
    expect(headers[0]?.getAttribute('aria-sort')).toBe('descending');

    startedSort.click();
    await vi.waitFor(() => expect(runValues()).toEqual(['9', '2', '10']));
    expect(headers[0]?.getAttribute('aria-sort')).toBe('none');
    expect(headers[1]?.getAttribute('aria-sort')).toBe('ascending');
  });

  it('sorts matching relative-time labels by their complete timestamps', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 2,
      headCells: ['Run', 'Created'],
      filterLabel: 'Filter runs',
      bodyRows: [
        h('tr', null, h('td', null, 'newer'), h('td', { 'data-sort-value': '2026-09-15T17:46:45Z' }, '33 minutes ago')),
        h('tr', null, h('td', null, 'older'), h('td', { 'data-sort-value': '2026-09-15T17:46:01Z' }, '33 minutes ago'))
      ]
    });

    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-sort="1"]')).click();

    await vi.waitFor(() => expect([...rendered.querySelectorAll('tbody tr')].map((row) => (
      /** @type {HTMLTableRowElement} */ (row).cells[0]?.textContent
    ))).toEqual(['older', 'newer']));
  });

  it('falls back to visible text when the underlying sort value is empty', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      filterLabel: 'Filter runs',
      bodyRows: [
        h('tr', null, h('td', { 'data-sort-value': ' ' }, '2')),
        h('tr', null, h('td', { 'data-sort-value': '' }, '1'))
      ]
    });

    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-sort="0"]')).click();

    await vi.waitFor(() => expect([...rendered.querySelectorAll('tbody tr')].map((row) => row.textContent)).toEqual(['1', '2']));
  });

  it('keeps pagination consistent after sorting', async () => {
    const rows = Array.from({ length: 30 }, (_, index) => h(
      'tr',
      null,
      h('td', null, String(index + 1))
    ));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      bodyRows: rows,
      filterLabel: 'Filter runs'
    });

    const runSort = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-sort="0"]'));
    runSort.click();
    runSort.click();

    const visibleRows = () => [...rendered.querySelectorAll('tbody tr')]
      .filter((row) => !(/** @type {HTMLTableRowElement} */ (row).hidden));
    await vi.waitFor(() => expect(visibleRows()).toHaveLength(25));
    expect(visibleRows()[0]?.textContent).toBe('30');
    expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 25 of 30 results');
  });

  it('reveals lazy-list table rows in bounded batches', async () => {
    const rows = Array.from({ length: 60 }, (_, index) => h(
      'tr',
      null,
      h('td', null, String(index + 1))
    ));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No repositories available.',
      colSpan: 1,
      headCells: ['Repository'],
      bodyRows: rows,
      filterLabel: 'Filter repositories',
      lazyList: true
    });

    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    expect(rendered.hasAttribute('data-lazy-list')).toBe(true);
    expect(more.textContent).toBe('Load more rows');
    await vi.waitFor(() => expect(rows.filter((row) => row.parentElement)).toHaveLength(25));

    more.click();
    await vi.waitFor(() => expect(rows.filter((row) => row.parentElement)).toHaveLength(50));
    expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 50 of 60 results');
  });

  it('limits lazy-list facet lookups to a bounded horizon', () => {
    const rows = Array.from({ length: 1_001 }, (_, index) => h(
      'tr',
      null,
      h('td', null, `repository-${index + 1}`),
      h('td', null, index === 1_000 ? 'outside-horizon' : index % 2 === 0 ? 'success' : 'failure')
    ));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No repositories available.',
      colSpan: 2,
      headCells: ['Repository', 'Status'],
      bodyRows: rows,
      filterLabel: 'Filter repositories',
      filterFields: [{ key: 'status', label: 'Status', columnIndex: 1, always: true }],
      lazyList: true
    });

    const status = /** @type {HTMLSelectElement} */ (rendered.querySelector('[data-table-facet="status"]'));
    expect([...status.options].map((option) => option.value)).toEqual(['', 'failure', 'success']);
  });

  it('loads lazy-list rows from a continuation token', async () => {
    const load = vi.fn(async () => ({
      rows: Array.from({ length: 5 }, (_, index) => h(
        'tr',
        null,
        h('td', null, String(index + 6)),
        h('td', null, index === 0 ? 'failure' : 'success')
      )).filter((row) => row instanceof HTMLTableRowElement),
      continuationToken: undefined
    }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 2,
      headCells: ['Run', 'Status'],
      bodyRows: Array.from({ length: 5 }, (_, index) => h(
        'tr',
        null,
        h('td', null, String(index + 1)),
        h('td', null, 'success')
      )),
      filterLabel: 'Filter runs',
      filterFields: [{ key: 'status', label: 'Status', columnIndex: 1, always: true }],
      lazyList: true,
      pageSize: 5,
      continuation: { token: 'next-page', totalRows: 10, load }
    });

    await vi.waitFor(() => expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 5 of 10 results'));
    const status = /** @type {HTMLSelectElement} */ (rendered.querySelector('[data-table-facet="status"]'));
    expect([...status.options].map((option) => option.value)).toEqual(['', 'success']);
    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]')).click();
    await vi.waitFor(() => expect(rendered.querySelectorAll('tbody > tr')).toHaveLength(10));

    expect(load).toHaveBeenCalledWith('next-page');
    expect([...status.options].map((option) => option.value)).toEqual(['', 'failure', 'success']);
    expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 10 of 10 results');
    expect(rendered.querySelector('[data-table-more]')?.hasAttribute('hidden')).toBe(true);
  });

  it('recomputes column summaries when a continuation appends rows', async () => {
    const summaryValues = ['open', 'open'];
    const load = vi.fn(async () => {
      summaryValues.push('closed', 'closed');
      return {
        rows: Array.from({ length: 2 }, () => h('tr', null, h('td', null, 'closed')))
          .filter((row) => row instanceof HTMLTableRowElement),
        continuationToken: undefined
      };
    });
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No rows available.',
      colSpan: 1,
      headCells: ['Status'],
      summaryColumns: [{ label: 'Status', type: 'nominal', values: summaryValues }],
      bodyRows: Array.from({ length: 2 }, () => h('tr', null, h('td', null, 'open'))),
      filterLabel: 'Filter rows',
      lazyList: true,
      pageSize: 2,
      continuation: { token: 'next-page', totalRows: 4, load }
    });

    await vi.waitFor(() => expect(rendered.querySelector('.table-summary-categories')?.textContent).toContain('open100%'));
    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]')).click();
    await vi.waitFor(() => expect(rendered.querySelector('.table-summary-categories')?.textContent).toContain('open50%'));
    expect(rendered.querySelector('.table-summary-categories')?.textContent).toContain('closed50%');
    expect(rendered.querySelectorAll('thead .table-summary-row')).toHaveLength(1);
  });

  it('keeps the active sort order when a continuation appends rows', async () => {
    const row = (/** @type {string} */ repo) => /** @type {HTMLTableRowElement} */ (h('tr', null, h('td', null, repo)));
    const load = vi.fn(async () => ({
      rows: [row('repo-1'), row('repo-4'), row('repo-2')],
      continuationToken: undefined
    }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Repository'],
      bodyRows: [row('repo-3'), row('repo-5'), row('repo-1')],
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 20,
      continuation: { token: 'next-page', totalRows: 6, load }
    });
    const order = () => [...rendered.querySelectorAll('tbody > tr')].map((item) => item.textContent);

    await vi.waitFor(() => expect(order()).toHaveLength(3));
    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-sort]')).click();
    await vi.waitFor(() => expect(order()).toEqual(['repo-1', 'repo-3', 'repo-5']));
    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]')).click();
    await vi.waitFor(() => expect(order()).toHaveLength(6));

    expect(order()).toEqual(['repo-1', 'repo-1', 'repo-2', 'repo-3', 'repo-4', 'repo-5']);
  });

  it('says a column sort covers loaded rows only while a continuation remains', async () => {
    const row = (/** @type {string} */ repo) => /** @type {HTMLTableRowElement} */ (h('tr', null, h('td', null, repo)));
    const load = vi.fn(async () => ({ rows: [row('repo-1')], continuationToken: undefined }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Repository'],
      bodyRows: [row('repo-3'), row('repo-2')],
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 20,
      continuation: { token: 'next-page', totalRows: 3, load }
    });
    const result = () => rendered.querySelector('.table-filter-result')?.textContent;

    await vi.waitFor(() => expect(result()).toBe('Showing 2 of 3 results'));
    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-sort]')).click();
    await vi.waitFor(() => expect(result())
      .toBe('Showing 2 of 3 results; sorted within loaded rows, load more to order the rest'));

    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]')).click();
    await vi.waitFor(() => expect(result()).toBe('Showing 3 of 3 results'));
  });

  it('labels a filtered count as loaded rows only while a continuation remains', async () => {
    const load = vi.fn(async () => ({
      rows: [h('tr', null, h('td', null, '6'), h('td', null, 'failure'))]
        .filter((row) => row instanceof HTMLTableRowElement),
      continuationToken: undefined
    }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 2,
      headCells: ['Run', 'Status'],
      bodyRows: Array.from({ length: 5 }, (_, index) => h(
        'tr',
        null,
        h('td', null, String(index + 1)),
        h('td', null, index === 0 ? 'failure' : 'success')
      )),
      filterLabel: 'Filter runs',
      filterFields: [{ key: 'status', label: 'Status', columnIndex: 1, always: true }],
      lazyList: true,
      pageSize: 5,
      continuation: { token: 'next-page', totalRows: 10, load }
    });
    const status = /** @type {HTMLSelectElement} */ (rendered.querySelector('[data-table-facet="status"]'));
    status.value = 'failure';
    status.dispatchEvent(new Event('input'));
    await vi.waitFor(() => expect(rendered.querySelector('.table-filter-result')?.textContent)
      .toBe('Showing 1 of 1 loaded result, more not yet loaded'));

    /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]')).click();
    await vi.waitFor(() => expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 2 of 2 results'));
  });

  it('returns keyboard focus to the load-more button after a continuation load', async () => {
    /** @type {HTMLButtonElement | undefined} */
    let moreButton;
    const load = vi.fn(async () => {
      // Browsers drop focus from a control that becomes disabled; jsdom does not.
      if (moreButton?.disabled) moreButton.blur();
      return {
        rows: Array.from({ length: 5 }, (_, index) => h('tr', null, h('td', null, String(index + 6))))
          .filter((row) => row instanceof HTMLTableRowElement),
        continuationToken: 'third-page'
      };
    });
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      bodyRows: Array.from({ length: 5 }, (_, index) => h('tr', null, h('td', null, String(index + 1)))),
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 5,
      continuation: { token: 'next-page', totalRows: 15, load }
    });
    document.body.append(rendered);

    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    moreButton = more;
    more.focus();
    more.click();
    await vi.waitFor(() => expect(load).toHaveBeenCalledTimes(1));
    await vi.waitFor(() => expect(more.disabled).toBe(false));
    await vi.waitFor(() => expect(document.activeElement).toBe(more));

    rendered.remove();
  });

  it('disables the load-more button while a continuation load is pending and flags a failed retry', async () => {
    /** @type {(reason: unknown) => void} */
    let resolveLoad = () => {};
    const load = vi.fn(() => new Promise((resolve, reject) => {
      resolveLoad = reject;
    }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      bodyRows: Array.from({ length: 5 }, (_, index) => h('tr', null, h('td', null, String(index + 1)))),
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 5,
      continuation: { token: 'next-page', totalRows: 10, load }
    });
    document.body.append(rendered);

    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    more.click();
    await vi.waitFor(() => expect(more.disabled).toBe(true));
    expect(more.dataset.loadError).toBeUndefined();

    resolveLoad(new Error('network error'));
    await vi.waitFor(() => expect(more.disabled).toBe(false));
    expect(more.dataset.loadError).toBe('');
    expect(more.textContent).toBe('Retry loading rows');

    rendered.remove();
  });

  it('restarts paging from the first page when a continuation fails closed as stale', async () => {
    const staleError = new Error('invalid or stale continuation token for "view:runs"');
    const load = vi.fn(async (/** @type {string} */ token) => {
      if (token === 'old-token') throw staleError;
      return {
        rows: /** @type {HTMLTableRowElement[]} */ ([h('tr', null, h('td', null, '8')), h('tr', null, h('td', null, '9'))]),
        continuationToken: undefined
      };
    });
    const restart = vi.fn(async () => ({
      rows: /** @type {HTMLTableRowElement[]} */ (Array.from({ length: 5 }, (_, index) => h('tr', null, h('td', null, String(index + 100))))),
      continuationToken: 'new-token'
    }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      bodyRows: Array.from({ length: 5 }, (_, index) => h('tr', null, h('td', null, String(index + 1)))),
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 50,
      continuation: { token: 'old-token', totalRows: 7, load, restart }
    });
    document.body.append(rendered);

    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    more.click();
    await vi.waitFor(() => expect(more.disabled).toBe(false));

    expect(restart).toHaveBeenCalledTimes(1);
    expect(load.mock.calls.map(([token]) => token)).toEqual(['old-token', 'new-token']);
    expect(more.dataset.loadError).toBeUndefined();
    const texts = [...rendered.querySelectorAll('tbody tr')].map((row) => row.textContent);
    expect(texts).toEqual(['100', '101', '102', '103', '104', '8', '9']);

    rendered.remove();
  });

  it('replays pages after a stale restart until the table is as deep as before', async () => {
    const makeRows = (/** @type {number} */ start, /** @type {number} */ count) => /** @type {HTMLTableRowElement[]} */ (
      Array.from({ length: count }, (_, index) => h('tr', null, h('td', null, String(start + index))))
    );
    const load = vi.fn(async (/** @type {string} */ token) => {
      if (token === 'old-token') throw new Error('invalid or stale continuation token for "view:runs"');
      if (token === 'new-token-1') return { rows: makeRows(105, 5), continuationToken: 'new-token-2' };
      if (token === 'new-token-2') return { rows: makeRows(110, 5), continuationToken: 'new-token-3' };
      return { rows: makeRows(115, 5), continuationToken: undefined };
    });
    const restart = vi.fn(async () => ({ rows: makeRows(100, 5), continuationToken: 'new-token-1' }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      // Two pages were already loaded when the revision changed.
      bodyRows: makeRows(1, 10),
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 50,
      continuation: { token: 'old-token', totalRows: 40, load, restart }
    });
    document.body.append(rendered);

    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    more.click();
    await vi.waitFor(() => expect(more.disabled).toBe(false));

    expect(restart).toHaveBeenCalledTimes(1);
    expect(load.mock.calls.map(([token]) => token)).toEqual(['old-token', 'new-token-1', 'new-token-2']);
    expect(more.dataset.loadError).toBeUndefined();
    const texts = [...rendered.querySelectorAll('tbody tr')].map((row) => row.textContent);
    // Depth is restored to the 10 rows the user had, plus the new page.
    expect(texts).toEqual(Array.from({ length: 15 }, (_, index) => String(100 + index)));

    rendered.remove();
  });

  it('keeps the retry state when a stale continuation cannot be restarted', async () => {
    const load = vi.fn(async () => {
      throw new Error('invalid or stale continuation token for "view:runs"');
    });
    const restart = vi.fn(async () => ({
      rows: /** @type {HTMLTableRowElement[]} */ ([h('tr', null, h('td', null, '100'))]),
      continuationToken: 'new-token'
    }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      bodyRows: [h('tr', null, h('td', null, '1'))],
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 5,
      continuation: { token: 'old-token', totalRows: 10, load, restart }
    });
    document.body.append(rendered);

    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    more.click();
    await vi.waitFor(() => expect(more.dataset.loadError).toBe(''));
    expect(restart).toHaveBeenCalledTimes(3);
    expect(more.textContent).toBe('Retry loading rows');

    rendered.remove();
  });

  it('ignores a continuation load that resolves after the table region is removed', async () => {
    /** @type {(value: { rows: HTMLTableRowElement[], continuationToken?: string }) => void} */
    let resolveLoad = () => {};
    const load = vi.fn(() => new Promise((resolve) => {
      resolveLoad = resolve;
    }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No runs available.',
      colSpan: 1,
      headCells: ['Run'],
      bodyRows: Array.from({ length: 5 }, (_, index) => h('tr', null, h('td', null, String(index + 1)))),
      filterLabel: 'Filter runs',
      lazyList: true,
      pageSize: 5,
      continuation: { token: 'next-page', totalRows: 10, load }
    });
    document.body.append(rendered);

    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    more.click();
    await vi.waitFor(() => expect(load).toHaveBeenCalled());
    rendered.remove();

    expect(() => {
      resolveLoad({
        rows: Array.from({ length: 5 }, (_, index) => h('tr', null, h('td', null, String(index + 6))))
          .filter((row) => row instanceof HTMLTableRowElement),
        continuationToken: undefined
      });
    }).not.toThrow();
    await Promise.resolve();
    await Promise.resolve();
    expect(more.disabled).toBe(true);
    expect(rendered.querySelectorAll('tbody > tr')).toHaveLength(5);
  });

  it('unloads lazy-list prefix rows without moving the retained rows', async () => {
    const rows = Array.from({ length: 100 }, (_, index) => h(
      'tr',
      null,
      h('td', null, String(index + 1))
    ));
    for (const row of rows) {
      vi.spyOn(row, 'getBoundingClientRect').mockReturnValue(
        /** @type {DOMRect} */ ({ top: Number(row.textContent) * 20, height: 20 })
      );
    }
    vi.mocked(rows[25].getBoundingClientRect)
      .mockReturnValueOnce(/** @type {DOMRect} */ ({ top: 520, height: 20 }))
      .mockReturnValueOnce(/** @type {DOMRect} */ ({ top: 500, height: 20 }));
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No repositories available.',
      colSpan: 1,
      headCells: ['Repository'],
      bodyRows: rows,
      filterLabel: 'Filter repositories',
      lazyList: true
    });
    const scroll = /** @type {HTMLElement} */ (rendered.querySelector('.table-scroll'));
    const more = /** @type {HTMLButtonElement} */ (rendered.querySelector('[data-table-more]'));
    scroll.scrollTop = 400;

    more.click();
    await vi.waitFor(() => expect(rendered.querySelectorAll('tbody > tr')).toHaveLength(50));
    more.click();
    await vi.waitFor(() => expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 75 of 100 results'));

    const loadedRows = [...rendered.querySelectorAll('tbody > tr')];
    expect(loadedRows).toHaveLength(50);
    expect(loadedRows[0]?.textContent).toBe('26');
    expect(loadedRows.at(-1)?.textContent).toBe('75');
    expect(rendered.querySelector('[data-lazy-list-spacer]')).toBeNull();
    expect(scroll.scrollTop).toBe(380);
    expect(rendered.querySelector('.table-filter-result')?.textContent).toBe('Showing 75 of 100 results');
  });

  it('defers table summary computation to the data worker', async () => {
    const rendered = renderTableRegion({
      tableClassName: 'custom-table',
      emptyMessage: 'No rows available.',
      colSpan: 1,
      headCells: ['Score'],
      summaryColumns: [{ label: 'Score', type: 'quantitative', values: [1, 2, 3] }],
      bodyRows: [h('tr', null, h('td', null, '1'))]
    });

    expect(rendered.querySelector('.table-summary-row')?.hasAttribute('aria-busy')).toBe(false);
    expect(rendered.querySelector('.table-summary-cell')?.getAttribute('aria-busy')).toBe('true');
    expect(rendered.querySelector('.table-summary-skeleton')).not.toBeNull();
    expect(rendered.querySelector('.table-summary-histogram')).toBeNull();
    await vi.waitFor(() => {
      expect(rendered.querySelector('.table-summary-cell')?.hasAttribute('aria-busy')).toBe(false);
      expect(rendered.querySelector('.table-summary-skeleton')).toBeNull();
      expect(rendered.querySelector('.table-summary-histogram')).not.toBeNull();
    });
    vi.unstubAllGlobals();
  });
  describe('restoreTableRegionPagination', () => {
    const makeRows = (/** @type {number} */ start, /** @type {number} */ count) => /** @type {HTMLTableRowElement[]} */ (
      Array.from({ length: count }, (_, index) => h('tr', null, h('td', null, String(start + index))))
    );
    const render = (/** @type {(token: string) => Promise<any>} */ load) => {
      const view = h('section', { 'data-view-id': 'runs-table' },
        renderTableRegion({
          tableClassName: 'custom-table',
          emptyMessage: 'No runs available.',
          colSpan: 1,
          headCells: ['Run'],
          bodyRows: makeRows(1, 5),
          filterLabel: 'Filter runs',
          lazyList: true,
          pageSize: 50,
          continuation: { token: 'page-2', totalRows: 20, load }
        }));
      document.body.append(view);
      return view;
    };

    it('reloads the depth a table had reached when its view re-renders from a live revision', async () => {
      const pages = /** @type {Record<string, { rows: HTMLTableRowElement[], continuationToken?: string }>} */ ({
        'page-2': { rows: makeRows(6, 5), continuationToken: 'page-3' },
        'page-3': { rows: makeRows(11, 5), continuationToken: 'page-4' },
        'page-4': { rows: makeRows(16, 5) }
      });
      const load = vi.fn(async (/** @type {string} */ token) => ({ ...pages[token], rows: makeRows(Number(pages[token].rows[0].textContent), 5) }));
      const previous = render(load);
      const previousMore = /** @type {HTMLButtonElement} */ (previous.querySelector('[data-table-more]'));
      previousMore.click();
      await vi.waitFor(() => expect(previousMore.disabled).toBe(false));
      previousMore.click();
      await vi.waitFor(() => expect(previous.querySelectorAll('tbody tr')).toHaveLength(15));
      await vi.waitFor(() => expect(previousMore.disabled).toBe(false));

      // A live revision re-renders the view from the first page.
      load.mockClear();
      const replacement = render(load);
      expect(replacement.querySelectorAll('tbody tr')).toHaveLength(5);
      restoreTableRegionPagination(previous, replacement);
      previous.remove();

      await vi.waitFor(() => expect(replacement.querySelectorAll('tbody tr')).toHaveLength(15));
      expect(load.mock.calls.map(([token]) => token)).toEqual(['page-2', 'page-3']);
      const more = /** @type {HTMLButtonElement} */ (replacement.querySelector('[data-table-more]'));
      await vi.waitFor(() => expect(more.disabled).toBe(false));
      expect(more.hidden).toBe(false);
      expect(more.dataset.loadError).toBeUndefined();

      // Load more continues from the restored depth instead of page two.
      more.click();
      await vi.waitFor(() => expect(replacement.querySelectorAll('tbody tr')).toHaveLength(20));
      expect(load.mock.calls.at(-1)?.[0]).toBe('page-4');

      replacement.remove();
    });

    it('leaves a table that never loaded more rows at its first page', async () => {
      const load = vi.fn(async () => ({ rows: makeRows(6, 5) }));
      const previous = render(load);
      const replacement = render(load);
      restoreTableRegionPagination(previous, replacement);
      await Promise.resolve();

      expect(load).not.toHaveBeenCalled();
      expect(replacement.querySelectorAll('tbody tr')).toHaveLength(5);

      previous.remove();
      replacement.remove();
    });

    it('stops restoring and keeps the retry state when a page cannot be loaded', async () => {
      const load = vi.fn()
        .mockResolvedValueOnce({ rows: makeRows(6, 5), continuationToken: 'page-3' })
        .mockResolvedValueOnce({ rows: makeRows(11, 5), continuationToken: 'page-4' });
      const previous = render(load);
      const previousMore = /** @type {HTMLButtonElement} */ (previous.querySelector('[data-table-more]'));
      previousMore.click();
      await vi.waitFor(() => expect(previousMore.disabled).toBe(false));
      previousMore.click();
      await vi.waitFor(() => expect(previous.querySelectorAll('tbody tr')).toHaveLength(15));

      load.mockReset().mockRejectedValue(new Error('network error'));
      const replacement = render(load);
      restoreTableRegionPagination(previous, replacement);
      previous.remove();

      const more = /** @type {HTMLButtonElement} */ (replacement.querySelector('[data-table-more]'));
      await vi.waitFor(() => expect(more.dataset.loadError).toBe(''));
      expect(load).toHaveBeenCalledTimes(1);
      expect(replacement.querySelectorAll('tbody tr')).toHaveLength(5);

      replacement.remove();
    });
  });
});
