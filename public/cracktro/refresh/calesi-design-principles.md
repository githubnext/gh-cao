---
name: cracktro-refresh-calesi-design-principles
description: Recompute the measured PR data on the cracktro "Seven of twelve contract fixes pulled the Redis adapter back in line" slide and update deck/calesi-design-principles.js.
---

# Refresh: calesi design principles

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-calesi-design-principles.md` | `$REPO` | worker; opens one draft PR per run | PRs by title prefix (state, times, files, lines); failure issues; runs |

## 1. Slide

- File `public/cracktro/deck/calesi-design-principles.js`, CSS prefix `.cdp-`.
- `PRS`: one row per PR `[number, "M"|"C"|"O", openedH, endH, adapter, additions, deletions, files]`; hours after the window start (00:00Z); an open PR ends at the snapshot. Adapter = `redis` for `server/internal/redisx`, `pg` for `server/internal/operational/postgres`, `other` otherwise (memory would be `server/internal/operational/memory`; none so far).
- `OFF_SUITE`: PRs that do not touch `server/internal/operational/conformance_test.go`. `HOT`: example PR. `RETRIES`: closed PR → same-file PR that merged, with hour labels.
- Derived: counts, median, merged line/file totals, suite count, per-adapter tallies. Hard-coded: heading ("Seven of twelve"), step-1 call results for #21324, limits card (1,704 runs, 30 failure issues), footer.
- Evidence: `outputs` (yaml L97-L112), `principle` (markdown L140), `example` (#21324 with source markdown L157), all at SHA e1f901e0.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days). Snapshot 2026-12-11T19:20Z.
- Population: PRs **created in the window** whose title starts `[self-care:calesi-design-principles]` (creation cohort). Never mix with merged-in-window counts.

## 3. Sources

- PRs: `gh pr list` by title prefix with state, timestamps and line counts.
- Files: `gh pr view --json files` per PR.
- Example body: `gh pr view 21324 --json body`.
- Runs: Actions runs API for `self-care-calesi-design-principles.lock.yml`; failure issues by title search.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 1000 \
  --search "in:title \"[self-care:calesi-design-principles]\" created:$W" \
  --json number,state,createdAt,mergedAt,closedAt,changedFiles,additions,deletions > cdp.json
jq 'length, (map(.state)|group_by(.)|map("\(.[0]) \(length)"))' cdp.json    # 12; MERGED 9, CLOSED 2, OPEN 1
for n in $(jq -r '.[].number' cdp.json); do
  printf '%s\t%s\n' "$n" "$(gh pr view "$n" -R "$REPO" --json files --jq '[.files[].path]|join(" ")')"
done > cdp-files.tsv
grep -c redisx cdp-files.tsv                                                  # 7
grep -c operational/conformance_test.go cdp-files.tsv                         # 10
gh api "repos/$REPO/actions/workflows/self-care-calesi-design-principles.lock.yml/runs?created=$W&per_page=1" --jq .total_count  # 1704
gh api -X GET search/issues -f q="repo:$REPO is:issue in:title \"[aw] SelfCare / Calesi Principles\" created:$W" --jq .total_count   # 30
```

