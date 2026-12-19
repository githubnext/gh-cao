package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requestHistoryRoot(t *testing.T, api *API, method, target, validator string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	if validator != "" {
		req.Header.Set("If-None-Match", validator)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func newHistoryRootAPI(t *testing.T, s Scenario) *API {
	t.Helper()
	api, err := NewAPIHandler(s, 1)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func TestHistoryRootContents(t *testing.T) {
	s := Scenario{Name: "root-contents", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-12-17T00:00:00Z"}}
	api := newHistoryRootAPI(t, s)
	const host = "https://api.github.com"
	const repo = "/repos/simulator/repo-00001-renamed"
	const root = repo + "/contents"
	read := func(api *API, method, target, validator string, want int) *httptest.ResponseRecorder {
		t.Helper()
		res := requestHistoryRoot(t, api, method, target, validator)
		if res.Code != want || res.Header().Get("Content-Type") != "application/json" ||
			res.Header().Get("X-RateLimit-Resource") != "core" || res.Header().Get("Link") != "" {
			t.Fatalf("%s %s: got %d, want %d: %v %s", method, target, res.Code, want, res.Header(), res.Body)
		}
		return res
	}
	first := read(api, http.MethodGet, "/api/v3"+root+"?per_page=1", "", http.StatusOK)
	var entries []struct {
		Name, Path, Type, SHA, URL string
		GitURL                     string            `json:"git_url"`
		HTMLURL                    string            `json:"html_url"`
		DownloadURL                *string           `json:"download_url"`
		Size                       *int              `json:"size"`
		Links                      map[string]string `json:"_links"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &entries); err != nil || len(entries) != 1 {
		t.Fatalf("expected the root directory array: %s (%v)", first.Body, err)
	}
	dir := entries[0]
	var tree testGitTree
	res := read(api, http.MethodGet, repo+"/git/trees/"+historyCommitTreeSHA(1), "", http.StatusOK)
	if err := json.Unmarshal(res.Body.Bytes(), &tree); err != nil || len(tree.Entries) != 1 {
		t.Fatalf("expected the existing Git root tree: %s (%v)", res.Body, err)
	}
	if dir.Name != ".github" || dir.Path != tree.Entries[0].Path || dir.Type != "dir" || dir.SHA != tree.Entries[0].SHA ||
		dir.GitURL != tree.Entries[0].URL || dir.DownloadURL != nil || dir.Size == nil || *dir.Size != 0 ||
		dir.URL != host+root+"/.github?ref=main" || dir.HTMLURL != "https://github.com/simulator/repo-00001-renamed/tree/main/.github" ||
		dir.Links["git"] != dir.GitURL || dir.Links["html"] != dir.HTMLURL || dir.Links["self"] != dir.URL ||
		!bytes.Contains(first.Body.Bytes(), []byte(`"download_url":null`)) {
		t.Fatalf("root entry does not represent the existing Git subtree: %+v", dir)
	}
	// The Git URL identifies a readable tree rather than a made-up subtree.
	read(api, http.MethodGet, strings.TrimPrefix(dir.GitURL, host), "", http.StatusOK)

	tag := first.Header().Get("ETag")
	fresh := newHistoryRootAPI(t, s)
	replay := read(fresh, http.MethodGet, root+"/?ref=refs%2Fheads%2Fmain", `"old"`, http.StatusOK)
	cached := read(fresh, http.MethodGet, root+"?ref=main", `"old", W/`+tag, http.StatusNotModified)
	if tag != strongETag(first.Body.Bytes()) || replay.Header().Get("ETag") != tag || !bytes.Equal(first.Body.Bytes(), replay.Body.Bytes()) ||
		cached.Header().Get("ETag") != tag || cached.Body.Len() != 0 {
		t.Fatal("fixed seed, equivalent refs and restart must preserve the body and validator")
	}

	sha := s.historyRunSHA(1, 8)
	pinned := read(api, http.MethodGet, root+"?ref="+sha, tag, http.StatusOK)
	if !bytes.Contains(pinned.Body.Bytes(), []byte("?ref="+sha)) || !bytes.Contains(pinned.Body.Bytes(), []byte(dir.SHA)) {
		t.Fatalf("pinned read did not retain the same tree and the requested revision: %s", pinned.Body)
	}
	for _, absent := range []string{
		root + "?ref=next", root + "?ref=" + sha[:7], root + "?ref=" + strings.Repeat("a", 40),
		root + "?ref=" + s.historyRunSHA(2, 8), strings.Replace(root, "-renamed", "", 1),
		"/repos/simulator/repo-00003/contents", "/repos/unknown/repo-00001/contents",
	} {
		if res := read(api, http.MethodGet, absent, "*", http.StatusNotFound); res.Header().Get("ETag") != "" {
			t.Fatalf("missing contents has an ETag: %s", absent)
		}
	}
	if res := read(api, http.MethodPost, root, "*", http.StatusMethodNotAllowed); res.Header().Get("Allow") != http.MethodGet || res.Header().Get("ETag") != "" {
		t.Fatalf("root contents must be read-only: %v", res.Header())
	}
	deleted, withoutHistory := s, s
	deleted.DeleteRepositories = true
	withoutHistory.History = nil
	read(newHistoryRootAPI(t, deleted), http.MethodGet, root, "", http.StatusNotFound)
	read(newHistoryRootAPI(t, withoutHistory), http.MethodGet, root, "", http.StatusNotFound)
}

func TestHistoryRootContentsCoverage(t *testing.T) {
	const repos, readsPerRepo = 256, 8
	s := Scenario{Name: "root-contents-coverage", Seed: 42, Repositories: repos,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-12-17T00:00:00Z"}}
	api := newHistoryRootAPI(t, s)
	var arrays, missing int
	for repo := range repos {
		root := "/repos/" + repositoryName(repo) + "/contents"
		for i := range readsPerRepo {
			ref := s.historyRunSHA(repo+1, i*4)
			res := requestHistoryRoot(t, api, http.MethodGet, root+"?ref="+ref, "")
			var entries []json.RawMessage
			if res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &entries) == nil && len(entries) == 1 {
				arrays++
			}
		}
		res := requestHistoryRoot(t, api, http.MethodGet, root+fmt.Sprintf("?ref=missing-%d", repo), "*")
		if res.Code == http.StatusNotFound && res.Header().Get("ETag") == "" {
			missing++
		}
	}
	t.Logf("fixture-consistent arrays: %d/%d; explicit ref misses: %d/%d", arrays, repos*readsPerRepo, missing, repos)
	if arrays != repos*readsPerRepo || missing != repos {
		t.Fatal("the root resource must consistently expose the existing snapshot and reject unknown refs")
	}
}

func TestHistoryRootContentsUsesScenarioMiddleware(t *testing.T) {
	api := newHistoryRootAPI(t, Scenario{Name: "root-contents-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-12-17T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}})
	var tag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		res := requestHistoryRoot(t, api, http.MethodGet, "/repos/simulator/repo-00001/contents", tag)
		if res.Code != want {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, res.Code, want, res.Body)
		}
		if i == 0 {
			tag = res.Header().Get("ETag")
		}
		if want == http.StatusNotModified && (res.Header().Get("X-RateLimit-Remaining") != "0" || res.Body.Len() != 0) {
			t.Fatalf("revalidation lost quota or returned a body: %v %s", res.Header(), res.Body)
		}
	}
	if stats := api.Stats(); stats != (APIStats{Requests: 4, Metered: 4, RateLimited: 1}) {
		t.Fatalf("unexpected root Contents quota counters: %+v", stats)
	}
}
