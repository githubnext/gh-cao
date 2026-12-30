# ADR 22774: Run SelfCare workers through the repository work queue

## Status

Draft

## Context

- Pull request 22774 (`selfcare-js-work-queue`, head `52bf15395d7b6e5e52590df62557b5a42116919a`) replaces SelfCare's `dispatch-workflow` safe output, which listed 22 workers with `max: 22`, in `.github/workflows/self-care.md`.
- The replacement is a custom safe-output job, `enqueue-worker`. Its `worker` input is a choice of the same 22 workflow IDs. The agent calls `enqueue_worker` once per worker it selects.
- The PR body says it replaces "the direct dispatch restored in #22738". Pull request 22738 is not in the local git history, so its content was not inspected.
- `docs/operations.md` at the PR head states that "the control plane does not implement a durable work queue". Each orchestrator and worker uses `cancel-in-progress: true`, which favors bounded failure over eventual delivery. The PR adds "SelfCare is the exception."
- Commit history on the branch records the path to the current design:
  - `d2f4391` added the queue. It pinned the JavaScript work-queue CLI to a `github/gh-aw` commit and ran a `work-queue.yml` cron every 30 minutes.
  - `eea9565` moved the CLI to the `github/gh-aw-actions/setup` release pinned in `cao.json`, "instead of a github/gh-aw commit".
  - `5c6c6d7` replaced the cron workflow with a `work_queue_maintain` job on every activated SelfCare run. Its message says this makes "every queue job take the CLI from the same gh-aw release".
  - `52bf153` upgrades gh-aw to v1.5.2, the first release whose `work_queue_cli.cjs` accepts `assignment_input`.
- Queue behavior in the diff:
  - The `enqueue-worker` job checks the precompute authorization, campaign state and worker eligibility. It defers any worker that still has `available` or `claimed` Work.
  - It submits one Work per remaining worker (graph `self-care-${run_id}`), then runs `dispatch-next` and `launch` with the `work_queue_dispatch` input.
  - Queue-launched workers bind in `work_queue_bind` before activation and record `completed` or `failed` in `work_queue_finish` after the agent, detection and safe outputs.
  - Each Work has one attempt. A failed or abandoned run cancels it, and a later orchestrator run may submit the worker again.
- Authority in the diff:
  - The `enqueue-worker` job and the `work_queue_maintain` job hold `contents: write` and `actions: write`.
  - The agent job holds neither, and the agent does not use a queue credential.
