---
name: "SelfCare"

run-name: "${{ github.event_name == 'schedule' && 'SelfCare · scheduled' || format('SelfCare · {0} · {1}', inputs.target_repo || github.repository, inputs.safe_output_mode || 'review') }}"

max-ai-credits: 200
max-daily-ai-credits: -1
timeout-minutes: 15

concurrency:
  group: "${{ github.workflow }}"
  job-discriminator: ${{ github.run_id }}
  cancel-in-progress: true

on:
  schedule: every 20 minutes
  workflow_dispatch:
    inputs:
      target_repo:
        type: string
      safe_output_repo:
        type: string
      max_repos:
        default: 1
        type: number
      rollout_percent:
        default: 100
        type: number
      safe_output_mode:
        default: "review"
        type: choice
        options:
          - review
          - live
      correlation_id:
        type: string
      central_repo:
        type: string
      control_plane_run_url:
        type: string
  permissions:
    contents: read
    actions: read

env:
  CAO_DEFAULT_TARGET_REPOSITORY: ${{ github.repository }}
  GH_AW_SAFE_OUTPUT_MODE: ${{ inputs.safe_output_mode || 'review' }}
  REVIEW_OUTPUT_REPO: ${{ inputs.safe_output_repo || github.repository }}
  SAFE_OUTPUT_REPO: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || '' }}
  TARGET_REPO: ${{ inputs.target_repo || '' }}

jobs:
  pre-activation:
    outputs:
      cao_authorized: ${{ steps.cao_admission.outputs.authorized == 'true' && steps.cao_precompute.outputs.authorized == 'true' }}
      cao_reason: ${{ steps.cao_precompute.outputs.reason || steps.cao_admission.outputs.reason }}
  # Recovery and launch loop of the work queue, once per activated run after the
  # agent, whatever its result: release Dispatches whose worker runs ended without
  # finishing, cancel unreachable Work, checkpoint the ledger, then dispatch and
  # launch pending Work of the default pool. It runs after enqueue_worker: both
  # jobs publish dispatch-next as this run's dispatcher with the same
  # parameters, so the queue treats the second as a repeat of the first and
  # returns the Dispatches the first minted. Run in parallel, both jobs launched
  # those Dispatches; run in order, maintain skips the ones enqueue launched.
  work_queue_maintain:
    name: Maintain work queue
    needs: [activation, agent, enqueue_worker]
    if: ${{ !cancelled() && needs.activation.result == 'success' }}
    runs-on: ubuntu-latest
    timeout-minutes: 15
    # The ledger branch needs contents: write; launching workers needs actions: write,
    # which also covers reading worker runs.
    permissions:
      actions: write
      contents: write
    steps:
      - name: Checkout CAO work queue
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          ref: ${{ github.workflow_sha }}
          path: .cao-work-queue
          sparse-checkout: |
            /.github/actions/work-queue/
            /.github/workflows/shared/work-queue.mjs
          sparse-checkout-cone-mode: false
          fetch-depth: 1
          persist-credentials: false
          token: ${{ github.token }}
      - name: Maintain the queue and launch pending Work
        uses: ./.cao-work-queue/.github/actions/work-queue
        with:
          command: maintain
        env:
          GH_AW_WORK_QUEUE_TOKEN: ${{ github.token }}

if: needs.pre_activation.outputs.cao_authorized == 'true'

imports:
  - uses: shared/control.md
    with:
      campaign: self-care
      role: orchestrator
      self_campaign: true
      read_repository: ${{ github.repository }}
      dispatch_max: 22
      orchestrator_credits: 200
      worker_credits_per_target: 5400
      read_actions: read
      read_contents: read

permissions:
  contents: read
  actions: read
  copilot-requests: write

engine: copilot

strict: true

checkout:
  github-token: ${{ github.token }}

tools:
  github:
    mode: gh-proxy
    min-integrity: approved
    toolsets: [repos, actions]

network:
  allowed:
    - defaults
    - github

