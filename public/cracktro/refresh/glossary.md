---
name: cracktro-refresh-glossary
description: Recompute the measured data on the cracktro "26 terms joined the glossary in a month" slide and update deck/glossary.js.
---

# Refresh: glossary

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-glossary.md` | `$REPO` | worker; reads recently merged PRs and commits, then one draft PR editing only `docs/glossary.md`, or a noop | PRs labelled `self-care:glossary`; each PR's added `## ` headings and the normative/implementation sources its body cites |

## 1. Slide

- File `public/cracktro/deck/glossary.js`, CSS prefix `.gls-`.
- `PRS`: `{n, opened, merged, add}` per merged PR. `TERMS`: `{t, pr, line, def, norm, impl}` per added heading; `line` is the heading's line in `docs/glossary.md` at the pinned SHA, `def` the full definition paragraph two lines below, `norm`/`impl` the two sources the PR body cites for that term.
- Derived: `OPENED`, `CLOSED`, `ADD`, `DEL`, `MED_H` and every count in heading, `measured`, steps, notes and reading.
- Typed-in (re-check each refresh): example PR `EX` (#21081 → Adoption), retry term `RETRY` (Synthetic enterprise demo, proposed in #20713 and #21218, landed in #22335), the #21394 "revised 1 existing definition" row, the footer (1 issue closed not planned, 2 failure reports, 6 terms proposed by closed PRs, 4 never landed).
- Evidence: rule (workflow L141-148), scope (L104-116), each term (`docs/glossary.md#L{line}-L{line+2}`), each PR, closed PR #20713. All markdown/yaml permalinks use pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`.
- slides.md `#glossary` heading, Summary, Captions and Steps repeat the counts.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by PR creation). Snapshot 2026-12-11T19:07Z.
- Roll forward: move the window end to the snapshot day; re-pin the SHA to a commit containing every listed term. PRs open at snapshot are not counted as merged and add no terms.

## 3. Sources

- PRs: label `self-care:glossary`, created in the window: number, state, createdAt, mergedAt, additions, deletions, body.
- Terms: `+## ` lines in each merged PR's diff; confirm each heading exists in `docs/glossary.md` at the pinned SHA.
- Term sources: each PR body's per-term evidence (normative definition, implementation use); confirm each path exists at the SHA.
- Closed PRs: closure actor type only (never names); proposed headings from their diffs.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
SHA=e1f901e0d787aeea6f51c3172fcecb0ce17ee848
gh pr list -R "$REPO" --state all --limit 100 --search 'label:self-care:glossary created:2026-11-11..2026-12-11' \
  --json number,state,createdAt,mergedAt,additions,deletions,body > gls-prs.json
