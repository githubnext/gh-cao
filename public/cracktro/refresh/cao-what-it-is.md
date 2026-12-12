---
name: cracktro-refresh-cao-what-it-is
description: Recompute the measured data on the cracktro "One control repository governs agentic work across the repositories you enroll" slide and update deck/cao-what-it-is.js.
---

# Refresh: cao-what-it-is

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/cao.json` (`self-care` campaign) | `$REPO` | Hub: policy that names targets | target modes (one `live`, two `review`) |
| `.github/workflows/self-care.md` (`self-care.lock.yml`) | `$REPO` | Hub: orchestrator; review wires stop | discovery rule (live only) |
| `.github/workflows/self-care-*.md` (22 workers) | `$REPO` | Hub: workers; live wire | self-care PRs created, their state and who merged them |
| self-care PRs and issues | `githubnext/gh-aw-wizard`, `githubnext/gh-aw-workshop` | Review rows | search counts in the window |

## 1. Slide

- File `public/cracktro/deck/cao-what-it-is.js`, root `section.slide.cwi`, CSS prefix `.cwi`.
- Evidence literals pinned at `SHA`: README.md L12-16, cao.json L400-414, self-care.md L109-111,
  self-care-server-go-logging.md L101-113; `EV_PR` (pull 22456 timeline, no account names).
- Peak counts (step 4): `223` live PRs; bar widths 438 / 110 / 10 (= 175 / 44 / 4 at 2.5 units per PR);
  labels "175 merged, every one by a person" and "44 closed · 4 open"; `0` on each review row.
- Measured strip, speaker notes `When:` line, slides.md Summary, Captions and Reading.

## 2. Window & snapshot

PRs created `2026-11-11..2026-12-11`; snapshot 2026-12-11 (state at 2026-12-11T20:50Z). This is the creation
cohort, not "merged in window" (177). Roll both ends forward together and update every date string in §1.

## 3. Sources

GitHub search (`search/issues`, GraphQL `search` for state and `mergedBy.__typename`) and the sources at the pinned SHA.

## 4. Queries

```bash
. .agents/skills/cracktro/refresh/repo.sh
W="created:2026-11-11..2026-12-11"
jq '.["control-plane"].campaigns["self-care"].targets' .github/workflows/cao.json
gh api -X GET search/issues -f q="repo:$REPO is:pr label:self-care $W" --jq .total_count   # 223
gh api -X GET search/issues -f q="repo:$REPO is:issue label:self-care $W" --jq .total_count # 222 (notes only)
gh api graphql --paginate -f query='query($endCursor:String){search(query:"repo:'"$REPO"' is:pr label:self-care '"$W"'",type:ISSUE,first:100,after:$endCursor){pageInfo{hasNextPage endCursor} nodes{... on PullRequest{state mergedBy{__typename}}}}}' \
  --jq '.data.search.nodes[] | .state + " " + (.mergedBy.__typename // "-")' | sort | uniq -c
# baseline: 175 MERGED User · 44 CLOSED - · 4 OPEN -
for r in githubnext/gh-aw-wizard githubnext/gh-aw-workshop; do
  for q in "self-care" "label:self-care" "in:title self-care"; do
    echo "$r [$q] $(gh api -X GET search/issues -f q="repo:$r $q $W" --jq .total_count)"; done; done  # all 0
```

## 5. Update steps

1. Re-read cao.json; if a target is added or changes mode, redraw the rows (do not only relabel).
2. Replace `223`, the bar widths (`2.5 * n`, max ~560 units) and labels; keep "every one by a person" only if
   every merged PR's `mergedBy.__typename` is `User`.
3. Update the measured strip, speaker notes, slides.md Summary, Captions, Reading and the `## Story` values.
4. If a source changed, run `node .agents/skills/cracktro/refresh/evidence.mjs repin` and fix excerpts by hand.

## 6. Validation

```bash
S=.agents/skills/cracktro; node --check public/cracktro/deck/cao-what-it-is.js
node $S/scaffold.mjs --validate-sources && node $S/refresh/evidence.mjs
node $S/verify/overflow.mjs <deck-url> cao-what-it-is
node $S/verify/shoot.mjs <deck-url> cao-what-it-is --theme dark
node $S/story/check.mjs --deck public/cracktro --slides .github/cracktro/slides.md
```

## 7. Pitfalls

- Never mix populations: 223 = PRs created in the window; 177 = self-care PRs merged in the window.
- State drifts as the 4 open PRs resolve; re-query rather than adding.
- `mergedBy` is a `User` account; never print its login on the slide.
- Zero on review targets is absence of output, not a blocked attempt.

