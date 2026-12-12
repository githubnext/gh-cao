---
name: cracktro-refresh-dashboard-performance
description: Recompute the measured data on the cracktro "The performance worker reports "incomplete" rather than inventing a Lighthouse score" slide and update deck/dashboard-performance.js.
---

# Refresh: dashboard performance

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-dashboard-performance.md` | `$REPO` | worker; Lighthouse baseline, one fix, after-change proof, at most one draft PR | PRs labelled `self-care:dashboard-performance`; run conclusions and durations; failure-report issues and their agent-declared reasons |
| `.github/workflows/cao-evolution-failures-investigator.md` | `$REPO` | investigator; files fix requests for failing workflows | issue #21657 and its state |

## 1. Slide

- File `public/cracktro/deck/dashboard-performance.js`, CSS prefix `.dp-`.
- `RUNS` (window run conclusions at the snapshot) feeds the measured strip, footer, notes and reading.
- `SCEN`: three real dispatches (Dec 1 run 46579115396 / #22033, Dec 11 run 48675801433 / #22442, Nov 27 driver crash / #21657). Terminal lines paraphrase each issue's agent-declared reason; quoted lines must stay verbatim substrings.
- `GATES`: workflow lines 172, 180, 200, 206; scenario A `source` lines 149-158; `conc` lines 80-82; all pinned at `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`.
- Tally `WHY` (13/2/4/2) and `SILENT` (5/5/1) plus the investigator square (#21657); `pr` (#14464).
- `STEPS`, speaker notes "Measured:" sentence, reading tables, slides.md Summary/Captions/Steps.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run/issue creation). Snapshot 2026-12-11T19:05Z.
- Roll forward: keep a 31-day window ending on the snapshot day. Pick scenario dispatches still inside the window; keep one "stops at baseline", one "passes baseline, stops later" and one "reports nothing" case.

## 3. Sources

- PRs: `gh pr list --label self-care:dashboard-performance --state all` (all time).
- Runs: Actions runs API for `self-care-dashboard-performance.lock.yml`, fetched in date chunks (filtered queries cap at 1,000). Cancelled-run durations from `updated_at - run_started_at`.
- Failure reports: issues whose title starts `[aw] SelfCare / Dashboard Performance:` created in the window, plus investigator issues naming the workflow. Classify by title, then by the "Reported reason (agent-declared, unverified)" line.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --label self-care:dashboard-performance --limit 50 \
  --json number,title,state,createdAt,mergedAt > dp-prs.json
jq 'length, (map(select(.mergedAt))|length), (map(select(.createdAt >= "2026-11-11"))|length)' dp-prs.json   # 4, 3, 0
for r in 2026-11-11..2026-11-20 2026-11-21..2026-11-30 2026-12-01..2026-12-05 2026-12-06..2026-12-11; do
  gh api --paginate "repos/$REPO/actions/workflows/self-care-dashboard-performance.lock.yml/runs?created=$r&per_page=100" \
    --jq '.workflow_runs[]|select(.created_at <= "2026-12-11T19:05:00Z")|[.id,.conclusion,.created_at,.run_started_at,.updated_at,.event]|@tsv'
done > dp-runs.tsv
cut -f2 dp-runs.tsv | sort | uniq -c        # 1706: 431 success, 159 failure, 1113 cancelled, 3 in progress
awk -F'\t' '$2=="cancelled"' dp-runs.tsv | node -e 'const d=require("fs").readFileSync(0,"utf8").trim().split("\n").map(l=>{const f=l.split("\t");return (Date.parse(f[4])-Date.parse(f[3]))/6e4}).sort((a,b)=>a-b);const q=p=>d[Math.floor(p*(d.length-1))].toFixed(1);console.log(q(.1),q(.5),q(.9))'   # 15.9 18.9 25.1
gh issue list -R "$REPO" --state all --limit 100 --search 'in:title "SelfCare / Dashboard Performance" created:'"$W" \
  --json number,title,state,body > dp-issues.json
jq -r '.[]|.title' dp-issues.json | sed 's/.*: //' | sort | uniq -c   # 21 reported incomplete, 5 driver crashed, 5 before agent, 1 failed, +#21657
jq -r '.[]|select(.title|endswith("reported incomplete result"))|[.number,(.body|capture("unverified\\):\\*\\* `(?<r>[^`]*)`").r)]|@tsv' dp-issues.json
gh issue view 21657 -R "$REPO" --json state     # OPEN
```

Baseline: 4 labelled PRs all time (3 merged: #4127, #14464, #15345, last 2026-09-30; 1 closed #14026), 0 in the window. Window: 1,706 runs, all `workflow_dispatch` (431 success, 159 failure, 1,113 cancelled, 3 in progress at snapshot); cancelled median 18.9 min; no runs 2026-12-04..08 (orchestrator credential outage). 33 failure-report issues: 21 reported incomplete (13 baseline incomplete, 2 environment limits #20631 #20733, 4 `infrastructure_error`, 2 after-change Go TLS #22349 #22442), 5 driver crash, 5 before agent, 1 failed, plus investigator #21657 (open).

## 5. Update steps

1. Replace `RUNS`, tally groups and measured values; heading and Summary follow the counts.
2. If a scenario dispatch leaves the window, choose a new one of the same kind and copy its reason verbatim into `ev.note` and the quoted terminal line.
3. Update footer, notes, reading text and slides.md Captions/Steps.
4. Speaker notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin workflow evidence with `refresh/evidence.md` if the workflow file moved; recheck that line 82 still cancels in progress and lines 172/180/200/206 still state the gates.

## 6. Validation

```sh
node --check public/cracktro/deck/dashboard-performance.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" dashboard-performance
node .agents/skills/cracktro/verify/shoot.mjs "$URL" dashboard-performance --out "$TMPDIR/dp"
```

## 7. Pitfalls

- Runs are dispatches, not work; never present run counts as output.
- Reasons are agent-declared and unverified; say so. Classification is by title and reason text.
- Cancellation cause is a lead (cancel-in-progress with a 20-minute dispatch cadence), not classified per run.
- The gates prompt says `noop`; the agent submitted `report_incomplete`, which gh-aw files as a failure-report issue. Do not claim it called `noop`.
- Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "dashboard-performance",
  "workflows": [
    "self-care-dashboard-performance"
  ],
  "status": "measured",
  "band": {
    "id": "dashboard",
    "role": "release"
  },
  "headline": "The performance worker reports \"incomplete\" rather than inventing a Lighthouse score",
  "intent": {
    "problem": "Dashboard pages regress for CFO, CTO and CSO personas without trace-backed attention.",
    "outcome": "Each run fixes one evidence-backed Lighthouse bottleneck with a small draft PR proven by before/after measurement, or declines with the exact blocker.",
    "source": "inferred",
    "provenance": [
      ".github/workflows/self-care-dashboard-performance.md lines 149-206 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "issues #22033, #22442, #21657; PR #14464"
    ],
    "beneficiaries": "Dashboard readers and contributors",
    "mechanism": "SelfCare dispatches the worker; a pre-agent step records a Lighthouse baseline for three personas; the agent must find a measured candidate, change at most three files, and prove the improvement with a second run before opening one draft PR.",
    "success": [
      "A reader can say why there were no PRs and why that is the worker behaving as designed."
    ],
    "questions": [
      "What does the worker do when it cannot measure?",
      "What if the baseline is fine?",
      "How often does it explain itself?",
      "So is it working?"
    ],
    "evolution": [
      {
        "when": "2026-09-28",
        "change": "#14464 merged: Minify CSS 0.5 to 1.0 on all personas"
      },
      {
        "when": "2026-09-30",
        "change": "Last merged PR (#15345)"
      },
      {
        "when": "2026-11-27",
        "change": "Driver SIGABRT investigator issue #21657 opened"
      }
    ]
  },
  "evidence": [
    {
      "id": "dp-prs",
      "level": "outcome",
      "claim": "Labelled PRs all time and in the window.",
      "source": "gh pr list --label self-care:dashboard-performance",
      "value": "4 all time (3 merged, last 2026-09-30); 0 in window",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z"
    },
    {
      "id": "dp-reports",
      "level": "activity",
      "claim": "Failure-report issues by kind.",
      "source": "issues titled [aw] SelfCare / Dashboard Performance, created in window",
      "value": "33: 21 reported incomplete (13 baseline, 2 environment, 4 infrastructure_error, 2 after-change TLS), 5 driver crash, 5 before agent, 1 failed, 1 investigator",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z",
      "attribution": "Reasons are agent-declared and unverified"
    },
    {
      "id": "dp-runs",
      "level": "activity",
      "claim": "Runs and conclusions (not work).",
      "source": "actions runs API, self-care-dashboard-performance.lock.yml, 4 date chunks",
      "value": "1,706 runs: 431 success, 159 failure, 1,113 cancelled (median 18.9 min)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:05Z",
      "attribution": "cancel-in-progress (line 82) is a likely cause; not classified per run"
    },
    {
      "id": "dp-pass",
      "level": "outcome",
      "claim": "What a passing dispatch produced.",
      "source": "PR #14464",
      "value": "Minify CSS 0.5 to 1.0 for CFO, CTO, CSO; merged 2026-09-28",
      "window": "all time",
      "snapshot": "2026-12-11T19:05Z"
    }
  ],
  "narrative": {
    "patterns": [
      "prevention",
      "unfinished"
    ],
    "thesis": "Zero PRs here is not silence: the worker's gates make it decline whenever its measurements are incomplete, and it says why.",
    "structure": "recognition",
    "techniques": [
      "specificity",
      "juxtaposition"
    ],
    "beats": [
      {
        "assertion": "Incomplete baseline: it stops at gate 1 and reports the blocker.",
        "evidence": [
          "dp-reports"
        ],
        "visual": "terminal replay of run 46579115396; gate 1 stamps STOPPED"
      },
      {
        "assertion": "Baseline fine, proof impossible: it stops at gate 3.",
        "evidence": [
          "dp-reports"
        ],
        "visual": "terminal replay of run 48675801433; gate 3 stamps STOPPED"
      },
      {
        "assertion": "21 of 33 reports explain themselves; none claims a score; crashes stay silent.",
        "evidence": [
          "dp-reports",
          "dp-prs"
        ],
        "visual": "unit tally, one square per report"
      },
      {
        "assertion": "Runs are not work; a pass looks like #14464.",
        "evidence": [
          "dp-runs",
          "dp-pass"
        ],
        "visual": "limits footer with evidence"
      }
    ],
    "limits": [
      "Reasons are agent-declared and unverified.",
      "Cancellation cause is a lead, not classified per run.",
      "No runs 2026-12-04..08 (orchestrator credential outage)."
    ]
  },
  "layout": "Scenario console: three dispatch cards (left), a terminal replay (centre), the prompt's four gates stamping STOPPED/PASSED/REPORTED (right), a unit tally of 33 failure reports (bottom), limits footer.",
  "interaction": "Dispatch cards replay their terminal on click; evidence buttons open issues #22033, #22442, #21657, workflow lines 80-82, 149-158, 172, 180, 200, 206, and PR #14464.",
  "reconsider": [
    "The worker opens a PR again",
    "Failure reports start claiming savings without after-change evidence",
    "A window refresh moves the report counts by more than 10%"
  ],
  "visualization": {
    "takeaway": "When it cannot measure, the performance worker declines and names the blocker; 21 of 33 failure reports are that, and none invents a score.",
    "audience": "Platform and engineering leads evaluating CAO, plus CAO contributors; familiar with GitHub Actions, new to agentic workflows",
    "data": "3 real dispatches, 4 prompt gates, 33 classified failure reports, run conclusions; measured",
    "intent": [
      "flow",
      "part-to-whole"
    ],
    "patterns": [
      "contrast",
      "reveal"
    ],
    "inventory": "dashboard band neighbours: measured chart (debug-logging), code-consequence (reactive-ui), trace across panels (code-improvement), side-by-side race (language-refactor); none replays dispatches against gates"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Scenario console against the gates",
      "metaphor": "an instrument that refuses to print a reading without calibration",
      "mechanics": "Real dispatches replay in a terminal while the worker's own prompt gates stamp where each stops; a tally then counts every report.",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 3,
        "surprise": 2,
        "comprehension": 3,
        "originality": 3,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "flow-diagram",
          "unit-chart",
          "code-listing"
        ],
        "composition": "panels",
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
      "rationale": "The gates are the mechanism; replaying real cases against them shows the decline is designed, not a bug."
    },
    {
      "stars": 7,
      "name": "Uncalibrated gauge",
      "metaphor": "a gauge whose needle stays parked with a NO READING flag",
      "mechanics": "Three persona gauges try to read; missing scenarios keep the needle parked.",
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
      "rationale": "Memorable but shows only the baseline case and hides the after-change gate."
    },
    {
      "stars": 9,
      "name": "Reason bars",
      "metaphor": "none",
      "mechanics": "Bar chart of failure reports by reason.",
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
          "bar-chart"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Accurate but repeats the band's measured-chart slide and does not show the mechanism."
    }
  ],
  "metaphor": {
    "world": "an instrument that refuses to print a reading without calibration",
    "mapping": [
      { "source": "calibration check", "target": "complete Lighthouse baseline (gate 1)" },
      { "source": "refusing to print", "target": "report_incomplete instead of a PR or score" },
      { "source": "error code on the display", "target": "the agent-declared blocker in each failure report" }
    ],
    "mechanics": [
      "interaction: each gate stamps STOPPED, HELD, PASSED or REPORTED as the terminal replays a real dispatch",
      "evidence: every stamp opens the prompt line that defines the gate",
      "typography: the terminal prints the blocker verbatim, never a score"
    ]
  },
  "review": {
    "stage": "plan",
    "reviewer": "self",
    "scores": {
      "intent": 3,
      "mechanism": 3,
      "grounding": 3,
      "significance": 2,
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 3,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Release of the dashboard band: after two blocked workers, the third reaches the agent and declines by design. Limits (agent-declared reasons, unclassified cancellations, outage gap) stated.",
    "tests": {
      "removal": "No metaphor world; panels stand alone. Pass.",
      "substitution": "Specific dispatches, gate lines and report counts for this worker. Pass.",
      "causality": "No causal claim beyond the prompt's own gates; cancellation cause stated as a lead. Pass.",
      "diversity": "Only scenario console in the band. Pass.",
      "encoding": "One square per report, grouped with direct labels; gates stamped in prompt order. Pass."
    }
  }
}
```