- `specs/control-architecture.md` adds normative `MUST` clauses for this queue path. `ARCHITECTURE.md`, `docs/operations.md` and `self-care/README.md` describe it.
- Pull request 22808 extends the `enqueue-worker` job. It also defers a worker with an open pull request whose body carries the worker's `gh-aw-workflow-id` marker, the marker each worker's own `skip-if-match` gate searches for. Without it, a launched worker bound a Claim, its gate skipped the agent, and finish recorded a failed Claim (worker run 50682571257). The job lists open pull requests through the REST list endpoint, so it gains `pull-requests: read`.
- The PR body lists what was not exercised live: `workflow_dispatch` with `return_run_details` from `github.token`, writes to the `work-queue` branch, and bind's provenance check against `GITHUB_SHA`.
- gh-aw v1.5.4 (github/gh-aw#91099) removed `work_queue_cli.cjs`. The first SelfCare run on v1.5.4 (run 50951574447) failed in `enqueue_worker` and `Maintain SelfCare work queue` with `cli_unavailable`. The driver now loads the same release's runtime modules in-process (`work_queue.cjs` `openQueue` over the `work_queue_git_store.cjs` Git ledger store, with launch, run-provenance and abandoned-run helpers from `work_queue_dispatcher.cjs` and `work_queue_reconcile.cjs`). The commands, the one-attempt limit and the ledger stay the same.

Not inferable from current pull request evidence: the failure or limitation of direct dispatch that motivated the queue; why the direct dispatch in #22738 was restored; why SelfCare was made an exception to the control-plane policy rather than changing that policy; and any rejected alternative beyond the commit history above.

## Decision

SelfCare requests its workers through the repository work queue on the `work-queue` branch of the control repository, not through the `dispatch-workflow` safe output.

- The agent calls only `enqueue_worker`, with a worker ID and no target, mode or envelope. It holds no queue credential.
- A trusted `enqueue-worker` job checks each request against the orchestrator's precompute evidence and defers a worker that still has `available` or `claimed` Work or an open pull request carrying its `gh-aw-workflow-id` marker. It submits one Work per remaining worker with the orchestrator run's standard dispatch envelope as the payload, then dispatches and launches Dispatches.
- The queue is driven by gh-aw's JavaScript work-queue runtime through the local action `.github/actions/work-queue`. That action pins `github/gh-aw-actions/setup` by commit SHA, with the release that `.github/workflows/cao.json` names (`gh-aw-version`) as its version comment. The authentication contract test requires that SHA to equal the `.github/aw/actions-lock.json` entry for that release.
- Queue-launched workers bind and finish in trusted jobs. The orchestrator's `work_queue_maintain` job releases Dispatches whose runs ended unfinished and launches pending Work on every activated run.
- `work_queue_maintain` runs after `enqueue_worker`, and both launch only Dispatches that are still `reserved`. The two jobs publish the same `dispatch-next` request as the run's dispatcher, so the queue returns the Dispatches the first job minted to the second.
- This queue is the control repository's one default queue: the `default` pool of the `work-queue` branch. Scheduled repository-local workflows join it by importing `shared/work-queue.md` and `shared/work-queue-schedule.md`. Their scheduled run submits one Work for the workflow instead of running the agent, and the queue launches the workflow with only the queue assignment. The LikeC4 architecture maintainer was the first; pull request 23052 adds the Wiremap Architecture Maintainer, Dashboard Authoring Corpus, CAO Java Backend Reimplementation, Docs Diagrams and Multi-Device Docs Tester.
- The queue launches with the job's `github.token`, so a launched run's actor is `github-actions[bot]`. A workflow that joins the queue therefore adds `github-actions[bot]` to `on.bots` and a `work_queue_dispatch` `workflow_dispatch` input. All six scheduled workflows do both.
- A scheduled or queue-launched run may reach the ledger only from the control repository's default branch. LikeC4 and Wiremap apply that limit to every run. The other four apply it only to scheduled and assigned runs, so a person's direct manual run may still use any branch and writes nothing to the queue. Any run dispatched by `github-actions[bot]` is limited to the default branch.
- Concurrent jobs may write the ledger. gh-aw's store pushes each commit with a lease on the branch head it read, and after a lost race reads the ledger again and plans again, up to a fixed number of attempts (`publishOnce` in `work_queue_store.cjs`, read at v1.5.6). The schedule job's check for pending Work is a separate read, which is safe because only a workflow's own scheduled run submits its Work and its concurrency group runs those one at a time.

Other control-plane campaigns keep direct `dispatch-workflow` dispatch and `cancel-in-progress` supersession.

## Alternatives Considered

1. **Direct `dispatch-workflow` dispatch (the pre-PR state, restored in #22738 per the PR body).** It keeps `cancel-in-progress` supersession and adds no durable queue state. The PR replaces it. Reason for rejection: Not inferable from current pull request evidence.
2. **Cron-driven recovery workflow (`work-queue.yml`, every 30 minutes, commit `d2f4391`).** Commit `5c6c6d7` replaced it with the orchestrator's `work_queue_maintain` job. The commit message says this makes every queue job take the CLI from the same gh-aw release.
3. **Queue CLI pinned to a `github/gh-aw` commit (`ea217c98f8`, commit `d2f4391`).** Commit `eea9565` replaced it with the release pin in `cao.json`. The PR body says queue jobs then use the release pinned in `cao.json` "the same as every other job".

## Consequences

**Positive**

- The agent job stays read-only. Queue writes run only in trusted jobs with the job-scoped `GITHUB_TOKEN`.
- A worker with `available` or `claimed` Work is deferred rather than submitted again. Pull request 22808 also defers a worker with an open pull request carrying its `gh-aw-workflow-id` marker, so its own `skip-if-match` gate does not skip a run that already holds a Claim.
- Abandoned Dispatches are recovered by the orchestrator's `work_queue_maintain` job, which runs on every activated SelfCare run.
- Run 50944348710 ran the two jobs in parallel and launched worker runs 50945088915 and 50945091350 for one Dispatch. The ordering lets the second job see the first job's launches, and the reserved-only rule then skips them. Running the jobs in parallel again would reintroduce the double launch, because both could read a Dispatch as `reserved` before either launches it.
- Every queue job gets the gh-aw runtime from one place, `.github/actions/work-queue`, at the commit SHA of the release `cao.json` names.
- The normative contract is recorded in `specs/control-architecture.md`.

**Negative**

- A durable queue branch (`work-queue`) is new persistent state in the control repository. The ledger is `work-queue.jsonl` on that branch.
- The worker set now lives in the `worker` input choices of `enqueue-worker` in `self-care.md`. Adding or removing a worker means editing that list, and the precompute reads it (per the `workflow-contract.md` change).
- The trusted `enqueue-worker` and `work_queue_maintain` jobs hold `contents: write` and `actions: write`. The direct dispatch path needed only the safe-output dispatch, so this widens write authority in trusted jobs. The PR does not justify that widening beyond the stated queue operations. Pull request 22808 adds `pull-requests: read` to `enqueue-worker` only, to list open pull requests for the deferral; the token is sent only to the API host of the run's GitHub server.
- The queue path is not exercised live. The PR body lists `workflow_dispatch` with `return_run_details` from `github.token`, writes to the `work-queue` branch and bind's provenance check against `GITHUB_SHA` as unverified.
- Each Work has one attempt. A failed run cancels its Work, and recovery depends on a later orchestrator run submitting the worker again.
- The driver's API host check is gh-aw's `work_queue_host.cjs`, not a copy in the driver.
- A scheduled queue workflow's work runs in a second, bot-dispatched run, and a failed launch of any workflow in the shared pool fails whichever queue job launched it.
- The `work_queue_enqueue` job of `shared/work-queue-schedule.md` also holds `contents: write` and `actions: write`, and every workflow that imports the file inherits it. LikeC4's scheduled run previously ran only its agent and read-only jobs. The job runs before activation on every run whose activation checks pass, because gh-aw makes activation need it and a skipped job would skip the agent. Its steps run only on a `schedule` event, and it can submit Work only for the importing workflow: the driver derives the worker from `GITHUB_WORKFLOW_REF` and refuses any workflow outside its registry of scheduled workers.
- Accepting `github-actions[bot]` as a dispatching actor widens who can trigger LikeC4: any workflow in this repository that dispatches it with `github.token` now passes its actor check, though the `skip-if-match` gate still applies. Such a run without `work_queue_dispatch` behaves as a direct manual run, and with one it must bind a Dispatch the queue issued for LikeC4.
- Pull request 23052 extends that widening to its five workflows. A dispatch by `github-actions[bot]` with an empty `work_queue_dispatch` takes the direct path and runs the agent, on the default branch only. The Multi-Device Docs Tester gains its first manual trigger and has no `skip-if-match` gate; the other four could already be dispatched manually by a user with write access. No workflow dispatches any of the five by name, except through the queue.
- Queue behavior now depends on the gh-aw JavaScript work-queue runtime release that `cao.json` names. The driver calls runtime modules that gh-aw does not document as a public API, so a gh-aw upgrade can break it, as v1.5.4 did by removing the CLI. The contract tests stub those modules and cannot detect such a change.
