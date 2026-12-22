import { h } from '../dom.js';
import { octicon } from '../octicons.js';

const FILE_HISTORY_KEY = 'caoMemoryViewer';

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
    if (active) showFile();
    else showFiles();
    setParent(active ? '' : parentPage);
  };
  const onHistoryChange = () => {
    const current = view?.history.state?.[FILE_HISTORY_KEY] === scopeKey;
    if (current === active) return;
    active = current;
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
