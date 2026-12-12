---
name: cracktro-refresh-dashboard-data-schema
description: Recompute the measured PR data on the cracktro "Schema drift caught early is a one-line fix: two of three were exactly that" slide and update deck/dashboard-data-schema.js.
---

# Refresh: dashboard data schema

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-dashboard-data-schema.md` | `$REPO` | worker; pre-agent contract capture, then at most one draft PR editing only `specs/dashboard-data.md` | PRs by title prefix (state, times, lines, edited spec lines); runs; run-failure issues |

## 1. Slide

- File `public/cracktro/deck/dashboard-data-schema.js`, CSS prefix `.dds-`.
- `PRS`: one row per PR `[number, openedISO, mergedISO, additions, deletions, specLinesAtMerge, [editedSpecLines], driftPR, driftMergedISO]`, in creation order.
- Derived: hours to merge, median, line totals, one-line count, days since the drifting code change. Hard-coded: `RUNS`, `OK_RUNS`, `FAIL_ISSUES`; the two code cards ("from [44, 45, 46]", "SchemaVersion = 20"); mark labels.
- Evidence: `yaml` contract step L115-L132 and `markdown` task L141-L146 at workflow SHA 4534fb54; `pull` #21306 and `pull` #21535 (with the spec L705 cell at merge 93ce1f55 as source).

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days). Snapshot 2026-12-11T19:20Z.
- Population: PRs **created in the window** whose title starts `[self-care:dashboard-data-schema]` (creation cohort).

## 3. Sources

- PRs: `gh pr list` by title prefix; `gh pr diff <n>` for the hunk positions (`@@ -L` headers) in `specs/dashboard-data.md`.
- Spec size at merge: `git show <mergeSHA>:specs/dashboard-data.md | wc -l`.
- Drift origin: `git log -S` on the version literal (`[44, 45, 46]` in `dashboard/site/src/data/storage/indexeddb.js`; `SchemaVersion = 20` in `server/internal/model/model.go`) → PR and merge time.
- Runs: Actions runs API for `self-care-dashboard-data-schema.lock.yml`. Run-failure issues: title `[aw] SelfCare / Dashboard Data Schema`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 1000 \
  --search "in:title \"[self-care:dashboard-data-schema]\" created:$W" \
  --json number,state,createdAt,mergedAt,additions,deletions,changedFiles,mergeCommit > dds.json
jq 'length, map(.state)' dds.json                                                  # 3; all MERGED
jq '[.[]|(((.mergedAt|fromdate)-(.createdAt|fromdate))/3600)]|sort' dds.json       # [0.16, 3.96, 9.91]
for n in $(jq -r '.[].number' dds.json); do gh pr diff "$n" -R "$REPO" | grep '^@@'; done
git show <mergeSHA>:specs/dashboard-data.md | wc -l
git log --format='%H %cI %s' -S '[44, 45, 46]' -- dashboard/site/src/data/storage/indexeddb.js | tail -1   # #19809
git log --format='%H %cI %s' -S 'SchemaVersion = 20' -- server/internal/model/model.go | tail -1          # #21067
gh api "repos/$REPO/actions/workflows/self-care-dashboard-data-schema.lock.yml/runs?created=$W&per_page=1" --jq .total_count   # 27
gh api "repos/$REPO/actions/workflows/self-care-dashboard-data-schema.lock.yml/runs?created=$W&status=success&per_page=1" --jq .total_count  # 25
gh api -X GET search/issues -f q="repo:$REPO is:issue in:title \"[aw] SelfCare / Dashboard Data Schema\" created:$W" --jq .total_count  # 2
```

Baseline (snapshot 2026-12-11T19:20Z): #20837 (+10 −10, 3 hunks at spec L43/1255/4716 of 5483, 0.16 h, 17.3 d after #19809); #21306 (+1 −1, L2299 of 5772, 3.96 h, 24.1 d after #19809); #21535 (+1 −1, L705 of 5757, 9.91 h, 9.8 d after #21067). 3/3 merged, +12 −12, median 3.96 h. 27 runs, 25 successful, 2 run-failure issues (#20838, #20603).

## 5. Update steps

1. Rebuild `PRS`; marks are positioned from `specLinesAtMerge` and `editedSpecLines`.
2. A new PR adds a mark and a fact row; keep at most four rows and drop the oldest if needed.
3. If the one-line count or merged count changes, update the heading, footer, slides.md Summary/Captions/Steps and the Story thesis.
4. If the code versions move, update the two code cards and the evidence; re-pin with `refresh/evidence.mjs`.
5. Update `RUNS`, `OK_RUNS`, `FAIL_ISSUES`, `STEPS`, reading and the "Measured:" note sentence.

## 6. Validation

```sh
node --check public/cracktro/deck/dashboard-data-schema.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" dashboard-data-schema
node .agents/skills/cracktro/verify/shoot.mjs "$URL" dashboard-data-schema --out "$TMPDIR/dds"
```

