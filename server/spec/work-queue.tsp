import "@typespec/http";

using TypeSpec.Http;
namespace Cao;

model WorkQueueLedger {
  commit: string;
  content: string;
}

model WorkQueueSnapshot {
  repository: string;
  declaration: string;
  ledger: WorkQueueLedger | null;
}

@tag("Work queues")
@useAuth(DashboardAuth)
namespace WorkQueues {
  /** Reads the explicit aw.json work_queue declaration and retained ledger from the configured control repository. A null snapshot means no explicit declaration; a null ledger means the declared queue has no work-queue branch. Available with a GitHub App-backed collector. No replay or mutation is performed. */
  @route("/api/v1/work-queue")
  @get op snapshot():
    { @header cacheControl: "no-store"; @body body: WorkQueueSnapshot | null } | Unauthorized | TooManyRequests | Unavailable;
}
