---
name: cracktro-refresh-accessibility-checker
description: Recompute the measured data on the cracktro "Sixteen accessibility fixes merged, most six lines long; one text-spacing barrier resists" slide and update deck/accessibility-checker.js.
---

# Refresh: accessibility checker

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-accessibility-checker.md` | `$REPO` | worker; audits the rendered docs site, then opens one draft PR or calls noop | PRs labelled `self-care:accessibility-checker`: open/merge/close times, changed lines, files, titles, bodies, comments |

## 1. Slide

- File `public/cracktro/deck/accessibility-checker.js`, CSS prefix `.xa` (never `.ac`: the runtime's `.ac` dims to .45).
- `PRS`: one token per PR, `<number>:<hours after 2026-11-11T00:00Z opened>:<hours to merge or close>:<changed lines>:<files>:<m|c>`. The `measured` values, medians, chips, dot plot, merge-time strip, `STEPS`, notes and reading tables derive from it.
- `TEXT_SPACING`: the WCAG 1.4.12 attempts (#21128, #21604, #22036). `RETRIES`: closed → merged pairs, matched by title.
- `evSafe` (workflow lines 114-127) and `evFix` (lines 285-291) at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`; `evRetry` (#22002 body) and `evSpacing` (#22036 body) quote PR bodies verbatim.
- Hard-coded strings to recheck: "0.3 h to 81.5 h" (chip 2), "+75 / −1" and merge date (evRetry), "18–27 px taller hero" (chip 4, evSpacing), the retry labels, heading and slides.md Summary/Captions/Steps.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by PR creation). Snapshot 2026-12-11 (19:10Z). Plot axis 744 h (Nov 11 00:00Z → Dec 12 00:00Z).
- Roll forward: keep a 31-day window ending on the snapshot day; rescale `HMAX` and the date labels in `dates`. If a 1.4.12 fix merges, the "resists" beat ends: remake (see `reconsider`).

## 3. Sources

- PRs: `gh pr list` by label `self-care:accessibility-checker` (title prefix `[self-care:accessibility-checker]` agrees).
- Close reasons: `gh pr view <n> --json comments,reviews` on every closed PR; only claim "without a comment" if both are empty.
- Retry pairs: match a closed PR to a later merged PR fixing the same barrier by title and body; say "matched by title".
- Workflow lines: the source at the pinned SHA.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh pr list -R "$REPO" --state all --limit 200 \
  --search 'label:self-care:accessibility-checker created:2026-11-11..2026-12-11' \
  --json number,state,isDraft,createdAt,mergedAt,closedAt,additions,deletions,changedFiles,title > a11y-prs.json
