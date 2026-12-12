---
name: cracktro-refresh-server-go-logging
description: Recompute the measured PR data on the cracktro "One logging PR at a time: 58 in a month, none overlapping" slide and update deck/server-go-logging.js.
---

# Refresh: server go logging

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-server-go-logging.md` | `$REPO` | worker; opens one draft PR per run | PRs by title prefix (state, times, files); fallback issues by label; runs |

## 1. Slide

- File `public/cracktro/deck/server-go-logging.js`, CSS prefix `.sgl-`.
- `PRS`: one row per PR `[number, "M"|"C"|"O", openedH, endH, package]`; hours after the window start (00:00Z); an open PR ends at the snapshot time. Package = second and third path segments of the non-test file without `cmd/`/`internal/`.
- `CLUSTERS`: package groups for step 2 (four tiles high); small packages share "3 more". `HOT`: example PR number, also drawn as the step-3 key.
- Derived: merged/closed/open counts, median, under-2 h count, overlaps. Hard-coded: the 121 h gap bracket (`gap`) and its Dec 4–8 outage label, the 4,406/478 line totals and 24 min gap median (reading text), the #21991 key text and footer.
- Evidence: `gate` (yaml L30), `contract` (markdown L158-L164), `example` (#21991 with source yaml L101-L113), all at SHA e1f901e0.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days). Snapshot 2026-12-11T19:20Z.
- Population: PRs **created in the window** whose title starts `[self-care:server-go-logging]` (creation cohort). Never mix with merged-in-window counts (repo-wide 177 of 526).

## 3. Sources

- PRs: `gh pr list` by title prefix with state and timestamps.
- Files: GraphQL `pullRequest.files` per PR.
- Fallback issues: `gh issue list --label self-care:server-go-logging` with `stateReason`.
- Runs: Actions runs API for `self-care-server-go-logging.lock.yml`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 1000 \
  --search "in:title \"[self-care:server-go-logging]\" created:$W" \
  --json number,state,createdAt,mergedAt,closedAt,changedFiles,additions,deletions > sgl.json
jq 'length, (map(.state)|group_by(.)|map("\(.[0]) \(length)"))' sgl.json      # 58; MERGED 43, CLOSED 14, OPEN 1
jq '[.[]|.changedFiles]|unique' sgl.json                                      # [2]
for n in $(jq -r '.[].number' sgl.json); do
  printf '%s\t%s\n' "$n" "$(gh pr view "$n" -R "$REPO" --json files --jq '[.files[].path]|join(" ")')"
done > sgl-files.tsv                                                          # each: one x.go + one *_test.go, same dir
jq -r 'sort_by(.createdAt)|.[]|[.number,.createdAt,(.mergedAt//.closedAt//"")]|@tsv' sgl.json  # serial check: next createdAt >= previous end
gh issue list -R "$REPO" --state all --label self-care:server-go-logging --limit 1000 --json stateReason \
  --jq 'group_by(.stateReason)|map("\(.[0].stateReason) \(length)")'        # NOT_PLANNED 150, COMPLETED 1
gh api "repos/$REPO/actions/workflows/self-care-server-go-logging.lock.yml/runs?created=$W&per_page=1" --jq .total_count  # 1705
```

