---
name: cracktro-refresh-reactive-ui-expert
description: Recompute the measured data on the cracktro "Five merged PRs moved chart counting out of main-thread JavaScript and into worker queries" slide and update deck/reactive-ui-expert.js.
---

# Refresh: reactive UI expert

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-reactive-ui-expert.md` | `$REPO` | worker; opens one draft PR per run, protected skill edits fall back to issues | PRs and fallback issues labelled `self-care:reactive-ui-expert`; run conclusions (context only) |

## 1. Slide

- File `public/cracktro/deck/reactive-ui-expert.js`, CSS prefix `.rui-`.
- `PRS`: `[number, short theme, hours open→merge or null if open, movesCountingToQuery]` for every labelled PR created in the window. `merged`, `counting`, `median` derive from it.
- Code panes (`view`, `query`): verbatim lines of the example PR's view diff and added query (`dashboard/site/dashboard-fragments/campaigns.json` at merge commit `eb6bf75e74c853ac9800288e2c3be9ae140bc8a7`).
- `pr` evidence (example PR body, `outcome` time to merge) and its markdown source (line 154); `change` box evidence (line 162); `fallback` yaml evidence (lines 103-112) — all at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`.
- Footer text and `fallback.note`: fallback issues expired/total; runs failed/total.
- Speaker notes "Measured:" sentence, `STEPS`, reading table.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, inclusive, by PR/issue/run creation). Snapshot 2026-12-11 (19:05Z).
- Roll forward: keep a 31-day window ending on the snapshot day; recompute `PRS`, issue and run counts; swap the example PR only if it leaves the window (keep a merged counting migration with a JSON-only diff).

## 3. Sources

- PRs: `gh pr list` (GraphQL search) on `$REPO`, label `self-care:reactive-ui-expert` (title prefix `[self-care:reactive-ui]` gives the same set).
- Fallback issues: `gh issue list` with the same label; `stateReason` NOT_PLANNED = closed on 7-day expiry (each carries the "automatically closed because it expired" comment).
- Runs: Actions runs API for `self-care-reactive-ui-expert.lock.yml`. TLS failure context: issue #21476.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 200 --search "label:self-care:reactive-ui-expert created:$W" \
  --json number,title,state,createdAt,mergedAt,additions,deletions,changedFiles > rui-prs.json
jq 'length, (group_by(.state)|map({(.[0].state):length})|add)' rui-prs.json        # 8, MERGED 7, OPEN 1
jq -r '.[]|[.number,.state,(if .mergedAt then (((.mergedAt|fromdate)-(.createdAt|fromdate))/36|round/100) else "open" end),.title]|@tsv' rui-prs.json
# PRS hours: 22065 20.3, 22155 4.7, 22196 8.47, 22385 0.98, 22401 0.61, 22405 4.3, 22410 0.05, 22465 open
jq '[.[]|select(.mergedAt)|((.mergedAt|fromdate)-(.createdAt|fromdate))/3600]|sort|.[(length-1)/2|floor]' rui-prs.json  # 4.3 (n=7)
jq '[.[]|select(.mergedAt and (.title|test("counting into a declarative query")))]|length' rui-prs.json  # 5
gh issue list -R "$REPO" --state all --limit 200 --label self-care:reactive-ui-expert --search "created:$W" \
  --json number,title,state,stateReason | jq 'length, (map(.stateReason)|group_by(.)|map({(.[0]):length})|add)'  # 25, NOT_PLANNED 24, COMPLETED 1
gh api --paginate "repos/$REPO/actions/workflows/self-care-reactive-ui-expert.lock.yml/runs?created=$W&per_page=100" \
  --jq '.workflow_runs[].conclusion' | sort | uniq -c                                 # 1703: 351 success, 1183 failure, 166 cancelled
