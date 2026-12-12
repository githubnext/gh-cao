package telemetry

import (
	"context"
	"crypto/tls"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	otelLog "go.opentelemetry.io/otel/log"
	logspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

type traceReceiver struct {
	tracepb.UnimplementedTraceServiceServer
	requests chan *tracepb.ExportTraceServiceRequest
}

func (r *traceReceiver) Export(_ context.Context, req *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error) {
	r.requests <- req
	return &tracepb.ExportTraceServiceResponse{}, nil
}

type metricReceiver struct {
	metricspb.UnimplementedMetricsServiceServer
	requests chan *metricspb.ExportMetricsServiceRequest
}

func (r *metricReceiver) Export(_ context.Context, req *metricspb.ExportMetricsServiceRequest) (*metricspb.ExportMetricsServiceResponse, error) {
	r.requests <- req
	return &metricspb.ExportMetricsServiceResponse{}, nil
}

type logReceiver struct {
	logspb.UnimplementedLogsServiceServer
	requests chan *logspb.ExportLogsServiceRequest
	headers  chan metadata.MD
}

func (r *logReceiver) Export(ctx context.Context, req *logspb.ExportLogsServiceRequest) (*logspb.ExportLogsServiceResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	r.headers <- md
	r.requests <- req
	return &logspb.ExportLogsServiceResponse{}, nil
}

func TestSetupExportsGRPC(t *testing.T) {
	for _, tt := range []struct {
		name           string
		sharedProtocol string
		traceProtocol  string
		metricProtocol string
		logProtocol    string
		httpTrace      bool
		tls            bool
	}{
		{name: "shared grpc", sharedProtocol: "grpc"},
		{name: "shared grpc tls", sharedProtocol: "grpc", tls: true},
		{name: "signal overrides to grpc", sharedProtocol: "http/protobuf", traceProtocol: "grpc", metricProtocol: "grpc", logProtocol: "grpc"},
		{name: "mixed protocols", sharedProtocol: "grpc", traceProtocol: "http/protobuf", httpTrace: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var listenConfig net.ListenConfig
			listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			var options []grpc.ServerOption
			scheme := "http://"
			t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", "")
			if tt.tls {
				certServer := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
				certificate := certServer.TLS.Certificates[0]
				certServer.Close()
				certFile := filepath.Join(t.TempDir(), "receiver.pem")
				if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Certificate[0]}), 0600); err != nil {
					t.Fatal(err)
				}
				t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", certFile)
				options = append(options, grpc.Creds(credentials.NewTLS(&tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12})))
				scheme = "https://"
			}
			server := grpc.NewServer(options...)
			traces := &traceReceiver{requests: make(chan *tracepb.ExportTraceServiceRequest, 4)}
			metrics := &metricReceiver{requests: make(chan *metricspb.ExportMetricsServiceRequest, 4)}
			logs := &logReceiver{requests: make(chan *logspb.ExportLogsServiceRequest, 4), headers: make(chan metadata.MD, 4)}
			tracepb.RegisterTraceServiceServer(server, traces)
			metricspb.RegisterMetricsServiceServer(server, metrics)
			logspb.RegisterLogsServiceServer(server, logs)
			go func() { _ = server.Serve(listener) }()
			t.Cleanup(server.Stop)

			previousTracer, previousMeter, previousLogger := otel.GetTracerProvider(), otel.GetMeterProvider(), otel.GetLoggerProvider()
			t.Cleanup(func() {
				otel.SetTracerProvider(previousTracer)
				otel.SetMeterProvider(previousMeter)
				otel.SetLoggerProvider(previousLogger)
			})
			for _, name := range []string{
				"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "OTEL_EXPORTER_OTLP_LOGS_ENDPOINT",
				"OTEL_EXPORTER_OTLP_HEADERS", "OTEL_EXPORTER_OTLP_TRACES_HEADERS", "OTEL_EXPORTER_OTLP_METRICS_HEADERS",
				"OTEL_RESOURCE_ATTRIBUTES",
			} {
				t.Setenv(name, "")
			}
			t.Setenv("OTEL_SDK_DISABLED", "false")
			t.Setenv("OTEL_TRACES_SAMPLER", "always_on")
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", scheme+listener.Addr().String())
			t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", tt.sharedProtocol)
			t.Setenv("OTEL_EXPORTER_OTLP_TRACES_PROTOCOL", tt.traceProtocol)
			t.Setenv("OTEL_EXPORTER_OTLP_METRICS_PROTOCOL", tt.metricProtocol)
			t.Setenv("OTEL_EXPORTER_OTLP_LOGS_PROTOCOL", tt.logProtocol)
			t.Setenv("OTEL_EXPORTER_OTLP_LOGS_HEADERS", "test-header=test-value")
			t.Setenv("CAO_OTEL_LOGS_ENABLED", "true")
			httpTraces := make(chan struct{}, 1)
			if tt.httpTrace {
				httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/v1/traces" {
						http.Error(w, "unexpected path", http.StatusNotFound)
						return
					}
					httpTraces <- struct{}{}
					w.WriteHeader(http.StatusOK)
				}))
				t.Cleanup(httpServer.Close)
				t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", httpServer.URL+"/v1/traces")
			}

			shutdown, err := Setup(t.Context(), "test")
			if err != nil {
				t.Fatal(err)
			}
			_, span := Tracer().Start(t.Context(), testSpanName)
			span.End()
			counter, err := otel.Meter("test").Int64Counter("test.counter")
			if err != nil {
				t.Fatal(err)
			}
			counter.Add(t.Context(), 1)
			var record otelLog.Record
			record.SetBody(attribute.StringValue("test log"))
			otel.GetLoggerProvider().Logger("test").Emit(t.Context(), record)

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := shutdown(ctx); err != nil {
				t.Fatalf("shutdown: %v", err)
			}
			if tt.httpTrace {
				select {
				case <-httpTraces:
				default:
					t.Error("no HTTP trace received")
				}
			} else {
				select {
				case req := <-traces.requests:
					if len(req.GetResourceSpans()) == 0 {
						t.Error("empty gRPC trace")
					}
				default:
					t.Error("no gRPC trace received")
				}
			}
			select {
			case req := <-metrics.requests:
				if len(req.GetResourceMetrics()) == 0 {
					t.Error("empty gRPC metrics")
				}
			default:
				t.Error("no gRPC metrics received")
			}
			select {
			case req := <-logs.requests:
				if len(req.GetResourceLogs()) == 0 {
					t.Error("empty gRPC logs")
				}
				if values := (<-logs.headers).Get("test-header"); len(values) != 1 || values[0] != "test-value" {
					t.Error("gRPC log headers not received")
				}
			default:
				t.Error("no gRPC logs received")
			}
		})
	}
}
