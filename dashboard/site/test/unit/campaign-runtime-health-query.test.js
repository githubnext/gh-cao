import { expect, it } from 'vitest';
import { executeDashboardQueries } from '../../src/data/queries/declarative.js';
import { authoritativeDashboard } from '../authoritative-dashboard.js';

const dashboard = authoritativeDashboard.dashboard;
const problemGroupsQuery = dashboard.queries.find(
  (/** @type {{ name?: string }} */ candidate) => candidate.name === 'campaign-problem-error-groups'
);
const campaignRunsQuery = dashboard.queries.find(
  (/** @type {{ name?: string }} */ candidate) => candidate.name === 'campaign-runs'
);
const targetErrorQueries = dashboard.queries.filter(
  (/** @type {{ name?: string }} */ candidate) => [
    'campaign-problem-latest-target-runs',
    'campaign-problem-error-groups',
    'campaign-current-problem-error-groups'
  ].includes(candidate.name ?? '')
);
const campaignDiagnosisQueries = dashboard.queries.filter(
  (/** @type {{ name?: string }} */ candidate) => [
    'run-incomplete-outcomes',
    'campaign-runs'
  ].includes(candidate.name ?? '')
);
const overviewInventoryQueries = dashboard.queries.filter(
  (/** @type {{ name?: string }} */ candidate) => [
    'overview-registered-repository-summary'
  ].includes(candidate.name ?? '')
);

/** @type {import('../../src/presenter.js').SourceMetadata} */
const metadata = {
  'source-id': 'fixture',
  'source-kind': 'fixture',
  'as-of': '2026-09-22T12:00:00Z',
  'retrieved-at': '2026-09-22T12:00:00Z',
  availability: 'available',
  completeness: 'complete',
  freshness: 'fresh'
};

it('counts logical repository identities without internal database ids', () => {
  const sources = executeDashboardQueries(overviewInventoryQueries, {
    repositories: {
      source: 'repositories',
      metadata,
      rows: [
        { organization: 'octo', repository: 'api', 'repository-coordinate': 'octo/api' },
        { organization: 'octo', repository: 'web', 'repository-coordinate': 'octo/web' }
      ]
    }
  }, [
    'overview-registered-repository-summary'
  ]);

  expect(sources['overview-registered-repository-summary'].rows).toEqual([
    { 'registered-repositories': 2 }
  ]);
});

it('keeps campaign error groups scoped to their target repository', () => {
  expect(problemGroupsQuery).toMatchObject({
    aggregate: {
      by: expect.arrayContaining(['runtime-repository', 'target-repository', 'error-signature'])
    }
  });
  expect(campaignRunsQuery).toMatchObject({
    select: expect.arrayContaining([
      { field: 'target-repository' }
    ])
  });
});

it('keeps only the newest error signature for each target repository', () => {
  const rows = [
    {
      campaign: 'dependabot',
      workflow: '.github/workflows/dependabot-update-planner.md',
      'workflow-name': 'Dependabot / Update Planner',
      'runtime-repository': 'githubnext/gh-cao',
      'target-repository': 'octo-org/service-api',
      'rollout-mode': 'live',
      'failure-count': 3,
      'problem-kind': 'failure',
      'error-signature': 'agent_logic',
      'error-signature-label': 'Agent Logic',
      run: '100'
    },
    {
      campaign: 'dependabot',
      workflow: '.github/workflows/dependabot-update-planner.md',
      'workflow-name': 'Dependabot / Update Planner',
      'runtime-repository': 'githubnext/gh-cao',
      'target-repository': 'octo-org/service-api',
      'rollout-mode': 'live',
      'failure-count': 3,
      'problem-kind': 'failure',
      'error-signature': 'driver_exit',
      'error-signature-label': 'Driver Exit',
      run: '101'
    },
    {
      campaign: 'dependabot',
      workflow: '.github/workflows/dependabot-update-planner.md',
      'workflow-name': 'Dependabot / Update Planner',
      'runtime-repository': 'githubnext/gh-cao',
      'target-repository': 'octo-org/web-app',
      'rollout-mode': 'review',
      'failure-count': 1,
      'problem-kind': 'failure',
      'error-signature': 'agent_logic',
      'error-signature-label': 'Agent Logic',
      run: '102'
    }
  ];
  const sources = executeDashboardQueries(
    targetErrorQueries,
    {
      'campaign-problem-run-evidence': {
        source: 'campaign-problem-run-evidence',
        metadata,
        rows
      }
    },
    ['campaign-current-problem-error-groups']
  );

  expect(sources['campaign-current-problem-error-groups'].rows).toEqual([
    expect.objectContaining({
      'target-repository': 'octo-org/service-api',
      'error-signature': 'driver_exit',
      'latest-run': 101,
      'rollout-mode': 'live'
    }),
    expect.objectContaining({
      'target-repository': 'octo-org/web-app',
      'error-signature': 'agent_logic',
      'latest-run': 102,
      'rollout-mode': 'review'
    })
  ]);
});

