'use strict';
/**
 * Recurrence: replay one run's constraints over earlier runs of the same
 * workflow (downloaded by history.cjs). Computes; never advises. Offline.
 *
 *   agentrx recur --constraints <constraints.json> --history <DIR> [--critical <constraint id>] [--out recurrence.md]
 *
 * For every earlier run with a session log, the constraints are checked exactly
 * as for the analysed run. Per constraint and run the status is one of:
 *   violated    : violated and not recovered
 *   recovered   : violated, later recovered
 *   held        : checked and held
 *   n/a         : checked, but its applies_when never held in that run
 *   uncheckable : the run never produced a field the constraint reads (e.g. the
 *                 tool did not exist then). Never counted as held.
 *   no session  : the agent did not run, or the log expired. Never counted.
 *
 * Specification drift. A constraint grounded in a quoted clause of the workflow
 * source ('...' inside `grounding`) is only a rule for runs whose source at
 * their own commit contains that clause. Each run is marked "clause present"
 * yes / no / unknown, and counts are reported both overall and for runs where
 * the clause was present. A violation in a run whose source lacked the clause
 * is behaviour, not a broken rule.
 *
 * Credits per violated run: the run's total AIC and the AIC spent inside the
 * constraint's violated intervals (same pricing as `agentrx waste`).
 * Outcome split (success rate with vs without the violation) is descriptive and
 * confounded by anything else that changed; it is labelled as such.
 */
const fs = require('fs');
const path = require('path');

