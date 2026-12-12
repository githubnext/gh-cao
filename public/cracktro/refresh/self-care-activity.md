---
name: cracktro-refresh-self-care-activity
description: Recompute the measured data on the cracktro "One in three merged PRs this month came from the self-care campaign" slide and update deck/self-care-activity.js.
---

# Refresh: self-care activity

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care.md` | `$REPO` | orchestrator; dispatches the workers | run conclusions per UTC day (outage annotation) |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | open draft PRs labelled `self-care` via safe outputs | merged PRs carrying the `self-care` label; worker run count (context only) |

## 1. Slide

- File `public/cracktro/deck/self-care-activity.js`, CSS prefix `.sca-`.
- `DAYS`: `[allMerged, selfCare]` per UTC merge day from the window start. `TTM`: sorted open-to-merge hours (0.01 h) for self-care PRs.
- `measured({ window, snapshot, values })`: window label, snapshot date, `3.0 h` median string.
- Quartile labels in `ref(0.9 …)`, `ref(3.0 …)`, `ref(8.6 …)`; the reading table min/p25/median/p75/max.
- Gap annotation: `gx` column index 23 (Dec 4) and width 5 days; text "352 of 352 runs".
- `.sca-runs` text: `20,808` worker runs. `pr` evidence: median-ish example PR and its yaml source.
- Speaker notes "Measured:" sentence and `STEPS` strings.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days, inclusive). Snapshot 2026-12-11 (18:49Z).
- Roll forward: keep a 31-day window ending on the snapshot day; recompute every constant; move or drop the gap annotation if no full-failure stretch remains in the window.

## 3. Sources

- Merged PRs: `gh pr list` (GraphQL search) on `$REPO`.
- Orchestrator runs: Actions runs API for `self-care.lock.yml`.
- Worker runs: Actions runs API for each `self-care-*.lock.yml`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state merged --search "merged:$W" --limit 1000 \
  --json number,labels,mergedAt,createdAt,title > prs.json
jq 'length' prs.json                                                     # 526
jq '[.[]|select(any(.labels[];.name=="self-care"))]|length' prs.json     # 177
jq -c '[group_by(.mergedAt[0:10])[]|[length,(map(select(any(.labels[];.name=="self-care")))|length)]]' prs.json  # DAYS
jq -c '[.[]|select(any(.labels[];.name=="self-care"))|((.mergedAt|fromdate)-(.createdAt|fromdate))/36|round/100]|sort' prs.json  # TTM
# quartiles, inclusive linear interpolation h=(n-1)q
jq '[.[]|select(any(.labels[];.name=="self-care"))|((.mergedAt|fromdate)-(.createdAt|fromdate))/3600]|sort as $a
  |def q($p): ((($a|length)-1)*$p) as $h|($h|floor) as $i|$a[$i]+($h-$i)*(($a[$i+1]//$a[$i])-$a[$i]);
  {n:($a|length),p25:q(0.25),median:q(0.5),p75:q(0.75)}' prs.json  # 0.90 / 3.03 / 8.57
gh api --paginate "repos/$REPO/actions/workflows/self-care.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100" \
  --jq '.workflow_runs[]|{created_at,conclusion}' > orch.jsonl
jq -rs 'group_by(.created_at[0:10])[]|"\(.[0].created_at[0:10]) \(map(select(.conclusion=="failure"))|length)/\(length)"' orch.jsonl  # Dec 4-8 all failure (69,71,71,70,71)
for f in .github/workflows/self-care-*.lock.yml; do
  gh api "repos/$REPO/actions/workflows/$(basename "$f")/runs?created=2026-11-11..2026-12-11&per_page=1" --jq .total_count
done | paste -sd+ - | bc                                                 # 20808
```

Baseline: 526 merged, 177 self-care (34%), self-care opened 223 / closed unmerged 26 / open 4; TTM min 0.02 h, p25 0.9, median 3.0, p75 8.6, max 99.4; 50 under 1 h, 9 over 24 h; orchestrator 2,159 runs (1,685 success, 455 failure, 1 cancelled); Dec 4-8 352/352 failed, 0 self-care merges.

