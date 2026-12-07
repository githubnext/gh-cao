package topology

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// These are the same inputs shipped by `deploy init --deployment`.
// Missing Bicep is a failure, not skipped validation. The samples publish the
// real AppHost and are skipped only when the Aspire CLI is absent.
func TestDeploymentSamples(t *testing.T) {
	if _, err := exec.LookPath("bicep"); err != nil {
		t.Fatal("deployment samples require the official Bicep CLI on PATH")
	}
	for _, sample := range []struct {
		name           string
		vms, lakeCount int
	}{
		{"azure-container-apps", 0, 0},
		{"full-azure", 3, 1},
	} {
		t.Run(sample.name, func(t *testing.T) {
			content, err := ExampleFor(sample.name)
			if err != nil {
				t.Fatal(err)
			}
			wantSKU := map[string]string{"postgres_sku_name": "Standard_B1ms", "postgres_sku_tier": "Burstable"}
			if sample.name == "full-azure" {
				input, err := Parse(content)
				if err != nil {
					t.Fatal(err)
				}
				input.Azure.Parameters["postgresSkuName"] = "Standard_D2ds_v5"
				input.Azure.Parameters["postgresSkuTier"] = "GeneralPurpose"
				content, err = yaml.Marshal(input)
				if err != nil {
					t.Fatal(err)
				}
				wantSKU = map[string]string{"postgres_sku_name": "Standard_D2ds_v5", "postgres_sku_tier": "GeneralPurpose"}
			}
			directory := filepath.Join(t.TempDir(), "bundle")
			var diagnostics bytes.Buffer
			if _, err := exec.LookPath("aspire"); err != nil {
				t.Skip("Container Apps samples require the Aspire CLI on PATH")
			}
			publisher := AspireCLI{AppHost: filepath.Join("..", "..", "server", "aspire", "apphost.go"), Diagnostics: &diagnostics}
			main := filepath.Join(directory, deploymentTemplate)
			_, err = Generate(context.Background(), content, directory, publisher, BicepCLI{Diagnostics: &diagnostics})
			if err != nil {
				t.Fatalf("%v\n%s", err, &diagnostics)
			}
			if diagnostics.Len() > 0 {
				t.Log(diagnostics.String())
			}
			if _, err := Check(context.Background(), directory); err != nil {
				t.Fatal(err)
			}
			var parameters Parameters
			rawParameters, err := os.ReadFile(filepath.Join(directory, "parameters.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(rawParameters, &parameters); err != nil {
				t.Fatal(err)
			}
			for name, want := range wantSKU {
				if got := parameters.Parameters[name].Value; got != want {
					t.Fatalf("%s = %#v, want %q", name, got, want)
				}
			}
			checkPostgresSKUBindings(t, directory)
			report, err := ReadRuleReport(directory)
			if err != nil || report.Errors != 0 || report.Warnings == 0 {
				t.Fatalf("expected explicit advisory tradeoffs, got %+v: %v", report, err)
			}
			if !slices.ContainsFunc(report.Findings, func(f RuleFinding) bool {
				return f.Code == "SEC-VAULT-003" && f.Severity == "warning"
			}) {
				t.Fatal("missing advisory for undeclared destination vault purge protection")
			}
			counts := map[string]int{}
			compiled := compileSample(t, main)
			checkCompiledDeployment(t, compiled)
			countCompiledResources(t, compiled, counts)
			if counts["Microsoft.Storage/storageAccounts"] != 0 || counts["Microsoft.Kusto/clusters"] != 0 {
				t.Fatal("Aspire baseline must not deploy a second lake")
			}
			if sample.lakeCount != 0 {
				optional := compileSample(t, filepath.Join(directory, "optional", "hosts.bicep"))
				checkOptionalPostgresDNS(t, compiled, optional)
				countCompiledResources(t, optional, counts)
			}
			for kind, expected := range map[string]int{
				"Microsoft.Compute/virtualMachines":         sample.vms,
				"Microsoft.Storage/storageAccounts":         sample.lakeCount,
				"Microsoft.Kusto/clusters":                  sample.lakeCount,
				"Microsoft.DBforPostgreSQL/flexibleServers": 1,
				"Microsoft.Web/sites":                       0,
				"Microsoft.App/containerApps":               2,
				"Microsoft.App/jobs":                        2,
			} {
				if counts[kind] != expected {
					t.Fatalf("%s: got %d %s resources, want %d", sample.name, counts[kind], kind, expected)
				}
			}
			if sample.name != "full-azure" {
				for _, absent := range []string{"Microsoft.Web/serverfarms", "Microsoft.Storage/storageAccounts", "Microsoft.Insights/components"} {
					if counts[absent] != 0 {
						t.Fatalf("profile accidentally carries %s", absent)
					}
				}
			}
			if info, err := os.Stat(filepath.Join(directory, "RULES.md")); err != nil || info.Size() == 0 {
				t.Fatalf("missing rule review: %v", err)
			}
		})
	}
}

func TestOptionalHostTemplatesCompile(t *testing.T) {
	content, err := ExampleFor("full-azure")
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(t.TempDir(), "bundle")
	var diagnostics bytes.Buffer
	if _, err := Generate(context.Background(), content, directory, aspireTestPublisher(t, nil), BicepCLI{Diagnostics: &diagnostics}); err != nil {
		t.Fatalf("%v\n%s", err, &diagnostics)
	}
	if _, err := Check(context.Background(), directory); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	countCompiledResources(t, compileSample(t, filepath.Join(directory, "optional", "hosts.bicep")), counts)
	if counts["Microsoft.Compute/virtualMachines"] != 3 {
		t.Fatalf("optional hosts template has %d VM definitions, want 3", counts["Microsoft.Compute/virtualMachines"])
	}
}

type sampleARM struct {
	Parameters map[string]struct {
		Type         string          `json:"type"`
		DefaultValue json.RawMessage `json:"defaultValue"`
	} `json:"parameters"`
	Resources json.RawMessage `json:"resources"`
}

type sampleResource struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Properties struct {
		Template *sampleARM `json:"template"`
	} `json:"properties"`
}

