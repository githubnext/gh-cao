// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  EXTENSION_UPDATE_CHANNEL_KEY,
  renderExtensionUpdateControl,
  resetExtensionUpdatePhase
} from '../../src/components/extension-update-control.js';

/** @param {number} status @param {unknown} body */
function jsonResponse(status, body) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

const available = { current: 'v0.2.5', channel: 'prerelease', latest: 'v0.2.14', latestUrl: 'https://github.com/githubnext/gh-cao/releases/tag/v0.2.14', prerelease: true, updateAvailable: true, updatable: true, checkedAt: '2026-12-01T00:00:00Z' };

async function settle() {
  for (let index = 0; index < 5; index += 1) await new Promise((resolve) => setTimeout(resolve, 0));
}

beforeEach(() => {
  document.head.innerHTML = '<meta name="dashboard-data-backend" content="server-http">';
  localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
  document.head.replaceChildren();
  document.body.replaceChildren();
  resetExtensionUpdatePhase();
});

describe('gh cao extension update control', () => {
  it('is omitted for static and hosted OAuth dashboards', () => {
    document.head.innerHTML = '';
    expect(renderExtensionUpdateControl()).toBeNull();
    document.head.innerHTML = '<meta name="dashboard-data-backend" content="server-http"><meta name="cao-auth-mode" content="github">';
    expect(renderExtensionUpdateControl()).toBeNull();
  });

  it('hides itself when the server exposes no update control', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => jsonResponse(404, { error: 'gh cao update control is unavailable' })));
    const control = /** @type {HTMLElement} */ (renderExtensionUpdateControl());
    document.body.append(control);
    await settle();
    expect(control.textContent).toBe('');
  });

  it('checks the persisted channel and switches channels on selection', async () => {
    localStorage.setItem(EXTENSION_UPDATE_CHANNEL_KEY, 'prerelease');
    const fetch = vi.fn(async (/** @type {string} */ url) => url.includes('channel=prerelease')
      ? jsonResponse(200, available)
      : jsonResponse(200, { ...available, channel: 'latest', latest: 'v0.2.5', prerelease: false, updateAvailable: false }));
    vi.stubGlobal('fetch', fetch);
    const control = /** @type {HTMLElement} */ (renderExtensionUpdateControl());
    document.body.append(control);
    await settle();
    expect(control.querySelector('button')?.textContent).toBe('Update to v0.2.14');
    const select = /** @type {HTMLSelectElement} */ (control.querySelector('select'));
    expect(select.value).toBe('prerelease');

    select.value = 'latest';
    select.dispatchEvent(new Event('change'));
    await settle();
    expect(localStorage.getItem(EXTENSION_UPDATE_CHANNEL_KEY)).toBe('latest');
    expect(control.querySelector('button')).toBeNull();
    expect(control.textContent).toContain('Up to date');
  });

  it('reports an unavailable release check without claiming the extension is current', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => jsonResponse(200, { current: 'v0.2.5', channel: 'latest', updateAvailable: false, updatable: true, checkError: 'published gh cao releases could not be read', checkedAt: '2026-12-01T00:00:00Z' })));
    const control = /** @type {HTMLElement} */ (renderExtensionUpdateControl());
    document.body.append(control);
    await settle();
    expect(control.querySelector('button')).toBeNull();
    expect(control.textContent).toContain('Release check unavailable');
    expect(control.textContent).not.toContain('Up to date');
  });

  it('links to the release when this installation cannot update in place', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => jsonResponse(200, { ...available, channel: 'latest', updatable: false, reason: 'development build' })));
    const control = /** @type {HTMLElement} */ (renderExtensionUpdateControl());
    document.body.append(control);
    await settle();
    expect(control.querySelector('button')).toBeNull();
    expect(control.querySelector('a')?.getAttribute('href')).toBe(available.latestUrl);
  });

  it('installs the confirmed release, waits for the restart, then reloads', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
    localStorage.setItem(EXTENSION_UPDATE_CHANNEL_KEY, 'prerelease');
    /** @type {Array<{ url: string, init?: RequestInit }>} */
    const requests = [];
    vi.stubGlobal('fetch', vi.fn(async (/** @type {string} */ url, /** @type {RequestInit} */ init) => {
      requests.push({ url, init });
      if (url.endsWith('/api/health')) return jsonResponse(200, { status: 'ok' });
      if (init?.method === 'POST') return jsonResponse(202, { version: 'v0.2.14', restarting: true });
      return jsonResponse(200, available);
    }));
    const reload = vi.fn();
    const control = /** @type {HTMLElement} */ (renderExtensionUpdateControl({ reload }));
    document.body.append(control);
    await settle();
    control.querySelector('button')?.click();
    await vi.waitFor(() => expect(reload).toHaveBeenCalledOnce(), { timeout: 3000 });
    const install = requests.find(({ init }) => init?.method === 'POST');
    expect(JSON.parse(String(install?.init?.body))).toEqual({ channel: 'prerelease', version: 'v0.2.14' });
    vi.useRealTimers();
  });
});
