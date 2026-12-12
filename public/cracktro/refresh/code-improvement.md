---
name: cracktro-refresh-code-improvement
description: Recompute the measured data on the cracktro "A worker with 152 merged PRs produced none this month: its baseline check fails first" slide and update deck/code-improvement.js.
---

# Refresh: code improvement

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-code-improvement.md` | `$REPO` | worker; pre-agent baseline, then one draft PR per run | PRs titled `[dashboard-components]` (all time); run conclusions and failing step; e2e errors in sampled logs |
| `.github/workflows/cao-evolution-failures-investigator.md` | `$REPO` | investigator; files fix requests for failing workflows | issue #21475 and its state |

## 1. Slide

- File `public/cracktro/deck/code-improvement.js`, CSS prefix `.ci-`.
- `MERGES` (merged PRs per UTC day, all time) → `MERGED`; `OPENED` (all PRs with the title prefix); `RUNS` (window run conclusions).
- `run` evidence: example dispatch 48390437928 and its log summary; trace chips (4,168 unit tests, 50 failed e2e) come from the same log.
- Log panel counts (25 POSTGRES_URL, 24 WebKit, 1 assertion) per failed test in that log.
- `ex14648`, `cfgEv` (lines 125-134), `ex14648.source` (lines 101-106) at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`; `issue` (#21475).
- Footer text, speaker notes "Measured:" sentence, `STEPS`, reading tables.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run/PR creation). Snapshot 2026-12-11 (19:05Z). History axis runs from the first PR (2026-08-29) to the snapshot day.
- Roll forward: keep a 31-day window ending on the snapshot day. If the worker opens PRs again, the slide's thesis ends: retire or remake it (see `reconsider`).

## 3. Sources

