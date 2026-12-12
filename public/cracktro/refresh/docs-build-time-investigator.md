---
name: cracktro-refresh-docs-build-time-investigator
description: Recompute the measured data on the cracktro "A projected four-minute saving on the docs build is still unadopted" slide and update deck/docs-build-time-investigator.js.
---

# Refresh: docs build-time investigator

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-docs-build-time-investigator.md` | `$REPO` | worker; times `docs.yml` runs and files at most one non-repeating issue per run when a change saves ≥60 s or 15% of the median, else noop | issues labelled `self-care:docs-build-time-investigator` (timing tables, projection, state); run count |
| `.github/workflows/docs.yml` | `$REPO` | the Documentation Pages build the worker measures | whether a proposal was applied (Checkout filter, capture-gate job, `deploy.needs`) |

## 1. Slide

- File `public/cracktro/deck/docs-build-time-investigator.js`, CSS prefix `.dbt`.
- `RUNS`: `[runId, buildS, installBrowsersS, mediaGateS, captureGateS]` for every **successful** run in the latest issue's per-run table, oldest first. The failed run is excluded, as the issue does. `MED_BUILD`, `MED_CAP`, `MED_MEDIA`, `MED_INST`, `MULT` derive from it.
- Typed-in constants from the issues (re-read each refresh): `BASE_BUILD` 72 and `BASE_N` 20 (#20815 Build job median), `WALL` 680, `PROJ` 440, `SAVE` 233, `BILL0` 672, `BILL1` 760 (#22341 projection), the 1357/2135 s install outliers, the 169–266 s per-run range, the 1,703 run count.
- Evidence objects are inline literals: `EV_22341` and `EV_20815` (issue body lines, `outcome` carries state and expiry), `EV_DOCS` (docs.yml L59-L66; its note cites L42, L86, L87), `EV_GATE` (worker L144), `EV_OUT` (worker safe-outputs L103-L113), all at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`. The c3 card's code lines cite docs.yml L42, L65, L87.
- slides.md `#docs-build-time-investigator` Summary, Captions and Steps repeat the figures.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (issues by creation). Snapshot 2026-12-11T19:07Z.
- Run timings come from each issue's own evidence window: #20815 = the 20 docs.yml runs of 2026-11-13; #22341 = the 20 newest runs 2026-12-06T17:42Z..12-08T23:46Z (19 successful).
- Roll forward: if a newer issue in the window carries a fresher per-run table, use it for `RUNS` and keep the oldest in-window baseline. If #22341 expires (2026-12-23) or a fix lands, update `outcome`, the 0-of-2 count and the heading.

## 3. Sources

- Issues: label `self-care:docs-build-time-investigator`, created in the window; state, stateReason, closedAt, comments; body tables.
- Adoption: `docs.yml` at the default-branch HEAD (Checkout `filter:`, a `dashboard-capture` job, `deploy.needs`).
- Runs: Actions runs API for `self-care-docs-build-time-investigator.lock.yml` (total and success count only; runs are not work).

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh issue list -R "$REPO" --state all --search 'label:self-care:docs-build-time-investigator created:2026-11-11..2026-12-11' \
  --json number,title,state,stateReason,createdAt,closedAt,comments --jq '.[]|[.number,.state,.stateReason,.createdAt,.closedAt,(.comments|length)]|@tsv'
# 22341 OPEN  - 2026-12-09T00:56:44Z  - 0 ; 20815 CLOSED NOT_PLANNED 2026-11-13T17:41Z 2026-11-27T18:38Z 1 (expiry notice)
gh issue view 22341 -R "$REPO" --json body --jq .body | grep -E '^\| \[[0-9]+\]' \
  | awk -F'|' '{gsub(/ /,"");print $2,$3,$4,$6,$7,$8,$9,$10,$11}'   # run trigger conclusion build install media capture docs deploy
