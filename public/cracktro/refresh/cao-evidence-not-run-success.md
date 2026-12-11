---
name: cracktro-refresh-cao-evidence-not-run-success
description: Recompute the measured cases on the cracktro "A green run is not an outcome, and missing evidence is not a healthy zero" slide and update deck/cao-evidence-not-run-success.js.
---

# Refresh: a green run is not an outcome

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-dashboard-debug-logging.md` | `$REPO` | worker; opens draft PRs | successful runs; PRs created in window and their state |
| `.github/workflows/self-care-docs-build-time-investigator.md` | `$REPO` | worker; files issues | successful runs; issues created in window, state, adoption in `docs.yml` |
| `.github/workflows/self-care-dashboard-review.md` | `$REPO` | worker; files issues | successful runs; review issues filed; `[aw]` incomplete reports |
| `.github/workflows/self-care.md` | `$REPO` | orchestrator | run conclusions per UTC day (Dec 4-8 fail-closed stretch) |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | workers | total worker runs (context only, never output) |

## 1. Slide

- File `public/cracktro/deck/cao-evidence-not-run-success.js`, CSS prefix `.ens`.
- `CASES[]`: per row `runs` (successful runs, string with thousands separator), `what`, `out`, `sub`, `verdict` (`kept` or `struck`), `cls` (`kept`, `miss`, `unknown`).
- `measured({ window, snapshot, values })`: window label, snapshot date, `20,808` worker runs and `22` workers.
- Evidence items: `evMerged` (an example merged debug-logging PR), `evProposal` (an open docs-build issue), `evIncomplete` (an `[aw]` incomplete report), `evOutage` (a failed orchestrator run in the stretch).
- `STEPS`, `notes` ("Measured:" sentence) and the `reading` table derive from `CASES`; update the hard-coded numbers in `STEPS` and `notes`.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days, inclusive). Snapshot 2026-12-11 (18:49Z; dashboard-review issue searches 19:10Z).
- Roll forward: keep a 31-day window ending on the snapshot day. If no full-failure stretch remains in the window, replace the peak row with the most recent window in which a worker had no evidence (or drop the row and its step); never show a healthy zero.
- Population: items created in the window, followed to their state at the snapshot. Do not mix with merged-in-window counts used on `self-care-activity`.

## 3. Sources

- Successful runs: Actions runs API per worker lock file with `status=success`.
- Outputs: `gh pr list` / `gh issue list` by worker label, created in window.
- Adoption of docs-build proposals: the current `.github/workflows/docs.yml`.
- Incomplete reports: `[aw]` issues carrying the `gh-aw-workflow-id: self-care-dashboard-review` footer.
- Outage: Actions runs API for `self-care.lock.yml`, grouped by UTC day; failed-step log of one run.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
runs() { gh api "repos/$REPO/actions/workflows/$1.lock.yml/runs?created=$W&per_page=1${2:+&status=$2}" --jq .total_count; }
for w in dashboard-debug-logging docs-build-time-investigator dashboard-review; do
  echo "$w $(runs self-care-$w success) / $(runs self-care-$w)"   # 1661/1703, 1648/1703, 1335/1704
done
gh pr list -R "$REPO" --state all --search "label:self-care:dashboard-debug-logging created:$W" --limit 1000 \
  --json state --jq 'group_by(.state)|map({(.[0].state):length})|add'          # MERGED 50, CLOSED 13, OPEN 1
gh issue list -R "$REPO" --state all --search "label:self-care:docs-build-time-investigator created:$W" \
  --json number,state,stateReason                                                # #20815 CLOSED NOT_PLANNED, #22341 OPEN
grep -n -E "filter|fetch-depth|^  [a-z-]+:$" .github/workflows/docs.yml          # neither recommendation present
gh issue list -R "$REPO" --state all --search "label:self-care:dashboard-review created:$W" --json number --jq length   # 0
gh search issues --repo "$REPO" "\"gh-aw-workflow-id: self-care-dashboard-review\" \"reported incomplete\" created:$W" \
  --limit 100 --json number --jq length                                          # 12
gh api --paginate "repos/$REPO/actions/workflows/self-care.lock.yml/runs?created=$W&per_page=100" \
  --jq '.workflow_runs[]|{created_at,conclusion}' > orch.jsonl
jq -rs 'group_by(.created_at[0:10])[]|"\(.[0].created_at[0:10]) \(map(select(.conclusion=="failure"))|length)/\(length)"' orch.jsonl
                                                                                 # 12-04..12-08: 69,71,71,70,71 all failure = 352/352
for f in .github/workflows/self-care-*.lock.yml; do runs "$(basename "$f" .lock.yml)"; done | paste -sd+ - | bc   # 20808
gh run view 47717969413 -R "$REPO" --log-failed | grep '##\[error\]'           # credential-unavailable
```

