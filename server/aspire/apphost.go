// Aspire Go AppHost for the local CAO dashboard server.
//
// In run mode it orchestrates the same topology as `gh cao dashboard` for local
// development and debugging: a PostgreSQL container, the one-shot
// `cao-dashboard database provision-local` role and schema bootstrap, the
// dashboard site build, and `cao-dashboard serve` with OTLP telemetry sent to
// the Aspire dashboard. Kind mode uses the same Kubernetes evaluation helper
// as Docker Desktop. In publish mode (publish.go) it is the source of the
// Azure Container Apps infrastructure that `gh cao deploy generate` wraps in an
// offline review bundle. See docs/aspire.md.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"apphost/modules/aspire"
)

const (
	postgresImageTag   = "16-alpine"
	postgresAdminUser  = "cao_bootstrap"
	postgresDatabase   = "cao_dashboard"
	postgresDataVolume = "cao-aspire-postgres-data"
	defaultNamespace   = "aspire"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	builder, err := aspire.CreateBuilder()
	if err != nil {
		return fmt.Errorf("create Aspire builder: %s", aspire.FormatError(err))
	}
	appHostDirectory, err := builder.AppHostDirectory()
	if err != nil {
		return fmt.Errorf("resolve AppHost directory: %s", aspire.FormatError(err))
	}
	layout := newRepositoryLayout(appHostDirectory)
	publishing, err := builder.ExecutionContext().IsPublishMode()
	if err != nil {
		return fmt.Errorf("resolve execution context: %s", aspire.FormatError(err))
	}
	if publishing {
		profile, err := resolvePublishProfile(os.Getenv)
		if err != nil {
			return err
		}
		configurePublish(builder, layout, profile)
		return buildAndRun(builder)
	}

	switch os.Getenv("CAO_ASPIRE_MODE") {
	case "", "dashboard":
	case "kind":
		configureKind(builder, layout, firstNonEmpty(os.Getenv("CAO_LOCAL_KIND_CLUSTER"), "cao-local"))
		return buildAndRun(builder)
	default:
		return fmt.Errorf("CAO_ASPIRE_MODE must be dashboard or kind")
	}

	// Ephemeral runs (CI integration tests) use a session-lifetime container
	// without a data volume, so they never share state with a developer's
	// persistent database and leave nothing behind after `aspire stop`.
	ephemeral := os.Getenv("CAO_ASPIRE_EPHEMERAL_POSTGRES") != ""
	// An external server replaces the container on hosts that cannot run
	// containers, such as the gh-aw agent sandbox.
	external, err := resolveExternalPostgres(os.Getenv)
	if err != nil {
		return err
	}
	if external == nil && !ephemeral {
		if err := rejectLegacyAdminPassword(layout.legacyAdminPasswordFile()); err != nil {
			return err
		}
	}
	// provision-local resets the runtime role password on every run and
	// accepts only 64 lowercase hex characters, which Aspire's generated
	// parameters cannot produce, so this one value stays AppHost-generated.
	runtimePassword, err := randomHex(32)
	if err != nil {
		return err
	}

	mode, err := resolveCollectorMode(os.Getenv)
	if err != nil {
		return err
	}
	namespaceValue, err := resolveNamespace(os.Getenv, mode)
	if err != nil {
		return err
	}
	var collector nativeCollector
	switch mode {
	case collectorSimulator:
		collector, err = simulatorCollector(os.Getenv, layout.collectorDirectory(), time.Now())
	case collectorGitHub:
		collector, err = githubCollector(os.Getenv, layout)
	case collectorOff:
	}
	if err != nil {
		return err
	}

	namespace := builder.AddParameter("namespace", &aspire.AddParameterOptions{Value: &namespaceValue})
	var postgresUser, postgresPassword aspire.ParameterResource
	if external != nil {
		postgresUser = builder.AddParameter("postgres-user", &aspire.AddParameterOptions{Value: &external.user})
		postgresPassword = builder.AddParameter("postgres-password",
			&aspire.AddParameterOptions{Value: &external.password, Secret: ptr(true)})
	} else {
		postgresUser = builder.AddParameter("postgres-user", &aspire.AddParameterOptions{Value: ptr(postgresAdminUser)})
		// The persistent data volume keeps the role it initialized, so Aspire
		// persists the generated password in the AppHost secret store.
		// Ephemeral runs get a fresh value that is never stored.
		postgresPassword = generatedSecret(builder, "postgres-password", !ephemeral)
	}
	runtimeSecret := builder.AddParameter("postgres-runtime-password",
		&aspire.AddParameterOptions{Value: &runtimePassword, Secret: ptr(true)})
	accessSecret := generatedSecret(builder, "dashboard-access-token", false)

	var database aspire.PostgresDatabaseResource
	var adminURL, runtimeURL *aspire.ReferenceExpression
	if external != nil {
		adminURL = aspire.RefExpr(external.connectionFormat("%s:%s", "sslmode=disable"),
			postgresUser, postgresPassword)
		runtimeURL = aspire.RefExpr(external.connectionFormat("cao_dashboard_runtime:%s", "search_path=cao&sslmode=disable"),
			runtimeSecret)
	} else {
		// Mirror the CLI-managed container: PostgreSQL 16, the bootstrap
		// administrator and database, and the raised lock table the canonical
		// stores need during bootstrap.
		postgres := builder.AddPostgres("postgres",
			aspire.AddPostgresUserName(postgresUser), aspire.AddPostgresPassword(postgresPassword)).
			WithImageTag(postgresImageTag).
			WithArgs([]string{"-c", "max_locks_per_transaction=512"})
		if !ephemeral {
			postgres.WithDataVolume(&aspire.WithDataVolumeOptions{Name: ptr(postgresDataVolume)}).
				WithLifetime(aspire.ContainerLifetimePersistent)
		}
		database = postgres.AddDatabase("cao-dashboard-db",
			&aspire.AddDatabaseOptions{DatabaseName: ptr(postgresDatabase)})

		// provision-local only accepts a loopback IP literal, so the URL is built
		// from 127.0.0.1 and the allocated host port rather than the "localhost"
		// connection string Aspire publishes.
		adminURL = aspire.RefExpr("postgres://%s:%s@127.0.0.1:%s/%s?sslmode=disable",
			postgresUser, postgresPassword, postgres.Port(), postgresDatabase)
		runtimeURL = aspire.RefExpr("postgres://cao_dashboard_runtime:%s@127.0.0.1:%s/%s?search_path=cao&sslmode=disable",
			runtimeSecret, postgres.Port(), postgresDatabase)
	}

	goOptions := &aspire.AddGoAppOptions{PackagePath: ptr("./cmd/cao-dashboard")}
	if os.Getenv("CAO_ASPIRE_DEBUG_BUILD") != "" {
		// Disable optimizations so Delve breakpoints and locals are reliable.
		goOptions.GcFlags = ptr("all=-N -l")
	}

	provision := builder.AddGoApp("provision", layout.server, goOptions).
		WithAppArgs([]any{"database", "provision-local", "--namespace", namespace}).
		WithEnvironment("CAO_DATABASE_ADMIN_URL", adminURL).
		WithEnvironment("CAO_LOCAL_POSTGRES_RUNTIME_PASSWORD", runtimeSecret).
		WithEnvironment("DEBUG", "cao:database:*")
	if database != nil {
		provision.WithParentRelationship(database).WaitFor(database)
	}

	// Aspire installs dependencies with `npm ci` before building, so the
	// lockfile is never rewritten.
	site := builder.AddJavaScriptApp("site", layout.siteDirectory(),
		&aspire.AddJavaScriptAppOptions{RunScriptName: ptr("build")}).
		WithNpm(&aspire.WithNpmOptions{InstallCommand: ptr("ci")}).
		WithArgs([]string{"dist", "../../.github/workflows/cao.json"}).
		WithEnvironment("CAO_DASHBOARD_PROFILE", "server")
	if os.Getenv("CAO_ASPIRE_SKIP_SITE_BUILD") != "" {
		site.WithExplicitStart()
	}

	dashboard := builder.AddGoApp("dashboard", layout.server, goOptions).
		WithHttpEndpoint(&aspire.WithHttpEndpointOptions{IsProxied: ptr(false)})
	endpoint := dashboard.GetEndpoint("http")
	serveArgs := []any{"serve",
		"--site", layout.site,
		"--namespace", namespace,
		"--listen", aspire.RefExpr("127.0.0.1:%s", endpoint.Property(aspire.EndpointPropertyPort))}
	if source := os.Getenv("CAO_ASPIRE_SOURCE"); source != "" {
		serveArgs = append(serveArgs, "--source", layout.resolve(source))
	}
	if mode != collectorOff {
		configureCollector(builder, dashboard, provision, collector, namespace, runtimeURL, goOptions, layout)
	}
	dashboard.
		WithAppArgs(serveArgs).
		WithEnvironment("CAO_POSTGRES_URL", runtimeURL).
		WithEnvironment("CAO_OPERATIONAL_NAMESPACE", namespace).
		WithEnvironment("CAO_DASHBOARD_ACCESS_TOKEN", accessSecret).
		WithEnvironment("CAO_MARKETPLACE_POLICY_PATH",
			layout.resolve(firstNonEmpty(os.Getenv("CAO_MARKETPLACE_POLICY_PATH"), layout.policy))).
		WithEnvironment("DEBUG", firstNonEmpty(os.Getenv("CAO_ASPIRE_DEBUG"), "cao:server,cao:server:*")).
		WithEnvironment("CAO_OTEL_LOGS_ENABLED", "true").
		WithOtlpExporter(&aspire.WithOtlpExporterOptions{Protocol: ptr(aspire.OtlpProtocolHttpProtobuf)}).
		WithHttpHealthCheck(&aspire.WithHttpHealthCheckOptions{Path: ptr("/api/health")}).
		WithUrl(aspire.RefExpr("http://127.0.0.1:%s/?access_token=%s",
			endpoint.Property(aspire.EndpointPropertyPort), accessSecret),
			&aspire.WithUrlOptions{DisplayText: ptr("Dashboard (signed in)")}).
		WaitForCompletion(provision)
	if os.Getenv("CAO_ASPIRE_SKIP_SITE_BUILD") == "" {
		dashboard.WaitForCompletion(site)
	}
	if os.Getenv("CAO_ASPIRE_DELVE") != "" {
		// Headless Delve for editors that attach over DAP instead of using
		// the Aspire VS Code extension.
		dashboard.WithDelveServer()
	}
	// Emulators are always modeled but start only on demand from the
	// dashboard. Hosts without a container runtime (external PostgreSQL)
	// omit them.
	if external == nil {
		configureAzurite(builder, layout)
		configureKusto(builder, layout)
	}

	return buildAndRun(builder)
}