gh issue view 20815 -R "$REPO" --json body --jq .body | grep -E 'Build job|Workflow execution'
gh api "repos/$REPO/contents/.github/workflows/docs.yml" --jq .content | base64 -d | grep -nE 'filter:|fetch-depth|needs:|dashboard-capture'
gh api -X GET "repos/$REPO/actions/workflows/self-care-docs-build-time-investigator.lock.yml/runs" -f created=2026-11-11..2026-12-11 --jq .total_count
```

Baseline: 2 issues, 0 adopted. #20815 (Nov 13): build job median 72 s, execution 87.5 s, checkout 24.5 s, blobless checkout −19 s; closed not planned by 14-day expiry Nov 27. #22341 (Dec 9): 19 successful runs, build median 662 s (p90 1910, max 2832), capture gate 324 s, media gate 189 s, install 38 s; wall 680 → 440 s projected (−233 s, −34%), billed 672 → 760 s (+13%); open, 0 comments. docs.yml at HEAD: `fetch-depth: 0` with no filter, capture gate in `build`, `deploy: needs: build`. Worker runs: 1,703 (1,649 successful).

## 5. Update steps

1. Rebuild `RUNS` from the newest per-run table; derived medians follow. Recheck `MULT` against the heading and captions ("about nine times").
2. Update the typed-in constants and each `EV_*` `outcome` / `note`.
3. Re-read docs.yml; if a proposal landed, change the 0-of-2 card, the heading ("still unadopted") and the Summary.
4. Update slides.md Summary, Captions and Steps. Notes keep the "Measured:" sentence and must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin docs.yml and worker lines with `refresh/evidence.md` if either file moved.

## 6. Validation

```sh
node --check public/cracktro/deck/docs-build-time-investigator.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" docs-build-time-investigator
node .agents/skills/cracktro/verify/shoot.mjs "$URL" docs-build-time-investigator --out "$TMPDIR/dbt"
```

## 7. Pitfalls

- 440 s is the worker's model from step medians, not a trial: always label it projected/modelled and keep the +13% billed-time trade-off beside it.
- Compare like with like: build job vs build job (72 → 662 s). Do not set the 87.5 s Nov execution against the 680 s Dec wall time without saying so.
- The threshold means "a change must save ≥60 s or 15% of the median", not "builds over 60 s".
- An expired issue is closed not planned by the bot, not rejected by a person; say "expired", not "rejected".
- Runs are not work: most of the 1,703 runs are pre-activation no-ops. Never name accounts. Say 22 workers if the roster is mentioned.

## Story

```json story
{
  "id": "docs-build-time-investigator",
  "workflows": [
    "self-care-docs-build-time-investigator"
  ],
  "status": "measured",
  "band": {
    "id": "docs",
    "role": "release"
  },
  "headline": "A projected four-minute saving on the docs build is still unadopted",
  "intent": {
    "problem": "The Documentation Pages build (docs.yml) gets slower as gates are added, and nobody times it run over run.",
    "outcome": "Reduce dashboard generation time using bounded Actions evidence and non-repeating recommendations.",
    "source": "frontmatter",
    "provenance": [
      ".github/workflows/self-care-docs-build-time-investigator.md line 4 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "lines 103-113 (safe outputs), 132-144 (suggestion cycle and threshold), 148 (no repo edits or PRs)"
    ],
    "beneficiaries": "Maintainers waiting on docs and dashboard publication; CI minutes.",
    "mechanism": "SelfCare dispatches the worker; it reads at most 20 docs.yml runs from 14 days, computes median and p90 per job and step, cycles five categories in repo-memory, and files one issue only when a change saves at least 60 s or 15% of the median, otherwise noops. Issues expire after 14 days.",
    "success": [
      "A reader sees the build grew about ninefold, that the worker caught it with a concrete, costed fix, and that adoption is the missing step."
    ],
    "questions": [
      "Who notices when the docs build gets slower?",
      "What did it propose?",
      "Did anyone take it?",
      "What can't this tell us?"
    ],
    "evolution": [
      {
        "when": "2026-11-13",
        "change": "#20815 blobless checkout proposed on a 72 s build job"
      },
      {
        "when": "2026-12-04",
        "change": "#22213 moves three Playwright gates into the build job"
      },
      {
        "when": "2026-12-09",
        "change": "#22341 proposes a parallel capture-gate job"
      }
    ]
  },
  "evidence": [
    {
      "id": "dbt-base",
      "level": "activity",
      "claim": "Nov 13 build job median.",
      "source": "#20815 timing table (worker reading of the Actions jobs API)",
      "value": "72 s over 20 runs",
      "window": "2026-11-13",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "dbt-runs",
      "level": "activity",
      "claim": "Dec 6-8 build job per step.",
      "source": "#22341 per-run table",
      "value": "19 runs: median 662 s, capture gate 324 s, media 189 s, install 38 s",
      "window": "2026-12-06..2026-12-08",
      "snapshot": "2026-12-11T19:07Z",
      "attribution": "Growth follows #22213 (2026-12-04), as the issue states"
    },
    {
      "id": "dbt-proj",
      "level": "outcome",
      "claim": "Projected saving from a parallel capture-gate job.",
      "source": "#22341 Summary and Expected effect",
      "value": "680 -> 440 s wall (-233 s), billed +13%",
      "window": "2026-12-06..2026-12-08",
      "snapshot": "2026-12-11T19:07Z",
      "uncertainty": "modelled from step medians, not trialled"
    },
    {
      "id": "dbt-adopt",
      "level": "outcome",
      "claim": "Neither proposal adopted.",
      "source": "issue states; docs.yml L42, L65, L87 at e1f901e0",
      "value": "0 of 2",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    }
  ],
  "narrative": {
    "patterns": [
      "unfinished",
      "trade-off"
    ],
    "thesis": "The investigator caught a ninefold slowdown in the docs build and costed a fix, but nobody has acted on it.",
    "structure": "tension",
    "techniques": [
      "specificity",
      "juxtaposition"
    ],
    "beats": [
      {
        "assertion": "In November the build job took 72 s.",
        "evidence": [
          "dbt-base"
        ],
        "visual": "one baseline bar with a reference line"
      },
      {
        "assertion": "By December it took 662 s, mostly Playwright gates.",
        "evidence": [
          "dbt-runs"
        ],
        "visual": "19 stacked bars slide in on the same axis; median line; 9x label"
      },
      {
        "assertion": "Moving the capture gate saves a projected 233 s at +13% billed time.",
        "evidence": [
          "dbt-proj"
        ],
        "visual": "capture segments highlighted; wall-time bar over a dashed projected bar"
      },
      {
        "assertion": "0 of 2 proposals adopted.",
        "evidence": [
          "dbt-adopt"
        ],
        "visual": "two issue cards with status and docs.yml lines"
      }
    ],
    "limits": [
      "The saving is a projection, not a trial.",
      "Timings are the worker's reading of the Actions jobs API as published in its issues.",
      "Runs are not work: most of 1,703 runs were gated no-ops.",
      "Why nobody acted is not recorded."
    ]
  },
  "layout": "Measured chart that animates into evidence: a seconds axis holding a November baseline bar, 19 stacked December bars and a projection pair below; one step card at a time on the right with evidence buttons.",
  "interaction": "Evidence buttons open worker lines 144 and 103-113, docs.yml lines 59-66, and issues #20815 (timing table) and #22341 (summary); bar tooltips give each run's step seconds.",
  "reconsider": [
    "#22341 or a successor is adopted or expires",
    "docs.yml moves the Playwright gates or adds a checkout filter",
    "A newer issue publishes a fresher per-run table"
  ],
  "visualization": {
    "takeaway": "The docs build job grew from 72 s to 662 s; the worker's costed fix (-233 s projected) is unadopted.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "19 per-run step timings, two medians and one modelled projection from the worker's issues; measured except the projection",
    "intent": [
      "comparison",
      "part-to-whole",
      "uncertainty"
    ],
    "patterns": [
      "contrast",
      "reveal"
    ],
    "inventory": "closes the docs band; siblings use a pipeline-over-timeline and other diagrams, so this is the band's only stacked-bar chart"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Stopwatch on one axis",
      "metaphor": "stopwatch",
      "mechanics": "Baseline bar, then 19 stacked run bars on the same seconds axis; capture gate highlighted; wall-time bar over projected bar; 0-of-2 card.",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "stacked-bar",
          "bar-chart",
          "code-listing"
        ],
        "composition": "superposed",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Every bar is a real run from the issue table; the ninefold growth and the saving are read on one scale."
    },
    {
      "stars": 7,
      "name": "Gantt of one build",
      "metaphor": "none",
      "mechanics": "One median run as a step Gantt, then the capture gate moved to a parallel lane.",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 2,
        "surprise": 1,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "swimlane"
        ],
        "composition": "single",
        "animation": "morph",
        "scores": {
          "perception": 3,
          "accuracy": 2,
          "memorability": 2,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Clear for the fix but hides the November baseline and the run-to-run spread."
    },
    {
      "stars": 9,
      "name": "Two big numbers",
      "metaphor": "none",
      "mechanics": "72 s and 662 s side by side, then 0 of 2 adopted.",
      "scores": {
        "intent": 2,
        "mapping": 1,
        "evidence": 2,
        "surprise": 2,
        "comprehension": 3,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "big-number"
        ],
        "composition": "juxtaposed",
        "animation": "staged-transition",
        "scores": {
          "perception": 3,
          "accuracy": 2,
          "memorability": 2,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Punchy but hides where the time goes and the cost of the fix."
    }
  ],
  "metaphor": {
    "world": "stopwatch",
    "mapping": [
      {
        "source": "lap time",
        "target": "one docs.yml build job"
      },
      {
        "source": "coach's note",
        "target": "an issue with a costed fix"
      },
      {
        "source": "the coach's minimum gain",
        "target": "the 60 s or 15% threshold at line 144"
      }
    ],
    "mechanics": [
      "visualization: one bar per run on a seconds axis",
      "revelation: December bars land far past the November mark",
      "evidence: issue bodies and docs.yml lines behind each card"
    ]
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
    "notes": "Closes the docs band on an unfinished trade-off; projection labelled modelled with its billed-time cost; limits stated.",
    "tests": {
      "removal": "Without the stopwatch framing the bars still read. Pass.",
      "substitution": "Specific to this worker's threshold, docs.yml and #22213. Pass.",
      "causality": "Growth attributed to #22213 as the issue states; adoption reason not claimed. Pass.",
      "diversity": "Only stacked-bar chart in the band. Pass.",
      "encoding": "Length on a shared linear seconds axis; broken bars labelled with their value. Pass."
    }
  }
}
```
