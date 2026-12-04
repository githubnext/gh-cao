package topology

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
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
		{"missing-collector-image", func(r *Requirements) { delete(r.Azure.Parameters, "collectorImage") }, "collectorImage requires an immutable"},
		{"removed-ingestion-image", func(r *Requirements) {
			r.Azure.Parameters["ingestionImage"] = "examplecaoacr.azurecr.io/ingest@sha256:" + strings.Repeat("a", 64)
		}, "unknown or secret Azure parameter: ingestionImage"},
		{"removed-acquisition-parameter", func(r *Requirements) { r.Azure.Parameters["acquisition"] = "actions" }, "unknown or secret Azure parameter: acquisition"},
		{"shared-database-password", func(r *Requirements) {
			r.Azure.Secrets["postgresOwnerPassword"] = r.Azure.Secrets["postgresRuntimePassword"]
		}, "distinct vault secret"},
		{"mutable-image", func(r *Requirements) { r.Azure.Parameters["dashboardImage"] = "examplecaoacr.azurecr.io/server:latest" }, "immutable"},
		{"missing-image-repository", func(r *Requirements) {
			r.Azure.Parameters["dashboardImage"] = "examplecaoacr.azurecr.io/@sha256:" + strings.Repeat("a", 64)
		}, "immutable"},
		{"foreign-registry", func(r *Requirements) {
			r.Azure.Parameters["collectorImage"] = "other.azurecr.io/collector@sha256:" + strings.Repeat("a", 64)
		}, "selected ACR"},
		{"missing-image", func(r *Requirements) { delete(r.Azure.Parameters, "provisioningImage") }, "immutable"},
		{"invalid-name", func(r *Requirements) { r.Azure.Parameters["deploymentName"] = "invalid--name" }, "invalid Azure resource name"},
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
		{"invalid-admin-login", func(r *Requirements) { r.Azure.Parameters["githubAdminUsers"] = []string{"admin/enterprise"} }, "githubAdminUsers[0]"},
		{"organization-login-underscore", func(r *Requirements) { r.Azure.Parameters["githubAllowedOrganizations"] = []string{"example_org"} }, "githubAllowedOrganizations[0]"},
		{"organization-login-length", func(r *Requirements) {
			r.Azure.Parameters["githubAllowedOrganizations"] = []string{strings.Repeat("a", 40)}
		}, "githubAllowedOrganizations[0]"},
		{"missing-retention", func(r *Requirements) { delete(r.Azure.Parameters, "postgresRunRetentionDays") }, "explicit postgresRunRetentionDays"},
		{"invalid-retention", func(r *Requirements) { r.Azure.Parameters["postgresRunRetentionDays"] = 1 }, "minValue"},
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
		strings.Repeat("a", 39),
		strings.Repeat("a", 30) + "_abcdefgh",
	}
	wantOrganizations := []string{"a" + strings.Repeat("b", 38)}
	input.Azure.Parameters["githubAllowedUsers"] = wantUsers
	input.Azure.Parameters["githubAllowedOrganizations"] = wantOrganizations
	input.Azure.Parameters["githubAdminUsers"] = []string{"operator_octopus"}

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
	got, ok := list(solution.Parameters.Parameters["githubAllowedUsers"].Value)
	if !ok || !reflect.DeepEqual(got, wantUsers) {
		t.Fatalf("githubAllowedUsers = %#v, want %#v", solution.Parameters.Parameters["githubAllowedUsers"].Value, wantUsers)
	}
	gotOrganizations, ok := list(solution.Parameters.Parameters["githubAllowedOrganizations"].Value)
	if !ok || !reflect.DeepEqual(gotOrganizations, wantOrganizations) {
		t.Fatalf("githubAllowedOrganizations = %#v, want %#v", solution.Parameters.Parameters["githubAllowedOrganizations"].Value, wantOrganizations)
	}
	gotAdmins, ok := list(solution.Parameters.Parameters["githubAdminUsers"].Value)
	if !ok || !reflect.DeepEqual(gotAdmins, []string{"operator_octopus"}) {
		t.Fatalf("githubAdminUsers = %#v, want EMU login preserved", solution.Parameters.Parameters["githubAdminUsers"].Value)
	}
}

func TestContainerAppsBundleAndActivation(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		input := containerAppsRequirements(t)
		input.Azure.Parameters["runtimeEnabled"] = enabled
		content, err := yaml.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		files, graph, err := filesFor(context.Background(), content)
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
		for _, name := range append(slices.Clone(containerAppsSecretNames), "collectorPrivateKey") {
			ref := raw.Parameters[name].Reference
			if ref == nil || ref.KeyVault.ID != input.Azure.SecretVaultID || ref.SecretName != input.Azure.Secrets[name] {
				t.Fatalf("lost vault reference for %s", name)
			}
		}
		if raw.Parameters["runtimeEnabled"].Value != enabled {
			t.Fatal("runtime activation differs from reviewed input")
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
	}
}

