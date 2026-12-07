'use strict';
/**
 * Recurrence evidence for the AgentRx CAO workers: download the session logs of
 * the most recent earlier runs of the SAME workflow as the selected run, plus the
 * workflow source at each run's commit. Deterministic; runs in the pre-step
 * (which holds the read token) so the agent can replay offline.
 *
 *   node agentrx/history.cjs --repo OWNER/REPO --run <selected run id> --dir DIR [--n 20]
 *
 * Writes into DIR (must not exist yet; nothing is ever deleted):
 *   DIR/<run id>/...          the run's `usage` artifact (aw_session.jsonl)
 *   DIR/specs/<sha>.md        workflow source at that commit (one per distinct sha)
 *   DIR/index.json            one row per run: id, conclusion, created_at, url,
 *                             session (path or null), sha, spec (path or null), note
 * A run whose agent never ran has no session; it is listed, never treated as clean.
 */
const fs = require('fs');
const path = require('path');
const { execFileSync } = require('child_process');

const argv = process.argv;
const arg = (n, d) => { const i = argv.indexOf('--' + n); return i > 0 ? argv[i + 1] : d; };
const repo = arg('repo'), run = arg('run'), dir = arg('dir');
const n = Math.max(1, Math.min(50, Number(arg('n', '20'))));
// --since ISO: only runs created strictly after this time (used by the follow-up worker).
const since = arg('since', null);
if (!repo || !run || !dir) {
  console.error('usage: history.cjs --repo OWNER/REPO --run ID --dir DIR [--n 20]');
  process.exit(2);
}
if (fs.existsSync(dir)) { console.error(`history: ${dir} already exists; refusing to reuse it`); process.exit(2); }
fs.mkdirSync(path.join(dir, 'specs'), { recursive: true });

const gh = (args) => execFileSync('gh', args, { encoding: 'utf8', maxBuffer: 256 * 1024 * 1024 });
const write = (rows, extra) => fs.writeFileSync(path.join(dir, 'index.json'),
  JSON.stringify({ repo, selected_run: run, ...extra, runs: rows }, null, 2));

if (run === 'none') { write([], { note: 'no run selected' }); process.exit(0); }

let wf;
try { wf = JSON.parse(gh(['api', `repos/${repo}/actions/runs/${run}`, '--jq', '{id: .workflow_id, name: .name, path: .path}'])); }
catch (e) { write([], { note: 'could not resolve the selected run: ' + String(e.message).split('\n')[0] }); process.exit(0); }

let listed = [];
try {
  listed = JSON.parse(gh(['api', `repos/${repo}/actions/workflows/${wf.id}/runs?status=completed&per_page=${n + 5}`,
    '--jq', '[.workflow_runs[] | {id, conclusion, created_at, html_url}]']));
} catch (e) { write([], { workflow: wf, note: 'could not list runs: ' + String(e.message).split('\n')[0] }); process.exit(0); }

const findSession = (d) => {
  if (!fs.existsSync(d)) return null;
  for (const e of fs.readdirSync(d, { withFileTypes: true })) {
    const q = path.join(d, e.name);
    if (e.isDirectory()) { const r = findSession(q); if (r) return r; }
    else if (e.name === 'aw_session.jsonl') return q;
  }
  return null;
};
const workflowInfo = (f) => {
  for (const l of fs.readFileSync(f, 'utf8').split('\n')) {
    if (!l.includes('"workflow.info"')) continue;
    try {
      const e = JSON.parse(l);
      const ref = (e.data.workflowRef || '').split('@')[0];
      return { sha: e.data.sha || null, src: ref.split('/').slice(2).join('/').replace(/\.lock\.yml$/, '.md') || null };
    } catch {}
  }
  return { sha: null, src: null };
};

const rows = [];
for (const r of listed.filter((x) => String(x.id) !== String(run) && (!since || x.created_at > since)).slice(0, n)) {
  const d = path.join(dir, String(r.id));
  const row = { id: r.id, conclusion: r.conclusion, created_at: r.created_at, url: r.html_url,
                session: null, sha: null, spec: null, note: null };
  try { gh(['run', 'download', String(r.id), '--repo', repo, '--name', 'usage', '--dir', d]); }
  catch { row.note = 'no usage artifact (expired, or the run never reached the agent)'; }
  const s = findSession(d);
  if (s) {
    row.session = path.relative(dir, s).split(path.sep).join('/');
    const info = workflowInfo(s);
    row.sha = info.sha;
    if (info.sha && info.src) {
      const spec = path.join(dir, 'specs', info.sha + '.md');
      if (!fs.existsSync(spec)) {
        try {
          const b64 = gh(['api', `repos/${repo}/contents/${info.src}?ref=${info.sha}`, '--jq', '.content']);
          fs.writeFileSync(spec, Buffer.from(b64.replace(/\s/g, ''), 'base64'));
        } catch {}
      }
      if (fs.existsSync(spec)) row.spec = 'specs/' + info.sha + '.md';
    }
  } else if (!row.note) row.note = 'usage artifact has no session log';
  rows.push(row);
}
write(rows, { workflow: wf, since });
console.log(`history: ${rows.filter((x) => x.session).length} of ${rows.length} earlier runs of "${wf.name}" have a session log`);