Baseline (snapshot 2026-12-11T19:20Z): 12 PRs (9 merged, 2 closed #21103 #21206, 1 open #22470, which merged later at 2026-12-11T23:53Z); merged +755/-38 in 24 files; median 3.58 h to merge (1.04-86.11 h); Redis 7 (4 merged, 2 closed, 1 open), PostgreSQL 3 (3 merged), other 2 (#21115 repositorymemory, #20791 collect recovery; both merged), memory 0; 10 of 12 touch `server/internal/operational/conformance_test.go`; retries #21103 → #21143 (+9.2 h) and #21206 → #21324 (+4.3 h); 1,704 runs (838 successful); 30 failure issues, unclassified.

## 5. Update steps

1. Rebuild `PRS` and `OFF_SUITE` from the queries; recompute `RETRIES` (closed PR followed by a same-file PR that merged).
2. If a room exceeds 7 packets, shrink `PITCH`/`PW` or wrap to two rows; if the in-memory adapter gets a PR, give the memory room packets instead of the "no PR changed" label.
3. If Redis is no longer the majority, the heading, footer, slides.md Summary/Captions/Steps and the Story thesis must change.
4. Update the limits card counts, `STEPS`, reading text and the "Measured:" note sentence; notes must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin evidence with `refresh/evidence.mjs` if the workflow or PR body moved.

## 6. Validation

```sh
node --check public/cracktro/deck/calesi-design-principles.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" calesi-design-principles
node .agents/skills/cracktro/verify/shoot.mjs "$URL" calesi-design-principles --out "$TMPDIR/cdp"
```

## 7. Pitfalls

- Classify by changed production file, not title: titles alone gave 6 Redis PRs and missed #22470.
- Runs are mostly ~20-minute skip/no-op dispatches; never present them as output. Failure issues are unclassified.
- #21324 is defense in depth (the only caller validates); do not call it a production bug.
- Retry pairs are linked by file and timing, not by an explicit reference.
- Say 22 workers when referring to the campaign; never name accounts.

## Story

```json story
{
  "id": "calesi-design-principles",
  "workflow": ".github/workflows/self-care-calesi-design-principles.md",
  "intent": {
    "source": "frontmatter",
    "provenance": [
      "self-care-calesi-design-principles.md:3-4 (description, intent)",
      "self-care-calesi-design-principles.md:129-131 (authority, orchestrator owns dispatch)",
      "self-care-calesi-design-principles.md:133-145 (five principles)",
      "self-care-calesi-design-principles.md:147-153 (evidence and bounded selection)",
      "self-care-calesi-design-principles.md:155-169 (remediation, validation, outputs)",
      "self-care-calesi-design-principles.md:95-112 (safe-outputs)",
      "cao.json:423-426 (enabled: true)",
      "self-care.md:117",
      "PR #20113 (created 2026-11-02)"
    ],
    "problem": "Go server service boundaries drift: adapters (memory, PostgreSQL, Redis) disagree on validation and semantics, and consumers can bypass domain-owned contracts, which no single human review catches across all adapters.",
    "outcome": "Server domain contracts stay narrow and every registered adapter honours the same promised semantics, verified by shared multi-adapter conformance tests, for maintainers of the Go server.",
    "mechanism": "Dispatched by the SelfCare orchestrator every ~20 min (live on githubnext/gh-cao only; skip-if-match while its own PR is open), a read-only agent traces one service boundary against five Calesi checks, reproduces one violation, and proposes a fix with a failing-then-passing regression test as one draft PR (max 10 files, 50 KiB, server/internal/**/*.go only).",
    "beneficiaries": "Go server maintainers and reviewers; downstream dashboard/hosting consumers that rely on adapter-independent behaviour.",
    "success": [
      "One high-confidence violation per PR, with path/line evidence at a frozen SHA (L150-152)",
      "Regression test fails before and passes after; existing conformance suite exercises each real adapter (L157)",
      "gofmt, go vet, golangci-lint, race tests pass; failed or skipped checks block the PR (L161)",
      "No duplicate of open or rejected remediation (L149, L163)",
      "Merged PRs (implicit)"
    ],
    "evolution": [
      {
        "when": "2026-11-02",
        "change": "Worker created with contributor design principles (#20113); policy entry explicitly enabled (cao.json:423-426)."
      }
    ],
    "guardrails": [
      "Read-only GitHub tools; only safe output create-pull-request (draft, max 1, expires 7d, fallback-as-issue false, protected-files blocked) (L95-112)",
      "Allowed files server/internal/**/*.go; <=4 prod + 6 test files (L112, L153)",
      "Authorized only for target githubnext/gh-cao in live mode; never discovers, dispatches, merges or deploys (L129-131)",
      "No CAP dependency or universal service object; intentional backend limitations are not defects (L135, L143)"
    ],
    "cadence": "Every ~20-minute orchestrator tick; skip-if-match while its own PR is open (L30).",
    "questions": [
      "Do its conformance fixes get merged, and how fast?",
      "What kind of boundary defects does it find (which adapters)?",
      "How often does a tick end without a PR or fail?"
    ]
  },
  "evidence": [
    {
      "id": "e1",
      "level": "activity",
      "claim": "12 draft PRs opened in the window",
      "value": "12",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:calesi-design-principles]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-calesi-design-principles.json)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Cohort = PRs created in window matched by title prefix; label:self-care:<id> search returned the identical set. "
    },
    {
      "id": "e2",
      "level": "outcome",
      "claim": "9 of 12 merged, 2 closed unmerged, 1 open",
      "value": "9/12 merged; 2 closed; 1 open (#22470)",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:calesi-design-principles]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-calesi-design-principles.json)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Small n. Cohort = PRs created in window matched by title prefix; label:self-care:<id> search returned the identical set. "
    },
    {
      "id": "e3",
      "level": "outcome",
      "claim": "Median time from PR creation to merge 3.6 h (range 1.0-86.1 h)",
      "value": "3.6 h median",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:calesi-design-principles]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-calesi-design-principles.json); jq median of (mergedAt-createdAt)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "n=9; includes draft-to-ready time. Merge time = createdAt->mergedAt hours over merged PRs in cohort (median). "
    },
    {
      "id": "e4",
      "level": "outcome",
      "claim": "Merged PRs are small: +755/-38 lines across 24 files in 9 PRs (2-3 files each)",
      "value": "+755/-38, 24 files",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:calesi-design-principles]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-calesi-design-principles.json)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e5",
      "level": "mechanism",
      "claim": "7 of 12 PRs fix the Redis operational adapter (server/internal/redisx), 3 PostgreSQL, 2 other boundaries; none change the in-memory adapter",
      "value": "Redis 7 (4 merged, 2 closed, 1 open); PostgreSQL 3/3 merged; other 2/2 merged",
      "source": "gh pr view <n> -R githubnext/gh-cao --json files for each of the 12 PRs; adapter = package of the non-test production file",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Classification by changed production file; the original dossier's 6/12 counted titles and missed #22470."
    },
    {
      "id": "e6",
      "level": "activity",
      "claim": "1,704 runs, 838 successful; 30 failure issues",
      "value": "1704 runs / 838 success / 30 failure issues",
      "source": "gh api \"repos/githubnext/gh-cao/actions/workflows/self-care-calesi-design-principles.lock.yml/runs?created=2026-11-11..2026-12-11\" --jq .total_count (and &status=success); gh api -X GET search/issues -f q='repo:githubnext/gh-cao is:issue in:title \"[aw] SelfCare / Calesi Principles\" created:2026-11-11..2026-12-11' --jq .total_count",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Runs include ~20-min pre-activation/skip-if-match no-ops; a run is not work. Failure issues not classified (may be report_incomplete self-reports)."
    },
    {
      "id": "e7",
      "level": "mechanism",
      "claim": "10 of 12 PRs extend server/internal/operational/conformance_test.go, the shared suite run against memory, PostgreSQL and Redis",
      "value": "10/12",
      "source": "gh pr view <n> -R githubnext/gh-cao --json files; exceptions #21115 (repositorymemory) and #20791 (collect recovery)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e8",
      "level": "outcome",
      "claim": "Both closed PRs were Redis and each was followed by a same-file PR that merged: #21103 -> #21143 (+9.2 h), #21206 -> #21324 (+4.3 h)",
      "value": "2/2 retried and merged",
      "source": "createdAt/closedAt and files of #21103, #21143, #21206, #21324",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Same file and timing, not an explicit link in the PR bodies."
    }
  ],
  "example": {
    "pr": 21324,
    "title": "Align Redis TransferOwners validation with memory and PostgreSQL adapters",
    "size": "+97/-3, 3 files",
    "merged": "2026-11-20",
    "what_changed": "With installation 0 or -3, Redis CollectionMetadata.TransferOwners wrote owners and returned success while memory and PostgreSQL returned ErrInvalid, and it double-counted duplicate repositories; TestAdapters/redis/transfer-owners-validation-and-duplicates failed on the baseline and passed after the fix (server/internal/redisx/operational.go, server/internal/operational/conformance_test.go, server/cmd/cao-dashboard/audit_delivery_test.go). Defense in depth: the only production caller already validates the installation ID.",
    "source": "gh pr view 21324 -R githubnext/gh-cao --json title,files,body,additions,deletions",
    "opened_to_merged": "3.3 h"
  },
  "gaps": [
    "Failure issues not classified by cause.",
    "No gh aw logs/adoption/value data collected (AIC cost, delivery vs adoption).",
    "#22470 was open at the snapshot and merged at 2026-12-11T23:53Z; the slide keeps snapshot values."
  ],
  "workflows": [
    "self-care-calesi-design-principles"
  ],
  "status": "measured",
  "band": {
    "id": "server",
    "role": "build"
  },
  "headline": "Seven of twelve contract fixes pulled the Redis adapter back in line",
  "kicker": "self-care-calesi-design-principles",
  "narrative": {
    "patterns": [
      "discovery"
    ],
    "thesis": "The Calesi worker opened 12 draft PRs and 9 merged (+755/-38 in 24 files, median 3.6 h); 7 fixed the Redis adapter where it diverged from memory and PostgreSQL, and 10 of 12 extended the one shared conformance test.",
    "structure": "parallel",
    "techniques": [
      "specificity",
      "extended-metaphor"
    ],
    "beats": [
      {
        "assertion": "One contract, three real adapters behind it.",
        "evidence": [
          "e7"
        ],
        "visual": "boundary map: consumer, contract band, three rooms"
      },
      {
        "assertion": "#21324: memory and PostgreSQL reject installation 0; Redis accepts it.",
        "evidence": [
          "e5"
        ],
        "visual": "one call travels to all three rooms, Redis lights orange"
      },
      {
        "assertion": "7 of 12 PRs land on Redis, none on memory; 10 of 12 pass through the shared test.",
        "evidence": [
          "e1",
          "e5",
          "e7"
        ],
        "visual": "12 packets travel in date order to their adapter"
      },
      {
        "assertion": "9 merged, median 3.6 h; both closed Redis PRs came back on the same file and merged.",
        "evidence": [
          "e2",
          "e3",
          "e4",
          "e8"
        ],
        "visual": "state fill and retry arcs"
      }
    ],
    "limits": [
      "1,704 runs are mostly no-ops; 30 failure issues are unclassified.",
      "A bounded pass per run is not certification.",
      "#21324 was defense in depth: the only caller already validates."
    ]
  },
  "layout": "Boundary map with travelling packets: consumer -> shared contract band (conformance_test.go) -> memory, PostgreSQL, Redis rooms plus a dashed lane for other boundaries; PR packets travel to the adapter they fixed.",
  "transitionIn": "The audit lists data paths; this worker checks the boundaries around them.",
  "transitionOut": "Boundaries hold when the tools run; the CLI worker cannot run its tools.",
  "interaction": "After the stepped story, hover or click each figure to reveal its evidence command, window and snapshot.",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "A zero-output worker starts producing accepted PRs, or a producing worker stops",
    "Policy changes the worker list, cadence gate or target modes"
  ],
  "metaphor": {
    "world": "a building with one checkpoint and three rooms",
    "mapping": [
      {
        "source": "checkpoint",
        "target": "shared conformance test on the operational contract"
      },
      {
        "source": "rooms",
        "target": "memory, PostgreSQL and Redis adapters"
      },
      {
        "source": "packets",
        "target": "draft PRs, one per fix"
      }
    ],
    "mechanics": [
      "composition: consumer, contract band and adapter rooms read left to right like a corridor through one checkpoint",
      "animation: one call travels through the checkpoint into every room, then PR packets travel to the room they fixed",
      "revelation: Redis's quiet yes appears beside memory's and PostgreSQL's no before any count",
      "evidence: each packet keeps its PR number; drill-down opens the workflow lines and #21324"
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
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Heading changed from 'Half ... pulled Redis behind an owned adapter': file-level classification gives 7 of 12 Redis PRs, and they align Redis with the shared contract rather than wrap it behind a new adapter. #22470 merged after the snapshot.",
    "tests": {
      "removal": "Without the rooms, counts still read from bins and labels. Pass.",
      "substitution": "Units are this worker's real 12 PRs. Pass.",
      "causality": "Redis clustering is reported, not explained; retries are linked by file and timing only. Pass.",
      "diversity": "Only boundary map in the server band. Pass.",
      "encoding": "One packet per PR, adapter by position (room), state by fill/dash plus legend, date order by travel sequence. Pass."
    }
  },
  "visualization": {
    "takeaway": "The shared conformance suite turns adapter drift into failing tests; most of the drift was in Redis.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs and Go",
    "data": "12 PRs x (state, opened, ended, adapter fixed, lines, files, conformance test touched); creation cohort",
    "intent": [
      "part-to-whole",
      "comparison"
    ],
    "patterns": [
      "reveal",
      "contrast"
    ],
    "inventory": "server band: only boundary map"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Boundary map with travelling packets",
      "metaphor": "a building with one checkpoint and three rooms",
      "mechanics": "One TransferOwners(0) call crosses the shared contract band into memory, PostgreSQL and Redis; only Redis says yes. Then 12 PR packets travel in date order to the adapter they fixed; state fill and retry arcs follow.",
      "scores": {
        "intent": 3,
        "mapping": 3,
        "evidence": 3,
        "surprise": 3,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "unit-chart",
          "custom:boundary-map"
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
      "rationale": "Shows the mechanism (shared suite vs adapters), the concentration (7 Redis, 0 memory) and outcomes with one unit per PR; matches the planned archetype.",
      "selected": true
    },
    {
      "stars": 7,
      "name": "Adapter scorecard",
      "metaphor": "none",
      "mechanics": "Three-column table memory/PostgreSQL/Redis by Calesi principle, cells filled per PR.",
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
          "table"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 1,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Accurate but static; loses the travel through one contract."
    },
    {
      "stars": 9,
      "name": "Merge timeline",
      "metaphor": "none",
      "mechanics": "12 PR bars on a 31-day axis from open to end, coloured by adapter.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 3,
        "surprise": 1,
        "comprehension": 2,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "timeline"
        ],
        "composition": "single",
        "animation": "playhead",
        "scores": {
          "perception": 2,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Shows cadence and retries well, but hides why Redis clusters; retry arcs folded into concept 1."
    }
  ]
}
```
