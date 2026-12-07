#!/usr/bin/env node
'use strict';
/**
 * Build the evidence pack for one run. Deterministic; runs before the agent.
 *
 * The agent gets EVERYTHING -- the full session, an untruncated ordinal-tagged
 * timeline, the downloaded agent artifact, the job list, the workflow source at
 * the commit that ran, the vocabulary and the cost ledger -- with ONE exception:
 *
 *   The failed agent's own stated reason for not finishing (report_incomplete
 *   `reason`) is withheld from the analysing agent for its whole run. It is the
 *   one free label we can score a diagnosis against; if the agent reads it first
 *   it becomes an input and the score means nothing. It is written only to the
 *   --sealed directory, which the caller closes to the agent, and is shown by
 *   `agentrx reveal` in a step that runs after the agent has finished.
 *
 *   The reason is not confined to agent_output.json: an agent that invoked the
 *   safe output through bash leaves the text verbatim in its own session. So the
 *   redaction runs over the session, the timeline and every artifact file, and
 *   the pack records how many occurrences it removed.
 *
 *   node prepare.cjs --session S --out DIR [--sealed DIR] [--agent-dir D] [--source F] [--jobs J]
 */
const fs = require('fs');
const path = require('path');
const cost = require('./cost.cjs');

const arg = (n, d) => { const i = process.argv.indexOf('--' + n); return i > 0 ? process.argv[i + 1] : d; };
const OUT = arg('out');
const SESSION = arg('session');
const AGENT_DIR = arg('agent-dir');
const SOURCE = arg('source');
const JOBS = arg('jobs');

const SEALED = arg('sealed');
fs.mkdirSync(OUT, { recursive: true });
if (SEALED) fs.mkdirSync(SEALED, { recursive: true });
for (const f of ['check.cjs', 'waste.cjs', 'recur.cjs', 'prior.cjs', 'followup.cjs', 'GRAMMAR.md']) fs.copyFileSync(path.join(__dirname, f), path.join(OUT, f));

function findFile(dir, name) {
  if (!dir || !fs.existsSync(dir)) return null;
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) { const r = findFile(p, name); if (r) return r; }
    else if (e.name === name) return p;
  }
  return null;
}

const sessionPath = SESSION && fs.existsSync(SESSION) && fs.statSync(SESSION).isFile()
  ? SESSION : findFile(SESSION, 'aw_session.jsonl');
if (!sessionPath) {
  fs.writeFileSync(path.join(OUT, 'spec_pack.md'),
    '# No session\n\nNo `aw_session.jsonl` was retrieved for this run, so there is nothing to diagnose.\n');
  console.log('no session found');
  process.exit(0);
}

const events = [];
let malformed = 0;
for (const line of fs.readFileSync(sessionPath, 'utf8').split('\n')) {
  const t = line.trim(); if (!t) continue;
  try { events.push(JSON.parse(t)); } catch { malformed++; }
}

const of = (t) => events.filter(e => e.type === t).map(e => e.data || {});

// ------------------------------------------------- withheld stated reason
const reasons = [];
const ao = findFile(AGENT_DIR, 'agent_output.json');
if (ao) {
  try {
    for (const it of (JSON.parse(fs.readFileSync(ao, 'utf8')).items || []))
      if (it && it.type === 'report_incomplete' && it.reason) reasons.push(String(it.reason));
  } catch { /* ignore */ }
}
const MASK = '[REDACTED: stated reason withheld]';
// Every form the text can take: raw, JSON-escaped once (inside a JSON string),
// and twice (inside a JSON string inside a shell argument inside JSON).
const forms = [];
for (const r of reasons) {
  if (r.length < 8) continue;           // sentinels like "missing_terminal_safe_output"
  const once = JSON.stringify(r).slice(1, -1);
  const twice = JSON.stringify(once).slice(1, -1);
  for (const f of new Set([r, once, twice])) forms.push(f);
}
forms.sort((a, b) => b.length - a.length);
let redactions = 0;
function redact(text) {
  for (const f of forms) {
    const parts = text.split(f);
    if (parts.length > 1) { redactions += parts.length - 1; text = parts.join(MASK); }
  }
  return text;
}
// Short sentinel reasons are gh-aw-generated codes, not the agent's words; they
// stay visible because they are structural (and appear in gh-aw's own logs).
const sentinelOnly = reasons.length > 0 && forms.length === 0;

