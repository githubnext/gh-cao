---
title: Set Up with Fine-Grained PATs
description: Install a CAO control plane with one owner-scoped read/write token pair when your repository scope and permissions require them.
---

Use this path when a suitable GitHub App is unavailable and you meet the
[PAT eligibility checks](authentication.md#fine-grained-pat-fallback):
existing repository access, organization approval, supported APIs, exact
owner-scoped selections, and manual expiration/rotation. Never use a classic PAT.
On GitHub.com, GHE.com, and supported GHES versions, CAO recognizes fine-grained
PATs by the `github_pat_` prefix. This format check does not establish that the
host permits the requested API or internal-repository access; check the
[host-specific compatibility guidance](setup-compatibility.md#github-enterprise-server)
and verify the exact selected repository scope.

> [!IMPORTANT]
> Existing repository access does not authorize token setup. A coding agent must show the dry-run plan and ask before opening PAT creation pages, storing tokens, committing, or pushing.

## Install

Complete [Step 1 of Set Up CAO](setup-reference.md#step-1---install-cao):
install the extension and enter a clean default-branch control checkout.
That guide covers creating versus cloning the repository and the
[SAML installer fallback](cao-cli.md#control-plane-installer).
From the control checkout:

```bash
CONTROL_REPO="acme/central-agentic-ops"
TARGET_REPO="acme/example-service"

gh cao setup
```

At **Repositories**, enter the exact value of `$TARGET_REPO`; the control
repository stays included. Choose **`token`** when prompted.
Setup prepares validation, shared runtime and missing baseline policy,
then guides scoped token creation. Operational dashboards use the Go server;
Pages is a synthetic-only demo.
For the operational dashboard, require restricted access for non-public evidence.

## Configure the Tokens

Guided setup shows each owner-scoped token plan before requesting a secret.
For credential-only changes after setup, inspect a dry run before applying:

```bash
gh cao setup auth token \
  --repo "$CONTROL_REPO" \
  --write-repository "$CONTROL_REPO" \
  --expires-in 30 \
  --dry-run

gh cao setup auth token \
  --repo "$CONTROL_REPO" \
  --write-repository "$CONTROL_REPO" \
  --expires-in 30
```

Configure only repositories under the control repository's owner. Multi-org
support is available only through GitHub Apps. Setup stores
`GH_AW_GITHUB_READ_PAT` and `GH_AW_GITHUB_WRITE_PAT` as repository secrets.
Workflows reference that pair directly, with no slots, token maps, deployment
environments or separate dispatch PATs. Read and write scope remain separate;
write tokens never enter read-only or agent jobs.

When upgrading, create the pair before merging the updated workflows.
Earlier slot secrets and mapping variables remain available for rollback.
See [Upgrade and rollback](control-plane-authentication.md#upgrade-and-rollback)
and [Configure a fine-grained token](control-plane-authentication.md#configure-a-fine-grained-token)
for secure prompts and interrupted-setup recovery. Token setup does not enable
a campaign.

## Validate and Commit

```bash
gh cao doctor
gh aw doctor --repo "$CONTROL_REPO" --dir .
git diff --check
```

Follow [Publish and open your dashboard](setup-reference.md#step-3---publish-and-open-your-dashboard).
Guided publication requires separate approval; declining or unattended setup
leaves files local. Review and stage only CAO files, never unrelated changes or
secrets. Publication is not proof that collection or deployment has completed.

Credential setup is complete when the policy parses, the
read/write pair covers the exact same-owner repositories, and `gh aw doctor` reports no blocking
installation error. Before live activation, complete the current-revision
dashboard, review, and live checks in
[Validate before activation](control-plane-authentication.md#validate-before-activation).

## Next: Add a Campaign

Campaign selection, installation, enablement, and the first review run are a separate change. Use [Browse campaigns](catalog.md) or ask an agent to use the `central-agentic-ops` skill to add a campaign.
