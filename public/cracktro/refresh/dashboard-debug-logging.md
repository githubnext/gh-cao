---
name: cracktro-refresh-dashboard-debug-logging
description: Recompute the measured debug-logging PR cohort on the cracktro "Diffs this small get reviewed fast" slide and update deck/dashboard-debug-logging.js.
---

# Refresh: dashboard debug logging

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-dashboard-debug-logging.md` | `$REPO` | worker; opens one draft PR per run that instruments one dashboard file | PRs by label, outcome, time to merge; runs per lock file (footer only) |

## 1. Slide

- File `public/cracktro/deck/dashboard-debug-logging.js`, CSS prefix `.ddl-`.
- `PRS`: one row per pull request in creation order, `[number, outcome, hoursToMerge?]`; outcome `m` merged, `c` closed unmerged, `r` closed unmerged retry of the most-retried file (`safe-output-lifecycle.js` at the snapshot), `o` open.
- `HERO` (example PR, now #22457) and the `.ddl-card` title, meta line, diff lines and `prEv` evidence.
- `contractEv`: the workflow's logging contract, markdown L146-L147 at a pinned SHA.
- Derived in code: median, cumulative labels, tray counts, heading numbers are literal and must be edited by hand.
- Speaker notes "Measured:" sentence, `STEPS`, reading tables, footer `1,704 runs`.

## 2. Window & snapshot

- Window: PRs **created** 2026-11-11 → 2026-12-11 (creation cohort). Snapshot 2026-12-11 (19:05Z).
- Population: this worker's creation cohort only. Never mix with the repository-wide merged-in-window population (177 of 526 merges, median 3.0 h) or the 223-PR all-worker cohort.
- Roll forward: keep a 31-day creation window ending on the snapshot day; recompute every row, the median and the tray.

## 3. Sources

- PRs: `gh pr list --state all` with label `self-care:dashboard-debug-logging` (title prefix `[self-care:debug-logging]` gives the same set).
- Retry grouping: `gh pr view <n> --json files` for each closed PR; group by the instrumented production file.
- Runs: Actions runs API `total_count` for `self-care-dashboard-debug-logging.lock.yml`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 1000 \
  --search "label:self-care:dashboard-debug-logging created:$W" \
  --json number,state,createdAt,mergedAt,additions,deletions,changedFiles > ddl.json
jq 'length' ddl.json                                            # 64
jq '[.[]|select(.mergedAt)]|length' ddl.json                    # 50
jq '[.[]|select(.state=="CLOSED" and (.mergedAt|not))]|length' ddl.json   # 13
jq -r 'sort_by(.createdAt)[]|[.number,(if .mergedAt then "m" elif .state=="OPEN" then "o" else "c" end),
  (if .mergedAt then (((.mergedAt|fromdate)-(.createdAt|fromdate))/36|round/100) else empty end)]|@json' ddl.json
for n in $(jq -r '.[]|select(.state=="CLOSED" and (.mergedAt|not)).number' ddl.json); do
  gh pr view "$n" -R "$REPO" --json files --jq "\"$n \"+([.files[].path]|map(select(test(\"/src/\")))|join(\",\"))"
done                                                            # 8 of 13 name safe-output-lifecycle.js
gh api "repos/$REPO/actions/workflows/self-care-dashboard-debug-logging.lock.yml/runs?created=$W&per_page=1" --jq .total_count  # 1704
```

