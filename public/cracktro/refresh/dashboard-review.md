---
name: cracktro-refresh-dashboard-review
description: Recompute the measured data on the cracktro "The dashboard reviewer filed 151 issues and closed 147 of them itself" slide and update deck/dashboard-review.js.
---

# Refresh: dashboard review

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-dashboard-review.md` | `$REPO` | files at most one improvement issue per run via safe outputs | issues labelled `self-care:dashboard-review`, who closed them; `[aw]` failure reports; run count (context only) |

## 1. Slide

- File `public/cracktro/deck/dashboard-review.js`, CSS prefix `.dvr-`.
- `FILED`: issue numbers per creation day (`MM-DD`), with suffix `c` completed by a maintainer, `m` closed not planned by a maintainer, `e` expired; no suffix = closed by close-older-issues. Every count on the slide is computed from it.
- `FAILS`: window failure reports grouped by kind; the first three groups are the `report_incomplete` reasons.
- `measured({ window, snapshot, values })`: window label, snapshot date.
- Hard-coded text: `1,704` runs (footer and reading text), "Sep 3–10" big label, "On Sep 11" note, `#22019` evidence.
- Evidence pins: yaml L97-106 (mark 103-104) and markdown L191 at a 40-hex SHA.
- Speaker notes "Measured:" sentence and `STEPS` strings; slides.md Summary, Captions, Steps.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days). Snapshot 2026-12-11 (19:10Z). Issue history is all-time.
- Roll forward: keep a 31-day window ending on the snapshot day; add new issues to `FILED`; rebuild `FAILS` for the new window.

## 3. Sources

- Issues: search `label:self-care:dashboard-review` (all states), plus `gh api repos/$REPO/issues/<n>` for `closed_by`, `closed_at`, `state_reason`.
- Failure reports: issues whose body carries the `gh-aw-workflow-id: self-care-dashboard-review` marker and title `[aw] SelfCare / Dashboard: …`.
- Runs: Actions runs API for `self-care-dashboard-review.lock.yml`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh issue list -R "$REPO" --label self-care:dashboard-review --state all --limit 500 \
  --json number,createdAt,closedAt,stateReason > dr.json
jq 'length' dr.json                                                       # 151
jq -r 'group_by(.createdAt[0:10])[]|"\(.[0].createdAt[0:10]) \(length)"' dr.json
# closer: for each issue, closed_by and seconds between closed_at and the next issue's created_at
jq -r 'sort_by(.createdAt)|.[] | .number' dr.json | while read -r n; do
  gh api "repos/$REPO/issues/$n" --jq '[.number,.created_at,.closed_at,.state_reason,.closed_by.type]|@tsv'
done > closers.tsv
# superseded = closed <= 3 s after the next issue was created; completed/manual = closed_by a User; expired = closed 14 d after creation by github-actions[bot]
gh issue list -R "$REPO" --state all --limit 200 \
  --search 'in:body "gh-aw-workflow-id: self-care-dashboard-review" created:2026-11-11..2026-12-11' \
  --json number,title,state > fails.json
jq -r 'group_by(.title)[]|"\(length) \(.[0].title)"' fails.json            # 12 incomplete, 4 before agent, 1 activation, 1 no terminal
for n in $(jq -r '.[]|select(.title|test("incomplete"))|.number' fails.json); do
  gh issue view "$n" -R "$REPO" --json body --jq '.body' | grep -m1 'Reported reason'
done
gh api "repos/$REPO/actions/workflows/self-care-dashboard-review.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=1" --jq .total_count   # 1704
```

Baseline: 151 issues (Sep 3 1, Sep 4 22, Sep 5 18, Sep 6 26, Sep 7 30, Sep 8 20, Sep 9 13, Sep 10 19, Oct 4 1, Oct 17 1); 147 superseded, 2 completed (#1258, #1472), 1 manual (#8966), 1 expired (#18518). Window: 0 issues; 18 failure reports (incomplete 12 = empty grader 7, persona reviewers 3, browser routing 2; before agent 4; activation 1; no terminal output 1); 2 still open (#22471, #22329); 1,704 runs, 1,340 success.

## 5. Update steps

1. Replace `FILED` and `FAILS`; `measured` window, snapshot and values.
2. Update the runs count, the "Sep 3–10" label and the October note if new issues land; widen `dayX` if more day columns are needed (stage x ≤ 1810).
3. Heading, Summary and Captions when 151/147 change; the heading must stay unique in the deck.
4. Speaker notes keep the "Measured:" sentence with the new window; data is measured.
5. Re-pin the yaml/markdown evidence with `refresh/evidence.md` if the workflow file moved; swap `#22019` if a different reason dominates.

## 6. Validation