safe-outputs:
  jobs:
    enqueue-worker:
      description: "Queue one SelfCare worker on the repository work queue. Call it once for each worker to run. A trusted job submits the Work, then dispatches and launches the default pool."
      # One call per worker option. gh-aw keeps only the first call when this is unset.
      max: 22
      runs-on: ubuntu-latest
      permissions:
        contents: write
        actions: write
        # Lists open pull requests: a worker that still has one is not enqueued.
        pull-requests: read
      inputs:
        worker:
          description: "SelfCare worker workflow ID"
          required: true
          type: choice
          options: [self-care-accessibility-checker, self-care-agent-discoverability, self-care-calesi-design-principles, self-care-cli-consistency, self-care-code-improvement, self-care-dashboard-data-schema, self-care-dashboard-debug-logging, self-care-dashboard-language-refactor, self-care-dashboard-performance, self-care-dashboard-review, self-care-data-acquisition-audit, self-care-database-architecture, self-care-docs-build-time-investigator, self-care-docs-maintainer, self-care-documentation-discoverability, self-care-glossary, self-care-pages-health, self-care-primer-brand-checker, self-care-reactive-ui-expert, self-care-server-go-logging, self-care-server-soc2, self-care-specs-maintainer]
      steps:
        - name: Checkout CAO work queue
          uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
          with:
            ref: ${{ github.workflow_sha }}
            path: .cao-work-queue
            sparse-checkout: |
              /.github/actions/work-queue/
              /.github/workflows/shared/work-queue.mjs
            sparse-checkout-cone-mode: false
            fetch-depth: 1
            persist-credentials: false
            token: ${{ github.token }}
        - name: Download CAO control precompute
          uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333  # v8.0.2
          with:
            name: cao-control-precompute
            path: ${{ runner.temp }}/cao-work-queue-precompute
        - name: Submit and launch SelfCare workers
          uses: ./.cao-work-queue/.github/actions/work-queue
          with:
            command: enqueue
          env:
            GH_AW_WORK_QUEUE_TOKEN: ${{ github.token }}
            CAO_PRECOMPUTE: ${{ runner.temp }}/cao-work-queue-precompute/control-precompute.json
  threat-detection: false

source: githubnext/gh-cao@a4b937e2ee4e540d3ccce1377f8943315670f33d
---

# SelfCare

## Discovery

This operation is exclusively for `githubnext/gh-cao`. Select that repository only when its precomputed candidate mode is `live`. Treat every other repository and every non-live candidate as ineligible, regardless of apparent need, and record the skip reason in the standard report. Never promote a `review` candidate to `live`.

The single eligible repository contains the documentation site and dashboard maintained by the SelfCare workers. Do not discover, rank, or dispatch work to any other repository.

## Workers