jq -r 'group_by(.state)[]|[.[0].state,length]|@tsv' gls-prs.json          # MERGED 13, CLOSED 3
jq '[.[]|select(.mergedAt)|((.mergedAt|fromdate)-(.createdAt|fromdate))/3600]|sort' gls-prs.json   # median 8.5
for n in $(jq -r '.[].number' gls-prs.json); do gh pr diff "$n" -R "$REPO" > "gls-$n.diff"; done
for n in $(jq -r '.[]|select(.mergedAt).number' gls-prs.json); do grep '^+## ' "gls-$n.diff" | sed 's/^+## //'; done > gls-terms.txt
wc -l < gls-terms.txt                                                    # 26
git show "$SHA:docs/glossary.md" > gls-at-sha.md
while read -r t; do grep -qxF "## $t" gls-at-sha.md || echo "MISSING $t"; done < gls-terms.txt
```

Baseline: 16 PRs opened, 13 merged, 3 closed (#20713, #21218, #22049), 0 open. 26 headings added across 12 merged PRs; #21394 revised "Copilot requests token broker" only. Merged PRs +105/−1 lines; hours to merge [0.2, 0.3, 1.2, 1.3, 2.7, 4.6, 8.5, 11.9, 12, 13.5, 14.1, 15.5, 59.1], median 8.5. Closed PRs proposed Container engine, Native collection, Local serving, Native inventory sync and Synthetic enterprise demo (twice); only the last is present at the SHA (#22335). docs/glossary.md has 86 headings at the SHA.

## 5. Update steps

1. Rebuild `PRS` and `TERMS` (term `line` and `def` from the file at the new SHA); derived counts follow.
2. Re-check the typed-in example, retry, revised-row and footer facts; re-pin workflow line ranges if the file moved.
3. Update slides.md heading (the term count is in it), Summary, Captions and Steps.
4. Speaker notes keep the "Measured:" sentence and must not match `/illustrative|synthetic|simulated/i` outside the term name "Synthetic enterprise demo".

## 6. Validation

```sh
node --check public/cracktro/deck/glossary.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/diagnose.mjs "$URL" scan glossary
node .agents/skills/cracktro/verify/overflow.mjs "$URL" glossary
node .agents/skills/cracktro/verify/shoot.mjs "$URL" glossary --out "$TMPDIR/gls"
```

## 7. Pitfalls

- Count terms from diff headings, not PR titles; a PR may revise rather than add.
- Sources are the ones the PR body cites; verify each path exists at the SHA, never infer one.
- A merge is a human decision, not proof readers use the term; there is no reader metric.
- Closure reasons were not read; never claim why a PR closed. Never name accounts.
- Runs are dispatches, not work; this slide counts PRs and terms only. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "glossary",
  "workflows": [
    "self-care-glossary"
  ],
  "status": "measured",
  "band": {
    "id": "docs",
    "role": "build"
  },
  "headline": "26 terms joined the glossary in a month, each cited to two sources",
  "intent": {
    "problem": "New CAO terms (Adoption, Survival gate, Run bundle…) appear in code and specs faster than anyone defines them for readers.",
    "outcome": "docs/glossary.md defines current CAO-specific terms, each backed by repository evidence.",
    "source": "prompt",
    "provenance": [
      ".github/workflows/self-care-glossary.md line 4 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "lines 104-116 (safe outputs), 141 (two-source rule), 148 (never remove for absence), 158 (material, non-duplicate)"
    ],
    "beneficiaries": "New readers, contributors and agents learning CAO vocabulary",
    "mechanism": "SelfCare dispatches the worker; it reads recent merged PRs and commits, admits a term only with a normative definition plus an implementation use or two independent uses, edits only docs/glossary.md and opens one draft PR, or noops.",
    "success": [
      "A reader sees that each added term is traceable to a spec and the code that uses it, and that some proposals were rejected."
    ],
    "questions": [
      "Where does a new reader look terms up?",
      "What stops it inventing vocabulary?",
      "What does one term look like?",
      "Does it always get it right?"
    ],
    "evolution": [
      {
        "when": "2026-11-17",
        "change": "#21081 adds five Value terms"
      },
      {
        "when": "2026-12-09",
        "change": "#22335 lands Synthetic enterprise demo on its third proposal"
      }
    ]
  },
  "evidence": [
    {
      "id": "gls-rule",
      "level": "mechanism",
      "claim": "A term needs a normative definition plus an implementation use, or two independent uses; PR text alone never counts.",
      "source": ".github/workflows/self-care-glossary.md:141",
      "value": "two-source rule",
      "window": "static at pinned SHA",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "gls-prs",
      "level": "outcome",
      "claim": "Glossary PRs opened and merged.",
      "source": "gh pr list, label self-care:glossary",
      "value": "16 opened, 13 merged, 3 closed; median 8.5 h; +105/−1",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "gls-terms",
      "level": "outcome",
      "claim": "Headings added by merged PRs, all present at the pinned SHA, each with two cited sources.",
      "source": "PR diffs; docs/glossary.md at e1f901e0d787aeea6f51c3172fcecb0ce17ee848; PR bodies",
      "value": "26 terms, 36 cited paths all present",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "gls-closed",
      "level": "outcome",
      "claim": "Closed PRs and the terms they proposed.",
      "source": "gh pr diff 20713 21218 22049; issue events",
      "value": "6 proposed, 1 later landed (#22335), 4 absent",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z",
      "attribution": "Closure reasons not read"
    }
  ],
  "narrative": {
    "patterns": [
      "accumulation",
      "discovery"
    ],
    "thesis": "A glossary worker that demands two sources per term grows the vocabulary steadily and every term stays traceable.",
    "structure": "aristotelian",
    "techniques": [
      "specificity",
      "juxtaposition"
    ],
    "beats": [
      {
        "assertion": "The rule: two sources or no term.",
        "evidence": [
          "gls-rule"
        ],
        "visual": "rule strip and empty source slots"
      },
      {
        "assertion": "26 terms from 13 merged PRs.",
        "evidence": [
          "gls-prs",
          "gls-terms"
        ],
        "visual": "term chips by merge date"
      },
      {
        "assertion": "Adoption cites its spec and its Go file.",
        "evidence": [
          "gls-terms"
        ],
        "visual": "term card with filled slots"
      },
      {
        "assertion": "Some proposals failed; one took three tries.",
        "evidence": [
          "gls-closed"
        ],
        "visual": "retry note and limits footer"
      }
    ],
    "limits": [
      "Closure reasons not read.",
      "No reader or agent usage metric.",
      "A merge is a human decision, not proof of value."
    ]
  },
  "layout": "Clickable explorer: rule strip across the top; term chips by merge date on the left; a term card with two source slots on the right; limits footer.",
  "interaction": "Click or arrow through any term to open its card; evidence buttons open the rule, scope, each term's lines at the pinned SHA, each PR and closed #20713.",
  "reconsider": [
    "A glossary PR merges that removes or rewrites a listed term",
    "The two-source rule or allowed-files scope changes",
    "A window refresh moves the term count by more than 20%"
  ],
  "visualization": {
    "takeaway": "26 traceable terms in a month, each tied to a spec and a code use.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "16 PRs with open/merge times; 26 added headings with definitions and cited sources; measured",
    "intent": [
      "part-to-whole",
      "temporal"
    ],
    "patterns": [
      "overview-to-detail",
      "accumulation"
    ],
    "inventory": "the only clickable explorer in the docs band; neighbours use pipeline timelines and issue chains"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Two-slot term card",
      "metaphor": "none",
      "mechanics": "Rule strip states the two-source test; 26 term chips by merge date; clicking a term fills a card whose two slots name the spec and the code the PR cited.",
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
          "timeline",
          "table"
        ],
        "composition": "panels",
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
      "rationale": "Every chip is a real heading at the pinned SHA and the card makes the rule checkable per term."
    },
    {
      "stars": 7,
      "name": "Dictionary page",
      "metaphor": "a printed dictionary column",
      "mechanics": "Terms set as dictionary entries with etymology lines naming the PR and its sources.",
      "scores": {
        "intent": 3,
        "mapping": 2,
        "evidence": 2,
        "surprise": 2,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "table"
        ],
        "composition": "single",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Charming but 26 entries cannot fit legibly; hides the merge timeline."
    },
    {
      "stars": 9,
      "name": "Term count bar chart",
      "metaphor": "none",
      "mechanics": "Bar per merged PR with terms added and a big-number 26.",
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
          "bar-chart",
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
      "rationale": "True but says nothing about the two-source rule."
    }
  ],
  "metaphor": {
    "world": "none",
    "mapping": [],
    "mechanics": [
      "visualization: one chip per added term, one row per merged PR",
      "interaction: a chip fills the two source slots",
      "evidence: each term links to its lines at the pinned SHA and its PR"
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
    "notes": "Clickable explorer with every term traceable; limits (closed PRs, no reader metric, reasons not read) stated in footer.",
    "tests": {
      "removal": "No metaphor to remove; chips and card read alone. Pass.",
      "substitution": "Specific to the glossary rule and its 26 terms. Pass.",
      "causality": "Claims only what PRs added and cited; closure reasons not claimed. Pass.",
      "diversity": "Only clickable explorer in the docs band. Pass.",
      "encoding": "Chips direct-labelled by term, rows by date and PR; selection uses outline and a marker, not colour alone. Pass."
    }
  }
}
```
