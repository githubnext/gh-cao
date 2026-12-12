---
name: cracktro-refresh-specs-maintainer
description: Recompute the measured data on the cracktro "13 spec fixes merged, a median 3.1 days after the code" slide and update deck/specs-maintainer.js.
---

# Refresh: specs maintainer

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-specs-maintainer.md` | `$REPO` | worker; one draft spec PR per run, protected files fall back to an issue | PRs labelled `self-care:specs-maintainer`; code PRs cited in their bodies; fallback issues |

## 1. Slide

- File `public/cracktro/deck/specs-maintainer.js`, CSS prefix `.sm-`.
- `FIXES` (13 rows: PR, spec, +/-, opened, merged, cited code merge) drives the sorted lag bars (split at draft opening), `MED_LAG`, `MED_DET`, `MOSTLY_DET`, the `measured` strip and the h2.
- Code panel: #22147 hosted.go diff lines 316-333 (`diff` evidence, mark 5, 6, 12-15).
- Spec panel: `specs/server-rate-limiting.md` lines 135-151, new lines 137-153, at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`; `pull` evidence #22328.
- Lag panel evidence: workflow lines 106-118 (safe-outputs). Footer evidence: issue #21851.
- Footer text, notes "Measured:" sentence, `STEPS`, reading blocks.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by PR creation). Snapshot 2026-12-11 (19:07Z). Chart axis Nov 7 → Dec 12 covers the earliest cited code merge.
- Roll forward: keep a 31-day window ending on the snapshot day; widen the axis to the earliest cited code merge.

## 3. Sources

- PRs: `gh pr list --label self-care:specs-maintainer`.
- Cited code PRs: `#NNNNN` references in each spec PR body that are merged, non-spec PRs; the lag uses the latest such merge.
- Example: `gh pr diff 22147`; spec lines via blob permalink at the pinned SHA; prior absence via `git grep CAO_TRUSTED_PROXY_CIDRS <merge-parent> -- specs/` (none).
- Fallback issues: `gh issue view 21851 21982` (closed not planned); `[aw]` incomplete-run issues #21229, #21622, #21719.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh pr list -R "$REPO" --state all --label self-care:specs-maintainer --limit 100 \
  --search 'created:2026-11-11..2026-12-11' \
  --json number,state,createdAt,mergedAt,additions,deletions,body > sm-prs.json
