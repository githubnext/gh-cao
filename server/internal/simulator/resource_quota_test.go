package simulator

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"
)

type quotaReply struct {
	status int
	header http.Header
	body   []byte
}

func quotaGet(t *testing.T, server *httptest.Server, method, path string) quotaReply {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, _ := io.ReadAll(response.Body)
	return quotaReply{status: response.StatusCode, header: response.Header, body: body}
}

type quotaEntry struct {
	Limit, Remaining, Used int
	Reset                  int64
}

func rateLimitResourcesOf(t *testing.T, reply quotaReply) (map[string]quotaEntry, quotaEntry) {
	t.Helper()
	var body struct {
		Resources map[string]quotaEntry `json:"resources"`
		Rate      quotaEntry            `json:"rate"`
	}
	if err := json.Unmarshal(reply.body, &body); err != nil {
		t.Fatalf("decode /rate_limit: %v", err)
	}
	return body.Resources, body.Rate
}

func TestRateLimitListsEveryObservedResource(t *testing.T) {
	api, err := NewAPIHandler(Scenario{Name: "quota", Repositories: 1, RateLimit: &APIRateLimit{Limit: 7, Window: "1h"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api)
	defer server.Close()
	reply := quotaGet(t, server, http.MethodGet, "/rate_limit")
	resources, rate := rateLimitResourcesOf(t, reply)
	if reply.status != http.StatusOK || len(resources) != len(rateLimitResources) {
		t.Fatalf("status=%d resources=%d, want %d", reply.status, len(resources), len(rateLimitResources))
	}
	if resources["core"] != rate || rate.Limit != 7 {
		t.Fatalf("legacy rate %v must mirror core %v", rate, resources["core"])
	}
	now := time.Now().Unix()
	for _, resource := range rateLimitResources {
		entry, ok := resources[resource.name]
		if !ok || entry.Remaining+entry.Used != entry.Limit {
			t.Fatalf("resource %s = %#v", resource.name, entry)
		}
		if resource.name != "core" && entry.Limit != resource.limit {
			t.Fatalf("%s limit = %d, want %d", resource.name, entry.Limit, resource.limit)
		}
		if until := entry.Reset - now; until < 0 || until > int64(resource.window/time.Second)+2 {
			t.Fatalf("%s resets in %ds, outside its %s window", resource.name, until, resource.window)
		}
		if resource.name != "core" && resource.name != "graphql" && entry.Used != 0 {
			t.Fatalf("idle resource %s reports used=%d", resource.name, entry.Used)
		}
	}
	if resources["graphql"].Used < 9 || resources["graphql"].Used > 562 {
		t.Fatalf("graphql baseline = %d, want within the observed 9-562", resources["graphql"].Used)
	}
}

func TestSearchAndGraphQLAreChargedToTheirOwnBudgets(t *testing.T) {
	api, err := NewAPIHandler(Scenario{Name: "quota", Repositories: 1, RateLimit: &APIRateLimit{Limit: 100, Window: "1h"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api)
	defer server.Close()
	core := quotaGet(t, server, http.MethodGet, "/repos/simulator/repo-00001")
	if core.header.Get("X-RateLimit-Resource") != "core" || core.header.Get("X-RateLimit-Remaining") != "99" {
		t.Fatalf("core headers = %#v", core.header)
	}
	for used := 1; used <= 30; used++ {
		reply := quotaGet(t, server, http.MethodGet, "/search/issues?q=repo:simulator/repo-00001")
		if reply.status != http.StatusNotFound { // search results are not simulated; the budget still applies
			t.Fatalf("search %d status = %d", used, reply.status)
		}
		if reply.header.Get("X-RateLimit-Resource") != "search" || reply.header.Get("X-RateLimit-Limit") != "30" ||
			reply.header.Get("X-RateLimit-Remaining") != strconv.Itoa(30-used) {
			t.Fatalf("search %d headers = %#v", used, reply.header)
		}
	}
	exhausted := quotaGet(t, server, http.MethodGet, "/search/issues?q=x")
	if exhausted.status != http.StatusForbidden || exhausted.header.Get("X-RateLimit-Resource") != "search" ||
		exhausted.header.Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("exhausted search = %d %#v", exhausted.status, exhausted.header)
	}
	if next := quotaGet(t, server, http.MethodGet, "/repos/simulator/repo-00001"); next.status != http.StatusOK ||
		next.header.Get("X-RateLimit-Remaining") != "98" {
		t.Fatalf("core must be unaffected by search exhaustion: %d %#v", next.status, next.header)
	}
	if code := quotaGet(t, server, http.MethodGet, "/search/code?q=x"); code.header.Get("X-RateLimit-Resource") != "code_search" ||
		code.header.Get("X-RateLimit-Limit") != "10" {
		t.Fatalf("code search headers = %#v", code.header)
	}
	resources, _ := rateLimitResourcesOf(t, quotaGet(t, server, http.MethodGet, "/rate_limit"))
	if resources["search"].Used != 30 || resources["search"].Remaining != 0 || resources["code_search"].Used != 1 {
		t.Fatalf("search budgets = %#v / %#v", resources["search"], resources["code_search"])
	}
	before := resources["graphql"].Used
	reply := quotaGet(t, server, http.MethodPost, "/graphql")
	if reply.header.Get("X-RateLimit-Resource") != "graphql" || reply.header.Get("X-RateLimit-Limit") != "10000" ||
		reply.header.Get("X-RateLimit-Used") != strconv.Itoa(before+1) {
		t.Fatalf("graphql headers = %#v (baseline %d)", reply.header, before)
	}
	stats := api.Stats()
	if stats.Metered != 1+30+1+1+1+1 || stats.RateLimited != 1 {
		t.Fatalf("stats = %#v", stats)
	}
}

func TestGraphQLExhaustionIsAnHTTP200RateLimitedError(t *testing.T) {
	api, err := NewAPIHandler(Scenario{Name: "quota", Repositories: 1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	api.resources.limiters["graphql"].limit = 400 // above the maximum baseline of 562
	server := httptest.NewServer(api)
	defer server.Close()
	var reply quotaReply
	for range 600 {
		if reply = quotaGet(t, server, http.MethodPost, "/graphql"); reply.header.Get("X-RateLimit-Remaining") == "0" {
			break
		}
	}
	reply = quotaGet(t, server, http.MethodPost, "/graphql")
	var body struct {
		Errors []struct{ Type string } `json:"errors"`
	}
	if err := json.Unmarshal(reply.body, &body); err != nil || reply.status != http.StatusOK ||
		len(body.Errors) != 1 || body.Errors[0].Type != "RATE_LIMITED" || reply.header.Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("exhausted graphql = %d %s %#v", reply.status, reply.body, reply.header)
	}
}

func TestResourceWindowsRestartEachWindow(t *testing.T) {
	api, err := NewAPIHandler(Scenario{Name: "quota", Repositories: 1}, 1000) // a 60 s window lasts 60 ms
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api)
	defer server.Close()
	for range 30 {
		quotaGet(t, server, http.MethodGet, "/search/issues?q=x")
	}
	if reply := quotaGet(t, server, http.MethodGet, "/search/issues?q=x"); reply.status != http.StatusForbidden {
		t.Fatalf("31st search = %d, want 403", reply.status)
	}
	time.Sleep(150 * time.Millisecond)
	if reply := quotaGet(t, server, http.MethodGet, "/search/issues?q=x"); reply.header.Get("X-RateLimit-Used") != "1" {
		t.Fatalf("search after the window restarted: used=%q", reply.header.Get("X-RateLimit-Used"))
	}
}

func TestGraphQLBaselineIsDeterministicAndMatchesFittedQuantiles(t *testing.T) {
	if first, second := graphqlBaseline(7, 3), graphqlBaseline(7, 3); first != second {
		t.Fatal("baseline must be reproducible for one seed and window")
	}
	differs := false
	for window := range int64(50) {
		differs = differs || graphqlBaseline(7, window) != graphqlBaseline(8, window)
	}
	if !differs {
		t.Fatal("baseline must depend on the scenario seed")
	}
	const samples = 20000
	draws := make([]int, samples)
	for i := range draws {
		draws[i] = graphqlBaseline(int64(i%17+1), int64(i))
	}
	slices.Sort(draws)
	for _, want := range []struct {
		p    float64
		used float64
	}{{0.05, 38}, {0.25, 86}, {0.5, 148}, {0.75, 218}, {0.95, 353}} {
		got := float64(draws[int(want.p*samples)])
		if got < want.used*0.85 || got > want.used*1.15 {
			t.Errorf("p%.0f = %.0f, want %.0f within 15%%", want.p*100, got, want.used)
		}
	}
	if draws[0] < 9 || draws[samples-1] > 562 {
		t.Fatalf("draws escape the observed support: %d..%d", draws[0], draws[samples-1])
	}
}
