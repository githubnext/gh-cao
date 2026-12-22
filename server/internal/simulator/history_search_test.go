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

type historySearchPage struct {
	TotalCount        int  `json:"total_count"`
	IncompleteResults bool `json:"incomplete_results"`
	Items             []struct {
		Number      int64          `json:"number"`
		State       string         `json:"state"`
		Title       string         `json:"title"`
		CreatedAt   time.Time      `json:"created_at"`
		UpdatedAt   time.Time      `json:"updated_at"`
		PullRequest map[string]any `json:"pull_request"`
	} `json:"items"`
}

func historySearchScenario() Scenario {
	return Scenario{Name: "search", Seed: 29, Repositories: 3,
		History: &History{Days: 12, RunsPerDay: 600, AsOf: "2026-12-17T00:00:00Z"}}
}

// searchDirect bypasses the quota so a test can issue many requests.
func searchDirect(t *testing.T, scenario Scenario, query url.Values, want int) (*httptest.ResponseRecorder, historySearchPage) {
	t.Helper()
	scenario.defaults()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/search/issues?"+query.Encode(), nil)
	response := httptest.NewRecorder()
	scenario.serveHistorySearchIssues(response, request)
	if response.Code != want {
		t.Fatalf("search %v: got %d, want %d: %.300s", query, response.Code, want, response.Body)
	}
	var page historySearchPage
	if want == http.StatusOK {
		if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || page.Items == nil || page.IncompleteResults {
			t.Fatalf("invalid search page: %s (%v)", response.Body, err)
		}
	}
	return response, page
}

func TestHistorySearchMatchesPublicationPopulation(t *testing.T) {
	scenario := historySearchScenario()
	repository := scenario.historyRepositoryName(1)
	var issues, pulls, closedIssues, merged int
	for offset := range scenario.History.Days * scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, offset)
		kind := historySafeOutputKind(run, scenario.Seed)
		disposition := scenario.historySafeOutputDisposition(run, kind, historySafeOutputTime(repository, run, scenario.Seed, kind))
		switch kind {
		case "create_issue":
			issues++
			if disposition != nil {
				closedIssues++
			}
		case "create_pull_request":
			pulls++
			if disposition != nil {
				merged++
			}
		}
	}
	if issues < 50 || pulls < 50 || closedIssues == 0 || merged == 0 {
		t.Fatalf("scenario lacks a useful population: %d issues (%d closed), %d pulls (%d merged)", issues, closedIssues, pulls, merged)
	}
	for _, test := range []struct {
		q    string
		want int
	}{
		{"repo:" + repository, issues + pulls},
		{"repo:" + repository + " is:issue", issues},
		{"repo:" + repository + " is:pr", pulls},
		{"repo:" + repository + " type:pr is:merged", merged},
		{"repo:" + repository + " is:pr is:unmerged", pulls - merged},
		{"repo:" + repository + " is:issue is:closed", closedIssues},
		{"repo:" + repository + " is:issue state:open", issues - closedIssues},
		{"repo:" + repository + " is:issue is:pr", 0},
		{"repo:" + repository + " is:pr synthetic", pulls},
		{"repo:" + repository + ` is:pr "synthetic pull request" in:title`, pulls},
		{"repo:" + repository + " is:pr synthetic in:body", 0},
		{"repo:" + repository + " is:pr author:app/dependabot", 0},
		{"repo:" + repository + " created:>=2999-01-01", 0},
	} {
		_, page := searchDirect(t, scenario, url.Values{"q": {test.q}, "per_page": {"1"}}, http.StatusOK)
		if page.TotalCount != test.want {
			t.Errorf("%q: total_count %d, want %d", test.q, page.TotalCount, test.want)
		}
	}
	_, all := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository}, "per_page": {"100"}}, http.StatusOK)
	if all.TotalCount != issues+pulls || len(all.Items) != 100 {
		t.Fatalf("first page has %d of %d", len(all.Items), all.TotalCount)
	}
	for _, item := range all.Items {
		if (item.Title == "Synthetic pull request") != (item.PullRequest != nil) {
			t.Fatalf("item %d: title %q and pull_request %v disagree", item.Number, item.Title, item.PullRequest)
		}
	}
}

