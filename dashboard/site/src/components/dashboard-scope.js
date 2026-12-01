import { h } from '../dom.js';
import { octicon } from '../octicons.js';
import { createDebug } from '../debug.js';
import { render, state } from '../reactive.js';
import { createFactoryScope } from './factory-elements.js';
import { renderDeclaredCliAction } from './cli-actions.js';

const debugScope = createDebug('dashboard-scope');

/**
 * @typedef {{ label: string, source: string, ['empty-message']: string, actions?: string[] }} DashboardScopeConfiguration
 */

/**
 * Renders the header repository-scope menu. Rows come from the declared scope
 * query unchanged; the menu only presents them and offers declared CLI actions.
 * @param {DashboardScopeConfiguration} configuration
 * @param {{ sources?: Record<string, import('../presenter.js').LogicalSourceInput>, loadPageSources?: import('../presenter.js').PageSourceLoader }} [options]
 */
export function renderDashboardScope(configuration, { sources = {}, loadPageSources } = {}) {
  const scope = createFactoryScope();
  const name = configuration.source;
  const result = state(/** @type {import('../presenter.js').LogicalSourceInput | undefined | null} */ (sources[name] ?? null));
  if (loadPageSources?.subscribeBackgroundSources) {
    /** @param {Record<string, import('../presenter.js').LogicalSourceInput>} next */
    const update = (next) => {
      if (!scope.signal.aborted) result.set(next[name]);
    };
    void loadPageSources.subscribeBackgroundSources([name], { signal: scope.signal, onUpdate: update })
      .then(update)
      .catch((error) => {
        if (scope.signal.aborted) return;
        debugScope({ event: 'subscription-failed', errorName: error instanceof Error ? error.name : 'unknown' });
        result.set(undefined);
      });
  }

  const summaryLabel = h('span', { className: 'action-label' });
  const summary = h('summary', {
    className: 'cli-actions-toggle', title: configuration.label, 'aria-label': configuration.label
  }, octicon('repo'), summaryLabel, octicon('chevron-down'));
  const body = h('div', { className: 'dashboard-scope-body' });
  const actions = (configuration.actions ?? [])
    .map((actionId) => renderDeclaredCliAction(actionId))
    .filter((action) => action !== null);
  const panel = h('div', { className: 'cli-actions-list dashboard-scope-list' },
    h('p', { className: 'dashboard-scope-heading' }, configuration.label),
    body,
    actions.length ? h('div', { className: 'dashboard-scope-actions' }, ...actions) : null);
  const root = h('details', { className: 'cli-actions-menu dashboard-scope-menu' }, summary, panel);

  render(summaryLabel, () => {
    const source = result.get();
    if (source === null) return 'Scope';
    if (!source || source.metadata?.availability === 'unavailable') return 'Scope unavailable';
    const count = source.rows.length;
    if (count === 0) return 'No scope';
    return `${count}${source.metadata?.completeness === 'partial' ? '+' : ''} ${count === 1 ? 'repository' : 'repositories'}`;
  }, { signal: scope.signal });
  render(body, () => {
    const source = result.get();
    if (source === null) return h('p', { className: 'dashboard-scope-message' }, 'Loading repository scope…');
    if (!source || source.metadata?.availability === 'unavailable') {
      return h('p', { className: 'dashboard-scope-message' }, 'Repository scope is unavailable.');
    }
    if (source.rows.length === 0) return h('p', { className: 'dashboard-scope-message' }, configuration['empty-message']);
    return [
      h('ul', { className: 'dashboard-scope-repositories' }, ...source.rows.map((row) => h('li', null,
        h('a', { href: String(row.href ?? ''), className: 'dashboard-scope-repository' }, octicon('repo'), String(row.repository ?? ''))))),
      source.metadata?.completeness === 'partial'
        ? h('p', { className: 'dashboard-scope-message' }, 'Repository inventory is partial; more repositories may be in scope.')
        : null
    ];
  }, { signal: scope.signal });

  const close = () => root.removeAttribute('open');
  root.ownerDocument.addEventListener('click', (event) => {
    if (event.target instanceof Node && !root.contains(event.target)) close();
  }, { signal: scope.signal });
  root.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape' || event.target instanceof Element && event.target.closest('dialog')) return;
    close();
    summary.focus();
  }, { signal: scope.signal });
  body.addEventListener('click', (event) => {
    if (event.target instanceof Element && event.target.closest('a')) close();
  }, { signal: scope.signal });
  for (const dialog of panel.querySelectorAll('dialog')) {
    dialog.addEventListener('close', () => { close(); summary.focus(); }, { signal: scope.signal });
  }
  scope.bind(root);
  return root;
}
