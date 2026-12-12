---
name: cracktro-refresh-database-architecture
description: Recompute the measured PR data on the cracktro "A one-file docs worker caught two specs contradicting each other; the fix touched 11 files" slide and update deck/database-architecture.js.
---

# Refresh: database architecture guide

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-database-architecture.md` | `$REPO` | worker; at most one draft PR per run, one file (`docs/dashboard-data-architecture.md`) | PRs by title prefix (state, times, lines, files); #21426 commits and per-file counts; runs; run-failure issues |

## 1. Slide

- File `public/cracktro/deck/database-architecture.js`, CSS prefix `.dba-`.
- `PRS`: one row per PR `[number, "merged"|"closed"|"open", openedISO, endISO, additions, deletions, changedFiles, label]`, in creation order. An open PR ends at the snapshot time.
- `C1`: #21426's first (worker) commit, 1 file +22 −12. `C2`: its second commit, one row per file `[path, additions, deletions, isSpec]`, specs first, then by lines changed.
- Derived: merged count, median hours to merge, `C2` totals, bar widths. Hard-coded: `RUNS`, `OK_RUNS`, `FAIL_ISSUES`; the guide claim and both spec quotations (frozen SHA 9edb6bb).
- Evidence: `yaml` safe-outputs L97-L109; `markdown` specs/server-ingestion.md L57-L61 and specs/dashboard-data.md L503-L507 at 9edb6bb; `pull` #21426 with `markdown` source L166-L172. Workflow at SHA e1f901e0.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days). Snapshot 2026-12-11T19:20Z.
- Population: PRs **created in the window** whose title starts `[self-care:database-architecture]` (creation cohort). Never mix with merged-in-window counts.

## 3. Sources

- PRs: `gh pr list` by title prefix with state, timestamps and line counts.
- #21426 commits: `gh api repos/$REPO/pulls/21426/commits` and `gh api repos/$REPO/commits/<sha>` for per-file counts (branch commits are not in local history).
- Spec excerpts: `git show 9edb6bbeff137ad4f9832902f67dc8f5e88bf13a:<path>` (the PR's frozen source SHA).
- Runs: Actions runs API for `self-care-database-architecture.lock.yml`.
- Run-failure issues: issue search on the `[aw] SelfCare / Database Architecture` title.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 1000 \
  --search "in:title \"[self-care:database-architecture]\" created:$W" \
  --json number,title,state,createdAt,mergedAt,closedAt,changedFiles,additions,deletions > dba.json
jq 'length, (map(.state)|group_by(.)|map("\(.[0]) \(length)"))' dba.json      # 4; MERGED 4
jq '[.[]|select(.state=="MERGED")|(((.mergedAt|fromdate)-(.createdAt|fromdate))/3600)]|sort' dba.json  # [0.27, 0.28, 9.20, 35.18]
gh api "repos/$REPO/pulls/21426/commits" --jq '.[]|"\(.sha) \(.commit.message|split("\n")[0])"'
gh api "repos/$REPO/commits/09555e3d048aa964681311edaff05114b5b88650" --jq '.files[]|"\(.filename) \(.additions) \(.deletions)"'
gh api "repos/$REPO/actions/workflows/self-care-database-architecture.lock.yml/runs?created=$W&per_page=1" --jq .total_count   # 35
gh api "repos/$REPO/actions/workflows/self-care-database-architecture.lock.yml/runs?created=$W&status=success&per_page=1" --jq .total_count  # 26
gh api -X GET search/issues -f q="repo:$REPO is:issue in:title \"[aw] SelfCare / Database Architecture\" created:$W" --jq .total_count  # 8
```

Baseline (snapshot 2026-12-11T19:20Z): 4 PRs, all merged: #20834 (+15 −3, 1 file, 0.3 h), #21426 (+101 −156, 11 files, 35.2 h), #22156 (+33 −23, 1 file, 9.2 h), #22446 (+9 −7, 1 file, 0.3 h); median 4.7 h. #21426 commit 7623c98c: docs/dashboard-data-architecture.md +22 −12; commit 09555e3d: 11 files +99 −164 (specs/server-ingestion.md +23 −26, specs/dashboard-data.md +17 −32, specs/value.md +6 −8). Squash merge a973b6b3. 35 runs, 26 successful, 8 run-failure issues.

## 5. Update steps

1. Rebuild `PRS` from the queries; the stamps and measured strip render from it.
2. If a later PR surfaces a sharper finding than #21426, re-trace the three panels around it; keep one trace per slide.
3. If the merged count, the 11-file count or the median changes, update the heading, slides.md Summary/Captions/Steps and the Story thesis. Compute the median from all merged PRs (even count: mean of the middle two).
4. Update `RUNS`, `OK_RUNS`, `FAIL_ISSUES`, `STEPS`, the reading text and the "Measured:" note sentence; notes must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin workflow evidence with `refresh/evidence.mjs` if the workflow moved; keep the spec excerpts at 9edb6bb, the SHA the PR froze.

## 6. Validation

