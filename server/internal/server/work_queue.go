package server

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"

	"github.com/githubnext/gh-cao/server/internal/collect"
	"github.com/githubnext/gh-cao/server/internal/githubapp"
)

func (a *App) workQueueSnapshot(response http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	response.Header().Set("Cache-Control", "no-store")
	if a.workQueue == nil {
		writeError(ctx, response, http.StatusServiceUnavailable, "Work queue evidence requires a GitHub App-backed collector.")
		return
	}
	params, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || len(params["repository"]) > 1 {
		writeError(ctx, response, http.StatusBadRequest, "Expected a single repository in owner/name form.")
		return
	}
	var repository string
	if params.Has("repository") {
		repository, err = collect.NormalizeRepository(params.Get("repository"))
		if err != nil {
			writeError(ctx, response, http.StatusBadRequest, "Expected a repository in owner/name form.")
			return
		}
	}
	if repository != "" && repository != a.workQueue.ControlRepository && a.oauth != nil && !a.canReadWorkQueueRepository(ctx, repository) {
		writeError(ctx, response, http.StatusForbidden, "Read access to the selected repository is required.")
		return
	}
	snapshot, err := a.workQueue.Read(ctx, repository)
	if retryAfter, throttled := githubapp.RetryReadAfterSeconds(err); throttled {
		response.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		recordRateLimitFailure(ctx, "work_queue", "downstream", "denied",
			attribute.Int("cao_dashboard.rate_limit.retry_after_seconds", retryAfter))
		writeError(ctx, response, http.StatusTooManyRequests, "Work queue evidence is temporarily throttled.")
		return
	}
	if err != nil {
		writeError(ctx, response, http.StatusServiceUnavailable, "Unable to read work queue evidence from the selected repository.")
		return
	}
	writeJSON(response, http.StatusOK, snapshot)
}

func (a *App) canReadWorkQueueRepository(ctx context.Context, repository string) bool {
	session, ok := ctx.Value(oauthSessionContextKey{}).(oauthSession)
	if !ok || session.AccessToken == "" {
		return false
	}
	owner, name, _ := strings.Cut(repository, "/")
	endpoint := strings.TrimSuffix(a.oauth.config.UserURL, "user") + "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name)
	var metadata struct {
		FullName    string `json:"full_name"`
		Permissions struct {
			Pull bool `json:"pull"`
		} `json:"permissions"`
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return a.oauth.githubJSON(ctx, http.MethodGet, endpoint, session.AccessToken, nil, &metadata) == nil &&
		strings.EqualFold(metadata.FullName, repository) && metadata.Permissions.Pull
}