## Story

```json story
{
  "id": "cao-what-it-is",
  "intent": {
    "problem": "Teams run agentic workflows across many repositories with no shared view or rules about where agents may act.",
    "outcome": "A reader can restate CAO's shape: one control repository, explicitly enrolled targets, and repository rules that stay in charge.",
    "source": "inferred",
    "provenance": ["README.md:12-16", ".github/workflows/cao.json:400-414", ".github/workflows/self-care.md:109-111"],
    "mechanism": "The control repository holds cao.json, an orchestrator and 22 workers. cao.json names each target and its mode; the orchestrator selects only live targets; workers open draft PRs through declared safe outputs; each target's permissions, branch protection and human review decide what lands.",
    "beneficiaries": "Platform teams evaluating CAO; CAO maintainers and reviewers",
    "success": ["A first-time reader can restate the hub and its enrolled spokes in one sentence.", "0 self-care output on review targets"],
    "questions": ["What is CAO, physically?", "Where can it act, and who decides what lands?"],
    "evolution": [{ "when": "2026-09-01", "change": "SelfCare campaign added in #487" }]
  },
  "evidence": [
    { "id": "readme", "level": "context", "claim": "CAO operates from a control repository across explicitly enrolled repositories and does not replace permissions, branch protection or human review.", "value": "README.md L12-16", "source": "README.md:12-16 @ e1f901e0", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11", "uncertainty": "product statement" },
    { "id": "modes", "level": "mechanism", "claim": "SelfCare enrolls three targets", "value": "githubnext/gh-cao live; gh-aw-wizard, gh-aw-workshop review", "source": ".github/workflows/cao.json:400-414 @ e1f901e0", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11", "uncertainty": "policy unchanged at HEAD" },
    { "id": "live-prs", "level": "outcome", "claim": "Self-care PRs created on the live target (creation cohort)", "value": "223 = 175 merged + 44 closed + 4 open; all 175 merged by User accounts", "source": "GraphQL search repo:githubnext/gh-cao is:pr label:self-care created:2026-11-11..2026-12-11, state and mergedBy.__typename", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T20:50Z", "uncertainty": "4 open PRs will drift" },
    { "id": "review-zero", "level": "outcome", "claim": "Self-care output on review targets", "value": "0 PRs or issues on each", "source": "search/issues repo:<r> self-care created:2026-11-11..2026-12-11 plus label and title variants (both public)", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11", "uncertainty": "absence of output, not proof of an attempted crossing" }
  ],
  "workflows": ["self-care"],
  "status": "measured",
  "band": { "id": "product", "role": "Establisher" },
  "headline": "One control repository governs agentic work across the repositories you enroll",
  "kicker": "The product · what CAO is",
  "narrative": {
    "patterns": ["prevention"],
    "thesis": "CAO acts from one control repository on the repositories it enrolls, and their own rules still decide: people merged 175 of 223 SelfCare drafts; review targets got none.",
    "structure": "recognition",
    "techniques": ["metonymy", "specificity"],
    "beats": [
      { "assertion": "A control repository is the hub: policy, orchestrator, 22 workers.", "evidence": ["readme"], "visual": "hub card" },
      { "assertion": "cao.json enrolls three repositories; anything else is out of reach.", "evidence": ["modes"], "visual": "three target rows and a ghost row" },
      { "assertion": "Only the live target is dispatched to.", "evidence": ["modes"], "visual": "live wire flows; review wires stop" },
      { "assertion": "Repository rules stay in front of every target.", "evidence": ["readme"], "visual": "lock gates" },
      { "assertion": "223 drafts reached gh-cao; people merged 175; review targets got 0.", "evidence": ["live-prs", "review-zero"], "visual": "big numbers and stacked bar" }
    ],
    "limits": ["Shows one campaign, SelfCare; other campaigns are out of scope.", "Zero on review targets shows absence of output, not a blocked attempt.", "Research prototype; maturity is limited."]
  },
  "layout": "Router / hub fan-out: control repository hub on the left; wires to three enrolled targets (one live, two review) plus a ghost row with no wire; a lock gate before each target; counts on the rows at the peak.",
  "transitionIn": "The title names CAO; here is its shape.",
  "transitionOut": "Shape first, then the first thing you run.",
  "interaction": "Step through five beats; click a hub or lock node for its pinned source; hover a number for its query; one button opens a merged draft.",
  "reconsider": ["product docs or cao.json target modes change", "a review target receives self-care output", "a window refresh moves a figure by more than 10%"],
  "visualization": {
    "takeaway": "One hub, explicitly enrolled spokes, and the repository's own review still decides: 175 of 223 drafts merged by people, 0 on review targets.",
    "audience": "Platform engineers who know GitHub Actions but not CAO.",
    "data": "3 target modes; 223 / 175 / 44 / 4 creation cohort; 0 and 0 on review targets",
    "intent": ["flow"],
    "patterns": ["reveal", "overview-to-detail"],
    "inventory": "product band neighbours: scenario console, side-by-side race, transform pipeline, swimlane loop; this is the band's only hub fan-out"
  },
  "concepts": [
    { "stars": 5, "name": "Architecture box diagram", "metaphor": "none", "mechanics": "Static boxes for control repo, policy, workers and targets.",
      "scores": { "intent": 2, "mapping": 2, "evidence": 1, "surprise": 0, "comprehension": 3, "originality": 0, "feasibility": 3 },
      "visual": { "techniques": ["flow-diagram"], "composition": "single", "animation": "none", "scores": { "perception": 3, "accuracy": 2, "memorability": 1, "accessibility": 3, "originality": 0, "performance": 3 } } },
    { "stars": 7, "name": "Hub and enrolled spokes", "metaphor": "a switchboard that only patches numbers on its list", "mechanics": "Hub fans out to named targets; live wire flows, review wires stop, a ghost row has no wire; locks show repo rules; peak counts land on the rows.",
      "scores": { "intent": 3, "mapping": 3, "evidence": 3, "surprise": 2, "comprehension": 3, "originality": 2, "feasibility": 3 },
      "visual": { "techniques": ["flow-diagram", "big-number"], "composition": "single", "animation": "progressive-reveal", "scores": { "perception": 3, "accuracy": 3, "memorability": 2, "accessibility": 2, "originality": 2, "performance": 3 } },
      "selected": true, "rationale": "Shows the shape and proves it with the campaign's own outcomes in one picture; the radar needs organisation-wide data the slide does not have." },
    { "stars": 9, "name": "Live map of every repository", "metaphor": "a radar sweep over the organisation", "mechanics": "Sweep across all organisation repositories, lighting only the enrolled ones and pulsing PRs as they land over the month.",
      "scores": { "intent": 2, "mapping": 2, "evidence": 1, "surprise": 3, "comprehension": 2, "originality": 3, "feasibility": 1 },
      "visual": { "techniques": ["custom:radar", "unit-chart"], "composition": "single", "animation": "playhead", "scores": { "perception": 2, "accuracy": 1, "memorability": 3, "accessibility": 1, "originality": 3, "performance": 1 } } }
  ],
  "review": {
    "stage": "plan",
    "reviewer": "self",
    "scores": { "intent": 3, "mechanism": 3, "grounding": 3, "significance": 2, "metaphor": 2, "delight": 2, "visual": 3, "originality": 2, "honesty": 3, "coherence": 3 },
    "notes": "Self review on light and dark captures of the peak. Establisher: follows the title, precedes the dashboard scenario.",
    "tests": {
      "removal": "Without the counts the hub still explains CAO; the counts prove the gate. Pass.",
      "substitution": "Targets, modes and counts are specific to SelfCare. Pass.",
      "causality": "Claims merges were by people and review targets got no output; does not claim blocked attempts. Pass.",
      "diversity": "Only hub fan-out in the product band. Pass.",
      "encoding": "Bar lengths proportional to 175:44:4 from a shared origin; counts are direct labels. Pass."
    }
  },
  "metaphor": {
    "world": "a switchboard that only patches numbers on its list",
    "mapping": [
      { "source": "switchboard", "target": "control repository githubnext/gh-cao" },
      { "source": "the list", "target": "cao.json targets" },
      { "source": "patched line", "target": "live target, dispatched to" },
      { "source": "listed but not patched", "target": "review targets" },
      { "source": "number not on the list", "target": "any repository not in cao.json" },
      { "source": "the person who answers", "target": "repository permissions, branch protection and human review" }
    ],
    "mechanics": [
      "revelation: hub, targets, wires, locks, counts, one beat each",
      "animation: dashes flow only on the live wire",
      "visualization: direct-labelled 223 / 0 / 0 and a 175:44:4 bar",
      "evidence: hub and lock nodes open pinned sources; numbers carry their query on hover"
    ]
  }
}
```
