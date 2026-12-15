package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collect"
	"github.com/githubnext/gh-cao/server/internal/dashboardstore"
	"github.com/githubnext/gh-cao/server/internal/githubwebhook"
	"github.com/githubnext/gh-cao/server/internal/operational/memory"
	"github.com/githubnext/gh-cao/server/internal/postgresx"
	"github.com/githubnext/gh-cao/server/internal/query"
	"github.com/githubnext/gh-cao/server/internal/redisx"
	"github.com/githubnext/gh-cao/server/internal/simulator"
)

func TestWebhookStatusRuntimeSource(t *testing.T) {
	app := &App{}
	loader := &databaseLoader{app: app}
	source, err := loader.runtimeSource(t.Context(), webhookStatusSourceName, nil)
	if err != nil || source.Metadata["availability"] != "unavailable" || len(source.Rows) != 0 {
		t.Fatalf("unauthorized runtime source exposed counters: %+v, %v", source, err)
	}
	loader.allowCollectionHealth = true
	source, err = loader.runtimeSource(t.Context(), webhookStatusSourceName, nil)
	if err != nil || len(source.Rows) != 1 || source.Rows[0]["received"] != int64(0) ||
		source.Rows[0]["configured"] != false || source.Rows[0]["scope"] != "process" {
		t.Fatalf("runtime source requires storage or lost process status: %+v, %v", source, err)
	}
	if _, exists := source.Rows[0]["last-ping-at"]; exists {
		t.Fatal("runtime source fabricated a ping timestamp")
	}
	loader.app = nil
	if _, err := loader.runtimeSource(t.Context(), webhookStatusSourceName, nil); err == nil {
		t.Fatal("missing webhook provider did not fail closed")
	}
}

type webhookQueryProbe struct {
	dashboardstore.Store
	reads int
}

func (s *webhookQueryProbe) WithReadTransaction(context.Context, func(context.Context, postgresx.NativeReader) error) error {
	s.reads++
	return context.Canceled
}

func TestWebhookStatusQueriesBypassResultCacheTransitively(t *testing.T) {
	for _, name := range []string{webhookStatusSourceName, "derived", "joined", "union"} {
		t.Run(name, func(t *testing.T) {
			cache := &queryCacheClient{}
			database := &webhookQueryProbe{}
			app := &App{database: database, services: redisx.NewStore(cache, "webhook-cache").OperationalServices()}
			app.config.DashboardQueries = []query.Definition{
				{Name: "derived", From: webhookStatusSourceName},
				{Name: "joined", From: "$runs", Joins: []query.Join{{
					Source: "derived", On: []query.JoinKey{{Left: "id", Right: "id"}},
				}}},
				{Name: "union", From: "$runs", Union: []string{"derived"}},
			}
			_, _, err := app.executeQuery(t.Context(), queryRequest{SourceNames: []string{name}}, true)
			if !errors.Is(err, context.Canceled) || database.reads != 1 || cache.reads != 0 || cache.writes != 0 {
				t.Fatalf("live query accessed cached state: database=%d cache reads=%d writes=%d error=%v",
					database.reads, cache.reads, cache.writes, err)
			}
		})
	}
}

func TestWebhookStatusProductionSQLQuery(t *testing.T) {
	database := integrationDatabase(t)
	seedDatabase(t, database, nil)
	app, _ := newWebhookStatusApp(t)
	app.database = database
	for i := 0; i < 2; i++ {
		request, err := simulator.SignedRequest(t.Context(), "http://127.0.0.1/api/github/webhook",
			simulatorWebhookSecret, simulator.Delivery{ID: "sql-ping", Event: "ping", Payload: json.RawMessage(`{}`)})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		app.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusAccepted {
			t.Fatalf("simulator ping returned HTTP %d", response.Code)
		}
		for _, allowed := range []bool{false, true} {
			result, status, err := app.executeQuery(t.Context(), queryRequest{
				Queries:     []query.Definition{{Name: "ingestion-webhook-status", From: webhookStatusSourceName}},
				SourceNames: []string{"ingestion-webhook-status"},
			}, allowed)
			if err != nil || status != http.StatusOK {
				t.Fatalf("production runtime SQL query returned HTTP %d: %v", status, err)
			}
			source := result.Sources["ingestion-webhook-status"]
			if !allowed {
				if len(source.Rows) != 0 || source.Metadata["availability"] != "unavailable" {
					t.Fatal("SQL query exposed unauthorized webhook counters")
				}
				continue
			}
			if len(source.Rows) != 1 || source.Rows[0]["received"] != json.Number(strconv.Itoa(i+1)) ||
				source.Rows[0]["pings"] != json.Number(strconv.Itoa(i+1)) || source.Rows[0]["duplicates"] != json.Number(strconv.Itoa(i)) {
				t.Fatalf("SQL query returned stale or invalid webhook counters: %+v", source)
			}
		}
	}
}

