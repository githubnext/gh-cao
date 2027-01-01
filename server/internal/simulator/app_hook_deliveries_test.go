package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

type appHookRow struct {
	ID             int64     `json:"id"`
	GUID           string    `json:"guid"`
	DeliveredAt    time.Time `json:"delivered_at"`
	Redelivery     bool      `json:"redelivery"`
	Duration       float64   `json:"duration"`
	Status         string    `json:"status"`
	StatusCode     int       `json:"status_code"`
	Event          string    `json:"event"`
	Action         string    `json:"action"`
	InstallationID *int64    `json:"installation_id"`
	RepositoryID   *int64    `json:"repository_id"`
}

func appHookRead(t *testing.T, api *API, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func appHookAPI(t *testing.T, scenario Scenario) *API {
	t.Helper()
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

var appHookAuth = map[string]string{"Authorization": "Bearer app-jwt"}

func appHookRows(t *testing.T, res *httptest.ResponseRecorder) []appHookRow {
	t.Helper()
	if res.Code != http.StatusOK {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	var rows []appHookRow
	if err := json.Unmarshal(res.Body.Bytes(), &rows); err != nil {
		t.Fatalf("not an array: %s (%v)", res.Body, err)
	}
	return rows
}

// appHookWalk follows rel="next" links with the given page size until the log
// ends, returning every row.
func appHookWalk(t *testing.T, api *API, query string) []appHookRow {
	t.Helper()
	var all []appHookRow
	target := "/app/hook/deliveries?" + query
	for pages := 0; target != ""; pages++ {
		if pages > 10_000 {
			t.Fatal("pagination does not terminate")
		}
		res := appHookRead(t, api, http.MethodGet, target, appHookAuth)
		all = append(all, appHookRows(t, res)...)
		target = ""
		if link := res.Header().Get("Link"); link != "" {
			if !strings.HasSuffix(link, `>; rel="next"`) || !strings.HasPrefix(link, "<http://") {
				t.Fatalf("unexpected Link: %q", link)
			}
			next, err := url.Parse(strings.TrimSuffix(strings.TrimPrefix(link, "<"), `>; rel="next"`))
			if err != nil {
				t.Fatal(err)
			}
			target = next.RequestURI()
		}
	}
	return all
}

func TestAppHookDeliveriesMirrorScenarioWebhooks(t *testing.T) {
	scenario := Scenario{
		Name: "hook-deliveries", Seed: 11, Repositories: 205, EventsPerRepository: 1, IssueEventsPerRepository: 5,
		CreateRepositories: true, RemoveRepositories: true, ArchiveRepositories: true, RenameRepositories: true,
		DropEvery: 50,
	}
	generated, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if got := scenario.webhookDeliveryTotal(); got != len(generated) {
		t.Fatalf("delivery total %d, Generate emitted %d", got, len(generated))
	}
	rows := appHookWalk(t, appHookAPI(t, scenario), "per_page=100")
	if len(rows) != len(generated) {
		t.Fatalf("log has %d rows, want %d", len(rows), len(generated))
	}
	for i, row := range rows {
		want := generated[len(generated)-1-i]
		var payload struct {
			Action string `json:"action"`
		}
		if err := json.Unmarshal(want.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if row.GUID != want.ID || row.Event != want.Event || row.Action != payload.Action {
			t.Fatalf("row %d is %s/%s/%s, want %s/%s/%s", i, row.GUID, row.Event, row.Action, want.ID, want.Event, payload.Action)
		}
		if i > 0 && (row.ID >= rows[i-1].ID || !row.DeliveredAt.Before(rows[i-1].DeliveredAt.Add(time.Nanosecond))) {
			t.Fatalf("row %d is not strictly older than row %d", i, i-1)
		}
		failed := want.Event == "workflow_run" && (want.Sequence+1)%50 == 0
		if failed != (row.StatusCode == http.StatusServiceUnavailable) || (!failed && (row.StatusCode != http.StatusAccepted || row.Status != "Accepted")) {
			t.Fatalf("row %d status %d %q (dropped workflow %v)", i, row.StatusCode, row.Status, failed)
		}
		if row.Redelivery || row.Duration <= 0 {
			t.Fatalf("row %d: %+v", i, row)
		}
		if (want.Event == "installation") != (row.InstallationID == nil) || (want.Event == "installation_repositories") != (row.RepositoryID == nil && want.Event != "installation") {
			t.Fatalf("row %d: installation/repository identity %+v for %s", i, row, want.Event)
		}
	}
}

func TestAppHookDeliveriesPagination(t *testing.T) {
	scenario := Scenario{Name: "hook-page", Seed: 3, Repositories: 40, EventsPerRepository: 2}
	api := appHookAPI(t, scenario)
	total := scenario.webhookDeliveryTotal()

	first := appHookRead(t, api, http.MethodGet, "/app/hook/deliveries", appHookAuth)
	if got := len(appHookRows(t, first)); got != appHookDeliveriesPageSize {
		t.Fatalf("default page has %d rows", got)
	}
	if link := first.Header().Get("Link"); !containsAll(link, `rel="next"`, "cursor=v1_", "/app/hook/deliveries") || strings.Contains(link, `rel="prev"`) {
		t.Fatalf("first page link: %q", link)
	}
	// A link must preserve other parameters and the API path prefix.
	prefixed := appHookRead(t, api, http.MethodGet, "/api/v3/app/hook/deliveries?per_page=5&redelivery=false", appHookAuth)
	if link := prefixed.Header().Get("Link"); !containsAll(link, "/api/v3/app/hook/deliveries", "per_page=5", "redelivery=false") {
		t.Fatalf("prefixed link: %q", link)
	}

	for _, size := range []string{"1", "7", "100"} {
		rows := appHookWalk(t, api, "per_page="+size)
		if len(rows) != total {
			t.Fatalf("per_page=%s walked %d rows, want %d", size, len(rows), total)
		}
		seen := map[int64]bool{}
		for _, row := range rows {
			if seen[row.ID] {
				t.Fatalf("per_page=%s repeated delivery %d", size, row.ID)
			}
			seen[row.ID] = true
		}
		if !sort.SliceIsSorted(rows, func(i, j int) bool { return rows[i].ID > rows[j].ID }) {
			t.Fatal("rows are not newest first")
		}
	}

	// The final page has no next link; a cursor past the oldest row is empty.
	last := appHookRead(t, api, http.MethodGet, "/app/hook/deliveries?per_page=100&cursor=v1_1", appHookAuth)
	if rows := appHookRows(t, last); len(rows) != 0 || last.Body.String() != "[]" || last.Header().Get("Link") != "" {
		t.Fatalf("cursor past the log: %s %q", last.Body, last.Header().Get("Link"))
	}
}

func TestAppHookDeliveriesRetentionBoundsTheLog(t *testing.T) {
	scenario := Scenario{Name: "hook-retention", Seed: 5, Repositories: 3000, EventsPerRepository: 2}
	if scenario.webhookDeliveryTotal() <= appHookDeliveryRetention {
		t.Fatal("scenario must exceed retention")
	}
	rows := appHookWalk(t, appHookAPI(t, scenario), "per_page=100")
	if len(rows) != appHookDeliveryRetention {
		t.Fatalf("retained %d deliveries, want %d", len(rows), appHookDeliveryRetention)
	}
	generated, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].GUID != generated[len(generated)-1].ID || rows[len(rows)-1].GUID != generated[len(generated)-appHookDeliveryRetention].ID {
		t.Fatal("retained window is not the newest deliveries")
	}
}

func TestAppHookDeliveriesErrorsAndConditionalReads(t *testing.T) {
	api := appHookAPI(t, Scenario{Name: "hook-errors", Seed: 9, Repositories: 3, EventsPerRepository: 1})
	res := appHookRead(t, api, http.MethodGet, "/app/hook/deliveries", nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("no bearer: %d", res.Code)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		res = appHookRead(t, api, method, "/app/hook/deliveries", appHookAuth)
		if res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
			t.Fatalf("%s: %d allow=%q", method, res.Code, res.Header().Get("Allow"))
		}
	}
	for _, query := range []string{"per_page=0", "per_page=101", "per_page=x", "cursor=1", "cursor=v1_", "cursor=v1_-4", "cursor=v2_9", "redelivery=maybe"} {
		if res = appHookRead(t, api, http.MethodGet, "/app/hook/deliveries?"+query, appHookAuth); res.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", query, res.Code, res.Body)
		}
	}
	for _, path := range []string{"/app/hook/deliveries/123", "/app/hook/deliveries/123/attempts"} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			if res = appHookRead(t, api, method, path, appHookAuth); res.Code != http.StatusNotFound {
				t.Fatalf("%s %s: %d", method, path, res.Code)
			}
		}
	}
	if res = appHookRead(t, api, http.MethodGet, "/app/hook/deliveries?redelivery=true", appHookAuth); res.Code != http.StatusOK {
		t.Fatalf("redelivery=true: %d", res.Code)
	}

	first := appHookRead(t, api, http.MethodGet, "/app/hook/deliveries", appHookAuth)
	tag := first.Header().Get("ETag")
	if tag == "" {
		t.Fatal("missing ETag")
	}
	cond := appHookRead(t, api, http.MethodGet, "/app/hook/deliveries", map[string]string{"Authorization": "Bearer app-jwt", "If-None-Match": tag})
	if cond.Code != http.StatusNotModified || cond.Body.Len() != 0 {
		t.Fatalf("conditional read: %d %q", cond.Code, cond.Body)
	}
}