- `self-care-accessibility-checker`: audits the rendered documentation site with axe-core, keyboard traversal, and browser evidence, then publishes one prioritized accessibility issue.
- `self-care-agent-discoverability`: starts from the published `/cao/` route and verifies that procedural, bounded metric, targeted query, and bulk-analysis tasks choose skills, Activity artifacts, MCP, and PostgreSQL without UI scraping.
- `self-care-calesi-design-principles`: checks domain-owned contracts, adapter isolation, faithful local implementations, multi-adapter conformance and governed extension delivery, then proposes one tested bounded Go fix. Dispatch only if the precomputed worker policy explicitly enables it.
- `self-care-cli-consistency`: inventories every CLI command and continuously removes one evidenced duplication or ownership violation per draft PR across the Actions runtime, native operator CLI, server starter, and microservices, without legacy support.
- `self-care-code-improvement`: extracts one evidenced duplicated dashboard UI construct into a tested reusable component and opens one focused draft pull request.
- `self-care-dashboard-performance`: rotates through trace-backed CFO, CTO, and CSO Lighthouse bottlenecks and opens one focused draft pull request.
- `self-care-dashboard-debug-logging`: instruments one evidenced dashboard JavaScript subsystem with category-filtered, privacy-preserving debug logging and opens one focused draft pull request.
- `self-care-dashboard-data-schema`: compares deterministic canonical model and storage definitions with the normative specification and opens one focused documentation correction when a contradiction is evidenced; it never infers operational schemas from the synthetic Pages demo.
- `self-care-dashboard-review`: uses deterministic checks and CFO, CSO, and CTO browser journeys to assess dashboard correctness, decision support, efficiency, and usability.
- `self-care-docs-build-time-investigator`: analyzes Documentation Pages workflow timing evidence and opens one issue with a non-repeating caching or dashboard build-speed improvement.
- `self-care-docs-maintainer`: scans recent merged pull request diffs and ADR changes, verifies them against current repository files, and opens one focused draft pull request for an evidenced documentation correction.
- `self-care-documentation-discoverability`: audits the deployed `llms.txt` entry point against ten bounded development tasks and maintains one issue for deterministic routing defects.
- `self-care-glossary`: scans recent merged pull requests and default-branch code changes, then opens one focused draft pull request when repository evidence supports a glossary update.
- `self-care-data-acquisition-audit`: reviews gh-aw logs, GitHub API access, predownloads, indexing, and caching, then opens one focused draft pull request when the acquisition audit is stale.
- `self-care-database-architecture`: maintains the diagram-rich cloud-architect data architecture guide against current specifications and implementation boundaries, then opens one documentation-only draft PR for material drift.
- `self-care-dashboard-language-refactor`: replaces one over-specialized dashboard view with tested reusable subcomponents configured through Dashboard Language and opens one focused draft pull request.
- `self-care-pages-health`: audits every synthetic Pages demo view under desktop, mobile, and low-bandwidth profiles and opens a focused draft PR with validated JavaScript quick wins; demo UI evidence does not establish operational freshness or completeness.
- `self-care-primer-brand-checker`: audits the dashboard against retrieved Primer brand guidance and opens one focused draft pull request when an evidenced presentational fix is available.
- `self-care-reactive-ui-expert`: maintains the reactive UI skill, migrates JavaScript-produced view sources to request-scoped dashboard queries, reviews recent dashboard JavaScript changes, and replaces evidenced imperative DOM updates with owned reactive elements, data binding, and effects.
- `self-care-server-go-logging`: refactors one Go server subsystem with privacy-preserving internal logging and focused unit tests that use real code without mocks, then opens one focused draft pull request.
- `self-care-server-soc2`: reassesses bounded Go server SOC 2 readiness daily when no PR from this worker remains open, publishes evidence, and proposes at most three compatible verified code fixes in one focused draft PR.
- `self-care-specs-maintainer`: scans recently merged pull requests for behavior changes missing from the normative specifications and opens one focused draft pull request that fixes them in W3C specification style.

For a selected `live` target, dispatch every enabled worker whose cadence limit below allows it. Every worker has one. Require a matching `worker_workflows` entry with `configured` equal to the workflow ID, `policy_enabled == true` and `eligible == true` in `/tmp/gh-aw/agent/control-precompute.json` before each dispatch; missing or disabled entries are ineligible and must be recorded as skipped, never enabled by the agent. Dispatch `self-care-accessibility-checker`, `self-care-agent-discoverability`, `self-care-calesi-design-principles`, `self-care-cli-consistency`, `self-care-code-improvement`, `self-care-dashboard-debug-logging`, `self-care-dashboard-language-refactor`, `self-care-dashboard-performance`, `self-care-dashboard-review`, `self-care-docs-build-time-investigator`, `self-care-primer-brand-checker`, `self-care-reactive-ui-expert`, `self-care-server-go-logging`, `self-care-dashboard-data-schema`, `self-care-data-acquisition-audit`, `self-care-docs-maintainer`, `self-care-glossary`, and `self-care-specs-maintainer` only when no run of the respective workflow is queued, in progress, or started during the preceding 24 hours, whatever its result. Inspect at most the ten most recent runs of each workflow to make this decision. Dispatch `self-care-documentation-discoverability` only when no run of that workflow is queued, in progress, or started during the preceding seven days. Inspect at most its ten most recent runs. Dispatch `self-care-pages-health` only when no run of that workflow is queued, in progress, or started during the preceding six hours. Inspect at most the 20 most recent Pages Health workflow runs to make this decision. If any run history is unavailable or ambiguous, fail closed by not dispatching the affected cadence-limited worker and record the incomplete cadence check. Never dispatch any worker in review mode or for another repository.

