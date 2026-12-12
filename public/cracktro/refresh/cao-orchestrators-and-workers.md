---
name: cracktro-refresh-cao-orchestrators-and-workers
description: Recompute the source-measured data on the cracktro "Orchestrators choose where to work; workers do one job and can only narrow policy" slide and update deck/cao-orchestrators-and-workers.js.
---

# Refresh: cao-orchestrators-and-workers

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `docs/orchestrators-and-workers.md` | `$REPO` | Both lanes, envelope, ownership test | role text, envelope shape, "never promote" rule |
| `.github/workflows/self-care.md` | `$REPO` | Orchestrator lane | `dispatch-workflow` list and `max`; live-only discovery |
| `.github/workflows/self-care-glossary.md` | `$REPO` | Worker lane example | `workflow_dispatch` inputs; `create-pull-request` limits |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | Measured strip | worker count, `dispatch-workflow` declarations, review-expression routing |

## 1. Slide

- File `public/cracktro/deck/cao-orchestrators-and-workers.js`, root `section.slide.cow`, CSS prefix `.cow`.
- Evidence literals pinned at `SHA`: docs L17-19, L23-33, L37-47, L51-60; self-care.md L96-99, L109-111;
  self-care-glossary.md L7-21, L104-116.
- Labels: "resolve 22 workers", "dispatch-workflow, max 22", lane title "WORKER · 1 of 22", bar "campaign · 22 workers, review",
  worker "1 draft PR · docs/glossary.md", bar "worker · 1 file".
- Measured strip (`workers 22 · can dispatch 0 · route via review 22 of 22`), speaker notes `Measured:` line,
  slides.md Summary and Captions.

## 2. Window & snapshot

Static source survey at the pinned revision `e1f901e0` (snapshot 2026-12-11). There is no time window; refreshing
means re-surveying at a new pinned SHA. These are declarations, not observed runs.

## 3. Sources

Git objects at the pinned SHA only; no API calls.

## 4. Queries

```bash
SHA=e1f901e0d787aeea6f51c3172fcecb0ce17ee848
n=0; d=0; r=0; p=0
for f in $(git ls-tree --name-only $SHA .github/workflows/ | grep 'self-care-.*\.md$'); do
  n=$((n+1)); src=$(git show $SHA:$f)
  grep -q 'dispatch-workflow' <<<"$src" && d=$((d+1))
  grep -q "(inputs.safe_output_mode || 'review') == 'review'" <<<"$src" && r=$((r+1))
  grep -q 'create-pull-request:' <<<"$src" && p=$((p+1))
done
echo workers=$n dispatch=$d review=$r pr=$p   # baseline: workers=22 dispatch=0 review=22 pr=19
git show $SHA:.github/workflows/self-care.md | sed -n 96,99p   # max: 22
git show $SHA:.github/workflows/self-care-glossary.md | sed -n 104,116p
```

## 5. Update steps

1. Move `SHA` in the slide and the Evidence `verified:` line together; rerun §4.
2. If the worker count changes, update every "22" label in §1, the dispatch excerpt and the notes.
3. If any worker declares `dispatch-workflow` or drops the review expression, rewrite the claim; do not only relabel.
4. Run `node .agents/skills/cracktro/refresh/evidence.mjs repin` and fix excerpts by hand.

## 6. Validation

```bash
S=.agents/skills/cracktro; node --check public/cracktro/deck/cao-orchestrators-and-workers.js
node $S/scaffold.mjs --validate-sources && node $S/refresh/evidence.mjs
node $S/verify/overflow.mjs <deck-url> cao-orchestrators-and-workers
node $S/verify/shoot.mjs <deck-url> cao-orchestrators-and-workers --theme dark
node $S/story/check.mjs --deck public/cracktro --slides .github/cracktro/slides.md
```

## 7. Pitfalls

- Say 22 workers, never 23: the orchestrator `self-care.md` does not match `self-care-*.md`.
- These are source declarations; do not present them as run counts. Runs are not work.
- The docs envelope example uses `acme/*` repositories; the slide card shows field names, not those values.

## Story

