package simulator

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

type testGitObject struct {
	SHA string `json:"sha"`
	URL string `json:"url"`
}

type testGitCommit struct {
	testGitObject
	Tree    testGitObject   `json:"tree"`
	Parents []testGitObject `json:"parents"`
	Author  struct {
		Date time.Time `json:"date"`
	} `json:"author"`
	Committer struct {
		Date time.Time `json:"date"`
	} `json:"committer"`
	Message string `json:"message"`
}

func TestHistoryGitCommit(t *testing.T) {
	scenario := Scenario{Name: "git-commit", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	newAPI := func(s Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(s, 1)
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
			response.Header().Get("Content-Type") != "application/json" || response.Header().Get("Link") != "" {
			t.Fatalf("%s %s: status=%d, want=%d, headers=%v, body=%s", method, path, response.Code, want, response.Header(), response.Body)
		}
		return response
	}
	const repo = "/repos/simulator/repo-00001-renamed"
	const commits = repo + "/git/commits/"
	var branch testGitObject
	if err := json.Unmarshal(read(api, http.MethodGet, repo+"/commits/main", "", http.StatusOK).Body.Bytes(), &branch); err != nil || branch.SHA == "" {
		t.Fatalf("could not resolve head SHA: %v", err)
	}
	path := commits + branch.SHA
	first := read(api, http.MethodGet, "/api/v3"+path, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	reset := newAPI(scenario)
	replay := read(reset, http.MethodGet, path, "", http.StatusOK)
	if etag == "" || replay.Header().Get("ETag") != etag || !bytes.Equal(first.Body.Bytes(), replay.Body.Bytes()) {
		t.Fatal("Git commit representation is not stable across API restarts")
	}
	notModified := read(reset, http.MethodGet, path, "W/"+etag, http.StatusNotModified)
	if notModified.Body.Len() != 0 || notModified.Header().Get("ETag") != etag {
		t.Fatal("conditional GET did not retain the ETag with an empty body")
	}
	var commit testGitCommit
	if err := json.Unmarshal(first.Body.Bytes(), &commit); err != nil || commit.SHA != branch.SHA ||
		commit.URL != "https://api.github.com"+path || !commit.Author.Date.Equal(commit.Committer.Date) ||
		commit.Author.Date.IsZero() || len(commit.Parents) != 1 || commit.Message == "" {
		t.Fatalf("unexpected Git commit payload %+v (%v)", commit, err)
	}
	if tree, err := hex.DecodeString(commit.Tree.SHA); err != nil || len(tree) != 20 || commit.Tree.SHA == commit.SHA ||
		commit.Tree.URL != "https://api.github.com"+repo+"/git/trees/"+commit.Tree.SHA {
		t.Fatalf("invalid synthetic tree reference: %+v", commit.Tree)
	}
	parent := read(api, http.MethodGet, commits+commit.Parents[0].SHA, etag, http.StatusOK)
	if parent.Header().Get("ETag") == etag {
		t.Fatal("different commits must have distinct ETags")
	}
	other := "/repos/simulator/repo-00002/git/commits/"
	for _, missing := range []string{
		commits + "main", commits + branch.SHA[:7], commits + strings.Repeat("z", 40), commits + strings.Repeat("0", 40),
		strings.TrimSuffix(commits, "/"), path + "/logs", other + branch.SHA, other + commit.Parents[0].SHA,
		strings.Replace(path, "-renamed", "", 1), strings.Replace(path, "simulator/", "unknown/", 1),
	} {
		if absent := read(api, http.MethodGet, missing, "*", http.StatusNotFound); absent.Header().Get("ETag") != "" {
			t.Fatal("not-found response has an ETag")
		}
	}
	if denied := read(api, http.MethodPost, path, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("Git commit objects must be GET-only")
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	read(newAPI(deleted), http.MethodGet, path, "", http.StatusNotFound)
	withoutHistory := scenario
	withoutHistory.History = nil
	read(newAPI(withoutHistory), http.MethodGet, path, "", http.StatusNotFound)
}

func TestHistoryGitCommitUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "git-commit-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
			"/repos/simulator/repo-00001/git/commits/"+historyCommitSHA("00001"), nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, response.Code, want, response.Body)
		}
		if i == 0 {
			etag = response.Header().Get("ETag")
		}
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryGitCommitChainPreservesRevisionFit(t *testing.T) {
	const repos, runsPerRepo = 64, 96
	scenario := Scenario{Name: "git-commit-distribution", Seed: 42, Repositories: repos,
		History: &History{Days: 1, RunsPerDay: runsPerRepo, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string, dst any) {
		t.Helper()
		response := httptest.NewRecorder()
		api.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s: status=%d, body=%s", path, response.Code, response.Body)
		}
		if err := json.Unmarshal(response.Body.Bytes(), dst); err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
	}
	var sizes []int
	var frequencies [5]int
	for index := range repos {
		repo := "/repos/" + repositoryName(index)
		var listed struct {
			Runs []struct {
				SHA       string    `json:"head_sha"`
				CreatedAt time.Time `json:"created_at"`
			} `json:"workflow_runs"`
		}
		get(repo+"/actions/workflows/1/runs", &listed)
		if len(listed.Runs) != runsPerRepo {
			t.Fatalf("got %d runs, want %d", len(listed.Runs), runsPerRepo)
		}
		sha := listed.Runs[0].SHA
		for start := 0; start < len(listed.Runs); {
			end := start + 1
			for end < len(listed.Runs) && listed.Runs[end].SHA == listed.Runs[start].SHA {
				end++
			}
			if sha != listed.Runs[start].SHA {
				t.Fatal("commit chain skipped or reordered a revision from the run list")
			}
			var commit testGitCommit
			get(repo+"/git/commits/"+sha, &commit)
			if commit.SHA != sha || !commit.Committer.Date.Equal(listed.Runs[end-1].CreatedAt) || commit.Parents == nil {
				t.Fatalf("unexpected commit for a run group: %+v", commit)
			}
			var tree testGitTree
			get(repo+"/git/trees/"+commit.Tree.SHA+"?recursive=1", &tree)
			if tree.SHA != commit.Tree.SHA || tree.Truncated == nil || *tree.Truncated ||
				len(tree.Entries) != 4 || tree.Entries[2].Path != historyWorkflowPath || tree.Entries[3].Path != historyAwConfigPath {
				t.Fatalf("run group does not resolve to a complete fixture tree: %+v", tree)
			}
			size := end - start
			if size < 1 || size > 4 {
				t.Fatalf("unexpected group size %d", size)
			}
			sizes = append(sizes, size)
			frequencies[size]++
			wantParents := 1
			if end == len(listed.Runs) {
				wantParents = 0
			}
			if len(commit.Parents) != wantParents {
				t.Fatalf("got %d parents, want %d", len(commit.Parents), wantParents)
			}
			if wantParents != 0 {
				sha = commit.Parents[0].SHA
			}
			start = end
		}
	}
	slices.Sort(sizes)
	got := make([]int, 0, 5)
	for _, p := range []int{5, 25, 50, 75, 95} {
		got = append(got, sizes[(p*len(sizes)+99)/100-1])
	}
	t.Logf("addressable revisions n=%d, frequencies by size=%v, p5/p25/p50/p75/p95=%v", len(sizes), frequencies[1:], got)
	if want := []int{1, 2, 2, 2, 4}; !slices.Equal(got, want) {
		t.Fatalf("runs per addressable commit quantiles %v, want %v", got, want)
	}
	for i, count := range []int{5, 19, 2, 2} {
		observed := float64(frequencies[i+1]) / float64(len(sizes))
		fitted := float64(count) / 28
		if observed < fitted-0.025 || observed > fitted+0.025 {
			t.Errorf("size %d frequency %.4f, want %.4f ± 0.025", i+1, observed, fitted)
		}
	}
}
