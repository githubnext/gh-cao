---
name: cracktro-refresh-server-soc2
description: Recompute the measured PR data on the cracktro "Three of four SOC 2 readiness fixes merged; two make server clients refuse redirects" slide and update deck/server-soc2.js.
---

# Refresh: server SOC 2 readiness

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-server-soc2.md` | `$REPO` | worker; at most one draft PR per run, evidence artifact every run | PRs by title prefix (state, times, lines, files, diffs); runs; run-failure issues |

## 1. Slide

- File `public/cracktro/deck/server-soc2.js`, CSS prefix `.ss2-`.
- `PRS`: one row per PR `[number, "merged"|"closed"|"open", openedISO, endISO, additions, deletions, changedFiles, label]`, in creation order. An open PR ends at the snapshot time.
- Derived: merged count, median hours to merge, merged line and file totals. Hard-coded: `RUNS`, `OK_RUNS`, `FAIL_ISSUES`; the three code layers (`layerA` #22333, `layerB` #21396, `layerC` #21621) and their consequence diagrams (`gA`, `gB`, `gC`); the footer's "no more than 9 production lines" (largest production hunk, #21621 +9 −1).
- Evidence: `diff` (#22333 client.go hunk), `pull` (#21396 with yaml source L91-L108), `contract` (markdown L244-L253), workflow at SHA e1f901e0.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (31 UTC days). Snapshot 2026-12-11T19:20Z.
- Population: PRs **created in the window** whose title starts `[self-care:server-soc2]` (creation cohort). Never mix with merged-in-window counts.

## 3. Sources

- PRs: `gh pr list` by title prefix with state, timestamps and line counts.
- Diffs: `gh pr diff <n>` for each merged PR; production hunk only for the code layers.
- Runs: Actions runs API for `self-care-server-soc2.lock.yml`.
- Run-failure issues: issue search on the `[aw] SelfCare / Server SOC2` title.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --limit 1000 \
  --search "in:title \"[self-care:server-soc2]\" created:$W" \
  --json number,title,state,createdAt,mergedAt,closedAt,changedFiles,additions,deletions > ss2.json
jq 'length, (map(.state)|group_by(.)|map("\(.[0]) \(length)"))' ss2.json      # 4; MERGED 3, CLOSED 1
jq '[.[]|select(.state=="MERGED")|(((.mergedAt|fromdate)-(.createdAt|fromdate))/3600)]|sort' ss2.json  # [1.33, 5.70, 58.91]
for n in $(jq -r '.[]|select(.state=="MERGED").number' ss2.json); do gh pr diff "$n" -R "$REPO" | grep -v '^+++\|^---' | grep -c '^[-+]'; done
gh api "repos/$REPO/actions/workflows/self-care-server-soc2.lock.yml/runs?created=$W&per_page=1" --jq .total_count   # 31
gh api "repos/$REPO/actions/workflows/self-care-server-soc2.lock.yml/runs?created=$W&status=success&per_page=1" --jq .total_count  # 19
gh api -X GET search/issues -f q="repo:$REPO is:issue in:title \"[aw] SelfCare / Server SOC2\" created:$W" --jq .total_count  # 12
```

Baseline (snapshot 2026-12-11T19:20Z): 4 PRs; merged #21396 (+31 −1, 58.9 h), #21621 (+57 −1, 5.7 h), #22333 (+35 −1, 1.3 h); closed #22047 (+73 −3, 28.6 h); merged total +123 −3 in 6 files; median 5.7 h. Production hunks: #22333 client.go +6 −1, #21396 marketplace.go +7 −1, #21621 marketplace.go +9 −1. 31 runs, 19 successful, 12 run-failure issues.

## 5. Update steps

1. Rebuild `PRS` from the queries; the chips render from it.
2. If a new merged PR lands, decide whether it replaces a code layer; keep at most three layers, ordered by consequence (secret-bearing first).
3. If the merged count, the redirect count (now 2 of 3) or the largest production hunk changes, update the heading, footer, slides.md Summary/Captions/Steps and the Story thesis.
4. Update `RUNS`, `OK_RUNS`, `FAIL_ISSUES`, `STEPS`, the reading text and the "Measured:" note sentence; notes must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin evidence with `refresh/evidence.mjs` if the workflow moved.

## 6. Validation

```sh
node --check public/cracktro/deck/server-soc2.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" server-soc2
node .agents/skills/cracktro/verify/shoot.mjs "$URL" server-soc2 --out "$TMPDIR/ss2"
```

## 7. Pitfalls

- Only two of the three merged fixes are redirect fixes; #21621 and the closed #22047 bound file reads. Never say "each closing a redirect path".
- #21621's body reuses finding ID DATA-11, which #22333 also claims; cite PR numbers, not finding IDs, when counting.
- Merged is not deployed and readiness is not attestation: the workflow records fixes as PROPOSED and operating effectiveness as not-assessed (L244-L253).
- 12 run-failure issues and 31 runs are not output. Say 22 workers when referring to the campaign; never name accounts.

## Story

