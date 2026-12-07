#!/usr/bin/env node
/**
 * AgentRx constraint checker — the mechanical half of the pipeline.
 *
 * A constraint is DATA, not prose and not free code. That buys three things:
 *   1. it executes, so "was it violated?" is a fact rather than an assertion;
 *   2. it is checked against the session's own vocabulary before it runs, so a
 *      constraint naming a field no event carries is rejected mechanically;
 *   3. it compiles to a gh-aw custom grader with no second design.
 *
 * Critical step = FIRST UNRECOVERABLE FAILURE.
 * A constraint that is violated and later satisfied again was recovered from
 * and is not critical. A violation still standing at the end of the run is
 * unrecoverable. The critical step is the earliest ordinal at which an
 * unrecoverable violation began. This is computed, never judged.
 *
 * Usage:
 *   node check.cjs check   --session s.jsonl --constraints c.json [--json]
 *   node check.cjs vocab   --session s.jsonl
 *   node check.cjs grader  --constraints c.json [--id <constraint-id>] [--history DIR [--session s]]
 *   node check.cjs selftest --session s.jsonl
 */
'use strict';

// ===========================================================================
// Pure evaluator. No I/O, no clock, no randomness — the same contract gh-aw
// imposes on custom graders, so this block is inlined verbatim into emitted
// graders (which may not `require` anything).
// ===========================================================================
const EVAL_SRC = `
// WILDCARDS. In a field path, a '*' segment means "every child": an object's
// values, or each list element's values (lists are already transparent). The
// result is a list, so filters read it as "some element satisfies".
function children(x) {
  if (Array.isArray(x)) return x.flatMap(children);
  if (x !== null && typeof x === 'object') return Object.values(x);
  return [];
}
// In an event type, '*' matches any run of characters: "firewall.*",
// "tool.execution_*". A bare "*" is every type. Plain string matching, no regex.
function typeMatches(pat, type) {
  pat = String(pat); type = String(type);
  if (pat === '*') return true;
  const parts = pat.split('*');
  if (parts.length === 1) return pat === type;
  if (!type.startsWith(parts[0])) return false;
  let pos = parts[0].length;
  for (let i = 1; i < parts.length - 1; i++) {
    const j = type.indexOf(parts[i], pos);
    if (j < 0) return false;
    pos = j + parts[i].length;
  }
  const last = parts[parts.length - 1];
  return type.length - last.length >= pos && type.endsWith(last);
}
function resolve(obj, path) {
  let cur = obj;
  for (const part of String(path).split('.')) {
    if (cur === null || cur === undefined) return undefined;
    if (part === '*') {
      const out = [];
      for (const k of children(cur)) {
        if (Array.isArray(k)) out.push(...k);
        else if (k !== undefined && k !== null) out.push(k);
      }
      cur = out.length ? out : undefined;   // nothing under '*' is absence, not []
    } else if (Array.isArray(cur)) {
      const out = [];
      for (const item of cur) {
        const v = resolve(item, part);
        if (Array.isArray(v)) out.push(...v);
        else if (v !== undefined && v !== null) out.push(v);
      }
      cur = out;
    } else if (typeof cur === 'object') cur = cur[part];
    else return undefined;
  }
  return cur;
}
function condMatch(val, cond) {
  for (const op of Object.keys(cond)) {
    const want = cond[op];
    // ABSENCE RULE: an absent field is UNKNOWN, not "a value that differs".
    // Only exists/isNull may speak about absence; every other condition is
    // false on a missing field. Without this, {ne: 0} silently matches every
    // event that has no such field at all.
    const missing = (val === undefined || val === null);
    switch (op) {
      case 'exists': if (!missing !== !!want) return false; break;
      case 'isNull': if (missing !== !!want) return false; break;
      case 'eq': if (missing ? want !== null : val !== want) return false; break;
      case 'ne': if (missing || val === want) return false; break;
      case 'in': if (missing || !want.includes(val)) return false; break;
      case 'nin': if (missing || want.includes(val)) return false; break;
      case 'contains': if (missing || !String(val).includes(String(want))) return false; break;
      case 'icontains': if (missing || !String(val).toLowerCase().includes(String(want).toLowerCase())) return false; break;
      case 'regex': if (missing || !(new RegExp(want).test(String(val)))) return false; break;
      case 'gt': case 'gte': case 'lt': case 'lte': {
        if (missing || typeof val !== 'number' || !isFinite(val)) return false;
        if (op === 'gt' && !(val > want)) return false;
        if (op === 'gte' && !(val >= want)) return false;
        if (op === 'lt' && !(val < want)) return false;
        if (op === 'lte' && !(val <= want)) return false;
        break;
      }
      default: throw new Error('unknown filter condition: ' + op);
    }
  }
  return true;
}
function eventMatches(ev, where) {
  if (!where) return true;
  for (const path of Object.keys(where)) {
    let cond = where[path];
    if (cond === null || typeof cond !== 'object' || Array.isArray(cond)) cond = { eq: cond };
    const val = resolve(ev, path);
    if (Array.isArray(val)) {
      // A path crossing a list yields every element's value; the natural
      // reading of a condition there is "some element satisfies it".
      if (!condMatch(val, cond) && !val.some(v => condMatch(v, cond))) return false;
    } else if (!condMatch(val, cond)) return false;
  }
  return true;
}
function selectEvents(events, spec) {
  const t = spec && spec.type;
  let pool;
  if (!t || t === '*') pool = events;
  else {
    const pats = Array.isArray(t) ? t : [t];
    pool = events.filter(e => pats.some(p => typeMatches(p, e.type)));
  }
  const where = spec && spec.where;
  return where ? pool.filter(e => eventMatches(e, where)) : pool;
}
function asList(x) { return x === undefined || x === null ? [] : (Array.isArray(x) ? x : [x]); }
function num(x) { return (typeof x === 'number' && isFinite(x)) ? x : null; }

function evalExpr(events, e) {
  if (e === null || typeof e !== 'object' || Array.isArray(e)) return e;
  const keys = Object.keys(e);
  if (keys.length !== 1) throw new Error('expression needs exactly one operator key, got: ' + keys.join(','));
  const op = keys[0], arg = e[op];
  switch (op) {
    case 'lit': return arg;
    case 'count': return selectEvents(events, arg).length;
    case 'exists': return selectEvents(events, arg).length > 0;
    case 'values': case 'first': case 'sum': case 'max': case 'min': {
      const sel = selectEvents(events, arg), vals = [];
      for (const x of sel) {
        const v = arg.field ? resolve(x, arg.field) : x;
        if (Array.isArray(v)) vals.push(...v);
        else if (v !== undefined && v !== null) vals.push(v);
      }
      if (op === 'values') return vals;
      if (op === 'first') return vals.length ? vals[0] : null;
      const ns = vals.map(num).filter(v => v !== null);
      if (!ns.length) return null;
      if (op === 'sum') return ns.reduce((a, b) => a + b, 0);
      return op === 'max' ? Math.max(...ns) : Math.min(...ns);
    }
    case 'pluck': {
      // Reach INSIDE a list carried by an event and pick members by a sibling
      // field, e.g. grader.result.data.results[id=="tool-success-rate"].value
      const out = [];
      for (const x of selectEvents(events, { type: arg.type, where: arg.eventWhere })) {
        const items = resolve(x, arg.list);
        for (const item of asList(items)) {
          if (item === null || item === undefined) continue;
          if (arg.where && !eventMatches(item, arg.where)) continue;
          const v = arg.field ? resolve(item, arg.field) : item;
          if (Array.isArray(v)) out.push(...v);
          else if (v !== undefined && v !== null) out.push(v);
        }
      }
      if (arg.reduce === 'first') return out.length ? out[0] : null;
      if (arg.reduce === 'count') return out.length;
      return out;
    }
    case 'distinct': {
      const seen = new Set(), out = [];
      for (const v of asList(evalExpr(events, arg))) {
        const k = JSON.stringify(v);
        if (!seen.has(k)) { seen.add(k); out.push(v); }
      }
      return out;
    }
    case 'len': return asList(evalExpr(events, arg)).length;
    case 'setdiff': {
      const a = asList(evalExpr(events, arg[0])), b = new Set(asList(evalExpr(events, arg[1])).map(x => JSON.stringify(x)));
      return a.filter(x => !b.has(JSON.stringify(x)));
    }
    case 'intersect': {
      const a = asList(evalExpr(events, arg[0])), b = new Set(asList(evalExpr(events, arg[1])).map(x => JSON.stringify(x)));
      return a.filter(x => b.has(JSON.stringify(x)));
    }
    case 'add': case 'sub': case 'mul': case 'div': {
      const a = num(evalExpr(events, arg[0])), b = num(evalExpr(events, arg[1]));
      if (a === null || b === null) return null;
      if (op === 'add') return a + b;
      if (op === 'sub') return a - b;
      if (op === 'mul') return a * b;
      return b === 0 ? null : a / b;
    }
    case 'eq': return evalExpr(events, arg[0]) === evalExpr(events, arg[1]);
    case 'ne': return evalExpr(events, arg[0]) !== evalExpr(events, arg[1]);
    case 'gt': case 'gte': case 'lt': case 'lte': {
      const a = num(evalExpr(events, arg[0])), b = num(evalExpr(events, arg[1]));
      if (a === null || b === null) return false;   // unknown never compares true
      return op === 'gt' ? a > b : op === 'gte' ? a >= b : op === 'lt' ? a < b : a <= b;
    }
    case 'and': return arg.every(x => !!evalExpr(events, x));
    case 'or': return arg.some(x => !!evalExpr(events, x));
    case 'not': return !evalExpr(events, arg);
    case 'isNull': { const v = evalExpr(events, arg); return v === null || v === undefined; }
    case 'in': return asList(evalExpr(events, arg[1])).includes(evalExpr(events, arg[0]));
    default: throw new Error('unknown operator: ' + op);
  }
}
`;
// In strict mode `eval` does not leak declarations into the enclosing scope,
// so materialise the evaluator through Function() instead. EVAL_SRC stays the
// single source of truth: the same text is inlined into emitted graders.
const { evalExpr, selectEvents, eventMatches, resolve, typeMatches } =
  new Function(EVAL_SRC + ';return { evalExpr, selectEvents, eventMatches, resolve, typeMatches };')();

