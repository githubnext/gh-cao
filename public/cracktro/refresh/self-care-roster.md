---
name: cracktro-refresh-self-care-roster
description: Recompute the measured data on the cracktro "Twelve of 22 workers run every 20 minutes; gates hold the other ten back" slide and update deck/self-care-roster.js.
---

# Refresh: self-care-roster

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/cao.json` (`self-care` campaign) | `$REPO` | "22 workers in policy" count | `workers` keys, any `enabled: false` |
| `.github/workflows/self-care.md` | `$REPO` | cadence columns | which workers are gated 6 h / 24 h / 7 d |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | day strips, 31-day totals | run timestamps on one day; runs per worker in the window |

## 1. Slide

- File `public/cracktro/deck/self-care-roster.js`, root `section.slide.sro`, CSS prefix `.sro` (`scr` belongs to self-care-results).
- `CREWS[].workers` `[name, cad, runs]`: cadence (0 every tick, 1 six-hour, 2 daily, 3 weekly) and 31-day runs per worker.
  Crew membership mirrors the deck's four cluster bands (dashboard, experience, docs, server); policy has no crew field.
- `DAY` map: per worker, the UTC `HH:MM` dispatch times of every run created on the strip day (2026-12-17). One tick each.
- Inline evidence literals (pinned `SHA`, `first`, `lines`): cao.json L416-485 (`POLICY`, built from `WORKER_KEYS` in file order),
  self-care.md L138 (`GATES`) and L142-148 (`DAILY`).
- Captions `.sro-cap` spans (Twelve / 71 / ≈1,723 / ten / 5–116), legend day label, measured strip (22, 12, ≈1,723),
  strip `aria-label`s and speaker notes `Measured:` line.

## 2. Window & snapshot

Window `2026-11-18..2026-12-18` (Dec 18 partial); snapshot 2026-12-18T06:19Z. Strip day 2026-12-17 UTC, the last
full day before the snapshot (Dec 4–8 had no worker runs). Keep the same window as self-care-orchestrator.

## 3. Sources

GitHub Actions REST API (`actions/workflows/<file>/runs` total counts) plus `cao.json` and `self-care.md` at the pinned SHA.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
FROM=2026-11-18; TO=2026-12-18; DAY=2026-12-17
for f in .github/workflows/self-care-*.lock.yml; do w=$(basename "$f")
  echo "$w $(gh api "repos/$REPO/actions/workflows/$w/runs?created=$FROM..$TO&per_page=1" --jq .total_count)"
done > .cracktro-work/raw/worker-runs-31d-$TO.txt
for f in .github/workflows/self-care-*.lock.yml; do w=$(basename "$f")
  echo "$w $(gh api "repos/$REPO/actions/workflows/$w/runs?created=$DAY&per_page=100" --jq '[.workflow_runs[].created_at[11:16]]|sort|join(" ")')"
done > .cracktro-work/raw/worker-runs-$DAY.txt
jq -r '."control-plane".campaigns["self-care"].workers | to_entries[] | "\(.key) \(.value.enabled // true)"' .github/workflows/cao.json
grep -n "only when no run" .github/workflows/self-care.md
```

Baselines (snapshot 2026-12-18T06:19Z): 22 workers, none disabled. Ungated (12): 1,722–1,725 runs each
(sum 20,678; average 1,723). Daily (8): agent-discoverability 26, dashboard-data-schema 26, data-acquisition-audit 27,
docs-maintainer 27, glossary 27, specs-maintainer 29, server-soc2 30, database-architecture 34 (sum 226).
pages-health (6 h) 116. documentation-discoverability (7 d) 5. All 22 total 21,025.
Strip day 2026-12-17: each ungated worker 71; pages-health 4; each daily worker 1; documentation-discoverability 1.
The orchestrator had 69 successful runs that day. Day-strip events are workflow runs created on the UTC date, not a
one-to-one count of successful orchestrator runs.

## 5. Update steps

1. Replace each worker's `runs` and, if gates changed, its `cad`; add or remove rows when policy adds or drops a worker
   (place a new worker in the crew whose band covers it; panel heights recompute).
2. Replace `DAY` from `worker-runs-<day>.txt` and the day label; update the caption spans, measured strip and speaker notes.
3. Update the slides.md Summary, Captions and Steps; leave Rank and generated captions to the deck owner.
4. If self-care.md or cao.json changed, run `node .agents/skills/cracktro/refresh/evidence.mjs repin` and rebuild `WORKER_KEYS`
   and the gate excerpts by hand.

## 6. Validation

```bash
S=.agents/skills/cracktro; node --check public/cracktro/deck/self-care-roster.js
node $S/scaffold.mjs --validate-sources && node $S/refresh/evidence.mjs
node $S/verify/overflow.mjs <deck-url> self-care-roster
node $S/verify/shoot.mjs <deck-url> self-care-roster --theme dark
```

