// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';

const AVATAR_SECRET = 'https://user:secret-password@avatars.example/u/1?token=secret-token';

/** @param {string} search */
async function loadAccountMenu(search) {
  const output = { debug: vi.fn() };
  vi.doMock('../../src/debug.js', async () => {
    const actual = /** @type {typeof import('../../src/debug.js')} */ (await vi.importActual('../../src/debug.js'));
    return {
      ...actual,
      createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => search, output })
    };
  });
  vi.resetModules();
  const { renderAccountMenu } = await import('../../src/components/account-menu.js');
  return { renderAccountMenu, output };
}

/**
 * @param {typeof import('../../src/components/account-menu.js').renderAccountMenu} renderAccountMenu
 * @param {unknown} avatarUrl
 */
async function mountMenu(renderAccountMenu, avatarUrl) {
  document.head.innerHTML = '<meta name="cao-auth-mode" content="github">';
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(
    new Response(JSON.stringify({ login: 'octocat', avatarUrl }), { status: 200 })
  ));
  const menu = renderAccountMenu({ debug: vi.fn() });
  if (!(menu instanceof HTMLDetailsElement)) throw new Error('account menu was not rendered');
  document.body.append(menu);
  await vi.waitFor(() => expect(menu.hidden).toBe(false));
  return menu;
}

afterEach(() => {
  vi.doUnmock('../../src/debug.js');
  vi.resetModules();
  vi.unstubAllGlobals();
  document.head.innerHTML = '';
  document.body.innerHTML = '';
});

describe('account menu avatar debug logging', () => {
  it('emits nothing when the debug query is absent', async () => {
    const { renderAccountMenu, output } = await loadAccountMenu('');
    const menu = await mountMenu(renderAccountMenu, 'javascript:alert(1)');
    menu.querySelector('.account-menu-avatar-image')?.dispatchEvent(new Event('error'));

    expect(output.debug).not.toHaveBeenCalled();
  });

  it('logs a rejected avatar URL and a failed avatar load under the account-menu category', async () => {
    const { renderAccountMenu, output } = await loadAccountMenu('?debug=account-menu');
    const menu = await mountMenu(renderAccountMenu, 'javascript:alert(1)');
    expect(output.debug).toHaveBeenCalledWith('[cao:account-menu]', { event: 'avatar-rejected', fallback: 'person-icon' });

    output.debug.mockClear();
    menu.querySelector('.account-menu-avatar-image')?.dispatchEvent(new Event('error'));
    expect(output.debug).toHaveBeenCalledWith('[cao:account-menu]', { event: 'avatar-load-failed', fallback: 'person-icon' });
  });

  it('stays silent for a valid avatar URL and does not leak URL parts or the login', async () => {
    const { renderAccountMenu, output } = await loadAccountMenu('?debug=account-menu');
    await mountMenu(renderAccountMenu, 'https://avatars.githubusercontent.com/u/583231?v=4');
    expect(output.debug).not.toHaveBeenCalled();

    output.debug.mockClear();
    await mountMenu(renderAccountMenu, AVATAR_SECRET.replace('https:', 'ftp:'));
    const logged = JSON.stringify(output.debug.mock.calls);
    expect(logged).toContain('avatar-rejected');
    for (const sensitive of ['secret-password', 'secret-token', 'octocat', 'avatars.example']) {
      expect(logged).not.toContain(sensitive);
    }
  });

  it('is not enabled by the unrelated auth category', async () => {
    const { renderAccountMenu, output } = await loadAccountMenu('?debug=auth');
    await mountMenu(renderAccountMenu, 'not a url');

    expect(output.debug).not.toHaveBeenCalledWith('[cao:account-menu]', expect.anything());
  });
});
