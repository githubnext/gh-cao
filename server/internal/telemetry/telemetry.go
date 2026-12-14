// Package telemetry configures standardized OpenTelemetry tracing for the
// dashboard server. It intentionally follows upstream OpenTelemetry
// conventions rather than a vendor-specific SDK: exporter destinations and
// resource attributes use standard OTEL_* environment variables
// (https://opentelemetry.io/docs/specs/otel/configuration/sdk-environment-variables/).
// OTLP/gRPC and OTLP/HTTP with protobuf are supported;
// span identifiers are W3C Trace Context trace/span ids, and HTTP server
// spans use the semantic conventions implemented by
// go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp. Deployments
// that need Azure Monitor / Application Insights ingestion point
// OTEL_EXPORTER_OTLP_ENDPOINT at an OpenTelemetry Collector configured with
// the azuremonitorexporter; the server never links an Azure-specific SDK.
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"strings"
	"sync"

	otelruntime "go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"

	"github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/secretvault"
)

// ServiceName is the standardized service.name resource attribute reported by
// every dashboard server process, regardless of hosting mode.
const ServiceName = "cao-dashboard"

var setupLog = logger.New("cao:telemetry")

// Shutdown flushes and stops any exporter started by Setup. It is always
// non-nil and safe to call even when Setup did not configure an exporter.
type Shutdown func(context.Context) error

// exporterDecision identifies why Setup did or did not start an OTLP signal
// exporter. It is useful for diagnosing a deployment that unexpectedly has
// no exported telemetry, without logging endpoint, header, or version values.
type exporterDecision string

const (
	exporterDecisionDisabled   exporterDecision = "sdk-disabled"
	exporterDecisionNoEndpoint exporterDecision = "no-endpoint"
	exporterDecisionConfigured exporterDecision = "configured"
)

// resolveExporterDecision applies the standard priority for whether Setup
// starts a real OTLP signal exporter: an explicit OTEL_SDK_DISABLED override,
// then a signal-specific endpoint, then the general OTLP endpoint. It returns the
// resolved endpoint (empty unless exporterDecisionConfigured) and which
// input decided the outcome, so callers can log the decision without
// exposing the endpoint value. It is a pure function so this priority is
// testable without installing a global TracerProvider.
func resolveExporterDecision(sdkDisabledEnv, signalEndpointEnv, endpointEnv string) (string, exporterDecision) {
	if strings.EqualFold(strings.TrimSpace(sdkDisabledEnv), "true") {
		return "", exporterDecisionDisabled
	}
	endpoint := firstNonEmpty(signalEndpointEnv, endpointEnv)
	if endpoint == "" {
		return "", exporterDecisionNoEndpoint
	}
	return endpoint, exporterDecisionConfigured
}

// Setup installs global trace, metric, and opt-in log providers and a W3C Trace
// Context propagator for local server commands.
func Setup(ctx context.Context, version string) (Shutdown, error) {
	return SetupWithVault(ctx, version, secretvault.LocalFromEnv())
}

// SetupHosted installs global trace, metric, and opt-in log providers for
// hosted server and worker processes, enforcing vault custody for OTLP header
// credentials and confined file permissions for OTLP mTLS client keys.
func SetupHosted(ctx context.Context, version string) (Shutdown, error) {
	return SetupWithVault(ctx, version, secretvault.HostedFromEnv())
}

