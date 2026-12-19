import { h } from '../dom.js';
import { renderThemeControl } from './theme-settings.js';
import { collectFullDiagnostics } from '../diagnostics.js';
import { capturedConsoleLogText } from '../console-log-capture.js';
import { createDebug, fullDebugUrl } from '../debug.js';
import { copyTextToClipboard, createCopyControl, renderCheckbox } from './ui-primitives.js';
import { errorMessage } from './count-formatters.js';
import { isPlainObject, renderLazyDisclosure, renderLiveRegion, renderSectionHeading } from './ui-primitives.js';
import { renderSettingsCliActions } from './cli-actions.js';
import { createFactoryScope } from './factory-elements.js';
import { renderResetDashboardControl } from './reset-dashboard-control.js';
import { renderServerLogsSetting, renderServerLogsView } from './server-logs.js';
import { batch, effect, render, state, untracked } from '../reactive.js';
import {
  automaticDashboardBackgroundUpdatesActive,
  automaticDashboardDataUpdatesEnabled,
  dashboardBackgroundUpdatesUnavailableReason,
  dashboardInstalled,
  onAutomaticDashboardBackgroundUpdateStatus,
  setAutomaticDashboardDataUpdatesEnabled
} from '../dashboard-data-updates.js';

const debugConfigurationView = createDebug('configuration-view');

/** @type {Record<string, string>} */
const EXACT_EXPLANATIONS = {
  '$schema': 'Connects this file to the published policy schema for editor completion and validation.',
  version: 'Selects the policy contract version. Version 1 is currently required.',
  'control-plane': 'Defines what this control repository may discover, dispatch, and publish.',
  'control-plane.scope': 'Places the outer boundary on repositories the control plane may consider.',
  'control-plane.scope.allowed-owners': 'Limits discovery to these GitHub owners.',
  'control-plane.scope.allowed-repositories': 'Limits discovery to these exact owner/repository names.',
  'control-plane.inventory': 'Bounds deterministic repository discovery and partitions large inventories.',
  'control-plane.inventory.max-scan-repositories': 'Caps repositories inspected during discovery.',
  'control-plane.inventory.cell-count': 'Splits discovery into this many stable cells.',
  'control-plane.inventory.cell-index': 'Selects the zero-based discovery cell; it must be smaller than cell-count.',
  'control-plane.inventory.batch-size': 'Caps repositories processed in one inventory batch.',
  'control-plane.inventory.batch-index': 'Selects the zero-based inventory batch.',
  'control-plane.web': 'Configures presentation without granting operational authority.',
  'control-plane.web.experimental': 'Shows dashboard views marked as experimental.',
  'control-plane.web.favicon': 'Sets the dashboard favicon to a safe HTTPS URL or non-traversing local path.',
  'control-plane.defaults': 'Supplies inherited campaign limits when a campaign does not override them.',
  'control-plane.defaults.mode': 'Sets the inherited execution mode. Review proposes changes; live may write authorized outputs.',
  'control-plane.defaults.max-repositories': 'Caps repositories selected by each campaign.',
  'control-plane.defaults.rollout-percent': 'Deterministically limits the percentage of eligible repositories selected.',
  'control-plane.defaults.monthly-ai-credit-budget': 'Deprecated compatibility field; it no longer gates monthly AI Credit usage.',
  'control-plane.campaigns': 'Declares installed operation campaigns and their permitted behavior.',
  'control-plane.publishing': 'Controls optional publishing of reviewed operation issues.',
  'control-plane.publishing.enabled': 'Enables or disables reviewed operation publishing.',
  'control-plane.publishing.control-repositories': 'Lists repositories allowed to receive published operations.',
  'control-plane.publishing.reviewers': 'Lists GitHub users who may approve published operations.',
  'gh-aw-version': 'Pins the exact gh-aw release that campaign infrastructure installs and fleet maintenance compares against.',
  git: 'Overrides the non-secret commit identity used for local dashboard maintenance only.',
  'control-plane.activity': 'Selects the exact repositories whose workflow activity is observed.',
  'control-plane.activity.public-only': 'Restricts collection to public repositories with the built-in workflow token; restricted evidence stays partial.',
  'control-plane.activity.repositories': 'Lists the exact owner/repository names whose activity is collected.',
  'control-plane.web.host': 'Describes the dashboard hosting target and its operational store without granting authority.',
  'control-plane.web.host.target': 'Selects the hosting module and listener properties.',
  'control-plane.web.host.target.module': 'Names the hosting module that serves the dashboard.',
  'control-plane.web.host.target.replicas': 'Declares the number of server replicas the host runs.',
  'control-plane.web.host.operational-store': 'Selects the store that holds operational state.',
  'control-plane.web.host.operational-store.backend': 'Names the operational store backend.',
  'control-plane.workflows': 'Declares rollout limits for individual installed workflows.',
  'control-plane.operations': 'Declares rollout limits for individual operations.',
  'control-plane.marketplace': 'Configures the package registries the marketplace reads; it grants no write authority.',
  'control-plane.marketplace.cache-ttl-seconds': 'Sets how long marketplace registry listings are cached.',
  'control-plane.marketplace.registries': 'Lists the registries the marketplace may read.',
  'control-plane.token-broker.copilot-requests': 'Authorizes exact workflow identities to request Copilot credentials; an empty list authorizes nothing.',
  'target-authority': 'Grants one control repository authority to run named campaigns live against this target.',
  'target-authority.campaigns': 'Maps campaign identifiers to their authorized control repositories.'
};

