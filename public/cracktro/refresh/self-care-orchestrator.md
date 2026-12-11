---
name: cracktro-refresh-self-care-orchestrator
description: Recompute the measured data on the cracktro "Every 20 minutes one read-only agent dispatches up to 22 workers — to one repository" slide and update deck/self-care-orchestrator.js.
---

# Refresh: self-care-orchestrator

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care.md` (`self-care.lock.yml`) | `$REPO` | Hub: the SelfCare orchestrator | runs per UTC day by conclusion; failed job per failed run |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | Tiers: dispatched workers | runs per worker in the window |
| `.github/workflows/cao.json` (`self-care` campaign) | `$REPO` | Policy card | target modes (one `live`, two `review`) |

## 1. Slide

- File `public/cracktro/deck/self-care-orchestrator.js`, root `section.slide.sco`, CSS prefix `.sco`.
- Inline evidence literals (pinned `href`, `first`, `lines`): evidence permalinks (self-care.md L15-16, L96-100, L107-111, L138; cao.json L400-414).
- Clock card `"2,159 wake-ups"`; policy rows = the three `cao.json` targets and their modes.
- `TIERS` `{ n, runs, label }`: every run (12, 1,704, "≈1,704 each"), daily (8, 31, "27–35 each"), 6-hour (1, 116), 7-day (1, 6). Bar width = `runs / 1704 * BAR`, min 3.
- `OK` / `KO`: 31 daily orchestrator counts (success; failure + cancelled) from the window start. The outage box index/length (23, 5) and its labels.
- `.sco-note`: "352 runs failed closed, 0 workers dispatched"; `ev.outage` run link.
- Measured strip: window, snapshot, 2,159 orchestrator runs, 20,808 worker runs, 450/470 failed closed.
- Speaker notes `Measured:` sentence; slides.md Summary and Captions.

## 2. Window & snapshot

Window `2026-11-11..2026-12-11` (31 UTC days, the last partial); snapshot 2026-12-11. Roll both ends forward
by the same number of days so the ledger keeps 31 columns; update every date string in §1 together.

## 3. Sources

GitHub Actions REST API (`actions/workflows/<file>/runs`, `actions/runs/<id>/jobs`), plus the workflow sources
and `cao.json` at the pinned SHA. No logs or artifacts are downloaded.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
FROM=2026-11-11; TO=2026-12-11; mkdir -p .cracktro-work/raw
next() { date -j -v+1d -f %F "$1" +%F 2>/dev/null || date -d "$1 +1 day" +%F; }
# Daily orchestrator outcomes (one-day slices stay under the 1,000-result cap).
d=$FROM; end=$(next "$TO"); while [[ "$d" < "$end" ]]; do
  for c in success failure cancelled; do
    echo "$d $c $(gh api "repos/$REPO/actions/workflows/self-care.lock.yml/runs?created=$d&status=$c&per_page=1" --jq .total_count)"
  done; d=$(next "$d"); done > .cracktro-work/raw/orch-daily.txt
# Worker totals over the window.
for f in .github/workflows/self-care-*.lock.yml; do w=$(basename "$f")
  echo "$w $(gh api "repos/$REPO/actions/workflows/$w/runs?created=$FROM..$TO&per_page=1" --jq .total_count)"
done > .cracktro-work/raw/worker-run-totals.txt
# Failure classification: failed jobs of each failed orchestrator run.
gh api --paginate "repos/$REPO/actions/workflows/self-care.lock.yml/runs?created=$FROM..$TO&status=failure&per_page=100" \
  --jq '.workflow_runs[].id' | while read -r id; do
  echo "$id $(gh api "repos/$REPO/actions/runs/$id/jobs" --jq '[.jobs[]|select(.conclusion=="failure").name]|join("+")')"
done > .cracktro-work/raw/orch-fail-all.txt
cut -d' ' -f2 .cracktro-work/raw/orch-fail-all.txt | sort | uniq -c
```

Baselines (snapshot 2026-12-11):

