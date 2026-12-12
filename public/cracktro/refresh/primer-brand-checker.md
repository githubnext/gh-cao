---
name: cracktro-refresh-primer-brand-checker
description: Recompute the measured data on the cracktro "1,705 brand-check runs, one merged PR: most give-ups blame the test gate, not the brand" slide and update deck/primer-brand-checker.js.
---

# Refresh: primer brand checker

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-primer-brand-checker.md` | `$REPO` | worker; audits the dashboard against Primer brand guidance, then one draft PR (title prefix `Primer branding: `) or a noop | run creation times and conclusions; failure issues carrying `gh-aw-workflow-id: self-care-primer-brand-checker`; prefixed PRs |

## 1. Slide

- File `public/cracktro/deck/primer-brand-checker.js`, CSS prefix `.pb-`.
- `ROWS`: 31 strings (UTC days 2026-11-11 → 2026-12-11), 72 characters each (20-minute slots of `created_at`): `s` success, `f` failure, `c` cancelled, `.` none. A run whose slot is taken moves to the next free slot that day (previous free slot at day end). Every run count in the heading, tally, `measured`, notes, steps and reading derives from it.
- `REPORTS`: `[issue, row, slot, reason]` per failure issue; row/slot are the cell of the run that ended closest before the issue was created. Reason `v` validation gate, `g` Primer guidance unavailable, `o` run-level (timeout, no terminal output, startup, model unavailable).
- `KEEP`: the cell of run 45744950711 (opened #21552). `HIST`: prefixed PRs by month opened `[month, merged, closed]`.
- Constants typed in (re-measure each refresh): median durations 7.7 / 17.2 / 19.2 min (cards, reading, notes); "about 70 a day"; #21552 merge time 2 h 20 min.
- Evidence: `cancelEv` (workflow lines 105-111), `gateEv` (lines 169-177; note quotes line 204), `issueEv` (#22339), `prEv` (#21552 body) at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`.
- Speaker notes "Measured:" sentence, `STEPS`, reading tables; slides.md Summary/Captions/Steps.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run creation). Snapshot 2026-12-11 (19:10Z).
- Roll forward: keep 31 rows ending on the snapshot day; relabel rows and move the outage band (rows 23-27) or drop it once it leaves the window. If brand PRs start merging again, the thesis ends: remake (see `reconsider`).

## 3. Sources

- Runs: Actions runs API for `self-care-primer-brand-checker.lock.yml` (about 1,700 runs: paginate).
- Failure reports: issues with `gh-aw-workflow-id: self-care-primer-brand-checker` created in the window; the "Reported reason (agent-declared, unverified)" line classifies `v`/`g`; titles "timed out", "failed", "did not finish", "has an …" are `o`.
- PRs: title prefix `Primer branding: ` (all time). #482 "Add dashboard Primer branding audit workflow" is not prefixed and is excluded.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh api --paginate "repos/$REPO/actions/workflows/self-care-primer-brand-checker.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100" \
  --jq '.workflow_runs[]|select(.created_at <= "2026-12-11T19:10:00Z")|{id,created_at,run_started_at,updated_at,conclusion}' -c > pb-runs.jsonl
jq -r .conclusion pb-runs.jsonl | sort | uniq -c            # 1705: 524 success, 458 failure, 723 cancelled
gh issue list -R "$REPO" --state all --limit 100 \
  --search '"gh-aw-workflow-id: self-care-primer-brand-checker" created:2026-11-11..2026-12-11' --json number,createdAt,state,stateReason,title > pb-issues.json
jq length pb-issues.json                                    # 32 (30 closed not planned, 2 open)
for n in $(jq -r '.[]|select(.title|test("incomplete"))|.number' pb-issues.json); do
  printf '%s\t' "$n"; gh issue view "$n" -R "$REPO" --json body --jq .body | grep -o 'Reported reason[^`]*`[^`]*`' | head -1; echo
