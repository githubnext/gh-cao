// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { authoritativeDashboard } from '../authoritative-dashboard.js';
import maintenanceNavigationContract from '../fixtures/maintenance-navigation-contract.json' with { type: 'json' };
import { processDataRequest } from '../../src/data-worker.js';
import { compileDashboardViewPayloadQueries } from '../../src/data/queries/view-payload-compiler.js';
import { renderDashboardNavigation, syncDashboardNavigationIndicators } from '../../src/components/dashboard-navigation.js';
import { dashboardPagePaginatedSourceBindings } from '../../src/presenter.js';
import { bindSourceContinuations, continuationRequests } from '../../src/data/continuation.js';

const queryCanonicalDatabaseDiagnostics = vi.hoisted(() => vi.fn().mockResolvedValue({
  schemaVersion: 13,
  counts: {
    campaigns: 0,
    repositories: 0,
    workflows: 0,
    runs: 0,
    domains: 0,
    tools: 0,
    audits: 0,
    issues: 0
  },
  relationshipErrors: [],
  duplicateRecordIds: {
    campaigns: [],
    repositories: [],
    workflows: [],
    runs: [],
    domains: [],
    tools: [],
    audits: [],
    issues: []
  }
}));
vi.mock('../../src/data-processor.js', async () => ({
  ...await vi.importActual('../../src/data-processor.js'),
  queryCanonicalDatabaseDiagnostics
}));

import { renderConfigurationView } from '../../src/components/configuration-view.js';
import { renderDataView } from '../../src/components/data-view.js';
import { setDeclaredCliActions } from '../../src/components/cli-actions.js';
import { renderUiElementAsync } from '../../src/components/ui-elements.js';
import { setAutomaticDashboardDataUpdatesEnabled } from '../../src/dashboard-data-updates.js';
import { fullDebugUrl, isDebugEnabled } from '../../src/debug.js';

const metadata = /** @type {import('../../src/presenter.js').SourceMetadata} */ ({
  'source-id': 'configuration-fixture',
  'source-kind': 'fixture',
  'as-of': '2026-09-05T09:00:00Z',
  'retrieved-at': '2026-09-05T09:01:00Z',
  completeness: 'complete',
  freshness: 'fresh',
  availability: 'available'
});

/** @param {Record<string, unknown>} row */
function context(row) {
  return /** @type {import('../../src/components/ui-elements.js').ElementRenderContext} */ ({
    pageId: 'configuration',
    title: 'Control policy',
    description: 'Explained configuration.',
    sourceNames: ['configuration-policy'],
    sources: {
      'configuration-policy': {
        source: 'configuration-policy',
        rows: [row],
        metadata
      }
    },
    contextDetails: [],
    headingTag: 'h3'
  });
}

