---
name: cracktro-refresh-self-care-hand-offs
description: Recompute the measured data on the cracktro "Humans merge agent drafts in a median three hours" slide and update deck/self-care-hand-offs.js.
---

# Refresh: self-care-hand-offs

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | Worker lane | `create-pull-request` with `draft: true` (19) vs issues only (3); `skip-if-match` |
| PRs labelled `self-care` | `$REPO` | Draft PR and review lanes | opened / merged / closed unmerged / open; created → merged hours |

## 1. Slide

- File `public/cracktro/deck/self-care-hand-offs.js`, root `section.slide.sch`, CSS prefix `.sch`.
- Inline evidence: `EV.draft` (debug-logging.md L101-108), `EV.noMerge` (L159), `EV.hold` (L30), `EV.pr` (#22328 body
  and timeline), `EV.cohort` (search totals and speed buckets).
- `OUT` = merged / closed / open counts; bar unit `U = width / opened`. `SPEED` = merged counts under 1 h, 1–4 h,
  4–24 h, over a day. `MED` = x of the median merge (index ⌊n/2⌋ of the sorted hours).
- Worker tiles: 22, first 19 green (draft workers). Text "223 drafts opened in 31 days", "19 of 22 workers".
- Measured strip, `STEPS`, `reading` table, speaker notes `Measured:` line; slides.md Summary and Captions.

## 2. Window & snapshot

Window `2026-11-11..2026-12-11` by PR **creation** date (31 days); snapshot 2026-12-11T18:49Z. Outcomes are as of the
snapshot, so recent drafts may still be open. Roll both ends forward together.

## 3. Sources

GitHub search API (PR counts), `gh pr list` JSON (createdAt, mergedAt, closedAt), workflow sources at the pinned SHA.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
Q="repo:$REPO is:pr label:self-care created:2026-11-11..2026-12-11"
for f in "" is:merged "is:closed is:unmerged" is:open; do
  echo "$f $(gh api -X GET search/issues -f q="$Q $f" --jq .total_count)"; done
gh pr list -R "$REPO" --state all --label self-care --limit 400 \
  --search "created:2026-11-11..2026-12-11" --json number,createdAt,mergedAt,closedAt,state \
  > .cracktro-work/raw/self-care-cohort.json
jq -r '[.[]|select(.mergedAt)|((.mergedAt|fromdate)-(.createdAt|fromdate))/3600]|sort
  | {n:length, p25:.[(length*0.25|floor)], med:.[(length/2|floor)], p75:.[(length*0.75|floor)],
     lt1:map(select(.<1))|length, lt4:map(select(.>=1 and .<4))|length,
     lt24:map(select(.>=4 and .<24))|length, ge24:map(select(.>=24))|length}' .cracktro-work/raw/self-care-cohort.json
grep -l 'draft: true' .github/workflows/self-care-*.md | wc -l
grep -l 'skip-if-match' .github/workflows/self-care-*.md | wc -l
```

Baselines (snapshot 2026-12-11T18:49Z):

- Opened 223 = merged 175 + closed unmerged 44 + open 4.
- Merge hours (n = 175): p25 0.87, median 2.94, p75 8.47, min 0.02, max 99.36; buckets 50 / 51 / 65 / 9.
- Draft workers 19 of 22 (issues only: dashboard-review, docs-build-time-investigator, documentation-discoverability);
  `skip-if-match` on all 22.
- Example #22328: created 00:40:55Z, ready_for_review 01:03:31Z, merged 03:37:12Z on 2026-12-09 (2.94 h).

## 5. Update steps

1. Replace `OUT`, `SPEED`, the `MED` index and every count string (headline only if the median leaves ≈3 h).
2. Pick a new median example PR if the median moves, and refresh `EV.pr` lines, outcome and timeline note.
3. Update the measured strip, `STEPS`, `reading`, notes and the slides.md Summary and Captions.
4. If worker sources changed, run `node .agents/skills/cracktro/refresh/evidence.mjs repin` and fix excerpts by hand.
5. Update the `## Story` values and windows.

## 6. Validation

```bash
S=.agents/skills/cracktro; node --check public/cracktro/deck/self-care-hand-offs.js
node $S/scaffold.mjs --validate-sources && node $S/refresh/evidence.mjs
node $S/verify/overflow.mjs <deck-url> self-care-hand-offs
node $S/verify/shoot.mjs <deck-url> self-care-hand-offs --theme dark
```

Check merged + closed + open = opened, and the four speed buckets sum to merged.

