package simulator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const testDefaultRefPath = "/git/ref/heads/main"

type testGitRef struct {
	Ref    string `json:"ref"`
	NodeID string `json:"node_id"`
	URL    string `json:"url"`
	Object struct {
		testGitObject
		Type string `json:"type"`
	} `json:"object"`
}

func TestHistoryGitRef(t *testing.T) {
	scenario := Scenario{Name: "git-ref", Seed: 42, Repositories: 2,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	const repo = "/repos/simulator/repo-00001"
	const path = repo + testDefaultRefPath
	read := func(api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		response := requestHistoryGitRef(t, api, method, path, etag)
		if response.Code != want || response.Header().Get("X-RateLimit-Resource") != "core" ||
			response.Header().Get("Content-Type") != "application/json" || response.Header().Get("Link") != "" {
			t.Fatalf("%s %s: status=%d, want=%d, headers=%v, body=%s", method, path, response.Code, want, response.Header(), response.Body)
		}
		return response
	}
	api := newHistoryGitRefTestAPI(t, scenario)
	first := read(api, http.MethodGet, "/api/v3"+path, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	var ref testGitRef
	decodeHistoryGitRef(t, first, &ref)
	var head testGitObject
	decodeHistoryGitRef(t, read(api, http.MethodGet, repo+"/commits/main", "", http.StatusOK), &head)
	if ref.Ref != "refs/heads/main" || ref.NodeID == "" || ref.URL != "https://api.github.com"+path ||
		ref.Object.Type != "commit" || ref.Object.SHA != head.SHA || len(ref.Object.SHA) != 40 ||
		ref.Object.URL != "https://api.github.com"+repo+"/git/commits/"+head.SHA {
		t.Fatalf("unexpected Git ref: %+v (head %+v)", ref, head)
	}
	var commit testGitObject
	decodeHistoryGitRef(t, read(api, http.MethodGet, strings.TrimPrefix(ref.Object.URL, "https://api.github.com"), "", http.StatusOK), &commit)
	if commit.SHA != ref.Object.SHA {
		t.Fatalf("ref points to %q but commit lookup returned %q", ref.Object.SHA, commit.SHA)
	}

	restarted := newHistoryGitRefTestAPI(t, scenario)
	replay := read(restarted, http.MethodGet, path, `"stale"`, http.StatusOK)
	if etag != strongETag(first.Body.Bytes()) || replay.Header().Get("ETag") != etag || !bytes.Equal(first.Body.Bytes(), replay.Body.Bytes()) {
		t.Fatal("representation or strong ETag changed on restart")
	}
	cached := read(restarted, http.MethodGet, path, `"stale", W/`+etag, http.StatusNotModified)
	if cached.Body.Len() != 0 || cached.Header().Get("ETag") != etag {
		t.Fatal("conditional response lost its ETag or has a body")
	}
	other := read(api, http.MethodGet, "/repos/simulator/repo-00002"+testDefaultRefPath, etag, http.StatusOK)
	var otherRef testGitRef
	decodeHistoryGitRef(t, other, &otherRef)
	if otherRef.NodeID == ref.NodeID || otherRef.Object.SHA == ref.Object.SHA || other.Header().Get("ETag") == etag {
		t.Fatal("ref identity, object identity, and validator must be repository scoped")
	}
	for _, suffix := range []string{"/git/ref", "/git/ref/heads", "/git/ref/main", "/git/ref/heads/mai", "/git/ref/heads/memory/example", "/git/ref/tags/main", testDefaultRefPath + "/child"} {
		if missing := read(api, http.MethodGet, repo+suffix, "*", http.StatusNotFound); missing.Header().Get("ETag") != "" {
			t.Fatal("unknown refs must not have a validator")
		}
	}
	read(api, http.MethodGet, "/repos/simulator/repo-00003"+testDefaultRefPath, "*", http.StatusNotFound)
	if denied := read(api, http.MethodPost, path, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet || denied.Header().Get("ETag") != "" {
		t.Fatal("ref route must be read only, without returning a validator for denied requests")
	}

	scenario.RenameRepositories = true
	renamed := newHistoryGitRefTestAPI(t, scenario)
	read(renamed, http.MethodGet, path, "*", http.StatusNotFound)
	const renamedPath = repo + "-renamed" + testDefaultRefPath
	var renamedRef testGitRef
	renamedResponse := read(renamed, http.MethodGet, renamedPath, etag, http.StatusOK)
	decodeHistoryGitRef(t, renamedResponse, &renamedRef)
	if renamedRef.NodeID != ref.NodeID || renamedRef.Object.SHA != ref.Object.SHA ||
		renamedRef.URL != "https://api.github.com"+renamedPath || renamedResponse.Header().Get("ETag") == etag {
		t.Fatal("rename must preserve ref identity and commit but update the advertised representation")
	}
	withoutHistory := scenario
	withoutHistory.History = nil
	read(newHistoryGitRefTestAPI(t, withoutHistory), http.MethodGet, renamedPath, "*", http.StatusNotFound)
	scenario.DeleteRepositories = true
	read(newHistoryGitRefTestAPI(t, scenario), http.MethodGet, renamedPath, "*", http.StatusNotFound)
}

func TestHistoryGitRefUsesScenarioMiddleware(t *testing.T) {
	api := newHistoryGitRefTestAPI(t, Scenario{Name: "git-ref-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}})
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		response := requestHistoryGitRef(t, api, http.MethodGet, "/repos/simulator/repo-00001"+testDefaultRefPath, etag)
		if response.Code != want {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, response.Code, want, response.Body)
		}
		if i == 0 {
			etag = response.Header().Get("ETag")
		}
		if want == http.StatusNotModified && response.Header().Get("X-RateLimit-Remaining") != "0" {
			t.Fatalf("304 did not report the scenario quota: %v", response.Header())
		}
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryGitRefPreservesRevisionFit(t *testing.T) {
	const repos = 1024
	api := newHistoryGitRefTestAPI(t, Scenario{Name: "git-ref-fit", Seed: 42, Repositories: repos,
		History: &History{Days: 1, RunsPerDay: 8, AsOf: "2026-10-01T12:00:00Z"}})
	var sizes [repos]int
	var counts [4]int
	for index := range repos {
		repo := "/repos/" + repositoryName(index)
		var ref testGitRef
		decodeHistoryGitRef(t, requestHistoryGitRef(t, api, http.MethodGet, repo+testDefaultRefPath, ""), &ref)
		var legacyHead testGitObject
		decodeHistoryGitRef(t, requestHistoryGitRef(t, api, http.MethodGet, repo+"/commits/main", ""), &legacyHead)
		if ref.Object.SHA != legacyHead.SHA {
			t.Fatalf("%s ref head %q diverges from the existing commit head %q", repo, ref.Object.SHA, legacyHead.SHA)
		}
		var listing struct {
			Total int `json:"total_count"`
		}
		decodeHistoryGitRef(t, requestHistoryGitRef(t, api, http.MethodGet,
			repo+"/actions/workflows/1/runs?head_sha="+url.QueryEscape(ref.Object.SHA), ""), &listing)
		if ref.Object.SHA == "" || listing.Total < 1 || listing.Total > len(counts) {
			t.Fatalf("%s head %q has %d runs (want a revision group size in 1–4)", repo, ref.Object.SHA, listing.Total)
		}
		counts[listing.Total-1]++
		sizes[index] = listing.Total
	}
	slices.Sort(sizes[:])
	var got [5]int
	for i, p := range [...]int{5, 25, 50, 75, 95} {
		got[i] = sizes[(p*len(sizes)+99)/100-1]
	}
	t.Logf("runs per ref-resolved revision n=%d, counts=%v, p5/p25/p50/p75/p95=%v", len(sizes), counts, got)
	if want := [5]int{1, 2, 2, 2, 4}; got != want {
		t.Fatalf("ref-resolved group quantiles %v, want %v", got, want)
	}
	for i, fittedCount := range []int{5, 19, 2, 2} {
		observed := float64(counts[i]) / repos
		fitted := float64(fittedCount) / 28
		if observed < fitted-0.045 || observed > fitted+0.045 {
			t.Errorf("group size %d frequency %.4f, want %.4f ± 0.045", i+1, observed, fitted)
		}
	}
}

func newHistoryGitRefTestAPI(t *testing.T, scenario Scenario) *API {
	t.Helper()
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func requestHistoryGitRef(t *testing.T, api *API, method, path, etag string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	request.Header.Set("If-None-Match", etag)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, request)
	return response
}

func decodeHistoryGitRef(t *testing.T, response *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200: %s", response.Code, response.Body)
	}
	if err := json.Unmarshal(response.Body.Bytes(), dst); err != nil {
		t.Fatal(err)
	}
}