/** @param {string} path @param {unknown} value */
function explanation(path, value) {
  if (EXACT_EXPLANATIONS[path]) return EXACT_EXPLANATIONS[path];
  if (/^control-plane\.scope\.allowed-owners\.\d+$/.test(path)) return 'An owner included in the discovery boundary.';
  if (/^control-plane\.scope\.allowed-repositories\.\d+$/.test(path)) return 'An exact repository included in the discovery boundary.';
  if (/^control-plane\.publishing\.(control-repositories|reviewers)\.\d+$/.test(path)) return 'One explicitly allowed publishing destination or reviewer.';
  if (/^control-plane\.campaigns\.[^.]+$/.test(path)) return 'Configures one operation campaign; omitted limits inherit from control-plane.defaults.';
  if (/^control-plane\.campaigns\.[^.]+\.enabled$/.test(path)) return 'Controls whether this campaign may activate.';
  if (/^control-plane\.campaigns\.[^.]+\.mode$/.test(path)) return 'Sets this campaign to review-only proposals or authorized live output.';
  if (/^control-plane\.campaigns\.[^.]+\.(max-repositories|rollout-percent|monthly-ai-credit-budget)$/.test(path)) {
    return 'Overrides the matching control-plane default for this campaign.';
  }
  if (/^control-plane\.campaigns\.[^.]+\.icon$/.test(path)) return 'Selects the Octicon used to identify this campaign.';
  if (/^control-plane\.campaigns\.[^.]+\.targets$/.test(path)) return 'Defines exact repository mode overrides without widening global scope.';
  if (/^control-plane\.campaigns\.[^.]+\.targets\.[^.]+\/[^.]+$/.test(path)) return 'Overrides policy for this exact target repository.';
  if (/^control-plane\.campaigns\.[^.]+\.targets\.[^.]+\/[^.]+\.mode$/.test(path)) return 'Narrows or promotes this exact target between review and live mode.';
  if (/^control-plane\.campaigns\.[^.]+\.workers$/.test(path)) return 'Declares the workers this campaign may dispatch.';
  if (/^control-plane\.campaigns\.[^.]+\.workers\.[^.]+$/.test(path)) return 'Configures one campaign worker.';
  if (/^control-plane\.campaigns\.[^.]+\.workers\.[^.]+\.workflow$/.test(path)) return 'Names the exact installed workflow slug for this worker.';
  if (/^control-plane\.campaigns\.[^.]+\.workers\.[^.]+\.enabled$/.test(path)) return 'Controls whether this worker may be dispatched.';
  if (/^control-plane\.campaigns\.[^.]+\.workers\.[^.]+\.max-mode$/.test(path)) return 'Places a ceiling on this worker so it cannot run in a broader mode.';
  if (/^target-authority\.campaigns\.[^.]+$/.test(path)) return 'Declares target-owned authority for one campaign.';
  if (/^target-authority\.campaigns\.[^.]+\.authority$/.test(path)) return 'Names the only control repository authorized for this campaign.';
  if (/^control-plane\.activity\.repositories\.\d+$/.test(path)) return 'An exact repository whose activity is collected.';
  if (/^control-plane\.(workflows|operations)\.[^.]+$/.test(path)) return 'Configures rollout limits for one workflow or operation.';
  if (/^control-plane\.(workflows|operations)\.[^.]+\.enabled$/.test(path)) return 'Controls whether this workflow or operation may run.';
  if (/^control-plane\.(workflows|operations)\.[^.]+\.mode$/.test(path)) return 'Sets review-only proposals or authorized live output for this workflow or operation.';
  if (/^control-plane\.(workflows|operations)\.[^.]+\.max-mode$/.test(path)) return 'Places a ceiling so this workflow or operation cannot run in a broader mode.';
  if (/^control-plane\.(workflows|operations)\.[^.]+\.(max-repositories|rollout-percent|monthly-ai-credit-budget)$/.test(path)) {
    return 'Overrides the matching control-plane default for this workflow or operation.';
  }
  if (/^control-plane\.(workflows|operations)\.[^.]+\.targets$/.test(path)) return 'Defines exact repository mode overrides without widening global scope.';
  if (/^control-plane\.(workflows|operations)\.[^.]+\.targets\.[^.]+\/[^.]+$/.test(path)) return 'Overrides policy for this exact target repository.';
  if (/^control-plane\.(workflows|operations)\.[^.]+\.targets\.[^.]+\/[^.]+\.mode$/.test(path)) return 'Narrows or promotes this exact target between review and live mode.';
  if (/^control-plane\.campaigns\.[^.]+\.workflow-values(\.\d+)?$/.test(path)) return 'Declares workflow value measurement collectors for this campaign.';
  if (/^control-plane\.campaigns\.[^.]+\.workflow-values\.\d+\.(repository|workflow|enabled|start|api-requests|collector)$/.test(path)) {
    return 'Identifies or bounds one workflow value measurement collector.';
  }
  if (/^control-plane\.campaigns\.[^.]+\.workflow-values\.\d+\.(acquisition|evidence)\./.test(path)) {
    return 'Declares the evidence acquisition or checked-in evidence a workflow value collector may use.';
  }
  if (/^control-plane\.marketplace\.registries\.\d+\.(id|name|repository|path|ref|format|api-url)$/.test(path)) return 'Identifies where this marketplace registry is read from.';
  if (/^control-plane\.marketplace\.registries\.\d+\.auth(\.|$)/.test(path)) return 'Names the credential type or Actions secret used to read this registry; it never holds the secret.';
  if (/^control-plane\.token-broker\.copilot-requests\.workflows\.\d+(\.|$)/.test(path)) return 'Part of one exact workflow identity approved to request Copilot credentials.';
  if (/^\$/.test(path)) return 'Policy document root.';
  return isPlainObject(value) || Array.isArray(value)
    ? 'Groups the policy entries shown below.'
    : 'This entry is not recognized by the current policy vocabulary; validation should be reviewed.';
}

