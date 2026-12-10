// Process-lifecycle control for the owning local `gh cao dashboard` process.
// It reports no canonical data, so it is not expressible in Dashboard Language.
import { h } from '../dom.js';
import { createDebug, diagnosticErrorName } from '../debug.js';
import { usesGitHubAuthentication } from '../auth.js';
import { usesRemoteDataBackend } from '../backend-mode.js';
import { publishNotification } from '../notification-service.js';
import { octicon } from '../octicons.js';
import { render, state } from '../reactive.js';
import { checkExtensionUpdate, installExtensionUpdate, waitForDashboardServer } from '../remote-data-backend.js';
import { createFactoryScope } from './factory-elements.js';

const debugExtensionUpdate = createDebug('extension-update');

export const EXTENSION_UPDATE_CHANNEL_KEY = 'cao-extension-update-channel';
export const EXTENSION_UPDATE_CHECK_INTERVAL_MS = 60 * 60 * 1000;

/** @typedef {'latest' | 'prerelease'} ExtensionUpdateChannel */
/** @typedef {{ current: string, channel: ExtensionUpdateChannel, latest?: string, latestUrl?: string, prerelease?: boolean, updateAvailable: boolean, updatable: boolean, reason?: string, checkError?: string }} ExtensionUpdateStatus */

/** @returns {ExtensionUpdateChannel} */
function storedChannel() {
  try {
    return globalThis.localStorage?.getItem(EXTENSION_UPDATE_CHANNEL_KEY) === 'prerelease' ? 'prerelease' : 'latest';
  } catch (error) {
    debugExtensionUpdate({ event: 'channel-read-failed', errorName: diagnosticErrorName(error) });
    return 'latest';
  }
}

/** @param {ExtensionUpdateChannel} channel */
function storeChannel(channel) {
  try {
    globalThis.localStorage?.setItem(EXTENSION_UPDATE_CHANNEL_KEY, channel);
  } catch (error) {
    // Storage may be unavailable; the selection still applies to this page.
    debugExtensionUpdate({ event: 'channel-persist-failed', channel, errorName: diagnosticErrorName(error) });
  }
}

/** Shared across footer re-renders so an in-flight update survives them. */
const phase = state(/** @type {'idle' | 'updating' | 'restarting'} */ ('idle'));

/**
 * @param {{ reload?: () => void }} [options]
 * @returns {HTMLElement | null}
 */
export function renderExtensionUpdateControl({ reload = () => globalThis.location.reload() } = {}) {
  if (!usesRemoteDataBackend() || usesGitHubAuthentication()) return null;
  const scope = createFactoryScope();
  const channel = state(storedChannel());
  const status = state(/** @type {ExtensionUpdateStatus | null} */ (null));
  const available = state(true);
  let checking = /** @type {AbortController | null} */ (null);

  async function check() {
    checking?.abort();
    const controller = new AbortController();
    checking = controller;
    scope.signal.addEventListener('abort', () => controller.abort(), { once: true, signal: controller.signal });
    try {
      const result = /** @type {ExtensionUpdateStatus} */ (await checkExtensionUpdate(channel.get(), controller.signal));
      if (controller.signal.aborted) return;
      status.set(result);
      debugExtensionUpdate({ event: 'checked', channel: result.channel, updateAvailable: result.updateAvailable, updatable: result.updatable });
    } catch (error) {
      if (controller.signal.aborted) return;
      if (/** @type {{ status?: number }} */ (error)?.status === 404) available.set(false);
      status.set(null);
      debugExtensionUpdate({ event: 'check-failed', errorName: diagnosticErrorName(error) });
    }
  }

  async function update() {
    const current = status.get();
    if (!current?.latest || phase.get() !== 'idle') return;
    phase.set('updating');
    debugExtensionUpdate({ event: 'install-started', channel: channel.get() });
    try {
      await installExtensionUpdate(channel.get(), current.latest, scope.signal);
      phase.set('restarting');
      publishNotification({ message: `gh cao ${current.latest} installed. Restarting the dashboard…`, tone: 'success' });
      const restarted = await waitForDashboardServer(scope.signal);
      debugExtensionUpdate({ event: 'restart-wait', status: restarted ? 'ready' : scope.signal.aborted ? 'aborted' : 'timed-out' });
      if (restarted) reload();
      else if (!scope.signal.aborted) {
        phase.set('idle');
        publishNotification({ message: 'The dashboard did not restart. Run gh cao dashboard again.', tone: 'error' });
      }
    } catch (error) {
      phase.set('idle');
      debugExtensionUpdate({ event: 'install-failed', aborted: scope.signal.aborted, errorName: diagnosticErrorName(error) });
      if (scope.signal.aborted) return;
      publishNotification({ message: error instanceof Error ? error.message : 'gh cao update failed.', tone: 'error' });
      void check();
    }
  }

  const root = h('span', { className: 'report-footer-extension-update' });
  render(root, () => {
    if (!available.get()) return null;
    const result = status.get();
    const currentPhase = phase.get();
    const select = h('select', {
      className: 'report-footer-extension-channel',
      'aria-label': 'gh cao update channel',
      disabled: currentPhase !== 'idle',
      onChange: (/** @type {Event} */ event) => {
        const value = /** @type {HTMLSelectElement} */ (event.currentTarget).value === 'prerelease' ? 'prerelease' : 'latest';
        storeChannel(value);
        channel.set(value);
        status.set(null);
        void check();
      }
    },
    h('option', { value: 'latest', selected: channel.get() === 'latest' }, 'Latest'),
    h('option', { value: 'prerelease', selected: channel.get() === 'prerelease' }, 'Pre-release'));
    let action = null;
    if (currentPhase !== 'idle') {
      action = h('span', { role: 'status' }, octicon('sync'), currentPhase === 'updating' ? 'Updating gh cao…' : 'Restarting…');
    } else if (result?.updateAvailable && result.updatable) {
      action = h('button', { type: 'button', className: 'report-footer-extension-install', onClick: () => void update() },
        octicon('download'), `Update to ${result.latest}`);
    } else if (result?.updateAvailable) {
      action = result.latestUrl
        ? h('a', { href: result.latestUrl, title: result.reason ?? '' }, `${result.latest} available`)
        : h('span', { title: result.reason ?? '' }, `${result.latest} available`);
    } else if (result?.checkError) {
      action = h('span', { className: 'report-footer-extension-current', title: result.checkError }, 'Release check unavailable');
    } else if (result) {
      action = h('span', { className: 'report-footer-extension-current', title: `Newest ${result.channel} release` }, 'Up to date');
    }
    return h('span', { className: 'report-footer-extension-update-body' }, select, action);
  }, { signal: scope.signal });
  scope.bind(root);
  void check();
  const timer = setInterval(() => void check(), EXTENSION_UPDATE_CHECK_INTERVAL_MS);
  scope.signal.addEventListener('abort', () => {
    clearInterval(timer);
    checking?.abort();
  }, { once: true });
  return root;
}

/** Test hook: resets the shared update phase. */
export function resetExtensionUpdatePhase() {
  phase.set('idle');
}
