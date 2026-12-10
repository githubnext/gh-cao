package simulator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistoryWorkflowDetail(t *testing.T) {
	scenario := Scenario{Name: "workflow-detail", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 10, AsOf: "2026-10-01T12:00:00Z"}}
	newAPI := func(s Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(s, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	read := func(api *API, method, target, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), method, target, nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want || response.Header().Get("Content-Type") != "application/json" ||
			response.Header().Get("X-RateLimit-Resource") != "core" || response.Header().Get("Link") != "" {
			t.Fatalf("%s %s: got %d, want %d with JSON, core quota and no pagination; body=%s", method, target, response.Code, want, response.Body)
		}
		return response
	}

	const repo = "simulator/repo-00001-renamed"
	const list = "/repos/" + repo + "/actions/workflows"
	const numeric = list + "/1"
	const filename = list + "/simulated.lock.yml"
	api := newAPI(scenario)
	first := read(api, http.MethodGet, filename, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("workflow detail is missing an ETag")
	}
	type workflow struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Path  string `json:"path"`
		State string `json:"state"`
	}
	var detail struct {
		workflow
		URL     string `json:"url"`
		HTMLURL string `json:"html_url"`
	}
	want := workflow{ID: 1, Name: "Simulated", Path: ".github/workflows/simulated.lock.yml", State: "active"}
	if err := json.Unmarshal(first.Body.Bytes(), &detail); err != nil || detail.workflow != want ||
		detail.URL != "https://api.github.com"+numeric || detail.HTMLURL != "https://github.com/"+repo+"/blob/main/.github/workflows/simulated.lock.yml" {
		t.Fatalf("invalid workflow detail: %+v (%v)", detail, err)
	}
	var workflows struct {
		Workflows []workflow `json:"workflows"`
	}
	listed := read(api, http.MethodGet, list, "", http.StatusOK)
	if err := json.Unmarshal(listed.Body.Bytes(), &workflows); err != nil || len(workflows.Workflows) != 1 || workflows.Workflows[0] != detail.workflow {
		t.Fatalf("workflow detail disagrees with the registry: %+v (%v)", workflows, err)
	}

	reset := newAPI(scenario)
	alias := read(reset, http.MethodGet, "/api/v3"+numeric, `"different"`, http.StatusOK)
	if !bytes.Equal(first.Body.Bytes(), alias.Body.Bytes()) || alias.Header().Get("ETag") != etag {
		t.Fatal("workflow detail changed by alias, API prefix, or restart")
	}
	if cached := read(reset, http.MethodGet, numeric, "W/"+etag, http.StatusNotModified); cached.Body.Len() != 0 || cached.Header().Get("ETag") != etag {
		t.Fatal("304 must retain the ETag without a body")
	}
	other := read(api, http.MethodGet, "/repos/simulator/repo-00002/actions/workflows/1", etag, http.StatusOK)
	if other.Header().Get("ETag") == etag {
		t.Fatal("different repositories must not share a workflow detail ETag")
	}
	for _, missing := range []string{
		list + "/2", list + "/01", list + "/simulated.yml", numeric + "/extra",
		"/repos/simulator/repo-00001/actions/workflows/1", "/repos/simulator/repo-00003/actions/workflows/1",
		"/repos/unknown/repo-00001-renamed/actions/workflows/1",
	} {
		if absent := read(api, http.MethodGet, missing, "*", http.StatusNotFound); absent.Header().Get("ETag") != "" {
			t.Fatal("a missing workflow must not have an ETag")
		}
	}
	if denied := read(api, http.MethodPost, numeric, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet || denied.Header().Get("ETag") != "" {
		t.Fatal("workflow detail must be GET-only")
	}
	read(api, http.MethodPost, numeric+"/dispatches", "", http.StatusNotFound)
	deleted := scenario
	deleted.DeleteRepositories = true
	read(newAPI(deleted), http.MethodGet, numeric, "", http.StatusNotFound)
	noHistory := scenario
	noHistory.History = nil
	read(newAPI(noHistory), http.MethodGet, numeric, "", http.StatusNotFound)
}

func TestHistoryWorkflowDetailUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "workflow-detail-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/repos/simulator/repo-00001/actions/workflows/1", nil)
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
