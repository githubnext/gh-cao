import { createServer } from 'node:http';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { expect, test } from '@playwright/test';
import { writeServerArtifact } from './server-fixture.js';

const { startDashboardServer } = await import(new URL('../../../../tests/helpers/dashboard-server.mjs', import.meta.url).href);

for (const width of [1440, 390]) {
  test(`Marketplace prepares runtime before separate Add approval at ${width}px`, async ({ page }, testInfo) => {
    test.setTimeout(90_000);
    const directory = await mkdtemp(join(tmpdir(), 'marketplace-runtime-browser-'));
    const prefix = '/' + 'b'.repeat(48);
    const sha = 'a'.repeat(40);
    const coordinate = `octo/catalog/reports@${sha}`;
    /** @type {string[][]} */
    const calls = [];
    let runtimeChecks = 0;
    let ready = false;
    const adapter = createServer(async (request, response) => {
      if (request.url === `${prefix}/marketplace/runtime`) {
        runtimeChecks++;
        response.writeHead(200, { 'Content-Type': 'application/json' })
          .end(JSON.stringify({ repository: 'octo/control', state: ready ? 'ready' : 'missing' }));
        return;
      }
      if (request.url === `${prefix}/marketplace`) {
        response.writeHead(200, { 'Content-Type': 'application/json' }).end(JSON.stringify({
          packages: [{
            id: `test:${coordinate}`, 'registry-id': 'test', 'registry-name': 'Synthetic catalog',
            name: 'Reports', publisher: 'octo', repository: 'octo/catalog', 'resolved-commit': sha,
            source: coordinate, 'add-command': `gh cao add ${coordinate}`
          }],
          diagnostics: [{ 'registry-id': 'test', status: 'available', packages: 1 }]
        }));
        return;
      }
      if (request.url === `${prefix}/execute`) {
        let body = '';
        for await (const chunk of request) body += chunk;
        const args = JSON.parse(body);
        calls.push(args);
        if (args.join(' ') === 'setup runtime') ready = true;
        response.writeHead(200, { 'Content-Type': 'application/x-ndjson' }).end('{"complete":true,"exitCode":0}\n');
        return;
      }
      response.writeHead(404).end();
    });
    await new Promise(resolve => adapter.listen(0, '127.0.0.1', () => resolve(undefined)));
    let preview;
    try {
      const address = adapter.address();
      if (!address || typeof address === 'string') throw new Error('Native adapter did not bind.');
      const operatorConfig = join(directory, 'operator.json');
      await writeFile(operatorConfig, JSON.stringify({
        adapterUrl: `http://127.0.0.1:${address.port}${prefix}`,
        operatorActions: { repositories: ['octo/control'] },
        marketplace: true
      }));
      preview = await startDashboardServer({
        operatorConfig,
        prepareSnapshot: (/** @type {string} */ destination) => writeServerArtifact(destination, { sources: {
          repositories: { metadata: { 'as-of': new Date().toISOString() }, rows: [{ organization: 'octo', repository: 'control' }] }
        } })
      });
      await page.setViewportSize({ width, height: 900 });
      await page.goto(`${preview.url}/?access_token=${preview.headers.Authorization.slice('Bearer '.length)}#page-marketplace`);
      await page.getByRole('link', { name: 'Reports', exact: true }).click();
      const detail = page.locator('[data-page-id="marketplace-package"]');
      const prepare = detail.getByRole('button', { name: 'Prepare CAO runtime', exact: true });
      await expect(detail).toContainText('CAO runtime is missing in octo/control');
      await expect(detail.getByRole('button', { name: 'Add', exact: true })).toHaveCount(0);
      await expect(prepare).toBeVisible();
      const screenshot = testInfo.outputPath('marketplace-runtime.png');
      await page.screenshot({ path: screenshot });
      await testInfo.attach('Marketplace runtime preparation', {
        path: screenshot,
        contentType: 'image/png'
      });
      await prepare.click();
      const prepareDialog = page.getByRole('dialog', { name: 'Approve Prepare CAO runtime', exact: true });
      await expect(prepareDialog.locator('.cli-action-command')).toHaveText('gh cao setup runtime');
      expect(calls).toEqual([]);
      await prepareDialog.getByRole('button', { name: 'Prepare CAO runtime', exact: true }).click();
      await expect(detail).toContainText('CAO runtime ready in octo/control');
      expect(calls).toEqual([['setup', 'runtime']]);
      expect(runtimeChecks).toBeGreaterThanOrEqual(2);
      await detail.getByRole('button', { name: 'Add', exact: true }).click();
      const addDialog = page.getByRole('dialog', { name: 'Approve Add', exact: true });
      await expect(addDialog.locator('.cli-action-command')).toHaveText(`gh cao add ${coordinate}`);
      expect(calls).toHaveLength(1);
      await addDialog.getByRole('button', { name: 'Add', exact: true }).click();
      await expect.poll(() => calls).toEqual([['setup', 'runtime'], ['add', coordinate]]);
    } finally {
      await preview?.close();
      await new Promise(resolve => adapter.close(resolve));
      await rm(directory, { recursive: true, force: true });
    }
  });
}