// A path pattern matches a concrete path when every pattern segment equals the
// path's segment or is '*' (one key). Longer concrete paths match as prefixes.
function pathPatternMatches(pat, path) {
  const a = pat.split('.'), b = path.split('.');
  if (b.length < a.length) return false;
  return a.every((seg, i) => seg === '*' || seg === b[i]);
}

// ===========================================================================
// Static grounding: a constraint may only name types and paths the session
// actually carries. This rejects invented fields before anything runs.
// ===========================================================================
function collect(node, types, paths) {
  if (node === null || typeof node !== 'object') return;
  if (Array.isArray(node)) { node.forEach(n => collect(n, types, paths)); return; }
  if (node.pluck && typeof node.pluck === 'object') {
    const a = node.pluck, base = a.list || '';
    if (a.type) (Array.isArray(a.type) ? a.type : [a.type]).forEach(t => types.add(t));
    paths.add(base);
    if (a.field) paths.add(base + '.' + a.field);
    Object.keys(a.where || {}).forEach(k => paths.add(base + '.' + k));
    return;
  }
  for (const k of Object.keys(node)) {
    const v = node[k];
    if (k === 'type' && (typeof v === 'string' || Array.isArray(v))) {
      (Array.isArray(v) ? v : [v]).forEach(t => types.add(t));
    } else if (k === 'where' && v && typeof v === 'object') {
      Object.keys(v).forEach(p => paths.add(p));
    } else if (k === 'field' && typeof v === 'string') {
      paths.add(v);
    } else collect(v, types, paths);
  }
}

