import { describe, expect, it } from 'vitest';
import { renderDashboardScope } from '../../src/components/dashboard-scope.js';
import { attachCliActions } from '../../src/components/cli-actions.js';
import { splitDashboardDocument } from '../../src/dashboard-chunks.js';
import { validateDashboardDocument } from '../../src/validator.js';
import { authoritativeDashboard } from '../authoritative-dashboard.js';

const configuration = authoritativeDashboard.dashboard.scope;

/** @param {'available'|'empty'|'unavailable'} availability @param {Array<Record<string, unknown>>} rows @param {'complete'|'partial'} [completeness] */
const source = (availability, rows, completeness = 'complete') => ({
  source: configuration.source,
  rows,
  metadata: {
    'source-id': 'scope-test', 'source-kind': 'fixture', 'as-of': '2026-12-01T00:00:00Z', 'retrieved-at': '2026-12-01T00:00:00Z',
    completeness, freshness: /** @type {const} */ ('fresh'), availability
  }
});

/** @param {ReturnType<typeof source> | undefined} input */
function mount(input) {
  const element = renderDashboardScope(configuration, { sources: input ? { [configuration.source]: input } : {} });
  document.body.replaceChildren(element);
  return element;
}

describe('dashboard repository scope', () => {
  it('declares a validated scope source that survives page chunking', () => {
    const { core } = splitDashboardDocument(authoritativeDashboard);
    expect(/** @type {any} */ (core.dashboard).scope).toEqual(configuration);
    expect(core.dashboard.queries?.map((query) => query.name)).toContain(configuration.source);
    for (const mutate of [
      (/** @type {any} */ document) => { document.dashboard.scope.source = 'dashboard-data-freshness'; },
      (/** @type {any} */ document) => { document.dashboard.scope.actions = ['not-declared']; },
      (/** @type {any} */ document) => { document.dashboard.scope.unknown = true; }
    ]) {
      const document = structuredClone(authoritativeDashboard);
      mutate(document);
      expect(validateDashboardDocument(JSON.stringify(document)).ok).toBe(false);
    }
  });

  it('lists query rows as repository links', () => {
    const element = mount(source('available', [
      { repository: 'octo/api', href: '#page-repository-detail?repository=octo%2Fapi' },
      { repository: 'octo/web', href: '#page-repository-detail?repository=octo%2Fweb' }
    ]));
    expect(element.querySelector('summary')?.textContent).toContain('2 repositories');
    expect([...element.querySelectorAll('.dashboard-scope-repository')].map((link) => [link.textContent, link.getAttribute('href')])).toEqual([
      ['octo/api', '#page-repository-detail?repository=octo%2Fapi'],
      ['octo/web', '#page-repository-detail?repository=octo%2Fweb']
    ]);
  });

  it('distinguishes empty, partial and unavailable scope', () => {
    let element = mount(source('empty', []));
    expect(element.querySelector('summary')?.textContent).toContain('No scope');
    expect(element.textContent).toContain(configuration['empty-message']);

    element = mount(source('available', [{ repository: 'octo/api', href: '#x' }], 'partial'));
    expect(element.querySelector('summary')?.textContent).toContain('1+ repository');
    expect(element.textContent).toContain('Repository inventory is partial');

    element = mount(source('unavailable', []));
    expect(element.querySelector('summary')?.textContent).toContain('Scope unavailable');
    expect(element.querySelector('.dashboard-scope-repository')).toBeNull();
  });

  it('offers declared scope actions behind their confirmation dialogs', () => {
    const dashboard = document.createElement('div');
    dashboard.append(Object.assign(document.createElement('div'), { className: 'report-actions' }));
    attachCliActions(dashboard, authoritativeDashboard.dashboard['cli-actions'], { canExecute: true });
    const element = mount(source('empty', []));
    const triggers = [...element.querySelectorAll('.dashboard-scope-actions .cli-action-trigger')];
    expect(triggers.map((trigger) => trigger.querySelector('strong')?.textContent)).toEqual(['Add repository', 'Set up CAO']);
    expect(element.querySelectorAll('.dashboard-scope-actions dialog')).toHaveLength(2);
  });
});
