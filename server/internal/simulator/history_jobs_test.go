package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

type historyJobEntry struct {
	ID         int64   `json:"id"`
	RunID      int64   `json:"run_id"`
	Attempt    int     `json:"run_attempt"`
	SHA        string  `json:"head_sha"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Conclusion *string `json:"conclusion"`
}

type historyJobResponse struct {
	Total int               `json:"total_count"`
	Jobs  []historyJobEntry `json:"jobs"`
}

func requestHistoryJobs(t *testing.T, api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("If-None-Match", etag)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("%s %s: got %d, want %d; body=%s", method, path, response.Code, want, response.Body)
	}
	if want < 500 && response.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("%s %s: missing core rate headers", method, path)
	}
	return response
}

func newHistoryJobsAPI(t *testing.T, scenario Scenario) *API {
	t.Helper()
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func TestHistoryAttemptJobs(t *testing.T) {
	scenario := Scenario{Name: "attempt-jobs", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	api := newHistoryJobsAPI(t, scenario)
	const attempt = "/repos/simulator/repo-00001-renamed/actions/runs/17/attempts/1"
	const jobs = attempt + "/jobs"
	response := requestHistoryJobs(t, api, http.MethodGet, "/api/v3"+jobs+"?per_page=1", "", http.StatusOK)
	etag := response.Header().Get("ETag")
	var first historyJobResponse
	if err := json.Unmarshal(response.Body.Bytes(), &first); err != nil || first.Total != 1 || len(first.Jobs) != 1 || etag == "" ||
		response.Header().Get("Link") != "" || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("invalid first jobs page: %+v, %v, %v", first, response.Header(), err)
	}
	var run struct {
		HistoricalRun
		SHA string `json:"head_sha"`
	}
	responseRun := requestHistoryJobs(t, api, http.MethodGet, attempt, "", http.StatusOK)
	job := first.Jobs[0]
	if err := json.Unmarshal(responseRun.Body.Bytes(), &run); err != nil || job.ID != 17 || job.RunID != run.ID || job.Attempt != run.Attempt ||
		len(job.SHA) != 40 || job.SHA != run.SHA || job.Name != "agent" || job.Status != run.Status ||
		(job.Conclusion == nil) != (run.Conclusion == nil) || (job.Conclusion != nil && *job.Conclusion != *run.Conclusion) {
		t.Fatalf("job does not match its attempt: job=%+v run=%+v err=%v", job, run, err)
	}

	reset := newHistoryJobsAPI(t, scenario)
	second := requestHistoryJobs(t, reset, http.MethodGet, jobs+"?per_page=1&page=2", etag, http.StatusOK)
	var empty historyJobResponse
	if err := json.Unmarshal(second.Body.Bytes(), &empty); err != nil || empty.Total != 1 || empty.Jobs == nil || len(empty.Jobs) != 0 ||
		second.Header().Get("Link") != "" || second.Header().Get("ETag") == "" || second.Header().Get("ETag") == etag {
		t.Fatalf("invalid empty jobs page: %+v, %v, %v", empty, second.Header(), err)
	}
	repeated := requestHistoryJobs(t, reset, http.MethodGet, jobs+"?per_page=100&page=1", "", http.StatusOK)
	if !bytes.Equal(response.Body.Bytes(), repeated.Body.Bytes()) || repeated.Header().Get("ETag") != etag {
		t.Fatal("page content depended on request order or API instance")
	}
	if cached := requestHistoryJobs(t, reset, http.MethodGet, jobs, "W/"+etag, http.StatusNotModified); cached.Header().Get("ETag") != etag || cached.Body.Len() != 0 {
		t.Fatal("304 must retain the ETag without a body")
	}
	for _, query := range []string{"?page=0", "?page=invalid", "?per_page=101"} {
		if invalid := requestHistoryJobs(t, api, http.MethodGet, jobs+query, "*", http.StatusBadRequest); invalid.Header().Get("ETag") != "" {
			t.Fatal("invalid pagination must not return an ETag")
		}
	}
	for _, path := range []string{
		"/repos/simulator/repo-00001-renamed/actions/runs/017/attempts/1/jobs",
		"/repos/simulator/repo-00001-renamed/actions/runs/17/attempts/2/jobs",
		"/repos/simulator/repo-00001/actions/runs/17/attempts/1/jobs",
		"/repos/simulator/repo-00002/actions/runs/17/attempts/1/jobs",
		"/repos/unknown/repo-00001-renamed/actions/runs/17/attempts/1/jobs",
	} {
		if missing := requestHistoryJobs(t, api, http.MethodGet, path, "*", http.StatusNotFound); missing.Header().Get("ETag") != "" {
			t.Fatal("missing resources must not return an ETag")
		}
	}
	if denied := requestHistoryJobs(t, api, http.MethodPost, jobs, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("attempt jobs must be GET-only")
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	requestHistoryJobs(t, newHistoryJobsAPI(t, deleted), http.MethodGet, jobs, "", http.StatusNotFound)
	noHistory := scenario
	noHistory.History = nil
	requestHistoryJobs(t, newHistoryJobsAPI(t, noHistory), http.MethodGet, jobs, "", http.StatusNotFound)
}

func TestHistoryAttemptJobsUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "attempt-jobs-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api := newHistoryJobsAPI(t, scenario)
	const path = "/repos/simulator/repo-00001/actions/runs/1/attempts/1/jobs"
	first := requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	for _, want := range []int{http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		requestHistoryJobs(t, api, http.MethodGet, path, etag, want)
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryAttemptJobsPreservesRevisionFit(t *testing.T) {
	const repositories, runsPerRepository = 16, 512
	scenario := Scenario{Name: "attempt-jobs-revisions", Seed: 42, Repositories: repositories,
		History: &History{Days: 1, RunsPerDay: runsPerRepository, AsOf: "2026-10-01T12:00:00Z"}}
	api := newHistoryJobsAPI(t, scenario)
	groups := map[string]int{}
	for repo := range repositories {
		for offset := range runsPerRepository {
			id := int64(repo*runsPerRepository + offset + 1)
			path := fmt.Sprintf("/repos/%s/actions/runs/%d/attempts/1/jobs", repositoryName(repo), id)
			response := requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusOK)
			var page historyJobResponse
			if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || page.Total < 1 || len(page.Jobs) != page.Total ||
				page.Jobs[0].RunID != id || len(page.Jobs[0].SHA) != 40 {
				t.Fatalf("invalid exact-attempt job page: %+v (%v)", page, err)
			}
			groups[page.Jobs[0].SHA]++
		}
	}
	sizes := make([]int, 0, len(groups))
	var frequencies [5]int
	for _, n := range groups {
		if n > 4 {
			t.Fatalf("unexpected revision group size %d", n)
		}
		sizes = append(sizes, n)
		frequencies[n]++
	}
	slices.Sort(sizes)
	var quantiles [5]int
	for i, rank := range []int{5, 25, 50, 75, 95} {
		quantiles[i] = sizes[(rank*len(sizes)+99)/100-1]
	}
	var maxError float64
	for i, count := range []int{5, 19, 2, 2} {
		delta := math.Abs(float64(frequencies[i+1])/float64(len(sizes)) - float64(count)/28)
		maxError = max(maxError, delta)
	}
	t.Logf("revision groups n=%d counts=%v p5/p25/p50/p75/p95=%v max fitted category error=%.4f", len(sizes), frequencies[1:], quantiles, maxError)
	if quantiles != [5]int{1, 2, 2, 2, 4} || maxError > 0.015 {
		t.Fatal("jobs did not preserve the existing empirical revision fit")
	}
}