## 5. Update steps

1. Replace `DAYS`, `TTM`, `measured` values and window; the heading/Summary share if it leaves "one in three".
2. Update quartile labels, reading table, `.sca-runs` count, gap annotation (or remove the gap step and its `STEPS`/slides.md Steps line).
3. Speaker notes keep the "Measured:" sentence with the new window; they must not match `/illustrative|synthetic|simulated/i` (data is measured).
4. slides.md Summary, Captions and Steps for changed numbers; `content-rules.md` Exception bullet when one exists.
5. Re-pin the evidence with `refresh/evidence.md` if the workflow file moved.

## 6. Validation

```sh
node --check public/cracktro/deck/self-care-activity.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" self-care-activity
node .agents/skills/cracktro/verify/shoot.mjs "$URL" self-care-activity --out "$TMPDIR/sca"
```

Lean: the slide shows a share and quartiles; no companion `.lean` file exists yet (unverified).

## 7. Pitfalls

- `gh pr list --search` stops at 1,000 results; split the window if merged PRs approach it.
- Label counts are lower bounds: unlabelled or relabelled self-care PRs are missed.
- Author type does not separate agent from human authors; never name accounts.
- Worker runs are dispatches and no-ops, never output. Say 22 workers.
- The outage is co-occurrence, not proven cause; keep "with", never "because".
- Runs API `total_count` caps listing at 1,000 pages but `total_count` itself is exact.

## Story

