---
title: CAO Operations in GitHub Projects
description: Navigate the CAO Operations project and preview canonical evidence.
---

[CAO Operations](https://github.com/orgs/githubnext/projects/156) is an
operations dashboard, not authority: it cannot admit, dispatch, enable, or
change configured modes.

| Surface | Use |
| --- | --- |
| [Needs attention](https://github.com/orgs/githubnext/projects/156/views/12) | Start here: priority board for blockers and P3 human reviews and decisions. |
| [Factory](https://github.com/orgs/githubnext/projects/156/views/21) | Separate table groups for CAO campaigns, CAO workflows, and monitored workflows; sort by health and failure streak. |
| [Cost](https://github.com/orgs/githubnext/projects/156/views/20) | Ranked by observed AIC; partial capture, not seven-day totals. |
| [Value](https://github.com/orgs/githubnext/projects/156/views/19) | Measured outcomes in native units. |
| [Targets](https://github.com/orgs/githubnext/projects/156/views/24) | Configured repos by mode, not proof of authority; rows add 7-day CAO-output delivery, adoption and rejection. |

## Inventory drift check

Compares Campaign, CAO workflow, and Target rows with policy rows, modes, and
Disabled state. Exit 2 means drift. `projects-inventory.yml` runs it weekly
with the read-only `CAO_PROJECTS_READ_TOKEN` secret and fails if unset.

```sh
gh project item-list 156 --owner githubnext --format json --limit 1000 > items.json
node scripts/projects-report.mjs inventory POLICY_SHA items.json
```

## Read-only report

Save a canonical `/api/v1/query` `QueryResponse` for the named sources in
`scripts/projects-report.mjs` (one bounded request). Policy is read from the
reviewed commit `POLICY_SHA`, not the working tree.

```sh
node scripts/projects-report.mjs OWNER/REPO POLICY_SHA QUERY_RESPONSE_JSON > projects-report.json
```

Append a closed UTC week's Monday date (`YYYY-MM-DD`) for a dry-run publication
plan instead. Candidate keys are stable across revisions and independent of row
order. Weekly status is held without verified window and scope.

Append `MANAGED_ROWS_JSON` after the week to preview reconciliation against an
explicit inventory: `{ destination, rows: [{ key, itemId, asOf, revision, fields }] }`.
Use a single evidence stream and its verified managed-row ledger. The preview
rejects duplicate mappings, holds older/conflicting evidence, and never deletes
rows. A checkpoint advances evidence without editing Project fields.

The preview uses no write token. Partial, stale, paginated, and unavailable
sources are held. Configured policy is not observed admission; a raw outcome
difference is not comparable movement.

The Project's native workflows add newly matching open `gh-cao` issues
labeled `cao-maintenance` or `cao-evolution`, set Done on close or merge, and
return reopened items to Todo. They do not dispatch CAO or close source issues
when someone edits a Project field.

Automatic publication still requires a dedicated Project writer, validated
Project audience and evidence scope, and an idempotent row identity and retention
strategy. Keep human-owned planning and status fields out of the publisher's
write surface. Do not archive measurement rows used by Insights. For future
weekly charts, each series needs either its own numeric chart or one number
field with a distinct series category; Insights does not accept two summed
number fields on the same axis. The CAO webhook gateway supports Projects for
discovery only; it does not activate workflows from board events.
