import { build } from 'esbuild';
import { describe, expect, it } from 'vitest';

const siteRoot = process.cwd();

/** @returns {Promise<Set<string>>} */
async function staticStartupModules() {
  const result = await build({
    absWorkingDir: siteRoot,
    entryPoints: ['src/dashboard-app.js'],
    bundle: true,
    write: false,
    metafile: true,
    format: 'esm',
    platform: 'browser',
    external: ['node:*'],
    loader: { '.css': 'text' },
    logLevel: 'silent',
  });
  const reached = new Set(['src/dashboard-app.js']);
  const pending = ['src/dashboard-app.js'];
  while (pending.length) {
    const input = result.metafile.inputs[/** @type {string} */ (pending.pop())];
    for (const dependency of input?.imports ?? []) {
      if (dependency.kind !== 'import-statement' || reached.has(dependency.path)) continue;
      reached.add(dependency.path);
      pending.push(dependency.path);
    }
  }
  return reached;
}

describe('dashboard startup module graph', () => {
  it('keeps the validator vocabulary off the statically loaded startup path', async () => {
    const modules = await staticStartupModules();
    expect(modules.has('src/render-specification.js')).toBe(true);
    expect(modules.has('src/specification.js')).toBe(false);
    expect(modules.has('src/validator-common.js')).toBe(false);
  }, 60_000);
});
