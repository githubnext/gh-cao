// The one gh-aw commit whose github/gh-aw/actions/setup provides the JavaScript
// work-queue CLI (work_queue_cli.cjs) to SelfCare's trusted queue jobs: the
// orchestrator's enqueue-worker job, the worker bind and finish jobs, and the
// Work Queue workflow. Workflow sources repeat this SHA literally because
// `uses:` takes no expressions; scripts/check-gh-aw-versions.mjs requires every
// github/gh-aw reference in a release-pinned workflow to be exactly this pin.
export const WORK_QUEUE_SETUP_ACTION = "github/gh-aw/actions/setup";
export const WORK_QUEUE_SETUP_SHA = "ea217c98f8f36e06b3a5efd37653166feed4e3e2";
export const WORK_QUEUE_SETUP_USES = `${WORK_QUEUE_SETUP_ACTION}@${WORK_QUEUE_SETUP_SHA}`;
// A separate destination keeps the CLI apart from the compiler's own setup tree.
export const WORK_QUEUE_SETUP_DESTINATION = "${{ runner.temp }}/gh-aw-work-queue/actions";
