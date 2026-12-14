package main

import (
	"fmt"
	"log"
	"strconv"

	"apphost/modules/aspire"
)

// Publish profiles selected with CAO_ASPIRE_DEPLOYMENT. `gh cao deploy
// generate` runs `aspire publish` with the Container Apps baseline and
// wraps the output in an offline review bundle; this AppHost is the only
// source of the Azure infrastructure templates.
const (
	profileContainerApps = "azure-container-apps"
	profileFullAzure     = "full-azure"
)

// Deployment names and values shared with server/Dockerfile and the hosted
// runtime configuration.
const (
	publishDatabase              = "cao"
	publishAdminUser             = "caoadmin"
	publishRuntimeLogin          = "cao_runtime_login"
	publishDatabaseNamespace     = "azure-dashboard"
	publishOperationalNamespace  = "azure-dashboard-operational"
	publishPolicyPath            = "/app/.github/workflows/cao.json"
	publishQueriesPath           = "/app/queries/database.json"
	publishDashboardPort         = 8080
	publishHealthPort            = 8081
	publishCollectDebug          = "cao:collect:*"
	publishRuntimeURLSecret      = "cao-postgres-runtime-url" //nolint:gosec // Key Vault secret name, not a credential.
	publishCollectWindowDays     = "7"
	publishCollectQueueMaxLength = "200000"
	publishNetworkPrefix         = "10.45.0.0/16"
	publishContainerSubnet       = "10.45.0.0/23"
	publishPostgresSubnet        = "10.45.2.0/24"
	publishLakeSubnet            = "10.45.3.0/24"
	publishLakeContainer         = "unified-sessions"
	publishLakeDatabase          = "UnifiedSessions"
)

// resolvePublishProfile reads CAO_ASPIRE_DEPLOYMENT. Empty selects Container
// Apps; unknown values fail instead of being guessed.
func resolvePublishProfile(getenv func(string) string) (string, error) {
	switch value := getenv("CAO_ASPIRE_DEPLOYMENT"); value {
	case "", profileContainerApps:
		return profileContainerApps, nil
	case profileFullAzure:
		return profileFullAzure, nil
	default:
		return "", fmt.Errorf("CAO_ASPIRE_DEPLOYMENT must be %s or %s, got %q", profileContainerApps, profileFullAzure, value)
	}
}

// publishOperationalLimits sets the hosted operational cache budgets.
var publishOperationalLimits = [][2]string{
	{"CAO_OPERATIONAL_CACHE_MAX_BYTES", "33554432"},
	{"CAO_OPERATIONAL_CACHE_MAX_VALUE_BYTES", "4194304"},
	{"CAO_OPERATIONAL_CACHE_MAX_ENTRIES", "1024"},
	{"CAO_OPERATIONAL_PROTECTED_MAX_BYTES", "134217728"},
	{"CAO_OPERATIONAL_PROTECTED_MAX_ENTRIES", "200000"},
}

