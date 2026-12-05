import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { performance } from "node:perf_hooks";

const cases = JSON.parse(readFileSync("wiremap/replay/cases.json", "utf8"));
if (cases.repository !== "githubnext/gh-cao") throw new Error("Replay is CAO-only");
const binary = process.env.WIREMAP_BIN ?? resolve(".tmp/wiremap/bin/wiremap");
const temporary = mkdtempSync(join(tmpdir(), "cao-wiremap-replay-"));
const output = resolve(process.argv[2] ?? ".tmp/wiremap/replay.json");
const run = (command, args) => execFileSync(command, args, { encoding: "utf8", maxBuffer: 16 * 1024 * 1024 });
const results = [];
try {
  for (const scenario of cases.cases) {
    const started = performance.now();
    const roots = {};
    const sources = [];
    let nativeMilliseconds = 0;
    for (const revision of ["base", "head"]) {
      const sha = scenario[revision];
      if (!/^[a-f0-9]{40}$/.test(sha)) throw new Error("Replay requires immutable SHAs");
      const root = join(temporary, `${scenario.number}-${revision}`);
      roots[revision] = root;
      mkdirSync(join(root, "wiremap"), { recursive: true });
      for (const path of scenario.files) {
        if (revision === "base" && scenario.baseAbsent?.includes(path)) continue;
        if (!/^[A-Za-z0-9_./-]+$/.test(path) || path.split("/").includes("..")) throw new Error("Invalid source path");
        const response = JSON.parse(run("gh", ["api", `repos/${cases.repository}/contents/${path}?ref=${sha}`]));
        if (response.type !== "file" || response.encoding !== "base64") throw new Error("Expected a regular source file");
        const content = Buffer.from(response.content, "base64");
        mkdirSync(dirname(join(root, path)), { recursive: true });
        writeFileSync(join(root, path), content);
        sources.push({ revision, path, sha256: createHash("sha256").update(content).digest("hex") });
      }
      const fixture = revision === "base" ? scenario.before : scenario.after ?? scenario.before;
      writeFileSync(join(root, "wiremap/model.txt"), fixture.model);
      writeFileSync(join(root, "wiremap/evidence.txt"), fixture.evidence);
      const nativeStarted = performance.now();
      run(binary, ["fmt", "--root", root]);
      run(binary, ["check", "--root", root]);
      nativeMilliseconds += performance.now() - nativeStarted;
    }
    const nativeStarted = performance.now();
    const report = run(binary, ["report", "--base", roots.base, "--root", roots.head]);
    nativeMilliseconds += performance.now() - nativeStarted;
    results.push({
      number: scenario.number, base: scenario.base, head: scenario.head,
      author_labeled_meaningful: scenario.meaningful,
      native_graph_change: !report.includes("No architecture change."),
      source_reads: sources.length, sources, report,
      native_duration_ms: Math.round(nativeMilliseconds),
      total_duration_ms: Math.round(performance.now() - started),
      ai_credits: null, reviewer_noise: null, agent_review_executed: false,
    });
  }
  mkdirSync(dirname(output), { recursive: true });
  writeFileSync(output, `${JSON.stringify({
    method: cases.method, wiremap_version: run(binary, ["--version"]).trim(),
    cases_sha256: createHash("sha256").update(readFileSync("wiremap/replay/cases.json")).digest("hex"),
    results,
  }, null, 2)}\n`);
  console.log(output);
} finally {
  rmSync(temporary, { recursive: true, force: true });
}
