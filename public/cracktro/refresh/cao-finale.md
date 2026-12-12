---
name: cracktro-refresh-cao-finale
description: Recompute the measured data on the cracktro "Unblock five workers, then measure what stays merged" slide and update deck/cao-finale.js.
---

# Refresh: cao-finale

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-code-improvement.md` | `$REPO` | Unblock row | failed step per run; PR count |
| `.github/workflows/self-care-dashboard-language-refactor.md` | `$REPO` | Unblock row | failed step per run; PR count |
| `.github/workflows/self-care-cli-consistency.md` | `$REPO` | Unblock row | `[aw]` incomplete reports; PR count |
| `.github/workflows/self-care-dashboard-performance.md` | `$REPO` | Unblock row | `[aw]` incomplete reports; PR count |
| `.github/workflows/self-care-agent-discoverability.md` | `$REPO` | Unblock row | incomplete runs; tools at the pinned SHA |
| self-care PRs and issues | `$REPO` | Decide and Measure columns | #21128, #21604, #22036, #22341 state; merged count |
| `specs/value.md` | `$REPO` | Measure rule | survival and revert lines |

## 1. Slide

- File `public/cracktro/deck/cao-finale.js`, root `section.slide.cfn`, CSS prefix `.cfn`.
- Unblock rows: five worker names, stamps (`✗ BEFORE AGENT` / `✗ INCOMPLETE`), one-line blockers
  ("1,685 of 1,704 runs", "18 of 24 scenarios", "until Dec 8"), sub line "5 of 22 workers, 0 merged PRs".
- Decide cards: "Hero +18–27 px", "3 PRs closed", "680 → 440 s", "#22341 open".
- Measure column: `177` merged, `0` checked for reverts.
- Inline evidence literals: issues #21475, #21533 (L5), #22464, #22033, #22341; PR #22036 (L1-3);
  `self-care-agent-discoverability.md` L92-95 @ 4534fb5; `specs/value.md` L131-133 and L157 @ e1f901e.
- Measured strip, speaker notes `Measured:` line, `reading` summary and tables, slides.md Summary, Captions, Steps.

## 2. Window & snapshot

Window `2026-11-11..2026-12-11`; snapshot 2026-12-11. Roll both ends forward together and update every date string in §1.
The per-worker blockers come from the worker slides' own refresh plans; refresh those first and copy their figures.

## 3. Sources

GitHub search (`search/issues`), the Actions REST API, the five worker refresh plans in `public/cracktro/refresh/`, and
`specs/value.md` at the pinned SHA. No logs or artifacts are downloaded.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
FROM=2026-11-11; TO=2026-12-11
# Measure: self-care PRs merged in the window, and all merges for the share.
gh api -X GET search/issues -f q="repo:$REPO is:pr label:self-care merged:$FROM..$TO" --jq .total_count
gh api -X GET search/issues -f q="repo:$REPO is:pr is:merged merged:$FROM..$TO" --jq .total_count
# Unblock: merged PRs per stalled worker (expect 0 while the row stays on the board).
for w in code-improvement dashboard-language-refactor cli-consistency dashboard-performance agent-discoverability; do
  echo "$w $(gh api -X GET search/issues -f q="repo:$REPO is:pr is:merged label:self-care:$w merged:$FROM..$TO" --jq .total_count)"; done
# Decide: state of the text-spacing PRs and the build-time proposal.
for n in 21128 21604 22036; do gh pr view $n -R $REPO --json number,state,comments --jq '[.number,.state,(.comments|length)]|@tsv'; done
gh issue view 22341 -R $REPO --json state,comments --jq '[.state,(.comments|length)]|@tsv'
# Measure rule lines.
git show e1f901e0d787aeea6f51c3172fcecb0ce17ee848:specs/value.md | sed -n '131,133p;157p'
```

Revert scan (not yet run; when it is, replace the `0` and its label): for each merged self-care PR, search later
commits on the default branch for `This reverts commit <merge sha>` or a PR titled `Revert "<title>"`.

## 5. Update steps

1. Refresh the five worker slides first; copy their blocker figures into the Unblock rows and evidence notes.
2. Drop a worker from Unblock once it merges a PR in the window; change the heading and "5 of 22" to match.
3. Update Decide cards if any PR or #22341 changes state or gets a comment.
4. Update `177`, the measured strip, notes and reading summary; keep both PR populations labelled.
5. Once a revert scan runs, replace `0 checked for reverts` with the measured survivors and cite the query.

## 6. Validation

```bash
node --check public/cracktro/deck/cao-finale.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/story/check.mjs
```

