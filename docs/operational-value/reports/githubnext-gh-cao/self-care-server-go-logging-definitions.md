---
title: What SelfCare / Server Go Logging measures
description: Definitions, evidence rules, and interpretation for the SelfCare / Server Go Logging operational-value report.
---

This page explains the operational-value timeline in plain language. It defines what was measured; it does not decide whether the workflow caused the observed changes.

## How to read the timeline

- The purple dotted line marks workflow adoption on `2026-09-25`.
- Retained observations to the left are pre-adoption evidence, when available; those to the right are post-adoption evidence. Absence on the left is not a baseline.
- Each dot is one immutable observation. Missing evidence is omitted, never treated as zero.
- Workflow runs show execution activity only. They do not prove repository value.
- Recent change compares the immediately preceding equal-duration period, not lifetime movement since adoption. Interval windows must abut without overlap; snapshot values compare cutoff states.
- Two observations show observed change, not a sustained trend, statistical anomaly or target attainment. Unknown coverage, gaps and provisional evidence make comparison unavailable.
- Adoption comparison is separate. Stable-but-bad outcomes are not healthy merely because their latest delta is zero; workload-mix changes can explain aggregate movement.

## What was measured

### Files using the internal logger

- **What it tells you:** Internal logger adoption. This is a `primary` measure.
- **Native measurement formula:** `100 × eligible production server Go files importing server/internal/logger ÷ eligible production server Go files at the cutoff`
- **Unit:** `percent`
- **Goal:** Higher values are better.
- **Chart display:** The chart shows the native value directly on a metric-specific axis.

### Packages with unit tests

- **What it tells you:** Tested package share. This is a `diagnostic` measure.
- **Native measurement formula:** `100 × packages of eligible files whose directory contains a *_test.go file ÷ packages of eligible files at the cutoff`
- **Unit:** `percent`
- **Goal:** Higher values are better.
- **Chart display:** The chart shows the native value directly on a metric-specific axis.

## Evidence rules

- **Repository:** `githubnext/gh-cao`
- **Evidence population:** A production Go source file under server/ at the cutoff commit: not *_test.go, not generated ("// Code generated ... DO NOT EDIT."), not under a vendor/ directory and not in server/internal/logger/ — the workflow's adoption-time rotation population.
- **Collection:** Resolve each cutoff in a local immutable checkout of githubnext/gh-cao, list server/ at that commit once and read the candidate blobs in one git cat-file batch.
- **Observation window:** 7 days, sampled every 7 days
- **Maturation delay:** 0 days
- **Filters:** `Cutoff commit is the last first-parent commit of main whose committer time is at or before windowEnd.`; `A file attains the outcome when its content imports github.com/githubnext/gh-cao/server/internal/logger.`; `A package is the directory of an eligible file; it has tests when that directory contains at least one *_test.go file at the cutoff.`; `Counts every actor's changes; no workflow output, pull request or run is read.`

The same definitions and formulas are applied before and after adoption. The structured evidence, exact snapshots, provenance, units, and native values are recorded in the adjacent `self-care-server-go-logging-timeline.json` artifact.

## Important limitation

A before/after pattern is an association, not proof of causation. Other repository changes may explain some or all of the movement.

Value-function SHA-256: `8e43d45401da1ad485de57a758161d61b09c9e7fd15668e91bdf1305a6956907`
