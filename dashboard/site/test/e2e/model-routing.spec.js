import { selectViewMode } from './helpers/smoke-fixtures.js';
import { test, expect } from '@playwright/test';
import { cp, mkdtemp, rm } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { join, relative, sep } from 'node:path';
import { parseUnifiedSessionDocument } from '../../src/data/adapters/unified-session.js';
import { normalizedActivityShards } from './normalized-shard.js';
import { originalSessions, replay, runCacheLine } from '../model-resolution-fixture.js';
import { writeServerArtifact } from './server-fixture.js';
import routingContract from '../fixtures/model-routing-contract.json' with { type: 'json' };

/**
 * Serves a copy of the site with the supplied normalized activity shards.
 * @param {{ runs: string, records: string }} shards @param {string} timestamp
 * @param {string} [repository]
 */
async function startRoutingServer(shards, timestamp, repository = 'octo/api') {
  const [organization, name] = repository.split('/');
  const { startDashboardServer } = await import(new URL('../../../../tests/helpers/dashboard-server.mjs', import.meta.url).href);
  const workspace = await mkdtemp(fileURLToPath(new URL('../../../../.cao-routing-e2e-', import.meta.url)));
  const siteRoot = fileURLToPath(new URL('../../', import.meta.url));
  await cp(siteRoot, join(workspace, 'site'), {
    recursive: true,
    filter: (path) => !['node_modules', 'dist', '.tmp', 'test', 'test-results', 'scripts'].includes(relative(siteRoot, path).split(sep)[0])
  });
  /** @type {{ url: string, headers: Record<string, string>, close: () => Promise<void> }} */
  let server;
  try {
    server = await startDashboardServer({
      workingDirectory: workspace, siteRoot: join(workspace, 'site'),
      prepareSnapshot: async (/** @type {string} */ destination) => {
        await writeServerArtifact(destination, { sources: {
          repositories: { rows: [{ organization, repository: name, 'observed-at': timestamp }],
            metadata: { 'as-of': timestamp, 'artifact-generation': 'routing-e2e' } }
        }, shards: [shards.runs, shards.records] });
      }
    });
  } catch (error) {
    await rm(workspace, { recursive: true, force: true });
    throw error;
  }
  return { server, workspace };
}

const ROUTING_TITLES = ['Value and spend by routing level', 'Weekly cost and cumulative estimated savings',
  'Workflows by impact', 'How models were chosen', 'Problems'];

/** @param {import('@playwright/test').Page} page */
async function expectFiveViews(page) {
  const views = page.locator('.dashboard-page:not([hidden]) [data-view-id^="routing-"]');
  await expect.poll(() => views.evaluateAll((elements) => elements.map((element) => element.getAttribute('data-view-id')))).toEqual(routingContract.views);
  for (const [index, title] of ROUTING_TITLES.entries()) {
    await expect(views.nth(index)).toContainText(title);
  }
  await expect(page.locator('.dashboard-page:not([hidden]) [data-disclosure="supplemental"]')).toHaveCount(0);
}

/** @param {import('@playwright/test').Page} page @param {number} width */
async function showTables(page, width) {
  const activePage = page.locator('.dashboard-page:not([hidden])');
  await expect(async () => {
    if (width < 768) {
      for (let step = 0; step < 2; step += 1) {
        if (await activePage.getAttribute('data-view-mode') === 'table') break;
        await page.locator('.mobile-view-mode-toggle').click();
      }
    } else await selectViewMode(page, 'table');
    await expect(activePage).toHaveAttribute('data-view-mode', 'table', { timeout: 1000 });
  }).toPass();
}

/**
 * Runs table-mode assertions, reselecting table mode if a data publication re-renders the page.
 * @param {import('@playwright/test').Page} page @param {number} width @param {() => Promise<void>} check
 */
