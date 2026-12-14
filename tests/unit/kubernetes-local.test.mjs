import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { createHash, generateKeyPairSync } from "node:crypto";
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { parse } from "yaml";
import { nativeInputs, readImages, renderManifest, verifyAppScope } from "../../server/kubernetes/deployment.mjs";
import {
  assessAspireTelemetry,
  assessKubernetesTelemetry,
  decodeOtlpLogs,
  decodeOtlpMetrics,
  decodeOtlpTraces,
} from "../integration/kubernetes-kind.test.mjs";

const script = fileURLToPath(new URL("../../server/kubernetes/local.sh", import.meta.url));
const root = fileURLToPath(new URL("../../", import.meta.url));
const assets = join(root, "server/kubernetes");
const hash = (content) => createHash("sha256").update(content).digest("hex");
const key = generateKeyPairSync("rsa", { modulusLength: 2048 }).privateKey.export({ type: "pkcs8", format: "pem" });
const shellQuote = (value) => `'${value.replaceAll("'", "'\\''")}'`;

// Shebang parsing differs across Linux, macOS and Git Bash, so quoted paths stay in sh.
function nodeScript(path, source, interpreter = process.execPath) {
  writeFileSync(`${path}.cjs`, source);
  writeFileSync(path, `#!/bin/sh\nexec ${shellQuote(interpreter)} ${shellQuote(`${path}.cjs`)} "$@"\n`, { mode: 0o700 });
}

function reviewedInput() {
  const policy = JSON.parse(readFileSync(join(assets, "policy.json"), "utf8"));
  policy["control-plane"].campaigns = {};
  policy["control-plane"].scope = { "allowed-owners": ["octo"], "allowed-repositories": ["octo/ops", "octo/target"] };
  policy["control-plane"].activity = { repositories: ["octo/ops", "octo/target"] };
  const raw = JSON.stringify(policy);
  const source = inventoryFixture(raw, "octo/ops", "a".repeat(40));
  const configuration = [
    "CAO_COLLECT_APP_ID=123",
    "CAO_COLLECT_CONTROL_REPOSITORY=octo/ops",
    `CAO_COLLECT_NATIVE_INVENTORY_DIGEST=${hash(source)}`,
    "CAO_COLLECT_INVENTORY_LIMIT=2",
    "",
  ].join("\n");
  return { raw, source, configuration };
}