## 7. Pitfalls

- self-care-activity counts PRs **merged** in a 30-day window (177, median 3.0 h); this slide follows the PRs
  **created** in the window (175 merged). Do not mix the two populations.
- The `self-care` label is a lower bound: unlabelled agent PRs are not counted.
- Several closures arrived in batches (e.g. Nov 13, Nov 20, Dec 2); the reason is not recorded, so the slide does
  not classify them.
- Merged is not adopted: no revert scan is performed.

## Story

```json story
{
  "id": "self-care-hand-offs",
  "workflows": [
    "self-care"
  ],
  "status": "measured",
  "band": {
    "id": "results",
    "role": "Establisher"
  },
  "headline": "Humans merge agent drafts in a median three hours",
  "intent": {
    "problem": "Agent-made changes need a person to decide whether they land.",
    "outcome": "Every self-care change reaches main only after a human merges a labelled draft.",
    "source": "inferred",
    "provenance": ".github/workflows/self-care-dashboard-debug-logging.md:30,101-108,159 at e1f901e0",
    "beneficiaries": "CAO maintainers and reviewers, and readers of the CAO docs site and dashboard",
    "mechanism": "Workers' only write is create-pull-request with draft: true, max: 1 and a self-care:<worker> label; the prompt forbids merging; skip-if-match holds each worker to one open draft.",
    "success": [
      "A first-time reader can restate the slide claim in one sentence."
    ],
    "questions": [
      "What does the reader need to believe before the next band?"
    ],
    "evolution": [
      {
        "when": "2026-09-01",
        "change": "SelfCare campaign added in #487"
      }
    ]
  },
  "evidence": [
    {
      "id": "drafts",
      "level": "mechanism",
      "claim": "19 of 22 workers declare create-pull-request with draft: true and self-care labels; 3 file issues only.",
      "source": ".github/workflows/self-care-*.md frontmatter @e1f901e0",
      "value": "19 / 22",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "sc-prs",
      "level": "outcome",
      "claim": "Self-care PRs opened / merged / closed unmerged / open.",
      "source": "gh search repo:githubnext/gh-cao is:pr label:self-care created:2026-11-11..2026-12-11",
      "value": "223 / 175 / 44 / 4",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z",
      "uncertainty": "label is a lower bound; closures not classified",
      "derived_from": "raw/self-care-cohort.json"
    },
    {
      "id": "sc-ttm",
      "level": "outcome",
      "claim": "Created-to-merged hours for the 175 merged.",
      "source": "mergedAt - createdAt over the creation cohort",
      "value": "p25 0.9 h, median 2.9 h, p75 8.5 h; <1 h 50, 1–4 h 51, 4–24 h 65, >24 h 9",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z",
      "derived_from": "raw/self-care-cohort.json"
    },
    {
      "id": "loop",
      "level": "mechanism",
      "claim": "skip-if-match on an open PR from the same workflow id holds each worker to one open draft.",
      "source": ".github/workflows/self-care-*.md on.skip-if-match @e1f901e0",
      "value": "22 / 22 workers",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "example",
      "level": "activity",
      "claim": "#22328 median hand-off: opened 00:40, ready 01:03, merged 03:37 UTC Dec 9.",
      "source": "issues timeline API #22328",
      "value": "2.9 h",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    }
  ],
  "narrative": {
    "patterns": [
      "transformation"
    ],
    "thesis": "Every self-care PR arrives as a labelled draft; of 223 opened in the window, reviewers merged 175 and closed 44 (4 still open), with a median of 2.9 hours from draft to merge.",
    "structure": "parallel",
    "techniques": [
      "personification",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "Drafts only, labelled per worker.",
        "evidence": [
          "drafts"
        ],
        "visual": "agent and PR lanes"
      },
      {
        "assertion": "175 merged, 44 closed, 4 open of 223.",
        "evidence": [
          "sc-prs"
        ],
        "visual": "review lane outcome bar"
      },
      {
        "assertion": "Half merged within 2.9 h; 9 over a day.",
        "evidence": [
          "sc-ttm",
          "example"
        ],
        "visual": "bar split by speed + median marker"
      },
      {
        "assertion": "Each decision frees the worker for its next draft.",
        "evidence": [
          "loop"
        ],
        "visual": "loop wire back to the worker"
      }
    ],
    "limits": [
      "Merged ≠ long-term adopted; no revert scan.",
      "44 closures not classified by reason.",
      "Label count is a lower bound."
    ]
  },
  "layout": "Swimlane hand-off loop: worker → draft PR → human review lanes; review lane holds the 223-draft outcome bar split by merge speed; a loop wire returns to the worker",
  "interaction": "hover values reveal evidence command/window",
  "reconsider": [
    "product docs or policy change",
    "measured window refresh changes a figure by >10%"
  ],
  "concepts": [
    {
      "stars": 5,
      "name": "Outcome bar",
      "metaphor": "none",
      "mechanics": "one stacked bar of 223 drafts (merged/closed/open) beside a box plot of merge hours",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 3,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "stacked-bar",
          "box-plot"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      }
    },
    {
      "stars": 7,
      "name": "Relay hand-off lanes",
      "metaphor": "relay race baton hand-off",
      "mechanics": "worker, draft PR and human review are relay lanes; the draft is the baton, the reviewer's merge or close is the hand-off, and skip-if-match returns the baton so the worker can run again",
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
          "swimlane",
          "flow-diagram",
          "stacked-bar",
          "unit-chart"
        ],
        "composition": "juxtaposed",
        "animation": "progressive-reveal",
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
      "rationale": "Keeps the outcome bar's exact length encoding but puts it in the review lane, so who decides and how fast read together; the plain outcome bar is clearer alone but repeats self-care-activity's merge-time framing."
    },
    {
      "stars": 9,
      "name": "Review inbox game",
      "metaphor": "airport arrivals board",
      "mechanics": "the audience clears an arrivals board of 223 drafts and the board reveals how fast real reviewers cleared them",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 3,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 1
      },
      "visual": {
        "techniques": [
          "unit-chart",
          "timeline"
        ],
        "composition": "sequential",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 3,
          "accessibility": 1,
          "originality": 3,
          "performance": 2
        }
      }
    }
  ],
  "metaphor": {
    "world": "relay race baton hand-off",
    "mapping": [
      {
        "source": "draft PR (create-pull-request, draft: true, max: 1)",
        "target": "the baton a worker carries"
      },
      {
        "source": "human merge or close",
        "target": "the hand-off; the agent may not cross the line itself (prompt forbids merging)"
      },
      {
        "source": "skip-if-match on an open PR",
        "target": "the runner waits until the baton comes back"
      },
      {
        "source": "created-to-merged hours",
        "target": "the split time of each leg"
      }
    ],
    "mechanics": [
      "composition: three relay lanes descending from worker to draft to reviewer",
      "animation: a packet travels each leg, and the last beat sends it back up the loop to the worker",
      "revelation: the review lane fills with the fate of all 223 drafts, then splits by leg time"
    ]
  },
  "visualization": {
    "takeaway": "People, not agents, land every self-care change, and they usually decide within an afternoon: 175 of 223 drafts merged, half within 2.9 hours.",
    "audience": "Engineering and platform leads who know pull requests but not gh-aw safe outputs.",
    "data": "Creation cohort of 223 labelled PRs (counts by outcome) and 175 created-to-merged durations in four buckets, 2026-11-11..2026-12-11, measured.",
    "intent": [
      "flow",
      "part-to-whole",
      "distribution"
    ],
    "patterns": [
      "reveal"
    ],
    "inventory": "story/check.mjs --visuals: self-care-activity already shows merge hours as a strip plot with p25/median/p75; band neighbours (guardrails, results) are boundary map and animated dashboard; this slide avoids a second strip plot."
  },
  "review": {
    "stage": "plan",
    "reviewer": "self",
    "scores": {
      "intent": 3,
      "mechanism": 3,
      "grounding": 3,
      "significance": 2,
      "metaphor": 2,
      "delight": 2,
      "visual": 2,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Self-review at plan stage; no deck.json, coherence scored against band.role Establisher of results. Corrected the brief's 177/26 to the creation cohort 175/44/4 (177 is the merged-in-window population of self-care-activity).",
    "tests": {
      "removal": "Without the relay, the slide still states 175 of 223 merged by people with a 2.9 h median.",
      "substitution": "Specific: the baton is the single open draft enforced by skip-if-match and max: 1; an unrelated workflow without that gate would not return the baton.",
      "causality": "No causal claim; 'frees' describes the skip-if-match gate in the source, not an outcome.",
      "diversity": "Stacked bar sits in a swimlane, unlike the strip plot on self-care-activity; concepts differ (single bar+box, juxtaposed swimlane, sequential unit timeline).",
      "encoding": "Length on a common baseline for counts (1 px ≈ 0.24 PR); median is a position marker with p25/p75 stated."
    }
  }
}
```