async function inTables(page, width, check) {
  await expect(async () => {
    await showTables(page, width);
    await check();
  }).toPass({ timeout: 20000 });
}

  test.describe('Go PostgreSQL model routing', () => {
    /** @type {{ url: string, headers: Record<string, string>, close: () => Promise<void> }} */
    let server;
    let workspace = '';

    test.beforeAll(async () => {
      const now = Date.now();
      const timestamp = new Date(now).toISOString();
      const lines = Array.from({ length: 10 }, (_, index) => {
        const runId = 101 - index;
        /** @param {string} type @param {Record<string, unknown>} data @param {string} [phase] */
        const event = (type, data, phase = 'agent') => ({ type, data, provenance: { phase, timestampMs: now - index, component: 'awf' } });
        const document = parseUnifiedSessionDocument([
          { type: 'session.format', data: { version: 1 } },
          event('workflow.info', { repository: 'octo/api', runId, engineId: 'copilot' }),
          event('model.config', { routing: { enabled: true } }),
          event('firewall.model_routing', { stage: 'selection', selectedModel: 'gpt-5', selectedEffort: 'high',
            objective: { goal: 'cost', mode: 'auto' }, mode: 'balanced',
            labels: { task_type: 'coding', scope: 'repository', task_complexity: 'high' } }),
          event('firewall.model_routing', { stage: 'request', requestId: 'request-1', requestedModel: 'gpt-5',
            selectedModel: 'gpt-5', routed: 'as_selected', outcome: 'success' }),
          event('firewall.token_usage', { requestId: 'request-1', model: 'gpt-5', aic: 4 }),
          event('model.baseline_estimate', { baselineModel: 'gpt-6', complete: true, aic: 6, mainRequests: 1 }, 'conclusion'),
          { type: 'firewall.adaptive_routing', data: { mode: 'live', role: 'serve', scope: 'copilot/cost/shared',
            generation: 'v1', selected: 'p/gpt-5@high', ordinary: 'p/gpt-6@high', incumbent: { after: 'p/gpt-5@high' },
            reason: 'incumbent' }, provenance: { component: 'firewall', phase: 'agent', timestampMs: now - index,
            path: 'sandbox/firewall/logs/api-proxy-logs/adaptive-selection.jsonl' } },
          event('workflow.job_result', { jobId: 'agent', result: 'success' }),
          event('session.collection', { sources: [{ path: 'firewall/agent/token-usage.jsonl', phase: 'agent', component: 'firewall', events: 1 }] }, 'conclusion')
        ].map((row) => JSON.stringify(row)).join('\n'), 'usage/aw_session.jsonl', { runId: String(runId), attempt: 1 });
        return JSON.stringify({
          schema_version: 5, kind: 'run',
          run: { run_id: runId, run_attempt: 1, organization: 'octo', repository: 'octo/api',
            workflow_name: 'Routing worker', workflow_path: '.github/workflows/worker.lock.yml',
            url: `https://github.com/octo/api/actions/runs/${runId}`,
            created_at: timestamp, updated_at: timestamp, status: 'completed', conclusion: 'success',
            cao_unified_session: { version: 1, path: 'usage/aw_session.jsonl', ...document } }
        });
      });
      const shards = normalizedActivityShards(lines.join('\n'));
      ({ server, workspace } = await startRoutingServer(shards, timestamp));
    });
    test.afterAll(async () => {
      await server?.close();
      if (workspace) await rm(workspace, { recursive: true, force: true });
    });

    for (const width of [1280, 390]) {
      test(`renders the real paired SDK baseline at ${width}px`, async ({ page }, testInfo) => {
        const fixture = routingContract['observed-sessions'][0];
        const timestamp = new Date().toISOString();
        // Replay the historical session inside the active horizon without altering its accounting.
        const sessionDocument = parseUnifiedSessionDocument(fixture.records.map(record => JSON.stringify({
          ...record, timestamp, provenance: { ...record.provenance, timestampMs: Date.parse(timestamp) }
        })).join('\n'), 'usage/aw_session.jsonl', { runId: fixture.run, attempt: 1 });
        const shards = normalizedActivityShards(JSON.stringify({
          schema_version: 5, kind: 'run', run: {
            run_id: Number(fixture.run), run_attempt: 1, organization: 'github', repository: 'github/gh-aw',
            workflow_name: 'Smoke Copilot SDK Routed', workflow_path: '.github/workflows/smoke-copilot-sdk-routed.lock.yml',
            created_at: timestamp, updated_at: timestamp, status: 'completed', conclusion: 'success',
            cao_unified_session: { version: 1, path: 'usage/aw_session.jsonl', ...sessionDocument }
          }
        }));
        const real = await startRoutingServer(shards, timestamp, 'github/gh-aw');
        try {
          await page.setViewportSize({ width, height: 900 });
          await page.setExtraHTTPHeaders(real.server.headers);
          await page.goto(`${real.server.url}/#page-model-routing`);
          await expect(page.getByRole('dialog', { name: 'Preparing your dashboard' })).toBeHidden();
          await expectFiveViews(page);
          const health = page.locator('[data-view-id="routing-health"]');
          await inTables(page, width, async () => {
            await expect(health).toContainText('Not enough data (1/1 baselined)');
            await expect(page.locator('[data-view-id="routing-value"]')).toContainText('covers 1 of 1 routed runs (not enough data)');
            await expect(health).not.toContainText('11.2%');
          });
          const screenshot = testInfo.outputPath(`routing-baseline-go-${width}.png`);
          await page.screenshot({ path: screenshot, fullPage: true });
          await testInfo.attach(`routing-baseline-go-${width}`, { path: screenshot, contentType: 'image/png' });
          await inTables(page, width, () => health.locator('a[href*="routing-run="]:visible').first().click());
          await expect(page.locator('[data-view-id="routing-run-cost"]')).toContainText('claude-sonnet-5.5');
          await expect(page.locator('[data-view-id="routing-run-cost"]')).toContainText('Estimated baseline ($)');
          expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
          const detailScreenshot = testInfo.outputPath(`routing-baseline-detail-go-${width}.png`);
          await page.screenshot({ path: detailScreenshot, fullPage: true });
          await testInfo.attach(`routing-baseline-detail-go-${width}`, { path: detailScreenshot, contentType: 'image/png' });
        } finally {
          await real.server.close();
          await rm(real.workspace, { recursive: true, force: true });
        }
      });

      test(`renders populated routing and drill-down at ${width}px`, async ({ page }, testInfo) => {
        await page.setViewportSize({ width, height: 900 });
        await page.setExtraHTTPHeaders(server.headers);
        await page.goto(`${server.url}/#page-overview`);
        await expect(page.getByRole('dialog', { name: 'Preparing your dashboard' })).toBeHidden();
        const menu = page.locator(width < 768 ? '.mobile-nav-menu' : '.primary-nav [data-nav-section="Data"]');
        await menu.locator(':scope > summary').click();
        const routing = menu.getByRole('link', { name: 'Model routing', exact: true });
        await routing.scrollIntoViewIfNeeded();
        await expect(routing.locator('.experimental-page-label')).toHaveCount(0);
        const navigationScreenshot = testInfo.outputPath(`model-routing-nav-${width}.png`);
        await page.screenshot({ path: navigationScreenshot });
        await testInfo.attach(`model-routing-nav-${width}`, { path: navigationScreenshot, contentType: 'image/png' });
        await routing.click();
        await expect(page).toHaveURL(/#page-model-routing$/);
        await expectFiveViews(page);
        await expect(page.locator('.title-area [data-page-experimental]')).toBeHidden();
        await expect(page.getByRole('slider', { name: 'Minimum complete runs per group' })).toHaveCount(0);
        const health = page.locator('[data-view-id="routing-health"]');
        const value = page.locator('[data-view-id="routing-value"]');
        await expect(value).toContainText('covers 10 of 10 routed runs');
        await expect(value).toContainText('$0.40');
        await expect(value).toContainText('$0.20');
        await expect(page.locator('[data-view-id="routing-cost-trend"]')).toContainText('Cumulative estimated savings ($)');
        await expect(page.locator('[data-view-id="routing-paths"]')).toContainText('Adaptive incumbent');
        const screenshot = testInfo.outputPath(`model-routing-go-${width}.png`);
        await page.screenshot({ path: screenshot, fullPage: true });
        await testInfo.attach(`model-routing-go-${width}`, { path: screenshot, contentType: 'image/png' });
        const repository = page.getByRole('textbox', { name: 'Repository (OWNER/NAME)', exact: true });
        await repository.fill('octo/other');
        await expect(value).toContainText('No routed runs in the selected horizon');
        await repository.fill('octo/api');
        await expect(value).toContainText('covers 10 of 10 routed runs');
        await inTables(page, width, async () => {
          await expect(health).toBeVisible({ timeout: 1000 });
          await expect(health).toContainText('octo/api', { timeout: 1000 });
          await expect(health).toContainText('.github/workflows/worker.md', { timeout: 1000 });
          await expect(health).toContainText('100%', { timeout: 1000 });
          await expect(health).toContainText('66.7% of gpt-6', { timeout: 1000 });
          await expect(health).toContainText('Cost OK (trend unassessed)', { timeout: 1000 });
          await expect(health.locator('a[href*="router-rollout"]:visible').first()).toHaveText('Settled on gpt-5@high');
          await expect(page.locator('[data-view-id="routing-problems"]'))
            .toContainText('No routing problems were recorded', { timeout: 1000 });
        });
        const tableScreenshot = testInfo.outputPath(`model-routing-go-${width}-table.png`);
        await page.screenshot({ path: tableScreenshot, fullPage: true });
        await testInfo.attach(`model-routing-go-${width}-table`, { path: tableScreenshot, contentType: 'image/png' });
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
        await inTables(page, width, () => health.locator('a[href*="routing-run="]:visible').first().click({ timeout: 1000 }));
        await expect(page).toHaveURL(/routing-run=octo%2Fapi%3A101$/);
        await expect(page.getByRole('region', { name: 'Agent-phase accounting coverage', exact: true })).toBeVisible();
        await expect(page.locator('[data-view-id="routing-run-cost"]')).toContainText('gpt-6@high');
        await expect(page.locator('[data-view-id="routing-run-cost"]')).toContainText('$0.02');
        await expect(page.locator('[data-view-id="routing-run-cost"] a[href="https://github.com/octo/api/actions/runs/101"]').first()).toBeVisible();
        await expect(page.locator('[data-view-id="routing-run-attribution"]')).toContainText('main_agent');
        await expect(page.locator('[data-view-id="routing-run-requests"]')).toContainText('as_selected');
        await expect(page.locator('[data-view-id="routing-run-timeline"]')).toContainText('firewall.model_routing');
        await expect(page.locator('[data-view-id="routing-run-timeline"]')).toContainText('firewall.adaptive_routing');
        await expect(repository).toHaveCount(0);
        await page.evaluate(() => { location.hash = '#page-routing-run?routing-run=octo%2Fapi%3A999'; });
        await expect(page.locator('[data-view-id="routing-run-cost"]')).toContainText('no retained verified workflow identity');
        await expect(page.locator('[data-view-id="routing-run-attribution"]')).toContainText('No per-response accounting evidence');
        await page.evaluate(() => { location.hash = '#page-routing-run?routing-run=octo%2Fapi%3A101'; });
        await expect(page.locator('[data-view-id="routing-run-attribution"]')).toContainText('main_agent');
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
      });
    }
  });

  test.describe('Go PostgreSQL model resolution', () => {
    /** @type {{ url: string, headers: Record<string, string>, close: () => Promise<void> }} */
    let server;
    let workspace = '';

    test.beforeAll(async () => {
      const now = Date.now();
      // Minimized real smoke sessions plus documented controlled replays (alias move and failures).
      const sessions = [...originalSessions, replay('opus-before'), replay('opus-after'),
        replay('pi-main-model-unavailable'), replay('pi-main-catalog-unavailable')];
      const shards = normalizedActivityShards(sessions.map((source) => runCacheLine({
        ...source, records: source.records.map(record => ({ ...record, envelope: {
          ...record.envelope, provenance: { ...record.envelope.provenance, timestampMs: now }
        } }))
      }, now)).join('\n'));
      ({ server, workspace } = await startRoutingServer(shards, new Date(now).toISOString(), 'github/gh-aw'));
    });
    test.afterAll(async () => {
      await server?.close();
      if (workspace) await rm(workspace, { recursive: true, force: true });
    });

    for (const width of [1280, 390]) {
      test(`renders resolution Problems and run resolution drill-down at ${width}px`, async ({ page }, testInfo) => {
        await page.setViewportSize({ width, height: 900 });
        await page.setExtraHTTPHeaders(server.headers);
        await page.goto(`${server.url}/#page-model-routing`);
        await expect(page.getByRole('dialog', { name: 'Preparing your dashboard' })).toBeHidden();
        await expectFiveViews(page);
        const problems = page.locator('[data-view-id="routing-problems"]');
        await inTables(page, width, async () => {
          for (const [run, cause] of [['990000003', 'model_unavailable'], ['990000004', 'catalog_unavailable']]) {
            await expect(problems.locator(`a[href*="routing-run=github%2Fgh-aw%3A${run}"]:visible`).first()).toBeVisible({ timeout: 1000 });
            await expect(problems).toContainText(run, { timeout: 1000 });
            await expect(problems).toContainText(cause, { timeout: 1000 });
          }
          await expect(problems).toContainText('resolution failure', { timeout: 1000 });
          await expect(problems).toContainText('.github/workflows/smoke-pi-sub-agents.md', { timeout: 1000 });
        });
        const screenshot = testInfo.outputPath(`model-resolution-go-${width}.png`);
        await page.screenshot({ path: screenshot, fullPage: true });
        await testInfo.attach(`model-resolution-go-${width}`, { path: screenshot, contentType: 'image/png' });
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);

        const workflow = page.getByRole('textbox', { name: 'Workflow', exact: true });
        await workflow.fill('other.md');
        await expect(problems).toContainText('No routing problems were recorded');
        await workflow.fill('');
        await expect(problems).toContainText('model_unavailable');

        await inTables(page, width, () => problems.locator('a[href*="routing-run=github%2Fgh-aw%3A990000003"]:visible').first().click({ timeout: 1000 }));
        await expect(page).toHaveURL(/#page-routing-run\?routing-run=github%2Fgh-aw%3A990000003$/);
        const disclosure = page.locator('details', { has: page.locator('[data-view-id="routing-run-resolutions"]') });
        if (await disclosure.getAttribute('open') === null) await disclosure.locator('summary').first().press('Enter');
        const drill = page.locator('[data-view-id="routing-run-resolutions"]');
        await expect(drill).toContainText('copilot/gpt-5.3 → unknown');
        await expect(drill).toContainText('model_unavailable');
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
      });
    }
  });