func configureKind(builder aspire.DistributedApplicationBuilder, layout repositoryLayout, clusterName string) {
	step := func(name, command string) aspire.ExecutableResource {
		return builder.AddExecutable(name, "bash", layout.root, []string{"server/kubernetes/local.sh", command}).
			WithEnvironment("CAO_LOCAL_KIND_CLUSTER", clusterName).
			WithOtlpExporter()
	}
	cluster := step("kind", "cluster")
	prepare := step("prepare", "prepare-if-needed").WaitForCompletion(cluster)
	build := step("build", "build").WaitForCompletion(prepare)
	step("database", "database").WaitForCompletion(build)
}

func buildAndRun(builder aspire.DistributedApplicationBuilder) error {
	app, err := builder.Build()
	if err != nil {
		return fmt.Errorf("build Aspire application: %s", aspire.FormatError(err))
	}
	if err := app.Run(); err != nil {
		return fmt.Errorf("run Aspire application: %s", aspire.FormatError(err))
	}
	return nil
}

// configureCollector runs the native collector co-resident in `serve`, which
// backfills recent history and then polls with its own workers. The
// inventory is pinned first because native collection fails closed without a
// provisioned, digest-matching inventory for the namespace.
func configureCollector(builder aspire.DistributedApplicationBuilder, dashboard, provision aspire.GoAppResource,
	collector nativeCollector, namespace aspire.ParameterResource, runtimeURL *aspire.ReferenceExpression,
	goOptions *aspire.AddGoAppOptions, layout repositoryLayout) {
	// The co-resident collector authenticates webhook deliveries with this
	// secret even when no webhook is configured; it never leaves the run.
	webhook := generatedSecret(builder, "github-webhook-secret", false)
	inventory := builder.AddGoApp("inventory", layout.server, goOptions).
		WithAppArgs([]any{"provision-inventory",
			"--source", collector.inventoryFile,
			"--sha256", collector.inventoryDigest,
			"--namespace", namespace}).
		WithEnvironment("CAO_POSTGRES_URL", runtimeURL).
		WithParentRelationship(dashboard).
		WaitForCompletion(provision)

	dashboard.
		WithEnvironment("CAO_COLLECT_NATIVE", "true").
		WithEnvironment("CAO_COLLECT_APP_ID", collector.appID).
		WithEnvironment("CAO_COLLECT_PRIVATE_KEY_FILE", collector.privateKeyFile).
		WithEnvironment("CAO_COLLECT_CONTROL_REPOSITORY", collector.controlRepository).
		WithEnvironment("CAO_COLLECT_NATIVE_INVENTORY_DIGEST", collector.inventoryDigest).
		WithEnvironment("CAO_GITHUB_WEBHOOK_SECRET", webhook).
		WaitForCompletion(inventory)
	for name, value := range collector.optional {
		dashboard.WithEnvironment(name, value)
	}

	if collector.scenarioFile == "" {
		return
	}
	simulator := builder.AddGoApp("github-simulator", layout.server, goOptions).
		WithHttpEndpoint(&aspire.WithHttpEndpointOptions{IsProxied: ptr(false)})
	simulatorPort := simulator.GetEndpoint("http").Property(aspire.EndpointPropertyPort)
	simulator.
		WithAppArgs([]any{"simulate-api",
			"--scenario", collector.scenarioFile,
			"--listen", aspire.RefExpr("127.0.0.1:%s", simulatorPort)}).
		WithHttpHealthCheck(&aspire.WithHttpHealthCheckOptions{Path: ptr("/healthz"), StatusCode: ptr(204)})
	dashboard.
		WithEnvironment("CAO_COLLECT_GITHUB_API_URL", aspire.RefExpr("http://127.0.0.1:%s/api/v3/", simulatorPort)).
		WaitFor(simulator)
}

