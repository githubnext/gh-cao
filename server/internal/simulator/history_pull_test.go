package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/mining"
)

func TestHistoryPullReadbackMatchesUsageArtifact(t *testing.T) {
	for _, renamed := range []bool{false, true} {
		t.Run(fmt.Sprintf("renamed=%t", renamed), func(t *testing.T) {
			scenario := Scenario{Name: "pull-history", Seed: 17, Repositories: 2, RenameRepositories: renamed,
				History: &History{Days: 1, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
			api, err := NewAPIHandler(scenario, 1)
			if err != nil {
				t.Fatal(err)
			}
			request := func(handler *API, method, path, validator string) *httptest.ResponseRecorder {
				t.Helper()
				req := httptest.NewRequestWithContext(t.Context(), method, "/api/v3"+path, nil)
				req.Header.Set("If-None-Match", validator)
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				return res
			}
			repo := scenario.historyRepositoryName(1)
			root := "/repos/" + repo
			run := historyPullFixtureRun(t, scenario)
			res := request(api, http.MethodGet, fmt.Sprintf("%s/actions/artifacts/%d/zip", root, run.ID), "")
			var publication struct {
				Timestamp time.Time
				Data      struct{ Type, Repo, URL string }
			}
			for line := range bytes.Lines(historyIssueTestSession(t, res)) {
				if bytes.Contains(line, []byte(`"type":"safe_output.result"`)) {
					if err := json.Unmarshal(line, &publication); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
			target, err := mining.ParseTarget(publication.Data.URL)
			if err != nil || !target.PullRequest || target.Repository != repo || publication.Data.Repo != repo ||
				publication.Data.Type != "create_pull_request" || !publication.Timestamp.After(run.CreatedAt) {
				t.Fatalf("invalid synthetic publication: %+v (%v)", publication, err)
			}
			path := fmt.Sprintf("%s/pulls/%d", root, target.Number)
			res = request(api, http.MethodGet, path, "")
			var pull struct {
				mining.Object
				CreatedAt time.Time `json:"created_at"`
				APIURL    string    `json:"url"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &pull); err != nil {
				t.Fatal(err)
			}
			if res.Code != http.StatusOK || pull.URL != target.URL || pull.Number != target.Number || pull.State != "open" ||
				pull.Merged || pull.MergedAt != nil || pull.MergedBy != nil || pull.ClosedAt != nil || pull.ClosedBy != nil ||
				!pull.CreatedAt.Equal(publication.Timestamp) || !pull.UpdatedAt.Equal(publication.Timestamp) ||
				pull.APIURL != "https://api.github.com"+path || res.Header().Get("Link") != "" {
				t.Fatalf("readback must reproduce the exact open publication: %d %+v", res.Code, pull)
			}
			tag := res.Header().Get("ETag")
			restarted, err := NewAPIHandler(scenario, 1)
			if err != nil {
				t.Fatal(err)
			}
			replay := request(restarted, http.MethodGet, path, `"unrelated"`)
			if tag == "" || replay.Header().Get("ETag") != tag || replay.Code != http.StatusOK || !bytes.Equal(replay.Body.Bytes(), res.Body.Bytes()) {
				t.Fatal("PR response or ETag changed on replay")
			}
			for _, condition := range []string{tag, `"unrelated", W/` + tag, "*"} {
				res := request(api, http.MethodGet, path, condition)
				if res.Code != http.StatusNotModified || res.Body.Len() != 0 || res.Header().Get("ETag") != tag ||
					res.Header().Get("X-RateLimit-Resource") != "core" {
					t.Fatalf("conditional read: %d %v", res.Code, res.Header())
				}
			}
			for _, bad := range []string{
				fmt.Sprintf("/repos/simulator/repo-00002/pulls/%d", target.Number),
				fmt.Sprintf("/repos/other/repo-00001/pulls/%d", target.Number),
				fmt.Sprintf("%s/pulls/0%d", root, target.Number),
				fmt.Sprintf("%s/issues/%d", root, target.Number),
				path + "/merge", path + "/files/1",
			} {
				if res := request(api, http.MethodGet, bad, "*"); res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" {
					t.Fatalf("unsupported read %s: %d %v", bad, res.Code, res.Header())
				}
			}
			if renamed {
				old := request(api, http.MethodGet, fmt.Sprintf("/repos/simulator/repo-00001/pulls/%d", target.Number), "")
				if old.Code != http.StatusNotFound {
					t.Fatalf("retired PR coordinate returned %d", old.Code)
				}
			}
			if res := request(api, http.MethodPatch, path, "*"); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
				t.Fatalf("PR mutation: %d %v", res.Code, res.Header())
			}
			for _, flags := range []struct{ remove, delete bool }{{true, false}, {false, true}} {
				withdrawn := scenario
				withdrawn.RemoveRepositories, withdrawn.DeleteRepositories = flags.remove, flags.delete
				handler, err := NewAPIHandler(withdrawn, 1)
				if err != nil {
					t.Fatal(err)
				}
				if res := request(handler, http.MethodGet, path, ""); res.Code != http.StatusNotFound {
					t.Fatalf("withdrawn PR returned %d", res.Code)
				}
			}
		})
	}
}

func TestHistoryPullReadbackDistribution(t *testing.T) {
	scenario := Scenario{Name: "pull-readback-sample", Seed: 17, Repositories: 20,
		History: &History{Days: 30, RunsPerDay: 20, AsOf: "2026-12-08T00:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var total, successes, published, matched, mismatches int
	for repository := range scenario.Repositories {
		name := scenario.historyRepositoryName(repository + 1)
		for offset := range scenario.History.Days * scenario.History.RunsPerDay {
			run := scenario.HistoricalRun(repository, offset)
			total++
			if run.Conclusion != nil && *run.Conclusion == "success" {
				successes++
			}
			res := httptest.NewRecorder()
			path := fmt.Sprintf("/repos/%s/pulls/%d", name, run.ID)
			api.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
			want := http.StatusNotFound
			if historySafeOutputKind(run, scenario.Seed) == "create_pull_request" {
				want = http.StatusOK
				published++
				var pull mining.Object
				if res.Code == want && json.Unmarshal(res.Body.Bytes(), &pull) == nil &&
					pull.Number == run.ID && pull.URL == fmt.Sprintf("https://github.com/%s/pull/%d", name, run.ID) &&
					(pull.State == "open" && !pull.Merged || pull.State == "closed" && pull.Merged) {
					matched++
				}
			}
			if res.Code != want {
				mismatches++
			}
		}
	}
	t.Logf("%d runs, %d successes, %d published PRs, %d exact readbacks, %d status mismatches", total, successes, published, matched, mismatches)
	if mismatches != 0 || matched != published || successes < 5_000 {
		t.Fatal("PR reads must match the publication population exactly")
	}
	// This API-only change preserves the existing simulated two-stage draw,
	// not an estimated fleet rate. Its Bernoulli p50=0 and p95=1 are unchanged.
	const simulatedShare = 1.0 / 12
	if share := float64(matched) / float64(successes); share < 0.85*simulatedShare || share > 1.15*simulatedShare {
		t.Fatalf("readback share %.4f, want within 15%% of 1/12", share)
	}
}

func TestHistoryPullReadbackUsesScenarioFaultsAndQuota(t *testing.T) {
	scenario := Scenario{Name: "pull-faults", Seed: 17, Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1m", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 2, Window: "1m"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/repos/simulator/repo-00001/pulls/%d", historyPullFixtureRun(t, scenario).ID)
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusForbidden} {
		res := httptest.NewRecorder()
		api.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if res.Code != status || (res.Header().Get("ETag") != "") != (status == http.StatusOK) {
			t.Fatalf("pull fault window/limit returned %d %v, want %d (ETag only on success)", res.Code, res.Header(), status)
		}
	}
	if stats := api.Stats(); stats != (APIStats{Requests: 3, Metered: 3, RateLimited: 1}) {
		t.Fatalf("pull read did not use common quota: %+v", stats)
	}
}

func historyPullFixtureRun(t *testing.T, scenario Scenario) HistoricalRun {
	t.Helper()
	for offset := range scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, offset)
		if historySafeOutputKind(run, scenario.Seed) == "create_pull_request" {
			return run
		}
	}
	t.Fatal("fixture has no published PR")
	return HistoricalRun{}
}
