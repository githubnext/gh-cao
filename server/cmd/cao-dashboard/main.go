package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/server/internal/doctor"
	"github.com/githubnext/gh-cao/server/internal/ingest"
	debuglogger "github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/namespaces"
	"github.com/githubnext/gh-cao/server/internal/operational"
	"github.com/githubnext/gh-cao/server/internal/operational/postgres"
	"github.com/githubnext/gh-cao/server/internal/postgresx"
	"github.com/githubnext/gh-cao/server/internal/redisx"
	"github.com/githubnext/gh-cao/server/internal/secretvault"
	"github.com/githubnext/gh-cao/server/internal/server"
	"github.com/githubnext/gh-cao/server/internal/telemetry"
)

// version is the standardized service.version resource attribute reported by
// this build's OpenTelemetry spans. Override it at build time with
// -ldflags "-X main.version=...", or at runtime with CAO_BUILD_VERSION.
var version = "dev"
var revision = "unknown"

const defaultRedisURL = "redis://127.0.0.1:6379/0"

var commandLog = debuglogger.New("cao:cli")

var errDoctorFoundProblems = errors.New("doctor found problems")
var errTelemetrySmokeFailed = errors.New("OpenTelemetry smoke test failed")

// redisEndpointSource identifies which input determined a resolved Redis
// endpoint. It is useful for diagnosing misconfiguration without logging the
// endpoint URL itself.
type redisEndpointSource string

const (
	redisEndpointSourceFlag    redisEndpointSource = "flag"
	redisEndpointSourceEnv     redisEndpointSource = "env"
	redisEndpointSourceDefault redisEndpointSource = "default"
)

// consumerNameSource identifies which input determined the resolved
// collection worker consumer name. It is useful for diagnosing
// misconfiguration without logging the name itself.
type consumerNameSource string

const (
	consumerNameSourceFlag     consumerNameSource = "flag"
	consumerNameSourceHostname consumerNameSource = "hostname"
)

// resolveConsumerName applies the standard priority for a collection worker's
// consumer name: an explicit flag value, then the machine hostname obtained
// from hostnameFunc. It returns the resolved name and which input supplied
// it, so callers can log the source without exposing the name. An error is
// returned only when the flag is empty and hostnameFunc fails.
func resolveConsumerName(flagValue string, hostnameFunc func() (string, error)) (string, consumerNameSource, error) {
	if name := strings.TrimSpace(flagValue); name != "" {
		return name, consumerNameSourceFlag, nil
	}
	hostname, err := hostnameFunc()
	if err != nil {
		return "", "", fmt.Errorf("resolve consumer name: %w", err)
	}
	return hostname, consumerNameSourceHostname, nil
}

// resolveRedisEndpoint applies the standard priority for a server-side Redis
// URL: an explicit flag value, then an environment override, then
// defaultValue. It returns both the resolved endpoint and which input
// supplied it, so callers can log the source without exposing the URL.
func resolveRedisEndpoint(flagValue, envValue, defaultValue string) (string, redisEndpointSource) {
	if endpoint := strings.TrimSpace(flagValue); endpoint != "" {
		return endpoint, redisEndpointSourceFlag
	}
	if endpoint := strings.TrimSpace(envValue); endpoint != "" {
		return endpoint, redisEndpointSourceEnv
	}
	return defaultValue, redisEndpointSourceDefault
}

// postgresEndpointSource identifies which input determined a resolved
// Postgres endpoint. It is useful for diagnosing misconfiguration without
// logging the endpoint URL itself, which can contain credentials.
type postgresEndpointSource string

const (
	postgresEndpointSourceFlag postgresEndpointSource = "flag"
	postgresEndpointSourceEnv  postgresEndpointSource = "env"
)

// resolvePostgresEndpoint requires an explicit flag or environment value; never
// include the endpoint in errors or logs because it can contain credentials.
// It returns which input supplied the endpoint, so callers can log the
// source without exposing the value.
func resolvePostgresEndpoint(flagValue, envValue string) (string, postgresEndpointSource, error) {
	if endpoint := strings.TrimSpace(flagValue); endpoint != "" {
		return endpoint, postgresEndpointSourceFlag, nil
	}
	if endpoint := strings.TrimSpace(envValue); endpoint != "" {
		return endpoint, postgresEndpointSourceEnv, nil
	}
	return "", "", errors.New("--postgres-url or CAO_POSTGRES_URL is required")
}

func resolvePostgresStoreDSN(ctx context.Context, flagValue string) (string, bool, error) {
	selected, err := server.OperationalPolicySelectedFromEnv()
	if err != nil {
		return "", false, err
	}
	candidate := strings.TrimSpace(flagValue)
	if candidate == "" {
		candidate = strings.TrimSpace(os.Getenv("CAO_POSTGRES_URL"))
	}
	pgHost := strings.TrimSpace(os.Getenv("PGHOST"))
	localTarget := (candidate != "" || pgHost != "") && secretvault.IsLoopbackPostgresTarget(candidate, os.LookupEnv)
	hosted := selected || !localTarget
	dsn, source, err := secretvault.ForMode(hosted).ResolvePostgresDSN(ctx, flagValue, "CAO_POSTGRES_URL")
	if err != nil {
		if errors.Is(err, secretvault.ErrNotConfigured) {
			return "", hosted, errors.New("--postgres-url or CAO_POSTGRES_URL is required")
		}
		return "", hosted, err
	}
	commandLog.Printf("postgres endpoint resolved source=%s hosted=%t", source, hosted)
	return dsn, hosted, nil
}

func hasPostgresConfiguration(flagValue string) bool {
	if strings.TrimSpace(flagValue) != "" || strings.TrimSpace(os.Getenv("CAO_SECRET_VAULT_DIR")) != "" {
		return true
	}
	for _, name := range []string{
		"CAO_POSTGRES_URL",
		"CAO_POSTGRES_URL_FILE",
		"CAO_POSTGRES_URL_KEY_VAULT_SECRET_URL",
		"CAO_POSTGRES_URL_SECRET_NAME",
	} {
		if strings.TrimSpace(os.Getenv(name)) != "" {
			return true
		}
	}
	return false
}

