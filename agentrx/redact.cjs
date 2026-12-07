'use strict';
/**
 * Redaction of the failed agent's stated reason. Deterministic.
 *
 * The same text can sit in a session in several encodings, and one occurrence
 * can mix them: raw; inside a JSON string (quotes and newlines escaped); inside
 * a JSON string inside a shell argument inside JSON (escaped twice); and with
 * any character written as a backslash-u escape (Go's encoder does this for <,
 * > and &, bash JSON payloads do it for apostrophes, ASCII-only encoders for
 * everything outside ASCII). So each reason becomes one pattern in which every
 * character matches any of its encodings.
 *
 *   node agentrx/redact.cjs --forms FORMS.json --dir DIR [--dir DIR ...]
 *     Rewrites, in place, every text file under each DIR that contains the
 *     reason. Files are only rewritten, never deleted. A missing DIR is skipped.
 */
const fs = require('fs');
const path = require('path');

const MASK = '[REDACTED: stated reason withheld]';

const quote = (s) => s.replace(/[.*+?^${}()|[\]\\/-]/g, '\\$&');
const jsonEscaped = (s) => JSON.stringify(s).slice(1, -1);
const unicodeEscapes = (c) => {
  const code = c.charCodeAt(0).toString(16).padStart(4, '0');
  return ['\\u' + code, '\\u' + code.toUpperCase()];
};

// One character in any encoding: as is, escaped once, or escaped twice.
function characterPattern(c) {
  const alternatives = new Set([c]);
  for (const once of [jsonEscaped(c), ...unicodeEscapes(c)]) {
    alternatives.add(once);
    alternatives.add(jsonEscaped(once));
  }
  const list = [...alternatives].sort((a, b) => b.length - a.length).map(quote);
  return list.length === 1 ? list[0] : '(?:' + list.join('|') + ')';
}

// A reason this short is redacted only where it stands alone, so that a word
// such as "Timeout" is withheld without rewriting "TimeoutError" or an event
// type such as "tool.Timeout" that the constraints are written against.
const SHORT = 8;
const IDENTIFIER = 'A-Za-z0-9_./-';
// Withholding a bare JSON literal would rewrite the values of the session itself.
const LITERAL = /^(?:true|false|null|-?\d+(?:\.\d+)?)$/;

// One regular expression source per reason. Every non-empty reason is withheld,
// whatever its length; only a bare JSON literal cannot be.
function forms(reasons) {
  const out = new Set();
  for (const reason of reasons) {
    const r = String(reason).trim();
    if (!r || LITERAL.test(r)) continue;
    let source = '';
    for (let i = 0; i < r.length; i++) source += characterPattern(r[i]);
    if (r.length < SHORT) source = '(?<![' + IDENTIFIER + '])' + source + '(?![' + IDENTIFIER + '])';
    out.add(source);
  }
  return [...out].sort((a, b) => b.length - a.length);
}

function redactText(text, list) {
  let count = 0;
  for (const source of list) {
    text = text.replace(new RegExp(source, 'g'), () => { count++; return MASK; });
  }
  return { text, count };
}

const isText = (buf) => buf.length < 20 * 1024 * 1024 && !buf.subarray(0, 8000).includes(0);

// Redact every text file under dir in place. Returns the number of occurrences removed.
function redactTree(dir, list) {
  if (!list.length || !fs.existsSync(dir)) return 0;
  let count = 0;
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) { count += redactTree(p, list); continue; }
    if (!e.isFile()) continue;
    const buf = fs.readFileSync(p);
    if (!isText(buf)) continue;
    const r = redactText(buf.toString('utf8'), list);
    if (r.count) { fs.writeFileSync(p, r.text); count += r.count; }
  }
  return count;
}

function main(argv) {
  const dirs = [];
  let formsPath = null;
  for (let i = 2; i < argv.length; i++) {
    if (argv[i] === '--forms') formsPath = argv[++i];
    else if (argv[i] === '--dir') dirs.push(argv[++i]);
  }
  if (!formsPath || !dirs.length) { console.error('usage: redact.cjs --forms FORMS.json --dir DIR [--dir DIR ...]'); return 2; }
  const list = JSON.parse(fs.readFileSync(formsPath, 'utf8'));
  if (!Array.isArray(list)) { console.error('redact: ' + formsPath + ' is not a list of forms'); return 2; }
  let count = 0;
  for (const d of dirs) count += redactTree(d, list);
  console.log(`redact: ${count} occurrence(s) of the stated reason removed from ${dirs.length} director${dirs.length === 1 ? 'y' : 'ies'}`);
  return 0;
}

module.exports = { MASK, forms, redactText, redactTree, isText };
if (require.main === module) process.exit(main(process.argv));
