'use strict';
/**
 * Earlier findings: re-check the constraints of earlier AgentRx issues about the
 * same workflow against the run being analysed. Deterministic.
 *
 * Fetch (pre-step, needs read access to the control repository):
 *   node agentrx/prior.cjs fetch --out-repo OWNER/REPO --name "<workflow name>" --dir DIR [--max 5]
 *     Finds issues labelled `agentrx` whose title is "[agentrx:diagnose] <name>: ..." or
 *     "[agentrx:cost] <name>: ...", newest first. For each, reads the gh-aw footer
 *     (<!-- gh-aw-execution: {...} -->) for the repository and run that produced it,
 *     and downloads that run's `agentrx-files` artifact into DIR/<issue number>/.
 *     DIR must not exist yet; nothing is ever deleted. Writes DIR/index.json.
 *
 * Check (offline, in the agent):
 *   agentrx prior --session <session.jsonl> --prior DIR [--source workflow_source.md] [--out prior.md]
 *     For each earlier issue, the constraints it found violated are checked on
 *     this run: violated again / held / not applicable / uncheckable. Constraints
 *     that quote a clause of the workflow source are marked with whether the
 *     clause is in this run's source. Issues whose files are unavailable are
 *     listed as such, never as resolved.
 */
const fs = require('fs');
const path = require('path');

const findFile = (d, name) => {
  if (!fs.existsSync(d)) return null;
  for (const e of fs.readdirSync(d, { withFileTypes: true })) {
    const q = path.join(d, e.name);
    if (e.isDirectory()) { const r = findFile(q, name); if (r) return r; }
    else if (e.name === name) return q;
  }
  return null;
};

// Download the agentrx-files artifact of the run that produced an earlier issue,
// and read the constraints it checked and the ids it found violated.
// `gh(args, token)` runs the gh CLI. `d` must not exist yet.
function findings(body, d, gh) {
  const row = { producer: null, constraints: null, violated: null, note: null };
  const foot = String(body).match(/<!--\s*gh-aw-execution:\s*(\{.*?\})\s*-->/s);
  if (foot) { try { const j = JSON.parse(foot[1]); row.producer = { repo: j.repository, run: String(j.run_id) }; } catch {} }
  if (!row.producer) { row.note = 'issue has no gh-aw execution footer'; return row; }
  let ok = false;
  for (const tok of [process.env.GH_TOKEN_OUT, undefined]) {
    try { gh(['run', 'download', row.producer.run, '--repo', row.producer.repo, '--name', 'agentrx-files', '--dir', d], tok); ok = true; break; } catch {}
  }
  if (!ok) { row.note = `agentrx-files of ${row.producer.repo} run ${row.producer.run} unavailable (expired or not readable)`; return row; }
  row.constraints = findFile(d, 'constraints.frozen.json') || findFile(d, 'constraints.json');
  // Prefer the log recomputed after the worker finished over the worker's own.
  const v = findFile(d, 'validation_log.frozen.json') || findFile(d, 'validation_log.json');
  if (v) {
    try {
      const log = JSON.parse(fs.readFileSync(v, 'utf8'));
      row.violated = (log.results || []).filter((x) => (x.violation_intervals || []).length).map((x) => x.id);
    } catch {}
  }
  if (!row.constraints) row.note = 'no constraints file in the artifact';
  return row;
}

function fetch(argv) {
  const { execFileSync } = require('child_process');
  const arg = (n, d) => { const i = argv.indexOf('--' + n); return i > 0 ? argv[i + 1] : d; };
  const outRepo = arg('out-repo'), name = arg('name'), dir = arg('dir');
  const max = Math.max(1, Math.min(20, Number(arg('max', '5'))));
  if (!outRepo || !name || !dir) { console.error('usage: prior.cjs fetch --out-repo R --name NAME --dir DIR [--max 5]'); return 2; }
  if (fs.existsSync(dir)) { console.error(`prior: ${dir} already exists; refusing to reuse it`); return 2; }
  fs.mkdirSync(dir, { recursive: true });
  const gh = (args, token) => execFileSync('gh', args, { encoding: 'utf8', maxBuffer: 256 * 1024 * 1024,
    env: token ? { ...process.env, GH_TOKEN: token } : process.env });
  const index = { out_repo: outRepo, workflow_name: name, issues: [] };
  let issues = [];
  try {
    issues = JSON.parse(gh(['issue', 'list', '-R', outRepo, '--label', 'agentrx', '--state', 'all', '--limit', '1000',
      '--json', 'number,title,body,labels,createdAt'], process.env.GH_TOKEN_OUT));
  } catch (e) {
    index.note = 'issue lookup unavailable: ' + String(e.stderr || e.message).split('\n')[0];
    fs.writeFileSync(path.join(dir, 'index.json'), JSON.stringify(index, null, 2));
    return 0;
  }
  const esc = name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const re = new RegExp('^\\[agentrx:(?:diagnose|cost)\\] ' + esc + ': ');
  const matched = issues.filter((i) => re.test(i.title)).sort((a, b) => b.number - a.number).slice(0, max);
  for (const i of matched) {
    const row = { issue: i.number, title: i.title, created_at: i.createdAt,
                  kind: /^\[agentrx:cost\]/.test(i.title) ? 'cost' : 'diagnosis',
                  source_run: null, producer: null, constraints: null, violated: null, note: null };
    const src = String(i.body).match(/https:\/\/github\.com\/[^/\s]+\/[^/\s]+\/actions\/runs\/(\d+)/);
    if (src) row.source_run = src[0];
    const f = findings(i.body, path.join(dir, String(i.number)), gh);
    row.producer = f.producer; row.violated = f.violated; row.note = f.note;
    if (f.constraints) row.constraints = path.relative(dir, f.constraints).split(path.sep).join('/');
    index.issues.push(row);
  }
  fs.writeFileSync(path.join(dir, 'index.json'), JSON.stringify(index, null, 2));
  console.log(`prior: ${index.issues.filter((x) => x.constraints).length} of ${index.issues.length} earlier AgentRx issue(s) about "${name}" have constraints to re-check`);
  return 0;
}

