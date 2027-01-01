import { spawn } from 'node:child_process';
import { access, mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { chromium } from '@playwright/test';
import {
  dashboardPageIds,
  missingViewIds,
  runsPerformanceJourney,
  lighthouseArguments,
  profiles,
  routeUrl
} from './pages-health-config.js';
import { pageCapabilityAvailable, viewBackendHidden } from '../../src/view-availability.js';
import { fetchResolvedDashboard } from '../resolved-dashboard.js';

const siteRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)));
const lighthouseCli = join(siteRoot, 'node_modules', 'lighthouse', 'cli', 'index.js');
const defaultSiteUrl = 'https://githubnext.github.io/gh-cao/cao/';
const defaultOutputRoot = resolve(siteRoot, 'test-results', 'pages-health');

function run(command, args, options = {}) {
  return new Promise((resolvePromise, reject) => {
    const child = spawn(command, args, { stdio: 'inherit', ...options });
    child.once('error', reject);
    child.once('exit', (code, signal) => {
      if (code === 0) {
        resolvePromise();
        return;
      }
      reject(new Error(`${command} exited with ${signal ? `signal ${signal}` : `code ${code}`}`));
    });
  });
}

function errorText(error) {
  return error instanceof Error ? error.message : String(error);
}

async function configureProfile(context, page, profile) {
  if (!profile.network && !profile.cpuSlowdownMultiplier) return;
  const session = await context.newCDPSession(page);
  if (profile.network) {
    await session.send('Network.enable');
    await session.send('Network.emulateNetworkConditions', {
      offline: false,
      ...profile.network,
      connectionType: 'cellular3g'
    });
  }
  if (profile.cpuSlowdownMultiplier) {
    await session.send('Emulation.setCPUThrottlingRate', {
      rate: profile.cpuSlowdownMultiplier
    });
  }
}

async function waitForPageReady(page, pageId) {
  const activePage = page.locator(`[data-page-id="${pageId}"]`);
  await activePage.waitFor({ state: 'visible', timeout: 30_000 });
  await page.waitForFunction((expectedPageId) => {
    const active = document.querySelector(`[data-page-id="${expectedPageId}"]`);
    return active instanceof HTMLElement
      && !active.hidden
      && active.getAttribute('aria-busy') !== 'true'
      && !active.querySelector('[aria-busy="true"]');
  }, pageId, { timeout: 30_000 });
}

async function swapPage(page, fromPageId, pageId) {
  const startedAt = performance.now();
  await page.locator(`[data-nav-page-id="${pageId}"]`).evaluate((link) => {
    if (!(link instanceof HTMLAnchorElement)) throw new Error('Dashboard navigation target is not a link');
    link.click();
  });
  // Other pages can stay busy until all data has loaded; only the return to Runs is measured.
  if (pageId === runsPerformanceJourney.pageId) await waitForPageReady(page, pageId);
  else await page.locator(`[data-page-id="${pageId}"]`).waitFor({ state: 'visible', timeout: 30_000 });
  return {
    from: fromPageId,
    to: pageId,
    durationMs: Math.round(performance.now() - startedAt)
  };
}

async function visitPage(browser, siteUrl, pageId, expectedViews, profile) {
  const context = await browser.newContext({
    viewport: profile.viewport,
    deviceScaleFactor: profile.deviceScaleFactor
  });
  const page = await context.newPage();
  const errors = [];
  const visitedViews = [];
  const pageSwaps = [];
  let slowRunsReturns = [];

  page.on('console', (message) => {
    if (message.type() === 'error') errors.push({ type: 'console', message: message.text() });
  });
  page.on('pageerror', (error) => errors.push({ type: 'page', message: error.message }));
  page.on('requestfailed', (request) => {
    errors.push({
      type: 'request',
      message: `${request.method()} ${request.url()}: ${request.failure()?.errorText || 'failed'}`
    });
  });
  page.on('response', (response) => {
    if (response.status() >= 400) {
      errors.push({ type: 'response', message: `${response.status()} ${response.url()}` });
    }
  });

  try {
    await configureProfile(context, page, profile);
    const url = routeUrl(siteUrl, pageId);
    await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 60_000 });
    const activePage = page.locator(`[data-page-id="${pageId}"]`);
    await activePage.waitFor({ state: 'visible', timeout: 30_000 });
    // Loading data replaces view elements, so look each one up again right before scrolling to it.
    visitedViews.push(...await page.evaluate(async (activePageId) => {
      const visited = new Set();
      for (;;) {
        const view = [...document.querySelectorAll(`[data-page-id="${activePageId}"] [data-view-id]`)]
          .find((element) => !visited.has(element.getAttribute('data-view-id')));
        if (!view) return [...visited];
        const disclosure = view.closest('details.view-disclosure');
        if (disclosure) disclosure.open = true;
        view.scrollIntoView();
        visited.add(view.getAttribute('data-view-id'));
        await new Promise((resolvePromise) => setTimeout(resolvePromise, 50));
      }
    }, pageId));
    const missingViews = missingViewIds(expectedViews, visitedViews);
    if (missingViews.length > 0) {
      throw new Error(`did not render declared views: ${missingViews.join(', ')}`);
    }
    await page.evaluate(async () => {
      const root = document.scrollingElement;
      if (!root) return;
      const step = Math.max(window.innerHeight, 1);
      for (let top = 0; top < root.scrollHeight; top += step) {
        window.scrollTo(0, top);
        await new Promise((resolvePromise) => requestAnimationFrame(resolvePromise));
      }
      window.scrollTo(0, root.scrollHeight);
    });
    if (pageId === runsPerformanceJourney.pageId) {
      let currentPageId = pageId;
      for (const nextPageId of runsPerformanceJourney.routes) {
        const swap = await swapPage(page, currentPageId, nextPageId);
        pageSwaps.push(swap);
        currentPageId = nextPageId;
      }
      slowRunsReturns = pageSwaps.filter(({ to, durationMs }) => (
        to === runsPerformanceJourney.pageId
        && durationMs > runsPerformanceJourney.maxRunsReturnMs
      ));
    }
    return { pageId, url, visitedViews, pageSwaps, slowRunsReturns, errors, status: 'complete' };
  } catch (error) {
    return {
      pageId,
      url: routeUrl(siteUrl, pageId),
      visitedViews,
      pageSwaps,
      errors,
      status: 'incomplete',
      blocker: errorText(error)
    };
  } finally {
    await context.close();
  }
}