func TestAppHookDeliveriesDeterministicPerSeed(t *testing.T) {
	scenario := Scenario{Name: "hook-seed", Seed: 21, Repositories: 30, EventsPerRepository: 3}
	body := func(seed int64) string {
		s := scenario
		s.Seed = seed
		return appHookRead(t, appHookAPI(t, s), http.MethodGet, "/app/hook/deliveries?per_page=100", appHookAuth).Body.String()
	}
	if first, second := body(21), body(21); first != second {
		t.Fatal("same seed produced different logs")
	}
	if body(21) == body(22) {
		t.Fatal("different seeds produced the same log")
	}
	// Rows are keyed by generation index, so a page read is independent of the
	// page size used to reach it.
	api := appHookAPI(t, scenario)
	if one, many := appHookWalk(t, api, "per_page=1"), appHookWalk(t, api, "per_page=100"); !reflect.DeepEqual(one, many) {
		t.Fatal("page size changed row values")
	}
}

func TestAppHookDeliveriesUseScenarioMiddleware(t *testing.T) {
	api := appHookAPI(t, Scenario{Name: "hook-faults", Repositories: 1,
		API:       []APIWindow{{From: "0s", To: "1m", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 1, Window: "1m"}, // App JWT reads are not charged to it.
	})
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusOK, http.StatusServiceUnavailable, http.StatusOK} {
		if res := appHookRead(t, api, http.MethodGet, "/app/hook/deliveries", appHookAuth); res.Code != want {
			t.Fatalf("read %d: got %d, want %d", i+1, res.Code, want)
		}
	}
}