// SetupWithVault installs global trace, metric, and opt-in log providers using
// vault to resolve any OTLP header secrets and validate OTLP mTLS client keys.
func SetupWithVault(ctx context.Context, version string, vault *secretvault.Resolver) (Shutdown, error) {
	noop := func(context.Context) error { return nil }
	lookup := os.Getenv
	if vault != nil && vault.LookupEnv != nil {
		lookup = func(name string) string {
			v, _ := vault.LookupEnv(name)
			return v
		}
	}
	otlpHeaders, err := resolveOTLPHeaders(ctx, lookup, vault)
	if err != nil {
		return noop, err
	}
	for _, name := range []string{
		"OTEL_EXPORTER_OTLP_PROTOCOL",
		"OTEL_EXPORTER_OTLP_TRACES_PROTOCOL",
		"OTEL_EXPORTER_OTLP_METRICS_PROTOCOL",
		"OTEL_EXPORTER_OTLP_LOGS_PROTOCOL",
	} {
		if value := strings.TrimSpace(lookup(name)); value != "" && value != "http/protobuf" && value != "grpc" {
			setupLog.Printf("telemetry setup protocol=unsupported variable=%s", name)
			return noop, fmt.Errorf("%s: supported protocols are grpc and http/protobuf", name)
		}
	}
	traceProtocol := firstNonEmpty(lookup("OTEL_EXPORTER_OTLP_TRACES_PROTOCOL"), lookup("OTEL_EXPORTER_OTLP_PROTOCOL"), "http/protobuf")
	metricProtocol := firstNonEmpty(lookup("OTEL_EXPORTER_OTLP_METRICS_PROTOCOL"), lookup("OTEL_EXPORTER_OTLP_PROTOCOL"), "http/protobuf")
	logProtocol := firstNonEmpty(lookup("OTEL_EXPORTER_OTLP_LOGS_PROTOCOL"), lookup("OTEL_EXPORTER_OTLP_PROTOCOL"), "http/protobuf")
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
	))
	traceEndpoint, traceDecision := resolveExporterDecision(
		lookup("OTEL_SDK_DISABLED"),
		lookup("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"),
		lookup("OTEL_EXPORTER_OTLP_ENDPOINT"),
	)
	metricEndpoint, metricDecision := resolveExporterDecision(
		lookup("OTEL_SDK_DISABLED"),
		lookup("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"),
		lookup("OTEL_EXPORTER_OTLP_ENDPOINT"),
	)
	logEndpoint, logDecision := resolveExporterDecision(
		lookup("OTEL_SDK_DISABLED"),
		lookup("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT"),
		lookup("OTEL_EXPORTER_OTLP_ENDPOINT"),
	)
	if !strings.EqualFold(strings.TrimSpace(lookup("CAO_OTEL_LOGS_ENABLED")), "true") {
		logDecision = exporterDecisionDisabled
	}
	setupLog.Printf("telemetry setup traces=%s protocol=%s metrics=%s protocol=%s logs=%s protocol=%s",
		traceDecision, traceProtocol, metricDecision, metricProtocol, logDecision, logProtocol)
	if traceDecision != exporterDecisionConfigured && metricDecision != exporterDecisionConfigured && logDecision != exporterDecisionConfigured {
		return noop, nil
	}
	serviceName := firstNonEmpty(lookup("OTEL_SERVICE_NAME"), ServiceName)
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String(version),
		),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
	)
	if err != nil {
		return noop, fmt.Errorf("build OpenTelemetry resource: %w", err)
	}

	var traceProvider *sdktrace.TracerProvider
	if traceDecision == exporterDecisionConfigured {
		var exporter sdktrace.SpanExporter
		var exporterErr error
		if traceProtocol == "grpc" {
			var options []otlptracegrpc.Option
			if len(otlpHeaders.traces) > 0 {
				options = append(options, otlptracegrpc.WithHeaders(otlpHeaders.traces))
			}
			exporter, exporterErr = otlptracegrpc.New(ctx, options...)
		} else {
			var options []otlptracehttp.Option
			if strings.HasPrefix(traceEndpoint, "http://") {
				options = append(options, otlptracehttp.WithInsecure())
			}
			if len(otlpHeaders.traces) > 0 {
				options = append(options, otlptracehttp.WithHeaders(otlpHeaders.traces))
			}
			exporter, exporterErr = otlptracehttp.New(ctx, options...)
		}
		if exporterErr != nil {
			return noop, fmt.Errorf("create OTLP trace exporter: %w", exporterErr)
		}
		traceProvider = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(exporter),
			sdktrace.WithResource(res),
		)
	}

	var meterProvider *sdkmetric.MeterProvider
	if metricDecision == exporterDecisionConfigured {
		var exporter sdkmetric.Exporter
		var exporterErr error
		if metricProtocol == "grpc" {
			var options []otlpmetricgrpc.Option
			if len(otlpHeaders.metrics) > 0 {
				options = append(options, otlpmetricgrpc.WithHeaders(otlpHeaders.metrics))
			}
			exporter, exporterErr = otlpmetricgrpc.New(ctx, options...)
		} else {
			var options []otlpmetrichttp.Option
			if strings.HasPrefix(metricEndpoint, "http://") {
				options = append(options, otlpmetrichttp.WithInsecure())
			}
			if len(otlpHeaders.metrics) > 0 {
				options = append(options, otlpmetrichttp.WithHeaders(otlpHeaders.metrics))
			}
			exporter, exporterErr = otlpmetrichttp.New(ctx, options...)
		}
		if exporterErr != nil {
			if traceProvider != nil {
				_ = traceProvider.Shutdown(ctx)
			}
			return noop, fmt.Errorf("create OTLP metric exporter: %w", exporterErr)
		}
		meterProvider = sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter)),
			sdkmetric.WithResource(res),
		)
		if runtimeErr := otelruntime.Start(otelruntime.WithMeterProvider(meterProvider)); runtimeErr != nil {
			_ = meterProvider.Shutdown(ctx)
			if traceProvider != nil {
				_ = traceProvider.Shutdown(ctx)
			}
			return noop, fmt.Errorf("start Go runtime metric instrumentation: %w", runtimeErr)
		}
	}

	var logProvider *sdklog.LoggerProvider
	if logDecision == exporterDecisionConfigured {
		var exporter sdklog.Exporter
		var exporterErr error
		if logProtocol == "grpc" {
			var options []otlploggrpc.Option
			if len(otlpHeaders.logs) > 0 {
				options = append(options, otlploggrpc.WithHeaders(otlpHeaders.logs))
			}
			exporter, exporterErr = otlploggrpc.New(ctx, options...)
		} else {
			var options []otlploghttp.Option
			if strings.HasPrefix(logEndpoint, "http://") {
				options = append(options, otlploghttp.WithInsecure())
			}
			if len(otlpHeaders.logs) > 0 {
				options = append(options, otlploghttp.WithHeaders(otlpHeaders.logs))
			}
			exporter, exporterErr = otlploghttp.New(ctx, options...)
		}
		if exporterErr != nil {
			if meterProvider != nil {
				_ = meterProvider.Shutdown(ctx)
			}
			if traceProvider != nil {
				_ = traceProvider.Shutdown(ctx)
			}
			return noop, fmt.Errorf("create OTLP log exporter: %w", exporterErr)
		}
		logProvider = sdklog.NewLoggerProvider(
			sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
			sdklog.WithResource(res),
		)
	}

	if traceProvider != nil {
		otel.SetTracerProvider(traceProvider)
	}
	if meterProvider != nil {
		otel.SetMeterProvider(meterProvider)
	}
	if logProvider != nil {
		otel.SetLoggerProvider(logProvider)
	}
	return func(shutdownCtx context.Context) error {
		var shutdowns []Shutdown
		if logProvider != nil {
			shutdowns = append(shutdowns, logProvider.Shutdown)
		}
		if meterProvider != nil {
			shutdowns = append(shutdowns, meterProvider.Shutdown)
		}
		if traceProvider != nil {
			shutdowns = append(shutdowns, traceProvider.Shutdown)
		}
		return shutdownExporters(shutdownCtx, shutdowns...)
	}, nil
}

