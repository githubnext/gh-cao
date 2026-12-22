package server

import (
	"net/http"
	"strconv"

	"go.opentelemetry.io/otel/attribute"

	"github.com/githubnext/gh-cao/server/internal/githubapp"
)

func (a *App) workQueueSnapshot(response http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	response.Header().Set("Cache-Control", "no-store")
	if a.workQueue == nil {
		writeError(ctx, response, http.StatusServiceUnavailable, "Work queue evidence requires a GitHub App-backed collector.")
		return
	}
	snapshot, err := a.workQueue.Read(ctx)
	if retryAfter, throttled := githubapp.RetryReadAfterSeconds(err); throttled {
		response.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		recordRateLimitFailure(ctx, "work_queue", "downstream", "denied",
			attribute.Int("cao_dashboard.rate_limit.retry_after_seconds", retryAfter))
		writeError(ctx, response, http.StatusTooManyRequests, "Work queue evidence is temporarily throttled.")
		return
	}
	if err != nil {
		writeError(ctx, response, http.StatusServiceUnavailable, "Unable to read work queue evidence from the control repository.")
		return
	}
	writeJSON(response, http.StatusOK, snapshot)
}
