---
name: cracktro-refresh-cli-consistency
description: Recompute the measured data on the cracktro "1,705 runs, no PR: the CLI worker lost its linter, then its compiler, then its patch" slide and update deck/cli-consistency.js.
---

# Refresh: CLI consistency

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-cli-consistency.md` | `$REPO` | worker; one complete CLI migration within 13 allowed path globs (24 files at most), validated with baseline tests, golangci-lint and `npm run compile`, then at most one draft PR | PRs labelled `self-care:cli-consistency`; run conclusions; failure-report issues and their agent-declared reasons or missing tools |

## 1. Slide

- File `public/cracktro/deck/cli-consistency.js`, CSS prefix `.cc-`, root `section.slide.cc`, group `server`.
- `RUNS` (window total and successes at the snapshot) feeds the measured strip, footer, notes and reading.
- `GATES`: the five-step checklist pinned at `4534fb54ec7fae2d2a467b6d0692370fb93335d9`: lines 181 (baseline), 184-188 (golangci-lint, missing tooling is a blocker), 186 (`npm run compile`), 190 (`create_pull_request`), 112-126 (`max-patch-files` and `allowed-files`). `install` is lines 134-139 (pre-agent golangci-lint install).
- `SCEN`: three real dispatches: Nov 19 run 44463955368 / #21247 (linter), Dec 1 run 46598785353 / #22041 (compiler install denied), Dec 11 run 48739679998 / #22464 (patch rejected). Quoted terminal lines must stay verbatim substrings of each issue's reason or failure details.
- `SCEN` row fields: `span` and `n` (the phase dates and its report count: 12 linter Nov 13–27, 10 compiler Nov 28–Dec 9, 1 patch Dec 11), `why` (row reason), `stop` (0-based column of the furthest check the reports name) and `wall` (MISSING / DENIED / REJECTED). The ladder bar grows to `stop`; the side note on the Dec 11 row is the downloaded gh-aw v1.4.8 line in its issue.
- Limits text (step 3): 145 of 1,705 succeeded, reasons are agent-declared, L138 installs golangci-lint, no runs Dec 4–8, 18 reports give other reasons (7) or none (11). Recount these from all 41 failure-report issues.
- `pr` (#19824), `STEPS`, speaker notes "Measured:" sentence, reading tables, slides.md Summary/Captions/Steps.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run/issue creation). Snapshot 2026-12-11T19:20Z.
- Roll forward: keep a 31-day window ending on the snapshot day. Keep one dispatch per blocker phase, choosing the most recent of each kind still inside the window. If a PR opens, the heading and the peak change: rebuild the story rather than patch numbers.

## 3. Sources

- PRs: `gh pr list --label self-care:cli-consistency --state all` (all time), plus a title search for `[self-care:cli-consistency]`.
- Runs: Actions runs API for `self-care-cli-consistency.lock.yml`, fetched in date chunks (filtered queries cap at 1,000).
- Failure reports: issues whose title starts `[aw] SelfCare / CLI Consistency:` created in the window. Classify by the "Reported reason (agent-declared, unverified)" line, else the **Missing Tools** block, else **Code Push Errors**, else the title.
- Run jobs for the peak dispatch: `gh run view <id> --json jobs`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
W=2026-11-11..2026-12-11
gh pr list -R "$REPO" --state all --label self-care:cli-consistency --limit 50 \
  --json number,title,state,createdAt,mergedAt > cc-prs.json
jq 'length, (map(select(.mergedAt))|length), (map(select(.createdAt >= "2026-11-11"))|length)' cc-prs.json   # 1, 1, 0
for r in 2026-11-11..2026-11-20 2026-11-21..2026-11-30 2026-12-01..2026-12-05 2026-12-06..2026-12-11; do
  gh api --paginate "repos/$REPO/actions/workflows/self-care-cli-consistency.lock.yml/runs?created=$r&per_page=100" \
    --jq '.workflow_runs[]|select(.created_at <= "2026-12-11T19:20:00Z")|[.id,.conclusion,.created_at]|@tsv'
done > cc-runs.tsv
cut -f2 cc-runs.tsv | sort | uniq -c        # 1,705 runs, 145 success
gh api "repos/$REPO/actions/workflows/self-care-cli-consistency.lock.yml/runs?created=2026-12-04..2026-12-08&per_page=1" --jq .total_count   # 0
gh api --paginate search/issues -X GET -f per_page=100 \
  -f q='repo:'"$REPO"' is:issue in:title "[aw] SelfCare / CLI Consistency" created:'"$W" \
  --jq '.items[]' | jq -s '{items: .}' > cc-issues.json
jq '.items|length' cc-issues.json            # 41
jq -r '.items[]|.title' cc-issues.json | sed 's/.*: //' | sort | uniq -c
jq -r '.items[]|[.number,.created_at,.state,((.body|capture("unverified\\):\\*\\* `(?<r>[^`]*)`").r) // "")]|@tsv' cc-issues.json
jq -r '.items[]|select(.body|test("Missing Tools:"))|[.number,(.body|capture("Alternative \\|\\n\\| --- \\| --- \\|\\n\\| (?<t>[^|]*)\\| (?<a>[^|]*)").a)]|@tsv' cc-issues.json
gh run view 48739679998 -R "$REPO" --json jobs --jq '.jobs[]|[.name,.conclusion]|@tsv'   # safe_outputs failure
```

Baseline: 1 labelled PR all time (#19824, created 2026-10-27, merged 2026-10-29, +25/−93 in 2 files), 0 in the window. Window: 1,705 runs, 145 success; no runs 2026-12-04..08 (orchestrator credential outage). 41 failure-report issues by title: 22 reported incomplete, 8 missing required tools, 5 failed before agent, 3 no terminal safe output, 2 failed, 1 model unavailable. By reason:

- golangci-lint unavailable, Nov 13–27 (12): #20753 #20883 #21047 #21123 #21189 #21247 #21344 #21389 #21461 #21507 #21559 #21615.
- gh-aw compiler unavailable or install denied, Nov 28–Dec 9 (10): #21680 #21828 #21832 #21964 #22041 #22046 #22102 #22331 #22361 #22367.
- Patch rejected by allowed-files, Dec 11 (1): #22464 (open).
- Other (7): inventory incomplete only #20954 #22092 #22171; GitHub search blocked #21420; PostgreSQL test input #21697; empty reason #21294; Bash search denied #21965.
- No agent reason (11): before agent #20708 #21187 #21268 #21482 #22469; no terminal safe output #21174 #21288 #21445; failed #20698 #22366; model unavailable #21041.

## 5. Update steps

1. Replace `RUNS` and measured values; recount the 41 failure reports by category and update each `SCEN` row's `span`/`n`, the Limits text, heading and Summary.
2. If a scenario dispatch leaves the window, choose one of the same kind and copy its reason verbatim into the evidence `note` and the quoted terminal line.
3. Update the footer, notes, reading text and slides.md Captions/Steps.
4. Speaker notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i`.
5. Re-pin workflow evidence with `refresh/evidence.md` if the workflow file moved; recheck that lines 181, 184-188, 186, 190 and 112-126 still state the checklist and line 138 still installs golangci-lint.

## 6. Validation

```sh
node --check public/cracktro/deck/cli-consistency.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" cli-consistency
node .agents/skills/cracktro/verify/shoot.mjs "$URL" cli-consistency --out "$TMPDIR/cc"
```

## 7. Pitfalls

- Runs are dispatches every 20 minutes, not work; never present run counts as output.
- Reasons are agent-declared and unverified; say so. Classification is by reason text, missing-tools block and code-push errors.
- The pre-agent step installs golangci-lint v2.14.0, yet 12 reports say it was unavailable: do not claim a cause.
- The Dec 11 rejected paths appear to match `internal/cli/**/*.go` and `docs/**/*.md`; the cause of the rejection is unverified. Do not call it a bug in gh-aw.
- The blocker is not a "Go toolchain download": the reports name a missing linter and a denied gh-aw compiler install (#21680 adds a Go version mismatch for building gh-aw from source).
