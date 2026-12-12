---
name: cracktro-refresh-self-care-results
description: Recompute the measured per-worker data on the cracktro "Same 1,704 runs: fifty merges for one worker, none for another" slide and update deck/self-care-results.js.
---

# Refresh: self-care results

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care.md` | `$REPO` | orchestrator; dispatches the workers | context only (outage) |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | open draft PRs or issues via safe outputs | runs per worker; merged PRs by `self-care:<worker>` label or title prefix; failure and incomplete report issues |

## 1. Slide

- File `public/cracktro/deck/self-care-results.js`, CSS prefix `.scr-`.
- `GROUPS`: four outcome groups; each row `[workflow, tile name, runs, mergedPRs, reason line 1?, reason line 2?]`. Group membership follows the data, not a fixed list. Tiles lay out as two rows of labelled merges (6 + 5), one row of prefix + checks (2 + 4) and one row of zeros (5); regroup the rows if counts change.
- `RUNS` (sum of worker runs), `measured` window/snapshot and `HOT` (the hero pair: two workers with equal runs and opposite outcomes, `A` and `B`). The heading names the hero pair's shared run count and merge totals.
- Evidence: `baseline` (issue #21475 plus yaml `self-care-code-improvement.md` L128-L134, beside the hero zero) and `incomplete` (issue #22331 line 12, beside the zero tiles).
- Speaker notes "Measured:" sentence, `STEPS`, reading tables.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days, inclusive). Snapshot 2026-12-11 (18:49Z).
- Population: PRs **merged in the window** (not the creation cohort). Never mix with created-in-window counts.
- Roll forward: keep a 31-day window ending on the snapshot day; recompute every row; regroup workers.

## 3. Sources

- Worker runs: Actions runs API `total_count` per `self-care-*.lock.yml`.
- Merged PRs: `gh pr list --state merged --search merged:$W` with labels and titles.
- Zero reasons: failure-report issues carrying `gh-aw-workflow-id: self-care-<worker>`, failures-investigator issues, and issue closure reasons.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
for f in .github/workflows/self-care-*.lock.yml; do
  b=$(basename "$f" .lock.yml)
  printf '%s %s %s\n' "${b#self-care-}" \
    "$(gh api "repos/$REPO/actions/workflows/$b.lock.yml/runs?created=$W&per_page=1" --jq .total_count)" \
    "$(gh api "repos/$REPO/actions/workflows/$b.lock.yml/runs?created=$W&status=success&per_page=1" --jq .total_count)"
done > runs.txt                                       # 22 rows; runs sum 20808, success 10067
gh pr list -R "$REPO" --state merged --search "merged:$W" --limit 1000 --json number,labels,title > prs.json
jq 'length' prs.json                                  # 526
jq -r '[.[]|.labels[].name|select(startswith("self-care:"))]|group_by(.)|map("\(.[0]) \(length)")[]' prs.json  # 11 workers, sum 177
# Unlabelled merges by worker title prefix (check each worker's safe-outputs title-prefix):
jq '[.[]|select((.labels|length)==0 and (.title|startswith("[self-care:data-acquisition-audit]")))]|length' prs.json  # 13
jq '[.[]|select((any(.labels[];.name=="self-care")|not) and (.title|startswith("Primer branding: ")))]|length' prs.json  # 1
# Zero reasons: failure reports per worker, then read the newest few.
for w in code-improvement dashboard-language-refactor cli-consistency dashboard-performance agent-discoverability; do
  gh issue list -R "$REPO" --state all --search "\"gh-aw-workflow-id: self-care-$w\" in:body created:$W" --limit 100 \
    --json number,title,stateReason --jq "\"$w \(length)\""
done
```