it('diagnoses report-incomplete outcomes instead of presenting driver exit as the problem', () => {
  const sources = executeDashboardQueries(
    campaignDiagnosisQueries,
    {
      runs: {
        source: 'runs',
        metadata,
        rows: [{
          organization: 'githubnext',
          repository: 'gh-cao',
          workflow: '.github/workflows/dependabot-update-planner.lock.yml',
          run: '35754799033',
          'run-attempt': 1,
          'run-status': 'completed',
          'run-conclusion': 'failure',
          'failure-kind': 'driver_exit',
          'terminal-outcome': 'report_incomplete',
          'terminal-outcome-detail': 'Dependabot alert evidence was unavailable for the target repository.'
        }]
      },
      workflows: {
        source: 'workflows',
        metadata,
        rows: [{
          organization: 'githubnext',
          repository: 'gh-cao',
          workflow: '.github/workflows/dependabot-update-planner.lock.yml',
          campaign: 'dependabot',
          'campaign-name': 'Dependabot',
          'workflow-name': 'Dependabot / Update Planner',
          'workflow-role': 'worker'
        }]
      }
    },
    ['campaign-runs']
  );

  expect(sources['campaign-runs'].rows).toEqual([
    expect.objectContaining({
      'error-signature': 'incomplete_evidence',
      'error-signature-label': 'Incomplete Evidence',
      'status-detail': 'Dependabot alert evidence was unavailable for the target repository.',
      'outcome-kind': 'report_incomplete'
    })
  ]);
});

it('diagnoses report-incomplete tool evidence when the safe-output payload is unavailable', () => {
  const sources = executeDashboardQueries(
    campaignDiagnosisQueries,
    {
      runs: {
        source: 'runs',
        metadata,
        rows: [{
          organization: 'githubnext',
          repository: 'gh-cao',
          workflow: '.github/workflows/dependabot-update-planner.lock.yml',
          run: '35818772349',
          'run-attempt': 1,
          'run-status': 'completed',
          'run-conclusion': 'failure',
          'failure-kind': 'driver_exit',
          'terminal-outcome': 'report_incomplete',
          'terminal-outcome-detail': 'The agent reported that required evidence or access was unavailable.'
        }]
      },
      workflows: {
        source: 'workflows',
        metadata,
        rows: [{
          organization: 'githubnext',
          repository: 'gh-cao',
          workflow: '.github/workflows/dependabot-update-planner.lock.yml',
          campaign: 'dependabot',
          'campaign-name': 'Dependabot',
          'workflow-name': 'Dependabot / Update Planner',
          'workflow-role': 'worker'
        }]
      },
      audits: {
        source: 'audits',
        metadata,
        rows: []
      },
      tools: { source: 'tools', metadata, rows: [] }
    },
    ['campaign-runs']
  );

  expect(sources['campaign-runs'].rows).toEqual([
    expect.objectContaining({
      'error-signature': 'incomplete_evidence',
      'error-signature-label': 'Incomplete Evidence',
      'status-detail': 'The agent reported that required evidence or access was unavailable.'
    })
  ]);
});

it('counts campaign runs by status in the worker query', () => {
  const query = dashboard.queries.find(
    (/** @type {{ name?: string }} */ candidate) => candidate.name === 'campaign-run-status-counts'
  );
  const rows = [
    { campaign: 'a', status: 'success', 'started-at': '2026-09-01T00:00:00Z' },
    { campaign: 'a', status: 'success', 'started-at': '2026-09-02T00:00:00Z' },
    { campaign: 'a', status: 'failure', 'started-at': '2026-09-03T00:00:00Z' },
    { campaign: 'b', status: 'success', 'started-at': '2026-09-04T00:00:00Z' }
  ];
  const result = executeDashboardQueries([query], {
    'campaign-runs': { source: 'campaign-runs', metadata, rows }
  }, ['campaign-run-status-counts']);
  const counts = result['campaign-run-status-counts'].rows
    .map((/** @type {Record<string, unknown>} */ row) => `${row.campaign}:${row.status}:${row.runs}`)
    .sort();
  expect(counts).toEqual(['a:failure:1', 'a:success:2', 'b:success:1']);
});

