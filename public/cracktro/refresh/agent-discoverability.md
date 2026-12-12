---
name: cracktro-refresh-agent-discoverability
description: Recompute the measured data on the cracktro "The discoverability auditor could not search issues" slide and update deck/agent-discoverability.js.
---

# Refresh: agent discoverability

## Workflows mined

| Workflow file | Repo | Role in the slide's flow | Signal mined |
|---|---|---|---|
| `.github/workflows/self-care-agent-discoverability.md` | `$REPO` | worker; plays an agent with an operational CAO question, attempts seven routing tasks, then files one deduplicated issue or one draft fix PR limited to four files, or noops | run creation times and per-job outcomes; issues labelled `self-care:agent-discoverability`; `[aw]` failure issues and their comments for `report_incomplete` reasons; GitHub MCP toolsets in the compiled lock |

## 1. Slide

- File `public/cracktro/deck/agent-discoverability.js`, CSS prefix `.adx`.
- `RUNS`: `[iso, outcome, runId, issue?]`; outcome `i` filed an issue (run id in the issue footer), `x` agent succeeded and the conclusion job failed on a `report_incomplete` signal, `n` every job succeeded with no output, `f` failed before the agent started.
- `ISSUES`: `[number, openedIso, closedIso]`. `STALE`: `[file:line, [issue numbers]]` for findings repeated across reports.
- Every count in heading, tally, `measured`, notes, steps and reading derives from `RUNS` and `ISSUES` (`CI`, `CX`, `CN`, `CF`, `NI`, `AFTER`). `NPR` is typed in (0).
- Typed-in constants: the Dec 3–8 gap box, the Dec 8 #22320 marker (`12-08T23:46`), axis ticks, the #21980 quote, the four allowed-file names in card 2 and the code listings in cards 0–1 (line numbers 104, 107, 119–122, 137, 171).
- Evidence objects are inline literals generated from pinned files: `EV_TASKS` (137-145), `EV_OUT` (169-171), `EV_ISSUE` (98-107), `EV_PR` (108-122), `EV_TOOLS_NOW` (92-95) at `4534fb54ec7fae2d2a467b6d0692370fb93335d9`; `EV_TOOLS` lock lines 1232-1239 at `d4086d0647498b9b021077b40ca89d61ef5c44f8`; `EV_STALE` (`docs/agent-analysis.md` 184) and `EV_STALE2` (`.github/cao/instructions.md` 76-77) at the pin; `EV_AW` (#21980 body 1-12) and `EV_REPORT` (#21620 body 1-10). Their `note` strings carry typed-in counts.
- slides.md `#agent-discoverability` heading, Summary, Captions and Steps repeat the counts.

## 2. Window & snapshot

- Window 2026-11-11 → 2026-12-11 (UTC, by run creation). Snapshot 2026-12-11T19:07Z.
- Roll forward: keep a 31-day timeline; drop the Dec 3–8 gap box and Dec 8 marker once they leave the window, and rewrite the step-3 card if incomplete runs stop entirely.

## 3. Sources

- Runs: Actions runs API for `self-care-agent-discoverability.lock.yml`; jobs API per run for `activation`, `agent` and `conclusion`.
- Issues: label `self-care:agent-discoverability`, state all; `closedAt`, `stateReason` and the run id in each footer. Closing cause: the next report's `close-older-issues` (closed within a minute of the next opening) or 14-day expiry.
- PRs: same label; expected 0.
- Incomplete reasons: `[aw] SelfCare / Agent Discoverability reported incomplete result` issues and their comments (one comment per later run). Reasons are agent-declared.
- Toolsets: `X-MCP-Toolsets` in the compiled lock at each revision in the window.

## 4. Queries

```sh
. .agents/skills/cracktro/refresh/repo.sh
gh api --paginate "repos/$REPO/actions/workflows/self-care-agent-discoverability.lock.yml/runs?created=2026-11-11..2026-12-11&per_page=100" \
  --jq '.workflow_runs[]|[.id,.created_at,.conclusion]|@tsv' > ad-runs.tsv
wc -l ad-runs.tsv                                                       # 27
while read -r id _; do
  printf '%s\t' "$id"; gh api "repos/$REPO/actions/runs/$id/jobs" --jq '[.jobs[]|.name+"="+(.conclusion//"")]|join(",")'
done < ad-runs.tsv > ad-jobs.tsv
gh issue list -R "$REPO" --state all --label self-care:agent-discoverability --limit 50 \
  --json number,createdAt,closedAt,stateReason,body > ad-issues.json
jq -r '.[]|[.number,.createdAt,.closedAt,.stateReason,(.body|capture("runs/(?<r>[0-9]+)").r)]|@tsv' ad-issues.json
gh pr list -R "$REPO" --state all --label self-care:agent-discoverability --json number   # []
gh issue list -R "$REPO" --state all --search '"Agent Discoverability reported incomplete" in:title' --limit 50 --json number > ad-aw.json
git log --format=%H --since=2026-11-01 -- .github/workflows/self-care-agent-discoverability.lock.yml |
  while read -r c; do printf '%s ' "$c"; git show "$c:.github/workflows/self-care-agent-discoverability.lock.yml" | grep -m1 X-MCP-Toolsets || echo none; done
```

Baseline: 27 runs (none 2026-12-03..08, orchestrator credential outage): 5 filed an issue (Nov 14, 18, 19, 24, 27), 17 ended incomplete (conclusion job failure after agent success), 4 no output (Nov 12, Dec 9, 10, 11), 1 failed before the agent (Nov 11). Workflow conclusions 9 success, 18 failure. 5 issues #20928, #21227, #21274, #21469, #21620, all closed not planned. 0 PRs. 17 of 17 incomplete reasons cite missing issue search or listing across 14 `[aw]` issues. Lock toolsets `repos,actions` at every revision until #22320 (7436a8c, merged 2026-12-08T23:46:51Z) switched to `mode: gh-proxy`.

## 5. Update steps

1. Rebuild `RUNS` and `ISSUES`; derived counts follow.
2. Regenerate `EV_*` with a script that JSON-stringifies exact lines at the new pin, so escaping and line numbers match; update `note` counts.
3. Re-check `STALE` lines at the new pin; drop any that were fixed and say so.
4. Update slides.md heading, Summary, Captions and Steps.
5. Speaker notes keep the "Measured:" sentence and must not match `/illustrative|synthetic|simulated/i`.

## 6. Validation

```sh
node --check public/cracktro/deck/agent-discoverability.js
node .agents/skills/cracktro/refresh/evidence.mjs
node .agents/skills/cracktro/verify/overflow.mjs "$URL" agent-discoverability
node .agents/skills/cracktro/verify/shoot.mjs "$URL" agent-discoverability --out "$TMPDIR/ad"
```

## 7. Pitfalls

- The worker files an issue OR a draft PR, never both (workflow line 171); the original dossier's "may open both" was wrong.
- 0 PRs is structural: allowed-files (lines 118-122) exclude every guide the reports named. Do not present it as neglect alone.
- Incomplete reasons are agent-declared. The lock toolsets corroborate them; the post-Dec 8 recovery is correlation only, since noop reasons are not published.
- Link issues to runs by the footer run id, never by timestamp.
- Runs are dispatches, not work. Never name accounts. Say 22 workers when the roster is mentioned.

## Story

```json story
{
  "id": "agent-discoverability",
  "workflows": [
    "self-care-agent-discoverability"
  ],
  "status": "measured",
  "band": {
    "id": "docs",
    "role": "build"
  },
  "headline": "The discoverability auditor could not search issues: 17 of 27 runs ended incomplete, and no fix PR",
  "intent": {
    "problem": "Agents asked operational CAO questions may scrape the synthetic Pages UI or follow stale guide routes instead of using skills, artifacts, MCP and PostgreSQL.",
    "outcome": "Keep operational CAO evidence discoverable to agents through safe, efficient skill, artifact, MCP, and PostgreSQL routes without UI scraping or synthetic demo evidence.",
    "source": "frontmatter",
    "provenance": [
      ".github/workflows/self-care-agent-discoverability.md line 4 at 4534fb54ec7fae2d2a467b6d0692370fb93335d9",
      "lines 92-95 (tools), 98-122 (safe outputs), 137-145 (tasks), 169-171 (outcome)",
      "lock lines 1232-1239 at d4086d0647498b9b021077b40ca89d61ef5c44f8"
    ],
    "beneficiaries": "agents and the maintainers who rely on them to answer operational CAO questions",
    "mechanism": "SelfCare dispatches the worker; it plays an agent, attempts seven routing tasks within a fixed fetch, MCP and CLI budget, then files one deduplicated issue that closes the previous one, or one draft fix PR limited to four files, never both, or noops.",
    "success": [
      "A reader sees that the worker found real routing defects but could not act on them: its fixes fall outside its allowed files and its own GitHub tools could not search issues."
    ],
    "questions": [
      "What did it find?",
      "Did it fix anything?",
      "Why did most runs stop short?",
      "What changed on December 8?"
    ],
    "evolution": [
      {
        "when": "2026-11-14",
        "change": "First report #20928"
      },
      {
        "when": "2026-12-03",
        "change": "No dispatches until 2026-12-09 (orchestrator credential outage)"
      },
      {
        "when": "2026-12-08",
        "change": "#22320 adds the gh-proxy GitHub tool"
      },
      {
        "when": "2026-12-11",
        "change": "#21620 expires; no report open"
      }
    ]
  },
  "evidence": [
    {
      "id": "ad-runs",
      "level": "activity",
      "claim": "Runs and outcomes (not work).",
      "source": "actions runs and jobs API, self-care-agent-discoverability.lock.yml",
      "value": "27 runs: 5 issue, 17 incomplete, 4 no output, 1 failed before agent",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "ad-issues",
      "level": "outcome",
      "claim": "Each report closed the previous one; none is open; no fix PR.",
      "source": "gh issue list / gh pr list, label self-care:agent-discoverability; workflow lines 98-122",
      "value": "5 issues, all closed not planned (4 superseded, 1 expired); 0 PRs",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    },
    {
      "id": "ad-incomplete",
      "level": "activity",
      "claim": "Every incomplete run says it could not search issues; the lock exposed only repos and actions toolsets.",
      "source": "14 [aw] failure issues and comments; lock lines 1232-1239",
      "value": "17 of 17 reasons cite missing issue search",
      "window": "2026-11-11..2026-12-11",
      "snapshot": "2026-12-11T19:07Z",
      "attribution": "Reasons are agent-declared; the toolsets corroborate them. Post-Dec 8 recovery is correlation only."
    },
    {
      "id": "ad-stale",
      "level": "outcome",
      "claim": "Repeated findings were still in the guides at the snapshot.",
      "source": "docs/agent-analysis.md:184, .github/cao/instructions.md:76-77 at 4534fb5",
      "value": "2 lines flagged 2 and 3 times, unchanged",
      "window": "2026-11-14..2026-12-11",
      "snapshot": "2026-12-11T19:07Z"
    }
  ],
  "narrative": {
    "patterns": [
      "irony",
      "discovery"
    ],
    "thesis": "The worker that checks whether agents can find CAO evidence could not find its own issues, and the fixes it identified fell outside the files it may touch.",
    "structure": "recognition",
    "techniques": [
      "juxtaposition",
      "specificity"
    ],
    "beats": [
      {
        "assertion": "One issue or one PR, never both.",
        "evidence": [
          "ad-runs"
        ],
        "visual": "pipeline with an OR fork above two lanes"
      },
      {
        "assertion": "Five reports, each striking out the last.",
        "evidence": [
          "ad-issues"
        ],
        "visual": "issue bars struck out in turn"
      },
      {
        "assertion": "The PR lane stays empty.",
        "evidence": [
          "ad-issues"
        ],
        "visual": "empty lane with a 0 callout and the allowed-files list"
      },
      {
        "assertion": "17 of 27 stopped: no issue search.",
        "evidence": [
          "ad-incomplete"
        ],
        "visual": "run dots drop into outcome rows; the Dec 8 tool change marker"
      },
      {
        "assertion": "The flagged lines remain.",
        "evidence": [
          "ad-stale"
        ],
        "visual": "diamonds on repeated findings"
      }
    ],
    "limits": [
      "Runs are dispatches, not work.",
      "Incomplete reasons are agent-declared.",
      "Noop reasons for 4 runs not published; post-Dec 8 recovery is correlation only.",
      "No runs 2026-12-03..08 (orchestrator credential outage)."
    ]
  },
  "layout": "Side-by-side race / strike-out: pipeline with an issue OR PR fork across the top, issue and fix-PR lanes over a 31-day run timeline, outcome rows below; a tally and one step card at a time on the right.",
  "interaction": "Evidence buttons open workflow lines 92-95, 98-107, 108-122, 137-145, 169-171, lock lines 1232-1239, the stale guide lines and issues #21980 and #21620.",
  "reconsider": [
    "An agent-discoverability fix PR opens, or allowed-files changes",
    "Incomplete runs recur after December 8",
    "The stale lines are fixed"
  ],
  "visualization": {
    "takeaway": "17 of 27 runs stopped because the worker could not search issues; its 5 reports superseded each other and none produced a fix.",
    "audience": "platform and engineering leads new to CAO; comfortable with CI, not with gh-aw internals",
    "data": "27 run timestamps with job outcomes, 5 issues with open and close times, 17 agent-declared incomplete reasons, lock toolsets; measured",
    "intent": [
      "temporal",
      "part-to-whole",
      "comparison"
    ],
    "patterns": [
      "contrast",
      "reveal"
    ],
    "inventory": "docs band; follows the docs-maintainer pipeline-over-timeline, so this adds two competing output lanes and a strike-out"
  },
  "concepts": [
    {
      "stars": 5,
      "name": "Side-by-side race",
      "metaphor": "race lanes",
      "mechanics": "Pipeline forks into an issue lane and a fix-PR lane over a run timeline; issue bars strike out in turn, the PR lane stays empty, then runs sort into outcomes.",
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
          "flow-diagram",
          "timeline",
          "swimlane",
          "code-listing"
        ],
        "composition": "dashboard",
        "animation": "progressive-reveal",
        "scores": {
          "perception": 3,
          "accuracy": 3,
          "memorability": 3,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "selected": true,
      "rationale": "Every bar is a real issue and every dot a real run; the empty lane and the incomplete row carry the irony without assertion."
    },
    {
      "stars": 7,
      "name": "Unanswered mailbox",
      "metaphor": "letters returned to sender",
      "mechanics": "Each report as an envelope stamped superseded.",
      "scores": {
        "intent": 2,
        "mapping": 2,
        "evidence": 2,
        "surprise": 2,
        "comprehension": 3,
        "originality": 2,
        "feasibility": 3
      },
      "visual": {
        "techniques": [
          "small-multiples",
          "illustration"
        ],
        "composition": "single",
        "animation": "staged-transition",
        "scores": {
          "perception": 2,
          "accuracy": 2,
          "memorability": 2,
          "accessibility": 3,
          "originality": 2,
          "performance": 3
        }
      },
      "rationale": "Hides the 17 incomplete runs, which are the main finding."
    },
    {
      "stars": 9,
      "name": "Outcome bar",
      "metaphor": "none",
      "mechanics": "One stacked bar of 27 runs by outcome beside a big-number 0 fix PRs.",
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
          "stacked-bar",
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
      "rationale": "True but flat: loses the supersession and the tool cause; kept as the tally panel."
    }
  ],
  "metaphor": {
    "world": "race lanes",
    "mapping": [
      {
        "source": "issue lane",
        "target": "reports that replace each other"
      },
      {
        "source": "empty lane",
        "target": "fix PRs blocked by allowed-files"
      },
      {
        "source": "runner who stops mid-race",
        "target": "a run that reported incomplete because it could not search issues"
      }
    ],
    "mechanics": [
      "visualization: one dot per run, one bar per issue",
      "revelation: bars strike out, then dots fall into outcome rows",
      "evidence: workflow and lock lines on each pipeline node, the #21980 and #21620 bodies"
    ]
  },
  "review": {
    "stage": "plan",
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
    "notes": "Corrects the dossier: issue OR PR, never both; 0 PRs is structural; the incomplete runs share one cause visible in the lock.",
    "tests": {
      "removal": "Without the race framing the lanes and timeline still read. Pass.",
      "substitution": "Specific to this worker's allowed files and toolsets. Pass.",
      "causality": "Tool cause stated as agent-declared and corroborated; recovery as correlation. Pass.",
      "diversity": "Only two-lane strike-out in the band. Pass.",
      "encoding": "Dots on a dated axis, outcome rows direct-labelled with counts, issue spans as bars. Pass."
    }
  }
}
```