func TestContainerAppsCompiledContract(t *testing.T) {
	files, err := deploymentFiles(Features{Deployment: "azure-container-apps"})
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(directory, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	compiledJSON := compileSampleJSON(t, filepath.Join(directory, "main.bicep"))
	var compiled sampleARM
	if err := json.Unmarshal(compiledJSON, &compiled); err != nil {
		t.Fatal(err)
	}
	var resources []struct {
		Type       string         `json:"type"`
		Condition  string         `json:"condition"`
		SKU        map[string]any `json:"sku"`
		Properties map[string]any `json:"properties"`
	}
	if err := json.Unmarshal(compiled.Resources, &resources); err != nil {
		t.Fatal(err)
	}
	var web, environment, network, nat, egressAddress map[string]any
	for _, resource := range resources {
		switch resource.Type {
		case "Microsoft.App/containerApps":
			if resource.Condition != "[parameters('runtimeEnabled')]" {
				t.Fatal("web app is not gated by explicit runtime activation")
			}
			web = resource.Properties
		case "Microsoft.App/managedEnvironments":
			environment = resource.Properties
		case "Microsoft.Network/virtualNetworks":
			network = resource.Properties
		case "Microsoft.Network/natGateways":
			if resource.SKU["name"] != "Standard" {
				t.Fatal("NAT gateway must use Standard SKU")
			}
			nat = resource.Properties
		case "Microsoft.Network/publicIPAddresses":
			if resource.SKU["name"] != "Standard" {
				t.Fatal("egress public IP must use Standard SKU")
			}
			egressAddress = resource.Properties
		}
	}
	if network == nil || nat == nil || egressAddress == nil {
		t.Fatal("missing explicit egress infrastructure")
	}
	if egressAddress["publicIPAllocationMethod"] != "Static" {
		t.Fatal("egress public IP must be static")
	}
	publicIPs := nat["publicIpAddresses"].([]any)
	if len(publicIPs) != 1 || publicIPs[0].(map[string]any)["id"] != "[resourceId('Microsoft.Network/publicIPAddresses', format('{0}-egress', parameters('deploymentName')))]" {
		t.Fatal("NAT gateway must use the static egress public IP")
	}
	subnets := network["subnets"].([]any)
	if len(subnets) != 2 {
		t.Fatal("expected containers and postgres subnets")
	}
	for _, entry := range subnets {
		subnet := entry.(map[string]any)
		properties := subnet["properties"].(map[string]any)
		if properties["defaultOutboundAccess"] != false {
			t.Fatalf("subnet %s must disable default outbound access", subnet["name"])
		}
		if subnet["name"] == "containers" {
			if properties["natGateway"].(map[string]any)["id"] != "[resourceId('Microsoft.Network/natGateways', format('{0}-nat', parameters('deploymentName')))]" {
				t.Fatal("infrastructure subnet must use the NAT gateway")
			}
		}
	}
	var outputs struct {
		Outputs map[string]struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"outputs"`
	}
	if err := json.Unmarshal(compiledJSON, &outputs); err != nil {
		t.Fatal(err)
	}
	outboundIP := outputs.Outputs["outboundPublicIpAddress"]
	if outboundIP.Type != "string" || outboundIP.Value != "[reference(resourceId('Microsoft.Network/publicIPAddresses', format('{0}-egress', parameters('deploymentName'))), '2024-05-01').ipAddress]" {
		t.Fatal("deployment must output the static egress public IP")
	}
	if web == nil || environment == nil {
		t.Fatal("missing web app or environment")
	}
	configuration := web["configuration"].(map[string]any)
	ingress := configuration["ingress"].(map[string]any)
	if ingress["allowInsecure"] != false || ingress["external"] != true || ingress["targetPort"] != float64(8080) {
		t.Fatal("managed HTTPS ingress contract changed")
	}
	template := web["template"].(map[string]any)
	scale := template["scale"].(map[string]any)
	if scale["minReplicas"] != float64(1) || scale["maxReplicas"] != float64(1) {
		t.Fatal("single-replica activation contract changed")
	}
	container := template["containers"].([]any)[0].(map[string]any)
	args, _ := list(container["args"])
	if len(args) == 0 || args[0] != "serve-hosted" || !slices.Contains(args, "postgres") || slices.Contains(args, "--mcp-enabled") {
		t.Fatal("runtime must use hosted PostgreSQL without enabling MCP")
	}
	env := map[string]map[string]any{}
	for _, entry := range container["env"].([]any) {
		setting := entry.(map[string]any)
		env[setting["name"].(string)] = setting
	}
	if env["CAO_POSTGRES_URL"]["secretRef"] != "[variables('postgresUrlSecretName')]" ||
		env["CAO_TRUSTED_PROXY_CIDRS"]["value"] != "[join(parameters('trustedProxyCidrs'), ',')]" ||
		env["CAO_EXTERNAL_INGESTION"] != nil || env["CAO_SOURCE_DIRECTORY"] != nil {
		t.Fatal("runtime credential/proxy boundary changed")
	}
	if env["CAO_COLLECT_ADMIT_ONLY"]["value"] != "true" || env["CAO_COLLECT_NATIVE"]["value"] != "true" {
		t.Fatal("public web process must admit collector webhooks without running collection")
	}
	for _, forbidden := range []string{"CAO_DATABASE_ADMIN_URL", "CAO_POSTGRES_OWNER_PASSWORD", "CAO_POSTGRES_RUNTIME_PASSWORD",
		"CAO_COLLECT_PRIVATE_KEY", "CAO_COLLECT_PRIVATE_KEY_FILE", "CAO_COLLECT_WORKERS"} {
		if env[forbidden] != nil {
			t.Fatalf("web received bootstrap credentials: %s", forbidden)
		}
	}
	// Compare the entire compiled contract, not just its parameter names.
	embedded, err := assets.ReadFile("assets/container-apps/main.generated.json")
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal(compiledJSON, &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(embedded, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatal("stale Container Apps contract; run go generate ./internal/topology")
	}
	if bytes.Contains(embedded, []byte("Microsoft.Web/")) || bytes.Contains(embedded, []byte("Microsoft.Storage/")) {
		t.Fatal("Functions/Premium/Storage resources leaked into Container Apps")
	}
}