// repositoryLayout resolves the checkout paths the AppHost wires together.
type repositoryLayout struct {
	root, server, site, policy string
}

func newRepositoryLayout(appHostDirectory string) repositoryLayout {
	root := filepath.Clean(filepath.Join(appHostDirectory, "..", ".."))
	return repositoryLayout{
		root:   root,
		server: filepath.Join(root, "server"),
		site:   filepath.Join(root, "dashboard", "site", "dist"),
		policy: filepath.Join(root, ".github", "workflows", "cao.json"),
	}
}

func (layout repositoryLayout) siteDirectory() string {
	return filepath.Join(layout.root, "dashboard", "site")
}

// legacyAdminPasswordFile is where earlier AppHost versions stored the
// PostgreSQL administrator password before it moved to the secret store.
func (layout repositoryLayout) legacyAdminPasswordFile() string {
	return filepath.Join(layout.root, ".tmp", "aspire", "postgres-admin-password")
}

func (layout repositoryLayout) collectorDirectory() string {
	return filepath.Join(layout.root, ".tmp", "aspire", "collector")
}

// resolve anchors relative operator paths at the repository root, because the
// AppHost's working directory depends on how Aspire launched it.
func (layout repositoryLayout) resolve(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(layout.root, path)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func ptr[T any](value T) *T { return &value }