// configurePublish models the Azure Container Apps topology for
// `aspire publish`. The full-azure profile adds the private session data
// lake. It never runs local-only resources (the site build,
// simulator, Azurite, loopback URLs, or checkout paths) and declares every
// credential as an unset parameter so no secret value is generated or
// written into the output.
func configurePublish(builder aspire.DistributedApplicationBuilder, layout repositoryLayout, profile string) {
	secret := func(name string) aspire.ParameterResource {
		return builder.AddParameter(name, &aspire.AddParameterOptions{Secret: ptr(true)})
	}
	value := func(name string) aspire.ParameterResource {
		return builder.AddParameter(name)
	}

	adminUser := builder.AddParameter("postgres-admin-user",
		&aspire.AddParameterOptions{Value: ptr(publishAdminUser), PublishValueAsDefault: ptr(true)})
	adminPassword := secret("postgres-admin-password")
	ownerPassword := secret("postgres-owner-password")
	runtimePassword := secret("postgres-runtime-password")
	skuName := value("postgres-sku-name")
	skuTier := value("postgres-sku-tier")
	retentionDays := value("postgres-run-retention-days")
	githubClientID := value("github-client-id")
	githubClientSecret := secret("github-client-secret")
	githubAdminUsers := value("github-admin-users")
	githubAllowedOrgs := value("github-allowed-orgs")
	githubAllowedTeams := value("github-allowed-teams")
	githubAllowedUsers := value("github-allowed-users")
	trustedProxyCIDRs := value("trusted-proxy-cidrs")
	sessionSecret := secret("session-secret")
	webhookSecret := secret("github-webhook-secret")
	githubAppID := value("github-app-id")
	inventoryDigest := value("native-inventory-digest")
	controlRepository := value("control-repository")
	collectorPrivateKey := secret("collector-private-key")

	// Keep the Aspire dashboard component, matching the local AppHost
	// experience. Container Apps restricts it to Contributor or Owner on the
	// environment.
	environment := builder.AddAzureContainerAppEnvironment("apps").
		WithDashboard(&aspire.WithDashboardOptions{Enable: ptr(true)})

	// Private networking: the environment runs in a
	// delegated subnet whose egress leaves through a NAT gateway with a static
	// IP, and Postgres is reachable only through a private endpoint, which
	// disables its public network access and the AllowAllAzureIps rule.
	network := builder.AddAzureVirtualNetwork("network",
		&aspire.AddAzureVirtualNetworkOptions{AddressPrefix: publishNetworkPrefix})
	nat := builder.AddNatGateway("nat").
		WithPublicIPAddress(builder.AddPublicIPAddress("egress"))
	containers := network.AddSubnet("containers-subnet", publishContainerSubnet,
		&aspire.AddSubnetOptions{SubnetName: ptr("containers")}).
		WithNatGateway(nat)
	environment.WithDelegatedSubnet(containers)
	databaseSubnet := network.AddSubnet("postgres-subnet", publishPostgresSubnet,
		&aspire.AddSubnetOptions{SubnetName: ptr("postgres")})

	// Aspire grants each referencing identity Key Vault Secrets User on the
	// whole vault, so one vault per role keeps a least-privilege boundary: the
	// public web identity can never read the App private key or administrator
	// URL.
	provisionVault := newPublishVault(builder, "provision-vault")
	webVault := newPublishVault(builder, "web-vault")
	collectorVault := newPublishVault(builder, "collector-vault")

	// Password authentication writes connectionstrings--* secrets into its
	// vault. A dedicated vault keeps those admin strings away from the web and
	// collector identities (only db-provision, which already holds the admin
	// URL, is granted access through its PGHOST reference) and avoids a Bicep
	// cycle: provision-vault stores the admin URL, which needs the host.
	postgres := builder.AddAzurePostgresFlexibleServer("postgres").
		WithPasswordAuthentication(
			aspire.PasswordAuthenticationKeyVaultBuilder(builder.AddAzureKeyVault("postgres-vault")),
			aspire.PasswordAuthenticationUserName(adminUser),
			aspire.PasswordAuthenticationPassword(adminPassword))
	postgres.ConfigureInfrastructure(func(infrastructure aspire.AzureResourceInfrastructure) {
		sku := infrastructure.GetPostgreSqlFlexibleServer().Sku()
		if err := sku.SetName(infrastructure.Bicep().Parameter(skuName)).
			SetTier(infrastructure.Bicep().Parameter(skuTier)).Err(); err != nil {
			log.Fatal(aspire.FormatError(err))
		}
	})
	postgres.AddDatabase(publishDatabase)
	databaseSubnet.AddPrivateEndpoint(postgres)
	host := postgres.GetConnectionProperty("Host")

	// The Go SDK cannot request the "uri" value format, so these URLs embed
	// the raw password and require URL-unreserved passwords (for example hex).
	adminURL := aspire.RefExpr("postgresql://%s:%s@%s:5432/"+publishDatabase+"?sslmode=verify-full",
		adminUser, adminPassword, host)
	runtimeURL := aspire.RefExpr("postgresql://"+publishRuntimeLogin+":%s@%s:5432/"+publishDatabase+
		"?sslmode=verify-full&options=-csearch_path%%3Dcao", runtimePassword, host)

	image := func(name, stage string) aspire.ContainerResource {
		return builder.AddDockerfile(name, layout.root, &aspire.AddDockerfileOptions{
			DockerfilePath: ptr("server/Dockerfile"),
			Stage:          ptr(stage),
		})
	}
	withOperationalLimits := func(resource aspire.ContainerResource) aspire.ContainerResource {
		resource.WithEnvironment("CAO_POSTGRES_RUN_RETENTION_DAYS", retentionDays).
			WithEnvironment("CAO_POSTGRES_LINKED_RETENTION_DAYS", retentionDays)
		for _, limit := range publishOperationalLimits {
			resource.WithEnvironment(limit[0], limit[1])
		}
		return resource
	}

	// Manual job: the operator starts it after deployment.
	provision := withOperationalLimits(image("db-provision", "azure-db-provision")).
		WithEnvironment("CAO_DATABASE_ADMIN_URL", provisionVault.secret("cao-postgres-runtime-url-admin", adminURL)).
		WithEnvironment("CAO_POSTGRES_OWNER_PASSWORD",
			provisionVault.secret("cao-postgres-runtime-url-owner-password", ownerPassword)).
		WithEnvironment("CAO_POSTGRES_RUNTIME_PASSWORD",
			provisionVault.secret("cao-postgres-runtime-url-runtime-password", runtimePassword)).
		WithEnvironment("PGHOST", host).
		WithEnvironment("PGDATABASE", publishDatabase).
		WithEnvironment("PGSSLMODE", "verify-full").
		WithEnvironment("PGSSLROOTCERT", "system").
		PublishAsAzureContainerAppJob()

	// Public web process: admits signed App webhooks only and never holds the
	// collection App key.
	dashboard := withOperationalLimits(image("dashboard", "azure-container-apps-runtime")).
		WithEntrypoint("/app/cao-dashboard").
		WithArgs([]string{"serve-hosted",
			"--listen", "0.0.0.0:8080",
			"--operational-store", "postgres",
			"--site", "/app/site",
			"--database-queries", publishQueriesPath,
			"--health-listen", "0.0.0.0:" + strconv.Itoa(publishHealthPort)}).
		WithHttpEndpoint(&aspire.WithHttpEndpointOptions{TargetPort: ptr(publishDashboardPort)}).
		WithExternalHttpEndpoints().
		// Platform probes use the internal health listener because the
		// ingress port enforces the proxy host, peer and HTTPS policy that
		// direct pod probes cannot satisfy.
		WithHttpEndpoint(&aspire.WithHttpEndpointOptions{Name: ptr("health"), TargetPort: ptr(publishHealthPort)}).
		WithHttpProbe(aspire.ProbeTypeStartup, &aspire.WithHttpProbeOptions{
			EndpointName: ptr("health"), Path: ptr("/startupz"),
			PeriodSeconds: ptr(5), FailureThreshold: ptr(60),
		}).
		WithHttpProbe(aspire.ProbeTypeLiveness, &aspire.WithHttpProbeOptions{
			EndpointName: ptr("health"), Path: ptr("/livez"), PeriodSeconds: ptr(30),
		}).
		WithHttpProbe(aspire.ProbeTypeReadiness, &aspire.WithHttpProbeOptions{
			EndpointName: ptr("health"), Path: ptr("/readyz"),
			PeriodSeconds: ptr(10), TimeoutSeconds: ptr(5),
		})
	dashboardHost := dashboard.GetEndpoint("http").Property(aspire.EndpointPropertyHost)
	dashboard.
		WithEnvironment("CAO_POLICY_PATH", publishPolicyPath).
		WithEnvironment("CAO_ALLOWED_HOSTS", dashboardHost).
		WithEnvironment("CAO_TRUSTED_PROXY_CIDRS", trustedProxyCIDRs).
		WithEnvironment("CAO_GITHUB_REDIRECT_URL", aspire.RefExpr("https://%s/auth/callback", dashboardHost)).
		WithEnvironment("CAO_GITHUB_CLIENT_ID", githubClientID).
		WithEnvironment("CAO_GITHUB_CLIENT_SECRET_KEY_VAULT_SECRET_URL", webVault.secretURL("github-oauth-client-secret", githubClientSecret)).
		WithEnvironment("CAO_SESSION_SECRET_KEY_VAULT_SECRET_URL", webVault.secretURL("cao-session-secret", sessionSecret)).
		WithEnvironment("CAO_GITHUB_WEBHOOK_SECRET_KEY_VAULT_SECRET_URL", webVault.secretURL("cao-github-webhook-secret", webhookSecret)).
		WithEnvironment("CAO_POSTGRES_URL_KEY_VAULT_SECRET_URL", webVault.secretURL(publishRuntimeURLSecret, runtimeURL)).
		WithEnvironment("CAO_GITHUB_ADMIN_USERS", githubAdminUsers).
		WithEnvironment("CAO_GITHUB_ALLOWED_ORGS", githubAllowedOrgs).
		WithEnvironment("CAO_GITHUB_ALLOWED_TEAMS", githubAllowedTeams).
		WithEnvironment("CAO_GITHUB_ALLOWED_USERS", githubAllowedUsers).
		// Land unauthenticated visitors on CAO's account selection page so
		// a GitHub identity that cannot see the App can be switched before
		// GitHub's authorize endpoint renders a 404.
		WithEnvironment("CAO_GITHUB_ACCOUNT_SELECTION_FIRST", "true").
		WithEnvironment("CAO_DATABASE_NAMESPACE", publishDatabaseNamespace).
		WithEnvironment("CAO_OPERATIONAL_NAMESPACE", publishOperationalNamespace).
		WithEnvironment("CAO_COLLECT_APP_ID", githubAppID).
		WithEnvironment("CAO_COLLECT_NATIVE", "true").
		WithEnvironment("CAO_COLLECT_ADMIT_ONLY", "true").
		WithEnvironment("CAO_COLLECT_NATIVE_INVENTORY_DIGEST", inventoryDigest).
		WithKeyVaultRoleAssignments(webVault.resource, []aspire.AzureKeyVaultRole{
			aspire.AzureKeyVaultRoleKeyVaultSecretsUser,
		}).
		WaitForCompletion(provision).
		PublishAsAzureContainerApp(alwaysOn)

	// Private collector role: the only identity holding the App key. The
	// always-on app drains the queue; the manual backfill job repopulates
	// after a cold start.
	collectorURL := collectorVault.secretURL(publishRuntimeURLSecret, runtimeURL)
	privateKey := collectorVault.secretURL("cao-collect-private-key", collectorPrivateKey)
	collector := func(name string, args []string) aspire.ContainerResource {
		return withOperationalLimits(image(name, "collector-runtime")).
			WithEntrypoint("/app/cao-dashboard").
			WithArgs(args).
			WithEnvironment("CAO_POSTGRES_URL_KEY_VAULT_SECRET_URL", collectorURL).
			WithEnvironment("CAO_POLICY_PATH", publishPolicyPath).
			WithEnvironment("CAO_DATABASE_NAMESPACE", publishDatabaseNamespace).
			WithEnvironment("CAO_OPERATIONAL_NAMESPACE", publishOperationalNamespace).
			WithEnvironment("CAO_COLLECT_APP_ID", githubAppID).
			WithEnvironment("CAO_COLLECT_NATIVE", "true").
			WithEnvironment("CAO_COLLECT_NATIVE_INVENTORY_DIGEST", inventoryDigest).
			WithEnvironment("CAO_COLLECT_PRIVATE_KEY_KEY_VAULT_SECRET_URL", privateKey).
			WithEnvironment("CAO_COLLECT_CONTROL_REPOSITORY", controlRepository).
			WithEnvironment("CAO_COLLECT_QUEUE_MAX_LENGTH", publishCollectQueueMaxLength).
			WithEnvironment("CAO_COLLECT_WINDOW_DAYS", publishCollectWindowDays).
			WithEnvironment("OTEL_SERVICE_NAME", "collector").
			WithEnvironment("DEBUG", publishCollectDebug).
			WithKeyVaultRoleAssignments(collectorVault.resource, []aspire.AzureKeyVaultRole{
				aspire.AzureKeyVaultRoleKeyVaultSecretsUser,
			}).
			WaitForCompletion(provision)
	}
	collector("collector", []string{"collect", "--database-queries", publishQueriesPath}).
		PublishAsAzureContainerApp(alwaysOn)
	collector("backfill", []string{"backfill", "--database-queries", publishQueriesPath}).
		PublishAsAzureContainerAppJob()

	if profile == profileFullAzure {
		configureSessionLake(builder, network, dashboard)
	}
}

