package simulator

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

type testGitTree struct {
	testGitObject
	Truncated *bool `json:"truncated"`
	Entries   []struct {
		testGitObject
		Path string `json:"path"`
		Type string `json:"type"`
		Mode string `json:"mode"`
		Size *int   `json:"size"`
	} `json:"tree"`
}

func TestHistoryGitTree(t *testing.T) {
	scenario := Scenario{Name: "git-tree", Seed: 42, Repositories: 3, RenameRepositories: true,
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
	read := func(api *API, method, target, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), method, target, nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want || response.Header().Get("Link") != "" ||
			response.Header().Get("X-RateLimit-Resource") != "core" || response.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s %s: status=%d, want=%d, headers=%v, body=%s", method, target, response.Code, want, response.Header(), response.Body)
		}
		return response
	}
	decode := func(response *httptest.ResponseRecorder, dst any) {
		t.Helper()
		if err := json.Unmarshal(response.Body.Bytes(), dst); err != nil {
			t.Fatal(err)
		}
	}
	const repo = "/repos/simulator/repo-00001-renamed"
	const trees = repo + "/git/trees/"
	const origin = "https://api.github.com"
	var branch testGitObject
	decode(read(api, http.MethodGet, repo+"/commits/main", "", http.StatusOK), &branch)
	var commit testGitCommit
	decode(read(api, http.MethodGet, repo+"/git/commits/"+branch.SHA, "", http.StatusOK), &commit)
	root := trees + commit.Tree.SHA
	first := read(api, http.MethodGet, "/api/v3"+root+"?recursive=1", "", http.StatusOK)
	etag := first.Header().Get("ETag")
	restarted := newAPI(scenario)
	replay := read(restarted, http.MethodGet, root+"?recursive=0&page=2", "", http.StatusOK)
	if etag == "" || etag != replay.Header().Get("ETag") || !bytes.Equal(first.Body.Bytes(), replay.Body.Bytes()) {
		t.Fatal("recursive tree did not replay with the same body and ETag")
	}
	cached := read(restarted, http.MethodGet, root+"?recursive=1", `"other", W/`+etag, http.StatusNotModified)
	if cached.Body.Len() != 0 || cached.Header().Get("ETag") != etag {
		t.Fatal("conditional tree read must return an empty body and the current ETag")
	}

	var recursive testGitTree
	decode(first, &recursive)
	if recursive.SHA != commit.Tree.SHA || recursive.URL != origin+root || recursive.Truncated == nil || *recursive.Truncated || len(recursive.Entries) != 4 {
		t.Fatalf("invalid root tree: %+v", recursive)
	}
	var source struct{ Size int }
	decode(read(api, http.MethodGet, repo+"/contents/"+historyWorkflowPath+"?ref="+branch.SHA, "", http.StatusOK), &source)
	object := root
	for i, fullPath := range []string{".github", ".github/workflows", historyWorkflowPath, historyAwConfigPath} {
		entry := recursive.Entries[i]
		digest, err := hex.DecodeString(entry.SHA)
		if entry.Path != fullPath || len(digest) != 20 || err != nil {
			t.Fatalf("invalid tree entry %d: %+v", i, entry)
		}
		var shallow testGitTree
		// The workflows directory holds the lock file and aw.json side by side.
		decode(read(api, http.MethodGet, object, etag, http.StatusOK), &shallow)
		if shallow.URL != origin+object || len(shallow.Entries) != map[bool]int{false: 1, true: 2}[i >= 2] {
			t.Fatalf("invalid direct tree: %+v", shallow)
		}
		direct := shallow.Entries[0]
		if i == 3 {
			direct = shallow.Entries[1]
		}
		if direct.Path != path.Base(entry.Path) || direct.SHA != entry.SHA || direct.URL != entry.URL {
			t.Fatalf("direct tree does not match recursive entry: %+v versus %+v", direct, entry)
		}
		if i < 2 {
			object = trees + entry.SHA
			if entry.Type != "tree" || entry.Mode != "040000" || entry.Size != nil || entry.URL != origin+object {
				t.Fatalf("invalid directory entry: %+v", entry)
			}
		} else if wantSize := map[bool]int{true: len(historyAwConfig(1)), false: source.Size}[i == 3]; entry.Type != "blob" || entry.Mode != "100644" || wantSize <= 0 || entry.Size == nil || *entry.Size != wantSize ||
			entry.URL != origin+repo+"/git/blobs/"+entry.SHA {
			t.Fatalf("invalid file entry: %+v, contents size=%d", entry, source.Size)
		}
	}
	// The work-queue explorer and other native readers resolve the default
	// branch by name or HEAD, as the GitHub API allows in place of a tree SHA.
	for _, name := range []string{"HEAD", historyDefaultBranch} {
		var byName testGitTree
		decode(read(api, http.MethodGet, trees+name+"?recursive=1", "", http.StatusOK), &byName)
		if byName.SHA != commit.Tree.SHA || len(byName.Entries) != len(recursive.Entries) {
			t.Fatalf("%s must resolve to the root tree: %+v", name, byName)
		}
	}
	var subtree testGitTree
	decode(read(api, http.MethodGet, trees+recursive.Entries[0].SHA+"?recursive=1", "", http.StatusOK), &subtree)
	if len(subtree.Entries) != 3 || subtree.Entries[0].Path != "workflows" || subtree.Entries[1].Path != "workflows/simulated.lock.yml" ||
		subtree.Entries[2].Path != "workflows/aw.json" {
		t.Fatalf("recursive subtree paths must be relative to that subtree: %+v", subtree)
	}

	for _, missing := range []string{
		strings.TrimSuffix(trees, "/"), trees, trees + "side-branch", trees + "head", trees + commit.Tree.SHA[:7], root + "/extra",
		trees + branch.SHA, trees + recursive.Entries[2].SHA,
		strings.Replace(root, "repo-00001-renamed", "repo-00002", 1), // different lock-file contents
		strings.Replace(root, "-renamed", "", 1), strings.Replace(root, "simulator/", "unknown/", 1),
	} {
		if absent := read(api, http.MethodGet, missing, "*", http.StatusNotFound); absent.Header().Get("ETag") != "" {
			t.Fatalf("missing object %s returned an ETag", missing)
		}
	}
	// Equal snapshots in two existing repositories share synthetic content IDs.
	read(api, http.MethodGet, strings.Replace(root, "repo-00001-renamed", "repo-00003", 1), "", http.StatusOK)
	if denied := read(api, http.MethodPost, root, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("tree objects must be GET-only")
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	read(newAPI(deleted), http.MethodGet, root, "", http.StatusNotFound)
	withoutHistory := scenario
	withoutHistory.History = nil
	read(newAPI(withoutHistory), http.MethodGet, root, "", http.StatusNotFound)
}

func TestHistoryGitTreeUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "git-tree-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-12-09T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
			"/repos/simulator/repo-00001/git/trees/"+historyCommitTreeSHA(1)+"?recursive=1", nil)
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

func TestHistoryGitTreeNativeInventorySource(t *testing.T) {
	scenario := Scenario{Name: "git-tree-inventory", Seed: 42, Repositories: 1,
		History: &History{Days: 1, RunsPerDay: 16, AsOf: "2026-12-09T00:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	host := httptest.NewServer(api)
	t.Cleanup(host.Close)
	transport, err := NewLocalTransport(host.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(transport.CloseIdleConnections)
	source := collectnative.InventorySource{Repository: repositoryName(0), InstallationID: 7,
		GitHub: collectnative.GitHub{BaseURL: host.URL + "/api/v3", HTTP: &http.Client{Transport: transport},
			Tokens: simulatorTraceTokens{}, Quota: simulatorTraceQuota(t), App: "native-test"}}
	revision := scenario.historyRunSHA(1, 8)
	if err := source.ValidateCommit(t.Context(), revision); err != nil {
		t.Fatal(err)
	}
	files, err := source.ListFiles(t.Context(), revision, ".github/workflows")
	if err != nil || !slices.Equal(files, []string{historyAwConfigPath, historyWorkflowPath}) {
		t.Fatalf("unexpected inventory files: %v (%v)", files, err)
	}
	content, err := source.ReadFile(t.Context(), revision, historyWorkflowPath)
	if err != nil || string(content) != historyWorkflowSource(1) {
		t.Fatalf("unexpected workflow content: %q (%v)", content, err)
	}
}
