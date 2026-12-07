'use strict';
/**
 * Follow-up: re-check an earlier AgentRx issue's violated constraints on the runs
 * of the same workflow that completed after it, and say whether the problem is
 * still happening. Deterministic; the model only writes the comment around it.
 *
 * Select (pre-step, holds the read tokens):
 *   node agentrx/followup.cjs select --repo OWNER/REPO --out-repo OWNER/REPO --dir DIR [--n 20] [--tries 5]
 *     Open issues labelled `agentrx` in --out-repo whose body links a run of --repo.
 *     An issue is due when its workflow has completed runs after the issue's run,
 *     or after the run its last follow-up (an `agentrx-followup` issue starting
 *     "Follow-up of #N.") was checked through ("Checked through run <id> (<time>).").
 *     Issues with an open follow-up issue are skipped. Due issues are ordered by that time,
 *     oldest first, then by issue number. The first one whose earlier constraints
 *     can be downloaded is chosen; the others tried are recorded as skipped.
 *     Downloads: the producer run's agentrx-files (DIR/prior/<issue>/) and the new
 *     runs' session logs and specs (DIR/history/, via history.cjs --since).
 *     DIR must not exist yet; nothing is ever deleted.
 *     Writes DIR/selection.json.
 *
 * Check (offline, in the agent):
 *   agentrx followup --dir DIR [--out followup.md]
 *     Per constraint the earlier issue found violated:
 *       still happening     violated in at least one new run where it applied
 *       not seen since      held in every new run where it applied, and it applied
 *                           in at least MIN_RUNS runs (evidence, not proof of a fix)
 *       not enough evidence applied in fewer than MIN_RUNS new runs
 *     Not-applicable and uncheckable runs are never counted as passes.
 */
const fs = require('fs');
const path = require('path');

const MIN_RUNS = 3;
const THROUGH = /Checked through run (\d+) \((\d{4}-\d\d-\d\dT[0-9:]+Z)\)/g;