```json story
{
  "id": "server-soc2",
  "workflows": ["self-care-server-soc2"],
  "status": "measured",
  "band": { "id": "server", "role": "build" },
  "headline": "Three of four SOC 2 readiness fixes merged; two make server clients refuse redirects",
  "intent": {
    "source": "frontmatter",
    "provenance": [
      "self-care-server-soc2.md:3-4",
      "self-care-server-soc2.md:133-146 (authority; 24-h cadence)",
      "self-care-server-soc2.md:184-228 (ranking and bounded change contract)",
      "self-care-server-soc2.md:230-283 (records, evidence, outputs)",
      "self-care-server-soc2.md:91-116 (safe-outputs incl. upload-artifact)",
      "PR #19303 (created 2026-10-21)"
    ],
    "problem": "SOC 2 readiness of the Go server is a moving target: code changes daily, and readiness records go stale or overclaim unless re-evidenced.",
    "outcome": "An evidence-driven, SHA-tied SOC 2 readiness register for the Go server, plus small verified code fixes, without asserting certification or deployed effectiveness.",
    "mechanism": "Dispatched at most once per rolling 24 h, a read-only agent reassesses findings, ranks code gaps, uploads a report artifact every run, and proposes up to three fixes plus SOC2.md/changelog updates in one draft PR.",
    "beneficiaries": "Security and compliance reviewers, server maintainers, operators preparing evidence requests.",
    "success": [
      "At most three verified fixes in one PR; zero is honest (L194-198, L281-283)",
      "Each fix reproduced before and after with a regression test (L210-213)",
      "No certification, compliance percentage or risk acceptance claims (L246-247)"
    ],
    "evolution": [{ "when": "2026-10-21", "change": "Created with SOC 2 readiness assessment and remediation tracking (#19303)." }],
    "guardrails": [
      "create-pull-request draft, max 1, protected files blocked, 12 files / 50 KiB (L91-108)",
      "No production access, secrets or live integration tests (L203-208)",
      "Fixes recorded as PROPOSED, not deployed (L249-253); human merge required (L276-277)"
    ],
    "cadence": "Rolling 24 h via orchestrator; skip-if-match while its own PR is open.",
    "questions": ["Do proposed security fixes get merged?", "What kind of findings become code fixes?"]
  },
  "evidence": [
    { "id": "e1", "level": "activity", "claim": "4 draft PRs opened in the window", "value": "4",
      "source": "gh pr list -R githubnext/gh-cao --state all --search 'in:title \"[self-care:server-soc2]\" created:2026-11-11..2026-12-11' --json number,state,createdAt,mergedAt,closedAt,additions,deletions,changedFiles",
      "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z" },
    { "id": "e2", "level": "outcome", "claim": "3 merged (+123 −3 in 6 files), 1 closed unmerged (#22047)", "value": "3/4",
      "source": "same query (state, additions, deletions, changedFiles)", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z", "derived_from": ["e1"] },
    { "id": "e3", "level": "outcome", "claim": "Median creation-to-merge 5.7 h (1.3-58.9 h)", "value": "5.7 h",
      "source": "same query; createdAt->mergedAt", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z", "derived_from": ["e2"] },
    { "id": "e4", "level": "mechanism", "claim": "#22333 routes the ADX token request through an http.Client with CheckRedirect: noRedirect; before, credential.Token used the oauth2 default client, which follows redirects with the client secret",
      "value": "client.go +6 −1, test +29", "source": "https://github.com/githubnext/gh-cao/pull/22333/files", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Token URL is a fixed Entra address with a validated tenant; no incident asserted." },
    { "id": "e5", "level": "mechanism", "claim": "#21396 replaces http.DefaultClient for the loopback marketplace adapter with a client with Proxy: nil and no redirects",
      "value": "marketplace.go +7 −1, test +24", "source": "https://github.com/githubnext/gh-cao/pull/21396/files", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z",
      "uncertainty": "Unauthenticated request; no credential exposure." },
    { "id": "e6", "level": "mechanism", "claim": "#21621 reads the CAO policy through io.LimitReader(file, maxPolicyBytes+1), 4 MiB",
      "value": "marketplace.go +9 −1, test +48", "source": "https://github.com/githubnext/gh-cao/pull/21621/files", "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z" },
    { "id": "e7", "level": "activity", "claim": "31 runs, 19 successful; 12 run-failure issues", "value": "31/19/12",
      "source": "gh api repos/githubnext/gh-cao/actions/workflows/self-care-server-soc2.lock.yml/runs?created=2026-11-11..2026-12-11 (and &status=success); issue search in:title \"[aw] SelfCare / Server SOC2\"",
      "window": "2026-11-11..2026-12-11", "snapshot": "2026-12-11T19:20Z", "uncertainty": "Failures unclassified; a run is not work." }
  ],
  "narrative": {
    "patterns": ["prevention", "transformation"],
    "thesis": "The SOC 2 readiness worker's merged fixes are small, tested and consequential: two stop server clients from following redirects, one of them on the request that carries the ADX client secret.",
    "structure": "tension",
    "techniques": ["juxtaposition", "specificity"],
    "beats": [
      { "assertion": "Before: the ADX token request would follow a redirect with the client secret.", "evidence": ["e4"], "visual": "code with old line; marching detour to elsewhere" },
      { "assertion": "After: noRedirect refuses the detour.", "evidence": ["e4"], "visual": "new lines lit; detour crossed out; secret returns" },
      { "assertion": "Same rule for the marketplace call, plus no ambient proxy.", "evidence": ["e5"], "visual": "two crossed branches" },
      { "assertion": "Policy read stops at 4 MiB + 1.", "evidence": ["e6"], "visual": "bounded read gate" },
      { "assertion": "Three of four merged, median 5.7 h; merged is not deployed.", "evidence": ["e1", "e2", "e3", "e7"], "visual": "PR chips, limits line, footer" }
    ],
    "limits": [
      "Merged is not deployed; fixes recorded as proposed, operating effectiveness not assessed, no attestation.",
      "31 runs and 12 run-failure issues are not counted as output.",
      "No incident is claimed for any fixed path.",
      "Creation-cohort population only."
    ]
  },
  "layout": "Code ↔ consequence split: diff excerpt left, request-path diagram right, swapping per PR; PR chips underneath",
  "interaction": "Step through the three merged fixes; evidence buttons open the #22333 diff, #21396 with the safe-outputs config, and the proposed-not-deployed contract.",
  "reconsider": [
    "A window refresh moves the headline figure by more than 10%",
    "A new merged fix changes the redirect count or the largest production hunk",
    "Policy changes the worker's cadence gate or target modes"
  ],
  "concepts": [
    { "stars": 5, "name": "Code ↔ consequence split", "metaphor": "none",
      "mechanics": "Diff excerpt beside a request-path diagram; the secret travels a redirect detour until the new line cuts it; layers swap per merged PR; chips summarise all four.",
      "scores": { "intent": 3, "mapping": 3, "evidence": 3, "surprise": 2, "comprehension": 3, "originality": 2, "feasibility": 3 },
      "visual": { "techniques": ["code-listing", "flow-diagram"], "composition": "juxtaposed", "animation": "staged-transition",
        "scores": { "perception": 3, "accuracy": 3, "memorability": 2, "accessibility": 2, "originality": 2, "performance": 3 } },
      "selected": true, "rationale": "Links each code line to what it prevents; the only code-to-consequence slide in the band." },
    { "stars": 7, "name": "Readiness register", "metaphor": "none",
      "mechanics": "Findings table with status transitions from SOC2.md.",
      "scores": { "intent": 2, "mapping": 2, "evidence": 2, "surprise": 1, "comprehension": 2, "originality": 1, "feasibility": 2 },
      "visual": { "techniques": ["table"], "composition": "single", "animation": "progressive-reveal",
        "scores": { "perception": 2, "accuracy": 2, "memorability": 1, "accessibility": 3, "originality": 1, "performance": 3 } },
      "rationale": "Register status is mostly evidence-needed; would invite compliance-percentage reading." },
    { "stars": 9, "name": "PR timeline", "metaphor": "none",
      "mechanics": "Four PR bars on a month axis.",
      "scores": { "intent": 2, "mapping": 2, "evidence": 3, "surprise": 1, "comprehension": 3, "originality": 1, "feasibility": 3 },
      "visual": { "techniques": ["timeline"], "composition": "single", "animation": "progressive-reveal",
        "scores": { "perception": 2, "accuracy": 3, "memorability": 1, "accessibility": 2, "originality": 1, "performance": 3 } },
      "rationale": "Four bars say little; repeats neighbouring PR-timeline slides." }
  ],
  "metaphor": { "world": "none", "mapping": [], "mechanics": [] },
  "review": {
    "stage": "slide", "reviewer": "self",
    "scores": { "intent": 3, "mechanism": 3, "grounding": 3, "significance": 2, "metaphor": 2, "delight": 2, "visual": 3, "originality": 2, "honesty": 3, "coherence": 3 },
    "notes": "Heading corrected from 'each closing a redirect path': only #22333 and #21396 are redirect fixes. Dossier limit '31 failure issues' corrected to 12 (31 is the run count).",
    "tests": {
      "removal": "No metaphor; diagram boxes name real endpoints. Pass.",
      "substitution": "Code lines are the PRs' own hunks, rewrapped and labelled. Pass.",
      "causality": "Before-state shown as capability, not incident; stated on slide. Pass.",
      "diversity": "Only code-and-consequence slide in the server band. Pass.",
      "encoding": "Path refused = crossed and greyed; path taken = solid accent; secret position by motion. Pass."
    }
  },
  "visualization": {
    "takeaway": "Small, tested fixes from the SOC 2 worker merged and stop server clients being steered elsewhere; none is a deployment or attestation.",
    "audience": "engineering leaders and platform maintainers new to CAO; comfortable with PRs and Go",
    "data": "4 PRs × (state, times, lines); three production hunks",
    "intent": ["flow", "comparison"],
    "patterns": ["contrast", "transformation"],
    "inventory": "server band: only slide pairing code with its request-path consequence"
  }
}
```
