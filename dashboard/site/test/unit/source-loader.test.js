import { describe, expect, it, vi } from 'vitest';
import { loadDashboardSources } from '../../src/source-loader.js';

describe('dashboard source loader', () => {
  it('loads split logical sources sequentially', async () => {
    let active = 0;
    let maximumActive = 0;
    const onShardLoaded = vi.fn();
    const fetchSource = vi.fn(async (input) => {
      const url = String(input);
      const pathname = new URL(url).pathname;
      active += 1;
      maximumActive = Math.max(maximumActive, active);
      await Promise.resolve();
      active -= 1;
      if (pathname.endsWith('/sources/manifest.json')) {
        return new Response(JSON.stringify({ version: 1, sources: ['runs', 'outcomes'] }));
      }
      const name = pathname.endsWith('/runs.json') ? 'runs' : 'outcomes';
      return new Response(JSON.stringify({ source: name, rows: [{ id: name }] }), {
        headers: pathname.endsWith('/runs.json')
          ? { 'content-length': '1024', 'x-cache': 'HIT' }
          : {}
      });
    });

    await expect(loadDashboardSources(fetchSource, 'https://contoso.test/cao/sources.json', {
      onShardLoaded
    })).resolves.toEqual({
      runs: { source: 'runs', rows: [{ id: 'runs' }] },
      outcomes: { source: 'outcomes', rows: [{ id: 'outcomes' }] }
    });
    expect(maximumActive).toBe(1);
    expect(fetchSource.mock.calls).toEqual([
      [new URL('https://contoso.test/cao/sources/manifest.json'), { cache: 'no-store' }],
      [new URL('https://contoso.test/cao/sources/runs.json'), { cache: 'no-store' }],
      [new URL('https://contoso.test/cao/sources/outcomes.json'), { cache: 'no-store' }]
    ]);
    expect(onShardLoaded.mock.calls).toEqual([
      [{ name: 'runs', sizeBytes: 1024, cacheStatus: 'HIT' }],
      [{ name: 'outcomes', sizeBytes: null, cacheStatus: null }]
    ]);
  });

  it('rejects split sources from a different artifact generation', async () => {
    const generation = 'a'.repeat(64);
    const fetchSource = vi.fn(async (input) => new URL(String(input)).pathname.endsWith('/sources/manifest.json')
      ? new Response(JSON.stringify({ version: 1, generation, sources: ['runs'] }))
      : new Response(JSON.stringify({
        source: 'runs',
        rows: [],
        metadata: { 'artifact-generation': 'b'.repeat(64) }
      })));

    await expect(loadDashboardSources(fetchSource, 'https://contoso.test/cao/sources.json')).rejects.toThrow(
      'Dashboard source runs does not match the source manifest generation.'
    );
  });

  it('falls back to the monolith only when no split manifest exists', async () => {
    const fetchSource = vi.fn(async (input) => new URL(String(input)).pathname.endsWith('/sources/manifest.json')
      ? new Response('', { status: 404 })
      : new Response(JSON.stringify({ workflows: { source: 'workflows', rows: [] } })));

    await expect(loadDashboardSources(fetchSource, 'https://contoso.test/cao/sources.json')).resolves.toEqual({
      workflows: { source: 'workflows', rows: [] }
    });
    expect(fetchSource.mock.calls).toEqual([
      [new URL('https://contoso.test/cao/sources/manifest.json'), { cache: 'no-store' }],
      ['https://contoso.test/cao/sources.json', { cache: 'no-store' }]
    ]);
  });

  it('does not mask a non-404 manifest failure by falling back to the monolith', async () => {
    const fetchSource = vi.fn(async (input) => new URL(String(input)).pathname.endsWith('/sources/manifest.json')
      ? new Response('', { status: 503 })
      : new Response(JSON.stringify({ workflows: { source: 'workflows', rows: [] } })));

    await expect(loadDashboardSources(fetchSource, 'https://contoso.test/cao/sources.json')).rejects.toThrow(
      'Unable to load dashboard source manifest: 503'
    );
    expect(fetchSource).toHaveBeenCalledTimes(1);
  });

  it('does not fall back to the monolith when a declared source fails', async () => {
    const fetchSource = vi.fn(async (input) => new URL(String(input)).pathname.endsWith('/sources/manifest.json')
      ? new Response(JSON.stringify({ version: 1, sources: ['runs'] }))
      : new Response('', { status: 503 }));

    await expect(loadDashboardSources(fetchSource, 'https://contoso.test/cao/sources.json')).rejects.toThrow(
      'Unable to load dashboard source runs: 503'
    );
    expect(fetchSource).toHaveBeenCalledTimes(2);
  });

  it('stays silent by default and logs only scalar metadata under its predictable category', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '?debug=source-loader', output })
      };
    });
    vi.resetModules();
    const { loadDashboardSources: loadDashboardSourcesWithDebug } = await import('../../src/source-loader.js');

    const fetchSource = vi.fn(async (input) => new URL(String(input)).pathname.endsWith('/sources/manifest.json')
      ? new Response('', { status: 404 })
      : new Response(JSON.stringify({ workflows: { source: 'workflows', rows: [] } })));

    await loadDashboardSourcesWithDebug(fetchSource, 'https://contoso.test/cao/sources.json');
    expect(output.debug).toHaveBeenCalledWith('[cao:source-loader]', { event: 'monolith-fallback', reason: 'manifest-missing' });

    for (const call of output.debug.mock.calls) {
      const metadata = call[1];
      expect(Object.values(metadata).every((value) => typeof value !== 'object')).toBe(true);
    }

    vi.doUnmock('../../src/debug.js');
    vi.resetModules();
  });

  it('logs split-source counts and generation mismatches under the predictable category', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '?debug=source-loader', output })
      };
    });
    vi.resetModules();
    const { loadDashboardSources: loadDashboardSourcesWithDebug } = await import('../../src/source-loader.js');

    const generation = 'a'.repeat(64);
    const fetchSource = vi.fn(async (input) => new URL(String(input)).pathname.endsWith('/sources/manifest.json')
      ? new Response(JSON.stringify({ version: 1, generation, sources: ['runs'] }))
      : new Response(JSON.stringify({
        source: 'runs',
        rows: [],
        metadata: { 'artifact-generation': 'b'.repeat(64) }
      })));

    await expect(loadDashboardSourcesWithDebug(fetchSource, 'https://contoso.test/cao/sources.json')).rejects.toThrow(
      'Dashboard source runs does not match the source manifest generation.'
    );
    expect(output.debug).toHaveBeenCalledWith('[cao:source-loader]', { event: 'generation-mismatch', name: 'runs' });

    vi.doUnmock('../../src/debug.js');
    vi.resetModules();
  });

  it('is disabled by default (no debug output) when the debug query is absent', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '', output })
      };
    });
    vi.resetModules();
    const { loadDashboardSources: loadDashboardSourcesWithoutDebug } = await import('../../src/source-loader.js');

    const fetchSource = vi.fn(async (input) => new URL(String(input)).pathname.endsWith('/sources/manifest.json')
      ? new Response(JSON.stringify({ version: 1, sources: ['runs'] }))
      : new Response(JSON.stringify({ source: 'runs', rows: [] })));

    await loadDashboardSourcesWithoutDebug(fetchSource, 'https://contoso.test/cao/sources.json');
    expect(output.debug).not.toHaveBeenCalled();

    vi.doUnmock('../../src/debug.js');
    vi.resetModules();
  });
});