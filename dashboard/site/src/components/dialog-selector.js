import { h } from '../dom.js';
import { debounce } from '../debounce.js';
import { createDebug, diagnosticErrorName } from '../debug.js';
import { effect, render, state } from '../reactive.js';
import { renderLiveRegion } from './ui-primitives.js';
import { REPOSITORY_PATTERN, REPOSITORY_SEARCH_PATTERN } from '../dialog-selector.js';
import { localCliQueueCapability } from '../backend-mode.js';
import { octicon } from '../octicons.js';

const debugSelector = createDebug('components:dialog-selector');

/**
 * A transient external selector: its server-declared query and mapping own the
 * choices. This component only presents them and manages local selection.
 * @param {string} actionId
 * @param {import('../dialog-selector.js').DialogSelector} definition
 * @param {{ signal: AbortSignal, select: (value: string | null) => void }} options
 */
export function createDialogSelector(actionId, definition, { signal, select }) {
  const choices = state(/** @type {Array<{ value: string, label: string, description: string }>} */ ([]));
  const selected = state(/** @type {string | null} */ (null));
  const searchHint = 'Select a repository below or search by owner/repository.';
  const message = state(searchHint);
  const busy = state(false);
  const disabled = state(false);
  let generation = 0;
  /** @type {AbortController | undefined} */
  let request;
  /** @type {ReturnType<typeof setTimeout> | undefined} */
  let slowSearchTimer;
  const clearSlowSearch = () => {
    clearTimeout(slowSearchTimer);
    slowSearchTimer = undefined;
  };
  const invalidate = () => {
    generation += 1;
    request?.abort();
    request = undefined;
    lookup.cancel();
    clearSlowSearch();
    busy.set(false);
  };
  const lookup = debounce(async (/** @type {string} */ text) => {
    const initial = text === '';
    const wildcard = definition['allow-patterns'] === true && text.includes('*');
    const current = generation;
    request = new AbortController();
    busy.set(true);
    debugSelector({ event: 'search.start', textLength: text.length });
    message.set(initial ? 'Loading repositories...' : wildcard ? 'Resolving wildcard matches...' : 'Searching repositories...');
    slowSearchTimer = setTimeout(() => {
      if (current !== generation || signal.aborted) return;
      message.set('GitHub search is taking longer than usual. You can keep typing to refine your search or cancel.');
    }, 2000);
    try {
      const capability = localCliQueueCapability();
      const response = await fetch('./__cli_commands/selector', {
        method: 'POST', redirect: 'error',
        headers: { 'Content-Type': 'application/json', ...(capability && { 'X-CAO-CLI-Session': capability }) },
        body: JSON.stringify({ id: actionId, text }), signal: request.signal
      });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error || 'Repository search failed.');
      if (current !== generation || signal.aborted) return;
      const options = wildcard
        ? [{
            value: text,
            label: text,
            description: 'Use wildcard: resolve accessible matches to exact repositories in review mode.'
          }, ...result.options.filter((/** @type {{ value: string }} */ option) => option.value !== text)]
        : result.options;
      choices.set(options);
      debugSelector({ event: 'search.result', status: 'ok', count: result.options.length, limit: definition.query.limit });
      message.set(wildcard
        ? result.options.length === definition.query.limit
          ? `Showing the first ${definition.query.limit} exact wildcard matches. Select the wildcard or one repository.`
          : `${result.options.length} exact wildcard ${result.options.length === 1 ? 'match' : 'matches'}. Select the wildcard or one repository.`
        : result.options.length === definition.query.limit
        ? `Showing the first ${definition.query.limit} repositories. Refine your search to narrow the results.`
        : result.options.length ? searchHint
        : initial ? 'No repositories found for this owner. Search by owner/repository.'
        : 'No repositories found.');
    } catch (error) {
      if (current !== generation || signal.aborted) return;
      debugSelector({ event: 'search.result', status: 'error', error: diagnosticErrorName(error) });
      message.set(error instanceof Error ? error.message : 'Repository search failed.');
    } finally {
      if (current === generation && !signal.aborted) {
        clearSlowSearch();
        busy.set(false);
      }
    }
  }, definition['debounce-ms']);
  const input = /** @type {HTMLInputElement} */ (h('input', {
    type: 'search', className: 'dialog-selector-input', 'aria-label': definition.label,
    role: 'combobox', 'aria-autocomplete': 'list', 'aria-expanded': 'false',
    spellcheck: false, autocapitalize: 'none',
    autocomplete: 'off',
    placeholder: definition.placeholder ?? 'Search repositories', maxLength: 200,
    onInput: () => {
      invalidate();
      results.scrollTop = 0;
      choices.set([]);
      selected.set(null);
      select(null);
      const text = input.value.trim();
      if (definition['allow-patterns'] && text.includes('*')) {
        if (REPOSITORY_PATTERN.test(text)) {
          choices.set([{ value: text, label: text,
            description: 'Use wildcard: resolve accessible matches to exact repositories in review mode.' }]);
          message.set('Waiting to resolve exact wildcard matches...');
          lookup(text);
          return;
        }
        message.set('Enter an owner/repository pattern, for example octo/* or octo/service-*.');
        return;
      }
      const ready = REPOSITORY_SEARCH_PATTERN.test(text);
      message.set(ready ? 'Waiting to search...' : searchHint);
      if (ready) lookup(text);
    },
    onKeyDown: (/** @type {KeyboardEvent} */ event) => {
      if (event.key !== 'ArrowDown') return;
      const first = results.querySelector('button:not(:disabled)');
      if (!(first instanceof HTMLButtonElement)) return;
      event.preventDefault();
      first.focus();
    }
  }));
  input.setAttribute('autocorrect', 'off');
  const status = renderLiveRegion('output', 'dialog-selector-status');
  const resultsId = `dialog-selector-${actionId}`;
  input.setAttribute('aria-controls', resultsId);
  const results = h('div', { id: resultsId, className: 'dialog-selector-options', role: 'listbox', 'aria-label': 'Repository options' });
  const root = h('div', { className: 'dialog-selector' }, h('label', null, definition.label, input), status, results);
  effect(() => {
    input.disabled = disabled.get();
    status.textContent = message.get();
    results.setAttribute('aria-busy', String(busy.get()));
    input.setAttribute('aria-expanded', String(choices.get().length > 0));
  }, { signal });
  render(results, () => choices.get().map((option) => h('button', {
      type: 'button', role: 'option', className: 'dialog-selector-option',
      'aria-selected': String(selected.get() === option.value),
      dataset: { key: option.value },
      disabled: disabled.get(),
      onClick: () => {
        input.value = option.value;
        selected.set(option.value);
        select(option.value);
      }
    }, h('span', null, h('strong', null, option.label),
      option.description ? h('small', null, option.description) : null), octicon('check'))), { signal });
  signal.addEventListener('abort', invalidate, { once: true });
  return {
    root,
    focus: () => input.focus(),
    setDisabled: (/** @type {boolean} */ value) => disabled.set(value),
    cancel: invalidate,
    reset() {
      invalidate();
      input.value = '';
      results.scrollTop = 0;
      selected.set(null);
      choices.set([]);
      message.set('Loading repositories...');
      select(null);
      lookup('');
    }
  };
}
