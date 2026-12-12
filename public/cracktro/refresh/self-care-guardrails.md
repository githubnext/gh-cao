---
name: cracktro-refresh-self-care-guardrails
description: Recompute the measured data on the cracktro "Policy keeps the agents’ reach to one repository" slide and update deck/self-care-guardrails.js.
---

# Refresh: self-care-guardrails

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/cao.json` (`self-care` campaign) | `$REPO` | Policy boundary and gates | target modes (one `live`, two `review`) |
| `.github/workflows/self-care.md` (`self-care.lock.yml`) | `$REPO` | Control zone: clock, admission, agent, dispatch | failed job per failed run |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | Packets crossing the boundary | run `display_title` (target · mode); review-mode `target-repo` |
| self-care PRs and issues | `$REPO`, `githubnext/gh-aw-wizard`, `githubnext/gh-aw-workshop` | Target-zone tallies | search counts in the window |

## 1. Slide

- File `public/cracktro/deck/self-care-guardrails.js`, root `section.slide.scg`, CSS prefix `.scg`.
- Inline evidence literals (pinned `href`, `first`, `lines`): self-care.md L15-16, L73-76, L96-100, L107-111, L138;
  cao.json L400-414; self-care-server-go-logging.md L101-113; run 48189437863 (job conclusions + error line).
- Fence lines (read-only, ≤ 200 AI credits, dispatch max 22, "22 of 22" review-output workers).
- Tallies: `223` self-care PRs, `20,808` worker runs / "0 aimed at a review repo", `0` in each review repo.
- Fail callout: `450 of 470`, bar segments 555:23 (= 450:20 at 580 units), labels "pre-activation 450", "later jobs 20".
- Measured strip, speaker notes `Measured:` line, slides.md Summary and Captions.

## 2. Window & snapshot

Window `2026-11-11..2026-12-11`; snapshot 2026-12-11. Roll both ends forward together and update every date string in §1.

## 3. Sources

GitHub search (`search/issues`), the Actions REST API (`actions/workflows/<file>/runs`, `actions/runs/<id>/jobs`),
and the workflow sources plus `cao.json` at the pinned SHA. No logs or artifacts are downloaded.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
FROM=2026-11-11; TO=2026-12-11; W="created:$FROM..$TO"; mkdir -p .cracktro-work/raw/guardrails-targets
# Policy modes at HEAD.
jq '.["control-plane"].campaigns["self-care"].targets' .github/workflows/cao.json
# Live-target PRs.
gh api -X GET search/issues -f q="repo:$REPO is:pr label:self-care $W" --jq .total_count
# Review targets: any self-care PR or issue (both public; try label and title variants).
for r in githubnext/gh-aw-wizard githubnext/gh-aw-workshop; do
  for q in "self-care" "label:self-care" "in:title self-care" "in:title SelfCare"; do
    echo "$r [$q] $(gh api -X GET search/issues -f q="repo:$r $q $W" --jq .total_count)"; done; done
# Worker run titles (target · mode) for all 22 workers.
for f in .github/workflows/self-care-*.lock.yml; do w=$(basename "$f")
  gh api --paginate "repos/$REPO/actions/workflows/$w/runs?created=$FROM..$TO&per_page=100" \
    --jq '.workflow_runs[]|[.id,.display_title]|@tsv' > .cracktro-work/raw/guardrails-targets/$w.txt; done
cat .cracktro-work/raw/guardrails-targets/*.txt | grep -vc "githubnext/$(basename $REPO) · live"
# Failed orchestrator runs by failed job.
gh api --paginate "repos/$REPO/actions/workflows/self-care.lock.yml/runs?created=$FROM..$TO&status=failure&per_page=100" \
  --jq '.workflow_runs[].id' | while read -r id; do
  echo "$id $(gh api "repos/$REPO/actions/runs/$id/jobs" --jq '[.jobs[]|select(.conclusion=="failure").name]|join("+")')"
done | cut -d' ' -f2 | sort | uniq -c
```

`created=A..B` listings cap at 1,000 results: slice by day for any worker with more than 1,000 runs, as the
orchestrator plan does.