// TestAppHookDeliveriesMatchFixtureQuantiles checks the large-sample quantiles
// of the generated arrival gaps and response times against the documented
// fixture parameters (exponential gap with a mean of 18 s; log-normal response
// time with a median of 0.45 s and sigma 0.55).
func TestAppHookDeliveriesMatchFixtureQuantiles(t *testing.T) {
	scenario := Scenario{Name: "hook-quantiles", Seed: 17, Repositories: 3000, EventsPerRepository: 1}
	rows := appHookWalk(t, appHookAPI(t, scenario), "per_page=100")
	if len(rows) != appHookDeliveryRetention {
		t.Fatalf("got %d rows", len(rows))
	}
	durations := make([]float64, 0, len(rows))
	gaps := make([]float64, 0, len(rows))
	for i, row := range rows {
		if row.StatusCode == http.StatusAccepted {
			durations = append(durations, row.Duration)
		}
		if i > 0 {
			gaps = append(gaps, rows[i-1].DeliveredAt.Sub(row.DeliveredAt).Seconds())
		}
	}
	quantile := func(values []float64, q float64) float64 {
		sort.Float64s(values)
		return values[int(q*float64(len(values)-1))]
	}
	z95 := 1.6449
	for _, check := range []struct {
		name      string
		got, want float64
	}{
		{"duration p50", quantile(durations, 0.5), appHookDurationMedianSeconds},
		{"duration p95", quantile(durations, 0.95), appHookDurationMedianSeconds * math.Exp(appHookDurationSigma*z95)},
		{"gap p50", quantile(gaps, 0.5), appHookArrivalMeanSeconds * math.Ln2},
		{"gap p95", quantile(gaps, 0.95), -appHookArrivalMeanSeconds * math.Log(0.05)},
	} {
		if math.Abs(check.got-check.want)/check.want > 0.15 {
			t.Errorf("%s = %.3f, want %.3f within 15%%", check.name, check.got, check.want)
		}
	}
}