```json story
{
  "id": "self-care-activity",
  "workflows": [
    "self-care"
  ],
  "status": "measured",
  "band": {
    "id": "selfcare",
    "role": "Establisher"
  },
  "headline": "One in three merged PRs this month came from the self-care campaign",
  "intent": {
    "problem": "Is self-care a real share of the repo’s work?",
    "outcome": "Ground the campaign in measured activity.",
    "source": "inferred",
    "provenance": [
      ".cracktro-work/context.md (Measured activity)"
    ],
    "beneficiaries": "CAO maintainers and reviewers, and readers of the CAO docs site and dashboard",
    "mechanism": "Explained from product docs cited in provenance.",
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
      "id": "repo-merged",
      "level": "activity",
      "claim": "PRs merged in githubnext/gh-cao.",
      "source": "gh pr list -R githubnext/gh-cao --state merged --search \"merged:2026-11-11..2026-12-11\" --limit 1000",
      "value": "526",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "sc-prs",
      "level": "outcome",
      "claim": "Self-care PRs opened / merged / closed unmerged / open.",
      "source": "search label:self-care is:pr created in window",
      "value": "223 / 177 / 26 / 4",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "sc-ttm",
      "level": "outcome",
      "claim": "Self-care time to merge (n=177).",
      "source": "mergedAt - createdAt over prs-merged-30d.json",
      "value": "p25 0.9 h, median 3.0 h, p75 8.6 h",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "worker-runs",
      "level": "activity",
      "claim": "Worker runs across 22 self-care workflows (include pre-activation no-ops).",
      "source": "actions runs API per lock file",
      "value": "20,808 runs, 10,067 success",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    }
  ],
  "narrative": {
    "patterns": [
      "accumulation"
    ],
    "thesis": "In 30 days self-care merged 177 of the repository’s 526 PRs (34%), with a median of 3.0 hours from draft to merge.",
    "structure": "aristotelian",
    "techniques": [
      "specificity",
      "motif"
    ],
    "beats": [
      {
        "assertion": "526 PRs merged in the repo.",
        "evidence": [
          "repo-merged"
        ],
        "visual": "grey strip"
      },
      {
        "assertion": "177 were self-care (34%).",
        "evidence": [
          "sc-prs"
        ],
        "visual": "purple lights"
      },
      {
        "assertion": "Median 3.0 h to merge.",
        "evidence": [
          "sc-ttm"
        ],
        "visual": "clock"
      },
      {
        "assertion": "20,808 worker runs are dispatches, not work.",
        "evidence": [
          "worker-runs"
        ],
        "visual": "faint run counter"
      }
    ],
    "limits": [
      "Label counts are lower bounds.",
      "Author type does not separate agent from human."
    ]
  },
  "layout": "Measured chart that animates into evidence: 526 merged-PR strip; 177 self-care merges light up purple; median 3.0 h to merge",
  "interaction": "hover values reveal evidence command/window",
  "reconsider": [
    "product docs or policy change",
    "measured window refresh changes a figure by >10%"
  ],
  "visualization": {
    "takeaway": "About one in three PRs merged this month came from self-care, half within three hours, and the merges stop when the orchestrator stops.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs, not with gh-aw internals",
    "data": "526 merged PRs over 31 UTC days (counts per day, two categories); 177 open-to-merge durations, 0.02-99.4 h, heavy right tail; measured, labels are a lower bound",
    "intent": [
      "part-to-whole",
      "temporal",
      "distribution"
    ],
    "patterns": [
      "reveal",
      "anomaly"
    ],
    "inventory": "2 of 45 slides classified (cao-timeline: timeline, calendar-heatmap); unit-chart and strip-plot unused; self-care band neighbours unclassified"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Unit chart that animates into evidence",
      "metaphor": "none",
      "mechanics": "One dot per merged PR stacked by UTC merge day; self-care dots light purple, the Dec 4-8 gap is boxed, then a log-hours strip of time to merge with quartile lines and a median PR evidence panel.",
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
          "unit-chart",
          "strip-plot"
        ],
        "composition": "juxtaposed",
        "animation": "staged-transition",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 2,
          "originality": 3,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Beats the duty roster: every dot is a real PR, the share and the outage gap read without a metaphor, and SVG circles at 526 marks are cheap."
    },
    {
      "stars": 7,
      "name": "Duty roster",
      "metaphor": "a ward duty roster: each day a column of shifts, self-care covering about a third",
      "mechanics": "Days as roster columns with shift cells filled by self-care or other contributors; the Dec 4-8 columns read 'no cover' while the scheduler was down.",
      "scores": {
        "intent": 2,
        "mapping": 1,
        "evidence": 2,
        "surprise": 2,
        "comprehension": 2,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "calendar-heatmap"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 1,
          "accuracy": 2,
          "memorability": 2,
          "accessibility": 2,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Shift metaphor implies scheduled coverage and repeats the ward-round world of cao-inspiration; heatmap colour is weaker than counted dots."
    },
    {
      "stars": 9,
      "name": "Predict the share",
      "metaphor": "a guessing game: the audience bets on self-care's share before the dots regroup",
      "mechanics": "Waffle of 526 squares; the presenter asks for a guess, then squares regroup by worker label (debug logging 50, Go logging 43, ...).",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "unit-chart",
          "stacked-bar"
        ],
        "composition": "single",
        "animation": "morph",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 3,
          "accessibility": 1,
          "originality": 3,
          "performance": 2
        }
      },
      "rationale": "Loses time and the outage; per-worker breakdown belongs to worker slides."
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
      "mechanism": 2,
      "grounding": 3,
      "significance": 3,
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 2,
      "honesty": 3,
      "coherence": 2
    },
    "notes": "Plain assertion-evidence slide, so metaphor scored on clarity of the encoding not on a world. Mechanism is 2: the slide shows output, not how workers are dispatched (orchestrator slide follows). Outage presented as co-occurrence only.",
    "tests": {
      "removal": "No metaphor to remove; counts, share, gap and time to merge stand on the ledger. Pass.",
      "substitution": "Not applicable: no metaphor world; the label-scoped unit chart is specific to this campaign's self-care label. Pass.",
      "causality": "Annotation says merges stopped 'with' the orchestrator, not 'because'; notes keep it as co-occurrence. Pass.",
      "diversity": "unit-chart and strip-plot are unused elsewhere in the classified inventory; band neighbours unclassified. Pass with lower-bound caveat.",
      "encoding": "Counts by position (stacked dots, common baseline), share by colour on top of counts, durations on a labelled log axis with p25/median/p75; window, n and snapshot on the measured strip. Pass."
    }
  }
}
```
