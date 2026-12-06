package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeployBundleCommandsOffline(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	bin := filepath.Join(directory, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "bicep"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	profiles := filepath.Join(directory, "aspire-profiles.log")
	aspire := "#!/bin/sh\nset -eu\n[ \"$1 $2\" = \"publish --apphost\" ] && [ \"$4\" = -o ]\n" +
		"printf '%s\\n' \"$CAO_ASPIRE_DEPLOYMENT\" >> '" + profiles + "'\n" +
		"mkdir -p \"$5\"\nprintf \"targetScope = 'subscription'\\n\" > \"$5/main.bicep\"\n" +
		"for role in db-provision dashboard collector backfill; do\n" +
		"  mkdir -p \"$5/$role\"\n  touch \"$5/$role/$role.bicep\"\ndone\n"
	if err := os.WriteFile(filepath.Join(bin, "aspire"), []byte(aspire), 0o700); err != nil {
		t.Fatal(err)
	}
	appHost := filepath.Join(directory, "server", "aspire", "apphost.go")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	config, output := filepath.Join(directory, "requirements.yaml"), filepath.Join(directory, "bundle")
	run := func(args ...string) (string, error) {
		t.Helper()
		root := newRootCommand("test", func(context.Context) (string, error) {
			t.Fatal("offline deployment commands must not probe GitHub")
			return "", nil
		})
		var buffer bytes.Buffer
		root.SetOut(&buffer)
		root.SetErr(&buffer)
		root.SetArgs(append([]string{"deploy"}, args...))
		err := root.ExecuteContext(context.Background())
		return buffer.String(), err
	}

	explicit := filepath.Join(directory, "release", "apphost.go")
	containerConfig := filepath.Join(directory, "missing-apphost.yaml")
	if text, err := run("init", "--deployment", "azure-container-apps", "--out", containerConfig); err != nil {
		t.Fatalf("init: %s: %v", text, err)
	}
	if _, err := run("generate", "--config", containerConfig, "--out", filepath.Join(directory, "missing-apphost")); err == nil || !strings.Contains(err.Error(), "--apphost") {
		t.Fatalf("missing AppHost was not reported: %v", err)
	}
	for _, path := range []string{appHost, explicit} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("package main\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"--help"}, {"init", "--out", config}, {"generate", "--config", config, "--out", output}, {"check", output},
	} {
		if text, err := run(args...); err != nil {
			t.Fatalf("%v: %s: %v", args, text, err)
		}
	}
	for _, profile := range []string{"azure-container-apps", "full-azure"} {
		profileConfig := filepath.Join(directory, profile+".yaml")
		profileOutput := filepath.Join(directory, profile)
		generate := []string{"generate", "--config", profileConfig, "--out", profileOutput}
		if profile == "full-azure" {
			generate = append(generate, "--apphost", explicit)
		}
		for _, args := range [][]string{
			{"init", "--deployment", profile, "--out", profileConfig},
			generate,
			{"check", profileOutput},
		} {
			if text, err := run(args...); err != nil {
				t.Fatalf("%v: %s: %v", args, text, err)
			}
		}
	}
	for _, args := range [][]string{
		{"init", "--out", config}, {"generate", "--config", config, "--out", output}, {"generate", "--config", config}, {"check"}, {"generate", "--unknown"},
		{"azure", "--plan"}, {"init", "--deployment", "azure-functions", "--out", filepath.Join(directory, "retired.yaml")},
		{"init", "--deployment", "single-vm", "--out", filepath.Join(directory, "single-vm.yaml")},
		{"init", "--deployment", "minimal-azure", "--out", filepath.Join(directory, "minimal-azure.yaml")},
	} {
		if _, err := run(args...); err == nil {
			t.Fatalf("expected failure: %v", args)
		}
	}
	if got, err := os.ReadFile(profiles); err != nil || string(got) != strings.Repeat("azure-container-apps\n", 3) {
		t.Fatalf("Aspire profiles = %q, %v", got, err)
	}
	bundle := filepath.Join(directory, "azure-container-apps")
	edited := filepath.Join("aspire", "main.bicep")
	if err := os.WriteFile(filepath.Join(bundle, edited), []byte("edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run("check", bundle); err == nil || !strings.Contains(err.Error(), "drift") {
		t.Fatalf("expected drift for %s: %v", edited, err)
	}
}

func TestTopologyCommandRemoved(t *testing.T) {
	root := newRootCommand("test", func(context.Context) (string, error) {
		t.Fatal("removed command must not probe GitHub")
		return "", nil
	})
	root.SetArgs([]string{"topology"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), `unknown command "topology"`) {
		t.Fatalf("removed topology command was accepted: %v", err)
	}
}
