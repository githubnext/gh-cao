---
name: cracktro-refresh-self-care-roster
description: Recompute the measured data on the cracktro "Twenty-two workers on four crews share one 20-minute clock" slide and update deck/self-care-roster.js.
---

# Refresh: self-care-roster

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/cao.json` (`self-care` campaign) | `$REPO` | "22 workers in policy" count | `workers` keys, any `enabled: false` |
| `.github/workflows/self-care.md` | `$REPO` | cadence columns | which workers are gated 6 h / 24 h / 7 d |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | worker chips, column run bars | runs per worker in the window |

## 1. Slide

- File `public/cracktro/deck/self-care-roster.js`, root `section.slide.scr`, CSS prefix `.scr`.
- `CREWS[].workers` `[name, cad, runs]`: cadence column (0 every tick, 1 six-hour, 2 daily, 3 weekly) and runs per worker.
  Crew membership mirrors the deck's four cluster bands (dashboard, experience, docs, server); policy has no crew field.
- `COLS[]` `runs` labels ("≈1,704 each", "116", "27–35 each", "6") and `max` (bar width = `max / 1706 * 220`).
- Inline evidence literals (pinned `SHA`, `first`, `lines`): cao.json L416-485 (`POLICY`, built from `WORKER_KEYS` in file order),
  self-care.md L138 (`GATES`) and L142-148 (`DAILY`).
- Captions `.scr-cap` spans (Twelve / ten / ≈1,704), measured strip (22, 12, 10, ≈1,704), speaker notes `Measured:` line.

## 2. Window & snapshot

Window `2026-11-11..2026-12-11` (last day partial); snapshot 2026-12-11. Keep the same window as
self-care-orchestrator so the run figures agree across the band.

## 3. Sources

GitHub Actions REST API (`actions/workflows/<file>/runs` total counts) plus `cao.json` and `self-care.md` at the pinned SHA.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
FROM=2026-11-11; TO=2026-12-11; mkdir -p .cracktro-work/raw
for f in .github/workflows/self-care-*.lock.yml; do w=$(basename "$f")
  echo "$w $(gh api "repos/$REPO/actions/workflows/$w/runs?created=$FROM..$TO&per_page=1" --jq .total_count)"
done > .cracktro-work/raw/worker-runs-30d.txt
jq -r '."control-plane".campaigns["self-care"].workers | to_entries[] | "\(.key) \(.value.enabled // true)"' .github/workflows/cao.json
grep -n "only when no run" .github/workflows/self-care.md
```

Baselines (snapshot 2026-12-11): 22 workers, none disabled. Ungated (12): 1,703–1,706 runs each.
Daily (8): agent-discoverability 27, dashboard-data-schema 27, data-acquisition-audit 28, docs-maintainer 28, glossary 28,
specs-maintainer 30, server-soc2 31, database-architecture 35. pages-health (6 h) 116. documentation-discoverability (7 d) 6.

## 5. Update steps

1. Replace each worker's `runs` and, if gates changed, its `cad`; add or remove chips when policy adds or drops a worker
   (place a new worker in the crew whose band covers it; row heights recompute).
2. Update `COLS` labels and `max`, the caption spans, the measured strip and the speaker notes.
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

Check the chips total 22, column counts sum to 22, and the ungated count matches self-care-orchestrator's "every run" tier.

## 7. Pitfalls

