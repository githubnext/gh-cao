package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestHistoryRunDetail(t *testing.T) {
	scenario := Scenario{Name: "run-detail", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	newAPI := func(scenario Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(scenario, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	api := newAPI(scenario)
	read := func(api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want || response.Header().Get("X-RateLimit-Resource") != "core" ||
			response.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s %s: got %d, want %d with JSON and rate headers; body=%s", method, path, response.Code, want, response.Body)
		}
		return response
	}

	const repo = "/repos/simulator/repo-00001-renamed"
	const detail = repo + "/actions/runs/17"
	listed := read(api, http.MethodGet, repo+"/actions/workflows/1/runs?per_page=1&page=17", "", http.StatusOK)
	var page struct {
		Runs []json.RawMessage `json:"workflow_runs"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &page); err != nil || len(page.Runs) != 1 {
		t.Fatalf("invalid single-run page: %v", err)
	}
	response := read(api, http.MethodGet, "/api/v3"+detail, "", http.StatusOK)
	etag := response.Header().Get("ETag")
	if etag == "" || response.Header().Get("Link") != "" {
		t.Fatalf("unexpected detail headers: %v", response.Header())
	}
	attempt := read(api, http.MethodGet, detail+"/attempts/1", "", http.StatusOK)
	if !bytes.Equal(response.Body.Bytes(), page.Runs[0]) || !bytes.Equal(response.Body.Bytes(), bytes.TrimSpace(attempt.Body.Bytes())) {
		t.Fatal("detail disagrees with list or exact attempt")
	}
	var run struct {
		ID         int64  `json:"id"`
		Attempt    int    `json:"run_attempt"`
		WorkflowID int    `json:"workflow_id"`
		Path       string `json:"path"`
		Event      string `json:"event"`
		HeadSHA    string `json:"head_sha"`
		HTMLURL    string `json:"html_url"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &run); err != nil || run.ID != 17 || run.Attempt != 1 ||
		run.WorkflowID != historyWorkflowID || run.Path != historyWorkflowPath || run.Event != "schedule" || len(run.HeadSHA) != 40 ||
		run.Repository.FullName != "simulator/repo-00001-renamed" || run.HTMLURL != "https://github.com/simulator/repo-00001-renamed/actions/runs/17" {
		t.Fatalf("invalid direct run identity: %+v (%v)", run, err)
	}
	reset := newAPI(scenario)
	repeated := read(reset, http.MethodGet, detail, "", http.StatusOK)
	if repeated.Header().Get("ETag") != etag || !bytes.Equal(response.Body.Bytes(), repeated.Body.Bytes()) {
		t.Fatal("direct run detail changed after restart")
	}
	if conditional := read(reset, http.MethodGet, detail, "W/"+etag, http.StatusNotModified); conditional.Body.Len() != 0 || conditional.Header().Get("ETag") != etag {
		t.Fatal("304 must retain the ETag without a body")
	}
	if other := read(api, http.MethodGet, repo+"/actions/runs/18", etag, http.StatusOK); other.Header().Get("ETag") == etag {
		t.Fatal("different run details share an ETag")
	}
	for _, missing := range []string{
		repo + "/actions/runs/invalid", repo + "/actions/runs/017", repo + "/actions/runs/65",
		"/repos/simulator/repo-00001/actions/runs/17", "/repos/simulator/repo-00002/actions/runs/17",
		"/repos/simulator/repo-00003/actions/runs/17", "/repos/unknown/repo-00001-renamed/actions/runs/17",
	} {
		if absent := read(api, http.MethodGet, missing, "*", http.StatusNotFound); absent.Header().Get("ETag") != "" {
			t.Fatal("not-found response has an ETag")
		}
	}
	if denied := read(api, http.MethodDelete, detail, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("run detail must be GET-only")
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	read(newAPI(deleted), http.MethodGet, detail, "", http.StatusNotFound)
	noHistory := scenario
	noHistory.History = nil
	read(newAPI(noHistory), http.MethodGet, detail, "", http.StatusNotFound)
}

func TestHistoryRunDetailUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "run-detail-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/repos/simulator/repo-00001/actions/runs/1", nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want {
			t.Fatalf("request %d: got %d, want %d: %s", i+1, response.Code, want, response.Body)
		}
		if i == 0 {
			etag = response.Header().Get("ETag")
		}
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryRunDetailPreservesWorkload(t *testing.T) {
	const samples = 8_000
	scenario := Scenario{Name: "run-detail-distribution", Seed: 42, Repositories: 8,
		History: &History{Days: 1, RunsPerDay: samples / 8, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	elapsed, queued := make([]int64, 0, samples), make([]int64, 0, samples)
	for i := range samples {
		repo, offset := i/scenario.History.RunsPerDay, i%scenario.History.RunsPerDay
		expected := scenario.HistoricalRun(repo, offset)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("/repos/%s/actions/runs/%d", repositoryName(repo), expected.ID), nil)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		var run struct {
			HistoricalRun
			StartedAt time.Time `json:"run_started_at"`
			UpdatedAt time.Time `json:"updated_at"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &run); err != nil || response.Code != http.StatusOK ||
			run.ID != expected.ID || !run.CreatedAt.Equal(expected.CreatedAt) || run.Status != expected.Status ||
			(run.Conclusion == nil) != (expected.Conclusion == nil) || (run.Conclusion != nil && *run.Conclusion != *expected.Conclusion) ||
			run.StartedAt.Before(run.CreatedAt) || run.UpdatedAt.Before(run.StartedAt) {
			t.Fatalf("detail changed the seeded history draw at index %d: status=%d, err=%v", i, response.Code, err)
		}
		category := "unobserved"
		if run.Conclusion != nil {
			category = *run.Conclusion
		}
		counts[category]++
		queued = append(queued, run.StartedAt.Sub(run.CreatedAt).Milliseconds())
		elapsed = append(elapsed, run.UpdatedAt.Sub(run.StartedAt).Milliseconds())
	}
	// This endpoint projects the scenario weights, not the mined population.
	for category, want := range map[string]int{"success": 50, "failure": 10, "skipped": 20, "unobserved": 20} {
		if n := counts[category]; n < (want-2)*samples/100 || n > (want+2)*samples/100 {
			t.Errorf("%s: %d of %d runs, want %d%% ±2 pp", category, n, samples, want)
		}
	}
	slices.Sort(elapsed)
	slices.Sort(queued)
	t.Logf("n=%d, conclusion counts=%v, elapsed p50/p95=%d/%d ms, queue p50/p95=%d/%d ms", samples, counts,
		elapsed[samples/2-1], elapsed[95*samples/100-1], queued[samples/2-1], queued[95*samples/100-1])
}
