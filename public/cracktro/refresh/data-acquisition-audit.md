---
name: cracktro-refresh-data-acquisition-audit
description: Recompute the measured run and PR data on the cracktro "All twenty-eight audit runs went green; thirteen changed the inventory" slide and update deck/data-acquisition-audit.js.
---

# Refresh: data acquisition audit

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-data-acquisition-audit.md` | `$REPO` | worker; at most one draft refresh PR per run | runs and per-run job conclusions; PRs by title prefix (state, times, files, lines) |

## 1. Slide

- File `public/cracktro/deck/data-acquisition-audit.js`, CSS prefix `.dac-`.
- `RUNS`: one row per run `[startedH, "A"|"S"]`, hours after 2026-11-11T00:00Z; `S` = activation and agent jobs skipped.
- `PRS`: one row per PR `[number, "M"|"C", openedH, endH, additions, deletions, what]`; `what` is a short phrase from the title.
- Derived in code: run kinds (P = a PR opened within 1 h of the run start, N = agent ran without a PR, S = skipped), counts, median hours to merge, median lines changed, skips inside an open PR.
- Hard-coded: `HOT` (#22392) and `BIG` (#20927) labels, the Dec 4–8 gap bracket, card, limits and footer text, KPI labels.
- Evidence: `gate` (yaml L30), `contract` (markdown L100-L102), `outputs` (yaml L86-L95), `example` (#22392), all at SHA e1f901e0.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days). Snapshot 2026-12-11T19:20Z.
- Populations: runs **created in the window**; PRs **created in the window** whose title starts `[data-acquisition-audit]` (the worker applies no labels).

## 3. Sources

- Runs: Actions runs API for `self-care-data-acquisition-audit.lock.yml`, then the jobs API per run for `activation` and `agent` conclusions.
- PRs: `gh pr list` by title prefix; files per PR with `gh pr view --json files`.
- Failure issues: issue search by the `[aw] SelfCare / Data Acquisition Audit` title.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh api "repos/$REPO/actions/workflows/self-care-data-acquisition-audit.lock.yml/runs?created=$W&per_page=100" \
  --jq '.workflow_runs[]|[.id,.created_at,.conclusion,.event]|@tsv' > dac-runs.tsv         # 28 rows, all success, workflow_dispatch
while read id t _; do
  printf '%s %s %s\n' "$id" "$t" "$(gh api "repos/$REPO/actions/runs/$id/jobs" --jq '[.jobs[]|select(.name=="activation" or .name=="agent")|.conclusion]|join(",")')"
done < dac-runs.tsv > dac-jobs.txt                                                     # 6 "skipped,skipped"
gh pr list -R "$REPO" --state all --limit 1000 --search "in:title \"[data-acquisition-audit]\" created:$W" \
  --json number,title,state,createdAt,mergedAt,closedAt,additions,deletions,changedFiles > dac.json
jq 'length, (map(.state)|group_by(.)|map("\(.[0]) \(length)"))' dac.json                # 15; CLOSED 2, MERGED 13
for n in $(jq -r '.[].number' dac.json); do gh pr view "$n" -R "$REPO" --json files --jq '[.files[].path]|join(" ")'; done | sort -u
                                                                                       # only the audit and its history
gh api -X GET search/issues -f q="repo:$REPO is:issue in:title \"[aw] SelfCare / Data Acquisition Audit\" created:$W" --jq .total_count  # 0
```

Baseline (snapshot 2026-12-11T19:20Z): 28 runs, 28 success; 15 opened a PR, 7 agent runs without a PR, 6 skipped (Nov 20, Nov 22, Nov 23, Nov 24 ×2, Dec 2), each while #21276, #21352 or #22053 was open; no runs Dec 4–8. 15 PRs: 13 merged, 2 closed (#21276, #22193, no comments); median 2.7 h to merge (0.2–84.7 h); median 14 lines changed; #20927 +67/−426; all 15 touched only `specs/data-acquisition-audit.md` and `specs/data-acquisition-audit-history.md`; 0 failure issues. Example #22392 +7/−2, merged 2026-12-10 after 1.3 h.

## 5. Update steps

1. Rebuild `RUNS` and `PRS` from the queries; keep hours relative to the window start and adjust `SPAN` and `DAYS` if the window changes.
2. Re-check the run-to-PR time match; if a PR opens more than 1 h after its run, widen the match rather than miscount a noop.
3. Move or drop the gap bracket to match real dispatch gaps.
4. If any run fails, any refresh touches other files, or merges drop well below 13, the heading, KPI tiles, footer, slides.md Summary/Captions/Steps and the Story thesis must change.
5. Update the measured values, `STEPS`, reading text and the "Measured:" note sentence; notes must not match `/illustrative|synthetic|simulated/i`.
6. Re-pin evidence with `refresh/evidence.mjs` if the workflow source or PR body moved.

