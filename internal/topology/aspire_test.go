package topology

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type publisherFunc func(context.Context, string, string) error

func (f publisherFunc) Publish(ctx context.Context, output, profile string) error {
	return f(ctx, output, profile)
}

// The fixture models split publication without creating Azure workload resources.
func aspireTestPublisher(t *testing.T, profiles *[]string) Publisher {
	t.Helper()
	return publisherFunc(func(ctx context.Context, output, profile string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if profiles != nil {
			*profiles = append(*profiles, profile)
		}
		common := "location apps_outputs_azure_container_apps_environment_default_domain apps_outputs_azure_container_apps_environment_id " +
			"apps_outputs_azure_container_registry_endpoint apps_outputs_azure_container_registry_managed_identity_id postgres_run_retention_days_value "
		collector := "collector_vault_outputs_name github_app_id_value native_inventory_digest_value control_repository_value"
		workloads := map[string]string{
			"db-provision": "provision_vault_outputs_name postgres_outputs_hostname",
			"dashboard": "web_vault_outputs_name trusted_proxy_cidrs_value github_client_id_value github_admin_users_value " +
				"github_allowed_orgs_value github_allowed_teams_value github_allowed_users_value github_app_id_value native_inventory_digest_value",
			"collector": collector,
			"backfill":  collector,
		}
		var infrastructure strings.Builder
		infrastructure.WriteString("targetScope = 'subscription'\nparam location string\nparam resourceGroupName string\nparam principalId string\nparam postgres_sku_name string\nparam postgres_sku_tier string\n")
		for _, name := range slices.Sorted(maps.Values(containerAppsSecretParameters)) {
			fmt.Fprintf(&infrastructure, "@secure()\nparam %s string\n", name)
		}
		for _, name := range []string{"apps_AZURE_CONTAINER_APPS_ENVIRONMENT_DEFAULT_DOMAIN", "apps_AZURE_CONTAINER_APPS_ENVIRONMENT_ID",
			"apps_AZURE_CONTAINER_REGISTRY_ENDPOINT", "apps_AZURE_CONTAINER_REGISTRY_MANAGED_IDENTITY_ID",
			"provision_vault_name", "web_vault_name", "collector_vault_name", "postgres_hostName"} {
			fmt.Fprintf(&infrastructure, "output %s string = 'fixture'\n", name)
		}
		for _, workload := range slices.Sorted(maps.Keys(workloads)) {
			role := strings.ReplaceAll(workload, "-", "_")
			fmt.Fprintf(&infrastructure, "output %s_identity_id string = 'fixture'\noutput %s_identity_clientId string = 'fixture'\n", role, role)
			var module strings.Builder
			for _, name := range strings.Fields(common + workloads[workload] + " " + role + "_containerimage " +
				role + "_identity_outputs_id " + role + "_identity_outputs_clientid") {
				fmt.Fprintf(&module, "param %s string\n", name)
			}
			if err := os.MkdirAll(filepath.Join(output, workload), 0o700); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(output, workload, workload+".bicep"), []byte(module.String()), 0o600); err != nil {
				return err
			}
		}
		return os.WriteFile(filepath.Join(output, "main.bicep"), []byte(infrastructure.String()), 0o600)
	})
}

func TestAppHostParametersMatchPublish(t *testing.T) {
	source, err := os.ReadFile("../../server/aspire/publish.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range AppHostParameters {
		if !bytes.Contains(source, []byte(`"`+name+`"`)) {
			t.Fatalf("AppHost parameter %s is not declared by server/aspire/publish.go", name)
		}
	}
	for requirement, parameter := range containerAppsParameters {
		if parameter.Aspire == "location" || parameter.Aspire == "resourceGroupName" {
			continue
		}
		if !slices.Contains(AppHostParameters, strings.ReplaceAll(parameter.Aspire, "_", "-")) {
			t.Fatalf("%s maps to undeclared AppHost parameter %s", requirement, parameter.Aspire)
		}
	}
	for requirement, name := range containerAppsSecretParameters {
		if !slices.Contains(AppHostParameters, strings.ReplaceAll(name, "_", "-")) {
			t.Fatalf("%s maps to undeclared AppHost parameter %s", requirement, name)
		}
	}
}