Read each cadence-limited workflow's history on its own with `gh run list --repo <target> --workflow <workflow-id>.lock.yml --limit 10 --json databaseId,status,conclusion,createdAt,event` (`--limit 20` for Pages Health). Run these reads one after another, in one shell loop: `for worker in <workflow-ids>; do echo "--- $worker"; gh run list ...; done`. Never run them in parallel or issue them as simultaneous tool calls: many `gh` calls at once crash the sandbox's `gh` proxy, and every later read then fails. Do not list runs across workflows or use a limit above 100: the extra pages use numeric repository routes, which the sandbox proxy denies.

## Dispatch execution

Dispatch `self-care-database-architecture` only when no run is queued, in
progress, or started during the preceding 24 hours. Inspect at most its ten
most recent runs, including failed and cancelled runs. If history is
unavailable, truncated before the time boundary, or ambiguous, fail closed
by deferring this worker and recording the incomplete cadence check. Its
pre-activation check skips while its own guide PR is open. Include its daily
eligibility and confirmed dispatch/defer reason in `Outcome`.

Dispatch `self-care-server-soc2` only when no run is queued, in progress, or
started during the preceding 24 hours. Inspect at most its ten most recent
runs, including failed and cancelled runs. If history is unavailable,
truncated before the time boundary, or ambiguous, fail closed by deferring
this worker and recording the incomplete cadence check. The worker's
pre-activation check skips assessment while its own PR remains open. Include its daily eligibility
and confirmed dispatch/defer reason in `Outcome`.

## Queue execution

SelfCare runs its workers through the default pool of the repository work queue. In this workflow "dispatch a worker" means requesting one Work item for it with the `enqueue_worker` safe-output tool. No `dispatch-workflow` tool is configured; never use `gh workflow run` or the Actions workflow-dispatch API.

1. When the sole target is not selected in `live` mode, the campaign is disabled, or precompute reports `repo_error`, call no `enqueue_worker` and finish with the `noop` or `report_incomplete` that `shared/control.md` requires.
2. Call `enqueue_worker` once for each worker you decided to dispatch, with `worker` set to its workflow ID. When using the CLI transport, pass the arguments as one inline JSON argument: `safeoutputs enqueue_worker '{"worker":"<workflow ID>"}'`. Never pipe `safeoutputs` output to `head` or another truncating consumer, and never run the calls in the background. Do not pass a target, mode, or envelope: the trusted job builds the standard dispatch envelope for this run and the live control repository.
3. After the agent finishes, the trusted job submits one Work per requested worker (graph `self-care-${{ github.run_id }}`, node key and worker profile equal to the workflow ID), then dispatches and launches the default pool. It defers a worker whose earlier Work is still available or claimed or that still has an open pull request, and this run's `work_queue_maintain` job launches pending Work and recovers abandoned runs.

Count a worker as dispatched only after `enqueue_worker` confirms that its request was recorded; this confirms the queue request, not admission, launch, or worker completion. Queue deferrals happen after the agent; do not report them as agent decisions. If an `enqueue_worker` call fails or its result is unconfirmed, record that worker as deferred and call the configured `report_incomplete` safe-output tool without retrying it. If no workers are eligible, call the configured `noop` safe-output tool. A prose report alone is not a terminal safe output, and must not claim that an unconfirmed worker was dispatched.

## Completion

Finish with the standard orchestrator report inherited from `shared/control.md`. Preserve `Scope`, `Repository Decisions`, `Workers`, `Dispatches`, and `Outcome`, including every standard field. Use exact precomputed totals for repositories scanned and distinguish eligible, selected, skipped, and deferred repositories. Use `0`, `none`, or `not applicable` for every empty field.

In `Outcome`, additionally state whether the sole authorized target was selected and its resolved mode, which registered workers were disabled or missing from precomputed policy, which daily-limited workers were eligible and whether each was dispatched when the mode was `live`, whether the documentation discoverability worker was weekly-eligible and dispatched when applicable, and whether the Pages Health worker was six-hour-eligible and dispatched when applicable.

{{#runtime-import? .github/cao/self-care.md}}