func hasRedisConfiguration(redisEnv string) bool {
	if strings.TrimSpace(redisEnv) != "" {
		return true
	}
	for _, name := range []string{
		"CAO_REDIS_URL_FILE",
		"CAO_REDIS_URL_KEY_VAULT_SECRET_URL",
		"CAO_REDIS_URL_SECRET_NAME",
		"CAO_REDIS_HOST",
	} {
		if strings.TrimSpace(os.Getenv(name)) != "" {
			return true
		}
	}
	return false
}

func isLoopbackHostName(raw string) bool {
	host := strings.Trim(strings.TrimSpace(raw), "[]")
	if host == "" || strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isLoopbackURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return true
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	if parsed.Scheme == "unix" {
		return true
	}
	return isLoopbackHostName(parsed.Hostname())
}

func newPostgresStore(ctx context.Context, flagValue, namespace string) (*postgresx.Store, error) {
	endpoint, _, err := resolvePostgresStoreDSN(ctx, flagValue)
	if err != nil {
		return nil, err
	}
	store, err := postgresx.OpenWithNamespace(ctx, endpoint, namespace)
	if err != nil {
		return nil, fmt.Errorf("open provisioned postgres storage: %w", err)
	}
	return store, nil
}

// namespaceDefaultSource identifies which input determined the default value
// offered to the doctor command's --namespace flag before any explicit
// flag override. It is useful for diagnosing misconfiguration without
// logging the namespace itself.
type namespaceDefaultSource string

const (
	namespaceDefaultSourceEnv      namespaceDefaultSource = "env"
	namespaceDefaultSourceCheckout namespaceDefaultSource = "checkout"
)

// resolveNamespaceDefault prioritizes an environment override without exposing
// the namespace value in diagnostic logs.
func resolveNamespaceDefault(envValue, checkoutDefault string) (string, namespaceDefaultSource) {
	if namespace := strings.TrimSpace(envValue); namespace != "" {
		return namespace, namespaceDefaultSourceEnv
	}
	return checkoutDefault, namespaceDefaultSourceCheckout
}

// resolveIngestSource returns the ingest command's deployed dashboard
// directory from the required --source flag.
func resolveIngestSource(flagValue string) (string, error) {
	if source := strings.TrimSpace(flagValue); source != "" {
		return source, nil
	}
	return "", errors.New("ingest requires --source DIRECTORY")
}

// checkoutNamespaceDefault resolves this checkout's default dataset namespace
// once, so both --namespace registration paths below share the same
// lookup instead of each calling namespaces.DefaultNamespace independently. A
// resolution failure is logged at this shared boundary, without exposing
// the namespace value itself, so it is diagnosed the same way regardless of
// which subcommand registered the flag.
func checkoutNamespaceDefault() (string, error) {
	namespace, err := namespaces.DefaultNamespace(".")
	if err != nil {
		commandLog.Printf("checkout namespace default resolution failed")
		return "", err
	}
	return namespace, nil
}

// registerNamespaceFlag registers a --namespace flag whose default
// is CAO_DATABASE_NAMESPACE or the current checkout's namespace. A resolution failure is
// returned rather than applied immediately, so every other flag on cmd is
// still registered; callers must check the returned error inside RunE, so a
// user-supplied flag value never masks the original error behind an
// "unknown flag" one.
func registerNamespaceFlag(cmd *cobra.Command, usage string) (namespace *string, namespaceErr error) {
	namespace, _, err := registerNamespaceFlagWithEnvOverride(cmd, usage)
	return namespace, err
}

// registerNamespaceFlagWithEnvOverride also returns which input supplied the
// default, so callers can log its source without exposing the namespace value.
func registerNamespaceFlagWithEnvOverride(cmd *cobra.Command, usage string) (namespace *string, source namespaceDefaultSource, namespaceErr error) {
	checkoutNamespace, err := checkoutNamespaceDefault()
	envNamespace, envErr := namespaces.Environment(os.LookupEnv)
	defaultNamespace, defaultSource := resolveNamespaceDefault(envNamespace, checkoutNamespace)
	namespace = cmd.Flags().String("namespace", defaultNamespace, usage)
	return namespace, defaultSource, errors.Join(err, envErr)
}

// newRedisStore builds a redisx.Store from a raw Redis URL and namespace,
// consolidating the client-then-namespace-then-store construction repeated
// by every subcommand that talks to Redis directly. It logs only which
// construction stage failed, so no URL or namespace value reaches the log.
func newRedisStore(rawURL, rawNamespace string) (*redisx.Store, error) {
	client, err := redisx.New(rawURL)
	if err != nil {
		commandLog.Printf("redis store construction failed stage=client")
		return nil, err
	}
	namespace, err := namespaces.NormalizeNamespace(rawNamespace)
	if err != nil {
		commandLog.Printf("redis store construction failed stage=namespace")
		return nil, err
	}
	return redisx.NewStore(client, namespace), nil
}

// doctorStore builds the namespaced Redis store the doctor command inspects,
// tolerating a client that cannot be constructed: an unreachable or
// misconfigured endpoint is itself a finding, so the check-up still runs and
// reports why the Redis checks could not run, rather than exiting before
// producing a report. namespace is assumed already normalized by the caller.
func doctorStore(endpoint, namespace string) *redisx.Store {
	client, err := redisx.New(endpoint)
	if err != nil {
		commandLog.Printf("doctor could not construct a Redis client")
		return nil
	}
	return redisx.NewStore(client, namespace)
}

// telemetrySetupFunc matches telemetry.Setup's signature so tests can
// substitute a fake without opening real OTLP exporters or network sockets.
type telemetrySetupFunc func(ctx context.Context, version string) (telemetry.Shutdown, error)

// setupTelemetry configures tracing for one subcommand invocation and
// returns a close function every subcommand defers identically.
//
// The close function bounds shutdown to 5 seconds using a context that
// survives cancellation of ctx, because ctx is normally already cancelled by
// the signal handler that triggered shutdown. A failed flush is logged
// rather than propagated: telemetry cleanup must never mask the subcommand's
// own result.
func setupTelemetry(ctx context.Context, version string, setup telemetrySetupFunc) (func(), error) {
	shutdown, err := setup(ctx, version)
	if err != nil {
		return nil, fmt.Errorf("configure telemetry: %w", err)
	}
	return func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := shutdown(shutdownCtx); err != nil {
			commandLog.Printf("telemetry shutdown failed")
		}
	}, nil
}

