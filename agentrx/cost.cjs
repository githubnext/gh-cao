'use strict';
/**
 * Cost ledger: deterministic, evidence-based cost facts from a session.
 *
 * Computes; never advises. Every number is derived from events in the session
 * and cites the ordinals it came from. The agent interprets this ledger and
 * never recomputes cost from the raw trace.
 *
 * Currency is AIC (AI credits) on firewall.token_usage.aic. gh-aw also emits
 * model.baseline_estimate -- a counterfactual for what the same work would
 * have cost on a baseline model -- so "was this expensive?" has an answer in
 * the trace rather than an opinion.
 */

const num = (x) => (typeof x === 'number' && isFinite(x)) ? x : null;
const r6 = (x) => x === null ? null : Math.round(x * 1e6) / 1e6;

function cite(events, i) {
  const e = events[i], p = e.provenance || {};
  return { ordinal: i, type: e.type, index: p.index, path: p.path };
}

function build(events, topN = 5) {
  const at = (t) => events.map((e, i) => [e, i]).filter(([e]) => e.type === t);
  const led = { findings: [], unavailable: [] };

  const tok = at('firewall.token_usage');
  if (!tok.length) {
    led.unavailable.push('no firewall.token_usage events: per-request cost is not observable, so no cost finding can be grounded');
    return led;
  }

  let total = 0;
  const byModel = {};
  const rows = [];
  for (const [e, i] of tok) {
    const d = e.data || {}, u = d.usage || {};
    const aic = num(d.aic) || 0;
    total += aic;
    const m = d.model || '?';
    const b = byModel[m] = byModel[m] || { requests: 0, aic: 0, input: 0, output: 0, cacheRead: 0, cacheCreation: 0, durationMs: 0 };
    b.requests++; b.aic += aic; b.durationMs += num(d.durationMs) || 0;
    b.input += num(u.inputTokens) || 0;
    b.output += num(u.outputTokens) || 0;
    b.cacheRead += num(u.cacheReadInputTokens) || 0;
    b.cacheCreation += num(u.cacheCreationInputTokens) || 0;
    rows.push({ aic, i, model: m, durationMs: num(d.durationMs), usage: u, initiator: d.xInitiator });
  }
  for (const b of Object.values(byModel)) { b.aic = r6(b.aic); b.share = total ? r6(b.aic / total) : null; }
  led.totals = { aic_observed: r6(total), requests: tok.length, by_model: byModel };

  // --- baseline counterfactual
  const base = at('model.baseline_estimate')[0];
  if (base && num((base[0].data || {}).aic) !== null) {
    const bd = base[0].data;
    led.findings.push({
      id: 'baseline-comparison', metric: 'aic',
      fact: `observed ${total.toFixed(4)} AIC vs baseline estimate ${bd.aic.toFixed(4)} AIC on ${bd.baselineModel}`,
      observed_aic: r6(total), baseline_aic: r6(bd.aic), baseline_model: bd.baselineModel,
      ratio: bd.aic ? r6(total / bd.aic) : null, baseline_complete: bd.complete,
      evidence: [cite(events, base[1])],
    });
  } else {
    led.unavailable.push('no model.baseline_estimate: no counterfactual cost is available for this run');
  }

  // --- cache efficiency. Whether cacheRead is a SUBSET of inputTokens or
  // disjoint from it changes the answer ~2x. If no event states the basis,
  // report raw counts and decline to compute a ratio.
  // Only a flag stated ON the events being summed counts. usage.report is a
  // different source with its own convention; borrowing its flag for
  // firewall.token_usage produced a 2338% "cache reuse" on run 43546318228.
  const flags = new Set();
  let unflagged = 0;
  for (const [e] of tok) {
    const f = ((e.data || {}).usage || {}).inputTokensIncludeCache;
    if (typeof f === 'boolean') flags.add(f); else unflagged++;
  }
  if (unflagged) flags.add('unstated');
  const CR = Object.values(byModel).reduce((s, b) => s + b.cacheRead, 0);
  const CC = Object.values(byModel).reduce((s, b) => s + b.cacheCreation, 0);
  const IP = Object.values(byModel).reduce((s, b) => s + b.input, 0);
  let eff = null, basis;
  if (flags.size === 1 && flags.has(true) && IP > 0) { eff = CR / IP; basis = 'cacheRead / inputTokens (inputTokensIncludeCache=true)'; }
  else if (flags.size === 1 && flags.has(false) && CR + CC + IP > 0) { eff = CR / (CR + CC + IP); basis = 'cacheRead / (cacheRead + cacheCreation + input) (inputTokensIncludeCache=false)'; }
  else if (flags.has('unstated') && flags.size > 1) basis = 'undetermined: some priced requests state inputTokensIncludeCache and some do not';
  else if (flags.size > 1) basis = 'undetermined: priced requests disagree on inputTokensIncludeCache';
  else basis = 'undetermined: no priced request states inputTokensIncludeCache';
  // A share of prompt tokens cannot exceed 100%; if it does, the basis is wrong.
  if (eff !== null && !(eff >= 0 && eff <= 1)) { basis = `undetermined: stated basis gives an impossible ratio (${(eff * 100).toFixed(1)}%)`; eff = null; }
  led.findings.push({
    id: 'cache-efficiency', metric: 'working-set-rebuild-factor',
    fact: eff === null ? `cache basis ${basis}; raw counts only` : `${(eff * 100).toFixed(1)}% of prompt tokens served from cache`,
    efficiency: eff === null ? null : r6(eff), basis,
    cache_read: CR, cache_creation: CC, input: IP,
    evidence: tok.slice(0, 3).map(([, i]) => cite(events, i)),
  });

  // --- model routing deviations
  const dev = at('firewall.model_routing').filter(([e]) => {
    const d = e.data || {};
    return (Array.isArray(d.deviations) && d.deviations.length) ||
      (d.requestedModel && d.selectedModel && d.requestedModel !== d.selectedModel);
  });
  if (dev.length) {
    const pairs = {};
    for (const [e] of dev) { const d = e.data; const k = `${d.requestedModel} -> ${d.selectedModel}`; pairs[k] = (pairs[k] || 0) + 1; }
    led.findings.push({
      id: 'model-routing-deviation', metric: 'aic',
      fact: `${dev.length} request(s) not served by the requested model`,
      pairs, evidence: dev.slice(0, 4).map(([, i]) => cite(events, i)),
    });
  }

  // --- most expensive requests
  rows.sort((a, b) => b.aic - a.aic);
  const topShare = total ? rows.slice(0, topN).reduce((s, r) => s + r.aic, 0) / total : 0;
  led.findings.push({
    id: 'top-cost-requests', metric: 'aic',
    fact: `the ${Math.min(topN, rows.length)} most expensive requests are ${(topShare * 100).toFixed(1)}% of observed AIC`,
    requests: rows.slice(0, topN).map(r => ({ aic: r6(r.aic), model: r.model, durationMs: r.durationMs, initiator: r.initiator, ...cite(events, r.i) })),
  });

  // --- repeated identical tool calls
  const sigs = {};
  for (const [e, i] of at('tool.execution_start')) {
    const d = e.data || {};
    const k = (d.toolName || '?') + ' ' + JSON.stringify(d.input || {}).slice(0, 600);
    (sigs[k] = sigs[k] || []).push(i);
  }
  const rep = Object.entries(sigs).filter(([, v]) => v.length > 1).sort((a, b) => b[1].length - a[1].length);
  if (rep.length) {
    led.findings.push({
      id: 'repeated-identical-tool-calls', metric: 'trajectory-efficiency',
      fact: `${rep.reduce((s, [, v]) => s + v.length - 1, 0)} redundant invocation(s) across ${rep.length} identical call signature(s)`,
      signatures: rep.slice(0, 5).map(([k, v]) => ({ signature: k.slice(0, 160), times: v.length, evidence: v.slice(0, 4).map(i => cite(events, i)) })),
    });
  }

  // --- tool output volume entering context
  const starts = {};
  for (const [e, i] of at('tool.execution_start')) { const id = (e.data || {}).toolCallId; if (id != null) starts[id] = e; }
  const outs = at('tool.execution_complete').map(([e, i]) => {
    const d = e.data || {};
    return { bytes: d.output == null ? 0 : JSON.stringify(d.output).length, i, tool: ((starts[d.toolCallId] || {}).data || {}).toolName };
  }).filter(x => x.bytes > 0).sort((a, b) => b.bytes - a.bytes);
  if (outs.length) {
    const tot = outs.reduce((s, x) => s + x.bytes, 0);
    const top = outs.slice(0, topN).reduce((s, x) => s + x.bytes, 0);
    led.findings.push({
      id: 'largest-tool-outputs', metric: 'context-growth',
      fact: `${tot} bytes of tool output entered context; the largest ${Math.min(topN, outs.length)} are ${(top / tot * 100).toFixed(1)}%`,
      total_bytes: tot,
      largest: outs.slice(0, topN).map(x => ({ bytes: x.bytes, tool: x.tool, ...cite(events, x.i) })),
    });
  }

  // --- retries
  const retries = [...at('harness.retry'), ...at('engine.retry')];
  if (retries.length) {
    led.findings.push({
      id: 'retries', metric: 'retries',
      fact: `${retries.length} retry event(s) recorded`,
      evidence: retries.slice(0, 4).map(([, i]) => cite(events, i)),
    });
  }
  return led;
}

function render(led) {
  const L = ['# Cost ledger', ''];
  if (led.totals) {
    L.push(`**${led.totals.aic_observed} AIC observed across ${led.totals.requests} priced requests.**`, '');
    L.push('| model | requests | AIC | share | input | output | cache read | cache created |');
    L.push('|---|---:|---:|---:|---:|---:|---:|---:|');
    for (const [m, b] of Object.entries(led.totals.by_model).sort((a, b) => b[1].aic - a[1].aic)) {
      L.push(`| \`${m}\` | ${b.requests} | ${b.aic} | ${b.share === null ? '' : (b.share * 100).toFixed(1) + '%'} | ${b.input} | ${b.output} | ${b.cacheRead} | ${b.cacheCreation} |`);
    }
    L.push('');
  }
  for (const f of led.findings) {
    L.push(`## \`${f.id}\` — metric \`${f.metric}\``, f.fact);
    const ev = f.evidence || (f.requests || f.largest || []).map(x => x);
    if (ev.length) L.push('', 'evidence: ' + ev.map(c => `ordinal ${c.ordinal} (${c.type})`).join(', '));
    L.push('');
  }
  for (const u of led.unavailable) L.push(`> not observable: ${u}`);
  return L.join('\n');
}

module.exports = { build, render };
