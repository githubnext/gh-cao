// Loads CAO"s single simulator implementation, the Go enterprise simulator
// compiled to WebAssembly (server/cmd/cao-simulator-wasm). Browsers run the
// bundled src/ chunk and fetch the module the demo build deploys to simulator/;
// Node builds it from the checkout, or loads the module named by
// CAO_SIMULATOR_WASM.

import { createDebug } from "../../debug.js";

const debugSimulator = createDebug("simulator");

/** Go's wasm_exec.js and the simulator publish their entry points on globalThis. */
const host = /** @type {any} */ (globalThis);

/**
 * Finds the checkout's Go server module from a path inside the checkout.
 * @param {string} directory
 * @param {(...parts: string[]) => string} join
 * @param {(path: string) => Promise<void>} access
 * @returns {Promise<string>}
 */
async function checkoutServer(directory, join, access) {
  for (;;) {
    const server = join(directory, "server");
    if (await access(join(server, "cmd/cao-simulator-wasm/main.go")).then(() => true, () => false)) return server;
    const parent = join(directory, "..");
    if (parent === directory) throw new Error("Synthetic simulator source was not found; set CAO_SIMULATOR_WASM.");
    directory = parent;
  }
}

async function nodeModule() {
  const [{ execFile }, { access, mkdtemp, readFile, rm }, { tmpdir }, { join }, { fileURLToPath }, { promisify }, { runInThisContext }] = await Promise.all([
    import("node:child_process"), import("node:fs/promises"), import("node:os"), import("node:path"), import("node:url"), import("node:util"), import("node:vm"),
  ]);
  const run = promisify(execFile);
  const goroot = (await run("go", ["env", "GOROOT"])).stdout.trim();
  // Evaluate Go's runtime shim against this module's global; test runners may
  // isolate module globals and refuse to import files outside the project.
  const shim = await readFile(join(goroot, "lib/wasm/wasm_exec.js"), "utf8");
  runInThisContext(`(function (globalThis, WebAssembly) {\n${shim}\n})`, { filename: "wasm_exec.js" })(host, WebAssembly);
  const configured = globalThis.process.env.CAO_SIMULATOR_WASM;
  if (configured) return readFile(configured);
  const server = await checkoutServer(
    import.meta.url.startsWith("file:") ? fileURLToPath(import.meta.url) : globalThis.process.cwd(), join, access);
  const directory = await mkdtemp(join(tmpdir(), "cao-simulator-"));
  try {
    const output = join(directory, "simulator.wasm");
    await run("go", ["build", "-trimpath", "-o", output, "./cmd/cao-simulator-wasm"], {
      cwd: server, env: { ...globalThis.process.env, GOOS: "js", GOARCH: "wasm" }, maxBuffer: 16 * 1024 * 1024,
    });
    return await readFile(output);
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
}

async function load() {
  const runtime = globalThis.process?.versions?.node ? "node" : "browser";
  if (runtime === "node") {
    const bytes = await nodeModule();
    const go = new host.Go();
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    void go.run(instance);
  } else {
    await import(/* @vite-ignore */ new URL("../simulator/wasm_exec.js", import.meta.url).href);
    const go = new host.Go();
    const response = await fetch(new URL("../simulator/simulator.wasm", import.meta.url));
    if (!response.ok) throw new Error(`Synthetic simulator failed to load: HTTP ${response.status}`);
    const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    void go.run(instance);
  }
  const api = host.__caoSimulator;
  if (!api) throw new Error("Synthetic simulator did not initialize.");
  debugSimulator({ event: "wasm-loaded", runtime });
  return api;
}

const api = host.__caoSimulator ?? await load();

/** @param {string} text @returns {any} */
function result(text) {
  const response = JSON.parse(text);
  if (response.error) {
    const Type = response.error.type === "RangeError" ? RangeError : response.error.type === "TypeError" ? TypeError : Error;
    throw new Type(response.error.message);
  }
  return response.value;
}

/** @type {() => any} */
export const simulatorConstants = () => result(api.constants());
/** @type {(index: number) => string} */
export const simulatorRepository = index => result(api.repository(index));
/** @type {(start: number, count: number) => string[]} */
export const simulatorRepositories = (start, count) => result(api.repositories(start, count));
/** @type {(index: number, generatedAt: string) => any} */
export const simulatorInventory = (index, generatedAt) => result(api.inventory(index, generatedAt));
/** @type {(now: number) => any[]} */
export const simulatorMemory = now => result(api.memory(now));

/**
 * Streams raw activity batches; run records carry their session JSONL text.
 * @param {number} now
 * @param {{ start?: number, count?: number, runs?: number, repositories?: number }} options
 * @returns {Generator<any>}
 */
export function* simulatorActivity(now, options) {
  const { handle, plan } = result(api.activityStart(now, JSON.stringify(options)));
  debugSimulator({ event: "activity-started" });
  let drained = false;
  try {
    yield { plan };
    for (;;) {
      const transfer = api.activityNext(handle);
      const batch = result(Array.isArray(transfer) ? transfer[0] : transfer);
      if (!batch) {
        drained = true;
        return;
      }
      for (const record of batch.records) {
        if (record.kind === "run") record.session = transfer[record.session];
      }
      yield batch;
    }
  } finally {
    api.activityClose(handle);
    debugSimulator({ event: "activity-closed", drained });
  }
}