// ---------------------------------------------- session + full timeline
const rawSession = fs.readFileSync(sessionPath, 'utf8');
fs.writeFileSync(path.join(OUT, 'session.jsonl'), redact(rawSession));
fs.writeFileSync(path.join(OUT, 'timeline.jsonl'), events.map((e, i) => redact(JSON.stringify({
  ordinal: i, type: e.type, timestamp: e.timestamp ?? null,
  provenance: e.provenance ?? null, data: e.data ?? null,
}))).join('\n') + '\n');

// ------------------------------------------------- every other artifact
function copyTree(src, dst) {
  if (!src || !fs.existsSync(src)) return 0;
  let n = 0;
  for (const e of fs.readdirSync(src, { withFileTypes: true })) {
    const s = path.join(src, e.name), d = path.join(dst, e.name);
    if (e.isDirectory()) { n += copyTree(s, d); continue; }
    fs.mkdirSync(dst, { recursive: true });
    const buf = fs.readFileSync(s);
    const isText = buf.length < 20 * 1024 * 1024 && !buf.subarray(0, 8000).includes(0);
    fs.writeFileSync(d, isText ? redact(buf.toString('utf8')) : buf);
    n++;
  }
  return n;
}
const artifactFiles = copyTree(AGENT_DIR, path.join(OUT, 'agent_artifact'));
if (JOBS && fs.existsSync(JOBS)) fs.writeFileSync(path.join(OUT, 'jobs.json'), redact(fs.readFileSync(JOBS, 'utf8')));
if (SOURCE && fs.existsSync(SOURCE)) fs.copyFileSync(SOURCE, path.join(OUT, 'workflow_source.md'));
// The account, and the copy of the session the answer is recomputed from, go
// only to the sealed directory. Nothing about the account is written to OUT.
if (SEALED) {
  fs.writeFileSync(path.join(SEALED, 'stated_reason.md'),
    reasons.length ? "# The failed agent's own account\n\n" + reasons.map(r => '> ' + r.replace(/\n/g, '\n> ')).join('\n\n') + '\n'
                   : "# The failed agent's own account\n\nNone recorded.\n");
  fs.copyFileSync(path.join(OUT, 'session.jsonl'), path.join(SEALED, 'session.jsonl'));
}
const info = of('workflow.info')[0] || {};

// ------------------------------------------------------------- vocabulary
const byType = {};
for (const e of events) byType[e.type] = (byType[e.type] || 0) + 1;
const fields = {};   // type -> path -> {n, kinds:Set, vals:Map}
function walk(t, o, prefix) {
  if (o === null || typeof o !== 'object') return;
  for (const k of Object.keys(o)) {
    const p = prefix + '.' + k, v = o[k];
    const F = (fields[t] = fields[t] || {});
    const rec = (F[p] = F[p] || { n: 0, kinds: new Set(), vals: new Map() });
    rec.n++;
    const kind = v === null ? 'null' : Array.isArray(v) ? 'list' : typeof v;
    rec.kinds.add(kind);
    if (['string', 'number', 'boolean'].includes(kind)) {
      const s = String(v);
      rec.vals.set(s, (rec.vals.get(s) || 0) + 1);
    }
    if (kind === 'list') v.slice(0, 5).forEach(x => walk(t, x, p));
    else if (kind === 'object') walk(t, v, p);
  }
}
for (const e of events) walk(e.type, e.data, 'data');

