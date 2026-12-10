// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const available = {
  current: 'v0.2.5', channel: 'latest', latest: 'v0.2.14', updateAvailable: true, updatable: true,
  latestUrl: 'https://contoso.invalid/secret-release-url'
};

/** @param {number} status @param {unknown} body */
function jsonResponse(status, body) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

/** @param {string} search */
async function loadWithDebug(search) {
  const output = { debug: vi.fn() };
  vi.doMock('../../src/debug.js', async () => {
    const actual = /** @type {typeof import('../../src/debug.js')} */ (
      await vi.importActual('../../src/debug.js')
    );
    return {
      ...actual,
      createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => search, output })
    };
  });
  vi.resetModules();
  const module = await import('../../src/components/extension-update-control.js');
  return { ...module, output };
}

/** @param {{ debug: import('vitest').Mock }} output */
const ownCalls = (output) => output.debug.mock.calls.filter(([prefix]) => prefix === '[cao:extension-update]');

async function settle() {
  for (let index = 0; index < 5; index += 1) await new Promise((resolve) => setTimeout(resolve, 0));
}

/** @param {(url: string, init?: RequestInit) => Response} respond */
function stubFetch(respond) {
  vi.stubGlobal('fetch', vi.fn(async (/** @type {string} */ url, /** @type {RequestInit} */ init) => respond(url, init)));
}

beforeEach(() => {
  document.head.innerHTML = '<meta name="dashboard-data-backend" content="server-http">';
  localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
  document.head.replaceChildren();
  document.body.replaceChildren();
});

describe('extension-update-control debug logging', () => {
  it('is disabled by default', async () => {
    const { renderExtensionUpdateControl, output } = await loadWithDebug('');
    stubFetch(() => jsonResponse(200, available));
    document.body.append(/** @type {HTMLElement} */ (renderExtensionUpdateControl()));
    await settle();
    document.body.querySelector('button')?.click();
    await settle();
    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs install start and a ready restart under the extension-update category', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
    const { renderExtensionUpdateControl, output } = await loadWithDebug('?debug=extension-update');
    stubFetch((url, init) => {
      if (url.endsWith('/api/health')) return jsonResponse(200, { status: 'ok' });
      if (init?.method === 'POST') return jsonResponse(202, { version: 'v0.2.14', restarting: true });
      return jsonResponse(200, available);
    });
    const reload = vi.fn();
    document.body.append(/** @type {HTMLElement} */ (renderExtensionUpdateControl({ reload })));
    await settle();
    document.body.querySelector('button')?.click();
    await vi.waitFor(() => expect(reload).toHaveBeenCalledOnce(), { timeout: 3000 });
    expect(ownCalls(output)).toEqual([
      ['[cao:extension-update]', { event: 'checked', channel: 'latest', updateAvailable: true, updatable: true }],
      ['[cao:extension-update]', { event: 'install-started', channel: 'latest' }],
      ['[cao:extension-update]', { event: 'restart-wait', status: 'ready' }]
    ]);
  });

  it('logs only the sanitized error name when the install fails', async () => {
    const { renderExtensionUpdateControl, output } = await loadWithDebug('?debug=extension-update');
    stubFetch((url, init) => {
      if (init?.method === 'POST') return jsonResponse(500, { error: 'token ghp_sensitive failure' });
      return jsonResponse(200, available);
    });
    document.body.append(/** @type {HTMLElement} */ (renderExtensionUpdateControl()));
    await settle();
    document.body.querySelector('button')?.click();
    await settle();
    const failure = ownCalls(output).find(([, payload]) => payload.event === 'install-failed');
    expect(failure?.[1]).toEqual({ event: 'install-failed', aborted: false, errorName: expect.any(String) });
    const logged = JSON.stringify(ownCalls(output));
    expect(logged).not.toContain('sensitive');
    expect(logged).not.toContain('v0.2.14');
    expect(logged).not.toContain('contoso.invalid');
    for (const [, payload] of ownCalls(output)) {
      for (const value of Object.values(payload)) expect(['string', 'boolean']).toContain(typeof value);
    }
  });

  it('logs unavailable channel storage as sanitized error names without stored values', async () => {
    const { renderExtensionUpdateControl, output } = await loadWithDebug('?debug=extension-update');
    stubFetch(() => jsonResponse(200, available));
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new TypeError('secret read detail'); });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('secret write detail'); });
    document.body.append(/** @type {HTMLElement} */ (renderExtensionUpdateControl()));
    await settle();
    const select = /** @type {HTMLSelectElement} */ (document.body.querySelector('select'));
    select.value = 'prerelease';
    select.dispatchEvent(new Event('change', { bubbles: true }));
    await settle();
    const events = ownCalls(output).map(([, payload]) => payload).filter((payload) => payload.event.startsWith('channel-'));
    expect(events).toEqual([
      { event: 'channel-read-failed', errorName: 'TypeError' },
      { event: 'channel-persist-failed', channel: 'prerelease', errorName: 'Error' }
    ]);
    expect(JSON.stringify(ownCalls(output))).not.toContain('secret');
    vi.restoreAllMocks();
  });

  it('stays silent about channel storage failures by default', async () => {
    const { renderExtensionUpdateControl, output } = await loadWithDebug('');
    stubFetch(() => jsonResponse(200, available));
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('blocked'); });
    document.body.append(/** @type {HTMLElement} */ (renderExtensionUpdateControl()));
    await settle();
    expect(output.debug).not.toHaveBeenCalled();
    vi.restoreAllMocks();
  });

  it('can be filtered away from other categories', async () => {
    const { renderExtensionUpdateControl, output } = await loadWithDebug('?debug=*,-extension-update');
    stubFetch(() => jsonResponse(200, available));
    document.body.append(/** @type {HTMLElement} */ (renderExtensionUpdateControl()));
    await settle();
    expect(ownCalls(output)).toEqual([]);
  });
});