- PRs: `gh pr list` search on title prefix `[dashboard-components]` (the workflow's `title-prefix`). Exclude #9846, #443, #14658, #176, #419 — they match the text but are not worker output. Label `dashboard-component-refactor` gives 169/151 (one PR lacks the label).
- Runs: Actions runs API for `self-care-code-improvement.lock.yml`; the API caps a filtered query at 1,000 results, so fetch the window in date chunks.
- Failing step: jobs API for a systematic sample of failed runs (every 38th of 1,136 → 30).
- Cause: `gh run view --log-failed` on sampled runs; count failed tests per error.
- Requirement date: `git log -S"explicitly configured disposable POSTGRES_URL"` → #20668 (2026-11-12).

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 400 --search 'in:title "[dashboard-components]"' \
  --json number,title,state,createdAt,mergedAt,additions,deletions > ci-all.json
jq '[.[]|select(.title|startswith("[dashboard-components]"))]|length, (map(select(.mergedAt))|length)' ci-all.json   # 170, 152
jq -r '.[]|select(.mergedAt and (.title|startswith("[dashboard-components]")))|.mergedAt[5:10]' ci-all.json | sort | uniq -c  # MERGES
jq '[.[]|select(.title|startswith("[dashboard-components]")) and (.createdAt >= "2026-11-11")]|length' ci-all.json  # 0
for r in 2026-11-11..2026-11-20 2026-11-21..2026-11-30 2026-12-01..2026-12-05 2026-12-06..2026-12-11; do
  gh api --paginate "repos/$REPO/actions/workflows/self-care-code-improvement.lock.yml/runs?created=$r&per_page=100" \
    --jq '.workflow_runs[]|select(.created_at <= "2026-12-11T19:05:00Z")|[.id,.conclusion]|@tsv'
done > ci-runs.tsv
cut -f2 ci-runs.tsv | sort | uniq -c                         # 1704: 1136 failure, 566 cancelled, 2 success
awk -F'\t' '$2=="failure"' ci-runs.tsv | awk 'NR%38==1{print $1}' | while read id; do
  gh api "repos/$REPO/actions/runs/$id/jobs" --jq '.jobs[]|select(.conclusion=="failure")|[.name,(.steps[]|select(.conclusion=="failure")|.name)]|@tsv'
done | sort | uniq -c                                       # 29 agent/Validate dashboard baseline, 1 pre_activation/checkout
gh run view 48390437928 -R "$REPO" --log-failed > ci-log.txt  # 319 tests: 50 failed, 4 did not run, 265 passed
gh issue view 21475 -R "$REPO" --json state,stateReason,closedAt   # CLOSED NOT_PLANNED 2026-12-08
gh issue list -R "$REPO" --state all --search 'in:title "SelfCare / Code Quality" created:'"$W" --json number | jq length  # 26
```

Baseline: 170 PRs all time, 152 merged, 18 closed, 0 in the window; last merge 2026-09-29; median 15 min to merge, median 47 changed lines. Window: 1,704 runs (1,136 failure, 566 cancelled, 2 success with the agent job skipped); no runs 2026-12-04..08 (orchestrator credential outage). Sample: 29 of 30 failures at Validate dashboard baseline; 7 of 10 cancelled runs cancelled inside it. Run 48390437928: unit 425 files / 4,168 tests passed; e2e 25 POSTGRES_URL, 24 WebKit missing, 1 assertion. 26 failure-report issues; #21475 closed not planned.

## 5. Update steps

1. Replace `MERGES`, `OPENED`, `RUNS`; heading, Summary and `measured` values follow.
2. If the example run ages out, pick the latest failed run whose failing step is the baseline and recount its log panel.
3. Update footer, notes, reading text and slides.md Captions/Steps.
4. Speaker notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin workflow evidence with `refresh/evidence.md` if the workflow file moved; recheck that lines 125-134 still install only Chromium.

## 6. Validation

```sh
node --check public/cracktro/deck/code-improvement.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" code-improvement
node .agents/skills/cracktro/verify/shoot.mjs "$URL" code-improvement --out "$TMPDIR/ci"
```

## 7. Pitfalls

- Runs are dispatches, not work; never present run counts as output.
- The cause comes from 3 sampled logs (2026-11-13 to 2026-12-09); the failing step from 30 sampled runs. Say "sampled".
- The worker also produced nothing from 2026-09-30 to 2026-11-10 (402 failed, 598 cancelled runs); the PostgreSQL requirement (2026-11-12) explains this window only. Do not claim it caused the October stop.
- Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "code-improvement",
  "workflows": [
    "self-care-code-improvement"
  ],
  "status": "measured",
  "band": {
    "id": "dashboard",
    "role": "peak"
  },
  "headline": "A worker with 152 merged PRs produced none this month: its baseline check fails first",
  "intent": {
    "problem": "Dashboard UI code accumulates duplicated constructs across components, raising change cost and drift.",
    "outcome": "Each run removes one duplicated construct with a small draft PR that passes typecheck, lint, unit and e2e tests.",
    "source": "inferred",
    "provenance": [
      ".github/workflows/self-care-code-improvement.md lines 100-173 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "run 48390437928 log; issue #21475"
    ],
    "beneficiaries": "Dashboard contributors",
    "mechanism": "SelfCare dispatches the worker; pre-agent steps install dependencies and Chromium and run a full baseline; only if it passes does the agent pick a duplicated construct and open one draft PR.",
    "success": [
      "A reader can say exactly where the worker stops and why no code change can fix it."
    ],
    "questions": [
      "Did the worker ever ship?",
      "Where does a run stop now?",
      "Why does that check fail?",
      "Did anyone act on it?"
    ],
    "evolution": [
      {
        "when": "2026-09-01",
        "change": "Created (#443)"
      },
      {
        "when": "2026-11-12",
        "change": "Dashboard e2e tests require PostgreSQL (#20668)"
      },
      {
        "when": "2026-12-08",
        "change": "Fix request #21475 closed not planned"
      }
    ]
  },
  "evidence": [
    {
      "id": "ci-history",
      "level": "outcome",
      "claim": "PRs opened / merged all time; last merge.",
      "source": "gh pr list search title prefix [dashboard-components]",
      "value": "170 / 152; last merge 2026-09-29",
      "window": "all time",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ci-window",
      "level": "outcome",
      "claim": "PRs opened in the window.",
      "source": "same search, created 2026-11-11..2026-12-11",
      "value": "0",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ci-step",
      "level": "activity",
      "claim": "Sampled failed runs that stop at Validate dashboard baseline.",
      "source": "jobs API, every 38th failed run",
      "value": "29 of 30",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ci-cause",
      "level": "activity",
      "claim": "Failed e2e tests by error in run 48390437928.",
      "source": "gh run view 48390437928 --log-failed",
      "value": "25 POSTGRES_URL, 24 WebKit missing, 1 assertion (of 50)",
      "window": "2026-12-09",
      "snapshot": "2026-12-11T19:05Z",
      "attribution": "Workflow lines 125-134 install only Chromium and provision no database; consistent with 2 older sampled logs"
    },
    {
      "id": "ci-runs",
      "level": "activity",
      "claim": "Runs and conclusions (not work).",
      "source": "actions runs API, self-care-code-improvement.lock.yml, 4 date chunks",
      "value": "1,704 runs: 1,136 failure, 566 cancelled, 2 success (agent skipped)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ci-issue",
      "level": "outcome",
      "claim": "Fix request for the baseline.",
      "source": "gh issue view 21475",
      "value": "closed not planned 2026-12-08",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    }
  ],
  "narrative": {
    "patterns": [
      "irony",
      "discovery"
    ],
    "thesis": "The worker that merged 152 PRs is not broken in its code or prompt: its own pre-agent check demands a database and a browser it never installs.",
    "structure": "recognition",
    "techniques": [
      "juxtaposition",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "It shipped 152 merged PRs, then nothing.",
        "evidence": [
          "ci-history",
          "ci-window"
        ],
        "visual": "daily merge bars, flat line, shaded empty window"
      },
      {
        "assertion": "Every run stops at the baseline, before the agent.",
        "evidence": [
          "ci-step"
        ],
        "visual": "a token runs down one dispatch's steps and halts red at e2e"
      },
      {
        "assertion": "The e2e suite needs PostgreSQL and WebKit; the workflow installs only Chromium.",
        "evidence": [
          "ci-cause"
        ],
        "visual": "wire from the red chip to error counts, wired to the config lines"
      },
      {
        "assertion": "The fix was requested and declined; runs are not work.",
        "evidence": [
          "ci-runs",
          "ci-issue"
        ],
        "visual": "footnote with issue evidence"
      }
    ],
    "limits": [
      "Cause from 3 sampled logs; failing step from 30 sampled runs.",
      "No runs 2026-12-04..08 (orchestrator credential outage).",
      "The October stop predates the PostgreSQL requirement and is not explained here."
    ]
  },
  "layout": "Trace across panels: merge history (top left), one dispatch's step trace (top right), e2e errors (bottom left) wired to the provisioning config (bottom right), limits footer.",
  "interaction": "Evidence buttons open #14648 with its safe-output config, run 48390437928, workflow lines 125-134, and issue #21475.",
  "reconsider": [
    "The worker opens a PR again",
    "The baseline step changes or provisions PostgreSQL",
    "A window refresh moves the run counts by more than 10%"
  ],
  "visualization": {
    "takeaway": "A productive worker went silent because its pre-agent baseline needs PostgreSQL and WebKit that it never provisions; the agent never starts.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "105 days of merge counts (152 merges), 1 traced run, 50 classified test failures, 2 limit ratios; measured",
    "intent": [
      "temporal",
      "flow"
    ],
    "patterns": [
      "anomaly",
      "reveal"
    ],
    "inventory": "dashboard band neighbours use code-diff (reactive-ui-expert) and unit-chart; no other slide traces a single run step by step"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Trace across panels",
      "metaphor": "none",
      "mechanics": "History bars, then one run's step trace halting at e2e, then error counts wired to the config lines, then limits.",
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
          "bar-chart",
          "flow-diagram",
          "code-listing"
        ],
        "composition": "juxtaposed",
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
      "rationale": "Each panel answers the next question; the wires carry the cause from the red chip to the config line."
    },
    {
      "stars": 7,
      "name": "Locked door",
      "metaphor": "a worker at a door whose key (a database) was never handed over",
      "mechanics": "Worker sprite walks to a door; it stays shut; a key labelled PostgreSQL sits outside the building.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 1,
        "surprise": 2,
        "comprehension": 3,
        "originality": 2,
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
          "originality": 2,
          "performance": 2
        }
      },
      "rationale": "Memorable but hides the WebKit half and the real log evidence."
    },
    {
      "stars": 9,
      "name": "Run wall",
      "metaphor": "none",
      "mechanics": "1,704 run cells coloured by conclusion, zooming into one.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 2,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "unit-chart"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 2,
          "originality": 1,
          "performance": 2
        }
      },
      "rationale": "Presents runs as the subject, which the deck forbids treating as work."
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
      "significance": 3,
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Peak of the dashboard band: the irony of a productive worker silenced by its own check, with the cause traced to two missing provisions. Limits (sampled logs, outage gap, unexplained October stop) stated.",
    "tests": {
      "removal": "No metaphor; panels stand alone. Pass.",
      "substitution": "Specific to this worker's baseline and log. Pass.",
      "causality": "Claims the window's failures come from unprovisioned PostgreSQL/WebKit, backed by per-test error counts and the config; October stop explicitly not explained. Pass.",
      "diversity": "Only single-run step trace in the deck. Pass.",
      "encoding": "Merge counts on a labelled day axis with window shading; test counts as direct labels; window, n and snapshot on the measured strip. Pass."
    }
  }
}
```
