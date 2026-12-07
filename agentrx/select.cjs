'use strict';
/**
 * Run selection for the AgentRx CAO workers. Deterministic: the model never
 * chooses which run is analysed.
 *
 *   node agentrx/select.cjs --repo OWNER/REPO --kind diagnose|cost \
 *        --out-repo OWNER/REPO --dir DIR [--days 7] [--probe 10] [--scan 60]
 *
 * Candidates: completed agentic-workflow runs (compiled .lock.yml) of --repo in
 * the last --days days, excluding AgentRx's own workflows.
 * Already analysed: an issue in --out-repo with the kind's label whose body
 * links the run (".../actions/runs/<id>").
 *
 *   diagnose: newest failed run (failure, timed_out, startup_failure) not yet diagnosed.
 *   cost:     among the newest runs of ANY conclusion not yet cost-analysed, take
 *             up to --probe that carry a `usage` artifact (checking at most --scan),
 *             download each one, sum firewall.token_usage.aic,
 *             and pick the most expensive. Runs without usable usage evidence are
 *             recorded as unavailable, never as zero.
 *
 * Writes DIR/selection.json and DIR/run_id.txt ("none" when nothing qualifies).
 */
const fs = require('fs');
const path = require('path');
const { execFileSync } = require('child_process');

const argv = process.argv;
const arg = (n, d) => { const i = argv.indexOf('--' + n); return i > 0 ? argv[i + 1] : d; };
const repo = arg('repo'), kind = arg('kind'), outRepo = arg('out-repo'), dir = arg('dir');
const days = Number(arg('days', '7')), probe = Number(arg('probe', '10'));
if (!repo || !outRepo || !dir || !['diagnose', 'cost'].includes(kind)) {
  console.error('usage: select.cjs --repo R --kind diagnose|cost --out-repo R --dir DIR [--days 7] [--probe 10]');
  process.exit(2);
}
fs.mkdirSync(dir, { recursive: true });

// GH_TOKEN reads the target repository; GH_TOKEN_OUT (when set) reads the
// output repository's issues, which may need a different credential.
const gh = (args, token) => execFileSync('gh', args, { encoding: 'utf8', maxBuffer: 256 * 1024 * 1024,
  env: token ? { ...process.env, GH_TOKEN: token } : process.env });
const LABEL = { diagnose: 'agentrx:diagnose', cost: 'agentrx:cost' }[kind];
const FAILED = new Set(['failure', 'timed_out', 'startup_failure']);
const since = new Date(Date.now() - days * 864e5).toISOString().slice(0, 10);

const sel = { kind, repo, out_repo: outRepo, window: { days, since }, candidates: 0,
              already_analysed: 0, probed: [], chosen: null, reason: null };
const finish = () => {
  fs.writeFileSync(path.join(dir, 'selection.json'), JSON.stringify(sel, null, 2));
  fs.writeFileSync(path.join(dir, 'run_id.txt'), sel.chosen ? String(sel.chosen.id) : 'none');
  console.log(JSON.stringify({ chosen: sel.chosen, reason: sel.reason }));
};

// 1. Candidate runs.
let runs;
try {
  const raw = gh(['api', '--paginate',
    `repos/${repo}/actions/runs?status=completed&per_page=100&created=>=${since}`,
    '--jq', '.workflow_runs[] | {id, path, name, conclusion, created_at, html_url}']);
  runs = raw.split('\n').filter(Boolean).map((l) => JSON.parse(l));
} catch (e) {
  sel.reason = 'run discovery unavailable: ' + String(e.stderr || e.message).slice(0, 300);
  finish(); process.exit(0);
}
runs = runs.filter((r) => /\.lock\.yml$/.test(r.path || '') && !/agentrx/i.test(r.path || ''))
           .sort((a, b) => b.created_at.localeCompare(a.created_at));
sel.candidates = runs.length;

// 2. Runs already analysed by this kind.
const done = new Set();
const seenNames = new Set();   // workflows that already have an issue of this kind
try {
  const bodies = JSON.parse(gh(['issue', 'list', '-R', outRepo, '--label', LABEL, '--state', 'all',
                                '--limit', '1000', '--json', 'body,title'], process.env.GH_TOKEN_OUT));
  for (const { body, title } of bodies) {
    for (const m of String(body).matchAll(/actions\/runs\/(\d+)/g)) done.add(m[1]);
    // "[agentrx:diagnose] <workflow name>: ..." or "[agentrx:cost] <workflow name>: ..."
    const t = String(title).match(/^\[agentrx:(?:diagnose|cost)\] (.+?): /);
    if (t) seenNames.add(t[1]);
  }
} catch (e) {
  // A missing label means nothing has been analysed yet; anything else is a gap.
  if (!/not found|could not find/i.test(String(e.stderr || ''))) {
    sel.reason = 'analysed-run lookup unavailable: ' + String(e.stderr || e.message).slice(0, 300);
    finish(); process.exit(0);
  }
}
const unranked = runs.filter((r) => !done.has(String(r.id)));
sel.already_analysed = runs.length - unranked.length;
// Spread across workflows: runs of workflows with no issue of this kind yet come
// first (newest first), then the rest (newest first). Deterministic.
const fresh = [...unranked.filter((r) => !seenNames.has(r.name)),
               ...unranked.filter((r) => seenNames.has(r.name))];
