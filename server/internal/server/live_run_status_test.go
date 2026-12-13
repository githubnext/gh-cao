package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/livestatus"
	"github.com/githubnext/gh-cao/server/internal/query"
	"github.com/githubnext/gh-cao/server/internal/redisx"
	"github.com/githubnext/gh-cao/server/internal/simulator"
)

type forbiddenTransport struct{ calls int }

func (t *forbiddenTransport) RoundTrip(*http.Request) (*http.Response, error) {
	t.calls++
	return nil, errors.New("live run status must not make outbound requests")
}

func liveRunPayload(action, status, conclusion string, attempt int, updated string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"action":%q,"installation":{"id":42},"repository":{"full_name":"octo/agents"},
		"workflow_run":{"id":1001,"run_attempt":%d,"name":"Issue triage","path":".github/workflows/triage.lock.yml",
		"event":"issues","head_branch":"main","status":%q,"conclusion":%q,
		"html_url":"https://github.com/octo/agents/actions/runs/1001","updated_at":%q}}`,
		action, attempt, status, conclusion, updated))
}

func newLiveRunStatusApp(t *testing.T) *App {
	t.Helper()
	app, _ := newWebhookStatusApp(t)
	app.hub = newEventHub()
	collector := app.reconciler.(*Collector)
	collector.enrollment = collector.admitter.Enrollment
	if err := collector.enrollment.AddRepositories(t.Context(), 42, []string{"octo/agents"}); err != nil {
		t.Fatal(err)
	}
	if err := app.registerLiveRunStatus(collector); err != nil {
		t.Fatal(err)
	}
	return app
}

func sendSignedDelivery(t *testing.T, app *App, id, event string, payload json.RawMessage) map[string]any {
	t.Helper()
	request, err := simulator.SignedRequest(t.Context(), "http://127.0.0.1/api/github/webhook",
		string(app.webhookSecret), simulator.Delivery{ID: id, Event: event, Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("delivery %s returned HTTP %d: %s", id, response.Code, response.Body.String())
	}
	var acknowledgement map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &acknowledgement); err != nil {
		t.Fatal(err)
	}
	return acknowledgement
}

func liveRows(t *testing.T, app *App, allowed bool) ([]map[string]any, map[string]any) {
	t.Helper()
	source, err := (&databaseLoader{app: app, allowCollectionHealth: allowed}).runtimeSource(t.Context(), liveRunStatusSourceName, nil)
	if err != nil {
		t.Fatal(err)
	}
	rows := make([]map[string]any, len(source.Rows))
	for i, row := range source.Rows {
		rows[i] = row
	}
	return rows, source.Metadata
}

func TestLiveRunStatusFromSignedWebhooksWithoutGitHubCalls(t *testing.T) {
	outbound := &forbiddenTransport{}
	previous := http.DefaultTransport
	http.DefaultTransport = outbound
	t.Cleanup(func() { http.DefaultTransport = previous })
	app := newLiveRunStatusApp(t)

	if rows, metadata := liveRows(t, app, false); len(rows) != 0 || metadata["availability"] != "unavailable" {
		t.Fatalf("unauthorized live status exposed rows: %+v", metadata)
	}
	ack := sendSignedDelivery(t, app, "run-1-progress", "workflow_run",
		liveRunPayload("in_progress", "in_progress", "", 1, "2026-12-13T10:00:05Z"))
	if ack["liveRunStatus"] != string(livestatus.ResultApplied) || ack["duplicate"] == true {
		t.Fatalf("in-progress acknowledgement = %+v", ack)
	}
	if len(app.hub.wake) != 1 {
		t.Fatal("applied live status did not wake the dashboard event hub")
	}
	rows, metadata := liveRows(t, app, true)
	if len(rows) != 1 || rows[0]["status"] != "in_progress" || rows[0]["workflow"] != "Issue triage" ||
		rows[0]["stale"] != false || metadata["completeness"] != "partial" || metadata["coverage-since"] == nil {
		t.Fatalf("in-progress live status = %+v %+v", rows, metadata)
	}

	sendSignedDelivery(t, app, "run-1-completed", "workflow_run",
		liveRunPayload("completed", "completed", "success", 1, "2026-12-13T10:04:00Z"))
	// Delayed in-progress and redelivered completion leave the terminal state.
	sendSignedDelivery(t, app, "run-1-late", "workflow_run",
		liveRunPayload("in_progress", "in_progress", "", 1, "2026-12-13T10:01:00Z"))
	if ack := sendSignedDelivery(t, app, "run-1-completed", "workflow_run",
		liveRunPayload("completed", "completed", "success", 1, "2026-12-13T10:04:00Z")); ack["duplicate"] != true {
		t.Fatalf("redelivery acknowledgement = %+v", ack)
	}
	if rows, _ := liveRows(t, app, true); len(rows) != 1 || rows[0]["status"] != "completed" || rows[0]["conclusion"] != "success" {
		t.Fatalf("completed live status = %+v", rows)
	}
	sendSignedDelivery(t, app, "run-1-rerun", "workflow_run",
		liveRunPayload("requested", "queued", "", 2, "2026-12-13T11:00:00Z"))
	if rows, _ := liveRows(t, app, true); len(rows) != 1 || rows[0]["attempt"] != int64(2) || rows[0]["status"] != "queued" {
		t.Fatalf("rerun live status = %+v", rows)
	}
	// Collector duplicate semantics for deliveries live status ignores are unchanged.
	sendSignedDelivery(t, app, "ping-1", "ping", json.RawMessage(`{}`))
	if ack := sendSignedDelivery(t, app, "ping-1", "ping", json.RawMessage(`{}`)); ack["duplicate"] != true || ack["liveRunStatus"] != nil {
		t.Fatalf("ping redelivery acknowledgement = %+v", ack)
	}
	if outbound.calls != 0 {
		t.Fatalf("live status path made %d outbound HTTP requests", outbound.calls)
	}
}

func TestLiveRunStatusRequiresCollectorAndBypassesQueryCache(t *testing.T) {
	app, _ := newWebhookStatusApp(t)
	if err := app.registerLiveRunStatus(DirectoryReconciler{}); err == nil {
		t.Fatal("live run status registered without collector enrollment scope")
	}
	if rows, metadata := liveRows(t, app, true); len(rows) != 0 || metadata["availability"] != "unavailable" {
		t.Fatal("unconfigured live status was not unavailable")
	}
	cache := &queryCacheClient{}
	database := &webhookQueryProbe{}
	cached := &App{database: database, services: redisx.NewStore(cache, "live-cache").OperationalServices()}
	cached.config.DashboardQueries = []query.Definition{{Name: "derived", From: liveRunStatusSourceName}}
	_, _, err := cached.executeQuery(t.Context(), queryRequest{SourceNames: []string{"derived"}}, true)
	if !errors.Is(err, context.Canceled) || database.reads != 1 || cache.reads != 0 || cache.writes != 0 {
		t.Fatalf("live run status query used cached state: reads=%d cache=%d/%d err=%v", database.reads, cache.reads, cache.writes, err)
	}
}

func TestLiveRunStatusProductionSQLQuery(t *testing.T) {
	database := integrationDatabase(t)
	seedDatabase(t, database, nil)
	app := newLiveRunStatusApp(t)
	app.database = database
	before, err := database.State(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	sendSignedDelivery(t, app, "sql-progress", "workflow_run",
		liveRunPayload("in_progress", "in_progress", "", 1, "2026-12-13T10:00:05Z"))
	definition := query.Definition{Name: "ingestion-live-run-status", From: liveRunStatusSourceName}
	for _, allowed := range []bool{false, true} {
		result, status, err := app.executeQuery(t.Context(), queryRequest{
			Queries: []query.Definition{definition}, SourceNames: []string{definition.Name},
		}, allowed)
		if err != nil || status != http.StatusOK {
			t.Fatalf("production live status query returned HTTP %d: %v", status, err)
		}
		source := result.Sources[definition.Name]
		if !allowed {
			if len(source.Rows) != 0 || source.Metadata["availability"] != "unavailable" {
				t.Fatal("production query exposed unauthorized live status")
			}
			continue
		}
		if len(source.Rows) != 1 || source.Rows[0]["status"] != "in_progress" || source.Metadata["completeness"] != "partial" {
			t.Fatalf("production live status query = %+v", source)
		}
	}
	if after, err := database.State(t.Context()); err != nil || after.Revision != before.Revision {
		t.Fatalf("live status changed canonical revision %d -> %d: %v", before.Revision, after.Revision, err)
	}
}
