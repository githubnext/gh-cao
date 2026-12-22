package simulator

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

type listedBranch struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
		URL string `json:"url"`
	} `json:"commit"`
	Protected bool `json:"protected"`
}

func TestHistoryBranchListMatchesGitRefAndRevalidates(t *testing.T) {
	scenario := Scenario{Name: "branch-list", Seed: 42, Repositories: 2,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	api := newHistoryGitRefTestAPI(t, scenario)
	const repo = "/repos/simulator/repo-00001"
	first := requestHistoryGitRef(t, api, http.MethodGet, "/api/v3"+repo+"/branches", "")
	if first.Code != http.StatusOK || first.Header().Get("ETag") == "" || first.Header().Get("X-RateLimit-Resource") != "core" ||
		first.Header().Get("Content-Type") != "application/json" || first.Header().Get("Link") != "" {
		t.Fatalf("branch list: %d %v %s", first.Code, first.Header(), first.Body)
	}
	var branches []listedBranch
	if err := json.Unmarshal(first.Body.Bytes(), &branches); err != nil || len(branches) != 1 {
		t.Fatalf("decode %d branches: %v %s", len(branches), err, first.Body)
	}
	var ref testGitRef
	decodeHistoryGitRef(t, requestHistoryGitRef(t, api, http.MethodGet, repo+testDefaultRefPath, ""), &ref)
	branch := branches[0]
	if branch.Name != "main" || branch.Protected || branch.Commit.SHA != ref.Object.SHA ||
		branch.Commit.URL != "https://api.github.com"+repo+"/commits/"+ref.Object.SHA {
		t.Fatalf("branch %+v disagrees with ref %+v", branch, ref)
	}

	// Same bytes after a restart, and other repositories have their own head.
	etag := first.Header().Get("ETag")
	restarted := newHistoryGitRefTestAPI(t, scenario)
	if cached := requestHistoryGitRef(t, restarted, http.MethodGet, repo+"/branches", `"stale", `+etag); cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatalf("revalidation: %d %s", cached.Code, cached.Body)
	}
	other := requestHistoryGitRef(t, api, http.MethodGet, "/repos/simulator/repo-00002/branches", etag)
	if other.Code != http.StatusOK || other.Header().Get("ETag") == etag {
		t.Fatalf("validator must be repository scoped: %d", other.Code)
	}

	// Filters and pagination; the unprotected default branch is not protected.
	for path, want := range map[string]string{
		"?protected=true":               "[]",
		"?per_page=1":                   "",
		"?protected=false&per_page=100": "",
		"?page=2":                       "[]",
		"?per_page=1&page=2":            "[]",
	} {
		res := requestHistoryGitRef(t, api, http.MethodGet, repo+"/branches"+path, "")
		if res.Code != http.StatusOK || res.Header().Get("Link") != "" || (want != "" && strings.TrimSpace(res.Body.String()) != want) {
			t.Errorf("%s: %d %v %s", path, res.Code, res.Header(), res.Body)
		}
	}
	for _, bad := range []string{"?page=0", "?per_page=101", "?per_page=x", "?protected=maybe", "?protected=", "?ref=main"} {
		if res := requestHistoryGitRef(t, api, http.MethodGet, repo+"/branches"+bad, ""); res.Code != http.StatusBadRequest || res.Header().Get("ETag") != "" {
			t.Errorf("%s: %d %v", bad, res.Code, res.Header())
		}
	}
	if res := requestHistoryGitRef(t, api, http.MethodPost, repo+"/branches", ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet || res.Header().Get("ETag") != "" {
		t.Errorf("read-only: %d %v", res.Code, res.Header())
	}
	for _, missing := range []string{"/repos/simulator/repo-00003/branches", "/repos/github/gh-aw/branches"} {
		res := requestHistoryGitRef(t, api, http.MethodGet, missing, "*")
		if res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" {
			t.Errorf("%s: %d %v", missing, res.Code, res.Header())
		}
	}

	scenario.RenameRepositories = true
	renamed := newHistoryGitRefTestAPI(t, scenario)
	if res := requestHistoryGitRef(t, renamed, http.MethodGet, repo+"/branches", ""); res.Code != http.StatusNotFound {
		t.Errorf("old name after rename: %d", res.Code)
	}
	res := requestHistoryGitRef(t, renamed, http.MethodGet, repo+"-renamed/branches", "")
	var moved []listedBranch
	if err := json.Unmarshal(res.Body.Bytes(), &moved); err != nil || res.Code != http.StatusOK || len(moved) != 1 || moved[0].Commit.SHA != branch.Commit.SHA ||
		!strings.Contains(moved[0].Commit.URL, "repo-00001-renamed/commits/") {
		t.Errorf("rename keeps the head but updates URLs: %d %s", res.Code, res.Body)
	}
	scenario.DeleteRepositories = true
	if res := requestHistoryGitRef(t, newHistoryGitRefTestAPI(t, scenario), http.MethodGet, repo+"-renamed/branches", ""); res.Code != http.StatusNotFound {
		t.Errorf("deleted repository: %d", res.Code)
	}
	// Without a history window the default head is still the deterministic one.
	scenario = Scenario{Name: "branch-list-bare", Seed: 7, Repositories: 1}
	bare := requestHistoryGitRef(t, newHistoryGitRefTestAPI(t, scenario), http.MethodGet, repo+"/branches?per_page=1", "")
	var bareBranches []listedBranch
	if err := json.Unmarshal(bare.Body.Bytes(), &bareBranches); err != nil || len(bareBranches) != 1 || bareBranches[0].Commit.SHA != historyCommitSHA("00001") {
		t.Errorf("scenario without history: %d %s", bare.Code, bare.Body)
	}
}

func TestHistoryBranchListUsesScenarioMiddleware(t *testing.T) {
	api := newHistoryGitRefTestAPI(t, Scenario{Name: "branch-list-faults", Repositories: 1,
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}})
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		res := requestHistoryGitRef(t, api, http.MethodGet, "/repos/simulator/repo-00001/branches", etag)
		if res.Code != want {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, res.Code, want, res.Body)
		}
		if i == 0 {
			etag = res.Header().Get("ETag")
		}
	}
}
