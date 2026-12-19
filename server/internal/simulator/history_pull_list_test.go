package simulator

import (
	"bytes"
	"cmp"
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

const historyPullListPath = "/repos/simulator/repo-00001/pulls"

func requestHistoryPullList(t *testing.T, api *API, method, path, etag string, want int) *httptest.ResponseRecorder {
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

type historyPullListRow struct {
	Number    int64     `json:"number"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func decodeHistoryPullPage(t *testing.T, res *httptest.ResponseRecorder) []json.RawMessage {
	t.Helper()
	var rows []json.RawMessage
	if err := json.Unmarshal(res.Body.Bytes(), &rows); err != nil || rows == nil {
		t.Fatalf("expected a pull request array: %s (%v)", res.Body, err)
	}
	return rows
}

func decodeHistoryPullRow(t *testing.T, body []byte) historyPullListRow {
	t.Helper()
	var row historyPullListRow
	if err := json.Unmarshal(body, &row); err != nil || row.Number <= 0 || row.CreatedAt.IsZero() {
		t.Fatalf("invalid pull request row: %s (%v)", body, err)
	}
	return row
}

func TestHistoryPullListPreservesPublicationPopulation(t *testing.T) {
	const repositories, runs = 12, 1000
	scenario := Scenario{Name: "pull-list", Seed: 17, Repositories: repositories, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: runs / 2, AsOf: "2026-12-17T00:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		return requestHistoryPullList(t, api, http.MethodGet, path, "", http.StatusOK)
	}
	var exact, listed []int64
	var successes int
	for repo := range repositories {
		path := "/api/v3/repos/" + scenario.historyRepositoryName(repo+1) + "/pulls"
		detail := make(map[int64][]byte)
		created := make(map[int64]time.Time)
		var ordered []historyPullListRow
		for offset := range runs {
			run := scenario.HistoricalRun(repo, offset)
			if run.Conclusion != nil && *run.Conclusion == "success" {
				successes++
			}
			if historySafeOutputKind(run, scenario.Seed) != "create_pull_request" {
				continue
			}
			body := get(fmt.Sprintf("%s/%d", path, run.ID)).Body.Bytes()
			row := decodeHistoryPullRow(t, body)
			detail[row.Number], created[row.Number] = body, run.CreatedAt
			ordered = append(ordered, row)
			exact = append(exact, row.CreatedAt.Sub(run.CreatedAt).Milliseconds())
		}
		slices.SortFunc(ordered, func(a, b historyPullListRow) int {
			if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
				return c
			}
			return cmp.Compare(a.Number, b.Number)
		})
		position := 0
		query := url.Values{"state": {"all"}, "sort": {"created"}, "per_page": {"17"}}
		for page := 1; ; page++ {
			pagePath := path + "?" + query.Encode()
			res := get(pagePath)
			rows := decodeHistoryPullPage(t, res)
			if len(rows) != min(17, len(ordered)-position) {
				t.Fatalf("page %d has %d rows with %d publications remaining", page, len(rows), len(ordered)-position)
			}
			for _, body := range rows {
				row := decodeHistoryPullRow(t, body)
				if row.Number != ordered[position].Number || !bytes.Equal(body, detail[row.Number]) {
					t.Fatalf("publication %d is out of order or differs from exact detail", row.Number)
				}
				listed = append(listed, row.CreatedAt.Sub(created[row.Number]).Milliseconds())
				position++
			}
			if repo == 0 && page == 1 {
				tag := res.Header().Get("ETag")
				fresh, err := NewAPIHandler(scenario, 1)
				if err != nil {
					t.Fatal(err)
				}
				replay := requestHistoryPullList(t, fresh, http.MethodGet, pagePath, "", http.StatusOK)
				cached := requestHistoryPullList(t, fresh, http.MethodGet, pagePath, `"other", W/`+tag, http.StatusNotModified)
				if tag == "" || replay.Header().Get("ETag") != tag || !bytes.Equal(replay.Body.Bytes(), res.Body.Bytes()) ||
					cached.Body.Len() != 0 || cached.Header().Get("ETag") != tag || cached.Header().Get("Link") != res.Header().Get("Link") {
					t.Fatal("fixed seed must retain response bytes, ETag and pagination across handlers")
				}
			}
			link := res.Header().Get("Link")
			if position == len(ordered) {
				if link != "" {
					t.Fatal("final page advertises a successor")
				}
				break
			}
			query.Set("page", fmt.Sprint(page+1))
			if target, ok := strings.CutSuffix(strings.TrimPrefix(link, "<"), `>; rel="next"`); !ok ||
				target != "http://example.com"+path+"?"+query.Encode() {
				t.Fatalf("next link lost path or query: %q", link)
			}
		}
		if repo == 0 {
			if len(ordered) <= 30 {
				t.Fatal("fixture does not exercise default pagination")
			}
			first := decodeHistoryPullPage(t, get(path))
			probe := decodeHistoryPullPage(t, get(path+"?per_page=1"))
			oldest := decodeHistoryPullPage(t, get(path+"?state=all&sort=updated&per_page=1"))
			leastRecent := slices.MinFunc(ordered, func(a, b historyPullListRow) int {
				return cmp.Or(a.UpdatedAt.Compare(b.UpdatedAt), cmp.Compare(a.Number, b.Number))
			})
			if len(first) != 30 || len(probe) != 1 || !bytes.Equal(first[0], probe[0]) ||
				len(oldest) != 1 || !bytes.Equal(oldest[0], detail[leastRecent.Number]) {
				t.Fatal("wrong page size, permission probe, or updated-sort default direction")
			}
			res := get(path + "?page=999&per_page=1")
			if res.Body.String() != "[]" || res.Header().Get("Link") != "" {
				t.Fatalf("expected an empty final page: %s", res.Body)
			}
		}
	}
	slices.Sort(exact)
	slices.Sort(listed)
	if !slices.Equal(exact, listed) || len(exact) < 400 {
		t.Fatal("listing must preserve the exact stochastic publication-delay distribution")
	}
	var delay, count [5]int64
	for i, p := range [...]int{5, 25, 50, 75, 95} {
		delay[i] = listed[(len(listed)-1)*p/100]
		if (successes-1)*p/100 >= successes-len(listed) {
			count[i] = 1
		}
	}
	t.Logf("%d runs, %d successful attempts, %d publications; count p5/p25/p50/p75/p95: %v; delay ms: %v (detail and list)",
		repositories*runs, successes, len(listed), count, delay)
}

func TestHistoryPullListScopeAndQuota(t *testing.T) {
	scenario := Scenario{Name: "pull-list-quota", Repositories: 2, DeleteRepositories: true,
		RateLimit: &APIRateLimit{Limit: 7, Window: "1h"},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 6, FailureRate: 0.00001}}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	path := "/repos/simulator/repo-00002/pulls"
	requestHistoryPullList(t, api, http.MethodGet, historyPullListPath, "*", http.StatusNotFound)
	requestHistoryPullList(t, api, http.MethodGet, "/repos/simulator/repo-00003/pulls", "", http.StatusNotFound)
	res := requestHistoryPullList(t, api, http.MethodPost, path, "", http.StatusMethodNotAllowed)
	if res.Header().Get("Allow") != http.MethodGet {
		t.Fatal("list did not advertise its supported method")
	}
	requestHistoryPullList(t, api, http.MethodGet, path+"?per_page=101", "", http.StatusBadRequest)
	requestHistoryPullList(t, api, http.MethodGet, path+"?head=simulator:unknown", "", http.StatusBadRequest)
	requestHistoryPullList(t, api, http.MethodGet, path, "", http.StatusServiceUnavailable)
	res = requestHistoryPullList(t, api, http.MethodGet, path+"?per_page=1", "", http.StatusOK)
	if res.Body.String() != "[]" || res.Header().Get("X-RateLimit-Resource") != "core" || res.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("repository without history must have an empty metered list: %s %v", res.Body, res.Header())
	}
	requestHistoryPullList(t, api, http.MethodGet, path, "", http.StatusForbidden)
	if stats := api.Stats(); stats != (APIStats{Requests: 8, Metered: 8, RateLimited: 1}) {
		t.Fatalf("unexpected pull-list quota counters: %+v", stats)
	}
}
