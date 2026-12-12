---
name: cracktro-refresh-dashboard-language-refactor
description: Recompute the view-reuse PR ledger and the per-step run stop counts on the cracktro "An investigator blamed the install step" slide and update deck/dashboard-language-refactor.js.
---

# Refresh: dashboard language refactor (view reuse)

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-dashboard-language-refactor.md` | `$REPO` | worker; runs four pre-agent steps, then may open one draft PR that reuses Dashboard Language parts | PRs by label and outcome (all time); runs in window by the first failed or cancelled agent-job step |
| `.github/workflows/cao-evolution-failures-investigator.md` | `$REPO` | investigator; files one issue per failing workflow | issue #21533 verdict, cited runs |

## 1. Slide

- File `public/cracktro/deck/dashboard-language-refactor.js`, CSS prefix `.dlr-`.
- `PRS`: every PR labelled `self-care:dashboard-language-refactor`, creation order, `[number, "m"|"c", "MM-DD"]`. The left lane splits at `burst` (PRs opened before `09-10`).
- `RUNS` and `PIPE[].n`: runs created in the window, classified by stop step. `before` (stopped before install) is derived.
- `claimEv`, `runEv`, `stepsEv` (workflow L121-L140 at a pinned SHA), `lastPrEv` (#16020).
- Heading, `measured` values, cards, `STEPS`, notes and reading are literal or derived from the arrays; the heading's 1,685 and 1,704 are literal.

## 2. Window & snapshot

- PRs: all time (the worker's whole history), snapshot 2026-12-11. The window holds 0 PRs.
- Runs: created 2026-11-11 → 2026-12-11T18:50Z (1,704). Roll forward with a 31-day creation window ending on the snapshot.
- Populations: the PR lane is all-time; the run lane is the window only. Never mix them or compute PRs per run.

## 3. Sources

- PRs: `gh pr list --state all --label self-care:dashboard-language-refactor`.
- Runs: Actions runs API for `self-care-dashboard-language-refactor.lock.yml`. The API caps a query at 1,000 runs, so fetch in date slices.
- Stop step: Actions jobs API per run, the `agent` job, first step whose conclusion is `failure` or `cancelled` (job conclusion if none).
- Investigator: issue #21533 body; its cited runs are 45617505026, 45645839793, 45668752105.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh pr list -R "$REPO" --state all --limit 1000 --label self-care:dashboard-language-refactor \
  --json number,state,createdAt,mergedAt > dlr-prs.json
jq 'length' dlr-prs.json                                 # 57
jq '[.[]|select(.mergedAt)]|length' dlr-prs.json         # 37
jq -c 'sort_by(.createdAt)|map([.number,(if .mergedAt then "m" else "c" end),.createdAt[5:10]])' dlr-prs.json
WF=self-care-dashboard-language-refactor.lock.yml
for W in 2026-11-11..2026-11-20 2026-11-21..2026-11-30 2026-12-01..2026-12-11; do
  gh api --paginate "repos/$REPO/actions/workflows/$WF/runs?created=$W&per_page=100" \
    --jq '.workflow_runs[]|[.id,.conclusion,.created_at]|@tsv'
done | awk -F'\t' '$3<="2026-12-11T18:50"' > dlr-runs.tsv   # 1704
cut -f1 dlr-runs.tsv | xargs -P 10 -n1 sh -c 'printf "%s\t%s\n" "$0" "$(gh api "repos/'"$REPO"'/actions/runs/$0/jobs?per_page=100" \
  --jq "[.jobs[]|select(.name==\"agent\")|([.steps[]|select(.conclusion==\"failure\" or .conclusion==\"cancelled\")|.name][0] // (\"agent=\"+(.conclusion//\"null\")))]|join(\";\")")"' > dlr-steps.tsv
cut -f2 dlr-steps.tsv | sort | uniq -c | sort -rn
```

Baseline (snapshot 2026-12-11): 57 PRs, 37 merged (32 of the 50 opened Sep 4–9; 5 of 7 opened Sep 29–Oct 15); last merge #16020 on 2026-10-03, last PR #18108 closed 2026-10-15. Runs 1,704: 0 success, 999 failure, 705 cancelled. Stop step: Validate dashboard baseline 1,685 (1,317 failure, 368 cancelled); Install Chromium and WebKit 10 (9 cancelled, 1 failure); Install dashboard dependencies 4 (runs 43288069415, 44336111137, 44389325649, 45668752105); Checkout cancelled 2; agent job skipped 3. No runs created 2026-12-04..08. Of the 3 runs #21533 cites, 45617505026 and 45645839793 failed at the baseline step, 45668752105 at install.

## 5. Update steps

1. Replace `PRS` from the PR query; if new PRs land in the window, add a third lane label and rewrite the heading, which assumes 0 PRs.
2. Replace `RUNS` and `PIPE[].n` from the step counts. If the baseline step is no longer the dominant stop, rewrite the heading, cards and Captions; the story is the misdiagnosis, so keep it only while the step data still contradicts #21533.
3. If a newer investigator issue names a different step, swap `claimEv` and the claim card; re-check its cited runs and update `runEv`.
4. If the workflow's pre-agent steps move, re-pin `stepsEv` with `refresh/evidence.mjs` and update `PIPE` names.
5. Update the heading here and in `slides.md` (headings stay unique deck-wide), Summary, Captions and Steps. Notes keep the "Measured:" sentence and must not match `/illustrative|synthetic|simulated/i`.

## 6. Validation

```sh
node --check public/cracktro/deck/dashboard-language-refactor.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" dashboard-language-refactor
node .agents/skills/cracktro/verify/shoot.mjs "$URL" dashboard-language-refactor --out "$TMPDIR/dlr"
```

## 7. Pitfalls

- Step conclusions come from metadata; job logs were not read. Do not claim why the baseline check fails.
- A cancelled run can still have a failed step; classify by step, not by run conclusion.
- The same baseline step stops the code-improvement worker (previous slide); do not claim a cause specific to this worker.
- Runs are dispatches, not work; never compute cost per PR. Say 22 workers; never name accounts.
- Dec 4–8 has no runs because of the credential outage; keep it out of daily rates.
