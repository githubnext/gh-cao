import { execFile, spawn } from "node:child_process";
import { mkdir, mkdtemp, rm } from "node:fs/promises";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline";
import { promisify } from "node:util";
import { fileURLToPath } from "node:url";
import { expect } from "@playwright/test";
import { prepareDashboardPages } from "../../scripts/simulate-dashboard-pages.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const execute = promisify(execFile);

export async function waitForSyntheticPopulation(page, { timeout = 480_000 } = {}) {
  // Not waitForFunction: it treats an async predicate's promise as truthy and returns at once.
  await expect(async () => expect(await page.evaluate(async () => {
    const descriptor = (await indexedDB.databases()).find(({ name }) => name?.startsWith("gh-aw-cao-dashboard-data:synthetic-demo"));
    if (!descriptor?.name) return false;
    const database = await new Promise((resolve, reject) => {
      const request = indexedDB.open(descriptor.name, descriptor.version);
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => reject(request.error);
    });
    try {
      const receipt = await new Promise((resolve, reject) => {
        const request = database.transaction("transactions").objectStore("transactions").get("synthetic-demo:population");
        request.onsuccess = () => resolve(request.result);
        request.onerror = () => reject(request.error);
      });
      return receipt?.kind === "synthetic-demo-complete" && receipt.complete === true;
    } finally { database.close(); }
  })).toBe(true)).toPass({ intervals: [1_000], timeout });
}

export async function startDashboardPagesPreview({ basePath = "/gh-cao/", experimental = false, ...unsupported } = {}) {
  if (Object.keys(unsupported).length) throw new Error("Pages preview accepts only the synthetic enterprise demo");
  const scratch = join(root, ".tmp");
  await mkdir(scratch, { recursive: true });
  const directory = await mkdtemp(join(scratch, "pages-preview-"));
  const site = join(directory, "site");
  const executable = join(directory, process.platform === "win32" ? "cao-dashboard.exe" : "cao-dashboard");
  let child;
  let exit;
  let lines;
  let closed = false;
  const close = async () => {
    if (closed) return;
    closed = true;
    lines?.close();
    if (child && child.exitCode === null && child.signalCode === null) {
      child.kill("SIGTERM");
      const deadline = setTimeout(() => child.kill("SIGKILL"), 10_000);
      try { await exit; } finally { clearTimeout(deadline); }
    }
    await rm(directory, { recursive: true, force: true });
  };
  try {
    await prepareDashboardPages({ experimental, output: site });
    // Without a restored Go cache this also downloads and compiles every dependency.
    await execute("go", ["-C", "server", "build", "-o", executable, "./cmd/cao-dashboard"], {
      cwd: root, timeout: 480_000, maxBuffer: 1024 * 1024,
    });
    child = spawn(executable, ["serve-pages", "--site", resolve(site), "--listen", "127.0.0.1:0", "--base-path", basePath], {
      cwd: root, stdio: ["ignore", "pipe", "pipe"],
    });
    let stderr = "";
    child.stderr.setEncoding("utf8").on("data", (chunk) => { stderr = (stderr + chunk).slice(-16_384); });
    exit = new Promise((accept) => child.once("close", (code, signal) => accept({ code, signal })));
    lines = createInterface({ input: child.stdout });
    const url = await new Promise((accept, reject) => {
      const deadline = setTimeout(() => reject(new Error(`Go Pages preview did not become ready. ${stderr}`)), 30_000);
      const fail = (error) => { clearTimeout(deadline); reject(error); };
      child.once("error", fail);
      void exit.then(({ code, signal }) => fail(new Error(`Go Pages preview exited (${signal ?? code}). ${stderr}`)));
      lines.on("line", (line) => {
        if (!line.startsWith("Pages preview: ")) return;
        clearTimeout(deadline);
        accept(line.slice("Pages preview: ".length).replace(/\/$/, ""));
      });
    });
    const response = await fetch(`${url}/`);
    if (!response.ok) throw new Error(`Go Pages preview readiness failed: HTTP ${response.status}.`);
    return { url, site, close };
  } catch (error) {
    await close();
    throw error;
  }
}
