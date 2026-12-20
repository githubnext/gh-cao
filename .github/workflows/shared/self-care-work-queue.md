---
# SelfCare worker side of the repository work queue. A run launched by the
# queue carries `work_queue_dispatch`; it binds before the agent and records
# its outcome after it. Direct runs leave the input empty and skip both writes.
jobs:
  work_queue_bind:
    name: Bind work queue Dispatch
    needs: [pre_activation]
    # Runs for direct runs too (as a no-op): activation needs it to succeed.
    if: ${{ needs.pre_activation.result == 'success' }}
    runs-on: ubuntu-latest
    timeout-minutes: 5
    permissions:
      contents: write
      actions: read
    outputs:
      dispatch_id: ${{ steps.bind.outputs.dispatch_id }}
      activated: ${{ needs.pre_activation.outputs.activated }}
      cao_authorized: ${{ needs.pre_activation.outputs.cao_authorized }}
    steps:
      - name: Checkout SelfCare work queue driver
        if: ${{ inputs.work_queue_dispatch != '' }}
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          ref: ${{ github.workflow_sha }}
          path: .cao-work-queue
          sparse-checkout: |
            /.github/workflows/shared/self-care-work-queue.mjs
          sparse-checkout-cone-mode: false
          fetch-depth: 1
          persist-credentials: false
          token: ${{ github.token }}
      - name: Set up gh-aw work queue CLI
        if: ${{ inputs.work_queue_dispatch != '' }}
        uses: github/gh-aw/actions/setup@ea217c98f8f36e06b3a5efd37653166feed4e3e2
        with:
          destination: ${{ runner.temp }}/gh-aw-work-queue/actions
      - name: Bind work queue Dispatch
        id: bind
        env:
          GH_AW_WORK_QUEUE_TOKEN: ${{ github.token }}
          WORK_QUEUE_DISPATCH: ${{ inputs.work_queue_dispatch }}
        run: |
          if [ -z "$WORK_QUEUE_DISPATCH" ]; then
            echo "[work-queue] Direct run; no Dispatch to bind."
            echo "dispatch_id=" >> "$GITHUB_OUTPUT"
            exit 0
          fi
          node .cao-work-queue/.github/workflows/shared/self-care-work-queue.mjs bind
  work_queue_finish:
    name: Finish work queue Dispatch
    needs: [work_queue_bind, agent, detection, safe_outputs]
    detection-gate: status-only
    if: ${{ always() }}
    runs-on: ubuntu-latest
    timeout-minutes: 5
    permissions:
      contents: write
    env:
      WORK_QUEUE_DISPATCH_ID: ${{ needs.work_queue_bind.outputs.dispatch_id }}
    steps:
      - name: Checkout SelfCare work queue driver
        if: ${{ env.WORK_QUEUE_DISPATCH_ID != '' }}
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          ref: ${{ github.workflow_sha }}
          path: .cao-work-queue
          sparse-checkout: |
            /.github/workflows/shared/self-care-work-queue.mjs
          sparse-checkout-cone-mode: false
          fetch-depth: 1
          persist-credentials: false
          token: ${{ github.token }}
      - name: Set up gh-aw work queue CLI
        if: ${{ env.WORK_QUEUE_DISPATCH_ID != '' }}
        uses: github/gh-aw/actions/setup@ea217c98f8f36e06b3a5efd37653166feed4e3e2
        with:
          destination: ${{ runner.temp }}/gh-aw-work-queue/actions
      - name: Finish work queue Dispatch
        if: ${{ env.WORK_QUEUE_DISPATCH_ID != '' }}
        env:
          GH_AW_WORK_QUEUE_TOKEN: ${{ github.token }}
          ACTIVATED: ${{ needs.work_queue_bind.outputs.activated }}
          CAO_AUTHORIZED: ${{ needs.work_queue_bind.outputs.cao_authorized }}
          AGENT_RESULT: ${{ needs.agent.result }}
          DETECTION_RESULT: ${{ needs.detection.result }}
          SAFE_OUTPUTS_RESULT: ${{ needs.safe_outputs.result }}
        run: node .cao-work-queue/.github/workflows/shared/self-care-work-queue.mjs finish
---

Queue-launched runs of this worker carry the standard dispatch envelope; deterministic jobs bind and finish the work queue Dispatch. Follow the mission exactly as for a direct dispatch and never call work-queue commands yourself.
