---
name: cracktro-refresh-documentation-discoverability
description: Recompute the measured data on the cracktro "Four of ten doc tasks route from llms.txt within two hops" slide and update deck/documentation-discoverability.js.
---

# Refresh: documentation discoverability

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-documentation-discoverability.md` | `$REPO` | worker; prefetches the published llms.txt and agent resources, walks ten fixed CAO tasks from llms.txt within two document hops and no fallback search, then creates, updates or closes one stable issue "Agent documentation routing defects"; no PRs | run creation times and conclusions; the stable issue (#20667) body and edit history; `[aw]` incomplete-result issues and their bodies; remediation status of the files the issue names at main |

## 1. Slide

- File `public/cracktro/deck/documentation-discoverability.js`, CSS prefix `.ddx`.
- `TASKS`: ten rows `[n, label, hop1, hop2, result]` copied from the #20667 results table (last edit 2026-11-22). Result `ok` routed, `dead` no llms.txt route (✕ at the hub, the page only search finds), `obs` reached a page with an obsolete reference.
- `RUNS`: `[iso, outcome, runId, awIssue?]`; outcome `s` success, `i` incomplete (conclusion failure with an `[aw]` issue).
- `EDITS`: #20667 body edit timestamps (userContentEdits).
- Derived: pass count, `AVG` hops (mean of the passing rows' hop counts, "1.75"), run counts, incomplete count. `FIXED` (0 of 4 remediations at main) is typed in.
- Typed-in constants: the dispute quotes (#22342 line 12, #21409 line 21), the code lines in card c0 (workflow L268-269), axis ticks.
- Evidence literals generated from pinned files and live issue bodies: `EV_TASKS` (L244-255), `EV_GATES` (L263-275), `EV_FALLBACK` (L236-240), `EV_UPDATE` (L115-120) at `4534fb54ec7fae2d2a467b6d0692370fb93335d9`; `EV_ISSUE` (#20667 body 1-43), `EV_DISPUTE` (#22342 body 1-12), `EV_DISPUTE2` (#21409 body line 21).
- slides.md `#documentation-discoverability` heading, Summary, Captions and Steps repeat the counts.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run creation). Snapshot 2026-12-11T19:07Z.
- Roll forward: keep a 31-day strip; if #20667 is rewritten, re-read the table and the dispute may resolve; rewrite step 4 accordingly.

## 3. Sources

- Runs: Actions runs API for `self-care-documentation-discoverability.lock.yml`.
- Stable issue: label `self-care:documentation-discoverability`, title prefix "Agent documentation routing defects"; body plus `userContentEdits` for edit times.
- Incomplete reasons: `[aw]` issues titled with "Documentation Discoverability reported incomplete result"; bodies are agent-declared.
- Remediations: each file or llms.txt route #20667 asks for, checked at main and in the live `llms.txt`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh api --paginate "repos/$REPO/actions/workflows/self-care-documentation-discoverability.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100" \
  --jq '.workflow_runs[]|[.id,.created_at,.conclusion]|@tsv'                  # 6 rows
gh issue view 20667 -R "$REPO" --json state,createdAt,body > dd-20667.json
gh api graphql -f query='query{repository(owner:"githubnext",name:"gh-cao"){issue(number:20667){userContentEdits(first:20){nodes{editedAt}}}}}' \
  --jq '.data.repository.issue.userContentEdits.nodes[].editedAt'           # 4 edits, last 2026-11-22T18:02Z