git show eb6bf75e74c853ac9800288e2c3be9ae140bc8a7 -- dashboard/site/dashboard-fragments/campaigns.json  # code panes
```

Baseline: 8 opened / 7 merged / 0 closed unmerged / 1 open (#22465); 5 merged counting migrations (#22196, #22385, #22401, #22405, #22410) plus open #22465; TTM median 4.3 h (min 3 min, max 20.3 h); #22401 merged 37 min after opening, +66/−3, 4 files; 25 fallback issues, 24 expired, 1 completed (#22007); 1,703 runs, 351 success, 1,183 failure, 166 cancelled. The run count keeps rising after the snapshot for windows ending today (1,713 at 2026-12-11 later).

## 5. Update steps

1. Replace `PRS`; the heading, Summary and `measured` values follow from `merged`, `counting`, `median` — reword the heading if `counting` changes.
2. Update footer, `fallback.note`, notes, reading text and slides.md Captions/Steps for issue and run counts.
3. Speaker notes keep the "Measured:" sentence with the new window; they must not match `/illustrative|synthetic|simulated/i`.
4. If the example PR changes, re-copy its view diff and query lines verbatim and update `pr` (title, body excerpt, outcome).
5. Re-pin the workflow evidence with `refresh/evidence.md` if the workflow file moved.

## 6. Validation

```sh
node --check public/cracktro/deck/reactive-ui-expert.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" reactive-ui-expert
node .agents/skills/cracktro/verify/shoot.mjs "$URL" reactive-ui-expert --out "$TMPDIR/rui"
```

## 7. Pitfalls

- "Moved counting out of components" means out of the main-thread chart encoding (`buildChartPoints` in `dashboard/site/src/components/view-data.js`) into worker queries; the shared function still exists for other views. Do not claim component code was deleted.
- Never present runs as output; failures are not classified per log (#21476 documents TLS failures on the npm feed and Go downloads).
- Label counts are lower bounds; never name accounts. Say 22 workers when the roster is mentioned.
- Keep the repo-wide merged population (177 of 526 self-care) out of this slide's numbers.

## Story

```json story
{
  "id": "reactive-ui-expert",
  "workflows": [
    "self-care-reactive-ui-expert"
  ],
  "status": "measured",
  "band": {
    "id": "dashboard",
    "role": "build"
  },
  "headline": "Five merged PRs moved chart counting out of main-thread JavaScript and into worker queries",
  "intent": {
    "problem": "Dashboard charts counted raw rows in main-thread JavaScript, contrary to the declarative query + worker architecture.",
    "outcome": "Each draft PR migrates one JavaScript-shaped view source into a Dashboard Language query the data worker runs.",
    "source": "inferred",
    "provenance": [
      ".github/workflows/self-care-reactive-ui-expert.md lines 145-169 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "PR #22401 body and merge commit eb6bf75e74c853ac9800288e2c3be9ae140bc8a7"
    ],
    "beneficiaries": "Dashboard contributors and dashboard users",
    "mechanism": "SelfCare dispatches the worker; it selects one view-source migration, edits JSON only, and opens one draft PR; protected skill edits fall back to issues that expire in 7 days.",
    "success": [
      "A reader can say where the chart's counting now runs and why that matters."
    ],
    "questions": [
      "Does it ship accepted changes?",
      "How fast are they accepted?",
      "What happens to skill-sync proposals?"
    ],
    "evolution": [
      {
        "when": "2026-09-12",
        "change": "Created (#10297)"
      },
      {
        "when": "2026-12-03",
        "change": "Run of status-counting migrations begins (#22196)"
      }
    ]
  },
  "evidence": [
    {
      "id": "rui-prs",
      "level": "outcome",
      "claim": "PRs opened / merged / closed unmerged / open.",
      "source": "gh pr list --state all --search 'label:self-care:reactive-ui-expert created:2026-11-11..2026-12-11'",
      "value": "8 / 7 / 0 / 1",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "rui-theme",
      "level": "impact",
      "claim": "Merged PRs that moved status counting into a declarative query.",
      "source": "titles and diffs of the rui-prs set",
      "value": "5 (#22196, #22385, #22401, #22405, #22410); #22465 open",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z",
      "attribution": "PRs carry the self-care:reactive-ui-expert label applied by the worker safe output, and each diff touches only the view and query it names"
    },
    {
      "id": "rui-ttm",
      "level": "outcome",
      "claim": "Median time from open to merge (n=7).",
      "source": "mergedAt - createdAt over rui-prs",
      "value": "4.3 h",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "rui-example",
      "level": "outcome",
      "claim": "Example: JSON-only migration of campaign-report-status.",
      "source": "gh pr view 22401; git show eb6bf75e74c853ac9800288e2c3be9ae140bc8a7",
      "value": "+66/-3, 4 files, merged in 37 min",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "rui-fallback",
      "level": "activity",
      "claim": "Fallback issues expired unreviewed.",
      "source": "gh issue list --label self-care:reactive-ui-expert, stateReason",
      "value": "24 of 25",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "rui-runs",
      "level": "activity",
      "claim": "Runs and failures (not work).",
      "source": "actions runs API, self-care-reactive-ui-expert.lock.yml",
      "value": "1,703 runs, 1,183 failure",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    }
  ],
  "narrative": {
    "patterns": [
      "transformation",
      "discovery"
    ],
    "thesis": "Every PR the reactive-UI worker closed merged, and five moved chart counting from main-thread JavaScript into declarative worker queries.",
    "structure": "recognition",
    "techniques": [
      "juxtaposition",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "Before: the chart encoding counts every row in the main thread.",
        "evidence": [
          "rui-example"
        ],
        "visual": "view diff with aggregate count highlighted; rows flow into the main-thread lane"
      },
      {
        "assertion": "After #22401: a JSON query counts in the data worker; no production JavaScript changed.",
        "evidence": [
          "rui-example"
        ],
        "visual": "count line struck, query pane appears, count box moves to the worker lane"
      },
      {
        "assertion": "Seven of seven closed PRs merged; five made the same move; median 4.3 h.",
        "evidence": [
          "rui-prs",
          "rui-theme",
          "rui-ttm"
        ],
        "visual": "8-row ledger on a log time-to-merge axis"
      },
      {
        "assertion": "Skill proposals expire and most runs fail; runs are not work.",
        "evidence": [
          "rui-fallback",
          "rui-runs"
        ],
        "visual": "footnote with config evidence"
      }
    ],
    "limits": [
      "24 of 25 fallback issues expired unreviewed.",
      "1,183 of 1,703 runs failed; failures not classified per log (#21476 TLS).",
      "Label counts are lower bounds."
    ]
  },
  "layout": "Code ↔ consequence split: the #22401 view diff and added query on the left; main thread vs data worker lanes on the right, then the PR ledger and limits.",
  "interaction": "Evidence buttons open #22401 with its selection rule, the change contract on the count box, and the fallback-to-issue config.",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "The worker stops producing accepted PRs",
    "Policy changes the worker's safe outputs or protected-file handling"
  ],
  "visualization": {
    "takeaway": "Charts no longer count rows in main-thread JavaScript: five merged JSON-only PRs moved the counting into worker queries, and every closed PR merged.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs, not with gh-aw internals",
    "data": "1 real diff (12 + 6 lines), 8 PRs with time to merge 0.05-20.3 h, 2 limit ratios; measured",
    "intent": [
      "comparison",
      "ranking"
    ],
    "patterns": [
      "transformation",
      "reveal"
    ],
    "inventory": "code-diff used once elsewhere (cao-evidence-not-run-success uses strike-out); dashboard band neighbours use unit-chart and diagram"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Code ↔ consequence split",
      "metaphor": "none",
      "mechanics": "Left: the real #22401 view diff and added query; right: main thread vs data worker lanes where the count box moves from one lane to the other; then a log time-to-merge ledger of all 8 PRs and a limits footnote.",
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
          "flow-diagram",
          "bar-chart"
        ],
        "composition": "juxtaposed",
        "animation": "staged-transition",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "The diff is the work itself; the lane switch states the consequence in one move, and the ledger shows it was a pattern, not one PR."
    },
    {
      "stars": 7,
      "name": "Moving house",
      "metaphor": "a removal van carrying the count from the main-thread flat to the worker flat",
      "mechanics": "Each merged PR is a van trip; boxes labelled with view names move across.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 1,
        "surprise": 2,
        "comprehension": 2,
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
      "rationale": "Charming, but hides the real diff and implies a one-way finished move while other views still count in the main thread."
    },
    {
      "stars": 9,
      "name": "Spot the counter",
      "metaphor": "a find-the-bug puzzle: the audience hunts for the line that makes the browser count",
      "mechanics": "Full view JSON shown; audience guesses the line before it highlights and strikes.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 1,
        "originality": 3,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "code-listing",
          "big-number"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 1,
          "originality": 3,
          "performance": 3
        }
      },
      "rationale": "Engaging for engineers, too dense for leaders new to CAO, and loses the PR-level outcome."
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
    "notes": "Plain assertion-evidence slide; mechanism shown by the lane switch. Significance 2: performance gain not measured, only the architectural move. Limits (expired issues, failed runs) stated on stage.",
    "tests": {
      "removal": "No metaphor; the diff, lanes and ledger stand alone. Pass.",
      "substitution": "Not applicable: verbatim diff from #22401 is specific to this worker. Pass.",
      "causality": "Claims only that the PRs moved counting; no speed or user-impact claim. Pass.",
      "diversity": "code-diff plus lanes is unused in the dashboard band. Pass.",
      "encoding": "Hours on a labelled log axis with a median reference line; open PR marked without a bar; window, n and snapshot on the measured strip. Pass."
    }
  }
}
```