function vocabulary(events) {
  // Every path each event TYPE actually carries, walking every list element
  // (not a sample), so validation can be exact and per type.
  const types = new Set(), paths = new Set(['type', 'timestamp']), byType = new Map();
  const walk = (o, prefix, into) => {
    if (o === null || typeof o !== 'object') return;
    if (Array.isArray(o)) { for (const i of o) walk(i, prefix, into); return; }
    for (const k of Object.keys(o)) {
      const p = prefix + '.' + k;
      into.add(p);
      walk(o[k], p, into);
    }
  };
  for (const e of events) {
    types.add(e.type);
    let own = byType.get(e.type);
    if (!own) { own = new Set(['type', 'timestamp']); byType.set(e.type, own); }
    walk(e.data, 'data', own);
    walk(e.provenance, 'provenance', own);
  }
  for (const s of byType.values()) for (const p of s) paths.add(p);
  return { types, paths, byType };
}

// Each event selector in a constraint, with the type(s) it selects and the
// paths it reads from those events. A path is valid only if some event of a
// selected type carries it: a field from a different event type is rejected
// rather than silently evaluating to unknown.
const SELECTORS = ['count', 'exists', 'values', 'first', 'sum', 'max', 'min'];
function selectorRefs(node, out = []) {
  if (node === null || typeof node !== 'object') return out;
  if (Array.isArray(node)) { node.forEach(n => selectorRefs(n, out)); return out; }
  for (const [op, a] of Object.entries(node)) {
    if (SELECTORS.includes(op) && a && typeof a === 'object' && !Array.isArray(a)) {
      const paths = Object.keys(a.where || {});
      if (typeof a.field === 'string') paths.push(a.field);
      out.push({ type: a.type, paths });
    } else if (op === 'pluck' && a && typeof a === 'object') {
      const base = a.list || '';
      const paths = [...Object.keys(a.eventWhere || {}), base];
      if (typeof a.field === 'string') paths.push(base + '.' + a.field);
      for (const k of Object.keys(a.where || {})) paths.push(base + '.' + k);
      out.push({ type: a.type, paths });
    } else selectorRefs(a, out);
  }
  return out;
}