// hostedTLSMode identifies whether the serve-hosted command's --cert flag
// configured a TLS certificate. It is useful for diagnosing a misconfigured
// deployment without logging the certificate or key paths.
type hostedTLSMode string

const (
	hostedTLSModeConfigured hostedTLSMode = "configured"
	hostedTLSModeDisabled   hostedTLSMode = "disabled"
)

// resolveHostedTLSMode reports whether serve-hosted's --cert flag configures
// TLS. It is a pure function, mirroring the other resolve* helpers in this
// file, so serve-hosted's flag-parsing diagnostic is testable without
// starting a listener.
func resolveHostedTLSMode(certFile string) hostedTLSMode {
	if certFile != "" {
		return hostedTLSModeConfigured
	}
	return hostedTLSModeDisabled
}

// versionSource identifies which input determined the reported
// service.version resource attribute. It is useful for diagnosing a
// mismatched build without logging the version string itself.
type versionSource string

const (
	versionSourceEnvOverride versionSource = "env-override"
	versionSourceBuildLdflag versionSource = "build-ldflag"
)

// resolveVersion applies the standard priority for the reported
// service.version: an explicit CAO_BUILD_VERSION environment override, then
// buildVersion, which is normally set by -ldflags "-X main.version=...". It
// returns the resolved version and which input supplied it, so callers can
// log the source without exposing the version value.
func resolveVersion(buildVersion, envOverride string) (string, versionSource) {
	if override := strings.TrimSpace(envOverride); override != "" {
		return override, versionSourceEnvOverride
	}
	return buildVersion, versionSourceBuildLdflag
}

func main() {
	resolved, source := resolveVersion(version, os.Getenv("CAO_BUILD_VERSION"))
	version = resolved
	commandLog.Printf("resolved build version source=%s", source)
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, errDoctorFoundProblems) || errors.Is(err, errTelemetrySmokeFailed) {
			os.Exit(1)
		}
		log.Printf("error: %v", err)
		os.Exit(1)
	}
}

// newRootCommand builds the cao-dashboard subcommand tree using cobra. It is
// a pure constructor (no global state, no side effects until Execute is
// called) so tests can build and execute a fresh tree per case.
func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "cao-dashboard",
		Short:         "cao-dashboard serves, ingests, and collects dashboard data",
		SilenceUsage:  true,
		SilenceErrors: true,
		// A bare invocation with no subcommand is a usage error, not
		// success, so cao-dashboard exits non-zero the same way it did
		// before this file used cobra.
		RunE: func(cmd *cobra.Command, args []string) error {
			names := make([]string, 0, len(cmd.Commands()))
			for _, sub := range cmd.Commands() {
				names = append(names, sub.Name())
			}
			return fmt.Errorf("usage: cao-dashboard <%s> [flags]", strings.Join(names, "|"))
		},
	}
	// The shell-completion subcommand isn't part of cao-dashboard's
	// documented interface, so keep the command surface as-is.
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(
		newMarketplaceResolveCommand(),
		newADXCommand(),
		newAdmissionCommand(),
		newAppKeyCheckCommand(),
		newServeCommand(),
		newServePagesCommand(),
		newServeHostedCommand(),
		newIngestCommand(),
		newBuildInventoryCommand(),
		newProvisionInventoryCommand(),
		newReadCommand(),
		newCollectCommand(),
		newExecuteCLICommand(),
		newHostedCLICommand(),
		newAuditCommand(),
		newDatabaseCommand(),
		newBackfillCommand(),
		newDoctorCommand(),
		newTelemetrySmokeCommand(),
		newCompileQueriesCommand(),
		newBenchmarkQueriesCommand(),
		newSimulateAPICommand(),
		newSimulateWebhooksCommand(),
	)
	return root
}

func run(arguments []string) error {
	root := newRootCommand()
	root.SetArgs(arguments)
	if target, _, err := root.Find(arguments); err == nil && target != root {
		commandLog.Printf("running subcommand=%s", target.Name())
	}
	return root.Execute()
}

// doctorBackendSource identifies which input selected the operational backend
// the doctor diagnoses. It is useful for diagnosing misconfiguration without
// logging any policy path or endpoint.
type doctorBackendSource string

const (
	doctorBackendSourcePolicy  doctorBackendSource = "policy"
	doctorBackendSourceRedis   doctorBackendSource = "redis"
	doctorBackendSourceDefault doctorBackendSource = "default"
)

// resolveDoctorBackendSource applies the doctor's backend precedence: a
// reviewed operational policy (selected explicitly or through a policy path
// variable) wins, then an explicit Redis URL flag or CAO_REDIS_URL, then the
// default Postgres-backed diagnosis.
func resolveDoctorBackendSource(policySelected bool, policyPath, marketplacePolicyPath string, redisFlagChanged bool, redisEnv string) doctorBackendSource {
	switch {
	case policySelected || strings.TrimSpace(policyPath) != "" || strings.TrimSpace(marketplacePolicyPath) != "":
		return doctorBackendSourcePolicy
	case redisFlagChanged || strings.TrimSpace(redisEnv) != "":
		return doctorBackendSourceRedis
	default:
		return doctorBackendSourceDefault
	}
}