```sh
node --check public/cracktro/deck/database-architecture.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" database-architecture
node .agents/skills/cracktro/verify/shoot.mjs "$URL" database-architecture --out "$TMPDIR/dba"
```

## 7. Pitfalls

- It was spec against spec, not spec against schema: server-ingestion.md §2 and dashboard-data.md §3.2.1 disagreed at 9edb6bb.
- The worker's commit changed one file and picked no side; the 11-file resolution was a second commit on the PR branch, beyond `max-patch-files: 1`. Never credit it to the worker and never name its author.
- The median is 4.7 h (mean of 0.28 h and 9.2 h), not 9.2 h.
- 35 runs and 8 run-failure issues are not output; most successful runs are no-ops (24 h gate or no material drift). Say 22 workers when referring to the campaign; never name accounts.

## Story

```json story
{
  "id": "database-architecture",
  "workflows": ["self-care-database-architecture"],
  "status": "measured",
  "band": { "id": "server", "role": "build" },
  "headline": "A one-file docs worker caught two specs contradicting each other; the fix touched 11 files",
  "intent": {
    "source": "frontmatter",
    "provenance": [
      "self-care-database-architecture.md:97-109 (safe-outputs; one file, this guide only)",
      "self-care-database-architecture.md:135-140 (24-h cadence, noop)",
      "self-care-database-architecture.md:146-172 (evidence review; conflicts stay explicit)",
      "self-care-database-architecture.md:236-263 (never edit specs; human review owns acceptance)"
    ],
    "problem": "A cloud-architect guide to CAO's data architecture drifts as specs and implementation change, and stale architecture docs mislead adopters.",
    "outcome": "An accurate, diagrammed data architecture guide whose claims trace to specs and code at a frozen SHA, with normative conflicts left explicit for humans.",
    "mechanism": "At most once per 24 h, a read-only agent checks the guide's claims against specs and code at a frozen SHA and proposes material corrections to that one file in a draft PR.",
    "beneficiaries": "Cloud architects and adopters reading the guide; maintainers of the data specs.",
    "success": [
      "Only material drift corrected (L182-185)",
      "Normative conflicts stay explicit, never silently reconciled (L170-172)",
      "Human review owns acceptance (L261)"
    ],
    "evolution": [],
    "guardrails": [
      "create-pull-request draft, max 1, max-patch-files 1, allowed-files docs/dashboard-data-architecture.md (L97-109)",
      "Never edit specs (L236-238)"
    ],
    "cadence": "Rolling 24 h via orchestrator; skip-if-match while its own PR is open.",
    "questions": ["Does a one-file docs worker find anything beyond typos?", "What happens when its sources disagree?"]
  },
  "evidence": [
    { "id": "e1", "level": "activity", "claim": "4 PRs opened in the window", "value": "4",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:database-architecture]\" created:2026-11-11..2026-12-11' --json number,state,createdAt,mergedAt,additions,deletions,changedFiles",
      "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z" },
    { "id": "e2", "level": "outcome", "claim": "All 4 merged; median creation-to-merge 4.7 h (0.27-35.2 h)", "value": "4/4, 4.7 h",
      "source": "same query; createdAt->mergedAt", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z", "derived_from": ["e1"] },
    { "id": "e3", "level": "mechanism", "claim": "At 9edb6bb, specs/server-ingestion.md L59-60 says the default Actions profile publishes a snapshot; specs/dashboard-data.md L506 says no Actions workflow publishes one",
      "value": "2 contradicting specs", "source": "git show 9edb6bbeff137ad4f9832902f67dc8f5e88bf13a:specs/server-ingestion.md; :specs/dashboard-data.md",
      "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z" },
    { "id": "e4", "level": "outcome", "claim": "#21426 worker commit 7623c98c qualified the guide (1 file +22 −12) and asked for human review; follow-up 09555e3d removed obsolete guidance from 11 files incl. 3 specs (+99 −164)",
      "value": "1 → 11 files", "source": "gh api repos/githubnext/gh-cao/pulls/21426/commits; gh api repos/githubnext/gh-cao/commits/09555e3d048aa964681311edaff05114b5b88650",
      "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "The follow-up exceeds the worker's one-file limit; it is a human follow-up, not worker output." },
    { "id": "e5", "level": "activity", "claim": "35 runs, 26 successful; 8 run-failure issues", "value": "35/26/8",
      "source": "gh api repos/githubnext/gh-cao/actions/workflows/self-care-database-architecture.lock.yml/runs?created=2026-11-11..2026-12-11 (and &status=success); issue search in:title \"[aw] SelfCare / Database Architecture\"",
      "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z", "uncertainty": "Most successful runs are no-ops; a run is not work." }
  ],
  "narrative": {
    "patterns": ["discovery", "irony"],
    "thesis": "A worker allowed to edit one docs file still surfaced a contradiction between two normative specs, and by flagging instead of choosing it triggered an 11-file fix it could not have made itself.",
    "structure": "recognition",
    "techniques": ["juxtaposition", "specificity"],
    "beats": [
      { "assertion": "The guide claims Actions-profile publication; the worker may change only that guide.", "evidence": ["e3"], "visual": "claim card and write-limit card" },
      { "assertion": "One spec agrees.", "evidence": ["e3"], "visual": "blue wire to server-ingestion excerpt" },
      { "assertion": "The other spec, same commit, contradicts it.", "evidence": ["e3"], "visual": "orange dashed wire, ≠ badge" },
      { "assertion": "The worker flagged the conflict and asked.", "evidence": ["e4"], "visual": "wire to the one-file commit card" },
      { "assertion": "A follow-up fixed 11 files, specs included; all 4 PRs merged, median 4.7 h.", "evidence": ["e1", "e2", "e4", "e5"], "visual": "per-file bars, PR stamps, limits line" }
    ],
    "limits": [
      "n = 4 PRs.",
      "The worker only flagged the conflict; the 11-file resolution was a follow-up commit beyond its limit.",
      "35 runs and 8 run-failure issues are not output.",
      "Creation-cohort population only."
    ]
  },
  "layout": "Trace across panels: claim and write limit → two spec excerpts with a ≠ → the PR's two commits with per-file bars; PR stamps and limits underneath",
  "interaction": "Step through the trace; evidence buttons open the safe-outputs limit, both spec excerpts at the frozen SHA, and #21426 with the prompt's conflict rule.",
  "reconsider": [
    "A window refresh moves the median by more than 10% or changes the merged count",
    "A later PR surfaces a sharper normative conflict than #21426",
    "Policy widens the worker's allowed files"
  ],
  "concepts": [
    { "stars": 5, "name": "Trace across panels", "metaphor": "none",
      "mechanics": "A wire follows the guide claim into two spec excerpts that disagree, then into the PR's worker commit and the 11-file follow-up.",
      "scores": { "intent": 3, "mapping": 3, "evidence": 3, "surprise": 3, "comprehension": 3, "originality": 2, "feasibility": 3 },
      "visual": { "techniques": ["flow-diagram", "bar-chart", "custom:trace-across-panels"], "composition": "panels", "animation": "progressive-reveal",
        "scores": { "perception": 3, "accuracy": 3, "memorability": 3, "accessibility": 2, "originality": 2, "performance": 3 } },
      "selected": true, "rationale": "Shows the scope irony directly: one-file limit on the left, 11 files on the right." },
    { "stars": 7, "name": "Spec diff split", "metaphor": "none",
      "mechanics": "The two spec paragraphs side by side as code listings, then the follow-up commit's hunks striking the obsolete sentence.",
      "scores": { "intent": 2, "mapping": 3, "evidence": 3, "surprise": 2, "comprehension": 2, "originality": 2, "feasibility": 3 },
      "visual": { "techniques": ["code-listing"], "composition": "juxtaposed", "animation": "staged-transition",
        "scores": { "perception": 2, "accuracy": 3, "memorability": 2, "accessibility": 2, "originality": 1, "performance": 3 } },
      "rationale": "Text-heavy; loses the one-file versus 11-file contrast and repeats the SOC 2 code layout." },
    { "stars": 9, "name": "PR timeline", "metaphor": "none",
      "mechanics": "Four PR bars on a month axis.",
      "scores": { "intent": 2, "mapping": 2, "evidence": 3, "surprise": 1, "comprehension": 3, "originality": 1, "feasibility": 3 },
      "visual": { "techniques": ["timeline"], "composition": "single", "animation": "progressive-reveal",
        "scores": { "perception": 2, "accuracy": 3, "memorability": 1, "accessibility": 2, "originality": 1, "performance": 3 } },
      "rationale": "Four bars hide the conflict story; repeats neighbouring PR-timeline slides." }
  ],
  "metaphor": { "world": "none", "mapping": [], "mechanics": [] },
  "review": {
    "stage": "plan", "reviewer": "self",
    "scores": { "intent": 3, "mechanism": 3, "grounding": 3, "significance": 2, "metaphor": 2, "delight": 2, "visual": 3, "originality": 2, "honesty": 3, "coherence": 3 },
    "notes": "Heading corrected from 'conflict between spec and schema': two specs contradicted each other. Dossier median 9.2 h corrected to 4.7 h.",
    "tests": {
      "removal": "No metaphor; every card quotes a real source. Pass.",
      "substitution": "Spec quotations are verbatim at the frozen SHA. Pass.",
      "causality": "Follow-up commit attributed to neither the worker nor a named person; stated on slide. Pass.",
      "diversity": "Only trace-across-panels slide in the server band. Pass.",
      "encoding": "Agreement = solid blue; contradiction = dashed orange; spec files orange in the bar list. Pass."
    }
  },
  "visualization": {
    "takeaway": "A narrowly scoped docs worker surfaced a spec-level contradiction and left the decision to humans, who fixed 11 files.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs and specs",
    "data": "4 PRs × (state, times, lines); 2 spec excerpts; 11 files × lines",
    "intent": ["flow", "comparison"],
    "patterns": ["reveal", "contrast"],
    "inventory": "server band: only slide tracing a claim across sources"
  }
}
```