function validate(c, vocab) {
  const errs = [];
  for (const k of ['id', 'statement', 'holds_when']) if (!c[k]) errs.push('missing ' + k);
  if (!c.grounding) errs.push('missing grounding');
  const types = new Set(), paths = new Set();
  collect(c.holds_when, types, paths);
  collect(c.applies_when, types, paths);
  types.delete('*');
  if (vocab) {
    for (const t of [...types].sort()) {
      if (String(t).includes('*')) {
        if (![...vocab.types].some(v => typeMatches(t, v))) errs.push(`event type pattern matches nothing in this session: ${t}`);
      } else if (!vocab.types.has(t)) errs.push(`unknown event type: ${t}`);
    }
    for (const r of [...selectorRefs(c.holds_when), ...selectorRefs(c.applies_when)]) {
      const pats = r.type === undefined || r.type === null ? ['*'] : (Array.isArray(r.type) ? r.type : [r.type]);
      const scope = new Set();
      for (const [t, ps] of vocab.byType) if (pats.some(p => typeMatches(p, t))) ps.forEach(x => scope.add(x));
      if (!scope.size) continue;            // already reported as an unknown type
      for (const p of r.paths) {
        const base = String(p).split('[]').join('');
        const wild = base.split('.').includes('*');
        const has = (set) => wild ? [...set].some(k => pathPatternMatches(base, k)) : set.has(base);
        if (has(scope)) continue;
        if (has(vocab.paths)) errs.push(`field path ${p} exists in this session but never on ${pats.join(' | ')}`);
        else errs.push(wild ? `field path pattern matches nothing in this session: ${p}` : `unknown field path: ${p}`);
      }
    }
  }
  return [...new Set(errs)];
}

// ===========================================================================
// Prefix evaluation and first-unrecoverable-failure.
// ===========================================================================
function verdictAt(events, c) {
  try {
    if (c.applies_when !== undefined && c.applies_when !== null && !evalExpr(events, c.applies_when))
      return 'unevaluable';                 // evidence absent: NOT a pass
    return evalExpr(events, c.holds_when) ? 'satisfied' : 'violated';
  } catch (err) { return 'error:' + err.message; }
}

function checkpoints(events, c) {
  // A prefix predicate built from counts over types T can only change verdict
  // when an event of a type it mentions is appended. Evaluating only at those
  // ordinals is exact, and turns O(N^2) into O(N * |relevant|).
  const types = new Set(), paths = new Set();
  collect(c.holds_when, types, paths);
  collect(c.applies_when, types, paths);
  const wildcard = types.has('*') || types.size === 0;
  const pts = new Set([0, events.length]);
  const pats = [...types];
  events.forEach((e, i) => { if (wildcard || pats.some(p => typeMatches(p, e.type))) pts.add(i + 1); });
  return [...pts].sort((a, b) => a - b);
}

function checkConstraint(events, c) {
  const pts = checkpoints(events, c);
  const trace = pts.map(k => ({ upto: k, verdict: verdictAt(events.slice(0, k), c) }));
  const final = trace[trace.length - 1].verdict;

  // Maximal violated intervals over the checkpoint sequence, in EVENT
  // ordinals (0-based positions in the session, as timeline.jsonl numbers
  // them). The prefix of length k ends with event k-1, so a verdict that first
  // appears at prefix k was caused by event k-1. Intervals are [first event
  // of the violation, event that recovered it); an unrecovered one ends at N.
  const at = (k) => Math.max(0, k - 1);
  const intervals = [];
  let open = null;
  for (const t of trace) {
    if (t.verdict === 'violated' && open === null) open = at(t.upto);
    else if (t.verdict !== 'violated' && open !== null) { intervals.push([open, at(t.upto)]); open = null; }
  }
  if (open !== null) intervals.push([open, events.length]);

  // Unrecoverable = still violated at the end of the run.
  const unrecoverable = (final === 'violated' && intervals.length)
    ? intervals[intervals.length - 1] : null;
  const onset = unrecoverable ? unrecoverable[0] : null;

  // Evidence: the events the violation rests on, at the moment it began.
  let evidence = [];
  if (onset !== null) {
    const types = new Set(), paths = new Set();
    collect(c.holds_when, types, paths);
    const window = events.slice(onset, onset + 1);   // the event that began it
    evidence = window.map((e, j) => ({
      ordinal: onset + j, type: e.type,
      provenance: e.provenance || null,
      data: JSON.stringify(e.data || {}).slice(0, 600),
    }));
  }
  return {
    id: c.id, statement: c.statement, grounding: c.grounding,
    verdict: final,
    recovered: intervals.length > 0 && final !== 'violated',
    violation_intervals: intervals,
    unrecoverable_from: onset,
    evidence,
    checkpoints: trace.length,
  };
}