const simulatorWebhookSecret = "simulator-webhook-secret-for-tests"

func newWebhookStatusApp(t *testing.T) (*App, *memory.Store) {
	t.Helper()
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	services := store.OperationalServices()
	queue := collect.Queue{
		Tasks: services.Queue, Admission: services.Admission, Metadata: services.Collection,
		Leases: services.Leases, Deliveries: services.Deliveries, Metrics: services.IngestionMetrics,
	}
	return &App{
		services: services, accessToken: testAccessToken, webhookProviders: webhookProviders{{ID: "github", Secret: simulatorWebhookSecret}},
		reconciler: &Collector{admitter: collect.Admitter{
			Enrollment: collect.Enrollment{Metadata: services.Collection, Leases: services.Leases}, Queue: queue,
		}},
	}, store
}

func readWebhookStatus(t *testing.T, handler http.Handler) webhookStatus {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1/api/v1/ingestion/webhook/status", nil)
	request.Header.Set("Authorization", "Bearer "+testAccessToken)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("webhook status returned HTTP %d, cache-control=%q", response.Code, response.Header().Get("Cache-Control"))
	}
	var status webhookStatus
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Received != status.InFlight+status.Accepted+status.Rejected+status.Failed {
		t.Fatalf("webhook outcomes do not account for received requests: %+v", status)
	}
	return status
}

func TestWebhookRegisteredRouteValidatesSimulatorPing(t *testing.T) {
	app, _ := newWebhookStatusApp(t)
	handler := app.Handler()
	initial := readWebhookStatus(t, handler)
	if !initial.Configured || initial.Scope != "process" || initial.Received != 0 || initial.LastPingAt != "" {
		t.Fatalf("unexpected initial webhook status: %+v", initial)
	}
	delivery := simulator.Delivery{ID: "registration-ping", Event: "ping", Payload: json.RawMessage(`{"zen":"synthetic registration","hook_id":1}`)}
	for _, test := range []struct {
		name, secret string
		mutate       func(*http.Request)
		want         int
	}{
		{"invalid_signature", "incorrect-secret", nil, http.StatusUnauthorized},
		{"tampered_body", simulatorWebhookSecret, func(r *http.Request) {
			r.Body = io.NopCloser(strings.NewReader(`{"hook_id":2}`))
		}, http.StatusUnauthorized},
		{"missing_delivery", simulatorWebhookSecret, func(r *http.Request) {
			r.Header.Del("X-GitHub-Delivery")
		}, http.StatusBadRequest},
		{"oversized_delivery", simulatorWebhookSecret, func(r *http.Request) {
			r.Header.Set("X-GitHub-Delivery", strings.Repeat("a", 513))
		}, http.StatusBadRequest},
		{"invalid_utf8_delivery", simulatorWebhookSecret, func(r *http.Request) {
			r.Header.Set("X-GitHub-Delivery", "relay-\xff")
		}, http.StatusBadRequest},
		{"ambiguous_delivery", simulatorWebhookSecret, func(r *http.Request) {
			r.Header.Add("X-GitHub-Delivery", "another-id")
		}, http.StatusBadRequest},
		{"missing_event", simulatorWebhookSecret, func(r *http.Request) {
			r.Header.Del("X-GitHub-Event")
		}, http.StatusBadRequest},
		{"registration_ping", simulatorWebhookSecret, nil, http.StatusAccepted},
		{"duplicate_ping", simulatorWebhookSecret, nil, http.StatusAccepted},
	} {
		t.Run(test.name, func(t *testing.T) {
			request, err := simulator.SignedRequest(t.Context(), "http://127.0.0.1/api/github/webhook", test.secret, delivery)
			if err != nil {
				t.Fatal(err)
			}
			if test.mutate != nil {
				test.mutate(request)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.want {
				t.Fatalf("registered webhook returned HTTP %d, want %d", response.Code, test.want)
			}
			if test.name == "duplicate_ping" {
				var ack struct {
					Accepted, Duplicate bool
				}
				if err := json.Unmarshal(response.Body.Bytes(), &ack); err != nil || !ack.Accepted || !ack.Duplicate {
					t.Fatal("replayed registration ping was not acknowledged as duplicate")
				}
			}
		})
	}
	status := readWebhookStatus(t, handler)
	if status.Received != 9 || status.Verified != 7 || status.Accepted != 2 ||
		status.Rejected != 7 || status.Failed != 0 || status.Duplicates != 1 || status.Pings != 2 {
		t.Fatalf("incorrect simulator ping counters: %+v", status)
	}
	for _, timestamp := range []string{status.LastReceivedAt, status.LastAcceptedAt, status.LastPingAt} {
		if _, err := time.Parse(time.RFC3339Nano, timestamp); err != nil {
			t.Fatal("missing or invalid webhook timestamp", err)
		}
	}
	if status.LastFailureAt != "" {
		t.Fatal("client rejections were reported as server failures")
	}
}

func TestWebhookStatusTracksConcurrentSimulatorDeliveries(t *testing.T) {
	app, _ := newWebhookStatusApp(t)
	// Scope webhooks may queue enrollment for a worker; this test runs admission only.
	enrollment := collect.Enrollment{Metadata: app.services.Collection, Leases: app.services.Leases}
	if err := enrollment.AddRepositories(t.Context(), 1, []string{
		"simulator/repo-00001", "simulator/repo-00002", "simulator/repo-00003", "simulator/repo-00004",
	}); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app.Handler())
	t.Cleanup(server.Close)
	result, err := (simulator.Scenario{
		Name: "webhook-live-counters", Repositories: 4, EventsPerRepository: 6,
		Seed: 17, DuplicateEvery: 3,
	}).Deliver(t.Context(), server.Client(), server.URL+"/api/github/webhook", simulatorWebhookSecret, 8)
	if err != nil {
		t.Fatal(err)
	}
	status := readWebhookStatus(t, app.Handler())
	if result.Attempts == 0 || result.Failed != 0 || result.Duplicates == 0 ||
		status.Received != int64(result.Attempts) || status.Verified != status.Received ||
		status.Accepted != int64(result.Accepted) || status.Duplicates != int64(result.Duplicates) ||
		status.Pings != 0 || status.Failed != 0 || status.Rejected != 0 {
		t.Fatalf("live counters do not match simulator results: status=%+v result=%+v", status, result)
	}
}