```json story
{
  "id": "cao-orchestrators-and-workers",
  "intent": {
    "problem": "Readers meeting CAO cannot tell which part chooses repositories and which part changes them, so they cannot judge where authority could leak.",
    "outcome": "A reader can apply the ownership test and say why no worker can widen its own reach or turn review into live.",
    "source": "inferred",
    "provenance": ["docs/orchestrators-and-workers.md:17-19", "docs/orchestrators-and-workers.md:23-33", "docs/orchestrators-and-workers.md:37-60", ".github/workflows/self-care.md:96-99", ".github/workflows/self-care-glossary.md:7-21", ".github/workflows/self-care-glossary.md:104-116"],
    "mechanism": "The orchestrator discovers, ranks, caps and dispatches its declared workers; dispatch is its only write. It hands each worker one control envelope without a token, discovery query or dispatch permission. A worker validates it, analyzes only target_repo and writes only through declared safe outputs whose target is routed by the review expression.",
    "beneficiaries": "Platform teams evaluating CAO; CAO maintainers deciding where new behavior belongs",
    "success": ["A first-time reader can sort a new behavior into orchestrator or worker with the ownership test.", "0 of 22 self-care workers declare dispatch-workflow", "22 of 22 route outputs through the review expression"],
    "questions": ["Who chooses where agents act?", "What can a worker do with what it is handed?"],
    "evolution": [{ "when": "2026-12-11", "change": "Worker sources surveyed at e1f901e0" }]
  },
  "evidence": [
    { "id": "roles", "level": "mechanism", "claim": "The orchestrator is the policy authority and its only write-capable safe output is dispatching declared workers.", "value": "docs L23-33", "source": "docs/orchestrators-and-workers.md:23-33 @ e1f901e0", "window": "source at e1f901e0", "snapshot": "2026-12-11", "uncertainty": "product documentation" },
    { "id": "dispatch", "level": "mechanism", "claim": "The self-care orchestrator declares only dispatch-workflow, to 22 named workers, max 22.", "value": "22 workflows, max 22", "source": ".github/workflows/self-care.md:96-99 @ e1f901e0", "window": "source at e1f901e0", "snapshot": "2026-12-11", "uncertainty": "policy unchanged at HEAD" },
    { "id": "envelope", "level": "mechanism", "claim": "A worker receives one target, a mode and a review destination; no token, discovery query or dispatch permission.", "value": "docs L51-60; glossary inputs L7-21", "source": "docs/orchestrators-and-workers.md:51-60 and .github/workflows/self-care-glossary.md:7-21 @ e1f901e0", "window": "source at e1f901e0", "snapshot": "2026-12-11", "uncertainty": "docs example uses an acme repository" },
    { "id": "narrow", "level": "mechanism", "claim": "self-care-glossary may open one draft PR touching only docs/glossary.md, routed to the review repository unless live.", "value": "max 1, max-patch-files 1, allowed-files docs/glossary.md, draft true", "source": ".github/workflows/self-care-glossary.md:104-116 @ e1f901e0", "window": "source at e1f901e0", "snapshot": "2026-12-11", "uncertainty": "one worker shown; the others differ in allowed files" },
    { "id": "survey", "level": "outcome", "claim": "Across all self-care worker sources, none can dispatch and all route outputs through the review expression.", "value": "22 workers; 0 declare dispatch-workflow; 22 of 22 use (inputs.safe_output_mode || 'review') == 'review'; 19 declare create-pull-request", "source": "git show e1f901e0:.github/workflows/self-care-*.md, grep per file", "window": "source at e1f901e0", "snapshot": "2026-12-11", "uncertainty": "static declarations, not observed run behavior" }
  ],
  "workflows": ["self-care"],
  "status": "measured",
  "band": { "id": "product", "role": "Release" },
  "headline": "Orchestrators choose where to work; workers do one job and can only narrow policy",
  "kicker": "The product · orchestrators and workers",
  "narrative": {
    "patterns": ["prevention"],
    "thesis": "Authority only shrinks on the way down: the orchestrator's one write is dispatch, the envelope carries no token or dispatch right, and none of the 22 self-care workers can dispatch or turn review into live.",
    "structure": "parallel",
    "techniques": ["personification", "specificity"],
    "beats": [
      { "assertion": "Two lanes: one orchestrator, one worker of 22.", "evidence": ["roles"], "visual": "dim swimlanes" },
      { "assertion": "The orchestrator dispatches one envelope; token, discovery query and dispatch permission are not in it.", "evidence": ["dispatch", "envelope"], "visual": "dispatch wire and envelope card with struck-out lines" },
      { "assertion": "The worker validates, analyzes only its target and emits declared outputs.", "evidence": ["envelope", "narrow"], "visual": "worker lane lights" },
      { "assertion": "Policy narrows from campaign to envelope to one file.", "evidence": ["dispatch", "narrow"], "visual": "narrowing bars" },
      { "assertion": "Results return; review never becomes live; 0 of 22 workers can dispatch.", "evidence": ["survey"], "visual": "return loop and red rule" }
    ],
    "limits": ["Counts are declarations in source, not observed runs.", "Shows one campaign, SelfCare; other campaigns are out of scope.", "The glossary worker is one example; other workers allow different files."]
  },
  "layout": "Swimlane hand-off loop: orchestrator lane left, worker lane right, the control envelope lane between with a narrowing aperture beneath and a result loop along the bottom.",
  "transitionIn": "Who acts.",
  "transitionOut": "A ward round that never misses a shift",
  "interaction": "Step through four beats; a token rides the dispatch wire; click lane nodes or the envelope for pinned source; hover the bars for their declarations.",
  "reconsider": ["docs/orchestrators-and-workers.md changes", "a self-care worker gains dispatch-workflow or loses the review expression", "the worker count changes"],
  "visualization": {
    "takeaway": "Authority only narrows from orchestrator to worker: 0 of 22 workers can dispatch, 22 of 22 route through review.",
    "audience": "Platform engineers who know GitHub Actions but not CAO.",
    "data": "22 workers; 0 dispatch; 22 of 22 review routing; glossary worker max 1 PR, 1 file",
    "intent": ["flow"],
    "patterns": ["overview-to-detail", "transformation"],
    "inventory": "product band neighbours: hub fan-out, terminal, transform pipeline; the only swimlane in the product band (self-care-hand-offs is a swimlane in another band)"
  },
  "concepts": [
    { "stars": 5, "name": "Ownership-test sorting quiz", "metaphor": "a mail sorter with two slots", "mechanics": "Behaviors drop one by one and the reader predicts orchestrator or worker.",
      "scores": { "intent": 2, "mapping": 2, "evidence": 1, "surprise": 2, "comprehension": 2, "originality": 2, "feasibility": 3 },
      "visual": { "techniques": ["custom:sorter"], "composition": "single", "animation": "staged-transition", "scores": { "perception": 2, "accuracy": 2, "memorability": 2, "accessibility": 2, "originality": 2, "performance": 3 } } },
    { "stars": 7, "name": "Two lanes, one envelope that only shrinks", "metaphor": "a sealed work order passed through a hatch", "mechanics": "Orchestrator and worker lanes; a token carries the envelope across; struck-out token, discovery query and dispatch permission; narrowing bars; result loop back.",
      "scores": { "intent": 3, "mapping": 3, "evidence": 3, "surprise": 2, "comprehension": 3, "originality": 2, "feasibility": 3 },
      "visual": { "techniques": ["swimlane", "flow-diagram", "funnel"], "composition": "single", "animation": "progressive-reveal", "scores": { "perception": 3, "accuracy": 3, "memorability": 2, "accessibility": 2, "originality": 2, "performance": 3 } },
      "selected": true, "rationale": "Shows both roles, the exact hand-off and the narrowing in one frame, grounded on pinned source; the org chart repeats the roster slide." },
    { "stars": 9, "name": "1 + 22 org chart", "metaphor": "a manager and a team", "mechanics": "One orchestrator node with 22 worker leaves, each labeled with its allowed files.",
      "scores": { "intent": 2, "mapping": 2, "evidence": 3, "surprise": 1, "comprehension": 2, "originality": 1, "feasibility": 3 },
      "visual": { "techniques": ["tree-diagram"], "composition": "single", "animation": "progressive-reveal", "scores": { "perception": 2, "accuracy": 3, "memorability": 1, "accessibility": 2, "originality": 1, "performance": 3 } } }
  ],
  "review": {
    "stage": "plan",
    "reviewer": "self",
    "scores": { "intent": 3, "mechanism": 3, "grounding": 3, "significance": 2, "metaphor": 2, "delight": 2, "visual": 3, "originality": 2, "honesty": 3, "coherence": 3 },
    "notes": "Self review on light and dark captures of the peak. Release: follows the policy pipeline, hands off to the inspiration interlude.",
    "tests": {
      "removal": "Without the envelope the hand-off has no content; without the bars narrowing is only asserted. Pass.",
      "substitution": "Worker count, declared outputs and glossary limits are specific to SelfCare at e1f901e0. Pass.",
      "causality": "Claims declarations only, not observed run behavior. Pass.",
      "diversity": "Only swimlane in the product band. Pass.",
      "encoding": "Bar widths are ordinal (wider = broader), labelled directly; no quantitative scale implied. Pass."
    }
  },
  "metaphor": {
    "world": "a sealed work order passed through a hatch",
    "mapping": [
      { "source": "dispatcher's desk", "target": "orchestrator lane" },
      { "source": "work order", "target": "control envelope" },
      { "source": "what is not in the envelope", "target": "token, discovery query, dispatch permission" },
      { "source": "technician", "target": "worker, one of 22" },
      { "source": "job sheet limits", "target": "declared safe outputs: one draft PR, one file" }
    ],
    "mechanics": [
      "revelation: lanes, envelope, worker, narrowing, return loop, one beat each",
      "animation: a token rides the dispatch wire; dashes flow on the return loop, clamped to animationLoops",
      "visualization: narrowing bars from campaign to envelope to worker",
      "evidence: every lane node and the envelope open pinned sources"
    ]
  }
}
```
