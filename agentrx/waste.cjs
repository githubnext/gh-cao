'use strict';
/**
 * Waste attribution: how many AI credits were spent while each constraint was
 * violated. Computes; never advises.
 *
 *   agentrx waste --session <session.jsonl> --log <validation_log.json> [--out waste.md]
 *
 * For every checked constraint, each violated interval [from, to) from the
 * validation log is priced by summing firewall.token_usage.aic over the priced
 * requests whose ordinal falls inside it. Recovered violations count too: a
 * retry loop that eventually succeeded still spent the credits.
 *
 * The union over all constraints is reported separately, so credits inside
 * overlapping intervals are never double-counted. These are credits spent
 * DURING a violation; they are an upper bound on what a fix saves, not a
 * measured saving.
 */
const fs = require('fs');

const r6 = (x) => Math.round(x * 1e6) / 1e6;

function attribute(events, log) {
  const priced = [];
  events.forEach((e, i) => {
    if (e.type === 'firewall.token_usage' && typeof e.data?.aic === 'number') priced.push([i, e.data.aic]);
  });
  const total = r6(priced.reduce((s, [, a]) => s + a, 0));
  const inAny = new Set();
  const rows = [];
  for (const r of log.results || []) {
    const iv = r.violation_intervals || [];
    if (!iv.length) continue;
    let aic = 0, requests = 0;
    for (const [o, a] of priced) {
      if (iv.some(([from, to]) => o >= from && o < to)) { aic += a; requests++; inAny.add(o); }
    }
    rows.push({ constraint: r.id, statement: r.statement, recovered: !!r.recovered,
                intervals: iv, requests, aic: r6(aic), share: total ? r6(aic / total) : null });
  }
  rows.sort((a, b) => b.aic - a.aic);
  const unionAic = r6(priced.filter(([o]) => inAny.has(o)).reduce((s, [, a]) => s + a, 0));
  const crit = log.critical_step ? log.critical_step.ordinal : null;
  const afterCritical = crit === null ? null
    : r6(priced.filter(([o]) => o >= crit).reduce((s, [, a]) => s + a, 0));
  return {
    total_aic: total, priced_requests: priced.length,
    during_any_violation: { aic: unionAic, share: total ? r6(unionAic / total) : null, requests: inAny.size },
    after_critical_step: crit === null ? null : { ordinal: crit, aic: afterCritical, share: total ? r6(afterCritical / total) : null },
    by_constraint: rows,
    context_carry: contextCarry(events),
  };
}

// ---------------------------------------------------------------------------
// Context carry. Most of an agent run's cost is not the step that does the
// work but the context every later request re-reads. Per model, fit the run's
// own per-token prices (input, output, cache read, cache write) by least
// squares over its priced requests. When the fit is exact the decomposition is
// a fact about this run, not an estimate; when it is not, carry is reported as
// unavailable.
//
// A request's context size is input + cache read + cache write tokens. The
// growth from one request to the next (same model) is what the turn in between
// added: tool outputs and the assistant's own text. That growth is written to
// cache once and re-read by every later request until the context shrinks
// (a compaction or a new session), so its carried cost is
//   growth × (cache-write price + cache-read price × later requests in that span).
// ---------------------------------------------------------------------------
const CLASSES = ['inputTokens', 'outputTokens', 'cacheReadInputTokens', 'cacheCreationInputTokens'];

