---
title: Set Up CAO
description: Open the local dashboard once, then onboard from the UI by setting up local CAO, adding repositories to monitor, and inspecting evidence.
prev: false
next:
  link: /gh-cao/onboarding-open-dashboard/
  label: Open the dashboard
---

After launching the dashboard, use it to set up local CAO, add repositories to
monitor, and inspect workflow evidence. **Monitoring is read-only.** The
dashboard runs on your machine and reads only repositories you select and
already have access to. Setup and repository selection change only local files
after you approve them. The confirmation dialog's info icon shows exactly what
will run.

You don't need to set up new credentials or run automation to start monitoring.
Onboarding doesn't publish workflows, trigger runs, or write to GitHub. If you
enable automation later, it runs in the control repository and keeps reads
separate from writes. See [Where CAO runs and what it can access](setup-reference.md#where-cao-runs-and-what-it-can-access).

## Before you start

- [GitHub CLI](https://cli.github.com) signed in to GitHub.com
  (`gh auth status`; run `gh auth login` if needed).
- Docker or Podman running. The dashboard starts and manages its own local
  PostgreSQL container.
- A local checkout of your **control repository**: any repository you can
  write, including a new private one. CAO keeps its policy there.
