# ADR 21979: Invoke gh-aw through its CLI instead of importing its Go packages

## Status

Draft

## Context

- Pull request 21979 (`copilot/upgrade-gh-aw-142`, head `106e0a20a7f6cb7434b0567b44b76daf8deead09`) removes `github.com/github/gh-aw v0.92.0` from the extension's root `go.mod`. The diff removes 38 lines from `go.mod` and 93 lines from `go.sum`.
- Before the PR, three CAO code paths imported gh-aw Go packages:
  - `internal/cli/add_workflow.go` and `internal/cli/add_workflow_publish.go` used `github.com/github/gh-aw/pkg/parser` to read workflow frontmatter.
  - `internal/cli/dashboard_actions.go` used `github.com/github/gh-aw/pkg/cli`. It exposed a hidden `__dashboard_aw` cobra command that ran the upgrade, update, disable and enable operations in-process.
  - `internal/cli/root.go` and `internal/ghcli/gh.go` used `github.com/github/gh-aw/pkg/logger`.
- After the PR, `dashboard_actions.go` runs queued `upgrade`, `update`, `disable` and `enable` actions as `gh aw <args>`. Enrollment and setup arguments still run the CAO executable itself. `__dashboard_aw` is removed from `root.go`.
- The PR adds two CAO-owned replacements:
  - `internal/cli/workflow_frontmatter.go` uses `gopkg.in/yaml.v3`. It rejects merge keys, duplicate mapping keys, non-string keys and multiple YAML documents. Its comment states that `gh aw compile` performs the validation.
  - `internal/logging/logging.go` implements a `DEBUG`-pattern namespace logger.
- `CONTRIBUTING.md` and `ARCHITECTURE.md` change from "embedded pinned gh-aw" to "installed gh-aw". `CONTRIBUTING.md` now states: "Invoke gh-aw through its CLI rather than importing its Go packages."
- Other gh-aw invocations already use the CLI boundary. `add.go`, `add_workflow.go` and `add_workflow_publish.go` call `gh aw add`, `gh aw compile` and `gh aw run`. `dashboard_logs.go` installs `github/gh-aw` at the pinned `v1.2.3`, which `specs/dashboard-data.md` also records.
- The PR title says "Upgrading gh-aw to version 1.4.2". The string `1.4.2` does not occur in the repository at this head, and the only collector pin is `v1.2.3`.
- The PR body is "Pull request created by AI Agent". It records no rationale or rejected alternatives.

Not inferable from current pull request evidence: the gh-aw version the operator must install for queued upgrade, update, disable and enable actions; whether `1.4.2` in the title is an intended target; and any rejected option for pinning the CLI used by those actions.

## Decision

The extension consumes gh-aw only through its installed CLI boundary (`gh aw ...`). The root Go module has no dependency on any `github.com/github/gh-aw` package.

Where CAO needs gh-aw-adjacent behavior in-process, CAO implements the narrow piece itself:

- strict frontmatter extraction that fails closed on merge keys, duplicate keys, non-string keys and multiple documents;
- namespace-based debug logging with the `DEBUG` pattern syntax.

Queued `upgrade`, `update`, `disable` and `enable` actions run as `gh aw <args>` using the operator's installed extension. Enrollment and setup actions keep running the CAO executable. The hidden `__dashboard_aw` subcommand is removed.

## Alternatives Considered

1. **Keep importing the pinned gh-aw Go packages (`v0.92.0`).** This is the pre-PR state. It keeps the gh-aw implementation embedded in the CAO binary at a version CAO controls. It also couples the extension's module graph to gh-aw's internal packages, which the new `CONTRIBUTING.md` rule prohibits.
2. Not inferable from current pull request evidence. The PR does not record a rejected option for pinning the gh-aw CLI version used by the queued actions, or a rejected option for keeping a CAO-owned frontmatter parser.

## Consequences

**Positive**

- The extension's Go module graph no longer contains `github.com/github/gh-aw` or the transitive dependencies that the removed `go.mod` and `go.sum` lines represent.
- Frontmatter parsing fails closed on the ambiguous YAML forms listed above. `internal/cli/workflow_frontmatter_test.go` covers them.
- Dashboard operations that previously needed the embedded gh-aw code now use the same CLI boundary as the other gh-aw calls in the extension.

**Negative**

- Queued `upgrade`, `update`, `disable` and `enable` actions now run whichever `gh aw` extension the operator has installed, rather than the embedded `v0.92.0` code. The diff adds no version check or pin for these actions.
- Trust boundary: a binary resolved through `gh` on `PATH` now executes queued dashboard operations. Previously those operations ran inside the CAO executable.
- CAO now owns a second YAML frontmatter reader that could diverge from gh-aw's parser. Validation of the workflow content is delegated to `gh aw compile`.
- The hidden `__dashboard_aw` command is removed. It was hidden, so external impact is expected to be low, but any script that invoked it breaks.
- Dashboard action behavior now depends on the stdout and stderr of the external CLI, which `dashboard_actions.go` already streams.