function fitPrices(rows) {
  const k = 4;
  const A = Array.from({ length: k }, () => Array(k).fill(0)), b = Array(k).fill(0);
  for (const r of rows) for (let i = 0; i < k; i++) {
    b[i] += r.x[i] * r.aic;
    for (let j = 0; j < k; j++) A[i][j] += r.x[i] * r.x[j];
  }
  const M = A.map((row, i) => [...row, b[i]]);
  for (let i = 0; i < k; i++) {
    let p = i;
    for (let r = i + 1; r < k; r++) if (Math.abs(M[r][i]) > Math.abs(M[p][i])) p = r;
    [M[i], M[p]] = [M[p], M[i]];
    if (Math.abs(M[i][i]) < 1e-12) return null;            // a token class never varies
    for (let r = 0; r < k; r++) if (r !== i) {
      const f = M[r][i] / M[i][i];
      for (let c = i; c <= k; c++) M[r][c] -= f * M[i][c];
    }
  }
  const w = M.map((row, i) => row[k] / row[i]);
  const mean = rows.reduce((s, r) => s + r.aic, 0) / rows.length;
  let ssr = 0, sst = 0;
  for (const r of rows) {
    const p = r.x.reduce((s, x, i) => s + x * w[i], 0);
    ssr += (r.aic - p) ** 2; sst += (r.aic - mean) ** 2;
  }
  return { w, r2: sst ? 1 - ssr / sst : 1 };
}

function contextCarry(events, topN = 8) {
  const reqs = [];
  events.forEach((e, i) => {
    if (e.type !== 'firewall.token_usage' || typeof e.data?.aic !== 'number' || !e.data.usage) return;
    const u = e.data.usage;
    reqs.push({ i, model: e.data.model || 'unknown', aic: e.data.aic, x: CLASSES.map((c) => Number(u[c]) || 0) });
  });
  const out = { models: [], growth: [], rebuilds: [], unavailable: [] };
  const byModel = {};
  for (const r of reqs) (byModel[r.model] = byModel[r.model] || []).push(r);
  for (const [model, rs] of Object.entries(byModel)) {
    const fit = rs.length >= 6 ? fitPrices(rs) : null;
    if (!fit || fit.r2 < 0.999) {
      out.unavailable.push(`${model}: per-token prices could not be fitted exactly from ${rs.length} request(s)${fit ? ` (R² ${fit.r2.toFixed(4)})` : ''}; carry not attributed`);
      continue;
    }
    const [wIn, wOut, wCr, wCw] = fit.w;
    const comp = [0, 1, 2, 3].map((i) => rs.reduce((s, r) => s + r.x[i] * fit.w[i], 0));
    out.models.push({ model, requests: rs.length, r2: r6(fit.r2),
      price_per_million: { input: r6(wIn * 1e6), output: r6(wOut * 1e6), cache_read: r6(wCr * 1e6), cache_write: r6(wCw * 1e6) },
      aic_by_class: { input: r6(comp[0]), output: r6(comp[1]), cache_read: r6(comp[2]), cache_write: r6(comp[3]) } });
    const size = (r) => r.x[0] + r.x[2] + r.x[3];
    // Separate interleaved conversations (main agent, sub-agents, compacted
    // restarts) by cache continuity: a request that re-reads N cached tokens
    // continues the conversation whose context was about N tokens. The events
    // carry no conversation id, so this is the only evidence available.
    const chains = [];                    // each: array of request indices into rs
    const chainOf = [];
    rs.forEach((r, k) => {
      const cr = r.x[2];
      let best = -1, bestFit = 0;
      chains.forEach((ch, c) => {
        const s = size(rs[ch[ch.length - 1]]);
        if (!s || cr > s * 1.001) return;  // a prefix cannot exceed the previous context
        const fit = cr / s;
        if (fit >= 0.5 && fit > bestFit) { best = c; bestFit = fit; }
      });
      if (best < 0) { chains.push([k]); chainOf[k] = chains.length - 1; }
      else { chains[best].push(k); chainOf[k] = best; }
    });
    const later = [];
    for (const ch of chains) ch.forEach((k, j) => { later[k] = ch.length - 1 - j; });
    chains.forEach((ch, c) => {
      if (c === 0) return;
      const first = rs[ch[0]];
      out.rebuilds.push({ model, ordinal: first.i, to_tokens: size(first), requests: ch.length,
        cache_write_aic: r6(first.x[3] * wCw) });
    });
    out.contexts = (out.contexts || 0) + chains.length;
    // What each conversation cost in total, and the tool call that most
    // plausibly opened it (the nearest preceding task/agent launch).
    chains.forEach((ch, c) => {
      const first = rs[ch[0]];
      let opener = null;
      for (let j = first.i - 1; j >= 0 && j >= first.i - 400; j--) {
        const e = events[j];
        if (e.type === 'tool.execution_start' && /task|agent/i.test(e.data?.toolName || '')) {
          const inp = e.data?.input || {};
          opener = { ordinal: j, tool: e.data.toolName,
            detail: String(inp.agent_type || inp.description || inp.name || '').slice(0, 60) };
          break;
        }
      }
      (out.conversations = out.conversations || []).push({ model, conversation: c, first_ordinal: first.i,
        last_ordinal: rs[ch[ch.length - 1]].i, requests: ch.length,
        aic: r6(ch.reduce((s, k) => s + rs[k].aic, 0)), opened_after: c === 0 ? null : opener });
    });
    for (let k = 0; k < rs.length; k++) {
      const ch = chains[chainOf[k]], pos = ch.indexOf(k);
      if (pos === 0) continue;
      const prev = rs[ch[pos - 1]], cur = rs[k];
      const grew = size(cur) - size(prev);
      if (grew <= 0) continue;
      const tools = events.slice(prev.i + 1, cur.i)
        .filter((e) => e.type === 'tool.execution_start')
        .map((e) => {
          const inp = e.data?.input || e.data?.arguments || {};
          const what = inp.command || inp.path || inp.file_path || inp.url || '';
          return `${e.data?.toolName || '?'}${what ? ': ' + String(what).replace(/\s+/g, ' ').slice(0, 70) : ''}`;
        });
      out.growth.push({ model, context: chainOf[k], from: prev.i, to: cur.i, tokens: grew, later_requests: later[k],
        carried_aic: r6(grew * (wCw + wCr * later[k])), tools });
    }
  }
  out.growth.sort((a, b) => b.carried_aic - a.carried_aic);
  out.carried_total = r6(out.growth.reduce((s, g) => s + g.carried_aic, 0));
  out.top_growth = out.growth.slice(0, topN);
  delete out.growth;
  return out;
}

