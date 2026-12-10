package simulator

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

type usageArtifactDetail struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	NodeID      string    `json:"node_id"`
	URL         string    `json:"url"`
	DownloadURL string    `json:"archive_download_url"`
	Size        int       `json:"size_in_bytes"`
	Digest      string    `json:"digest"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Expired     bool      `json:"expired"`
	WorkflowRun struct {
		ID         int64  `json:"id"`
		Repository int    `json:"repository_id"`
		HeadRepo   int    `json:"head_repository_id"`
		Branch     string `json:"head_branch"`
		SHA        string `json:"head_sha"`
	} `json:"workflow_run"`
}

func readUsageArtifactDetail(t *testing.T, response *httptest.ResponseRecorder) usageArtifactDetail {
	t.Helper()
	var artifact usageArtifactDetail
	if err := json.Unmarshal(response.Body.Bytes(), &artifact); err != nil {
		t.Fatal(err)
	}
	return artifact
}

func TestHistoryUsageArtifactDetail(t *testing.T) {
	scenario := Scenario{Name: "usage-artifact-detail", Repositories: 2, Seed: 42, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 2, AsOf: "2026-12-01T00:00:00Z", ArtifactRetentionDays: 1}}
	api := newUsageArtifactAPI(t, scenario)
	const repo = "/repos/simulator/repo-00001-renamed"
	const endpoint = repo + "/actions/artifacts/1"
	cached := requestUsageArtifact(t, api, http.MethodGet, "/api/v3"+endpoint, "", http.StatusOK)
	etag := cached.Header().Get("ETag")
	if etag == "" || cached.Header().Get("Content-Type") != "application/json" || cached.Header().Get("Link") != "" {
		t.Fatalf("unexpected headers: %v", cached.Header())
	}
	artifact := readUsageArtifactDetail(t, cached)
	page := readUsageArtifactPage(t, requestUsageArtifact(t, api, http.MethodGet, repo+"/actions/runs/1/artifacts", "", http.StatusOK))
	listed := page.Artifacts[0]
	if artifact.ID != listed.ID || artifact.Name != listed.Name || artifact.NodeID == "" || artifact.Expired ||
		!artifact.CreatedAt.Equal(listed.CreatedAt) || !artifact.UpdatedAt.Equal(listed.CreatedAt) || !artifact.ExpiresAt.Equal(listed.ExpiresAt) {
		t.Fatalf("metadata does not match listing: %+v vs %+v", artifact, listed)
	}
	var run struct {
		ID  int64  `json:"id"`
		SHA string `json:"head_sha"`
	}
	if err := json.Unmarshal(requestUsageArtifact(t, api, http.MethodGet, repo+"/actions/runs/1", "", http.StatusOK).Body.Bytes(), &run); err != nil {
		t.Fatal(err)
	}
	if artifact.WorkflowRun.ID != run.ID || artifact.WorkflowRun.SHA == "" || artifact.WorkflowRun.SHA != run.SHA ||
		artifact.WorkflowRun.Repository != 1 || artifact.WorkflowRun.HeadRepo != 1 || artifact.WorkflowRun.Branch != "main" {
		t.Fatalf("metadata does not match producing run: %+v vs %+v", artifact.WorkflowRun, run)
	}
	if artifact.URL != "http://example.com"+endpoint || artifact.DownloadURL != artifact.URL+"/zip" {
		t.Fatalf("invalid simulator URLs: %+v", artifact)
	}
	archive := requestUsageArtifact(t, api, http.MethodGet, artifact.DownloadURL, "", http.StatusOK).Body.Bytes()
	if artifact.Size != len(archive) || artifact.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256(archive)) {
		t.Fatal("metadata does not describe the downloadable ZIP")
	}
	redirectAPI, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, "https://127.0.0.1:8443")
	if err != nil {
		t.Fatal(err)
	}
	// Serve the same metadata on a fresh handler and with a different download mode.
	if got := requestUsageArtifact(t, redirectAPI, http.MethodGet, endpoint, "", http.StatusOK); got.Header().Get("ETag") != etag || !bytes.Equal(got.Body.Bytes(), cached.Body.Bytes()) {
		t.Fatal("artifact metadata changed across equivalent scenarios")
	}
	if got := requestUsageArtifact(t, redirectAPI, http.MethodGet, endpoint, "W/"+etag, http.StatusNotModified); got.Header().Get("ETag") != etag || got.Body.Len() != 0 {
		t.Fatal("conditional response must be bodyless and retain the ETag")
	}
	location := requestUsageArtifact(t, redirectAPI, http.MethodGet, artifact.DownloadURL, "", http.StatusFound).Header().Get("Location")
	blob := httptest.NewRecorder()
	storage.ServeHTTP(blob, httptest.NewRequestWithContext(t.Context(), http.MethodGet, location, nil))
	if blob.Code != http.StatusOK || !bytes.Equal(blob.Body.Bytes(), archive) {
		t.Fatal("redirected ZIP disagrees with metadata for the same artifact")
	}

	expiredEndpoint := repo + "/actions/artifacts/3" // Exactly one day old.
	expired := readUsageArtifactDetail(t, requestUsageArtifact(t, api, http.MethodGet, expiredEndpoint, etag, http.StatusOK))
	if !expired.Expired || !expired.ExpiresAt.Equal(scenario.HistoricalRun(0, 0).CreatedAt) || expired.Size <= 0 || expired.Digest == "" {
		t.Fatalf("expired artifact must retain metadata: %+v", expired)
	}
	requestUsageArtifact(t, api, http.MethodGet, expiredEndpoint+"/zip", "", http.StatusGone)
	if denied := requestUsageArtifact(t, api, http.MethodDelete, endpoint, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("metadata resource must be GET-only")
	}
	for _, path := range []string{
		repo + "/actions/artifacts/01", repo + "/actions/artifacts/5", endpoint + "/metadata",
		"/repos/simulator/repo-00002/actions/artifacts/1", "/repos/simulator/repo-00001/actions/artifacts/1",
	} {
		requestUsageArtifact(t, api, http.MethodGet, path, "*", http.StatusNotFound)
	}
	for _, unavailable := range []Scenario{
		{Name: "no-history", Repositories: 2, RenameRepositories: true},
		{Name: "deleted", Repositories: 2, RenameRepositories: true, DeleteRepositories: true, History: scenario.History},
	} {
		requestUsageArtifact(t, newUsageArtifactAPI(t, unavailable), http.MethodGet, endpoint, "*", http.StatusNotFound)
	}
}

func TestHistoryUsageArtifactDetailUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "artifact-detail-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-12-01T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api := newUsageArtifactAPI(t, scenario)
	const endpoint = "/repos/simulator/repo-00001/actions/artifacts/1"
	first := requestUsageArtifact(t, api, http.MethodGet, endpoint, "", http.StatusOK)
	if first.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatal("missing core quota headers")
	}
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		requestUsageArtifact(t, api, http.MethodGet, endpoint, first.Header().Get("ETag"), status)
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryUsageArtifactDetailSizeDistribution(t *testing.T) {
	const count = 600
	scenario := Scenario{Name: "artifact-detail-cohort", Seed: 42, Repositories: 3, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	api := newUsageArtifactAPI(t, scenario)
	sizes := make([]int, 0, count)
	for i := range count {
		path := fmt.Sprintf("/repos/%s/actions/artifacts/%d", scenario.historyRepositoryName(i/200+1), i+1)
		artifact := readUsageArtifactDetail(t, requestUsageArtifact(t, api, http.MethodGet, path, "", http.StatusOK))
		archive := requestUsageArtifact(t, api, http.MethodGet, path+"/zip", "", http.StatusOK).Body.Bytes()
		if artifact.Size != len(archive) {
			t.Fatalf("artifact %d advertises %d bytes for a %d byte ZIP", i+1, artifact.Size, len(archive))
		}
		sizes = append(sizes, artifact.Size)
	}
	slices.Sort(sizes)
	if sizes[299] >= sizes[569] {
		t.Fatal("advertised sizes should reflect the variable upper tail of the generated ZIPs")
	}
	t.Logf("n=%d; GET artifact detail: %d/%d 200; advertised and downloaded ZIP bytes p5/p25/p50/p75/p95: %d/%d/%d/%d/%d",
		count, count, count, sizes[29], sizes[149], sizes[299], sizes[449], sizes[569])
}