Check the rows total 22, fast plus gated rows sum to 22, and the ungated count matches self-care-orchestrator's "every run" tier.

## 7. Pitfalls

- Runs count dispatches, including pre-activation skips and no-ops; never present them as output.
- self-care/README.md says "twenty-three" workers; policy declares 22. Quote 22.
- `.scr` is taken by self-care-results and hides `.scr-grid`; never reuse it here (the old roster rendered blank).
- The weekly worker ran 5 times in the new window; the count is measured, not inferred from the gate.
- Crews are the deck's grouping, not a policy field; say "grouped by what they maintain".

## Story

```json story
{
  "id": "self-care-roster",
  "workflows": [
    "self-care"
  ],
  "status": "measured",
  "band": {
    "id": "selfcare",
    "role": "Release"
  },
  "headline": "Twelve of 22 workers run every 20 minutes; gates hold the other ten back",
  "intent": {
    "problem": "Readers need the cast and its rhythm before the cluster bands.",
    "outcome": "Introduce the four crews and show that gates, not the clock, set most workers' cadence.",
    "source": "frontmatter",
    "provenance": [
      ".github/workflows/cao.json control-plane.campaigns[\"self-care\"]",
      ".github/workflows/self-care.md:138-156"
    ],
    "beneficiaries": "CAO maintainers and reviewers, and readers of the CAO docs site and dashboard",
    "mechanism": "Explained from product docs cited in provenance.",
    "success": [
      "A first-time reader can restate the slide claim in one sentence."
    ],
    "questions": [
      "What does the reader need to believe before the next band?"
    ],
    "evolution": [
      {
        "when": "2026-09-01",
        "change": "SelfCare campaign added in #487"
      }
    ]
  },
  "evidence": [
    {
      "id": "workers",
      "level": "mechanism",
      "claim": "Policy declares 22 self-care workers.",
      "source": ".github/workflows/cao.json:416-485 @ e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "value": "22 workers, none enabled:false",
      "snapshot": "2026-12-18",
      "window": "2026-11-18..2026-12-18"
    },
    {
      "id": "cadence",
      "level": "activity",
      "claim": "Ungated workers average 1,723 runs each; gated ones 5-116.",
      "source": "actions runs API per worker",
      "value": "12 ungated 1,722-1,725 (average 1,723); daily 26-34; pages-health 116; weekly 5",
      "window": "2026-11-18..2026-12-18",
      "snapshot": "2026-12-18T06:19Z",
      "derived_from": "raw/worker-runs-31d-2026-12-18.txt",
      "uncertainty": "runs include pre-activation skips and no-ops; Dec 18 is partial"
    },
    {
      "id": "day",
      "level": "activity",
      "claim": "On 2026-12-17 each ungated worker had 71 runs; pages-health 4, each daily worker once, and the weekly worker once.",
      "source": "actions runs API per worker, runs?created=2026-12-17",
      "value": "12 x 71; 4; 8 x 1; 1",
      "window": "2026-12-17",
      "snapshot": "2026-12-18T06:19Z",
      "derived_from": "raw/worker-runs-2026-12-17.txt",
      "uncertainty": "one UTC day; runs include pre-activation skips and no-ops"
    },
    {
      "id": "gates",
      "level": "mechanism",
      "claim": "Orchestrator gates: 8 daily, pages-health every 6 h, documentation-discoverability weekly; the other 12 dispatch on every tick.",
      "source": ".github/workflows/self-care.md:138-156 @ e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "value": "12 / 1 / 8 / 1",
      "window": "2026-11-18..2026-12-18",
      "snapshot": "2026-12-18"
    }
  ],
  "narrative": {
    "patterns": [
      "accumulation",
      "irony"
    ],
    "thesis": "All 22 workers share the 20-minute clock; only twelve are ungated, while the other ten recorded 5–116 runs under cadence gates.",
    "structure": "parallel",
    "techniques": [
      "motif",
      "foreshadowing"
    ],
    "beats": [
      {
        "assertion": "22 workers, four crews.",
        "evidence": [
          "workers"
        ],
        "visual": "four panels of empty day strips"
      },
      {
        "assertion": "Twelve fill the clock.",
        "evidence": [
          "day",
          "cadence"
        ],
        "visual": "purple combs sweep in"
      },
      {
        "assertion": "Gates hold ten back (Peak).",
        "evidence": [
          "gates",
          "day",
          "cadence"
        ],
        "visual": "sparse ticks and gate labels"
      },
      {
        "assertion": "Dashboard code is all on the clock; up next.",
        "evidence": [
          "day"
        ],
        "visual": "panel outlined, others dim"
      }
    ],
    "limits": [
      "Run counts include no-ops.",
      "One day stands in for the month; the Dec 4-8 outage is not represented in the Dec 17 strip."
    ]
  },
  "layout": "Stepped timeline and crew clusters: small multiples, four crew panels in a 2x2 grid; each worker row is a 24-hour dispatch strip for 2026-12-17 (one tick per run) followed by its 31-day run total",
  "interaction": "hover a tick for its dispatch time; evidence buttons open policy and gate source",
  "reconsider": [
    "product docs or policy change",
    "measured window refresh changes a figure by >10%"
  ],
  "concepts": [
    {
      "stars": 5,
      "name": "Assertion + table",
      "metaphor": "none",
      "mechanics": "Headline plus a static 22-row table of worker, crew, cadence and runs.",
      "scores": {
        "intent": 2,
        "mapping": 3,
        "evidence": 3,
        "surprise": 0,
        "comprehension": 3,
        "originality": 0,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "table"
        ],
        "composition": "single",
        "animation": "none",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 3,
          "originality": 0,
          "performance": 3
        }
      }
    },
    {
      "stars": 7,
      "name": "Crew × cadence matrix",
      "metaphor": "a duty roster pinned beside the ward clock",
      "mechanics": "Chips cluster by crew, then slide into cadence columns; the 20-minute column's clock ticks and its twelve chips pulse; run bars sit in column heads.",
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
          "table",
          "bar-chart",
          "custom:crew-clusters"
        ],
        "composition": "nested",
        "animation": "staged-transition",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      }
    },
    {
      "stars": 9,
      "name": "Radial cadence rings",
      "metaphor": "clock face",
      "mechanics": "Workers on concentric rings by cadence around one clock face.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 2,
        "comprehension": 1,
        "originality": 3,
        "feasibility": 1
      },
      "visual": {
        "techniques": [
          "custom:radial-rings"
        ],
        "composition": "single",
        "animation": "ambient",
        "scores": {
          "perception": 1,
          "accuracy": 2,
          "memorability": 3,
          "accessibility": 1,
          "originality": 3,
          "performance": 2
        }
      }
    },
    {
      "stars": 9,
      "name": "One day on the clock",
      "metaphor": "a seismograph strip per worker",
      "mechanics": "Four crew panels; each worker row is a measured 24-hour dispatch strip; fast combs sweep in, then gated workers' sparse ticks land with their gates.",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 3,
        "originality": 3,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "small-multiples",
          "timeline",
          "custom:dispatch-strip"
        ],
        "composition": "panels",
        "animation": "staged-transition",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 3,
          "originality": 3,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Shows cadence as rhythm from real dispatches; the dense-comb vs single-tick contrast is the takeaway, and it differs from self-care-results' run-count tiles."
    }
  ],
  "metaphor": {
    "world": "a seismograph strip per worker",
    "mapping": [
      {
        "source": "one strip of paper",
        "target": "one worker's UTC day"
      },
      {
        "source": "a mark on the strip",
        "target": "one dispatch"
      },
      {
        "source": "a quiet strip",
        "target": "a cadence gate holding the worker"
      }
    ],
    "mechanics": [
      "revelation: crews first, then fast combs, then gated ticks",
      "animation: an ambient playhead sweeps the day",
      "evidence: policy count and gate excerpts open their permalinked source"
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
      "delight": 3,
      "visual": 3,
      "originality": 3,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Self review on light/dark captures of all 4 steps. Crews are labelled as the deck's grouping, not a policy field. Strip day is measured, not illustrative.",
    "tests": {
      "removal": "Without the seismograph framing the panels are still measured per-worker day strips with totals; story holds. Pass.",
      "substitution": "The 12/1/8/1 split and the crew rows come from SelfCare's cao.json and self-care.md gates; would not transfer. Pass.",
      "causality": "'Gates hold ten back' is supported: self-care.md L138-156 names the gated workers, and those workers ran 5-116 times vs an average 1,723 for the rest. Pass.",
      "diversity": "Band neighbours: activity (unit chart), pain points (guide board), orchestrator (flow diagram), results (run tiles); this is the band's only timeline/small-multiples slide. Pass.",
      "encoding": "Tick x = dispatch minute on a 0-24 h UTC axis; one tick per run; totals are direct numeric labels. Pass."
    }
  },
  "visualization": {
    "takeaway": "Twelve of 22 workers run on every 20-minute tick; cadence gates leave the other ten with measured totals from 5 to 116.",
    "audience": "Engineers and platform leads who know GitHub Actions but not CAO's SelfCare campaign.",
    "data": "22 policy workers in 4 deck crews; runs per worker 2026-11-18..2026-12-18: 12 ungated 1,722-1,725, pages-health 116, 8 daily 26-34, 1 weekly 5; dispatch times per worker on 2026-12-17",
    "intent": [
      "comparison",
      "part-to-whole",
      "distribution"
    ],
    "patterns": [
      "accumulation",
      "contrast"
    ],
    "inventory": "self-care band neighbours: self-care-activity (unit chart), self-care-pain-points (guide board), self-care-orchestrator (flow diagram), self-care-results (run tiles); no other timeline in the band"
  }
}
```
