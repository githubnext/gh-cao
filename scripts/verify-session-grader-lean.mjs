import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
const lean = process.env.GH_AW_GRADER_LEAN_BIN || "lean";
const revision = "3b9d4f9dd603610638d3d8f49926a7ec59c67c5b";
const ids = ["execution-step-count", "execution-duration", "working-set-rebuild-factor", "context-growth", "artifact-production"];
// Independently specified model inputs for TestGraderReplayEvidence raw sessions.
// In particular, "measured" includes a superseded usage.report and a failed
// authoritative receipt suppressing the earlier unconfirmed create_issue.
const usage = (input, output, duration) => ({ input, output, duration });
const evidence = {
  measured: { usage: [usage(100, 20, 0.5), usage(200, 30, 1.25)], fallbackDurations: [10.5], artifacts: [false, false, true, true] },
  "no-inputs": {},
  "usage-only-zero": { usage: [usage(0, 0, 2.5)] },
  "invalid-proxy-valid-report": { usage: [usage(null, null, null)] },
  "rounded-wide-input": { usage: [usage(Number.MAX_SAFE_INTEGER, 0, 1), usage(2, 0, 2)] },
  "unsafe-duration-fallback": { usage: [usage(1, 1, Number.MAX_SAFE_INTEGER), usage(1, 1, 1)], fallbackDurations: [3.75] },
  "invalid-measurements-fallback": { usage: [usage(1.5, null, null)], fallbackDurations: [3.75] },
  "partial-usage": { usage: [usage(100, 20, 0.5), usage(null, 1, 1.25)] },
  "valid-input-missing-output": { usage: [usage(100, null, 0.25)] },
  "zero-first-valid-later": { usage: [usage(0, 0, 0), usage(1, 1, 0.25)] },
  "combined-large-first": { usage: [usage(Number.MAX_SAFE_INTEGER, Number.MAX_SAFE_INTEGER, 0.125)] },
  "finite-duration-overflow": { usage: [usage(1, 1, 1e308), usage(1, 1, 1e308)] },
  "duration-sequential-rounding": { usage: [usage(1, 1, 9007199254740990), ...Array(4).fill(usage(1, 1, 0.25))] },
};

const dir = mkdtempSync(join(tmpdir(), "cao-grader-lean-"));
try {
  assert.match(execFileSync(lean, ["--version"], { encoding: "utf8" }), /version 4\.24\.0,/);
  for (const [file, digest] of [
    ["Graders.lean", "67b230d0383e6dc5792117bd5b5a4f5d601cf8b31a123e0f713497516ce9fc7b"],
    ["Audit.lean", "d7eb4f2cdc62a3e764dcf3d9aec3b4c85584f45b1b3bcbaa2617c19f283f6721"],
  ]) {
    const bytes = execFileSync("curl", ["-fsSL", "--proto", "=https", "--max-time", "30",
      `https://raw.githubusercontent.com/github/gh-aw/${revision}/specs/graders/lean/${file}`]);
    assert.equal(createHash("sha256").update(bytes).digest("hex"), digest, file);
    writeFileSync(join(dir, file), bytes);
  }
  const options = { cwd: dir, env: { ...process.env, LEAN_PATH: dir }, encoding: "utf8" };
  const proofs = ["RecurrenceBudget", "SessionGraderAggregates", "SessionDuration", "SessionTokenGraders"];
  for (const name of [...proofs, "SessionGraderAudit"]) {
    writeFileSync(join(dir, `${name}.lean`), readFileSync(join(root, `specs/lean/${name}.lean`)));
  }
  for (const args of [["-o", "Graders.olean", "Graders.lean"], ["Audit.lean"],
    ...proofs.map(name => ["-o", `${name}.olean`, `${name}.lean`]), ["SessionGraderAudit.lean"]]) {
    execFileSync(lean, ["-DwarningAsError=true", ...args], { ...options, stdio: "inherit" });
  }
  const cases = Object.values(evidence).flatMap(input => ids.map(id => ({ id, evidence: input })));
  const oracle = JSON.parse(execFileSync(lean, ["--run", "Graders.lean"], { ...options, input: JSON.stringify(cases) }));
  assert.equal(oracle.length, cases.length);

  const names = Object.keys(evidence);
  execFileSync("go", ["-C", "server", "test", "./internal/sessionarchive", "-count=1", "-run",
    `^TestGraderReplayEvidence$/^(${names.join("|")})$`], {
    cwd: root, stdio: "inherit", env: { ...process.env, CAO_SESSION_ARCHIVE_GRADER_REPLAY_DIR: dir, CAO_SESSION_ARCHIVE_REQUIRE_DUCKDB: "1" },
  });
  const replay = JSON.parse(readFileSync(join(dir, "evidence.json"), "utf8"));
  assert.deepEqual(replay.map(row => row.name).sort(), [...names].sort());
  let i = 0;
  for (const name of names) {
    const { queries } = replay.find(row => row.name === name);
    for (const id of ids) {
      const expected = oracle[i++];
      assert.equal(expected.id, id);
      const { rows } = queries.find(query => query.id === id).fullResult;
      const matching = rows.filter(row => row.RunId === "123");
      assert.equal(matching.length, 1, `${name}/${id}`);
      const { value, availability } = matching[0];
      assert.equal(value, expected.value, `${name}/${id} value`);
      assert.equal(availability, expected.status === "unavailable" ? "unavailable" : "measured", `${name}/${id} availability`);
    }
  }
  console.log(`${i} DuckDB query results matched the audited Lean model at ${revision}`);
} finally {
  rmSync(dir, { recursive: true, force: true });
}
