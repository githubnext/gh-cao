package simulator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistoryWorkflowListPagesAndRevalidates(t *testing.T) {
	scenario := Scenario{Name: "workflow-list", Seed: 42, Repositories: 2, RenameRepositories: true,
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
			response.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("%s %s: got %d, want %d; headers=%v body=%s", method, target, response.Code, want, response.Header(), response.Body)
		}
		return response
	}
	type listing struct {
		TotalCount int `json:"total_count"`
		Workflows  []struct {
			ID      int    `json:"id"`
			Path    string `json:"path"`
			URL     string `json:"url"`
			HTMLURL string `json:"html_url"`
		} `json:"workflows"`
	}
	decode := func(response *httptest.ResponseRecorder) listing {
		t.Helper()
		var result listing
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Workflows == nil {
			t.Fatalf("expected a workflow listing: %s (%v)", response.Body, err)
		}
		return result
	}

	const list = "/repos/simulator/repo-00001-renamed/actions/workflows"
	api := newAPI(scenario)
	first := read(api, http.MethodGet, list+"?per_page=100&page=1", "", http.StatusOK)
	page := decode(first)
	detail := read(api, http.MethodGet, list+"/1", "", http.StatusOK)
	var row map[string]any
	if err := json.Unmarshal(detail.Body.Bytes(), &row); err != nil {
		t.Fatal(err)
	}
	if page.TotalCount != 1 || len(page.Workflows) != 1 || page.Workflows[0].ID != historyWorkflowID ||
		page.Workflows[0].URL != "https://api.github.com"+list+"/1" || first.Header().Get("Link") != "" {
		t.Fatalf("invalid first page: %+v", page)
	}
	var rows struct {
		Workflows []map[string]any `json:"workflows"`
	}
	_ = json.Unmarshal(first.Body.Bytes(), &rows)
	listedRow, _ := json.Marshal(rows.Workflows[0])
	detailRow, _ := json.Marshal(row)
	if !bytes.Equal(listedRow, detailRow) {
		t.Fatalf("list row differs from detail: %s vs %s", listedRow, detailRow)
	}

	// The registry has one workflow: later pages are empty, not repeats.
	beyond := decode(read(api, http.MethodGet, list+"?per_page=100&page=2", "", http.StatusOK))
	if beyond.TotalCount != 1 || len(beyond.Workflows) != 0 {
		t.Fatalf("page 2 must be empty with the same total: %+v", beyond)
	}
	small := read(api, http.MethodGet, list+"?per_page=1", "", http.StatusOK)
	if len(decode(small).Workflows) != 1 || small.Header().Get("Link") != "" {
		t.Fatal("a single-row registry has no next page")
	}

	// Determinism, API-prefix independence, and conditional reads.
	tag := first.Header().Get("ETag")
	fresh := newAPI(scenario)
	again := read(fresh, http.MethodGet, "/api/v3"+list+"?per_page=100&page=1", "", http.StatusOK)
	if tag == "" || !bytes.Equal(again.Body.Bytes(), first.Body.Bytes()) || again.Header().Get("ETag") != tag {
		t.Fatal("a fixed seed must reproduce the representation and ETag")
	}
	if cached := read(fresh, http.MethodGet, list+"?per_page=100&page=1", "W/"+tag, http.StatusNotModified); cached.Body.Len() != 0 || cached.Header().Get("ETag") != tag {
		t.Fatal("304 must retain the ETag without a body")
	}
	if other := read(api, http.MethodGet, "/repos/simulator/repo-00002/actions/workflows", tag, http.StatusOK); other.Header().Get("ETag") == tag {
		t.Fatal("different repositories must not share a list ETag")
	}
	if empty := read(api, http.MethodGet, list+"?page=2", tag, http.StatusOK); empty.Header().Get("ETag") == tag {
		t.Fatal("distinct representations must not share an ETag")
	}

	for _, invalid := range []string{"?page=0", "?per_page=0", "?per_page=101", "?page=x", "?per_page=", "?page=1&page=2", "?state=active"} {
		if bad := read(api, http.MethodGet, list+invalid, "*", http.StatusBadRequest); bad.Header().Get("ETag") != "" {
			t.Fatalf("%s must not have an ETag", invalid)
		}
	}
	for _, missing := range []string{
		"/repos/simulator/repo-00001/actions/workflows", "/repos/simulator/repo-00003/actions/workflows",
		"/repos/unknown/repo-00001-renamed/actions/workflows",
	} {
		if absent := read(api, http.MethodGet, missing, "*", http.StatusNotFound); absent.Header().Get("ETag") != "" {
			t.Fatal("a missing repository must not have an ETag")
		}
	}
	if denied := read(api, http.MethodPost, list, "", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("workflow list must be GET-only")
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	read(newAPI(deleted), http.MethodGet, list, "", http.StatusNotFound)
	noHistory := scenario
	noHistory.History = nil
	read(newAPI(noHistory), http.MethodGet, list, "", http.StatusNotFound)
}

func TestHistoryWorkflowListUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "workflow-list-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/repos/simulator/repo-00001/actions/workflows?per_page=100&page=1", nil)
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
}