Baselines (snapshot 2026-12-11):

- Modes: gh-cao `live`; gh-aw-wizard `review`; gh-aw-workshop `review`.
- 223 self-care PRs in gh-cao (merge split 175 merged / 44 closed / 4 open at 2026-12-11 20:50Z; not shown).
- 0 self-care PRs or issues in each review repository, every query variant.
- Worker runs: 20,808 at 19:10Z. Title scan to 20:49Z: 20,881 runs, 20,879 `githubnext/gh-cao · live`, 0 naming a
  review repo; run 43610328708 titled `githubnext/gh-gh-cao · live` (pre_activation success, agent skipped);
  run 43463454942 untitled, still queued.
- Failed orchestrator runs 470: pre_activation 450, conclusion 12, safe_outputs 6, agent(+conclusion) 2.

## 5. Update steps

1. Re-read cao.json; if a review target became live or a target was added, redesign the gates (do not just relabel).
2. Replace the tallies, the 450/470 callout and bar widths (`555 * n / 450` style, keeping a 580-unit total).
3. Update the measured strip, speaker notes and the slides.md Summary and Captions.
4. If any source file changed, run `node .agents/skills/cracktro/refresh/evidence.mjs repin` and fix excerpts by hand.
5. Update the `## Story` evidence values and windows.

## 6. Validation

```bash
S=.agents/skills/cracktro; node --check public/cracktro/deck/self-care-guardrails.js
node $S/scaffold.mjs --validate-sources && node $S/refresh/evidence.mjs
node $S/verify/overflow.mjs <deck-url> self-care-guardrails
node $S/verify/shoot.mjs <deck-url> self-care-guardrails --theme dark
node $S/story/check.mjs --deck public/cracktro --slides .github/cracktro/slides.md
```

## 7. Pitfalls

- A zero is an absence of output, not proof that a worker tried and was blocked. Say "held", not "blocked N attempts".
- Describe pre-activation failures as missing credential or API capacity at precompute, not "policy unreadable".
- The PR merge split drifts as drafts close; this slide shows only the 223 total.
- Run titles come from dispatch inputs; a misspelled target still shows as a title but never reached an agent.

## Story

