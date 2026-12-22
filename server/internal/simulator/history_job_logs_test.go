package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func historyJobLogPath(repository string, jobID int64) string {
	return fmt.Sprintf("/repos/%s/actions/jobs/%d/logs", repository, jobID)
}

func TestHistoryJobLogsUseExactListedJob(t *testing.T) {
	s := Scenario{Name: "job-logs", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 32, AsOf: "2026-12-10T00:00:00Z", ArtifactRetentionDays: 1}}
	api := newHistoryJobsAPI(t, s)
	const repository = "simulator/repo-00001-renamed"
	get := func(path, tag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		return requestHistoryJobs(t, api, http.MethodGet, path, tag, want)
	}
	for _, conclusion := range []string{"success", "failure"} {
		run := historyAttemptLogRun(t, s, conclusion, 0, 30)
		attempt := fmt.Sprintf("/repos/%s/actions/runs/%d/attempts/%d", repository, run.ID, run.Attempt)
		var listed historyJobResponse
		if res := get(attempt+"/jobs", "", http.StatusOK); json.Unmarshal(res.Body.Bytes(), &listed) != nil || len(listed.Jobs) == 0 {
			t.Fatal("expected listed attempt jobs")
		}
		agent := slices.IndexFunc(listed.Jobs, func(job historyJobEntry) bool { return job.Name == "agent" })
		if agent < 0 {
			t.Fatal("expected a listed agent job")
		}
		path := historyJobLogPath(repository, listed.Jobs[agent].ID)
		first := get("/api/v3"+path, "", http.StatusOK)
		etag := first.Header().Get("ETag")
		if first.Header().Get("Content-Type") != "text/plain; charset=utf-8" || first.Header().Get("X-Content-Type-Options") != "nosniff" || etag == "" || first.Header().Get("Link") != "" {
			t.Fatalf("unexpected job log headers: %v", first.Header())
		}
		archive := get(attempt+"/logs", "", http.StatusOK)
		_, _, _, step := historyAttemptZIPClocks(t, archive.Body.Bytes())
		if step != first.Body.String() || etag == archive.Header().Get("ETag") {
			t.Fatal("job stdout must equal the contained step text, but not share the ZIP validator")
		}
		cached := get(path, `"other", W/`+etag, http.StatusNotModified)
		if cached.Body.Len() != 0 || cached.Header().Get("ETag") != etag {
			t.Fatal("304 must retain the validator without a body")
		}
		again := requestHistoryJobs(t, newHistoryJobsAPI(t, s), http.MethodGet, path, "", http.StatusOK)
		if !bytes.Equal(first.Body.Bytes(), again.Body.Bytes()) || again.Header().Get("ETag") != etag {
			t.Fatal("job stdout changed across API instances")
		}
	}
	run := historyAttemptLogRun(t, s, "failure", 0, 30)
	path := historyJobLogPath(repository, run.ID)
	skipped := historyAttemptLogRun(t, s, "skipped", 0, 30)
	for _, missing := range []string{
		historyJobLogPath(repository, skipped.ID),
		strings.Replace(path, "/jobs/", "/jobs/0", 1),
		strings.Replace(path, repository, "simulator/repo-00001", 1),
		strings.Replace(path, repository, "simulator/repo-00002", 1),
		strings.Replace(path, repository, "other/repo-00001", 1),
		path + "/extra",
		strings.TrimSuffix(path, "/logs"),
	} {
		if res := get(missing, "*", http.StatusNotFound); res.Header().Get("ETag") != "" {
			t.Fatal("missing job log received an ETag")
		}
	}
	expired := historyAttemptLogRun(t, s, "success", 32, 64)
	if res := get(historyJobLogPath(repository, expired.ID), "*", http.StatusGone); res.Header().Get("ETag") != "" {
		t.Fatal("expired job log received an ETag")
	}
	if denied := requestHistoryJobs(t, api, http.MethodPost, path, "*", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
		t.Fatal("job logs should only allow GET")
	}
	deleted := s
	deleted.DeleteRepositories = true
	requestHistoryJobs(t, newHistoryJobsAPI(t, deleted), http.MethodGet, path, "", http.StatusNotFound)
	s.History = nil
	requestHistoryJobs(t, newHistoryJobsAPI(t, s), http.MethodGet, path, "", http.StatusNotFound)
}

