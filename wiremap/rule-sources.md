# Design-decision references, not new policy

The bootstrap deliberately contains **no executable architectural rules**.
Adding native rules was not authorized during implementation. This reference
register records existing sources for human consideration, not approval of
new prohibitions. Neither workflow may convert it into rules automatically.
`ARCHITECTURE.md` and the checked-out `specs/` remain authoritative.

| Existing source | Scope to inspect during an advisory review |
| --- | --- |
| `ARCHITECTURE.md`, **Authority envelopes and operating patterns** | The pure authority kernel performs no discovery, GitHub requests, credential acquisition or dispatch. Its I/O-owning policy adapters are separate. |
| `ARCHITECTURE.md`, **Evidence and presentation**; `specs/dashboard-data.md` | Main-thread views consume bounded payloads; canonical queries and storage access belong to the worker/server boundary. Local UI preference storage is distinct. |
| `specs/server-operational-storage.md`, **Contracts and composition**, **PostgreSQL operational adapter** | Operational adapters do not own canonical entities or query execution. Shared connection and clock helpers do not imply combined ownership. |
| `specs/server-ingestion.md` | Acquisition, exact-attempt verification, scope fencing and publication are separate from workflow execution authority. |

## ADR status and counter-evidence

- `adr/server-webhook-driven-ingestion.md` is accepted, but its Actions-default
  and lake-based discussion has explicit supersession and stale implementation
  details. Use current specifications for native acquisition; do not require
  a retired Activity publisher or lake.
- `adr/22207-continuous-native-collection-for-hosted-deployments.md` and
  `adr/21979-invoke-gh-aw-through-cli-boundary.md` are **Draft**. Corroborate
  their implemented boundaries against current specifications and source;
  draft status is not policy approval.
- `adr/three-tier-operational-storage.md` and `adr/campaign-knowledge-service.md`
  are proposals. Their unimplemented stores are not current architecture.
- Authorization, durable queue transitions, privacy, active subscriptions and
  query semantics cannot be demonstrated by a clean graph alone.

Future rule additions require an explicitly approved human policy change.
Once present on the trusted base, review and maintenance preserve rule lines
exactly, even when a real edge violates them or a referenced node disappears.