// newDoctorCommand builds the read-only diagnostic check-up subcommand.
//
// It reports rather than repairs, and it exits non-zero when it found a
// breaking condition so it is usable as a deployment gate as well as by a
// person or an agent reading the report.
func newDoctorCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "run a read-only check-up of operational state, canonical data, queries, and collection",
	}
	redisURL := cmd.Flags().String("redis-url", "", "server-side Redis URL; defaults to CAO_REDIS_URL then "+defaultRedisURL)
	namespace, namespaceDefaultSource, namespaceErr := registerNamespaceFlagWithEnvOverride(cmd, "dataset namespace; operational namespace defaults to the same value")
	databaseQueries := cmd.Flags().String("database-queries",
		"../dashboard/site/src/data/queries/database.json", "canonical database projection queries")
	format := cmd.Flags().String("format", "text", "report format: text or json")
	deep := cmd.Flags().Bool("deep", false, "additionally read every source to confirm stored rows decode")
	strict := cmd.Flags().Bool("strict", false, "exit non-zero on warnings as well as failures")
	timeout := cmd.Flags().Duration("timeout", 10*time.Second, "per-check timeout")
	postgresURL := cmd.Flags().String("postgres-url", "", "Postgres dashboard entity store URL; defaults to CAO_POSTGRES_URL")
	cmd.RunE = func(*cobra.Command, []string) error {
		if namespaceErr != nil {
			return namespaceErr
		}
		commandLog.Printf("doctor resolved namespace default source=%s", namespaceDefaultSource)
		endpoint, endpointSource := resolveRedisEndpoint(*redisURL, os.Getenv("CAO_REDIS_URL"), defaultRedisURL)
		commandLog.Printf("doctor resolved redis endpoint source=%s", endpointSource)
		namespace := strings.TrimSpace(*namespace)
		if namespace == "" {
			return errors.New("namespace is required")
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		check := doctor.Doctor{
			RedisURL:            endpoint,
			Namespace:           namespace,
			DatabaseQueriesPath: *databaseQueries,
			Version:             version,
			Deep:                *deep,
			Timeout:             *timeout,
			Backend:             "postgres",
		}
		databaseNamespace := namespace
		selected, selectionErr := server.OperationalPolicySelectedFromEnv()
		if selectionErr != nil {
			return selectionErr
		}
		backendSource := resolveDoctorBackendSource(
			selected, os.Getenv("CAO_POLICY_PATH"), os.Getenv("CAO_MARKETPLACE_POLICY_PATH"),
			cmd.Flags().Changed("redis-url"), firstNonEmptyDoctorRedisEnv())
		commandLog.Printf("doctor resolved backend source=%s", backendSource)
		switch backendSource {
		case doctorBackendSourcePolicy:
			check.Hosted = true
			if cmd.Flags().Changed("namespace") {
				return errors.New("--namespace cannot override a reviewed operational-store namespace")
			}
			settings, provider, selectionErr := server.NewOperationalDiagnosticsFromEnv(ctx)
			if selectionErr != nil && settings.Backend == "" {
				return selectionErr
			}
			check.Backend = settings.Backend
			check.Namespace = settings.Namespace
			check.RedisURL = settings.RedisURL
			databaseNamespace = settings.DatabaseNamespace
			if check.Backend != "redis" && cmd.Flags().Changed("redis-url") {
				if provider != nil {
					_ = provider.Close()
				}
				return errors.New("non-Redis operational-store cannot use Redis flags; diagnose live memory state in its owning process")
			}
			if provider != nil {
				check.Store = provider
				if redisStore, ok := provider.(*redisx.Store); ok {
					check.RedisStore = server.NewRedisProviderDiagnostics(redisStore)
				}
			}
		case doctorBackendSourceRedis:
			check.Backend = "redis"
			if cmd.Flags().Changed("redis-url") {
				check.Hosted = !isLoopbackURL(*redisURL)
				if check.Hosted && secretvault.RedisURLHasPassword(*redisURL) {
					return errors.New("--redis-url must not embed credentials for non-loopback targets; configure Redis credentials in a secure vault")
				}
			} else {
				hosted := !isLoopbackURL(os.Getenv("CAO_REDIS_URL")) ||
					(strings.TrimSpace(os.Getenv("CAO_REDIS_URL")) == "" && !isLoopbackHostName(os.Getenv("CAO_REDIS_HOST")))
				resolvedEndpoint, redisErr := secretvault.ForMode(hosted).ResolveRedisURL(
					ctx, "CAO_REDIS_URL", "CAO_REDIS_HOST", "CAO_REDIS_PORT", "CAO_REDIS_USERNAME", "CAO_REDIS_PASSWORD", false,
				)
				if redisErr != nil && !errors.Is(redisErr, secretvault.ErrNotConfigured) {
					return redisErr
				}
				if resolvedEndpoint != "" {
					endpoint = resolvedEndpoint
					check.RedisURL = endpoint
					hosted = !isLoopbackURL(endpoint)
				}
				check.Hosted = hosted
			}
			namespace, err := namespaces.NormalizeNamespace(namespace)
			if err != nil {
				return err
			}
			check.Namespace = namespace
			maxRedisBytes, err := server.RedisMaxBytesFromEnv(0)
			if err != nil {
				return err
			}
			provider := doctorStore(endpoint, namespace)
			if provider != nil {
				if err := provider.SetMaxMemoryBytes(maxRedisBytes); err != nil {
					return err
				}
				check.Store, check.RedisStore = provider, server.NewRedisProviderDiagnostics(provider)
			}
		default:
			check.RedisURL = ""
			check.Namespace, _ = resolveNamespaceDefault(os.Getenv("CAO_OPERATIONAL_NAMESPACE"), namespace)
			if dsn, hosted, err := resolvePostgresStoreDSN(ctx, *postgresURL); err == nil {
				check.Hosted = hosted
				config, err := server.PostgresOperationalConfigFromEnv()
				if err != nil {
					return err
				}
				store, err := postgres.Open(ctx, dsn, check.Namespace, config)
				if err == nil {
					check.Store = store
				}
			} else if hasPostgresConfiguration(*postgresURL) {
				return err
			}
		}
		if check.Store != nil {
			defer func() { _ = check.Store.Close() }()
		}
		if hasPostgresConfiguration(*postgresURL) {
			database, dbErr := newPostgresStore(ctx, *postgresURL, databaseNamespace)
			if dbErr == nil {
				check.Postgres = database
				defer func() { _ = database.Close() }()
			}
		}
		report := check.Run(ctx)
		if err := doctor.Render(cmd.OutOrStdout(), report, *format); err != nil {
			return err
		}
		if report.Failed(*strict) {
			// main recognizes this sentinel and exits without adding a
			// redundant error line, so the report remains the whole output.
			return errDoctorFoundProblems
		}
		return nil
	}
	return cmd
}

func firstNonEmptyDoctorRedisEnv() string {
	if hasRedisConfiguration(os.Getenv("CAO_REDIS_URL")) {
		return "configured"
	}
	return ""
}

func newTelemetrySmokeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "otel-smoke",
		Short: "verify that a live CAO request is indexed by OpenObserve",
	}
	readinessURL := cmd.Flags().String(
		"cao-readiness-url",
		"http://127.0.0.1:8080/api/readiness",
		"live CAO readiness URL",
	)
	traceStream := cmd.Flags().String("trace-stream", "default", "OpenObserve trace stream")
	requireMetrics := cmd.Flags().Bool(
		"require-metrics",
		false,
		"require readable go.memory.allocated and go.goroutine.count metric streams",
	)
	timeout := cmd.Flags().Duration("timeout", 30*time.Second, "whole smoke-test timeout")
	pollInterval := cmd.Flags().Duration("poll-interval", time.Second, "OpenObserve trace lookup interval")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		hosted := !isLoopbackURL(*readinessURL) ||
			!isLoopbackURL(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")) ||
			!isLoopbackURL(os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT")) ||
			!isLoopbackURL(os.Getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"))
		vault := secretvault.ForMode(hosted)
		otlpHeaders, _, err := vault.ResolveString(ctx, secretvault.Spec{Name: "OTEL_EXPORTER_OTLP_HEADERS", TrimSpace: true})
		if err != nil {
			return err
		}
		traceHeaders, _, err := vault.ResolveString(ctx, secretvault.Spec{Name: "OTEL_EXPORTER_OTLP_TRACES_HEADERS", TrimSpace: true})
		if err != nil {
			return err
		}
		metricHeaders, _, err := vault.ResolveString(ctx, secretvault.Spec{Name: "OTEL_EXPORTER_OTLP_METRICS_HEADERS", TrimSpace: true})
		if err != nil {
			return err
		}
		report, err := telemetry.RunSmoke(ctx, telemetry.SmokeConfig{
			CAOReadinessURL:    *readinessURL,
			OTELSDKDisabled:    os.Getenv("OTEL_SDK_DISABLED"),
			OTLPEndpoint:       os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
			OTLPHeaders:        otlpHeaders,
			OTLPTraceEndpoint:  os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"),
			OTLPTraceHeaders:   traceHeaders,
			OTLPMetricEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"),
			OTLPMetricHeaders:  metricHeaders,
			TraceStream:        *traceStream,
			RequireMetrics:     *requireMetrics,
			Timeout:            *timeout,
			PollInterval:       *pollInterval,
		})
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			return err
		}
		if !report.Passed {
			return errTelemetrySmokeFailed
		}
		return nil
	}
	return cmd
}

func newServeHostedCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve-hosted",
		Short: "serve the dashboard and admit webhook deliveries",
	}
	listen := cmd.Flags().String("listen", "127.0.0.1:8080", "listen address; non-loopback listeners require TLS")
	healthListen := cmd.Flags().String("health-listen", "",
		"optional plaintext listener for container platform probes (/startupz, /livez, /readyz); serves only redacted health and must not be exposed through ingress")
	operationalStore := cmd.Flags().String("operational-store", "", "require redis, memory, or postgres to match the reviewed host policy; does not override policy")
	cert := cmd.Flags().String("cert", "", "TLS certificate PEM file required for a non-loopback listener")
	key := cmd.Flags().String("key", "", "TLS private key PEM file required for a non-loopback listener")
	siteDirectory := cmd.Flags().String("site", "", "serve a built dashboard directory from disk instead of embedded resources")
	databaseQueries := cmd.Flags().String("database-queries", "", "canonical database projection queries (default: selected dashboard resources)")
	dashboardQueries := cmd.Flags().String("dashboard-queries", "", "materialized dashboard query definitions (default: selected dashboard resources)")
	agentCatalog := cmd.Flags().String("agent-catalog", "", "materialized read-only agent catalog (default: selected dashboard resources)")
	mcpContract := cmd.Flags().String("mcp-contract", "", "shared MCP tool contract (default: selected dashboard resources)")
	mcpEnabled := cmd.Flags().Bool("mcp-enabled", false, "serve the read-only MCP endpoint at /mcp")
	experimental := cmd.Flags().Bool("experimental", false, "enable experimental server features")
	hostedCLIActions := cmd.Flags().Bool("hosted-cli-actions", false,
		"accept CLI action commands from authorized administrators into the hosted queue drained by execute-cli")
	localDevelopment := cmd.Flags().Bool("local-development", false, "permit explicitly selected local execution profiles on loopback only")
	cliActionsCatalog := cmd.Flags().String("cli-actions-catalog", "",
		"dashboard document declaring the CLI actions accepted by --hosted-cli-actions")
	cmd.RunE = func(*cobra.Command, []string) error {
		resolveServeResources(cmd, *siteDirectory)
		if *hostedCLIActions && !*experimental {
			return errors.New("--hosted-cli-actions requires --experimental")
		}
		if *localDevelopment && !*hostedCLIActions {
			return errors.New("--local-development requires --hosted-cli-actions")
		}
		commandLog.Printf("serve-hosted flags parsed tls=%s hosted_cli_actions=%t", resolveHostedTLSMode(*cert), *hostedCLIActions)
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		closeTelemetry, err := setupTelemetry(ctx, version, telemetry.SetupHosted)
		if err != nil {
			return err
		}
		defer closeTelemetry()
		app, err := server.NewHostedAppFromEnv(
			ctx, *listen, *cert, *key, *siteDirectory, *dashboardQueries, *databaseQueries,
			*mcpEnabled, *agentCatalog, *mcpContract,
			log.New(os.Stderr, "cao-dashboard: ", log.LstdFlags),
			*operationalStore,
		)
		if err != nil {
			return err
		}
		if *healthListen != "" {
			if err := app.SetPlatformHealthListen(*healthListen); err != nil {
				return err
			}
		}
		if *hostedCLIActions {
			config, err := server.HostedCLIConfigFromEnv(*cliActionsCatalog)
			if err != nil {
				return err
			}
			config.LocalDevelopment = *localDevelopment
			if err := app.EnableHostedCLIActions(ctx, config); err != nil {
				return err
			}
		}
		return app.Serve(ctx)
	}
	return cmd
}

