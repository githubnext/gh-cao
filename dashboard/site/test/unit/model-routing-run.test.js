import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { parseUnifiedSessionDocument } from '../../src/data/adapters/unified-session.js';
import { ingestCachedGhAwJsonl } from '../../src/data/ingest/coordinator.js';
import { processDataRequest } from '../../src/data-worker.js';
import { dashboardPagePaginatedSourceBindings } from '../../src/presenter.js';
import { executeDashboardQueries, resolveDashboardQuerySources } from '../../src/data/queries/declarative.js';
import { queryDatabaseSources } from '../../src/data/queries/database.js';
import { compileDashboardViewPayloadQueries, dashboardFormDefaultValues, resolveDashboardQueryParameters } from '../../src/data/queries/view-payload-compiler.js';
import { authoritativeDashboard } from '../authoritative-dashboard.js';
import contract from '../fixtures/model-routing-contract.json' with { type: 'json' };

const dashboard = authoritativeDashboard.dashboard;
const page = dashboard.pages.find((/** @type {{ id: string }} */ value) => value.id === contract.detail);
const required = new Set(resolveDashboardQuerySources(dashboard.queries, page.views.map((/** @type {{ data: { source: string } }} */ view) => view.data.source)));
const now = Date.parse('2026-10-18T12:00:00Z');
const usage = { inputTokens: 10, outputTokens: 2, cacheReadInputTokens: 0, cacheCreationInputTokens: 0 };

/** @param {string} type @param {Record<string, unknown>} data @param {number} [clock] @param {string} [phase] */
function event(type, data, clock = now, phase = 'agent') {
  return { type, data, provenance: { phase, timestampMs: clock, component: 'awf' } };
}

/** @param {IDBFactory} indexedDB @param {number} run @param {Record<string, unknown>[]} events @param {number} [attempt] */
async function ingest(indexedDB, run, events, attempt = 1) {
  const document = parseUnifiedSessionDocument([
    { type: 'session.format', data: { version: 1 } },
    event('workflow.info', { repository: 'octo/api', runId: run, engineId: 'copilot' }),
    ...events
  ].map((row) => JSON.stringify(row)).join('\n'), 'usage/aw_session.jsonl', { runId: String(run), attempt });
  await ingestCachedGhAwJsonl(indexedDB, JSON.stringify({
    schema_version: 5, kind: 'run',
    run: { run_id: run, run_attempt: attempt, organization: 'octo', repository: 'octo/api',
      workflow_name: 'Worker', workflow_path: '.github/workflows/worker.lock.yml',
      url: `https://github.com/octo/api/actions/runs/${run}`,
      created_at: new Date(now).toISOString(), updated_at: new Date(now).toISOString(),
      status: 'completed', conclusion: 'success',
      cao_unified_session: { version: 1, path: 'usage/aw_session.jsonl', ...document } }
  }), { now });
}

/** @param {Record<string, string|number|boolean>} [values] */
function definitions(values = {}) {
  return /** @type {Array<Record<string, unknown>>} */ (resolveDashboardQueryParameters(
    dashboard.queries.filter((/** @type {{ name: string }} */ query) => required.has(query.name)),
    { ...dashboardFormDefaultValues(page.form), ...values }));
}

/** @param {IDBFactory} indexedDB @param {string} run @param {string} viewId @param {Record<string, string|number|boolean>} [values] */
async function viewResult(indexedDB, run, viewId, values = {}) {
  vi.stubGlobal('indexedDB', indexedDB);
  const queries = definitions(values);
  const view = page.views.find((/** @type {{ id: string }} */ value) => value.id === viewId);
  const payload = compileDashboardViewPayloadQueries(page, page.id, {
    queries, viewId, sourceNames: [view.data.source], routeParameters: { 'routing-run': run }
  });
  const result = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (await processDataRequest({
    operation: 'load-dashboard-query-sources', sources: {}, queries: [...queries, ...payload.queries], sourceNames: payload.aliases
  }));
  expect(Object.keys(result)).toEqual(payload.aliases);
  expect(result[payload.aliases[0]].metadata.availability).not.toBe('unavailable');
  return result[payload.aliases[0]];
}