const norm = (s) => String(s).replace(/[`*_]/g, '').replace(/\s+/g, ' ').trim().toLowerCase();
const clauses = (g) => [...String(g || '').matchAll(/['"“‘]([^'"”’]{20,})['"”’]/g)].map((m) => norm(m[1]));

function check(argv, fns) {
  const arg = (n, d) => { const i = argv.indexOf('--' + n); return i > 0 ? argv[i + 1] : d; };
  const sessionPath = arg('session'), dir = arg('prior');
  if (!sessionPath || !dir) { console.error('usage: agentrx prior --session <f> --prior <dir> [--source workflow_source.md] [--out prior.md]'); return 2; }
  const emit = (md, json) => {
    const out = arg('out');
    if (out) { fs.writeFileSync(out, md); if (json) fs.writeFileSync(out.replace(/\.md$/, '') + '.json', JSON.stringify(json, null, 2)); console.log('wrote ' + out); }
    else console.log(md);
    return 0;
  };
  if (!fs.existsSync(path.join(dir, 'index.json')))
    return emit('# Earlier findings (computed)\n\n> not observable: earlier findings were not downloaded for this run.');
  const index = JSON.parse(fs.readFileSync(path.join(dir, 'index.json'), 'utf8'));
  const chk = fns || require('./check.cjs');
  const events = chk.loadSession(sessionPath);
  const vocab = chk.vocabulary(events);
  const src = arg('source') && fs.existsSync(arg('source')) ? norm(fs.readFileSync(arg('source'), 'utf8')) : null;
  const rows = [];
  for (const i of index.issues || []) {
    const row = { issue: i.issue, kind: i.kind, created_at: String(i.created_at || '').slice(0, 10), source_run: i.source_run,
                  note: i.note, findings: [] };
    if (!i.constraints) { rows.push(row); continue; }
    let cs;
    try { cs = JSON.parse(fs.readFileSync(path.join(dir, i.constraints), 'utf8')); } catch { row.note = 'constraints file unreadable'; rows.push(row); continue; }
    const want = i.violated && i.violated.length ? cs.filter((c) => i.violated.includes(c.id)) : [];
    if (!want.length) { row.note = row.note || 'the earlier issue recorded no violated constraints'; rows.push(row); continue; }
    const log = chk.runCheck(events, want, vocab);
    const rej = new Map((log.constraints_rejected || []).map((x) => [x.id, (x.errors || []).join('; ')]));
    const res = new Map((log.results || []).map((x) => [x.id, x]));
    for (const c of want) {
      let status, at = null;
      if (rej.has(c.id)) status = 'uncheckable';
      else {
        const x = res.get(c.id);
        if (!x) status = 'uncheckable';
        else if ((x.violation_intervals || []).length) { status = x.recovered ? 'violated again (recovered)' : 'violated again'; at = x.violation_intervals[0][0]; }
        else if (x.verdict === 'satisfied') status = 'held';
        else if (x.verdict === 'unevaluable') status = 'not applicable';
        else status = 'uncheckable';
      }
      const cl = clauses(c.grounding);
      const clause = !cl.length ? null : (src == null ? 'unknown' : (cl.every((q) => src.includes(q)) ? 'present' : 'absent'));
      row.findings.push({ id: c.id, statement: c.statement, status, first_ordinal: at, clause_now: clause, reason: rej.get(c.id) || null });
    }
    rows.push(row);
  }
  const all = rows.flatMap((r) => r.findings);
  const again = all.filter((f) => f.status.startsWith('violated again'));
  const held = all.filter((f) => f.status === 'held');
  const other = all.filter((f) => !f.status.startsWith('violated again') && f.status !== 'held');
  const S = [];
  if (!rows.length) S.push(`No earlier AgentRx issue about \`${index.workflow_name}\` was found.`);
  else {
    S.push(`${rows.length} earlier AgentRx issue(s) about \`${index.workflow_name}\` were found; ${rows.filter((r) => r.findings.length).length} had constraints that could be re-checked on this run.`);
    if (all.length) S.push(`Of ${all.length} constraint(s) those issues found violated, ${again.length} are violated again in this run, ${held.length} now hold, and ${other.length} could not be evaluated (not applicable or uncheckable; not counted as fixed).`);
    for (const r of rows) for (const f of r.findings) {
      let s = `#${r.issue} (${r.created_at}): \`${f.id}\` — ${f.status}${f.first_ordinal != null ? ` from ordinal ${f.first_ordinal}` : ''}.`;
      if (f.clause_now === 'present' && f.status.startsWith('violated again')) s += ' The clause it quotes is in this run\'s workflow source, so the instruction is in place and is not being followed.';
      if (f.clause_now === 'absent') s += ' The clause it quotes is not in this run\'s workflow source.';
      S.push(s);
    }
    for (const r of rows) if (!r.findings.length) S.push(`#${r.issue}: not re-checked (${r.note || 'no constraints'}).`);
  }
  const L = ['# Earlier findings (computed)', '', '## Summary (quote verbatim)', '', ...S.map((s) => '- ' + s), ''];
  return emit(L.join('\n'), { workflow_name: index.workflow_name, issues: rows, summary: S });
}

module.exports = { fetch, check, findings, findFile };
if (require.main === module) process.exit(process.argv[2] === 'fetch' ? fetch(process.argv) : 2);
