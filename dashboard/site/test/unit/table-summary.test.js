// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { renderTableSummaryRow } from '../../src/components/table-summary.js';
import { summarizeTableColumns } from '../../src/table-summary-data.js';

/** @param {import('../../src/table-summary-data.js').TableSummaryColumn[]} columns */
function renderSummaries(columns) {
  const summaries = summarizeTableColumns(columns);
  return renderTableSummaryRow(summaries.map((summary, index) => ({
    ...summary,
    label: columns[index]?.label ?? ''
  })));
}

describe('renderTableSummaryRow', () => {
  it('summarizes categorical values by frequency and percentage', () => {
    const rendered = renderSummaries([{
      label: 'Status',
      type: 'nominal',
      values: ['open', 'closed', 'open', 'open']
    }]);

    expect(rendered.querySelectorAll('li')).toHaveLength(2);
    expect(rendered.textContent).toContain('open75%');
    expect(rendered.textContent).toContain('closed25%');
  });

  it('collapses summaries to one significant chart or value per column and expands them again', () => {
    const rendered = renderSummaries([
      { label: 'Status', type: 'nominal', values: ['open', 'open', 'closed'] },
      { label: 'Score', type: 'quantitative', values: [1, 2, 3] },
      { label: 'Ready', type: 'boolean', values: [true, false, true] },
      { field: 'run', label: 'Run', type: 'nominal', values: ['1', '2'] }
    ]);
    const toggle = /** @type {HTMLButtonElement} */ (rendered.querySelector('.table-summary-toggle'));

    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    toggle.click();

    expect(rendered.classList.contains('table-summary-collapsed')).toBe(true);
    expect(toggle.getAttribute('aria-expanded')).toBe('false');
    expect(toggle.getAttribute('aria-label')).toBe('Expand column summaries');
    expect([...rendered.querySelectorAll('.table-summary-compact')].every((node) => !node.hasAttribute('hidden'))).toBe(true);
    expect(rendered.querySelector('.table-summary-compact-value')?.textContent).toBe('open66.7%');
    expect(rendered.querySelector('.table-summary-compact .table-summary-histogram')).not.toBeNull();
    expect(rendered.querySelector('.table-summary-compact [data-chart-widget="pie"]')).not.toBeNull();
    expect([...rendered.querySelectorAll('.table-summary-compact')].at(-1)?.textContent).toBe('2 items');

    toggle.click();
    expect(rendered.classList.contains('table-summary-collapsed')).toBe(false);
    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    expect([...rendered.querySelectorAll('.table-summary-expanded')].every((node) => !node.hasAttribute('hidden'))).toBe(true);
  });

  it('stops reacting to toggle clicks once the row detaches from the document', async () => {
    const rendered = renderSummaries([
      { label: 'Status', type: 'nominal', values: ['open', 'open', 'closed'] }
    ]);
    const table = document.createElement('table');
    table.append(document.createElement('tbody'));
    /** @type {HTMLTableSectionElement} */ (table.querySelector('tbody')).append(rendered);
    document.body.append(table);
    const toggle = /** @type {HTMLButtonElement} */ (rendered.querySelector('.table-summary-toggle'));
    // Let the MutationObserver backing createFactoryScope observe the initial attach.
    await new Promise((resolve) => queueMicrotask(() => resolve(undefined)));

    rendered.remove();
    // Let the MutationObserver microtask backing createFactoryScope run.
    await new Promise((resolve) => queueMicrotask(() => resolve(undefined)));

    toggle.click();

    // The effect stopped when the row detached, so the click can no longer
    // toggle the now-detached row's collapsed state or the button's label.
    expect(rendered.classList.contains('table-summary-collapsed')).toBe(false);
    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    table.remove();
  });

  it('summarizes quantitative values and includes a histogram', () => {
    const rendered = renderSummaries([{
      label: 'Score',
      type: 'quantitative',
      values: [1, 2, 3]
    }]);

    expect(rendered.textContent).toContain('Total6');
    expect(rendered.textContent).toContain('Avg2');
    expect(rendered.textContent).toContain('Stddev1');
    expect(rendered.textContent).not.toContain('Median');
    expect(rendered.querySelector('svg')?.getAttribute('aria-label')).toBe('Score distribution, 3 values');
  });

  it('formats quantitative statistics with the column unit used by its cells', () => {
    const aicc = { name: 'AICc($)', symbol: 'cAIC', significant: 2, format: 'aicc' };
    const columns = [{ label: 'AIC', type: 'quantitative', unit: aicc, values: [92, 86, 64] }];
    const rendered = renderTableSummaryRow(summarizeTableColumns(columns).map((summary, index) => ({
      ...summary,
      label: columns[index].label,
      unit: columns[index].unit
    })));

    expect(rendered.textContent).toContain('Total$2.42');
    expect(rendered.textContent).toContain('Avg$0.80');
    expect(rendered.textContent).not.toContain('Total242');
  });

  it('reports an unavailable deviation for a single quantitative value', () => {
    const rendered = renderSummaries([{
      label: 'Score',
      type: 'quantitative',
      values: [4]
    }]);

    expect(rendered.textContent).toContain('StddevN/A');
  });

  it('summarizes temporal values by start, stop, and duration', () => {
    const rendered = renderSummaries([{
      label: 'Started',
      type: 'temporal',
      values: [
        '2026-08-31T14:25:55Z',
        '2026-08-31T13:25:23Z',
        'invalid',
        '2026-08-30T12:00:00Z'
      ]
    }]);

    expect(rendered.textContent).toContain('StartAug 30, 2026, 12:00 PM');
    expect(rendered.textContent).toContain('StopAug 31, 2026, 2:25 PM');
    expect(rendered.textContent).toContain('Duration1d 2h');
    expect(rendered.querySelector('.table-summary-categories')).toBeNull();
  });

  it('reports unavailable temporal values without treating them as categories', () => {
    const rendered = renderSummaries([{
      label: 'Started',
      type: 'temporal',
      values: ['invalid']
    }]);

    expect(rendered.textContent).toBe('No timestamps');
  });

  it('auto-detects boolean values and summarizes observed values with a pie chart and compact legend', () => {
    const rendered = renderSummaries([{
      label: 'Ready',
      type: 'nominal',
      values: [true, false, true, null]
    }]);

    expect(rendered.querySelector('[data-chart-widget="pie"]')).not.toBeNull();
    expect(rendered.querySelector('svg')?.getAttribute('aria-label')).toBe('Pie chart: yes 2, no 1, skipped 1');
    expect([...rendered.querySelectorAll('.chart-legend li')].map((item) => item.textContent)).toEqual([
      '✓250%',
      '×125%',
      '•125%'
    ]);
    expect([...rendered.querySelectorAll('.chart-legend li span')].map((item) => item.getAttribute('aria-label'))).toEqual(['yes', 'no', 'skipped']);
  });

  it('treats zero and one values as booleans', () => {
    const rendered = renderSummaries([{
      label: 'Ready',
      type: 'nominal',
      values: [1, 0, 1, 1]
    }]);

    expect(rendered.querySelector('[data-chart-category="yes"]')).not.toBeNull();
    expect(rendered.querySelector('[data-chart-category="no"]')).not.toBeNull();
    expect(rendered.textContent).toContain('✓375%');
    expect(rendered.textContent).toContain('×125%');
    expect(rendered.textContent).not.toContain('missing');
  });

  it.each([0, false, 'no'])('uses the failure color for a false-like value of %j', (value) => {
    const rendered = renderSummaries([{
      label: 'Ready',
      type: 'boolean',
      values: [value]
    }]);

    expect(rendered.querySelector('[data-chart-category="no"]')?.classList.contains('chart-series-semantic-failure')).toBe(true);
    expect(rendered.querySelector('.chart-legend i')?.classList.contains('chart-series-semantic-failure')).toBe(true);
  });

  it('leaves the summary empty when a typed boolean column has no observed values', () => {
    const rendered = renderSummaries([{
      label: 'Ready',
      type: 'boolean',
      values: [null, undefined, '']
    }]);

    expect(rendered.querySelector('[data-chart-widget="pie"]')).toBeNull();
    expect(rendered.querySelector('.table-summary-cell')?.textContent).toBe('');
  });

  it('leaves the summary empty when the column type is unknown', () => {
    const rendered = renderSummaries([{
      label: 'Unknown',
      values: ['alpha', 'bravo', 'charlie', null]
    }]);

    expect(rendered.querySelector('.table-summary-cell')?.textContent).toBe('');
  });

  it('leaves the summary empty when typed values have unknown meaning', () => {
    const rendered = renderSummaries([{
      label: 'Details',
      type: 'nominal',
      values: [{ label: 'alpha' }]
    }]);

    expect(rendered.querySelector('.table-summary-cell')?.textContent).toBe('');
  });

  it('leaves the summary empty for report link columns', () => {
    const rendered = renderSummaries([{
      label: 'Report',
      type: 'nominal',
      display: 'outcome-link',
      values: ['First report', 'Second report']
    }]);

    expect(rendered.querySelector('.table-summary-cell')?.textContent).toBe('');
  });

  it('leaves the summary empty for run-linked text columns', () => {
    const rendered = renderSummaries([{
      label: 'Error',
      type: 'nominal',
      display: 'run-link',
      values: ['Target authority missing', 'Process failed']
    }]);

    expect(rendered.querySelector('.table-summary-cell')?.textContent).toBe('');
  });

  it('leaves the summary empty for evidence-linked text columns', () => {
    const rendered = renderSummaries([{
      label: 'Work',
      type: 'nominal',
      display: 'evidence-link',
      values: ['Review dependency update', 'Review release evidence']
    }]);

    expect(rendered.querySelector('.table-summary-cell')?.textContent).toBe('');
  });

  it('summarizes run-like columns and object values by item count', () => {
    const rendered = renderSummaries([
      {
        field: 'run',
        label: 'Run',
        type: 'nominal',
        values: ['1001', '1002']
      },
      {
        field: 'run-link',
        label: 'Run Link',
        type: 'nominal',
        values: [{ href: 'https://contoso.com/runs/1', label: 'Run 1' }]
      }
    ]);

    expect([...rendered.querySelectorAll('.table-summary-count')].map((node) => node.textContent)).toEqual([
      '2 items',
      '1 item'
    ]);
    expect(rendered.textContent).not.toContain('[object Object]');
  });
});
