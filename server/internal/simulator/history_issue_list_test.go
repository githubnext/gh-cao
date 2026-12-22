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

const historyIssuesPath = "/repos/simulator/repo-00001/issues"

func requestHistoryIssues(t *testing.T, api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("If-None-Match", etag)
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	if res.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, want, res.Body)
	}
	return res
}

type issueListRow struct {
	Number    int64     `json:"number"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func readHistoryIssueList(t *testing.T, res *httptest.ResponseRecorder) []json.RawMessage {
	t.Helper()
	var rows []json.RawMessage
	if err := json.Unmarshal(res.Body.Bytes(), &rows); err != nil || rows == nil {
		t.Fatalf("expected an array of issues: %s (%v)", res.Body, err)
	}
	return rows
}

func readIssueListRow(t *testing.T, body []byte) issueListRow {
	t.Helper()
	var row issueListRow
	if err := json.Unmarshal(body, &row); err != nil || row.Number <= 0 || row.CreatedAt.IsZero() {
		t.Fatalf("invalid issue listing row: %s (%v)", body, err)
	}
	return row
}

func historyIssueNext(t *testing.T, res *httptest.ResponseRecorder) *url.URL {
	t.Helper()
	link := res.Header().Get("Link")
	target, _, ok := strings.Cut(strings.TrimPrefix(link, "<"), `>; rel="next"`)
	next, err := url.Parse(target)
	if !ok || err != nil {
		t.Fatalf("invalid next link: %q (%v)", link, err)
	}
	return next
}

func TestHistoryIssueListPaginationAndOrder(t *testing.T) {
	scenario := Scenario{Name: "issue-list", Seed: 17, Repositories: 1, RenameRepositories: true,
		History: &History{Days: 1, RunsPerDay: 900, AsOf: "2026-12-01T00:00:00Z", RerunWithUsageID: 30}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/v3" + strings.Replace(historyIssuesPath, "repo-00001", "repo-00001-renamed", 1)
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		return requestHistoryIssues(t, api, http.MethodGet, path, "", http.StatusOK)
	}
	want := make(map[int64]json.RawMessage)
	var rows []issueListRow
	for offset := range scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, offset)
		if historySafeOutputKind(run, scenario.Seed) == "create_issue" {
			body := get(fmt.Sprintf("%s/%d", path, run.ID)).Body.Bytes()
			row := readIssueListRow(t, body)
			rows = append(rows, row)
			want[run.ID] = body
		}
	}
	if len(rows) <= 30 {
		t.Fatal("fixture does not exercise multiple pages")
	}
	got := readHistoryIssueList(t, get(path))
	if len(got) != 30 || !bytes.Equal(got[0], readHistoryIssueList(t, get(path+"?per_page=1"))[0]) {
		t.Fatal("incorrect default page size or permission probe response")
	}
	for _, direction := range []string{"asc", "desc"} {
		slices.SortFunc(rows, func(a, b issueListRow) int {
			order := a.UpdatedAt.Compare(b.UpdatedAt)
			if order == 0 {
				return int(a.Number - b.Number)
			}
			if direction == "desc" {
				return -order
			}
			return order
		})
		query := url.Values{"state": {"all"}, "sort": {"updated"}, "direction": {direction}, "per_page": {"17"}}
		position := 0
		for page := 1; ; page++ {
			pagePath := path + "?" + query.Encode()
			res := get(pagePath)
			for _, row := range readHistoryIssueList(t, res) {
				if position >= len(rows) || !bytes.Equal(row, want[rows[position].Number]) {
					t.Fatalf("%s page %d: wrong object or order at %d: %s", direction, page, position, row)
				}
				position++
			}
			if position == len(rows) {
				if res.Header().Get("Link") != "" {
					t.Fatal("final page advertises a successor")
				}
				break
			}
			next := historyIssueNext(t, res)
			query.Set("page", fmt.Sprint(page+1))
			if next.Path != path || next.Query().Encode() != query.Encode() {
				t.Fatalf("next link lost path or query: %s", next)
			}
			if page == 1 {
				fresh, err := NewAPIHandler(scenario, 1)
				if err != nil {
					t.Fatal(err)
				}
				tag := res.Header().Get("ETag")
				cached := requestHistoryIssues(t, fresh, http.MethodGet, pagePath, "W/"+tag, http.StatusNotModified)
				if tag == "" || cached.Body.Len() != 0 || cached.Header().Get("ETag") != tag || cached.Header().Get("Link") != res.Header().Get("Link") {
					t.Fatal("fixed seed must retain pagination metadata and ETag across handlers")
				}
			}
		}
	}
	res := get(path + "?page=999&per_page=1")
	if res.Body.String() != "[]" || res.Header().Get("Link") != "" {
		t.Fatalf("expected an empty final page: %s", res.Body)
	}
}

func TestHistoryIssueListScopeAndQuota(t *testing.T) {
	scenario := Scenario{Name: "issue-list-quota", Repositories: 2, RemoveRepositories: true,
		RateLimit: &APIRateLimit{Limit: 7, Window: "1h"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 6, FailureRate: 0.00001}}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	path := strings.Replace(historyIssuesPath, "repo-00001", "repo-00002", 1)
	requestHistoryIssues(t, api, http.MethodGet, historyIssuesPath, "*", http.StatusNotFound)
	requestHistoryIssues(t, api, http.MethodGet, strings.Replace(path, "repo-00002", "repo-00003", 1), "", http.StatusNotFound)
	res := requestHistoryIssues(t, api, http.MethodPost, path, "", http.StatusMethodNotAllowed)
	if res.Header().Get("Allow") != http.MethodGet {
		t.Fatal("list did not advertise its supported method")
	}
	requestHistoryIssues(t, api, http.MethodGet, path+"?per_page=101", "", http.StatusBadRequest)
	requestHistoryIssues(t, api, http.MethodGet, path+"?labels=unsupported", "", http.StatusBadRequest)
	requestHistoryIssues(t, api, http.MethodGet, path, "", http.StatusServiceUnavailable)
	res = requestHistoryIssues(t, api, http.MethodGet, path+"?per_page=1", "", http.StatusOK)
	if res.Body.String() != "[]" || res.Header().Get("X-RateLimit-Resource") != "core" || res.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("repository without history must have an empty metered list: %s %v", res.Body, res.Header())
	}
	requestHistoryIssues(t, api, http.MethodGet, path, "", http.StatusForbidden)
	if stats := api.Stats(); stats != (APIStats{Requests: 8, Metered: 8, RateLimited: 1}) {
		t.Fatalf("unexpected issue-list quota counters: %+v", stats)
	}
}

func TestHistoryIssueListPreservesPublicationDistribution(t *testing.T) {
	const repositories, runs = 8, 1000
	scenario := Scenario{Name: "issue-list-distribution", Seed: 42, Repositories: repositories,
		History: &History{Days: 10, RunsPerDay: runs / 10, AsOf: "2026-12-01T00:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var exact, listed []int64
	var successes int
	for i := range repositories {
		path := "/repos/" + repositoryName(i) + "/issues"
		expected := make(map[int64]time.Time)
		for offset := range runs {
			run := scenario.HistoricalRun(i, offset)
			if run.Conclusion != nil && *run.Conclusion == "success" {
				successes++
			}
			if historySafeOutputKind(run, scenario.Seed) != "create_issue" {
				continue
			}
			res := requestHistoryIssues(t, api, http.MethodGet, fmt.Sprintf("%s/%d", path, run.ID), "", http.StatusOK)
			delay := readIssueListRow(t, res.Body.Bytes()).CreatedAt.Sub(run.CreatedAt)
			if delay < 0 || delay > historyCompletionLag {
				t.Fatalf("issue draw lies outside the pagination lookahead: %s", delay)
			}
			exact = append(exact, delay.Milliseconds())
			expected[run.ID] = run.CreatedAt
		}
		for next := path + "?state=all&per_page=100"; next != ""; {
			res := requestHistoryIssues(t, api, http.MethodGet, next, "", http.StatusOK)
			for _, body := range readHistoryIssueList(t, res) {
				row := readIssueListRow(t, body)
				created, ok := expected[row.Number]
				if !ok {
					t.Fatalf("unexpected, duplicate, or cross-repository issue %d", row.Number)
				}
				listed = append(listed, row.CreatedAt.Sub(created).Milliseconds())
				delete(expected, row.Number)
			}
			next = ""
			if res.Header().Get("Link") != "" {
				next = historyIssueNext(t, res).RequestURI()
			}
		}
		if len(expected) != 0 {
			t.Fatalf("listing omitted %d existing issues", len(expected))
		}
	}
	quantiles := func(xs []int64) [5]int64 {
		slices.Sort(xs)
		var values [5]int64
		for i, p := range [...]int{5, 25, 50, 75, 95} {
			values[i] = xs[(len(xs)-1)*p/100]
		}
		return values
	}
	if len(listed) < 900 || len(listed) != len(exact) {
		t.Fatalf("publication sample too small or unequal: list %d, detail %d", len(listed), len(exact))
	}
	before, after := quantiles(exact), quantiles(listed)
	t.Logf("Successful attempts: %d; published issues: %d; publication delay ms p5/p25/p50/p75/p95: detail %v; list %v", successes, len(listed), before, after)
	if before != after {
		t.Fatalf("listing changed existing issue delay quantiles: %v vs %v", before, after)
	}
	// Retain the calibrated timing target of 44 matched issue deliveries (28 from
	// December 7–9 and 16 from December 21–22, 2026 UTC); never use this to fit
	// their publication rate. Delivery follows the safe_outputs job and so the
	// run elapsed tail; the upper quantiles are allowed to run longer.
	for i, target := range [...]struct{ want, tolerance int64 }{{367_000, 15}, {430_000, 15}, {462_000, 15}, {498_000, 25}, {549_000, 35}} {
		if after[i]*100 < target.want*(100-target.tolerance) || after[i]*100 > target.want*(100+target.tolerance) {
			t.Errorf("publication-delay quantile %d ms is beyond %d%% of %d ms", after[i], target.tolerance, target.want)
		}
	}
}
