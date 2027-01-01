import { h } from '../dom.js';
import { effect, onCleanup, render, state } from '../reactive.js';
import { queryRemoteWorkQueue, usesRemoteDataBackend } from '../remote-data-backend.js';
import { bindFactorySources, createFactoryScope } from './factory-elements.js';
import { errorMessage } from './count-formatters.js';
import { createDebug, diagnosticErrorName } from '../debug.js';
import { renderEmptyMessage, renderLiveRegion, renderLoadingMessage, renderStatusMessage } from './ui-primitives.js';
import { attachRepositoryFilePane, renderRepositoryFileButton } from './repository-file-browser.js';

const debugWorkQueueBrowser = createDebug('work-queue-browser');

/** @param {import('./ui-elements.js').ElementRenderContext} [context] */
export function renderWorkQueueBrowser(context) {
  const scope = createFactoryScope();
  const root = h('section', { className: 'cao-memory-browser', 'aria-label': 'Work queue explorer' });
  scope.bind(root);
  if (!usesRemoteDataBackend()) {
    root.append(renderEmptyMessage('Work queue evidence requires a dashboard server connected to a control repository.'));
    return root;
  }
  const inventory = h('div');
  const evidence = h('div');
  root.append(inventory, evidence);
  const selected = state('');
  const name = context?.sourceNames[0];
  if (name && context) {
    const source = bindFactorySources(context.sources, [name], context, {
      requestMissingSources: false, preserveSubscribedSources: context.sourcesSubscribed === true
    })[name];
    render(inventory, () => [
      h('label', null, 'Repository ',
        h('select', {
          'aria-label': 'Work queue repository',
          onchange: (/** @type {Event} */ event) => selected.set(/** @type {HTMLSelectElement} */ (event.currentTarget).value)
        },
        h('option', { value: '', selected: selected.get() === '' }, 'Control repository'),
        ...source.rows().map((row) => {
          const repository = String(row['repository-coordinate']);
          const status = row['work-queue-declaration'];
          const suffix = status === 'declared' ? 'Work queue declared' : status === 'not-declared' ? 'No declaration' : 'Not verified by inventory';
          return h('option', { value: repository, selected: repository === selected.get() }, `${repository} (${suffix})`);
        }))),
      source.unavailable() ? renderStatusMessage('Repository inventory is unavailable.') : null
    ], { signal: scope.signal });
    effect(() => {
      const repository = selected.get();
      if (repository && !source.pending() && (source.unavailable() ||
        !source.rows().some((row) => row['repository-coordinate'] === repository))) {
        debugWorkQueueBrowser({ event: 'selection-reset', reason: source.unavailable() ? 'inventory-unavailable' : 'repository-missing' });
        selected.set('');
      }
    }, { signal: scope.signal });
  }
  effect(() => {
    const repository = selected.get();
    const controller = new AbortController();
    onCleanup(() => controller.abort());
    evidence.replaceChildren(renderLoadingMessage('Loading work queue evidence...'));
    queryRemoteWorkQueue(controller.signal, repository || undefined).then((snapshot) => {
      if (controller.signal.aborted) return;
      debugWorkQueueBrowser({
        event: 'evidence-loaded',
        scope: repository ? 'repository' : 'control',
        declared: snapshot !== null,
        ledger: Boolean(snapshot?.ledger)
      });
      evidence.replaceChildren(snapshot
        ? renderWorkQueueFiles(snapshot, controller.signal)
        : renderEmptyMessage('No work queues are explicitly declared in .github/workflows/aw.json.'));
    }).catch((error) => {
      if (!controller.signal.aborted) {
        debugWorkQueueBrowser({ event: 'evidence-failed', scope: repository ? 'repository' : 'control', errorName: diagnosticErrorName(error) });
        evidence.replaceChildren(renderEmptyMessage(`Work queue evidence is unavailable. ${errorMessage(error)}`, { role: 'alert' }));
      }
    });
  }, { signal: scope.signal });
  return root;
}

/**
 * @param {NonNullable<Awaited<ReturnType<typeof queryRemoteWorkQueue>>>} snapshot
 * @param {AbortSignal} signal
 */
function renderWorkQueueFiles(snapshot, signal) {
  const files = [
    { path: '.github/workflows/aw.json', label: 'Queue configuration', content: snapshot.declaration },
    ...(snapshot.ledger ? [{ path: 'work-queue.jsonl', label: 'Queue ledger', content: snapshot.ledger.content }] : [])
  ];
  const content = renderLiveRegion('article', 'cao-memory-file-content', { tabindex: '-1' });
  const buttons = files.map((file) => {
    const button = renderRepositoryFileButton({
      path: file.path, size: new TextEncoder().encode(file.content).byteLength
    }, file.label, { 'aria-label': file.label }, () => {
      viewer.select({ path: file.path, button, read: async () => file.content });
    });
    return button;
  });
  const layout = h('div', { className: 'cao-memory-layout', dataset: { memoryView: 'browser' } },
    h('nav', { className: 'cao-memory-tree', 'aria-label': 'Work queue files' },
      h('h2', null, 'Files'),
      h('p', { className: 'campaign-memory-branch' }, snapshot.repository),
      h('ul', null, ...buttons.map((button) => h('li', null, button))),
      h('p', { className: 'campaign-memory-branch' }, snapshot.ledger
        ? `work-queue at ${snapshot.ledger.commit.slice(0, 7)}`
        : 'No work-queue branch has been published.')
    ),
    content
  );
  const viewer = attachRepositoryFilePane(layout, content, {
    key: 'work-queue-explorer', signal, deferFocus: true,
    prompt: () => 'Select a file to inspect declared settings or retained records. The ledger is not replayed.',
    empty: 'The queue ledger contains no records.',
    error: 'Unable to display this file.'
  });
  return layout;
}
