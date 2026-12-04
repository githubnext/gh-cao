import { defineConfig } from "@playwright/test";
import { fileURLToPath } from "node:url";
import dashboardPages from "./dashboard-pages.config.mjs";

export default defineConfig({
  ...dashboardPages,
  testMatch: "**/docs-dashboard-capture.spec.mjs",
  outputDir: "../../../test-results/docs-media/dashboard-capture",
  forbidOnly: true,
  reporter: [
    ["list"],
    [fileURLToPath(new URL("../reporters/docs-media.mjs", import.meta.url)), { browsers: ["chromium"] }],
  ],
});
