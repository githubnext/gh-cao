package simulator

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/mining"
)

func TestHistoryIssueReadbacksMatchUsageArtifact(t *testing.T) {
	for _, renamed := range []bool{false, true} {
		t.Run(fmt.Sprintf("renamed=%t", renamed), func(t *testing.T) {
			scenario := Scenario{Name: "issue-history", Seed: 17, Repositories: 2, RenameRepositories: renamed,
				History: &History{Days: 1, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
			api, err := NewAPIHandler(scenario, 1)
			if err != nil {
				t.Fatal(err)
			}
			request := func(method, path, tag string) *httptest.ResponseRecorder {
				t.Helper()
				req := httptest.NewRequestWithContext(t.Context(), method, "/api/v3"+path, nil)
				req.Header.Set("If-None-Match", tag)
				res := httptest.NewRecorder()
				api.ServeHTTP(res, req)
				return res
			}
			repo := "simulator/repo-00001"
			if renamed {
				repo += "-renamed"
			}
			root := "/repos/" + repo
			seen := map[string]bool{}
			for offset := range scenario.History.RunsPerDay {
				if len(seen) == 3 {
					break
				}
				run := scenario.HistoricalRun(0, offset)
				archiveRes := request(http.MethodGet, fmt.Sprintf("%s/actions/artifacts/%d/zip", root, run.ID), "")
				var delivery struct {
					Type      string
					Timestamp time.Time
					Data      struct{ Type, Repo, URL string }
				}
				for line := range bytes.Lines(historyIssueTestSession(t, archiveRes)) {
					if bytes.Contains(line, []byte(`"type":"safe_output.result"`)) {
						if err := json.Unmarshal(line, &delivery); err != nil {
							t.Fatal(err)
						}
						break
					}
				}
				path := fmt.Sprintf("%s/issues/%d", root, run.ID)
				if seen[delivery.Data.Type] {
					continue
				}
				seen[delivery.Data.Type] = true
				res := request(http.MethodGet, path, "")
				if delivery.Data.Type != "create_issue" {
					if res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" {
						t.Fatalf("non-issue %q returned %d: %s", delivery.Data.Type, res.Code, res.Body)
					}
					continue
				}
				var issue struct {
					mining.Object
					CreatedAt time.Time `json:"created_at"`
				}
				if err := json.Unmarshal(res.Body.Bytes(), &issue); err != nil {
					t.Fatal(err)
				}
				target, err := mining.ParseTarget(delivery.Data.URL)
				if res.Code != http.StatusOK || err != nil || target.Repository != repo || delivery.Data.Repo != repo ||
					issue.URL != target.URL || issue.Number != target.Number || issue.State != "open" ||
					issue.StateReason != "" || issue.ClosedAt != nil || issue.Merged ||
					!issue.UpdatedAt.Equal(delivery.Timestamp) || !issue.CreatedAt.Equal(delivery.Timestamp) || !issue.CreatedAt.After(run.CreatedAt) {
					t.Fatalf("issue must reproduce the exact artifact publication without inventing a disposition: %+v %v", issue, err)
				}
				tag := res.Header().Get("ETag")
				replay := request(http.MethodGet, path, `"unrelated"`)
				if tag == "" || replay.Header().Get("ETag") != tag || replay.Code != http.StatusOK || !bytes.Equal(replay.Body.Bytes(), res.Body.Bytes()) {
					t.Fatal("issue response or ETag changed on replay")
				}
				for _, condition := range []string{tag, `"unrelated", W/` + tag, "*"} {
					replay = request(http.MethodGet, path, condition)
					if replay.Code != http.StatusNotModified || replay.Body.Len() != 0 || replay.Header().Get("ETag") != tag ||
						replay.Header().Get("X-RateLimit-Resource") != "core" {
						t.Fatalf("matching conditional read = %d %v", replay.Code, replay.Header())
					}
				}
				for _, bad := range []string{
					fmt.Sprintf("/repos/simulator/repo-00002/issues/%d", run.ID),
					fmt.Sprintf("/repos/unmodeled/repo-00001/issues/%d", run.ID),
					fmt.Sprintf("%s/issues/0%d", root, run.ID),
					root + "/issues/", path + "/comments",
				} {
					if res := request(http.MethodGet, bad, "*"); res.Code != http.StatusNotFound {
						t.Fatalf("unsupported read %s = %d, want 404", bad, res.Code)
					}
				}
				if renamed {
					old := request(http.MethodGet, fmt.Sprintf("/repos/simulator/repo-00001/issues/%d", run.ID), "")
					if old.Code != http.StatusNotFound {
						t.Fatalf("retired issue coordinate returned %d", old.Code)
					}
				}
				if res := request(http.MethodPatch, path, ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
					t.Fatalf("issue mutation must be rejected: %d %v", res.Code, res.Header())
				}
				for _, flags := range []struct{ remove, delete bool }{{true, false}, {false, true}} {
					withdrawn := scenario
					withdrawn.RemoveRepositories, withdrawn.DeleteRepositories = flags.remove, flags.delete
					withdrawnAPI, err := NewAPIHandler(withdrawn, 1)
					if err != nil {
						t.Fatal(err)
					}
					res := httptest.NewRecorder()
					withdrawnAPI.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
					if res.Code != http.StatusNotFound {
						t.Fatalf("withdrawn issue returned %d", res.Code)
					}
				}
			}
			if len(seen) != 3 || !seen["create_issue"] || !seen["create_pull_request"] || !seen[""] {
				t.Fatalf("fixture should cover issue, PR, and absence: %v", seen)
			}
		})
	}
}

func historyIssueTestSession(t *testing.T, res *httptest.ResponseRecorder) []byte {
	t.Helper()
	if res.Code != http.StatusOK {
		t.Fatalf("usage archive returned %d", res.Code)
	}
	archive, err := zip.NewReader(bytes.NewReader(res.Body.Bytes()), int64(res.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	file, err := archive.Open("aw_session.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Errorf("close usage archive: %v", err)
		}
	}()
	content, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestHistoryIssueReadbackDistribution(t *testing.T) {
	scenario := Scenario{Name: "issue-readback-sample", Seed: 17, Repositories: 20,
		History: &History{Days: 30, RunsPerDay: 20, AsOf: "2026-12-07T23:30:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var successes, readable int
	for repository := range scenario.Repositories {
		name := repositoryName(repository)
		for offset := range scenario.History.Days * scenario.History.RunsPerDay {
			run := scenario.HistoricalRun(repository, offset)
			if run.Conclusion == nil || *run.Conclusion != "success" {
				continue
			}
			successes++
			trace, err := historySession(name, run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			published := bytes.Contains(trace, []byte(`"type":"create_issue"`))
			url := fmt.Sprintf("/repos/%s/issues/%d", name, run.ID)
			res := httptest.NewRecorder()
			api.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, url, nil))
			want := http.StatusNotFound
			if published {
				want = http.StatusOK
				readable++
			}
			if res.Code != want {
				t.Fatalf("issue readback status %d, want %d based on publication event", res.Code, want)
			}
		}
	}
	if successes < 5_000 {
		t.Fatalf("only %d successful runs in distribution fixture", successes)
	}
	share := float64(readable) / float64(successes)
	// Match the observed Bernoulli p50=0 and p95=1 on 2026-12-07 (n=48).
	// This API feature preserves the existing generator's expected 1/4 issue
	// share, not the observed 3/8; tighter rate calibration is separate work.
	if share < 0.23 || share > 0.27 {
		t.Fatalf("readback probability %.4f; want 0.25 ± 0.02 (p50=0, p95=1)", share)
	}
}

func TestHistoryIssueRespectsAPIFaultsAndQuota(t *testing.T) {
	scenario := Scenario{Name: "issue-faults", Seed: 17, Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1m", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 2, Window: "1m"}}
	path := ""
	for offset := range scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, offset)
		if historySafeOutputKind(run, scenario.Seed) == "create_issue" {
			path = fmt.Sprintf("/repos/simulator/repo-00001/issues/%d", run.ID)
			break
		}
	}
	if path == "" {
		t.Fatal("fixture has no issue")
	}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusForbidden} {
		res := httptest.NewRecorder()
		api.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if res.Code != status {
			t.Fatalf("issue API window/limit returned %d, want %d", res.Code, status)
		}
	}
	if stats := api.Stats(); stats != (APIStats{Requests: 3, Metered: 3, RateLimited: 1}) {
		t.Fatalf("issue requests did not go through common quota: %+v", stats)
	}
}