it('counts failed campaign dispatches by reason in the worker query', () => {
  const query = dashboard.queries.find(
    (/** @type {{ name?: string }} */ candidate) => candidate.name === 'campaign-dispatch-failure-reasons'
  );
  const rows = [
    { campaign: 'a', run: '1', status: 'failure', 'status-detail': 'Timeout' },
    { campaign: 'a', run: '2', status: 'failure', 'status-detail': 'Timeout' },
    { campaign: 'a', run: '3', status: 'stale', 'status-detail': 'Stale' },
    { campaign: 'a', run: '4', status: 'success', 'status-detail': 'Ok' },
    { campaign: 'b', run: '5', status: 'timed-out', 'status-detail': 'Timeout' }
  ];
  const result = executeDashboardQueries([query], {
    dispatches: { source: 'dispatches', metadata, rows }
  }, ['campaign-dispatch-failure-reasons']);
  expect(result['campaign-dispatch-failure-reasons'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row.campaign}:${row['status-detail']}:${row['failed-dispatches']}`
  ).sort()).toEqual(['a:Stale:1', 'a:Timeout:2', 'b:Timeout:1']);
  expect(result['campaign-dispatch-failure-reasons'].rows[0]['failed-dispatches']).toBe(2);
});

it('counts retained campaign worker issues by status detail in the worker query', () => {
  const query = dashboard.queries.find(
    (/** @type {{ name?: string }} */ candidate) => candidate.name === 'campaign-issue-status-counts'
  );
  const rows = [
    { campaign: 'a', 'safe-output': 'i1', 'issue-status-detail': 'Open' },
    { campaign: 'a', 'safe-output': 'i2', 'issue-status-detail': 'Open' },
    { campaign: 'a', 'safe-output': 'i3', 'issue-status-detail': 'Closed: Completed' },
    { campaign: 'b', 'safe-output': 'i4', 'issue-status-detail': 'Open' }
  ];
  const result = executeDashboardQueries([query], {
    'campaign-worker-issues': { source: 'campaign-worker-issues', metadata, rows }
  }, ['campaign-issue-status-counts']);
  expect(result['campaign-issue-status-counts'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row.campaign}:${row['issue-status-detail']}:${row.issues}`
  ).sort()).toEqual(['a:Closed: Completed:1', 'a:Open:2', 'b:Open:1']);
  expect(result['campaign-issue-status-counts'].rows[0].issues).toBe(2);
});

it('counts retained workflow reports by status in the worker query', () => {
  const query = dashboard.queries.find(
    (/** @type {{ name?: string }} */ candidate) => candidate.name === 'workflow-report-status-counts'
  );
  const reports = [
    { 'workflow-route': 'o/r:a.md', 'safe-output': 's1', 'outcome-status': 'pending' },
    { 'workflow-route': 'o/r:a.md', 'safe-output': 's2', 'outcome-status': 'pending' },
    { 'workflow-route': 'o/r:a.md', 'safe-output': 's3', 'outcome-status': 'unknown' },
    { 'workflow-route': 'o/r:b.md', 'safe-output': 's4', 'outcome-status': 'pending' }
  ];
  const result = executeDashboardQueries([query], {
    'workflow-reports': { source: 'workflow-reports', metadata, rows: reports }
  }, ['workflow-report-status-counts']);
  expect(result['workflow-report-status-counts'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row['workflow-route']}:${row['outcome-status']}:${row.reports}`
  ).sort()).toEqual(['o/r:a.md:pending:2', 'o/r:a.md:unknown:1', 'o/r:b.md:pending:1']);
  expect(result['workflow-report-status-counts'].rows[0].reports).toBe(2);
});

it('counts retained campaign reports by status in the worker query', () => {
  const query = dashboard.queries.find(
    (/** @type {{ name?: string }} */ candidate) => candidate.name === 'campaign-report-status-counts'
  );
  const reports = [
    { campaign: 'a', 'safe-output': 's1', 'outcome-status': 'pending' },
    { campaign: 'a', 'safe-output': 's2', 'outcome-status': 'pending' },
    { campaign: 'a', 'safe-output': 's3', 'outcome-status': 'unknown' },
    { campaign: 'b', 'safe-output': 's4', 'outcome-status': 'pending' }
  ];
  const result = executeDashboardQueries([query], {
    'campaign-reports': { source: 'campaign-reports', metadata, rows: reports }
  }, ['campaign-report-status-counts']);
  expect(result['campaign-report-status-counts'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row.campaign}:${row['outcome-status']}:${row.reports}`
  ).sort()).toEqual(['a:pending:2', 'a:unknown:1', 'b:pending:1']);
  expect(result['campaign-report-status-counts'].rows[0].reports).toBe(2);
});

