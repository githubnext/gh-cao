import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { root, workflow } from "./workflow-contract.helpers.mjs";

const tools = join(root, "agentrx");
const STATED = "I could not finish because the deploy token was rejected by the registry";

function node(args) {
  return spawnSync(process.execPath, args, { encoding: "utf8" });
}

// Every file under dir, as [path, text].
function files(dir) {
  const out = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...files(path));
    else out.push([path, readFileSync(path, "utf8")]);
  }
  return out;
}

// A failed run whose agent repeated its stated reason in its own session.
function buildPack() {
  const base = mkdtempSync(join(tmpdir(), "agentrx-test-"));
  const raw = join(base, "raw");
  const pack = join(base, "pack");
  const sealed = join(base, "sealed");
  mkdirSync(join(raw, "usage"), { recursive: true });
  mkdirSync(join(raw, "agent"), { recursive: true });
  const events = [
    { type: "session.format", data: { version: 1 } },
    { type: "workflow.info", data: { workflow: "demo", engineId: "copilot", model: "m", sha: "abc" } },
    { type: "tool.call", data: { name: "bash", arguments: { command: "deploy" } } },
    { type: "tool.result", data: { name: "bash", output: STATED } },
  ];
  writeFileSync(join(raw, "usage", "aw_session.jsonl"), events.map((e) => JSON.stringify(e)).join("\n") + "\n");
  writeFileSync(join(raw, "agent", "agent_output.json"), JSON.stringify({ items: [{ type: "report_incomplete", reason: STATED }] }));
  writeFileSync(join(raw, "agent", "notes.txt"), `agent wrote: ${STATED}\n`);
  const prepared = node([join(tools, "prepare.cjs"), "--session", join(raw, "usage"), "--agent-dir", join(raw, "agent"), "--out", pack, "--sealed", sealed]);
  assert.equal(prepared.status, 0, prepared.stderr);
  return { pack, sealed };
}

const constraints = [
  { id: "always", statement: "holds", grounding: "test", applies_when: { lit: true }, holds_when: { lit: true } },
  { id: "never", statement: "violated", grounding: "test", applies_when: { lit: true }, holds_when: { lit: false } },
];

function check(pack) {
  return node([join(pack, "check.cjs"), "check", "--session", join(pack, "session.jsonl"), "--constraints", join(pack, "constraints.json"), "--out", join(pack, "validation_log.md")]);
}

test("AgentRx evidence pack never contains the failed agent's stated reason", () => {
  const { pack, sealed } = buildPack();
  for (const [path, text] of files(pack)) {
    assert.ok(!text.includes(STATED), `${path} exposes the stated reason`);
  }
  assert.ok(!existsSync(join(pack, "sealed")), "the pack must not carry a sealed directory");
  assert.match(readFileSync(join(pack, "session.jsonl"), "utf8"), /REDACTED: stated reason withheld/);
  assert.ok(readFileSync(join(sealed, "stated_reason.md"), "utf8").includes(STATED));
  assert.ok(statSync(join(sealed, "session.jsonl")).size > 0);
});

test("AgentRx reveal is unavailable to the worker and needs the sealed directory", () => {
  const { pack, sealed } = buildPack();
  writeFileSync(join(pack, "constraints.json"), JSON.stringify(constraints));
  assert.equal(check(pack).status, 0);

  // What the worker could try: no sealed directory, or one it cannot read.
  const bare = node([join(pack, "check.cjs"), "reveal", "--dir", pack]);
  assert.notEqual(bare.status, 0);
  assert.ok(!bare.stdout.includes(STATED));
  const unreadable = node([join(pack, "check.cjs"), "reveal", "--dir", pack, "--sealed", join(pack, "nowhere")]);
  assert.equal(unreadable.status, 3);
  assert.ok(!unreadable.stdout.includes(STATED));
  assert.ok(!existsSync(join(pack, "reveal_record.json")));

  const revealed = node([join(pack, "check.cjs"), "reveal", "--dir", pack, "--sealed", sealed]);
  assert.equal(revealed.status, 0, revealed.stderr);
  assert.ok(revealed.stdout.includes(STATED));
  const record = JSON.parse(readFileSync(join(pack, "reveal_record.json"), "utf8"));
  assert.equal(record.revealed_after, "agent");
  assert.equal(record.critical_step.constraint, "never");
  assert.equal(record.agent_log_matches, true);
  assert.deepEqual(JSON.parse(readFileSync(join(pack, "constraints.frozen.json"), "utf8")), constraints);
});