func TestHistorySearchSortPaginationAndWindows(t *testing.T) {
	scenario := historySearchScenario()
	repository := scenario.historyRepositoryName(1)
	collect := func(extra url.Values, size int) ([]int64, historySearchPage) {
		var numbers []int64
		var first historySearchPage
		for page := 1; page <= 10; page++ {
			values := url.Values{"q": {"repo:" + repository}, "per_page": {fmt.Sprint(size)}, "page": {fmt.Sprint(page)}}
			for key, value := range extra {
				values[key] = value
			}
			_, result := searchDirect(t, scenario, values, http.StatusOK)
			if page == 1 {
				first = result
			}
			for _, item := range result.Items {
				numbers = append(numbers, item.Number)
			}
			if len(result.Items) < size {
				break
			}
		}
		return numbers, first
	}
	descending, first := collect(url.Values{}, 100)
	if len(descending) != min(first.TotalCount, historySearchMaxResults) {
		t.Fatalf("paged %d results; total_count %d is capped at %d", len(descending), first.TotalCount, historySearchMaxResults)
	}
	if first.TotalCount <= historySearchMaxResults {
		t.Fatalf("scenario should exceed the search cap, has %d", first.TotalCount)
	}
	for i := 1; i < len(first.Items); i++ {
		if first.Items[i].CreatedAt.After(first.Items[i-1].CreatedAt) {
			t.Fatal("default order must be newest first")
		}
	}
	if len(slices.Compact(slices.Sorted(slices.Values(descending)))) != len(descending) {
		t.Fatal("pages repeated a result")
	}
	oneAtATime, _ := collect(url.Values{}, 30)
	if !slices.Equal(oneAtATime, descending[:len(oneAtATime)]) {
		t.Fatal("page size changes result order")
	}
	_, ascending := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository}, "order": {"asc"}, "per_page": {"100"}}, http.StatusOK)
	for i := 1; i < len(ascending.Items); i++ {
		if ascending.Items[i].CreatedAt.Before(ascending.Items[i-1].CreatedAt) {
			t.Fatal("order=asc must be oldest first")
		}
	}
	_, updated := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository}, "sort": {"updated"}, "per_page": {"100"}}, http.StatusOK)
	for i := 1; i < len(updated.Items); i++ {
		if updated.Items[i].UpdatedAt.After(updated.Items[i-1].UpdatedAt) {
			t.Fatal("sort=updated must order by update time")
		}
	}
	// A created window matches exactly the results published within it, for
	// both date and instant forms.
	cut := ascending.Items[len(ascending.Items)/2].CreatedAt.UTC()
	day := cut.Format(time.DateOnly)
	for _, q := range []string{
		fmt.Sprintf("created:%s..%s", day, day), "created:" + day,
		fmt.Sprintf("created:>=%sT00:00:00Z created:<%sT00:00:00Z", day, cut.AddDate(0, 0, 1).Format(time.DateOnly)),
	} {
		_, window := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository + " " + q}, "per_page": {"100"}}, http.StatusOK)
		if window.TotalCount == 0 || window.TotalCount >= first.TotalCount {
			t.Fatalf("%q: window total %d of %d", q, window.TotalCount, first.TotalCount)
		}
		for _, item := range window.Items {
			if item.CreatedAt.UTC().Format(time.DateOnly) != day {
				t.Fatalf("%q returned a result created %s", q, item.CreatedAt)
			}
		}
	}
	_, after := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository + " created:>" + day}}, http.StatusOK)
	_, onOrBefore := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository + " created:<=" + day}}, http.StatusOK)
	if after.TotalCount+onOrBefore.TotalCount != first.TotalCount {
		t.Fatalf("complementary windows %d + %d != %d", after.TotalCount, onOrBefore.TotalCount, first.TotalCount)
	}
}

func TestHistorySearchItemsAgreeWithExactObjects(t *testing.T) {
	scenario := historySearchScenario()
	repository := scenario.historyRepositoryName(1)
	_, page := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository}, "per_page": {"100"}}, http.StatusOK)
	api, err := NewAPIHandler(scenario, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	var checked int
	for _, item := range page.Items {
		category := "issues"
		if item.PullRequest != nil {
			category = "pulls"
		}
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("/repos/%s/%s/%d", repository, category, item.Number), nil)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		var exact struct {
			State     string    `json:"state"`
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
		}
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &exact) != nil ||
			exact.State != item.State || !exact.CreatedAt.Equal(item.CreatedAt) || !exact.UpdatedAt.Equal(item.UpdatedAt) {
			t.Fatalf("search item %d disagrees with %s detail: %d %s", item.Number, category, response.Code, response.Body)
		}
		checked++
	}
	if checked != 100 {
		t.Fatalf("checked %d items", checked)
	}
}