func TestWebhookStatusCountsFailuresAndSurvivesStoreOutage(t *testing.T) {
	for _, test := range []string{"missing_secret", "missing_reconciler", "admission_unavailable", "oversized_body"} {
		t.Run(test, func(t *testing.T) {
			app, store := newWebhookStatusApp(t)
			delivery := simulator.Delivery{ID: "failed-ping", Event: "ping", Payload: json.RawMessage(`{}`)}
			want, configured, verified := http.StatusServiceUnavailable, true, int64(0)
			switch test {
			case "missing_secret":
				app.webhookProviders = nil
				configured = false
			case "missing_reconciler":
				app.reconciler = nil
				configured = false
			case "admission_unavailable":
				if err := store.Close(); err != nil {
					t.Fatal(err)
				}
				verified = 1
			case "oversized_body":
				delivery.Payload = bytes.Repeat([]byte(" "), (10<<20)+1)
				want = http.StatusBadRequest
			}
			request, err := simulator.SignedRequest(t.Context(), "http://127.0.0.1/api/github/webhook", simulatorWebhookSecret, delivery)
			if err != nil {
				t.Fatal(err)
			}
			response := httptest.NewRecorder()
			app.Handler().ServeHTTP(response, request)
			if response.Code != want {
				t.Fatalf("webhook returned HTTP %d, want %d", response.Code, want)
			}
			// No operational services are needed to read the live snapshot.
			status := readWebhookStatus(t, http.HandlerFunc(app.webhookStatus))
			if status.Configured != configured || status.Received != 1 || status.Accepted != 0 ||
				status.Verified != verified || status.Pings != 0 {
				t.Fatalf("incorrect failed delivery counters: %+v", status)
			}
			if want >= 500 && (status.Failed != 1 || status.LastFailureAt == "") {
				t.Fatalf("server failure was not recorded: %+v", status)
			}
			if want < 500 && (status.Rejected != 1 || status.Failed != 0) {
				t.Fatalf("invalid body was not counted as rejection: %+v", status)
			}
		})
	}
}