function auditMetric(lhr, id) {
  const value = lhr.audits?.[id]?.numericValue;
  return typeof value === 'number' ? value : null;
}

async function auditPage(siteUrl, pageId, profile, directory, chromePath) {
  const outputPath = join(directory, 'lighthouse.report.json');
  const url = routeUrl(siteUrl, pageId);
  try {
    await run(process.execPath, lighthouseArguments(lighthouseCli, url, outputPath, profile), {
      env: { ...process.env, CHROME_PATH: chromePath }
    });
    const lhr = JSON.parse(await readFile(outputPath, 'utf8'));
    return {
      pageId,
      url,
      status: 'complete',
      score: lhr.categories?.performance?.score ?? null,
      metrics: {
        firstContentfulPaint: auditMetric(lhr, 'first-contentful-paint'),
        largestContentfulPaint: auditMetric(lhr, 'largest-contentful-paint'),
        cumulativeLayoutShift: auditMetric(lhr, 'cumulative-layout-shift'),
        speedIndex: auditMetric(lhr, 'speed-index'),
        totalBlockingTime: auditMetric(lhr, 'total-blocking-time')
      }
    };
  } catch (error) {
    return { pageId, url, status: 'incomplete', blocker: errorText(error) };
  }
}

async function loadDashboard(siteUrl) {
  return fetchResolvedDashboard(siteUrl);
}

async function main() {
  const siteUrl = new URL(process.env.PAGES_HEALTH_URL || defaultSiteUrl).href;
  const outputRoot = resolve(process.env.PAGES_HEALTH_OUTPUT_DIR || defaultOutputRoot);
  await access(lighthouseCli);
  await rm(outputRoot, { force: true, recursive: true });
  await mkdir(outputRoot, { recursive: true });

  const dashboard = await loadDashboard(siteUrl);
  // The static demo never shows pages or views that need a live service.
  const unavailablePages = dashboard.dashboard.pages.filter((page) => !pageCapabilityAvailable(page)).map((page) => page.id);
  const pageIds = dashboardPageIds(dashboard).filter((pageId) => !unavailablePages.includes(pageId));
  const declaredViews = Object.fromEntries(dashboard.dashboard.pages.filter((page) => pageIds.includes(page.id)).map((page) => [
    page.id,
    Array.isArray(page.views)
      ? page.views.flatMap((view, index) => viewBackendHidden(view, 'static') ? [] : [view?.id || `view-${index + 1}`])
      : []
  ]));
  const chromePath = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH || chromium.executablePath();
  await access(chromePath);
  const browser = await chromium.launch({
    executablePath: chromePath,
    headless: true,
    args: ['--no-sandbox', '--disable-dev-shm-usage']
  });
  const results = [];

  try {
    for (const profile of profiles) {
      const profileResult = { id: profile.id, pages: [] };
      for (const pageId of pageIds) {
        const directory = join(outputRoot, profile.id, pageId);
        await mkdir(directory, { recursive: true });
        const navigation = await visitPage(
          browser,
          siteUrl,
          pageId,
          declaredViews[pageId],
          profile
        );
        const lighthouse = await auditPage(siteUrl, pageId, profile, directory, chromePath);
        profileResult.pages.push({ pageId, navigation, lighthouse });
      }
      results.push(profileResult);
    }
  } finally {
    await browser.close();
  }

  const summary = {
    generatedAt: new Date().toISOString(),
    siteUrl,
    declaredPages: pageIds,
    unavailablePages,
    declaredViews,
    methodology: 'Every declared page and rendered view scrolled with Playwright; cold Lighthouse performance audit per page and profile',
    runsPerformanceJourney,
    profiles: results
  };
  await writeFile(join(outputRoot, 'summary.json'), `${JSON.stringify(summary, null, 2)}\n`);
  console.log(`Pages health evidence: ${outputRoot}`);
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((error) => {
    console.error(error instanceof Error ? error.stack : error);
    process.exitCode = 1;
  });
}
