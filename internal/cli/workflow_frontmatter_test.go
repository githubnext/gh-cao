package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var ghAWParseAvailable = sync.OnceValue(func() error {
	return exec.Command("gh", "aw", "parse", "--help").Run()
})

// runWorkflowParse delegates to the installed `gh aw parse` so consumers are
// tested against real gh-aw metadata and import resolution.
func runWorkflowParse(t *testing.T, args []string) (string, string, error) {
	t.Helper()
	if len(args) != 5 || args[0] != "aw" || args[1] != "parse" || args[3] != "--base-dir" {
		t.Fatalf("unexpected parse call: %q", args)
	}
	if err := ghAWParseAvailable(); err != nil {
		if os.Getenv("CAO_REQUIRE_GH_AW_PARSE") == "1" {
			t.Fatalf("gh aw parse is required: %v", err)
		}
		t.Skipf("gh aw parse unavailable; install github/gh-aw %s or newer: %v", minimumGHAWVersion, err)
	}
	cmd := exec.Command("gh", args...)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// installSharedControlFixture provides the import that standalone fixtures
// reference so gh aw parse can resolve it.
func installSharedControlFixture(t *testing.T) {
	t.Helper()
	writeTestFile(t, ".github/workflows/shared/control.md", "---\npermissions:\n  contents: read\n---\n")
}

func TestWorkflowFrontmatter(t *testing.T) {
	for _, tt := range []struct {
		name, content string
		valid         bool
	}{
		{"mapping", workflowDispatchFixture, true},
		{"CRLF", strings.ReplaceAll(workflowDispatchFixture, "\n", "\r\n"), true},
		{"body delimiters ignored", standaloneFixture + "---\nbody\n", true},
		{"alias", "---\ndefaults: &values {required: true}\non: {workflow_dispatch: {inputs: {target_repo: *values}}}\n---\n", true},
		{"missing open", "text\n---\nif: true\n---\n", false},
		{"indented open", " ---\nif: true\n---\n", false},
		{"missing close", "---\nif: true\n", false},
		{"indented close", "---\nif: true\n ---\n", false},
		{"empty", "---\n---\n", false},
		{"sequence", "---\n- a\n---\n", false},
		{"invalid yaml", "---\nimports: [\n---\n", false},
		{"duplicate root", "---\non: {}\non: {}\n---\n", false},
		{"duplicate nested", "---\non: {workflow_dispatch: {inputs: {x: {required: true, required: false}}}}\n---\n", false},
		{"merge", "---\ndefaults: &defaults {role: standalone}\nimports: [{uses: shared/control.md, with: {<<: *defaults}}]\n---\n", false},
		{"non-string key", "---\ntrue: value\n---\n", false},
		{"extra document", "---\non: {}\n...\nother: value\n---\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWorkflowFrontmatter(tt.content)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v error=%v", tt.valid, err)
			}
		})
	}
}

func TestVerifyStandaloneFrontmatterFailsClosed(t *testing.T) {
	for _, tt := range []struct {
		name, source string
		valid        bool
	}{
		{"ordinary", standaloneFixture, true},
		{"expression", strings.Replace(standaloneFixture, "if: needs.pre_activation.outputs.cao_authorized == 'true'", `if: "${{ needs.pre_activation.outputs.cao_authorized == 'true' }}"`, 1), true},
		{"unclosed expression", strings.Replace(standaloneFixture, "if: needs.pre_activation.outputs.cao_authorized == 'true'", `if: "${{ needs.pre_activation.outputs.cao_authorized == 'true'"`, 1), false},
		{"duplicate control import", strings.Replace(standaloneFixture, "---\nReport.", "  - uses: shared/control.md\n    with: {role: worker, workflow: other}\n---\nReport.", 1), false},
		{"duplicate gate", strings.Replace(standaloneFixture, "imports:", "if: true\nimports:", 1), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			installWorkflowFixture(t, tt.source)
			gh := func(_ context.Context, args ...string) (string, string, error) { return runWorkflowParse(t, args) }
			err := verifyStandaloneWorkflow(context.Background(), withMinimumRuntime(gh), ".github/workflows/daily-repo-status.md", "daily-repo-status")
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v error=%v", tt.valid, err)
			}
		})
	}
}

