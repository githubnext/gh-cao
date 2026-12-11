---
name: cracktro-refresh-pages-health
description: Recompute the measured data on the cracktro "Pages-health audited the demo 102 times and filed nothing: every audit came back incomplete" slide and update deck/pages-health.js.
---

# Refresh: pages health

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-pages-health.md` | `$REPO` | worker; runs the Pages collector + Lighthouse, then one draft PR or a noop | run creation times and conclusions; the `noop` message in each successful run's `agent-output-fallback` artifact; marker issues and PRs |

## 1. Slide

- File `public/cracktro/deck/pages-health.js`, CSS prefix `.ph-`.
- `RUNS`: one token per run, `<hours after 2026-11-11T00:00Z><kind>` with kind `i` (audit finished, navigation incomplete), `x` (collector failed or timed out), `c` (cancelled), `f` (failed run). KPI tiles, lanes, `measured` values and every count in notes/reading derive from it.
- Latest-audit card (`prof(...)` 47/42/27 of 66) and `runEv` lines: the noop message of the newest successful run (48806741596).
- "91 of 98" (noops naming detached elements) in the code card, notes and reading.
- `ruleEv` (workflow lines 171-179) at pinned SHA `e1f901e0d787aeea6f51c3172fcecb0ce17ee848`; code card lines 121 and 127 of `dashboard/site/test/performance/pages-health.mjs` at the same SHA.
- `octEv` (issue #20028) and the #20625 marker on the filed lane.
- Speaker notes "Measured:" sentence, `STEPS`, reading tables; slides.md Summary/Captions/Steps.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run creation). Snapshot 2026-12-11 (19:10Z). Board axis 744 h (Nov 11 00:00Z → Dec 12 00:00Z).
- Roll forward: keep a 31-day window ending on the snapshot day; rescale `HMAX`, `xh` and the axis labels. If an audit completes, or the worker opens a PR, the thesis ends: remake (see `reconsider`).

## 3. Sources

- Runs: Actions runs API for `self-care-pages-health.lock.yml` (116 runs fit one paginated query).
- Verdicts: `gh run download <id> -n agent-output-fallback` for every successful run; `agent_output.json` `.items[]` with `type == "noop"` gives the message, `type == "upload_artifact"` shows evidence was uploaded. Classify a noop as `x` when it reports a nonzero collector exit (1, 124 timeout), otherwise `i`.
- Per-profile counts: read the latest noop text; counts in older noops are free text and vary in form (incomplete vs complete, 63-66 pages), so do not chart them.
- Outputs: issues and PRs carrying `gh-aw-workflow-id: self-care-pages-health` or title prefix `[self-care:pages-health]`.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh api --paginate "repos/$REPO/actions/workflows/self-care-pages-health.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100" \
  --jq '.workflow_runs[]|select(.created_at <= "2026-12-11T19:10:00Z")|[.id,.created_at,.conclusion]|@tsv' > ph-runs.tsv
cut -f3 ph-runs.tsv | sort | uniq -c                        # 116: 102 success, 13 cancelled, 1 failure
awk -F'\t' '$3=="success"{print $1}' ph-runs.tsv | while read id; do
  gh run download "$id" -R "$REPO" -n agent-output-fallback -D "ph/$id" >/dev/null 2>&1
  jq -r --arg id "$id" '.items[]|select(.type=="noop")|[$id,.message]|@tsv' "ph/$id/agent_output.json"
done > ph-noops.tsv
wc -l < ph-noops.tsv                                        # 102 (every successful run ended in noop)
grep -Eci 'exit(ed)? (code )?(1|124)\b|timed out|timeout \(124\)' ph-noops.tsv   # 4 collector failures; check by hand
grep -Ec 'not attached to the DOM|detached' ph-noops.tsv    # 91
gh pr list -R "$REPO" --state all --search 'in:title "[self-care:pages-health]"' --json number | jq length   # 0
gh issue list -R "$REPO" --state all --search '"gh-aw-workflow-id: self-care-pages-health" created:2026-11-11..2026-12-11' --json number,title
gh issue view 20028 -R "$REPO" --json state,stateReason,closedAt   # CLOSED NOT_PLANNED 2026-11-07
gh issue view 20625 -R "$REPO" --json state,stateReason            # failure report, CLOSED NOT_PLANNED
```