describe('Configuration dashboard view', () => {
  it('paginates full-view Updates card lists through worker queries for a 10,000-repository fleet', async () => {
    const dashboard = authoritativeDashboard.dashboard;
    const sources = {
      repositories: { source: 'repositories', metadata, rows: Array.from({ length: 10_000 }, (_, i) => ({
        organization: 'octo', repository: `repo-${String(i).padStart(5, '0')}`,
        'repository-coordinate': `octo/repo-${String(i).padStart(5, '0')}`
      })) },
      workflows: { source: 'workflows', metadata, rows: [] },
      campaigns: { source: 'campaigns', metadata, rows: [] }
    };
    const views = maintenanceNavigationContract.navigation.pages.flatMap((id) => {
      const page = dashboard.pages.find((/** @type {{ id: string }} */ page) => page.id === id);
      const bindings = dashboardPagePaginatedSourceBindings(authoritativeDashboard, id);
      const lists = page.views.filter((/** @type {{ mark: string }} */ view) => view.mark === 'list');
      expect(Object.values(bindings).map((binding) => binding.viewId)).toEqual(lists.map((/** @type {{ id: string }} */ view) => view.id));
      expect(page['view-mode-control']).toBe(false);
      for (const view of lists) expect(view).toMatchObject({ mark: 'list', layout: 'full-view', 'lazy-list': true, list: { style: 'entity-cards' } });
      return lists;
    });
    expect(views.map((/** @type {{ id: string }} */ view) => view.id)).toEqual(maintenanceNavigationContract['card-lists']);
    const page = dashboard.pages.find((/** @type {{ id: string }} */ page) => page.id === 'maintenance');
    const payload = compileDashboardViewPayloadQueries(page, page.id, { queries: dashboard.queries });
    const alias = payload.aliases[0];
    const loadPage = vi.fn(async (_names, pagination) => /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (
      structuredClone(await processDataRequest({ operation: 'execute-dashboard-queries', queries: payload.queries, sourceNames: payload.aliases, sources, pagination }))
    ));
    const initial = await loadPage(payload.aliases, continuationRequests(payload.aliases));
    const complete = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (
      await processDataRequest({ operation: 'execute-dashboard-queries', queries: payload.queries, sourceNames: payload.aliases, sources })
    )[alias];
    const bound = bindSourceContinuations(initial, payload.aliases, loadPage)[alias];
    if (!bound.loadContinuation || !bound.continuationToken) throw new Error('Missing repository continuation');
    expect(bound.rows).toHaveLength(maintenanceNavigationContract['page-size']);
    expect(bound.rows).toEqual(complete.rows.slice(0, 25));
    expect(loadPage).toHaveBeenCalledTimes(1);
    const view = page.views.find((/** @type {{ mark: string }} */ view) => view.mark === 'list');
    const root = renderDataView(view.mark, {
      pageId: page.id, title: view.title, view, sourceName: view.data.source,
      cardTemplates: Object.fromEntries(dashboard['card-templates'].map((/** @type {{ id: string }} */ template) => [template.id, template])),
      rows: bound.rows, metadata: bound.metadata, contextDetails: [], headingTag: 'h3',
      continuation: { token: bound.continuationToken, totalRows: 10_000, load: bound.loadContinuation },
      prepareTableRows: (rows) => rows, buildChartPoints: () => [], prepareChartPoints: () => [], toText: String
    });
    if (!root) throw new Error('Missing Updates card list');
    document.body.append(root);
    try {
      expect(root.querySelectorAll('table')).toHaveLength(0);
      expect(root.querySelectorAll('.entity-card-list-card')).toHaveLength(25);
      const next = await bound.loadContinuation(bound.continuationToken);
      expect(next.metadata).toMatchObject({ availability: 'available', 'total-row-count': 10_000 });
      expect(next.rows).toHaveLength(25);
      expect(next.rows).toEqual(complete.rows.slice(25, 50));
      expect(loadPage).toHaveBeenCalledTimes(2);
      expect(root.textContent).not.toContain('repo-09999');
    } finally {
      root.remove();
    }
  });

  it('renders three independent Updates navigation entries with scoped worker-backed indicators', () => {
    const dashboard = authoritativeDashboard.dashboard;
    const root = renderDashboardNavigation(dashboard.pages, dashboard.title, dashboard.navigation);
    document.body.append(root);
    try {
      const section = root.querySelector('[data-nav-section="Updates"]');
      if (!section) throw new Error('Missing Updates navigation section');
      const pages = maintenanceNavigationContract.navigation.pages.map((id) =>
        dashboard.pages.find((/** @type {{ id: string }} */ page) => page.id === id));
      expect([...section.querySelectorAll('a')].map((link) => link.textContent?.trim()))
        .toEqual(maintenanceNavigationContract.labels);
      for (const [index, page] of pages.entries()) {
        expect(page.route).toBeUndefined();
        expect(root.querySelector(`[data-mobile-nav-page-id="${page.id}"]`)?.textContent?.trim())
          .toBe(maintenanceNavigationContract.labels[index]);
      }
      const sourceNames = pages.flatMap((page) => page['navigation-indicator'].any);
      for (const [index, sources] of [
        { repositories: { source: 'repositories', rows: maintenanceNavigationContract.repositories, metadata },
          workflows: { source: 'workflows', rows: maintenanceNavigationContract['repository-workflows'], metadata } },
        { workflows: { source: 'workflows', rows: maintenanceNavigationContract['standalone-workflows'], metadata } },
        { campaigns: { source: 'campaigns', rows: maintenanceNavigationContract.campaigns, metadata } }
      ].entries()) {
        const results = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (
          processDataRequest({ operation: 'execute-dashboard-queries', queries: dashboard.queries, sourceNames, sources })
        );
        syncDashboardNavigationIndicators(root, dashboard.pages, results);
        for (const [pageIndex, page] of pages.entries()) {
          const label = maintenanceNavigationContract.labels[pageIndex] + (pageIndex === index ? ', updates available' : '');
          expect(root.querySelector(`[data-nav-page-id="${page.id}"]`)?.getAttribute('aria-label')).toBe(label);
          expect(root.querySelector(`[data-mobile-nav-page-id="${page.id}"]`)?.getAttribute('aria-label')).toBe(label);
        }
      }
    } finally {
      root.remove();
    }
  });

  it('declares selection commands mapped to the same row actions without unscoped update-all controls', () => {
    const dashboard = authoritativeDashboard.dashboard;
    for (const [index, id] of maintenanceNavigationContract.navigation.pages.entries()) {
      const page = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === id);
      expect(page.views).toHaveLength(2);
      const view = page.views.find((/** @type {{ mark: string }} */ view) => view.mark === 'list');
      expect(view.list.action).toBeUndefined();
      expect(view.actions ?? []).not.toEqual(expect.arrayContaining(['upgrade-repository']));
      expect(view.data.source).not.toMatch(/sweep/);
      expect(view.list.selection.commands).toEqual(maintenanceNavigationContract['selection-commands'][index]);
      const card = dashboard['card-templates'].find((/** @type {{ id: string }} */ candidate) => candidate.id === view.list.card);
      for (const command of view.list.selection.commands) {
        expect(card.actions).toEqual(expect.arrayContaining([expect.objectContaining({ action: command })]));
      }
    }
  });

  it('keeps exact campaign-owned workflow source updates actionable and reflected in the Updates indicator', () => {
    const dashboard = authoritativeDashboard.dashboard;
    const page = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === 'maintenance-workflows');
    const payload = compileDashboardViewPayloadQueries(page, page.id, {
      viewId: 'maintenance-standalone-workflows', sourceNames: ['maintenance-workflows'], queries: dashboard.queries
    });
    const rows = [
      { organization: 'octo', repository: 'target', workflow: 'review.md', 'workflow-name': 'Review', campaign: 'operations', 'workflow-role': 'worker',
        'workflow-source-kind': 'source-managed', 'workflow-source': 'acme/workflows/review', 'workflow-source-version': 'v1',
        'workflow-source-current-version': 'v2', 'workflow-source-update-state': 'update-available' },
      { organization: 'octo', repository: 'target', workflow: 'review-extended.md', 'workflow-name': 'Review extended',
        'workflow-source-kind': 'source-managed', 'workflow-source': '', 'workflow-source-version': 'v1',
        'workflow-source-current-version': 'v2', 'workflow-source-update-state': 'update-available' },
      { organization: 'octo', repository: 'target', workflow: 'misleading.md.yml', 'workflow-name': 'Registry',
        'workflow-source-kind': 'registry' }
    ];
    const results = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (processDataRequest({
      operation: 'execute-dashboard-queries', queries: payload.queries, sourceNames: payload.aliases,
      sources: { workflows: { source: 'workflows', rows, metadata } }
    }));
    expect(results[payload.aliases[0]].rows).toEqual([
      expect.objectContaining({ workflow: 'review-extended.md', 'repository-coordinate': 'octo/target', 'workflow-update-action-visible': false }),
      expect.objectContaining({ workflow: 'review.md', 'repository-coordinate': 'octo/target', 'workflow-source-kind': 'source-managed', 'workflow-update-action-visible': true })
    ]);
    const indicator = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (processDataRequest({
      operation: 'execute-dashboard-queries', queries: dashboard.queries, sourceNames: ['maintenance-standalone-updates'],
      sources: { workflows: { source: 'workflows', rows, metadata } }
    }));
    expect(indicator['maintenance-standalone-updates'].rows).toEqual([{ 'workflow-update-action-visible': true }]);
  });

  it('resolves repository home drills through the worker view-payload boundary and fails closed without evidence', () => {
    const dashboard = authoritativeDashboard.dashboard;
    const page = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === 'maintenance');
    const payload = compileDashboardViewPayloadQueries(page, page.id, {
      viewId: 'maintenance-repositories', sourceNames: ['maintenance-repositories'], queries: dashboard.queries
    });
    expect(payload.aliases).toHaveLength(1);
    for (const available of [true, false]) {
      const results = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (processDataRequest({
        operation: 'execute-dashboard-queries',
        queries: payload.queries,
        sourceNames: payload.aliases,
        sources: available ? {
          repositories: { source: 'repositories', rows: maintenanceNavigationContract.repositories, metadata },
          workflows: { source: 'workflows', rows: maintenanceNavigationContract['repository-workflows'], metadata }
        } : {}
      }));
      const result = results[payload.aliases[0]];
      expect(result.metadata.availability).toBe(available ? 'available' : 'unavailable');
      if (available) {
        expect(result.rows).toHaveLength(maintenanceNavigationContract['repository-homes'].length);
        expect(result.rows).toMatchObject(maintenanceNavigationContract['repository-homes']);
        vi.stubGlobal('__CLI_QUEUE__', true);
        setDeclaredCliActions(dashboard['cli-actions']);
        try {
          const view = page.views.find((/** @type {{ mark: string }} */ view) => view.mark === 'list');
          const rendered = renderDataView(view.mark, {
            pageId: page.id, title: view.title, view,
            sourceName: view.data.source, rows: result.rows,
            cardTemplates: Object.fromEntries(dashboard['card-templates'].map(
              (/** @type {{ id: string }} */ template) => [template.id, template]
            )),
            metadata: result.metadata, contextDetails: [], headingTag: 'h3',
            prepareTableRows: (rows) => rows, buildChartPoints: () => [],
            prepareChartPoints: () => [], toText: String
          });
          const cards = [...(rendered?.querySelectorAll('.entity-card-list-card') ?? [])];
          expect(cards).toHaveLength(maintenanceNavigationContract['repository-homes'].length);
          expect(cards.map((card) => card.querySelectorAll('.cli-action-trigger').length))
            .toEqual([3, 3, 3, 3, 4]);
        } finally {
          setDeclaredCliActions([]);
          vi.unstubAllGlobals();
        }
      } else {
        expect(result.rows).toEqual([]);
      }
    }
  });

  it('filters campaign packages by update availability and registration through the worker query', () => {
    const page = authoritativeDashboard.dashboard.pages.find((/** @type {{ id: string }} */ candidate) =>
      candidate.id === 'maintenance-campaigns');
    const view = page.views.find((/** @type {{ mark: string }} */ view) => view.mark === 'list');
    expect(view['filter-bar'].filters.map((/** @type {{ id: string }} */ control) => control.id))
      .toEqual(['update', 'status']);
    const campaigns = [...maintenanceNavigationContract.campaigns, {
      campaign: 'paused', 'campaign-name': 'Paused', 'campaign-source': 'acme/catalog/paused',
      'campaign-version': '1', 'campaign-current-version': '2',
      'campaign-update-state': 'update-available', 'campaign-registration': 'false'
    }];
    /** @param {Record<string, string[]>} [filters] */
    const run = (filters) => {
      const payload = compileDashboardViewPayloadQueries(page, page.id, {
        viewId: view.id, queries: authoritativeDashboard.dashboard.queries,
        queryContext: filters ? { viewFilters: { [view.id]: filters } } : undefined
      });
      const results = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (
        processDataRequest({
          operation: 'execute-dashboard-queries', queries: payload.queries, sourceNames: payload.aliases,
          sources: { campaigns: { source: 'campaigns', rows: campaigns, metadata } }
        })
      );
      return payload.aliases.map((alias) => results[alias].rows);
    };
    const [all, updateOptions, statusOptions] = run();
    expect(all.map((row) => row.campaign)).toEqual(['local', 'operations', 'paused']);
    expect(updateOptions.map((row) => row['campaign-update-filter'])).toEqual(['No update available', 'Update available']);
    expect(statusOptions.map((row) => row['campaign-activity'])).toEqual(['Active', 'Inactive']);
    expect(run({ 'campaign-update-filter': ['Update available'] })[0].map((row) => row.campaign))
      .toEqual(['operations', 'paused']);
    expect(run({ 'campaign-activity': ['Inactive'] })[0].map((row) => row.campaign)).toEqual(['paused']);
    expect(run({ 'campaign-update-filter': ['Update available'], 'campaign-activity': ['Active'] })[0]
      .map((row) => row.campaign)).toEqual(['operations']);
  });

  it('renders campaign and standalone source updates only when exact provenance is actionable', () => {
    const dashboard = authoritativeDashboard.dashboard;
    const page = dashboard.pages.find((/** @type {{ id: string }} */ candidate) =>
      candidate.id === 'maintenance-campaigns');
    const workflowPage = dashboard.pages.find((/** @type {{ id: string }} */ candidate) =>
      candidate.id === 'maintenance-workflows');
    const templates = Object.fromEntries(dashboard['card-templates'].map(
      (/** @type {{ id: string }} */ template) => [template.id, template]
    ));
    vi.stubGlobal('__CLI_QUEUE__', true);
    setDeclaredCliActions(dashboard['cli-actions']);
    try {
      /** @type {Record<string, number[]>} */
      const expectedActions = {
        'maintenance-campaigns': [1, 2],
        'maintenance-standalone-workflows': [2, 2, 3]
      };
      for (const owner of [page, workflowPage]) for (const view of owner.views.filter((/** @type {{ mark: string }} */ view) => view.mark === 'list')) {
        const payload = compileDashboardViewPayloadQueries(owner, owner.id, {
          viewId: view.id, sourceNames: [view.data.source], queries: dashboard.queries
        });
        const results = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (
          processDataRequest({
            operation: 'execute-dashboard-queries',
            queries: payload.queries,
            sourceNames: payload.aliases,
            sources: {
              campaigns: { source: 'campaigns', rows: maintenanceNavigationContract.campaigns, metadata },
              workflows: { source: 'workflows', rows: maintenanceNavigationContract['standalone-workflows'], metadata }
            }
          })
        );
        const result = results[payload.aliases[0]];
        const rendered = renderDataView(view.mark, {
          pageId: page.id, title: view.title, view,
          sourceName: view.data.source, rows: result.rows,
          cardTemplates: templates,
          metadata: result.metadata, contextDetails: [], headingTag: 'h3',
          prepareTableRows: (rows) => rows, buildChartPoints: () => [],
          prepareChartPoints: () => [], toText: String
        });
        expect([...(rendered?.querySelectorAll('.entity-card-list-card') ?? [])]
          .map((card) => card.querySelectorAll('.cli-action-trigger').length))
          .toEqual(expectedActions[view.id]);
      }

      const standalonePayload = compileDashboardViewPayloadQueries(workflowPage, workflowPage.id, {
        viewId: 'maintenance-standalone-workflows',
        sourceNames: ['maintenance-workflows'],
        queries: dashboard.queries
      });
      const standalone = /** @type {Record<string, import('../../src/presenter.js').LogicalSourceInput>} */ (
        processDataRequest({
          operation: 'execute-dashboard-queries',
          queries: standalonePayload.queries,
          sourceNames: standalonePayload.aliases,
          sources: {
            workflows: { source: 'workflows', rows: maintenanceNavigationContract['standalone-workflows'], metadata }
          }
        })
      )[standalonePayload.aliases[0]].rows;
      expect(standalone.map((row) => ({
        workflow: row['workflow-name'],
        kind: row['workflow-source-kind'],
        repository: row['repository-coordinate'],
        action: row['workflow-update-action-visible']
      }))).toEqual([
        {
          workflow: 'Incomplete',
          kind: 'source-managed',
          repository: 'acme/control',
          action: false
        },
        {
          workflow: 'Local',
          kind: 'local',
          repository: 'acme/control',
          action: false
        },
        {
          workflow: 'Review',
          kind: 'source-managed',
          repository: 'acme/control',
          action: true
        }
      ]);
    } finally {
      setDeclaredCliActions([]);
      vi.unstubAllGlobals();
    }
  });

  it('disables hourly data downloads when Periodic Background Sync is unsupported', () => {
    localStorage.clear();
    const rendered = renderConfigurationView(context({
      document: { version: 1 },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    const checkbox = rendered.querySelector('#configuration-automatic-dashboard-data-updates');
    if (!(checkbox instanceof HTMLInputElement)) throw new Error('automatic update checkbox did not render');
    document.body.append(rendered);
    expect(checkbox.disabled).toBe(true);
    expect(rendered.querySelector('.configuration-browser-setting-status')?.textContent)
      .toContain('Periodic Background Sync is not supported');
  });

  it('renders browser settings without local database queries', () => {
    localStorage.clear();
    const rendered = renderConfigurationView(context({ document: { version: 1 }, raw: '', diagnostics: [] }));

    if (!rendered) throw new Error('configuration view did not render');

    const theme = rendered.querySelector('.theme-control-options');
    expect(rendered.children[1]?.querySelector('#configuration-appearance-heading')?.textContent).toBe('Appearance');
    expect(theme?.getAttribute('role')).toBe('group');
    expect(theme?.getAttribute('aria-label')).toBe('Theme');
    expect([...rendered.querySelectorAll('[data-theme-value]')].map((button) => button.textContent))
      .toEqual(['System', 'Light', 'Dark']);
    expect(rendered.querySelector('.configuration-database-counts')).toBeNull();
    expect(rendered.querySelector('.reset-dashboard-trigger')).not.toBeNull();
    expect(rendered.querySelector('a[href="#page-indexing"]')).toBeNull();
    const debugSettings = rendered.querySelector('.configuration-debug-settings');
    expect(debugSettings).toBe(rendered.lastElementChild);
    const debugLink = debugSettings?.querySelector('a');
    expect(debugLink?.textContent).toBe('Relaunch with debugging');
    expect(debugLink?.getAttribute('href')).toBe(fullDebugUrl());
  });

  it('copies captured console logs', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText }
    });
    const rendered = renderConfigurationView(context({
      document: { version: 1 },
      raw: '',
      diagnostics: []
    }));
    const button = rendered?.querySelector('.configuration-debug-settings button');
    if (!(button instanceof HTMLButtonElement)) throw new Error('copy console logs button did not render');

    button.click();

    await vi.waitFor(() => expect(writeText).toHaveBeenCalledOnce());
    expect(writeText.mock.calls[0][0]).toBe('No console entries captured.');
    await vi.waitFor(() => expect(rendered?.querySelector('.configuration-debug-settings output')?.textContent)
      .toBe('Console logs copied.'));
  });

  it('hides debugging controls in installed app mode', () => {
    Object.defineProperty(navigator, 'standalone', { configurable: true, value: true });
    const rendered = renderConfigurationView(context({
      document: { version: 1 },
      raw: '',
      diagnostics: []
    }));

    expect(rendered?.querySelector('.configuration-debug-settings')).toBeNull();
    delete /** @type {Navigator & { standalone?: boolean }} */ (navigator).standalone;
  });

  it('renders repository actions when the settings view is activated lazily', () => {
    setDeclaredCliActions([{
      id: 'update-repository',
      label: 'Update',
      icon: 'sync',
      command: 'gh aw update --repo {{repository}}',
      placement: 'settings'
    }], {
      canExecute: false,
      templateValues: { repository: 'octo/example' }
    });

    const rendered = renderConfigurationView(context({
      document: { version: 1 },
      raw: '',
      diagnostics: []
    }));

    expect(rendered?.querySelector('.cli-actions-settings')).not.toBeNull();
    expect(rendered?.querySelector('.cli-action-trigger')?.textContent).toContain('Update');
    rendered?.querySelector('.cli-action-trigger')?.dispatchEvent(new MouseEvent('click'));
    expect(rendered?.querySelector('.cli-action-command')?.textContent)
      .toBe('gh aw update --repo octo/example');
    setDeclaredCliActions([]);
  });

  it('keeps repository actions available when policy data is unavailable', () => {
    setDeclaredCliActions([{
      id: 'upgrade-repository',
      label: 'Upgrade',
      icon: 'download',
      command: 'gh aw upgrade --repo {{repository}}',
      placement: 'settings'
    }], {
      templateValues: { repository: 'octo/example' }
    });
    const rendered = renderConfigurationView({
      ...context({}),
      sources: {}
    });

    expect(rendered?.querySelector('.cli-action-trigger')?.textContent).toContain('Upgrade');
    expect(rendered?.textContent).toContain('The policy cannot be edited');
    setDeclaredCliActions([]);
  });

  it('reflects background registration failures while the setting is mounted', () => {
    localStorage.setItem('central-agentic-ops.dashboard.automatic-data-updates', 'true');
    localStorage.setItem('central-agentic-ops.dashboard.background-data-updates-active', 'true');
    const rendered = renderConfigurationView(context({
      document: { version: 1 },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);
    const checkbox = /** @type {HTMLInputElement | null} */ (
      rendered.querySelector('#configuration-automatic-dashboard-data-updates')
    );

    setAutomaticDashboardDataUpdatesEnabled(false);

    expect(checkbox?.checked).toBe(false);
    expect(rendered.querySelector('.configuration-browser-setting-status')?.textContent)
      .toContain('Periodic Background Sync is not supported');
    rendered.remove();
  });

  it('stops reacting to background update status once the setting detaches from the document', async () => {
    localStorage.setItem('central-agentic-ops.dashboard.automatic-data-updates', 'true');
    localStorage.setItem('central-agentic-ops.dashboard.background-data-updates-active', 'true');
    const rendered = renderConfigurationView(context({
      document: { version: 1 },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);
    const checkbox = /** @type {HTMLInputElement | null} */ (
      rendered.querySelector('#configuration-automatic-dashboard-data-updates')
    );

    rendered.remove();
    // Let the MutationObserver microtask backing createFactoryScope run.
    await new Promise((resolve) => queueMicrotask(() => resolve(undefined)));

    setAutomaticDashboardDataUpdatesEnabled(false);

    // The effect stopped when the setting detached, so a status change no
    // longer updates the detached checkbox.
    expect(checkbox?.checked).toBe(true);
  });

  it('exposes Settings in the bottom management navigation without a chart', () => {
    const dashboard = authoritativeDashboard.dashboard;
    const page = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === 'configuration');
    const manageNavigation = dashboard.navigation.find((/** @type {{ label?: string }} */ candidate) => candidate.label === 'Maintenance');

    expect(page.title).toBe('Settings');
    expect(page.icon).toBe('gear');
    expect(manageNavigation.placement).toBe('bottom');
    expect(manageNavigation.pages.at(-1)).toBe('configuration');
    expect(page.views.every((/** @type {{ mark: string }} */ view) => view.mark !== 'chart')).toBe(true);
    expect(page.views).toHaveLength(1);
    expect(page.views[0].id).toBe('configuration-policy');
    expect(page.views[0].data.sources).toEqual(['configuration-policy']);
    expect(dashboard['cli-actions']
      .filter((/** @type {{ id: string }} */ action) => ['update-repository', 'upgrade-repository'].includes(action.id))
      .every((/** @type {{ placement: string }} */ action) => action.placement === 'view')).toBe(true);
  });

  it('separates CAO package and compiler maintenance inventory', () => {
    const dashboard = authoritativeDashboard.dashboard;
    expect(dashboard['cli-actions'].find((/** @type {{ id: string }} */ action) =>
      action.id === 'upgrade-target-repository')?.label).toBe('Upgrade');
    const page = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === 'maintenance');
    const campaigns = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === 'maintenance-campaigns');
    const workflows = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === 'maintenance-workflows');
    const views = [...campaigns.views, ...workflows.views, ...page.views]
      .filter((/** @type {{ mark: string }} */ view) => view.mark === 'list');
    const manageNavigation = dashboard.navigation.find((/** @type {{ label?: string }} */ candidate) => candidate.label === 'Maintenance');

    expect(page.title).toBe('Repository maintenance');
    expect(campaigns.title).toBe('Campaign maintenance');
    expect(workflows.title).toBe('Workflow maintenance');
    const updatesNavigation = dashboard.navigation.find((/** @type {{ label?: string }} */ candidate) => candidate.label === 'Updates');
    expect(updatesNavigation).toEqual(maintenanceNavigationContract.navigation);
    expect(page.route).toBeUndefined();
    expect(campaigns.route).toBeUndefined();
    expect(page.views).toHaveLength(2);
    expect(campaigns.views).toHaveLength(2);
    expect(workflows.views).toHaveLength(2);
    expect(workflows.route).toBeUndefined();
    expect([page.views.at(-1).data.source, campaigns.views.at(-1).data.source, workflows.views.at(-1).data.source])
      .toEqual(maintenanceNavigationContract.sources);
    expect(manageNavigation.pages).not.toContain('maintenance');
    expect(manageNavigation.pages).not.toContain('maintenance-campaigns');
    expect(page.description).toContain('exact repository');
    expect(page.acceptance).toContain('unknown compiler evidence');
    expect(page.acceptance).toContain('known outdated evidence');
    expect(page['filter-bar']).toBeUndefined();
    expect(views.map((/** @type {{ data: { source: string } }} */ view) => view.data.source))
      .toEqual(['maintenance-campaign-packages', 'maintenance-workflows', 'maintenance-repositories']);
    expect(views.map((/** @type {{ mark: string }} */ view) => view.mark)).toEqual(['list', 'list', 'list']);
    expect(views.map((/** @type {{ list: { style: string, card: string } }} */ view) => view.list))
      .toMatchObject([
        { style: 'entity-cards', card: 'maintenance-campaign', icon: 'workflow' },
        { style: 'entity-cards', card: 'maintenance-standalone-workflow', icon: 'workflow' },
        { style: 'entity-cards', card: 'maintenance-repository', icon: 'repo' }
      ]);
    expect(views[2].actions).toBeUndefined();
    expect(dashboard['cli-actions'].find((/** @type {{ id: string }} */ action) => action.id === 'add-repository'))
      .toMatchObject({ verb: 'add', placement: 'toolbar' });
    expect(views[0].encoding.columns.map((/** @type {{ field: string }} */ column) => column.field))
      .toEqual([
        'campaign-name',
        'campaign-version',
        'campaign-current-version',
        'campaign-update-state',
        'campaign-registration'
      ]);
    expect(views[1].encoding.columns.map((/** @type {{ field: string }} */ column) => column.field))
      .toEqual([
        'workflow-name',

        'workflow-source-version',
        'workflow-source-current-version',
        'repository-coordinate',
        'workflow-state'
      ]);
    expect(views[1]['filter-bar'].filters).toEqual([
      expect.objectContaining({
        id: 'state',
        groups: [expect.objectContaining({ field: 'workflow-state', source: 'maintenance-workflow-state-options', 'value-field': 'workflow-state' })]
      })
    ]);
    expect(views[2].encoding.columns.map((/** @type {{ field: string }} */ column) => column.field))
      .toEqual([
        'repository',
        'gh-aw-version',
        'gh-aw-current-version',
        'upgrade-state',
        'workflow-state'
      ]);
    expect(views[2]['filter-bar'].filters.map((/** @type {{ id: string, groups: Array<{ field: string }> }} */ filter) => [filter.id, filter.groups[0].field]))
      .toEqual([['update', 'upgrade-state'], ['state', 'workflow-state'], ['version', 'gh-aw-version']]);
    expect(views.map((/** @type {{ title?: string }} */ view) => view.title))
      .toEqual(['Campaign packages', 'Individual workflows', 'Repository compiler status']);
    expect(views.some((/** @type {{ disclosure?: string }} */ view) => view.disclosure !== undefined)).toBe(false);
    const templates = new Map(dashboard['card-templates'].map((/** @type {{ id: string }} */ template) => [template.id, template]));
    expect(templates.get('maintenance-campaign')['detail-labels']).toBe('visible');
    expect(templates.get('maintenance-campaign').details).toContainEqual({
      field: 'campaign-update-state',
      title: 'Update confidence',
      display: 'status'
    });
    expect(templates.get('maintenance-repository')['detail-labels']).toBe('visible');
    for (const id of ['maintenance-repository', 'maintenance-standalone-workflow']) {
      expect(templates.get(id).details).not.toEqual(expect.arrayContaining([expect.objectContaining({ title: 'Evidence' })]));
    }
    expect(templates.get('maintenance-repository').drill).toEqual(maintenanceNavigationContract['repository-drill']);
    expect(templates.get('maintenance-campaign').actions).toEqual([
      {
        action: 'disable-campaign',
        context: ['campaign'],
        when: { field: 'campaign-registration', equals: 'true' }
      },
      {
        action: 'update-campaign',
        context: ['campaign-source', 'campaign-name'],
        when: { field: 'campaign-update-action-visible', equals: true }
      },
      {
        action: 'enable-campaign',
        context: ['campaign'],
        when: { field: 'campaign-registration', equals: 'false' }
      }
    ]);
    expect(templates.get('campaign').actions).toEqual([
      {
        action: 'disable-campaign',
        context: ['campaign'],
        when: { field: 'registration', equals: 'true' }
      },
      {
        action: 'enable-campaign',
        context: ['campaign'],
        when: { field: 'registration', equals: 'false' }
      }
    ]);
    expect(templates.get('maintenance-repository').actions).toEqual([
      { action: 'update-repository-sources', context: ['repository'] },
      { action: 'enable-repository-workflows', context: ['repository'] },
      { action: 'disable-repository-workflows', context: ['repository'] },
      maintenanceNavigationContract['repository-upgrade-action']
    ]);
    expect(templates.get('maintenance-standalone-workflow').actions).toEqual([{
      action: 'update-workflow-source',
      context: ['workflow', 'repository-coordinate'],
      when: { field: 'workflow-update-action-visible', equals: true }
    }, { action: 'enable-workflow', context: ['workflow', 'repository-coordinate'] },
    { action: 'disable-workflow', context: ['workflow', 'repository-coordinate'] }]);
    const compilerVersions = dashboard.pages.find((/** @type {{ id: string }} */ candidate) =>
      candidate.id === 'repository-settings').views[0];
    expect(compilerVersions.encoding.actions[0].when)
      .toEqual(maintenanceNavigationContract['repository-upgrade-action'].when);
    expect(dashboard['cli-actions']
      .find((/** @type {{ id: string }} */ action) => action.id === 'update-campaign')
      .command).toMatch(/^gh aw update https:\/\/github\.com\/\{\{campaign-source\}\} --repo \{\{cao-repository\}\} --pr-message '/);
    expect(dashboard['cli-actions']
      .find((/** @type {{ id: string }} */ action) => action.id === 'update-repository')
      .command).toMatch(/^gh aw update https:\/\/github\.com\/\{\{campaign-source\}\} --repo \{\{cao-repository\}\} --pr-message '/);
    expect(dashboard['cli-actions']
      .find((/** @type {{ id: string }} */ action) => action.id === 'update-workflow-source')
      .command).toBe('gh aw update {{workflow}} --repo {{repository-coordinate}}');
    expect(dashboard['cli-actions']
      .find((/** @type {{ id: string }} */ action) => action.id === 'update-campaign')
      .label).toBe('Update');
    expect(dashboard['cli-actions']
      .find((/** @type {{ id: string }} */ action) => action.id === 'disable-campaign')
      .label).toBe('Deactivate');
    expect(manageNavigation.placement).toBe('bottom');
    expect(updatesNavigation.pages).toContain('maintenance');
  });

  it('wires the Settings view to a supported UI element', async () => {
    const dashboard = authoritativeDashboard.dashboard;
    const page = dashboard.pages.find((/** @type {{ id: string }} */ candidate) => candidate.id === 'configuration');
    const [view] = page.views;
    const rendered = await renderUiElementAsync(view.element, {
      ...context({ document: { version: 1 }, raw: '', diagnostics: [] }),
      title: view.title,
      description: view.description,
      sourceNames: view.data.sources,
      sources: context({ document: { version: 1 }, raw: '', diagnostics: [] }).sources
    });

    expect(rendered?.classList.contains('configuration-view')).toBe(true);
    expect(rendered?.textContent).toContain('Policy');
    expect(rendered?.textContent).not.toContain('Unsupported UI element');
  });

  it('renders cao.json entries as editable settings', () => {
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'control-plane': { defaults: { mode: 'review' } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    expect(rendered.querySelector('.configuration-editor')).not.toBeNull();
    expect(/** @type {HTMLInputElement | null} */ (rendered.querySelector('input[type="number"]'))?.value).toBe('1');
    expect(rendered.querySelector('select')?.value).toBe('review');
    expect(rendered.textContent).toContain('Sets the inherited execution mode.');
    expect(rendered.textContent).not.toContain('Suggested changes');
    expect(rendered.textContent).not.toContain('Raw JSON');
    expect(rendered.querySelector('.configuration-diagnostics-button')).not.toBeNull();
  });

  it('explains every schema-declared policy entry instead of flagging it as unrecognized', () => {
    const rendered = renderConfigurationView(context({
      document: {
        version: 1,
        'gh-aw-version': 'v1.4.4',
        'control-plane': {
          activity: { repositories: ['githubnext/gh-cao'] },
          web: { host: { target: { module: 'container', replicas: 1 }, 'operational-store': { backend: 'postgres' } } },
          marketplace: {
            'cache-ttl-seconds': 300,
            registries: [{ id: 'official', repository: 'githubnext/gh-cao', ref: 'main', auth: { type: 'pat', secret: 'GH_TOKEN' } }]
          },
          workflows: { 'daily-repo-status': { enabled: false, mode: 'review', 'max-repositories': 1, targets: { 'githubnext/gh-cao': { mode: 'live' } } } },
          campaigns: { activity: { 'workflow-values': [{ repository: 'githubnext/gh-cao', workflow: 'daily', collector: 'a.mjs', 'api-requests': 5 }] } }
        }
      },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    // Expand lazily rendered groups so every row is present.
    for (let pass = 0; pass < 8; pass += 1) {
      rendered.querySelectorAll('details:not([open])').forEach((node) => node.setAttribute('open', ''));
      rendered.querySelectorAll('details').forEach((node) => node.dispatchEvent(new Event('toggle')));
    }

    expect(rendered.textContent).toContain('gh-aw-version');
    expect(rendered.textContent).toContain('Pins the exact gh-aw release');
    expect(rendered.textContent).not.toContain('not recognized by the current policy vocabulary');
  });

  it('regenerates editable settings from valid raw JSON when the structured policy is missing', () => {
    const rendered = renderConfigurationView(context({
      document: null,
      raw: '{"version":1,"control-plane":{"defaults":{"mode":"review"}}}',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    expect(rendered.querySelector('.configuration-editor')).not.toBeNull();
    expect(rendered.querySelector('select')?.value).toBe('review');
    expect(rendered.textContent).not.toContain('The policy cannot be edited');
  });

  it('collects and copies full diagnostics', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText }
    });
    const rendered = renderConfigurationView(context({
      document: { version: 1 },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);

    const button = rendered.querySelector('.configuration-diagnostics-button');
    if (!(button instanceof HTMLButtonElement)) throw new Error('diagnostics button did not render');
    button.click();

    await vi.waitFor(() => expect(writeText).toHaveBeenCalledOnce());
    expect(JSON.parse(writeText.mock.calls[0][0])).toEqual(expect.objectContaining({
      passed: false,
      database: expect.any(Object),
      ui: expect.any(Object)
    }));
    await vi.waitFor(() => expect(button.nextElementSibling?.textContent).toBe('Diagnostics copied.'));
  });

  it('defers settings inside collapsed groups until they are expanded', () => {
    const targets = Object.fromEntries(Array.from({ length: 100 }, (_, index) => [
      `githubnext/repository-${index}`,
      { mode: 'review' }
    ]));
    const rendered = renderConfigurationView(context({
      document: { 'control-plane': { campaigns: { maintenance: { targets } } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    const maintenanceGroup = [...rendered.querySelectorAll('details')]
      .find((group) => group.querySelector(':scope > summary span')?.textContent === 'Maintenance');
    if (!(maintenanceGroup instanceof HTMLDetailsElement)) throw new Error('maintenance group did not render');
    expect(maintenanceGroup.open).toBe(false);
    expect(rendered.textContent).not.toContain('Targets');
    expect(rendered.querySelectorAll('.configuration-editor .configuration-setting-row')).toHaveLength(0);

    maintenanceGroup.open = true;
    maintenanceGroup.dispatchEvent(new Event('toggle'));
    const targetsGroup = [...maintenanceGroup.querySelectorAll('details')]
      .find((group) => group.querySelector(':scope > summary span')?.textContent === 'Targets');
    if (!(targetsGroup instanceof HTMLDetailsElement)) throw new Error('targets group did not render');
    expect(targetsGroup.open).toBe(false);
    expect(rendered.querySelectorAll('.configuration-editor .configuration-setting-row')).toHaveLength(0);

    targetsGroup.open = true;
    targetsGroup.dispatchEvent(new Event('toggle'));
    expect(targetsGroup.querySelectorAll(':scope > .configuration-setting-children > details')).toHaveLength(100);
    expect(rendered.querySelectorAll('.configuration-editor .configuration-setting-row')).toHaveLength(0);
  });

  it('edits lists without losing the nested policy path', () => {
    const rendered = renderConfigurationView(context({
      document: {
        'control-plane': {
          scope: { 'allowed-owners': ['githubnext', 'octodemo'] }
        }
      },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    const owners = rendered.querySelector('textarea');
    if (!(owners instanceof HTMLTextAreaElement)) throw new Error('owner list did not render');
    expect(owners.value).toBe('githubnext\noctodemo');
    expect(owners.id).toContain('control-plane-scope-allowed-owners');
    owners.value = 'githubnext\ngithub';
    owners.dispatchEvent(new Event('input'));
    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('Modified locally');
  });

  it('preserves typed values when editing non-string arrays', () => {
    const rendered = renderConfigurationView(context({
      document: { values: [1, true, { mode: 'review' }] },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    const values = rendered.querySelector('.configuration-setting-json');
    if (!(values instanceof HTMLTextAreaElement)) throw new Error('typed array editor did not render');
    values.value = '[2, false, {"mode":"live"}]';
    values.dispatchEvent(new Event('input'));
    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('Modified locally');
    expect(values.value).toBe('[2, false, {"mode":"live"}]');
  });

  it('copies edited policy JSON', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText }
    });
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'control-plane': { defaults: { 'max-repositories': 7 } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    const input = rendered.querySelector('#configuration-control-plane-defaults-max-repositories');
    if (!(input instanceof HTMLInputElement)) throw new Error('number setting did not render');
    input.value = '12';
    input.dispatchEvent(new Event('input'));
    const copyButton = rendered.querySelector('.configuration-copy-button');
    if (!(copyButton instanceof HTMLButtonElement)) throw new Error('copy button did not render');
    copyButton.click();

    await vi.waitFor(() => expect(writeText).toHaveBeenCalledOnce());
    expect(JSON.parse(writeText.mock.calls[0][0])).toEqual({
      version: 1,
      'control-plane': { defaults: { 'max-repositories': 12 } }
    });
    await vi.waitFor(() => expect(copyButton.nextElementSibling?.textContent).toBe('Updated JSON copied.'));
  });

  it('keeps a number below its minimum out of the draft and flags the control', () => {
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'control-plane': { defaults: { 'max-repositories': 7 } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);

    const input = /** @type {HTMLInputElement | null} */ (
      rendered.querySelector('#configuration-control-plane-defaults-max-repositories')
    );
    if (!(input instanceof HTMLInputElement)) throw new Error('number setting did not render');
    input.value = '-5';
    input.dispatchEvent(new Event('input'));
    expect(input.getAttribute('aria-invalid')).toBe('true');
    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('No changes');

    input.value = '9';
    input.dispatchEvent(new Event('input'));
    expect(input.hasAttribute('aria-invalid')).toBe(false);
    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('Modified locally');
    rendered.remove();
  });

  it('keeps a text value the policy schema rejects out of the draft and flags the control', () => {
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'gh-aw-version': 'v1.4.8', 'control-plane': { web: { favicon: './favicon.svg' } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);

    const favicon = /** @type {HTMLInputElement} */ (rendered.querySelector('#configuration-control-plane-web-favicon'));
    const version = /** @type {HTMLInputElement} */ (rendered.querySelector('#configuration-gh-aw-version'));
    const status = () => rendered.querySelector('.configuration-edit-status')?.textContent;
    for (const [input, rejected] of /** @type {[HTMLInputElement, string][]} */ ([
      [favicon, 'http://example.com/x.svg'],
      [favicon, '../secret.svg'],
      [favicon, 'https://user@example.com/x.svg'],
      [favicon, ''],
      [version, 'not-a-version']
    ])) {
      input.value = rejected;
      input.dispatchEvent(new Event('input'));
      expect(input.getAttribute('aria-invalid')).toBe('true');
      expect(status()).toBe('No changes');
    }

    favicon.value = 'https://example.com/x.svg';
    favicon.dispatchEvent(new Event('input'));
    expect(favicon.hasAttribute('aria-invalid')).toBe(false);
    expect(status()).toBe('Modified locally');
    rendered.remove();
  });

  it('keeps list items the policy schema rejects out of the draft and flags the control', () => {
    const rendered = renderConfigurationView(context({
      document: {
        version: 1,
        'control-plane': {
          scope: { 'allowed-owners': ['githubnext'], 'allowed-repositories': ['github/gh-aw'] },
          activity: { repositories: ['github/gh-aw'] }
        }
      },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);

    const owners = /** @type {HTMLTextAreaElement} */ (rendered.querySelector('#configuration-control-plane-scope-allowed-owners'));
    const repositories = /** @type {HTMLTextAreaElement} */ (rendered.querySelector('#configuration-control-plane-scope-allowed-repositories'));
    const activity = /** @type {HTMLTextAreaElement} */ (rendered.querySelector('#configuration-control-plane-activity-repositories'));
    const status = () => rendered.querySelector('.configuration-edit-status')?.textContent;
    for (const [input, rejected] of /** @type {[HTMLTextAreaElement, string][]} */ ([
      [owners, 'githubnext\nbad owner'],
      [owners, '-leading'],
      [owners, 'githubnext\ngithubnext'],
      [repositories, 'github/gh-aw\nnot a repo'],
      [repositories, 'https://github.com/foo/bar'],
      [repositories, '../x'],
      [activity, 'foo'],
      [activity, '']
    ])) {
      input.value = rejected;
      input.dispatchEvent(new Event('input'));
      expect(input.getAttribute('aria-invalid')).toBe('true');
      expect(status()).toBe('No changes');
    }

    repositories.value = 'github/gh-aw\ngithubnext/gh-cao';
    repositories.dispatchEvent(new Event('input'));
    expect(repositories.hasAttribute('aria-invalid')).toBe(false);
    expect(status()).toBe('Modified locally');
    rendered.remove();
  });

  it('keeps marketplace registries the policy schema rejects out of the draft and flags the control', () => {
    const registry = { id: 'official', repository: 'githubnext/gh-cao', ref: 'main', auth: { type: 'pat', secret: 'GH_TOKEN' } };
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'control-plane': { marketplace: { registries: [registry] } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);

    const registries = /** @type {HTMLTextAreaElement} */ (rendered.querySelector('#configuration-control-plane-marketplace-registries'));
    const status = () => rendered.querySelector('.configuration-edit-status')?.textContent;
    for (const rejected of [
      '[{"id":"official"',
      '{"id":"official"}',
      JSON.stringify([{ id: 'Bad ID', repository: 'githubnext/gh-cao', ref: 'main' }]),
      JSON.stringify([{ id: 'ok', repository: 'nope', ref: 'main' }]),
      JSON.stringify([{ id: 'ok', repository: 'githubnext/gh-cao' }]),
      JSON.stringify([{ ...registry, extra: true }]),
      JSON.stringify([{ ...registry, 'api-url': 'http://example.com' }]),
      JSON.stringify([{ ...registry, auth: { type: 'pat', secret: 'lower' } }]),
      JSON.stringify([{ ...registry, auth: { type: 'oauth' } }]),
      JSON.stringify([registry, registry])
    ]) {
      registries.value = rejected;
      registries.dispatchEvent(new Event('input'));
      expect(registries.getAttribute('aria-invalid'), rejected).toBe('true');
      expect(status()).toBe('No changes');
    }

    registries.value = JSON.stringify([registry, { id: 'agentics', repository: 'githubnext/agentics', ref: 'main', format: 'workflows', path: 'workflows' }]);
    registries.dispatchEvent(new Event('input'));
    expect(registries.hasAttribute('aria-invalid')).toBe(false);
    expect(status()).toBe('Modified locally');
    rendered.remove();
  });

  it('keeps marketplace registry constraints aligned with the published policy schema', async () => {
    const { readFileSync } = await import('node:fs');
    const { resolve } = await import('node:path');
    const schema = JSON.parse(readFileSync(resolve(process.cwd(), '../../.github/workflows/shared/cao.schema.json'), 'utf8'));
    const properties = schema.$defs.marketplaceRegistry.properties;
    const source = readFileSync(resolve(process.cwd(), 'src/components/configuration-view.js'), 'utf8');
    expect(Object.keys(properties).sort()).toEqual(['api-url', 'auth', 'format', 'id', 'name', 'path', 'ref', 'repository']);
    expect(source).toContain(`const REGISTRY_KEYS = [${Object.keys(properties).map((key) => `'${key}'`).join(', ')}];`);
    expect(schema.$defs.repository.pattern.replaceAll('\\/', '/')).toBe('^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$');
    expect(schema.$defs.marketplace.properties.registries.maxItems).toBe(32);
  });

  it('keeps list setting constraints aligned with the published policy schema', async () => {
    const { readFileSync } = await import('node:fs');
    const { resolve } = await import('node:path');
    const { LIST_SETTING_CONSTRAINTS } = await import('../../src/components/configuration-view.js');
    const schema = JSON.parse(readFileSync(resolve(process.cwd(), '../../.github/workflows/shared/cao.schema.json'), 'utf8'));
    expect(LIST_SETTING_CONSTRAINTS['control-plane.scope.allowed-owners'].pattern.source)
      .toBe(schema.$defs.owner.pattern);
    expect(LIST_SETTING_CONSTRAINTS['control-plane.scope.allowed-repositories'].pattern.source.replaceAll('\\/', '/'))
      .toBe(schema.$defs.repository.pattern.replaceAll('\\/', '/'));
    expect(LIST_SETTING_CONSTRAINTS['control-plane.activity.repositories'].pattern.source.replaceAll('\\/', '/'))
      .toBe(schema.$defs.repository.pattern.replaceAll('\\/', '/'));
    expect(LIST_SETTING_CONSTRAINTS['control-plane.activity.repositories'].minItems)
      .toBe(schema.$defs.activity.properties.repositories.minItems);
  });

  it('keeps text setting constraints aligned with the published policy schema', async () => {
    const { readFileSync } = await import('node:fs');
    const { resolve } = await import('node:path');
    const { TEXT_SETTING_CONSTRAINTS } = await import('../../src/components/configuration-view.js');
    const schema = JSON.parse(readFileSync(resolve(process.cwd(), '../../.github/workflows/shared/cao.schema.json'), 'utf8'));
    const favicon = schema.$defs.web.properties.favicon;
    expect(TEXT_SETTING_CONSTRAINTS['gh-aw-version'].patterns.map((pattern) => pattern.source))
      .toEqual([schema.properties['gh-aw-version'].pattern]);
    expect(TEXT_SETTING_CONSTRAINTS['control-plane.web.favicon'].patterns.map((pattern) => pattern.source.replaceAll('\\/', '/')))
      .toEqual(favicon.anyOf.map((/** @type {{ pattern: string }} */ entry) => entry.pattern.replaceAll('\\/', '/')));
    expect(TEXT_SETTING_CONSTRAINTS['control-plane.web.favicon'].maxLength).toBe(favicon.maxLength);
  });

  it('can discard local changes', () => {
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'control-plane': { defaults: { 'max-repositories': 7 } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');

    const input = rendered.querySelector('#configuration-control-plane-defaults-max-repositories');
    if (!(input instanceof HTMLInputElement)) throw new Error('number setting did not render');
    input.value = '12';
    input.dispatchEvent(new Event('input'));
    expect(rendered.querySelector('.configuration-copy-button')).not.toBeNull();

    const resetButton = rendered.querySelector('.configuration-reset-button');
    if (!(resetButton instanceof HTMLButtonElement)) throw new Error('reset button did not render');
    resetButton.click();
    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('No changes');
    expect(/** @type {HTMLInputElement | null} */ (rendered.querySelector('#configuration-control-plane-defaults-max-repositories'))?.value).toBe('7');
  });

  it('keeps the edited control node and focus while the draft changes', () => {
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'control-plane': { defaults: { 'max-repositories': 7 } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);

    const selector = '#configuration-control-plane-defaults-max-repositories';
    const input = /** @type {HTMLInputElement | null} */ (rendered.querySelector(selector));
    if (!(input instanceof HTMLInputElement)) throw new Error('number setting did not render');
    input.focus();
    input.value = '12';
    input.dispatchEvent(new Event('input'));

    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('Modified locally');
    expect(rendered.querySelector(selector)).toBe(input);
    expect(document.activeElement).toBe(input);
    expect(input.value).toBe('12');
    rendered.remove();
  });

  it('stops reacting to draft edits once the editor is detached from the document', () => {
    const rendered = renderConfigurationView(context({
      document: { version: 1, 'control-plane': { defaults: { 'max-repositories': 7 } } },
      raw: '',
      diagnostics: []
    }));
    if (!rendered) throw new Error('configuration view did not render');
    document.body.append(rendered);

    const input = /** @type {HTMLInputElement | null} */ (
      rendered.querySelector('#configuration-control-plane-defaults-max-repositories')
    );
    if (!(input instanceof HTMLInputElement)) throw new Error('number setting did not render');
    input.value = '12';
    input.dispatchEvent(new Event('input'));
    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('Modified locally');

    rendered.remove();
    input.value = '99';
    input.dispatchEvent(new Event('input'));
    expect(rendered.querySelector('.configuration-edit-status')?.textContent).toBe('Modified locally');
  });

  it('does not offer editing controls for invalid structured content', () => {
    const rendered = renderConfigurationView(context({ document: null, raw: '{bad json', diagnostics: [] }));
    if (!rendered) throw new Error('configuration view did not render');

    expect(rendered.textContent).toContain('The policy cannot be edited until it contains valid JSON.');
    expect(rendered.querySelector('.configuration-copy-button')).toBeNull();
  });

  describe('debug logging', () => {
    afterEach(() => {
      window.history.replaceState(null, '', '/');
      vi.restoreAllMocks();
    });

    it('derives the configuration-view debug category predictably from the filename', () => {
      expect(isDebugEnabled('configuration-view', '?debug=configuration-view')).toBe(true);
      expect(isDebugEnabled('configuration-view', '?debug=1')).toBe(true);
      expect(isDebugEnabled('configuration-view', '?debug=render')).toBe(false);
    });

    it('stays silent by default while editing settings and collecting diagnostics', async () => {
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: { writeText: vi.fn().mockResolvedValue(undefined) }
      });
      const debug = vi.spyOn(console, 'debug').mockImplementation(() => {});
      const rendered = renderConfigurationView(context({
        document: { 'control-plane': { defaults: { 'max-repositories': 7 } } },
        raw: '',
        diagnostics: []
      }));
      if (!rendered) throw new Error('configuration view did not render');
      document.body.append(rendered);

      const input = rendered.querySelector('#configuration-control-plane-defaults-max-repositories');
      if (!(input instanceof HTMLInputElement)) throw new Error('number setting did not render');
      input.value = '12';
      input.dispatchEvent(new Event('input'));

      const diagnosticsButton = rendered.querySelector('.configuration-diagnostics-button');
      if (!(diagnosticsButton instanceof HTMLButtonElement)) throw new Error('diagnostics button did not render');
      diagnosticsButton.click();
      await vi.waitFor(() => expect(diagnosticsButton.nextElementSibling?.textContent).not.toBe('Collecting diagnostics…'));

      expect(debug).not.toHaveBeenCalled();
    });

    it('logs only the enabled flag for automatic data update changes, and nothing by default', async () => {
      const toggle = async (/** @type {string} */ search) => {
        localStorage.clear();
        window.history.replaceState(null, '', `/${search}`);
        vi.resetModules();
        const module = await import('../../src/components/configuration-view.js');
        const updates = await import('../../src/dashboard-data-updates.js');
        const rendered = module.renderConfigurationView(context({ document: { version: 1 }, raw: '', diagnostics: [] }));
        if (!rendered) throw new Error('configuration view did not render');
        document.body.append(rendered);
        const checkbox = /** @type {HTMLInputElement} */ (rendered.querySelector('#configuration-automatic-dashboard-data-updates'));
        checkbox.disabled = false;
        checkbox.checked = true;
        checkbox.dispatchEvent(new Event('change'));
        updates.setAutomaticDashboardDataUpdatesEnabled(false);
        rendered.remove();
        await new Promise((resolve) => queueMicrotask(() => resolve(undefined)));
      };
      const debug = vi.spyOn(console, 'debug').mockImplementation(() => {});

      await toggle('');
      await toggle('?debug=render');
      expect(debug).not.toHaveBeenCalled();

      await toggle('?debug=configuration-view');
      expect(debug.mock.calls).toEqual([
        ['[cao:configuration-view]', 'automatic data updates toggled', { enabled: true }],
        ['[cao:configuration-view]', 'automatic data updates status changed', { enabled: false }]
      ]);
    });

    it('logs only the reason a policy document is unavailable, never its raw content', async () => {
      const raw = '{"token": "ghp_secret_policy_value"';
      const render = async (/** @type {string} */ search, /** @type {Record<string, unknown>} */ row) => {
        window.history.replaceState(null, '', `/${search}`);
        vi.resetModules();
        const module = await import('../../src/components/configuration-view.js');
        module.renderConfigurationView(context(row));
      };
      const debug = vi.spyOn(console, 'debug').mockImplementation(() => {});

      await render('', { raw });
      await render('?debug=render', { raw });
      expect(debug).not.toHaveBeenCalled();

      await render('?debug=configuration-view', { raw });
      await render('?debug=configuration-view', { raw: '[]' });
      await render('?debug=configuration-view', {});
      expect(debug.mock.calls).toEqual([
        ['[cao:configuration-view]', 'policy document unavailable', { reason: 'invalid-json' }],
        ['[cao:configuration-view]', 'policy document unavailable', { reason: 'not-object' }],
        ['[cao:configuration-view]', 'policy document unavailable', { reason: 'missing-raw' }]
      ]);
      expect(JSON.stringify(debug.mock.calls)).not.toContain('ghp_secret_policy_value');
    });

    it('logs sanitized draft and diagnostics metadata when the category is enabled', async () => {
      window.history.replaceState(null, '', '/?debug=configuration-view');
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: { writeText: vi.fn().mockResolvedValue(undefined) }
      });
      const debug = vi.spyOn(console, 'debug').mockImplementation(() => {});
      vi.resetModules();
      const { renderConfigurationView: renderConfigurationViewWithDebug } = await import('../../src/components/configuration-view.js');
      const rendered = renderConfigurationViewWithDebug(context({
        document: { 'control-plane': { defaults: { 'max-repositories': 7 } } },
        raw: '',
        diagnostics: []
      }));
      if (!rendered) throw new Error('configuration view did not render');
      document.body.append(rendered);

      const input = rendered.querySelector('#configuration-control-plane-defaults-max-repositories');
      if (!(input instanceof HTMLInputElement)) throw new Error('number setting did not render');
      input.value = '12';
      input.dispatchEvent(new Event('input'));
      expect(debug).toHaveBeenCalledWith('[cao:configuration-view]', 'settings draft state changed', { modified: true });

      const diagnosticsButton = rendered.querySelector('.configuration-diagnostics-button');
      if (!(diagnosticsButton instanceof HTMLButtonElement)) throw new Error('diagnostics button did not render');
      diagnosticsButton.click();
      expect(debug).toHaveBeenCalledWith('[cao:configuration-view]', 'diagnostics collection started');

      await vi.waitFor(() => expect(debug).toHaveBeenCalledWith(
        '[cao:configuration-view]',
        'diagnostics collection finished',
        expect.objectContaining({ status: 'success', copied: true, durationMs: expect.any(Number) })
      ));

      for (const call of debug.mock.calls) {
        for (const value of call.slice(1)) {
          if (value && typeof value === 'object') {
            expect(Object.keys(value)).not.toEqual(expect.arrayContaining(['message', 'token', 'secret', 'report']));
          }
        }
      }
    });
  });
});
