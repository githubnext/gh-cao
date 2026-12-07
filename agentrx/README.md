# AgentRx Campaign

AgentRx explains agentic workflow runs from checked evidence. A model writes constraints the run should satisfy; a deterministic checker evaluates them over the run's event log and computes the critical step, the first violation the run never recovered from. AI Credit figures come from a computed cost ledger, never from the model.

| Workflow | Responsibility |
| --- | --- |
| `agentrx` | Select repositories with undiagnosed failed agentic runs or un-analysed spend and dispatch the workers. Manual dispatch only. |
| `agentrx-diagnose` | Diagnose the newest undiagnosed failed agentic run in one repository: constraints, computed critical step, proposals, and graders. The failed agent's own account is withheld from the worker and shown beside the frozen diagnosis in the run summary. |
| `agentrx-cost` | Take the most expensive not-yet-analysed agentic run (failed or successful) in one repository, write cost constraints, and price the spend inside each violation. |

## Install

```bash
gh aw add githubnext/gh-cao/agentrx
```

Declare the campaign and its workers in `.github/workflows/cao.json`. The campaign runs in `review` mode only.

## Boundaries

- The orchestrator only selects and dispatches. Each worker handles one authorized repository and one run in it.
- Each worker selects its run deterministically (`agentrx/select.cjs`); the model never chooses which run is analysed. A run is skipped once an issue with the worker's label (`agentrx:diagnose` or `agentrx:cost`) links to it.
- Every worker files at most one issue in the control repository, refuses to start in any mode other than `review`, and holds only read permissions on analysed repositories. Analysed repositories are never written to.
- The failed agent's own account is never shown to the worker. It is redacted from the evidence pack, and the raw downloads, the account, and the session used to recompute the answer are kept in a root-only directory while the agent runs as the unprivileged runner user. Earlier-run downloads are redacted with the same stated reason, and the tools are installed root-owned outside the pack, so the worker cannot change the checker it runs. After the agent finishes, a post-step recomputes the critical step from the worker's final constraints, freezes it, and prints the account beside it in the run summary. The worker's shell is limited to `cat`, `head`, `tail`, `grep`, `jq`, `wc`, `ls` and named `agentrx` subcommands, which exclude `reveal`.

## Tools

The workers run from a checkout of the control repository and use the tools in `agentrx/`:

| File | Purpose |
| --- | --- |
| `select.cjs` | Deterministic run selection. |
| `pack.sh`, `prepare.cjs`, `redact.cjs` | Build the evidence pack from the run's session and the workflow source at the commit that ran, with the failed agent's stated reason redacted. |
| `check.cjs` | Constraint checker, critical step, post-agent reveal, and grader export. The constraint language is in `GRAMMAR.md`. |
| `cost.cjs`, `waste.cjs` | Cost ledger, and credits spent during each violation. |
| `history.cjs`, `recur.cjs` | Replay the constraints over the last 20 runs of the same workflow. |
| `prior.cjs`, `followup.cjs` | Re-check findings of earlier AgentRx issues about the same workflow. |

## Budget

`max-ai-credits` is 250 for the orchestrator and 600 for each worker. The worker cap is a ceiling, not expected consumption.
