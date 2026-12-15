import "@typespec/http";
import "@typespec/json-schema";

using TypeSpec.Http;
using TypeSpec.JsonSchema;
namespace Cao;

model RebuildStatus {
  state: string;
  required: boolean;
  /** Server-generated lifecycle correlation, independent of the private lease owner token. */
  rebuildId?: string;
  /** pending, recorded (durable), local (non-durable capability-level evidence), or unavailable. Publication success does not imply terminal evidence was persisted. */
  auditState?: string;
  startedAt?: string;
  completedAt?: string;
  revision?: int64;
  dataRevision?: string;
  /** Retained collection counts after canonical Audit curation and relationship validation; not transport input counts. */
  counts?: Record<int32>;
}
@jsonSchema
@example(#{accepted: true, provider: "github", duplicate: true})
model WebhookAcknowledgement {
  accepted: true;
  /** Configured identity of the unique signing provider, not a payload claim. */
  provider: string;
  duplicate?: boolean;
  ignored?: boolean;
  reason?: string;
  kind?: string;
  queued?: boolean;
}
/** Bounded in-memory counters for requests that reached this process's webhook handler. Reset on restart, not aggregated across replicas. Accepted means HTTP acknowledgement, not completed reconciliation or verified GitHub-side registration. */
@example(#{configured: true, scope: "process", received: 3, inFlight: 0, verified: 2, accepted: 2, rejected: 1, failed: 0, duplicates: 0, pings: 1})
model WebhookStatus {
  configured: boolean;
  scope: "process";
  received: int64;
  inFlight: int64;
  verified: int64;
  accepted: int64;
  rejected: int64;
  failed: int64;
  duplicates: int64;
  pings: int64;
  lastReceivedAt?: utcDateTime;
  lastAcceptedAt?: utcDateTime;
  lastFailureAt?: utcDateTime;
  lastPingAt?: utcDateTime;
}
model CollectionStatus {
  configured: boolean;
  health: string;
  coverage: { installations: int64; repositories: int64 };
  queueDepth: int64;
  pendingTasks: int64;
  oldestPendingAge?: string;
  deadLetters: int64;
  backfill: string;
  backfillFailures: int32;
  backfillQueuedRunTasks: int32;
  lastProjected?: string;
  counters: Record<int64>;
  /** Half-life 60 seconds: each event contributes one unit, decaying by half every minute. Keys are webhook, collection, and failure. */
  load?: Record<float64>;
  healthRevision: int64;
  lastWebhookAt?: string;
  lastFailureAt?: string;
  lastFailureCode?: string;
  lastSuccessAt?: string;
  rateLimits?: { installationId: int64; remaining: int32; parkedUntil?: string }[];
}
@example(#{queued: true})
model CollectionSyncAccepted {
  /** Durable admission succeeded or an inventory refresh is already pending; not collection completion. */
  queued: true;
}
model QuotaBucket { app: string; installation: int64; resource: string; }
model QuotaPoint {
  time: utcDateTime;
  bucket: QuotaBucket;
  limit: int32;
  used: int32;
  reserved: int32;
  usagePercent: float64;
}
model QuotaAggregate {
  time: utcDateTime;
  buckets: int32;
  limit: int32;
  used: int32;
  reserved: int32;
  usagePercent: float64;
}
model QuotaUsage {
  generatedAt: utcDateTime;
  from: utcDateTime;
  intervalSeconds: int32;
  buckets: QuotaPoint[];
  aggregate: QuotaAggregate[];
}
@example(#{timestamp: utcDateTime.fromISO("2026-10-02T19:00:00Z"), `namespace`: "cao:server", message: "listener ready"})
model ServerLogRecord {
  timestamp: utcDateTime;
  `namespace`: string;
  message: string;
}
/** Only fixed, numeric ingestion counters are returned; operational records are never exposed. */
model ServerLogOperational {
  status: "ok" | "not-configured" | "unavailable";
  counters?: Record<int64>;
  queueDepth?: int64;
  pendingTasks?: int64;
  deadLetters?: int64;
}
@example(#{logs: #[], operational: #{status: "ok", counters: #{webhookReceived: 3}, queueDepth: 0, pendingTasks: 0, deadLetters: 0}})
model ServerLogSnapshot {
  logs: ServerLogRecord[];
  operational: ServerLogOperational;
}

@example(#{id: "add-repository", text: "octo/service"})
model RepositorySelectorRequest {
  /** Dashboard-declared action identity; executable text, fields and mappings are never supplied by the browser. */
  id: string;
  /** Organization followed by / and at least one repository character; organization-only and unqualified searches are rejected. */
  @minLength(3) @maxLength(200) text: string;
}

model RepositorySelectorOption {
  value: string;
  label: string;
  description: string;
}

model RepositorySelectorResult {
  @maxItems(50) options: RepositorySelectorOption[];
}

/** Scoped HttpOnly, SameSite=Strict local browser capability. Secure on TLS; plain loopback HTTP omits Secure for WebKit. Never a GitHub credential. */
model LocalCLIResourceSession is ApiKeyAuth<ApiKeyLocation.cookie, "cao_cli_local">;

/** Release channel offered for local gh cao updates. `latest` follows full releases; `prerelease` also offers newer prereleases. Drafts and non-semantic tags are never offered. */
union ExtensionUpdateChannel { "latest", "prerelease" }

@example(#{current: "v0.2.5", channel: "prerelease", latest: "v0.2.14", latestUrl: "https://github.com/githubnext/gh-cao/releases/tag/v0.2.14", prerelease: true, updateAvailable: true, updatable: true, checkedAt: "2026-12-01T12:00:00Z"})
model ExtensionUpdateStatus {
  /** Version of the running gh cao extension. */
  current: string;
  channel: ExtensionUpdateChannel;
  /** Newest published release on the channel, when one exists. */
  latest?: string;
  latestUrl?: url;
  prerelease?: boolean;
  /** True only when `latest` is strictly newer than `current`; development builds never report an update. */
  updateAvailable: boolean;
  /** Whether the owning process can replace its own executable. */
  updatable: boolean;
  /** Why in-place update is unavailable, for example a development build, Windows or a symlinked executable. */
  reason?: string;
  /** Why published releases could not be read, for example while offline; the status then reports no release and no update. */
  checkError?: string;
  checkedAt: string;
}

@example(#{channel: "prerelease", version: "v0.2.14"})
model ExtensionUpdateRequest {
  channel: ExtensionUpdateChannel;
  /** Exact release the user confirmed; rejected when the channel now offers a different release. */
  @maxLength(64) version: string;
}

@example(#{version: "v0.2.14", restarting: true})
model ExtensionUpdateAccepted {
  version: string;
  restarting: true;
}

@tag("Ingestion and administration")
namespace Operations {
  /** Local native dashboard only. Resolves a declared repository selector through GitHub search using the owning CLI's credentials, without terminal approval or writes. Requires the local bearer capability or scoped HttpOnly CLI cookie and an exact same-origin Origin header. The action declaration owns the fields, mapping and result limit (1–50); lookup takes at most 15 seconds. Wildcards are rejected here and remain explicitly selectable patterns in the UI. Search failures are reported, never replaced with an unverified typed repository. Not registered for hosted OAuth or a dashboard without native operator actions. Responses are not cached. */
  @useAuth(BearerAuth | LocalCLIResourceSession)
  @route("/__cli_commands/selector")
  @post op repositorySelector(@header origin: string, @body body: RepositorySelectorRequest):
    { @header cacheControl: "no-store"; @body body: RepositorySelectorResult } |
    BadRequest | Forbidden | NotFound | Failure<415> | TooManyRequests | Failure<502> | Failure<504>;

  /** Replay and follow one command as newline-delimited JSON. Requires local bearer/scoped CLI cookie or a freshly assured hosted administrator session. Registered only when the command queue is enabled. Output events carry type=output, sequence, stream and data; after resumes strictly after an output sequence. Active commands send a flushed type=status event with the command on attachment and whenever its status changes, even before output exists. Settled commands end with type=complete, command and result. Failures after streaming starts use type=error and error. Dashboard-confirmed local commands execute directly through the queue without terminal prompts. Repository Update uses gh aw upgrade with pull-request publication for built-in or exact CAO-managed targets; policy scope is checked freshly at admission and native execution. The exact upstream github/gh-aw is excluded from all local operations, including enrollment, even if configured or selected; read-only evidence is retained. Collection and destructive disable scope do not expand. Catalog validation, same-origin authorization and subprocess settlement remain mandatory. Disconnecting only detaches and never cancels or re-enqueues the command. */
  @useAuth(DashboardAuth | LocalCLIResourceSession)
  @route("/__cli_commands/{id}/output")
  @get op commandOutput(@path @minValue(1) id: int64, @query @minValue(0) after?: int64):
    { @header contentType: "application/x-ndjson; charset=utf-8"; @header cacheControl: "no-store"; @body body: string } |
    BadRequest | Unauthorized | Forbidden | NotFound | TooManyRequests | Unavailable;

  /** Public GitHub-compatible delivery (maximum 10 MiB). Exactly one configured provider must authenticate the raw body with HMAC-SHA256. Delivery IDs are scoped to that provider. Repository created, deleted, archived and unarchived deliveries durably queue repository lifecycle updates; a successful acknowledgement does not mean the database update has completed. Never use dashboard bearer/session credentials for webhook authentication. The body is a GitHub event-specific JSON object. */
  @route("/api/github/webhook")
  @post op webhook(
    @header("X-Hub-Signature-256") signature: string,
    @header("X-GitHub-Delivery") @maxLength(512) delivery: string,
    @header("X-GitHub-Event") event: string,
    @body payload: JsonObject
  ): { @statusCode code: 202; @body body: WebhookAcknowledgement } |
    BadRequest | Unauthorized | Conflict | Unavailable;

  /** Start an asynchronous rebuild coordinated by the selected operational store; local bearer or hosted admin session and CSRF on hosted mutations. Hosted rebuilds require durable audit admission and start evidence; an unavailable audit service fails closed before reconciliation. Lifecycle events correlate actor, rebuildId, prior revision and terminal outcome without payloads. Canonical publication, audit appends and replaceable status are separate commits: terminal audit failures report auditState=unavailable where status storage remains available, never roll back a published revision, and require operator reconciliation of incomplete histories. Local bearer mode retains capability-level attribution, not personal identity or a durability guarantee. A volatile collector also reconstructs GitHub scope and reruns backfill, even with a populated lake, when durable audit is supplied. Canonical ingestion and existing-database maintenance curate Audits according to dashboard-data.md section 11.1, including unchanged artifact inputs. Changed retained data publishes a new revision; missing Run evidence, grader/eval identities, and actionable diagnostics remain retained. */
  @useAuth(DashboardAuth)
  @route("/api/admin/rebuild")
  @post op rebuild(@header("X-CSRF-Token") csrfToken?: string):
    { @statusCode code: 202; @body body: RebuildStatus } |
    Unauthorized | Forbidden | Conflict | Unavailable;

  @useAuth(DashboardAuth)
  @route("/api/admin/rebuild/status")
  @get op rebuildStatus(): RebuildStatus | Unauthorized | Unavailable;

  /** Local `gh cao dashboard` only: asks the owning CLI process to start a bounded collection pass now. Requires the local bearer capability; not registered for hosted OAuth deployments. Requests coalesce into at most one pending pass and never widen repository scope, rollout mode or the GitHub API quota reserve. Acceptance does not mean collection has finished; progress is reported through the local ingestion status. Returns 404 when no native ingestion adapter is attached and 502 when the owning process is unavailable or rejects the request. */
  @useAuth(BearerAuth)
  @route("/api/v1/ingestion/start")
  @post op startIngestion():
    { @statusCode code: 202; @body body: { requested: true } } |
    Unauthorized | NotFound | Failure<502>;

  /** Local `gh cao dashboard` only: asks the owning CLI process which gh cao release is newest on the selected channel (default `latest`). Requires the local bearer capability; not registered for hosted OAuth deployments. Release lists come from github.com/githubnext/gh-cao through the CLI's gh credentials and are cached briefly. When releases cannot be listed, for example while offline, it still returns 200 with `checkError` set and no release or update. Returns 404 when the owning process does not expose update control and 502 when the owning process is unavailable or returns an invalid status. */
  @useAuth(BearerAuth)
  @route("/api/v1/extension/update")
  @get op extensionUpdateStatus(@query channel?: ExtensionUpdateChannel):
    ExtensionUpdateStatus | BadRequest | Unauthorized | NotFound | Failure<502>;

  /** Local native dashboard only. Checks bare runtime files in the owning CLI's control checkout without changing them. Requires the local bearer capability and native operator actions. Hosted dashboards cannot inspect an operator checkout. A missing runtime and an unverifiable checkout are distinct. Responses are not cached. */
  @useAuth(BearerAuth)
  @route("/api/v1/marketplace/runtime")
  @get op marketplaceRuntime():
    { @statusCode code: 200; @header cacheControl: "no-store"; @body body: { repository: string; state: "ready" | "missing" } } |
    Unauthorized | NotFound | Unavailable | Failure<502>;

  /** Local `gh cao dashboard` only: installs the confirmed gh cao release in place and restarts the dashboard on the same listener and bearer capability. Requires the local bearer capability; not registered for hosted OAuth deployments. The owning process downloads the platform asset and checksums.txt from the release, verifies the SHA-256 checksum and the binary's reported version, then atomically replaces its executable; any failure leaves the installed extension unchanged. Updates never downgrade, are serialized, and may take several minutes. Returns 409 when the confirmed release is current or no longer offered, 503 when this installation cannot be updated in place (development build, Windows, symlinked or source-checkout executable), and 502 for download or verification failures. Acceptance means the new binary is installed; the dashboard is briefly unavailable while it restarts. */
  @useAuth(BearerAuth)
  @route("/api/v1/extension/update")
  @post op installExtensionUpdate(@body body: ExtensionUpdateRequest):
    { @statusCode code: 202; @header cacheControl: "no-store"; @body body: ExtensionUpdateAccepted } |
    BadRequest | Unauthorized | NotFound | Conflict | Failure<502> | Unavailable;

  /** Administrator-only; returns not-configured when no collector is active. */
  @useAuth(DashboardAuth)
  @route("/api/admin/collection/status")
  @get op collectionStatus(): CollectionStatus | Unauthorized | Forbidden | Unavailable;

  /** Administrator-only asynchronous repository and campaign metadata refresh within committed enrollment. Takes no request body. Local bearer or a freshly assured hosted administrator session with CSRF is required. Admits inventory-only tasks to the durable collection queue, coalescing repeated pending requests; does not query GitHub inline, reconcile enrollment, collect run history or execute Value. Admission-only frontends may queue work for separate workers. Uses the explicitly provisioned reviewed inventory, never replaces policy or widens authority. Native workers also refresh existing inventory automatically on their repository repair schedule: one hour by default, with configured intervals limited to at most 24 hours. Acceptance does not mean refresh has completed. Missing native collection, unavailable scope/queue capability or admission backpressure returns 503; partial admission may already have queued bounded work and retries coalesce it. */
  @useAuth(DashboardAuth)
  @route("/api/admin/collection/sync")
  @post op collectionSync(@header("X-CSRF-Token") csrfToken?: string):
    { @statusCode code: 202; @header cacheControl: "no-store"; @body body: CollectionSyncAccepted } |
    BadRequest | Unauthorized | Forbidden | TooManyRequests | Unavailable;

  /** Alias for the administrative collection status endpoint. */
  @useAuth(DashboardAuth)
  @route("/api/v1/ingestion/health")
  @get op ingestionHealth(): CollectionStatus | Unauthorized | Forbidden | Unavailable;

  /** Administrator-only live webhook status. Reads process-local counters without querying GitHub, the evidence database, collection queues or durable ingestion metrics; normal authentication and rate limiting still apply. Verified counts valid HMAC signatures, including requests later rejected for missing headers. Pings counts acknowledged, signed GitHub ping deliveries, not proof of current remote webhook configuration. Middleware rejections are outside these counters. */
  @useAuth(DashboardAuth)
  @route("/api/v1/ingestion/webhook/status")
  @get op webhookStatus(): { @header cacheControl: "no-store"; @body body: WebhookStatus } |
    Unauthorized | Forbidden | Unavailable;

  /** Administrator-only retained GitHub API usage; does not expose credentials. */
  @useAuth(DashboardAuth)
  @route("/api/v1/github-quota/usage")
  @get op quotaUsage(): QuotaUsage | Unauthorized | Forbidden | Unavailable;

  /** Available only when CAO_SERVER_LOGS_ENABLED=true. Returns up to 10,000 recent server debug log records and fixed operational ingestion counters (or availability status); requires a local bearer capability, a hosted administrator session, or the hosted MCP GitHub Actions identity. */
  @useAuth(DashboardAuth)
  @route("/api/admin/logs")
  @get op logs(@header("X-GitHub-Actor") githubActor?: string, @header("X-GitHub-OIDC-Token") githubOIDCToken?: string):
    { @header contentType: "application/json"; @header contentDisposition: "attachment; filename=\"cao-server-logs.json\""; @body body: ServerLogSnapshot } |
    Unauthorized | Forbidden | Unavailable;
}
