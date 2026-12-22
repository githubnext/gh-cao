# ADR 22875: Read work queue files on demand through the GitHub App

## Status

Draft

## Context

Repository inventory records declaration status and, independently, the
[activity aggregates described in ADR 22876](22876-read-work-queue-ledger-snapshots.md).
Those summaries support fleet comparisons but cannot show the settings or
retained records behind one repository's queue. A repository's presence in
inventory does not establish a viewer's right to read its files.

## Decision

For [PR #22875](https://github.com/githubnext/gh-cao/pull/22875), keep file
inspection separate from collection. [`GET /api/v1/work-queue`](../server/spec/work-queue.tsp)
uses the selected repository's GitHub App installation and shares the
installation read budget with repository memory. With OAuth configured,
the control repository relies on dashboard access. Other repositories
require a successful viewer `pull` permission check on the exact repository.

The [resolver](../server/internal/workqueue/snapshot.go) reads
`.github/workflows/aw.json` at `HEAD` (1 MiB limit). Only an explicit
`work_queue` object triggers a read
of `work-queue.jsonl` at the resolved `work-queue` branch commit (8 MiB
limit). The explorer returns settings and ledger text with
`Cache-Control: no-store`; it neither replays nor mutates the queue.

## Alternatives Considered

Persisting raw files alongside aggregates would avoid repeated GitHub reads
but retain potentially sensitive work payloads beyond the request. A separate
explorer budget would let two readers independently spend the same installation
quota.

## Consequences

Viewers can inspect retained evidence without copying raw queue payloads
into canonical storage. Inspection depends on GitHub availability and can
compete with memory reads.
Throttling returns 429 with `Retry-After`; oversized or unreadable files
return 503. Neither is evidence of an absent declaration (null snapshot) or
an unpublished branch (null ledger). Only the ledger carries a commit, so
the two files need not represent the same instant or inventory refresh.
