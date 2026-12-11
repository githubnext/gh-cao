---
name: cracktro-refresh-cao-policy-review-to-live
description: Recompute the policy entries and the review-repo run count on the cracktro "Every target starts in review; live is a separate, reviewed decision" slide and update deck/cao-policy-review-to-live.js.
---

# Refresh: cao-policy-review-to-live

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/cao.json` (`self-care` campaign) | `$REPO` | SelfCare lane under the stages | target modes, `max-repositories`, `rollout-percent` |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | "0 of N" callout | run `display_title` (target · mode) |

## 1. Slide

- File `public/cracktro/deck/cao-policy-review-to-live.js`, root `section.slide.prl`, CSS prefix `.prl`.
- Inline evidence literals (pinned `href`, `first`, `lines`): README.md L105-106; docs/rollout-and-routing.md L6-8, L14-27,
  L36-38, L59-61, L71; cao.json L400-414.
- Lane chips (gh-aw-wizard review, gh-aw-workshop review, gh-cao live · max-repositories 1) and the `.prl-held` callout
  "0 of 20,808 SelfCare worker runs, Nov 11–Dec 11".
- Measured strip, speaker notes `Caveats:` line, `STEPS[3]`, reading summary, slides.md Captions and Steps.

## 2. Window & snapshot

Window `2026-11-11..2026-12-11`; snapshot 2026-12-11. Roll both ends forward together and update every date string in §1.

## 3. Sources

`cao.json` and the rollout docs at the pinned SHA, and the Actions REST API (`actions/workflows/<file>/runs`).
The worker-run scan is the same one `refresh/self-care-guardrails.md` runs; reuse its raw output when both refresh together.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
FROM=2026-11-11; TO=2026-12-11; mkdir -p .cracktro-work/raw/guardrails-targets
jq '.["control-plane"].campaigns["self-care"] | {mode, "max-repositories", "rollout-percent", targets}' .github/workflows/cao.json
for f in .github/workflows/self-care-*.lock.yml; do w=$(basename "$f")
  gh api --paginate "repos/$REPO/actions/workflows/$w/runs?created=$FROM..$TO&per_page=100" \
    --jq '.workflow_runs[]|[.id,.display_title]|@tsv' > .cracktro-work/raw/guardrails-targets/$w.txt; done
cat .cracktro-work/raw/guardrails-targets/*.txt | wc -l
cat .cracktro-work/raw/guardrails-targets/*.txt | grep -Eci "gh-aw-wizard|gh-aw-workshop"
```

`created=A..B` listings cap at 1,000 results: slice by day for any worker with more than 1,000 runs.

Baselines (snapshot 2026-12-11):

- self-care: mode `review`, max-repositories 1, rollout-percent 100; gh-cao `live`, gh-aw-wizard `review`, gh-aw-workshop `review`.
- 20,808 worker runs in the window; 0 titled with a review repository.

## 5. Update steps

1. If a review target became live or a target was added, move its chip to the right stage (do not just relabel).
2. Replace 20,808 and the 0 everywhere listed in §1; keep "aimed at", never "blocked".
3. If a source file changed, run `node .agents/skills/cracktro/refresh/evidence.mjs repin` and fix excerpts by hand.
4. Update the `## Story` evidence values and windows.

## 6. Validation

```bash
S=.agents/skills/cracktro; node --check public/cracktro/deck/cao-policy-review-to-live.js
node $S/scaffold.mjs --validate-sources && node $S/refresh/evidence.mjs
node $S/verify/overflow.mjs <deck-url> cao-policy-review-to-live
node $S/verify/shoot.mjs <deck-url> cao-policy-review-to-live --theme dark
node $S/story/check.mjs --deck public/cracktro --slides .github/cracktro/slides.md
```

## 7. Pitfalls

- Zero runs aimed at a review repo is an absence, not proof of blocked attempts.
- Say 22 workers. Run counts are dispatches, not output.
- The ladder is documented procedure; do not present it as measured promotion history.

## Story