gh issue list -R "$REPO" --state all --search '"Documentation Discoverability" "[aw]" in:title created:2026-11-11..2026-12-11' --json number,createdAt,body
curl -fsSL https://githubnext.github.io/gh-cao/llms.txt | grep -c 'dashboard-data\|dashboard-language\|redis'   # 0 = routes still missing
```

Baseline: 6 runs, 3 success (11-12, 11-15, 11-29), 3 incomplete (11-15 #20978, 11-22 #21409, 12-09 #22342). #20667 open since 11-12, body edited 4 times, last 11-22: 4/10 pass (tasks 1, 2, 6, 10), stated average 1.5 hops (rows give 1.75), tasks 3, 4, 5, 8, 9 dead ends, task 7 obsolete `CAO_ACTIVITY_*` row, 4 remediations, 0 at main on 12-11. #21409 line 21 says average is 1.75; #22342 line 12 says task 6 fails (3/10); both blame update-issue `max: 1` (workflow L120).

## 5. Update steps

1. Rebuild `RUNS`, `EDITS` and `TASKS`; derived counts follow.
2. Regenerate `EV_*` with a script that JSON-stringifies exact lines at the new pin and the live issue bodies, so escaping and line numbers match.
3. Re-check each remediation at main and in llms.txt; update `FIXED` and card c3.
4. If #20667 now says 3/10 or the dispute is resolved, drop the step-4 overlay and rewrite the heading.
5. Update slides.md heading, Summary, Captions and Steps.
6. Speaker notes keep the "Measured:" sentence and must not match `/illustrative|synthetic|simulated/i`.

## 6. Validation

```sh
node --check public/cracktro/deck/documentation-discoverability.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" documentation-discoverability
node .agents/skills/cracktro/verify/shoot.mjs "$URL" documentation-discoverability --out "$TMPDIR/dd"
```

## 7. Pitfalls

- The workflow is dispatch-only (`workflow_dispatch`); do not call it weekly.
- The dispute reasons are agent-declared and unverified; the slide shows them as the auditor's claims, not as corrected numbers.
- The published 1.5 average contradicts the table's own rows (1.75); report both, never silently correct the issue's claim.
- Runs are dispatches, not work. Never name accounts.

## Story

```json story
{
  "id": "documentation-discoverability",
  "workflows": [
    "self-care-documentation-discoverability"
  ],
  "status": "measured",
  "band": {
    "id": "docs",
    "role": "build"
  },
  "headline": "Four of ten doc tasks route from llms.txt within two hops, and the auditor's own recount says three",
  "intent": {
    "problem": "A coding agent starting from the published llms.txt may not reach authoritative CAO guidance and falls back to repository-wide search.",
    "outcome": "Representative CAO development tasks reach authoritative guidance from the public agent entry point within two document hops.",
    "source": "frontmatter",
    "provenance": [
      ".github/workflows/self-care-documentation-discoverability.md line 4 at 4534fb54ec7fae2d2a467b6d0692370fb93335d9",
      "lines 115-120 (update-issue), 236-240 (fallback), 244-255 (tasks), 263-275 (gates)"
    ],
    "beneficiaries": "external coding agents and contributors using CAO docs; doc maintainers who get a measured defect list",
    "mechanism": "SelfCare dispatches the worker; it prefetches llms.txt and agent resources, walks ten fixed tasks within two hops and no fallback search, then creates, updates or closes one stable issue. No PRs; one issue update per run.",
    "success": [
      "A reader sees that only four of ten tasks route, none of the fixes landed, and the auditor's own correction to three could not reach the issue."
    ],
    "questions": [
      "How far does llms.txt get an agent?",
      "Which tasks dead-end?",
      "Did anyone fix the routes?",
      "Is the published score right?"
    ],
    "evolution": [
      {
        "when": "2026-11-12",
        "change": "#20667 opened: 4/10 routed"
      },
      {
        "when": "2026-11-22",
        "change": "Last #20667 edit; #21409 disputes the 1.5-hop average"
      },
      {
        "when": "2026-12-09",
        "change": "#22342 says task 6 fails (3/10); update blocked by max: 1"
      }
    ]
  },
  "evidence": [
    {
      "id": "dd-runs",
      "level": "activity",
      "claim": "Runs and outcomes (not work).",
      "source": "actions runs API, self-care-documentation-discoverability.lock.yml",
      "value": "6 runs: 3 success, 3 incomplete (#20978, #21409, #22342)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "dd-audit",
      "level": "outcome",
      "claim": "Published audit: four of ten tasks route within two hops; five dead-end at llms.txt and one hits an obsolete reference.",
      "source": "#20667 body lines 1-43 (last edit 2026-11-22)",
      "value": "4/10 routed; 5 dead ends; 1 obsolete",
      "window": "2026-11-12..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "dd-fixes",
      "level": "outcome",
      "claim": "None of the four remediations had landed at main.",
      "source": "files and llms.txt routes named in #20667, checked at 4534fb5 and live llms.txt",
      "value": "0 of 4",
      "window": "2026-11-12..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "dd-dispute",
      "level": "activity",
      "claim": "Two incomplete runs dispute the published numbers and say the correction was blocked by the one-update limit.",
      "source": "#21409 line 21, #22342 lines 1-12; workflow L115-120",
      "value": "1.75 hops not 1.5; task 6 fails, 3/10",
      "window": "2026-11-22..2026-12-09",
      "snapshot": "2026-12-11T19:07Z",
      "attribution": "Reasons are agent-declared and unverified."
    }
  ],
  "narrative": {
    "patterns": [
      "discovery",
      "irony"
    ],
    "thesis": "llms.txt routes four of ten doc tasks, none of the four fixes landed, and the auditor's own downgrade to three never reached the issue, which accepts one update per run.",
    "structure": "recognition",
    "techniques": [
      "juxtaposition",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "Ten tasks, two hops, no search.",
        "evidence": [
          "dd-audit"
        ],
        "visual": "route ladder from the llms.txt hub to a two-hop budget line"
      },
      {
        "assertion": "Four route.",
        "evidence": [
          "dd-audit"
        ],
        "visual": "four blue routes reach their docs"
      },
      {
        "assertion": "Six fail.",
        "evidence": [
          "dd-audit"
        ],
        "visual": "five ✕ at the hub, one crossed obsolete page"
      },
      {
        "assertion": "No fix landed; half the runs stopped.",
        "evidence": [
          "dd-runs",
          "dd-fixes"
        ],
        "visual": "tracker strip with four edits and six run dots"
      },
      {
        "assertion": "The auditor says three.",
        "evidence": [
          "dd-dispute"
        ],
        "visual": "task 6 boxed disputed against the issue's 4/10"
      }
    ],
    "limits": [
      "Runs are dispatches, not work.",
      "Dispute reasons are agent-declared and unverified.",
      "Task results are the agent's measurement, not re-run here."
    ]
  },
  "layout": "Router / hub fan-out: ten task rows leave an llms.txt hub through hop-1 and hop-2 columns to a dashed two-hop budget line; a tracker and run strip underneath; a tally and one step card at a time on the right.",
  "interaction": "Rows are clickable to show each task's route; evidence buttons open workflow lines 115-120, 236-240, 244-255, 263-275, and issues #20667, #21409 and #22342.",
  "reconsider": [
    "#20667 is rewritten or closed",
    "Any llms.txt route for the dead-end tasks lands",
    "update-issue max changes"
  ],
  "visualization": {
    "takeaway": "Only four of ten doc tasks route from llms.txt within two hops, nothing was fixed, and the auditor itself says the real score is three.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "ten task rows with hop routes and results from #20667, 6 run timestamps and conclusions, 4 issue edit times, 2 agent-declared disputes; measured",
    "intent": [
      "part-to-whole",
      "comparison",
      "temporal"
    ],
    "patterns": [
      "anomaly",
      "reveal"
    ],
    "inventory": "docs band; follows agent-discoverability's race lanes, so this adds a route ladder from one hub against a budget line"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Route ladder",
      "metaphor": "subway map from one station",
      "mechanics": "Ten task rows leave the llms.txt hub through hop columns to a two-hop budget line; passing routes draw, dead ends cross at the hub, then a tracker strip and a disputed box on task 6.",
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
          "flow-diagram",
          "timeline",
          "code-listing"
        ],
        "composition": "dashboard",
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
      "rationale": "Every row is a real task from the audit and every hop a real doc; the dispute lands on the same row it questions."
    },
    {
      "stars": 7,
      "name": "Scorecard recount",
      "metaphor": "referee overturning a call",
      "mechanics": "A 4/10 scoreboard flips to 3/10 when the recount arrives, VAR-style.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 3,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "big-number",
          "illustration"
        ],
        "composition": "single",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 3,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Memorable but hides which tasks fail and why."
    },
    {
      "stars": 9,
      "name": "Pass/fail bar",
      "metaphor": "none",
      "mechanics": "One stacked bar of 10 tasks by result beside a run-outcome bar.",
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
          "stacked-bar",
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
      "rationale": "True but flat; loses the routes and the dispute; kept as the tally panel."
    }
  ],
  "metaphor": {
    "world": "subway map from one station",
    "mapping": [
      {
        "source": "llms.txt station",
        "target": "the published agent entry point"
      },
      {
        "source": "two-stop limit",
        "target": "the two-hop gate (workflow L268)"
      },
      {
        "source": "line that ends at the station",
        "target": "a task with no llms.txt route"
      }
    ],
    "mechanics": [
      "visualization: one row per task, one dot per run",
      "revelation: routes draw, dead ends cross, then task 6 is disputed",
      "evidence: workflow lines on the gates and tasks, the #20667, #21409 and #22342 bodies"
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
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Replaces the dossier's 'reader tasks/clicks' framing: tasks are agent routing tasks in document hops; adds the self-dispute found in #21409 and #22342.",
    "tests": {
      "removal": "Without the subway framing the ladder still reads as routes against a budget. Pass.",
      "substitution": "Specific to this worker's ten tasks and its update-issue max. Pass.",
      "causality": "No claim that the limit caused anything beyond the agent-declared statement, labelled unverified. Pass.",
      "diversity": "Only route ladder in the band. Pass.",
      "encoding": "Routes as lines to a reference budget, results direct-labelled, runs on a dated axis. Pass."
    }
  }
}
```
