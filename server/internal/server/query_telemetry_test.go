package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"

	"github.com/githubnext/gh-cao/server/internal/model"
	"github.com/githubnext/gh-cao/server/internal/query"
	"github.com/githubnext/gh-cao/server/internal/telemetry"
)

func TestQueryTelemetryAttributesExcludeQueryContent(t *testing.T) {
	input := queryRequest{
		SourceNames: []string{"private-source"},
		Aliases:     []string{"private-alias"},
		Queries: []query.Definition{{
			Name: "private-query",
			From: "private-source",
			Filter: &query.Filter{Predicates: []query.Predicate{{
				Field: "private-field", Equals: "private-value",
			}}},
		}},
		RouteParameters: map[string]any{"private-route": "private-route-value"},
		QueryContext:    map[string]any{"private-context": "private-context-value"},
	}
	result := queryResponse{
		Revision: 42,
		Metrics: model.Metrics{
			DurationMS: 1200, Operations: 50, OutputRows: 2, RateLimitCost: 2,
			QueryCount: 1, FilterCount: 1,
		},
	}

	attributes := queryTelemetryAttributes(input, result)
	encoded, err := json.Marshal(attributes)
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, private := range []string{
		"private-source", "private-alias", "private-query", "private-field",
		"private-value", "private-route", "private-context",
	} {
		if strings.Contains(text, private) {
			t.Fatalf("telemetry exposed private query content %q: %s", private, text)
		}
	}
	if !strings.Contains(text, "cao_dashboard.query.duration_ms") ||
		!strings.Contains(text, "cao_dashboard.query.structure.filter_count") {
		t.Fatalf("telemetry omitted performance or structural attributes: %s", text)
	}
}

func TestQueryFailuresMarkTheQuerySpanAsError(t *testing.T) {
	previous := otel.GetTracerProvider()
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		_ = provider.Shutdown(t.Context())
		otel.SetTracerProvider(previous)
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/query", strings.NewReader("{"))
	response := httptest.NewRecorder()
	(&App{}).query(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
	for _, span := range exporter.GetSpans() {
		if span.Name != telemetry.SpanQueryExecute {
			continue
		}
		if span.Status.Code != codes.Error || span.Status.Description != "query execution failed" {
			t.Fatalf("client-visible query failure was not an OTel error: %+v", span.Status)
		}
		for _, attribute := range span.Attributes {
			if attribute.Key == semconv.ErrorTypeKey && attribute.Value.AsString() == "400" {
				return
			}
		}
		t.Fatalf("query span lacks error.type: %+v", span.Attributes)
	}
	t.Fatal("query span was not exported")
}

func TestClientCancelledQueryIsNotAServerFailure(t *testing.T) {
	exporter := installRateLimitTestTracer(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/query",
		strings.NewReader(`{"sourceNames":["runs"]}`))
	response := httptest.NewRecorder()
	(&App{}).query(response, request)
	if response.Code != statusClientClosedRequest {
		t.Fatalf("status = %d, want %d", response.Code, statusClientClosedRequest)
	}
	span := findSpan(t, exporter.GetSpans(), telemetry.SpanQueryExecute)
	if span.Status.Code == codes.Error {
		t.Fatalf("client navigation marked the query span as an error: %+v", span.Status)
	}
	if got := spanAttributes(span.Attributes)["cao_dashboard.query.outcome"]; got != "canceled" {
		t.Fatalf("query outcome = %v, want canceled", got)
	}
}

func TestServerSideQueryFailureStaysAnErrorWithoutCancellation(t *testing.T) {
	exporter := installRateLimitTestTracer(t)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/query",
		strings.NewReader(`{"sourceNames":["runs"]}`))
	response := httptest.NewRecorder()
	(&App{}).query(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", response.Code)
	}
	if span := findSpan(t, exporter.GetSpans(), telemetry.SpanQueryExecute); span.Status.Code != codes.Error {
		t.Fatalf("unavailable data did not mark the query span as an error: %+v", span.Status)
	}
}