```json story
{
  "id": "self-care-guardrails",
  "intent": {
    "problem": "A campaign that lists three repositories could let its agents write to all of them.",
    "outcome": "Agent output reaches only the one live target, githubnext/gh-cao; review targets get nothing; admission failures stop before the agent.",
    "mechanism": "cao.json resolves self-care targets at the workflow SHA (gh-cao live; gh-aw-wizard and gh-aw-workshop review). The orchestrator is read-only (contents/actions read), capped at 200 AI credits, and its only safe output is dispatch-workflow (max 22). Discovery and dispatch rules exclude every non-live target. All 22 workers route review-mode output back to the control repo; the 19 PR workers open one draft each.",
    "beneficiaries": "CAO maintainers and reviewers; platform leads deciding whether to widen rollout",
    "success": [
      "0 self-care outputs in review targets",
      "failures stop before the agent"
    ],
    "evolution": [
      {
        "when": "2026-09-01",
        "change": "SelfCare campaign added in #487"
      }
    ],
    "questions": [
      "Can the agents wander?",
      "What is fenced inside the boundary?",
      "What happens when admission breaks?"
    ],
    "provenance": ".github/workflows/cao.json:400-414; .github/workflows/self-care.md:6,15-16,73-76,96-111,138; .github/workflows/self-care-server-go-logging.md:101-113",
    "source": "inferred",
    "source_lines": ".github/workflows/self-care.md:6,73-76,96-111,138"
  },
  "evidence": [
    {
      "id": "modes",
      "level": "mechanism",
      "claim": "One live target, two review",
      "value": "cao.json self-care: githubnext/gh-cao live; gh-aw-wizard, gh-aw-workshop review",
      "source": ".github/workflows/cao.json:400-414 @ e1f901e0",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "policy unchanged between e1f901e0 and HEAD"
    },
    {
      "id": "fences",
      "level": "mechanism",
      "claim": "Orchestrator fences",
      "value": "permissions contents/actions read; max-ai-credits 200; only safe output dispatch-workflow max 22; 22/22 workers send review-mode output to the control repo; 19 PR workers draft: true, max: 1",
      "source": "self-care.md:6,73-76,96-100; self-care-*.md safe-outputs",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "static configuration"
    },
    {
      "id": "live-prs",
      "level": "outcome",
      "claim": "Self-care PRs in the live target",
      "value": "223",
      "source": "search/issues repo:githubnext/gh-cao is:pr label:self-care created:2026-11-11..2026-12-11",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "merge split drifts as PRs close; not shown"
    },
    {
      "id": "review-zero",
      "level": "outcome",
      "claim": "Self-care output in review targets",
      "value": "0 PRs or issues in githubnext/gh-aw-wizard; 0 in githubnext/gh-aw-workshop",
      "source": "search/issues repo:<r> self-care created:2026-11-11..2026-12-11 plus label and title variants (both public)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "absence of output, not proof of attempted crossing"
    },
    {
      "id": "worker-targets",
      "level": "activity",
      "claim": "Worker run targets",
      "value": "20,881 worker runs through 2026-12-11T20:49Z: 20,879 titled 'githubnext/gh-cao · live', 0 naming a review repo; 1 misspelled target (gh-gh-cao) stopped after pre_activation with agent skipped; 1 untitled run still queued. Snapshot total 20,808.",
      "source": "actions workflows/<worker>.lock.yml/runs display_title, all 22 workers",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T20:49Z",
      "uncertainty": "run title reflects dispatch inputs, not final writes",
      "derived_from": ".cracktro-work/raw/guardrails-targets/"
    },
    {
      "id": "failclosed",
      "level": "mechanism",
      "claim": "Failures stop before the agent",
      "value": "All 470 failed orchestrator runs classified by first failed job: pre_activation 450 (credential-rejected, api-capacity, pat-mapping-missing, credential-unavailable), conclusion 12, safe_outputs 6, agent 2",
      "source": "actions runs/<id>/jobs for every failed self-care.lock.yml run",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "uncertainty": "classification by first failed job",
      "derived_from": ".cracktro-work/raw/guardrails-jobs/"
    }
  ],
  "workflows": [
    "self-care"
  ],
  "status": "measured",
  "band": {
    "id": "results",
    "role": "Peak"
  },
  "headline": "Policy keeps the agents’ reach to one repository",
  "kicker": "Results · SelfCare guardrails · cao.json policy",
  "narrative": {
    "patterns": [
      "prevention"
    ],
    "thesis": "cao.json made one of three targets live; in a month 223 self-care PRs reached it and none reached the review repos, and 450 of 470 failed runs stopped before the agent.",
    "structure": "aristotelian",
    "techniques": [
      "extended-metaphor",
      "callback"
    ],
    "beats": [
      {
        "assertion": "One live target, two in review.",
        "evidence": [
          "modes"
        ],
        "visual": "boundary map; only the live gate is open"
      },
      {
        "assertion": "Inside: read-only, 200 credits, dispatch-only; review output returns home.",
        "evidence": [
          "fences"
        ],
        "visual": "fence list lights up"
      },
      {
        "assertion": "223 PRs in gh-cao; 0 in each review repo; 0 worker runs aimed at them.",
        "evidence": [
          "live-prs",
          "review-zero",
          "worker-targets"
        ],
        "visual": "packets cross the live gate, stop at the locked ones; tallies appear"
      },
      {
        "assertion": "450 of 470 failures stopped before the agent.",
        "evidence": [
          "failclosed"
        ],
        "visual": "admission gate locks; stacked bar"
      }
    ],
    "limits": [
      "Zero outputs show the boundary held, not that a worker tried to cross it.",
      "Runs count dispatches, not finished work.",
      "Dec 11 is a partial day."
    ]
  },
  "layout": "Boundary map with travelling packets: control zone (clock, admission, agent, dispatch) on the left; a dashed cao.json boundary with one live and two locked review gates; three target zones on the right with measured tallies.",
  "transitionIn": "Merges happen inside a boundary",
  "transitionOut": "The month in totals",
  "interaction": "Step through four beats; hover a number for its command and window; click any box for its pinned evidence.",
  "reconsider": [
    "cao.json changes self-care target modes",
    "A review target receives any self-care output",
    "A window refresh moves a figure by more than 10%"
  ],
  "visualization": {
    "takeaway": "Only the live gate is open: 223 PRs crossed it; nothing crossed the review gates; failures stop before the agent.",
    "audience": "Engineers and platform leads who know GitHub Actions but not CAO's control plane.",
    "data": "Policy modes (3 targets), 223 vs 0 vs 0 outputs, 0 of 20,808 worker runs aimed at review repos, 450/470 failures by failed job",
    "intent": [
      "flow",
      "comparison"
    ],
    "patterns": [
      "reveal",
      "contrast"
    ],
    "inventory": "results band neighbours: self-care-hand-offs (swimlane), self-care-results (animated dashboard); orchestrator slide (self-care band) uses a hub fan-out, so this map stays a boundary, not a hub"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Three-column scoreboard",
      "metaphor": "none",
      "mechanics": "Three repository columns with mode badge and output count (223 / 0 / 0), plus a failure split bar.",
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
          "small-multiples",
          "big-number"
        ],
        "composition": "panels",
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
      "name": "Gatekeeper's border",
      "metaphor": "a border post that stamps each packet live or review",
      "mechanics": "Control zone (clock, admission, agent, dispatch) sends packets across a dashed cao.json boundary; only the live gate opens; review gates bump packets back; tallies reveal 223 / 0 / 0; admission locks and the 450/470 bar appears.",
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
          "big-number",
          "stacked-bar"
        ],
        "composition": "nested",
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
      "rationale": "Beats the scoreboard: the zeros sit behind the gates that produce them, so the reader sees mechanism and outcome in one picture."
    },
    {
      "stars": 9,
      "name": "Blast-radius rings",
      "metaphor": "concentric blast-radius rings",
      "mechanics": "Rings for agent, control repo, live target, review targets; a 31-day playhead pulses output into the rings it reaches.",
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
          "custom:radial-rings",
          "unit-chart"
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
      "coherence": 3
    },
    "notes": "Self review on light/dark captures of all 4 beats. Coherence against band.role Peak: follows hand-offs (merges happen inside a boundary), precedes results (the month in totals).",
    "tests": {
      "removal": "Without the gatekeeper framing the slide is still policy modes → fences → 223 vs 0 vs 0 → 450/470; story holds. Pass.",
      "substitution": "Target modes, counts and the failure split are specific to SelfCare's cao.json; would not transfer. Pass.",
      "causality": "Claims only that no output reached review repos while policy kept them in review, and that failures stopped before the agent; it does not claim blocked attempts. Pass.",
      "diversity": "Band neighbours: hand-offs (swimlane), results (animated dashboard); this is the band's only boundary map. Pass.",
      "encoding": "Stacked bar 450:20 by length from a shared origin; counts are direct labels. Pass."
    }
  },
  "metaphor": {
    "world": "a border post that stamps each packet live or review",
    "mapping": [
      {
        "source": "home territory",
        "target": "control repo githubnext/gh-cao"
      },
      {
        "source": "border line",
        "target": "cao.json self-care target modes"
      },
      {
        "source": "open gate",
        "target": "live target githubnext/gh-cao"
      },
      {
        "source": "locked gates",
        "target": "review targets gh-aw-wizard, gh-aw-workshop"
      },
      {
        "source": "passport check at home",
        "target": "pre-activation admission"
      },
      {
        "source": "packets",
        "target": "dispatched worker runs"
      }
    ],
    "mechanics": [
      "revelation: boundary, then fences, then traffic, then the locked admission gate, one beat each",
      "animation: packets cross only the live gate; review-bound packets stop at their gates",
      "visualization: direct-labelled counts 223 / 0 / 0; 450:20 stacked bar",
      "evidence: every box opens its permalinked source; numbers carry their command on hover"
    ]
  }
}
```