// actionsEnvironment holds the GitHub Actions environment variables the
// serve command forwards into server.Config. It is built by
// resolveActionsEnvironment rather than read inline, so the presence of each
// variable is independently testable without exposing the values themselves
// in a log line.
type actionsEnvironment struct {
	Token      string
	Actor      string
	Repository string
	APIURL     string
}

// resolveActionsEnvironment reads the GitHub Actions environment variables
// serve forwards into server.Config. It is a pure function over getenv, so
// the resolution is testable with a fake environment rather than mutating
// the real process environment.
func resolveActionsEnvironment(getenv func(string) string) actionsEnvironment {
	return actionsEnvironment{
		Token:      getenv("GITHUB_TOKEN"),
		Actor:      getenv("GITHUB_ACTOR"),
		Repository: getenv("GITHUB_REPOSITORY"),
		APIURL:     getenv("GITHUB_API_URL"),
	}
}

// present reports which of the resolved GitHub Actions environment variables
// are non-empty, formatted for a log line. It never includes the variables'
// values, only whether each was set.
func (e actionsEnvironment) present() string {
	return fmt.Sprintf("token=%t actor=%t repository=%t api_url=%t",
		e.Token != "", e.Actor != "", e.Repository != "", e.APIURL != "")
}

func configureLocalCollection(config *server.Config) error {
	collector, err := server.CollectorConfigFromEnv()
	if err != nil {
		return err
	}
	if collector == nil {
		return nil
	}
	if strings.TrimSpace(config.SourceDirectory) != "" || strings.TrimSpace(os.Getenv("CAO_SOURCE_DIRECTORY")) != "" {
		return errors.New("collection and snapshot ingestion are alternatives; configure only one")
	}
	webhookSecret := os.Getenv("CAO_GITHUB_WEBHOOK_SECRET")
	if len(webhookSecret) < 32 {
		return errors.New("CAO_GITHUB_WEBHOOK_SECRET must contain at least 32 characters")
	}
	// Local serving owns its acquisition loop unless workers were explicitly
	// configured or this process was selected as an admission-only gateway.
	if !collector.AdmitOnly && strings.TrimSpace(os.Getenv("CAO_COLLECT_WORKERS")) == "" {
		collector.Workers = 1
	}
	config.Collector = collector
	config.WebhookSecret = webhookSecret
	return nil
}

func newServeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "serve dashboard data locally from Postgres",
		Args:  cobra.NoArgs,
	}
	redisURL := cmd.Flags().String("redis-url", defaultRedisURL, "explicitly opt in to Redis operational state instead of Postgres")
	postgresURL := cmd.Flags().String("postgres-url", "", "Postgres dashboard storage URL; defaults to CAO_POSTGRES_URL")
	namespace, namespaceErr := registerNamespaceFlag(cmd, "canonical dataset namespace; operational namespace defaults to the same value")
	siteDirectory := cmd.Flags().String("site", "", "serve a built dashboard directory from disk instead of embedded resources")
	listen := cmd.Flags().String("listen", "127.0.0.1:8443", "loopback HTTP listen address; HTTPS when --cert and --key are set")
	cert := cmd.Flags().String("cert", "", "optional TLS certificate PEM file")
	key := cmd.Flags().String("key", "", "optional TLS private key PEM file")
	accessToken := cmd.Flags().String("access-token", "", "dashboard access token (default CAO_DASHBOARD_ACCESS_TOKEN; generated when both are omitted)")
	source := cmd.Flags().String("source", "", "deployed dashboard directory to ingest before serving")
	databaseQueries := cmd.Flags().String("database-queries", "", "canonical database projection queries (default: selected dashboard resources)")
	dashboardQueries := cmd.Flags().String("dashboard-queries", "", "materialized dashboard query definitions (default: selected dashboard resources)")
	agentCatalog := cmd.Flags().String("agent-catalog", "", "materialized read-only agent catalog (default: selected dashboard resources)")
	mcpContract := cmd.Flags().String("mcp-contract", "", "shared MCP tool contract (default: selected dashboard resources)")
	mcpEnabled := cmd.Flags().Bool("mcp-enabled", false, "serve the read-only MCP endpoint at /mcp")
	operatorConfigPath := cmd.Flags().String("operator-config", "", "private native maintenance adapter configuration")
	exitOnStdinClose := cmd.Flags().Bool("exit-on-stdin-close", false, "stop local serving when the owning CLI closes stdin")
	sessionArchiveStdin := cmd.Flags().Bool("session-archive-stdin", false,
		"accept the owning CLI's local session archive capture requests as JSON lines on stdin (requires --exit-on-stdin-close)")
	cmd.RunE = func(_ *cobra.Command, args []string) error {
		resolveServeResources(cmd, *siteDirectory)
		if *sessionArchiveStdin && !*exitOnStdinClose {
			return errors.New("--session-archive-stdin requires --exit-on-stdin-close")
		}
		if namespaceErr != nil {
			return namespaceErr
		}
		selected, selectionErr := server.OperationalPolicySelectedFromEnv()
		if selectionErr != nil {
			return selectionErr
		}
		if selected {
			return errors.New("reviewed operational-store selection requires serve-hosted or an external OAuth host; local bearer serve cannot override it")
		}
		operator, err := readOperatorConfig(*operatorConfigPath)
		if err != nil {
			return err
		}
		if err := server.ValidateListen(*listen, *cert, *key); err != nil {
			return err
		}
		if _, _, err := resolvePostgresStoreDSN(cmd.Context(), *postgresURL); err != nil {
			return err
		}
		commandLog.Printf("serve flags parsed tls=%t source_ingestion=%t", *cert != "", *source != "")
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		archiveLogger := log.New(os.Stderr, "cao-dashboard: ", log.LstdFlags)
		var archiveRequests chan sessionArchiveCaptureRequest
		if *sessionArchiveStdin {
			archiveRequests = make(chan sessionArchiveCaptureRequest, 1)
			go func() {
				readSessionArchiveRequests(cmd.InOrStdin(), archiveRequests, archiveLogger)
				stop()
			}()
		} else if *exitOnStdinClose {
			go func() {
				_, _ = io.Copy(io.Discard, cmd.InOrStdin())
				stop()
			}()
		}
		closeTelemetry, err := setupTelemetry(ctx, version, telemetry.Setup)
		if err != nil {
			return err
		}
		defer closeTelemetry()
		configure := func() (server.Config, error) {
			definitions, err := server.ParseDashboardQueries(*dashboardQueries)
			if err != nil {
				return server.Config{}, err
			}
			actionsEnv := resolveActionsEnvironment(os.Getenv)
			commandLog.Printf("serve resolved actions environment %s", actionsEnv.present())
			config := server.Config{
				Listen:               *listen,
				SiteDirectory:        *siteDirectory,
				CertFile:             *cert,
				KeyFile:              *key,
				AccessToken:          resolveAccessToken(*accessToken, os.Getenv("CAO_DASHBOARD_ACCESS_TOKEN")),
				SourceDirectory:      *source,
				DatabaseQueriesPath:  *databaseQueries,
				DashboardQueries:     definitions,
				DashboardQueriesPath: *dashboardQueries,
				AgentCatalogPath:     *agentCatalog,
				MCPContractPath:      *mcpContract,
				MCPEnabled:           *mcpEnabled,
				BuildRevision:        revision,
				GitHubActionsToken:   actionsEnv.Token,
				GitHubActionsActor:   actionsEnv.Actor,
				ActionsRepository:    actionsEnv.Repository,
				GitHubAPIURL:         actionsEnv.APIURL,
				Logger:               log.New(os.Stderr, "cao-dashboard: ", log.LstdFlags),
				OperatorActions:      operator,
			}
			if operator != nil {
				// Ambient local credentials are not an Actions identity
				// admitted through the MCP endpoint.
				config.GitHubActionsToken, config.GitHubActionsActor = "", ""
			}
			if err := configureLocalCollection(&config); err != nil {
				return server.Config{}, err
			}
			return config, nil
		}
		var store operational.Store
		if cmd.Flags().Changed("redis-url") {
			store, err = newRedisStore(*redisURL, *namespace)
		} else {
			dsn, _, resolveErr := resolvePostgresStoreDSN(ctx, *postgresURL)
			if resolveErr != nil {
				return resolveErr
			}
			config, configErr := server.PostgresOperationalConfigFromEnv()
			if configErr != nil {
				return configErr
			}
			namespace, _ := resolveNamespaceDefault(os.Getenv("CAO_OPERATIONAL_NAMESPACE"), *namespace)
			store, err = postgres.Open(ctx, dsn, namespace, config)
		}
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()
		database, err := newPostgresStore(ctx, *postgresURL, *namespace)
		if err != nil {
			return err
		}
		defer func() { _ = database.Close() }()
		config, err := configure()
		if err != nil {
			return err
		}
		config.Database = database
		app, err := server.New(ctx, store, config)
		if err != nil {
			return err
		}
		if archiveRequests != nil {
			go serveSessionArchiveRequests(ctx, app, archiveRequests, archiveLogger)
		}
		return app.Serve(ctx)
	}
	return cmd
}

func newIngestCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ingest",
		Short: "ingest a deployed dashboard directory into Postgres",
		Args:  cobra.NoArgs,
	}
	postgresURL := cmd.Flags().String("postgres-url", "", "Postgres dashboard entity store URL; defaults to CAO_POSTGRES_URL")
	namespace, namespaceErr := registerNamespaceFlag(cmd, "canonical Postgres dataset namespace")
	source := cmd.Flags().String("source", "", "deployed dashboard directory")
	databaseQueries := cmd.Flags().String("database-queries", "../dashboard/site/src/data/queries/database.json", "canonical database projection queries")
	stream := cmd.Flags().Bool("stdin", false, "Accept JSONL ingestion requests on stdin, reusing the database connection pool")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if namespaceErr != nil {
			return namespaceErr
		}
		ctx := cmd.Context()
		_, hosted, err := resolvePostgresStoreDSN(ctx, *postgresURL)
		if err != nil {
			return err
		}
		resolvedSource, err := resolveIngestSource(*source)
		if err != nil {
			return err
		}
		commandLog.Printf("ingest flags parsed")
		telemetryFn := telemetry.Setup
		if hosted {
			telemetryFn = telemetry.SetupHosted
		}
		closeTelemetry, err := setupTelemetry(ctx, version, telemetryFn)
		if err != nil {
			return err
		}
		defer closeTelemetry()
		database, err := newPostgresStore(ctx, *postgresURL, *namespace)
		if err != nil {
			return err
		}
		defer func() { _ = database.Close() }()
		run := func(ctx context.Context, request ingestStreamRequest) (ingest.Result, error) {
			if request.Mode == "run-bundles" {
				return ingest.RunBundles(ctx, database, resolvedSource, ingest.Options{DatabaseQueriesPath: *databaseQueries})
			}
			return ingest.Run(ctx, database, resolvedSource, ingest.Options{DatabaseQueriesPath: *databaseQueries})
		}
		if *stream {
			return runIngestStream(ctx, cmd.InOrStdin(), cmd.OutOrStdout(), run)
		}
		result, err := run(ctx, ingestStreamRequest{Type: "ingest", Mode: "snapshot"})
		if err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
	}
	return cmd
}

// workerStopReason classifies why the collection worker's Run loop returned,
// so callers can log the outcome without duplicating this decision.
type workerStopReason string

const (
	workerStopReasonClean    workerStopReason = "clean"
	workerStopReasonShutdown workerStopReason = "shutdown"
	workerStopReasonError    workerStopReason = "error"
)

// classifyWorkerStop applies the standard priority for interpreting
// worker.Run's returned error: a nil error is a clean exit, an error
// alongside a cancelled context means the process is shutting down and the
// error is expected, and any other error is a real failure the caller must
// propagate. It returns the resolved reason and whether the caller should
// propagate runErr, so this decision is testable without starting a worker.
func classifyWorkerStop(runErr, ctxErr error) (workerStopReason, bool) {
	if runErr == nil {
		return workerStopReasonClean, false
	}
	if ctxErr != nil {
		return workerStopReasonShutdown, false
	}
	return workerStopReasonError, true
}

