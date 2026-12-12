---
name: cracktro-refresh-docs-maintainer
description: Recompute the measured data on the cracktro "Every docs-maintainer PR merged this month" slide and update deck/docs-maintainer.js.
---

# Refresh: docs maintainer

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-docs-maintainer.md` | `$REPO` | worker; reads recently merged PRs and ADRs, then one draft PR touching at most three Markdown files under `docs/`, or a noop | run creation times and per-run agent-job outcome; PRs labelled `self-care:docs-maintainer`; the run id in each PR footer |

## 1. Slide

- File `public/cracktro/deck/docs-maintainer.js`, CSS prefix `.dmx-`.
- `RUNS`: `[iso, outcome, pr]` per run; outcome `m` opened a PR, `n` agent ran with no PR, `s` skipped at the agent job (skip-if-match), `f` agent job failed. `pr` is the PR number from that PR's footer (`run: …/runs/<id>`), never a timing guess.
- `PRS`: `[number, openedIso, mergedIso, additions, deletions, files]`. Medians, `IN24`, `ADD`, `DEL`, `MAXF` and every count in heading, tally, `measured`, notes, steps and reading derive from `RUNS` and `PRS`.
- Typed-in constants (re-measure each refresh): the #21158 example (5.2 days after #20651 merged 2026-11-12T02:27Z, merged 14 h after opening), the drift bracket endpoints, the Dec 4–8 gap box, the strip-plot axis ticks.
- Evidence objects are inline literals (the checker reads each standalone): `EV_GATE` (lines 28-31), `EV_WINDOW` (138-149), `EV_SELECT` (151-157), `EV_VALIDATE` (159-170), `EV_OUT` (106-119) at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`; `EV_PR` (#21158 body lines). Their `note` strings carry typed-in counts: update them with the data.
- slides.md `#docs-maintainer` Summary, Captions and Steps repeat the counts.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run and PR creation). Snapshot 2026-12-11T19:07Z.
- Roll forward: keep a 31-day timeline ending on the snapshot day; move or drop the Dec 4–8 gap box once it leaves the window. PRs still open at snapshot are drawn open-ended and are not counted as merged.

## 3. Sources

- Runs: Actions runs API for `self-care-docs-maintainer.lock.yml`.
- Outcome per run: the jobs API. `agent` job `skipped` → `s`; `agent` `failure` → `f`; `agent` success with no PR footer naming the run → `n`.
- PRs: label `self-care:docs-maintainer`, created in the window; additions, deletions, changedFiles, createdAt, mergedAt; body footer for the run id.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh api --paginate "repos/$REPO/actions/workflows/self-care-docs-maintainer.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100" \
  --jq '.workflow_runs[]|[.id,.created_at,.conclusion]|@tsv' > dm-runs.tsv
wc -l dm-runs.tsv                                              # 28
while read -r id _; do
  printf '%s\t' "$id"; gh api "repos/$REPO/actions/runs/$id/jobs" --jq '[.jobs[]|select(.name=="agent")|.conclusion][0]'
done < dm-runs.tsv > dm-jobs.tsv
cut -f2 dm-jobs.tsv | sort | uniq -c                           # 20 success, 6 skipped, 2 failure
gh pr list -R "$REPO" --state all --limit 100 --search 'label:self-care:docs-maintainer created:2026-11-11..2026-12-11' \
  --json number,createdAt,mergedAt,state,additions,deletions,changedFiles,body > dm-prs.json