done                                                        # 21: 16 validation (incl. #21400 both), 5 guidance
gh pr list -R "$REPO" --state all --limit 200 --search 'in:title "Primer branding:"' --json number,title,state,createdAt,mergedAt \
  --jq '[.[]|select(.title|startswith("Primer branding:"))]' > pb-prs.json
jq 'group_by(.createdAt[0:7])|map({m:.[0].createdAt[0:7],merged:map(select(.state=="MERGED"))|length,closed:map(select(.state=="CLOSED"))|length})' pb-prs.json
gh pr view 21552 -R "$REPO" --json createdAt,mergedAt,additions,deletions,files
```

Then regenerate `ROWS` with the slot rule in §1 (a short script over `pb-runs.jsonl`) and recompute `REPORTS` cells.

Baseline: 1,705 runs (524 success, 458 failure, 723 cancelled), all `workflow_dispatch`, 2026-11-11T19:29Z → 2026-12-11T18:50Z; none 2026-12-04..08 (orchestrator credential outage). Median duration success 7.7, failure 17.2, cancelled 19.2 min. 32 failure issues: 21 report-incomplete (16 validation gate, 5 guidance), 4 no terminal output, 3 failed at startup, 3 timed out, 1 model unavailable; 30 closed not planned, #22339 and #22430 open. One merged PR: #21552 from run 45744950711 (+8 −8, 5 files, opened 2026-11-26T03:13Z, merged 05:33Z). All time: 36 prefixed PRs, 34 merged (Sep 25, Oct 8, Nov 1), 2 closed.

## 5. Update steps

1. Rebuild `ROWS`, `REPORTS`, `KEEP` and `HIST`; the heading number, tally and `measured` values follow.
2. Re-measure the typed-in medians and the #21552 merge time if the window moves.
3. Update `issueEv`/the card quote if a newer report states the reason better (verbatim, agent-declared).
4. Update slides.md heading, Summary, Captions and Steps.
5. Speaker notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i`.
6. Re-pin workflow lines with `refresh/evidence.md` if the file moved; recheck lines 108-111 (concurrency), 169-177 (gate) and 204 (no PR on failure).

## 6. Validation

```sh
node --check public/cracktro/deck/primer-brand-checker.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" primer-brand-checker
node .agents/skills/cracktro/verify/shoot.mjs "$URL" primer-brand-checker --out "$TMPDIR/pb"
```

## 7. Pitfalls