test("AgentRx reveal recomputes the answer and ignores what the worker wrote", () => {
  const { pack, sealed } = buildPack();
  writeFileSync(join(pack, "constraints.json"), JSON.stringify(constraints));
  assert.equal(check(pack).status, 0);

  // A worker that rewrites its own log, history and session copy changes nothing.
  const log = JSON.parse(readFileSync(join(pack, "validation_log.json"), "utf8"));
  log.critical_step = null;
  writeFileSync(join(pack, "validation_log.json"), JSON.stringify(log));
  writeFileSync(join(pack, "check_history.json"), JSON.stringify({ versions: [], frozen: { version: 9, critical_step: null } }));
  writeFileSync(join(pack, "session.jsonl"), "");

  const revealed = node([join(pack, "check.cjs"), "reveal", "--dir", pack, "--sealed", sealed]);
  assert.equal(revealed.status, 0, revealed.stderr);
  const record = JSON.parse(readFileSync(join(pack, "reveal_record.json"), "utf8"));
  assert.equal(record.critical_step.constraint, "never");
  assert.equal(record.agent_log_matches, false);
  assert.match(revealed.stdout, /does not match/);
  const frozen = JSON.parse(readFileSync(join(pack, "validation_log.frozen.json"), "utf8"));
  assert.equal(frozen.critical_step.constraint, "never");
});

test("AgentRx check has no freeze state a worker could reopen", () => {
  const { pack } = buildPack();
  writeFileSync(join(pack, "constraints.json"), JSON.stringify(constraints));
  writeFileSync(join(pack, "check_history.json"), JSON.stringify({ versions: [], frozen: { version: 1, fingerprint: "x", critical_step: null, failures: [] } }));
  assert.equal(check(pack).status, 0);
  const log = JSON.parse(readFileSync(join(pack, "validation_log.json"), "utf8"));
  assert.equal(log.critical_step.constraint, "never");
  assert.equal(log.freeze, undefined);
  assert.deepEqual(log.version, { this_version: 1, versions_checked: 1 });
});

test("AgentRx workers have a read-only shell without reveal", () => {
  const allowed = {
    "agentrx-diagnose": ["check", "grader", "prior", "recur"],
    "agentrx-cost": ["check", "grader", "prior", "recur", "vocab", "waste"],
  };
  for (const [name, subcommands] of Object.entries(allowed)) {
    const source = workflow(`${name}.md`);
    const section = source.slice(source.indexOf("\n  bash:\n"), source.indexOf("\nsteps:\n"));
    const entries = [...section.matchAll(/^\s+- "([^"]+)"\s*$/gm)].map((match) => match[1]);
    assert.deepEqual(
      entries,
      ["cat *", "head *", "tail *", "grep *", "jq *", "wc *", "ls *", ...subcommands.map((s) => `agentrx ${s} *`)],
      `${name} bash allowlist`,
    );
    assert.doesNotMatch(source, /agentrx reveal/, `${name} must not tell the worker to reveal`);
    assert.match(source, /sudo chown -R "\$\(id -u\):\$\(id -g\)" "\$(\{RUNNER_TEMP\}\/agentrx-sealed|P)"/);
  }
  const diagnose = workflow("agentrx-diagnose.md");
  const reveal = diagnose.indexOf('node "$P/tools/check.cjs" reveal');
  assert.ok(reveal > diagnose.indexOf("\npost-steps:\n"), "reveal must run in a post-step, after the agent");
  assert.ok(reveal < diagnose.indexOf("Upload the AgentRx machine files"), "reveal must run before the upload");
});

test("AgentRx pack script seals the raw downloads and fails closed", () => {
  const script = readFileSync(join(tools, "pack.sh"), "utf8");
  assert.match(script, /--name usage --dir "\$P\/raw\/usage"/);
  assert.match(script, /--name agent --dir "\$P\/raw\/agent"/);
  assert.match(script, /mv "\$R\/probe" "\$P\/raw\/probe"/);
  assert.match(script, /--out "\$W" --sealed "\$P"/);
  assert.match(script, /sudo chown -R root:root "\$P" && sudo chmod -R go-rwx "\$P"/);
  assert.match(script, /could not close the sealed directory[^\n]*\n\s+exit 1/);
  assert.doesNotMatch(script, /--dir "\$R\/(usage|agent)"/);
});
