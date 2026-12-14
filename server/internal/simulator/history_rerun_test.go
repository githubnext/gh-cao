package simulator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

func TestHistoryRerunRetainsFirstAttemptUsage(t *testing.T) {
	scenario, err := LoadScenario([]byte(`{"name":"artifact-rerun","repositories":2,"seed":42,
		"history":{"days":1,"runs_per_day":1,"as_of":"2026-12-01T00:00:00Z","rerun_without_usage_id":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	const repository = "simulator/repo-00001"
	const repo = "/repos/" + repository
	const runEndpoint = repo + "/actions/runs/1"
	api := newUsageArtifactAPI(t, scenario)
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		return requestUsageArtifact(t, api, http.MethodGet, path, "", http.StatusOK)
	}
	type runDetail struct {
		ID         int64     `json:"id"`
		Attempt    int       `json:"run_attempt"`
		Conclusion string    `json:"conclusion"`
		CreatedAt  time.Time `json:"created_at"`
		StartedAt  time.Time `json:"run_started_at"`
		UpdatedAt  time.Time `json:"updated_at"`
		HeadSHA    string    `json:"head_sha"`
	}
	decodeRun := func(response *httptest.ResponseRecorder) runDetail {
		t.Helper()
		var run runDetail
		if err := json.Unmarshal(response.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		return run
	}
	first := decodeRun(get(runEndpoint + "/attempts/1"))
	latestResponse := get(runEndpoint)
	latest := decodeRun(latestResponse)
	if first.ID != 1 || latest.ID != first.ID || first.Attempt != 1 || first.Conclusion != "failure" ||
		latest.Attempt != 2 || latest.Conclusion != "cancelled" || first.HeadSHA == "" || first.HeadSHA != latest.HeadSHA ||
		!first.CreatedAt.Equal(latest.CreatedAt) || !first.UpdatedAt.Before(latest.StartedAt) || !latest.UpdatedAt.Equal(latest.StartedAt) {
		t.Fatalf("inconsistent rerun metadata: first=%+v latest=%+v", first, latest)
	}
	if exact := get(runEndpoint + "/attempts/2"); !bytes.Equal(exact.Body.Bytes(), latestResponse.Body.Bytes()) {
		t.Fatal("exact rerun detail disagrees with latest run detail")
	}
	var listed struct {
		Runs []json.RawMessage `json:"workflow_runs"`
	}
	if err := json.Unmarshal(get(repo+"/actions/workflows/1/runs").Body.Bytes(), &listed); err != nil ||
		len(listed.Runs) != 1 || !bytes.Equal(listed.Runs[0], latestResponse.Body.Bytes()) {
		t.Fatal("workflow listing should contain one run, at attempt 2")
	}

	const artifactList = runEndpoint + "/artifacts?name=usage&per_page=1"
	const artifactEndpoint = repo + "/actions/artifacts/1"
	response := get(artifactList)
	page := readUsageArtifactPage(t, response)
	if page.Total != 1 || len(page.Artifacts) != 1 {
		t.Fatalf("expected just the retained usage archive: %+v", page)
	}
	old := page.Artifacts[0]
	if old.Expired || old.ID != 1 || old.WorkflowRun.ID != first.ID || old.Name != "usage" ||
		!old.CreatedAt.Equal(first.UpdatedAt) || !old.CreatedAt.Before(latest.StartedAt) ||
		old.ExpiresAt.Sub(old.CreatedAt) != 90*24*time.Hour {
		t.Fatalf("archive must predate the latest attempt and retain its original expiry: %+v", old)
	}
	baseline := scenario
	history := *scenario.History
	history.RerunWithoutUsageID = 0
	baseline.History = &history
	baselineAPI := newUsageArtifactAPI(t, baseline)
	before := decodeRun(requestUsageArtifact(t, baselineAPI, http.MethodGet, runEndpoint, "", http.StatusOK))
	beforePage := readUsageArtifactPage(t, requestUsageArtifact(t, baselineAPI, http.MethodGet, artifactList, "", http.StatusOK))
	if before.Attempt != 1 || len(beforePage.Artifacts) != 1 || beforePage.Artifacts[0].CreatedAt.Before(before.StartedAt) {
		t.Fatal("without the fixture, the usage archive should still belong to the only attempt")
	}
	detail := readUsageArtifactDetail(t, get(artifactEndpoint))
	archive := get(artifactEndpoint + "/zip").Body.Bytes()
	if !detail.CreatedAt.Equal(old.CreatedAt) || !detail.ExpiresAt.Equal(old.ExpiresAt) || detail.Digest != historyArtifactDigest(archive) {
		t.Fatal("artifact list, detail and ZIP disagree")
	}
	restarted, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, "https://127.0.0.1:8443")
	if err != nil {
		t.Fatal(err)
	}
	etag := response.Header().Get("ETag")
	repeated := requestUsageArtifact(t, restarted, http.MethodGet, artifactList, "", http.StatusOK)
	if etag == "" || repeated.Header().Get("ETag") != etag || !bytes.Equal(response.Body.Bytes(), repeated.Body.Bytes()) {
		t.Fatal("artifact list changed across handler restarts")
	}
	requestUsageArtifact(t, restarted, http.MethodGet, artifactList, "W/"+etag, http.StatusNotModified)
	location := requestUsageArtifact(t, restarted, http.MethodGet, artifactEndpoint+"/zip", "", http.StatusFound).Header().Get("Location")
	blob := httptest.NewRecorder()
	storage.ServeHTTP(blob, httptest.NewRequestWithContext(t.Context(), http.MethodGet, location, nil))
	if blob.Code != http.StatusOK || !bytes.Equal(archive, blob.Body.Bytes()) {
		t.Fatal("redirected and direct archives disagree")
	}
	for _, path := range []string{runEndpoint + "/attempts/02", runEndpoint + "/attempts/3", runEndpoint + "/attempts/2/logs",
		"/repos/simulator/repo-00002/actions/artifacts/1/zip"} {
		requestUsageArtifact(t, api, http.MethodGet, path, "", http.StatusNotFound)
	}
	if log := get(repo + "/actions/jobs/1/logs"); !bytes.Contains(log.Body.Bytes(), []byte("Synthetic agent execution failed.")) {
		t.Fatal("the first attempt still owns the job log")
	}
}

func TestHistoryRerunCollectorsRejectOtherAttemptUsage(t *testing.T) {
	const repository = "simulator/repo-00001"
	const asOf = "2026-12-01T00:00:00Z"
	scenario := Scenario{Name: "collect-rerun", Repositories: 1, Seed: 42,
		History: &History{Days: 1, RunsPerDay: 1, AsOf: asOf, RerunWithoutUsageID: 1}}
	host := httptest.NewServer(newUsageArtifactAPI(t, scenario))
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
	instant, _ := time.Parse(time.RFC3339, asOf)
	for _, source := range []collectnative.TraceService{provider, direct} {
		store := &simulatorTraceStore{}
		collector := collectnative.Collector{Provider: provider, Traces: source, Store: store}
		if err := collector.Collect(t.Context(), repository, 7, instant.Add(-time.Hour)); err != nil {
			t.Fatal(err)
		}
		if len(store.published) != 1 {
			t.Fatalf("%T: want one publication for the latest attempt, got %d", source, len(store.published))
		}
		got := store.published[0]
		if got.Identity.Attempt != 2 || got.Run["cao_unified_session"] != nil || !slices.Contains(got.Gaps, "artifact-other-attempt") {
			t.Fatalf("%T: first-attempt usage leaked into latest attempt, identity=%+v gaps=%v", source, got.Identity, got.Gaps)
		}
		first := got.Identity
		first.Attempt = 1
		if err := collector.CollectAttempt(t.Context(), first); err != nil {
			t.Fatal(err)
		}
		if len(store.published) != 2 {
			t.Fatalf("%T: exact collection did not publish attempt 1", source)
		}
		recovered := store.published[1]
		if recovered.Identity != first || recovered.Run["cao_unified_session"] == nil || slices.Contains(recovered.Gaps, "artifact-other-attempt") {
			t.Fatalf("%T: first-attempt usage was not recovered, identity=%+v gaps=%v", source, recovered.Identity, recovered.Gaps)
		}
	}
}

func TestHistoryRerunLeavesOtherRunsUnchanged(t *testing.T) {
	baseline := Scenario{Name: "rerun-unaffected", Seed: 42, Repositories: 4,
		History: &History{Days: 10, RunsPerDay: 200, AsOf: "2026-12-01T00:00:00Z"}}
	history := *baseline.History
	fixture := baseline
	fixture.History = &history
	for _, rerunID := range []*int64{&history.RerunWithoutUsageID, &history.RerunWithUsageID} {
		*rerunID = 8000
		for repository := range baseline.Repositories {
			for offset := range history.Days * history.RunsPerDay {
				before := baseline.HistoricalRun(repository, offset)
				after := fixture.HistoricalRun(repository, offset)
				if before.Attempt != 1 || (before.ID == *rerunID && after.Attempt != 2) ||
					(before.ID != *rerunID && !reflect.DeepEqual(before, after)) {
					t.Fatalf("unexpected change to run %d: before=%+v after=%+v", before.ID, before, after)
				}
			}
		}
		for _, invalid := range []int64{-1, 8001} {
			*rerunID = invalid
			if _, err := NewAPIHandler(fixture, 1); err == nil {
				t.Fatalf("invalid rerun ID %d accepted", invalid)
			}
		}
		*rerunID = 0
	}
	t.Log("8000 historical runs: attempt ordinal p50/p95 remain 1/1; each fixture changes only its selected run")
	history.RerunWithoutUsageID, history.RerunWithUsageID = 1, 1
	if _, err := NewAPIHandler(fixture, 1); err == nil {
		t.Fatal("accepted conflicting rerun fixtures for one run")
	}
}