Baseline: debug logging 1,661 successful of 1,703 runs, 64 PRs created / 50 merged / 13 closed unmerged / 1 open; docs build-time investigator 1,648 of 1,703, 2 issues, 0 adopted (#20815 closed not planned, #22341 open, projected −233 s); dashboard review 1,335 of 1,704, 0 review issues, 12 incomplete reports (#22329 open); orchestrator Dec 4-8 352/352 failed at pre_activation, 0 worker runs; 20,808 worker runs across 22 workers.

## 5. Update steps

1. Replace `CASES` values, the `measured` values and window.
2. Update the numbers in `STEPS`, `notes` and the slides.md Summary, Captions and Steps.
3. Speaker notes keep the "Measured:" sentence with the new window; they must not match `/illustrative|synthetic|simulated/i`.
4. Pick evidence items with `node .agents/skills/cracktro/refresh/evidence.mjs mine --slide cao-evidence-not-run-success`; re-pin yaml/markdown sources with `repin` if the workflow files moved.
5. If a worker changes safe-output type (PR ↔ issue), change its row's `role` and outcome wording.

## 6. Validation

```sh
node --check public/cracktro/deck/cao-evidence-not-run-success.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" cao-evidence-not-run-success
node .agents/skills/cracktro/verify/shoot.mjs "$URL" cao-evidence-not-run-success --out "$TMPDIR/ens"
```

Lean: the slide states counts only, no derived formula; no companion `.lean` file.

## 7. Pitfalls

- Runs are not work: most successful worker runs are gated 20-minute no-ops. Show run counts only as what the run reports, never as output.
- Two PR populations exist. This slide uses items created in the window; `self-care-activity` uses PRs merged in the window. Never mix them.
- `docs-build-time-investigator` and `dashboard-review` emit issues, not PRs; zero PRs for them is expected, not a failure.
- Do not count `[aw]` failure issues as outputs; they are reports about a run.
- The Dec 4-8 row is about absence of evidence: zero worker failures because zero worker runs. Keep "no worker ran", never "workers were healthy".
- Say 22 workers. Never name accounts.
- Label and title-prefix searches are lower bounds; `gh pr list --search` stops at 1,000 results.

## Story

```json story
{
  "id": "cao-evidence-not-run-success",
  "workflows": [
    "self-care",
    "self-care-dashboard-debug-logging",
    "self-care-docs-build-time-investigator",
    "self-care-dashboard-review"
  ],
  "status": "measured",
  "band": {
    "id": "product",
    "role": "Peak"
  },
  "headline": "A green run is not an outcome, and missing evidence is not a healthy zero",
  "intent": {
    "problem": "Run success hides whether anything useful happened, and a quiet week can be an outage.",
    "outcome": "Make evidence-first measurement the core product idea, proven on CAO's own SelfCare campaign.",
    "source": "inferred",
    "provenance": [
      "docs/architecture-at-a-glance.md:30-33,46-49",
      "docs/setup-reference.md:200-203"
    ],
    "beneficiaries": "Platform and engineering leads evaluating CAO, and CAO contributors who maintain the self-care workers",
    "mechanism": "CAO follows runs to the outputs they declared and to each output's fate on GitHub; evidence it could not collect is reported as unavailable instead of zero.",
    "success": [
      "A first-time reader can say why two workers with the same green-run count are not equally useful.",
      "A reader can explain why zero failures in Dec 4-8 is unknown, not healthy."
    ],
    "questions": [
      "What does the reader need to believe before policy decides where agents may act?"
    ],
    "evolution": [
      {
        "when": "2026-12",
        "change": "Measured on the 2026-12-11 snapshot of the SelfCare campaign"
      }
    ]
  },
  "evidence": [
    {
      "id": "principle",
      "level": "context",
      "claim": "Evaluate results by following runs and outputs to accepted outcomes; missing evidence is not a healthy zero.",
      "source": "docs/architecture-at-a-glance.md:30-33"
    },
    {
      "id": "ddl-runs",
      "level": "activity",
      "claim": "Debug-logging worker successful runs.",
      "source": "gh api repos/githubnext/gh-cao/actions/workflows/self-care-dashboard-debug-logging.lock.yml/runs -f created=2026-11-11..2026-12-11 -f status=success --jq .total_count",
      "value": "1,661 of 1,703",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "ddl-prs",
      "level": "outcome",
      "claim": "Debug-logging PRs created in the window and their state at the snapshot.",
      "source": "gh pr list --state all --search 'label:self-care:dashboard-debug-logging created:2026-11-11..2026-12-11'",
      "value": "64 opened / 50 merged / 13 closed unmerged / 1 open",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "dbt-runs",
      "level": "activity",
      "claim": "Docs build-time investigator successful runs (mostly gated no-ops).",
      "source": "actions runs API, self-care-docs-build-time-investigator.lock.yml, status=success",
      "value": "1,648 of 1,703",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "dbt-issues",
      "level": "outcome",
      "claim": "Proposals filed and adoption.",
      "source": "gh issue list --state all --search 'label:self-care:docs-build-time-investigator created:2026-11-11..2026-12-11'; grep docs.yml",
      "value": "2 issues: #20815 closed not planned, #22341 open; neither change in docs.yml",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "dr-runs",
      "level": "activity",
      "claim": "Dashboard-review successful runs.",
      "source": "actions runs API, self-care-dashboard-review.lock.yml, status=success",
      "value": "1,335 of 1,704",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "dr-outputs",
      "level": "outcome",
      "claim": "Review issues filed; incomplete reports.",
      "source": "search label:self-care:dashboard-review created in window; [aw] failure-issue search",
      "value": "0 review issues; 12 runs reported incomplete (e.g. #22329)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z"
    },
    {
      "id": "outage",
      "level": "activity",
      "claim": "Orchestrator runs Dec 4-8 failed closed on credentials and no worker ran.",
      "source": "actions runs API, self-care.lock.yml, grouped by UTC day; run 47717969413 log",
      "value": "352 / 352 failed at pre_activation",
      "window": "2026-12-04..2026-12-08",
      "snapshot": "2026-12-11T18:49Z"
    },
    {
      "id": "worker-runs",
      "level": "activity",
      "claim": "Worker runs across 22 self-care workers (dispatches and no-ops, not output).",
      "source": "actions runs API per self-care-*.lock.yml total_count",
      "value": "20,808",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z"
    }
  ],
  "narrative": {
    "patterns": [
      "irony",
      "discovery",
      "prevention"
    ],
    "thesis": "CAO follows each run to its outputs and their fate on GitHub and treats missing evidence as unknown, never as a healthy zero.",
    "structure": "reversal",
    "techniques": [
      "juxtaposition",
      "specificity",
      "irony"
    ],
    "beats": [
      {
        "assertion": "Debug logging: 1,661 green runs and 50 merged PRs; here green agrees with evidence.",
        "evidence": [
          "ddl-runs",
          "ddl-prs"
        ],
        "visual": "row 1, blue kept outcome"
      },
      {
        "assertion": "Docs build-time investigator: 1,648 green runs, 2 proposals, 0 adopted.",
        "evidence": [
          "dbt-runs",
          "dbt-issues"
        ],
        "visual": "row 2, healthy struck out"
      },
      {
        "assertion": "Dashboard review: 1,335 green runs, 0 review issues, 12 incomplete reports.",
        "evidence": [
          "dr-runs",
          "dr-outputs"
        ],
        "visual": "row 3, struck out"
      },
      {
        "assertion": "Dec 4-8: zero worker failures and zero worker runs; that week is unknown, not zero.",
        "evidence": [
          "outage"
        ],
        "visual": "row 4 peak, dashed UNKNOWN cell"
      },
      {
        "assertion": "Runs say a job finished; outcomes say what landed; gaps stay unknown.",
        "evidence": [
          "principle",
          "worker-runs"
        ],
        "visual": "tally line"
      }
    ],
    "limits": [
      "Counts are items created in the window, followed to state at the snapshot; later adoption is not counted.",
      "Label and title-prefix searches are lower bounds.",
      "Dashboard-review figures come from a 19:10Z pass on the same day."
    ]
  },
  "layout": "Side-by-side race / strike-out: four case rows; a green run lane races an evidence lane, the run's 'reads as healthy' chip is struck out where evidence disagrees, and the Dec 4-8 row ends in a dashed UNKNOWN cell.",
  "interaction": "stepped reveal, one case per step; evidence buttons on each outcome cell and on the docs claim",
  "reconsider": [
    "product docs or policy change",
    "measured window refresh changes a figure by >10%",
    "a worker changes its safe-output type"
  ],
  "visualization": {
    "takeaway": "Similar green-run counts hide very different outcomes, and a week with no failures can be a week with no evidence.",
    "audience": "platform and engineering leads new to CAO; comfortable with Actions and PRs",
    "data": "4 cases x (successful-run count, outcome counts and states); measured; one case has no worker runs at all",
    "intent": [
      "comparison",
      "uncertainty"
    ],
    "patterns": [
      "contrast",
      "reveal",
      "anomaly"
    ],
    "inventory": "product band: router fan-out, scenario console, transform pipeline, swimlane; no other strike-out board in the deck"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Race board with strike-outs",
      "metaphor": "none",
      "mechanics": "Four case rows; each run lane lands green, then its evidence lands and the run's 'reads as healthy' reading is kept (blue) or struck out (orange); the peak row's evidence is a dashed UNKNOWN cell.",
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
          "table",
          "big-number",
          "custom:strike-out"
        ],
        "composition": "juxtaposed",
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
      "rationale": "Every row is a real worker with its own evidence, the strike-out makes the reversal visible without a metaphor, and the unknown row lands the second half of the headline."
    },
    {
      "stars": 7,
      "name": "Two dials",
      "metaphor": "a dashboard with a run gauge and an outcome gauge that disagree",
      "mechanics": "A green run-success gauge pinned high beside an outcome gauge per worker.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 2,
        "comprehension": 2,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "custom:gauge"
        ],
        "composition": "panels",
        "animation": "staged-transition",
        "scores": {
          "perception": 1,
          "accuracy": 1,
          "memorability": 2,
          "accessibility": 2,
          "originality": 1,
          "performance": 3
        }
      },
      "selected": false,
      "rationale": "Gauges are poor at counts and cannot show the unknown case honestly."
    },
    {
      "stars": 9,
      "name": "Run-to-outcome funnel",
      "metaphor": "none",
      "mechanics": "20,808 runs narrow into outputs and merged changes.",
      "scores": {
        "intent": 2,
        "mapping": 1,
        "evidence": 3,
        "surprise": 2,
        "comprehension": 2,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "custom:funnel"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 2,
          "accessibility": 2,
          "originality": 1,
          "performance": 3
        }
      },
      "selected": false,
      "rationale": "Implies runs convert into output and hides the unknown case; repeats the transform-pipeline shape used by the policy slide."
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
    "notes": "Plain assertion-evidence board; metaphor scored on encoding clarity. Mechanism 2: shows what CAO evaluates, not how collection works (dashboard slide precedes).",
    "tests": {
      "removal": "No metaphor; rows stand on evidence. Pass.",
      "substitution": "Cases are this campaign's workers, not generic. Pass.",
      "causality": "Outage row states co-occurrence of failed orchestrator runs and no worker runs, both measured. Pass.",
      "diversity": "Strike-out board unused elsewhere in the product band. Pass.",
      "encoding": "Counts as labelled big numbers, verdict by strike-through plus text, unknown by dashed border plus the word UNKNOWN; window and snapshot on the measured strip. Pass."
    }
  }
}
```