func TestWebhookStatusShowsInFlightDelivery(t *testing.T) {
	app, _ := newWebhookStatusApp(t)
	handler := app.Handler()
	delivery := simulator.Delivery{ID: "in-flight-ping", Event: "ping", Payload: json.RawMessage(`{}`)}
	request, err := simulator.SignedRequest(t.Context(), "http://127.0.0.1/api/github/webhook", simulatorWebhookSecret, delivery)
	if err != nil {
		t.Fatal(err)
	}
	reader, writer := io.Pipe()
	defer func() { _ = reader.Close() }()
	defer func() { _ = writer.Close() }()
	request.Body = reader
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(response, request)
	}()
	if _, err := writer.Write(delivery.Payload); err != nil {
		t.Fatal(err)
	}
	status := readWebhookStatus(t, handler)
	if status.Received != 1 || status.InFlight != 1 || status.Verified != 0 || status.Accepted != 0 {
		t.Errorf("blocked body was not visible in live status: %+v", status)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("webhook did not finish after body completed")
	}
	status = readWebhookStatus(t, handler)
	if response.Code != http.StatusAccepted || status.InFlight != 0 || status.Verified != 1 || status.Accepted != 1 {
		t.Fatalf("completed delivery left incorrect status: %+v, HTTP %d", status, response.Code)
	}
}

func TestWebhookStatusAuthorizationAndProcessIsolation(t *testing.T) {
	app, _ := newWebhookStatusApp(t)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1/api/v1/ingestion/webhook/status", nil)
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status returned HTTP %d", response.Code)
	}
	app.oauth = &githubOAuth{}
	request = request.WithContext(context.WithValue(t.Context(), oauthSessionContextKey{}, oauthSession{Login: "reader"}))
	response = httptest.NewRecorder()
	app.webhookStatus(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("non-administrator status returned HTTP %d", response.Code)
	}
	fresh := &App{}
	status := readWebhookStatus(t, http.HandlerFunc(fresh.webhookStatus))
	if status.Configured || status.Received != 0 || status.LastReceivedAt != "" {
		t.Fatalf("new process inherited webhook state: %+v", status)
	}
}

func TestWebhookProvidersAuthenticateAndDeduplicateConcurrently(t *testing.T) {
	env := map[string]string{
		"CAO_GITHUB_WEBHOOK_SECRET":        strings.Repeat("g", 32),
		"CAO_WEBHOOK_PROVIDERS":            "east,west",
		"CAO_WEBHOOK_PROVIDER_EAST_SECRET": strings.Repeat("e", 32),
		"CAO_WEBHOOK_PROVIDER_WEST_SECRET": strings.Repeat("w", 32),
	}
	var config Config
	if err := config.ApplyWebhookEnvironment(func(key string) string { return env[key] }); err != nil {
		t.Fatal(err)
	}
	app, _ := newWebhookStatusApp(t)
	var err error
	app.webhookProviders, err = config.webhookProviders()
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	const endpoint = "http://127.0.0.1/api/github/webhook"
	delivery := simulator.Delivery{ID: "same-id", Event: "ping", Payload: json.RawMessage(`{"provider":"forged"}`)}
	observed := make(chan GitHubWebhook, 6)
	_, err = app.Webhooks().Register("audit", githubwebhook.ListenerFunc(
		func(_ context.Context, event GitHubWebhook) (githubwebhook.Outcome, error) {
			observed <- event
			return githubwebhook.Outcome{Duplicate: true, Fields: map[string]any{"provider": "forged"}}, nil
		}))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		secret          string
		secondSignature bool
	}{
		{"unknown", false},
		{env["CAO_GITHUB_WEBHOOK_SECRET"], true},
	} {
		request, err := simulator.SignedRequest(t.Context(), endpoint, test.secret, delivery)
		if err != nil {
			t.Fatal(err)
		}
		if test.secondSignature {
			request.Header.Add("X-Hub-Signature-256", request.Header.Get("X-Hub-Signature-256"))
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized || len(observed) != 0 {
			t.Fatal("unverified delivery reached a listener or was not rejected")
		}
	}
	t.Run("send", func(t *testing.T) {
		for id, secret := range map[string]string{
			"github": env["CAO_GITHUB_WEBHOOK_SECRET"],
			"east":   env["CAO_WEBHOOK_PROVIDER_EAST_SECRET"],
			"west":   env["CAO_WEBHOOK_PROVIDER_WEST_SECRET"],
		} {
			t.Run(id, func(t *testing.T) {
				t.Parallel()
				for _, duplicate := range []bool{false, true} {
					request, err := simulator.SignedRequest(t.Context(), endpoint, secret, delivery)
					if err != nil {
						t.Fatal(err)
					}
					request.Header.Set("X-Webhook-Provider", "forged")
					response := httptest.NewRecorder()
					handler.ServeHTTP(response, request)
					var ack map[string]any
					if response.Code != http.StatusAccepted || json.Unmarshal(response.Body.Bytes(), &ack) != nil ||
						ack["provider"] != id || ack["duplicate"] != duplicate {
						t.Fatalf("unexpected acknowledgement: HTTP %d %s", response.Code, response.Body.String())
					}
				}
			})
		}
	})
	close(observed)
	counts := map[string]int{}
	for event := range observed {
		if event.Delivery != delivery.ID || event.Event != delivery.Event || !bytes.Equal(event.Payload, delivery.Payload) {
			t.Fatal("listener did not receive the original delivery")
		}
		counts[event.Provider]++
	}
	if counts["github"] != 2 || counts["east"] != 2 || counts["west"] != 2 {
		t.Fatalf("listener provenance: %v", counts)
	}
}