// newCollectCommand builds the collection worker role subcommand. It is the
// same binary as the server, started with a different role, so collection
// scales independently without a second deployment artifact.
// newExecuteCLICommand drains the hosted CLI action queue. Each command runs
// with a single-use, repository-scoped GitHub App installation token that is
// revoked as soon as the command exits.
func newExecuteCLICommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "execute-cli",
		Short: "execute queued hosted CLI actions with single-use GitHub App tokens",
	}
	owner := cmd.Flags().String("owner", "", "executor lease owner; defaults to the hostname")
	acknowledgeRecovery := cmd.Flags().Bool("acknowledge-recovery", false,
		"resume claiming after commands interrupted by a previous executor were marked failed")
	prefetch := cmd.Flags().Int("prefetch", 2, "queued commands whose tokens are minted ahead of execution; 0 disables")
	maxPooled := cmd.Flags().Int("max-pooled-tokens", 8, "unused pre-minted tokens held at once; 0 disables pooling")
	localDevelopment := cmd.Flags().Bool("local-development", false, "permit explicitly selected development-only execution profiles with PostgreSQL storage")
	cmd.RunE = func(*cobra.Command, []string) error {
		if *prefetch < 0 || *maxPooled < 0 {
			return errors.New("--prefetch and --max-pooled-tokens must not be negative")
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		closeTelemetry, err := setupTelemetry(ctx, version, telemetry.SetupHosted)
		if err != nil {
			return err
		}
		defer closeTelemetry()
		name, _, err := resolveConsumerName(*owner, os.Hostname)
		if err != nil {
			return err
		}
		executor, err := server.NewHostedCLIExecutorFromEnv(ctx, server.HostedCLIExecutorOptions{
			Owner:               fmt.Sprintf("%s/%d", name, os.Getpid()),
			AcknowledgeRecovery: *acknowledgeRecovery,
			Prefetch:            *prefetch,
			MaxPooledTokens:     *maxPooled,
			LocalDevelopment:    *localDevelopment,
			Logger:              log.New(os.Stderr, "cao-dashboard: ", log.LstdFlags),
		})
		if err != nil {
			return err
		}
		defer func() { _ = executor.Close() }()
		runErr := executor.Run(ctx)
		if runErr != nil && ctx.Err() != nil && errors.Is(runErr, context.Canceled) {
			return nil
		}
		return runErr
	}
	return cmd
}

func newCollectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "collect",
		Short: "lease tasks, collect repositories, and project",
	}
	databaseQueries := cmd.Flags().String("database-queries",
		"../dashboard/site/src/data/queries/database.json", "canonical database projection queries")
	consumer := cmd.Flags().String("consumer", "", "consumer name; defaults to the hostname")
	cmd.RunE = func(*cobra.Command, []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		closeTelemetry, err := setupTelemetry(ctx, version, telemetry.SetupHosted)
		if err != nil {
			return err
		}
		defer closeTelemetry()
		collector, err := server.NewCollectorFromEnv(ctx, *databaseQueries)
		if err != nil {
			return err
		}
		name, nameSource, err := resolveConsumerName(*consumer, os.Hostname)
		if err != nil {
			return err
		}
		worker := collector.Worker(name)
		commandLog.Printf("collect resolved consumer name source=%s", nameSource)
		log.Printf("collection worker %s started", name)
		runErr := worker.Run(ctx)
		reason, propagate := classifyWorkerStop(runErr, ctx.Err())
		commandLog.Printf("collect worker stopped reason=%s", reason)
		if propagate {
			return runErr
		}
		return nil
	}
	return cmd
}

// backfillMode identifies which action newBackfillCommand's RunE performs.
// It is useful for diagnosing backfill runs without duplicating the
// replay-only flag value in log output.
type backfillMode string

const (
	backfillModeReplayOnly backfillMode = "replay-only"
	backfillModeFull       backfillMode = "full"
)

// resolveBackfillMode applies the standard priority for backfill's action:
// when replayOnly is true, only the evidence lake is replayed without
// contacting GitHub; otherwise a full cold start enumerates installations
// and seeds tasks. It returns the resolved mode so callers can log it.
func resolveBackfillMode(replayOnly bool) backfillMode {
	if replayOnly {
		return backfillModeReplayOnly
	}
	return backfillModeFull
}

// newBackfillCommand builds the cold-start subcommand. It performs cold
// start and exits. It is safe to re-run: a populated evidence lake is
// replayed without GitHub requests, and enrollment and queue writes are
// idempotent.
func newBackfillCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backfill",
		Short: "cold start: replay the lake, enumerate installations, seed tasks",
	}
	databaseQueries := cmd.Flags().String("database-queries",
		"../dashboard/site/src/data/queries/database.json", "canonical database projection queries")
	replayOnly := cmd.Flags().Bool("replay-only", false,
		"reproject the evidence lake without contacting GitHub")
	repositoriesOnly := cmd.Flags().Bool("repositories-only", false,
		"refresh App installations and queue repository-list reconciliation without replaying history")
	cmd.MarkFlagsMutuallyExclusive("replay-only", "repositories-only")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		closeTelemetry, err := setupTelemetry(ctx, version, telemetry.SetupHosted)
		if err != nil {
			return err
		}
		defer closeTelemetry()
		collector, err := server.NewCollectorFromEnv(ctx, *databaseQueries)
		if err != nil {
			return err
		}
		if *repositoriesOnly {
			result, err := collector.RepositoryDiscovery().Refresh(ctx)
			if err != nil {
				return err
			}
			report, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(report))
			return nil
		}
		backfill := collector.Backfill()
		mode := resolveBackfillMode(*replayOnly)
		commandLog.Printf("backfill resolved mode=%s", mode)
		if mode == backfillModeReplayOnly {
			result, err := backfill.Replay(ctx)
			if err != nil {
				return err
			}
			log.Printf("replayed evidence lake revision=%d", result.Revision)
			return nil
		}
		state, err := backfill.Run(ctx)
		if err != nil {
			return err
		}
		report, err := json.MarshalIndent(state, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(report))
		return nil
	}
	return cmd
}

// resolveAccessToken prefers the explicit flag; the environment lets a parent
// process keep the capability out of argv and stable across restarts.
func resolveAccessToken(flagValue, environment string) string {
	if flagValue != "" {
		return flagValue
	}
	return environment
}
