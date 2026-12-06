package topology

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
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

// aspireTemplate mimics the parameter surface of `aspire publish` output.
func aspireTemplate(omit ...string) []byte {
	names := []string{"location", "resourceGroupName", "dashboard_containerimage"}
	for _, parameter := range containerAppsParameters {
		names = append(names, parameter.Aspire)
	}
	slices.Sort(names)
	names = slices.Compact(names)
	var template strings.Builder
	template.WriteString("targetScope = 'subscription'\n\n")
	for _, name := range names {
		if !slices.Contains(omit, name) {
			fmt.Fprintf(&template, "param %s string\n", name)
		}
	}
	for _, name := range slices.Sorted(maps.Values(containerAppsSecretParameters)) {
		if !slices.Contains(omit, name) {
			fmt.Fprintf(&template, "\n@secure()\nparam %s string\n", name)
		}
	}
	template.WriteString("\nresource rg 'Microsoft.Resources/resourceGroups@2023-07-01' = {\n  name: resourceGroupName\n  location: location\n}\n")
	return []byte(template.String())
}

func aspireTestPublisher(t *testing.T, profiles *[]string, omit ...string) Publisher {
	t.Helper()
	return publisherFunc(func(ctx context.Context, output, profile string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if profiles != nil {
			*profiles = append(*profiles, profile)
		}
		if err := os.MkdirAll(filepath.Join(output, "apps"), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(output, "main.bicep"), aspireTemplate(omit...), 0o600); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(output, "apps", "apps.module.bicep"), []byte("param location string\n"), 0o600)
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
		{"full-azure", "full-azure"},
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
			if !slices.Equal(slices.Sorted(maps.Keys(manifest.Aspire)), []string{"aspire/apps/apps.module.bicep", "aspire/main.bicep"}) {
				t.Fatalf("manifest does not hash every published file: %v", manifest.Aspire)
			}
			script, err := os.ReadFile(filepath.Join(directory, "scripts", "what-if.sh"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(script), `az deployment sub what-if --subscription "$1" --location "$2"`) ||
				!strings.Contains(string(script), "--template-file aspire/main.bicep --parameters @parameters.json") {
				t.Fatalf("what-if script does not target the subscription-scoped Aspire template: %s", script)
			}
			validate, err := os.ReadFile(filepath.Join(directory, "scripts", "validate.sh"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(validate), "bicep build 'aspire/main.bicep'") || !strings.Contains(string(validate), "bicep build 'aspire/apps/apps.module.bicep'") {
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
		{"undeclared-parameter", aspireTestPublisher(t, nil, "github_app_id", "session_secret"), "github_app_id, session_secret"},
		{"missing-main", publisherFunc(func(_ context.Context, output, _ string) error {
			return os.MkdirAll(output, 0o700)
		}), "did not produce aspire/main.bicep"},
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
