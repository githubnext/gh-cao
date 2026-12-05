import { describe, expect, it } from 'vitest';
import { processDataRequest } from '../../src/data-worker.js';
import { compileDashboardViewPayloadQueries } from '../../src/data/queries/view-payload-compiler.js';

/** @type {import('../../src/presenter.js').SourceMetadata} */
const metadata = {
  'source-id': 'runs',
  'source-kind': 'fixture',
  'as-of': '2026-10-02T00:00:00Z',
  'retrieved-at': '2026-10-02T00:00:00Z',
  availability: 'available',
  completeness: 'complete',
  freshness: 'fresh'
};
const rows = [
  { run: '1', 'started-at': '2026-10-01T01:00:00Z', 'run-conclusion': 'success' },
  { run: '2', 'started-at': '2026-10-01T05:00:00Z', 'run-conclusion': 'success' },
  { run: '3', 'started-at': '2026-10-02T03:00:00Z', 'run-conclusion': 'success' }
];

/** @param {Record<string, unknown>} x */
function execute(x) {
  const view = {
    id: 'daily', data: { source: 'runs' }, mark: 'chart', chart: 'line',
    encoding: { x, y: { field: 'run', type: 'quantitative', aggregate: 'count' }, color: { field: 'run-conclusion' } }
  };
  const compiled = compileDashboardViewPayloadQueries({ views: [view] }, 'page');
  const sources = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (processDataRequest({
    operation: 'execute-dashboard-queries',
    queries: compiled.queries,
    sourceNames: compiled.aliases,
    sources: { runs: { source: 'runs', rows, metadata } }
  }));
  return sources[compiled.aliases[0]];
}

describe('plain chart time-unit', () => {
  it('buckets the temporal x field to UTC days in the worker query', () => {
    const source = execute({ field: 'started-at', type: 'temporal', 'time-unit': 'day' });
    expect(source.rows.map((row) => row['started-at'])).toEqual([
      '2026-10-01T00:00:00.000Z', '2026-10-01T00:00:00.000Z', '2026-10-02T00:00:00.000Z'
    ]);
  });

  it('keeps raw timestamps when no time-unit is declared', () => {
    const source = execute({ field: 'started-at', type: 'temporal' });
    expect(source.rows.map((row) => row['started-at'])).toEqual(rows.map((row) => row['started-at']));
  });
});
