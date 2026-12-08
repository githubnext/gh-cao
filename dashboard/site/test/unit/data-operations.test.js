import { describe, expect, it } from 'vitest';
import { tidy } from '../../src/data-operations.js';
import { processDataRequest } from '../../src/data-worker.js';

describe('dashboard data operations', () => {
  const rows = [
    { repository: 'bravo', status: 'open', score: 2 },
    { repository: 'alpha', status: 'closed', score: 4 },
    { repository: 'charlie', status: 'open', score: 6 }
  ];

  it('converts timestamp text to epoch milliseconds deterministically, including pre-epoch fractions', () => {
    const inputs = [
      '2026-09-24T10:00:00Z', '1969-12-31T23:59:59.999Z',
      '2026-09-24T11:00:00.123+01:00', 'invalid', null, 123, 'now', '2026-02-30T00:00:00Z'
    ];
    expect(tidy(inputs.map(at => ({ at })), [{
      op: 'compute', values: [{ as: 'milliseconds', function: 'timestamp', args: [{ field: 'at' }] }]
    }]).map(row => row.milliseconds)).toEqual([1790244000000, -1, 1790244000123, null, null, null, null, null]);
  });

  it('filters and arranges rows using serializable operators', () => {
    expect(tidy(rows, [
      { op: 'filter', predicates: [{ field: 'status', equals: 'open' }] },
      { op: 'arrange', by: [{ field: 'repository', direction: 'asc' }] }
    ])).toEqual([
      { repository: 'bravo', status: 'open', score: 2 },
      { repository: 'charlie', status: 'open', score: 6 }
    ]);
  });

  it('arranges formatted percentage cells by magnitude rather than text', () => {
    const cells = [
      { repository: 'a', rate: '14.3% · 4 failed' },
      { repository: 'b', rate: '3.6% · 1 failed' },
      { repository: 'c', rate: '17.9% · 5 failed' },
      { repository: 'd', rate: '100%' },
      { repository: 'e', rate: '0%' }
    ];
    const order = (/** @type {'asc'|'desc'} */ direction) => tidy(cells, [
      { op: 'arrange', by: [{ field: 'rate', direction }] }
    ]).map(row => row.repository);
    expect(order('asc')).toEqual(['e', 'b', 'a', 'c', 'd']);
    expect(order('desc')).toEqual(['d', 'c', 'a', 'b', 'e']);
  });

  it.each([
    ['2026-09-23-0000-0123456789abcdef.jsonl', '2026-09-23'],
    ['gh-aw-logs-runs/2026-09-23-0001-0123456789abcdef.jsonl', '2026-09-23'],
    ['https://contoso.test/cao/gh-aw-logs-records/2024-02-29-10000-ABCDEF0123456789.jsonl?download=1#shard', '2024-02-29'],
    ['gh-aw-logs-runs/0000-00-00-0000-0123456789abcdef.jsonl', null],
    ['gh-aw-logs-runs/2026-02-29-0000-0123456789abcdef.jsonl', null],
    ['gh-aw-logs-runs/2026-02-30-0000-0123456789abcdef.jsonl', null],
    ['gh-aw-logs-runs/2026-13-01-0000-0123456789abcdef.jsonl', null],
    ['gh-aw-logs-runs/logs-0123456789abcdef.jsonl', null],
    ['https://contoso.test/2026-09-23-0000-0123456789abcdef.jsonl/other.jsonl', null],
    ['https://contoso.test/other.jsonl?path=2026-09-23-0000-0123456789abcdef.jsonl', null],
    ['https://contoso.test/other.jsonl?path=/2026-09-23-0000-0123456789abcdef.jsonl', null],
    ['not-2026-09-23-0000-0123456789abcdef.jsonl', null],
    [null, null],
    [undefined, null],
    [123, null]
  ])('extracts only a valid normalized shard activity date from %s', (path, expected) => {
    expect(tidy([{ path }], [{
      op: 'compute', values: [{ as: 'day', function: 'activity-shard-day', args: [{ field: 'path' }] }]
    }])[0].day).toBe(expected);
  });

  it('normalizes suffixes and positive integers through declarative computes', () => {
    expect(tidy([
      { path: '.github/workflows/example.lock.yml', attempt: '2' },
      { path: '.github/workflows/example.md', attempt: 0 }
    ], [{
      op: 'compute',
      values: [
        {
          as: 'source-path',
          function: 'replace-suffix',
          args: [{ field: 'path' }, { value: '.lock.yml' }, { value: '.md' }]
        },
        {
          as: 'normalized-attempt',
          function: 'positive-integer',
          args: [{ field: 'attempt' }, { value: 1 }]
        }
      ]
    }])).toEqual([
      {
        path: '.github/workflows/example.lock.yml',
        attempt: '2',
        'source-path': '.github/workflows/example.md',
        'normalized-attempt': 2
      },
      {
        path: '.github/workflows/example.md',
        attempt: 0,
        'source-path': '.github/workflows/example.md',
        'normalized-attempt': 1
      }
    ]);
  });

  it('builds and conditionally selects declarative links', () => {
    expect(tidy([
      { href: 'https://github.com/example/repo/issues/1', isPullRequest: false },
      { href: 'https://github.com/example/repo/pull/2', isPullRequest: true },
      { href: '', isPullRequest: false }
    ], [{
      op: 'compute',
      values: [
        { as: 'issue', function: 'link', args: [{ field: 'href' }, { value: 'View issue' }] },
        { as: 'pull-request', function: 'link', args: [{ field: 'href' }, { value: 'View pull request' }] },
        { as: 'issue-link', function: 'if', args: [{ field: 'isPullRequest' }, { value: null }, { field: 'issue' }] },
        { as: 'pull-request-link', function: 'if', args: [{ field: 'isPullRequest' }, { field: 'pull-request' }, { value: null }] }
      ]
    }])).toEqual([
      {
        href: 'https://github.com/example/repo/issues/1',
        isPullRequest: false,
        issue: { href: 'https://github.com/example/repo/issues/1', label: 'View issue' },
        'pull-request': { href: 'https://github.com/example/repo/issues/1', label: 'View pull request' },
        'issue-link': { href: 'https://github.com/example/repo/issues/1', label: 'View issue' },
        'pull-request-link': null
      },
      {
        href: 'https://github.com/example/repo/pull/2',
        isPullRequest: true,
        issue: { href: 'https://github.com/example/repo/pull/2', label: 'View issue' },
        'pull-request': { href: 'https://github.com/example/repo/pull/2', label: 'View pull request' },
        'issue-link': null,
        'pull-request-link': { href: 'https://github.com/example/repo/pull/2', label: 'View pull request' }
      },
      {
        href: '',
        isPullRequest: false,
        issue: null,
        'pull-request': null,
        'issue-link': null,
        'pull-request-link': null
      }
    ]);
  });

  it('summarizes groups and computes means without mutating its input', () => {
    expect(tidy(rows, [{
      op: 'summarize',
      by: ['status'],
      values: [
        { field: 'repository', as: 'repositories', reducer: 'count' },
        { field: 'score', as: 'mean-score', reducer: 'mean' }
      ]
    }])).toEqual([
      { status: 'open', repositories: 2, 'mean-score': 4 },
      { status: 'closed', repositories: 1, 'mean-score': 4 }
    ]);
    expect(rows.map((row) => row.repository)).toEqual(['bravo', 'alpha', 'charlie']);
  });

  it('builds a Monday-to-Sunday rhythm with prior-week baselines for future days', () => {
    const reference = '2026-09-09T12:00:00Z';
    const activity = [
      { at: '2026-09-07T08:00:00Z', conclusion: 'success' },
      { at: '2026-09-08T08:00:00Z', conclusion: 'failure' },
      { at: '2026-09-09T08:00:00Z', conclusion: 'success' },
      { at: '2026-09-03T08:00:00Z', conclusion: 'success' },
      { at: '2026-09-04T08:00:00Z', conclusion: 'success' },
      { at: '2026-08-28T08:00:00Z', conclusion: 'success' }
    ];

    const result = tidy(activity, [
      {
        op: 'compute',
        values: [{
          as: 'point',
          function: 'calendar-week-point',
          args: [{ field: 'at' }, { value: reference }, { field: 'conclusion' }]
        }]
      },
      { op: 'summarize', values: [{ field: 'point', as: 'rhythm', reducer: 'calendar-week-rhythm' }] }
    ]);

    expect(result[0]?.rhythm).toEqual({
      days: [
        { label: 'Mon', date: '2026-09-07', current: 1, previous: 0, reached: true },
        { label: 'Tue', date: '2026-09-08', current: 0, previous: 0, reached: true },
        { label: 'Wed', date: '2026-09-09', current: 1, previous: 0, reached: true },
        { label: 'Thu', date: '2026-09-10', current: 0, previous: 1, reached: false },
        { label: 'Fri', date: '2026-09-11', current: 0, previous: 1, reached: false },
        { label: 'Sat', date: '2026-09-12', current: 0, previous: 0, reached: false },
        { label: 'Sun', date: '2026-09-13', current: 0, previous: 0, reached: false }
      ]
    });
  });

  it.each([
    [true, true],
    [false, false],
    ['success', true],
    ['failure', false],
    [null, false]
  ])('uses %s as a calendar point inclusion selector', (selector, included) => {
    const result = tidy([{}], [{
      op: 'compute',
      values: [{
        as: 'point',
        function: 'calendar-week-point',
        args: [
          { value: '2026-09-07T08:00:00Z' },
          { value: '2026-09-09T12:00:00Z' },
          { value: selector }
        ]
      }]
    }]);
    expect(JSON.parse(String(result[0]?.point))).toEqual([
      Date.parse('2026-09-07T08:00:00Z'), Date.parse('2026-09-09T12:00:00Z'), included
    ]);
  });

  it('supports text search, alternatives, limits, and the worker request shape', () => {
    expect(processDataRequest({
      data: rows,
      operators: [
        {
          op: 'filter',
          search: { fields: ['repository'], query: 'a' },
          predicates: [{ field: 'status', in: ['open', 'unknown'] }]
        },
        { op: 'arrange', by: [{ field: 'score', direction: 'desc' }] },
        { op: 'slice', limit: 1 }
      ]
    })).toEqual([{ repository: 'charlie', status: 'open', score: 6 }]);
  });

  it('appends grouped linear predictions and forecasts rows without targets', () => {
    const observations = [
      { series: 'a', x: 1, y: 3 },
      { series: 'a', x: 2, y: 5 },
      { series: 'a', x: 3, y: null },
      { series: 'b', x: 1, y: 12 },
      { series: 'b', x: 2, y: 14 }
    ];
    const result = tidy(observations, [{
      op: 'predict',
      values: [{ field: 'y', on: 'x', method: 'linear', groupby: ['series'], as: 'predicted-y' }]
    }]);

    result.forEach((row, index) => {
      expect(row['predicted-y']).toBeCloseTo([3, 5, 7, 12, 14][index], 10);
    });
    expect(observations.every((row) => !('predicted-y' in row))).toBe(true);
  });

  it('supports Vega regression method names with finite, null-safe output', () => {
    const cases = [
      { method: 'log', rows: [1, 2, 4].map((x) => ({ x, y: 3 + 2 * Math.log(x) })), x: 8, expected: 3 + 2 * Math.log(8) },
      { method: 'exp', rows: [0, 1, 2].map((x) => ({ x, y: 2 * Math.exp(0.5 * x) })), x: 3, expected: 2 * Math.exp(1.5) },
      { method: 'pow', rows: [1, 2, 3].map((x) => ({ x, y: 3 * x ** 2 })), x: 4, expected: 48 },
      { method: 'quad', rows: [0, 1, 2].map((x) => ({ x, y: x ** 2 + 2 * x + 1 })), x: 3, expected: 16 },
      { method: 'poly', order: 3, rows: [0, 1, 2, 3].map((x) => ({ x, y: x ** 3 - x + 2 })), x: 4, expected: 62 }
    ];

    for (const testCase of cases) {
      const rows = [...testCase.rows, { x: testCase.x, y: null }];
      const result = tidy(rows, [{
        op: 'predict',
        values: [{
          field: 'y',
          on: 'x',
          method: /** @type {import('../../src/data-operations.js').PredictionMethod} */ (testCase.method),
          ...(testCase.order ? { order: testCase.order } : {}),
          as: 'prediction'
        }]
      }]);
      expect(result.at(-1)?.prediction).toBeCloseTo(testCase.expected, 8);
    }

    expect(tidy([{ x: 1, y: 2 }], [{
      op: 'predict',
      values: [{ field: 'y', on: 'x', method: 'linear', as: 'prediction' }]
    }])[0].prediction).toBeNull();
  });

  it('supports multivariate linear prediction', () => {
    const rows = [
      { x: 0, z: 0, y: 1 },
      { x: 1, z: 0, y: 3 },
      { x: 0, z: 1, y: 4 },
      { x: 2, z: 3, y: null }
    ];
    const result = tidy(rows, [{
      op: 'predict',
      values: [{ field: 'y', on: ['x', 'z'], as: 'prediction' }]
    }]);
    expect(result.at(-1)?.prediction).toBeCloseTo(14, 10);
  });

  it('reshapes scalar and mapped measures into tidy temporal series', () => {
    const observations = [
      {
        package: 'alpha', workflow: 'worker.md', 'observed-at': '2026-09-01T00:00:00Z',
        'operational-value': 0.4, 'operational-value-definition': 'repository-readiness',
        diagnostics: { quality: 0.5, efficiency: 0.7, note: 'ignored' },
        'diagnostic-definitions': [{ id: 'quality', name: 'Quality' }, { id: 'efficiency', name: 'Efficiency' }]
      },
      {
        package: 'alpha', workflow: 'worker.md', 'observed-at': '2026-09-02T00:00:00Z',
        'operational-value': 0.8, 'operational-value-definition': 'repository-readiness',
        diagnostics: { quality: 0.9, efficiency: 0.6 },
        'diagnostic-definitions': [{ id: 'quality', name: 'Quality' }, { id: 'efficiency', name: 'Efficiency' }]
      }
    ];

    expect(tidy(observations, [{
      op: 'temporal-series',
      time: 'observed-at',
      series: 'workflow',
      carry: ['package'],
      measures: [{ field: 'operational-value', key: 'operational-value-definition', kind: 'primary' }],
      maps: [{ field: 'diagnostics', definitions: 'diagnostic-definitions', group: 'operational-value-definition', kind: 'diagnostic' }]
    }])).toEqual([
      { package: 'alpha', time: '2026-09-01T00:00:00Z', series: 'worker.md', metric: 'repository-readiness', 'metric-key': 'primary:repository-readiness', 'metric-name': 'repository-readiness', 'metric-kind': 'primary', 'metric-group': 'repository-readiness', value: 0.4 },
      { package: 'alpha', time: '2026-09-01T00:00:00Z', series: 'worker.md', metric: 'quality', 'metric-key': 'diagnostic:repository-readiness:quality', 'metric-name': 'Quality', 'metric-kind': 'diagnostic', 'metric-group': 'repository-readiness', value: 0.5 },
      { package: 'alpha', time: '2026-09-01T00:00:00Z', series: 'worker.md', metric: 'efficiency', 'metric-key': 'diagnostic:repository-readiness:efficiency', 'metric-name': 'Efficiency', 'metric-kind': 'diagnostic', 'metric-group': 'repository-readiness', value: 0.7 },
      { package: 'alpha', time: '2026-09-02T00:00:00Z', series: 'worker.md', metric: 'repository-readiness', 'metric-key': 'primary:repository-readiness', 'metric-name': 'repository-readiness', 'metric-kind': 'primary', 'metric-group': 'repository-readiness', value: 0.8 },
      { package: 'alpha', time: '2026-09-02T00:00:00Z', series: 'worker.md', metric: 'quality', 'metric-key': 'diagnostic:repository-readiness:quality', 'metric-name': 'Quality', 'metric-kind': 'diagnostic', 'metric-group': 'repository-readiness', value: 0.9 },
      { package: 'alpha', time: '2026-09-02T00:00:00Z', series: 'worker.md', metric: 'efficiency', 'metric-key': 'diagnostic:repository-readiness:efficiency', 'metric-name': 'Efficiency', 'metric-kind': 'diagnostic', 'metric-group': 'repository-readiness', value: 0.6 }
    ]);

    const grouped = tidy(observations, [{
      op: 'temporal-series',
      time: 'observed-at',
      series: 'workflow',
      shape: 'groups',
      carry: ['package'],
      trend: { direction: 'preferred-direction' },
      measures: [{ field: 'operational-value', key: 'operational-value-definition', kind: 'primary' }],
      maps: [{ field: 'diagnostics', definitions: 'diagnostic-definitions', group: 'operational-value-definition', kind: 'diagnostic' }]
    }]);
    expect(grouped).toHaveLength(3);
    expect(grouped[0]).toMatchObject({
      package: 'alpha',
      'metric-key': 'primary:repository-readiness',
      'trend-start-value': 0.4,
      'trend-end-value': 0.8,
      'trend-delta': 0.4,
      'trend-relative-percent': 100,
      'trend-observed-direction': 'up',
      'trend-assessment': 'neutral',
      'trend-observation-count': 2,
      points: [
        { x: '2026-09-01T00:00:00Z', y: 0.4, color: 'worker.md', key: 'primary:repository-readiness:0' },
        { x: '2026-09-02T00:00:00Z', y: 0.8, color: 'worker.md', key: 'primary:repository-readiness:3' }
      ]
    });
  });

  it('retains per-point scalar metadata without splitting panels or inventing missing fields', () => {
    const result = tidy([
      { at: '2026-09-01', repo: 'r', value: 0, evaluator: 'known', maturity: 'matured', optional: null },
      { at: '2026-09-02', repo: 'r', value: 2, maturity: 'interim' }
    ], [{
      op: 'temporal-series', time: 'at', series: 'repo', shape: 'panels',
      'point-carry': ['evaluator', 'maturity', 'optional'],
      measures: [{ field: 'value', kind: 'primary' }]
    }]);
    expect(result).toHaveLength(1);
    expect(result[0].series).toMatchObject([{ points: [
      { y: 0, metadata: { evaluator: 'known', maturity: 'matured', optional: null } },
      { y: 2, metadata: { maturity: 'interim' } }
    ] }]);
    expect(JSON.stringify(result)).not.toContain('"evaluator":null');
    expect(() => tidy([{ at: '2026-09-01', repo: 'r', value: 1, nested: {} }], [{
      op: 'temporal-series', time: 'at', series: 'repo', shape: 'panels',
      'point-carry': ['nested'], measures: [{ field: 'value', kind: 'primary' }]
    }])).toThrow('scalar fields');
  });

  it.each(['groups', 'panels'])('orders temporal %s without splitting a renamed metric', (shape) => {
    const observations = [
      { at: '2026-09-02', repo: 'z', metrics: { quality: 2 }, definitions: [{ id: 'quality', name: 'Quality' }] },
      { at: '2026-09-01', repo: 'z', metrics: { quality: 1 }, definitions: [{ id: 'quality', name: 'Renamed' }] },
      { at: '2026-09-01', repo: 'a', metrics: { quality: 3 }, definitions: [{ id: 'quality', name: 'Renamed' }] }
    ];
    const result = tidy(observations, [{
      op: 'temporal-series', time: 'at', series: 'repo',
      shape: /** @type {'groups'|'panels'} */ (shape),
      maps: [{ field: 'metrics', definitions: 'definitions', kind: 'diagnostic' }]
    }]);
    expect(result).toHaveLength(1);
    expect(result[0]['metric-name']).toBe('Quality');
    if (shape === 'groups') {
      expect(result[0].points).toEqual([
        { x: '2026-09-01', y: 1, color: 'z', key: 'diagnostic:metrics:quality:1' },
        { x: '2026-09-01', y: 3, color: 'a', key: 'diagnostic:metrics:quality:2' },
        { x: '2026-09-02', y: 2, color: 'z', key: 'diagnostic:metrics:quality:0' }
      ]);
    } else {
      expect(result[0].series).toEqual([
        { id: 'a', label: 'a', points: [{ x: '2026-09-01', y: 3, key: 'diagnostic:metrics:quality:2' }] },
        { id: 'z', label: 'z', points: [
          { x: '2026-09-01', y: 1, key: 'diagnostic:metrics:quality:1' },
          { x: '2026-09-02', y: 2, key: 'diagnostic:metrics:quality:0' }
        ] }
      ]);
    }
  });

  it('centers polynomial predictors to preserve large-magnitude forecasts', () => {
    const base = 1_700_000_000;
    const rows = [0, 1, 2, 3].map((offset) => ({
      x: base + offset,
      y: offset ** 3 - offset + 2
    }));
    rows.push({ x: base + 4, y: /** @type {any} */ (null) });

    const result = tidy(rows, [{
      op: 'predict',
      values: [{ field: 'y', on: 'x', method: 'poly', order: 3, as: 'prediction' }]
    }]);
    expect(result.at(-1)?.prediction).toBeCloseTo(62, 8);
  });

  it('rejects malformed worker requests', () => {
    expect(() => processDataRequest({ data: rows, operators: null })).toThrow(
      'Data worker requests require data and operators arrays.'
    );
    expect(() => tidy(rows, [/** @type {any} */ ({ op: 'execute' })])).toThrow(
      'Unsupported data operator: execute'
    );
    expect(() => processDataRequest({
      operation: 'cluster-scatter-points',
      data: rows
    })).toThrow('Scatter clustering requests require a positive integer limit.');
  });

  it('computes table statistics and histogram bins through the worker request boundary', () => {
    expect(processDataRequest({
      operation: 'summarize-table-columns',
      columns: [{ label: 'Score', type: 'quantitative', values: [1, 2, 3] }]
    })).toEqual([{
      kind: 'quantitative',
      count: 3,
      total: 6,
      mean: 2,
      deviation: 1,
      bins: [
        { lower: 1, upper: 1.6666666666666665, count: 1 },
        { lower: 1.6666666666666665, upper: 2.333333333333333, count: 1 },
        { lower: 2.333333333333333, upper: 3, count: 1 }
      ]
    }]);
  });

  it('canonicalizes dashboard sources through the worker request boundary', () => {
    const source = {
      rows: [{ organization: 'acme', repository: 'app', visibility: 'private' }],
      metadata: {
        'artifact-generation': 'generation-a',
        'as-of': '2026-09-08T00:00:00Z'
      }
    };
    const result = /** @type {any} */ (processDataRequest({
      operation: 'canonicalize-dashboard-sources',
      sources: { repositories: source }
    }));

    expect(result.repositories).toMatchObject([{
      owner: 'acme',
      name: 'app'
    }]);
  });

  it('clusters 100,000 scatter points to a bounded worker result while preserving series', () => {
    const start = Date.parse('2026-09-01T00:00:00Z');
    const points = Array.from({ length: 100_000 }, (_, index) => ({
      key: `point-${index}`,
      x: new Date(start + (index * 1_000)).toISOString(),
      y: index % 101,
      color: `lane-${index % 4}`,
      link: null
    }));
    const clustered = /** @type {typeof points} */ (processDataRequest({
      operation: 'cluster-scatter-points',
      data: points,
      limit: 400
    }));

    expect(clustered).toHaveLength(400);
    expect(new Set(clustered.map((point) => point.color))).toEqual(new Set([
      'lane-0',
      'lane-1',
      'lane-2',
      'lane-3'
    ]));
    expect(clustered.every((point) => Number.isFinite(Date.parse(point.x)) && Number.isFinite(point.y))).toBe(true);
  });
});
