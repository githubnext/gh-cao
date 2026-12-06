import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

export const RELEASE = Object.freeze({
  version: "0.1.0",
  commit: "087cb4f3b2bddff1919fd791cf61c7ae5e986061",
  sha256: "a69f18a38276a8188c618fc8efa1d52ed81e07837f8697410b17bdbb63af8b0b",
  url: "https://github.com/ghostdogpr/wiremap/releases/download/v0.1.0/wiremap-linux-x86_64.tar.gz",
});

const trustedFiles = ["model.txt", "evidence.txt", "conventions.md", "rule-sources.md"];
const run = (command, args, cwd = process.cwd()) =>
  execFileSync(command, args, { cwd, encoding: "utf8", maxBuffer: 64 * 1024 * 1024 });
const digest = bytes => createHash("sha256").update(bytes).digest("hex");
const rules = text => text.split(/\r?\n/).filter(line => /^\s*rule\b/.test(line));

export function assertTrusted(base, candidate) {
  const read = (root, name) => readFileSync(join(root, "wiremap", name), "utf8");
  if (JSON.stringify(rules(read(base, "model.txt"))) !== JSON.stringify(rules(read(candidate, "model.txt")))) {
    throw new Error("Architectural rules differ from the trusted base; policy changes require a separate human review");
  }
  for (const name of ["conventions.md", "rule-sources.md"]) {
    if (read(base, name) !== read(candidate, name)) {
      throw new Error(`${name} differs from the trusted base`);
    }
  }
}

export async function install(root = process.cwd()) {
  if (process.platform !== "linux" || process.arch !== "x64") {
    throw new Error("This experiment installer supports Linux x86_64 only; use the upstream pinned release on other platforms");
  }
  const directory = join(root, "wiremap", ".tmp", "bin");
  const binary = join(directory, "wiremap");
  if (existsSync(binary) && run(binary, ["--version"]).trim() === `wiremap ${RELEASE.version}`) return binary;
  const response = await fetch(RELEASE.url, { signal: AbortSignal.timeout(120_000) });
  if (!response.ok) throw new Error(`Wiremap download failed: HTTP ${response.status}`);
  const bytes = Buffer.from(await response.arrayBuffer());
  if (digest(bytes) !== RELEASE.sha256) throw new Error("Wiremap release checksum mismatch");
  const temporary = mkdtempSync(join(tmpdir(), "cao-wiremap-install-"));
  try {
    const archive = join(temporary, "release.tar.gz");
    writeFileSync(archive, bytes);
    if (run("tar", ["-tzf", archive]).trim() !== "wiremap") throw new Error("Unexpected Wiremap release archive contents");
    run("tar", ["-xzf", archive, "-C", temporary]);
    mkdirSync(directory, { recursive: true });
    copyFileSync(join(temporary, "wiremap"), binary);
    chmodSync(binary, 0o755);
    if (run(binary, ["--version"]).trim() !== `wiremap ${RELEASE.version}`) throw new Error("Unexpected Wiremap binary version");
    return binary;
  } finally {
    rmSync(temporary, { recursive: true, force: true });
  }
}

function archiveRevision(sha, directory, paths = []) {
  if (!/^[a-f0-9]{40}$/.test(sha)) throw new Error("Expected an immutable Git commit SHA");
  mkdirSync(directory);
  const archive = join(dirname(directory), `${directory.split("/").at(-1)}.tar`);
  run("git", ["archive", "--format=tar", `--output=${archive}`, sha, ...paths]);
  run("tar", ["-xf", archive, "-C", directory]);
  rmSync(archive);
}

function prepare(mode) {
  const root = process.cwd();
  const destination = join("/tmp/gh-aw/agent", "wiremap");
  mkdirSync(destination, { recursive: true });
  const workspace = mkdtempSync(join(destination, "run-"));
  const base = join(workspace, "base");
  const head = join(workspace, "head");
  const checkout = run("git", ["rev-parse", "HEAD"]).trim();
  let metadata;
  let previous;
  if (mode === "review") {
    const repository = process.env.GITHUB_REPOSITORY;
    const number = process.env.PR_NUMBER;
    if (repository !== "githubnext/gh-cao" || !/^[1-9][0-9]*$/.test(number ?? "")) {
      throw new Error("Wiremap reviews are restricted to an exact CAO pull request");
    }
    metadata = JSON.parse(run("gh", ["api", `repos/${repository}/pulls/${number}`]));
    if (metadata.base.repo.full_name !== repository || metadata.base.sha !== checkout) {
      throw new Error("PR base moved or checkout is not its trusted base");
    }
    if (!/^[a-f0-9]{40}$/.test(metadata.head.sha)) throw new Error("Missing immutable PR head");
    run("git", ["fetch", "--no-tags", "--depth=1", "origin", metadata.head.sha]);
    archiveRevision(checkout, base);
    archiveRevision(metadata.head.sha, head);
    // PR-supplied models, policies and conventions never become authority.
    rmSync(join(head, "wiremap"), { recursive: true, force: true });
    mkdirSync(join(head, "wiremap"));
    for (const name of trustedFiles) copyFileSync(join(base, "wiremap", name), join(head, "wiremap", name));
    previous = checkout;
  } else {
    if (process.env.GITHUB_REPOSITORY !== "githubnext/gh-cao") throw new Error("Wiremap maintenance is repository-local");
    archiveRevision(checkout, base, ["wiremap"]);
    previous = run("git", ["log", "-1", "--format=%H", "--", "wiremap/model.txt", "wiremap/evidence.txt"]).trim();
    if (!previous) throw new Error("Missing committed model baseline");
  }
  const candidate = mode === "review" ? head : root;
  const sourceHead = metadata?.head.sha ?? checkout;
  const changed = run("git", ["diff", "--name-status", "-M", previous, sourceHead, "--", ".",
    ":!wiremap/model.txt", ":!wiremap/evidence.txt", ":!wiremap/conventions.md",
    ":!wiremap/rule-sources.md", ":!wiremap/replay"]);
  writeFileSync(join(workspace, "changed-files.txt"), changed);
  const context = {
    base, candidate, base_sha: checkout, source_head: sourceHead, last_model_sha: previous,
    changed_files: join(workspace, "changed-files.txt"),
    trusted_hashes: Object.fromEntries(trustedFiles.map(name => [name, digest(readFileSync(join(base, "wiremap", name)))])),
  };
  writeFileSync(join(destination, "context.json"), `${JSON.stringify(context, null, 2)}\n`);
  console.log(JSON.stringify(context));
}

function verify(base, candidate) {
  assertTrusted(base, candidate);
  const binary = resolve("wiremap/.tmp/bin/wiremap");
  if (run(binary, ["--version"]).trim() !== `wiremap ${RELEASE.version}`) throw new Error("Wrong Wiremap version");
  run(binary, ["check", "--root", candidate]);
  process.stdout.write(run(binary, ["report", "--base", base, "--root", candidate]));
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [command, ...args] = process.argv.slice(2);
  switch (command) {
    case "install": console.log(await install()); break;
    case "prepare-review": prepare("review"); break;
    case "prepare-maintenance": prepare("maintenance"); break;
    case "verify":
      if (args.length !== 2) throw new Error("Usage: node wiremap/scripts/wiremap.mjs verify BASE CANDIDATE");
      verify(...args);
      break;
    default: throw new Error("Usage: node wiremap/scripts/wiremap.mjs install|prepare-review|prepare-maintenance|verify BASE CANDIDATE");
  }
}
