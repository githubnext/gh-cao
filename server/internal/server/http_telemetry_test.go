package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/githubnext/gh-cao/server/internal/redisx"
	"github.com/githubnext/gh-cao/server/internal/telemetry"
)

func TestHTTPRateLimitFailureTelemetry(t *testing.T) {
	exporter := installRateLimitTestTracer(t)
	for _, tc := range []struct {
		name, method, path, policy string
		hosted                     bool
		status                     int
	}{
		{"query denied", http.MethodPost, "/api/v1/query", "query", false, http.StatusTooManyRequests},
		{"limiter unavailable", http.MethodGet, "/api/auth/session", "general", false, http.StatusServiceUnavailable},
		{"edge denied", http.MethodGet, "/api/auth/session", "edge", true, http.StatusTooManyRequests},
		{"callback denied before handler", http.MethodGet, "/auth/callback", "edge", true, http.StatusTooManyRequests},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exporter.Reset()
			client := &serverRateLimitClient{result: []any{int64(0), int64(0), int64(1500), int64(60000)}}
			if tc.status == http.StatusServiceUnavailable {
				client.result, client.err = nil, errors.New("private-backend-error")
			}
			app := &App{accessToken: testAccessToken, services: redisx.NewStore(client, "private-key").OperationalServices()}
			host := "http://127.0.0.1"
			if tc.hosted {
				app = hostedRateLimitApp(client)
				host = "https://dashboard.example"
			}
			request := httptest.NewRequestWithContext(t.Context(), tc.method, host+tc.path+"?state=private-state", nil)
			request.Header.Set("Authorization", "Bearer "+testAccessToken)
			request.RemoteAddr = "192.0.2.10:1234"
			response := httptest.NewRecorder()
			app.Handler().ServeHTTP(response, request)

			spans := exporter.GetSpans()
			if response.Code != tc.status || len(spans) != 1 {
				t.Fatalf("HTTP status=%d, spans=%d, want status=%d and one span", response.Code, len(spans), tc.status)
			}
			span := spans[0]
			if response.Header().Get(telemetry.TraceIDHeader) != span.SpanContext.TraceID().String() ||
				response.Header().Get(telemetry.SpanIDHeader) != span.SpanContext.SpanID().String() {
				t.Fatal("response identifiers do not identify the rate limit span")
			}
			attrs := spanAttributes(span.Attributes)
			if attrs["http.response.status_code"] != int64(tc.status) ||
				attrs["cao_dashboard.rate_limit.policy"] != tc.policy ||
				attrs["cao_dashboard.rate_limit.stage"] != "request" ||
				attrs["cao_dashboard.rate_limit.requested_tokens"] != int64(1) {
				t.Fatalf("unexpected rate limit span attributes: %v", attrs)
			}
			if tc.status == http.StatusTooManyRequests {
				retry, ok := attrs["cao_dashboard.rate_limit.retry_after_seconds"].(int64)
				if !ok || retry != 2 || response.Header().Get("Retry-After") != strconv.FormatInt(retry, 10) ||
					attrs["cao_dashboard.rate_limit.outcome"] != "denied" {
					t.Fatalf("denial details do not match the HTTP response: %v", attrs)
				}
			} else if attrs["cao_dashboard.rate_limit.outcome"] != "unavailable" ||
				attrs["cao_dashboard.rate_limit.retry_after_seconds"] != nil {
				t.Fatalf("limiter failure had denial details: %v", attrs)
			}
			encoded, err := json.Marshal(spans)
			if err != nil {
				t.Fatal(err)
			}
			for _, private := range []string{"private-state", "private-backend-error", "private-key", "192.0.2.10", testAccessToken} {
				if strings.Contains(string(encoded), private) {
					t.Fatalf("rate limit telemetry exposed %q", private)
				}
			}
		})
	}
}

func installRateLimitTestTracer(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	previous := otel.GetTracerProvider()
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		_ = provider.Shutdown(t.Context())
		otel.SetTracerProvider(previous)
	})
	return exporter
}

func TestHTTPServerTelemetryUsesRouteTemplatesAndHeadMethods(t *testing.T) {
	previousTracer, previousMeter := otel.GetTracerProvider(), otel.GetMeterProvider()
	exporter := tracetest.NewInMemoryExporter()
	tracer := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	reader := sdkmetric.NewManualReader()
	meter := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	otel.SetTracerProvider(tracer)
	otel.SetMeterProvider(meter)
	t.Cleanup(func() {
		_ = tracer.Shutdown(t.Context())
		_ = meter.Shutdown(t.Context())
		otel.SetTracerProvider(previousTracer)
		otel.SetMeterProvider(previousMeter)
	})
	address, closeServer := fakeRedis(t)
	t.Cleanup(closeServer)
	client, err := redisx.New("redis://" + address)
	if err != nil {
		t.Fatal(err)
	}
	app, err := New(t.Context(), redisx.NewStore(client, "route-telemetry"), Config{
		Database: constructorDatabase(), SiteDirectory: t.TempDir(), AccessToken: testAccessToken,
		Listen: "127.0.0.1:8443",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/memory/PRIVATE-private-user-path"},
		{http.MethodHead, "/api/v1/memory/PRIVATE-private-user-path"},
		{http.MethodGet, "/api/v1/memory/PRIVATE-private-user-path/content?path=private-content"},
	} {
		request := httptest.NewRequestWithContext(t.Context(), input.method, "http://127.0.0.1"+input.path, nil)
		request.Header.Set("Authorization", "Bearer "+testAccessToken)
		response := httptest.NewRecorder()
		app.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("parameterized handler returned %d, want 400", response.Code)
		}
	}
	wantNames := map[string]bool{
		"GET /api/v1/memory/{campaign}": false, "HEAD /api/v1/memory/{campaign}": false,
		"GET /api/v1/memory/{campaign}/content": false,
	}
	for _, span := range exporter.GetSpans() {
		if span.SpanKind != trace.SpanKindServer {
			continue
		}
		if _, exists := wantNames[span.Name]; !exists {
			t.Fatalf("unexpected server span: %s", span.Name)
		}
		wantNames[span.Name] = true
	}
	for name, found := range wantNames {
		if !found {
			t.Fatalf("missing route-template span: %s", name)
		}
	}
	var measured metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &measured); err != nil {
		t.Fatal(err)
	}
	var routedRequests uint64
	for _, scope := range measured.ScopeMetrics {
		for _, recorded := range scope.Metrics {
			if recorded.Name != "http.server.request.duration" {
				continue
			}
			for _, point := range recorded.Data.(metricdata.Histogram[float64]).DataPoints {
				attrs := spanAttributes(point.Attributes.ToSlice())
				method, methodPresent := attrs["http.request.method"].(string)
				route, routePresent := attrs["http.route"].(string)
				if !methodPresent || !routePresent || !wantNames[method+" "+route] {
					t.Fatalf("HTTP duration omitted its normalized route: %v", attrs)
				}
				routedRequests += point.Count
			}
		}
	}
	if routedRequests != 3 {
		t.Fatalf("route-labeled HTTP duration samples = %d, want 3", routedRequests)
	}
	encoded, err := json.Marshal(struct {
		Spans   tracetest.SpanStubs
		Metrics metricdata.ResourceMetrics
	}{exporter.GetSpans(), measured})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "private-") || strings.Contains(string(encoded), testAccessToken) {
		t.Fatal("route telemetry exposed path parameters, query strings or credentials")
	}
}