## 7. Pitfalls

- The contract step snapshots only the browser model and IndexedDB versions; the Go `SchemaVersion` is read by the agent from code, not from the contract.
- #21306 fixes the paragraph #20837 missed (its PR body says so); do not count it as independent drift.
- No runtime test ran in the agent sandbox (#20837 Vitest TLS failure; #21535 PostgreSQL conformance not run). Never claim a bug was avoided.
- 27 runs and 2 run-failure issues are not output. Say 22 workers when referring to the campaign; never name accounts.

## Story

```json story
{
  "id": "dashboard-data-schema",
  "workflows": [
    "self-care-dashboard-data-schema"
  ],
  "status": "measured",
  "band": {
    "id": "server",
    "role": "release"
  },
  "headline": "Schema drift caught early is a one-line fix: two of three were exactly that",
  "intent": {
    "source": "frontmatter",
    "provenance": [
      "self-care-dashboard-data-schema.md:3-4",
      "self-care-dashboard-data-schema.md:115-132 (pre-agent deterministic contract capture)",
      "self-care-dashboard-data-schema.md:137-146 (task)",
      "self-care-dashboard-data-schema.md:100-113 (safe-outputs)",
      "PR #6069 (2026-09-08); #20588 (2026-11-11)"
    ],
    "problem": "The normative dashboard data spec (specs/dashboard-data.md) drifts from the canonical model and storage versions in code, and a synthetic demo can be mistaken for schema evidence.",
    "outcome": "The spec's schema/version statements match the canonical model and storage definitions, corrected by minimal doc edits.",
    "mechanism": "Once per 24 h a deterministic pre-agent step dumps CANONICAL_SCHEMA_VERSION, DATABASE_VERSION, entity kinds and stores to JSON; the read-only agent compares it with the spec and opens a one-file PR only when a contradiction is evidenced.",
    "beneficiaries": "Dashboard contributors and agents reading the spec; reviewers of schema changes.",
    "success": [
      "noop unless a concrete contradiction is established (L143)",
      "Edit only affected paragraphs; one file (L144-146)",
      "Never infer schema from the synthetic Pages demo (L139, L145)"
    ],
    "evolution": [
      {
        "when": "2026-09-08",
        "change": "Created as daily dashboard data schema monitoring (#6069)."
      },
      {
        "when": "2026-11-11",
        "change": "Separated operational dashboards from the synthetic Pages demo (#20588): demo explicitly not evidence (L139)."
      }
    ],
    "guardrails": [
      "Only create-pull-request, allowed specs/dashboard-data.md, max 1 file (L100-113)",
      "Deterministic contract comparison, not sampled records (L141)"
    ],
    "cadence": "At most once per 24 h via orchestrator cadence check.",
    "questions": [
      "Does it catch real version drift, and is it accepted?",
      "How small are its corrections?"
    ]
  },
  "evidence": [
    {
      "id": "e1",
      "level": "activity",
      "claim": "3 PRs opened in the window",
      "value": "3",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:dashboard-data-schema]\" created:2026-11-11..2026-12-11'",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e2",
      "level": "outcome",
      "claim": "3 of 3 merged, +12 −12, median 3.96 h",
      "value": "3/3",
      "source": "same query (state, additions, deletions, createdAt->mergedAt)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "derived_from": [
        "e1"
      ]
    },
    {
      "id": "e3",
      "level": "mechanism",
      "claim": "#20837 added v46 to three spec paragraphs 17.3 days after #19809 shipped the [44, 45, 46] upgrade",
      "value": "+10 −10",
      "source": "https://github.com/githubnext/gh-cao/pull/20837/files",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e4",
      "level": "mechanism",
      "claim": "#21306 fixed the fourth paragraph #20837 missed (spec L2299)",
      "value": "+1 −1",
      "source": "https://github.com/githubnext/gh-cao/pull/21306",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e5",
      "level": "mechanism",
      "claim": "#21535 changed the documented Postgres canonical model 19 -> 20, 9.8 days after #21067 bumped SchemaVersion",
      "value": "+1 −1",
      "source": "https://github.com/githubnext/gh-cao/pull/21535",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "PostgreSQL conformance test not run in the agent sandbox."
    },
    {
      "id": "e6",
      "level": "activity",
      "claim": "27 runs, 25 successful; 2 run-failure issues",
      "value": "27/25/2",
      "source": "gh api repos/githubnext/gh-cao/actions/workflows/self-care-dashboard-data-schema.lock.yml/runs?created=2026-11-11..2026-12-11 (and &status=success); issue search in:title \"[aw] SelfCare / Dashboard Data Schema\"",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "A run is not work."
    }
  ],
  "narrative": {
    "patterns": [
      "prevention",
      "discovery"
    ],
    "thesis": "The data-schema worker catches version drift between code and a 5,500-line spec within days, as one-line edits that merge quickly, including a paragraph its own first fix missed.",
    "structure": "tension",
    "techniques": [
      "specificity",
      "juxtaposition"
    ],
    "beats": [
      {
        "assertion": "Code owns two version facts the spec repeats.",
        "evidence": [
          "e3",
          "e5"
        ],
        "visual": "two code cards beside a to-scale spec page"
      },
      {
        "assertion": "#20837 marks three places with v46.",
        "evidence": [
          "e3"
        ],
        "visual": "three marks"
      },
      {
        "assertion": "#21306 catches the paragraph it missed.",
        "evidence": [
          "e4"
        ],
        "visual": "boxed fourth mark"
      },
      {
        "assertion": "#21535 fixes one table cell, 19 -> 20.",
        "evidence": [
          "e5"
        ],
        "visual": "one mark near the top"
      },
      {
        "assertion": "3/3 merged, median 4 h; runs are not work; no bug claimed avoided.",
        "evidence": [
          "e1",
          "e2",
          "e6"
        ],
        "visual": "fact list, footer"
      }
    ],
    "limits": [
      "Three PRs is a small sample.",
      "No runtime test ran; an avoided bug is not claimed.",
      "27 runs and 2 run-failure issues are not counted as output.",
      "Creation-cohort population only."
    ]
  },
  "layout": "Static figure + fact list series: code cards and contract/worker nodes left, to-scale spec page with proofreading marks centre, fact list right",
  "interaction": "Step through the three PRs; evidence buttons open the contract step, the compare-then-edit task, #21306 and #21535 with the corrected spec cell.",
  "reconsider": [
    "A new PR changes the one-line count or merged count",
    "The code versions move again",
    "The workflow's allowed files or contract step change"
  ],
  "concepts": [
    {
      "stars": 5,
      "name": "Proofreading marks on a to-scale spec",
      "metaphor": "proofreading marks",
      "mechanics": "A page drawn to the spec's line count; each PR places a mark at the edited line; the missed paragraph is boxed.",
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
          "illustration",
          "custom:proofreading-marks",
          "table"
        ],
        "composition": "juxtaposed",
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
      "rationale": "Shows how small each edit is against how large the spec is; the only spatial slide in the band."
    },
    {
      "stars": 7,
      "name": "Version ledger",
      "metaphor": "none",
      "mechanics": "A grid of the spec's version statements (rows) against code values (columns); cells turn from mismatch to match as each PR merges.",
      "scores": {
        "intent": 3,
        "mapping": 2,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "heatmap"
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
      "rationale": "Clear match/mismatch, but loses how small each edit is against the spec's size."
    },
    {
      "stars": 9,
      "name": "PR timeline",
      "metaphor": "none",
      "mechanics": "Three PR bars and two code-change markers on a month axis.",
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
          "timeline"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 2,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Repeats neighbouring timeline slides; hides how small the edits are."
    }
  ],
  "metaphor": {
    "world": "proofreading marks",
    "mapping": [
      {
        "source": "proofreader's mark",
        "target": "a PR edit at one spec line"
      },
      {
        "source": "manuscript page",
        "target": "specs/dashboard-data.md drawn to its line count"
      },
      {
        "source": "reference copy",
        "target": "the contract generated from code"
      },
      {
        "source": "missed correction",
        "target": "the paragraph #20837 left at 44/45"
      }
    ],
    "mechanics": [
      "visualization: each mark's y is edited line ÷ spec length",
      "revelation: one PR's marks per step, earlier marks dimmed",
      "evidence: each PR's mark has a Show evidence button with the PR body and corrected cell"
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
      "metaphor": 3,
      "delight": 2,
      "visual": 3,
      "originality": 3,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Go SchemaVersion is not in the contract JSON; the slide says the step snapshots browser versions only.",
    "tests": {
      "removal": "Marks are real edit positions; removing the metaphor leaves a line-position plot. Pass.",
      "substitution": "Labels quote the PRs' own diffs. Pass.",
      "causality": "Drift shown as days-behind, not as a bug; stated on slide. Pass.",
      "diversity": "Only spatial slide in the server band. Pass.",
      "encoding": "Mark y = edited line / spec length; grey = earlier step; box = missed paragraph. Pass."
    }
  },
  "visualization": {
    "takeaway": "Version drift between code and the spec was caught in days as tiny edits that merged.",
    "audience": "engineering leaders and platform maintainers new to CAO",
    "data": "3 PRs × (times, lines, edited spec lines, spec size); 2 drift-origin merges",
    "intent": [
      "spatial",
      "comparison"
    ],
    "patterns": [
      "accumulation",
      "anomaly"
    ],
    "inventory": "server band: only to-scale document slide"
  }
}
```