Preview the slide light and dark at all five steps; the board must not clip.

## 7. Pitfalls

- 22 self-care workers, not 23. Runs are dispatches, not work.
- The 177 is merges in the window (repo-wide denominator 526); the creation cohort (223 created, 175 merged) is a
  different population. Label whichever you use.
- `dashboard-language-refactor`'s install-step diagnosis in #21533 is not what the step metadata shows; keep "cause unknown".
- `680 → 440 s` is the worker's projection, not a measurement.
- Never name individual accounts.

## Story

```json story
{
  "id": "cao-finale",
  "workflows": [
    "self-care"
  ],
  "intent": {
    "problem": "The band ends on measured zeros and unread proposals; readers need to know what the next self-care shift must do.",
    "outcome": "A reader leaves with three next steps: unblock five workers, make two people decisions, and check merged work for reverts before calling it value.",
    "mechanism": "Each worker slide measured where its runs stop (step metadata, agent-declared incomplete reports). The value spec counts an adopted change only if it survives the post-adoption window and treats a reverted merge as rejection.",
    "beneficiaries": "CAO maintainers and reviewers, and readers of the CAO docs site and dashboard",
    "success": [
      "Reader can name one blocker per stalled worker",
      "Reader knows a merge is adoption, not value"
    ],
    "evolution": [
      {
        "when": "2026-12-08",
        "change": "#22320 gave agent-discoverability the gh-proxy GitHub tool"
      },
      {
        "when": "2026-12-11",
        "change": "Snapshot of open gaps"
      }
    ],
    "questions": [
      "What does the next shift pick up?",
      "What can no worker fix?",
      "Do merges stay merged?"
    ],
    "provenance": "per-worker refresh plans in public/cracktro/refresh/; specs/value.md:131-133,157 @ e1f901e0; https://githubnext.github.io/gh-cao/",
    "source": "inferred"
  },
  "evidence": [
    {
      "id": "stalled",
      "level": "outcome",
      "claim": "Workers with no merged PR",
      "value": "5 of 22: code-improvement, dashboard-language-refactor (stop before agent); cli-consistency, dashboard-performance, agent-discoverability (report incomplete)",
      "source": "worker slides' refresh plans; issues #21475, #21533, #22464, #22033; #22320",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "incomplete reasons are agent-declared; dashboard-language-refactor root cause unknown"
    },
    {
      "id": "decide",
      "level": "context",
      "claim": "Decisions waiting on people",
      "value": "WCAG 1.4.12: #21128, #21604, #22036 closed without comment; build time: #22341 open, no comments, projected 680→440 s (+13% billed)",
      "source": "gh pr view / gh issue view",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "build-time figure is a projection"
    },
    {
      "id": "merged",
      "level": "outcome",
      "claim": "Self-care PRs merged in window",
      "value": "177 of 526 repo-wide merges (34%), median 3.0 h",
      "source": "search/issues repo:githubnext/gh-cao is:pr label:self-care merged:2026-11-11..2026-12-11",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "label search; 14 unlabelled merges found by title not included"
    },
    {
      "id": "reverts",
      "level": "outcome",
      "claim": "Merged PRs checked for reverts",
      "value": "0 (no revert scan run)",
      "source": "this deck's refresh plans",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "absence of a check, not evidence of reverts"
    },
    {
      "id": "rule",
      "level": "mechanism",
      "claim": "Value needs survival",
      "value": "adopted effect must survive the post-adoption window; reverted merge = rejection",
      "source": "specs/value.md:131-133,157 @ e1f901e0",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "spec, not yet measured"
    }
  ],
  "status": "measured",
  "band": {
    "id": "finale",
    "role": "Release"
  },
  "headline": "Unblock five workers, then measure what stays merged",
  "kicker": "Finale · Self-care · next shift",
  "narrative": {
    "patterns": [
      "unfinished"
    ],
    "thesis": "Next for self-care: unblock five stalled workers, decide two calls only people can make, and check whether 177 merges stayed merged.",
    "structure": "labov",
    "techniques": [
      "callback",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "Five workers merged nothing; each stops at a measured blocker.",
        "evidence": [
          "stalled"
        ],
        "visual": "Unblock column with stamped rows"
      },
      {
        "assertion": "Two decisions wait on people.",
        "evidence": [
          "decide"
        ],
        "visual": "Decide column"
      },
      {
        "assertion": "177 self-care PRs merged in the window.",
        "evidence": [
          "merged"
        ],
        "visual": "Measure column big number"
      },
      {
        "assertion": "0 checked for reverts; value needs survival.",
        "evidence": [
          "reverts",
          "rule"
        ],
        "visual": "0 appears with spec evidence"
      },
      {
        "assertion": "The docs carry the rest.",
        "evidence": [
          "rule"
        ],
        "visual": "docs link tile"
      }
    ],
    "limits": [
      "Plans, not results.",
      "Incomplete reasons are agent-declared.",
      "Runs count dispatches, not finished work."
    ]
  },
  "layout": "Guide board: three columns (Unblock, Decide, Measure) lit in turn, measured strip and docs link at the foot",
  "transitionIn": "Five honest zeros and 177 merges",
  "transitionOut": "End of deck",
  "interaction": "Step through five beats; click any evidence button for the pinned excerpt.",
  "reconsider": [
    "A stalled worker merges a PR",
    "A revert scan is run",
    "A window refresh moves a figure by more than 10%"
  ],
  "visualization": {
    "takeaway": "The next shift's work is upstream of the agents and after the merge, not in more runs.",
    "audience": "Engineers and platform leads who know GitHub Actions but not CAO's control plane.",
    "data": "5 stalled workers with blockers; 2 pending decisions; 177 merges vs 0 revert checks",
    "intent": [
      "part-to-whole",
      "comparison"
    ],
    "patterns": [
      "contrast",
      "reveal"
    ],
    "inventory": "no other slide uses a board or handover; self-care-results is a dashboard, so this stays a plan in columns"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Bulleted next steps",
      "metaphor": "none",
      "mechanics": "Three headed lists of gaps and a link.",
      "scores": {
        "intent": 2,
        "mapping": 1,
        "evidence": 2,
        "surprise": 0,
        "comprehension": 3,
        "originality": 0,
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
          "memorability": 0,
          "accessibility": 3,
          "originality": 0,
          "performance": 3
        }
      }
    },
    {
      "stars": 7,
      "name": "Next-shift handover board",
      "metaphor": "a shift handover board, called back from the self-care duty roster",
      "mechanics": "Unblock, Decide and Measure columns light in turn; stalled workers are stamped with where they stop; the Measure column reveals 0 revert checks under 177 merges; the docs link closes.",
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
          "table",
          "big-number",
          "custom:handover-board"
        ],
        "composition": "panels",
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
      "rationale": "Turns the band's measured zeros into owned next steps and lands the one unmeasured gap, revert checks, as the peak."
    },
    {
      "stars": 9,
      "name": "Survival curve to come",
      "metaphor": "an empty survival curve waiting for data",
      "mechanics": "Plot 177 merges on an empty survival axis with a dashed 'not measured' curve.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 1,
        "surprise": 3,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "custom:survival-curve"
        ],
        "composition": "single",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 3,
          "accessibility": 2,
          "originality": 3,
          "performance": 3
        }
      }
    }
  ],
  "metaphor": {
    "world": "a shift handover board, called back from the self-care duty roster",
    "mapping": [
      {
        "source": "next shift",
        "target": "maintainers and workers after 2026-12-11"
      },
      {
        "source": "Unblock column",
        "target": "five workers with 0 merged PRs"
      },
      {
        "source": "stamps",
        "target": "measured stop points (before agent / incomplete)"
      },
      {
        "source": "Decide column",
        "target": "calls only people can make"
      },
      {
        "source": "Measure column",
        "target": "revert check the value spec requires"
      }
    ],
    "mechanics": [
      "revelation: one column per beat, then the 0 peak, then the docs link",
      "visualization: direct-labelled rows and big numbers 177 vs 0",
      "evidence: every row and card opens its pinned excerpt"
    ]
  },
  "review": {
    "stage": "slide",
    "reviewer": "self",
    "scores": {
      "intent": 3,
      "mechanism": 2,
      "grounding": 3,
      "significance": 3,
      "metaphor": 2,
      "delight": 2,
      "visual": 2,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Self review on light/dark captures. Coherence against band.role Release: follows self-care-results (five honest zeros, 177 merges) and closes the deck with a plan and the docs link.",
    "tests": {
      "removal": "Without the handover framing the slide is still unblock → decide → measure; story holds. Pass.",
      "substitution": "Worker names, blockers, PR numbers and 177/0 are specific to self-care in this window. Pass.",
      "causality": "Claims only where runs stop and that no revert check ran; makes no claim that merges were reverted. Pass.",
      "diversity": "Band has one slide; deck has no other board or handover layout. Pass.",
      "encoding": "Columns order the plan; big numbers 177 vs 0 are direct labels, no area or angle encoding. Pass."
    }
  }
}
```