sel.workflows_already_analysed = seenNames.size;
sel.runs_of_new_workflows = unranked.filter((r) => !seenNames.has(r.name)).length;

// 3. Choose.
if (kind === 'diagnose') {
  // Only runs whose agent actually acted have a trajectory to diagnose: their session
  // log has at least one tool call. (An `agent` artifact is not enough: it is uploaded
  // even when a pre-agent step failed.) Failures before the agent acted are recorded
  // as skipped with that reason, never silently dropped.
  const scan = Number(arg('scan', '15'));
  sel.skipped = [];
  for (const x of fresh.filter((y) => FAILED.has(y.conclusion)).slice(0, scan)) {
    const d = path.join(dir, 'probe', String(x.id));
    try { gh(['run', 'download', String(x.id), '--repo', repo, '--name', 'usage', '--dir', d]); } catch {}
    const findIn = (q) => { for (const e of fs.readdirSync(q, { withFileTypes: true })) { const z = path.join(q, e.name); if (e.isDirectory()) { const r = findIn(z); if (r) return r; } else if (e.name === 'aw_session.jsonl') return z; } return null; };
    const f = fs.existsSync(d) ? findIn(d) : null;
    if (!f) { sel.skipped.push({ id: x.id, name: x.name, reason: 'no session log (agent never ran, or the log expired)' }); continue; }
    const tools = fs.readFileSync(f, 'utf8').split('\n').filter((l) => l.includes('"tool.execution_start"')).length;
    if (tools > 0) {
      sel.chosen = x;
      sel.reason = 'newest failed agentic run not yet diagnosed whose agent ran'
        + (sel.skipped.length ? ` (${sel.skipped.length} newer failure(s) skipped: see skipped)` : '');
      break;
    }
    sel.skipped.push({ id: x.id, name: x.name, reason: 'agent made no tool calls (the run failed before the agent acted)' });
  }
  if (!sel.chosen) sel.reason = `no undiagnosed failed agentic run whose agent ran in the window (${sel.skipped.length} failure(s) checked)`;
  finish(); process.exit(0);
}

const aicOf = (sessionFile) => {
  let total = 0, n = 0;
  for (const line of fs.readFileSync(sessionFile, 'utf8').split('\n')) {
    if (!line.includes('firewall.token_usage')) continue;
    try {
      const e = JSON.parse(line);
      if (e.type === 'firewall.token_usage' && typeof e.data?.aic === 'number') { total += e.data.aic; n++; }
    } catch {}
  }
  return n ? Math.round(total * 1e6) / 1e6 : null;
};
const find = (d, name) => {
  for (const f of fs.readdirSync(d, { withFileTypes: true })) {
    const p = path.join(d, f.name);
    if (f.isDirectory()) { const r = find(p, name); if (r) return r; }
    else if (f.name === name) return p;
  }
  return null;
};
// Only runs whose agent actually ran carry a `usage` artifact. Check the
// artifact list (cheap) for up to `scan` runs, and download at most `probe`.
const scan = Number(arg('scan', '60'));
const withUsage = [];
let scanned = 0;
for (const r of fresh.slice(0, scan)) {
  if (withUsage.length >= probe) break;
  scanned++;
  try {
    const names = gh(['api', `repos/${repo}/actions/runs/${r.id}/artifacts`, '--jq', '.artifacts[] | select(.expired == false) | .name']);
    const list = names.split(String.fromCharCode(10)).map((x) => x.trim());
    // `usage` alone is written even when the agent never ran; `agent` means it did.
    if (list.includes("usage") && list.includes("agent")) withUsage.push(r);
  } catch {}
}
sel.scanned = scanned;
for (const r of withUsage) {
  const d = path.join(dir, 'probe', String(r.id));
  fs.mkdirSync(d, { recursive: true });
  let aic = null, note = null;
  try {
    gh(['run', 'download', String(r.id), '--repo', repo, '--name', 'usage', '--dir', d]);
    const s = find(d, 'aw_session.jsonl');
    if (s) { aic = aicOf(s); if (aic === null) note = 'session has no priced requests'; }
    else note = 'usage artifact has no aw_session.jsonl';
  } catch (e) { note = 'usage artifact unavailable'; }
  sel.probed.push({ id: r.id, name: r.name, conclusion: r.conclusion, created_at: r.created_at, aic, note });
}
const allPriced = sel.probed.filter((p) => p.aic !== null).sort((a, b) => b.aic - a.aic);
// Prefer workflows not yet cost-analysed; fall back to the rest.
const newPriced = allPriced.filter((p) => !seenNames.has(p.name));
const priced = newPriced.length ? newPriced : allPriced;
if (priced.length) {
  const top = priced[0];
  sel.chosen = { ...runs.find((x) => x.id === top.id), aic: top.aic };
  sel.reason = `most expensive of ${priced.length} priced run(s)${newPriced.length ? ' of workflows not yet cost-analysed' : ''}: from the ${sel.probed.length} newest not yet cost-analysed that carry usage evidence (${sel.scanned} scanned)`;
} else {
  sel.reason = sel.probed.length ? 'no probed run had usable cost evidence' : 'no agentic run in the window left to cost-analyse';
}
finish();