jq '[length, (map(select(.mergedAt))|length)]' sm-prs.json                 # [16, 13]
jq '[.[]|select(.mergedAt)|((.mergedAt|fromdate)-(.createdAt|fromdate))/3600]|sort|.[length/2|floor]' sm-prs.json   # 4.54
jq -r '.[]|select(.mergedAt)|[.number,([.body|scan("#([0-9]{5})")[0]]|unique|join(","))]|@tsv' sm-prs.json > sm-cites.tsv
while IFS=$'\t' read -r pr cites; do
  for c in ${cites//,/ }; do
    gh pr view "$c" -R "$REPO" --json number,mergedAt,files \
      --jq 'select(.mergedAt and ([.files[].path|startswith("specs/")]|all|not))|[.number,.mergedAt]|@tsv' \
      | sed "s/^/$pr\t/"
  done
done < sm-cites.tsv > sm-code.tsv   # keep the latest mergedAt per spec PR; lag = spec mergedAt - that
```

Baseline: 16 opened, 13 merged, 3 closed (#20714, #21350, #22032), 0 open; median time to merge 4.54 h (0.21-22.26); +199/-10; lag median 3.1 d, max 6.4 d (#22148), min 0.05 d (#22443). #22328: lag 6.1 d, merged 2.9 h after opening. Code merge → draft opened: median 2.99 d (shown 3.0 d); 12 of 13 spent more of the lag before the draft than in review (exception #21275: 0.04 d vs 0.93 d); detection is 91% of summed lag.

## 5. Update steps

1. Replace `FIXES`; the h2, `measured`, Summary and slides.md heading follow `MED_LAG` and the count (headings unique deck-wide).
2. If #22328 leaves the window, pick the merged spec PR whose cited code diff and spec lines fit both panels; re-pin spec lines at a new SHA.
3. Update footer, notes, reading table, slides.md Captions/Steps.
4. Notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin workflow evidence with `refresh/evidence.md` if lines 106-118 move.

## 6. Validation

```sh
node --check public/cracktro/deck/specs-maintainer.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" specs-maintainer
node .agents/skills/cracktro/verify/shoot.mjs "$URL" specs-maintainer --out "$TMPDIR/sm"
```

## 7. Pitfalls

- Lag is from the cited code merge, not from when the worker detected the gap; say "after the code". The split point is when the draft opened, not when the worker noticed the drift.
- Closed PR reasons were not read; do not characterise them.
- Runs are dispatches, not work; never count them as output.
- Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "specs-maintainer",
  "workflows": [
    "self-care-specs-maintainer"
  ],
  "status": "measured",
  "band": {
    "id": "docs",
    "role": "build"
  },
  "headline": "13 spec fixes merged, a median 3.1 days after the code",
  "intent": {
    "problem": "Merged PRs change contracts (policy, dispatch, storage, rate limiting, ingestion) without updating the normative specs/ that other components rely on.",
    "outcome": "specs/ keeps describing the behavior the default branch actually enforces, in W3C/RFC 2119 style.",
    "source": "prompt",
    "provenance": [
      ".github/workflows/self-care-specs-maintainer.md lines 4, 106-118, 146-159 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "PR #22147, PR #22328, issue #21851"
    ],
    "beneficiaries": "Implementers and reviewers who use specs/ as the contract",
    "mechanism": "Daily, the agent resumes a cursor over recently merged PRs, flags behavior changes that skipped the governing spec, verifies them against current code, edits at most 3 existing specs/*.md files and opens one draft PR; protected files fall back to an issue.",
    "success": [
      "A reader can point to one code change, the spec rule written for it, and how long the spec lagged."
    ],
    "questions": [
      "What drift does it catch?",
      "Do its corrections get merged?",
      "How long does a spec lag its code?",
      "What does it miss?"
    ],
    "evolution": [
      {
        "when": "2026-09-30",
        "change": "Workflow created"
      },
      {
        "when": "2026-12-08",
        "change": "Actions token for self campaigns (#22320)"
      }
    ]
  },
  "evidence": [
    {
      "id": "sm-prs",
      "level": "outcome",
      "claim": "Spec PRs opened / merged / closed unmerged.",
      "source": "gh pr list label self-care:specs-maintainer",
      "value": "16 / 13 / 3",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "sm-ttm",
      "level": "outcome",
      "claim": "Median time from opening to merge; merged lines.",
      "source": "same list, createdAt/mergedAt/additions/deletions",
      "value": "4.5 h (0.2-22.3 h); +199/-10",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "sm-lag",
      "level": "outcome",
      "claim": "Lag from merge of the latest code PR cited in each spec PR body to the spec merge.",
      "source": "PR bodies (#NNNNN refs) then gh pr view mergedAt",
      "value": "median 3.1 d, min 0.05 d, max 6.4 d (n=13)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z",
      "attribution": "Citation in the spec PR body; the worker may have read other PRs too"
    },
    {
      "id": "sm-split",
      "level": "outcome",
      "claim": "Split of each lag into cited code merge to draft opened, and draft opened to merge.",
      "source": "cited code mergedAt; spec PR createdAt/mergedAt",
      "value": "12 of 13 mostly before the draft; median 3.0 d to open, 4.5 h to merge",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "sm-example",
      "level": "outcome",
      "claim": "#22147 changed hosted.go with no spec change; #22328 specified it.",
      "source": "gh pr diff 22147; specs/server-rate-limiting.md lines 137-153 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "value": "4 proxy prefixes; +19 spec lines, 6.1 d later, merged 2.9 h after opening",
      "window": "2026-12-03..2026-12-09",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "sm-fallback",
      "level": "outcome",
      "claim": "Fallback issues and incomplete-run reports.",
      "source": "gh issue view 21851, 21982; [aw] issues",
      "value": "2 fallback issues closed not planned; 3 incomplete-run reports",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    }
  ],
  "narrative": {
    "patterns": [
      "prevention",
      "discovery"
    ],
    "thesis": "Code that changes a contract no longer leaves the spec silent for long: the worker writes the missing rule as a draft a few days later and reviewers merge it within hours.",
    "structure": "recognition",
    "techniques": [
      "juxtaposition",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "A code PR changed a trust rule; no spec named it.",
        "evidence": [
          "sm-example"
        ],
        "visual": "hosted.go diff beside §4 with an empty dashed slot"
      },
      {
        "assertion": "Six days later the worker wrote the MUST rules into the spec; merged in 2.9 h.",
        "evidence": [
          "sm-example"
        ],
        "visual": "slot fills; wire from code lines to spec lines labelled 6.1 d later"
      },
      {
        "assertion": "The same pattern held for all 13 merged fixes.",
        "evidence": [
          "sm-prs",
          "sm-ttm",
          "sm-lag"
        ],
        "visual": "sorted lag bars from code merge with a median line; the example highlighted"
      },
      {
        "assertion": "The wait is in noticing the drift, not in review: 12 of 13 spent most of the gap before the draft opened.",
        "evidence": [
          "sm-split"
        ],
        "visual": "bars split at draft opening; callout 12 of 13, 3.0 d vs 4.5 h"
      },
      {
        "assertion": "Some drafts and fallbacks were rejected; post-merge truth is unmeasured.",
        "evidence": [
          "sm-fallback"
        ],
        "visual": "one-line limits footer under the chart"
      }
    ],
    "limits": [
      "3 closed PRs: reasons not read.",
      "Lag uses the cited code PR, not detection time.",
      "Nothing checks that specs stay true after merge."
    ]
  },
  "layout": "Code ↔ consequence split: code panel (left) wired to spec panel (right); the panels give way to one full-width chart of sorted lag bars, which then split at draft opening with a callout; limits footer last.",
  "interaction": "Evidence buttons open the #22147 diff, PR #22328 with the spec lines, workflow safe-outputs lines 106-118, and issue #21851.",
  "reconsider": [
    "The example spec lines move",
    "A refresh changes the median lag by more than a day",
    "Merged count drops below 10"
  ],
  "visualization": {
    "takeaway": "Spec drift caught by the worker is closed a median 3.1 days after the code, with fixes merged in hours.",
    "audience": "engineering leaders and platform maintainers new to CAO",
    "data": "13 merged spec PRs with cited code merge times; 1 code/spec pair; measured",
    "intent": [
      "flow",
      "temporal",
      "comparison"
    ],
    "patterns": [
      "contrast",
      "reveal"
    ],
    "inventory": "docs band neighbours use timelines and tables; only code-improvement uses a code listing; split lag bars sit beside timeline and table neighbours"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Code ↔ consequence split",
      "metaphor": "none",
      "mechanics": "Code diff wired to the spec paragraph it caused, then sorted lag bars of all fixes, split where each draft opened, then limits.",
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
          "code-listing",
          "stacked-bar"
        ],
        "composition": "sequential",
        "animation": "staged-transition",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Shows the drift itself, the fix and its lag, then generalises with every merged PR."
    },
    {
      "stars": 7,
      "name": "Spec ledger",
      "metaphor": "none",
      "mechanics": "Table of 13 PRs with spec, lines and time to merge.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 3,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "table"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Accurate but shows no drift and no lag."
    },
    {
      "stars": 9,
      "name": "Contract map",
      "metaphor": "specs as a map out of date with the territory",
      "mechanics": "Territory (code) shifts; the map redraws a region.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 1,
        "surprise": 2,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "illustration"
        ],
        "composition": "single",
        "animation": "morph",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 3,
          "accessibility": 2,
          "originality": 3,
          "performance": 2
        }
      },
      "rationale": "Memorable but loses the actual MUST lines and the numbers."
    }
  ],
  "metaphor": {
    "world": "none",
    "mapping": [],
    "mechanics": []
  },
  "review": {
    "stage": "slide",
    "reviewer": "self",
    "scores": {
      "intent": 3,
      "mechanism": 3,
      "grounding": 3,
      "significance": 2,
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Build slide of the docs band: one concrete drift and its fix, then all 13. Limits stated in the footer.",
    "tests": {
      "removal": "No metaphor. Pass.",
      "substitution": "Specific code lines and spec lines. Pass.",
      "causality": "Claims only that each spec PR followed its cited code PR; no claim of detection time. Pass.",
      "diversity": "Only split lag bars in the docs band; one hero per step. Pass.",
      "encoding": "Lag as bar length from a shared zero (code merge), two segments by phase with a key, direct value labels, dashed median line, window and n on the measured strip. Pass."
    }
  }
}
```