function renderCarry(c) {
  const L = ['', '## Context carry (computed)', ''];
  if (!c.models.length) { L.push(...c.unavailable.map((u) => '> not observable: ' + u)); return L; }
  L.push('Per-token prices fitted from this run\'s own requests (AIC per million tokens):', '');
  L.push('| model | requests | R² | input | output | cache read | cache write | AIC: output | AIC: cache read | AIC: cache write |', '|---|---|---|---|---|---|---|---|---|---|');
  for (const m of c.models) {
    const p = m.price_per_million, a = m.aic_by_class;
    L.push(`| \`${m.model}\` | ${m.requests} | ${m.r2} | ${p.input} | ${p.output} | ${p.cache_read} | ${p.cache_write} | ${a.output} | ${a.cache_read} | ${a.cache_write} |`);
  }
  L.push('', `Requests were separated into **${c.contexts} conversation(s)** by cache continuity (a request continues the conversation whose context its cache read matches): the main agent, sub-agents, and restarts after compaction.`, '');
  if ((c.conversations || []).length > 1) {
    L.push('| conversation | model | ordinals | requests | AIC | opened after |', '|---|---|---|---|---|---|');
    for (const v of [...c.conversations].sort((a, b) => b.aic - a.aic))
      L.push(`| ${v.conversation} | \`${v.model}\` | ${v.first_ordinal}–${v.last_ordinal} | ${v.requests} | ${v.aic} | ${v.opened_after ? `\`${v.opened_after.tool}\` at ${v.opened_after.ordinal}${v.opened_after.detail ? ' (' + v.opened_after.detail.replace(/\|/g, '/') + ')' : ''}` : (v.conversation === 0 ? 'run start' : 'no launching tool found (likely a restart)')} |`);
    L.push('');
  }
  L.push(`Context added by turns and re-read by later requests of the same conversation: **${c.carried_total} AIC** in total. Largest contributors (a turn's added tokens × (cache-write price + cache-read price × later requests in that conversation)):`, '');
  L.push('| conversation | turn (ordinals) | tokens added | later requests | carried AIC | tool calls between the two requests |', '|---|---|---|---|---|---|');
  for (const g of c.top_growth)
    L.push(`| ${g.context} | ${g.from}–${g.to} | ${g.tokens} | ${g.later_requests} | ${g.carried_aic} | ${g.tools.length ? g.tools.map((t) => '`' + t.replace(/`/g, "'").replace(/\|/g, '/') + '`').join('<br>') : '(assistant text only)'} |`);
  if (c.rebuilds.length) {
    const big = [...c.rebuilds].sort((a, b) => b.cache_write_aic - a.cache_write_aic).slice(0, 8);
    const sum = r6(c.rebuilds.reduce((s, r) => s + r.cache_write_aic, 0));
    L.push('', `Conversations after the first (sub-agents or restarts): ${c.rebuilds.length}, whose opening cache writes cost **${sum} AIC**. Largest:`, '');
    for (const r of big) L.push(`- ordinal ${r.ordinal} (\`${r.model}\`): opened with ${r.to_tokens} tokens, ${r.requests} request(s); opening cache write ${r.cache_write_aic} AIC`);
  }
  for (const u of c.unavailable) L.push('', '> not observable: ' + u);
  return L;
}

function render(w) {
  const L = ['# Waste attribution (computed)', ''];
  if (!w.priced_requests) {
    L.push('> not observable: no firewall.token_usage events carry `aic`, so no credit can be attributed.');
    return L.join('\n');
  }
  L.push(`**${w.total_aic} AIC across ${w.priced_requests} priced requests.**`, '');
  L.push(`- Spent while at least one constraint was violated: **${w.during_any_violation.aic} AIC** (${Math.round((w.during_any_violation.share || 0) * 100)}%, ${w.during_any_violation.requests} requests). Overlaps counted once.`);
  if (w.after_critical_step) L.push(`- Spent from the critical step (ordinal ${w.after_critical_step.ordinal}) to the end: **${w.after_critical_step.aic} AIC** (${Math.round((w.after_critical_step.share || 0) * 100)}%).`);
  L.push('', 'Upper bounds on what a fix could save, not measured savings.', '');
  L.push('| constraint | recovered | violated intervals (ordinals) | requests | AIC | share |', '|---|---|---|---|---|---|');
  for (const r of w.by_constraint)
    L.push(`| \`${r.constraint}\` | ${r.recovered ? 'yes' : 'no'} | ${r.intervals.slice(0, 4).map(([a, b]) => a + '–' + b).join(', ')}${r.intervals.length > 4 ? ` … (${r.intervals.length} intervals)` : ''} | ${r.requests} | ${r.aic} | ${Math.round((r.share || 0) * 100)}% |`);
  if (w.context_carry) L.push(...renderCarry(w.context_carry));
  return L.join('\n');
}

function main(argv, loadSession) {
  const arg = (n, d) => { const i = argv.indexOf('--' + n); return i > 0 ? argv[i + 1] : d; };
  const sessionPath = arg('session'), logPath = arg('log');
  if (!sessionPath || !logPath) {
    console.error('usage: agentrx waste --session <session.jsonl> --log <validation_log.json> [--out waste.md]');
    return 2;
  }
  loadSession = loadSession || require('./check.cjs').loadSession;
  const w = attribute(loadSession(sessionPath), JSON.parse(fs.readFileSync(logPath, 'utf8')));
  const md = render(w);
  const out = arg('out');
  if (out) {
    fs.writeFileSync(out, md);
    fs.writeFileSync(out.replace(/\.md$/, '') + '.json', JSON.stringify(w, null, 2));
    console.log('wrote ' + out);
  } else console.log(md);
  return 0;
}

module.exports = { attribute, contextCarry, fitPrices, render, main };
if (require.main === module) process.exit(main(process.argv));