```json story
{
  "id": "cao-policy-review-to-live",
  "workflows": [
    "self-care"
  ],
  "status": "measured",
  "band": {
    "id": "product",
    "role": "build"
  },
  "headline": "Every target starts in review; live is a separate, reviewed decision",
  "kicker": "The product \u00b7 rollout policy",
  "intent": {
    "problem": "A platform lead pointing agents at repositories fears they will write everywhere at once.",
    "outcome": "The reader can say where an agent may write (only where reviewed cao.json says live) and how a target gets there and back.",
    "mechanism": "cao.json in the control repository is the sole live-activation marker, resolved at the exact workflow SHA. Campaign mode defaults to review and max-repositories to 1; review runs for real but routes output to the private review repository. Promotion is a reviewed policy commit; workers re-resolve target policy so a dispatch cannot promote and a target cannot veto; invalid values fail closed; uncertainty sets enabled false and resumes in review.",
    "beneficiaries": "Platform and engineering leads deciding rollout; CAO contributors",
    "success": [
      "A first-time reader can restate: review first, live only by reviewed cao.json, uncertainty falls back to review."
    ],
    "questions": [
      "What happens the first time a campaign targets my repo?",
      "Who decides it goes live?",
      "What if something looks off?"
    ],
    "evolution": [
      {
        "when": "2026-12",
        "change": "Described as of e1f901e0 and the 2026-12-11 snapshot"
      }
    ],
    "provenance": "README.md:105-106; docs/rollout-and-routing.md:6-8,14-27,36-38,59-61,71; .github/workflows/cao.json:400-414",
    "source": "inferred",
    "source_lines": "docs/rollout-and-routing.md:6,14-27,59,71"
  },
  "evidence": [
    {
      "id": "policy",
      "level": "mechanism",
      "claim": "cao.json is the only live marker; start in review, promote by reviewed commit; fail closed.",
      "value": "rollout-and-routing L6-8, L14-27, L36-38, L59-61, L71; README L105-106",
      "source": "docs/rollout-and-routing.md, README.md @ e1f901e0",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "documented procedure; not a measure of promotion frequency"
    },
    {
      "id": "selfcare-modes",
      "level": "mechanism",
      "claim": "SelfCare targets in cao.json",
      "value": "githubnext/gh-cao live; gh-aw-wizard review; gh-aw-workshop review; max-repositories 1; rollout-percent 100",
      "source": ".github/workflows/cao.json:400-414 @ e1f901e0",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "policy unchanged across the window"
    },
    {
      "id": "review-held",
      "level": "activity",
      "claim": "SelfCare worker runs aimed at a review repository",
      "value": "0 of 20,808 worker runs (all 22 workers, run display_title scan)",
      "source": "Actions REST workflows/<worker>.lock.yml/runs display_title; see refresh/self-care-guardrails.md",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11",
      "uncertainty": "run titles reflect dispatch inputs, not final writes; absence of runs, not blocked attempts",
      "derived_from": ".cracktro-work/raw/guardrails-targets/"
    }
  ],
  "narrative": {
    "patterns": [
      "prevention"
    ],
    "thesis": "One reviewed policy file, cao.json, decides where agents may act: targets start in review, live needs a separate approval, and anything ambiguous fails closed.",
    "structure": "aristotelian",
    "techniques": [
      "foreshadowing",
      "callback"
    ],
    "beats": [
      {
        "assertion": "Every enrolled target starts in review: real execution, target untouched.",
        "evidence": [
          "policy"
        ],
        "visual": "token enters Review"
      },
      {
        "assertion": "Live needs a separate reviewed cao.json commit; dispatch cannot promote, target cannot veto.",
        "evidence": [
          "policy"
        ],
        "visual": "dashed gate lights"
      },
      {
        "assertion": "Limited live: one low-risk target, cap 1.",
        "evidence": [
          "policy"
        ],
        "visual": "token to Limited live"
      },
      {
        "assertion": "Scheduled live with small caps; SelfCare: gh-cao live, two in review, and 0 of 20,808 worker runs aimed at a review repo.",
        "evidence": [
          "policy",
          "selfcare-modes",
          "review-held"
        ],
        "visual": "SelfCare lane appears under the stages"
      },
      {
        "assertion": "Uncertainty: enabled false, back to review.",
        "evidence": [
          "policy"
        ],
        "visual": "amber fail-closed chute returns the token to Review"
      }
    ],
    "limits": [
      "The ladder is documented procedure; promotion frequency is not measured.",
      "Outcomes of the boundary are on self-care-guardrails."
    ]
  },
  "layout": "Transform pipeline: five stages left to right with labelled wires, a travelling token, an amber fail-closed chute under the live stages back to Review, and a SelfCare lane aligning real targets under their stages.",
  "transitionIn": "Policy decides where",
  "transitionOut": "Policy names the roles that act",
  "interaction": "Step through five beats; every stage opens its pinned source.",
  "reconsider": [
    "cao.json changes SelfCare target modes or caps",
    "rollout-and-routing.md changes the ladder"
  ],
  "visualization": {
    "takeaway": "Targets move right only through a reviewed cao.json commit; any doubt sends them back to review.",
    "audience": "Platform and engineering leads who know Actions and PRs but are new to CAO modes.",
    "data": "Five documented stages; SelfCare's three target modes and cap from cao.json; 0 of 20,808 SelfCare worker runs aimed at a review repo",
    "intent": [
      "flow"
    ],
    "patterns": [
      "reveal"
    ],
    "inventory": "product band: router hub, scenario console, strike-out, swimlane; this is the band's only transform pipeline"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Mode table",
      "metaphor": "none",
      "mechanics": "Table of modes with defaults and who may change them.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 0,
        "comprehension": 2,
        "originality": 0,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "table"
        ],
        "composition": "panels",
        "animation": "none",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 0,
          "accessibility": 3,
          "originality": 0,
          "performance": 3
        }
      }
    },
    {
      "stars": 7,
      "name": "Promotion pipeline with a fail-closed chute",
      "metaphor": "none",
      "mechanics": "A target token advances review \u2192 reviewed commit \u2192 limited \u2192 scheduled live; the chute returns it to review; SelfCare's real targets sit under their stages.",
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
          "custom:transform-pipeline"
        ],
        "composition": "single",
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
      "rationale": "Shows direction, the single gate and the way back in one picture, and grounds it in SelfCare's live policy."
    },
    {
      "stars": 9,
      "name": "Airlock",
      "metaphor": "a two-door airlock that only opens the outer door after inspection",
      "mechanics": "Target waits in the airlock (review) until a signed commit opens the outer door.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 3,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "custom:airlock"
        ],
        "composition": "nested",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 3,
          "accessibility": 2,
          "originality": 3,
          "performance": 2
        }
      }
    }
  ],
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
    "notes": "Self review on light and dark captures of the final beat.",
    "tests": {
      "removal": "Without the pipeline the claims still read review \u2192 gate \u2192 limited \u2192 scheduled \u2192 back to review. Pass.",
      "substitution": "Stages, defaults and SelfCare modes are CAO-specific and cited to pinned sources. Pass.",
      "causality": "Claims the documented procedure and current policy only; no outcome counts are claimed. Pass.",
      "diversity": "Only transform pipeline in the product band. Pass.",
      "encoding": "Left-to-right position encodes promotion order; amber only for the fail-closed path. Pass."
    }
  },
  "metaphor": {
    "world": "none"
  }
}
```
