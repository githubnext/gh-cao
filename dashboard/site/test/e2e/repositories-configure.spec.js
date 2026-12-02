import { selectViewMode } from './helpers/smoke-fixtures.js';
import { createServer } from 'node:http';
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { expect, test } from '@playwright/test';
import { writeServerArtifact } from './server-fixture.js';
const { startDashboardServer } = await import(new URL('../../../../tests/helpers/dashboard-server.mjs', import.meta.url).href);

for (const { width, empty = false } of [{ width: 1440 }, { width: 390 }, { width: 1440, empty: true }]) {
  test(`Repositories resolves GitHub suggestions and previews wildcard enrollment at ${width}px${empty ? ' with empty inventory' : ''}`, async ({ page }, testInfo) => {
    test.setTimeout(120_000);
    const temporaryRoot = fileURLToPath(new URL('../../../../.tmp/', import.meta.url));
    await mkdir(temporaryRoot, { recursive: true });
    const directory = await mkdtemp(join(temporaryRoot, 'repository-configure-'));
    let executions = 0;
    /** @type {Array<{ id: string, text: string, limit: number }>} */
    const lookups = [];
    /** @type {string[]} */
    const canceledLookups = [];
    const adapter = createServer(async (request, response) => {
      if (request.url?.endsWith('/repositories/search')) {
        let body = '';
        for await (const chunk of request) body += chunk;
        const input = JSON.parse(body);
        lookups.push(input);
        if (input.text.startsWith('octo/slow-')) {
          response.on('close', () => canceledLookups.push(input.text));
          return;
        }
        response.writeHead(200, { 'Content-Type': 'application/json' }).end(JSON.stringify(
          input.text === ''
            ? [{ fullName: 'Acme/Available', description: 'Repository listed by GitHub' }]
            : input.text === 'octo/e'
            ? [{ fullName: 'Octo/Example', description: 'Repository returned by GitHub' }]
            : input.text === 'octo/service-*'
            ? [{ fullName: 'Octo/Service-API', description: 'Exact wildcard match' }]
            : []));
      } else if (request.url?.endsWith('/execute')) {
        executions += 1;
        response.writeHead(200, { 'Content-Type': 'application/x-ndjson' })
          .end('{"stream":"stderr","data":"Terminal approval declined.\\n"}\n{"complete":true,"exitCode":1}\n');
      } else {
        response.writeHead(404).end();
      }
    });
    await new Promise((resolve) => adapter.listen(0, '127.0.0.1', () => resolve(undefined)));
    const address = adapter.address();
    if (!address || typeof address === 'string') throw new Error('Native adapter did not bind.');
    const operatorConfig = join(directory, 'operator.json');
    await writeFile(operatorConfig, JSON.stringify({
      adapterUrl: `http://127.0.0.1:${address.port}/${'b'.repeat(48)}`,
      operatorActions: { repositories: ['acme/control'] }
    }));
    let preview;
    let snapshotDirectory = '';
    try {
      preview = await startDashboardServer({
        repository: 'acme/control', operatorConfig,
        prepareSnapshot: async (/** @type {string} */ destination) => {
          snapshotDirectory = destination;
          return writeServerArtifact(destination, { sources: {
            repositories: {
              metadata: { 'as-of': new Date().toISOString(), availability: 'available', completeness: 'complete', freshness: 'fresh' },
              rows: empty ? [] : [{ organization: 'acme', repository: 'control' }]
            }
          } });
        }
      });
      await page.setExtraHTTPHeaders(preview.headers);
      await page.setViewportSize({ width, height: 900 });
      await page.goto(`${preview.url}/?access_token=${preview.headers.Authorization.slice('Bearer '.length)}#page-repositories`);
      await page.setExtraHTTPHeaders({});
      await page.context().clearCookies();
      const add = page.getByRole('button', { name: 'Add repositories', exact: true });
      const addMenu = page.locator('.cli-actions-add-menu');
      const addToggle = addMenu.locator('summary');
      await expect(addToggle).toBeVisible({ timeout: 30_000 });
      await expect(page.locator('.custom-view').getByRole('button', { name: 'Add repositories', exact: true })).toHaveCount(0);
      if (width <= 700) await expect(page.locator('.sidebar-header > .cli-actions-add-menu')).toBeVisible();
      else await expect(page.locator('.report-actions > .cli-actions-add-menu')).toBeVisible();
      expect(await addMenu.evaluate((menu) => {
        const status = menu.parentElement?.querySelector('.mobile-ingestion-indicator, .dashboard-current-status');
        return !status || Boolean(menu.compareDocumentPosition(status) & Node.DOCUMENT_POSITION_FOLLOWING);
      })).toBe(true);
      await addToggle.click();
      await expect(add).toBeVisible({ timeout: 30_000 });
      await page.screenshot({ path: testInfo.outputPath(`repositories-${width}.png`), fullPage: true });
      await testInfo.attach(`repositories-${width}`, { path: testInfo.outputPath(`repositories-${width}.png`), contentType: 'image/png' });
      if (empty) {
        await expect(page.locator('[data-page-id="repositories"]')).toHaveAttribute('data-page-prerequisite-unavailable', 'true');
        await addToggle.click();
      } else if (width <= 700) {
        await page.getByRole('button', { name: 'Switch to Cards view', exact: true }).click();
        await page.getByRole('button', { name: 'Switch to Table view', exact: true }).click();
      } else {
        await selectViewMode(page, 'table');
      }
      await expect(addMenu).not.toHaveAttribute('open');
      await addToggle.click();
      await expect(add).toBeVisible({ timeout: 30_000 });
      await add.click();
      const dialog = page.getByRole('dialog', { name: 'Approve Add repositories' });
      const input = dialog.getByRole('combobox', { name: 'Repository', exact: true });
      const confirm = dialog.getByRole('button', { name: 'Add repositories', exact: true });
      await expect(input).toBeFocused();
      await expect(input).toHaveAttribute('spellcheck', 'false');
      await expect(input).toHaveAttribute('autocapitalize', 'none');
      await expect(input).toHaveAttribute('autocorrect', 'off');
      await expect(confirm).toBeDisabled();
      await expect(dialog.getByRole('option', { name: /Acme\/Available Repository listed by GitHub/ })).toBeVisible();
      expect(lookups).toEqual([{ id: 'add-repository', text: '', limit: 20 }]);
      await input.fill('octo');
      await page.waitForTimeout(400);
      expect(lookups).toHaveLength(1);
      await input.fill('octo/');
      await page.waitForTimeout(400);
      expect(lookups).toHaveLength(1);
      await input.pressSequentially('e', { delay: 30 });
      await expect(confirm).toBeDisabled();
      await dialog.getByRole('option', { name: /Octo\/Example Repository returned by GitHub/ }).click();
      expect(lookups).toEqual([
        { id: 'add-repository', text: '', limit: 20 },
        { id: 'add-repository', text: 'octo/e', limit: 20 }
      ]);
      await expect(input).toHaveValue('Octo/Example');
      await expect(dialog.locator('.cli-action-command')).toHaveText('gh cao repos add Octo/Example');
      await expect(confirm).toBeEnabled();
      await input.fill('octo/missing');
      await expect(dialog.locator('.dialog-selector-status')).toHaveText('No repositories found.');
      await expect(dialog.locator('.dialog-selector-option')).toHaveCount(0);
      await expect(confirm).toBeDisabled();
      await input.fill('octo/slow-switch');
      await expect.poll(() => lookups.at(-1)?.text).toBe('octo/slow-switch');
      await input.fill('octo/service-*');
      await expect(confirm).toBeDisabled();
      await expect(dialog.getByRole('option', { name: /Octo\/Service-API Exact wildcard match/ })).toBeVisible();
      await dialog.getByRole('option', { name: /octo\/service-\* Use wildcard/ }).click();
      await expect(input).toHaveValue('octo/service-*');
      await expect(dialog.locator('.cli-action-command')).toHaveText("gh cao repos add 'octo/service-*'");
      expect(executions).toBe(0);
      await expect.poll(() => canceledLookups).toContain('octo/slow-switch');
      expect(lookups).toHaveLength(5);
      await page.screenshot({ path: testInfo.outputPath(`repository-pattern-${width}.png`), fullPage: true });
      await testInfo.attach(`repository-pattern-${width}`, { path: testInfo.outputPath(`repository-pattern-${width}.png`), contentType: 'image/png' });
      await expect(confirm).toBeInViewport();
      await input.fill('octo/slow-close');
      await expect.poll(() => lookups.at(-1)?.text).toBe('octo/slow-close');
      await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
      await expect.poll(() => canceledLookups).toContain('octo/slow-close');
      await expect(addMenu).not.toHaveAttribute('open');
      await expect(addToggle).toBeFocused();
      await addToggle.click();
      await add.click();
      await input.fill('octo/service-*');
      await dialog.getByRole('option', { name: /octo\/service-\* Use wildcard/ }).click();
      const queued = page.waitForResponse((response) =>
        new URL(response.url()).pathname === '/__cli_commands' && response.request().method() === 'POST');
      await confirm.click();
      expect((await queued).status()).toBe(202);
      await expect.poll(() => executions).toBe(1);
      await page.goto(`${preview.url}/#page-maintenance`);
      await expect(addToggle).toBeVisible();
      await addToggle.click();
      await add.click({ trial: true });
      await page.keyboard.press('Escape');
      await page.setViewportSize({ width: width <= 700 ? 1440 : 390, height: 900 });
      await expect(page.locator(width <= 700 ? '.report-actions > .cli-actions-add-menu' : '.sidebar-header > .cli-actions-add-menu')).toBeVisible();
      await page.setViewportSize({ width, height: 900 });
      await expect(addToggle).toBeVisible();
      await expect(addMenu).toHaveCount(1);
      const repositories = page.locator('[data-view-id="maintenance-repositories"]');
      await expect(repositories).not.toContainText('octo/new-configured');
      await writeServerArtifact(snapshotDirectory, { sources: {
        repositories: {
          metadata: { 'as-of': new Date().toISOString(), availability: 'available', completeness: 'complete', freshness: 'fresh' },
          rows: [{ organization: 'acme', repository: 'control' }, { organization: 'octo', repository: 'new-configured' }]
        }
      } });
      await preview.ingestSnapshot();
      await expect(repositories).toContainText('octo/new-configured', { timeout: 20_000 });
      await expect(page).toHaveURL(/#page-maintenance$/);
    } finally {
      await page.goto('about:blank');
      await preview?.close();
      adapter.closeAllConnections();
      await new Promise((resolve) => adapter.close(resolve));
      await rm(directory, { recursive: true, force: true });
    }
  });
}
