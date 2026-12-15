---
title: What SelfCare / Docs Build Time measures
description: Definitions, evidence rules, and interpretation for the SelfCare / Docs Build Time operational-value report.
---

This page explains the operational-value timeline in plain language. It defines what was measured; it does not decide whether the workflow caused the observed changes.

## How to read the timeline

- The purple dotted line marks workflow adoption on `2026-09-02`.
- Retained observations to the left are pre-adoption evidence, when available; those to the right are post-adoption evidence. Absence on the left is not a baseline.
- Each dot is one immutable observation. Missing evidence is omitted, never treated as zero.
- Workflow runs show execution activity only. They do not prove repository value.
- Recent change compares the immediately preceding equal-duration period, not lifetime movement since adoption. Interval windows must abut without overlap; snapshot values compare cutoff states.
- Two observations show observed change, not a sustained trend, statistical anomaly or target attainment. Unknown coverage, gaps and provisional evidence make comparison unavailable.
- Adoption comparison is separate. Stable-but-bad outcomes are not healthy merely because their latest delta is zero; workload-mix changes can explain aggregate movement.

## What was measured

### Median publication time

- **What it tells you:** Median publication time. This is a `primary` measure.
- **Native measurement formula:** `Median of deploy completed_at minus run_started_at across Documentation Pages publications in the window`
- **Unit:** `seconds`
- **Goal:** Lower values are better.
- **Chart display:** The chart shows the native value directly on a metric-specific axis.

### p90 publication time

- **What it tells you:** p90 publication time. This is a `diagnostic` measure.
- **Native measurement formula:** `Nearest-rank 90th percentile of publication seconds in the window`
- **Unit:** `seconds`
- **Goal:** Lower values are better.
- **Chart display:** The chart shows the native value directly on a metric-specific axis.

### Run failure rate

- **What it tells you:** Completed-run failure rate. This is a `diagnostic` measure.
- **Native measurement formula:** `100 × failed / (successful + failed) completed Documentation Pages runs on main in the window`
- **Unit:** `percent`
- **Goal:** Lower values are better.
- **Chart display:** The chart shows the native value directly on a metric-specific axis.

## Evidence rules

- **Repository:** `githubnext/gh-cao`
- **Evidence population:** A completed Documentation Pages run on main (documentation-pages.yml before #591, docs.yml after) whose latest attempt concluded success with a successful deploy job, i.e. one Pages publication.
- **Collection:** List completed Documentation Pages runs per workflow file and window with gh api, then read each successful run's latest-attempt jobs once and derive every window locally.
- **Observation window:** 7 days, sampled every 7 days
- **Maturation delay:** 1 days
- **Filters:** `Select runs of documentation-pages.yml and docs.yml on main created within [windowStart, windowEnd).`; `A publication is a successful run whose latest-attempt deploy job concluded success; compose-only, skipped and cancelled runs are excluded.`; `Publication time is the deploy job completed_at minus the run's latest-attempt run_started_at, in seconds; queue time before start is excluded.`; `Run failure rate is failed runs divided by successful plus failed completed runs on main in the window.`; `Fewer than five publications, more than 600 successful runs to inspect, or a truncated run listing records the window unavailable rather than zero.`

The same definitions and formulas are applied before and after adoption. The structured evidence, exact snapshots, provenance, units, and native values are recorded in the adjacent `self-care-docs-build-time-investigator-timeline.json` artifact.

## Important limitation

A before/after pattern is an association, not proof of causation. Other repository changes may explain some or all of the movement.

Value-function SHA-256: `1c3d6a045074ca411ee80ac22fcb959ca0cc0134e0ce5a87e3ef2d5771b1a863`