// configureSessionLake stages the private session data lake: a Blob container
// reachable only through a private endpoint, with the dashboard identity as
// its only data writer, and an Azure Data Explorer database for session
// analytics. Nothing activates the archive; operators set the session archive
// configuration after review.
func configureSessionLake(builder aspire.DistributedApplicationBuilder, network aspire.AzureVirtualNetworkResource,
	dashboard aspire.ContainerResource) {
	lakeSubnet := network.AddSubnet("lake-subnet", publishLakeSubnet,
		&aspire.AddSubnetOptions{SubnetName: ptr("lake")})
	lake := builder.AddAzureStorage("lake")
	blobs := lake.AddBlobs("lake-blobs")
	lake.AddBlobContainer(publishLakeContainer)
	lakeSubnet.AddPrivateEndpoint(blobs)
	dashboard.WithStorageRoleAssignments(lake, []aspire.AzureStorageRole{
		aspire.AzureStorageRoleStorageBlobDataContributor,
	})

	analytics := builder.AddAzureKustoCluster("lake-adx")
	analytics.ConfigureInfrastructure(func(infrastructure aspire.AzureResourceInfrastructure) {
		_ = infrastructure.GetKustoCluster().
			SetIsStreamingIngestEnabled(true).
			SetPublicNetworkAccess(aspire.KustoClusterPublicNetworkAccessDisabled)
	})
	analytics.AddReadWriteDatabase("lake-sessions",
		&aspire.AddReadWriteDatabaseOptions{DatabaseName: ptr(publishLakeDatabase)})
}

