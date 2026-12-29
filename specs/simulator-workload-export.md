---
title: Offline Simulator Workload Export Specification
description: Scheduler-facing JSONL contract emitted by the simulator workload export.
version: 1.0.0
status: Working Draft
editors:
  - GitHub Next
---

# Offline Simulator Workload Export Specification

**Version:** 1.0.0  
**Status:** Working Draft  
**Latest Version:** https://github.com/githubnext/gh-cao/blob/main/specs/simulator-workload-export.md  
**Editors:** GitHub Next

## Abstract

This specification defines the versioned JSONL workload emitted by
`gh-cao-dashboard simulate-workload`. Each JSON object describes one synthetic
workflow attempt projected from the existing history simulator. The export is
for offline scheduler experiments; it is not measured production data and
does not make GitHub or other network calls.

The export MUST use the history simulator's draws and attempt model rather than
an independent sampler. For a fixed scenario, output MUST be deterministic.
Repository order and run offset order MUST be ascending, and a rerun MUST
immediately follow its first attempt.

## 1. Versioning and compatibility

Every record MUST include both `schema` / `schema_version` and `generator` /
`generator_version`.

- `schema` identifies this contract as `gh-cao-offline-workload`.
- `schema_version` versions the JSON structure and its field semantics.
  Consumers MUST ignore unknown fields. Adding an optional field while
  preserving existing field meanings does not require a schema-version bump.
  Changing or removing a field, its type, units, nullability, or meaning in a
  way that can invalidate a consumer MUST increment `schema_version`.
- `generator` identifies the implementation as `github-history-simulator`.
- `generator_version` versions the generated workload behavior. It MUST be
  incremented when a change to the history generators or export projection
  changes observable output for an otherwise identical scenario, including
  draws, attempt ordering, timestamps, jobs, or modeled usage. An internal
  change that preserves observable output does not require a bump.
- A change that alters both the contract and generated behavior MUST increment
  both versions. Version values are independent; changing one MUST NOT imply a
  change to the other.

Consumers comparing workload behavior MUST compare `generator_version` as
well as the scenario identity and seed. Consumers interpreting fields MUST
validate the schema name and support the declared `schema_version`.

## 2. JSONL and record shape

The output MUST be UTF-8 JSON Lines: one JSON object per attempt, each
terminated by a newline. JSON `null` values are significant and MUST NOT be
treated as zero. Each record MUST contain the following fields:

| Field | Type | Meaning |
| --- | --- | --- |
| `schema` | string | Contract identifier. |
| `schema_version` | integer | Contract version. |
| `generator` | string | Generator identifier. |
| `generator_version` | string | Workload behavior version. |
| `scenario` | string | Scenario name. |
| `scenario_seed` | integer | Seed used to generate the scenario. |
| `as_of` | string | Scenario history's as-of instant. |
| `repository` | string | Synthetic repository identity, in `owner/name` form. |
| `run_id` | integer | Synthetic workflow run identity shared by its attempts. |
| `attempt` | integer | Attempt number within the run. |
| `attempt_id` | integer | Synthetic attempt identity. |
| `created_at` | string | Attempt creation time as an RFC 3339 timestamp. |
| `run_started_at` | string | Run start time as an RFC 3339 timestamp. |
| `run_completed_at` | string | Run completion/update time as an RFC 3339 timestamp. |
| `status` | string | Modeled run status. |
| `conclusion` | string or null | Modeled run conclusion, when available. |
| `agent_start_status` | string | Modeled agent start state. |
| `failure_stage` | string or null | Modeled failure stage, when applicable. |
| `request_count` | integer or null | Modeled agent request count. |
| `inference_time_ms` | integer or null | Summed modeled proxy inference time in milliseconds. |
| `ai_credits` | number or null | Modeled AI credits in credits, not scaled units. |
| `usage` | object | Usage artifact availability and modeled GitHub API calls. |
| `jobs` | array | Modeled jobs for this attempt. |

Timestamps MUST use RFC 3339 format. Duration and clock fields in jobs are
integer milliseconds. The export's modeled request count, inference time, AI
credits, GitHub API calls, and job quantities are simulator projections fitted
to GitHub history observations where applicable. `ai_credits` is expressed in
credits with 0.0001-credit precision. Other topology and text are illustrative;
no field represents a live repository or production observation.

### 2.1 Job objects

Each item in `jobs` MUST contain:

| Field | Type | Meaning |
| --- | --- | --- |
| `id` | integer | Synthetic job identity. |
| `name` | string | Modeled job name. |
| `dependencies` | array of strings | Names of prerequisite jobs. |
| `dependency_ids` | array of integers | Identities of prerequisite jobs, corresponding to `dependencies`. |
| `created_at` | string | Job creation time as an RFC 3339 timestamp. |
| `started_at` | string | Job start time as an RFC 3339 timestamp. |
| `completed_at` | string | Job completion time as an RFC 3339 timestamp. |
| `queue_ms` | integer | Delay before the first runner job, in milliseconds; zero for other jobs. |
| `pickup_ms` | integer | Delay from job creation to start, in milliseconds. |
| `duration_ms` | integer | Job execution duration, in milliseconds. |

`queue_ms` and `pickup_ms` are distinct clocks and MUST NOT be combined or
interpreted as job execution duration.

For modeled chains, `conclusion` depends on `safe_outputs` and, when present,
`push_evals_state`, in that order. The `safe_outputs` and `evals` branches
depend on `detection` independently. Generator version `2` adds the missing
`safe_outputs` edge for chains with evals; the schema version is unchanged.

### 2.2 Usage object and missing data

`usage` MUST contain `present` (boolean) and `github_api_calls` (integer or
null). `missing_reason` MAY be present when usage is unavailable.

- If `present` is true, `github_api_calls` MUST be an integer. A value of zero
  means modeled usage is present and the modeled count is zero.
- If `present` is false, `github_api_calls` MUST be null and `missing_reason`
  MUST explain why the usage artifact is unavailable.
- A cancelled rerun that did not start the agent MUST use
  `missing_reason: "cancelled_before_agent"`. It MUST NOT inherit the first
  attempt's usage. Its request count, inference time, and AI credits are zero.
- An attempt whose session cannot be modeled MUST use
  `missing_reason: "session_not_modeled"`.

The `request_count`, `inference_time_ms`, and `ai_credits` fields are nullable
so unavailable modeled values are distinct from zero.

## 3. Command behavior

The `simulate-workload` command MUST require a scenario with `history`.
It MUST write the JSONL stream to standard output by default, or to the
explicitly selected local output file. It MUST NOT access GitHub or make
network calls. The same scenario input MUST produce byte-identical output.
