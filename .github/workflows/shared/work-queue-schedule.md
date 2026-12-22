---
# Scheduled side of the control repository's work queue, for a workflow that
# also imports shared/work-queue.md. Its scheduled run does not run the agent:
# once the workflow's activation checks pass, this job submits one Work for
# the workflow and launches the default pool, which starts the workflow as a
# workflow_dispatch run carrying `work_queue_dispatch`.
jobs:
  work_queue_enqueue:
    name: Enqueue scheduled Work
    # Needs activation, which a scheduled run skips, so that activation never
    # waits for this job on any other run.
    needs: [pre_activation, activation]
    if: ${{ !cancelled() && github.event_name == 'schedule' && needs.pre_activation.outputs.activated == 'true' }}
    runs-on: ubuntu-latest
    timeout-minutes: 10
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
      - name: Enqueue scheduled Work
        uses: ./.cao-work-queue/.github/actions/work-queue
        with:
          command: schedule
        env:
          GH_AW_WORK_QUEUE_TOKEN: ${{ github.token }}
---
