package simulator

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func historyAttemptLogPath(repository string, run HistoricalRun) string {
	return fmt.Sprintf("/repos/%s/actions/runs/%d/attempts/%d/logs", repository, run.ID, run.Attempt)
}

func historyAttemptLogRun(t *testing.T, s Scenario, conclusion string, start, stop int) HistoricalRun {
	t.Helper()
	for i := start; i < stop; i++ {
		run := s.HistoricalRun(0, i)
		if run.Conclusion != nil && *run.Conclusion == conclusion {
			return run
		}
	}
	t.Fatalf("test scenario lacks a %s run in [%d,%d)", conclusion, start, stop)
	return HistoricalRun{}
}

func TestHistoryExactAttemptLogs(t *testing.T) {
	s := Scenario{Name: "attempt-logs", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 32, AsOf: "2026-12-10T00:00:00Z", ArtifactRetentionDays: 1}}
	const repository = "simulator/repo-00001-renamed"
	failed := historyAttemptLogRun(t, s, "failure", 0, 30)
	expired := historyAttemptLogRun(t, s, "success", 32, 64)
	skipped := historyAttemptLogRun(t, s, "skipped", 0, 30)
	path := historyAttemptLogPath(repository, failed)
	api := newHistoryJobsAPI(t, s)
	get := func(path, tag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		return requestHistoryJobs(t, api, http.MethodGet, path, tag, want)
	}
	first := get("/api/v3"+path, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	if first.Header().Get("Content-Type") != "application/zip" || first.Header().Get("X-Content-Type-Options") != "nosniff" || etag == "" || first.Header().Get("Link") != "" {
		t.Fatalf("unexpected ZIP headers: %v", first.Header())
	}
	_, _, _, log := historyAttemptZIPClocks(t, first.Body.Bytes())
	if strings.Count(log, "##[error]") != 1 {
		t.Fatal("failed execution must have one synthetic validation annotation")
	}
	if cached := get(path, `"other", W/`+etag, http.StatusNotModified); cached.Header().Get("ETag") != etag || cached.Body.Len() != 0 {
		t.Fatal("304 must retain the validator without a body")
	}
	if other := requestHistoryJobs(t, newHistoryJobsAPI(t, s), http.MethodGet, path, "", http.StatusOK); other.Header().Get("ETag") != etag || !bytes.Equal(other.Body.Bytes(), first.Body.Bytes()) {
		t.Fatal("ZIP depended on request order or API instance")
	}
	for _, missing := range []string{
		strings.Replace(path, "/attempts/1/logs", "/attempts/2/logs", 1),
		strings.Replace(path, "/attempts/1/logs", "/attempts/01/logs", 1),
		strings.Replace(path, "/runs/", "/runs/0", 1),
		strings.Replace(path, repository, "simulator/repo-00001", 1),
		strings.Replace(path, repository, "simulator/repo-00002", 1),
		path + "/extra",
		historyAttemptLogPath(repository, skipped),
	} {
		if res := get(missing, "*", http.StatusNotFound); res.Header().Get("ETag") != "" {
			t.Fatal("missing ZIP received an ETag")
		}
	}
	if res := get(historyAttemptLogPath(repository, expired), "*", http.StatusGone); res.Header().Get("ETag") != "" {
		t.Fatal("expired ZIP received an ETag")
	}
	if res := requestHistoryJobs(t, api, http.MethodPost, path, "*", http.StatusMethodNotAllowed); res.Header().Get("Allow") != http.MethodGet {
		t.Fatal("attempt logs should only allow GET")
	}
	deleted := s
	deleted.DeleteRepositories = true
	requestHistoryJobs(t, newHistoryJobsAPI(t, deleted), http.MethodGet, path, "", http.StatusNotFound)
	s.History = nil
	requestHistoryJobs(t, newHistoryJobsAPI(t, s), http.MethodGet, path, "", http.StatusNotFound)
}

