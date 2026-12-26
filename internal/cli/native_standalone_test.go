package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNativeStandaloneBinary(t *testing.T) {
	repository, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	binary := filepath.Join(directory, "gh-cao")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, "./cmd/gh-cao")
	build.Dir = repository
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build standalone binary: %v\n%s", err, output)
	}
	working := t.TempDir()
	inventory := filepath.Join(t.TempDir(), "inventory.json")
	writeTestFile(t, inventory, `{"campaigns":{"rows":[{"campaign":"dependabot","observed-at":"2026-01-01T00:00:00.000Z"}]}}`)
	for _, args := range [][]string{
		{"version"}, {"pages", "--json"}, {"queries", "--json"}, {"query-info", "campaign-runs", "--json"},
		{"prompt", "campaign-runs", "--param", "campaign=dependabot"},
		{"setup", "auth", "hosted-cli", "--repo", "acme/control", "--target-repository", "acme/target", "--dry-run"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			command := exec.Command(binary, args...)
			command.Dir = working
			command.Env = append(os.Environ(), "PATH=", "CAO_RUNTIME_ROOT=/not-an-installed-runtime")
			command.Stdin = strings.NewReader(`{"name":"empty-runs","from":"runs","limit":3}`)
			output, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("standalone execution: %v\n%s", err, output)
			}
			if args[0] != "version" && args[0] != "prompt" && !json.Valid(output) {
				t.Fatalf("command did not return JSON: %s", output)
			}
			if strings.Contains(string(output), `"availability": "unavailable"`) {
				t.Fatalf("standalone query unavailable: %s", output)
			}
		})
	}
	validation := exec.Command(binary, "validate")
	validation.Dir = working
	validation.Env = append(os.Environ(), "PATH=", "CAO_RUNTIME_ROOT=/not-an-installed-runtime")
	output, err := validation.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(output), `unknown command "validate"`) {
		t.Fatalf("standalone binary accepted Actions-only validation: %v\n%s", err, output)
	}
	t.Run("Azure DevOps setup has one command path", func(t *testing.T) {
		for _, alias := range []bool{false, true} {
			args := append(setupExternalTestArgs("ado"), "--json")
			if alias {
				args = []string{"setup", "azure-devops"}
			}
			command := exec.Command(binary, args...)
			command.Dir = working
			command.Env = []string{"PATH=", "NO_COLOR=1", "HOME=" + working}
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr
			err := command.Run()
			if alias {
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 1 || stdout.Len() != 0 ||
					stderr.String() != "error: unknown command \"azure-devops\" for \"gh cao setup\"\n" {
					t.Fatalf("removed setup alias: %v, stdout=%q, stderr=%q", err, &stdout, &stderr)
				}
				continue
			}
			var report setupExternalReport
			if err != nil || stderr.Len() != 0 || json.Unmarshal(stdout.Bytes(), &report) != nil ||
				report.Provider != "ado" || report.Status != "prepared-only" {
				t.Fatalf("offline ado setup: %v, stdout=%q, stderr=%q", err, &stdout, &stderr)
			}
		}
	})
	t.Run("setup preparation honors flags without ambient configuration", func(t *testing.T) {
		for _, dryRun := range []string{"true", "false"} {
			path := filepath.Join(t.TempDir(), "settings.json")
			args := append(setupADXTestArgs(), "--output", path, "--dry-run="+dryRun)
			command := exec.Command(binary, args...)
			command.Dir = working
			command.Env = []string{"PATH=", "NO_COLOR=1", "HOME=" + working,
				"CAO_ADX_DATABASE=Ambient", "CAO_ADX_ENABLED=false", "CAO_ADX_DATA_APPROVED=false"}
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr
			if err := command.Run(); err != nil {
				t.Fatalf("offline ADX preparation: %v, stdout=%q, stderr=%q", err, &stdout, &stderr)
			}
			var settings map[string]string
			if err := json.Unmarshal(stdout.Bytes(), &settings); err != nil || settings["CAO_ADX_DATABASE"] != "Synthetic" ||
				settings["CAO_ADX_ENABLED"] != "true" || settings["CAO_ADX_DATA_APPROVED"] != "true" ||
				!strings.Contains(stderr.String(), "nothing deployed or verified") {
				t.Fatalf("explicit settings or output changed: %v, stdout=%q, stderr=%q", err, &stdout, &stderr)
			}
			content, err := os.ReadFile(path)
			if dryRun == "true" {
				if !os.IsNotExist(err) || strings.Contains(stderr.String(), "Saved ADX") {
					t.Fatalf("dry run wrote settings: %v, stderr=%q", err, &stderr)
				}
			} else if err != nil || !bytes.Equal(content, stdout.Bytes()) || !strings.Contains(stderr.String(), "Saved ADX") {
				t.Fatalf("explicit false dry run did not save settings: %v, stderr=%q", err, &stderr)
			}
		}
		for _, flag := range []string{"--data-approved=false", "--single-replica=false", "--endpoint="} {
			command := exec.Command(binary, append(setupADXTestArgs(), flag)...)
			command.Dir = working
			command.Env = []string{"PATH=", "NO_COLOR=1", "HOME=" + working,
				"CAO_ADX_DATA_APPROVED=true", "CAO_ADX_SINGLE_REPLICA=true", "CAO_ADX_ENDPOINT=https://synthetic.kusto.windows.net"}
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr
			err := command.Run()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || stdout.Len() != 0 ||
				!strings.HasPrefix(stderr.String(), "error: ") || strings.Count(stderr.String(), "\n") != 1 {
				t.Fatalf("invalid explicit flag %s: %v, stdout=%q, stderr=%q", flag, err, &stdout, &stderr)
			}
		}
	})
	t.Run("query modes reject conflicting inputs before storage access", func(t *testing.T) {
		for _, tt := range []struct {
			args    []string
			message string
		}{
			{[]string{"query", "--id", "campaign-runs"}, "--id requires --collection COLLECTION; pass QUERY_ID as a positional argument for a named query"},
			{[]string{"query", "--id="}, "--id requires --collection COLLECTION; pass QUERY_ID as a positional argument for a named query"},
			{[]string{"query", "campaign-runs", "--id", "run:one"}, "--id cannot be combined with a named query"},
			{[]string{"query", "campaign-runs", "--collection", "runs", "--id", "run:one"}, "--id cannot be combined with a named query"},
			{[]string{"query", "campaign-runs", "--collection", "runs"}, "--collection cannot be combined with a named query"},
			{[]string{"query", "campaign-runs", "--where", "status=failure"}, "--where cannot be combined with a named query"},
			{[]string{"query", "campaign-runs", "--stdin"}, "--stdin cannot be combined with a named query"},
			{[]string{"query", "campaign-runs", "--stdin=false"}, "--stdin cannot be combined with a named query"},
			{[]string{"query", "--collection", "runs", "--param", "campaign=one"}, "--param and --dashboard require a named dashboard query"},
			{[]string{"query", "--stdin", "--dashboard", "custom.json"}, "--param and --dashboard require a named dashboard query"},
		} {
			t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
				for _, storage := range []string{"", "invalid-postgres-url"} {
					command := exec.Command(binary, tt.args...)
					command.Dir = working
					command.Env = []string{"PATH=", "NO_COLOR=1", "HOME=" + working,
						"CAO_POSTGRES_URL=" + storage, "CAO_DASHBOARD_EXECUTABLE=" + filepath.Join(working, "missing-server")}
					var stdout, stderr bytes.Buffer
					command.Stdout, command.Stderr = &stdout, &stderr
					err := command.Run()
					var exit *exec.ExitError
					if !errors.As(err, &exit) || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != "error: "+tt.message+"\n" {
						t.Fatalf("query input error: %v, stdout=%q, stderr=%q", err, &stdout, &stderr)
					}
				}
			})
		}
	})
	t.Run("API cost rejects invalid selections before input access", func(t *testing.T) {
		for _, tt := range []struct {
			args    []string
			message string
		}{
			{[]string{"--calibrate"}, "--calibrate requires --server"},
			{[]string{"--input", "missing.json", "--wall-minutes", "1"}, "--wall-minutes cannot be combined with --input"},
			{[]string{"--input", "missing.json", "--scenario", "hard-bound"}, "--scenario cannot be combined with --input"},
			{[]string{"--input", "missing.json", "--calibrate=false"}, "--calibrate cannot be combined with --input"},
		} {
			for _, storage := range []string{"", "invalid-postgres-url"} {
				command := exec.Command(binary, append([]string{"api-cost"}, tt.args...)...)
				command.Dir = working
				command.Env = []string{"PATH=", "NO_COLOR=1", "HOME=" + working,
					"CAO_POSTGRES_URL=" + storage, "CAO_DASHBOARD_EXECUTABLE=" + filepath.Join(working, "missing-server")}
				var stdout, stderr bytes.Buffer
				command.Stdout, command.Stderr = &stdout, &stderr
				err := command.Run()
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != "error: "+tt.message+"\n" {
					t.Fatalf("API cost input error for %q: %v, stdout=%q, stderr=%q", tt.args, err, &stdout, &stderr)
				}
			}
		}
	})
	t.Run("Value evidence validates identities before execution", func(t *testing.T) {
		for _, operation := range []string{"publish", "import"} {
			for _, identity := range [][]string{{"org/*", "schema-check"}, {"Org/Repo", "Schema-check"}} {
				command := exec.Command(binary, append([]string{"value", operation}, identity...)...)
				command.Dir = working
				command.Env = []string{"PATH=", "NO_COLOR=1", "HOME=" + working}
				var stdout, stderr bytes.Buffer
				command.Stdout, command.Stderr = &stdout, &stderr
				err := command.Run()
				var exit *exec.ExitError
				want := "error: value " + operation + " requires OWNER/REPO and an exact lowercase workflow slug\n"
				if !errors.As(err, &exit) || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != want {
					t.Fatalf("Value identity error: %v, stdout=%q, stderr=%q", err, &stdout, &stderr)
				}
			}
		}
		report := filepath.Join(t.TempDir(), "report.json")
		writeTestFile(t, report, nativeImportTestReport("configured", "higher_is_better"))
		command := exec.Command(binary, "value", "import", "ORG/REPO", "schema-check", "--report", report, "--reviewed-measure")
		command.Dir = working
		command.Env = []string{"PATH=", "NO_COLOR=1", "HOME=" + working}
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		if err := command.Run(); err != nil || stderr.Len() != 0 {
			t.Fatalf("offline Value import: %v, stdout=%q, stderr=%q", err, &stdout, &stderr)
		}
		if _, err := nativeValuePacket(stdout.Bytes(), "org/repo", "schema-check"); err != nil {
			t.Fatalf("offline Value import returned invalid evidence: %v", err)
		}
	})
	files, err := os.ReadDir(working)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatal("standalone read-only commands wrote to the working directory")
	}
	t.Run("operator lifecycle without Node", func(t *testing.T) {
		testNativeStandaloneLifecycle(t, binary)
	})
}