/** @param {unknown} value */
function valueLabel(value) {
  if (Array.isArray(value)) return `${value.length} item${value.length === 1 ? '' : 's'}`;
  if (isPlainObject(value)) return `${Object.keys(value).length} entr${Object.keys(value).length === 1 ? 'y' : 'ies'}`;
  return JSON.stringify(value);
}

/**
 * @param {string} name
 * @param {unknown} value
 * @param {string} path
 * @param {string[]} segments
 * @param {(segments: string[], value: unknown) => void} onChange
 * @param {number} [depth]
 * @returns {HTMLElement}
 */
function renderEntry(name, value, path, segments, onChange, depth = 0) {
  if (isPlainObject(value)) {
    const children = h('div', { className: 'configuration-setting-children' });
    return renderLazyDisclosure(
      'configuration-setting-group',
      [h('span', null, settingLabel(name)), h('small', null, valueLabel(value))],
      children,
      (container) => container.replaceChildren(
        ...Object.entries(value).map(([childName, childValue]) => renderEntry(
          childName,
          childValue,
          `${path}.${childName}`,
          [...segments, childName],
          onChange,
          depth + 1
        ))
      ),
      { open: depth < 2, eagerContent: h('p', { className: 'configuration-setting-description' }, explanation(path, value)) }
    );
  }

  const control = renderSettingControl(name, value, path, (nextValue) => onChange(segments, nextValue));
  return renderConfigurationSettingRow(
    {
      label: h('label', { htmlFor: control.id }, settingLabel(name)),
      description: h('div', null, h('code', null, path), h('p', null, explanation(path, value)))
    },
    control
  );
}

/**
 * Renders the shared "label/description copy beside a control" row used by
 * the policy setting editor and the browser data/debugging settings
 * sections, which otherwise duplicated the same `configuration-setting-row`
 * / `configuration-setting-copy` markup with only the copy content and
 * control differing.
 * @param {{ label: HTMLElement, description?: HTMLElement | null }} copy
 * @param {HTMLElement} control
 * @returns {HTMLElement}
 */
function renderConfigurationSettingRow(copy, control) {
  return h('div', { className: 'configuration-setting-row' },
    h('div', { className: 'configuration-setting-copy' }, copy.label, copy.description),
    control
  );
}

/**
 * Renders the shared `configuration-browser-settings-heading` block used by
 * the browser data-updates and debugging settings sections, which otherwise
 * duplicated the same heading `<div>`/`<h3>`/`<p>` markup with only the
 * heading id, title, and description differing.
 * @param {string} headingId
 * @param {string} title
 * @param {string} description
 * @returns {HTMLElement}
 */
function renderConfigurationSectionHeading(headingId, title, description) {
  return h('div', { className: 'configuration-browser-settings-heading' },
    h('div', null,
      h('h3', { id: headingId }, title),
      h('p', null, description)
    )
  );
}

/**
 * Text settings whose shape `.github/workflows/shared/cao.schema.json` constrains with patterns.
 * A value any alternative accepts is valid; a unit test keeps these aligned with the schema.
 * @type {Record<string, { maxLength?: number, patterns: RegExp[], message: string }>}
 */
