package simulator

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestGenerateIsDeterministicAndScalesToTwentyThousandRepositories(t *testing.T) {
	scenario := Scenario{
		Name:                "scale",
		Repositories:        20_000,
		EventsPerRepository: 1,
		Seed:                42,
		Distribution:        "uniform",
	}
	first, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	second, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 20_201 || len(second) != len(first) {
		t.Fatalf("generated %d and %d deliveries, want 20,201 each", len(first), len(second))
	}
	for i := range first {
		if first[i].ID != second[i].ID || first[i].Event != second[i].Event ||
			string(first[i].Payload) != string(second[i].Payload) {
			t.Fatalf("delivery %d changed between runs", i)
		}
	}
}

func TestGenerateIncludesInstallationChangesAndDistribution(t *testing.T) {
	scenario := Scenario{
		Name:                "changes",
		Repositories:        4,
		EventsPerRepository: 4,
		Seed:                7,
		Distribution:        "synchronized",
		OutOfOrder:          true,
		RemoveRepositories:  true,
	}
	deliveries, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if deliveries[0].Event != "installation" || deliveries[1].Event != "installation_repositories" ||
		deliveries[len(deliveries)-1].Event != "installation_repositories" {
		t.Fatalf("unexpected installation event order: %#v", deliveries)
	}
	var repositorySet map[string]any
	if err := json.Unmarshal(deliveries[len(deliveries)-1].Payload, &repositorySet); err != nil {
		t.Fatal(err)
	}
	if repositorySet["action"] != "removed" {
		t.Fatalf("repository removal event has action %v", repositorySet["action"])
	}
	var firstWorkflowTimestamp string
	lastSequence := -1
	seenOutOfOrder := false
	for _, delivery := range deliveries {
		if delivery.Event != "workflow_run" {
			continue
		}
		var payload struct {
			WorkflowRun struct {
				CreatedAt string `json:"created_at"`
			} `json:"workflow_run"`
		}
		if err := json.Unmarshal(delivery.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if firstWorkflowTimestamp == "" {
			firstWorkflowTimestamp = payload.WorkflowRun.CreatedAt
		} else if firstWorkflowTimestamp != payload.WorkflowRun.CreatedAt {
			t.Fatalf("synchronized event timestamps differ: %s and %s", firstWorkflowTimestamp, payload.WorkflowRun.CreatedAt)
		}
		if delivery.Sequence < lastSequence {
			seenOutOfOrder = true
		}
		lastSequence = delivery.Sequence
	}
	if !seenOutOfOrder {
		t.Fatal("out_of_order scenario did not alter delivery order")
	}
}

func TestGenerateIssueLifecycleDeliveries(t *testing.T) {
	scenario := Scenario{Name: "issues", Repositories: 2, EventsPerRepository: 1, IssueEventsPerRepository: 4, Seed: 7}
	deliveries, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}

	var actions []string
	for _, delivery := range deliveries {
		if delivery.Event != "issues" {
			continue
		}
		var payload struct {
			Action string `json:"action"`
			Issue  struct {
				Number   int     `json:"number"`
				State    string  `json:"state"`
				ClosedAt *string `json:"closed_at"`
			} `json:"issue"`
			Repository struct {
				FullName string `json:"full_name"`
			} `json:"repository"`
		}
		if err := json.Unmarshal(delivery.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Issue.Number != 1 || payload.Repository.FullName == "" {
			t.Fatalf("invalid issue delivery: %#v", payload)
		}
		if payload.Action == "closed" && (payload.Issue.State != "closed" || payload.Issue.ClosedAt == nil) {
			t.Fatalf("closed issue has no closed status: %#v", payload.Issue)
		}
		if payload.Action == "reopened" && (payload.Issue.State != "open" || payload.Issue.ClosedAt != nil) {
			t.Fatalf("reopened issue retains closed status: %#v", payload.Issue)
		}
		actions = append(actions, payload.Action)
	}
	want := []string{"opened", "closed", "reopened", "edited", "opened", "closed", "reopened", "edited"}
	if len(actions) != len(want) {
		t.Fatalf("got %d issue deliveries, want %d", len(actions), len(want))
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("action %d = %s, want %s", i, actions[i], want[i])
		}
	}
	if _, err := LoadScenario([]byte(`{"name":"too-many","repositories":2,"events_per_repository":500000,"issue_events_per_repository":1}`)); err == nil {
		t.Fatal("accepted a combined event count over the limit")
	}
}