type resolvedOTLPHeaders struct {
	traces  map[string]string
	metrics map[string]string
	logs    map[string]string
}

func resolveOTLPHeaders(ctx context.Context, lookup func(string) string, vault *secretvault.Resolver) (resolvedOTLPHeaders, error) {
	if vault == nil {
		return resolvedOTLPHeaders{}, nil
	}
	if vault.Mode == secretvault.ModeHosted {
		for _, keyEnv := range []string{
			"OTEL_EXPORTER_OTLP_CLIENT_KEY",
			"OTEL_EXPORTER_OTLP_TRACES_CLIENT_KEY",
			"OTEL_EXPORTER_OTLP_METRICS_CLIENT_KEY",
			"OTEL_EXPORTER_OTLP_LOGS_CLIENT_KEY",
		} {
			if keyPath := strings.TrimSpace(lookup(keyEnv)); keyPath != "" {
				if err := secretvault.ValidateFile(keyPath); err != nil {
					return resolvedOTLPHeaders{}, fmt.Errorf("%s: %w", keyEnv, err)
				}
			}
		}
	}
	sharedRaw, _, err := vault.ResolveString(ctx, secretvault.Spec{Name: "OTEL_EXPORTER_OTLP_HEADERS", TrimSpace: true})
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	tracesRaw, _, err := vault.ResolveString(ctx, secretvault.Spec{Name: "OTEL_EXPORTER_OTLP_TRACES_HEADERS", TrimSpace: true})
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	metricsRaw, _, err := vault.ResolveString(ctx, secretvault.Spec{Name: "OTEL_EXPORTER_OTLP_METRICS_HEADERS", TrimSpace: true})
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	logsRaw, _, err := vault.ResolveString(ctx, secretvault.Spec{Name: "OTEL_EXPORTER_OTLP_LOGS_HEADERS", TrimSpace: true})
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	shared, err := parseOTLPHeaders("OTEL_EXPORTER_OTLP_HEADERS", sharedRaw)
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	traces, err := mergeOTLPHeaders(shared, "OTEL_EXPORTER_OTLP_TRACES_HEADERS", tracesRaw)
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	metrics, err := mergeOTLPHeaders(shared, "OTEL_EXPORTER_OTLP_METRICS_HEADERS", metricsRaw)
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	logs, err := mergeOTLPHeaders(shared, "OTEL_EXPORTER_OTLP_LOGS_HEADERS", logsRaw)
	if err != nil {
		return resolvedOTLPHeaders{}, err
	}
	return resolvedOTLPHeaders{traces: traces, metrics: metrics, logs: logs}, nil
}

