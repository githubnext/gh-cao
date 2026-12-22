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
  /** Reads an explicit aw.json work_queue declaration and retained ledger from an enrolled repository. Defaults to the control repository. Hosted requests for other repositories require GitHub read access. A null snapshot means no explicit declaration; a null ledger means the declared queue has no work-queue branch. No replay or mutation is performed. */
  @route("/api/v1/work-queue")
  @get op snapshot(@query repository?: string):
    { @header cacheControl: "no-store"; @body body: WorkQueueSnapshot | null } | BadRequest | Unauthorized | Forbidden | TooManyRequests | Unavailable;
}
