package topology

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// containerAppsParameter maps one reviewed requirement parameter to the
// parameter emitted by `aspire publish` for the Go AppHost. All AppHost
// parameters are strings, so arrays and numbers are serialized for the AppHost.
type containerAppsParameter struct {
	Aspire     string
	Definition ParameterDefinition
}

func intPointer(value int) *int             { return &value }
func floatPointer(value float64) *float64   { return &value }
func emptyArrayDefault() []byte             { return []byte("[]") }
func stringDefinition() ParameterDefinition { return ParameterDefinition{Type: "string"} }

// containerAppsParameters is the Container Apps requirement contract. It
// replaces the retired compiled Bicep contract: `aspire publish` now owns the
// infrastructure template, and this contract owns reviewed operator inputs.
var containerAppsParameters = map[string]containerAppsParameter{
	"location":                   {"location", stringDefinition()},
	"deploymentName":             {"resourceGroupName", ParameterDefinition{Type: "string", MinLength: intPointer(2), MaxLength: intPointer(19)}},
	"githubClientId":             {"github_client_id", stringDefinition()},
	"githubAllowedOrganizations": {"github_allowed_orgs", ParameterDefinition{Type: "array", DefaultValue: emptyArrayDefault()}},
	"githubAllowedTeams":         {"github_allowed_teams", ParameterDefinition{Type: "array", DefaultValue: emptyArrayDefault()}},
	"githubAllowedUsers":         {"github_allowed_users", ParameterDefinition{Type: "array", DefaultValue: emptyArrayDefault()}},
	"githubAdminUsers":           {"github_admin_users", ParameterDefinition{Type: "array", MinLength: intPointer(1)}},
	"trustedProxyCidrs":          {"trusted_proxy_cidrs", ParameterDefinition{Type: "array", MinLength: intPointer(1)}},
	"githubAppId":                {"github_app_id", stringDefinition()},
	"nativeInventoryDigest":      {"native_inventory_digest", stringDefinition()},
	"controlRepository":          {"control_repository", stringDefinition()},
	"postgresRunRetentionDays":   {"postgres_run_retention_days", ParameterDefinition{Type: "int", MinValue: floatPointer(7), MaxValue: floatPointer(3650)}},
	"postgresSkuName":            {"postgres_sku_name", ParameterDefinition{Type: "string", MinLength: intPointer(1), DefaultValue: []byte(`"Standard_B1ms"`)}},
	"postgresSkuTier":            {"postgres_sku_tier", ParameterDefinition{Type: "string", AllowedValues: []any{"Burstable", "GeneralPurpose", "MemoryOptimized"}, DefaultValue: []byte(`"Burstable"`)}},
}

// containerAppsSecretParameters maps vault-referenced requirement secrets to
// AppHost secret parameters. Optional host secrets stay in
// runtime-secret-references.json only.
var containerAppsSecretParameters = map[string]string{
	"githubClientSecret":            "github_client_secret",
	"sessionSecret":                 "session_secret",
	"githubWebhookSecret":           "github_webhook_secret",
	"postgresAdministratorPassword": "postgres_admin_password",
	"postgresOwnerPassword":         "postgres_owner_password",
	"postgresRuntimePassword":       "postgres_runtime_password",
	"collectorPrivateKey":           "collector_private_key",
}

const aspireOwnedParameter = "was removed for Container Apps: the Aspire AppHost defines the images, container registry and Key Vault names; `aspire publish` emits their templates; delete the field"

var removedContainerAppsParameters = []string{
	"containerRegistryName", "keyVaultName", "dashboardImage", "provisioningImage", "collectorImage",
	"runtimeEnabled",
}

// AppHostParameters lists every parameter declared by server/aspire/publish.go
// that has no published default. Non-interactive publish needs a value for
// each; the deployment entry point forwards reviewed values from parameters.json.
var AppHostParameters = []string{
	"postgres-admin-password", "postgres-owner-password", "postgres-runtime-password",
	"postgres-sku-name", "postgres-sku-tier",
	"postgres-run-retention-days", "github-client-id", "github-client-secret",
	"github-admin-users", "github-allowed-orgs", "github-allowed-teams", "github-allowed-users",
	"trusted-proxy-cidrs", "session-secret", "github-webhook-secret", "github-app-id",
	"native-inventory-digest", "control-repository", "collector-private-key",
}

func containerAppsDefinitions() map[string]ParameterDefinition {
	definitions := map[string]ParameterDefinition{}
	for name, parameter := range containerAppsParameters {
		definitions[name] = parameter.Definition
	}
	return definitions
}

// aspireParameterValue serializes a validated requirement value for an AppHost
// string parameter. Bicep scope parameters keep their native string type.
func aspireParameterValue(name string, value any) (string, error) {
	if values, ok := list(value); ok {
		for _, entry := range values {
			if strings.Contains(entry, ",") {
				return "", fmt.Errorf("%s entries must not contain commas", name)
			}
		}
		return strings.Join(values, ","), nil
	}
	switch typed := value.(type) {
	case string:
		return typed, nil
	case bool:
		return strconv.FormatBool(typed), nil
	}
	if number, ok := numeric(value); ok {
		return strconv.FormatInt(int64(number), 10), nil
	}
	return "", fmt.Errorf("unsupported value for Azure parameter %s", name)
}

// containerAppsArmParameters emits every mapped AppHost parameter, including
// defaults, because the deployment entry point declares them without defaults.
func containerAppsArmParameters(input Requirements, value func(string) any) (map[string]Parameter, error) {
	result := map[string]Parameter{}
	for _, name := range slices.Sorted(maps.Keys(containerAppsParameters)) {
		text, err := aspireParameterValue(name, value(name))
		if err != nil {
			return nil, err
		}
		result[containerAppsParameters[name].Aspire] = Parameter{Value: text}
	}
	for name, aspireName := range containerAppsSecretParameters {
		ref := input.secretReference(name)
		result[aspireName] = Parameter{Reference: &ref}
	}
	return result, nil
}