```sh
node --check public/cracktro/deck/dashboard-review.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" dashboard-review
node .agents/skills/cracktro/verify/shoot.mjs "$URL" dashboard-review --out "$TMPDIR/dvr"
```

## 7. Pitfalls

- `state_reason: not_planned` is not a human verdict: close-older-issues closes the previous issue with that reason. Classify by closer and timing.
- `closed_by` for a superseded issue can be a user token when the run used one (#16311); the 3-second timing is the signal.
- Incomplete reasons are agent-declared and unverified; say so.
- Runs are dispatches, never reviews; never count them as work.
- The Sep 11 `deduplicate-by-title` change coincides with the stop; keep "coincides", never "caused".
- Never name the maintainers who closed issues.

## Story

```json story
{
  "id": "dashboard-review",
  "intent": {
    "problem": "Nobody routinely checks whether the dashboard actually answers executive questions correctly and usably.",
    "outcome": "At most one current issue with a screenshot- or data-backed low-hanging improvement.",
    "mechanism": "Deterministic contract build and view grader, then CFO/CSO/CTO persona browser journeys on the synthetic demo (at least 2 assessments required); issue only, no PRs, no redesigns; live and gh-cao only, else noop.",
    "beneficiaries": "dashboard maintainers; executive dashboard readers",
    "success": [
      "accepted improvement issues (implicit)"
    ],
    "evolution": [
      {
        "when": "2026-09-03..2026-09-10",
        "change": "149 issues; each new issue closed the previous one via close-older-issues"
      },
      {
        "when": "2026-09-11",
        "change": "deduplicate-by-title added to every issue-producing workflow (#10007); no further September issue"
      },
      {
        "when": "2026-10",
        "change": "2 issues; last #18518 expired after 14 days"
      },
      {
        "when": "2026-11-11..2026-12-11",
        "change": "0 issues; 18 failure reports, 12 reported incomplete"
      }
    ],
    "questions": [
      "How many issues did it file?",
      "Who closed them?",
      "What happened this month?"
    ],
    "provenance": "No intent: front matter; inferred from safe-outputs and body",
    "source": "inferred",
    "source_lines": ".github/workflows/self-care-dashboard-review.md (front matter ~l.1-150, body after)"
  },
  "evidence": [
    {
      "id": "dr-history",
      "level": "activity",
      "claim": "All-time issues by creation day",
      "value": "151: 149 on 2026-09-03..10 (1,22,18,26,30,20,13,19), 1 on 10-04, 1 on 10-17",
      "source": "search 'label:self-care:dashboard-review is:issue'",
      "window": "all-time",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "none",
      "derived_from": "raw/dr-label-all.jsonl"
    },
    {
      "id": "dr-closers",
      "level": "outcome",
      "claim": "Who closed the issues",
      "value": "147 closed within 3 s of the worker's next issue (close-older-issues); 2 completed by a maintainer; 1 closed not planned by a maintainer; 1 expired after 14 days",
      "source": "gh api issues/<n> closed_by, closed_at vs next created_at",
      "window": "all-time",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "timing match, not an explicit closer label",
      "derived_from": "dr-closed/all.jsonl"
    },
    {
      "id": "dr-config",
      "level": "context",
      "claim": "Issue safe-output config",
      "value": "close-older-issues: true, deduplicate-by-title: true, max: 1, expires: 14d",
      "source": ".github/workflows/self-care-dashboard-review.md L97-106 @ d0772385",
      "window": "all-time",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "none",
      "derived_from": "workflow source"
    },
    {
      "id": "dr-rule",
      "level": "context",
      "claim": "Decision rule",
      "value": "create_issue only with a screenshot- or data-backed improvement; noop when the dashboard or browser is unavailable or fewer than two personas complete",
      "source": ".github/workflows/self-care-dashboard-review.md L191 @ d0772385",
      "window": "all-time",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "none",
      "derived_from": "workflow source"
    },
    {
      "id": "dr-outputs",
      "level": "activity",
      "claim": "Issues created in the window",
      "value": "0",
      "source": "search 'label:self-care:dashboard-review created:2026-11-11..2026-12-11'",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "none",
      "derived_from": "raw/issue-dashboard-review.json"
    },
    {
      "id": "dr-failures",
      "level": "context",
      "claim": "Failure reports in the window",
      "value": "18 [aw] issues: 12 reported incomplete, 4 failed before agent start, 1 activation failed, 1 no terminal safe output; 2 open (#22471, #22329)",
      "source": "footer-marker issue search",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "none",
      "derived_from": "raw/win-dashboard-review.jsonl"
    },
    {
      "id": "dr-runs",
      "level": "context",
      "claim": "Green runs without outputs",
      "value": "1704 runs (1340 success); 10 evenly sampled successful runs recorded no safe-output items",
      "source": "actions runs API; safe-outputs-items artifacts",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "10-run sample",
      "derived_from": "raw/runs-self-care-dashboard-review.jsonl; raw/dr/"
    },
    {
      "id": "dr-reason",
      "level": "context",
      "claim": "Declared reasons for the 12 incomplete reports",
      "value": "7 empty grader output; 3 persona reviewers unavailable or failed; 2 browser proxy routing unverified",
      "source": "gh issue view <n> 'Reported reason'",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "agent-declared, unverified",
      "derived_from": "dr-closed/reasons.txt"
    }
  ],
  "workflows": [
    "self-care-dashboard-review"
  ],
  "status": "measured",
  "band": {
    "id": "experience",
    "role": "build"
  },
  "headline": "The dashboard reviewer filed 151 issues and closed 147 of them itself",
  "kicker": "self-care-dashboard-review",
  "narrative": {
    "patterns": [
      "evolution",
      "irony",
      "discovery"
    ],
    "thesis": "The dashboard reviewer filed 151 issues and closed 147 itself, each new issue replacing the last. This month it filed none, but 12 of 18 failure reports say the review could not finish.",
    "structure": "reversal",
    "techniques": [
      "irony",
      "metonymy"
    ],
    "beats": [
      {
        "assertion": "151 issues, 149 of them Sep 3-10.",
        "evidence": [
          "dr-history"
        ],
        "visual": "unit squares stacked by creation day"
      },
      {
        "assertion": "147 closed by close-older-issues, 3 by a maintainer, 1 expired.",
        "evidence": [
          "dr-closers",
          "dr-config"
        ],
        "visual": "squares morph into closer columns"
      },
      {
        "assertion": "0 issues in the window; 18 failure reports, 12 incomplete (7 empty grader, 3 persona reviewers, 2 browser).",
        "evidence": [
          "dr-outputs",
          "dr-failures",
          "dr-reason"
        ],
        "visual": "issue squares fade; hollow failure squares appear"
      },
      {
        "assertion": "Quiet is not clean: the rule files nothing when the review cannot run.",
        "evidence": [
          "dr-rule",
          "dr-runs"
        ],
        "visual": "footer with decision-rule evidence"
      }
    ],
    "limits": [
      "Silence here is partly a failure to run, not a clean bill of health.",
      "Incomplete reasons are agent-declared and unverified.",
      "The Sep 11 dedup change coincides with the stop; it is not proven cause.",
      "Sampled runs record no safe-output items."
    ]
  },
  "layout": "Drillable unit chart by question: 151 issue squares by creation day; regroup by closer (147 self-closed); fade to 0 and show 18 hollow failure squares",
  "transitionIn": "Pages-health is quiet by design; dashboard-review is quiet because it often cannot run.",
  "transitionOut": "Accessibility is the experience worker whose fixes do land.",
  "interaction": "After the stepped story, hover or click each figure to reveal its evidence command, window and snapshot.",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "A zero-output worker starts producing accepted PRs, or a producing worker stops",
    "Policy changes the worker list, cadence gate or target modes"
  ],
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
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Plain assertion-evidence unit chart; metaphor scored on encoding clarity. Correction of the planned 'not planned = rejected' reading is the core finding.",
    "tests": {
      "removal": "No metaphor; squares, columns and counts stand on the ledger. Pass.",
      "substitution": "Not applicable: no metaphor world; squares are the actual issues. Pass.",
      "causality": "The Sep 11 dedup change is stated as coinciding, never as cause; incomplete reasons marked agent-declared. Pass."
    }
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Outcome bar",
      "metaphor": "none",
      "mechanics": "One stacked bar of 151 issues split by state_reason, then a second bar for the window.",
      "scores": {
        "intent": 2,
        "mapping": 1,
        "evidence": 2,
        "surprise": 1,
        "comprehension": 3,
        "originality": 1,
        "feasibility": 3
      }
    },
    {
      "stars": 7,
      "name": "Drillable unit chart by question",
      "metaphor": "none",
      "selected": true,
      "mechanics": "151 squares keep identity and regroup per question: filed when, closed by whom, what happened this month; hollow squares for failure reports; any square opens its issue.",
      "scores": {
        "intent": 3,
        "mapping": 2,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "rationale": "Morphing the same squares from 'not planned' into 'closed by its own next issue' delivers the correction the bar hides; drill keeps every square checkable."
    },
    {
      "stars": 9,
      "name": "Relay baton",
      "metaphor": "a relay race where each runner drops out as the next takes the baton",
      "mechanics": "Issues hand a baton forward; 147 handoffs, a maintainer catches 3, the race stops on Sep 11; this month runners fall at the start line.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 3,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 2
      }
    }
  ],
  "metaphor": {
    "world": "none"
  }
}
```
