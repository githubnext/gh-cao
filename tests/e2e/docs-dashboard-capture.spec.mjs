import { expect, test as base } from "@playwright/test";
import { startDashboardPagesPreview, waitForSyntheticPopulation } from "../helpers/dashboard-pages-preview.mjs";
import { deployedStorageContext, scrollRenderedViewsIntoView } from "./dashboard-deployed-refresh-helpers.mjs";

const test = base.extend({ context: deployedStorageContext });
let preview;

test.beforeAll(async () => {
  test.setTimeout(240_000);
  preview = await startDashboardPagesPreview();
});
test.afterAll(async () => { await preview?.close(); });

test("documentation Overview captures use the populated demo without storage popups", async ({ page }, testInfo) => {
  test.setTimeout(600_000);
  await page.addInitScript(() => {
    document.addEventListener("dashboard-data", (event) => {
      if (event.detail?.kind === "refresh") window.__demoRefreshStatus = event.detail.status;
    });
  });
  await page.setViewportSize({ width: 390, height: 844 });
  for (const colorScheme of ["light", "dark"]) {
    await page.emulateMedia({ colorScheme, reducedMotion: "reduce" });
    await page.goto(`${preview.url}/?debug=data&debug-eager-ingest=1#page-overview`, { waitUntil: "domcontentloaded" });
    await waitForSyntheticPopulation(page);
    await page.waitForFunction(() => ["completed", "failed"].includes(window.__demoRefreshStatus), null, { timeout: 480_000 });
    expect(await page.evaluate(() => window.__demoRefreshStatus)).toBe("completed");
    await expect(page.getByRole("progressbar", { name: "Loading dashboard data" })).toHaveCount(0, { timeout: 180_000 });
    const overview = page.locator('[data-page-id="overview"]');
    await expect(overview).toBeVisible();
    await expect(overview).not.toHaveAttribute("data-page-prerequisite-unavailable", "true");
    await scrollRenderedViewsIntoView(overview);
    await expect(overview.locator(".dashboard-view-skeleton:visible, .dashboard-lazy-view-skeleton:visible")).toHaveCount(0);
    await expect(overview.locator(".factory-station-pending")).toHaveCount(0);
    await expect(overview.locator(".factory-rhythm-current:not([hidden]), .factory-rhythm-baseline:not([hidden])").first()).toBeVisible();
    for (const href of ["#page-workflows", "#page-repositories"]) {
      await expect(overview.locator(`.factory-station a[href="${href}"]`)).toHaveText(/^[1-9]\d*(?:\.\d+)?%$/);
    }
    for (const href of ["#page-issues", "#page-graders"]) {
      await expect(overview.locator(`.factory-station a[href="${href}"]`)).toHaveText(/^[1-9][\d,]*(?:\.\d+)?[kmb]?$/i);
    }
    const disclosure = page.getByRole("note", { name: "Synthetic enterprise demo" });
    await expect(disclosure).toBeVisible();
    await expect(page.locator(".dashboard-notification-error")).toHaveCount(0);
    const notifications = page.locator(".dashboard-notification");
    for (let remaining = await notifications.count(); remaining > 0; remaining -= 1) {
      await notifications.first().locator(".dashboard-notification-dismiss").click();
      await expect(notifications).toHaveCount(remaining - 1);
    }
    await expect(notifications).toHaveCount(0);
    await expect(page.getByText(/^Browser storage is temporary or not guaranteed/)).toHaveCount(0);
    await page.keyboard.press("Escape");
    await expect(page.locator('dialog[open]:visible, [role="dialog"]:visible, :popover-open')).toHaveCount(0);
    await expect(disclosure).toBeVisible();
    await page.evaluate(() => document.fonts.ready);
    await page.evaluate(async () => {
      await Promise.all([...document.images].filter(image => image.checkVisibility()).map(image => image.decode()));
      window.scrollTo({ top: 0, behavior: "instant" });
      await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
    });
    const path = testInfo.outputPath(`cao-dashboard-mobile-overview-${colorScheme}.png`);
    await page.screenshot({ path, fullPage: false, animations: "disabled" });
    await testInfo.attach(`Populated demo Overview (${colorScheme})`, { path, contentType: "image/png" });
  }
});