- Runs are dispatches, not work; 524 successes are not 524 audits with output.
- The cause of each cancellation is not recorded; say "consistent with" the concurrency config, never "caused by".
- Failure reasons are agent-declared and unverified; label them so.
- The dossier's "37 all-time PRs" included #482, which is not prefixed: use 36 / 34.
- Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "primer-brand-checker",
  "workflows": [
    "self-care-primer-brand-checker"
  ],
  "status": "measured",
  "band": {
    "id": "experience",
    "role": "release"
  },
  "headline": "1,705 brand-check runs, one merged PR: most give-ups blame the test gate, not the brand",
  "intent": {
    "problem": "Dashboard visuals drift away from current Primer brand guidance.",
    "outcome": "Keep the CAO dashboard aligned with Primer through small, evidenced presentational fixes.",
    "source": "frontmatter",
    "provenance": [
      ".github/workflows/self-care-primer-brand-checker.md line 5 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "lines 105-111 (concurrency), 169-177 (validation gate), 204 (no PR on failure)"
    ],
    "beneficiaries": "Dashboard users and dashboard maintainers",
    "mechanism": "SelfCare dispatches the worker about every 20 minutes; it reads Primer brand guidance from the @primer/brand-mcp server, fixes presentational drift in the dashboard, runs five validation commands and opens one draft PR only when all pass.",
    "success": [
      "A reader sees that brand output stalled and that the worker's own reports point at the runner's validation gate, not at a lack of brand issues."
    ],
    "questions": [
      "Is the brand worker still producing?",
      "Where do 1,705 runs go?",
      "Why do finished runs give up?",
      "What did the one that got through change?"
    ],
    "evolution": [
      {
        "when": "2026-09",
        "change": "25 merged Primer branding PRs"
      },
      {
        "when": "2026-10",
        "change": "8 merged"
      },
      {
        "when": "2026-11-13",
        "change": "Cancellations begin and dominate every day after"
      },
      {
        "when": "2026-11-26",
        "change": "#21552 merged, the only one in the window"
      },
      {
        "when": "2026-12-04",
        "change": "No dispatches until 2026-12-09 (orchestrator credential outage)"
      }
    ]
  },
  "evidence": [
    {
      "id": "pb-runs",
      "level": "activity",
      "claim": "Runs and conclusions (not work).",
      "source": "actions runs API, self-care-primer-brand-checker.lock.yml",
      "value": "1,705 runs: 524 success, 458 failure, 723 cancelled",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z"
    },
    {
      "id": "pb-cancel",
      "level": "activity",
      "claim": "Cancelled runs last about one dispatch interval under a cancel-in-progress group per target.",
      "source": "run durations; workflow lines 105-111",
      "value": "median 19.2 min; dispatch about every 20 min",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "attribution": "Inferred from config; per-run cancellation cause not recorded"
    },
    {
      "id": "pb-reports",
      "level": "outcome",
      "claim": "Failure reports and their stated reasons.",
      "source": "worker failure issues; report_incomplete reasons",
      "value": "32 reports: 16 validation gate, 5 guidance unavailable, 11 run-level; 30 closed not planned",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "attribution": "Reasons are agent-declared and unverified"
    },
    {
      "id": "pb-keeper",
      "level": "outcome",
      "claim": "The one merged PR in the window.",
      "source": "gh pr view 21552",
      "value": "+8 -8 in 5 files; .625rem to .75rem; merged in 2 h 20 min; body says test:e2e not fully green",
      "window": "2026-11-26",
      "snapshot": "2026-12-11T19:10Z"
    },
    {
      "id": "pb-history",
      "level": "outcome",
      "claim": "Merged prefixed PRs by month opened.",
      "source": "gh pr list, title prefix 'Primer branding: '",
      "value": "36 all time, 34 merged: Sep 25, Oct 8, Nov 1, Dec 0",
      "window": "all time",
      "snapshot": "2026-12-11T19:10Z"
    }
  ],
  "narrative": {
    "patterns": [
      "irony",
      "discovery"
    ],
    "thesis": "The brand worker is busy but nearly silent: most runs are superseded, and when it gives up it blames a validation gate the runner cannot pass; the one PR that merged said the same and shipped anyway.",
    "structure": "recognition",
    "techniques": [
      "juxtaposition",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "1,705 runs, one merged PR.",
        "evidence": [
          "pb-runs"
        ],
        "visual": "contact sheet fills cell by cell; tally counts up"
      },
      {
        "assertion": "Most cancelled runs are likely superseded by the next dispatch.",
        "evidence": [
          "pb-cancel"
        ],
        "visual": "cancelled cells light up; config lines 108-111"
      },
      {
        "assertion": "Half the failure reports blame the validation gate.",
        "evidence": [
          "pb-reports"
        ],
        "visual": "grease-pencil circles on the reporting runs; reason split bar; quote"
      },
      {
        "assertion": "The keeper was a tiny type fix that admitted the same gap.",
        "evidence": [
          "pb-keeper"
        ],
        "visual": "loupe on one cell; diff card"
      },
      {
        "assertion": "Output fell from 25 to 1 per month.",
        "evidence": [
          "pb-history"
        ],
        "visual": "month bars"
      }
    ],
    "limits": [
      "Runs are dispatches, not work.",
      "Failure reasons are agent-declared and unverified.",
      "Cancellation cause is inferred from config, not recorded per run.",
      "No runs 2026-12-04..08 (orchestrator credential outage)."
    ]
  },
  "layout": "Dense canvas grid: a contact sheet of 1,705 cells (day rows × 20-minute columns) on the left; a tally and one step card at a time on the right.",
  "interaction": "Evidence buttons open workflow lines 105-111 and 169-177, issue #22339 and PR #21552.",
  "reconsider": [
    "A Primer branding PR merges again in the window",
    "The validation gate or concurrency config changes",
    "A window refresh moves the run counts by more than 10%"
  ],
  "visualization": {
    "takeaway": "Of 1,705 brand-check runs one PR merged, and the worker's own reports point at the runner's test gate.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "1,705 run timestamps with conclusions, 32 classified failure issues, 1 merged PR, 36 historical PRs; measured",
    "intent": [
      "part-to-whole",
      "temporal"
    ],
    "patterns": [
      "overview-to-detail",
      "contrast",
      "anomaly"
    ],
    "inventory": "experience band neighbours use a playhead monitor (pages-health) and a dot plot (accessibility-checker); no other slide shows every run as a cell"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Proof sheet",
      "metaphor": "photographer's contact sheet",
      "mechanics": "Cells expose in time order; each step dims all but one outcome; failure reports are circled on the run that filed them; a loupe picks the single merged PR.",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "unit-chart",
          "calendar-heatmap",
          "stacked-bar",
          "bar-chart",
          "code-listing"
        ],
        "composition": "dashboard",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 2,
          "originality": 3,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Every cell is a real run, so one gold cell among 1,705 makes the ratio felt; the contact-sheet marks map exactly to reports and the keeper."
    },
    {
      "stars": 7,
      "name": "Toll gate queue",
      "metaphor": "cars queuing at a closed gate that only one ever passes",
      "mechanics": "Runs drive up to a five-light gate (typecheck, lint, test, e2e, build); the e2e light stays red.",
      "scores": {
        "intent": 3,
        "mapping": 2,
        "evidence": 1,
        "surprise": 2,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "illustration",
          "flow-diagram"
        ],
        "composition": "single",
        "animation": "outcome-loop",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 3,
          "accessibility": 2,
          "originality": 2,
          "performance": 2
        }
      },
      "rationale": "Per-run gate outcomes are not recorded; only 16 reports state them, so the gate lights would overstate evidence."
    },
    {
      "stars": 9,
      "name": "Monthly output slope",
      "metaphor": "none",
      "mechanics": "Slope of merged branding PRs Sep → Dec beside run volume.",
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
          "slope-chart"
        ],
        "composition": "single",
        "animation": "staged-transition",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "True but flat; kept as the closing history card instead."
    }
  ],
  "metaphor": {
    "world": "photographer's contact sheet",
    "mapping": [
      {
        "source": "frame on the sheet",
        "target": "one dispatched run"
      },
      {
        "source": "grease-pencil circle",
        "target": "a failure report filed by that run"
      },
      {
        "source": "loupe on the keeper",
        "target": "the run whose PR merged"
      }
    ],
    "mechanics": [
      "visualization: one frame per run, exposed in time order",
      "revelation: each step dims every frame but one outcome",
      "evidence: grease-pencil circles only on frames that filed a report, a loupe on the one keeper"
    ]
  },
  "review": {
    "stage": "slide",
    "reviewer": "self",
    "scores": {
      "intent": 3,
      "mechanism": 3,
      "grounding": 3,
      "significance": 3,
      "metaphor": 3,
      "delight": 2,
      "visual": 3,
      "originality": 3,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Release for the experience band: after accessibility fixes land often, the brand worker shows the opposite, with the cause named by its own reports. Limits (agent-declared reasons, inferred cancellations, outage gap) stated.",
    "tests": {
      "removal": "Without the contact-sheet framing the grid still reads as a run calendar. Pass.",
      "substitution": "Specific to this worker's concurrency group and validation rule. Pass.",
      "causality": "Cancellation cause stated as consistent with config; gate cause attributed to agent reports. Pass.",
      "diversity": "Only per-run unit grid in the deck. Pass.",
      "encoding": "One cell per run on labelled day and time axes with the outage shaded; colours direct-labelled with counts; reports circled on their runs. Pass."
    }
  }
}
```