- Runs count dispatches, including pre-activation skips and no-ops; never present them as output.
- self-care/README.md says "twenty-three" workers; policy declares 22. Quote 22.
- The weekly worker ran 6 times where 4–5 were expected; unexplained, so the slide shows the measured 6.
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
  "headline": "Twenty-two workers on four crews share one 20-minute clock",
  "intent": {
    "problem": "Readers need the cast before the cluster bands.",
    "outcome": "Introduce the four crews.",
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
      "snapshot": "2026-12-11",
      "window": "2026-11-11..2026-12-11"
    },
    {
      "id": "cadence",
      "level": "activity",
      "claim": "Ungated workers ~1,704 runs each; gated ones 6-116.",
      "source": "actions runs API per worker",
      "value": "12 ungated ~1,704; gated 6-116",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T18:49Z",
      "derived_from": "raw/worker-runs-30d.txt",
      "uncertainty": "runs include pre-activation skips and no-ops; partial first and last days"
    },
    {
      "id": "gates",
      "level": "mechanism",
      "claim": "Orchestrator gates: 8 daily, pages-health every 6 h, documentation-discoverability weekly; the other 12 dispatch on every tick.",
      "source": ".github/workflows/self-care.md:138-156 @ e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "value": "12 / 1 / 8 / 1",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11"
    }
  ],
  "narrative": {
    "patterns": [
      "accumulation"
    ],
    "thesis": "Policy declares 22 self-care workers in four crews; twelve run on the 20-minute clock and the rest are gated to every 6 hours, day or week.",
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
        "visual": "clusters form"
      },
      {
        "assertion": "Gates thin the cadence.",
        "evidence": [
          "cadence"
        ],
        "visual": "outer rings"
      }
    ],
    "limits": [
      "Run counts include no-ops."
    ]
  },
  "layout": "Stepped timeline and crew clusters: four crew rows (the next four bands) against four cadence columns (20 min, 6 h, daily, weekly); chips cluster by crew then slide into their cadence column",
  "interaction": "hover values reveal evidence command/window",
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
      "name": "Crew \u00d7 cadence matrix",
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
      },
      "selected": true,
      "rationale": " Beats a flat table: the 12/10 split and the crew-to-band hand-off read at once."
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
    }
  ],
  "metaphor": {
    "world": "a duty roster pinned beside the ward clock",
    "mapping": [
      {
        "source": "crews on the roster",
        "target": "four groups of workers by what they maintain"
      },
      {
        "source": "the ward clock",
        "target": "the orchestrator's 20-minute schedule"
      },
      {
        "source": "rounds every tick / daily / weekly",
        "target": "cadence gates in self-care.md"
      }
    ],
    "mechanics": [
      "revelation: crews first, then the clock column, then the gated columns",
      "animation: the fast column's clock sweeps once per tick and its chips pulse",
      "evidence: policy count and gate bracket open their permalinked source"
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
    "notes": "Self review on light/dark captures of all 4 steps. Crews are labelled as the deck's grouping, not a policy field. Metaphor 2: roster/clock is implied, not named.",
    "tests": {
      "removal": "Without the roster framing the slide is still a crew x cadence table with measured runs per column; story holds. Pass.",
      "substitution": "The 12/1/8/1 split and the crew rows come from SelfCare's cao.json and self-care.md gates; would not transfer. Pass.",
      "causality": "'Gates hold ten back' is supported: self-care.md L138-156 names the gated workers, and those workers ran 6-116 times vs ~1,704 for the rest. Pass.",
      "diversity": "Band neighbours: activity (unit chart), pain points (guide board), orchestrator (flow diagram); this is the band's only crew/cadence matrix. Pass.",
      "encoding": "Column run bars use length from zero (runs/1,706 x 110px, min 3px); chip position encodes cadence only. Pass."
    }
  },
  "visualization": {
    "takeaway": "All 22 workers hang off one 20-minute clock; twelve run on every tick and gates hold ten to six-hourly, daily or weekly.",
    "audience": "Engineers and platform leads who know GitHub Actions but not CAO's SelfCare campaign.",
    "data": "22 policy workers in 4 deck crews; runs per worker 2026-11-11..2026-12-11: 12 ungated 1,703-1,706, pages-health 116, 8 daily 27-35, 1 weekly 6",
    "intent": [
      "comparison",
      "part-to-whole"
    ],
    "patterns": [
      "accumulation",
      "contrast"
    ],
    "inventory": "self-care band neighbours: self-care-activity (unit chart), self-care-pain-points (guide board), self-care-orchestrator (flow diagram); no other crew/cadence matrix in the band"
  }
}
```
