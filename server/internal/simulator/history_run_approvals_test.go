package simulator

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func requestHistoryRaw(t *testing.T, api *API, path string) int {
	t.Helper()
	response := httptest.NewRecorder()
	api.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return response.Code
}

func TestHistoryRunApprovals(t *testing.T) {
	scenario := Scenario{Name: "run-approvals", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	api := newHistoryJobsAPI(t, scenario)
	const path = "/repos/simulator/repo-00001-renamed/actions/runs/17/approvals"
	response := requestHistoryJobs(t, api, http.MethodGet, "/api/v3"+path+"?page=3&per_page=1", "", http.StatusOK)
	etag := response.Header().Get("ETag")
	if strings.TrimSpace(response.Body.String()) != "[]" || etag == "" || !strings.HasPrefix(etag, `"`) ||
		response.Header().Get("Content-Type") != "application/json" || response.Header().Get("Link") != "" {
		t.Fatalf("invalid approval history: %q, %v", response.Body, response.Header())
	}
	// Run and approval routes agree on which runs exist, for every run of both repositories.
	reset := newHistoryJobsAPI(t, scenario)
	requestHistoryJobs(t, reset, http.MethodGet, path, etag, http.StatusNotModified)
	for _, repository := range []string{"repo-00001-renamed", "repo-00002"} {
		for id := 1; id <= 64; id++ {
			base := "/repos/simulator/" + repository + "/actions/runs/"
			run := newHistoryJobsAPI(t, scenario)
			detail := requestHistoryRaw(t, run, base+strconv.Itoa(id))
			approvals := requestHistoryRaw(t, newHistoryJobsAPI(t, scenario), base+strconv.Itoa(id)+"/approvals")
			if (detail == http.StatusOK) != (approvals == http.StatusOK) {
				t.Fatalf("%s run %d: detail %d but approvals %d", repository, id, detail, approvals)
			}
		}
	}
	for _, missing := range []string{
		"/repos/simulator/repo-00001-renamed/actions/runs/9999/approvals",
		"/repos/simulator/repo-00001-renamed/actions/runs/abc/approvals",
		"/repos/simulator/repo-00009/actions/runs/17/approvals",
		"/repos/other/repo-00001/actions/runs/17/approvals",
	} {
		requestHistoryJobs(t, api, http.MethodGet, missing, "", http.StatusNotFound)
	}
	denied := requestHistoryJobs(t, api, http.MethodPost, path, "", http.StatusMethodNotAllowed)
	if denied.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("missing Allow header: %v", denied.Header())
	}
}

func TestHistoryRunApprovalsUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "run-approvals-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api := newHistoryJobsAPI(t, scenario)
	const path = "/repos/simulator/repo-00001/actions/runs/1/approvals"
	first := requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	for _, want := range []int{http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		requestHistoryJobs(t, api, http.MethodGet, path, etag, want)
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}