it('counts retained issue safe outputs by status detail in the worker query', () => {
  const query = dashboard.queries.find(
    (/** @type {{ name?: string }} */ candidate) => candidate.name === 'issue-status-counts'
  );
  const rows = [
    { 'entity-url': 'u1', 'issue-status-detail': 'Open' },
    { 'entity-url': 'u2', 'issue-status-detail': 'Open' },
    { 'entity-url': 'u3', 'issue-status-detail': 'Closed: Completed' },
    { 'entity-url': 'u4', 'issue-status-detail': 'Unknown' }
  ];
  const result = executeDashboardQueries([query], {
    'issue-safe-outputs': { source: 'issue-safe-outputs', metadata, rows }
  }, ['issue-status-counts']);
  expect(result['issue-status-counts'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row['issue-status-detail']}:${row.issues}`
  )).toEqual(['Open:2', 'Closed: Completed:1', 'Unknown:1']);
});

it('counts retained outcomes by disposition per safe output in the worker query', () => {
  const query = dashboard.queries.find(
    (/** @type {{ name?: string }} */ candidate) => candidate.name === 'outcome-disposition-counts'
  );
  const rows = [
    { 'safe-output': 's1', 'outcome-state': 'pending' },
    { 'safe-output': 's1', 'outcome-state': 'pending' },
    { 'safe-output': 's1', 'outcome-state': 'unknown' },
    { 'safe-output': 's2', 'outcome-state': 'accepted' }
  ];
  const result = executeDashboardQueries([query], {
    outcomes: { source: 'outcomes', metadata, rows }
  }, ['outcome-disposition-counts']);
  expect(result['outcome-disposition-counts'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row['safe-output']}:${row['outcome-state']}:${row.outcomes}`
  )).toEqual(['s1:pending:2', 's2:accepted:1', 's1:unknown:1']);
});

it('counts retained runs by workflow route, UTC day and conclusion in the worker query', () => {
  const queries = dashboard.queries.filter(
    (/** @type {{ name?: string }} */ candidate) => ['workflow-runs', 'workflow-run-conclusion-daily-counts'].includes(candidate.name ?? '')
  );
  const run = (/** @type {string} */ id, /** @type {string | null} */ startedAt, /** @type {string | null} */ conclusion, workflow = 'plan') => ({
    organization: 'octo', repository: 'api', workflow, run: id, 'started-at': startedAt, 'run-conclusion': conclusion
  });
  const result = executeDashboardQueries(queries, {
    runs: {
      source: 'runs',
      metadata,
      rows: [
        run('1', '2026-09-21T01:00:00Z', 'success'),
        run('2', '2026-09-21T23:00:00Z', 'success'),
        run('3', '2026-09-21T12:00:00Z', 'failure'),
        run('4', '2026-09-22T00:30:00Z', 'success'),
        run('5', '2026-09-22T09:00:00Z', 'success', 'other')
      ]
    }
  }, ['workflow-run-conclusion-daily-counts']);
  expect(result['workflow-run-conclusion-daily-counts'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row['workflow-route']}|${row.date}|${row['run-conclusion']}|${row.runs}`
  )).toEqual([
    'octo/api:plan|2026-09-21T00:00:00.000Z|failure|1',
    'octo/api:plan|2026-09-21T00:00:00.000Z|success|2',
    'octo/api:other|2026-09-22T00:00:00.000Z|success|1',
    'octo/api:plan|2026-09-22T00:00:00.000Z|success|1'
  ]);
});

it('counts retained runs by repository route, UTC day and conclusion in the worker query', () => {
  const queries = dashboard.queries.filter(
    (/** @type {{ name?: string }} */ candidate) => ['repository-runs', 'repository-run-conclusion-daily-counts'].includes(candidate.name ?? '')
  );
  const run = (/** @type {string} */ id, /** @type {string | null} */ startedAt, /** @type {string | null} */ conclusion, repository = 'api') => ({
    organization: 'octo', repository, workflow: 'plan', run: id, 'started-at': startedAt, 'run-conclusion': conclusion
  });
  const result = executeDashboardQueries(queries, {
    runs: {
      source: 'runs',
      metadata,
      rows: [
        run('1', '2026-09-21T01:00:00Z', 'success'),
        run('2', '2026-09-21T23:00:00Z', 'success'),
        run('3', '2026-09-21T12:00:00Z', 'failure'),
        run('4', '2026-09-22T00:30:00Z', 'success'),
        run('5', '2026-09-22T09:00:00Z', 'success', 'web')
      ]
    }
  }, ['repository-run-conclusion-daily-counts']);
  expect(result['repository-run-conclusion-daily-counts'].rows.map(
    (/** @type {Record<string, unknown>} */ row) => `${row['repository-coordinate']}|${row.date}|${row['run-conclusion']}|${row.runs}`
  )).toEqual([
    'octo/api|2026-09-21T00:00:00.000Z|failure|1',
    'octo/api|2026-09-21T00:00:00.000Z|success|2',
    'octo/api|2026-09-22T00:00:00.000Z|success|1',
    'octo/web|2026-09-22T00:00:00.000Z|success|1'
  ]);
});
