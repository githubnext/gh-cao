package simulator

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHistoryWorkflowRunsByHeadSHA(t *testing.T) {
	scenario := Scenario{Name: "revision-filter", Seed: 42, Repositories: 2,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	const repo = "/repos/simulator/repo-00001"
	const named = repo + "/actions/workflows/simulated.lock.yml/runs"
	const numeric = repo + "/actions/workflows/1/runs"
	request := func(api *API, method, path, etag string, status int) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		req.Header.Set("If-None-Match", etag)
		api.ServeHTTP(response, req)
		if response.Code != status || response.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("%s %s: status %d, want %d with rate headers; body: %s", method, path, response.Code, status, response.Body)
		}
		return response
	}
	type run struct {
		ID        int64     `json:"id"`
		SHA       string    `json:"head_sha"`
		CreatedAt time.Time `json:"created_at"`
	}
	decode := func(response *httptest.ResponseRecorder, total int) []run {
		t.Helper()
		var page struct {
			Total int   `json:"total_count"`
			Runs  []run `json:"workflow_runs"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || page.Total != total || page.Runs == nil {
			t.Fatalf("invalid workflow-runs envelope (want total %d): %+v (%v)", total, page, err)
		}
		return page.Runs
	}
	all := request(api, http.MethodGet, "/api/v3"+named, "", http.StatusOK)
	runs := decode(all, 32)
	if len(runs) != 32 {
		t.Fatalf("got %d unfiltered runs, want 32", len(runs))
	}
	if byID := request(api, http.MethodGet, numeric, "", http.StatusOK); byID.Body.String() != all.Body.String() {
		t.Fatal("workflow file and numeric selectors returned different histories")
	}
	var head struct {
		SHA string `json:"sha"`
	}
	ref := request(api, http.MethodGet, repo+"/commits/main", "", http.StatusOK)
	if err := json.Unmarshal(ref.Body.Bytes(), &head); err != nil || head.SHA == "" || runs[0].SHA != head.SHA {
		t.Fatalf("newest run SHA did not match branch head: %v", err)
	}
	bySHA := make(map[string][]run)
	for i, item := range runs {
		if decoded, err := hex.DecodeString(item.SHA); err != nil || len(decoded) != 20 || item.ID != int64(i+1) {
			t.Fatalf("invalid synthetic run identity: %+v", item)
		}
		bySHA[item.SHA] = append(bySHA[item.SHA], item)
	}
	headRuns := decode(request(api, http.MethodGet, named+"?head_sha="+head.SHA, "", http.StatusOK), len(bySHA[head.SHA]))
	if !slices.Equal(headRuns, bySHA[head.SHA]) {
		t.Fatal("branch head filter did not return exactly its runs")
	}
	var want []run
	for _, item := range runs {
		if group := bySHA[item.SHA]; item.SHA != head.SHA && len(group) > 1 {
			want = group
			break
		}
	}
	if len(want) < 2 {
		t.Fatal("expected a historical SHA with multiple runs")
	}
	query := named + "?head_sha=" + want[0].SHA + "&per_page=1"
	page := request(api, http.MethodGet, query, "", http.StatusOK)
	etag := page.Header().Get("ETag")
	if etag == "" {
		t.Fatal("filtered page has no ETag")
	}
	for i, expected := range want {
		if got := decode(page, len(want)); !slices.Equal(got, []run{expected}) {
			t.Fatalf("page %d returned %+v, want %+v", i+1, got, expected)
		}
		link := page.Header().Get("Link")
		if i == len(want)-1 {
			if link != "" {
				t.Fatal("final filtered page must not have a next link")
			}
			break
		}
		target, _, ok := strings.Cut(strings.TrimPrefix(link, "<"), `>; rel="next"`)
		next, err := url.Parse(target)
		if !ok || err != nil || next.Query().Get("head_sha") != expected.SHA || next.Query().Get("per_page") != "1" {
			t.Fatalf("Link did not preserve filter and page size: %q", link)
		}
		page = request(api, http.MethodGet, next.RequestURI(), "", http.StatusOK)
		if page.Header().Get("ETag") == etag {
			t.Fatal("different page bodies must not share an ETag")
		}
	}
	if got := request(api, http.MethodGet, query, "W/"+etag, http.StatusNotModified); got.Body.Len() != 0 || got.Header().Get("Link") == "" {
		t.Fatal("304 must retain pagination metadata without a body")
	}
	reset, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	request(reset, http.MethodGet, query, etag, http.StatusNotModified)

	bound := want[1].CreatedAt.Format(time.RFC3339)
	windowed := request(api, http.MethodGet, query+"&created="+url.QueryEscape(bound+".."+bound), "", http.StatusOK)
	if got := decode(windowed, 1); !slices.Equal(got, want[1:2]) || windowed.Header().Get("Link") != "" {
		t.Fatalf("date and SHA bounds were not intersected before pagination: %+v", got)
	}
	for _, path := range []string{query + "&page=100", named + "?head_sha=" + strings.Repeat("0", 40), strings.Replace(query, "repo-00001", "repo-00002", 1)} {
		total := 0
		if path == query+"&page=100" {
			total = len(want)
		}
		response := request(api, http.MethodGet, path, "", http.StatusOK)
		if len(decode(response, total)) != 0 || response.Header().Get("Link") != "" {
			t.Fatal("no matching page should contain runs or a next link")
		}
	}
	var attempt run
	response := request(api, http.MethodGet, fmt.Sprintf("%s/actions/runs/%d/attempts/1", repo, want[1].ID), "", http.StatusOK)
	if err := json.Unmarshal(response.Body.Bytes(), &attempt); err != nil || attempt != want[1] {
		t.Fatalf("exact attempt disagrees with run list: %+v (%v)", attempt, err)
	}
	request(api, http.MethodGet, named+"?per_page=101", "", http.StatusBadRequest)
	request(api, http.MethodGet, strings.Replace(named, "simulated.lock.yml", "missing.yml", 1), "", http.StatusNotFound)
	request(api, http.MethodGet, strings.Replace(named, "repo-00001", "repo-00003", 1), "", http.StatusNotFound)
	if response := request(api, http.MethodPost, named, "", http.StatusMethodNotAllowed); response.Header().Get("Allow") != http.MethodGet {
		t.Fatal("workflow run list is GET-only")
	}
}

func TestHistoryWorkflowRunsUseScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "revision-filter-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 10, AsOf: "2026-10-01T12:00:00Z"},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i, status := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusOK, http.StatusForbidden} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
			"/repos/simulator/repo-00001/actions/workflows/simulated.lock.yml/runs?head_sha="+historyCommitSHA("00001"), nil)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != status {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, response.Code, status, response.Body)
		}
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryRevisionGroupFit(t *testing.T) {
	scenario := Scenario{Seed: 42, Repositories: 16,
		History: &History{Days: 1, RunsPerDay: 2048, AsOf: "2026-10-01T12:00:00Z"}}
	var sizes []int
	var frequencies [5]int
	for repo := 1; repo <= scenario.Repositories; repo++ {
		last := 0
		for span := range scenario.historyRevisions(repo, 0, scenario.History.RunsPerDay) {
			size := span.end - span.start
			if span.start != last || size < 1 || size > 4 {
				t.Fatalf("revision groups must partition history: preceding end %d, group %+v", last, span)
			}
			last = span.end
			frequencies[size]++
			sizes = append(sizes, size)
		}
		if last != scenario.History.RunsPerDay {
			t.Fatalf("last revision ended at %d, want %d", last, scenario.History.RunsPerDay)
		}
	}
	slices.Sort(sizes)
	probabilities := []int{5, 25, 50, 75, 95}
	want := []int{1, 2, 2, 2, 4}
	got := make([]int, len(want))
	for i, probability := range probabilities {
		got[i] = sizes[(probability*len(sizes)+99)/100-1]
	}
	t.Logf("revision groups n=%d frequencies by sizes 1–4=%v p5/p25/p50/p75/p95=%v", len(sizes), frequencies[1:], got)
	if !slices.Equal(got, want) {
		t.Fatalf("revision group quantiles %v, want %v", got, want)
	}
	for i, count := range []int{5, 19, 2, 2} {
		observed := float64(frequencies[i+1]) / float64(len(sizes))
		fitted := float64(count) / 28
		if observed < fitted-0.015 || observed > fitted+0.015 {
			t.Errorf("group size %d frequency %.4f, want %.4f ± 0.015", i+1, observed, fitted)
		}
	}
}