func installAspireFixture(t *testing.T, body string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "aspire"), []byte("#!/usr/bin/env bash\nset -eu\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestAspireCLIPublishContract(t *testing.T) {
	directory := t.TempDir()
	appHost := filepath.Join(directory, "apphost.go")
	if err := os.WriteFile(appHost, []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(directory, "log")
	t.Setenv("ASPIRE_TEST_LOG", log)
	t.Setenv("Parameters__session-secret", "inherited-real-value")
	lookups := "printf 'CAO_ASPIRE_DEPLOYMENT=%s\\n' \"$CAO_ASPIRE_DEPLOYMENT\" >> \"$ASPIRE_TEST_LOG\"\n"
	for _, name := range AppHostParameters {
		lookups += "printf 'Parameters__" + name + "=%s\\n' \"$(printenv 'Parameters__" + name + "')\" >> \"$ASPIRE_TEST_LOG\"\n"
	}
	installAspireFixture(t, `printf '%s\n' "$@" > "$ASPIRE_TEST_LOG"
`+lookups+`pwd >> "$ASPIRE_TEST_LOG"
printf 'review this publish warning\n' >&2`)
	var diagnostics bytes.Buffer
	output := filepath.Join(directory, "out")
	if err := (AspireCLI{AppHost: appHost, Diagnostics: &diagnostics}).Publish(context.Background(), output, "full-azure"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	if !strings.HasPrefix(text, "publish\n--apphost\n"+appHost+"\n-o\n"+output+"\n--non-interactive\n--nologo\n") {
		t.Fatalf("unexpected Aspire invocation: %s", text)
	}
	if !strings.Contains(text, "CAO_ASPIRE_DEPLOYMENT=full-azure\n") || !strings.Contains(text, "\n"+directory+"\n") {
		t.Fatalf("missing profile or AppHost working directory: %s", text)
	}
	for _, name := range AppHostParameters {
		if !strings.Contains(text, "Parameters__"+name+"=PLACEHOLDER\n") {
			t.Fatalf("missing placeholder for %s", name)
		}
	}
	if strings.Contains(text, "inherited-real-value") {
		t.Fatal("inherited parameter value reached aspire publish")
	}
	if diagnostics.String() != "review this publish warning\n" {
		t.Fatalf("diagnostics not forwarded: %q", diagnostics.String())
	}

	installAspireFixture(t, "printf 'AppHost failed to build\\n' >&2\nexit 3")
	if err := (AspireCLI{AppHost: appHost}).Publish(context.Background(), output, "azure-container-apps"); err == nil || !strings.Contains(err.Error(), "AppHost failed to build") {
		t.Fatalf("lost Aspire diagnostics: %v", err)
	}
	for _, test := range []struct {
		name, appHost, profile, want string
	}{
		{"wrong-file", filepath.Join(directory, "log"), "azure-container-apps", "apphost.go"},
		{"missing-file", filepath.Join(directory, "missing", "apphost.go"), "azure-container-apps", "existing regular file"},
		{"directory", filepath.Join(directory, "dir", "apphost.go"), "azure-container-apps", "existing regular file"},
		{"profile", appHost, "single-vm", "unsupported Aspire publish profile"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.name == "directory" {
				if err := os.MkdirAll(test.appHost, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if err := (AspireCLI{AppHost: test.appHost}).Publish(context.Background(), output, test.profile); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("wanted %q, got %v", test.want, err)
			}
		})
	}
	t.Setenv("PATH", t.TempDir())
	if err := (AspireCLI{AppHost: appHost}).Publish(context.Background(), output, "azure-container-apps"); err == nil || !strings.Contains(err.Error(), "https://aspire.dev/get-started/install-cli/") {
		t.Fatalf("missing Aspire CLI was not actionable: %v", err)
	}
}

func TestContainerAppsAspireBundle(t *testing.T) {
	for _, test := range []struct {
		example, profile string
	}{
		{"azure-container-apps", "azure-container-apps"},
		{"full-azure", "azure-container-apps"},
	} {
		t.Run(test.example, func(t *testing.T) {
			content, err := ExampleFor(test.example)
			if err != nil {
				t.Fatal(err)
			}
			directory := filepath.Join(t.TempDir(), "bundle")
			var profiles []string
			if _, err := Generate(context.Background(), content, directory, aspireTestPublisher(t, &profiles), bundleTestValidator(t)); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(profiles, []string{test.profile}) {
				t.Fatalf("published profiles %v, want %s", profiles, test.profile)
			}
			if _, err := Check(context.Background(), directory); err != nil {
				t.Fatal(err)
			}
			for _, absent := range []string{"main.bicep", "postgres.bicep", "collector.bicep", "provisioning.bicep", "worker-roles.bicep"} {
				if _, err := os.Lstat(filepath.Join(directory, absent)); err == nil {
					t.Fatalf("container apps bundle still embeds %s", absent)
				}
			}
			var manifest struct {
				Aspire map[string]string `json:"aspire"`
			}
			raw, err := os.ReadFile(filepath.Join(directory, "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(raw, &manifest); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(slices.Sorted(maps.Keys(manifest.Aspire)), []string{
				"aspire/backfill/backfill.bicep", "aspire/collector/collector.bicep", "aspire/dashboard/dashboard.bicep",
				"aspire/db-provision/db-provision.bicep", "aspire/main.bicep",
			}) {
				t.Fatalf("manifest does not hash every published file: %v", manifest.Aspire)
			}
			script, err := os.ReadFile(filepath.Join(directory, "scripts", "what-if.sh"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(script), `az deployment sub what-if --subscription "$subscription" --location "$location"`) ||
				!strings.Contains(string(script), `--template-file deploy.bicep --parameters @parameters.json "principalId=$principal" "$@"`) {
				t.Fatalf("what-if script does not target the subscription deployment entry point: %s", script)
			}
			validate, err := os.ReadFile(filepath.Join(directory, "scripts", "validate.sh"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(validate), "bicep build 'deploy.bicep'") || !strings.Contains(string(validate), "bicep build 'aspire/backfill/backfill.bicep'") {
				t.Fatalf("validation script omits published templates: %s", validate)
			}

			published := filepath.Join(directory, "aspire", "main.bicep")
			original, err := os.ReadFile(published)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(published, append(original, '\n'), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Check(context.Background(), directory); err == nil || !strings.Contains(err.Error(), "drift") {
				t.Fatalf("accepted a tampered Aspire template: %v", err)
			}
			if err := os.WriteFile(published, original, 0o600); err != nil {
				t.Fatal(err)
			}
			extra := filepath.Join(directory, "aspire", "extra.bicep")
			if err := os.WriteFile(extra, []byte("param x string\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Check(context.Background(), directory); err == nil || !strings.Contains(err.Error(), "aspire/extra.bicep") {
				t.Fatalf("accepted an unlisted Aspire file: %v", err)
			}
			if err := os.Remove(extra); err != nil {
				t.Fatal(err)
			}
			if _, err := Check(context.Background(), directory); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestContainerAppsAspireBundleRejectsInvalidPublication(t *testing.T) {
	content, err := Example()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name      string
		publisher Publisher
		want      string
	}{
		{"nil-publisher", nil, "requires an Aspire publisher"},
		{"missing-main", publisherFunc(func(_ context.Context, output, _ string) error {
			return os.MkdirAll(output, 0o700)
		}), "missing aspire/main.bicep"},
		{"missing-workload", publisherFunc(func(ctx context.Context, output, profile string) error {
			if err := aspireTestPublisher(t, nil).Publish(ctx, output, profile); err != nil {
				return err
			}
			return os.Remove(filepath.Join(output, "collector", "collector.bicep"))
		}), "missing aspire/collector/collector.bicep"},
		{"symlink", publisherFunc(func(ctx context.Context, output, profile string) error {
			if err := aspireTestPublisher(t, nil).Publish(ctx, output, profile); err != nil {
				return err
			}
			return os.Symlink(filepath.Join(output, "main.bicep"), filepath.Join(output, "linked.bicep"))
		}), "non-regular"},
		{"outside-output", publisherFunc(func(ctx context.Context, output, profile string) error {
			if err := aspireTestPublisher(t, nil).Publish(ctx, output, profile); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(filepath.Dir(output), "stray.bicep"), []byte("param x string\n"), 0o600)
		}), "stray.bicep"},
	} {
		t.Run(test.name, func(t *testing.T) {
			parent := t.TempDir()
			directory := filepath.Join(parent, "bundle")
			validator := validatorFunc(func(context.Context, string, []string) error { return nil })
			if _, err := Generate(context.Background(), content, directory, test.publisher, validator); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("wanted %q, got %v", test.want, err)
			}
			if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
				t.Fatalf("failed generation published output or left staging files: %v, %v", entries, err)
			}
		})
	}
}

func TestSubscriptionWhatIfPassesReviewedPhase(t *testing.T) {
	directory := t.TempDir()
	scripts := filepath.Join(directory, "scripts")
	if err := os.Mkdir(scripts, 0o700); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(scripts, "what-if.sh")
	if err := os.WriteFile(script, []byte(subscriptionWhatIfScript(deploymentTemplate, "parameters.json")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "az"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	base := []string{"deployment", "sub", "what-if", "--subscription", "subscription", "--location", "eastus",
		"--template-file", "deploy.bicep", "--parameters", "@parameters.json", "principalId=principal"}
	for _, phase := range []string{"", `{"phase": "provisioning", "provisioningImage": {"repository": "db-provision", "sha256": "` + strings.Repeat("a", 64) + `"}}`} {
		args := []string{script, "subscription", "eastus", "principal"}
		want := slices.Clone(base)
		if phase != "" {
			args = append(args, phase)
			want = append(want, "workloads="+phase)
		}
		out, err := exec.Command("sh", args...).CombinedOutput()
		if err != nil || string(out) != strings.Join(want, "\n")+"\n" {
			t.Fatalf("unexpected what-if arguments for phase %q: %q, %v", phase, out, err)
		}
	}
}

func TestOptionalWhatIfRequiresDeployedNames(t *testing.T) {
	directory := t.TempDir()
	scripts := filepath.Join(directory, "scripts")
	if err := os.Mkdir(scripts, 0o700); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(scripts, "what-if-optional.sh")
	if err := os.WriteFile(script, []byte(optionalWhatIfScript), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "az"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, names := range [][]string{nil, {"", "registry"}, {"aspire-vnet", ""}} {
		args := append([]string{script, "subscription", "resource-group"}, names...)
		out, err := exec.Command("sh", args...).CombinedOutput()
		if err == nil || !bytes.Contains(out, []byte("BASELINE_VNET_NAME REGISTRY_NAME")) || bytes.Contains(out, []byte("deployment\n")) {
			t.Fatalf("invalid optional parameters reached Azure CLI: %q, %v", out, err)
		}
	}
	out, err := exec.Command("sh", script, "subscription", "resource-group", "aspire-vnet", "registry").CombinedOutput()
	want := []string{"deployment", "group", "what-if", "--subscription", "subscription", "--resource-group", "resource-group",
		"--template-file", "optional/hosts.bicep", "--parameters", "@optional/parameters.json",
		"baselineVirtualNetworkName=aspire-vnet", "containerRegistryName=registry"}
	if err != nil || string(out) != strings.Join(want, "\n")+"\n" {
		t.Fatalf("optional what-if did not pass the deployed names: %q, %v", out, err)
	}
}

func TestContainerAppsRemovedParameters(t *testing.T) {
	for _, name := range removedContainerAppsParameters {
		t.Run(name, func(t *testing.T) {
			input := containerAppsRequirements(t)
			input.Azure.Parameters[name] = "retired"
			content, err := yaml.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Generate(context.Background(), content, filepath.Join(t.TempDir(), "bundle"), aspireTestPublisher(t, nil), bundleTestValidator(t))
			if err == nil || !strings.Contains(err.Error(), name+" was removed for Container Apps") || !strings.Contains(err.Error(), "aspire publish") {
				t.Fatalf("removed parameter %s was not explained: %v", name, err)
			}
		})
	}
}