func TestHistorySearchRejectsUnsupportedQueries(t *testing.T) {
	scenario := historySearchScenario()
	repository := scenario.historyRepositoryName(1)
	for name, values := range map[string]url.Values{
		"missing q":              {},
		"blank q":                {"q": {"  "}},
		"no repository":          {"q": {"is:issue"}},
		"two repositories":       {"q": {"repo:" + repository + " repo:" + scenario.historyRepositoryName(2)}},
		"unknown repository":     {"q": {"repo:github/gh-aw"}},
		"label":                  {"q": {"repo:" + repository + " label:bug"}},
		"negation":               {"q": {"repo:" + repository + " -is:pr"}},
		"unbalanced quote":       {"q": {"repo:" + repository + ` "open`}},
		"bad date":               {"q": {"repo:" + repository + " created:yesterday"}},
		"bad is":                 {"q": {"repo:" + repository + " is:draft"}},
		"bad sort":               {"q": {"repo:" + repository}, "sort": {"comments"}},
		"bad order":              {"q": {"repo:" + repository}, "order": {"up"}},
		"unknown parameter":      {"q": {"repo:" + repository}, "advanced_search": {"true"}},
		"beyond the first 1000":  {"q": {"repo:" + repository}, "page": {"11"}, "per_page": {"100"}},
		"beyond with small page": {"q": {"repo:" + repository}, "page": {"35"}},
	} {
		response, _ := searchDirect(t, scenario, values, http.StatusUnprocessableEntity)
		var body struct {
			Message string `json:"message"`
			Errors  []struct{ Resource, Field, Code string }
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Message != "Validation Failed" ||
			len(body.Errors) != 1 || body.Errors[0].Resource != "Search" || body.Errors[0].Code == "" {
			t.Errorf("%s: invalid GitHub validation error %s", name, response.Body)
		}
	}
	for _, size := range []string{"0", "101", "x"} {
		searchDirect(t, scenario, url.Values{"q": {"repo:" + repository}, "per_page": {size}}, http.StatusBadRequest)
	}
	removed := scenario
	removed.RemoveRepositories = true
	searchDirect(t, removed, url.Values{"q": {"repo:" + repository}}, http.StatusUnprocessableEntity)
	searchDirect(t, removed, url.Values{"q": {"repo:" + scenario.historyRepositoryName(2)}}, http.StatusOK)
	scenario.History = nil
	_, empty := searchDirect(t, scenario, url.Values{"q": {"repo:" + repository}}, http.StatusOK)
	if empty.TotalCount != 0 {
		t.Fatal("a scenario without history has no publications")
	}
}

func TestHistorySearchRoutingQuotaAndRevalidation(t *testing.T) {
	scenario := historySearchScenario()
	repository := scenario.historyRepositoryName(1)
	path := "/search/issues?" + url.Values{"q": {"repo:" + repository + " is:pr"}, "per_page": {"5"}}.Encode()
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(handler *API, method, target, etag string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), method, target, nil)
		if etag != "" {
			request.Header.Set("If-None-Match", etag)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	first := get(api, http.MethodGet, path, "")
	if first.Code != http.StatusOK || first.Header().Get("X-RateLimit-Resource") != "search" || first.Header().Get("X-RateLimit-Limit") != "30" ||
		first.Header().Get("ETag") == "" || !strings.Contains(first.Header().Get("Link"), `rel="next"`) {
		t.Fatalf("unexpected first response %d %v: %s", first.Code, first.Header(), first.Body)
	}
	tag := first.Header().Get("ETag")
	fresh, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	replay := get(fresh, http.MethodGet, path, "")
	cached := get(fresh, http.MethodGet, path, tag)
	if !bytes.Equal(replay.Body.Bytes(), first.Body.Bytes()) || cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatal("a fixed seed must keep response bytes and revalidate with the ETag")
	}
	if post := get(fresh, http.MethodPost, path, ""); post.Code != http.StatusMethodNotAllowed || post.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("POST returned %d", post.Code)
	}
	// Search has its own 30 requests per minute budget; core quota is separate.
	var limited int
	for range 40 {
		if get(fresh, http.MethodGet, path, "").Code == http.StatusForbidden {
			limited++
		}
	}
	if limited == 0 {
		t.Fatal("search exceeded its 30 request budget without a rate-limit response")
	}
}