const vocab = [];
for (const [t, n] of Object.entries(byType).sort((a, b) => b[1] - a[1])) {
  vocab.push(`### \`${t}\` — ${n} event(s)`);
  const F = fields[t] || {};
  const paths = Object.keys(F).sort();
  for (const p of paths.slice(0, 40)) {
    const r = F[p];
    const vals = [...r.vals.keys()];
    let desc;
    const short = vals.every(v => v.length <= 60);
    if (vals.length && vals.length <= 8 && short) desc = 'values: ' + vals.map(v => '`' + v + '`').join(', ');
    else if (vals.length) desc = `${vals.length} distinct${short ? '' : ', free text'}`;
    else desc = '';
    vocab.push(`- \`${p}\` (${[...r.kinds].join('|')}, in ${r.n}/${n})${desc ? ' — ' + desc : ''}`);
  }
  if (paths.length > 40) vocab.push(`- … ${paths.length - 40} more paths`);
  vocab.push('');
}

// --------------------------------------------------------------- verdicts
const verdictLines = [];
for (const d of of('workflow.job_result')) verdictLines.push(`- job \`${d.jobId}\`: ${d.result}`);
for (const d of of('agent.execution')) verdictLines.push(`- agent.execution: exitCode=${d.exitCode}${d.errorTypes ? ', errorTypes=' + JSON.stringify(d.errorTypes) : ''}`);
for (const d of of('harness.attempt')) verdictLines.push(`- harness.attempt[${d.layer}]: ${d.outcome}${d.exitCode != null ? ' exit=' + d.exitCode : ''}`);
for (const d of of('eval.result')) verdictLines.push(`- eval.result: ${d.answer ?? JSON.stringify(d).slice(0, 80)}`);
for (const d of of('safe_output.request')) verdictLines.push(`- safe_output.request: ${d.type}`);
if (JOBS && fs.existsSync(JOBS)) {
  try {
    const j = JSON.parse(fs.readFileSync(JOBS, 'utf8'));
    for (const job of (j.jobs || [])) if (!['success', 'skipped'].includes(job.conclusion))
      verdictLines.push(`- GitHub job \`${job.name}\`: ${job.conclusion}` +
        ((job.steps || []).filter(s => s.conclusion === 'failure').map(s => ` (failed step: ${s.name})`).join('')));
  } catch { /* ignore */ }
}

// ---------------------------------------------------------------- outcome
// The run's own outcome, stated plainly, so a successful run is analysed as
// "issues found" rather than as a failure.
let runOutcome = 'unknown';
if (JOBS && fs.existsSync(JOBS)) {
  try {
    const j = JSON.parse(fs.readFileSync(JOBS, 'utf8'));
    const cs = (j.jobs || []).map(x => x.conclusion);
    if (cs.length) runOutcome = cs.includes('failure') ? 'failed' : cs.every(c => ['success', 'skipped', 'neutral'].includes(c)) ? 'succeeded' : 'other: ' + [...new Set(cs)].join(',');
  } catch { /* ignore */ }
}

// ------------------------------------------------------- known telemetry
// gh-aw writes the threat-detection harness record while detection is still
// running and never updates it, so nearly every session (59/61 in the corpus,
// successful runs included) ends with a detection-phase harness.attempt at
// outcome "running" after a harness.retry with exitCode 1. It is a snapshot,
// not a failure. Point it out, with ordinals, wherever it occurs.
const telemetryNotes = [];
{
  const stuck = [], retries = [];
  events.forEach((e, i) => {
    const ph = (e.provenance || {}).phase, d = e.data || {};
    if (ph === 'detection' && e.type === 'harness.attempt' && d.outcome === 'running') stuck.push(i);
    if (ph === 'detection' && e.type === 'harness.retry') retries.push(i);
  });
  const det = events.map((e, i) => [e, i]).filter(([e]) => e.type === 'detection.result');
  if (stuck.length) {
    const clean = det.length && det.every(([e]) => { const d = e.data || {}; return !d.promptInjection && !d.secretLeak && !d.maliciousPatch; });
    telemetryNotes.push(`- **Threat-detection harness snapshot, not a failure:** detection-phase harness.attempt at ordinal(s) ${stuck.join(', ')} still says \`running\`${retries.length ? ` (with harness.retry at ${retries.join(', ')})` : ''}. gh-aw records it before detection finishes and never updates it; it appears in nearly every session, successful runs included.${det.length ? ` detection.result at ${det.map(([, i]) => i).join(', ')} is ${clean ? 'clean' : 'NOT clean - check it'}.` : ''} Do not build a constraint on it.`);
  }
}