Baseline: 116 runs (102 success, 13 cancelled, 1 failure on 2026-11-11T19:29Z); median gap 6.2 h; median successful run 61 min; no runs 2026-12-04..08 (orchestrator credential outage). All 102 successful runs ended in `noop`: 98 navigation incomplete (91 naming detached elements), 4 collector failures (exit 1 on 11-14 and 11-22, exit 124 on 11-18 and 11-19). Latest (48806741596): 47/42/27 of 66 pages incomplete on desktop/mobile/low-bandwidth; 0 console or page errors. Outputs: 0 PRs; 1 failure report (#20625). All time: 35 marker issues, 0 PRs; one finding (#20028, 136 of 210 checks incomplete, closed not planned).

## 5. Update steps

1. Rebuild `RUNS` from `ph-runs.tsv` + `ph-noops.tsv`; the heading, KPI tiles and `measured` values follow from it.
2. Replace the latest-audit card and `runEv.lines` with the newest successful run's noop sentences (verbatim).
3. Recount detached-element noops; update the code card, notes and reading.
4. Update slides.md heading, Summary, Captions and Steps.
5. Speaker notes keep the "Measured:" sentence; they must not match `/illustrative|synthetic|simulated/i` (say "the Pages demo" there).
6. Re-pin workflow and collector lines with `refresh/evidence.md` if the files moved; recheck that line 179 still noops on an incomplete collector and line 121 is still the scroll step.

## 6. Validation

```sh
node --check public/cracktro/deck/pages-health.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" pages-health
node .agents/skills/cracktro/verify/shoot.mjs "$URL" pages-health --out "$TMPDIR/ph"
```

## 7. Pitfalls

- Runs are dispatches, not work; the KPI "Dispatches" is cadence, not output.
- Verdicts are the agent's own noop messages, not a re-read of `summary.json`; say so.
- The cause (detached elements during scroll) is what the agent reports; it is not independently reproduced. Do not claim the site is broken or healthy.
- Do not frame 116 against "about 120 expected": the gap is the Dec 4–8 outage plus cancellations.
- Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "pages-health",
  "workflows": [
    "self-care-pages-health"
  ],
  "status": "measured",
  "band": {
    "id": "experience",
    "role": "establisher"
  },
  "headline": "Pages-health audited the demo 102 times and filed nothing: every audit came back incomplete",
  "intent": {
    "problem": "The published Pages demo can degrade in speed or correctness on some page or device without anyone noticing.",
    "outcome": "Each audit covers every declared page and view in three profiles and turns measured problems into a small validated PR.",
    "source": "inferred",
    "provenance": [
      ".github/workflows/self-care-pages-health.md lines 171-179 at e1f901e0d787aeea6f51c3172fcecb0ce17ee848",
      "agent-output-fallback noop messages of 102 runs; issues #20028, #20625"
    ],
    "beneficiaries": "Readers of the Pages demo and dashboard maintainers",
    "mechanism": "SelfCare dispatches the worker about every 6 hours; a collector navigates every page and view and runs Lighthouse in three profiles; the agent reads the evidence and either opens one draft PR or calls noop with the blocker.",
    "success": [
      "A reader can tell that the worker's silence means blindness, not health, and why."
    ],
    "questions": [
      "Is the published demo healthy?",
      "Why did a month of audits file nothing?",
      "Why are the audits incomplete?",
      "Why did nobody notice?"
    ],
    "evolution": [
      {
        "when": "2026-10-31",
        "change": "Finding #20028: 136 of 210 checks incomplete; closed not planned 2026-11-07"
      },
      {
        "when": "2026-11-11",
        "change": "Failed run; failure report #20625 closed not planned"
      },
      {
        "when": "2026-12-04",
        "change": "No dispatches until 2026-12-09 (orchestrator credential outage)"
      }
    ]
  },
  "evidence": [
    {
      "id": "ph-cadence",
      "level": "activity",
      "claim": "Runs and conclusions (not work).",
      "source": "actions runs API, self-care-pages-health.lock.yml",
      "value": "116 runs: 102 success, 13 cancelled, 1 failure; median gap 6.2 h",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z"
    },
    {
      "id": "ph-verdicts",
      "level": "outcome",
      "claim": "How finished audits ended.",
      "source": "noop items in agent-output-fallback of every successful run",
      "value": "102 noop: 98 navigation incomplete, 4 collector failed",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z"
    },
    {
      "id": "ph-outputs",
      "level": "outcome",
      "claim": "PRs and finding issues filed.",
      "source": "marker and title-prefix searches",
      "value": "0 PRs, 0 findings; 1 failure report (#20625)",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z"
    },
    {
      "id": "ph-latest",
      "level": "activity",
      "claim": "Pages with incomplete navigation in the latest audit.",
      "source": "noop of run 48806741596",
      "value": "47 desktop, 42 mobile, 27 low-bandwidth (of 66)",
      "window": "2026-12-11",
      "snapshot": "2026-12-11T19:10Z"
    },
    {
      "id": "ph-cause",
      "level": "activity",
      "claim": "Noops naming detached elements during the collector's scroll step.",
      "source": "noop messages; collector line 121 at the pinned SHA",
      "value": "91 of 98",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:10Z",
      "attribution": "As reported by the agent; not independently reproduced"
    },
    {
      "id": "ph-history",
      "level": "outcome",
      "claim": "Last finding and its fate.",
      "source": "gh issue view 20028",
      "value": "136 of 210 checks incomplete; closed not planned 2026-11-07",
      "window": "all time",
      "snapshot": "2026-12-11T19:10Z"
    }
  ],
  "narrative": {
    "patterns": [
      "irony",
      "discovery"
    ],
    "thesis": "A month of silence from the Pages auditor is not a clean bill of health: every audit was incomplete, the worker said so each time, and a noop alerts no one.",
    "structure": "recognition",
    "techniques": [
      "juxtaposition",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "It ran on cadence and filed nothing.",
        "evidence": [
          "ph-cadence",
          "ph-outputs"
        ],
        "visual": "playhead sweeps dispatch ticks; KPI counters climb; filed lane stays at 0"
      },
      {
        "assertion": "Every finished audit was incomplete.",
        "evidence": [
          "ph-verdicts",
          "ph-latest"
        ],
        "visual": "audit dots sit on the incomplete row, the complete row stays empty; per-profile bars for the latest audit"
      },
      {
        "assertion": "The collector's scroll step hits detached elements.",
        "evidence": [
          "ph-cause"
        ],
        "visual": "collector code card with line 121 highlighted, wired to the prompt rule"
      },
      {
        "assertion": "A noop is green; the October finding was closed not planned.",
        "evidence": [
          "ph-history"
        ],
        "visual": "limits card with issue evidence"
      }
    ],
    "limits": [
      "Verdicts come from the agent's own noop messages.",
      "The cause is what the agent reports, not independently reproduced.",
      "No runs 2026-12-04..08 (orchestrator credential outage); runs are not work.",
      "The site may be healthy; incomplete evidence cannot say."
    ]
  },
  "layout": "Animated dashboard: measured strip, four KPI tiles, a three-lane monitor (dispatches, audit verdict, filed) on one time axis, then three cards (latest audit, cause, limits).",
  "interaction": "Evidence buttons open run 48806741596's noop, workflow lines 171-179, and issue #20028.",
  "reconsider": [
    "An audit completes or the worker opens a PR",
    "The collector's scroll step changes",
    "A window refresh moves the run counts by more than 10%"
  ],
  "visualization": {
    "takeaway": "The Pages auditor's silence is blindness: every audit this month was incomplete, and a noop alerts nobody.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "116 run timestamps with conclusions, 102 classified audit verdicts, 1 per-profile breakdown, 1 historical issue; measured",
    "intent": [
      "temporal",
      "part-to-whole"
    ],
    "patterns": [
      "anomaly",
      "reveal"
    ],
    "inventory": "experience band neighbours are review/inspection slides; no other slide uses a live monitor with a sweeping playhead"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Monitor with an empty lane",
      "metaphor": "none",
      "mechanics": "A playhead sweeps the month; dispatch ticks and audit dots fill in while the complete and filed lanes stay at zero; cards then show the latest audit, the cause and the limits.",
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
          "strip-plot",
          "big-number",
          "bar-chart",
          "code-listing"
        ],
        "composition": "dashboard",
        "animation": "playhead",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 2,
          "accessibility": 2,
          "originality": 2,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "The empty 'complete' lane beside a full 'incomplete' row makes blindness visible at a glance; every mark is a real run."
    },
    {
      "stars": 7,
      "name": "Smoke detector with a taped sensor",
      "metaphor": "a detector that beeps 'sensor blocked' every six hours in an empty room",
      "mechanics": "Detector LED blinks per run; a strip of tape over the sensor; nobody in the room.",
      "scores": {
        "intent": 3,
        "mapping": 2,
        "evidence": 1,
        "surprise": 2,
        "comprehension": 3,
        "originality": 3,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "illustration"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 3,
          "accessibility": 2,
          "originality": 3,
          "performance": 2
        }
      },
      "rationale": "Memorable, but carries no run data and the tape implies sabotage rather than a flaky scroll."
    },
    {
      "stars": 9,
      "name": "Coverage heatmap",
      "metaphor": "none",
      "mechanics": "Audit × profile cells shaded by incomplete pages, parsed from noop text.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 1,
        "surprise": 1,
        "comprehension": 2,
        "originality": 2,
        "feasibility": 2
      },
      "visual": {
        "techniques": [
          "heatmap"
        ],
        "composition": "single",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 2,
          "accuracy": 1,
          "memorability": 2,
          "accessibility": 1,
          "originality": 2,
          "performance": 2
        }
      },
      "rationale": "Per-run counts are free text in mixed forms; charting them would overstate precision."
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
      "significance": 3,
      "metaphor": 2,
      "delight": 2,
      "visual": 3,
      "originality": 2,
      "honesty": 3,
      "coherence": 3
    },
    "notes": "Establisher for the experience band: it sets up 'silence can be health or blindness' and shows blindness with measured verdicts for every run. Limits (agent-reported verdicts, unreproduced cause, outage gap) stated.",
    "tests": {
      "removal": "No metaphor; the monitor stands alone. Pass.",
      "substitution": "Specific to this worker's collector and noop rule. Pass.",
      "causality": "Claims silence comes from incomplete audits ending in noop, backed by every run's verdict and the prompt rule; the scroll cause is attributed to the agent's reports. Pass.",
      "diversity": "Only playhead monitor in the deck. Pass.",
      "encoding": "Runs on a labelled day axis with the outage shaded; verdict marks distinguish incomplete from collector failure; counts as direct labels; window, n and snapshot on the measured strip. Pass."
    }
  }
}
```
