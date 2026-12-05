import { defineConfig } from "@playwright/test";
import { fileURLToPath } from "node:url";
import docs from "./docs.config.mjs";

export default defineConfig({
  ...docs,
  testMatch: "**/docs-media.spec.mjs",
  outputDir: "../../../test-results/docs-media",
  forbidOnly: true,
  reporter: [
    ["list"],
    ["json", { outputFile: fileURLToPath(new URL("../../../test-results/docs-media/results.json", import.meta.url)) }],
    [fileURLToPath(new URL("../reporters/docs-media.mjs", import.meta.url))],
  ],
  use: { ...docs.use, launchOptions: {} },
  projects: [
    { name: "chromium", use: { browserName: "chromium" } },
    { name: "webkit", use: { browserName: "webkit" } },
  ],
});
