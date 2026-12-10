package simulator

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

type usageArtifactPage struct {
	Total     int `json:"total_count"`
	Artifacts []struct {
		ID          int64     `json:"id"`
		Name        string    `json:"name"`
		CreatedAt   time.Time `json:"created_at"`
		ExpiresAt   time.Time `json:"expires_at"`
		Expired     bool      `json:"expired"`
		WorkflowRun struct {
			ID int64 `json:"id"`
		} `json:"workflow_run"`
	} `json:"artifacts"`
}

func newUsageArtifactAPI(t *testing.T, scenario Scenario) *API {
	t.Helper()
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func requestUsageArtifact(t *testing.T, api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("If-None-Match", etag)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("%s %s: got %d, want %d; body=%s", method, path, response.Code, want, response.Body)
	}
	return response
}

func readUsageArtifactPage(t *testing.T, response *httptest.ResponseRecorder) usageArtifactPage {
	t.Helper()
	var result usageArtifactPage
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Artifacts == nil {
		t.Fatalf("invalid artifact listing: %s (%v)", response.Body, err)
	}
	return result
}

func TestHistoryUsageArtifactPages(t *testing.T) {
	scenario := Scenario{Name: "usage-artifacts", Repositories: 2, Seed: 42, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 2, AsOf: "2026-12-01T00:00:00Z"}}
	api := newUsageArtifactAPI(t, scenario)
	const repo = "/repos/simulator/repo-00001-renamed"
	const endpoint = repo + "/actions/runs/1/artifacts"
	first := requestUsageArtifact(t, api, http.MethodGet, "/api/v3"+endpoint+"?per_page=1&page=1&name=usage", "", http.StatusOK)
	etag := first.Header().Get("ETag")
	page := readUsageArtifactPage(t, first)
	if page.Total != 1 || len(page.Artifacts) != 1 || etag == "" || first.Header().Get("Link") != "" || first.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("invalid first artifact page: %+v, %v", page, first.Header())
	}
	artifact := page.Artifacts[0]
	if artifact.ID != 1 || artifact.WorkflowRun.ID != 1 || artifact.Name != "usage" || artifact.Expired ||
		!artifact.CreatedAt.Equal(scenario.HistoricalRun(0, 0).CreatedAt) || artifact.ExpiresAt.Sub(artifact.CreatedAt) != 90*24*time.Hour {
		t.Fatalf("invalid usage artifact: %+v", artifact)
	}
	for _, tc := range []struct {
		query string
		total int
	}{{"?page=2&per_page=1&name=usage", 1}, {"?name=other", 0}} {
		response := requestUsageArtifact(t, api, http.MethodGet, endpoint+tc.query, etag, http.StatusOK)
		empty := readUsageArtifactPage(t, response)
		if empty.Total != tc.total || len(empty.Artifacts) != 0 || response.Header().Get("Link") != "" || response.Header().Get("ETag") == etag {
			t.Fatalf("invalid empty artifact page: %+v, %v", empty, response.Header())
		}
	}
	restarted := newUsageArtifactAPI(t, scenario)
	if repeated := requestUsageArtifact(t, restarted, http.MethodGet, endpoint+"?name=usage", "", http.StatusOK); repeated.Header().Get("ETag") != etag || !bytes.Equal(first.Body.Bytes(), repeated.Body.Bytes()) {
		t.Fatal("fixed seed and scenario must give the same listing across restarts")
	}
	if cached := requestUsageArtifact(t, restarted, http.MethodGet, endpoint+"?name=usage", "W/"+etag, http.StatusNotModified); cached.Header().Get("ETag") != etag || cached.Body.Len() != 0 {
		t.Fatal("304 must retain the ETag without a body")
	}
	for _, query := range []string{"?page=0", "?per_page=101"} {
		requestUsageArtifact(t, api, http.MethodGet, endpoint+query, "*", http.StatusBadRequest)
	}
	for _, path := range []string{
		repo + "/actions/runs/01/artifacts", repo + "/actions/runs/5/artifacts",
		"/repos/simulator/repo-00002/actions/runs/1/artifacts", "/repos/simulator/repo-00001/actions/runs/1/artifacts",
		"/repos/unknown/repo-00001/actions/runs/1/artifacts",
	} {
		requestUsageArtifact(t, api, http.MethodGet, path, "*", http.StatusNotFound)
	}
	for _, path := range []string{endpoint, repo + "/actions/artifacts/1/zip"} {
		if denied := requestUsageArtifact(t, api, http.MethodPost, path, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
			t.Fatal("usage artifact endpoints must be GET-only")
		}
	}
	for _, unavailable := range []Scenario{
		{Name: "no-history", Repositories: 2},
		{Name: "deleted", Repositories: 2, RenameRepositories: true, DeleteRepositories: true, History: scenario.History},
	} {
		requestUsageArtifact(t, newUsageArtifactAPI(t, unavailable), http.MethodGet, endpoint, "", http.StatusNotFound)
	}
}

func TestHistoryUsageArtifactListingUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "usage-artifact-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-12-01T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api := newUsageArtifactAPI(t, scenario)
	const endpoint = "/repos/simulator/repo-00001/actions/runs/1/artifacts"
	first := requestUsageArtifact(t, api, http.MethodGet, endpoint, "", http.StatusOK)
	for _, want := range []int{http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		requestUsageArtifact(t, api, http.MethodGet, endpoint, first.Header().Get("ETag"), want)
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryUsageArtifactRetentionAdapters(t *testing.T) {
	scenario := Scenario{Name: "artifact-retention", Repositories: 1, Seed: 42,
		History: &History{Days: 2, RunsPerDay: 2, AsOf: "2026-12-01T00:00:00Z", ArtifactRetentionDays: 1}}
	api := newUsageArtifactAPI(t, scenario)
	host := httptest.NewServer(api)
	t.Cleanup(host.Close)
	transport, err := NewLocalTransport(host.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(transport.CloseIdleConnections)
	provider := collectnative.GitHub{BaseURL: host.URL, HTTP: &http.Client{Transport: transport},
		Tokens: simulatorTraceTokens{}, Quota: simulatorTraceQuota(t), App: "native-test"}
	direct, err := NewTraceService(scenario)
	if err != nil {
		t.Fatal(err)
	}
	const repository = "simulator/repo-00001"
	for offset := range 4 {
		id := int64(offset + 1)
		expired := offset >= 2 // 0h, 12h, exactly 24h, then 36h old.
		listing := fmt.Sprintf("/repos/%s/actions/runs/%d/artifacts?name=usage", repository, id)
		page := readUsageArtifactPage(t, requestUsageArtifact(t, api, http.MethodGet, listing, "", http.StatusOK))
		if len(page.Artifacts) != 1 || page.Artifacts[0].Expired != expired {
			t.Fatalf("run %d: wrong expiry: %+v", id, page)
		}
		want, wantReferences := http.StatusOK, 1
		hasReceipt := historySafeOutputKind(scenario.HistoricalRun(0, offset), scenario.Seed) != ""
		if hasReceipt {
			wantReferences++
		}
		if expired {
			want, wantReferences = http.StatusGone, 0
		}
		archive := fmt.Sprintf("/repos/%s/actions/artifacts/%d/zip", repository, id)
		response := requestUsageArtifact(t, api, http.MethodGet, archive, "", want)
		if expired && response.Header().Get("Content-Type") != "application/json" {
			t.Fatal("expired downloads must return a JSON error, not a ZIP")
		}
		identity := collectnative.Identity{Repository: repository, InstallationID: 7, Attempt: 1, RunID: id}
		for _, service := range []collectnative.TraceService{provider, direct} {
			var references []collectnative.TraceReference
			err := service.DiscoverTraces(t.Context(), collectnative.Run{Identity: identity, WorkflowPath: historyWorkflowPath}, func(ref collectnative.TraceReference) error {
				references = append(references, ref)
				return nil
			})
			if err != nil || len(references) != wantReferences || (!expired && references[0].Key != strconv.FormatInt(id, 10)) {
				t.Fatalf("%T: run %d: invalid trace discovery: %+v (%v)", service, id, references, err)
			}
			if hasReceipt && !expired {
				ref := collectnative.TraceReference{Identity: identity, Key: strconv.FormatInt(historyReceiptIDBase+id, 10), Source: historyReceiptName}
				if references[1] != ref {
					t.Fatalf("%T: receipt reference = %+v, want %+v", service, references[1], ref)
				}
				bundle, err := service.DownloadTrace(t.Context(), ref)
				if err != nil || len(bundle.Files) != 1 || len(bundle.Files[historyReceiptMember]) == 0 {
					t.Fatalf("%T: missing safe-output receipt: %v", service, err)
				}
			}
		}
		if expired {
			ref := collectnative.TraceReference{Identity: identity, Key: strconv.FormatInt(id, 10), Source: "usage"}
			if _, err := direct.DownloadTrace(t.Context(), ref); !errors.Is(err, errHistoryArtifactExpired) {
				t.Fatalf("run %d: direct adapter downloaded an expired reference: %v", id, err)
			}
		}
	}
}

func TestHistoryUsageArtifactRetentionCohort(t *testing.T) {
	const days, perDay, repos, retention = 10, 100, 4, 2
	scenario := Scenario{Name: "usage-retention-cohort", Repositories: repos, Seed: 19,
		History: &History{Days: days, RunsPerDay: perDay, AsOf: "2026-12-01T00:00:00Z", ArtifactRetentionDays: retention}}
	api := newUsageArtifactAPI(t, scenario)
	available := 0
	for repo := range repos {
		for offset := range days * perDay {
			id := repo*days*perDay + offset + 1
			path := fmt.Sprintf("/repos/%s/actions/runs/%d/artifacts?name=usage", repositoryName(repo), id)
			page := readUsageArtifactPage(t, requestUsageArtifact(t, api, http.MethodGet, path, "", http.StatusOK))
			age := historyCompletionLag + time.Duration(offset)*(24*time.Hour/perDay)
			if len(page.Artifacts) != 1 || page.Artifacts[0].ID != int64(id) || page.Artifacts[0].Expired != (age >= retention*24*time.Hour) {
				t.Fatalf("run %d did not match its age cohort: %+v", id, page)
			}
			if !page.Artifacts[0].Expired {
				available++
			}
		}
	}
	const runs = repos * days * perDay
	// The newest run starts historyCompletionLag before AsOf, so its age cohort
	// is shifted by that lag rather than by a whole number of runs.
	wantAvailable := 0
	for offset := range days * perDay {
		if historyCompletionLag+time.Duration(offset)*(24*time.Hour/perDay) < retention*24*time.Hour {
			wantAvailable++
		}
	}
	if available != repos*wantAvailable {
		t.Fatalf("available artifacts: %d/%d", available, runs)
	}
	t.Logf("available artifacts: %d/%d; per-run availability p50=0, p95=1", available, runs)
}

func TestHistoryUsageArtifactRetentionConfig(t *testing.T) {
	for _, days := range []int{-1, 91} {
		input := fmt.Sprintf(`{"name":"usage-retention","repositories":1,"history":{"days":1,"runs_per_day":1,"as_of":"2026-12-01T00:00:00Z","artifact_retention_days":%d}}`, days)
		if _, err := LoadScenario([]byte(input)); err == nil {
			t.Fatalf("invalid retention (%d days) accepted without a rate limiter", days)
		}
	}
}