const r1 = (x) => Math.round(x * 10) / 10;
const norm = (s) => String(s).replace(/[`*_]/g, '').replace(/\s+/g, ' ').trim().toLowerCase();

function clauses(grounding) {
  // Quoted spans of at least 20 characters; shorter quotes are names, not clauses.
  const out = [];
  for (const m of String(grounding || '').matchAll(/['"“‘]([^'"”’]{20,})['"”’]/g)) out.push(norm(m[1]));
  return out;
}

function replay(constraints, historyDir, loadSession, runCheck, vocabulary, critical) {
  const index = JSON.parse(fs.readFileSync(path.join(historyDir, 'index.json'), 'utf8'));
  const specCache = {};
  const spec = (p) => (p in specCache ? specCache[p]
    : (specCache[p] = fs.existsSync(path.join(historyDir, p)) ? norm(fs.readFileSync(path.join(historyDir, p), 'utf8')) : null));
  const runs = [];
  for (const r of index.runs || []) {
    const row = { id: r.id, date: String(r.created_at || '').slice(0, 10), conclusion: r.conclusion, url: r.url,
                  session: !!r.session, note: r.note, status: {}, clause: {}, aic: null, during: {}, critical: null };
    if (!r.session) { runs.push(row); continue; }
    const ev = loadSession(path.join(historyDir, r.session));
    const priced = [];
    ev.forEach((e, i) => { if (e.type === 'firewall.token_usage' && typeof e.data?.aic === 'number') priced.push([i, e.data.aic]); });
    row.aic = priced.length ? r1(priced.reduce((s, [, a]) => s + a, 0)) : null;
    const log = runCheck(ev, constraints, vocabulary(ev));
    for (const x of log.constraints_rejected || []) row.status[x.id] = 'uncheckable';
    for (const x of log.results || []) {
      const iv = x.violation_intervals || [];
      // check.cjs verdicts: satisfied | violated | unevaluable (applies_when never held) | error:...
      row.status[x.id] = iv.length ? (x.recovered ? 'recovered' : 'violated')
        : x.verdict === 'satisfied' ? 'held'
        : x.verdict === 'violated' ? 'violated'
        : x.verdict === 'unevaluable' ? 'n/a'
        : 'uncheckable';
      if (iv.length) row.during[x.id] = r1(priced.filter(([o]) => iv.some(([a, b]) => o >= a && o < b)).reduce((s, [, a]) => s + a, 0));
    }
    row.critical = log.critical_step ? log.critical_step.constraint : null;
    const s = r.spec ? spec(r.spec) : null;
    for (const c of constraints) {
      const cl = clauses(c.grounding);
      row.clause[c.id] = !cl.length ? 'n/q' : (s == null ? 'unknown' : (cl.every((q) => s.includes(q)) ? 'yes' : 'no'));
    }
    runs.push(row);
  }

  const withLog = runs.filter((r) => r.session);
  const per = constraints.map((c) => {
    const st = (r) => r.status[c.id];
    const bad = (r) => st(r) === 'violated' || st(r) === 'recovered';
    // "checked" = the constraint applied and was evaluated: held or violated.
    const checked = withLog.filter((r) => ['held', 'violated', 'recovered'].includes(st(r)));
    const viol = checked.filter(bad);
    const quoted = clauses(c.grounding).length > 0;
    const present = withLog.filter((r) => r.clause[c.id] === 'yes');
    const presentChecked = present.filter((r) => ['held', 'violated', 'recovered'].includes(st(r)));
    const rate = (xs) => xs.length ? xs.filter((r) => r.conclusion === 'success').length + '/' + xs.length : '—';
    return {
      id: c.id, statement: c.statement, quoted_clause: quoted,
      runs_with_log: withLog.length,
      uncheckable: withLog.filter((r) => st(r) === 'uncheckable').length,
      not_applicable: withLog.filter((r) => st(r) === 'n/a').length,
      checked: checked.length, violated: viol.length,
      clause_present_runs: quoted ? present.length : null,
      violated_while_clause_present: quoted ? presentChecked.filter(bad).length : null,
      checked_while_clause_present: quoted ? presentChecked.length : null,
      first_violated: viol.length ? viol[viol.length - 1].date : null,
      last_violated: viol.length ? viol[0].date : null,
      aic_during_violations: r1(viol.reduce((s, r) => s + (r.during[c.id] || 0), 0)),
      aic_of_violating_runs: r1(viol.reduce((s, r) => s + (r.aic || 0), 0)),
      success_when_violated: rate(viol),
      success_when_held: rate(checked.filter((r) => !bad(r))),
    };
  });
  const crit = critical ? {
    constraint: critical,
    same_critical_step: withLog.filter((r) => r.critical === critical).length,
    failed_runs_with_log: withLog.filter((r) => r.conclusion !== 'success').length,
    failed_with_same_critical_step: withLog.filter((r) => r.conclusion !== 'success' && r.critical === critical).length,
  } : null;
  return { workflow: index.workflow || null, selected_run: index.selected_run, runs_listed: runs.length,
           runs_with_log: withLog.length, per_constraint: per, critical: crit, runs };
}

// The summary the issue quotes verbatim. Generated here so no number is ever
// paraphrased by the model. `now` = ids violated in the analysed run (if known).
function sentences(R, now) {
  const S = [];
  if (!R.runs_listed) return ['No earlier runs of this workflow were available, so recurrence is not observable.'];
  const wf = R.workflow ? R.workflow.name : 'this workflow';
  S.push(`Of the last ${R.runs_listed} earlier runs of \`${wf}\`, ${R.runs_with_log} had a session log and were replayed with the same constraints.`);
  if (R.critical)
    S.push(R.critical.failed_runs_with_log
      ? `The same critical step (\`${R.critical.constraint}\`) occurred in ${R.critical.failed_with_same_critical_step} of ${R.critical.failed_runs_with_log} earlier failed runs with a log.`
      : `No earlier run with a log failed, so the critical step cannot be compared.`);
  const focus = now && now.length ? R.per_constraint.filter((c) => now.includes(c.id)) : R.per_constraint.filter((c) => c.violated);
  for (const c of focus) {
    let s;
    if (!c.checked) s = `\`${c.id}\` could not be evaluated in any earlier run (it never applied, or the runs lack the fields it reads).`;
    else if (!c.violated) s = `\`${c.id}\` held in all ${c.checked} earlier runs where it applied: this violation looks new.`;
    else {
      s = `\`${c.id}\` was also violated in ${c.violated} of ${c.checked} earlier runs where it applied (${c.first_violated === c.last_violated ? c.first_violated : c.first_violated + ' to ' + c.last_violated}), with ${c.aic_during_violations} AIC spent inside the violations (an upper bound).`;
      if (c.success_when_violated !== '—' && c.success_when_held !== '—')
        s += ` Runs that violated it succeeded ${c.success_when_violated}; runs where it held succeeded ${c.success_when_held} (descriptive, not causal).`;
    }
    const skipped = c.not_applicable + c.uncheckable;
    if (skipped) s += ` It could not be evaluated in ${skipped} run(s) (not applicable or uncheckable); those are not counted as passes.`;
    if (c.quoted_clause && c.clause_present_runs < R.runs_with_log)
      s += c.clause_present_runs
        ? ` The clause it quotes was in the workflow source in only ${c.clause_present_runs} of ${R.runs_with_log} runs; while it was present, the constraint was violated in ${c.violated_while_clause_present} of ${c.checked_while_clause_present} runs where it applied.`
        : ` The clause it quotes was not in the workflow source in any earlier run, so earlier violations are behaviour, not a broken rule.`;
    S.push(s);
  }
  return S;
}