func checkOptionalPostgresDNS(t *testing.T, baseline, optional sampleARM) {
	t.Helper()
	var zones []string
	for resource := range compiledResources(t, baseline) {
		if resource.Type == "Microsoft.Network/privateDnsZones" && strings.HasSuffix(resource.Name, ".postgres.database.azure.com") {
			zones = append(zones, resource.Name)
		}
	}
	if len(zones) != 1 {
		t.Fatalf("expected one Aspire PostgreSQL DNS zone, got %v", zones)
	}
	for resource := range compiledResources(t, optional) {
		if resource.Type == "Microsoft.Network/privateDnsZones/virtualNetworkLinks" &&
			strings.HasPrefix(resource.Name, "[format('{0}/{1}', '"+zones[0]+"', ") {
			return
		}
	}
	t.Fatalf("optional host VNet does not link to Aspire's PostgreSQL DNS zone %q", zones[0])
}

func checkCompiledDeployment(t *testing.T, template sampleARM) {
	t.Helper()
	var defaultWorkloads struct{ Phase string }
	if err := json.Unmarshal(template.Parameters["workloads"].DefaultValue, &defaultWorkloads); err != nil || defaultWorkloads.Phase != "infrastructure" {
		t.Fatalf("workloads must be off by default: %+v, %v", defaultWorkloads, err)
	}
	var modules map[string]struct {
		Condition  string   `json:"condition"`
		DependsOn  []string `json:"dependsOn"`
		Properties struct {
			Parameters map[string]struct {
				Value string `json:"value"`
			} `json:"parameters"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(template.Resources, &modules); err != nil {
		t.Fatal(err)
	}
	if len(modules) != 5 || modules["infrastructure"].Condition != "" {
		t.Fatalf("expected unconditional infrastructure and four gated workloads, got %v", modules)
	}
	for module, want := range map[string]struct{ phase, role, image, vault string }{
		"provision": {"provisioning", "db_provision", "provisioningImage", "provision_vault"},
		"dashboard": {"runtime", "dashboard", "dashboardImage", "web_vault"},
		"collector": {"runtime", "collector", "collectorImage", "collector_vault"},
		"backfill":  {"runtime", "backfill", "collectorImage", "collector_vault"},
	} {
		resource := modules[module]
		if resource.Condition != "[equals(parameters('workloads').phase, '"+want.phase+"')]" || !slices.Contains(resource.DependsOn, "infrastructure") {
			t.Fatalf("%s has incorrect phase or dependencies: %s, %v", module, resource.Condition, resource.DependsOn)
		}
		parameters := resource.Properties.Parameters
		for input, output := range map[string]string{
			want.role + "_identity_outputs_id":                          want.role + "_identity_id",
			want.role + "_identity_outputs_clientid":                    want.role + "_identity_clientId",
			want.vault + "_outputs_name":                                want.vault + "_name",
			"apps_outputs_azure_container_apps_environment_id":          "apps_AZURE_CONTAINER_APPS_ENVIRONMENT_ID",
			"apps_outputs_azure_container_registry_endpoint":            "apps_AZURE_CONTAINER_REGISTRY_ENDPOINT",
			"apps_outputs_azure_container_registry_managed_identity_id": "apps_AZURE_CONTAINER_REGISTRY_MANAGED_IDENTITY_ID",
		} {
			if got := parameters[input].Value; got != "[reference('infrastructure').outputs."+output+".value]" {
				t.Fatalf("%s input %s does not use infrastructure output %s: %q", module, input, output, got)
			}
		}
		if got := parameters[want.role+"_containerimage"].Value; !strings.Contains(got, "@sha256:") ||
			!strings.Contains(got, "apps_AZURE_CONTAINER_REGISTRY_ENDPOINT.value") && !strings.Contains(got, "variables('registryEndpoint')") ||
			!strings.Contains(got, "parameters('workloads')."+want.image+".repository") ||
			!strings.Contains(got, "parameters('workloads')."+want.image+".sha256") {
			t.Fatalf("%s image is not bound to its registry, repository and digest: %q", module, got)
		}
		for input, parameter := range parameters {
			if rootName, ok := strings.CutSuffix(input, "_value"); ok && parameter.Value != "[parameters('"+rootName+"')]" {
				t.Fatalf("%s input %s is not bound to its reviewed value: %q", module, input, parameter.Value)
			}
		}
	}
	if got := modules["provision"].Properties.Parameters["postgres_outputs_hostname"].Value; got != "[reference('infrastructure').outputs.postgres_hostName.value]" {
		t.Fatalf("provisioning does not use the private PostgreSQL host: %q", got)
	}
	for _, name := range containerAppsSecretParameters {
		if !strings.EqualFold(template.Parameters[name].Type, "secureString") {
			t.Fatalf("deployment parameter %s must remain secure", name)
		}
		for _, name := range []string{"postgres_sku_name", "postgres_sku_tier"} {
			if got := modules["infrastructure"].Properties.Parameters[name].Value; got != "[parameters('"+name+"')]" {
				t.Fatalf("infrastructure SKU parameter %s is not bound: %q", name, got)
			}
		}
		if got := modules["infrastructure"].Properties.Parameters[name].Value; got != "[parameters('"+name+"')]" {
			t.Fatalf("infrastructure secret %s is not bound to its reviewed reference: %q", name, got)
		}
	}
	if got := modules["infrastructure"].Properties.Parameters["principalId"].Value; got != "[parameters('principalId')]" {
		t.Fatalf("infrastructure does not use the reviewed principal: %q", got)
	}
}

func checkPostgresSKUBindings(t *testing.T, directory string) {
	t.Helper()
	var main struct {
		Resources []struct {
			Name       string `json:"name"`
			Properties struct {
				Parameters map[string]struct {
					Value string `json:"value"`
				} `json:"parameters"`
			} `json:"properties"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(compileSampleJSON(t, filepath.Join(directory, "aspire", "main.bicep")), &main); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, resource := range main.Resources {
		if resource.Name != "postgres" {
			continue
		}
		found = true
		for _, name := range []string{"postgres_sku_name", "postgres_sku_tier"} {
			if got := resource.Properties.Parameters[name].Value; got != "[parameters('"+name+"')]" {
				t.Fatalf("postgres module parameter %s is not bound: %q", name, got)
			}
		}
	}
	if !found {
		t.Fatal("missing postgres module")
	}
	var postgres struct {
		Resources []struct {
			Type string            `json:"type"`
			SKU  map[string]string `json:"sku"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(compileSampleJSON(t, filepath.Join(directory, "aspire", "postgres", "postgres.bicep")), &postgres); err != nil {
		t.Fatal(err)
	}
	found = false
	for _, resource := range postgres.Resources {
		if resource.Type != "Microsoft.DBforPostgreSQL/flexibleServers" {
			continue
		}
		found = true
		for field, name := range map[string]string{"name": "postgres_sku_name", "tier": "postgres_sku_tier"} {
			if got := resource.SKU[field]; got != "[parameters('"+name+"')]" {
				t.Fatalf("postgres SKU %s is not parameterized: %q", field, got)
			}
		}
	}
	if !found {
		t.Fatal("missing PostgreSQL flexible server")
	}
}

func compileSample(t *testing.T, filename string) sampleARM {
	t.Helper()
	var template sampleARM
	if err := json.Unmarshal(compileSampleJSON(t, filename), &template); err != nil {
		t.Fatal(err)
	}
	return template
}

func compileSampleJSON(t *testing.T, filename string) []byte {
	t.Helper()
	command := exec.Command("bicep", "build", filename, "--no-restore", "--stdout")
	var diagnostics bytes.Buffer
	command.Stderr = &diagnostics
	output, err := command.Output()
	if err != nil {
		t.Fatalf("official Bicep compilation failed: %v\n%s", err, &diagnostics)
	}
	return output
}

func countCompiledResources(t *testing.T, template sampleARM, counts map[string]int) {
	t.Helper()
	for resource := range compiledResources(t, template) {
		counts[resource.Type]++
	}
}

func compiledResources(t *testing.T, template sampleARM) func(func(sampleResource) bool) {
	t.Helper()
	return func(yield func(sampleResource) bool) { walkCompiledResources(t, template, yield) }
}

func walkCompiledResources(t *testing.T, template sampleARM, yield func(sampleResource) bool) bool {
	t.Helper()
	var resources []sampleResource
	if len(template.Resources) == 0 {
		t.Fatal("compiler omitted resources")
	}
	if template.Resources[0] == '[' {
		if err := json.Unmarshal(template.Resources, &resources); err != nil {
			t.Fatal(err)
		}
	} else {
		var values map[string]sampleResource
		if err := json.Unmarshal(template.Resources, &values); err != nil {
			t.Fatal(err)
		}
		for _, resource := range values {
			resources = append(resources, resource)
		}
	}
	for _, resource := range resources {
		if !yield(resource) || resource.Type == "Microsoft.Resources/deployments" && resource.Properties.Template != nil && !walkCompiledResources(t, *resource.Properties.Template, yield) {
			return false
		}
	}
	return true
}