function runCheck(events, constraints, vocab) {
  const results = [], rejected = [];
  for (const c of constraints) {
    const errs = validate(c, vocab);
    if (errs.length) { rejected.push({ id: c.id || '<unnamed>', errors: errs }); continue; }
    results.push(checkConstraint(events, c));
  }
  const unrec = results.filter(r => r.unrecoverable_from !== null)
    .sort((a, b) => a.unrecoverable_from - b.unrecoverable_from);
  const critical = unrec.length ? unrec[0] : null;

  // ALL FAILURES, not just the critical one: every violation that was still
  // standing at the end of the run, one per constraint, in timeline order.
  // The critical step is the first of these. Recovered violations are not
  // failures and are not listed.
  const brief = (i) => {
    const e = events[i];
    return e ? { ordinal: i, type: e.type, data: JSON.stringify(e.data || {}).slice(0, 300) } : null;
  };
  const failures = unrec.map(r => ({
    from: r.unrecoverable_from, constraint: r.id, statement: r.statement,
    critical: !!critical && critical.id === r.id,
    onset_event: brief(r.unrecoverable_from),
  }));
  failures.sort((a, b) => a.from - b.from || a.constraint.localeCompare(b.constraint));

  return {
    events: events.length,
    constraints_checked: results.length,
    constraints_rejected: rejected,
    summary: {
      satisfied: results.filter(r => r.verdict === 'satisfied').length,
      violated: results.filter(r => r.verdict === 'violated').length,
      unevaluable: results.filter(r => r.verdict === 'unevaluable').length,
      errored: results.filter(r => String(r.verdict).startsWith('error')).length,
      recovered: results.filter(r => r.recovered).length,
    },
    critical_step: critical ? {
      ordinal: critical.unrecoverable_from,
      constraint: critical.id,
      statement: critical.statement,
      evidence: critical.evidence,
      basis: 'first ordinal at which a violation began that was never recovered',
    } : null,
    failures,
    results,
  };
}

// ===========================================================================
// Grader emission: one constraint -> a self-contained pure JS custom grader.
// ===========================================================================
// The static grounding check (validate + vocabulary) is inlined too, from the
// same function objects the checker uses, so a grader returns unavailable
// exactly where `agentrx check` rejects the constraint for this session (a type
// or field the session never carries), instead of judging absent evidence.
const GUARD_SRC = [
  `const SELECTORS = ${JSON.stringify(SELECTORS)};`,
  pathPatternMatches, collect, vocabulary, selectorRefs, validate,
].map(String).join('\n');

function emitGrader(c) {
  const script = `${EVAL_SRC}
${GUARD_SRC}
// --- generated from AgentRx constraint ${JSON.stringify(c.id)} ---
// ${String(c.statement || '').replace(/\n/g, ' ')}
// grounding: ${String(c.grounding || '').replace(/\n/g, ' ')}
const CONSTRAINT = ${JSON.stringify({ id: c.id, statement: c.statement || c.id, grounding: c.grounding || c.id, applies_when: c.applies_when || null, holds_when: c.holds_when })};
const events = Array.isArray(session) ? session : (session && session.events) || [];
const ungrounded = validate(CONSTRAINT, vocabulary(events));
if (ungrounded.length) {
  return { value: null, message: 'unavailable: ' + ungrounded[0] };   // session lacks what the constraint reads
}
if (CONSTRAINT.applies_when && !evalExpr(events, CONSTRAINT.applies_when)) {
  return null;   // evidence absent -> unavailable, never a fabricated pass
}
return evalExpr(events, CONSTRAINT.holds_when) ? 1 : 0;
`;
  return {
    id: c.id,
    name: c.statement ? String(c.statement).slice(0, 80) : c.id,
    description: c.grounding || '',
    // gh-aw accepts only higher_is_better | lower_is_better.
    direction: 'higher_is_better', min: 0, max: 1, threshold: 1,
    script,
    bytes: Buffer.byteLength(script, 'utf8'),
  };
}

// ===========================================================================
// Vetting against earlier runs of the same workflow (history.cjs layout).
// A grader is shipped only if it fires more often on failed runs than on
// successful ones. The analysed run (--session) counts as a failed run.
// No threshold: the comparison is the rule. With no successful run to test
// against, the grader ships marked unvetted.
// ===========================================================================
function graderVerdict(events, c, vocab) {
  if (validate(c, vocab).length) return 'n/a';
  if (c.applies_when && !evalExpr(events, c.applies_when)) return 'n/a';
  return evalExpr(events, c.holds_when) ? 'quiet' : 'fire';
}

function loadHistory(dir) {
  const fs = require('fs'), path = require('path');
  const idx = JSON.parse(fs.readFileSync(path.join(dir, 'index.json'), 'utf8'));
  return idx.runs.filter(r => r.session && (r.conclusion === 'success' || r.conclusion === 'failure'))
    .map(r => { const events = loadSession(path.join(dir, r.session)); return { id: r.id, conclusion: r.conclusion, events, vocab: vocabulary(events) }; });
}