func TestHistoryAttemptLogRedirectAndQuota(t *testing.T) {
	const origin = "https://127.0.0.1:8443"
	s := Scenario{Name: "attempt-log-storage", Seed: 42, Repositories: 2,
		History:   &History{Days: 2, RunsPerDay: 32, AsOf: "2026-12-10T00:00:00Z", ArtifactRetentionDays: 1},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 2, Window: "1h"}}
	run := historyAttemptLogRun(t, s, "success", 0, 30)
	path := historyAttemptLogPath(repositoryName(0), run)
	direct := requestHistoryJobs(t, newHistoryJobsAPI(t, s), http.MethodGet, path, "", http.StatusOK)
	api, storage, err := NewAPIHandlerWithArtifactRedirects(s, 1, origin)
	if err != nil {
		t.Fatal(err)
	}
	redirect := requestHistoryJobs(t, api, http.MethodGet, path, "*", http.StatusFound)
	destination := redirect.Header().Get("Location")
	if destination != fmt.Sprintf("%s/synthetic-attempt-logs/%s/%d/1.zip", origin, repositoryName(0), run.ID) ||
		redirect.Body.Len() != 0 || redirect.Header().Get("Cache-Control") != "no-store" || redirect.Header().Get("ETag") != "" {
		t.Fatalf("invalid attempt log redirect: %v", redirect.Header())
	}
	requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusServiceUnavailable)
	requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusForbidden)
	getStorage := func(target, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
		req.Header.Set("If-None-Match", etag)
		res := httptest.NewRecorder()
		storage.ServeHTTP(res, req)
		if res.Code != want || res.Header().Get("X-RateLimit-Resource") != "" {
			t.Fatalf("storage = %d %v, want %d without API quota", res.Code, res.Header(), want)
		}
		return res
	}
	blob := getStorage(destination, "", http.StatusOK)
	etag := direct.Header().Get("ETag")
	if blob.Header().Get("ETag") != etag || !bytes.Equal(blob.Body.Bytes(), direct.Body.Bytes()) {
		t.Fatal("storage ZIP does not match direct ZIP")
	}
	if cached := getStorage(destination, etag, http.StatusNotModified); cached.Body.Len() != 0 {
		t.Fatal("storage 304 must be bodyless")
	}
	getStorage(strings.Replace(destination, "/1.zip", "/2.zip", 1), "*", http.StatusNotFound)
	getStorage(strings.Replace(destination, repositoryName(0), repositoryName(1), 1), "*", http.StatusNotFound)
	expired := historyAttemptLogRun(t, s, "success", 32, 64)
	getStorage(fmt.Sprintf("%s/synthetic-attempt-logs/%s/%d/1.zip", origin, repositoryName(0), expired.ID), "*", http.StatusGone)
	if stats := api.Stats(); stats.Metered != 3 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func historyAttemptZIPClocks(t *testing.T, archive []byte) (start time.Time, delay, duration int, log string) {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil || len(z.File) != 1 || z.File[0].Name != "agent/1_Run agent.txt" {
		t.Fatalf("unexpected step log ZIP: %v", err)
	}
	reader, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(reader)
	closeErr := reader.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("cannot read step log: %v, %v", err, closeErr)
	}
	start, delay, duration = historyStepLogClocks(t, string(content))
	return start, delay, duration, string(content)
}

func historyStepLogClocks(t *testing.T, log string) (start time.Time, delay, duration int) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(log, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("log has %d lines; want 3", len(lines))
	}
	var clocks [3]time.Time
	var previous time.Time
	for i := range clocks {
		stamp, _, _ := strings.Cut(lines[i], " ")
		parsed, err := time.Parse(time.RFC3339Nano, stamp)
		clocks[i] = parsed
		if err != nil || !clocks[i].After(previous) {
			t.Fatalf("invalid or out-of-order step log clock at line %d: %v", i+1, err)
		}
		previous = clocks[i]
	}
	return clocks[0], int(clocks[1].Sub(clocks[0]).Milliseconds()), int(clocks[2].Sub(clocks[0]).Milliseconds())
}

func TestHistoryAttemptLogTimingDistribution(t *testing.T) {
	const repos, runs = 4, 1000
	s := Scenario{Name: "attempt-logs-timing", Seed: 42, Repositories: repos,
		History: &History{Days: 1, RunsPerDay: runs, AsOf: "2026-12-10T00:00:00Z"}}
	api := newHistoryJobsAPI(t, s)
	var delays, successDurations, zipSizes []int
	for i := range repos {
		for offset := range runs {
			run := s.HistoricalRun(i, offset)
			if run.Conclusion == nil || *run.Conclusion == "skipped" {
				continue
			}
			path := historyAttemptLogPath(repositoryName(i), run)
			res := requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusOK)
			start, delay, wall, log := historyAttemptZIPClocks(t, res.Body.Bytes())
			_, times, err := buildHistorySession("", run, s.Seed, false)
			if err != nil || !start.Equal(times.start) || wall != int(times.end.Sub(times.start).Milliseconds()) {
				t.Fatalf("step log clocks did not match its session: %v", err)
			}
			if *run.Conclusion == "success" {
				if strings.Contains(log, "##[error]") {
					t.Fatal("successful execution emitted a failure annotation")
				}
				successDurations = append(successDurations, wall)
			}
			delays = append(delays, delay)
			zipSizes = append(zipSizes, res.Body.Len())
		}
	}
	if len(delays) < 2000 {
		t.Fatalf("only %d eligible log ZIPs", len(delays))
	}
	quantiles := func(values []int) (q [5]int) {
		slices.Sort(values)
		for i, p := range [...]int{5, 25, 50, 75, 95} {
			q[i] = values[(len(values)-1)*p/100]
		}
		return q
	}
	q := quantiles(delays)
	t.Logf("ZIP n=%d checkpoint ms p5/p25/p50/p75/p95=%v; bytes=%v; successful session wall ms (n=%d)=%v", len(delays), q, quantiles(zipSizes), len(successDurations), quantiles(successDurations))
	for i, target := range [...]int{114, 128, 150, 162, 185} {
		if math.Abs(float64(q[i]-target)) > .15*float64(target) {
			t.Errorf("checkpoint quantile %d = %d ms; want %d ms within 15%%", i, q[i], target)
		}
	}
}