func mergeOTLPHeaders(base map[string]string, name, raw string) (map[string]string, error) {
	specific, err := parseOTLPHeaders(name, raw)
	if err != nil {
		return nil, err
	}
	if len(base) == 0 && len(specific) == 0 {
		return map[string]string{}, nil
	}
	merged := make(map[string]string, len(base)+len(specific))
	maps.Copy(merged, base)
	maps.Copy(merged, specific)
	return merged, nil
}

func parseOTLPHeaders(name, raw string) (map[string]string, error) {
	if strings.TrimSpace(raw) == "" {
		return map[string]string{}, nil
	}
	headers := map[string]string{}
	for entry := range strings.SplitSeq(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		key, val, ok := strings.Cut(entry, "=")
		if !ok {
			return nil, fmt.Errorf("%s contains an invalid header entry without '='", name)
		}
		unescapedKey, err := url.PathUnescape(strings.TrimSpace(key))
		if err != nil || unescapedKey == "" || strings.ContainsAny(unescapedKey, "\r\n") {
			return nil, fmt.Errorf("%s contains an invalid header key", name)
		}
		unescapedVal, err := url.PathUnescape(strings.TrimSpace(val))
		if err != nil || strings.ContainsAny(unescapedVal, "\r\n") {
			return nil, fmt.Errorf("%s contains an invalid header value", name)
		}
		headers[unescapedKey] = unescapedVal
	}
	return headers, nil
}

func shutdownExporters(ctx context.Context, shutdowns ...Shutdown) error {
	var group sync.WaitGroup
	results := make([]error, len(shutdowns))
	for i, shutdown := range shutdowns {
		group.Add(1)
		go func() {
			defer group.Done()
			results[i] = shutdown(ctx)
		}()
	}
	group.Wait()
	return errors.Join(results...)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
