# Constraint grammar

A constraint is JSON. It is evaluated by `check.cjs` over every prefix of the session's
event array, so its verdict can change as the run unfolds.

```json
{
  "id": "kebab-case-id",
  "statement": "one sentence a maintainer would agree the run must satisfy",
  "grounding": "the workflow-source line, or the session structure, this rests on",
  "applies_when": <boolean expression>,
  "holds_when":   <boolean expression>
}
```

- `applies_when` false → **unevaluable** (evidence absent). This is never a pass.
- `holds_when` true → **satisfied**, false → **violated**.
- A violation that later becomes satisfied again was **recovered** and is not critical.
- The **critical step** is computed, not chosen: the earliest ordinal at which a
  violation began that was still standing at the end of the run.

Write constraints as **current state** where recovery is possible ("every started tool
call has completed") and as **ever-happened** only when the event itself is the failure
("no egress request was denied"). An ever-happened constraint can never recover.

## Expressions — a JSON object with exactly one operator key

| operator | meaning |
|---|---|
| `{"lit": v}` | literal |
| `{"count": {"type": T, "where": F}}` | number of matching events |
| `{"exists": {"type": T, "where": F}}` | any matching event |
| `{"values": {"type": T, "field": P, "where": F}}` | list of field values |
| `{"first": {...same}}` / `sum` / `max` / `min` | reductions |
| `{"pluck": {"type": T, "eventWhere": F, "list": P, "where": F, "field": P, "reduce": "first"\|"count"}}` | reach inside a list carried by an event: `eventWhere` picks the events, `list` is the list path on them, `where` picks list items, `field` is read from each item (paths in `where`/`field` are relative to the item) |
| `{"len": X}` `{"distinct": X}` | list size / unique |
| `{"setdiff": [A, B]}` `{"intersect": [A, B]}` | list algebra (e.g. correlate toolCallIds) |
| `{"add"\|"sub"\|"mul"\|"div": [A, B]}` | arithmetic; unknown operand → null |
| `{"eq"\|"ne"\|"gt"\|"gte"\|"lt"\|"lte": [A, B]}` | comparison; unknown never compares true |
| `{"and": [...]}` `{"or": [...]}` `{"not": X}` `{"isNull": X}` `{"in": [X, LIST]}` | logic |

`T` is a type string or a list of them. `P` is a dotted path from the event root:
`"data.success"`, `"data.input.command"`, `"provenance.path"`.

**Wildcards.**
- In a type, `*` matches any characters: `"firewall.*"` is every firewall event,
  `"tool.execution_*"` is starts and completes, `"*"` is everything.
- In a path, a `*` segment stands for any one key: `"data.usage.*"` is every field
  under `usage`. The result is a list, so a filter on it means "some field satisfies"
  (`{"data.usage.*": {"gt": 0}}`), and `values`/`sum` collect all of them.
- A pattern that matches nothing in this session is rejected, like an unknown name.

## Filters `F` — `{path: condition}`, all ANDed

Conditions: `eq ne in nin contains icontains regex gt gte lt lte exists isNull`.

**Absence rule.** Every condition except `exists` and `isNull` is false when the field is
missing. An absent field is unknown — not "a value that differs".

## Validation

Before anything runs, every event type and field path a constraint names is checked
against the vocabulary of *this* session. A constraint naming something the session does
not carry is rejected with the reason, and never executes.

## Example

```json
{
  "id": "tool-calls-complete",
  "statement": "Every tool call that starts is completed",
  "grounding": "session structure: tool.execution_start.toolCallId pairs with tool.execution_complete",
  "applies_when": {"exists": {"type": "tool.execution_start"}},
  "holds_when": {"eq": [
    {"len": {"setdiff": [
      {"values": {"type": "tool.execution_start", "field": "data.toolCallId"}},
      {"values": {"type": "tool.execution_complete", "field": "data.toolCallId"}}]}},
    {"lit": 0}]}
}
```
