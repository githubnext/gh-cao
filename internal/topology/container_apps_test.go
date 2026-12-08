package topology

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func containerAppsRequirements(t *testing.T) Requirements {
	t.Helper()
	content, err := ExampleFor("azure-container-apps")
	if err != nil {
		t.Fatal(err)
	}
	input, err := Parse(content)
	if err != nil {
		t.Fatal(err)
	}
	return input
}

func TestContainerAppsValidation(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Requirements)
		want   string
	}{
		{"literal-secret", func(r *Requirements) { r.Azure.Parameters["sessionSecret"] = "not-allowed" }, "SEC-VAULT-002"},
		{"missing-vault-secret", func(r *Requirements) { delete(r.Azure.Secrets, "githubWebhookSecret") }, "SEC-VAULT-001"},
		{"unknown-secret", func(r *Requirements) { r.Azure.Secrets["unexpectedKey"] = "extra-key" }, "unknown Container Apps secret"},
		{"missing-collector-key", func(r *Requirements) { delete(r.Azure.Secrets, "collectorPrivateKey") }, "SEC-VAULT-001: missing or invalid Key Vault reference for collectorPrivateKey"},
		{"literal-collector-key", func(r *Requirements) { r.Azure.Parameters["collectorPrivateKey"] = "pem" }, "SEC-VAULT-002"},
		{"missing-app-id", func(r *Requirements) { delete(r.Azure.Parameters, "githubAppId") }, "positive githubAppId"},
		{"invalid-app-id", func(r *Requirements) { r.Azure.Parameters["githubAppId"] = "0123" }, "positive githubAppId"},
		{"missing-inventory-digest", func(r *Requirements) { delete(r.Azure.Parameters, "nativeInventoryDigest") }, "nativeInventoryDigest"},
		{"uppercase-inventory-digest", func(r *Requirements) { r.Azure.Parameters["nativeInventoryDigest"] = strings.Repeat("A", 64) }, "nativeInventoryDigest"},
		{"missing-control-repository", func(r *Requirements) { delete(r.Azure.Parameters, "controlRepository") }, "controlRepository"},
		{"removed-ingestion-image", func(r *Requirements) {
			r.Azure.Parameters["ingestionImage"] = "examplecaoacr.azurecr.io/ingest@sha256:" + strings.Repeat("a", 64)
		}, "unknown or secret Azure parameter: ingestionImage"},
		{"removed-acquisition-parameter", func(r *Requirements) { r.Azure.Parameters["acquisition"] = "actions" }, "unknown or secret Azure parameter: acquisition"},
		{"shared-database-password", func(r *Requirements) {
			r.Azure.Secrets["postgresOwnerPassword"] = r.Azure.Secrets["postgresRuntimePassword"]
		}, "distinct vault secret"},
		{"invalid-name", func(r *Requirements) { r.Azure.Parameters["deploymentName"] = "invalid--name" }, "invalid Azure resource name"},
		{"removed-image", func(r *Requirements) {
			r.Azure.Parameters["dashboardImage"] = "examplecaoacr.azurecr.io/server@sha256:" + strings.Repeat("a", 64)
		}, "dashboardImage was removed for Container Apps"},
		{"removed-registry", func(r *Requirements) { r.Azure.Parameters["containerRegistryName"] = "examplecaoacr" }, "the Aspire AppHost defines the images, container registry and Key Vault names"},
		{"removed-activation", func(r *Requirements) { r.Azure.Parameters["runtimeEnabled"] = false }, "runtimeEnabled was removed"},
		{"comma-in-list", func(r *Requirements) { r.Azure.Parameters["githubAllowedTeams"] = []string{"org/a,b"} }, "must not contain commas"},
		{"missing-location", func(r *Requirements) { delete(r.Azure.Parameters, "location") }, "dependency missing: location"},
		{"missing-proxy-policy", func(r *Requirements) { delete(r.Azure.Parameters, "trustedProxyCidrs") }, "reviewed trustedProxyCidrs"},
		{"public-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"0.0.0.0/0"} }, "private IPv4 or loopback"},
		{"documentation-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"203.0.113.0/24"} }, "private IPv4 or loopback"},
		{"cgnat-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"100.64.0.0/10"} }, "private IPv4 or loopback"},
		{"overbroad-platform-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"100.0.0.0/8"} }, "private IPv4 or loopback"},
		{"overbroad-reserved-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"100.100.0.0/16"} }, "private IPv4 or loopback"},
		{"unreserved-platform-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"100.100.224.0/19"} }, "private IPv4 or loopback"},
		{"overbroad-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"10.0.0.0/7"} }, "private IPv4 or loopback"},
		{"malformed-proxy", func(r *Requirements) { r.Azure.Parameters["trustedProxyCidrs"] = []string{"not-a-cidr"} }, "private IPv4 or loopback"},
		{"no-oauth-allowlist", func(r *Requirements) { r.Azure.Parameters["githubAllowedOrganizations"] = []string{} }, "at least one allowed"},
		{"invalid-user-login-whitespace", func(r *Requirements) { r.Azure.Parameters["githubAllowedUsers"] = []string{"operator enterprise"} }, "githubAllowedUsers[0]"},
		{"invalid-user-login-path", func(r *Requirements) { r.Azure.Parameters["githubAllowedUsers"] = []string{"operator/enterprise"} }, "githubAllowedUsers[0]"},
		{"invalid-user-login-consecutive-hyphens", func(r *Requirements) { r.Azure.Parameters["githubAllowedUsers"] = []string{"operator--enterprise"} }, "githubAllowedUsers[0]"},
		{"invalid-user-login-length", func(r *Requirements) { r.Azure.Parameters["githubAllowedUsers"] = []string{strings.Repeat("a", 40)} }, "githubAllowedUsers[0]"},
		{"invalid-user-login-managed-length", func(r *Requirements) {
			r.Azure.Parameters["githubAllowedUsers"] = []string{"a_" + strings.Repeat("b", 38)}
		}, "githubAllowedUsers[0]"},
		{"invalid-user-login-empty-shortcode", func(r *Requirements) { r.Azure.Parameters["githubAllowedUsers"] = []string{"operator_"} }, "githubAllowedUsers[0]"},
		{"invalid-user-login-short-shortcode", func(r *Requirements) { r.Azure.Parameters["githubAllowedUsers"] = []string{"operator_ab"} }, "githubAllowedUsers[0]"},
		{"invalid-admin-login-shortcode", func(r *Requirements) { r.Azure.Parameters["githubAdminUsers"] = []string{"admin_bad-code"} }, "githubAdminUsers[0]"},
		{"invalid-admin-login", func(r *Requirements) { r.Azure.Parameters["githubAdminUsers"] = []string{"admin/enterprise"} }, "githubAdminUsers[0]"},
		{"organization-login-underscore", func(r *Requirements) { r.Azure.Parameters["githubAllowedOrganizations"] = []string{"example_org"} }, "githubAllowedOrganizations[0]"},
		{"organization-login-length", func(r *Requirements) {
			r.Azure.Parameters["githubAllowedOrganizations"] = []string{strings.Repeat("a", 40)}
		}, "githubAllowedOrganizations[0]"},
		{"missing-retention", func(r *Requirements) { delete(r.Azure.Parameters, "postgresRunRetentionDays") }, "explicit postgresRunRetentionDays"},
		{"invalid-retention", func(r *Requirements) { r.Azure.Parameters["postgresRunRetentionDays"] = 1 }, "minValue"},
		{"empty-postgres-sku", func(r *Requirements) { r.Azure.Parameters["postgresSkuName"] = "" }, "postgresSkuName"},
		{"blank-postgres-sku", func(r *Requirements) { r.Azure.Parameters["postgresSkuName"] = "  " }, "postgresSkuName"},
		{"postgres-sku-name-with-default-tier", func(r *Requirements) {
			r.Azure.Parameters["postgresSkuName"] = "Standard_D2ds_v5"
		}, "postgresSkuName and postgresSkuTier must be overridden together"},
		{"postgres-sku-tier-with-default-name", func(r *Requirements) {
			r.Azure.Parameters["postgresSkuTier"] = "GeneralPurpose"
		}, "postgresSkuName and postgresSkuTier must be overridden together"},
		{"invalid-postgres-tier", func(r *Requirements) { r.Azure.Parameters["postgresSkuTier"] = "Unknown" }, "postgresSkuTier"},
		{"invalid-postgres-sku-type", func(r *Requirements) { r.Azure.Parameters["postgresSkuName"] = 123 }, "postgresSkuName"},
		{"private", func(r *Requirements) { r.Features.Ingress = "private" }, "public hosted OAuth only"},
		{"adx", func(r *Requirements) { r.Features.Analytics = "adx" }, "public hosted OAuth only"},
		{"telemetry", func(r *Requirements) { r.Features.Telemetry = "otlp" }, "public hosted OAuth only"},
		{"lake-without-secrets", func(r *Requirements) { r.Features.SessionDataLake = true }, "SEC-VAULT-001"},
		{"gateway-without-secrets", func(r *Requirements) { r.Features.WebhookGateway = true }, "SEC-VAULT-001"},
		{"vm-hosts", func(r *Requirements) { r.Azure.Hosts = &Hosts{} }, "azure.hosts"},
		{"functions-parameter", func(r *Requirements) { r.Azure.Parameters["functionAppName"] = "unexpected" }, "unknown or secret Azure parameter"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := containerAppsRequirements(t)
			test.change(&input)
			if _, err := Solve(context.Background(), input); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("wanted %q, got %v", test.want, err)
			}
		})
	}
}

func TestContainerAppsPlatformProxyCIDRs(t *testing.T) {
	for _, cidr := range []string{"100.100.0.0/17", "100.100.128.0/19", "100.100.160.0/19", "100.100.192.0/19", "100.100.0.40/32"} {
		t.Run(cidr, func(t *testing.T) {
			input := containerAppsRequirements(t)
			input.Azure.Parameters["trustedProxyCidrs"] = []string{cidr}
			if _, err := Solve(context.Background(), input); err != nil {
				t.Fatalf("rejected supported trusted proxy CIDR %q: %v", cidr, err)
			}
		})
	}
}

func TestContainerAppsGitHubLoginsPreserveEMUUsers(t *testing.T) {
	input := containerAppsRequirements(t)
	wantUsers := []string{
		"ordinary-user",
		"operator_octopus",
		"operator_abc",
		"alice_abcdefghi",
		strings.Repeat("a", 39),
		strings.Repeat("a", 30) + "_abcdefgh",
		"a_" + strings.Repeat("b", 37),
	}
	wantOrganizations := []string{"a" + strings.Repeat("b", 38)}
	wantAdmins := []string{"operator_octopus", "alice_abcdefghi"}
	input.Azure.Parameters["githubAllowedUsers"] = wantUsers
	input.Azure.Parameters["githubAllowedOrganizations"] = wantOrganizations
	input.Azure.Parameters["githubAdminUsers"] = wantAdmins

	content, err := yaml.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	input, err = Parse(content)
	if err != nil {
		t.Fatal(err)
	}
	solution, err := Solve(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"github_allowed_users": strings.Join(wantUsers, ","),
		"github_allowed_orgs":  strings.Join(wantOrganizations, ","),
		"github_admin_users":   strings.Join(wantAdmins, ","),
	} {
		if got := solution.Parameters.Parameters[name].Value; got != want {
			t.Fatalf("%s = %#v, want %#v", name, got, want)
		}
	}
}

func TestContainerAppsBundleAndActivation(t *testing.T) {
	input := containerAppsRequirements(t)
	content, err := yaml.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	files, graph, err := filesFor(context.Background(), content, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range graph.Nodes {
		if slices.Contains([]string{"vm", "managed-disk", "runtime-storage"}, node.ID) {
			t.Fatalf("Functions/VM dependency leaked into Container Apps: %s", node.ID)
		}
	}
	for _, required := range []string{"postgres", "network", "registry", "monitoring", "job-environment", "database-provisioning", "collection", "collector-app", "collector-inventory", "runtime-activation"} {
		if !slices.ContainsFunc(graph.Nodes, func(n Node) bool { return n.ID == required }) {
			t.Fatalf("missing dependency: %s", required)
		}
	}
	if slices.Index(graph.Order, "collection") >= slices.Index(graph.Order, "dashboard") {
		t.Fatal("web activation must follow continuous collection")
	}
	var raw struct {
		Parameters map[string]struct {
			Value     any              `json:"value"`
			Reference *SecretReference `json:"reference"`
		} `json:"parameters"`
	}
	if err := json.Unmarshal(files["parameters.json"], &raw); err != nil {
		t.Fatal(err)
	}
	for name, aspireName := range containerAppsSecretParameters {
		ref := raw.Parameters[aspireName].Reference
		if ref == nil || ref.KeyVault.ID != input.Azure.SecretVaultID || ref.SecretName != input.Azure.Secrets[name] ||
			ref.SecretVersion != input.Azure.SecretVersions[name] {
			t.Fatalf("lost vault reference for %s", name)
		}
	}

	want := map[string]string{
		"location": "eastus", "resourceGroupName": "example-containers", "github_client_id": "example-client-id",
		"github_allowed_orgs": "example-org", "github_allowed_teams": "", "github_allowed_users": "",
		"github_admin_users": "example-admin", "trusted_proxy_cidrs": "100.100.0.0/17", "github_app_id": "123456",
		"native_inventory_digest": strings.Repeat("d", 64), "control_repository": "example-org/cao-control",
		"postgres_run_retention_days": "45", "postgres_sku_name": "Standard_B1ms", "postgres_sku_tier": "Burstable",
	}
	for name, value := range want {
		if raw.Parameters[name].Value != value || raw.Parameters[name].Reference != nil {
			t.Fatalf("parameter %s = %#v, want %q", name, raw.Parameters[name].Value, value)
		}
	}
	if len(raw.Parameters) != len(want)+len(containerAppsSecretParameters) {
		t.Fatalf("unexpected Aspire parameters: %v", slices.Sorted(maps.Keys(raw.Parameters)))
	}
	for _, required := range []string{"Container Apps Consumption", "Go serve-hosted", "Private PostgreSQL", "runtime activation"} {
		if !strings.Contains(string(files["MANIFEST.md"]), required) {
			t.Fatalf("missing architecture boundary %q", required)
		}
	}
	for _, name := range []string{"README.md", "TODO.md", "GITHUB-APPS.md"} {
		if !strings.Contains(string(files[name]), "AGENT-MCP.md") {
			t.Fatalf("%s omits MCP boundary", name)
		}
	}
	if !strings.Contains(string(files["README.md"]), "CAO_ASPIRE_DEPLOYMENT=azure-container-apps") {
		t.Fatal("README omits the Aspire publish profile")
	}
}

func TestContainerAppsPostgresSKUOverrides(t *testing.T) {
	input := containerAppsRequirements(t)
	input.Azure.Parameters["postgresSkuName"] = "Standard_D2ds_v5"
	input.Azure.Parameters["postgresSkuTier"] = "GeneralPurpose"
	solution, err := Solve(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"postgres_sku_name": "Standard_D2ds_v5",
		"postgres_sku_tier": "GeneralPurpose",
	} {
		if got := solution.Parameters.Parameters[name].Value; got != want {
			t.Fatalf("%s = %#v, want %q", name, got, want)
		}
	}
}

func TestContainerAppsRequiresPinnedPostgresSecretVersions(t *testing.T) {
	content, err := Example()
	if err != nil {
		t.Fatal(err)
	}
	input, err := Parse(content)
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"", "latest"} {
		input.Azure.SecretVersions["postgresRuntimePassword"] = version
		if _, err := Solve(context.Background(), input); err == nil || !strings.Contains(err.Error(), "postgresRuntimePassword requires a pinned") {
			t.Fatalf("accepted runtime password version %q: %v", version, err)
		}
	}
}
