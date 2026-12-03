---
title: Try your first automation (optional)
description: Pick a workflow or campaign in the CAO Marketplace and run a bounded review without writing to the target repository.
prev:
  link: /gh-cao/onboarding-explore/
  label: Explore what CAO found
next:
  link: /gh-cao/setup-reference/
  label: Optional setup and reference
---

## Prepare the control checkout

Monitoring stays in the dashboard: its setup and repository-selection actions
use `gh cao init` and `gh cao repos add`. You don't need `gh cao setup` just to
monitor repositories.

Before your first Marketplace installation, use a configured GitHub control
checkout with the shared CAO runtime. If the intended checkout isn't configured
yet, run [`gh cao setup`](cao-cli.md#guided-runtime-preparation) from its root.
Keep the target scope to the exact approved `OWNER/REPOSITORY` and choose
authentication for that scope. Setup does not install or run automation.

From that same control checkout, launch `gh cao dashboard` so Marketplace
**Add** installs into the intended checkout.

## Pick and add from Marketplace

1. In your **local CAO dashboard**, open **Updates > Marketplace**. Pick a
   listing that fits your goal, such as a recurring status report or a
   maintenance review. You don't need to author anything if a listing fits.
2. Open the item and check what it reads, where its outputs go, whether it
   has a schedule, and what credentials it needs.
3. Select **Add** and confirm. The dialog's info icon shows
   `gh cao add <source>@<commit>`. CAO calls `gh aw add` underneath and
   registers the item in CAO policy. **Add** installs into the local control
   checkout only. It doesn't commit, push, enable, or run the item.

## Set up writes for review

Start with one explicitly approved target and send review outputs to the
**control repository**. Agent tools read the target; a separate safe-output
step can write only what the workflow declares, such as a review issue.
Review mode can create that issue; it isn't a dry run. The target doesn't
need write access for this setup.

Before publishing, review the workflow, generated files, policy, and
credentials together. Check the target scope, output destination, and
triggers, including any schedule. If the run needs credentials beyond the
built-in Actions token, follow [Authentication](authentication.md#choose-cross-repository-authentication)
and keep read access separate from write access. Use a private control
repository for private or internal evidence.

## Run a first workflow or campaign

- **Standalone workflow.** Use **Add** if your Marketplace lists a workflow
  that already declares the CAO standalone control import. Not every catalog
  workflow is designed for cross-repository CAO execution. If you don't see a
  suitable one, follow the [Daily Repo Status quickstart](setup/quickstart.md)
  to install a ready-made CAO workflow without authoring one. Run one review
  against a repository other than the control repository. Check **Actions**
  and **Issues** in the control repository for the run and its report or no-op
  explanation. Expand to another target only after reviewing the first result.
- **Campaign: Repo Assist.** Install it with **Add**. Use the
  [Repo Assist walkthrough](repo-assist-quickstart.md#1-install-the-campaign)
  for the policy, publication, and run steps; skip its install command if
  you've already added it in Marketplace. Try only the maintenance worker
  against one approved target in **review** mode. Check the orchestrator and
  worker runs in the control repository and inspect any review issue there.
  Keep the schedule paused unless you intend recurring runs.

Marketplace installation is in the dashboard. The linked guides cover
publication and dispatch outside Marketplace. Writing back to a target is a
separate [live rollout decision](rollout-and-routing.md), not part of this
first review.