export const TEXT_SETTING_CONSTRAINTS = {
  'gh-aw-version': {
    patterns: [/^v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?$/],
    message: 'Use an exact gh-aw release such as v1.2.3.'
  },
  'control-plane.web.favicon': {
    maxLength: 2048,
    patterns: [
      /^https:\/\/(?![^/?#]*@)[^\s?#]+$/,
      /^(?!.*(?:^|\/)\.\.(?:\/|$))\.\/[A-Za-z0-9][A-Za-z0-9._/-]*$/
    ],
    message: 'Use an https:// URL without credentials, or a non-traversing local path such as ./favicon.svg.'
  }
};

/**
 * String-list settings whose items `.github/workflows/shared/cao.schema.json` constrains with a
 * pattern, uniqueness and, for the activity list, a minimum item count. A unit test keeps these
 * aligned with the schema.
 * @type {Record<string, { pattern: RegExp, message: string, minItems?: number }>}
 */
export const LIST_SETTING_CONSTRAINTS = {
  'control-plane.scope.allowed-owners': {
    pattern: /^[A-Za-z0-9][A-Za-z0-9-]*$/,
    message: 'Use one GitHub owner per line, such as githubnext.'
  },
  'control-plane.scope.allowed-repositories': {
    pattern: /^[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+$/,
    message: 'Use one owner/repository name per line, such as github/gh-aw.'
  },
  'control-plane.activity.repositories': {
    pattern: /^[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+$/,
    message: 'Use one owner/repository name per line, such as github/gh-aw.',
    minItems: 1
  }
};

/** @param {string} path @param {string[]} items @returns {string} */
function listSettingProblem(path, items) {
  const constraint = LIST_SETTING_CONSTRAINTS[path];
  if (!constraint) return '';
  if (constraint.minItems !== undefined && items.length < constraint.minItems) {
    return `List at least ${constraint.minItems} item${constraint.minItems === 1 ? '' : 's'}.`;
  }
  const invalid = items.find((item) => !constraint.pattern.test(item));
  if (invalid !== undefined) return `${constraint.message} "${invalid}" is not valid.`;
  const duplicate = items.find((item, index) => items.indexOf(item) !== index);
  return duplicate === undefined ? '' : `Each item must be unique. "${duplicate}" is listed twice.`;
}

const REGISTRY_KEYS = ['id', 'name', 'repository', 'path', 'ref', 'format', 'api-url', 'auth'];
const REGISTRY_REPOSITORY_PATTERN = /^[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+$/;
const REGISTRY_SECRET_PATTERN = /^[A-Z][A-Z0-9_]{0,127}$/;
/** @type {Record<string, string[]>} */
const REGISTRY_AUTH_KEYS = {
  none: ['type'],
  pat: ['type', 'secret'],
  'github-app': ['type', 'app-id-secret', 'private-key-secret', 'installation-id-secret']
};

/**
 * Mirrors `$defs.marketplaceRegistry` and `$defs.marketplaceAuth` in
 * `.github/workflows/shared/cao.schema.json`, the same rules `validateMarketplace` enforces. A unit
 * test keeps the patterns aligned with the schema.
 * @param {unknown} registry @param {number} index @returns {string}
 */
function marketplaceRegistryProblem(registry, index) {
  const where = `Registry ${index + 1}`;
  if (!isPlainObject(registry)) return `${where} must be an object.`;
  const unknown = Object.keys(registry).find((key) => !REGISTRY_KEYS.includes(key));
  if (unknown !== undefined) return `${where} has unknown property "${unknown}".`;
  if (typeof registry.id !== 'string' || !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(registry.id)) {
    return `${where} id must be lowercase letters and digits separated by single hyphens.`;
  }
  if (typeof registry.repository !== 'string' || !REGISTRY_REPOSITORY_PATTERN.test(registry.repository)) {
    return `${where} repository must be owner/repository, such as githubnext/gh-cao.`;
  }
  if (typeof registry.ref !== 'string' || registry.ref.length < 1 || registry.ref.length > 255) {
    return `${where} ref must be 1 to 255 characters.`;
  }
  if ('name' in registry && (typeof registry.name !== 'string' || registry.name.length < 1 || registry.name.length > 100)) {
    return `${where} name must be 1 to 100 characters.`;
  }
  if ('format' in registry && registry.format !== 'packages' && registry.format !== 'workflows') {
    return `${where} format must be packages or workflows.`;
  }
  if ('path' in registry && (
    typeof registry.path !== 'string'
    || registry.path.length > 512
    || !/^(?!\/)(?!.*(?:^|\/)\.\.(?:\/|$))[A-Za-z0-9._/-]*$/.test(registry.path)
  )) {
    return `${where} path must be a relative path without "..".`;
  }
  if ('api-url' in registry) {
    const url = registry['api-url'];
    if (typeof url !== 'string' || !/^https:\/\/\S+$/.test(url)) return `${where} api-url must be an https:// URL.`;
    try {
      const parsed = new URL(url);
      if (parsed.username || parsed.password) return `${where} api-url must not contain credentials.`;
    } catch {
      return `${where} api-url must be a valid https:// URL.`;
    }
  }
  if ('auth' in registry) {
    const auth = registry.auth;
    const keys = isPlainObject(auth) && typeof auth.type === 'string' && Object.hasOwn(REGISTRY_AUTH_KEYS, auth.type)
      ? REGISTRY_AUTH_KEYS[auth.type]
      : undefined;
    if (!isPlainObject(auth) || !keys) return `${where} auth.type must be none, pat, or github-app.`;
    const extra = Object.keys(auth).find((key) => !keys.includes(key));
    if (extra !== undefined) return `${where} auth has unknown property "${extra}".`;
    const badSecret = keys.find((key) => key !== 'type' && (typeof auth[key] !== 'string' || !REGISTRY_SECRET_PATTERN.test(auth[key])));
    if (badSecret !== undefined) return `${where} auth.${badSecret} must name an Actions secret in UPPER_SNAKE_CASE.`;
  }
  return '';
}

/**
 * Validates a JSON-edited array setting; returns the parsed array or a problem description.
 * @param {string} path @param {string} text @returns {{ value: unknown[], problem: '' } | { value?: undefined, problem: string }}
 */
function jsonListSettingProblem(path, text) {
  /** @type {unknown} */
  let parsed;
  try {
    parsed = JSON.parse(text);
  } catch {
    return { problem: 'Enter valid JSON: the text is not a complete JSON array yet.' };
  }
  if (!Array.isArray(parsed)) return { problem: 'Enter a JSON array.' };
  if (path === 'control-plane.marketplace.registries') {
    if (parsed.length > 32) return { problem: 'List at most 32 registries.' };
    for (let index = 0; index < parsed.length; index += 1) {
      const problem = marketplaceRegistryProblem(parsed[index], index);
      if (problem) return { problem };
    }
    const ids = parsed.map((registry) => registry.id);
    const duplicate = ids.find((id, index) => ids.indexOf(id) !== index);
    if (duplicate !== undefined) return { problem: `Each registry id must be unique. "${duplicate}" is listed twice.` };
  }
  return { value: parsed, problem: '' };
}

/** @param {string} path @param {string} value @returns {string} */
function textSettingProblem(path, value) {
  const constraint = TEXT_SETTING_CONSTRAINTS[path];
  if (!constraint) return '';
  const tooLong = constraint.maxLength !== undefined && value.length > constraint.maxLength;
  return !tooLong && constraint.patterns.some((pattern) => pattern.test(value)) ? '' : constraint.message;
}

/** @param {string} name */
function settingLabel(name) {
  if (name === '$schema') return 'Schema';
  return name.replaceAll('-', ' ').replace(/(^|\s)\S/g, (letter) => letter.toUpperCase());
}

/** @param {string} name @param {unknown} value @param {string} path @param {(value: unknown) => void} onChange */
function renderSettingControl(name, value, path, onChange) {
  const id = `configuration-${path.replace(/[^a-z0-9]+/gi, '-').replace(/^-|-$/g, '').toLowerCase()}`;
  if (typeof value === 'boolean') {
    return /** @type {HTMLInputElement} */ (h('input', {
      id,
      className: 'configuration-setting-toggle',
      type: 'checkbox',
      checked: value,
      onChange: /** @param {Event} event */ (event) => onChange(/** @type {HTMLInputElement} */ (event.currentTarget).checked)
    }));
  }
  if (Array.isArray(value)) {
    if (!value.every((item) => typeof item === 'string')) {
      return /** @type {HTMLTextAreaElement} */ (h('textarea', {
        id,
        className: 'configuration-setting-list configuration-setting-json',
        rows: Math.min(12, Math.max(4, value.length + 2)),
        value: JSON.stringify(value, null, 2),
        onInput: /** @param {Event} event */ (event) => {
          const input = /** @type {HTMLTextAreaElement} */ (event.currentTarget);
          // Same contract as the string lists: JSON the policy schema rejects (including a partial
          // edit) stays out of the draft and is flagged, so "Copy updated JSON" never hands out
          // a stale or invalid policy while the editor shows something different.
          const result = jsonListSettingProblem(path, input.value);
          input.setCustomValidity(result.problem);
          if (result.problem) {
            input.setAttribute('aria-invalid', 'true');
            input.title = result.problem;
            input.reportValidity();
            return;
          }
          input.removeAttribute('aria-invalid');
          input.removeAttribute('title');
          onChange(result.value);
        }
      }));
    }
    return /** @type {HTMLTextAreaElement} */ (h('textarea', {
      id,
      className: 'configuration-setting-list',
      rows: Math.min(8, Math.max(3, value.length)),
      value: value.map(String).join('\n'),
      onInput: /** @param {Event} event */ (event) => {
        const input = /** @type {HTMLTextAreaElement} */ (event.currentTarget);
        const items = input.value.split('\n').map((item) => item.trim()).filter(Boolean);
        // Mirror the text and number controls: items the policy schema rejects stay out of the
        // draft, so "Copy updated JSON" never hands out a policy the editor already flags as invalid.
        const problem = listSettingProblem(path, items);
        input.setCustomValidity(problem);
        if (problem) {
          input.setAttribute('aria-invalid', 'true');
          input.title = problem;
          input.reportValidity();
          return;
        }
        input.removeAttribute('aria-invalid');
        input.removeAttribute('title');
        onChange(items);
      }
    }));
  }
  if (name === 'mode' || name === 'max-mode') {
    return /** @type {HTMLSelectElement} */ (h('select', {
      id,
      value: String(value),
      onChange: /** @param {Event} event */ (event) => onChange(/** @type {HTMLSelectElement} */ (event.currentTarget).value)
    },
    h('option', { value: 'review' }, 'Review'),
    h('option', { value: 'live' }, 'Live')));
  }
  return /** @type {HTMLInputElement} */ (h('input', {
    id,
    type: typeof value === 'number' ? 'number' : 'text',
    value: String(value ?? ''),
    ...(typeof value === 'number' ? { min: 0 } : {}),
    onInput: /** @param {Event} event */ (event) => {
      const input = /** @type {HTMLInputElement} */ (event.currentTarget);
      if (typeof value !== 'number') {
        // Mirror the number control: a value the policy schema rejects stays out of the draft, so
        // "Copy updated JSON" never hands out a policy the editor already flags as invalid.
        const problem = textSettingProblem(path, input.value);
        input.setCustomValidity(problem);
        if (problem) {
          input.setAttribute('aria-invalid', 'true');
          input.title = problem;
          input.reportValidity();
          return;
        }
        input.removeAttribute('aria-invalid');
        input.removeAttribute('title');
        onChange(input.value);
        return;
      }
      // A value the control itself rejects (for example below its minimum) must not enter the
      // draft, or "Copy updated JSON" would hand out a policy the editor already flags as invalid.
      const rejected = input.value !== '' && !input.checkValidity();
      if (rejected) input.setAttribute('aria-invalid', 'true');
      else input.removeAttribute('aria-invalid');
      if (rejected) input.reportValidity();
      else if (input.value !== '' && Number.isFinite(input.valueAsNumber)) onChange(input.valueAsNumber);
    }
  }));
}

/** @param {Record<string, unknown>} document @param {string[]} segments @param {unknown} value */
function setDocumentValue(document, segments, value) {
  let parent = document;
  for (const segment of segments.slice(0, -1)) {
    const child = parent[segment];
    if (!isPlainObject(child)) return;
    parent = child;
  }
  parent[segments.at(-1) ?? ''] = value;
}

/** @param {Record<string, unknown>} value */
function cloneDocument(value) {
  return /** @type {Record<string, unknown>} */ (JSON.parse(JSON.stringify(value)));
}

/** @param {Record<string, unknown> | undefined} row */
function policyDocumentFromRow(row) {
  if (isPlainObject(row?.document)) return structuredClone(row.document);
  /** @type {Record<string, unknown> | null} */
  let document = null;
  let reason = typeof row?.raw === 'string' ? 'not-object' : row ? 'missing-raw' : 'missing-row';
  if (typeof row?.raw === 'string') {
    try {
      const parsed = JSON.parse(row.raw);
      if (isPlainObject(parsed)) document = parsed;
    } catch {
      reason = 'invalid-json';
    }
  }
  if (!document) debugConfigurationView('policy document unavailable', { reason });
  return document;
}

/** @param {Record<string, unknown>} policyDocument */
function renderSettingsEditor(policyDocument) {
  const original = cloneDocument(policyDocument);
  const draft = state(cloneDocument(policyDocument));
  const resetRevision = state(0);
  const status = /** @type {HTMLOutputElement} */ (h('output', {
    className: 'configuration-edit-status',
    'aria-live': 'polite'
  }));
  const settings = h('div', { className: 'configuration-settings' });
  const copyControl = createCopyControl({
    getContent: () => JSON.stringify(draft.get(), null, 2),
    label: 'Copy updated JSON',
    buttonClassName: 'configuration-copy-button',
    statusClassName: 'configuration-copy-status',
    successText: 'Updated JSON copied.'
  });
  /** @param {string[]} segments @param {unknown} value */
  const updateValue = (segments, value) => {
    draft.set((current) => {
      const next = cloneDocument(current);
      setDocumentValue(next, segments, value);
      return next;
    });
  };
  const resetButton = h('button', {
    type: 'button',
    className: 'configuration-reset-button',
    onClick: () => batch(() => {
      draft.set(cloneDocument(original));
      resetRevision.set((revision) => revision + 1);
    })
  }, 'Discard changes');
  const diagnosticsStatus = /** @type {HTMLOutputElement} */ (renderLiveRegion('output', 'configuration-copy-status'));
  // `diagnosticsBusy`/`diagnosticsStatusText` are the diagnostics button's
  // entire visible run state; the effect below is the only place that writes
  // them onto the owned button/status nodes, matching the
  // `reset-dashboard-control.js` and `createCopyControl` state/effect shape.
  const diagnosticsBusy = state(false);
  const diagnosticsStatusText = state('');
  const diagnosticsButton = /** @type {HTMLButtonElement} */ (h('button', {
    type: 'button',
    className: 'configuration-diagnostics-button',
    onClick: async () => {
      diagnosticsBusy.set(true);
      diagnosticsStatusText.set('Collecting diagnostics…');
      debugConfigurationView('diagnostics collection started');
      const startedAt = Date.now();
      try {
        const report = await collectFullDiagnostics();
        const copied = await copyTextToClipboard(JSON.stringify(report, null, 2));
        diagnosticsStatusText.set(copied ? 'Diagnostics copied.' : 'Diagnostics collected; copy unavailable.');
        debugConfigurationView('diagnostics collection finished', { status: 'success', copied, durationMs: Date.now() - startedAt });
      } catch (error) {
        const message = errorMessage(error);
        diagnosticsStatusText.set(`Unable to collect diagnostics: ${message}`);
        debugConfigurationView('diagnostics collection finished', {
          status: 'error',
          errorName: error instanceof Error ? error.name : 'Error',
          durationMs: Date.now() - startedAt
        });
      } finally {
        diagnosticsBusy.set(false);
      }
    }
  }, 'Collect diagnostics'));

  const scope = createFactoryScope();
  effect(() => {
    diagnosticsButton.disabled = diagnosticsBusy.get();
    diagnosticsStatus.textContent = diagnosticsStatusText.get();
  }, { signal: scope.signal });
  // Controls already hold the user's edits, so they are rebuilt only when the draft is reset;
  // this keeps the focused control, caret, and disclosure state across edits.
  render(settings, () => {
    resetRevision.get();
    return Object.entries(untracked(() => draft.get())).map(([name, value]) => renderEntry(name, value, name, [name], updateValue));
  }, { signal: scope.signal });
  let lastModified = false;
  effect(() => {
    const currentDraft = draft.get();
    const modified = JSON.stringify(currentDraft) !== JSON.stringify(original);
    copyControl.reset();
    status.textContent = modified ? 'Modified locally' : 'No changes';
    status.setAttribute('data-state', modified ? 'modified' : 'clean');
    if (modified !== lastModified) {
      debugConfigurationView('settings draft state changed', { modified });
      lastModified = modified;
    }
  }, { signal: scope.signal });

  const root = h('div', { className: 'configuration-editor' },
    h('div', { className: 'configuration-editor-toolbar' },
      h('div', null,
        h('strong', null, '.github/workflows/cao.json'),
        status
      ),
      h('div', { className: 'configuration-editor-actions' },
        copyControl.button,
        copyControl.status,
        diagnosticsButton,
        diagnosticsStatus,
        resetButton
      )
    ),
    settings,
    h('p', { className: 'configuration-save-note' },
      'Edits stay in this browser and do not change the policy.'
    )
  );
  scope.bind(root);
  return root;
}

function renderAutomaticDataUpdatesSetting() {
  const unavailableReason = dashboardBackgroundUpdatesUnavailableReason();
  const statusText = () => {
    if (unavailableReason) return unavailableReason;
    if (!automaticDashboardDataUpdatesEnabled()) {
      return 'Off. Dashboard data updates only while the dashboard is open.';
    }
    if (!automaticDashboardBackgroundUpdatesActive()) {
      return 'Turning on. Waiting for this browser to grant and verify background updates.';
    }
    return 'On. Hourly downloads continue after the dashboard is closed and pause on metered connections or unsuitable power conditions.';
  };
  const scope = createFactoryScope();
  const enabled = state(automaticDashboardDataUpdatesEnabled());
  const checkbox = renderCheckbox({
    id: 'configuration-automatic-dashboard-data-updates',
    className: 'configuration-setting-toggle',
    checked: enabled.get(),
    disabled: Boolean(unavailableReason),
    onChange: /** @param {Event} event */ (event) => {
      const checked = /** @type {HTMLInputElement} */ (event.currentTarget).checked;
      setAutomaticDashboardDataUpdatesEnabled(checked);
      enabled.set(checked);
      debugConfigurationView('automatic data updates toggled', { enabled: checked });
    }
  });
  const status = h('p', { className: 'configuration-browser-setting-status', 'aria-live': 'polite' });
  checkbox.setAttribute('aria-describedby', 'configuration-automatic-dashboard-data-updates-status');
  status.id = 'configuration-automatic-dashboard-data-updates-status';
  const section = h('section', { className: 'configuration-browser-settings', 'aria-labelledby': 'configuration-browser-settings-heading' },
    renderConfigurationSectionHeading('configuration-browser-settings-heading', 'Dashboard data', 'Browser preferences apply only to this device.'),
    renderConfigurationSettingRow(
      {
        label: h('label', { htmlFor: checkbox.id }, 'Download updated data every hour'),
        description: h('p', null, 'Uses Periodic Background Sync so downloads continue after the dashboard closes. This requires an installed dashboard app and browser support. It is off by default.')
      },
      checkbox
    ),
    status
  );
  // The smallest DOM update needed from the enabled state: resync the checkbox
  // and status text whenever this setting or its background-update status changes.
  effect(() => {
    checkbox.checked = enabled.get();
    status.textContent = statusText();
  }, { signal: scope.signal });
  const stopStatusUpdates = onAutomaticDashboardBackgroundUpdateStatus(() => {
    const currentlyEnabled = automaticDashboardDataUpdatesEnabled();
    enabled.set(currentlyEnabled);
    debugConfigurationView('automatic data updates status changed', { enabled: currentlyEnabled });
  });
  scope.signal.addEventListener('abort', stopStatusUpdates, { once: true });
  scope.bind(section);
  return section;
}

function renderAppearanceSetting() {
  return h('section', { className: 'configuration-browser-settings', 'aria-labelledby': 'configuration-appearance-heading' },
    renderConfigurationSectionHeading('configuration-appearance-heading', 'Appearance', 'Choose how this dashboard looks.'),
    renderConfigurationSettingRow(
      {
        label: h('span', { className: 'configuration-setting-label' }, 'Theme'),
        description: h('p', null, 'Follow your system setting or choose a theme for this browser.')
      },
      renderThemeControl()
    )
  );
}

function renderDebuggingSettings() {
  if (dashboardInstalled()) return null;

  const copyControl = createCopyControl({
    getContent: capturedConsoleLogText,
    label: 'Copy console logs',
    buttonClassName: 'configuration-transactions-button',
    statusClassName: 'configuration-copy-status',
    successText: 'Console logs copied.',
    failureText: 'Console logs could not be copied.',
    trackState: true
  });
  return h('section', { className: 'configuration-browser-settings configuration-debug-settings', 'aria-labelledby': 'configuration-debug-heading' },
    renderConfigurationSectionHeading('configuration-debug-heading', 'Debugging', 'Collect diagnostic information to share when troubleshooting this dashboard.'),
    renderConfigurationSettingRow(
      {
        label: h('label', null, 'Enable full debugging'),
        description: h('p', null, 'Relaunches this page with all dashboard debug categories enabled.')
      },
      h('a', { href: fullDebugUrl(), className: 'configuration-transactions-button' }, 'Relaunch with debugging')
    ),
    renderConfigurationSettingRow(
      {
        label: h('label', null, 'Console logs'),
        description: h('p', null, 'Copies console output captured since this page was loaded.')
      },
      h('div', { className: 'configuration-debug-copy' }, copyControl.button, copyControl.status)
    )
  );
}

function renderLocalDataActions() {
  return h('div', { className: 'configuration-local-data-actions' },
    renderResetDashboardControl(),
    renderResetDashboardControl({ clearApp: true })
  );
}

/** @param {import('./ui-elements.js').ElementRenderContext} context */
export function renderConfigurationView(context) {
  const row = context.sources['configuration-policy']?.rows?.[0];
  const policyDocument = policyDocumentFromRow(row);
  const headingId = `${context.pageId}-configuration-heading`;
  const root = h('section', { className: 'configuration-view', 'aria-labelledby': headingId },
    renderSectionHeading({
      kicker: 'Policy source of truth',
      id: headingId,
      title: context.title,
      description: context.description,
      headingTag: 'h2'
    }),
    renderAppearanceSetting(),
    renderLocalDataActions(),
    renderSettingsCliActions(),
    renderAutomaticDataUpdatesSetting(),
    isPlainObject(policyDocument)
      ? renderSettingsEditor(policyDocument)
      : h('p', { className: 'configuration-unavailable' }, 'The policy cannot be edited until it contains valid JSON.'),
    renderDebuggingSettings(),
    renderServerLogsSetting(() => {
      const trigger = /** @type {HTMLElement | null} */ (root.querySelector('#configuration-server-logs-link'));
      const view = renderServerLogsView(() => {
        view.remove();
        root.classList.remove('show-server-logs');
        trigger?.focus();
      });
      root.append(view);
      root.classList.add('show-server-logs');
      view.querySelector('button')?.focus();
    })
  );
  return root;
}