function select(argv) {
  const { execFileSync } = require('child_process');
  const { findings } = require('./prior.cjs');
  const arg = (k, d) => { const i = argv.indexOf('--' + k); return i > 0 ? argv[i + 1] : d; };
  const repo = arg('repo'), outRepo = arg('out-repo'), dir = arg('dir');
  const n = Number(arg('n', '20')), tries = Number(arg('tries', '5'));
  if (!repo || !outRepo || !dir) { console.error('usage: followup.cjs select --repo R --out-repo R --dir DIR [--n 20] [--tries 5]'); return 2; }
  if (fs.existsSync(dir)) { console.error(`followup: ${dir} already exists; refusing to reuse it`); return 2; }
  fs.mkdirSync(dir, { recursive: true });
  const gh = (args, token) => execFileSync('gh', args, { encoding: 'utf8', maxBuffer: 256 * 1024 * 1024,
    env: token ? { ...process.env, GH_TOKEN: token } : process.env });
  const sel = { repo, out_repo: outRepo, open_issues: 0, due: 0, chosen: null, skipped: [], reason: null };
  const finish = () => {
    fs.writeFileSync(path.join(dir, 'selection.json'), JSON.stringify(sel, null, 2));
    console.log(JSON.stringify({ chosen: sel.chosen && sel.chosen.issue, reason: sel.reason }));
    return 0;
  };

  let issues, followups;
  try {
    issues = JSON.parse(gh(['issue', 'list', '-R', outRepo, '--label', 'agentrx', '--state', 'open', '--limit', '1000',
      '--json', 'number,title,body,createdAt,comments,labels'], process.env.GH_TOKEN_OUT));
    followups = JSON.parse(gh(['issue', 'list', '-R', outRepo, '--label', 'agentrx-followup', '--state', 'all', '--limit', '1000',
      '--json', 'number,body,state'], process.env.GH_TOKEN_OUT));
  } catch (e) {
    if (!/not found|could not find/i.test(String(e.stderr || ''))) {
      sel.reason = 'issue lookup unavailable: ' + String(e.stderr || e.message).split('\n')[0]; return finish();
    }
    followups = followups || [];
  }
  // Earlier follow-up issues: "Follow-up of #N." plus the checked-through marker.
  const fu = {};
  for (const f of followups || []) {
    const m = String(f.body).match(/Follow-up of #(\d+)\b/);
    if (!m) continue;
    const e = fu[m[1]] = fu[m[1]] || { open: [], since: null, through_run: null };
    if (f.state === 'OPEN') e.open.push(f.number);
    for (const t of String(f.body).matchAll(THROUGH)) if (!e.since || t[2] > e.since) { e.since = t[2]; e.through_run = t[1]; }
  }
  issues = (issues || []).filter((i) => !(i.labels || []).some((l) => l.name === 'agentrx-followup'));
  sel.open_issues = issues.length;

  const esc = repo.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const runRe = new RegExp('https://github\\.com/' + esc + '/actions/runs/(\\d+)');
  const runInfo = {}, wfRuns = {};
  const rows = [];
  for (const i of issues) {
    const m = String(i.body).match(runRe);
    if (!m) continue;
    const row = { issue: i.number, title: i.title, created_at: i.createdAt, source_run: m[1], body: i.body,
                  through_run: null, since: null, workflow: null, new_runs: 0 };
    for (const c of i.comments || []) for (const t of String(c.body).matchAll(THROUGH))
      if (!row.since || t[2] > row.since) { row.through_run = t[1]; row.since = t[2]; }
    const f = fu[String(i.number)];
    if (f && f.since && (!row.since || f.since > row.since)) { row.since = f.since; row.through_run = f.through_run; }
    // One open follow-up issue per finding: a newer one waits until it is closed.
    if (f && f.open.length) { sel.skipped.push({ issue: i.number, reason: `open follow-up issue #${f.open[0]} already exists` }); continue; }
    try {
      runInfo[m[1]] = runInfo[m[1]] || JSON.parse(gh(['api', `repos/${repo}/actions/runs/${m[1]}`,
        '--jq', '{workflow_id, created_at, name}']));
    } catch { sel.skipped.push({ issue: i.number, reason: `source run ${m[1]} not readable` }); continue; }
    const ri = runInfo[m[1]];
    row.workflow = { id: ri.workflow_id, name: ri.name };
    row.since = row.since || ri.created_at;
    try {
      wfRuns[ri.workflow_id] = wfRuns[ri.workflow_id] || JSON.parse(gh(['api',
        `repos/${repo}/actions/workflows/${ri.workflow_id}/runs?status=completed&per_page=30`,
        '--jq', '[.workflow_runs[] | {id, created_at}]']));
    } catch { sel.skipped.push({ issue: i.number, reason: 'could not list the workflow\'s runs' }); continue; }
    row.new_runs = wfRuns[ri.workflow_id].filter((r) => r.created_at > row.since && String(r.id) !== m[1]).length;
    rows.push(row);
  }
  const due = rows.filter((r) => r.new_runs > 0)
    .sort((a, b) => a.since.localeCompare(b.since) || a.issue - b.issue);
  sel.due = due.length;
  for (const r of due.slice(0, tries)) {
    const f = findings(r.body, path.join(dir, 'prior', String(r.issue)), gh);
    if (!f.constraints || !(f.violated || []).length) {
      sel.skipped.push({ issue: r.issue, reason: f.note || 'the issue recorded no violated constraints' });
      continue;
    }
    try {
      execFileSync('node', [path.join(__dirname, 'history.cjs'), '--repo', repo, '--run', r.source_run,
        '--since', r.since, '--dir', path.join(dir, 'history'), '--n', String(n)], { stdio: 'inherit' });
    } catch { sel.skipped.push({ issue: r.issue, reason: 'new runs could not be downloaded' }); break; }
    const { body, ...keep } = r;
    sel.chosen = { ...keep, producer: f.producer, violated: f.violated,
                   constraints: path.relative(dir, f.constraints).split(path.sep).join('/') };
    sel.reason = `oldest-checked open issue with new runs (${due.length} due)`;
    break;
  }
  if (!sel.chosen) sel.reason = due.length
    ? `none of the ${Math.min(tries, due.length)} oldest due issue(s) had earlier constraints to re-check`
    : `no open AgentRx issue about ${repo} has runs after its last check (${rows.length} open with a source run)`;
  return finish();
}

function check(argv, fns) {
  const arg = (k, d) => { const i = argv.indexOf('--' + k); return i > 0 ? argv[i + 1] : d; };
  const dir = arg('dir');
  if (!dir) { console.error('usage: agentrx followup --dir DIR [--out followup.md]'); return 2; }
  const emit = (md, json) => {
    const out = arg('out');
    if (out) { fs.writeFileSync(out, md); if (json) fs.writeFileSync(out.replace(/\.md$/, '') + '.json', JSON.stringify(json, null, 2)); console.log('wrote ' + out); }
    else console.log(md);
    return 0;
  };
  const selPath = path.join(dir, 'selection.json');
  if (!fs.existsSync(selPath)) return emit('# Follow-up (computed)\n\n> not observable: no follow-up selection was made.');
  const sel = JSON.parse(fs.readFileSync(selPath, 'utf8'));
  const c0 = sel.chosen;
  if (!c0) return emit(`# Follow-up (computed)\n\n> nothing to follow up: ${sel.reason}`);
  const all = JSON.parse(fs.readFileSync(path.join(dir, c0.constraints), 'utf8'));
  const cs = all.filter((c) => c0.violated.includes(c.id));
  const chk = fns;
  const { replay, render, sentences } = require('./recur.cjs');
  const R = replay(cs, path.join(dir, 'history'), chk.loadSession, chk.runCheck, chk.vocabulary, null);
  const filed = String(c0.created_at).slice(0, 10);
  const wf = c0.workflow ? c0.workflow.name : 'this workflow';
  const latestWithLog = (R.runs || []).find((r) => r.session);
  const per = R.per_constraint.map((c) => {
    const status = c.violated ? 'still happening' : c.checked >= MIN_RUNS ? 'not seen since' : 'not enough evidence';
    const clauseNow = latestWithLog ? latestWithLog.clause[c.id] : 'unknown';
    return { ...c, status, clause_now: clauseNow };
  });
  const overall = !R.runs_with_log ? 'not enough evidence'
    : per.some((p) => p.status === 'still happening') ? 'still happening'
    : per.every((p) => p.status === 'not seen since') ? 'not seen since'
    : 'not enough evidence';

  const S = [];
  S.push(`Since #${c0.issue} was ${c0.through_run ? `last checked (through run ${c0.through_run})` : `filed on ${filed}`}, \`${wf}\` completed ${c0.new_runs >= 30 ? 'at least ' : ''}${c0.new_runs} run(s); the newest ${R.runs_listed} were downloaded and ${R.runs_with_log} of them had a session log and were checked with the ${cs.length} constraint(s) #${c0.issue} found violated.`);
  for (const p of per) {
    const skipped = p.not_applicable + p.uncheckable;
    let s;
    if (p.status === 'still happening') {
      s = `\`${p.id}\` is still happening: violated in ${p.violated} of ${p.checked} new run(s) where it applied (${p.first_violated === p.last_violated ? p.first_violated : p.first_violated + ' to ' + p.last_violated}), with ${p.aic_during_violations} AIC spent inside the violations (an upper bound).`;
      if (p.clause_now === 'yes') s += ' The clause it quotes is still in the workflow source, so the instruction is in place and is not being followed.';
    } else if (p.status === 'not seen since') {
      s = `\`${p.id}\` was not seen in any of the ${p.checked} new run(s) where it applied. This is evidence the problem stopped, not proof that it was fixed.`;
    } else {
      s = `\`${p.id}\` applied in only ${p.checked} new run(s) without being violated; fewer than ${MIN_RUNS}, so it is too early to say whether it stopped.`;
    }
    if (p.clause_now === 'no') s += p.status === 'still happening'
      ? ' The clause it quotes is not in the workflow source at the newest run, so these violations are behaviour, not a broken rule.'
      : ' The clause it quotes is not in the workflow source at the newest run.';
    if (skipped) s += ` It could not be evaluated in ${skipped} run(s) (not applicable or uncheckable); those are not counted as passes.`;
    S.push(s);
  }
  S.push(`Overall: ${overall}.`);
  // Marker read by the next selection: the newest listed run, with or without a log.
  const idx = JSON.parse(fs.readFileSync(path.join(dir, 'history', 'index.json'), 'utf8'));
  const top = (idx.runs || [])[0];
  if (top) S.push(`Checked through run ${top.id} (${top.created_at}).`);
  R.summary = sentences(R, null);
  const det = render(R), k = det.indexOf('Earlier runs of');
  const detail = k >= 0 ? 'New runs of' + det.slice(k + 'Earlier runs of'.length) : det;
  const L = ['# Follow-up (computed)', '', `Issue #${c0.issue}: ${c0.title}`, '', '## Summary (quote verbatim)', '', ...S.map((s) => '- ' + s), '',
             '## Detail', '', detail];
  return emit(L.join('\n'), { issue: c0.issue, overall, per_constraint: per, summary: S, runs: R.runs });
}

module.exports = { select, check, MIN_RUNS };
if (require.main === module) process.exit(process.argv[2] === 'select' ? select(process.argv) : 2);