func TestWorkflowFrontmatterCLI(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tt := range []struct {
		name, output, stderr, want string
		failure                    bool
	}{
		{"metadata comes from CLI", `{"if":"cli"}`, "", "", false},
		{"unavailable", "", "unknown command parse", minimumGHAWVersion, true},
		{"missing import", "", "import not found", "import not found", true},
		{"invalid JSON", `oops`, "", "invalid JSON", false},
		{"duplicate JSON", `{"on":{},"on":{}}`, "", "duplicate", false},
		{"extra JSON", `{} {}`, "", "invalid JSON", false},
		{"non-object", `null`, "", "JSON object", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var temporary string
			gh := func(_ context.Context, args ...string) (string, string, error) {
				if len(args) != 5 || strings.Join(args[:2], " ") != "aw parse" || args[3] != "--base-dir" || args[4] != filepath.Join(".github", "workflows") {
					t.Fatalf("arguments: %q", args)
				}

				temporary = args[2]
				info, err := os.Stat(temporary)
				if err != nil || info.Mode().Perm() != 0o600 {
					t.Fatalf("private file: %v %v", info, err)
				}
				content, err := os.ReadFile(temporary)
				if err != nil || string(content) != standaloneFixture {
					t.Fatalf("workflow bytes: %q %v", content, err)
				}
				if tt.failure {
					return "", tt.stderr, errors.New("exit 1")
				}
				return tt.output, "", nil
			}
			result, err := workflowFrontmatter(context.Background(), withMinimumRuntime(gh), standaloneFixture, ".github/workflows/test.md")
			if tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Fatalf("error=%v want=%s", err, tt.want)
			}
			if tt.want == "" && (err != nil || result["if"] != "cli") {
				t.Fatalf("result=%v error=%v", result, err)
			}
			if _, err := os.Stat(temporary); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("parse file not removed: %v", err)
			}
		})
	}
}

func TestWorkflowFrontmatterCleanupFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, parseFailure := range []bool{false, true} {
		t.Run(map[bool]string{false: "successful parse", true: "failed parse"}[parseFailure], func(t *testing.T) {
			gh := func(_ context.Context, args ...string) (string, string, error) {
				if err := os.Remove(args[2]); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(args[2], 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(args[2], "child"), []byte("block removal"), 0o600); err != nil {
					t.Fatal(err)
				}
				if parseFailure {
					return "", "parse failed", errors.New("exit 1")
				}
				return `{}`, "", nil
			}
			_, err := workflowFrontmatter(context.Background(), withMinimumRuntime(gh), standaloneFixture, ".github/workflows/test.md")
			if err == nil || !strings.Contains(err.Error(), "remove private workflow parse file") ||
				(parseFailure && !strings.Contains(err.Error(), "parse failed")) {
				t.Fatalf("expected cleanup error and any parse error, got %v", err)
			}
		})
	}
}

func TestWorkflowFrontmatterRealCLI(t *testing.T) {
	t.Chdir(t.TempDir())
	installSharedControlFixture(t)
	gh := func(_ context.Context, args ...string) (string, string, error) { return runWorkflowParse(t, args) }
	result, err := workflowFrontmatter(context.Background(), withMinimumRuntime(gh), workflowDispatchFixture, ".github/workflows/test.md")
	if err != nil || result["if"] != "needs.pre_activation.outputs.cao_authorized == 'true'" {
		t.Fatalf("result=%v error=%v", result, err)
	}
	imports, ok := result["resolved-imports"].([]any)
	if !ok || len(imports) != 1 || imports[0] != "shared/control.md" {
		t.Fatalf("resolved imports: %v", result["resolved-imports"])
	}
	if err := os.Remove(".github/workflows/shared/control.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := workflowFrontmatter(context.Background(), withMinimumRuntime(gh), workflowDispatchFixture, ".github/workflows/test.md"); err == nil {
		t.Fatal("missing import was accepted")
	}
}
