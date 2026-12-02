---
title: Step 1 - Open the dashboard
prev:
  link: /gh-cao/setup-quickstarts/
  label: Before you start
next:
  link: /gh-cao/onboarding-set-up-local-cao/
  label: Set up local CAO
---

At the root of the control checkout, install the extension and start the
dashboard. A first launch has no monitored repositories; later launches
reuse your selections:

```bash
gh extension install githubnext/gh-cao
gh cao dashboard
```

:::tip[If extension installation fails]
If `gh extension install` fails (for example, in GitHub Codespaces), run the
[curl installer](cao-cli.md#control-plane-installer) from the same checkout.
It requires Bash, curl, Git, Node.js 24+, and an authenticated GitHub CLI 2.68+.

```bash
curl -fsSL https://raw.githubusercontent.com/githubnext/gh-cao/main/install-gh-cao.sh | bash
```

Once installation succeeds, run `gh cao dashboard`.
:::

Open the **Dashboard:** URL the command prints. Keep the terminal open while
you work; press **Ctrl-C** to stop. After launch, the remaining setup steps
use the dashboard. See [Open a local dashboard](setup-reference.md#open-a-local-dashboard-no-deployment)
for storage, refresh, and platform details.
