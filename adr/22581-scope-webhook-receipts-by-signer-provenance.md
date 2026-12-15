# ADR 22581: Scope webhook receipts and tasks by signer provenance

## Status

Draft

## Context

The hosted and local dashboard receiver exposes `POST /api/github/webhook`. Before
this pull request it accepted one signing secret, `CAO_GITHUB_WEBHOOK_SECRET`, and
treated `X-GitHub-Delivery` as the only deduplication identity. Operators now need
GitHub and third-party relays to deliver events concurrently. Without a change, two
relays that reuse a delivery identifier would be treated as duplicates of each
other, and queued collection work would lose the source of each delivery.

The pull request body and changed files establish the following current behavior:

- The receiver identifies the provider by the signing secret that verifies the raw
  request body, not by a sender-supplied name.
- Receipts and retries are scoped to that provider. Acknowledgements return the
  signer ID.
- Listeners and newly queued collection tasks retain the provider and the original
  delivery ID. Work still coalesces across providers, and coalescing keeps the first
  task's provenance.
- `CAO_WEBHOOK_PROVIDERS` and `CAO_WEBHOOK_PROVIDER_<ID>_SECRET` add signers. The
  receiver accepts at most eight signers in total. GitHub-only configurations keep
  working.
- `specs/server-ingestion.md` now requires exactly one matching signer, a single
  `X-Hub-Signature-256`, and a delivery identifier of up to 512 bytes. It forbids
  provider selection from headers or payload claims, and forbids provider configuration from
  changing enrollment, collection credentials, or authorization.

Not inferable from current pull request evidence: the number of relays expected in
production, the rollout order for existing GitHub-only deployments, and whether a
relay operator has any way to receive a distinct identity without re-signing.

## Decision

Provider identity is the ID of the single configured signer whose HMAC matches the
raw body. The receiver accepts a delivery only when exactly one signer matches.
Zero matches or multiple matches are rejected.

Deduplication, retry, and failure cleanup are keyed by `(provider, delivery ID)`:

- For the built-in `github` signer, the key remains the bare `X-GitHub-Delivery`
  value, so existing receipts keep their meaning. A GitHub delivery ID that begins
  with the reserved `webhook:` prefix is namespaced so it cannot collide with
  another provider's key.
- For any other signer, the key is `webhook:<provider>:<delivery ID>`.

Listeners must be idempotent by that provenance key. The `202` acknowledgement
returns `provider`. Queued collection tasks carry provider and delivery ID.
Repository debounce and run uniqueness stay independent of provider, and coalescing
never overwrites the originating task's provenance.

Provider configuration grants no enrollment, collection credential, policy, or
write authority. Provider configuration affects only which signatures are accepted
and how deliveries are attributed.

## Alternatives Considered

1. **Select the provider from a sender-supplied name.** Rejected by the specification:
   identity must come from the signature match, never from a header or payload claim.
   A name supplied by the sender is not authenticated, so a sender could claim another
   provider's identity.
2. **Keep one delivery-ID namespace across all signers.** Rejected by the motivation in
   the pull request: matching delivery identifiers from different relays would be
   treated as duplicates, dropping valid deliveries and misattributing provenance.

## Consequences

Positive:

- GitHub and third-party relays can deliver concurrently without sharing an
  identity namespace.
- Each acknowledgement, listener call, and queued task identifies its signer and
  original delivery.
- Existing GitHub-only configurations and existing GitHub receipt keys are unchanged.
- Ambiguous signatures fail closed rather than selecting a provider by registration
  order.

Negative:

- A relay that needs its own identity must re-sign deliveries with its own secret.
  A relay that forwards GitHub's signature cannot be distinguished from GitHub.
- Authentication computes one HMAC per configured signer per request. The cap of
  eight signers bounds this work for an untrusted 10 MiB body.
- Operators must provision and rotate one secret per signer, and secrets must be
  distinct and at least 32 bytes.
- Listener implementations must treat provenance keys, not bare delivery IDs, as
  their idempotency identity.