describe('run-scoped model routing', () => {
  afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); });

  it('matches late-scoped canonical outputs for complete, partial, empty and missing runs', async () => {
    const indexedDB = new IDBFactory();
    const receipt = event('session.collection', {
      sources: [{ path: 'firewall/agent/token-usage.jsonl', phase: 'agent', component: 'firewall', events: 4 }]
    }, now, 'conclusion');
    await ingest(indexedDB, 1, [
      receipt,
      event('firewall.model_routing', { stage: 'selection', selectedModel: 'old', selectedEffort: 'low' }),
      event('firewall.model_routing', { stage: 'selection', selectedModel: 'gpt-5', selectedEffort: 'high' }, now + 1),
      event('subagent.request', { requestId: 'exact', agentName: 'exact-owner', model: 'gpt-5', usage }),
      event('subagent.request', { requestId: 'engine-a', agentName: 'first-owner', model: 'gpt-5', usage }),
      event('subagent.request', { requestId: 'engine-b', agentName: 'second-owner', model: 'gpt-5', usage }),
      event('firewall.model_routing', { stage: 'request', requestId: 'exact', routed: 'as_selected' }),
      event('firewall.token_usage', { requestId: 'exact', model: 'gpt-5', usage, aic: 0 }),
      event('firewall.token_usage', { requestId: 'proxy-a', model: 'gpt-5', usage, aic: 2 }),
      event('firewall.token_usage', { requestId: 'proxy-b', model: 'gpt-5', usage, aic: 3 }),
      event('firewall.token_usage', { requestId: 'classifier', purpose: 'routing_classification', aic: 1 }),
      event('usage.report', { requestId: 'classifier', purpose: 'routing_classification', aic: 900 }),
      event('usage.report', { requestId: 'detection', aic: 2 }, now, 'detection'),
      event('usage.report', { requestId: 'eval', aic: 3 }, now, 'evals'),
      ...['main', 'reviewer'].map(role => event('model.resolution', {
        engine: 'copilot', role, configured_model: 'small', resolved_model: 'gpt-5', status: 'resolved'
      }))
    ]);
    await ingest(indexedDB, 2, [receipt, event('firewall.token_usage', { requestId: 'unknown' })]);
    await ingest(indexedDB, 3, []);
    await ingest(indexedDB, 4, [
      event('firewall.model_routing', { stage: 'selection', selectedModel: 'unrelated' }),
      event('subagent.request', { requestId: 'engine-a', agentName: 'wrong-owner', model: 'gpt-5', usage }),
      event('firewall.token_usage', { requestId: 'proxy-a', model: 'gpt-5', usage, aic: 999 })
    ]);
    const canonical = await queryDatabaseSources(indexedDB, {}, ['audits', 'routing-aggregates']);
    for (const run of [1, 2, 3, 999]) {
      for (const view of page.views) {
        const expectedName = 'late-scoped-expected';
        const expected = executeDashboardQueries([...definitions(), {
          name: expectedName, from: view.data.source,
          filter: { predicates: [{ field: 'routing-run-key', equals: `octo/api:${run}` }] }
        }], canonical, [expectedName])[expectedName];
        const result = await viewResult(indexedDB, `octo/api:${run}`, view.id);
        expect(result.rows, `${view.id}: run ${run}`).toEqual(expected.rows);
      }
    }
    expect((await viewResult(indexedDB, 'octo/api:1', 'routing-run-attribution')).rows).toMatchObject([
      { bucket: 'subagent_exact', aic: 0, 'agent-name': 'exact-owner' },
      { bucket: 'subagent_correlated', aic: 2, 'agent-name': 'first-owner' },
      { bucket: 'subagent_correlated', aic: 3, 'agent-name': 'second-owner' },
      { bucket: 'classifier', aic: 1 }, { bucket: 'detection', aic: 2 }, { bucket: 'evals', aic: 3 }
    ]);
    expect((await viewResult(indexedDB, 'octo/api:2', 'routing-run-cost')).rows).toMatchObject([
      { 'cost-complete': false, 'complete-aic': null, 'missing-cost-records': 1 }
    ]);
    for (const run of ['', 'not/a/run', 'octo/api:999']) {
      for (const view of page.views) expect((await viewResult(indexedDB, run, view.id)).rows).toEqual([]);
    }
    // Run identity alone scopes the drill-down, so overview filters can never hide a linked run.
    expect(page.form).toBeUndefined();
    expect(dashboard.queries.filter((/** @type {{ name: string, parameters?: unknown[] }} */ query) => required.has(query.name) && query.parameters)
      .map((/** @type {{ name: string }} */ query) => query.name)).toEqual([]);
  });

  it('reads only the selected audit partition and stays fresh when the attempt changes', async () => {
    const indexedDB = new IDBFactory();
    await ingest(indexedDB, 1, [event('firewall.token_usage', { requestId: 'old', aic: 10 })]);
    for (let run = 2; run <= 30; run++) {
      await ingest(indexedDB, run, Array.from({ length: 12 }, (_, index) => event('firewall.token_usage', {
        requestId: `unrelated-${index}`, aic: 999
      })));
    }
    const reads = vi.spyOn(IDBObjectStore.prototype, 'getAll');
    const indexes = vi.spyOn(IDBIndex.prototype, 'getAll');
    for (const viewId of contract['detail-views']) {
      reads.mockClear();
      indexes.mockClear();
      await viewResult(indexedDB, 'octo/api:1', viewId);
      expect(reads.mock.contexts.map(store => /** @type {IDBObjectStore} */ (store).name)).not.toContain('audits');
      const auditReads = indexes.mock.contexts.flatMap((value, index) => {
        const source = /** @type {IDBIndex} */ (value);
        return source.objectStore.name === 'audits' ? [{ source, request: indexes.mock.results[index].value }] : [];
      });
      expect(auditReads).toHaveLength(contract['detail-audit-read-bound']);
      for (const read of auditReads) {
        expect(read.source.name).toBe('byRun');
        expect(read.request.result).toHaveLength(3);
      }
    }
    vi.restoreAllMocks();
    await ingest(indexedDB, 1, [event('firewall.token_usage', { requestId: 'new', aic: 2 })], 2);
    expect((await viewResult(indexedDB, 'octo/api:1', 'routing-run-attribution')).rows)
      .toMatchObject([{ 'correlation-id': 'new', aic: 2 }]);
    expect((await viewResult(indexedDB, 'octo/api:2', 'routing-run-attribution')).rows).toHaveLength(12);
  });

  it('pages through long runs to the last request, charge and adaptive decision', async () => {
    const indexedDB = new IDBFactory();
    vi.stubGlobal('indexedDB', indexedDB);
    await ingest(indexedDB, 1, [
      ...Array.from({ length: 501 }, (_, index) => [
        event('firewall.model_routing', { stage: 'request', requestId: `r${index}`, routed: 'as_selected' }, now + index),
        event('firewall.token_usage', { requestId: `r${index}`, aic: 1 }, now + index)
      ]).flat(),
      { type: 'firewall.adaptive_routing', data: { mode: 'live', role: 'probe' },
        provenance: { component: 'firewall', phase: 'agent', timestampMs: now + 501,
          path: 'sandbox/firewall/logs/api-proxy-logs/adaptive-selection.jsonl' } }
    ]);
    const bindings = dashboardPagePaginatedSourceBindings(authoritativeDashboard, page.id);
    for (const viewId of ['routing-run-requests', 'routing-run-attribution', 'routing-run-timeline']) {
      const payload = compileDashboardViewPayloadQueries(page, page.id, {
        queries: definitions(), viewId, routeParameters: { 'routing-run': 'octo/api:1' }
      });
      const name = payload.aliases[0];
      expect(bindings[name]?.viewId).toBe(viewId);
      const rows = [];
      let token;
      do {
        const sources = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (await processDataRequest({
          operation: 'load-dashboard-query-sources', sources: {}, queries: payload.queries, sourceNames: [name],
          pagination: { [name]: { limit: 250, continuationToken: token } }
        }));
        rows.push(...sources[name].rows);
        token = sources[name].continuationToken;
      } while (token && rows.length < 1100);
      expect(token).toBeUndefined();
      if (viewId === 'routing-run-timeline') {
        expect(rows.slice(1002)).toContainEqual(expect.objectContaining({
          'event-type': 'firewall.adaptive_routing', 'routing-adaptive-role': 'probe'
        }));
      } else {
        expect(rows).toHaveLength(501);
        expect(rows).toContainEqual(expect.objectContaining({ 'correlation-id': 'r500' }));
      }
    }
  });

  it('keeps the Run baseline comparison visible after its Audit detail expires', async () => {
    const indexedDB = new IDBFactory();
    await ingest(indexedDB, 1, [
      event('firewall.model_routing', { stage: 'selection', selectedModel: 'gpt-5' }),
      { type: 'firewall.adaptive_routing', data: { mode: 'live', role: 'serve', scope: 'copilot/cost/shared',
        generation: 'v1', selected: 'p/gpt-5@high', ordinary: 'p/gpt-6@high', incumbent: { after: 'p/gpt-5@high' },
        reason: 'incumbent' }, provenance: { component: 'firewall', phase: 'agent', timestampMs: now,
        path: 'sandbox/firewall/logs/api-proxy-logs/adaptive-selection.jsonl' } },
      event('workflow.job_result', { jobId: 'agent', result: 'success' }),
      event('model.baseline_estimate', { baselineModel: 'claude-sonnet-5.5', aic: 6, complete: true, mainRequests: 1 }),
      event('firewall.model_routing', { stage: 'request', requestId: 'main', routed: 'as_selected' }),
      event('firewall.token_usage', { requestId: 'main', aic: 1 })
    ]);
    const summary = async () => (await viewResult(indexedDB, 'octo/api:1', 'routing-run-cost')).rows;
    const retained = { 'baseline-model': 'claude-sonnet-5.5', 'baseline-aic': 6, 'baseline-complete': true,
      'main-aic': 1, 'estimated-savings': 5, 'selection-path': 'Adaptive incumbent', 'agent-result': 'success',
      'adaptive-role': 'serve', 'adaptive-incumbent': 'gpt-5@high', 'adaptive-cohort': 'copilot/cost/shared@v1',
      'adaptive-steered': true, 'run-link': 'https://github.com/octo/api/actions/runs/1' };
    expect(await summary()).toMatchObject([{ ...retained, 'routing-adaptive-ordinary': 'gpt-6@high',
      'routing-adaptive-reason': 'incumbent' }]);
    const { maintainCanonicalDatabase } = await import('../../src/data/storage/indexeddb.js');
    await maintainCanonicalDatabase(indexedDB, { now: now + 8 * 86400000, maxDatabaseBytes: Number.MAX_SAFE_INTEGER });
    expect(await summary()).toMatchObject([{ ...retained, 'routing-adaptive-ordinary': null, 'routing-adaptive-reason': null }]);
    for (const view of contract['detail-views'].filter(id => id !== 'routing-run-cost')) {
      expect((await viewResult(indexedDB, 'octo/api:1', view)).rows).toEqual([]);
    }
  });
});
