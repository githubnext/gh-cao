package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRepositoryConditionalReads(t *testing.T) {
	base := Scenario{Name: "conditional-repositories", Seed: 19, Repositories: 2,
		History: &History{Days: 1, RunsPerDay: 1, AsOf: "2026-12-01T00:00:00Z"}}
	newAPI := func(scenario Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(scenario, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	request := func(api *API, method, path string, tags ...string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		for _, tag := range tags {
			req.Header.Add("If-None-Match", tag)
		}
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		return res
	}
	const path = "/repos/simulator/repo-00002"
	first := request(newAPI(base), http.MethodGet, path)
	tag := first.Header().Get("ETag")
	var repository struct {
		ID            int    `json:"id"`
		FullName      string `json:"full_name"`
		DefaultBranch string `json:"default_branch"`
		Visibility    string `json:"visibility"`
		PushedAt      string `json:"pushed_at"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &repository); err != nil {
		t.Fatal(err)
	}
	if first.Code != http.StatusOK || tag == "" || repository.ID != 2 || repository.FullName != repositoryName(1) ||
		repository.DefaultBranch != historyDefaultBranch || repository.Visibility != "public" || repository.PushedAt != base.History.AsOf {
		t.Fatalf("repository detail: status %d, ETag %q, body %+v", first.Code, tag, repository)
	}
	replay := newAPI(base)
	for _, tags := range [][]string{{tag}, {`"stale,tag", W/` + tag}, {`"other"`, tag}, {"*"}} {
		res := request(replay, http.MethodGet, "/api/v3"+path, tags...)
		if res.Code != http.StatusNotModified || res.Body.Len() != 0 || res.Header().Get("ETag") != tag ||
			res.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("conditional GET %q: status %d, headers %v, body %q", tags, res.Code, res.Header(), res.Body)
		}
	}
	for _, stale := range []string{`"unrelated"`, `"not,a,*,match"`} {
		res := request(replay, http.MethodGet, path, stale)
		if res.Code != http.StatusOK || res.Header().Get("ETag") != tag || !bytes.Equal(res.Body.Bytes(), first.Body.Bytes()) {
			t.Fatalf("nonmatching validator %q did not return the same representation", stale)
		}
	}

	firstPath := "/repos/" + repositoryName(0)
	originalTag := request(replay, http.MethodGet, firstPath).Header().Get("ETag")
	archived := base
	archived.ArchiveRepositories = true
	changed := request(newAPI(archived), http.MethodGet, firstPath, originalTag)
	if changed.Code != http.StatusOK || changed.Header().Get("ETag") == "" || changed.Header().Get("ETag") == originalTag ||
		!bytes.Contains(changed.Body.Bytes(), []byte(`"archived":true`)) {
		t.Fatalf("archiving did not invalidate the validator: %d %v %s", changed.Code, changed.Header(), changed.Body)
	}
	if res := request(newAPI(archived), http.MethodGet, path, tag); res.Code != http.StatusNotModified {
		t.Fatalf("archiving a different repository invalidated this validator: %d", res.Code)
	}
	renamed, deleted := base, base
	renamed.RenameRepositories, deleted.DeleteRepositories = true, true
	for _, scenario := range []Scenario{renamed, deleted} {
		res := request(newAPI(scenario), http.MethodGet, firstPath, originalTag, "*")
		if res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" {
			t.Fatalf("retired coordinate returned %d %v", res.Code, res.Header())
		}
	}
	if res := request(newAPI(renamed), http.MethodGet, firstPath+"-renamed", originalTag); res.Code != http.StatusOK ||
		res.Header().Get("ETag") == "" || res.Header().Get("ETag") == originalTag {
		t.Fatalf("renamed coordinate did not get a fresh representation: %d %v", res.Code, res.Header())
	}
	for _, unknown := range []string{"/repos/simulator/repo-00003/", "/repos/simulator/repo-2", "/repos/unknown/repo-00002"} {
		res := request(replay, http.MethodGet, unknown, "*")
		if res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" {
			t.Fatalf("unknown coordinate returned %d %v", res.Code, res.Header())
		}
	}
	if res := request(replay, http.MethodPatch, path, "*"); res.Code != http.StatusMethodNotAllowed ||
		res.Header().Get("Allow") != http.MethodGet || res.Header().Get("ETag") != "" {
		t.Fatalf("repository mutation returned %d %v", res.Code, res.Header())
	}
}

func TestRepositoryRevalidationUsesScenarioFaultsAndQuota(t *testing.T) {
	api, err := NewAPIHandler(Scenario{
		Name: "conditional-repository-faults", Repositories: 1,
		API:       []APIWindow{{From: "0s", To: "1m", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1m"},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	var tag string
	for _, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/repos/"+repositoryName(0), nil)
		req.Header.Set("If-None-Match", tag)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("repository fault/limit status = %d, want %d", res.Code, want)
		}
		if want == http.StatusOK {
			tag = res.Header().Get("ETag")
		}
		if want == http.StatusNotModified && (res.Body.Len() != 0 || res.Header().Get("X-RateLimit-Remaining") != "0") {
			t.Fatalf("304 did not retain shared meter headers: %v %q", res.Header(), res.Body)
		}
	}
	if stats := api.Stats(); stats != (APIStats{Requests: 4, Metered: 4, RateLimited: 1}) {
		t.Fatalf("repository revalidation did not use shared quota: %+v", stats)
	}
}

func TestRepositoryScenarioAPIAndDeliveries(t *testing.T) {
	for _, history := range []bool{false, true} {
		for _, action := range []string{"created", "archived", "unarchived", "renamed", "deleted", "removed", "renamed-deleted"} {
			t.Run(fmt.Sprintf("%s/history=%t", action, history), func(t *testing.T) {
				scenario := Scenario{Name: "repositories", Repositories: 101}
				switch action {
				case "created":
					scenario.CreateRepositories = true
				case "archived":
					scenario.ArchiveRepositories = true
				case "unarchived":
					scenario.ArchiveRepositories, scenario.UnarchiveRepositories = true, true
				case "renamed":
					scenario.RenameRepositories = true
				case "deleted":
					scenario.DeleteRepositories = true
				case "removed":
					scenario.RemoveRepositories = true
				case "renamed-deleted":
					scenario.RenameRepositories, scenario.DeleteRepositories = true, true
				}
				if history {
					scenario.History = &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-24T00:00:00Z"}
				}
				api, err := NewAPIHandler(scenario, 1)
				if err != nil {
					t.Fatal(err)
				}
				get := func(path string, target any) int {
					t.Helper()
					request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
					response := httptest.NewRecorder()
					api.ServeHTTP(response, request)
					if target != nil {
						if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
							t.Fatal(err)
						}
					}
					return response.Code
				}
				var page struct {
					Total int `json:"total_count"`
					Repos []struct {
						ID       int64  `json:"id"`
						FullName string `json:"full_name"`
						Archived bool   `json:"archived"`
					} `json:"repositories"`
				}
				if status := get("/installation/repositories?per_page=100&page=1", &page); status != 200 {
					t.Fatalf("enumeration status = %d", status)
				}
				total := 101
				if scenario.DeleteRepositories || scenario.RemoveRepositories {
					total--
				}
				if page.Total != total || len(page.Repos) != 100 {
					t.Fatalf("incorrect repository enumeration: %+v", page)
				}
				first := page.Repos[0]
				if total == 100 {
					if first.ID != 2 {
						t.Fatalf("removed first repository remains in discovery: %+v", first)
					}
				} else {
					name := repositoryName(0)
					if scenario.RenameRepositories {
						name += "-renamed"
					}
					if first.ID != 1 || first.FullName != name || first.Archived != (action == "archived") {
						t.Fatalf("incorrect first repository state: %+v", first)
					}
				}
				var metadata map[string]any
				status := get("/repos/"+repositoryName(0), &metadata)
				if scenario.DeleteRepositories || scenario.RenameRepositories {
					if status != http.StatusNotFound {
						t.Fatalf("retired coordinate remains accessible: %d, %v", status, metadata)
					}
					if status := get("/repos/"+repositoryName(0)+"/actions/runs", nil); status != http.StatusNotFound {
						t.Fatalf("retired coordinate still serves runs: %d", status)
					}
				} else if status != http.StatusOK || metadata["archived"] != (action == "archived") {
					t.Fatalf("metadata differs from enumeration: %d, %v", status, metadata)
				}
				if action == "renamed" {
					if status := get("/repos/"+repositoryName(0)+"-renamed", &metadata); status != 200 || metadata["id"] != float64(1) {
						t.Fatalf("rename lost immutable identity: %d, %v", status, metadata)
					}
				}
				deliveries, err := scenario.Generate()
				if err != nil {
					t.Fatal(err)
				}
				var last struct {
					Action     string `json:"action"`
					Repository struct {
						ID       int64  `json:"id"`
						FullName string `json:"full_name"`
					} `json:"repository"`
				}
				for _, delivery := range deliveries {
					if delivery.Event != "repository" {
						continue
					}
					if err := json.Unmarshal(delivery.Payload, &last); err != nil {
						t.Fatal(err)
					}
				}
				if action != "removed" && last.Repository.ID != 1 {
					t.Fatalf("lifecycle event lost immutable identity: %+v", last)
				}
				if scenario.RenameRepositories && last.Repository.FullName != repositoryName(0)+"-renamed" {
					t.Fatalf("lifecycle event still uses old name: %+v", last)
				}
			})
		}
	}
}