Baseline (snapshot 2026-12-11): runs 20,808 (10,067 success); labelled merges 177 of 526 (34%) — debug-logging 50, server-go-logging 43, accessibility 17, docs-maintainer 15, specs-maintainer 13, glossary 13, calesi 9, reactive-ui 7, database-architecture 4, server-soc2 3, dashboard-data-schema 3; unlabelled 14 (data-acquisition-audit 13, primer-brand 1). Zeros: code-improvement (1,704 runs, 2 success; 24 of 26 reports failed before the agent at "Validate dashboard baseline"; #21475), dashboard-language-refactor (1,704 runs, 0 success; 23 of 24 before the agent at "Install dashboard dependencies"; #21533), cli-consistency (145/1,705 success; 41 reports, 22 incomplete, e.g. #22331), dashboard-performance (431/1,706 success; 33 reports, 21 incomplete, 5 engine crash), agent-discoverability (27 runs; 5 issues all closed not planned). Checks with nothing adopted: pages-health, dashboard-review, docs-build-time-investigator, documentation-discoverability.

## 5. Update steps

1. Replace `GROUPS` rows and `RUNS`; move workers between groups as outcomes change; keep exactly the 22 workers that exist.
2. If the zero count changes, update the "5 ZEROS" group label, slides.md Summary/Captions/Steps and `STEPS`; headings stay unique deck-wide.
3. Re-pick `HOT` (the hero pair) only when two workers still share run counts with opposite outcomes, and update the heading to match; otherwise lead with the top and a zero worker of similar runs and say so in the heading.
4. Speaker notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin evidence with `refresh/evidence.mjs` if the workflow or issue body moved.

## 6. Validation

```sh
node --check public/cracktro/deck/self-care-results.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" self-care-results
node .agents/skills/cracktro/verify/shoot.mjs "$URL" self-care-results --out "$TMPDIR/scr"
```

## 7. Pitfalls

- Runs are dispatches, mostly no-ops; never compute or imply cost per merge from them.
- Label and title-prefix counts are lower bounds.
- "Stopped before the agent" applies only to workers whose reports name a pre-agent step; do not generalise to all zeros.
- Say 22 workers; never name accounts.

## Story

```json story
{
  "id": "self-care-results",
  "workflows": [
    "self-care"
  ],
  "status": "measured",
  "band": {
    "id": "results",
    "role": "Release"
  },
  "headline": "Same 1,704 runs: fifty merges for one worker, none for another",
  "intent": {
    "problem": "What did it add up to?",
    "outcome": "Close the measured story honestly.",
    "source": "inferred",
    "provenance": [
      ".cracktro-work/context.md (Measured activity)",
      ".cracktro-work/inventory.json"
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
      "id": "worker-runs",
      "level": "activity",
      "claim": "Worker runs across 22 workflows.",
      "source": "actions runs API per lock file",
      "value": "20,808 runs, 10,067 success",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "sc-prs",
      "level": "outcome",
      "claim": "Merged-in-window PRs carrying the self-care label, by worker label (population: merged in window, not creation cohort).",
      "source": "gh pr list --state merged --search merged:2026-11-11..2026-12-11 → labels self-care:<worker>",
      "value": "177 of 526 (34%) across 11 workers",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "sc-prefix",
      "level": "outcome",
      "claim": "Merged-in-window PRs matching a worker title prefix without the self-care label.",
      "source": "title prefixes [self-care:data-acquisition-audit] and 'Primer branding: '",
      "value": "14 (data-acquisition-audit 13, primer-brand-checker 1)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "zeros",
      "level": "outcome",
      "claim": "Workers with zero accepted output in the window.",
      "source": "failure-report issues per worker (gh-aw-workflow-id marker), investigator #21475, #21533; incomplete report #22331",
      "value": "code-improvement and dashboard-language-refactor stopped before the agent (baseline step, dependency install); cli-consistency and dashboard-performance reported incomplete; agent-discoverability proposals all closed not planned",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    }
  ],
  "narrative": {
    "patterns": [
      "irony",
      "unfinished"
    ],
    "thesis": "Two workers ran 1,704 times each: 50 merges vs none. Across 22 workers, 20,808 runs gave 177 labelled merges; five had nothing accepted, two stuck in setup, three incomplete or declined.",
    "structure": "tension",
    "techniques": [
      "juxtaposition",
      "callback"
    ],
    "beats": [
      {
        "assertion": "Two workers, same 1,704 runs: which merged?",
        "evidence": [
          "worker-runs"
        ],
        "visual": "two identical run bars, results hidden"
      },
      {
        "assertion": "50 merges against none; the zero stopped before the agent.",
        "evidence": [
          "worker-runs",
          "sc-prs",
          "zeros"
        ],
        "visual": "50 unit dots vs dashed empty box, baseline evidence"
      },
      {
        "assertion": "All 22 workers: 177 labelled merges across 11, plus 14 by prefix.",
        "evidence": [
          "sc-prs",
          "sc-prefix"
        ],
        "visual": "small-multiple tiles with unit dots and run counts"
      },
      {
        "assertion": "Four checks adopted nothing; five zeros, each with its reason.",
        "evidence": [
          "zeros"
        ],
        "visual": "dashed zero tiles with reasons, hero pair outlined, incomplete-report evidence"
      }
    ],
    "limits": [
      "Runs include pre-activation no-ops; cost per merge is not computed.",
      "Label and title-prefix counts are lower bounds.",
      "Merged-in-window population only; never mixed with the creation cohort."
    ]
  },
  "layout": "Side-by-side race / strike-out: two 1,704-run workers (50 merges vs 0), then small multiples of all 22 workers by outcome",
  "interaction": "hover values reveal evidence command/window",
  "reconsider": [
    "product docs or policy change",
    "measured window refresh changes a figure by >10%"
  ],
  "concepts": [
    {
      "stars": 5,
      "name": "Clinic check-up chart",
      "metaphor": "none",
      "mechanics": "22 worker rows in four outcome groups; faint linear run bars, one green dot per merged PR, dashed reason chips on the five zeros; KPI tiles; final step outlines two 1,704-run rows (50 vs 0).",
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
          "bar-chart",
          "big-number"
        ],
        "composition": "dashboard",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "First shipped version; ranked 65.2 because the dense ledger, KPI tiles and long caption hid the 1,704-run contrast. Superseded by the contrast-first small multiples."
    },
    {
      "stars": 7,
      "name": "Funnel from runs to merges",
      "metaphor": "none",
      "mechanics": "20,808 runs → 10,067 success → 223 PRs → 177 merged.",
      "scores": {
        "intent": 2,
        "mapping": 1,
        "evidence": 2,
        "surprise": 1,
        "comprehension": 2,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "funnel"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 1,
          "accessibility": 2,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Implies runs convert into PRs and mixes populations (creation cohort vs merged in window)."
    },
    {
      "stars": 9,
      "name": "Same runs, opposite outcomes",
      "metaphor": "none",
      "mechanics": "Open on two rows only (1,704 runs each), predict which merged; reveal 50 vs 0 with evidence, then small multiples of all 22 workers grouped by outcome.",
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
          "small-multiples",
          "big-number"
        ],
        "composition": "sequential",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 3,
          "accessibility": 2,
          "originality": 3,
          "performance": 2
        }
      },
      "rationale": "Story Rank remake: leading with the contrast keeps the takeaway on screen; small multiples keep every worker's totals and reasons without the dense ledger.",
      "selected": true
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
      "coherence": 3
    },
    "notes": "Remade after Story Rank 65.2: leads with the 1,704-run contrast, replaces the ledger and KPI tiles with small multiples, drops the long caption. Population stays merged-in-window throughout; creation-cohort numbers not used.",
    "tests": {
      "removal": "No metaphor world; the ledger reads on counts and notes alone. Pass.",
      "substitution": "Not applicable: no metaphor; rows are this campaign's 22 real workers. Pass.",
      "causality": "Zero reasons quote failure reports (pre-agent step or agent-declared incomplete); no claim that runs cause merges. Pass.",
      "diversity": "Differs from band neighbours (swimlane, boundary map) and from the daily unit chart on self-care-activity: a two-worker contrast plus per-worker small multiples instead of days. Pass.",
      "encoding": "Runs by equal-length bars and numbers, merges by counted unit dots with direct counts, outcome by grouped position, dashed outline and text; colour only highlights. Pass."
    }
  },
  "visualization": {
    "takeaway": "Runs are not output: a few workers produce most merges, and the five zeros split into setup failures and incomplete or declined agent work.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs and Actions, not gh-aw internals",
    "data": "22 workers × (runs 6-1,706, merged PRs 0-50, outcome note); 20,808 runs, 177 labelled + 14 unlabelled merges; measured 31-day window, labels a lower bound",
    "intent": [
      "comparison",
      "part-to-whole"
    ],
    "patterns": [
      "contrast",
      "reveal"
    ],
    "inventory": "results band: self-care-hand-offs (swimlane loop), self-care-guardrails (boundary map); selfcare band self-care-activity already uses a daily unit chart, so this slide is a per-worker ledger, not a time series"
  }
}
```