jq 'length' a11y-prs.json                                          # 24
jq 'group_by(.state)|map({(.[0].state):length})|add' a11y-prs.json # MERGED 16, CLOSED 8
jq -r '.[]|[.number,
  (((.createdAt|fromdate)-("2026-11-11T00:00:00Z"|fromdate))/3600*10|round/10),
  ((((.mergedAt // .closedAt)|fromdate)-(.createdAt|fromdate))/3600*100|round/100),
  (.additions+.deletions), .changedFiles, (if .state=="MERGED" then "m" else "c" end)]|map(tostring)|join(":")' a11y-prs.json | sort -n
for n in 21128 21604 22036; do gh pr view $n -R "$REPO" --json state,closedAt,comments,reviews --jq '[.state,.closedAt,(.comments|length),(.reviews|length)]|@tsv'; done   # CLOSED, 0, 0
gh pr view 22002 -R "$REPO" --json mergedAt,additions,deletions   # 2026-11-30, +75/-1
```

Baseline: 24 PRs, all draft: 16 merged, 8 closed, 0 open. Merged: median 6 changed lines (1-76), median 1 file (max 3), median 7.4 h to merge (0.29-81.5 h, mean 11.9 h). Retries: #20701 → #20744, #21216 → #21356, #21146 → #22002. WCAG 1.4.12: #21128 (closed 11-17), #21604 (11-27), #22036 (12-02), each proposing a 16:9 `min-height` that makes the hero 18-27 px taller, each closed with 0 comments and 0 reviews. Context only: 1,705 runs (1,298 success, 90 failure, 317 cancelled).

## 5. Update steps

1. Rebuild `PRS` from the jq token output; set `TEXT_SPACING` and `RETRIES` by reading titles.
2. Update chip 2's range, `evRetry.outcome` and `evSpacing.outcome`; re-quote PR body lines verbatim if they changed.
3. Update the heading (here and in slides.md), Summary, Captions and Steps; keep the "Measured:" sentence in the notes.
4. Re-pin workflow lines with `refresh/evidence.md` if the file moved; recheck that line 123 is still `max-patch-files` and lines 285-291 still ask for the smallest change, a re-audit and one PR or noop.

## 6. Validation

```sh
node --check public/cracktro/deck/accessibility-checker.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" accessibility-checker
node .agents/skills/cracktro/verify/shoot.mjs "$URL" accessibility-checker --out "$TMPDIR/xa"
```

## 7. Pitfalls

- Runs are dispatches, not work; never chart the 1,705 runs as output.
- The label search is a lower bound; say so.
- Do not say why the 1.4.12 PRs were closed: no comment or review records it. Do not claim the barrier is still on main without re-auditing.
- Retry pairs are matched by title; keep that qualifier.
- No independent audit confirms WCAG conformance; merged fixes are the worker's own claims plus maintainer merge.
- Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "accessibility-checker",
  "intent": {
    "problem": "Accessibility barriers on the rendered docs site go unnoticed between releases.",
    "outcome": "One small, re-audited WCAG 2.2 AA fix lands as a draft PR when a real barrier exists; otherwise nothing.",
    "mechanism": "Browser audit with pinned axe-core 4.13.0, keyboard traversal, light/dark schemes, 320px reflow and motion checks on up to 8 pages; picks the single highest-impact Blocker/Serious finding; re-audits before opening a PR.",
    "beneficiaries": "docs readers using assistive tech or keyboard; maintainers who review one tiny diff",
    "success": [
      "merged fixes that remove a measured barrier (implicit)",
      "noop when nothing qualifies (implicit)"
    ],
    "evolution": [
      {
        "when": "2026-11-30",
        "change": "Animation pause control retried after closed #21146 and merged as #22002"
      }
    ],
    "questions": [
      "Does it find real barriers or noise?",
      "How small and how fast are its fixes?",
      "What happens when a fix is wrong?"
    ],
    "provenance": [
      ".github/workflows/self-care-accessibility-checker.md lines 114-127 and 285-291 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "PR bodies #21146, #22002, #21128, #21604, #22036"
    ],
    "source": "inferred",
    "source_lines": ".github/workflows/self-care-accessibility-checker.md:4,34,77-83,114-128,214-291"
  },
  "evidence": [
    {
      "id": "a11y-prs",
      "level": "activity",
      "claim": "Draft PRs opened in the window",
      "value": "24 opened, 16 merged, 8 closed unmerged, 0 open",
      "source": "gh pr list --search 'label:self-care:accessibility-checker created:2026-11-11..2026-12-11' (label and body-marker counts agree)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "lower bound",
      "derived_from": "raw/pr-label-accessibility-checker.json"
    },
    {
      "id": "a11y-merge-time",
      "level": "outcome",
      "claim": "Time from opening to merge for the 16 merged PRs",
      "value": "median 7.4 h, mean 11.9 h, range 0.29-81.5 h",
      "source": "mergedAt-createdAt over merged PRs",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "n=16",
      "derived_from": "raw/pr-label-accessibility-checker.json"
    },
    {
      "id": "a11y-size",
      "level": "mechanism",
      "claim": "Fixes stay tiny",
      "value": "median 6 changed lines and 1 file; max 76 lines, 3 files (cap: max-patch-files 4)",
      "source": "additions+deletions, files",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "none",
      "derived_from": "raw/pr-label-accessibility-checker.json; source l.114-128"
    },
    {
      "id": "a11y-example",
      "level": "outcome",
      "claim": "A rejected fix came back better and merged",
      "value": "#21146 animation pause control (67 lines) closed, then #22002 (+75/-1) merged 2026-11-30",
      "source": "gh pr view 21146 / 22002",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "none",
      "derived_from": "raw/pr-label-accessibility-checker.json"
    },
    {
      "id": "a11y-retries",
      "level": "outcome",
      "claim": "Closed fixes that came back and merged",
      "value": "#20701 -> #20744 (glow loop), #21216 -> #21356 (link underline), #21146 -> #22002 (pause control)",
      "source": "PR titles in the window",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "pairs matched by title",
      "derived_from": "raw/pr-label-accessibility-checker.json"
    },
    {
      "id": "a11y-unresolved",
      "level": "outcome",
      "claim": "Text-spacing (WCAG 1.4.12) barrier still open after 3 closed attempts",
      "value": "#21128, #21604, #22036 all closed unmerged without comment or review; each proposed a 16:9 min-height that makes the hero 18-27 px taller at 1200-1920 px",
      "source": "gh pr view 21128 / 21604 / 22036 --json body,comments,reviews",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "barrier presence on main not re-verified",
      "derived_from": "raw/pr-label-accessibility-checker.json"
    },
    {
      "id": "a11y-runs",
      "level": "context",
      "claim": "Runs vs failures",
      "value": "1705 runs: 1298 success, 90 failure, 317 cancelled; 9 [aw] failure issues (1 open #22466)",
      "source": "actions runs API (date slices); footer-marker issue search",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "a run is not work",
      "derived_from": "raw/runs-self-care-accessibility-checker.jsonl"
    }
  ],
  "workflows": [
    "self-care-accessibility-checker"
  ],
  "status": "measured",
  "band": {
    "id": "experience",
    "role": "peak"
  },
  "headline": "Sixteen accessibility fixes merged, most six lines long; one text-spacing barrier resists",
  "narrative": {
    "patterns": [
      "breakthrough",
      "unfinished"
    ],
    "thesis": "The accessibility worker opened 24 draft PRs, 16 merged with a median of 6 changed lines and 7.4 hours to merge; one WCAG 1.4.12 text-spacing barrier stayed open after 3 closed attempts.",
    "structure": "tension",
    "techniques": [
      "specificity",
      "juxtaposition"
    ],
    "beats": [
      {
        "assertion": "24 draft PRs opened in a month.",
        "evidence": [
          "a11y-prs"
        ],
        "visual": "playhead drops 24 dots in by open date and changed lines (log)"
      },
      {
        "assertion": "16 merged; median fix 6 lines, 1 file.",
        "evidence": [
          "a11y-prs",
          "a11y-size"
        ],
        "visual": "merged dots fill, closed hollow; median-6 reference line"
      },
      {
        "assertion": "Median 7.4 hours to merge.",
        "evidence": [
          "a11y-merge-time"
        ],
        "visual": "hours-to-merge strip plot with median line"
      },
      {
        "assertion": "Three closed fixes came back and merged.",
        "evidence": [
          "a11y-retries",
          "a11y-example"
        ],
        "visual": "retry arcs from closed to merged dots"
      },
      {
        "assertion": "Three 1.4.12 attempts asked for a taller hero and were closed without comment.",
        "evidence": [
          "a11y-unresolved"
        ],
        "visual": "dashed orange rings joined into one lane ending '3 attempts, 0 merged'"
      }
    ],
    "limits": [
      "24 is a lower bound (label search); retry pairs matched by title.",
      "Closed PRs carry no comment; the reason is unrecorded.",
      "WCAG 1.4.12 barrier presence on main not re-verified.",
      "No independent audit confirms the site now conforms; runs are not work."
    ]
  },
  "layout": "Measured chart that animates into evidence: a dot plot of the 24 PRs (open date x changed lines, log) sorts into 16 merged around a 6-line median, a hours-to-merge strip appears, retry arcs link closed fixes to their merged successors, and one dashed orange lane isolates three closed WCAG 1.4.12 attempts.",
  "transitionIn": "After two quiet checks, the worker whose fixes reach the site.",
  "transitionOut": "Fixes are small; brand consistency is harder to land.",
  "interaction": "Evidence buttons open workflow lines 114-127 (safe output) and 285-291 (smallest change, re-audit), PR #22002 and PR #22036.",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "A zero-output worker starts producing accepted PRs, or a producing worker stops",
    "Policy changes the worker list, cadence gate or target modes"
  ],
  "visualization": {
    "takeaway": "The accessibility worker lands tiny, fast fixes and retries well; it stalls only where a fix needs a design decision.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "24 PRs with open time, outcome, changed lines, files and hours to merge; measured",
    "intent": [
      "distribution",
      "temporal"
    ],
    "patterns": [
      "reveal",
      "anomaly"
    ],
    "inventory": "experience band neighbour pages-health is a playhead monitor with KPI tiles; this is the only dot plot of PRs by size with retry arcs"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "PR dot plot with a stuck lane",
      "metaphor": "none",
      "mechanics": "A playhead drops each PR in by open date and size; the chart sorts merged from closed, adds merge time, links retries and isolates the 1.4.12 lane.",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 3,
        "surprise": 2,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "strip-plot",
          "dot-plot",
          "big-number",
          "timeline"
        ],
        "composition": "juxtaposed",
        "animation": "playhead",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Every mark is a real PR; size, outcome and retries share one chart, so the stuck lane stands out against the merged cluster."
    },
    {
      "stars": 7,
      "name": "Ramp builder",
      "metaphor": "a crew adding small ramps to a building; one doorway needs the wall moved",
      "mechanics": "Each merged PR adds a ramp; the 1.4.12 doorway shows three rejected blueprints.",
      "scores": {
        "intent": 3,
        "mapping": 2,
        "evidence": 1,
        "surprise": 2,
        "comprehension": 3,
        "originality": 3,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "illustration"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 3,
          "accessibility": 2,
          "originality": 3,
          "performance": 2
        }
      },
      "rationale": "Memorable, but drops size and time data."
    },
    {
      "stars": 9,
      "name": "Bars by size",
      "metaphor": "none",
      "mechanics": "24 horizontal bars sized by changed lines settle into merged and closed groups.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 2,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "bar-chart"
        ],
        "composition": "single",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 1,
          "accessibility": 2,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "The 76-line outlier dwarfs the 6-line median on a linear bar; loses time and retries."
    }
  ],
  "metaphor": {
    "world": "none",
    "mapping": [],
    "mechanics": []
  },
  "review": {
    "stage": "plan",
    "reviewer": "self",
    "scores": {
      "intent": 3,
      "mechanism": 3,
      "grounding": 3,
      "significance": 3,
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Peak of the experience band: the one worker whose fixes reach the site. Measured on every PR; limits (title-matched retries, unrecorded close reasons, barrier not re-verified) stated on slide and in notes.",
    "tests": {
      "removal": "No metaphor; the chart stands alone. Pass.",
      "substitution": "Specific to this worker's PRs and the 1.4.12 barrier. Pass.",
      "causality": "Small size is tied to the prompt (L285) and safe-output cap (L123); close reasons are not claimed. Pass.",
      "diversity": "Only PR dot plot with retry arcs in the deck. Pass.",
      "encoding": "Log y axis labelled 1/10/100, dated x axis, filled vs hollow vs dashed outline (not colour alone), median lines labelled. Pass."
    }
  }
}
```