Baseline (snapshot 2026-12-11): 64 opened, 50 merged, 13 closed unmerged (8 retries of `safe-output-lifecycle.js`), 1 open (#22461). Merged +3,768/−97, median 2 files. Time to merge: median 2.22 h; 17 within 1 h, 36 within 4 h, 45 within 8 h, 49 within 24 h; max 26.6 h. Runs 1,704 (1,662 success, 2 failure, 37 cancelled). Example #22457: merged 15 min after opening, +4 in `link-content.js`, +28 in its test.

## 5. Update steps

1. Replace `PRS` from the query output; mark closures of the most-retried file `r`. If no file repeats, drop the `.ddl-retry` group, its step text and the Captions line about retries.
2. Update the heading numbers (here and in `slides.md`), Summary, Captions, Steps; headings stay unique deck-wide.
3. Pick `HERO` as a recent merged PR whose diff is two to four lines and fits the card; refresh `prEv` lines, `first`, `outcome` and the card text from `gh pr diff`.
4. If the workflow contract moved, re-pin `contractEv` with `refresh/evidence.mjs`.
5. Speaker notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i`.

## 6. Validation

```sh
node --check public/cracktro/deck/dashboard-debug-logging.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" dashboard-debug-logging
node .agents/skills/cracktro/verify/shoot.mjs "$URL" dashboard-debug-logging --out "$TMPDIR/ddl"
```

## 7. Pitfalls

- Runs are 20-minute dispatches, not output; never present the run count as work or compute cost per PR.
- Merged is not kept: no revert scan was run; do not claim long-term adoption.
- The 35 PR-shaped issues opened 2026-11-28..30 (34 expired) are not PRs; why they became issues is unknown, so they stay out of the chart.
- Time to merge is open-to-merge wall time for drafts, not review effort.
- Say 22 workers; never name accounts.

## Story

```json story
{
  "id": "dashboard-debug-logging",
  "workflows": [
    "self-care-dashboard-debug-logging"
  ],
  "status": "measured",
  "band": {
    "id": "dashboard",
    "role": "Build"
  },
  "headline": "Diffs this small get reviewed fast: 50 of 64 logging PRs merged, half within 2.2 hours",
  "intent": {
    "problem": "Dashboard JS subsystems fail silently (swallowed catches, missing diagnostics), slowing debugging.",
    "outcome": "One file per draft PR instrumented with category-filtered, privacy-preserving debug logging (at most one logger and three calls).",
    "source": "inferred",
    "provenance": [
      ".github/workflows/self-care-dashboard-debug-logging.md L129-L159 (one file, rotation, logging contract L146-L147, validation)",
      ".cracktro-work/context.md (Measured activity)"
    ],
    "beneficiaries": "Dashboard maintainers diagnosing issues through the ?debug= query argument",
    "mechanism": "About every 20 minutes the worker picks the next dashboard file in a cached rotation, adds at most one logger and three calls, and opens one draft PR through create-pull-request.",
    "success": [
      "A reader can say why these PRs merge quickly: each is capped to one file and a few scalar log calls.",
      "A reader sees the limits: repeated retries of one file and no revert scan."
    ],
    "questions": [
      "How much ships and how fast?",
      "What does a typical change look like?",
      "What gets rejected?"
    ],
    "evolution": [
      {
        "when": "2026-09-13",
        "change": "Worker created (#10843)"
      }
    ]
  },
  "evidence": [
    {
      "id": "ddl-prs",
      "level": "outcome",
      "claim": "Outcomes of the debug-logging creation cohort.",
      "source": "gh pr list --state all --search 'label:self-care:dashboard-debug-logging created:2026-11-11..2026-12-11'",
      "value": "64 opened, 50 merged, 13 closed unmerged, 1 open; merged +3,768/-97, median 2 files",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ddl-ttm",
      "level": "outcome",
      "claim": "Time from open to merge for the 50 merged PRs.",
      "source": "same query, mergedAt - createdAt",
      "value": "median 2.22 h; 17 within 1 h, 36 within 4 h, 45 within 8 h, 49 within 1 day; max 26.6 h",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ddl-retries",
      "level": "outcome",
      "claim": "Closed unmerged PRs that retried the same production file.",
      "source": "gh pr view <n> --json files for the 13 closed PRs",
      "value": "8 of 13 instrument dashboard/site/src/data/model/safe-output-lifecycle.js",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ddl-example",
      "level": "outcome",
      "claim": "#22457 merged 15 minutes after opening with two added log lines and a privacy test.",
      "source": "https://github.com/githubnext/gh-cao/pull/22457",
      "value": "2 files, +32/-0; logs only valueLength; test asserts 'secret-token' never logged",
      "window": "2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "ddl-runs",
      "level": "activity",
      "claim": "Worker runs in the window.",
      "source": "actions runs API for self-care-dashboard-debug-logging.lock.yml",
      "value": "1,704 runs: 1,662 success, 2 failure, 37 cancelled",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    }
  ],
  "narrative": {
    "patterns": [
      "accumulation",
      "discovery"
    ],
    "thesis": "Capping each change to one file and a few scalar log calls turned the debug-logging worker's PRs into minutes-long reviews: 50 of 64 merged, half within 2.2 hours.",
    "structure": "recognition",
    "techniques": [
      "specificity",
      "juxtaposition"
    ],
    "beats": [
      {
        "assertion": "64 PRs opened in 30 days.",
        "evidence": [
          "ddl-prs"
        ],
        "visual": "row of unit dots"
      },
      {
        "assertion": "50 merged, 13 closed, 1 open.",
        "evidence": [
          "ddl-prs"
        ],
        "visual": "dots morph into swarm and tray"
      },
      {
        "assertion": "Half merged within 2.2 hours; 49 within a day.",
        "evidence": [
          "ddl-ttm"
        ],
        "visual": "median line and cumulative labels"
      },
      {
        "assertion": "A typical PR is two lines that log only a length, with a test.",
        "evidence": [
          "ddl-example"
        ],
        "visual": "ringed dot opens into diff card"
      },
      {
        "assertion": "Limits: 8 closures retried one file; merged is not kept; runs are not PRs.",
        "evidence": [
          "ddl-retries",
          "ddl-runs"
        ],
        "visual": "outlined tray row and footer"
      }
    ],
    "limits": [
      "Merged is not kept: no revert scan was run.",
      "Creation cohort for one worker only; never mixed with repository-wide merged-in-window counts.",
      "Runs are dispatches, not output; 35 PR-shaped issues are excluded."
    ]
  },
  "layout": "Measured chart that animates into evidence: unit row morphs into a log time-to-merge beeswarm and a closure tray, then one dot opens into its diff",
  "interaction": "Show evidence opens the PR diff and the worker's logging contract",
  "reconsider": [
    "worker prompt limits change",
    "measured window refresh changes the median or merge share by more than 10%"
  ],
  "concepts": [
    {
      "stars": 5,
      "name": "Swarm to diff",
      "metaphor": "none",
      "mechanics": "64 dots in an opened row morph into a log time-to-merge beeswarm (50) and a tray (13 closed, 1 open); median line and cumulative labels; one 15-minute dot opens into its two-line diff; tray row outlines the 8 retries.",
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
          "strip-plot",
          "code-listing"
        ],
        "composition": "sequential",
        "animation": "morph",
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
      "rationale": "Shows the distribution and the cause in one motion: the fast merges and the tiny diff that explains them."
    },
    {
      "stars": 7,
      "name": "Merge cadence calendar",
      "metaphor": "none",
      "mechanics": "One square per UTC day with merges stacked; bursts on Nov 13 and Dec 9-10.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 2,
        "originality": 1,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "bar-chart"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 2,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Repeats the selfcare band's daily unit chart and says nothing about why changes merge."
    },
    {
      "stars": 9,
      "name": "Diff ruler",
      "metaphor": "a ruler measuring each PR's size against its wait",
      "mechanics": "Scatter of lines added against time to merge for 50 PRs, with the example highlighted.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 2,
        "comprehension": 2,
        "originality": 2,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "scatter-plot"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Sizes are almost uniform (median 2 files), so the scatter collapses to a column and invites a size-causes-speed reading the data cannot support."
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
    "notes": "Dossier median 2.25 h corrected to 2.2 h (2.22); example merge time corrected from 16 to 15 minutes. Creation cohort only; repository-wide numbers not used.",
    "tests": {
      "removal": "No metaphor world; the swarm reads on positions and labels alone. Pass.",
      "substitution": "Not applicable: no metaphor; every dot is a real PR number in the tooltip. Pass.",
      "causality": "The cap is presented as the worker's design and the diff as an example; no claim that size alone caused fast merges. Pass.",
      "diversity": "Band neighbours use code-to-consequence, trace across panels, side-by-side race and scenario console; this is the band's only distribution chart. Pass.",
      "encoding": "Time by position on a labelled log axis, outcome by position (swarm vs tray), counts by direct labels; colour only greys closures and highlights. Pass."
    }
  },
  "visualization": {
    "takeaway": "Small, capped diffs get merged quickly: half of the worker's merged PRs landed within 2.2 hours.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs and Actions, not gh-aw internals",
    "data": "64 PRs × (outcome, hours to merge 0.02-26.6); creation cohort 2026-11-11..2026-12-11, snapshot 2026-12-11",
    "intent": [
      "distribution",
      "part-to-whole"
    ],
    "patterns": [
      "accumulation",
      "overview-to-detail"
    ],
    "inventory": "dashboard band: other slides use code-to-consequence, trace across panels, side-by-side race and scenario console; no other distribution chart"
  }
}
```