jq -r '.[]|[.number,.state,(.body|capture("runs/(?<r>[0-9]+)").r)]|@tsv' dm-prs.json   # 14 MERGED, each with a run id
```

Baseline: 28 runs (2026-11-11 → 2026-12-11; none 2026-12-04..08, orchestrator credential outage): 14 opened a PR, 6 ran the agent with no PR (Nov 12, Nov 28, 29, 30, Dec 1, Dec 9), 6 skipped (Nov 19, 20, 22, 23 ×2, 24; all inside the open spans of #21228 or #21353), 2 agent-job failures (Nov 14 20:30Z, Nov 15 12:32Z). 14 PRs, all merged: +97 −56 lines, median +6 −2, max 3 files, median 7.2 h to merge, 12 of 14 within 24 h. #21158 from run 44126998927.

## 5. Update steps

1. Rebuild `RUNS` and `PRS`; derived counts follow.
2. Update the typed-in example, notes in `EV_*`, and the heading word for the median (`six`).
3. Update slides.md heading, Summary, Captions and Steps.
4. Speaker notes keep the "Measured:" sentence and must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin workflow lines with `refresh/evidence.md` if the file moved.

## 6. Validation

```sh
node --check public/cracktro/deck/docs-maintainer.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" docs-maintainer
node .agents/skills/cracktro/verify/shoot.mjs "$URL" docs-maintainer --out "$TMPDIR/dm"
```

## 7. Pitfalls

- Use the true median for even counts; the dossier's +7 and 8.5 h were upper-median and wrong (+6, 7.2 h).
- Runs are dispatches, not work. A merge is a human decision, not proof of value; there is no reader or coverage metric.
- Link runs to PRs by the footer run id, never by nearest timestamp.
- The noop reason for each no-PR run is not published; say "consistent with" the noop conditions.
- Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "docs-maintainer",
  "workflows": [
    "self-care-docs-maintainer"
  ],
  "status": "measured",
  "band": {
    "id": "docs",
    "role": "establisher"
  },
  "headline": "Every docs-maintainer PR merged this month: 14 of 14, median six lines added",
  "intent": {
    "problem": "User-facing docs under docs/ drift behind merged implementation changes and ADRs; nobody re-reads every merged diff against the docs.",
    "outcome": "Keep user-facing CAO documentation accurate by applying small, evidence-backed updates from recent merged implementation changes and ADRs.",
    "source": "frontmatter",
    "provenance": [
      ".github/workflows/self-care-docs-maintainer.md line 4 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "lines 28-31 (skip-if-match), 106-119 (safe outputs), 138-170 (prompt)"
    ],
    "beneficiaries": "CAO users and maintainers who read docs/",
    "mechanism": "SelfCare dispatches the worker; it reads merged PRs and ADRs since its cursor, verifies drift against current files, edits at most three docs files, runs docs:build and opens one draft PR, or noops. skip-if-match stops it while its own PR is open.",
    "success": [
      "A reader sees that small, sourced docs fixes merge reliably and that the worker waits rather than stacking PRs."
    ],
    "questions": [
      "Does anyone merge what it writes?",
      "How does it avoid flooding reviewers?",
      "What does one fix look like?",
      "Why do they merge quickly?"
    ],
    "evolution": [
      {
        "when": "2026-11-12",
        "change": "#20651 retires the Activity workflow"
      },
      {
        "when": "2026-11-17",
        "change": "#21158 corrects three pages describing it"
      },
      {
        "when": "2026-12-04",
        "change": "No dispatches until 2026-12-09 (orchestrator credential outage)"
      }
    ]
  },
  "evidence": [
    {
      "id": "dm-runs",
      "level": "activity",
      "claim": "Runs and agent-job outcomes (not work).",
      "source": "actions runs and jobs API, self-care-docs-maintainer.lock.yml",
      "value": "28 runs: 14 PR, 6 no PR, 6 skipped, 2 failed",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "dm-skip",
      "level": "activity",
      "claim": "Every skipped run falls inside an open docs-maintainer PR span.",
      "source": "run times vs PR createdAt/mergedAt; workflow line 30",
      "value": "6 of 6 under #21228 or #21353",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z",
      "attribution": "Consistent with skip-if-match; the skip reason is not logged per run"
    },
    {
      "id": "dm-prs",
      "level": "outcome",
      "claim": "PRs opened and merged.",
      "source": "gh pr list, label self-care:docs-maintainer",
      "value": "14 opened, 14 merged; median 7.2 h; 12 within 24 h; median +6 -2; max 3 files",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "dm-example",
      "level": "outcome",
      "claim": "One drift fix start to finish.",
      "source": "gh pr view 21158; #20651 mergedAt",
      "value": "5.2 days after #20651; 3 files; merged 14 h after opening",
      "window": "2026-11-12..2026-11-18",
      "snapshot": "2026-12-11T19:07Z"
    }
  ],
  "narrative": {
    "patterns": [
      "prevention"
    ],
    "thesis": "A docs worker that writes small, sourced fixes and waits for review gets every PR merged.",
    "structure": "tension",
    "techniques": [
      "specificity",
      "juxtaposition"
    ],
    "beats": [
      {
        "assertion": "28 runs, 14 PRs, 14 merged.",
        "evidence": [
          "dm-runs",
          "dm-prs"
        ],
        "visual": "pipeline over a timeline of run dots and PR bars"
      },
      {
        "assertion": "Skipped runs sit under its own open PRs.",
        "evidence": [
          "dm-skip"
        ],
        "visual": "dots drop into outcome rows; dashed PR spans cover every skip"
      },
      {
        "assertion": "One drift fix, 5.2 days after the change it follows.",
        "evidence": [
          "dm-example"
        ],
        "visual": "drift bracket and before/after card"
      },
      {
        "assertion": "Small diffs merge fast.",
        "evidence": [
          "dm-prs"
        ],
        "visual": "log strip plot of hours to merge"
      }
    ],
    "limits": [
      "Runs are dispatches, not work.",
      "No reader or coverage metric; reverts not checked.",
      "Noop reasons not published.",
      "No runs 2026-12-04..08 (orchestrator credential outage)."
    ]
  },
  "layout": "Transform pipeline: Transform pipeline across the top of the canvas, a 31-day timeline of runs and PR spans beneath it, outcome rows below; a tally and one step card at a time on the right.",
  "interaction": "Evidence buttons open workflow lines 28-31, 106-119, 138-149, 151-157, 159-170 and PR #21158.",
  "reconsider": [
    "A docs-maintainer PR is closed unmerged in the window",
    "skip-if-match or the three-file cap changes",
    "A window refresh moves PR counts by more than 20%"
  ],
  "visualization": {
    "takeaway": "All 14 docs-maintainer PRs merged; the worker waits on its own open PR instead of stacking fixes.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "28 run timestamps with agent-job outcomes, 14 PRs with open/merge times and diff sizes; measured",
    "intent": [
      "temporal",
      "part-to-whole",
      "distribution"
    ],
    "patterns": [
      "overview-to-detail",
      "contrast"
    ],
    "inventory": "first slide in the docs band; the experience band ends on a contact sheet, so this uses a pipeline over a timeline"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Proofreader's desk",
      "metaphor": "proofreader",
      "mechanics": "Pipeline of merged PR → agent → drift → check → draft PR over a timeline; run dots fall into outcome rows; one PR bracketed back to the change it follows.",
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
          "flow-diagram",
          "timeline",
          "strip-plot",
          "code-listing"
        ],
        "composition": "dashboard",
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
      "rationale": "Every dot is a real run and every bar a real PR; the skip proof is visible as geometry, not asserted."
    },
    {
      "stars": 7,
      "name": "Errata slip",
      "metaphor": "a printed errata sheet tucked into a manual",
      "mechanics": "Each merged PR becomes one errata line with page, old wording and correction.",
      "scores": {
        "intent": 3,
        "mapping": 2,
        "evidence": 2,
        "surprise": 1,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "table",
          "code-listing"
        ],
        "composition": "single",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Reads well but hides run behaviour and the skip mechanism."
    },
    {
      "stars": 9,
      "name": "Merge-time histogram",
      "metaphor": "none",
      "mechanics": "Histogram of hours to merge for 14 PRs beside a big-number 14/14.",
      "scores": {
        "intent": 2,
        "mapping": 1,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 3,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "histogram",
          "big-number"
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
      "rationale": "True but flat; kept as the strip-plot card instead."
    }
  ],
  "metaphor": {
    "world": "proofreader",
    "mapping": [
      {
        "source": "new edition",
        "target": "a merged code PR"
      },
      {
        "source": "margin correction",
        "target": "a draft docs PR"
      },
      {
        "source": "waiting for the editor",
        "target": "skip-if-match while its own PR is open"
      }
    ],
    "mechanics": [
      "visualization: one dot per run, one bar per PR",
      "revelation: dots fall into outcome rows; skipped dots land under open PR spans",
      "evidence: workflow lines on each pipeline node and the #21158 body"
    ]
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
    "notes": "Opens the docs band with a clean, fully measured success; limits (no reader metric, noop reasons unpublished, outage gap) stated.",
    "tests": {
      "removal": "Without the proofreader framing the pipeline and timeline still read. Pass.",
      "substitution": "Specific to this worker's skip rule and three-file cap. Pass.",
      "causality": "Skip cause stated as consistent with skip-if-match. Pass.",
      "diversity": "Only pipeline-over-timeline in the band. Pass.",
      "encoding": "Dots on a labelled date axis, outcome rows direct-labelled with counts, PR spans as bars. Pass."
    }
  }
}
```
