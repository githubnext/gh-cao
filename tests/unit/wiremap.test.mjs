import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";
import { assertTrusted } from "../../scripts/wiremap.mjs";

const binary = process.env.WIREMAP_BIN ?? resolve(".tmp/wiremap/bin/wiremap");
const native = { skip: !existsSync(binary) && process.env.WIREMAP_REQUIRED !== "1" };
const temporary = t => {
  const root = mkdtempSync(join(tmpdir(), "cao-wiremap-test-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  return root;
};
const fixture = (root, snippet = "client = connect()") => {
  mkdirSync(join(root, "wiremap"), { recursive: true });
  writeFileSync(join(root, "source.go"), "func main() {}\nclient = connect()\n");
  writeFileSync(join(root, "wiremap/model.txt"), "service app {\n  call api.example.com\n}\nexternal api.example.com outside\n");
  writeFileSync(join(root, "wiremap/evidence.txt"), `service app {\n  at source.go | func main() {}\n  call api.example.com at source.go | ${snippet}\n}\n`);
  for (const name of ["conventions.md", "rule-sources.md"]) writeFileSync(join(root, "wiremap", name), "Trusted convention\n");
};

test("upstream Wiremap validates committed CAO source anchors", native, () => {
  execFileSync(binary, ["check"], { encoding: "utf8" });
});

test("trust guard rejects introduced, removed and changed rules and conventions", t => {
  const base = temporary(t);
  const head = temporary(t);
  fixture(base);
  fixture(head);
  assert.doesNotThrow(() => assertTrusted(base, head));
  const model = readFileSync(join(head, "wiremap/model.txt"), "utf8");
  writeFileSync(join(head, "wiremap/model.txt"), `${model}\nrule no call to any external\n`);
  assert.throws(() => assertTrusted(base, head), /Architectural rules differ/);
  cpSync(join(head, "wiremap/model.txt"), join(base, "wiremap/model.txt"));
  assert.doesNotThrow(() => assertTrusted(base, head));
  writeFileSync(join(head, "wiremap/model.txt"), model);
  assert.throws(() => assertTrusted(base, head), /Architectural rules differ/);
  writeFileSync(join(head, "wiremap/model.txt"), `${model}\nrule no call from app to any external\n`);
  assert.throws(() => assertTrusted(base, head), /Architectural rules differ/);
  cpSync(join(base, "wiremap/model.txt"), join(head, "wiremap/model.txt"));
  writeFileSync(join(head, "wiremap/conventions.md"), "Untrusted replacement\n");
  assert.throws(() => assertTrusted(base, head), /conventions.md differs/);
});

test("native check rejects stale evidence and report distinguishes anchor repair from topology", native, t => {
  const base = temporary(t);
  const head = temporary(t);
  fixture(base, "oldClient = connect()");
  fixture(head);
  const stale = spawnSync(binary, ["check", "--root", base], { encoding: "utf8" });
  assert.equal(stale.status, 1);
  assert.match(`${stale.stdout}${stale.stderr}`, /oldClient/);
  execFileSync(binary, ["check", "--root", head]);
  const report = execFileSync(binary, ["report", "--base", base, "--root", head], { encoding: "utf8" });
  assert.match(report, /No architecture change/);
  assert.match(report, /Anchors moved/);
});

test("native validation retains a violating edge instead of blessing it with policy edits", native, t => {
  const root = temporary(t);
  fixture(root);
  writeFileSync(join(root, "wiremap/model.txt"),
    `${readFileSync(join(root, "wiremap/model.txt"), "utf8")}\nrule no call to any external\n`);
  const result = spawnSync(binary, ["check", "--root", root], { encoding: "utf8" });
  assert.equal(result.status, 1);
  assert.match(`${result.stdout}${result.stderr}`, /breaks.*rule no call/);
});