Baseline (snapshot 2026-12-11T19:20Z): 58 PRs (43 merged, 14 closed, 1 open #22459); 58/58 exactly 2 files (34 namesake tests, 24 differently named); merged +4,406/-478; median 1.59 h to merge (0.15-99.36 h), 25 of 43 under 2 h; 0 overlaps, gaps 12 min / 24 min median / 121 h max (Dec 3 → Dec 9); packages cao-dashboard 26, collect 8, adxtrace 8, admission 4, cao-cli-relay 4, cao-cli-quota 4, cliegress 2, adxingest 1, cao-webhook-gateway 1; closed PRs all closed within 56 h; 151 labelled issues, 150 not planned; 1,705 runs.

## 5. Update steps

1. Rebuild `PRS` from the queries; re-pick `CLUSTERS` so each label fits (merge packages with one or two PRs).
2. Recompute gap brackets and the gap label; drop a bracket if its gap disappears.
3. If any PR touches more than two files or PRs overlap, the heading, lane caption, key, footer, slides.md Summary/Captions/Steps and the Story thesis must change.
4. Update the measured values, `STEPS`, reading text and the "Measured:" note sentence; notes must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin evidence with `refresh/evidence.mjs` if the workflow or PR body moved.

## 6. Validation

```sh
node --check public/cracktro/deck/server-go-logging.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" server-go-logging
node .agents/skills/cracktro/verify/shoot.mjs "$URL" server-go-logging --out "$TMPDIR/sgl"
```

## 7. Pitfalls

- 150 not-planned issues are inferred protected-file fallbacks; never count them as work.
- Runs are mostly 20-minute no-op dispatches; never present them as output or cost.
- "one source file and one test": not always the namesake test file.
- Say 22 workers when referring to the campaign; never name accounts.

## Story

```json story
{
  "id": "server-go-logging",
  "workflows": [
    "self-care-server-go-logging"
  ],
  "status": "measured",
  "band": {
    "id": "server",
    "role": "Establisher"
  },
  "headline": "One logging PR at a time: 58 in a month, none overlapping",
  "intent": {
    "source": "inferred",
    "provenance": [
      "self-care-server-go-logging.md:3-4",
      "self-care-server-go-logging.md:141-145 (authority, all-you-can-eat, one subsystem per run)",
      "self-care-server-go-logging.md:147-154 (round-robin rotation)",
      "self-care-server-go-logging.md:156-164 (change contract: logging privacy, no mocks)",
      "self-care-server-go-logging.md:166-172 (validation and output)",
      "self-care-server-go-logging.md:101-113 (safe-outputs)",
      "self-care.md:134",
      "PR #13966 (created 2026-09-25)"
    ],
    "problem": "Go server code had large functions without unit boundaries, little opt-in diagnostic logging, and tests that would need mocks to reach internal logic.",
    "outcome": "Server subsystems become clearer and directly testable, with privacy-preserving, off-by-default debug logging and real (no-mock) unit tests, one file at a time.",
    "mechanism": "Every ~20-min SelfCare tick (skip-if-match while one PR open) a read-only agent walks production server .go files in sorted round-robin order (cache-memory rotation), extracts one behaviour-preserving unit, adds <=3 cao:<package> log calls and focused tests, and opens one draft PR after vet and test pass.",
    "beneficiaries": "Go server maintainers debugging hosted/local issues; reviewers; operators enabling debug logs.",
    "success": [
      "Behaviour-preserving refactor + logger use + new tests in every PR (L164)",
      "Logs only scalar metadata; never secrets, bodies, URLs, error text (L160)",
      "No mocks, fakes or stubs (L162)",
      "go vet and go test pass (L168)",
      "Merged PRs (implicit)"
    ],
    "evolution": [
      {
        "when": "2026-09-25",
        "change": "Created (#13966); 12 commits to the source since."
      }
    ],
    "guardrails": [
      "Only create-pull-request (draft, max 1, expires 7d, protected-files fallback-to-issue); server/**/*.go; <=8 files (L101-113)",
      "<=4 prod files in one package; public APIs stable (L158)",
      "No log calls in hot loops; logging cannot change control flow (L159, L161)"
    ],
    "cadence": "Every ~20-minute orchestrator tick; skip-if-match while its own PR is open (L30, L143).",
    "questions": [
      "How much refactoring lands, and how fast is it reviewed?",
      "Are PRs consistently small and shaped as promised (prod + test)?",
      "What happens to rejected or duplicate proposals?"
    ]
  },
  "evidence": [
    {
      "id": "e1",
      "level": "activity",
      "claim": "58 draft PRs opened in the window",
      "value": "58",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:server-go-logging]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-server-go-logging.json)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Cohort = PRs created in window matched by title prefix; label:self-care:<id> search returned the identical set. "
    },
    {
      "id": "e2",
      "level": "outcome",
      "claim": "43 merged, 14 closed unmerged, 1 open",
      "value": "43/58 merged (75% of 57 decided)",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:server-go-logging]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-server-go-logging.json); gh search merged:2026-11-11..2026-12-11 also 43",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "derived_from": [
        "e1"
      ],
      "uncertainty": "Cohort = PRs created in window matched by title prefix; label:self-care:<id> search returned the identical set. "
    },
    {
      "id": "e3",
      "level": "outcome",
      "claim": "Median creation-to-merge 1.6 h (range 0.2-99.4 h)",
      "value": "1.6 h",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:server-go-logging]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-server-go-logging.json); jq median",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Merge time = createdAt->mergedAt hours over merged PRs in cohort (median). "
    },
    {
      "id": "e4",
      "level": "mechanism",
      "claim": "Every one of the 58 PRs touched exactly 2 files (one production file, one test file); merged total +4,406/-478 across 86 files",
      "value": "58/58 two-file PRs; +4406/-478",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:server-go-logging]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-server-go-logging.json) (changedFiles)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e5",
      "level": "activity",
      "claim": "151 issues labelled self-care:server-go-logging, 150 closed not-planned, 1 completed, 0 open; titles repeat (e.g. 'Extract evidence lake inventory row filtering' 9x), consistent with protected-files fallback-to-issue proposals rather than real work items",
      "value": "151 (150 not planned)",
      "source": "gh api -X GET search/issues -f q='repo:githubnext/gh-cao is:issue label:self-care:server-go-logging created:2026-11-11..2026-12-11 is:closed reason:not-planned' --jq .total_count",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Fallback cause inferred from config (L109) and issue bodies mirroring PR bodies; not verified per issue."
    },
    {
      "id": "e6",
      "level": "activity",
      "claim": "1,705 runs, 1,548 successful; 8 failure issues",
      "value": "1705/1548/8",
      "source": "gh api \"repos/githubnext/gh-cao/actions/workflows/self-care-server-go-logging.lock.yml/runs?created=2026-11-11..2026-12-11\" --jq .total_count (and &status=success); gh api -X GET search/issues -f q='repo:githubnext/gh-cao is:issue in:title \"[aw] SelfCare / Server Go Logging\" created:2026-11-11..2026-12-11' --jq .total_count",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Runs include ~20-min pre-activation/skip-if-match no-ops; a run is not work."
    },
    {
      "id": "e7",
      "level": "activity",
      "claim": "PRs were strictly sequential: each opened after the previous one merged or closed.",
      "source": "createdAt/mergedAt/closedAt per PR (gh pr list … --json createdAt,mergedAt,closedAt)",
      "value": "0 overlaps in 57 gaps; gap min 12 min, median 24 min, max 121 h (Dec 3 → Dec 9)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e8",
      "level": "activity",
      "claim": "Production file of each PR by package.",
      "source": "GraphQL pullRequest.files per PR (cached .cracktro-work/raw/server-go-logging-files.json)",
      "value": "cmd/cao-dashboard 26, internal/collect 8, internal/adxtrace 8, internal/admission 4, cmd/cao-cli-relay 4, cmd/cao-cli-quota 4, internal/cliegress 2, internal/adxingest 1, cmd/cao-webhook-gateway 1",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e9",
      "level": "outcome",
      "claim": "Example PR #21991: admission policy.go + policy_readiness_test.go, three cao:admission log calls.",
      "source": "https://github.com/githubnext/gh-cao/pull/21991",
      "value": "+160/-10, 2 files, merged 2026-11-30 after 20 min",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    }
  ],
  "narrative": {
    "patterns": [
      "accumulation",
      "discovery"
    ],
    "thesis": "The Go logging worker opened 58 pull requests strictly one at a time, none overlapping; 43 merged with a median of 1.6 hours, and each was one production file and its test although its contract allowed four.",
    "structure": "tension",
    "techniques": [
      "juxtaposition",
      "callback"
    ],
    "beats": [
      {
        "assertion": "58 PRs on one lane, none overlapping.",
        "evidence": [
          "e1",
          "e7"
        ],
        "visual": "single-lane PR timeline, neutral bars, 0 overlaps caption"
      },
      {
        "assertion": "43 merged (median 1.6 h), 14 closed, 1 open; the Dec 3-9 gap is the outage.",
        "evidence": [
          "e2",
          "e3",
          "e7"
        ],
        "visual": "bars take state; median annotation; gap bracket"
      },
      {
        "assertion": "Every PR one source file over its test, led by the dashboard command.",
        "evidence": [
          "e4",
          "e8"
        ],
        "visual": "two-cell unit tiles grouped by package"
      },
      {
        "assertion": "Four files allowed, one always sent: #21991.",
        "evidence": [
          "e9"
        ],
        "visual": "contract key with 4 slots, 1 used; highlighted bar and tile; footer"
      }
    ],
    "limits": [
      "150 fallback issues closed not planned.",
      "Log usefulness in incidents is unmeasured.",
      "Runs (1,705) are dispatches, mostly no-ops, and are not output.",
      "Creation-cohort population only; not mixed with merged-in-window counts."
    ]
  },
  "layout": "Stepped timeline and crew clusters: hero single-lane PR timeline across the width; package grid of 58 two-cell tiles below; contract key (4 allowed slots, 1 used) right; footer",
  "interaction": "hover tiles and bars for PR number, package, state and hours open; evidence buttons open skip-if-match, the change contract and PR #21991",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "A zero-output worker starts producing accepted PRs, or a producing worker stops",
    "Policy changes the worker list, cadence gate or target modes"
  ],
  "concepts": [
    {
      "stars": 5,
      "name": "Conveyor of pairs",
      "metaphor": "none",
      "mechanics": "A one-lane timeline of 58 bars proves no overlap and takes state; 58 two-cell tiles (source over test) by package below; a contract key shows 4 allowed slots, 1 used, for #21991.",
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
          "custom:pr-timeline"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Shows the shape (always 2 files), the outcome and the serial cadence with one unit per PR; user chose it."
    },
    {
      "stars": 7,
      "name": "Allowed vs used",
      "metaphor": "none",
      "mechanics": "Contract envelope of 4 production files beside 58 PRs that each used one.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 2,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "bar-chart"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Strong irony but thin on outcomes; folded into the footer."
    },
    {
      "stars": 9,
      "name": "Package heat map",
      "metaphor": "none",
      "mechanics": "Server package tree shaded by PR count.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 2,
        "originality": 2,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "treemap"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 1,
          "accessibility": 2,
          "originality": 2,
          "performance": 2
        }
      },
      "rationale": "Loses the two-file shape and cadence; kept as step 3 regrouping."
    }
  ],
  "metaphor": {
    "world": "none",
    "mapping": [],
    "mechanics": []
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
    "notes": "Heading changed from 'exactly one file and its test' to 'one source file and one test': 24 of 58 tests are not the source file's namesake. Fallback issues and runs are shown only as excluded limits.",
    "tests": {
      "removal": "No metaphor; tiles and lane read on counts alone. Pass.",
      "substitution": "Not applicable: units are this worker's real 58 PRs. Pass.",
      "causality": "Serial cadence attributed to skip-if-match (L30) as mechanism; the Dec 3-9 gap is described as coinciding with the outage, not caused by the worker. Pass.",
      "diversity": "Server band neighbours are other workers' slides; this is the only PR-shape unit chart with a timeline lane. Pass.",
      "encoding": "One tile per PR (count), state by fill and dash pattern plus legend, time by position on a shared linear axis, package by grouping with direct labels. Pass."
    }
  },
  "visualization": {
    "takeaway": "The logging worker ships one small, tested refactor at a time and most merge within two hours.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs and Go",
    "data": "58 PRs × (state, opened, closed/merged, package, 2 files); creation cohort, 31-day window",
    "intent": [
      "temporal",
      "part-to-whole"
    ],
    "patterns": [
      "accumulation",
      "reveal"
    ],
    "inventory": "server band: first slide; no other slide uses a PR timeline lane"
  }
}
```
