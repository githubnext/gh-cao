import { expect, test } from "@playwright/test";

const viewports = [
  [320, 844], [360, 800], [390, 844], [393, 851], [428, 926],
  [768, 1024], [800, 900], [834, 1194], [1024, 1366], [1152, 900],
  [1366, 768], [1440, 900], [1920, 1080], [2560, 1440],
];

async function dismissPopups(page) {
  const popups = page.locator('dialog[open]:visible, [role="dialog"]:visible, :popover-open, [role="menu"]:visible');
  // Retry the whole dismissal: a popup may open while an earlier one closes.
  await expect(async () => {
    if (await popups.count()) await page.keyboard.press("Escape");
    for (const summary of await page.locator("header details[open] > summary").all()) {
      await summary.click();
    }
    await expect(popups).toHaveCount(0, { timeout: 250 });
    await expect(page.locator("header details[open]")).toHaveCount(0, { timeout: 250 });
  }).toPass({ timeout: 5_000 });
}

async function prepareScreenshot(page) {
  await dismissPopups(page);
  for (const image of await page.locator("main img").all()) {
    // A pending image without intrinsic dimensions has an empty box, so a
    // box-based visibility check would skip it and let it load mid-screenshot.
    await image.evaluate(async image => {
      if (!image.checkVisibility()) return;
      image.scrollIntoView({ block: "center", behavior: "instant" });
      if (!image.complete) {
        await new Promise(resolve => {
          image.addEventListener("load", resolve, { once: true });
          image.addEventListener("error", resolve, { once: true });
        });
      }
      await image.decode();
    });
  }
  await page.evaluate(() => document.fonts.ready);
  await page.evaluate(async () => {
    window.scrollTo({ top: 0, behavior: "instant" });
    await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  });
  await dismissPopups(page);
}

function mediaViolations() {
  const violations = [];
  for (const image of document.querySelectorAll("main img")) {
    if (!image.checkVisibility()) continue;
    const box = image.getBoundingClientRect();
    const label = image.alt || image.currentSrc;
    if (!image.complete || !image.naturalWidth) {
      violations.push(`${label}: image is not loaded`);
      continue;
    }
    const ratio = image.naturalWidth / image.naturalHeight;
    const fit = getComputedStyle(image).objectFit;
    if (["fill", "cover"].includes(fit) && Math.abs(box.width - box.height * ratio) > 1) {
      violations.push(`${label}: image is distorted or cropped by object-fit`);
    }
    for (let ancestor = image.parentElement; ancestor; ancestor = ancestor.parentElement) {
      const style = getComputedStyle(ancestor);
      const bounds = ancestor.getBoundingClientRect();
      const left = bounds.left + ancestor.clientLeft;
      const top = bounds.top + ancestor.clientTop;
      const clipsX = style.overflowX !== "visible";
      const clipsY = style.overflowY !== "visible";
      if ((clipsX && (box.left < left - 1 || box.right > left + ancestor.clientWidth + 1))
        || (clipsY && (box.top < top - 1 || box.bottom > top + ancestor.clientHeight + 1))) {
        violations.push(`${label}: clipped by ${ancestor.tagName.toLowerCase()}.${ancestor.className}`);
      }
    }
  }
  return violations;
}

for (const colorScheme of ["light", "dark"]) {
  for (const [width, height] of viewports) {
    test(`documentation media fits at ${width}x${height} in ${colorScheme}`, async ({ page }, testInfo) => {
      await page.setViewportSize({ width, height });
      await page.emulateMedia({ colorScheme, reducedMotion: "reduce" });
      await page.goto("./");
      await expect(page.locator(".phone-preview")).toHaveCount(2);
      await prepareScreenshot(page);
      // Capture evidence even when a containment assertion subsequently fails.
      const path = testInfo.outputPath(`landing-${width}-${colorScheme}.png`);
      await page.screenshot({ path, fullPage: true, animations: "disabled" });
      await testInfo.attach("Loaded, popup-free landing page", { path, contentType: "image/png" });
      expect(await page.evaluate(mediaViolations)).toEqual([]);
      for (const preview of await page.locator(".phone-preview").all()) {
        expect(await preview.evaluate(preview => {
          const box = preview.getBoundingClientRect();
          const story = preview.closest(".hierarchy-hero, .product-story").getBoundingClientRect();
          return box.left >= story.left - 1 && box.right <= story.right + 1
            && box.top >= story.top - 1 && box.bottom <= story.bottom + 1;
        })).toBe(true);
      }
    });
  }
}

test("media audit detects image clipping without document overflow", async ({ page }) => {
  await page.setContent(`
    <main>
      <div style="width: 100px; height: 100px; overflow: hidden">
        <picture><img alt="Clipped screenshot" width="200" height="200"
          src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='200' height='200'/%3E"></picture>
      </div>
    </main>
  `);
  await page.locator("img").evaluate(image => image.decode());
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  expect(await page.evaluate(mediaViolations)).toContain("Clipped screenshot: clipped by div.");
});

test("media audit rejects object-fit cropping but allows contained images", async ({ page }) => {
  await page.setContent(`
    <main>
      <img alt="Cropped screenshot" width="100" height="100" style="object-fit: cover"
        src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='200' height='100'/%3E">
      <img alt="Contained screenshot" width="100" height="100" style="object-fit: contain"
        src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='200' height='100'/%3E">
    </main>
  `);
  for (const image of await page.locator("img").all()) await image.evaluate(image => image.decode());
  expect(await page.evaluate(mediaViolations)).toEqual([
    "Cropped screenshot: image is distorted or cropped by object-fit",
  ]);
});

test("screenshot preparation waits for images and dismisses popups", async ({ page }) => {
  let releaseImage;
  const imageReady = new Promise(resolve => { releaseImage = resolve; });
  await page.route("https://docs.test/delayed.svg", async route => {
    await imageReady;
    await route.fulfill({
      contentType: "image/svg+xml",
      body: '<svg xmlns="http://www.w3.org/2000/svg" width="200" height="200"/>',
    });
  });
  await page.setContent(`
    <main><img alt="Delayed image" src="https://docs.test/delayed.svg"></main>
    <dialog>Popup</dialog>
    <script>
      document.querySelector("dialog").showModal();
      document.querySelector("img").addEventListener("load", () => document.querySelector("dialog").showModal());
    </script>
  `, { waitUntil: "domcontentloaded" });
  expect(await page.locator("img").evaluate(image => image.complete)).toBe(false);
  const preparation = prepareScreenshot(page);
  await expect(page.locator("dialog")).not.toBeVisible();
  releaseImage();
  await preparation;
  await expect(page.locator("dialog")).not.toBeVisible();
  expect(await page.locator("img").evaluate(image => image.complete && image.naturalWidth > 0)).toBe(true);
});
