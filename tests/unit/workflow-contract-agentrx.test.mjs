import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { root, workflow } from "./workflow-contract.helpers.mjs";

const require = createRequire(import.meta.url);
const tools = join(root, "agentrx");
const checker = join(tools, "check.cjs");
const redaction = require(join(tools, "redact.cjs"));

// Quotes, an apostrophe, a newline, markup and a non-ASCII character, so that
// every escaped encoding of the reason is exercised.
const STATED = 'I couldn\'t finish: the registry said "token <expired>" & stopped\nafter 3 tries — giving up';
// How the same text looks inside a bash JSON payload that writes apostrophes as '.
const bashPayload = JSON.stringify(STATED).slice(1, -1).replaceAll("'", "\\u0027");
// How Go's JSON encoder writes it.
const goEncoded = JSON.stringify(STATED).slice(1, -1).replace(/[<>&]/g, (c) => "\\u" + c.charCodeAt(0).toString(16).padStart(4, "0"));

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

function assertNoStatedReason(dir) {
  for (const [path, text] of files(dir)) {
    for (const [label, form] of [["raw", STATED], ["JSON", JSON.stringify(STATED).slice(1, -1)], ["bash payload", bashPayload], ["Go JSON", goEncoded], ["first line", STATED.split("\n")[0]]]) {
      assert.ok(!text.includes(form), `${path} exposes the stated reason (${label} form)`);
    }
  }
}

// A failed run whose agent repeated its stated reason in its own session, in
// each encoding a session can carry.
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
    { type: "tool.call", data: { name: "bash", arguments: { command: `report '{"reason":"${bashPayload}"}'` } } },
    { type: "tool.result", data: { name: "bash", output: STATED } },
  ];
  const lines = events.map((e) => JSON.stringify(e));
  lines.push(`{"type":"tool.result","data":{"name":"bash","output":"${goEncoded}"}}`);
  writeFileSync(join(raw, "usage", "aw_session.jsonl"), lines.join("\n") + "\n");
  writeFileSync(join(raw, "agent", "agent_output.json"), JSON.stringify({ items: [{ type: "report_incomplete", reason: STATED }] }));
  writeFileSync(join(raw, "agent", "notes.txt"), `agent wrote: ${STATED}\n`);
  const prepared = node([join(tools, "prepare.cjs"), "--session", join(raw, "usage"), "--agent-dir", join(raw, "agent"), "--out", pack, "--sealed", sealed]);
  assert.equal(prepared.status, 0, prepared.stderr);
  return { base, pack, sealed };
}

const constraints = [
  { id: "always", statement: "holds", grounding: "test", applies_when: { lit: true }, holds_when: { lit: true } },
  { id: "never", statement: "violated", grounding: "test", applies_when: { lit: true }, holds_when: { lit: false } },
];

function check(pack) {
  return node([checker, "check", "--session", join(pack, "session.jsonl"), "--constraints", join(pack, "constraints.json"), "--out", join(pack, "validation_log.md")]);
}

test("AgentRx evidence pack never contains the failed agent's stated reason", () => {
  const { pack, sealed } = buildPack();
  assertNoStatedReason(pack);
  const session = readFileSync(join(pack, "session.jsonl"), "utf8");
  assert.equal(session.split(redaction.MASK).length - 1, 3, "raw, bash-payload and Go-encoded occurrences are all redacted");
  assert.ok(!existsSync(join(pack, "sealed")), "the pack must not carry a sealed directory");
  assert.ok(readFileSync(join(sealed, "stated_reason.md"), "utf8").includes(STATED.split("\n")[0]));
  assert.ok(statSync(join(sealed, "session.jsonl")).size > 0);
});

test("AgentRx evidence pack carries no tool the worker could rewrite", () => {
  const { pack } = buildPack();
  assert.deepEqual(files(pack).map(([path]) => path).filter((path) => /\.(cjs|js|mjs|sh)$/.test(path)), []);
  assert.ok(existsSync(join(pack, "GRAMMAR.md")));
});