func TestWebhookProviderConfigurationFailsClosed(t *testing.T) {
	secret := strings.Repeat("s", 32)
	for _, test := range []struct{ ids, github, relay string }{
		{"github", secret, ""},
		{"bad_id", secret, ""},
		{"relay,", secret, strings.Repeat("t", 32)},
		{"relay,relay", "", secret},
		{"relay", secret, secret},
		{"relay", secret, ""},
		{"relay", secret, "short"},
		{"relay", secret, strings.Repeat(" ", 32)},
		{"a,b,c,d,e,f,g,h,i", "", ""},
	} {
		env := map[string]string{
			"CAO_GITHUB_WEBHOOK_SECRET":         test.github,
			"CAO_WEBHOOK_PROVIDERS":             test.ids,
			"CAO_WEBHOOK_PROVIDER_RELAY_SECRET": test.relay,
		}
		var config Config
		if err := config.ApplyWebhookEnvironment(func(key string) string { return env[key] }); err == nil ||
			strings.Contains(err.Error(), secret) || config.WebhookSecret != "" || len(config.WebhookProviders) != 0 {
			t.Fatalf("invalid webhook configuration %q accepted or leaked secrets", test.ids)
		}
	}
}

func TestWebhookServiceFansOutToRegisteredListeners(t *testing.T) {
	app, _ := newWebhookStatusApp(t)
	handler := app.Handler()
	var received []string
	var fail error
	registration, err := app.Webhooks().Register("audit", githubwebhook.ListenerFunc(
		func(_ context.Context, delivery GitHubWebhook) (githubwebhook.Outcome, error) {
			received = append(received, delivery.Event+":"+delivery.Delivery)
			return githubwebhook.Outcome{Fields: map[string]any{"audited": true}}, fail
		}))
	if err != nil {
		t.Fatal(err)
	}
	if got := app.Webhooks().Listeners(); len(got) != 2 || got[0] != reconcilerWebhookListenerName {
		t.Fatalf("reconciler is not the first listener: %v", got)
	}
	deliver := func(id string) *httptest.ResponseRecorder {
		t.Helper()
		request, err := simulator.SignedRequest(t.Context(), "http://127.0.0.1/api/github/webhook",
			simulatorWebhookSecret, simulator.Delivery{ID: id, Event: "ping", Payload: json.RawMessage(`{}`)})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	response := deliver("fan-out-1")
	var ack map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &ack); err != nil || response.Code != http.StatusAccepted ||
		ack["audited"] != true || ack["kind"] == nil {
		t.Fatalf("fan-out acknowledgement missing listener fields: HTTP %d %s", response.Code, response.Body.String())
	}
	fail = errors.New("audit sink unavailable")
	if response := deliver("fan-out-2"); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("failed listener was acknowledged: HTTP %d", response.Code)
	}
	registration.Unregister()
	if response := deliver("fan-out-3"); response.Code != http.StatusAccepted {
		t.Fatalf("delivery after unregister returned HTTP %d", response.Code)
	}
	if strings.Join(received, ",") != "ping:fan-out-1,ping:fan-out-2" {
		t.Fatalf("listener deliveries = %v", received)
	}
}
