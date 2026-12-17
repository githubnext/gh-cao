package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

const repositoryRunsPath = "/repos/simulator/repo-00001/actions/runs"

func requestRepositoryRuns(t *testing.T, api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("If-None-Match", etag)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, response.Code, want, response.Body)
	}
	return response
}

func TestHistoryRepositoryRunsMatchWorkflowAndDetail(t *testing.T) {
	scenario := Scenario{Name: "repository-runs", Seed: 42, Repositories: 2,
		History: &History{Days: 1, RunsPerDay: 24, AsOf: "2026-10-01T12:00:00Z", RerunWithUsageID: 1}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		return requestRepositoryRuns(t, api, http.MethodGet, path, "", http.StatusOK)
	}
	const workflow = "/repos/simulator/repo-00001/actions/workflows/1/runs"
	newest := scenario.HistoricalRun(0, 0)
	second := scenario.HistoricalRun(0, 1)
	window := second.CreatedAt.Format(time.RFC3339) + ".." + newest.CreatedAt.Format(time.RFC3339)
	filter := url.Values{"created": {window}, "head_sha": {historyCommitSHA("00001")}, "per_page": {"1"}}
	query := "?" + filter.Encode()
	path := "/api/v3" + repositoryRunsPath + query
	first := get(path)
	etag := first.Header().Get("ETag")
	if byWorkflow := get(workflow + query); etag == "" || etag != byWorkflow.Header().Get("ETag") || !bytes.Equal(first.Body.Bytes(), byWorkflow.Body.Bytes()) {
		t.Fatal("repository and workflow views of the same page must share bytes and ETag")
	}
	if first.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatal("repository run list must be charged to core quota")
	}

	var page struct {
		Total int               `json:"total_count"`
		Runs  []json.RawMessage `json:"workflow_runs"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil || page.Total != 2 || len(page.Runs) != 1 {
		t.Fatalf("expected one row from a two-run window, got %s (%v)", first.Body, err)
	}
	if detail := get(repositoryRunsPath + "/1"); !bytes.Equal(page.Runs[0], detail.Body.Bytes()) {
		t.Fatal("newest row must equal latest attempt detail")
	}
	var row struct {
		ID       int64     `json:"id"`
		Attempt  int       `json:"run_attempt"`
		Workflow int       `json:"workflow_id"`
		Name     string    `json:"name"`
		Title    string    `json:"display_title"`
		Branch   string    `json:"head_branch"`
		Created  time.Time `json:"created_at"`
		Started  time.Time `json:"run_started_at"`
		Updated  time.Time `json:"updated_at"`
	}
	if err := json.Unmarshal(page.Runs[0], &row); err != nil || row.ID != 1 || row.Attempt != 2 || row.Workflow != historyWorkflowID ||
		row.Name == "" || row.Title == "" || row.Branch != historyDefaultBranch ||
		!row.Created.Equal(newest.CreatedAt) || !row.Started.After(row.Created) || !row.Updated.After(row.Started) {
		t.Fatalf("repository list lost Actions workflow metadata or rerun clocks: %+v (%v)", row, err)
	}

	link := first.Header().Get("Link")
	target, _, ok := strings.Cut(strings.TrimPrefix(link, "<"), `>; rel="next"`)
	next, err := url.Parse(target)
	filter.Set("page", "2")
	if err != nil || !ok || next.Path != "/api/v3"+repositoryRunsPath || next.Query().Encode() != filter.Encode() {
		t.Fatalf("invalid next link: %q (%v)", link, err)
	}
	last := get(next.RequestURI())
	if err := json.Unmarshal(last.Body.Bytes(), &page); err != nil || page.Total != 2 || len(page.Runs) != 1 || last.Header().Get("Link") != "" || last.Header().Get("ETag") == etag {
		t.Fatalf("invalid final page: %s (%v)", last.Body, err)
	}
	if detail := get(repositoryRunsPath + "/2/attempts/1"); !bytes.Equal(page.Runs[0], detail.Body.Bytes()) {
		t.Fatal("second row must equal exact attempt detail")
	}
	reset, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	cached := requestRepositoryRuns(t, reset, http.MethodGet, path, "W/"+etag, http.StatusNotModified)
	if cached.Body.Len() != 0 || cached.Header().Get("Link") != link || cached.Header().Get("ETag") != etag {
		t.Fatal("conditional GET after restart did not preserve page metadata without a body")
	}
	other := get(strings.Replace(repositoryRunsPath+query, "repo-00001", "repo-00002", 1))
	if other.Body.String() != `{"total_count":0,"workflow_runs":[]}` {
		t.Fatal("revision filter must not match across repositories")
	}
}

func TestRepositoryRunsScopeAndQuota(t *testing.T) {
	scenario := Scenario{Name: "repository-runs-quota", Repositories: 1,
		RenameRepositories: true, RateLimit: &APIRateLimit{Limit: 7, Window: "1h"},
		API: []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 6, FailureRate: 0.00001}}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	path := strings.Replace(repositoryRunsPath, "repo-00001", "repo-00001-renamed", 1)
	requestRepositoryRuns(t, api, http.MethodGet, repositoryRunsPath, "", http.StatusNotFound)
	requestRepositoryRuns(t, api, http.MethodGet, strings.Replace(repositoryRunsPath, "repo-00001", "repo-00002", 1), "", http.StatusNotFound)
	if r := requestRepositoryRuns(t, api, http.MethodPost, path, "", http.StatusMethodNotAllowed); r.Header().Get("Allow") != http.MethodGet {
		t.Fatal("known route did not advertise its supported method")
	}
	requestRepositoryRuns(t, api, http.MethodGet, path+"?per_page=101", "", http.StatusBadRequest)
	requestRepositoryRuns(t, api, http.MethodGet, path+"?status=failure", "", http.StatusBadRequest)
	requestRepositoryRuns(t, api, http.MethodGet, path, "", http.StatusServiceUnavailable)
	if r := requestRepositoryRuns(t, api, http.MethodGet, path, "", http.StatusOK); r.Body.String() != `{"total_count":0,"workflow_runs":[]}` || r.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("repository without history must have an empty metered list: %s %v", r.Body, r.Header())
	}
	requestRepositoryRuns(t, api, http.MethodGet, path, "", http.StatusForbidden)
	if stats := api.Stats(); stats.Metered != 8 || stats.RateLimited != 1 {
		t.Fatalf("unexpected quota counters: %+v", stats)
	}
}

func TestHistoryRepositoryRunClockQuantiles(t *testing.T) {
	const perPage, pages = 100, 80
	scenario := Scenario{Name: "repository-run-clock-distribution", Seed: 42, Repositories: 1,
		History: &History{Days: 10, RunsPerDay: perPage * pages / 10, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var wire, projected []int64
	for p := range pages {
		response := requestRepositoryRuns(t, api, http.MethodGet, fmt.Sprintf("%s?per_page=%d&page=%d", repositoryRunsPath, perPage, p+1), "", http.StatusOK)
		var page struct {
			Runs []struct {
				ID         int64     `json:"id"`
				Conclusion string    `json:"conclusion"`
				Started    time.Time `json:"run_started_at"`
				Updated    time.Time `json:"updated_at"`
			} `json:"workflow_runs"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || len(page.Runs) != perPage {
			t.Fatalf("invalid page %d: got %d runs (%v)", p+1, len(page.Runs), err)
		}
		for i, row := range page.Runs {
			if row.Conclusion != "success" {
				continue
			}
			run := scenario.HistoricalRun(0, p*perPage+i)
			if row.ID != run.ID {
				t.Fatalf("row %d does not match projected run %d", row.ID, run.ID)
			}
			projected = append(projected, historyRunUpdatedAt(run, scenario.Seed).Sub(run.startedAt()).Milliseconds())
			if !row.Started.IsZero() && !row.Updated.IsZero() {
				wire = append(wire, row.Updated.Sub(row.Started).Milliseconds())
			}
		}
	}
	quantiles := func(values []int64) []int64 {
		if len(values) == 0 {
			return nil
		}
		slices.Sort(values)
		var result []int64
		for _, p := range []int{5, 25, 50, 75, 95} {
			result = append(result, values[(p*len(values)+99)/100-1])
		}
		return result
	}
	got, want := quantiles(wire), quantiles(projected)
	t.Logf("Successful elapsed milliseconds, p5/p25/p50/p75/p95: repo list n=%d %v; existing generator n=%d %v", len(wire), got, len(projected), want)
	if len(projected) < 3500 || len(wire) != len(projected) || !slices.Equal(got, want) {
		t.Fatal("repository listing does not preserve the seeded Actions elapsed distribution")
	}
}