- Orchestrator: 2,159 runs = 1,688 success + 470 failure + 1 cancelled.
- `OK` = 13,69,69,70,71,65,70,65,68,69,69,71,69,71,69,70,71,69,69,70,66,65,38,0,0,0,0,0,69,69,54 (sum 1,688).
- `KO` = 57,2,2,1,0,1,1,6,3,2,2,0,1,0,2,1,0,2,2,0,1,2,28,69,71,71,70,71,1,1,1 (sum 471).
- Failed jobs: `pre_activation` 450, `conclusion` 12, `safe_outputs` 6, `agent+conclusion` 2.
- Dec 4–8: 352 failed, 0 success; every worker 0 runs on those days.
- Workers, 20,808 total: twelve ungated 1,703–1,706 each (sum 20,452); daily-gated 27, 27, 28, 28, 28, 30, 31, 35
  (sum 234); pages-health (6 h) 116; documentation-discoverability (7 d) 6.

## 5. Update steps

1. Replace `OK`, `KO`, the outage index/length and the note counts; recompute the x/470 pre-activation figure.
2. Replace tier `runs` and labels; take tier membership from the self-care.md gates and `cao.json`.
3. Update "2,159 wake-ups", the measured strip, the window/snapshot strings and the speaker notes.
4. Update the slides.md Summary and Captions; leave Rank and generated captions to the deck owner.
5. If self-care.md or cao.json changed, run `node .agents/skills/cracktro/refresh/evidence.mjs repin` and fix any stale excerpt by hand.
6. Update the `## Story` evidence values and windows.

## 6. Validation

```bash
S=.agents/skills/cracktro; node --check public/cracktro/deck/self-care-orchestrator.js
node $S/scaffold.mjs --validate-sources && node $S/refresh/evidence.mjs
node $S/verify/overflow.mjs <deck-url> self-care-orchestrator
node $S/verify/shoot.mjs <deck-url> self-care-orchestrator --theme dark
node $S/story/check.mjs --deck public/cracktro --slides .github/cracktro/slides.md
```

Check `sum(OK) + sum(KO)` equals total runs, the tier sums equal the worker total, and the outage box covers
only all-failure days.

## 7. Pitfalls

- `created=A..B` listings cap at 1,000 results: slice by day (the orchestrator runs ~70 times a day).
- Runs count dispatches, not finished work; worker success rates vary widely (see self-care-activity).
- Nov 11 and the last day are partial; the daily-gate label is a range, not a mean.
- The 7-day worker ran 6 times where 4–5 were expected; unexplained, so the slide shows the measured 6.
- "≈1,704 each" and ≈12.3 dispatches per successful run are means; no Lean proof was written (unverified).
- `cancelled` runs count with failures in `KO`.

## Story

