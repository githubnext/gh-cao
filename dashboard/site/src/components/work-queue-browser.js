import { h } from '../dom.js';
import { effect, onCleanup, state } from '../reactive.js';
import { queryRemoteWorkQueue, usesRemoteDataBackend } from '../remote-data-backend.js';
import { createFactoryScope } from './factory-elements.js';
import { errorMessage } from './count-formatters.js';
import { renderEmptyMessage, renderLiveRegion, renderLoadingMessage } from './ui-primitives.js';
import { renderMemoryFileContent } from './memory-file-content.js';
import { createMobileFileNavigation, renderRepositoryFileButton, renderRepositoryFileHeader } from './repository-file-browser.js';

export function renderWorkQueueBrowser() {
  const scope = createFactoryScope();
  const root = h('section', { className: 'cao-memory-browser', 'aria-label': 'Work queue explorer' });
  scope.bind(root);
  if (!usesRemoteDataBackend()) {
    root.append(renderEmptyMessage('Work queue evidence requires a dashboard server connected to a control repository.'));
    return root;
  }
  root.append(renderLoadingMessage('Loading work queue evidence...'));
  queryRemoteWorkQueue(scope.signal).then((snapshot) => {
    scope.signal.throwIfAborted();
    root.replaceChildren(snapshot
      ? renderWorkQueueFiles(snapshot, scope.signal)
      : renderEmptyMessage('No work queues are explicitly declared in .github/workflows/aw.json.'));
  }).catch((error) => {
    if (!scope.signal.aborted) {
      root.replaceChildren(renderEmptyMessage(`Work queue evidence is unavailable. ${errorMessage(error)}`, { role: 'alert' }));
    }
  });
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
  const selected = state(-1);
  const buttons = files.map((file, index) => renderRepositoryFileButton({
    path: file.path, size: new TextEncoder().encode(file.content).byteLength
  }, file.label, { 'aria-label': file.label }, () => {
    selected.set(index);
    navigation.open();
  }));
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
  const showFile = () => {
    layout.dataset.memoryView = 'file';
    content.focus();
  };
  const navigation = createMobileFileNavigation(layout, 'work-queues', '', showFile, (restoreFocus = true) => {
    layout.dataset.memoryView = 'browser';
    if (restoreFocus) {
      layout.ownerDocument.defaultView?.requestAnimationFrame(() => {
        if (!signal.aborted && layout.dataset.memoryView === 'browser') buttons[selected.get()]?.focus();
      });
    }
  }, signal, false);
  content.append(renderEmptyMessage('Select a file to inspect declared settings or retained records. The ledger is not replayed.'));
  effect(() => {
    const index = selected.get();
    const file = files[index];
    if (!file) return;
    for (const [i, button] of buttons.entries()) {
      if (i === index) button.setAttribute('aria-current', 'true');
      else button.removeAttribute('aria-current');
    }
    showFile();
    const controller = new AbortController();
    onCleanup(() => controller.abort());
    const body = h('div', { className: 'memory-file-body' }, renderLoadingMessage('Loading file...'));
    content.replaceChildren(renderRepositoryFileHeader(file.path), body);
    if (file.content.length === 0) {
      body.replaceChildren(renderEmptyMessage('The queue ledger contains no records.'));
      return;
    }
    renderMemoryFileContent(file.path, file.content, controller.signal).then((view) => {
      if (!controller.signal.aborted) body.replaceChildren(view);
    }).catch((error) => {
      if (!controller.signal.aborted) {
        body.replaceChildren(renderEmptyMessage(`Unable to display this file. ${errorMessage(error)}`, { role: 'alert' }));
      }
    });
  }, { signal });
  return layout;
}