func TestHistoryJobLogRedirectAndQuota(t *testing.T) {
	const origin = "https://127.0.0.1:8443"
	s := Scenario{Name: "job-log-storage", Seed: 42, Repositories: 2,
		History:   &History{Days: 2, RunsPerDay: 32, AsOf: "2026-12-10T00:00:00Z", ArtifactRetentionDays: 1},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 2, Window: "1h"}}
	run := historyAttemptLogRun(t, s, "success", 0, 30)
	path := historyJobLogPath(repositoryName(0), run.ID)
	direct := requestHistoryJobs(t, newHistoryJobsAPI(t, s), http.MethodGet, path, "", http.StatusOK)
	api, storage, err := NewAPIHandlerWithArtifactRedirects(s, 1, origin)
	if err != nil {
		t.Fatal(err)
	}
	redirect := requestHistoryJobs(t, api, http.MethodGet, path, "*", http.StatusFound)
	destination := redirect.Header().Get("Location")
	if destination != fmt.Sprintf("%s/synthetic-job-logs/%s/%d.txt", origin, repositoryName(0), run.ID) ||
		redirect.Body.Len() != 0 || redirect.Header().Get("Cache-Control") != "no-store" || redirect.Header().Get("ETag") != "" {
		t.Fatalf("invalid job log redirect: %v", redirect.Header())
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
	log := getStorage(destination, "", http.StatusOK)
	etag := direct.Header().Get("ETag")
	if log.Header().Get("ETag") != etag || log.Header().Get("Content-Type") != direct.Header().Get("Content-Type") || !bytes.Equal(log.Body.Bytes(), direct.Body.Bytes()) {
		t.Fatal("storage text does not match direct job log")
	}
	if res := getStorage(destination, etag, http.StatusNotModified); res.Body.Len() != 0 || res.Header().Get("ETag") != etag {
		t.Fatal("storage 304 must retain the validator without a body")
	}
	getStorage(strings.Replace(destination, repositoryName(0), repositoryName(1), 1), "*", http.StatusNotFound)
	expired := historyAttemptLogRun(t, s, "success", 32, 64)
	getStorage(fmt.Sprintf("%s/synthetic-job-logs/%s/%d.txt", origin, repositoryName(0), expired.ID), "*", http.StatusGone)
	if stats := api.Stats(); stats.Metered != 3 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryJobLogTimingDistribution(t *testing.T) {
	const repos, runs = 4, 1000
	s := Scenario{Name: "job-log-timing", Seed: 42, Repositories: repos,
		History: &History{Days: 1, RunsPerDay: runs, AsOf: "2026-12-10T00:00:00Z"}}
	api := newHistoryJobsAPI(t, s)
	var delays, sizes []int
	for repo := range repos {
		for offset := range runs {
			run := s.HistoricalRun(repo, offset)
			path := historyJobLogPath(repositoryName(repo), run.ID)
			if run.Conclusion == nil || *run.Conclusion == "skipped" {
				requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusNotFound)
				continue
			}
			res := requestHistoryJobs(t, api, http.MethodGet, path, "", http.StatusOK)
			_, delay, _ := historyStepLogClocks(t, res.Body.String())
			delays = append(delays, delay)
			sizes = append(sizes, res.Body.Len())
			if strings.Contains(res.Body.String(), "##[error]") != (*run.Conclusion == "failure") {
				t.Fatal("job error annotation disagrees with parent run conclusion")
			}
		}
	}
	if len(delays) < 2000 {
		t.Fatalf("only %d eligible job logs", len(delays))
	}
	quantiles := func(values []int) (q [5]int) {
		slices.Sort(values)
		for i, p := range [...]int{5, 25, 50, 75, 95} {
			q[i] = values[(len(values)-1)*p/100]
		}
		return q
	}
	q := quantiles(delays)
	t.Logf("job logs n=%d checkpoint ms p5/p25/p50/p75/p95=%v; bytes=%v", len(delays), q, quantiles(sizes))
	for i, target := range [...]int{114, 128, 150, 162, 185} {
		if math.Abs(float64(q[i]-target)) > .15*float64(target) {
			t.Errorf("checkpoint quantile %d = %d ms; want %d ms within 15%%", i, q[i], target)
		}
	}
}