```json story
{
  "id": "self-care-orchestrator",
  "intent": {
    "problem": "22 maintenance workers need one safe, policy-bound way to decide what runs and when.",
    "outcome": "Every 20 minutes, dispatch exactly the policy-enabled, eligible, cadence-due workers on githubnext/gh-cao in live mode, and nothing else.",
    "mechanism": "Read-only agent (contents/actions read, copilot-requests) with policy resolved from .github/workflows/cao.json at the workflow SHA; only safe output dispatch-workflow (max 22); cadence gates 6h/24h/7d fail closed; unconfirmed dispatch -> report_incomplete, nothing eligible -> noop; never promotes review to live; 200 AI-credit cap.",
    "beneficiaries": "maintainers; platform leads who need bounded automation",
    "success": [
      "dispatch count equals eligible worker count (implicit)"
    ],
    "evolution": [],
    "questions": [
      "How much does it dispatch?",
      "Do cadence gates hold?",
      "What happens when control can't load?"
    ],
    "provenance": "No intent: front matter; inferred",
    "source": "inferred",
    "source_lines": ".github/workflows/self-care.md:6,8,10-16,60-76,95-160"
  },
  "evidence": [
    {
      "id": "orch-runs",
      "level": "activity",
      "claim": "Orchestrator runs",
      "value": "2159 runs: 1688 success, 470 failure, 1 cancelled",
      "source": "actions runs API (date slices)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "conclusions settling",
      "derived_from": "raw/runs-self-care.jsonl"
    },
    {
      "id": "orch-dispatch",
      "level": "mechanism",
      "claim": "Dispatches per successful run",
      "value": "15-run sample: 11 dispatched 12, 3 dispatched 13, 1 (first, 2026-11-11) dispatched 22; window total 20,808 worker runs / 1,688 successful orchestrator runs ≈ 12.3 per run",
      "source": "safe-outputs-items artifact, dispatch_workflow success",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "15-run sample",
      "derived_from": "raw/orch/"
    },
    {
      "id": "orch-cadence",
      "level": "outcome",
      "claim": "Gates shape worker volume",
      "value": "12 ungated workers ~1,704 runs each; 24h-gated 27-35; pages-health (6h) 116; documentation-discoverability (7d) 6; 22 workers total 20,808",
      "source": "actions runs API per worker",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "7d worker ran 6 times vs 4-5 expected; unexplained",
      "derived_from": "raw/worker-run-totals.txt"
    },
    {
      "id": "orch-failclosed",
      "level": "mechanism",
      "claim": "Failures fail closed before activation",
      "value": "All 470 failed runs classified: 450 failed at pre_activation ('CAO precompute incomplete': credential-rejected, api-capacity, pat-mapping-missing, credential-unavailable; agent skipped, 0 dispatched); 12 conclusion-only; 6 safe_outputs; 2 agent+conclusion. 2026-12-04..08: 352 failed runs, 0 successes, 0 SelfCare worker runs repo-wide.",
      "source": "actions runs API + run jobs API (every failed run)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "classification by first failed job; Dec 11 partial day",
      "derived_from": "raw/orch-fail-all.txt"
    },
    {
      "id": "orch-failure-issues",
      "level": "context",
      "claim": "Fleet failure reports",
      "value": "326 '[aw] SelfCare' issues in the window (all workers + orchestrator)",
      "source": "search 'in:title \"[aw] SelfCare\" created:2026-11-11..2026-12-11'",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "title search",
      "derived_from": "gh search"
    }
  ],
  "workflows": [
    "self-care"
  ],
  "status": "measured",
  "band": {
    "id": "selfcare",
    "role": "Peak"
  },
  "headline": "Every 20 minutes one read-only agent dispatches up to 22 workers — to one repository",
  "kicker": "self-care",
  "narrative": {
    "patterns": [
      "prevention"
    ],
    "thesis": "In 31 days the SelfCare orchestrator woke 2,159 times and dispatched 20,808 worker runs to one live repository; when policy was unreadable (Dec 4–8) it dispatched nothing.",
    "structure": "aristotelian",
    "techniques": [
      "extended-metaphor",
      "motif"
    ],
    "beats": [
      {
        "assertion": "2,159 runs in the window.",
        "evidence": [
          "orch-runs"
        ],
        "visual": "hub pulses every 20 min"
      },
      {
        "assertion": "Sampled runs dispatch 12-13 workers.",
        "evidence": [
          "orch-dispatch"
        ],
        "visual": "packets fan out"
      },
      {
        "assertion": "Cadence gates: most workers ~1,704 runs, gated ones 6-116.",
        "evidence": [
          "orch-cadence"
        ],
        "visual": "some spokes dim"
      },
      {
        "assertion": "Unreadable policy stops dispatch: 450/470 failures at pre-activation; Dec 4–8 ran 0 workers.",
        "evidence": [
          "orch-failclosed"
        ],
        "visual": "hub locks; ledger shows the five-day hole"
      }
    ],
    "limits": [
      "Runs count dispatches, not finished work.",
      "Per-run dispatch counts come from a 15-run sample; the window ratio (≈12.3) is an average.",
      "Dec 11 is a partial day."
    ]
  },
  "layout": "Router / hub fan-out: clock and policy cards feed a read-only hub that fans packets to four measured cadence tiers; a daily ledger below shows the Dec 4–8 fail-closed hole.",
  "transitionIn": "Pain points need owners; this is how they get dispatched.",
  "transitionOut": "The roster those dispatches land on.",
  "interaction": "After the stepped story, hover or click each figure to reveal its evidence command, window and snapshot.",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "A zero-output worker starts producing accepted PRs, or a producing worker stops",
    "Policy changes the worker list, cadence gate or target modes"
  ],
  "visualization": {
    "takeaway": "One read-only hub, gated by policy, fans out to 22 workers on one repository and stops completely when policy cannot be read.",
    "audience": "Engineers and platform leads who know GitHub Actions but not CAO's control plane.",
    "data": "Measured counts: 2,159 orchestrator runs (31 daily OK/KO pairs), 4 cadence tiers of worker runs (1,704 / 27–35 / 116 / 6), 470 failures by failed job; window 2026-11-11..2026-12-11",
    "intent": [
      "flow",
      "comparison"
    ],
    "patterns": [
      "reveal"
    ],
    "inventory": "self-care band neighbours: self-care-activity (bar/line chart), self-care-pain-points (guide board), self-care-roster (stepped timeline); no other hub fan-out in the band"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Assertion + ledger",
      "metaphor": "none",
      "mechanics": "Headline plus a daily success/failure ledger with the Dec 4–8 hole annotated.",
      "scores": {
        "intent": 2,
        "mapping": 3,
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
        "animation": "none",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      }
    },
    {
      "stars": 7,
      "name": "Dispatcher switchboard",
      "metaphor": "a dispatcher's switchboard",
      "mechanics": "Clock and policy cards plug into one read-only hub; packets travel to four cadence tiers sized by measured runs; the hub locks and the ledger reveals the five days with no dispatch.",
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
          "bar-chart",
          "timeline"
        ],
        "composition": "juxtaposed",
        "animation": "progressive-reveal",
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
      "rationale": "Beats the assertion ledger: the same measured numbers live inside the mechanism (policy → hub → tiers), so the fail-closed hole reads as a consequence, not a footnote."
    },
    {
      "stars": 9,
      "name": "Air-traffic tower",
      "metaphor": "an air-traffic control tower",
      "mechanics": "Reader scrubs a 31-day clock; flights (workers) take off per gate; at Dec 4 the tower goes dark and the sky empties.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 3,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 1
      },
      "visual": {
        "techniques": [
          "unit-chart",
          "calendar-heatmap"
        ],
        "composition": "single",
        "animation": "playhead",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 3,
          "accessibility": 1,
          "originality": 3,
          "performance": 1
        }
      }
    }
  ],
  "metaphor": {
    "world": "a dispatcher's switchboard",
    "mapping": [
      {
        "source": "clock card",
        "target": "20-minute schedule trigger"
      },
      {
        "source": "policy card",
        "target": "cao.json self-care target modes"
      },
      {
        "source": "switchboard hub",
        "target": "read-only SelfCare orchestrator"
      },
      {
        "source": "patch lines",
        "target": "dispatch-workflow safe output (max 22)"
      },
      {
        "source": "line groups by tier",
        "target": "cadence gates"
      },
      {
        "source": "dead board",
        "target": "pre-activation fail closed"
      }
    ],
    "mechanics": [
      "revelation: wires light clock → policy → hub → tiers, one beat each",
      "animation: packets travel only on the tiers that are lit",
      "visualization: tier bars sized by measured worker runs; daily ledger of OK/failed runs",
      "evidence: every node opens its permalinked source"
    ]
  },
  "review": {
    "stage": "plan",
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
      "coherence": 2
    },
    "notes": "Self review on light/dark captures of all 5 steps. Coherence scored against band.role Peak (no deck.json): follows pain points (why), precedes roster (who). Metaphor 2: switchboard is implied by layout, not named on slide.",
    "tests": {
      "removal": "Without the switchboard framing the slide is still policy → hub → tiers with measured runs and the outage ledger; story holds. Pass.",
      "substitution": "The fail-closed ledger and single live target are specific to SelfCare's cao.json policy; would not transfer unchanged. Pass.",
      "causality": "'Policy unreadable → 0 workers dispatched' is supported: 450/470 failures at pre_activation and 0 worker runs repo-wide Dec 4–8. Pass.",
      "diversity": "Band neighbours: activity (bar chart), pain points (guide board), roster (stepped timeline); this is the band's only flow-diagram. Pass.",
      "encoding": "Tier bars use length from zero (runs/1,704 × 260px, min 3px); ledger bars up/down from a shared baseline. Pass."
    }
  }
}
```
