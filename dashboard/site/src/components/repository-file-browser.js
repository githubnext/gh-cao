import { createDebug, diagnosticErrorName } from '../debug.js';
import { h } from '../dom.js';
import { octicon } from '../octicons.js';
import { effect, onCleanup, render, state } from '../reactive.js';
import { errorMessage } from './count-formatters.js';
import { renderMemoryFileContent } from './memory-file-content.js';
import { renderEmptyMessage, renderLoadingMessage } from './ui-primitives.js';

const FILE_HISTORY_KEY = 'caoMemoryViewer';
const debug = createDebug('repository-file-browser');

/**
 * @param {HTMLElement} layout
 * @param {HTMLElement} pane
 * @param {{ key: string, signal: AbortSignal, prompt: () => string, error: string, empty?: string, deferFocus?: boolean }} options
 */
export function attachRepositoryFilePane(layout, pane, options) {
  const { signal } = options;
  const selection = state(/** @type {{ path: string, button: HTMLButtonElement, read: (signal: AbortSignal) => Promise<string> } | null} */ (null));
  const body = state(/** @type {HTMLElement | null} */ (null));
  const showFile = () => {
    layout.dataset.memoryView = 'file';
    pane.focus();
  };
  const navigation = createMobileFileNavigation(layout, options.key, '', showFile, () => {
    layout.dataset.memoryView = 'browser';
    const restore = () => {
      if (!signal.aborted && layout.dataset.memoryView === 'browser') selection.get()?.button.focus();
    };
    if (options.deferFocus) layout.ownerDocument.defaultView?.requestAnimationFrame(restore);
    else restore();
  }, signal, false);
  render(pane, () => {
    const file = selection.get();
    if (!file) return renderEmptyMessage(options.prompt());
    return [
      renderRepositoryFileHeader(file.path),
      h('div', { className: 'memory-file-body' }, body.get() ?? renderLoadingMessage('Loading file...'))
    ];
  }, { signal });
  effect(() => {
    const file = selection.get();
    if (!file) return;
    body.set(null);
    file.button.setAttribute('aria-current', 'true');
    showFile();
    const controller = new AbortController();
    const startedAt = Date.now();
    onCleanup(() => {
      controller.abort();
      file.button.removeAttribute('aria-current');
    });
    file.read(controller.signal).then((text) => options.empty && text === ''
      ? renderEmptyMessage(options.empty)
      : renderMemoryFileContent(file.path, text, controller.signal)).then((view) => {
      if (controller.signal.aborted) return;
      debug({ event: 'file-read', status: 'ok', scope: options.key, durationMs: Date.now() - startedAt });
      body.set(view);
    }).catch((error) => {
      if (!controller.signal.aborted && error?.name !== 'AbortError') {
        debug({
          event: 'file-read', status: 'error', scope: options.key,
          errorName: diagnosticErrorName(error), durationMs: Date.now() - startedAt
        });
        body.set(renderEmptyMessage(`${options.error} ${errorMessage(error)}`, { role: 'alert' }));
      }
    });
  }, { signal });
  return {
    /** @param {NonNullable<ReturnType<typeof selection.get>>} file */
    select(file) {
      selection.set(file);
      navigation.open();
    }
  };
}

/** @param {string} path */
export function renderRepositoryFileHeader(path) {
  return h('header', { className: 'memory-file-header' }, h('h2', null, path));
}

/**
 * Uses one browser-history entry for the mobile file pane so the app chrome is
 * the only back control.
 * @param {HTMLElement} root
 * @param {string} scopeKey
 * @param {string} parentPage
 * @param {() => void} showFile
 * @param {(restoreFocus?: boolean) => void} showFiles
 * @param {AbortSignal} signal
 * @param {boolean} [restoreFile]
 */
export function createMobileFileNavigation(root, scopeKey, parentPage, showFile, showFiles, signal, restoreFile = true) {
  const view = root.ownerDocument.defaultView;
  let active = view?.history.state?.[FILE_HISTORY_KEY] === scopeKey;
  /** @param {'popstate' | 'history-change' | 'open'} source */
  const logNavigation = (source) => debug({ event: 'file-navigation', source, scope: scopeKey, active });
  if (view && active && !restoreFile) {
    const rest = { ...view.history.state };
    delete rest[FILE_HISTORY_KEY];
    view.history.replaceState(rest, '', view.location.href);
    active = false;
  }
  /** @param {string} navigationPage */
  const setParent = (navigationPage) => queueMicrotask(() => {
    if (!root.isConnected) return;
    root.dispatchEvent(new CustomEvent('dashboard-route-parent-change', {
      bubbles: true,
      detail: { navigationPage }
    }));
  });
  /** @param {PopStateEvent} event */
  const onPopState = (event) => {
    active = event.state?.[FILE_HISTORY_KEY] === scopeKey;
    logNavigation('popstate');
    if (active) showFile();
    else showFiles();
    setParent(active ? '' : parentPage);
  };
  const onHistoryChange = () => {
    const current = view?.history.state?.[FILE_HISTORY_KEY] === scopeKey;
    if (current === active) return;
    active = current;
    logNavigation('history-change');
    if (active) showFile();
    else showFiles(false);
    setParent(active ? '' : parentPage);
  };
  view?.addEventListener('popstate', onPopState, { signal });
  view?.addEventListener('dashboard-history-change', onHistoryChange, { signal });
  if (active) {
    showFile();
    setParent('');
  }
  return {
    open() {
      if (!view?.matchMedia?.('(max-width: 700px)').matches) return;
      if (!active) {
        const currentState = view.history.state && typeof view.history.state === 'object'
          ? view.history.state
          : {};
        const handled = !root.dispatchEvent(new CustomEvent('dashboard-history-push', {
          bubbles: true,
          cancelable: true,
          detail: { state: { [FILE_HISTORY_KEY]: scopeKey } }
        }));
        if (!handled) {
          view.history.pushState(
            { ...currentState, [FILE_HISTORY_KEY]: scopeKey },
            '',
            view.location.href
          );
          view.dispatchEvent(new CustomEvent('dashboard-history-change'));
        }
      }
      active = true;
      logNavigation('open');
      setParent('');
    }
  };
}

/** @param {number} bytes */
function formatFileSize(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KiB`;
  return `${(bytes / 1024 ** 2).toFixed(1)} MiB`;
}

/**
 * @param {{ path: string, size: number }} entry
 * @param {string} label
 * @param {Record<string, unknown>} attributes
 * @param {() => void} onclick
 * @returns {HTMLButtonElement}
 */
export function renderRepositoryFileButton(entry, label, attributes, onclick) {
  const extension = entry.path.split('.').at(-1)?.toLowerCase();
  const icon = extension === 'md' ? 'markdown'
    : ['json', 'jsonl', 'yaml', 'yml'].includes(extension ?? '') ? 'file-code'
      : 'file';
  return /** @type {HTMLButtonElement} */ (h(
    'button',
    {
      type: 'button',
      className: 'campaign-memory-file',
      title: `${entry.path} (${formatFileSize(entry.size)})`,
      'aria-label': `${entry.path}, ${formatFileSize(entry.size)}`,
      ...attributes,
      onclick
    },
    octicon(icon),
    h('span', { className: 'memory-file-name' }, label)
  ));
}
