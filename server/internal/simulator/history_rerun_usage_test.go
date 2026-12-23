package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

const (
	producingRerunRepo = "simulator/repo-00001"
	producingRerunAsOf = "2026-12-01T00:00:00Z"
)

func TestHistoryProducingRerunArtifacts(t *testing.T) {
	scenario, err := LoadScenario([]byte(`{"name":"two-usage-archives","repositories":2,"seed":42,
		"history":{"days":1,"runs_per_day":1,"as_of":"2026-12-01T00:00:00Z","rerun_with_usage_id":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	const repo = "/repos/" + producingRerunRepo
	const list = repo + "/actions/runs/1/artifacts?per_page=1&name=usage"
	api := newUsageArtifactAPI(t, scenario)
	restarted, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, "https://127.0.0.1:8443")
	if err != nil {
		t.Fatal(err)
	}
	latest := scenario.HistoricalRun(0, 0)
	first := latest.firstAttempt()
	firstCompleted := historyRunUpdatedAt(first, scenario.Seed)
	secondCompleted := historyRunUpdatedAt(latest, scenario.Seed)
	asOf, _ := time.Parse(time.RFC3339, producingRerunAsOf)
	if latest.Attempt != 2 || !firstCompleted.Before(latest.startedAt()) || !latest.startedAt().Before(secondCompleted) || secondCompleted.After(asOf) {
		t.Fatalf("invalid attempt timeline: first end=%v, second start=%v, second end=%v", firstCompleted, latest.startedAt(), secondCompleted)
	}

	for i, tc := range []struct {
		query string
		id    string
		run   HistoricalRun
		at    time.Time
	}{
		{"", "1", first, firstCompleted},
		{"&page=2", "20000001", latest, secondCompleted},
	} {
		response := requestUsageArtifact(t, api, http.MethodGet, list+tc.query, "", http.StatusOK)
		page := readUsageArtifactPage(t, response)
		if page.Total != 2 || len(page.Artifacts) != 1 || response.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("invalid page %d: %+v; headers=%v", i+1, page, response.Header())
		}
		link := response.Header().Get("Link")
		if i == 0 && link != "<http://example.com"+repo+"/actions/runs/1/artifacts?name=usage&page=2&per_page=1>; rel=\"next\"" || i == 1 && link != "" {
			t.Fatalf("unexpected page %d link: %q", i+1, link)
		}
		listed := page.Artifacts[0]
		if strconv.FormatInt(listed.ID, 10) != tc.id || listed.WorkflowRun.ID != 1 || listed.Name != "usage" || listed.Expired ||
			!listed.CreatedAt.Equal(tc.at) || listed.ExpiresAt.Sub(tc.at) != 90*24*time.Hour {
			t.Fatalf("invalid attempt %d artifact: %+v", i+1, listed)
		}
		etag := response.Header().Get("ETag")
		replay := requestUsageArtifact(t, restarted, http.MethodGet, list+tc.query, "", http.StatusOK)
		if etag == "" || replay.Header().Get("ETag") != etag || !bytes.Equal(response.Body.Bytes(), replay.Body.Bytes()) {
			t.Fatal("artifact listing changed across handlers")
		}
		requestUsageArtifact(t, restarted, http.MethodGet, list+tc.query, "W/"+etag, http.StatusNotModified)

		endpoint := repo + "/actions/artifacts/" + tc.id
		detail := readUsageArtifactDetail(t, requestUsageArtifact(t, api, http.MethodGet, endpoint, "", http.StatusOK))
		archive := requestUsageArtifact(t, api, http.MethodGet, endpoint+"/zip", "", http.StatusOK).Body.Bytes()
		want, err := historyUsageArchive(producingRerunRepo, tc.run, scenario.Seed)
		if err != nil || !bytes.Equal(archive, want) || detail.ID != listed.ID || detail.WorkflowRun.ID != listed.WorkflowRun.ID ||
			!detail.CreatedAt.Equal(listed.CreatedAt) || !detail.ExpiresAt.Equal(listed.ExpiresAt) || detail.Digest != historyArtifactDigest(archive) {
			t.Fatal("artifact list, detail and producing attempt archive disagree")
		}
		location := requestUsageArtifact(t, restarted, http.MethodGet, endpoint+"/zip", "", http.StatusFound).Header().Get("Location")
		blob := httptest.NewRecorder()
		storage.ServeHTTP(blob, httptest.NewRequestWithContext(t.Context(), http.MethodGet, location, nil))
		if blob.Code != http.StatusOK || !bytes.Equal(archive, blob.Body.Bytes()) {
			t.Fatal("direct download and storage redirect disagree")
		}
	}
	for _, tc := range []struct {
		query string
		total int
	}{{"?name=usage&per_page=1&page=3", 2}, {"?name=safe-outputs-items", 0}} {
		response := requestUsageArtifact(t, api, http.MethodGet, repo+"/actions/runs/1/artifacts"+tc.query, "", http.StatusOK)
		page := readUsageArtifactPage(t, response)
		if page.Total != tc.total || len(page.Artifacts) != 0 || response.Header().Get("Link") != "" {
			t.Fatalf("expected an empty artifact page for %s: %+v", tc.query, page)
		}
	}
	baseline := scenario
	history := *scenario.History
	history.RerunWithoutUsageID, history.RerunWithUsageID = history.RerunWithUsageID, 0
	baseline.History = &history
	const firstZIP = repo + "/actions/artifacts/1/zip"
	baselineAPI := newUsageArtifactAPI(t, baseline)
	before := readUsageArtifactPage(t, requestUsageArtifact(t, baselineAPI, http.MethodGet, list, "", http.StatusOK))
	if before.Total != 1 || len(before.Artifacts) != 1 || before.Artifacts[0].ID != 1 {
		t.Fatalf("cancelled rerun should still list just the original archive: %+v", before)
	}
	previous := requestUsageArtifact(t, baselineAPI, http.MethodGet, firstZIP, "", http.StatusOK)
	current := requestUsageArtifact(t, api, http.MethodGet, firstZIP, "", http.StatusOK)
	if !bytes.Equal(previous.Body.Bytes(), current.Body.Bytes()) {
		t.Fatal("enabling the producing rerun changed the original attempt's ZIP")
	}
	for _, path := range []string{repo + "/actions/artifacts/20000002", "/repos/simulator/repo-00002/actions/artifacts/20000001/zip"} {
		requestUsageArtifact(t, api, http.MethodGet, path, "", http.StatusNotFound)
	}
	jobs := requestUsageArtifact(t, api, http.MethodGet, repo+"/actions/runs/1/attempts/2/jobs", "", http.StatusOK)
	var page struct {
		Jobs []struct {
			ID      int64 `json:"id"`
			Attempt int   `json:"run_attempt"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(jobs.Body.Bytes(), &page); err != nil || len(page.Jobs) != 1 || page.Jobs[0].ID != 20_000_001 || page.Jobs[0].Attempt != 2 {
		t.Fatalf("expected the attempt 2 job: %+v (%v)", page, err)
	}
	log := requestUsageArtifact(t, api, http.MethodGet, repo+"/actions/jobs/20000001/logs", "", http.StatusOK)
	// The failed rerun queues before its session, which the log follows.
	_, latestTimes, err := buildHistorySession("", latest, scenario.Seed, false)
	if err != nil {
		t.Fatal(err)
	}
	if latestTimes.start.Before(latest.startedAt()) || !bytes.HasPrefix(log.Body.Bytes(), []byte(latestTimes.start.Format("2006-01-02T15:04:05.000Z"))) {
		t.Fatal("attempt 2 log did not start at the rerun session clock")
	}
}

func TestHistoryProducingRerunCollectors(t *testing.T) {
	scenario := Scenario{Name: "collect-two-attempts", Repositories: 1, Seed: 42,
		History: &History{Days: 1, RunsPerDay: 1, AsOf: producingRerunAsOf, RerunWithUsageID: 1}}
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
	for _, source := range []collectnative.TraceService{provider, direct} {
		store := &simulatorTraceStore{}
		collector := collectnative.Collector{Provider: provider, Traces: source, Store: store}
		for attempt := 1; attempt <= 2; attempt++ {
			identity := collectnative.Identity{Repository: producingRerunRepo, RunID: 1, Attempt: attempt, InstallationID: 7}
			if err := collector.CollectAttempt(t.Context(), identity); err != nil {
				t.Fatal(err)
			}
			if len(store.published) != attempt {
				t.Fatalf("%T: want %d published attempts, got %d", source, attempt, len(store.published))
			}
			got := store.published[attempt-1]
			if got.Identity != identity || got.Run["cao_unified_session"] == nil || !slices.Contains(got.Gaps, "artifact-other-attempt") ||
				slices.Contains(got.Gaps, "ambiguous-session") {
				t.Fatalf("%T: want only the exact attempt's session; identity=%+v gaps=%v", source, got.Identity, got.Gaps)
			}
		}
	}
}

func TestHistoryProducingRerunArtifactExpiry(t *testing.T) {
	history := History{Days: 2, RunsPerDay: 1440, AsOf: producingRerunAsOf, ArtifactRetentionDays: 1}
	scenario := Scenario{Name: "expire-first-only", Repositories: 1, Seed: 42, History: &history}
	// Use a run old enough that attempt 1's archive expired while attempt 2's
	// upload, later on the same clock, is still available.
	for offset := 1401; offset < 1440; offset++ {
		history.RerunWithUsageID = int64(offset + 1)
		latest := scenario.HistoricalRun(0, offset)
		_, _, firstExpired := scenario.historyArtifactTimes(latest.firstAttempt())
		_, _, latestExpired := scenario.historyArtifactTimes(latest)
		if firstExpired && !latestExpired {
			api, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, "https://127.0.0.1:8443")
			if err != nil {
				t.Fatal(err)
			}
			base := "/repos/" + producingRerunRepo + "/actions/"
			list := fmt.Sprintf("%sruns/%d/artifacts", base, latest.ID)
			page := readUsageArtifactPage(t, requestUsageArtifact(t, api, http.MethodGet, list, "", http.StatusOK))
			if page.Total != 2 || len(page.Artifacts) != 2 || !page.Artifacts[0].Expired || page.Artifacts[1].Expired {
				t.Fatalf("want both artifacts listed with independent expiry: %+v", page)
			}
			first := fmt.Sprintf("%sartifacts/%d/zip", base, latest.ID)
			requestUsageArtifact(t, api, http.MethodGet, first, "", http.StatusGone)
			expired := fmt.Sprintf("https://127.0.0.1:8443%s%s/%d.zip", historyArtifactStoragePrefix, producingRerunRepo, latest.ID)
			blob := httptest.NewRecorder()
			storage.ServeHTTP(blob, httptest.NewRequestWithContext(t.Context(), http.MethodGet, expired, nil))
			if blob.Code != http.StatusGone {
				t.Fatalf("expired storage hop returned %d", blob.Code)
			}
			fresh := fmt.Sprintf("%sartifacts/%d/zip", base, page.Artifacts[1].ID)
			requestUsageArtifact(t, api, http.MethodGet, fresh, "", http.StatusFound)
			return
		}
	}
	t.Fatal("fixed scenario had no rerun straddling the expiry cutoff")
}

func TestHistoryProducingRerunSessionDuration(t *testing.T) {
	const count = 4096
	history := History{Days: 2, RunsPerDay: 1, AsOf: producingRerunAsOf, RerunWithUsageID: 2}
	scenario := Scenario{Name: "rerun-duration-cohort", Repositories: 1, History: &history}
	first, second := make([]int64, 0, count), make([]int64, 0, count)
	for i := range count {
		scenario.Seed = int64(i + 1)
		run := scenario.HistoricalRun(0, 1)
		initial := run.firstAttempt()
		first = append(first, historyRunUpdatedAt(initial, scenario.Seed).Sub(initial.startedAt()).Milliseconds())
		second = append(second, historyRunUpdatedAt(run, scenario.Seed).Sub(run.startedAt()).Milliseconds())
	}
	slices.Sort(first)
	slices.Sort(second)
	for _, percentile := range []int{5, 25, 50, 75, 95} {
		idx := (count*percentile+99)/100 - 1
		t.Logf("n=%d; p%d (ms), existing first-attempt model=%d, new producing attempt=%d", count, percentile, first[idx], second[idx])
		if (percentile == 50 || percentile == 95) && math.Abs(float64(second[idx])/float64(first[idx])-1) > 0.15 {
			t.Errorf("attempt 2 p%d is outside the 15%% replay tolerance of the existing failed-run model", percentile)
		}
	}
}
