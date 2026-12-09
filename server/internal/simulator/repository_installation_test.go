package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRepositoryInstallation(t *testing.T) {
	const first = "/repos/simulator/repo-00001"
	const lookup = "/installation"
	base := Scenario{Name: "repository-installation", Seed: 42, Repositories: 2}
	newAPI := func(scenario Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(scenario, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	read := func(api *API, method, path, tag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		req.Header.Set("If-None-Match", tag)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		if res.Code != want || res.Header().Get("Content-Type") != "application/json" || res.Header().Get("Link") != "" {
			t.Fatalf("%s %s: got %d, want %d with JSON and no pagination; headers=%v body=%s", method, path, res.Code, want, res.Header(), res.Body)
		}
		return res
	}

	api := newAPI(base)
	listed := read(api, http.MethodGet, "/app/installations", "", http.StatusOK)
	firstRead := read(api, http.MethodGet, first+lookup, "", http.StatusOK)
	type installation struct {
		ID      int `json:"id"`
		Account struct {
			Login string `json:"login"`
		} `json:"account"`
	}
	var installations []installation
	var found installation
	if err := json.Unmarshal(listed.Body.Bytes(), &installations); err != nil || len(installations) != 1 {
		t.Fatalf("expected one fixture installation: %v (%v)", installations, err)
	}
	if err := json.Unmarshal(firstRead.Body.Bytes(), &found); err != nil || found != installations[0] || found.ID <= 0 || found.Account.Login != "simulator" {
		t.Fatalf("lookup did not return the listed installation: %+v (%v)", found, err)
	}
	tag := firstRead.Header().Get("ETag")
	replay := newAPI(base)
	if repeat := read(replay, http.MethodGet, "/api/v3"+first+lookup, `"stale"`, http.StatusOK); tag == "" || repeat.Header().Get("ETag") != tag ||
		!bytes.Equal(repeat.Body.Bytes(), firstRead.Body.Bytes()) {
		t.Fatal("installation representation or ETag changed across restarts")
	}
	if cached := read(replay, http.MethodGet, first+lookup, "W/"+tag, http.StatusNotModified); cached.Header().Get("ETag") != tag || cached.Body.Len() != 0 {
		t.Fatal("installation revalidation must retain the ETag without a body")
	}
	if res := read(api, http.MethodPost, first+lookup, "*", http.StatusMethodNotAllowed); res.Header().Get("Allow") != http.MethodGet || res.Header().Get("ETag") != "" {
		t.Fatal("installation lookup must be GET-only")
	}
	for _, path := range []string{"/repos/other/repo-00001" + lookup, "/repos/simulator/repo-00003" + lookup,
		"/repos/simulator/repo-1" + lookup, first + lookup + "/other"} {
		if res := read(api, http.MethodGet, path, "*", http.StatusNotFound); res.Header().Get("ETag") != "" {
			t.Fatalf("missing lookup %s returned an ETag", path)
		}
	}
	for _, tc := range []struct {
		name      string
		configure func(*Scenario)
		covered   string
	}{
		{"renamed", func(s *Scenario) { s.RenameRepositories = true }, first + "-renamed"},
		{"archived", func(s *Scenario) { s.ArchiveRepositories = true }, first},
		{"deleted", func(s *Scenario) { s.DeleteRepositories = true }, ""},
		{"removed", func(s *Scenario) { s.RemoveRepositories = true }, ""},
		{"renamed-and-removed", func(s *Scenario) { s.RenameRepositories, s.RemoveRepositories = true, true }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scenario := base
			tc.configure(&scenario)
			api := newAPI(scenario)
			if tc.covered != first {
				read(api, http.MethodGet, first+lookup, "*", http.StatusNotFound)
			}
			if tc.covered != "" {
				read(api, http.MethodGet, tc.covered+lookup, tag, http.StatusNotModified)
			}
			if scenario.RemoveRepositories {
				path := first
				if scenario.RenameRepositories {
					path += "-renamed"
				}
				read(api, http.MethodGet, path, "", http.StatusOK)
				read(api, http.MethodGet, path+lookup, "*", http.StatusNotFound)
			}
			read(api, http.MethodGet, "/repos/simulator/repo-00002"+lookup, tag, http.StatusNotModified)
		})
	}
}

func TestRepositoryInstallationMatchesDiscovery(t *testing.T) {
	const repositories = 1201
	api, err := NewAPIHandler(Scenario{Name: "installation-discovery", Seed: 42, Repositories: repositories, RemoveRepositories: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		res := httptest.NewRecorder()
		api.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		return res
	}
	var resolved int
	for page := 1; page <= 12; page++ {
		res := get(fmt.Sprintf("/installation/repositories?per_page=100&page=%d", page))
		var listed struct {
			Total        int `json:"total_count"`
			Repositories []struct {
				Name string `json:"full_name"`
			} `json:"repositories"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &listed); err != nil || res.Code != http.StatusOK || listed.Total != repositories-1 {
			t.Fatalf("unexpected discovery page %d: status=%d, total=%d, error=%v", page, res.Code, listed.Total, err)
		}
		for _, repo := range listed.Repositories {
			res := get("/repos/" + repo.Name + "/installation")
			var body struct {
				ID int `json:"id"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil || res.Code != http.StatusOK || body.ID != historyInstallationID || res.Header().Get("ETag") == "" {
				t.Fatalf("listed repository %s did not resolve: status=%d, id=%d, error=%v", repo.Name, res.Code, body.ID, err)
			}
			resolved++
		}
	}
	if missing := get("/repos/" + repositoryName(0) + "/installation"); missing.Code != http.StatusNotFound || resolved != repositories-1 {
		t.Fatalf("resolved %d/%d installed repositories; withdrawn repository returned %d", resolved, repositories-1, missing.Code)
	}
	t.Logf("resolved %d listed repositories; withdrawn repository returned 404", resolved)
}

func TestRepositoryInstallationUsesScenarioMiddleware(t *testing.T) {
	api, err := NewAPIHandler(Scenario{Name: "repository-installation-faults", Repositories: 1,
		API:       []APIWindow{{From: "0s", To: "1m", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1m"},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	var tag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/repos/simulator/repo-00001/installation", nil)
		req.Header.Set("If-None-Match", tag)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("lookup %d: got %d, want %d", i+1, res.Code, want)
		}
		if i == 0 {
			tag = res.Header().Get("ETag")
		}
		if want == http.StatusNotModified && (res.Body.Len() != 0 || res.Header().Get("X-RateLimit-Remaining") != "0") {
			t.Fatal("conditional lookup did not retain the shared quota headers")
		}
	}
	if stats := api.Stats(); stats != (APIStats{Requests: 4, Metered: 4, RateLimited: 1}) {
		t.Fatalf("installation lookup did not use shared middleware: %+v", stats)
	}
}