## 6. Validation

```sh
node --check public/cracktro/deck/data-acquisition-audit.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" data-acquisition-audit
node .agents/skills/cracktro/verify/shoot.mjs "$URL" data-acquisition-audit --out "$TMPDIR/dac"
```

## 7. Pitfalls

- A green run is not output; 13 of 28 green runs produced no PR. Never present the run count as work.
- Skips are the skip-if-match gate working, not failures.
- Inventory completeness is not measured by any query here.
- Say 22 workers when referring to the campaign; never name accounts.

## Story

```json story
{
  "id": "data-acquisition-audit",
  "intent": {
    "source": "frontmatter",
    "provenance": [
      "self-care-data-acquisition-audit.md:3-4",
      "self-care-data-acquisition-audit.md:100-102 (authority; two allowed files)",
      "self-care-data-acquisition-audit.md:104-115 (investigation)",
      "self-care-data-acquisition-audit.md:117-129 (update rules incl. API Request Relationships diagram)",
      "self-care-data-acquisition-audit.md:86-95 (safe-outputs; title-prefix [data-acquisition-audit], no labels)",
      "self-care.md:128, 138 (24-h cadence)",
      "PR #740 (2026-09-03)"
    ],
    "problem": "CAO reads GitHub through many paths (gh aw logs, REST/GraphQL, predownloads, caches); new collectors add overlapping calls and rate-limit pressure that nobody inventories.",
    "outcome": "specs/data-acquisition-audit.md stays an accurate inventory of every GitHub read path, duplicate work and rate-limit bottleneck, with a dated refresh ledger, for maintainers and operators.",
    "mechanism": "Once per 24 h (orchestrator cadence) a read-only agent searches production JS, shell, workflows and Go callers for acquisition paths, verifies bounds/pagination/caching, and opens one draft PR updating the audit plus one ledger row only on material change.",
    "beneficiaries": "Maintainers adding collectors; operators worried about API quota; architecture reviewers.",
    "success": [
      "Update only on material change; else noop (L102, L127)",
      "Every update adds one dated ledger row (L102, L121)",
      "Mermaid API Request Relationships diagram kept in sync (L123)",
      "No speculation about runtime counts (L122)"
    ],
    "evolution": [
      {
        "when": "2026-09-03",
        "change": "Audit document created (#740); 18 commits to the worker source since."
      }
    ],
    "guardrails": [
      "Only create-pull-request, draft, max 1; allowed specs/data-acquisition-audit.md and its history (L86-95)",
      "Never changes runtime code, workflows, policy or credentials; never prints secrets (L124-125)"
    ],
    "cadence": "At most once per 24 h via orchestrator cadence check (self-care.md:138).",
    "questions": [
      "Does the audit keep up with new read paths?",
      "Are refreshes accepted and how fast?",
      "How reliably does it run?"
    ]
  },
  "evidence": [
    {
      "id": "e1",
      "level": "activity",
      "claim": "15 PRs opened in the window (title prefix [data-acquisition-audit]; worker applies no labels)",
      "value": "15",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[data-acquisition-audit]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-data-acquisition-audit.json); label search returns 0",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Title-prefix only; label count 0 by design (L86-95)."
    },
    {
      "id": "e2",
      "level": "outcome",
      "claim": "13 merged, 2 closed, 0 open; gh search merged-in-window also 13",
      "value": "13/15",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[data-acquisition-audit]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-data-acquisition-audit.json)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e3",
      "level": "outcome",
      "claim": "Median creation-to-merge 2.7 h (0.2-84.7 h)",
      "value": "2.7 h",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[data-acquisition-audit]\" created:2026-11-11..2026-12-11' --limit 1000 --json number,title,state,mergedAt,createdAt,additions,deletions,changedFiles (cached .cracktro-work/raw/title-data-acquisition-audit.json)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Merge time = createdAt->mergedAt hours over merged PRs in cohort (median). "
    },
    {
      "id": "e4",
      "level": "outcome",
      "claim": "Each refresh records a newly added read path, e.g. local webhook poller (#22392), administrator inventory sync (#21993), local marketplace adapter (#21352), Dependabot Value collector (#20610); one consolidation removed 426 lines (#20927)",
      "value": "13 merged refreshes",
      "source": "titles in .cracktro-work/raw/title-data-acquisition-audit.json",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e5",
      "level": "activity",
      "claim": "28 runs, 28 successful; 0 failure issues",
      "value": "28/28/0",
      "source": "gh api \"repos/githubnext/gh-cao/actions/workflows/self-care-data-acquisition-audit.lock.yml/runs?created=2026-11-11..2026-12-11\" --jq .total_count (and &status=success); gh api -X GET search/issues -f q='repo:githubnext/gh-cao is:issue in:title \"[aw] SelfCare / Data Acquisition Audit\" created:2026-11-11..2026-12-11' --jq .total_count",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    },
    {
      "id": "e6",
      "level": "mechanism",
      "claim": "Of 28 green runs, 15 opened a refresh PR (PR created within an hour of run start), 7 ran the agent and opened none (noop: no material change), 6 skipped activation and agent jobs",
      "value": "15 / 7 / 6",
      "source": "gh api \"repos/githubnext/gh-cao/actions/workflows/self-care-data-acquisition-audit.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100\" then per run gh api repos/githubnext/gh-cao/actions/runs/<id>/jobs --jq '.jobs[]|[.name,.conclusion]' (cached .cracktro-work/raw/dac-runs.tsv, dac-jobs.txt)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "derived_from": [
        "e1",
        "e5"
      ],
      "uncertainty": "Run-to-PR match is by time (PR createdAt within 1 h after run start); noop reason not read from each run log."
    },
    {
      "id": "e7",
      "level": "mechanism",
      "claim": "All 6 skipped runs started while a previous refresh PR was still open, matching skip-if-match (L30)",
      "value": "6/6",
      "source": "compare skipped run start times with PR createdAt..mergedAt/closedAt intervals from e1 and e6",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "derived_from": [
        "e1",
        "e6"
      ]
    },
    {
      "id": "e8",
      "level": "mechanism",
      "claim": "All 15 PRs changed only specs/data-acquisition-audit.md and specs/data-acquisition-audit-history.md; median 14 lines changed; #20927 removed 426 lines of retired Activity and SQLite claims",
      "value": "15/15 two allowed files; median 14 lines",
      "source": "gh pr view <n> -R githubnext/gh-cao --json files,additions,deletions for each PR in e1",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z",
      "derived_from": [
        "e1"
      ]
    },
    {
      "id": "e9",
      "level": "activity",
      "claim": "No runs between Dec 3 13:53Z and Dec 9 00:33Z, during the Dec 4-8 orchestrator outage",
      "value": "0 runs Dec 4-8",
      "source": "gh api \"repos/githubnext/gh-cao/actions/workflows/self-care-data-acquisition-audit.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100\" then per run gh api repos/githubnext/gh-cao/actions/runs/<id>/jobs --jq '.jobs[]|[.name,.conclusion]' (cached .cracktro-work/raw/dac-runs.tsv, dac-jobs.txt)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:20Z"
    }
  ],
  "example": {
    "pr": 22392,
    "title": "Add local webhook poller to data acquisition audit",
    "size": "+7/-2, 2 files",
    "merged": "2026-12-10",
    "what_changed": "The audit omitted the operator-run cao-webhook-gateway local poller, a real GitHub read path; the PR added it to the inventory, bottleneck table and request-relationship diagram plus a ledger row (specs/data-acquisition-audit.md, specs/data-acquisition-audit-history.md).",
    "source": "gh pr view 22392 -R githubnext/gh-cao --json title,files,body"
  },
  "gaps": [
    "Inventory completeness is not independently measured; the slide shows activity and acceptance only.",
    "Closed PRs #21276 and #22193 have no comments or recorded reason.",
    "Noop runs are classified by absence of a PR, not by reading the noop message."
  ],
  "workflows": [
    "self-care-data-acquisition-audit"
  ],
  "status": "measured",
  "band": {
    "id": "server",
    "role": "Establisher"
  },
  "headline": "All twenty-eight audit runs went green; thirteen changed the inventory",
  "kicker": "Server and data · data-acquisition audit worker",
  "narrative": {
    "patterns": [
      "irony"
    ],
    "thesis": "All 28 audit runs went green, but green is not output: 15 opened a refresh, 7 found nothing material, 6 waited behind an open refresh, and 13 small, dated refreshes merged with a median of 2.7 hours.",
    "structure": "aristotelian",
    "techniques": [
      "motif",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "28 of 28 runs succeeded.",
        "evidence": [
          "e5"
        ],
        "visual": "28 green dots pop in along a month axis"
      },
      {
        "assertion": "Green splits into 15 PRs, 7 no-change runs and 6 skips.",
        "evidence": [
          "e6"
        ],
        "visual": "dots recolor with a counted legend"
      },
      {
        "assertion": "13 of 15 refreshes merged, median 2.7 h; every skip fell inside an open refresh.",
        "evidence": [
          "e2",
          "e3",
          "e7",
          "e9"
        ],
        "visual": "PR lane on the same axis, guides from skips into open bars, Dec 4-8 gap bracket"
      },
      {
        "assertion": "Refreshes are small; one removed 426 lines of retired claims.",
        "evidence": [
          "e8",
          "e4"
        ],
        "visual": "diverging added/removed bars"
      },
      {
        "assertion": "#22392 added the local webhook poller in +7 -2, merged in 1.3 h.",
        "evidence": [
          "e4"
        ],
        "visual": "ringed bar, card and evidence drill"
      }
    ],
    "limits": [
      "Inventory accuracy and completeness are not independently verified.",
      "2 refreshes closed unmerged with no recorded reason.",
      "Run counts are not output."
    ]
  },
  "layout": "Animated dashboard: three panels on one time axis — run dots, a PR lane and diverging lines-changed bars",
  "transitionIn": "From logs to the inventory of where data comes from.",
  "transitionOut": "Data paths sit behind service boundaries; the next worker watches them.",
  "interaction": "After the stepped story, hover or click each figure to reveal its evidence command, window and snapshot.",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "Any run fails, or a refresh touches files other than the audit and its ledger",
    "Policy changes the worker cadence, skip gate or target modes"
  ],
  "concepts": [
    {
      "stars": 5,
      "name": "Green is not output",
      "metaphor": "none",
      "mechanics": "28 run dots pop in green on a month axis, then recolor into 15 PR / 7 no-change / 6 skipped; a PR lane on the same axis shows every skip inside an open refresh; diverging bars give each refresh's size; #22392 ringed.",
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
          "timeline",
          "custom:pr-timeline",
          "custom:diverging-bar"
        ],
        "composition": "dashboard",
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
      "rationale": "Turns the dossier's '28 successes' into the real question, what did green produce, and explains the skips with the gate."
    },
    {
      "stars": 7,
      "name": "Ledger growth",
      "metaphor": "none",
      "mechanics": "The refresh ledger as a growing table, one dated row per merged refresh, each naming the read path it added.",
      "scores": {
        "intent": 3,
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
          "memorability": 2,
          "accessibility": 3,
          "originality": 1,
          "performance": 3
        }
      },
      "rationale": "Accurate but text-heavy; folded into the reading table."
    },
    {
      "stars": 9,
      "name": "Read-path map",
      "metaphor": "none",
      "mechanics": "Network of CAO components and GitHub endpoints, with paths added by this month's refreshes highlighted.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 2,
        "comprehension": 2,
        "originality": 3,
        "feasibility": 1
      },
      "visual": {
        "techniques": [
          "network-graph"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 2,
          "accessibility": 1,
          "originality": 3,
          "performance": 1
        }
      },
      "rationale": "Would show the inventory, not the worker; not measured from this window's PRs alone."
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
    "notes": "Heading changed from 'Twenty-eight audit runs, twenty-eight successes, thirteen merged inventory refreshes' to 'All twenty-eight audit runs went green; thirteen changed the inventory' so the slide argues that runs are not output. Bars above 40 lines are cut with a break mark and labelled.",
    "tests": {
      "removal": "No metaphor; three panels read on counts and time alone. Pass.",
      "substitution": "Not applicable: dots and bars are this worker's 28 real runs and 15 real PRs. Pass.",
      "causality": "Skips are attributed to skip-if-match (L30) and all 6 fall inside open PR intervals; the Dec 4-8 gap is described as the orchestrator failing closed, not the worker. Noops are inferred from the absence of a PR. Pass.",
      "diversity": "Server band neighbour server-go-logging uses a unit chart with a lane; this slide adds a run-outcome dot timeline and diverging size bars. Pass.",
      "encoding": "Time by position on one shared linear axis; outcome by fill, ring and dash plus counted legend; duration by bar length; lines by bar height with marked cuts. Pass."
    }
  },
  "visualization": {
    "takeaway": "A green run only means the worker finished; the output is 13 small, dated refreshes, merged in a median 2.7 hours.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs and Actions runs",
    "data": "28 runs × (start, activation/agent conclusion); 15 PRs × (state, opened, merged/closed, +/- lines, files); creation cohort, 31-day window",
    "intent": [
      "temporal",
      "part-to-whole",
      "distribution"
    ],
    "patterns": [
      "reveal",
      "contrast"
    ],
    "inventory": "server band: the only slide that splits green runs by outcome; shares the PR-lane idea with server-go-logging"
  }
}
```