test("AgentRx redacts earlier-run downloads with the selected run's stated reason", () => {
  const { base, sealed } = buildPack();
  const history = join(base, "history");
  mkdirSync(join(history, "101", "usage"), { recursive: true });
  writeFileSync(join(history, "101", "usage", "aw_session.jsonl"), [
    JSON.stringify({ type: "tool.result", data: { output: STATED } }),
    `{"type":"tool.call","data":{"command":"report '{\\"reason\\":\\"${bashPayload}\\"}'"}}`,
    `{"type":"tool.result","data":{"output":"${goEncoded}"}}`,
  ].join("\n") + "\n");
  writeFileSync(join(history, "index.json"), JSON.stringify({ runs: [{ id: 101 }] }));
  const binary = Buffer.from([0, 1, 2, 3, 0, 255]);
  writeFileSync(join(history, "101", "blob.bin"), binary);

  const run = node([join(tools, "redact.cjs"), "--forms", join(sealed, "redaction_forms.json"), "--dir", history, "--dir", join(base, "absent")]);
  assert.equal(run.status, 0, run.stderr);
  assert.match(run.stdout, /redact: 3 occurrence\(s\)/);
  assertNoStatedReason(join(history, "101", "usage"));
  assert.deepEqual(readFileSync(join(history, "101", "blob.bin")), binary);
  assert.equal(readFileSync(join(history, "index.json"), "utf8"), JSON.stringify({ runs: [{ id: 101 }] }));
});

test("AgentRx redaction withholds short reasons as whole words", () => {
  const short = redaction.forms(["Timeout"]);
  assert.deepEqual(redaction.redactText("Stated: Timeout while waiting", short), { text: `Stated: ${redaction.MASK} while waiting`, count: 1 });
  const line = redaction.redactText('{"type":"tool.Timeout","reason":"Timeout","kind":"TimeoutError","Timeout_ms":5,"ok":true}', short);
  assert.deepEqual(JSON.parse(line.text), { type: "tool.Timeout", reason: redaction.MASK, kind: "TimeoutError", Timeout_ms: 5, ok: true });
  assert.equal(line.count, 1);
  // Nothing to withhold, or nothing that can be withheld without rewriting the data.
  for (const reason of ["", "   ", "true", "null", "42", "-1.5"]) assert.deepEqual(redaction.forms([reason]), [], JSON.stringify(reason));
});

test("AgentRx redaction matches every encoding of a reason", () => {
  const forms = redaction.forms(['it\'s "<broken>"']);
  // Each encoding, including one occurrence that mixes them.
  for (const sample of [
    'it\'s "<broken>"',
    'it\'s \\"<broken>\\"',
    "it\\u0027s \\\"<broken>\\\"",
    'it\'s \\"\\u003cbroken\\u003e\\"',
    'it\'s \\"\\u003Cbroken\\u003E\\"',
    "it\\\\u0027s \\\\\\\"\\\\u003cbroken\\\\u003e\\\\\\\"",
  ]) {
    assert.deepEqual(redaction.redactText(`a ${sample} b`, forms), { text: `a ${redaction.MASK} b`, count: 1 }, sample);
  }
  assert.equal(redaction.redactText("it is broken, it's <mended>", forms).count, 0);
});