func TestGenerateRepositoryLifecycleDeliveries(t *testing.T) {
	scenario := Scenario{Name: "repository-lifecycle", Repositories: 1,
		CreateRepositories: true, ArchiveRepositories: true, UnarchiveRepositories: true, DeleteRepositories: true}
	deliveries, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, delivery := range deliveries {
		if delivery.Event != "repository" {
			continue
		}
		var payload struct {
			Action     string `json:"action"`
			Repository struct {
				ID       int64  `json:"id"`
				FullName string `json:"full_name"`
			} `json:"repository"`
		}
		if err := json.Unmarshal(delivery.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Repository.ID != 1 || payload.Repository.FullName != "simulator/repo-00001" {
			t.Fatalf("invalid repository delivery: %+v", payload)
		}
		actions = append(actions, payload.Action)
	}
	want := []string{"created", "archived", "unarchived", "deleted"}
	if len(actions) != len(want) {
		t.Fatalf("actions = %v, want %v", actions, want)
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("actions = %v, want %v", actions, want)
		}
	}
	if _, err := LoadScenario([]byte(`{"name":"invalid","repositories":1,"unarchive_repositories":true}`)); err == nil {
		t.Fatal("unarchive without archive was accepted")
	}
	scenario.Repositories = 150
	deliveries, err = scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	created := 0
	for _, delivery := range deliveries {
		if delivery.Event == "repository" && delivery.Bootstrap {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("multi-page installation emitted %d created deliveries, want one", created)
	}
}

func TestDeliverIssueLifecycleInOrder(t *testing.T) {
	const secret = "simulator-secret"
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		payload, err := io.ReadAll(request.Body)
		if err != nil {
			t.Error(err)
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write(payload)
		if request.Header.Get("X-Hub-Signature-256") != "sha256="+hex.EncodeToString(mac.Sum(nil)) {
			t.Error("invalid issue webhook signature")
		}
		if request.Header.Get("X-GitHub-Event") == "issues" {
			var body struct {
				Action string `json:"action"`
			}
			if err := json.Unmarshal(payload, &body); err != nil {
				t.Error(err)
			}
			actions = append(actions, body.Action)
		}
		writer.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	scenario := Scenario{Name: "issue-delivery", Repositories: 1, IssueEventsPerRepository: 4}
	result, err := scenario.Deliver(context.Background(), server.Client(), server.URL, secret, 4)
	if err != nil {
		t.Fatal(err)
	}
	if result.Attempts != 7 || result.Failed != 0 {
		t.Fatalf("unexpected delivery result: %#v", result)
	}
	if got := len(actions); got != 4 {
		t.Fatalf("issue actions = %v", actions)
	}
	for i, want := range []string{"opened", "closed", "reopened", "edited"} {
		if actions[i] != want {
			t.Fatalf("issue action %d = %s, want %s", i, actions[i], want)
		}
	}
}

func TestLoadScenarioRejectsUnknownFieldsAndOverlappingWindows(t *testing.T) {
	for _, input := range []string{
		`{"name":"x","repositories":1,"unknown":true}`,
		`{"name":"x","repositories":1,"api":[{"from":"0s","to":"2s","mode":"healthy"},{"from":"1s","to":"3s","mode":"healthy"}]}`,
		`{"name":"x","repositories":50001}`,
	} {
		if _, err := LoadScenario([]byte(input)); err == nil {
			t.Fatalf("accepted invalid scenario: %s", input)
		}
	}
}

func TestFiveHourOutageScenarioFixture(t *testing.T) {
	content, err := os.ReadFile("../../testdata/ingestion-scenarios/five-hour-outage.json")
	if err != nil {
		t.Fatal(err)
	}
	scenario, err := LoadScenario(content)
	if err != nil {
		t.Fatal(err)
	}
	if scenario.Repositories != 10000 || scenario.API[0].Mode != "unavailable" ||
		scenario.API[1].Mode != "intermittent" || scenario.ReplayCount != 100 {
		t.Fatalf("unexpected outage scenario: %#v", scenario)
	}
}

func TestDeliverSignsWebhooksAndAppliesDuplicateDropAndReplayRules(t *testing.T) {
	const secret = "simulator-secret"
	var mu sync.Mutex
	deliveries := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		payload, err := io.ReadAll(request.Body)
		if err != nil {
			t.Error(err)
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write(payload)
		if got, want := request.Header.Get("X-Hub-Signature-256"), "sha256="+hex.EncodeToString(mac.Sum(nil)); got != want {
			t.Errorf("signature = %q, want %q", got, want)
		}
		if request.Header.Get("X-GitHub-Delivery") == "" {
			t.Error("delivery ID is missing")
		}
		mu.Lock()
		deliveries[request.Header.Get("X-GitHub-Delivery")]++
		mu.Unlock()
		writer.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	scenario := Scenario{
		Name:                "duplicates",
		Repositories:        4,
		EventsPerRepository: 4,
		Seed:                12,
		Distribution:        "uniform",
		DuplicateEvery:      2,
		DropEvery:           4,
		ReplayCount:         2,
	}
	result, err := scenario.Deliver(context.Background(), server.Client(), server.URL, secret, 4)
	if err != nil {
		t.Fatal(err)
	}
	if result.Dropped != 4 || result.Duplicates != 6 || result.Replayed != 2 ||
		result.Attempts != 1+1+4+12-4+4+2 {
		t.Fatalf("unexpected delivery result: %#v", result)
	}
	duplicateCount := 0
	for _, count := range deliveries {
		if count > 1 {
			duplicateCount++
		}
	}
	if duplicateCount < 2 {
		t.Fatalf("only %d deliveries were repeated", duplicateCount)
	}
}

func TestFakeGitHubAPIModes(t *testing.T) {
	tests := []struct {
		mode string
		want int
	}{
		{mode: "healthy", want: http.StatusOK},
		{mode: "rate-limited", want: http.StatusTooManyRequests},
		{mode: "secondary-rate-limit", want: http.StatusForbidden},
		{mode: "internal-error", want: http.StatusInternalServerError},
		{mode: "bad-gateway", want: http.StatusBadGateway},
		{mode: "service-unavailable", want: http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		t.Run(test.mode, func(t *testing.T) {
			scenario := Scenario{
				Name:         test.mode,
				Repositories: 1,
				API: []APIWindow{{
					From: "0s", To: "1m", Mode: test.mode, RateLimitRemaining: 17,
					RateLimitResetAfter: 30,
				}},
			}
			handler, err := NewAPIHandler(scenario, 1)
			if err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(handler)
			defer server.Close()
			request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+"/repos/simulator/repo-00001", nil)
			if err != nil {
				t.Fatal(err)
			}
			response, err := server.Client().Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				_ = response.Body.Close()
			}()
			if response.StatusCode != test.want {
				t.Fatalf("status = %d, want %d", response.StatusCode, test.want)
			}
			if test.mode == "healthy" && response.Header.Get("X-RateLimit-Remaining") != "17" {
				t.Fatalf("healthy response remaining = %q, want configured value 17",
					response.Header.Get("X-RateLimit-Remaining"))
			}
			if test.mode == "rate-limited" {
				if response.Header.Get("Retry-After") != "30" || response.Header.Get("X-RateLimit-Remaining") != "0" {
					t.Fatalf("missing rate-limit headers: %#v", response.Header)
				}
			}
			if test.mode == "secondary-rate-limit" {
				if response.Header.Get("Retry-After") != "30" || response.Header.Get("X-RateLimit-Remaining") != "17" {
					t.Fatalf("secondary limit must signal Retry-After and keep primary headroom: %#v", response.Header)
				}
			}
		})
	}
}

func TestFakeGitHubAPITimesOutOnClientCancellation(t *testing.T) {
	handler, err := NewAPIHandler(Scenario{
		Name: "timeout", Repositories: 1,
		API: []APIWindow{{From: "0s", To: "1m", Mode: "timeout"}},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/rate_limit", nil)
	response, err := server.Client().Do(request)
	if response != nil {
		defer func() {
			_ = response.Body.Close()
		}()
	}
	if err == nil {
		t.Fatal("expected the simulated request to time out")
	}
}

func TestFakeGitHubAPIInterruptedConnectionAndLatency(t *testing.T) {
	for _, test := range []struct {
		name   string
		window APIWindow
	}{
		{name: "connection", window: APIWindow{From: "0s", To: "1m", Mode: "connection-failure"}},
		{name: "latency", window: APIWindow{From: "0s", To: "1m", Mode: "latency", Latency: "50ms"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, err := NewAPIHandler(Scenario{Name: test.name, Repositories: 1, API: []APIWindow{test.window}}, 1)
			if err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(handler)
			defer server.Close()
			started := time.Now()
			request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+"/rate_limit", nil)
			if err != nil {
				t.Fatal(err)
			}
			response, err := server.Client().Do(request)
			if test.name == "connection" {
				if err == nil {
					_ = response.Body.Close()
					t.Fatal("expected simulated connection failure")
				}
				if response != nil {
					_ = response.Body.Close()
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
			if elapsed := time.Since(started); elapsed < 40*time.Millisecond {
				t.Fatalf("latency mode returned after %s", elapsed)
			}
		})
	}
}

func TestGeneratedWebhookBodyStaysWithinServerLimit(t *testing.T) {
	scenario := Scenario{Name: "bounded", Repositories: 100, EventsPerRepository: 1}
	deliveries, err := scenario.Generate()
	if err != nil {
		t.Fatal(err)
	}
	for _, delivery := range deliveries {
		if len(delivery.Payload) > 1<<20 || len(delivery.ID) != 36 {
			t.Fatalf("unexpected delivery size or ID: bytes=%d id=%q", len(delivery.Payload), delivery.ID)
		}
	}
}

func TestFakeGitHubAPIEnforcesPrimaryRateLimit(t *testing.T) {
	api, err := NewAPIHandler(Scenario{
		Name: "primary-limit", Repositories: 1,
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api)
	defer server.Close()
	type reply struct {
		StatusCode int
		Header     http.Header
	}
	get := func(path string) reply {
		t.Helper()
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := server.Client().Do(request)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
		return reply{StatusCode: response.StatusCode, Header: response.Header}
	}
	for want := 2; want >= 0; want-- {
		response := get("/repos/simulator/repo-00001")
		if response.StatusCode != http.StatusOK {
			t.Fatalf("metered request status = %d, want 200", response.StatusCode)
		}
		if got := response.Header.Get("X-RateLimit-Remaining"); got != strconv.Itoa(want) {
			t.Fatalf("remaining = %q, want %d", got, want)
		}
		if response.Header.Get("X-RateLimit-Limit") != "3" {
			t.Fatalf("limit header = %q, want 3", response.Header.Get("X-RateLimit-Limit"))
		}
	}
	if response := get("/rate_limit"); response.StatusCode != http.StatusOK ||
		response.Header.Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("rate-limit inspection must be free and report exhaustion: %d %#v", response.StatusCode, response.Header)
	}
	exhausted := get("/repos/simulator/repo-00001/git/ref/heads/memory/example")
	if exhausted.StatusCode != http.StatusForbidden || exhausted.Header.Get("X-RateLimit-Remaining") != "0" ||
		exhausted.Header.Get("X-RateLimit-Reset") == "" {
		t.Fatalf("exhausted request = %d %#v, want primary 403", exhausted.StatusCode, exhausted.Header)
	}
	if response := get("/api/v3/rate_limit"); response.StatusCode != http.StatusOK {
		t.Fatalf("enterprise-prefixed request status = %d, want 200", response.StatusCode)
	}
	stats := api.Stats()
	if stats.Requests != 6 || stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("stats = %#v", stats)
	}
}

func TestFakeGitHubAPIPrimaryRateLimitResetsEachWindow(t *testing.T) {
	api, err := NewAPIHandler(Scenario{
		Name: "primary-reset", Repositories: 1,
		RateLimit: &APIRateLimit{Limit: 1, Window: "1h"},
	}, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	now := api.limiter.started
	if _, ok := api.limiter.take(now); !ok {
		t.Fatal("first request in a window must be allowed")
	}
	if _, ok := api.limiter.take(now); ok {
		t.Fatal("second request in a one-request window must be rejected")
	}
	later := now.Add(time.Duration(float64(time.Hour) / 1_000_000))
	if headers, ok := api.limiter.take(later); !ok || headers.remaining != 0 {
		t.Fatalf("next window must allow one request: ok=%t headers=%#v", ok, headers)
	}
}

func TestFakeGitHubAPIRejectsInvalidRateLimit(t *testing.T) {
	for _, limit := range []APIRateLimit{{Limit: 0, Window: "1s"}, {Limit: 1, Window: "0s"}, {Limit: 1, Window: "soon"}} {
		if _, err := NewAPIHandler(Scenario{Name: "invalid", Repositories: 1, RateLimit: &limit}, 1); err == nil {
			t.Fatalf("rate limit %#v must be rejected", limit)
		}
	}
}