function vetGrader(c, history, analysed) {
  const t = { fireF: 0, nF: 0, fireS: 0, nS: 0, na: 0 };
  const runs = analysed ? [{ conclusion: 'failure', ...analysed }, ...history] : history;
  for (const r of runs) {
    const v = graderVerdict(r.events, c, r.vocab);
    if (v === 'n/a') { t.na++; continue; }
    if (r.conclusion === 'failure') { t.nF++; if (v === 'fire') t.fireF++; } else { t.nS++; if (v === 'fire') t.fireS++; }
  }
  const rate = (a, n) => n ? a / n : null;
  const rF = rate(t.fireF, t.nF), rS = rate(t.fireS, t.nS);
  let keep, reason;
  if (t.nS === 0) { keep = true; reason = 'unvetted: no applicable successful run'; }
  else if (rF === null) { keep = t.fireS === 0; reason = keep ? 'quiet on every successful run' : 'fires on successful runs, no failed run to compare'; }
  else { keep = rF > rS; reason = `fires on ${t.fireF}/${t.nF} failed vs ${t.fireS}/${t.nS} successful runs`; }
  return { keep, reason, ...t };
}

function emitGradersYaml(constraints, vet) {
  const lines = ['graders:'];
  for (const c of constraints) {
    const g = emitGrader(c);
    const v = vet && vet[c.id];
    if (v && !v.keep) { lines.push(`  # ${g.id}: NOT SHIPPED, ${v.reason}`); continue; }
    if (v) lines.push(`  # ${g.id}: vetted, ${v.reason}`);
    if (g.bytes > 256 * 1024) { lines.push(`  # ${g.id}: SKIPPED, script ${g.bytes} bytes exceeds 256 KiB`); continue; }
    lines.push(`  ${g.id}:`);
    lines.push(`    name: ${JSON.stringify(g.name)}`);
    lines.push(`    description: ${JSON.stringify(g.description)}`);
    lines.push(`    direction: ${g.direction}`);
    lines.push(`    min: ${g.min}`);
    lines.push(`    max: ${g.max}`);
    lines.push(`    threshold: ${g.threshold}`);
    lines.push('    script: |');
    for (const l of g.script.split('\n')) lines.push('      ' + l);
  }
  return lines.join('\n');
}

// ===========================================================================
// CLI
// ===========================================================================
function loadSession(p) {
  const fs = require('fs');
  const out = [];
  for (const line of fs.readFileSync(p, 'utf8').split('\n')) {
    const t = line.trim(); if (!t) continue;
    try { out.push(JSON.parse(t)); } catch { /* malformed line */ }
  }
  return out;
}

function renderLog(log) {
  const L = [];
  L.push(`# Validation log — ${log.events} events, ${log.constraints_checked} constraints`);
  L.push('');
  const s = log.summary;
  L.push(`satisfied ${s.satisfied} · violated ${s.violated} · unevaluable ${s.unevaluable} · recovered ${s.recovered} · errored ${s.errored}`);
  L.push('');
  if (log.constraints_rejected.length) {
    L.push('## Rejected before execution');
    for (const r of log.constraints_rejected) L.push(`- \`${r.id}\`: ${r.errors.join('; ')}`);
    L.push('');
  }
  if (log.version) L.push(`> Version ${log.version.this_version} of ${log.version.versions_checked} checked. The answer is the version checked last when you finish; it is recomputed and frozen after you finish.`, '');
  L.push('## Critical step');
  if (log.critical_step) {
    const c = log.critical_step;
    L.push(`**ordinal ${c.ordinal}** — first unrecoverable violation of \`${c.constraint}\``);
    L.push('');
    L.push(`> ${c.statement}`);
    L.push('');
    for (const e of c.evidence) {
      L.push(`- ordinal ${e.ordinal} \`${e.type}\` — ${e.data}`);
    }
  } else {
    L.push('None. No constraint was violated at the end of the run without being recovered.');
  }
  L.push('');
  L.push('## All failures');
  const fs_ = log.failures || [];
  if (fs_.length) {
    L.push('Every violation still standing at the end of the run, in timeline order. The');
    L.push('critical step is the first.');
    L.push('');
    L.push('| from | constraint | onset event |');
    L.push('|---:|---|---|');
    const esc = (x) => String(x).slice(0, 120).split('|').join('/');
    for (const f of fs_) {
      const ev = f.onset_event ? `${f.onset_event.type} ${esc(f.onset_event.data)}` : '';
      L.push(`| ${f.from} | \`${f.constraint}\`${f.critical ? ' **(critical)**' : ''} | ${ev} |`);
    }
  } else {
    L.push('None. No constraint was violated at the end of the run.');
  }
  L.push('');
  L.push('## Constraints');
  L.push('| id | verdict | unrecoverable from | recovered earlier | statement |');
  L.push('|---|---|---:|---|---|');
  for (const r of log.results) {
    L.push(`| \`${r.id}\` | ${r.verdict} | ${r.unrecoverable_from ?? ''} | ${r.recovered ? 'yes' : ''} | ${String(r.statement).slice(0, 70)} |`);
  }
  return L.join('\n');
}