function render(R) {
  const L = ['# Recurrence (computed)', ''];
  if (!R.runs_listed) { L.push('> not observable: no earlier runs of this workflow were available.'); return L.join('\n'); }
  L.push('## Summary (quote verbatim)', '', ...R.summary.map((s) => '- ' + s), '', '## Detail', '');
  L.push(`Earlier runs of \`${R.workflow ? R.workflow.name : '?'}\`: **${R.runs_listed}** listed, **${R.runs_with_log}** with a session log (the rest never reached the agent or their logs expired; they are not counted).`, '');
  if (R.critical) L.push(`Same critical step (\`${R.critical.constraint}\`) in **${R.critical.failed_with_same_critical_step} of ${R.critical.failed_runs_with_log}** earlier failed runs with a log, and in ${R.critical.same_critical_step} runs overall.`, '');
  L.push('| constraint | violated / checked | not applicable / uncheckable | clause in spec at run time: violated / checked | first – last violated | AIC inside violations | AIC of violating runs | success when violated | success when held |',
         '|---|---|---|---|---|---|---|---|---|');
  for (const c of R.per_constraint)
    L.push(`| \`${c.id}\` | ${c.violated} / ${c.checked} | ${c.not_applicable} / ${c.uncheckable} | ${c.quoted_clause ? `${c.violated_while_clause_present} / ${c.checked_while_clause_present} (clause present in ${c.clause_present_runs} runs)` : 'no quoted clause'} | ${c.first_violated ? c.first_violated + ' – ' + c.last_violated : '—'} | ${c.aic_during_violations} | ${c.aic_of_violating_runs} | ${c.success_when_violated} | ${c.success_when_held} |`);
  L.push('', '"Not applicable" means the constraint\'s applies_when never held in that run; "uncheckable" means the run never produced a field the constraint reads (for example, the tool did not exist yet). Neither is a pass. "Success when violated / held" is descriptive and confounded by anything else that changed between runs (model, tools, specification).', '');
  const ids = R.per_constraint.map((c) => c.id);
  const short = { violated: 'V', recovered: 'r', held: '·', 'n/a': '–', uncheckable: '?' };
  L.push('<details><summary>Per run (V violated, r recovered, · held, – not applicable, ? uncheckable; † clause absent from the spec at that commit)</summary>', '');
  L.push(`| date | run | outcome | AIC | critical step | ${ids.map((i) => '`' + i + '`').join(' | ')} |`, `|---|---|---|---|---|${ids.map(() => '---').join('|')}|`);
  for (const r of R.runs)
    L.push(`| ${r.date} | ${r.id} | ${r.conclusion} | ${r.session ? (r.aic ?? '—') : 'no log'} | ${r.critical ? '`' + r.critical + '`' : '—'} | ${ids.map((i) => r.session ? (short[r.status[i]] || '?') + (r.clause[i] === 'no' ? '†' : '') : '').join(' | ')} |`);
  L.push('', '</details>');
  return L.join('\n');
}

function main(argv, fns) {
  const arg = (n, d) => { const i = argv.indexOf('--' + n); return i > 0 ? argv[i + 1] : d; };
  const cpath = arg('constraints'), hdir = arg('history');
  if (!cpath || !hdir) {
    console.error('usage: agentrx recur --constraints <constraints.json> --history <dir> [--critical <id>] [--log <validation_log.json>] [--out recurrence.md]');
    return 2;
  }
  if (!fs.existsSync(path.join(hdir, 'index.json'))) {
    const md = '# Recurrence (computed)\n\n> not observable: no history was downloaded for this run.';
    if (arg('out')) fs.writeFileSync(arg('out'), md); else console.log(md);
    return 0;
  }
  // Passed in by check.cjs (which runs its CLI before setting module.exports).
  const chk = fns || require('./check.cjs');
  const R = replay(JSON.parse(fs.readFileSync(cpath, 'utf8')), hdir, chk.loadSession,
                   chk.runCheck, chk.vocabulary, arg('critical'));
  // Constraints violated in the analysed run, from its validation log (optional).
  let now = null;
  if (arg('log') && fs.existsSync(arg('log'))) {
    const log = JSON.parse(fs.readFileSync(arg('log'), 'utf8'));
    now = (log.results || []).filter((x) => (x.violation_intervals || []).length).map((x) => x.id);
  }
  R.summary = sentences(R, now);
  const md = render(R);
  const out = arg('out');
  if (out) {
    fs.writeFileSync(out, md);
    fs.writeFileSync(out.replace(/\.md$/, '') + '.json', JSON.stringify(R, null, 2));
    console.log('wrote ' + out);
  } else console.log(md);
  return 0;
}

module.exports = { replay, render, sentences, clauses, main };
if (require.main === module) process.exit(main(process.argv));