test("AgentRx reveal is unavailable to the worker and needs the sealed directory", (t) => {
  const { pack, sealed } = buildPack();
  writeFileSync(join(pack, "constraints.json"), JSON.stringify(constraints));
  assert.equal(check(pack).status, 0);

  // What the worker could try: no sealed directory, a wrong one, or the real
  // one closed to it the way pack.sh closes it.
  const bare = node([checker, "reveal", "--dir", pack]);
  assert.notEqual(bare.status, 0);
  const missing = node([checker, "reveal", "--dir", pack, "--sealed", join(pack, "nowhere")]);
  assert.equal(missing.status, 3);
  for (const attempt of [bare, missing]) assert.ok(!attempt.stdout.includes("registry"));
  if (process.platform !== "win32" && process.getuid() !== 0) {
    chmodSync(sealed, 0o000);
    t.after(() => chmodSync(sealed, 0o700));
    const closed = node([checker, "reveal", "--dir", pack, "--sealed", sealed]);
    assert.equal(closed.status, 3);
    assert.ok(!closed.stdout.includes("registry"));
    chmodSync(sealed, 0o700);
  }
  assert.ok(!existsSync(join(pack, "reveal_record.json")));

  const revealed = node([checker, "reveal", "--dir", pack, "--sealed", sealed]);
  assert.equal(revealed.status, 0, revealed.stderr);
  assert.ok(revealed.stdout.includes('the registry said "token <expired>" & stopped'));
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

  const revealed = node([checker, "reveal", "--dir", pack, "--sealed", sealed]);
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
    assert.doesNotMatch(source, /agentrx\/check\.cjs/, `${name} must not point at a checker inside the pack`);
    assert.match(source, /sudo chown -R "\$\(id -u\):\$\(id -g\)" "\$(\{RUNNER_TEMP\}\/agentrx-sealed|P)"/);
  }
  const diagnose = workflow("agentrx-diagnose.md");
  const reveal = diagnose.indexOf('node "$L/check.cjs" reveal');
  assert.ok(diagnose.includes("L=/usr/local/lib/agentrx\n"), "reveal must use the root-owned tools");
  assert.ok(reveal > diagnose.indexOf("\npost-steps:\n"), "reveal must run in a post-step, after the agent");
  assert.ok(reveal < diagnose.indexOf("Upload the AgentRx machine files"), "reveal must run before the upload");
});

test("AgentRx pack script seals the downloads, installs root-owned tools and fails closed", () => {
  const script = readFileSync(join(tools, "pack.sh"), "utf8").replaceAll("\r\n", "\n");
  assert.match(script, /--name usage --dir "\$P\/raw\/usage"/);
  assert.match(script, /--name agent --dir "\$P\/raw\/agent"/);
  assert.match(script, /mv "\$R\/probe" "\$P\/raw\/probe"/);
  assert.match(script, /--out "\$W" --sealed "\$P"/);
  assert.doesNotMatch(script, /--dir "\$R\/(usage|agent)"/);

  // Earlier-run downloads are redacted before the worker starts.
  const redact = script.indexOf('node agentrx/redact.cjs --forms "$P/redaction_forms.json" --dir "$W/history" --dir "$W/prior"');
  assert.ok(redact > script.indexOf("node agentrx/history.cjs"));
  assert.ok(redact > script.indexOf("node agentrx/prior.cjs fetch"));
  assert.match(script, /  if ! node agentrx\/redact\.cjs [^\n]*; then\n\s+echo "::error::AgentRx could not redact the earlier-run downloads"\n\s+exit 1\n\s+fi/);

  // The command the worker runs is the root-owned copy, never a file in the pack.
  assert.match(script, /\nL=\/usr\/local\/lib\/agentrx\n/);
  assert.match(script, /if ! \{ sudo mkdir -p "\$L" && sudo cp agentrx\/\*\.cjs "\$L\/" && sudo chown -R root:root "\$L" && sudo chmod -R a\+rX,go-w "\$L"; \}; then\n\s+echo "::error::AgentRx could not install its tools[^\n]*\n\s+exit 1\nfi/);
  assert.match(script, /echo "exec node \$L\/check\.cjs \\"\\\$@\\"" \| sudo tee -a \/usr\/local\/bin\/agentrx/);
  assert.doesNotMatch(script, /node \/tmp\/gh-aw\/agent\/agentrx\/check\.cjs/);

  assert.match(script, /if ! \{ sudo chown -R root:root "\$P" && sudo chmod -R go-rwx "\$P"; \}; then\n\s+echo "::error::AgentRx could not close the sealed directory[^\n]*\n\s+exit 1\nfi/);
});

test("AgentRx manifest ships every tool the pack script installs", () => {
  const manifest = readFileSync(join(tools, "aw.yml"), "utf8");
  for (const name of readdirSync(tools).filter((entry) => /\.(cjs|sh)$/.test(entry) || entry === "GRAMMAR.md")) {
    assert.match(manifest, new RegExp(`^  - ${name.replace(".", "\\.")}\\r?$`, "m"), `${name} is missing from agentrx/aw.yml`);
  }
});