function main(argv) {
  const cmd = argv[2];
  const arg = (n, d) => { const i = argv.indexOf('--' + n); return i > 0 ? argv[i + 1] : d; };
  const has = (n) => argv.includes('--' + n);
  const fs = require('fs');
  if (has('help') || !cmd) {
    console.log([
      'usage: agentrx check --session <f> --constraints <f> [--out log.md] [--json]',
      '       agentrx vocab --session <f>',
      '       agentrx grader --constraints <f> [--ids a,b] [--out graders.yml] [--history DIR [--session s.jsonl] [--vet-out vet.json]]',
      '       agentrx reveal --dir <pack dir> --sealed <dir>     (step after the agent only)',
      '       agentrx waste --session <f> --log <validation_log.json> [--out waste.md]',
      '       agentrx prior --session <f> --prior <dir> [--source workflow_source.md] [--out prior.md]',
      '       agentrx recur --constraints <f> --history <dir> [--critical <id>] [--log <validation_log.json>] [--out recurrence.md]',
      '       agentrx followup --dir <dir> [--out followup.md]',
    ].join('\n'));
    return cmd ? 0 : 2;
  }

  if (cmd === 'waste') return require('./waste.cjs').main(argv, loadSession);
  if (cmd === 'prior') return require('./prior.cjs').check(argv, { loadSession, runCheck, vocabulary });
  if (cmd === 'followup') return require('./followup.cjs').check(argv, { loadSession, runCheck, vocabulary });
  if (cmd === 'recur') return require('./recur.cjs').main(argv, { loadSession, runCheck, vocabulary });
  if (cmd === 'vocab') {
    const v = vocabulary(loadSession(arg('session')));
    console.log(JSON.stringify({ types: [...v.types].sort(), paths: [...v.paths].sort() }, null, 2));
    return 0;
  }
  const emit = (text) => {
    if (arg('out')) { fs.writeFileSync(arg('out'), text); console.log('wrote ' + arg('out')); }
    else console.log(text);
  };
  if (cmd === 'grader') {
    const cs = JSON.parse(fs.readFileSync(arg('constraints'), 'utf8'));
    const ids = arg('ids') ? arg('ids').split(',').map(s => s.trim()) : (arg('id') ? [arg('id')] : null);
    const list = ids ? cs.filter(c => ids.includes(c.id)) : cs;
    let vet = null;
    if (arg('history')) {
      const history = loadHistory(arg('history'));
      let analysed = null;
      if (arg('session')) { const events = loadSession(arg('session')); analysed = { events, vocab: vocabulary(events) }; }
      vet = Object.fromEntries(list.map(c => [c.id, vetGrader(c, history, analysed)]));
      if (arg('vet-out')) fs.writeFileSync(arg('vet-out'), JSON.stringify(vet, null, 2));
      const kept = Object.values(vet).filter(v => v.keep).length;
      console.error(`vetted against ${history.length} earlier run(s): shipping ${kept}/${list.length}`);
    }
    emit(emitGradersYaml(list, vet));
    return 0;
  }
  if (cmd === 'reveal') {
    // Runs in a step AFTER the agent has finished, never inside the agent: the
    // sealed directory is readable only by that step. Nothing the worker wrote
    // is trusted here. The answer is recomputed from the worker's final
    // constraints and the protected copy of the session, then the failed
    // agent's stated reason is shown next to it.
    const path = require('path'), crypto = require('crypto');
    const dir = arg('dir'), sealed = arg('sealed');
    if (!dir || !sealed) { console.error('usage: agentrx reveal --dir <pack dir> --sealed <dir>'); return 2; }
    let account;
    try { account = fs.readFileSync(path.join(sealed, 'stated_reason.md'), 'utf8'); }
    catch {
      console.error('refusing to reveal: the sealed account is readable only by the step that runs after the agent has finished');
      return 3;
    }
    const read = (f) => { try { return JSON.parse(fs.readFileSync(f, 'utf8')); } catch { return null; } };
    const brief = (c) => (c ? { ordinal: c.ordinal, constraint: c.constraint } : null);
    const record = { revealed_after: 'agent', constraints_present: false, fingerprint: null, critical_step: null,
                     failures: null, rejected: null, agent_reported: null, agent_log_matches: null, versions_checked: null };
    const csPath = path.join(dir, 'constraints.json');
    const cs = read(csPath);
    const sessionPath = path.join(sealed, 'session.jsonl');
    if (Array.isArray(cs) && fs.existsSync(sessionPath)) {
      const events = loadSession(sessionPath);
      const log = runCheck(events, cs, vocabulary(events));
      record.constraints_present = true;
      record.fingerprint = crypto.createHash('sha256').update(JSON.stringify(cs)).digest('hex').slice(0, 12);
      record.critical_step = brief(log.critical_step);
      record.failures = (log.failures || []).length;
      record.rejected = (log.constraints_rejected || []).length;
      log.fingerprint = record.fingerprint;
      fs.copyFileSync(csPath, path.join(dir, 'constraints.frozen.json'));
      fs.writeFileSync(path.join(dir, 'validation_log.frozen.json'), JSON.stringify(log, null, 2));
      const reported = read(path.join(dir, 'validation_log.json'));
      if (reported) {
        record.agent_reported = { fingerprint: reported.fingerprint || null, critical_step: brief(reported.critical_step) };
        record.agent_log_matches = record.agent_reported.fingerprint === record.fingerprint
          && JSON.stringify(record.agent_reported.critical_step) === JSON.stringify(record.critical_step);
      }
    }
    const hist = read(path.join(dir, 'check_history.json'));
    if (hist && Array.isArray(hist.versions)) record.versions_checked = hist.versions.length;
    fs.writeFileSync(path.join(dir, 'reveal_record.json'), JSON.stringify(record, null, 2));
    const step = (c) => (c ? 'ordinal ' + c.ordinal + ' (`' + c.constraint + '`)' : 'none');
    const L = ['## AgentRx: frozen diagnosis and the failed agent\'s own account', ''];
    if (!record.constraints_present) L.push('The worker left no usable `constraints.json`, so there is no diagnosis to freeze.', '');
    else {
      L.push('Recomputed after the worker finished, from its final constraints and a protected copy of the session.', '',
        '- Critical step: ' + step(record.critical_step),
        '- Constraints: fingerprint `' + record.fingerprint + '`, ' + record.rejected + ' rejected, ' + record.failures + ' failure(s)',
        '- Worker\'s own validation log: ' + (record.agent_reported === null ? 'absent'
          : record.agent_log_matches ? 'matches the recomputed result'
          : '**does not match** (it reported fingerprint `' + record.agent_reported.fingerprint + '`, critical step ' + step(record.agent_reported.critical_step) + ')'),
        '');
    }
    L.push(account.trimEnd(), '');
    console.log(L.join('\n'));
    return 0;
  }
  if (cmd === 'check') {
    const path = require('path'), crypto = require('crypto');
    const events = loadSession(arg('session'));
    const cs = JSON.parse(fs.readFileSync(arg('constraints'), 'utf8'));
    const log = runCheck(events, cs, vocabulary(events));

    // Every checked version is recorded for the reader. Nothing here decides the
    // answer: the step that runs after the agent recomputes it from the final
    // constraints (see `reveal`), so this file being writable does not matter.
    const histPath = path.join(path.dirname(path.resolve(arg('session'))), 'check_history.json');
    let hist = null;
    try { hist = JSON.parse(fs.readFileSync(histPath, 'utf8')); } catch {}
    if (!hist || !Array.isArray(hist.versions)) hist = { versions: [] };
    const fp = crypto.createHash('sha256').update(JSON.stringify(cs)).digest('hex').slice(0, 12);
    let v = hist.versions.find(x => x.fingerprint === fp);
    if (!v) {
      v = { version: hist.versions.length + 1, fingerprint: fp, constraints: cs.length,
            rejected: log.constraints_rejected.length,
            critical_step: log.critical_step ? { ordinal: log.critical_step.ordinal, constraint: log.critical_step.constraint } : null };
      hist.versions.push(v);
    }
    log.fingerprint = fp;
    log.history_path = histPath;
    log.constraints_path = path.resolve(arg('constraints'));
    log.version = { this_version: v.version, versions_checked: hist.versions.length };
    fs.writeFileSync(histPath, JSON.stringify(hist, null, 2));

    if (arg('out')) fs.writeFileSync(arg('out').replace(/\.md$/, '') + '.json', JSON.stringify(log, null, 2));
    emit(has('json') ? JSON.stringify(log, null, 2) : renderLog(log));
    return 0;
  }
  console.error('usage: check.cjs check|vocab|grader --session <f> --constraints <f>');
  return 2;
}

if (require.main === module) process.exit(main(process.argv));
module.exports = { runCheck, checkConstraint, validate, vocabulary, emitGrader, emitGradersYaml, vetGrader, loadHistory, evalExpr, loadSession };