// publishVault is a role-scoped Key Vault whose secrets reach containers as
// Key Vault references rather than inline values.
type publishVault struct {
	name     string
	resource aspire.Aspire_Hosting_Azure_KeyVaultAzureKeyVaultResource
	added    map[string]bool
}

func newPublishVault(builder aspire.DistributedApplicationBuilder, name string) *publishVault {
	return &publishVault{name: name, resource: builder.AddAzureKeyVault(name), added: map[string]bool{}}
}

// secret stores value under the given secret name. Aspire resource names are
// app-global, so the resource is prefixed with the vault name while the Azure
// secret keeps the given name.
func (v *publishVault) secret(name string, value any) aspire.AzureKeyVaultSecretReference {
	if !v.added[name] {
		v.resource.AddSecret(v.name+"-"+name, value, &aspire.AddSecretOptions{SecretName: ptr(name)})
		v.added[name] = true
	}
	return v.resource.GetSecret(name)
}

// secretURL provisions the secret in the vault and returns its HTTPS Azure Key
// Vault secret URL without attaching a Container Apps secretRef, so the Go
// runtime resolves the secret directly over HTTPS + Managed Identity.
func (v *publishVault) secretURL(name string, value any) *aspire.ReferenceExpression {
	if !v.added[name] {
		v.resource.AddSecret(v.name+"-"+name, value, &aspire.AddSecretOptions{SecretName: ptr(name)})
		v.added[name] = true
	}
	return aspire.RefExpr("https://%s.vault.azure.net/secrets/"+name, v.resource.GetOutput("name"))
}

func alwaysOn(_ aspire.AzureResourceInfrastructure, app aspire.ContainerApp) {
	_ = app.ConfigureScale(&aspire.AzureContainerAppScaleConfig{MinReplicas: ptr(1)})
}
