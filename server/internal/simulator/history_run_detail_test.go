package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestHistoryRunDetail(t *testing.T) {
	scenario := Scenario{Name: "run-detail", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
	newAPI := func(scenario Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(scenario, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	api := newAPI(scenario)
	read := func(api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want || response.Header().Get("X-RateLimit-Resource") != "core" ||
			response.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s %s: got %d, want %d with JSON and rate headers; body=%s", method, path, response.Code, want, response.Body)
		}
		return response
	}

	const repo = "/repos/simulator/repo-00001-renamed"
	// This seed and run ID select a completion from the heavier tail.
	const detail = repo + "/actions/runs/11"
	listed := read(api, http.MethodGet, repo+"/actions/workflows/1/runs?per_page=1&page=11", "", http.StatusOK)
	var page struct {
		Runs []json.RawMessage `json:"workflow_runs"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &page); err != nil || len(page.Runs) != 1 {
		t.Fatalf("invalid single-run page: %v", err)
	}
	response := read(api, http.MethodGet, "/api/v3"+detail, "", http.StatusOK)
	etag := response.Header().Get("ETag")
	if etag == "" || response.Header().Get("Link") != "" {
		t.Fatalf("unexpected detail headers: %v", response.Header())
	}
	if !bytes.Equal(response.Body.Bytes(), page.Runs[0]) {
		t.Fatal("detail disagrees with list")
	}
	var run struct {
		ID         int64     `json:"id"`
		Attempt    int       `json:"run_attempt"`
		WorkflowID int       `json:"workflow_id"`
		Path       string    `json:"path"`
		Event      string    `json:"event"`
		HeadSHA    string    `json:"head_sha"`
		HTMLURL    string    `json:"html_url"`
		Conclusion string    `json:"conclusion"`
		StartedAt  time.Time `json:"run_started_at"`
		UpdatedAt  time.Time `json:"updated_at"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &run); err != nil || run.ID != 11 || run.Attempt != 1 ||
		run.WorkflowID != historyWorkflowID || run.Path != historyWorkflowPath || run.Event != "schedule" || len(run.HeadSHA) != 40 ||
		run.Repository.FullName != "simulator/repo-00001-renamed" || run.HTMLURL != "https://github.com/simulator/repo-00001-renamed/actions/runs/11" {
		t.Fatalf("invalid direct run identity: %+v (%v)", run, err)
	}
	_, times, err := buildHistorySession(run.Repository.FullName, scenario.HistoricalRun(0, 10), scenario.Seed, false)
	remainder := times.start.Sub(run.StartedAt) + run.UpdatedAt.Sub(times.end)
	if err != nil || run.Conclusion != "success" || remainder <= 600*time.Second {
		t.Fatalf("expected fixture to exercise the heavier completion tail: remainder %v, error %v", remainder, err)
	}
	reset := newAPI(scenario)
	repeated := read(reset, http.MethodGet, detail, "", http.StatusOK)
	if repeated.Header().Get("ETag") != etag || !bytes.Equal(response.Body.Bytes(), repeated.Body.Bytes()) {
		t.Fatal("direct run detail changed after restart")
	}
	if conditional := read(reset, http.MethodGet, detail, "W/"+etag, http.StatusNotModified); conditional.Body.Len() != 0 || conditional.Header().Get("ETag") != etag {
		t.Fatal("304 must retain the ETag without a body")
	}
	if other := read(api, http.MethodGet, repo+"/actions/runs/19", etag, http.StatusOK); other.Header().Get("ETag") == etag {
		t.Fatal("different run details share an ETag")
	}
	for _, missing := range []string{
		repo + "/actions/runs/invalid", repo + "/actions/runs/011", repo + "/actions/runs/65",
		"/repos/simulator/repo-00001/actions/runs/11", "/repos/simulator/repo-00002/actions/runs/11",
		"/repos/simulator/repo-00003/actions/runs/11", "/repos/unknown/repo-00001-renamed/actions/runs/11",
	} {
		if absent := read(api, http.MethodGet, missing, "*", http.StatusNotFound); absent.Header().Get("ETag") != "" {
			t.Fatal("not-found response has an ETag")
		}
	}
	if denied := read(api, http.MethodDelete, detail, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("run detail must be GET-only")
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	read(newAPI(deleted), http.MethodGet, detail, "", http.StatusNotFound)
	noHistory := scenario
	noHistory.History = nil
	read(newAPI(noHistory), http.MethodGet, detail, "", http.StatusNotFound)
}

func TestHistoryAttemptDetail(t *testing.T) {
	scenario := Scenario{Name: "attempt-detail", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 10, AsOf: "2026-10-01T12:00:00Z"}}
	newAPI := func(s Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(s, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	read := func(api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want || response.Header().Get("Content-Type") != "application/json" ||
			response.Header().Get("X-RateLimit-Resource") != "core" || response.Header().Get("Link") != "" {
			t.Fatalf("%s %s: got %d, want %d with JSON, core quota and no pagination; body=%s", method, path, response.Code, want, response.Body)
		}
		return response
	}

	const repo = "/repos/simulator/repo-00001-renamed"
	const detail = repo + "/actions/runs/1"
	const attempt = detail + "/attempts/1"
	api := newAPI(scenario)
	parent := read(api, http.MethodGet, detail, "", http.StatusOK)
	first := read(api, http.MethodGet, attempt, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	if etag == "" || etag != parent.Header().Get("ETag") || !bytes.Equal(first.Body.Bytes(), parent.Body.Bytes()) {
		t.Fatal("attempt and parent run must serve the same bytes and ETag")
	}
	reset := newAPI(scenario)
	repeated := read(reset, http.MethodGet, "/api/v3"+attempt, `"different"`, http.StatusOK)
	if repeated.Header().Get("ETag") != etag || !bytes.Equal(repeated.Body.Bytes(), first.Body.Bytes()) {
		t.Fatal("attempt representation changed after restart or under /api/v3")
	}
	for _, match := range []string{etag, `"different", W/` + etag, "*"} {
		if cached := read(reset, http.MethodGet, attempt, match, http.StatusNotModified); cached.Body.Len() != 0 || cached.Header().Get("ETag") != etag {
			t.Fatal("conditional attempt read must retain the ETag without a body")
		}
	}
	for _, missing := range []string{
		detail + "/attempts/invalid", detail + "/attempts/", detail + "/attempts/2", detail + "/attempts/01",
		repo + "/actions/runs/01/attempts/1", repo + "/actions/runs/invalid/attempts/1", repo + "/actions/runs/11/attempts/1",
		"/repos/simulator/repo-00001/actions/runs/1/attempts/1", "/repos/simulator/repo-00002/actions/runs/1/attempts/1",
		"/repos/simulator/repo-00003/actions/runs/1/attempts/1", "/repos/unknown/repo-00001-renamed/actions/runs/1/attempts/1",
	} {
		absent := read(api, http.MethodGet, missing, "*", http.StatusNotFound)
		if absent.Header().Get("ETag") != "" {
			t.Fatal("missing attempt has an ETag")
		}
	}
	denied := read(api, http.MethodPost, attempt, "*", http.StatusMethodNotAllowed)
	if denied.Header().Get("Allow") != http.MethodGet || denied.Header().Get("ETag") != "" {
		t.Fatal("exact attempt is GET-only")
	}
	deleted := scenario
	deleted.DeleteRepositories = true
	read(newAPI(deleted), http.MethodGet, attempt, "", http.StatusNotFound)
	noHistory := scenario
	noHistory.History = nil
	read(newAPI(noHistory), http.MethodGet, attempt, "", http.StatusNotFound)
	read(api, http.MethodGet, attempt+"/jobs", "", http.StatusOK)
}

func TestHistoryAttemptDetailUsesScenarioMiddleware(t *testing.T) {
	scenario := Scenario{Name: "run-detail-faults", Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var etag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/repos/simulator/repo-00001/actions/runs/1/attempts/1", nil)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != want {
			t.Fatalf("request %d: got %d, want %d: %s", i+1, response.Code, want, response.Body)
		}
		if i == 0 {
			etag = response.Header().Get("ETag")
		}
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryRunDetailPreservesWorkload(t *testing.T) {
	const samples = 8_000
	scenario := Scenario{Name: "run-detail-distribution", Seed: 42, Repositories: 8,
		History: &History{Days: 1, RunsPerDay: samples / 8, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	var elapsed, wall, overhead []int64
	var sumX, sumY, sumXY, sumXX, sumYY float64
	var tracedDelivery bool
	for i := range samples {
		repo, offset := i/scenario.History.RunsPerDay, i%scenario.History.RunsPerDay
		expected := scenario.HistoricalRun(repo, offset)
		path := fmt.Sprintf("/repos/%s/actions/runs/%d", repositoryName(repo), expected.ID)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		attemptRequest := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path+"/attempts/1", nil)
		attempt := httptest.NewRecorder()
		api.ServeHTTP(attempt, attemptRequest)
		if attempt.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), attempt.Body.Bytes()) {
			t.Fatalf("exact attempt changed the seeded history draw at index %d: status=%d", i, attempt.Code)
		}
		var run struct {
			HistoricalRun
			StartedAt time.Time `json:"run_started_at"`
			UpdatedAt time.Time `json:"updated_at"`
		}
		if err := json.Unmarshal(attempt.Body.Bytes(), &run); err != nil || response.Code != http.StatusOK ||
			run.ID != expected.ID || !run.CreatedAt.Equal(expected.CreatedAt) || run.Status != expected.Status ||
			(run.Conclusion == nil) != (expected.Conclusion == nil) || (run.Conclusion != nil && *run.Conclusion != *expected.Conclusion) ||
			run.StartedAt.Before(run.CreatedAt) || run.UpdatedAt.Before(run.StartedAt) {
			t.Fatalf("detail changed the seeded history draw at index %d: status=%d, err=%v", i, response.Code, err)
		}
		category := "unobserved"
		if run.Conclusion != nil {
			category = *run.Conclusion
		}
		counts[category]++
		if !run.StartedAt.Equal(run.CreatedAt) {
			t.Fatalf("elapsed calibration changed the queue clock: run %d", run.ID)
		}
		if category == "unobserved" {
			if !run.UpdatedAt.Equal(run.StartedAt) {
				t.Fatalf("run %d without a conclusion acquired elapsed time", run.ID)
			}
			continue
		}
		if category != "success" {
			// Failures carry the fitted queue and overhead around their session.
			// Uncalibrated conclusions model none, but the run still lasts as
			// long as its agent session.
			_, times, err := buildHistorySession(repositoryName(repo), expected, scenario.Seed, false)
			if err != nil {
				t.Fatal(err)
			}
			if category == "failure" {
				if !run.UpdatedAt.Equal(times.completion) || !run.UpdatedAt.After(times.end) || run.UpdatedAt.Sub(run.StartedAt) < 385*time.Second {
					t.Fatalf("failure run %d must outlive its session at %s, got %s", run.ID, times.end, run.UpdatedAt)
				}
				continue
			}
			if !run.UpdatedAt.Equal(times.end) || !run.UpdatedAt.After(run.StartedAt) {
				t.Fatalf("%s run %d must end with its session at %s, got %s", category, run.ID, times.end, run.UpdatedAt)
			}
			continue
		}
		_, times, err := buildHistorySession(repositoryName(repo), expected, scenario.Seed, false)
		if err != nil {
			t.Fatal(err)
		}
		runMillis := run.UpdatedAt.Sub(run.StartedAt).Milliseconds()
		wallMillis := times.end.Sub(times.start).Milliseconds()
		elapsed = append(elapsed, runMillis)
		wall = append(wall, wallMillis)
		overhead = append(overhead, runMillis-wallMillis)
		x, y := float64(runMillis), float64(wallMillis)
		sumX, sumY, sumXY, sumXX, sumYY = sumX+x, sumY+y, sumXY+x*y, sumXX+x*x, sumYY+y*y
		if runMillis-wallMillis < 367_000 || runMillis-wallMillis > 940_000 {
			t.Fatalf("run %d: elapsed less session wall time outside fitted support: %d ms", run.ID, runMillis-wallMillis)
		}
		if len(elapsed) <= 64 {
			trace, err := historySession(repositoryName(repo), expected, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			var sessionStart, sessionResult time.Time
			for line := range bytes.Lines(trace) {
				var event struct {
					Type      string
					Timestamp time.Time
					Data      struct{ Type string }
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				switch event.Type {
				case "session.start":
					sessionStart = event.Timestamp
				case "session.result":
					sessionResult = event.Timestamp
				case "safe_output.result":
					tracedDelivery = true
					if !event.Timestamp.Before(run.UpdatedAt) {
						t.Fatal("run update must follow safe-output delivery")
					}
					if event.Data.Type == "create_pull_request" && !event.Timestamp.Equal(times.end) {
						t.Fatal("issue calibration changed the PR publication clock")
					}
				}
			}
			if !sessionStart.Equal(times.start) || !sessionResult.Equal(times.end) || !run.UpdatedAt.After(sessionResult) {
				t.Fatal("Actions clock disagrees with the serialized session clock")
			}
		}
	}
	// This endpoint projects the scenario weights, not the mined population.
	for category, want := range map[string]int{"success": 50, "failure": 10, "skipped": 20, "unobserved": 20} {
		if n := counts[category]; n < (want-2)*samples/100 || n > (want+2)*samples/100 {
			t.Errorf("%s: %d of %d runs, want %d%% ±2 pp", category, n, samples, want)
		}
	}
	quantiles := func(values []int64) [5]int64 {
		slices.Sort(values)
		var q [5]int64
		for i, p := range [...]int{5, 25, 50, 75, 95} {
			q[i] = values[(p*len(values)+99)/100-1]
		}
		return q
	}
	n := float64(len(elapsed))
	correlation := (n*sumXY - sumX*sumY) / math.Sqrt((n*sumXX-sumX*sumX)*(n*sumYY-sumY*sumY))
	// Both observed windows retained a strong elapsed/wall dependency (r≈0.79
	// and r≈0.98). A wider remainder must not erase the session contribution.
	if !(correlation >= 0.75) || !tracedDelivery {
		t.Errorf("expected coupled run/session clocks and a traced delivery: r=%.3f, delivery=%t", correlation, tracedDelivery)
	}
	runQuantiles, remainderQuantiles := quantiles(elapsed), quantiles(overhead)
	// The remainder targets are quantiles of the sample-weighted mixture
	// (n=80), not quantiles of a broader population of completed runs.
	remainderTargets := [...]int64{404_000, 434_000, 466_000, 500_000, 678_000}
	for i, p := range [...]int{5, 25, 50, 75, 95} {
		want := remainderTargets[i]
		if got := remainderQuantiles[i]; math.Abs(float64(got-want)) > 0.15*float64(want) {
			t.Errorf("remainder p%d = %d ms; want %d ms within 15%%", p, got, want)
		}
	}
	// Check elapsed separately against the fresh paired evidence (n=37).
	// The model changes the remainder only, not the root-session fit.
	for _, check := range []struct {
		p         int
		got, want int64
	}{{50, runQuantiles[2], 791_000}, {95, runQuantiles[4], 1_042_000}} {
		if math.Abs(float64(check.got-check.want)) > 0.20*float64(check.want) {
			t.Errorf("elapsed p%d = %d ms; want %d ms within 20%%", check.p, check.got, check.want)
		}
	}
	t.Logf("n=%d, conclusion counts=%v, successful paired clock p5/p25/p50/p75/p95 in ms: elapsed=%v, wall=%v, remainder=%v, elapsed/wall r=%.3f", samples, counts,
		runQuantiles, quantiles(wall), remainderQuantiles, correlation)
}