test("prepare creates a CA and valid server certificates", (t) => {
  mkdirSync(join(root, ".tmp"), { recursive: true });
  const directory = mkdtempSync(join(root, ".tmp/kubernetes-prepare-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const localAssets = join(directory, "server/kubernetes");
  mkdirSync(localAssets, { recursive: true });
  const localScript = join(localAssets, "local.sh");
  copyFileSync(script, localScript);

  const prepared = spawnSync("bash", [localScript, "prepare"], { encoding: "utf8" });
  assert.equal(prepared.status, 0, prepared.stderr);
  const state = join(directory, ".tmp/cao-kubernetes-local");
  const ca = spawnSync("openssl", ["x509", "-in", join(state, "ca.crt"), "-noout", "-text"], { encoding: "utf8" });
  assert.equal(ca.status, 0, ca.stderr);
  assert.equal((ca.stdout.match(/X509v3 Basic Constraints:/g) ?? []).length, 1);
  assert.match(ca.stdout, /X509v3 Basic Constraints: critical\s+CA:TRUE/);
  const verified = spawnSync("openssl", ["verify", "-CAfile", join(state, "ca.crt"),
    join(state, "postgres.crt"), join(state, "web.crt")], { encoding: "utf8" });
  assert.equal(verified.status, 0, verified.stderr);
  const database = readFileSync(join(state, "database.env"), "utf8");
  assert.match(database, /^CAO_DATABASE_NAMESPACE=local-kubernetes$/m);
  assert.match(database, /^CAO_OPERATIONAL_NAMESPACE=local-kubernetes-operational$/m);
  const reused = spawnSync("bash", [localScript, "prepare-if-needed"], { encoding: "utf8" });
  assert.equal(reused.status, 0, reused.stderr);
  assert.equal(readFileSync(join(state, "database.env"), "utf8"), database);
  rmSync(join(state, "database.env"));
  const incomplete = spawnSync("bash", [localScript, "prepare-if-needed"], { encoding: "utf8" });
  assert.notEqual(incomplete.status, 0);
  assert.match(incomplete.stderr, /Required input missing: .*database\.env/);
});

test("cluster creates or reuses only the explicit kind context and requires its node to be ready", (t) => {
  mkdirSync(join(root, ".tmp"), { recursive: true });
  const directory = mkdtempSync(join(root, ".tmp/kubernetes-kind-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const log = join(directory, "calls");
  const fake = `
const fs = require("node:fs");
const path = require("node:path");
const tool = path.basename(process.argv[1], ".cjs");
const args = process.argv.slice(2);
fs.appendFileSync(process.env.CALL_LOG, JSON.stringify([tool, ...args]) + "\\n");
if (tool === "kind" && args[0] === "get") console.log(process.env.EXISTING_CLUSTERS);
if (tool === "docker") console.log("test-kind");
if (tool === "kubectl" && args[2] === "get") console.log(process.env.PROVIDER);
`;
  for (const tool of ["kind", "docker", "kubectl"]) nodeScript(join(directory, tool), fake);
  function run(cluster, existing, provider = "kind://docker/test-kind/test-kind-control-plane") {
    writeFileSync(log, "");
    const result = spawnSync("bash", [script, "cluster"], { encoding: "utf8", env: {
      ...process.env, PATH: `${directory}:${process.env.PATH}`, CALL_LOG: log,
      CAO_LOCAL_KIND_CLUSTER: cluster, EXISTING_CLUSTERS: existing, PROVIDER: provider,
    } });
    const calls = readFileSync(log, "utf8").trim().split("\n").filter(Boolean).map((line) => JSON.parse(line));
    return { result, calls };
  }
  const readiness = ["kubectl", "--context", "kind-test-kind", "wait", "--for=condition=Ready", "node/test-kind-control-plane", "--timeout=180s"];
  const fresh = run("test-kind", "other\nanother-test-kind");
  assert.equal(fresh.result.status, 0, fresh.result.stderr);
  assert.deepEqual(fresh.calls[1], ["kind", "create", "cluster", "--name", "test-kind", "--wait", "180s"]);
  assert.deepEqual(fresh.calls.at(-1), readiness);
  const reused = run("test-kind", "other\ntest-kind");
  assert.equal(reused.result.status, 0, reused.result.stderr);
  assert.deepEqual(reused.calls.filter(([tool]) => tool === "kind"), [
    ["kind", "get", "clusters"], ["kind", "export", "kubeconfig", "--name", "test-kind"],
  ]);
  assert.deepEqual(reused.calls.at(-1), readiness);
  const wrongNode = run("test-kind", "test-kind", "kind://docker/other/other-control-plane");
  assert.notEqual(wrongNode.result.status, 0);
  assert.match(wrongNode.result.stderr, /Expected the kind node/);
  assert.ok(!wrongNode.calls.some((args) => args.includes("wait")));
  const implicit = run("", "");
  assert.notEqual(implicit.result.status, 0);
  assert.deepEqual(implicit.calls, []);
});

function fixture(t, options = {}) {
  mkdirSync(join(root, ".tmp"), { recursive: true });
  const directory = mkdtempSync(join(root, ".tmp/kubernetes-test-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const localAssets = join(directory, "server/kubernetes");
  const state = join(directory, ".tmp/cao-kubernetes-local");
  const bin = join(directory, "bin");
  for (const path of [localAssets, state, bin]) mkdirSync(path, { recursive: true });
  for (const file of ["local.sh", "deployment.mjs", "web.yaml", "collector.yaml", "inventory.yaml", "ingest.yaml", "postgres.yaml", "bootstrap.yaml", "maintenance.yaml"]) {
    copyFileSync(join(assets, file), join(localAssets, file));
  }
  symlinkSync(join(root, ".github"), join(directory, ".github"), "dir");
  const input = reviewedInput();
  const policy = join(localAssets, "policy.json");
  writeFileSync(policy, input.raw);
  const images = {
    RUNTIME_IMAGE: `cao-dashboard:sha256-${"a".repeat(64)}`,
    MAINTENANCE_IMAGE: `cao-db-maintenance:sha256-${"b".repeat(64)}`,
    POLICY_SHA256: hash(input.raw),
  };
  writeFileSync(join(state, "images.env"), Object.entries(images).map(([name, value]) => `${name}=${value}`).join("\n"));
  for (const file of ["bootstrap.env", "database.env", "postgres.env", "owner.env", "runtime.env", "web-keys.env",
    "web.crt", "web.key", "postgres.crt", "postgres.key", "ca.crt"]) writeFileSync(join(state, file), "test-only");
  writeFileSync(join(directory, "inventory.json"), input.source);
  writeFileSync(join(directory, "collector.env"), input.configuration);
  writeFileSync(join(directory, "app.pem"), key, { mode: 0o600 });
  const snapshot = join(directory, "snapshot");
  mkdirSync(snapshot, { recursive: true });
  writeFileSync(join(snapshot, "payload-hashes.json"), '{"gh-aw-logs-runs/subset.jsonl":"' + "c".repeat(64) + '"}');
  const log = join(directory, "calls");
  writeFileSync(log, "");
  const cluster = join(directory, "cluster.json");
  writeFileSync(cluster, "{}");
  nodeScript(join(bin, "kubectl"), `const fs = require("node:fs");
const args = process.argv.slice(2);
const entry = { args };
const state = JSON.parse(fs.readFileSync(process.env.CLUSTER, "utf8"));
const get = args.includes("get");
const file = args[args.indexOf("-f") + 1];
if ((args.includes("apply") || args.includes("create")) && args.includes("-f")) {
  entry.document = JSON.parse(fs.readFileSync(file === "-" ? 0 : file, "utf8"));
  for (const document of entry.document.items ?? [entry.document]) {
    if (document.kind === "Deployment") {
      state[document.metadata.name] = document;
      fs.writeFileSync(process.env.CLUSTER, JSON.stringify(state));
    }
  }
}
fs.appendFileSync(process.env.CALL_LOG, JSON.stringify(entry) + "\\n");
if (get && args.includes("namespace")) {
  const name = args[args.indexOf("namespace") + 1];
  if (name !== process.env.MISSING_NAMESPACE) process.stdout.write(args.some(a => a.includes("metadata.labels"))
    ? name + "|" + (name === process.env.FOREIGN_NAMESPACE ? "another-application" : "cao-local") : "namespace/" + name);
} else if (get && args.includes("deployment")) {
  const name = args[args.indexOf("deployment") + 1];
  const document = state[name];
  const query = args.join(" ");
  if (query.includes("cao-local-profile")) process.stdout.write(document?.metadata.annotations["cao-local-profile"] ?? "");
  else if (query.includes("cao-local-native-config")) process.stdout.write(document?.metadata.annotations["cao-local-native-config"] ?? "");
  else if (query.includes("cao-local-policy-sha256")) process.stdout.write(document?.spec.template.metadata.annotations["cao-local-policy-sha256"] ?? "");
  else if (query.includes("CAO_COLLECT_NATIVE")) process.stdout.write(document?.spec.template.spec.containers[0].env.find(e => e.name === "CAO_COLLECT_NATIVE")?.value ?? "");
  else if (query.includes("spec.replicas")) process.stdout.write(String(document?.spec.replicas ?? 0));
  else process.stdout.write("deployment/" + name);
} else if (get && args.includes("pods")) process.stdout.write(process.env.INGEST_POD ?? "cao-ingest-pod");
else if (get && args.includes("jobs")) process.stdout.write(process.env.SNAPSHOT_JOB ?? "");
else if (get && args.includes("configmap")) process.stdout.write(process.env.INVENTORY_DIGEST);
else if (get && args.some(a => a.startsWith("job.batch/"))) process.stdout.write(process.env.FAIL_PIN ? "Failed" : "Complete");
else if (args.includes("logs") && args.some(a => a.startsWith("job.batch/"))) process.stdout.write('{"revision":1}\\n');
else if (args.includes("--dry-run=client")) process.stdout.write('{"apiVersion":"v1","kind":"ConfigMap"}');
else if (args.includes("create") && args.includes("-f")) process.stdout.write("job.batch/cao-test");
`);
  nodeScript(join(bin, "docker"), `const image = process.argv[4];
process.stdout.write("sha256:" + image.split(":sha256-")[1] + " " + process.env.POLICY_DIGEST);
`);
  nodeScript(join(bin, "node"), `const { spawnSync } = require("node:child_process");
if (process.argv[3] === "verify-native") {
  if (process.env.FAIL_SCOPE) process.exit(1);
  console.log("cao-native-" + "e".repeat(24));
} else {
  const result = spawnSync(process.execPath, process.argv.slice(2), { stdio: "inherit" });
  process.exit(result.status ?? 1);
}
`);
  const oauth = join(directory, "oauth.env");
  writeFileSync(oauth, [
    "CAO_GITHUB_CLIENT_ID=test-only-id",
    "CAO_GITHUB_CLIENT_SECRET=test-only-secret",
    "CAO_GITHUB_ALLOWED_USERS=test-user",
    "CAO_GITHUB_ADMIN_USERS=test-user",
    "",
  ].join("\n"), { mode: 0o600 });
  return {
    oauth,
    snapshot,
    log,
    state,
    images,
    policy,
    directory,
    calls: () => readFileSync(log, "utf8").trim().split("\n").filter(Boolean).map((line) => JSON.parse(line))
      .flatMap((call) => call.document?.kind === "List" ? call.document.items.map((document) => ({ ...call, document })) : [call]),
    run: (command = "serve", env = {}, args) => spawnSync("bash", [join(localAssets, "local.sh"), command,
      ...(args ?? (command === "native"
        ? [join(directory, "inventory.json"), join(directory, "collector.env"), join(directory, "app.pem")]
        : command === "ingest" ? [snapshot] : [oauth]))], {
      encoding: "utf8",
      env: { ...process.env, PATH: `${bin}:${process.env.PATH}`, CALL_LOG: log, CLUSTER: cluster,
        CAO_LOCAL_KIND_CLUSTER: "",
        CAO_LOCAL_POLICY: policy, POLICY_DIGEST: images.POLICY_SHA256, INVENTORY_DIGEST: hash(input.source),
        FOREIGN_NAMESPACE: options.foreign ?? "cao-local", MISSING_NAMESPACE: options.missing ?? "", ...env },
    }),
  };
}

test("local deployment refuses foreign namespaces without making cluster writes", (t) => {
  const f = fixture(t);
  const result = f.run();
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /Refusing foreign namespace: cao-local/);
  const calls = f.calls().map(({ args }) => args.join(" "));
  assert.equal(calls.length, 2);
  for (const call of calls) {
    assert.match(call, /^--context docker-desktop get namespace cao-local/);
    assert.doesNotMatch(call, /create|apply|delete|patch/);
  }
});

test("an explicit kind cluster selects its own context and rejects unsafe names before cluster calls", (t) => {
  const f = fixture(t);
  const result = f.run("serve", { CAO_LOCAL_KIND_CLUSTER: "cao-local" });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /Refusing foreign namespace: cao-local/);
  for (const { args } of f.calls()) assert.match(args.join(" "), /^--context kind-cao-local get namespace /);

  const rejected = fixture(t);
  const invalid = rejected.run("serve", { CAO_LOCAL_KIND_CLUSTER: "--context=prod" });
  assert.notEqual(invalid.status, 0);
  assert.match(invalid.stderr, /Invalid CAO_LOCAL_KIND_CLUSTER/);
  assert.equal(rejected.calls().length, 0);
});

test("local builds pass an explicitly selected Go proxy without credentials", (t) => {
  const f = fixture(t);
  const argsFile = join(f.directory, "docker-args");
  writeFileSync(argsFile, "");
  writeFileSync(join(f.directory, "bin", "docker"), `#!/usr/bin/env bash
if [ "$1" = context ]; then
  echo desktop-linux
elif [ "$1" = build ]; then
  printf '%s\\n' "$@" > "$DOCKER_ARGS"
  exit 42
else
  exit 1
fi
`, { mode: 0o700 });
  const env = { DOCKER_ARGS: argsFile, CAO_LOCAL_GO_PROXY: "http://host.docker.internal:5000" };
  const result = f.run("build", env);
  assert.equal(result.status, 42, result.stderr);
  assert.ok(readFileSync(argsFile, "utf8").split("\n").includes(`GOPROXY=${env.CAO_LOCAL_GO_PROXY}`));

  writeFileSync(argsFile, "");
  const rejected = f.run("build", { ...env, CAO_LOCAL_GO_PROXY: "https://user:password@contoso.com" });
  assert.notEqual(rejected.status, 0);
  assert.match(rejected.stderr, /must not contain credentials/);
  assert.equal(readFileSync(argsFile, "utf8"), "");
});

test("database preflight checks the second namespace before creating a missing first namespace", (t) => {
  const f = fixture(t, { missing: "cao-local-system" });
  const result = f.run("database");
  assert.notEqual(result.status, 0, result.stderr);
  assert.match(result.stderr, /Refusing foreign namespace/);
  assert.equal(f.calls().length, 2);
  assert.ok(f.calls().every(({ args }) => args.includes("get")));
});

test("native scope rejection makes no cluster writes", (t) => {
  const f = fixture(t, { foreign: "" });
  const result = f.run("native", { FAIL_SCOPE: "1" });
  assert.notEqual(result.status, 0);
  assert.ok(f.calls().every(({ args }) => args.includes("get")));
});

test("pending snapshot Job blocks native activation before its active counter appears", (t) => {
  const f = fixture(t, { foreign: "" });
  const result = f.run("native", { SNAPSHOT_JOB: "cao-ingest-pending:" });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /nonterminal snapshot/);
  assert.ok(f.calls().every(({ args }) => args.includes("get")));
});

test("failed inventory pin cannot select native mode, mount its key or start its collector", (t) => {
  const f = fixture(t, { foreign: "" });
  const result = f.run("native", { FAIL_PIN: "1" });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /failed; inspect the retained Job/);
  assert.ok(!f.calls().some(({ args }) => args.includes("secret")));
  assert.ok(!f.calls().some(({ document }) => document?.kind === "Deployment"));
  const served = f.run();
  assert.equal(served.status, 0, served.stderr);
  const web = f.calls().findLast(({ document }) => document?.kind === "Deployment" && document.metadata.name === "cao-web").document;
  assert.equal(web.metadata.annotations["cao-local-profile"], "snapshot");
});

test("native activation and subsequent serve apply a complete identical native profile", (t) => {
  const f = fixture(t, { foreign: "" });
  const activated = f.run("native");
  assert.equal(activated.status, 0, activated.stderr);
  const served = f.run();
  assert.equal(served.status, 0, served.stderr);
  const calls = f.calls();
  const web = calls.filter(({ document }) => document?.kind === "Deployment" && document.metadata.name === "cao-web").map(({ document }) => document);
  assert.equal(web.length, 2);
  assert.deepEqual(web[0], web[1]);
  assert.equal(web[0].metadata.annotations["cao-local-profile"], "native");
  const container = web[0].spec.template.spec.containers[0];
  assert.equal(container.image, f.images.RUNTIME_IMAGE);
  assert.deepEqual(Object.fromEntries(container.env.filter(({ name }) => name.startsWith("CAO_COLLECT") || name === "CAO_EXTERNAL_INGESTION").map(({ name, value }) => [name, value])), {
    CAO_EXTERNAL_INGESTION: "false", CAO_COLLECT_NATIVE: "true", CAO_COLLECT_ADMIT_ONLY: "true",
  });
  assert.ok(!calls.some(({ args }) => args.includes("set")));
  const pin = calls.findIndex(({ document }) => document?.metadata?.generateName === "cao-inventory-");
  const keyMount = calls.findIndex(({ args }) => args.includes("secret"));
  const activation = calls.findIndex(({ document }) => document?.metadata?.name === "cao-web");
  assert.ok(pin < keyMount && keyMount < activation);
  writeFileSync(f.policy, readFileSync(f.policy, "utf8") + " ");
  const changedPolicy = f.run();
  assert.notEqual(changedPolicy.status, 0);
  assert.match(changedPolicy.stderr, /policy digest mismatch/);
});

test("image lock rejects a different policy and rendering changes the actual workload image", () => {
  const policy = reviewedInput().raw;
  const lock = `RUNTIME_IMAGE=cao-dashboard:sha256-${"a".repeat(64)}\nMAINTENANCE_IMAGE=cao-db-maintenance:sha256-${"b".repeat(64)}\nPOLICY_SHA256=${hash(policy)}\n`;
  assert.throws(() => readImages(lock, policy + " "), /policy digest mismatch/);
  const images = readImages(lock, policy);
  const content = readFileSync(join(assets, "web.yaml"), "utf8");
  const first = renderManifest(content, images, "snapshot").items.find(({ kind }) => kind === "Deployment");
  const second = renderManifest(content, { ...images, RUNTIME_IMAGE: `cao-dashboard:sha256-${"c".repeat(64)}` }, "snapshot").items.find(({ kind }) => kind === "Deployment");
  assert.notEqual(first.spec.template.spec.containers[0].image, second.spec.template.spec.containers[0].image);
  assert.equal(first.spec.template.metadata.annotations["cao-local-policy-sha256"], hash(policy));
});

test("rendering preserves Kubernetes octal secret modes and does not tie PostgreSQL restarts to application policy", () => {
  const content = readFileSync(join(assets, "postgres.yaml"), "utf8");
  const first = renderManifest(content, { POLICY_SHA256: "a".repeat(64) }, "snapshot")
    .items.find(({ kind }) => kind === "StatefulSet");
  const second = renderManifest(content, { POLICY_SHA256: "b".repeat(64) }, "snapshot")
    .items.find(({ kind }) => kind === "StatefulSet");
  assert.equal(first.spec.template.spec.volumes.find(({ name }) => name === "tls").secret.defaultMode, 0o440);
  assert.deepEqual(first, second);
  const collector = renderManifest(readFileSync(join(assets, "collector.yaml"), "utf8"),
    { RUNTIME_IMAGE: "runtime", POLICY_SHA256: "a".repeat(64) }, "native", `cao-native-${"e".repeat(24)}`);
  assert.equal(collector.spec.template.spec.volumes.find(({ name }) => name === "app-key").secret.defaultMode, 0o440);
  assert.equal(collector.spec.template.spec.volumes.find(({ name }) => name === "secrets").secret.defaultMode, 0o440);

  for (const manifestName of ["web.yaml", "collector.yaml", "inventory.yaml", "ingest.yaml", "maintenance.yaml"]) {
    const rendered = renderManifest(
      readFileSync(join(assets, manifestName), "utf8"),
      { RUNTIME_IMAGE: "runtime", MAINTENANCE_IMAGE: "maintenance", POLICY_SHA256: "a".repeat(64) },
      "native",
      `cao-native-${"e".repeat(24)}`,
    );
    const docs = rendered.kind === "List" ? rendered.items : [rendered];
    for (const doc of docs) {
      const template = doc.kind === "CronJob" ? doc.spec.jobTemplate.spec.template : doc.spec?.template;
      if (!template) continue;
      for (const container of template.spec.containers) {
        assert.ok(!(container.envFrom ?? []).some((entry) => entry.secretRef), `${manifestName} must not inject whole secrets via envFrom`);
        const envNames = new Set((container.env ?? []).map(({ name }) => name));
        assert.ok(envNames.has("CAO_SECRET_VAULT_DIR"), `${manifestName} must set CAO_SECRET_VAULT_DIR`);
        for (const forbidden of ["PGPASSWORD", "CAO_GITHUB_CLIENT_SECRET", "CAO_SESSION_SECRET", "CAO_GITHUB_WEBHOOK_SECRET", "CAO_COLLECT_PRIVATE_KEY"]) {
          assert.ok(!envNames.has(forbidden), `${manifestName} must not inject ${forbidden} into container env`);
        }
      }
      const secretsVolume = template.spec.volumes.find(({ name }) => name === "secrets");
      assert.ok(secretsVolume, `${manifestName} must mount a confined secrets volume`);
      const mode = secretsVolume.projected?.defaultMode ?? secretsVolume.secret?.defaultMode;
      assert.equal(mode, 0o440, `${manifestName} secrets volume must use 0440 permissions`);
    }
  }
});

test("collector restart clears a previous backfill marker and does not start collection after failed backfill", (t) => {
  mkdirSync(join(root, ".tmp"), { recursive: true });
  // Spaces and an apostrophe prove spliced paths are quoted as single shell words.
  const directory = mkdtempSync(join(root, ".tmp/kubernetes marker it's-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const marker = join(directory, "ready");
  const log = join(directory, "calls");
  const executable = join(directory, "collector");
  writeFileSync(executable, '#!/bin/sh\nprintf "%s\\n" "$1" >> "$TEST_LOG"\nif test "$1" = backfill; then exit 1; fi\n', { mode: 0o700 });
  writeFileSync(marker, "");
  const manifest = parse(readFileSync(join(assets, "collector.yaml"), "utf8"));
  const command = manifest.spec.template.spec.containers[0].args[0]
    .replaceAll("/tmp/backfill-ready", () => shellQuote(marker))
    .replaceAll("/app/cao-dashboard", () => shellQuote(executable));
  const result = spawnSync("sh", ["-ec", command], { env: { ...process.env, TEST_LOG: log } });
  assert.notEqual(result.status, 0);
  const probe = manifest.spec.template.spec.containers[0].readinessProbe.exec.command[2]
    .replaceAll("/tmp/backfill-ready", () => shellQuote(marker));
  assert.notEqual(spawnSync("sh", ["-ec", probe]).status, 0);
  assert.equal(readFileSync(log, "utf8"), "backfill\n");
});

test("fixture command wrappers pass interpreter and script paths with spaces and apostrophes intact", (t) => {
  mkdirSync(join(root, ".tmp"), { recursive: true });
  const directory = mkdtempSync(join(root, ".tmp/kubernetes wrapper it's-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const interpreter = join(directory, "interpreter");
  writeFileSync(interpreter, '#!/bin/sh\nprintf "%s|%s\\n" "$1" "$2"\n', { mode: 0o700 });
  const executable = join(directory, "fixture");
  nodeScript(executable, "", interpreter);
  const result = spawnSync("sh", ["-c", 'exec "$0" reached', executable], { encoding: "utf8" });
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout, `${executable}.cjs|reached\n`);
});

test("snapshot ingestion validates manifest, blocks when native is active, and uploads to the ephemeral Job pod", (t) => {
  const f = fixture(t, { foreign: "" });
  const missingManifest = f.run("ingest", {}, [f.directory]);
  assert.notEqual(missingManifest.status, 0);
  assert.match(missingManifest.stderr, /payload-hashes\.json is required/);
  assert.equal(f.calls().length, 0);

  const marker = join(f.snapshot, ".ready");
  writeFileSync(marker, "");
  const withMarker = f.run("ingest");
  rmSync(marker);
  assert.notEqual(withMarker.status, 0);
  assert.match(withMarker.stderr, /upload completion marker/);
  assert.equal(f.calls().length, 0);

  const ingested = f.run("ingest");
  assert.equal(ingested.status, 0, ingested.stderr);
  assert.match(ingested.stdout, /"revision":1/);
  const calls = f.calls();
  const jobCreate = calls.find(({ document }) => document?.kind === "Job" && document.metadata?.generateName === "cao-ingest-");
  assert.ok(jobCreate);
  assert.equal(jobCreate.document.spec.template.spec.containers[0].image, f.images.RUNTIME_IMAGE);
  const waitCall = calls.find(({ args }) => args.includes("wait"));
  assert.deepEqual(waitCall.args, ["--context", "docker-desktop", "-n", "cao-local", "wait", "--for=condition=Ready", "pod/cao-ingest-pod", "--timeout=180s"]);
  const cpCall = calls.find(({ args }) => args.includes("cp"));
  assert.ok(cpCall);
  assert.deepEqual(cpCall.args.slice(-4), [".", "cao-ingest-pod:/data", "-c", "ingest"]);
  const execCall = calls.find(({ args }) => args.includes("exec"));
  assert.deepEqual(execCall.args, ["--context", "docker-desktop", "-n", "cao-local", "exec", "cao-ingest-pod", "-c", "ingest", "--", "touch", "/data/.ready"]);

  assert.equal(f.run("native").status, 0);
  const blockedByNative = f.run("ingest");
  assert.notEqual(blockedByNative.status, 0);
  assert.match(blockedByNative.stderr, /Native collection and snapshot ingestion are exclusive/);
});

test("OTLP decoders and Kubernetes telemetry gate detect error spans, DB errors, error logs and failed Jobs", () => {
  const varint = (n) => {
    let v = BigInt.asUintN(64, BigInt(n));
    const out = [];
    while (v >= 0x80n) {
      out.push(Number((v & 0x7fn) | 0x80n));
      v >>= 7n;
    }
    out.push(Number(v));
    return Buffer.from(out);
  };
  const tag = (field, wire) => varint((field << 3) | wire);
  const bytesField = (field, buf) => {
    const b = Buffer.isBuffer(buf) ? buf : Buffer.from(String(buf), "utf8");
    return Buffer.concat([tag(field, 2), varint(b.length), b]);
  };
  const varintField = (field, n) => Buffer.concat([tag(field, 0), varint(n)]);
  const fixed64Int = (field, n) => {
    const b = Buffer.alloc(8);
    b.writeBigInt64LE(BigInt(n));
    return Buffer.concat([tag(field, 1), b]);
  };
  const encodeKv = (k, v) => {
    const anyVal = typeof v === "number" ? varintField(3, v) : bytesField(1, v);
    return Buffer.concat([bytesField(1, k), bytesField(2, anyVal)]);
  };
  const resource = bytesField(1, bytesField(1, encodeKv("service.name", "cao-dashboard")));
  const traceIdPre = "1".repeat(32);
  const traceIdReady = "2".repeat(32);
  const encodeSpan = ({ traceHex = traceIdReady, name, kind = 2, statusCode = 1, attrs = {}, events = [] }) =>
    bytesField(2, Buffer.concat([
      bytesField(1, Buffer.from(traceHex, "hex")),
      bytesField(2, Buffer.from("a".repeat(16), "hex")),
      bytesField(5, name),
      varintField(6, kind),
      ...Object.entries(attrs).map(([k, v]) => bytesField(9, encodeKv(k, v))),
      ...events.map((eventName) => bytesField(11, bytesField(2, eventName))),
      bytesField(15, varintField(3, statusCode)),
    ]));
  const tracePayload = bytesField(1, Buffer.concat([
    resource,
    bytesField(2, Buffer.concat([
      bytesField(1, bytesField(1, "github.com/githubnext/gh-cao/server")),
      encodeSpan({ name: "cao_dashboard.ingest.run", kind: 1, statusCode: 1, attrs: { "cao_dashboard.ingest.revision": 1, "cao_dashboard.ingest.source_count": 11 } }),
      encodeSpan({ name: "cao_dashboard.postgres.query", kind: 3, statusCode: 1 }),
      encodeSpan({ traceHex: traceIdPre, name: "GET /api/readiness", kind: 2, statusCode: 2, attrs: { "http.response.status_code": 503 } }),
      encodeSpan({ traceHex: traceIdReady, name: "GET /api/readiness", kind: 2, statusCode: 0, attrs: { "http.response.status_code": 200 } }),
      encodeSpan({ name: "GET /api/health", kind: 2, statusCode: 0, attrs: { "http.response.status_code": 200 } }),
      encodeSpan({ name: "GET /api/v1/health", kind: 2, statusCode: 0, attrs: { "http.response.status_code": 200 } }),
      encodeSpan({ name: "GET /auth/login", kind: 2, statusCode: 0, attrs: { "http.response.status_code": 302 } }),
      encodeSpan({ name: "GET /api/auth/session", kind: 2, statusCode: 0, attrs: { "http.response.status_code": 401 } }),
      encodeSpan({ name: "GET /api/repositories", kind: 2, statusCode: 0, attrs: { "http.response.status_code": 401 } }),
      encodeSpan({ name: "GET /llms.txt", kind: 2, statusCode: 0, attrs: { "http.response.status_code": 200 } }),
    ])),
  ]));
  const spans = decodeOtlpTraces(tracePayload);
  assert.equal(spans.length, 10);

  const encodeHistogramMetric = (name, attrs = {}) => bytesField(2, Buffer.concat([
    bytesField(1, name),
    bytesField(9, bytesField(1, Buffer.concat([
      ...Object.entries(attrs).map(([k, v]) => bytesField(9, encodeKv(k, v))),
      fixed64Int(4, 1),
    ]))),
  ]));
  const encodeSumMetric = (name) => bytesField(2, Buffer.concat([
    bytesField(1, name),
    bytesField(7, bytesField(1, fixed64Int(6, 42))),
  ]));
  const metricPayload = bytesField(1, Buffer.concat([
    resource,
    bytesField(2, Buffer.concat([
      encodeHistogramMetric("http.server.request.duration", { "http.route": "/api/readiness" }),
      encodeHistogramMetric("db.client.operation.duration", { "db.operation.name": "SELECT" }),
      encodeSumMetric("go.memory.allocated"),
      encodeSumMetric("go.goroutine.count"),
    ])),
  ]));
  const metrics = decodeOtlpMetrics(metricPayload);
  assert.equal(metrics.length, 4);

  const encodeScopeLog = (scope, severityNumber, body) => bytesField(2, Buffer.concat([
    bytesField(1, bytesField(1, scope)),
    bytesField(2, Buffer.concat([
      varintField(2, severityNumber),
      bytesField(5, bytesField(1, body)),
    ])),
  ]));
  const logPayload = bytesField(1, Buffer.concat([
    resource,
    encodeScopeLog("cao:ingest", 5, "published native revision=1 collections=11"),
    encodeScopeLog("cao:server", 5, "health status=200 operational=true data=true"),
  ]));
  const logs = decodeOtlpLogs(logPayload);
  assert.equal(logs.length, 2);

  const jobs = [
    { metadata: { namespace: "cao-local-system", name: "cao-maintenance-test" }, status: { conditions: [{ type: "Complete", status: "True" }] } },
    { metadata: { namespace: "cao-local", name: "cao-ingest-1", labels: { "cao-profile": "snapshot" } }, status: { conditions: [{ type: "Complete", status: "True" }] } },
  ];
  const pods = [
    { metadata: { namespace: "cao-local-system", name: "cao-postgres-0" }, status: { phase: "Running", containerStatuses: [{ name: "postgres", restartCount: 0 }] } },
    { metadata: { namespace: "cao-local", name: "cao-web-1" }, status: { phase: "Running", containerStatuses: [{ name: "web", restartCount: 0 }] } },
  ];

  const healthy = assessKubernetesTelemetry({
    spans, metrics, logs, expectedTraceIds: [traceIdPre, traceIdReady], readyTraceIds: [traceIdReady], jobs, pods,
  });
  assert.deepEqual(healthy.failures, []);
  assert.equal(healthy.passed, true);

  assert.match(assessKubernetesTelemetry({
    spans: [...spans, { name: "cao_dashboard.postgres.query", traceId: "3".repeat(32), kind: 3, status: { code: 2, message: "db error" }, attributes: {}, events: [] }],
    metrics, logs, expectedTraceIds: [traceIdPre, traceIdReady], readyTraceIds: [traceIdReady], jobs, pods,
  }).failures.join("\n"), /unexpected error span cao_dashboard\.postgres\.query/);

  assert.match(assessKubernetesTelemetry({
    spans: [...spans, { name: "GET /api/health", traceId: "4".repeat(32), kind: 2, status: { code: 0, message: "" }, attributes: {}, events: [{ name: "exception", attributes: {} }] }],
    metrics, logs, expectedTraceIds: [traceIdPre, traceIdReady], readyTraceIds: [traceIdReady], jobs, pods,
  }).failures.join("\n"), /unexpected exception event/);

  assert.match(assessKubernetesTelemetry({
    spans,
    metrics: [...metrics, { name: "db.client.operation.duration", dataPoints: [{ attributes: { "error.type": "timeout" }, count: 1 }] }],
    logs, expectedTraceIds: [traceIdPre, traceIdReady], readyTraceIds: [traceIdReady], jobs, pods,
  }).failures.join("\n"), /database operation metric recorded error\.type=timeout/);

  assert.match(assessKubernetesTelemetry({
    spans, metrics,
    logs: [...logs, { scope: "cao:server", severityNumber: 17, body: "unhandled failure", attributes: {} }],
    expectedTraceIds: [traceIdPre, traceIdReady], readyTraceIds: [traceIdReady], jobs, pods,
  }).failures.join("\n"), /unexpected error log in cao:server/);

  assert.match(assessKubernetesTelemetry({
    spans, metrics, logs, expectedTraceIds: [traceIdPre, traceIdReady], readyTraceIds: [traceIdReady],
    jobs: [...jobs, { metadata: { namespace: "cao-local", name: "cao-ingest-bad" }, status: { failed: 1, conditions: [{ type: "Failed", status: "True" }] } }],
    pods: [...pods, { metadata: { namespace: "cao-local", name: "cao-web-crash" }, status: { phase: "Running", containerStatuses: [{ name: "web", restartCount: 2 }] } }],
  }).failures.join("\n"), /background Job failed: cao-local\/cao-ingest-bad[\s\S]*restarted 2 time/);

  assert.equal(assessAspireTelemetry({
    resources: [
      { name: "kind-abc", displayName: "kind", state: "Finished", exitCode: 0 },
      { name: "prepare-abc", displayName: "prepare", state: "Finished", exitCode: 0 },
      { name: "build-def", displayName: "build", state: "Finished", exitCode: 0 },
      { name: "database-ghi", displayName: "database", state: "Finished", exitCode: 0 },
    ],
    errorSpans: [],
    errorLogs: [],
  }).passed, true);

  assert.match(assessAspireTelemetry({
    resources: [
      { name: "kind-abc", displayName: "kind", state: "Failed", exitCode: 1 },
      { name: "prepare-abc", displayName: "prepare", state: "Finished", exitCode: 0 },
      { name: "build-def", displayName: "build", state: "Finished", exitCode: 1 },
      { name: "database-ghi", displayName: "database", state: "Failed", exitCode: 1 },
    ],
    errorSpans: [{ spanId: "1" }],
    errorLogs: { returnedCount: 2 },
  }).failures.join("\n"), /Aspire step kind[\s\S]*Aspire step build[\s\S]*Aspire OTel reported 1 error span[\s\S]*2 error log/);
});

test("native preflight verifies bare inventory policy identity and repository scope", () => {
  const input = reviewedInput();
  assert.equal(nativeInputs(input.source, input.configuration, input.raw, key).repositories.length, 2);
  assert.throws(() => nativeInputs(input.source, input.configuration, input.raw + " ", key), /does not match/);
  assert.throws(() => nativeInputs(input.source, input.configuration.replace("LIMIT=2", "LIMIT=3"), input.raw, key), /matching explicit/);
});

test("native preflight accepts Go-built campaign inventory matching the reviewed policy", () => {
  const input = reviewedInput();
  const policy = JSON.parse(input.raw);
  policy["control-plane"].campaigns = {
    security: { mode: "review", workers: { planner: { workflow: "security-planner" } } },
  };
  const raw = JSON.stringify(policy);
  const source = inventoryFixture(raw, "octo/ops", "a".repeat(40), {
    campaign: "security",
    name: "Security",
    source: `githubnext/gh-cao/security@${"b".repeat(40)}`,
    workers: ["security-planner"],
  });
  const configuration = input.configuration.replace(hash(input.source), hash(source));
  assert.deepEqual(nativeInputs(source, configuration, raw, key).repositories, ["octo/ops", "octo/target"]);
  const missingCampaign = inventoryFixture(raw, "octo/ops", "a".repeat(40));
  assert.throws(() => nativeInputs(missingCampaign,
    configuration.replace(hash(source), hash(missingCampaign)), raw, key), /campaign membership/);
  const mismatchedWorker = JSON.parse(source);
  mismatchedWorker.sources.workflows.rows[1].workflow = ".github/workflows/other.md";
  const invalid = `${JSON.stringify(mismatchedWorker)}\n`;
  assert.throws(() => nativeInputs(invalid, configuration.replace(hash(source), hash(invalid)), raw, key),
    /workflow roles do not match/);
});

test("mixed-case GitHub identity is canonicalized without rewriting reviewed policy bytes", () => {
  const raw = reviewedInput().raw.replaceAll("octo/ops", "Octo/Ops").replaceAll("octo/target", "Octo/Target");
  const source = inventoryFixture(raw, "Octo/Ops", "a".repeat(40));
  const configuration = reviewedInput().configuration.replace(hash(reviewedInput().source), hash(source));
  const inventory = JSON.parse(source);
  assert.equal(inventory.sourceRepository, "octo/ops");
  assert.equal(inventory.controlRepository, "octo/ops");
  assert.equal(inventory.sources["configuration-policy"].rows[0].raw, raw);
  assert.deepEqual(nativeInputs(source, configuration, raw, key).repositories, ["octo/ops", "octo/target"]);
  assert.throws(() => nativeInputs(source, configuration.replace("octo/ops", "Octo/Ops"), raw, key), /canonical lowercase/);
});

function inventoryFixture(raw, repository, revision, campaign = null) {
  repository = repository.toLowerCase();
  const [organization, name] = repository.split("/");
  const campaignRows = campaign ? [{
    campaign: campaign.campaign,
    "campaign-name": campaign.name,
    "campaign-mode": "review",
    "campaign-enabled": true,
    "campaign-worker-count": campaign.workers.length,
    "campaign-source": campaign.source,
  }] : [];
  const workflowRows = campaign ? [
    { workflow: `.github/workflows/${campaign.campaign}.md`, "workflow-role": "orchestrator" },
    ...campaign.workers.map((slug) => ({ workflow: `.github/workflows/${slug}.md`, "workflow-role": "worker" })),
  ].map((workflow) => ({
    organization, repository: name, campaign: campaign.campaign,
    "workflow-source-kind": "source-managed", "workflow-source": campaign.source,
    "rollout-mode": "review", "admission-status": "authorized", "admission-reason": "authorized", ...workflow,
  })) : [];
  return `${JSON.stringify({
    version: 1,
    sourceRepository: repository,
    sourceSHA: revision,
    policySHA: revision,
    controlRepository: repository,
    policyResolution: "available",
    sources: {
      campaigns: { source: "campaigns", rows: campaignRows },
      repositories: { source: "repositories", rows: [{ organization, repository: name }] },
      workflows: { source: "workflows", rows: workflowRows },
      "configuration-policy": { source: "configuration-policy", rows: [{
        path: ".github/workflows/cao.json",
        raw,
        document: JSON.parse(raw),
        diagnostics: [{ severity: "valid", title: "Production CAO policy validation passed" }],
      }] },
    },
  })}\n`;
}

test("App preflight follows empty pages, ignores aggregate count and revokes verification tokens", async () => {
  const calls = [];
  const response = (body, next) => new Response(JSON.stringify(body), { headers: next ? { link: `<https://api.github.com${next}>; rel="next"` } : {} });
  const request = async (url, options) => {
    calls.push({ url, options });
    const path = new URL(url).pathname;
    if (path === "/app/installations") return response([{ id: 123 }]);
    if (path.endsWith("/access_tokens")) return response({ token: "test-only-verification-token" });
    if (options.method === "DELETE") return new Response(null, { status: 204 });
    return url.includes("page=2")
      ? response({ total_count: 6, repositories: [{ full_name: "Octo/Ops" }, { full_name: "Octo/Target" }] })
      : response({ total_count: 6, repositories: [] }, "/installation/repositories?per_page=100&page=2");
  };
  await verifyAppScope("123", key, ["octo/ops", "octo/target"], request);
  assert.equal(calls.length, 5);
  assert.deepEqual(JSON.parse(calls[1].options.body), { permissions: { metadata: "read" } });
  assert.equal(calls.at(-1).options.method, "DELETE");
  await assert.rejects(verifyAppScope("123", key, ["octo/ops"], request), /unreviewed repository/);
  assert.equal(calls.at(-1).options.method, "DELETE");
});

test("App preflight rejects foreign pagination links and fails closed on token cleanup errors", async () => {
  let revoked = false;
  const request = async (url, options) => {
    assert.equal(new URL(url).origin, "https://api.github.com");
    if (new URL(url).pathname === "/app/installations") return Response.json([{ id: 123 }]);
    if (url.endsWith("/access_tokens")) return Response.json({ token: "test-only-verification-token" });
    if (options.method === "DELETE") {
      revoked = true;
      return new Response(null, { status: 204 });
    }
    return new Response('{"repositories":[]}', { headers: { link: '<https://contoso.invalid/installation/repositories>; rel="next"' } });
  };
  await assert.rejects(verifyAppScope("123", key, ["octo/ops"], request), /pagination destination/);
  assert.equal(revoked, true);
  await assert.rejects(verifyAppScope("123", key, ["octo/ops"], async (url, options) => {
    if (options.method === "DELETE") return new Response(null, { status: 403 });
    if (new URL(url).pathname === "/installation/repositories") return Response.json({ repositories: [{ full_name: "octo/ops" }] });
    return request(url, options);
  }), /HTTP 403/);
});

test("OAuth input cannot inject local identity, database authority or shell code", (t) => {
  const f = fixture(t);
  const original = readFileSync(f.oauth, "utf8");
  for (const extra of [
    "CAO_GITHUB_LOCAL_USER=test-user",
    "CAO_DATABASE_ADMIN_URL=postgresql://test-only",
    "CAO_GITHUB_CLIENT_SECRET=duplicate",
    "CAO_GITHUB_CLIENT_ID=REPLACE_WITH_YOUR_OAUTH_CLIENT_ID",
    "UNSUPPORTED=$(touch should-not-exist)",
  ]) {
    writeFileSync(f.oauth, `${original}${extra}\n`);
    const result = f.run();
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /OAuth file must contain exactly/);
    assert.equal(readFileSync(f.log, "utf8"), "");
  }
});

test("operator shell passes syntax and ShellCheck when available", () => {
  execFileSync("bash", ["-n", script]);
  const probe = spawnSync("shellcheck", ["--version"]);
  if (!probe.error) execFileSync("shellcheck", [script]);
});
