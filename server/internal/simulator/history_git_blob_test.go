package simulator

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-github/v66/github"
)

type testGitBlob struct {
	testGitObject
	Size     int    `json:"size"`
	Encoding string `json:"encoding"`
	Content  string `json:"content"`
}

func requestHistoryBlob(t *testing.T, api *API, method, path, accept, etag string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	r.Header.Set("Accept", accept)
	r.Header.Set("If-None-Match", etag)
	w := httptest.NewRecorder()
	api.ServeHTTP(w, r)
	return w
}

func TestHistoryGitBlob(t *testing.T) {
	scenario := Scenario{Name: "git-blob", Seed: 42, Repositories: 3, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-12-09T00:00:00Z"}}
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
	const rawMedia = "application/vnd.github.raw+json"
	const jsonMedia = "application/vnd.github+json"
	sha := historyBlobSHA(historyWorkflowSource(1))
	endpoint := repo + "/git/blobs/" + sha
	get := func(api *API, path, accept, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := requestHistoryBlob(t, api, http.MethodGet, path, accept, etag)
		if w.Code != want || w.Header().Get("Link") != "" || w.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("GET %s: status=%d, want=%d, headers=%v, body=%s", path, w.Code, want, w.Header(), w.Body)
		}
		return w
	}
	jsonBody := get(api, "/api/v3"+endpoint, jsonMedia, "", http.StatusOK)
	var blob testGitBlob
	if err := json.Unmarshal(jsonBody.Body.Bytes(), &blob); err != nil {
		t.Fatal(err)
	}
	contents, err := base64.StdEncoding.DecodeString(blob.Content)
	if err != nil || blob.SHA != sha || blob.URL != "https://api.github.com"+endpoint || blob.Encoding != "base64" ||
		blob.Size != len(contents) || string(contents) != historyWorkflowSource(1) {
		t.Fatalf("blob does not describe the synthetic file: %+v (%v)", blob, err)
	}
	jsonTag := jsonBody.Header().Get("ETag")
	restarted := newAPI(scenario)
	raw := get(restarted, endpoint, rawMedia, jsonTag, http.StatusOK)
	rawTag := raw.Header().Get("ETag")
	if jsonTag == "" || rawTag == "" || jsonTag == rawTag || !bytes.Equal(raw.Body.Bytes(), contents) ||
		jsonBody.Header().Get("Content-Type") != "application/json" || raw.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatal("raw and JSON must serve the same file with distinct representations and ETags")
	}
	for _, rep := range []struct {
		accept, etag string
		body         []byte
	}{{"", jsonTag, jsonBody.Body.Bytes()}, {rawMedia, rawTag, contents}} {
		replay := get(restarted, endpoint, rep.accept, "", http.StatusOK)
		cached := get(restarted, endpoint, rep.accept, `"other", W/`+rep.etag, http.StatusNotModified)
		if !bytes.Equal(replay.Body.Bytes(), rep.body) || replay.Header().Get("ETag") != rep.etag ||
			cached.Body.Len() != 0 || cached.Header().Get("ETag") != rep.etag ||
			replay.Header().Get("Vary") != "Accept" || cached.Header().Get("Vary") != "Accept" ||
			replay.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal("blob bytes and representation-specific cache headers must replay across restarts")
		}
	}
	if got := get(api, endpoint, "text/html", "*", http.StatusNotAcceptable); got.Header().Get("ETag") != "" {
		t.Fatal("unsupported representation returned an ETag")
	}
	for _, missing := range []string{
		repo + "/git/blobs", repo + "/git/blobs/" + sha[:7], repo + "/git/blobs/" + historyCommitTreeSHA(1), endpoint + "/extra",
		strings.Replace(endpoint, "repo-00001-renamed", "repo-00002", 1), // different fixture bytes
		strings.Replace(endpoint, "-renamed", "", 1), strings.Replace(endpoint, "simulator/", "unknown/", 1),
	} {
		if absent := get(api, missing, rawMedia, "*", http.StatusNotFound); absent.Header().Get("ETag") != "" ||
			absent.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("not-found blob must return a JSON error without an ETag: %s", missing)
		}
	}
	// A second repository containing the exact same bytes has the same synthetic content ID.
	get(api, strings.Replace(endpoint, "repo-00001-renamed", "repo-00003", 1), jsonMedia, "", http.StatusOK)
	if denied := requestHistoryBlob(t, api, http.MethodPost, endpoint, rawMedia, "*"); denied.Code != http.StatusMethodNotAllowed ||
		denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("blob endpoint must be GET-only")
	}
	deleted, withoutHistory := scenario, scenario
	deleted.DeleteRepositories, withoutHistory.History = true, nil
	for _, s := range []Scenario{deleted, withoutHistory} {
		get(newAPI(s), endpoint, jsonMedia, "", http.StatusNotFound)
	}

	// Exercise the exact raw client used by the repository-memory Git adapter.
	server := httptest.NewServer(api)
	defer server.Close()
	client, err := github.NewClient(server.Client()).WithEnterpriseURLs(server.URL, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := client.Git.GetBlobRaw(t.Context(), "simulator", "repo-00001-renamed", sha)
	if err != nil || !bytes.Equal(got, contents) {
		t.Fatalf("go-github raw read did not return the file bytes: %v", err)
	}
}

func TestHistoryGitBlobUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "git-blob-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-12-09T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	path := "/repos/simulator/repo-00001/git/blobs/" + historyBlobSHA(historyWorkflowSource(1))
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		got := requestHistoryBlob(t, api, http.MethodGet, path, "application/vnd.github.raw", etag)
		if got.Code != want {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, got.Code, want, got.Body)
		}
		if i == 0 {
			etag = got.Header().Get("ETag")
		}
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryGitBlobMatchesFixtureCohort(t *testing.T) {
	const count = 600
	scenario := Scenario{Name: "git-blob-cohort", Seed: 42, Repositories: count, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 16, AsOf: "2026-12-09T00:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var fixtureSizes, blobSizes []int
	for index := 1; index <= count; index++ {
		repo := "/repos/" + scenario.historyRepositoryName(index)
		tree := requestHistoryBlob(t, api, http.MethodGet, repo+"/git/trees/"+historyCommitTreeSHA(index)+"?recursive=1", "", "")
		var listed testGitTree
		if err := json.Unmarshal(tree.Body.Bytes(), &listed); tree.Code != http.StatusOK || err != nil || len(listed.Entries) != 3 {
			t.Fatalf("invalid synthetic tree: status=%d, err=%v", tree.Code, err)
		}
		entry := listed.Entries[2]
		if entry.Path != historyWorkflowPath || entry.Size == nil {
			t.Fatalf("tree did not advertise the workflow blob: %+v", entry)
		}
		file := requestHistoryBlob(t, api, http.MethodGet, repo+"/contents/"+entry.Path, "", "")
		var fixture testGitBlob
		if err := json.Unmarshal(file.Body.Bytes(), &fixture); file.Code != http.StatusOK || err != nil || fixture.Size != *entry.Size {
			t.Fatalf("fixture and tree disagree: status=%d, err=%v", file.Code, err)
		}
		fixtureSizes = append(fixtureSizes, fixture.Size)
		response := requestHistoryBlob(t, api, http.MethodGet, entry.URL, "", "")
		if response.Code == http.StatusNotFound {
			continue
		}
		var blob testGitBlob
		if err := json.Unmarshal(response.Body.Bytes(), &blob); response.Code != http.StatusOK || err != nil ||
			blob.Size != fixture.Size || blob.Content != fixture.Content || blob.Encoding != fixture.Encoding || blob.SHA != entry.SHA || blob.URL != entry.URL {
			t.Fatalf("read-back blob and fixture disagree: status=%d, err=%v", response.Code, err)
		}
		blobSizes = append(blobSizes, blob.Size)
	}
	quantiles := func(values []int) []int {
		if len(values) != count {
			return nil
		}
		slices.Sort(values)
		return []int{values[29], values[149], values[299], values[449], values[569]}
	}
	t.Logf("blob readbacks %d/%d; fixture bytes p5/p25/p50/p75/p95: %v; blob bytes: %v",
		len(blobSizes), count, quantiles(fixtureSizes), quantiles(blobSizes))
	if len(blobSizes) != count || !slices.Equal(fixtureSizes, blobSizes) {
		t.Fatal("every advertised blob must preserve the paired fixture size and bytes")
	}
}
