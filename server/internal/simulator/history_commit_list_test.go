package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

type testHistoryListedCommit struct {
	testGitObject
	Commit  testGitCommit   `json:"commit"`
	Parents []testGitObject `json:"parents"`
}

func requestHistoryCommitList(t *testing.T, api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("If-None-Match", etag)
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	if res.Code != want || res.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s: status %d, want %d, headers %v, body %s", method, path, res.Code, want, res.Header(), res.Body)
	}
	return res
}

func decodeHistoryCommitList(t *testing.T, res *httptest.ResponseRecorder) []testHistoryListedCommit {
	t.Helper()
	var commits []testHistoryListedCommit
	if err := json.Unmarshal(res.Body.Bytes(), &commits); err != nil || commits == nil {
		t.Fatalf("expected a commit array: %s (%v)", res.Body, err)
	}
	return commits
}

func TestHistoryCommitListPagesAndFilters(t *testing.T) {
	scenario := Scenario{Name: "commit-list", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 96, AsOf: "2026-12-01T00:00:00Z"}}
	newAPI := func(s Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(s, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	api := newAPI(scenario)
	const repo = "/repos/simulator/repo-00001-renamed"
	const endpoint = repo + "/commits"
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		return requestHistoryCommitList(t, api, http.MethodGet, path, "", http.StatusOK)
	}
	first := get("/api/v3" + endpoint)
	rows := decodeHistoryCommitList(t, first)
	if len(rows) != 30 || rows[0].SHA != historyCommitSHA("00001") {
		t.Fatalf("default page did not start at the branch head or contain 30 commits: %d rows", len(rows))
	}
	link := first.Header().Get("Link")
	next, _, ok := strings.Cut(strings.TrimPrefix(link, "<"), `>; rel="next"`)
	if !ok || next != "http://example.com/api/v3"+endpoint+"?page=2" {
		t.Fatalf("invalid Enterprise next Link: %q", link)
	}
	tag := first.Header().Get("ETag")
	fresh := newAPI(scenario)
	identical := requestHistoryCommitList(t, fresh, http.MethodGet, "/api/v3"+endpoint, "", http.StatusOK)
	cached := requestHistoryCommitList(t, fresh, http.MethodGet, "/api/v3"+endpoint, "W/"+tag, http.StatusNotModified)
	if tag == "" || !bytes.Equal(identical.Body.Bytes(), first.Body.Bytes()) || identical.Header().Get("ETag") != tag ||
		cached.Body.Len() != 0 || cached.Header().Get("ETag") != tag || cached.Header().Get("Link") != link {
		t.Fatal("fixed seed must reproduce the representation, ETag and paging metadata")
	}

	lastPage := get(next)
	rows = append(rows, decodeHistoryCommitList(t, lastPage)...)
	if lastPage.Header().Get("Link") != "" || len(rows) <= 30 {
		t.Fatal("expected a nonempty final second page")
	}
	seen := make(map[string]bool, len(rows))
	for i, row := range rows {
		var object testGitCommit
		if err := json.Unmarshal(get(repo+"/git/commits/"+row.SHA).Body.Bytes(), &object); err != nil {
			t.Fatal(err)
		}
		if seen[row.SHA] || row.SHA != object.SHA || row.Commit.Tree != object.Tree ||
			!row.Commit.Committer.Date.Equal(object.Committer.Date) || !row.Commit.Author.Date.Equal(object.Author.Date) ||
			row.Commit.Message != object.Message || row.URL != "https://api.github.com"+endpoint+"/"+row.SHA || row.Parents == nil {
			t.Fatalf("list row %d does not match its Git object", i)
		}
		seen[row.SHA] = true
		if i+1 < len(rows) {
			if len(row.Parents) != 1 || row.Parents[0].SHA != rows[i+1].SHA ||
				!row.Commit.Committer.Date.After(rows[i+1].Commit.Committer.Date) {
				t.Fatalf("commit order or parent link broken after row %d", i)
			}
		} else if len(row.Parents) != 0 {
			t.Fatal("final commit is not the root")
		}
	}

	date := func(index int) string { return rows[index].Commit.Committer.Date.Format(time.RFC3339Nano) }
	query := url.Values{"until": {date(1)}, "since": {date(2)}, "per_page": {"1"}}
	bounded := get("/api/v3" + endpoint + "?" + query.Encode())
	selected := decodeHistoryCommitList(t, bounded)
	query.Set("page", "2")
	if len(selected) != 1 || selected[0].SHA != rows[1].SHA ||
		bounded.Header().Get("Link") != "<http://example.com/api/v3"+endpoint+"?"+query.Encode()+`>; rel="next"` {
		t.Fatal("inclusive date filter lost the first matching commit or filter pagination")
	}
	bounded = get(endpoint + "?" + query.Encode())
	selected = decodeHistoryCommitList(t, bounded)
	if len(selected) != 1 || selected[0].SHA != rows[2].SHA || bounded.Header().Get("Link") != "" {
		t.Fatal("inclusive date filter lost the final matching commit")
	}
	query = url.Values{"until": {rows[1].Commit.Committer.Date.Add(-time.Nanosecond).Format(time.RFC3339Nano)}, "per_page": {"1"}}
	selected = decodeHistoryCommitList(t, get(endpoint+"?"+query.Encode()))
	if len(selected) != 1 || selected[0].SHA != rows[2].SHA {
		t.Fatal("a cutoff just before a commit must fall back to its parent")
	}
	for _, path := range []string{historyWorkflowPath, ".github/workflows"} {
		selected = decodeHistoryCommitList(t, get(endpoint+"?path="+url.QueryEscape(path)))
		if len(selected) != 1 || selected[0].SHA != rows[len(rows)-1].SHA {
			t.Fatalf("only the root commit introduced the unchanged fixture path %q", path)
		}
	}
	for _, suffix := range []string{"?path=absent.md", "?page=500", "?path=" + url.QueryEscape(historyWorkflowPath) + "&since=" + date(0),
		"?until=" + rows[len(rows)-1].Commit.Committer.Date.Add(-time.Nanosecond).Format(time.RFC3339Nano)} {
		res := get(endpoint + suffix)
		if res.Body.String() != "[]" || res.Header().Get("Link") != "" {
			t.Fatalf("%s: expected an empty final page, got %s", suffix, res.Body)
		}
	}
	for _, suffix := range []string{"?until=bad", "?since=", "?since=" + date(0) + "&until=" + date(1), "?page=0",
		"?per_page=101", "?page=1&page=2", "?path=../bad", "?path=%ZZ", "?sha=main"} {
		res := requestHistoryCommitList(t, api, http.MethodGet, endpoint+suffix, "*", http.StatusBadRequest)
		if res.Header().Get("ETag") != "" || res.Header().Get("Link") != "" {
			t.Fatalf("invalid query %s returned success headers", suffix)
		}
	}
	denied := requestHistoryCommitList(t, api, http.MethodPost, endpoint, "*", http.StatusMethodNotAllowed)
	if denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("commit list must advertise its supported method")
	}
	for _, repo := range []string{"/repos/simulator/repo-00001", "/repos/simulator/repo-00003", "/repos/unknown/repo-00001-renamed"} {
		requestHistoryCommitList(t, api, http.MethodGet, repo+"/commits", "*", http.StatusNotFound)
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	requestHistoryCommitList(t, newAPI(deleted), http.MethodGet, endpoint, "*", http.StatusNotFound)
	withoutHistory := scenario
	withoutHistory.History = nil
	requestHistoryCommitList(t, newAPI(withoutHistory), http.MethodGet, endpoint, "*", http.StatusNotFound)
}

func TestHistoryCommitListUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "commit-list-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 4, AsOf: "2026-12-01T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	const endpoint = "/repos/simulator/repo-00001/commits"
	first := requestHistoryCommitList(t, api, http.MethodGet, endpoint, "", http.StatusOK)
	tag := first.Header().Get("ETag")
	if tag == "" || first.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatal("missing cache or rate-limit headers")
	}
	requestHistoryCommitList(t, api, http.MethodGet, endpoint, tag, http.StatusServiceUnavailable)
	cached := requestHistoryCommitList(t, api, http.MethodGet, endpoint, tag, http.StatusNotModified)
	if cached.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatal("conditional request did not report the exhausted scenario budget")
	}
	requestHistoryCommitList(t, api, http.MethodGet, endpoint, tag, http.StatusForbidden)
	if stats := api.Stats(); stats != (APIStats{Requests: 4, Metered: 4, RateLimited: 1}) {
		t.Fatalf("unexpected quota counters %+v", stats)
	}
}

func TestHistoryCommitListPreservesRevisionFit(t *testing.T) {
	const repos, runsPerRepo = 64, 96
	scenario := Scenario{Name: "commit-list-distribution", Seed: 42, Repositories: repos,
		History: &History{Days: 1, RunsPerDay: runsPerRepo, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var sizes []int
	var frequencies [5]int
	for repo := range repos {
		base := "/repos/" + repositoryName(repo)
		commits := decodeHistoryCommitList(t, requestHistoryCommitList(t, api, http.MethodGet, base+"/commits?per_page=100", "", http.StatusOK))
		res := requestHistoryCommitList(t, api, http.MethodGet, base+"/actions/workflows/1/runs", "", http.StatusOK)
		var runList struct {
			Runs []struct {
				SHA string `json:"head_sha"`
			} `json:"workflow_runs"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &runList); err != nil || len(runList.Runs) != runsPerRepo {
			t.Fatalf("failed to read %d runs: %v", runsPerRepo, err)
		}
		position := 0
		for _, commit := range commits {
			start := position
			for position < len(runList.Runs) && runList.Runs[position].SHA == commit.SHA {
				position++
			}
			size := position - start
			if size < 1 || size > 4 {
				t.Fatalf("%s: listed commit has %d consecutive matching runs", base, size)
			}
			sizes = append(sizes, size)
			frequencies[size]++
		}
		if position != runsPerRepo {
			t.Fatalf("%s: only %d runs represented by the commit list", base, position)
		}
	}
	slices.Sort(sizes)
	quantiles := make([]int, 0, 5)
	for _, p := range []int{5, 25, 50, 75, 95} {
		quantiles = append(quantiles, sizes[(p*len(sizes)+99)/100-1])
	}
	t.Logf("listed revisions n=%d, counts by group size=%v, p5/p25/p50/p75/p95=%v", len(sizes), frequencies[1:], quantiles)
	if !slices.Equal(quantiles, []int{1, 2, 2, 2, 4}) {
		t.Fatalf("runs per listed commit quantiles %v do not match the fitted generator", quantiles)
	}
	for i, fitted := range []float64{5.0 / 28, 19.0 / 28, 2.0 / 28, 2.0 / 28} {
		if got := float64(frequencies[i+1]) / float64(len(sizes)); math.Abs(got-fitted) > 0.05 {
			t.Fatalf("group size %d frequency %.4f deviates from fit %.4f", i+1, got, fitted)
		}
	}
}