// ---------------------------------------------------------------- source
let source = SOURCE && fs.existsSync(SOURCE) ? fs.readFileSync(SOURCE, 'utf8') : null;

const pack = [
  `# Spec pack — run ${info.runId || '?'}`,
  '',
  `- workflow: **${info.workflow || '?'}**`,
  `- source: \`${(info.workflowRef || '').replace('.lock.yml', '.md')}\` at \`${info.sha || '?'}\``,
  `- engine: ${info.engineId || '?'}, model: ${info.model || '?'}, trigger: ${info.triggerType || '?'}`,
  `- session: ${events.length} events, ${Object.keys(byType).length} types, ${malformed} malformed lines`,
  `- **run outcome: ${runOutcome}**${runOutcome === 'succeeded' ? ' (analyse for issues found, not a failure cause)' : ''}`,
  '',
  '## What you have',
  '',
  'All in `/tmp/gh-aw/agent/agentrx/`:',
  '',
  '| file | contents |',
  '|---|---|',
  `| \`timeline.jsonl\` | every event, untruncated, one per line, tagged with its \`ordinal\` — cite this |`,
  '| `session.jsonl` | the raw unified session (what `check.cjs` evaluates) |',
  `| \`agent_artifact/\` | the run's \`agent\` artifact, ${artifactFiles} file(s) |`,
  '| `jobs.json` | GitHub\'s job and step conclusions for the run |',
  '| `workflow_source.md` | the workflow source at the commit that ran |',
  '| `cost.md` / `cost.json` | the computed cost ledger |',
  '| `GRAMMAR.md` | how to write constraints |',
  '',
  reasons.length === 0 ? '_No stated reason was recorded, so nothing is withheld._'
    : sentinelOnly ? `_The recorded reason is a gh-aw sentinel code, not the agent's words; it is left visible._`
    : `**Withheld:** the failed agent's own stated reason. ${redactions} occurrence(s) were redacted across the session, timeline and artifacts. Do not try to reconstruct it.`,
  '',
  '## Verdict signals this run carries about itself',
  '',
  ...(verdictLines.length ? verdictLines : ['- none']),
  '',
  ...(telemetryNotes.length ? ['## Known telemetry (not failures)', '', ...telemetryNotes, ''] : []),
  '## Workflow source — the specification',
  '',
  source ? '````markdown\n' + source + '\n````' :
    '_Not retrieved. Write constraints from session structure only, and say so in the grounding._',
  '',
  '## Session vocabulary',
  '',
  'Every event type and `data` field path this session carries. A constraint may only',
  'name these; anything else is rejected before it runs.',
  '',
  ...vocab,
].join('\n');
fs.writeFileSync(path.join(OUT, 'spec_pack.md'), redact(pack));

// ------------------------------------------------------------------- cost
const led = cost.build(events);
fs.writeFileSync(path.join(OUT, 'cost.json'), redact(JSON.stringify(led, null, 2)));
fs.writeFileSync(path.join(OUT, 'cost.md'), redact(cost.render(led)));

console.log(`evidence pack: ${events.length} events, ${artifactFiles} artifact files, ` +
  `source ${source ? 'yes' : 'no'}, stated reasons ${reasons.length}, redactions ${redactions}` +
  (sentinelOnly ? ' (sentinel only, not redacted)' : ''));
