---
title: Step 3 - Add repositories to monitor
prev:
  link: /gh-cao/onboarding-set-up-local-cao/
  label: Set up local CAO
next:
  link: /gh-cao/onboarding-overview/
  label: Watch the Overview
---

<span id="step-3---add-repositories-to-monitor"></span>

<div class="onboarding-example">
<div>

The Welcome page now shows **Add repositories to monitor**. CAO monitors the
existing Agentic Workflows in these repositories without moving or changing
them. Select **Add repositories**.

The picker suggests your current checkout first, but does not select it.
Choose it, or type an exact `OWNER/REPOSITORY` or wildcard such as `OWNER/*` and select
the matching repositories. Wildcards resolve once to the repositories you can
access now; future repositories are not added. Select **Add repositories** to
approve. The info icon shows the `gh cao repos add` command that will run.

Repositories are added to local CAO policy in **review** mode and to the
dashboard's monitoring list. Add more at any time from the **+** menu in the
header or from **Repositories**.

</div>

![Add repositories dialog with a checkmark beside the selected current checkout.](./assets/onboarding/onboarding-add-repositories-dialog-light.png)
![Add repositories dialog with a checkmark beside the selected current checkout.](./assets/onboarding/onboarding-add-repositories-dialog-dark.png)

</div>
