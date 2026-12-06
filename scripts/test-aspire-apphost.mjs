#!/usr/bin/env node
// End-to-end integration test for the Aspire AppHost in server/aspire.
//
// Starts the AppHost detached in isolated mode with an ephemeral PostgreSQL
// container and the GitHub API simulator collector, waits for the dashboard
// to become healthy, then checks the served site, authentication, native
// collection, and a Dashboard Language query through the real HTTP API.
// The AppHost is always stopped, and resource logs are printed on failure.
import { execFileSync } from "node:child_process";
import { realpathSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const apphost = join(root, "server", "aspire", "apphost.go");
const startupSeconds = positive("CAO_ASPIRE_TEST_STARTUP_SECONDS", 900);
const ingestionSeconds = positive("CAO_ASPIRE_TEST_INGESTION_SECONDS", 300);

const env = {
  ...process.env,
  ASPIRE_CLI_TELEMETRY_OPTOUT: "true",
  CAO_ASPIRE_MODE: "dashboard",
  CAO_ASPIRE_EPHEMERAL_POSTGRES: "true",
  CAO_ASPIRE_COLLECTOR: "simulator",
};
// Snapshot ingestion and custom namespaces are alternatives to the simulator.
delete env.CAO_ASPIRE_SOURCE;
delete env.CAO_DATABASE_NAMESPACE;

function positive(name, fallback) {
  const raw = process.env[name];
  if (raw === undefined || raw === "") return fallback;
  const value = Number(raw);
  if (!Number.isInteger(value) || value <= 0) throw new Error(`${name} must be a positive integer`);
  return value;
}

function aspire(args, { capture = true, scoped = true } = {}) {
  const selector = scoped ? ["--apphost", apphost] : [];
  return execFileSync("aspire", [...args, ...selector, "--non-interactive", "--nologo"], {
    cwd: root,
    env,
    encoding: "utf8",
    stdio: ["ignore", capture ? "pipe" : "inherit", "inherit"],
    maxBuffer: 64 * 1024 * 1024,
  });
}

// runningAppHostPids lists AppHosts started from this checkout. describe, wait
// and logs select by AppHost path, so the test only runs when it owns the path.
function runningAppHostPids() {
  const target = realpathSync(apphost);
  return JSON.parse(aspire(["ps", "--format", "json"], { scoped: false }))
    .filter((entry) => {
      try {
        return realpathSync(entry.appHostPath) === target;
      } catch {
        return false;
      }
    })
    .map((entry) => entry.appHostPid);
}

function signedInDashboardURL() {
  const { resources } = JSON.parse(aspire(["describe", "--format", "json"]));
  for (const resource of resources) {
    if (resource.displayName !== "dashboard") continue;
    for (const { url } of resource.urls ?? []) {
      const parsed = new URL(url);
      if (parsed.searchParams.get("access_token")) return parsed;
    }
  }
  throw new Error("dashboard resource does not expose a signed-in URL");
}

async function request(base, path, { token, method = "GET", body } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const response = await fetch(new URL(path, base), {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    redirect: "manual",
    signal: AbortSignal.timeout(30_000),
  });
  const text = await response.text();
  const json = response.headers.get("content-type")?.includes("application/json") ? JSON.parse(text) : undefined;
  return { status: response.status, text, json };
}

function check(condition, message) {
  if (!condition) throw new Error(message);
}

// eventually retries a check until it passes, because native collection
// backfills asynchronously after the server reports healthy.
async function eventually(name, seconds, probe) {
  const deadline = Date.now() + seconds * 1000;
  let last;
  for (;;) {
    try {
      const result = await probe();
      console.log(`ok - ${name}`);
      return result;
    } catch (error) {
      last = error;
    }
    if (Date.now() > deadline) throw new Error(`${name} did not pass within ${seconds}s: ${last?.message}`);
    await new Promise((done) => setTimeout(done, 2000));
  }
}

async function verify() {
  const signedIn = signedInDashboardURL();
  const token = signedIn.searchParams.get("access_token");
  const base = signedIn.origin;
  console.log(`dashboard at ${base}`);

  await eventually("health reports a connected operational store", 60, async () => {
    const { status, json } = await request(base, "/api/health");
    check(status === 200, `GET /api/health returned ${status}`);
    check(json?.status === "healthy", `health status is ${json?.status}`);
    check(json?.operational?.connected === true, "operational store is not connected");
  });

  const anonymous = await request(base, "/api/repositories");
  check(anonymous.status === 401, `unauthenticated /api/repositories returned ${anonymous.status}, want 401`);
  console.log("ok - API rejects unauthenticated requests");

  const site = await request(base, "/", { token });
  check(site.status === 200, `GET / returned ${site.status}`);
  check(site.text.includes("<title>Central Agentic Ops Dashboard"), "site index is not the built dashboard");
  console.log("ok - built dashboard site is served");

  const signIn = await request(base, `/?access_token=${encodeURIComponent(token)}`);
  check(signIn.status === 200, `signed-in URL returned ${signIn.status}`);
  console.log("ok - signed-in URL opens the dashboard");

  await eventually("native collector ingests simulator evidence", ingestionSeconds, async () => {
    const { status, json } = await request(base, "/api/v1/ingestion/health", { token });
    check(status === 200, `GET /api/v1/ingestion/health returned ${status}`);
    check(json.configured === true, "native collection is not configured");
    check(json.health === "healthy", `collection health is ${json.health}`);
    check(json.deadLetters === 0, `collection has ${json.deadLetters} dead letters`);
    check(json.coverage?.repositories > 0, "collection covers no repositories");
    check(json.counters?.collectionSucceeded > 0, "no collection task has succeeded");
  });

  await eventually("repositories come from the simulator", ingestionSeconds, async () => {
    const { status, json } = await request(base, "/api/repositories", { token });
    check(status === 200, `GET /api/repositories returned ${status}`);
    check(Array.isArray(json) && json.length > 0, "no repositories were collected");
    for (const repository of json) {
      check(repository["repository-coordinate"]?.startsWith("simulator/"),
        `unexpected repository ${repository["repository-coordinate"]}`);
    }
  });

  await eventually("Dashboard Language query returns collected runs", ingestionSeconds, async () => {
    const { status, json } = await request(base, "/api/v1/query", {
      token,
      method: "POST",
      body: { queries: [{ name: "aspire-it-runs", from: "$runs" }], sourceNames: ["aspire-it-runs"] },
    });
    check(status === 200, `POST /api/v1/query returned ${status}: ${json?.error ?? ""}`);
    const source = json.sources?.["aspire-it-runs"];
    check(source?.metadata?.availability === "available", `runs availability is ${source?.metadata?.availability}`);
    check(source.rows.length > 0, "query returned no runs");
  });

  await eventually("health reports available dashboard data", 60, async () => {
    const { json } = await request(base, "/api/health");
    check(json?.data?.available === true, "dashboard data is not available");
  });
}

let started = false;
let pid;
try {
  const existing = runningAppHostPids();
  if (existing.length > 0) {
    throw new Error(`an AppHost from this checkout is already running (PID ${existing.join(", ")}); ` +
      "stop it or run the test from a separate worktree");
  }
  console.log("starting the AppHost (isolated, ephemeral PostgreSQL, simulator collector)");
  // Mark first so a partially started AppHost is still stopped.
  started = true;
  aspire(["start", "--isolated"], { capture: false });
  [pid] = runningAppHostPids();
  aspire(["wait", "dashboard", "--status", "healthy", "--timeout", String(startupSeconds)], { capture: false });
  await verify();
  console.log("Aspire AppHost integration test passed");
} catch (error) {
  process.exitCode = 1;
  console.error(`Aspire AppHost integration test failed: ${error.message}`);
  if (started) {
    try {
      console.error(aspire(["describe"]));
      console.error(aspire(["logs", "--tail", "200"]));
    } catch (diagnostic) {
      console.error(`could not collect AppHost diagnostics: ${diagnostic.message}`);
    }
  }
} finally {
  if (started) {
    try {
      pid ??= runningAppHostPids()[0];
      if (pid !== undefined) aspire(["stop", "--pid", String(pid)], { capture: false });
    } catch (error) {
      process.exitCode = 1;
      console.error(`could not stop the AppHost: ${error.message}`);
    }
  }
}
