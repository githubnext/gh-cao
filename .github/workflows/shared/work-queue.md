---
# Worker side of the control repository's work queue. A run launched by the
# queue carries `work_queue_dispatch`; it binds before the agent and records
# its outcome after it. Direct runs leave the input empty and skip both writes.
jobs:
  work_queue_bind:
    name: Bind work queue Dispatch
    needs: [pre_activation]
    # Runs for direct runs too, with both steps skipped: activation needs it to
    # succeed. Skipped on a scheduled run, which keeps activation and the agent
    # from running: a workflow that also imports shared/work-queue-schedule.md
    # enqueues itself from its schedule instead.
    if: ${{ needs.pre_activation.result == 'success' && github.event_name != 'schedule' }}
    runs-on: ubuntu-latest
    timeout-minutes: 5
    permissions:
      contents: write
      actions: read
    outputs:
      dispatch_id: ${{ steps.bind.outputs.dispatch_id }}
      work_id: ${{ steps.bind.outputs.work_id }}
      claim_id: ${{ steps.bind.outputs.claim_id }}
      activated: ${{ needs.pre_activation.outputs.activated }}
      cao_authorized: ${{ needs.pre_activation.outputs.cao_authorized }}
    steps:
      - name: Checkout CAO work queue
        if: ${{ inputs.work_queue_dispatch != '' }}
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
      - name: Bind work queue Dispatch
        id: bind
        if: ${{ inputs.work_queue_dispatch != '' }}
        uses: ./.cao-work-queue/.github/actions/work-queue
        with:
          command: bind
        env:
          GH_AW_WORK_QUEUE_TOKEN: ${{ github.token }}
          WORK_QUEUE_DISPATCH: ${{ inputs.work_queue_dispatch }}
  work_queue_finish:
    name: Finish work queue Dispatch
    needs: [work_queue_bind, agent, detection, safe_outputs]
    detection-gate: status-only
    if: ${{ always() && github.event_name != 'schedule' }}
    runs-on: ubuntu-latest
    timeout-minutes: 5
    permissions:
      contents: write
    env:
      WORK_QUEUE_DISPATCH_ID: ${{ needs.work_queue_bind.outputs.dispatch_id }}
    steps:
      - name: Checkout CAO work queue
        if: ${{ env.WORK_QUEUE_DISPATCH_ID != '' }}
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
      - name: Finish work queue Dispatch
        if: ${{ env.WORK_QUEUE_DISPATCH_ID != '' }}
        uses: ./.cao-work-queue/.github/actions/work-queue
        with:
          command: finish
        env:
          GH_AW_WORK_QUEUE_TOKEN: ${{ github.token }}
          ACTIVATED: ${{ needs.work_queue_bind.outputs.activated }}
          CAO_AUTHORIZED: ${{ needs.work_queue_bind.outputs.cao_authorized }}
          AGENT_RESULT: ${{ needs.agent.result }}
          DETECTION_RESULT: ${{ needs.detection.result }}
          SAFE_OUTPUTS_RESULT: ${{ needs.safe_outputs.result }}
# gh-aw's safe-output footer names the bound Work and Claim: the safe_outputs
# job reads them from the bind job. A direct run binds nothing and leaves both
# empty, which omits the footer line.
safe-outputs:
  needs: [work_queue_bind]
  env:
    GH_AW_WORK_QUEUE_WORK_ID: ${{ needs.work_queue_bind.outputs.work_id }}
    GH_AW_WORK_QUEUE_CLAIM_ID: ${{ needs.work_queue_bind.outputs.claim_id }}
---

Deterministic jobs bind and finish this run's work queue Dispatch. Follow the mission exactly as for a direct run and never call work-queue commands yourself.
