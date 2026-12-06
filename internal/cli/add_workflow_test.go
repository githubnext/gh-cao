package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const standaloneFixture = "---\nif: needs.pre_activation.outputs.cao_authorized == 'true'\nimports:\n  - uses: shared/control.md\n    with:\n      role: standalone\n      workflow: daily-repo-status\n---\nReport.\n"
const standalonePolicy = `{"version":1,"gh-aw-version":"v0.93.1","control-plane":{"scope":{"allowed-owners":["acme"],"allowed-repositories":["acme/control","acme/target"]},"defaults":{"mode":"live","max-repositories":100,"rollout-percent":20},"campaigns":{"other":{"enabled":false,"mode":"review"}}}}`

func installWorkflowFixture(t *testing.T, source string) {
	t.Helper()
	writeTestFile(t, ".github/workflows/daily-repo-status.md", source)
	writeTestFile(t, ".github/workflows/daily-repo-status.lock.yml", "name: Daily Repo Status\n")
	installSharedControlFixture(t)
}

func TestStandaloneWorkflowSpecs(t *testing.T) {
	for _, tt := range []struct{ input, spec, name string }{
		{"daily-repo-status", "githubnext/gh-cao/.github/workflows/daily-repo-status.md", "daily-repo-status"},
		{"daily-repo-status@feature/report", "githubnext/gh-cao/.github/workflows/daily-repo-status.md@feature/report", "daily-repo-status"},
		{"githubnext/gh-cao/daily-repo-status@v1.2.3", "githubnext/gh-cao/.github/workflows/daily-repo-status.md@v1.2.3", "daily-repo-status"},
		{"repo-status", "githubnext/gh-cao/.github/workflows/daily-repo-status.md", "daily-repo-status"},
		{"repo-status@v1.2.3", "githubnext/gh-cao/.github/workflows/daily-repo-status.md@v1.2.3", "daily-repo-status"},
		{"githubnext/gh-cao/repo-status@v1.2.3", "githubnext/gh-cao/.github/workflows/daily-repo-status.md@v1.2.3", "daily-repo-status"},
		{"githubnext/gh-cao/.github/workflows/daily-repo-status.md@main", "githubnext/gh-cao/.github/workflows/daily-repo-status.md@main", "daily-repo-status"},
		{"https://github.com/githubnext/gh-cao/blob/main/.github/workflows/daily-repo-status.md", "https://github.com/githubnext/gh-cao/blob/main/.github/workflows/daily-repo-status.md", "daily-repo-status"},
		{"./reports/repo-status.md", "./reports/repo-status.md", "repo-status"},
		{"acme/workflows/reports/repo-status.md@release", "acme/workflows/reports/repo-status.md@release", "repo-status"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			spec, name, err := standaloneWorkflowSpec(tt.input)
			if err != nil || spec != tt.spec || name != tt.name {
				t.Fatalf("spec=%q name=%q error=%v", spec, name, err)
			}
		})
	}
}

func TestAddStandaloneRegistersReviewPolicy(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTestFile(t, policyPath, standalonePolicy)
	var calls [][]string
	gh := func(_ context.Context, args ...string) (string, string, error) {
		if args[1] == "parse" {
			return runWorkflowParse(t, args)
		}
		calls = append(calls, args)
		installWorkflowFixture(t, standaloneFixture)
		return "", "", nil
	}
	root, stdout, _ := testCommand(t, withMinimumRuntime(gh), nil)
	root.SetArgs([]string{"add", "daily-repo-status@main", "--force", "--engine", "copilot"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	wantCalls := [][]string{
		{"aw", "add", "githubnext/gh-cao/.github/workflows/daily-repo-status.md@main", "--dir", ".github/workflows", "--force", "--engine", "copilot"},
		{"aw", "compile", ".github/workflows/daily-repo-status.md", "--strict", "--schedule-seed", catalogRepository, "--no-check-update"},
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("gh calls=%q, want %q", calls, wantCalls)
	}
	policy, err := nativeReadValidatedPolicy()
	if err != nil {
		t.Fatal(err)
	}
	var before map[string]any
	if err := json.Unmarshal([]byte(standalonePolicy), &before); err != nil {
		t.Fatal(err)
	}
	entry := map[string]any{"mode": "review", "max-mode": "review", "max-repositories": 1}
	before["control-plane"].(map[string]any)["workflows"] = map[string]any{"daily-repo-status": entry}
	want, _ := json.Marshal(before)
	got, _ := json.Marshal(policy)
	if string(got) != string(want) {
		t.Fatalf("policy=%s, want %s", got, want)
	}
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || result["workflow"] != "daily-repo-status" || result["policy"] != policyPath {
		t.Fatalf("result=%s error=%v", stdout, err)
	}
}

func TestAddStandalonePreservesExistingRegistrationOnRepeat(t *testing.T) {
	for _, entry := range []string{`{}`, `{"enabled":false,"mode":"live","max-mode":"live","max-repositories":3,"rollout-percent":5,"monthly-ai-credit-budget":20,"targets":{"acme/target":{"mode":"review"}}}`} {
		t.Run(entry, func(t *testing.T) {
			t.Chdir(t.TempDir())
			original := strings.Replace(standalonePolicy, `"campaigns":`, `"workflows":{"daily-repo-status":`+entry+`},"campaigns":`, 1)
			writeTestFile(t, policyPath, original)
			for range 2 {
				root, _, _ := testCommand(t, withMinimumRuntime(func(_ context.Context, args ...string) (string, string, error) {
					if args[1] == "parse" {
						return runWorkflowParse(t, args)
					}
					installWorkflowFixture(t, standaloneFixture)
					return "", "", nil
				}), nil)
				root.SetArgs([]string{"add", "daily-repo-status", "--force"})
				if err := root.Execute(); err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(policyPath)
				if err != nil || string(got) != original {
					t.Fatalf("existing policy rewritten: %s %v", got, err)
				}
			}
		})
	}
}

func TestAddStandaloneCreatesPolicyOnlyAfterInstall(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{true: "failure", false: "success"}[fail], func(t *testing.T) {
			t.Chdir(t.TempDir())
			root, stdout, _ := testCommand(t, func(_ context.Context, args ...string) (string, string, error) {
				switch args[0] + " " + args[1] {
				case "aw version":
					return "gh-aw " + minimumGHAWVersion, "", nil
				case "repo view":
					return "acme/control", "", nil
				case "aw add":
					if _, err := os.Stat(policyPath); !errors.Is(err, os.ErrNotExist) {
						t.Fatal("policy written before successful install")
					}
					if fail {
						return "", "404 workflow not found", errors.New("exit 1")
					}
					installWorkflowFixture(t, standaloneFixture)
					return "", "", nil
				case "aw compile":
					return "", "", nil
				case "aw parse":
					return runWorkflowParse(t, args)
				default:
					t.Fatalf("unexpected gh call: %q", args)
					return "", "", nil
				}
			}, nil)
			root.SetArgs([]string{"add", "daily-repo-status"})
			err := root.Execute()
			if fail {
				if err == nil || !strings.Contains(err.Error(), "404") || stdout.Len() != 0 {
					t.Fatalf("error=%v stdout=%s", err, stdout)
				}
				if _, err := os.Stat(policyPath); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("failed install created policy")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			policy, err := nativeReadValidatedPolicy()
			if err != nil {
				t.Fatal(err)
			}
			control := policy["control-plane"].(map[string]any)
			scope := control["scope"].(map[string]any)
			if !reflect.DeepEqual(scope["allowed-repositories"], []any{"acme/control"}) || len(control["campaigns"].(map[string]any)) != 0 {
				t.Fatalf("scope or campaigns widened: %v", control)
			}
		})
	}
}

func TestAddStandaloneFailurePreservesPolicy(t *testing.T) {
	for _, tt := range []struct{ name, source, want string }{
		{"install", standaloneFixture, "installation denied"},
		{"compile", standaloneFixture, "compilation rejected"},
		{"parse unavailable", standaloneFixture, minimumGHAWVersion},
		{"missing source", "", "no such file"},
		{"missing lock", standaloneFixture, "no compiled lock"},
		{"not CAO", "---\nif: needs.pre_activation.outputs.cao_authorized == 'true'\nname: Other\n---\n", "not a standalone"},
		{"missing gate", strings.Replace(standaloneFixture, "if: needs.pre_activation.outputs.cao_authorized == 'true'\n", "", 1), "pre-activation gate"},
		{"campaign", strings.Replace(standaloneFixture, "standalone", "worker", 1), "role: standalone"},
		{"identity", strings.Replace(standaloneFixture, "workflow: daily-repo-status", "workflow: other", 1), "workflow: daily-repo-status"},
		{"invalid YAML", "---\nimports: [\n---\n", "failed to parse frontmatter"},
		{"duplicate gate", strings.Replace(standaloneFixture, "imports:", "if: true\nimports:", 1), "duplicate mapping key"},
		{"missing closing delimiter", strings.TrimSuffix(standaloneFixture, "---\nReport.\n"), "missing closing delimiter"},
		{"duplicate control import", strings.Replace(standaloneFixture, "---\nReport.", "  - uses: shared/control.md\n    with: {role: worker, workflow: other}\n---\nReport.", 1), "imported more than once"},
		{"identical duplicate control import", strings.Replace(standaloneFixture, "---\nReport.", "  - uses: shared/control.md\n    with:\n      role: standalone\n      workflow: daily-repo-status\n---\nReport.", 1), "multiple shared/control.md imports"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeTestFile(t, policyPath, standalonePolicy)
			root, stdout, _ := testCommand(t, withMinimumRuntime(func(_ context.Context, args ...string) (string, string, error) {
				if args[1] == "parse" {
					if tt.name == "parse unavailable" {
						return "", "unknown command parse", errors.New("exit 1")
					}
					return runWorkflowParse(t, args)
				}
				if tt.name == "install" {
					return "", tt.want, errors.New("exit 1")
				}
				if tt.name == "compile" && args[1] == "compile" {
					return "", tt.want, errors.New("exit 1")
				}
				if tt.source != "" {
					installWorkflowFixture(t, tt.source)
				}
				if tt.name == "missing lock" {
					if err := os.Remove(".github/workflows/daily-repo-status.lock.yml"); err != nil {
						t.Fatal(err)
					}
				}
				return "", "", nil
			}), nil)
			root.SetArgs([]string{"add", "daily-repo-status"})
			err := root.Execute()
			if err == nil || !strings.Contains(err.Error(), tt.want) || stdout.Len() != 0 {
				t.Fatalf("error=%v want=%s stdout=%s", err, tt.want, stdout)
			}
			got, err := os.ReadFile(policyPath)
			if err != nil || string(got) != standalonePolicy {
				t.Fatalf("policy changed: %q %v", got, err)
			}
		})
	}
}

func TestAddStandaloneRejectsInvalidPolicyBeforeInstall(t *testing.T) {
	for _, policy := range []string{
		`{"version":2}`, `{"version":1,"version":1}`, `{"version":1,"control-plane":{"workflows":[]}}`,
		strings.Replace(standalonePolicy, `"campaigns":`, `"workflows":{"daily-repo-status":null},"campaigns":`, 1),
	} {
		t.Run(policy, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeTestFile(t, policyPath, policy)
			root, _, _ := testCommand(t, nil, nil)
			root.SetArgs([]string{"add", "daily-repo-status"})
			if err := root.Execute(); err == nil {
				t.Fatal("invalid policy accepted")
			}
		})
	}
}

func TestAddStandaloneRejectsInvalidSourcesAndUnsafeOptions(t *testing.T) {
	for _, args := range [][]string{
		{"add"}, {"add", "daily-repo-status", "other"}, {"add", "githubnext/gh-cao"},
		{"add", "githubnext/gh-cao/dependabot/aw.yml"}, {"add", "./package"},
		{"add", "./*.md"}, {"add", "daily-repo-status@"},
		{"add", "daily-repo-status", "--name", "other"}, {"add", "daily-repo-status", "--dir", "elsewhere"},
		{"add", "daily-repo-status", "--pr"}, {"add", "daily-repo-status", "--create-pull-request"},
		{"add", "https://user:password@contoso.test/repo-status.md"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			root, stdout, _ := testCommand(t, nil, nil)
			root.SetArgs(args)
			if err := root.Execute(); err == nil || stdout.Len() != 0 {
				t.Fatalf("invalid input accepted: %v %s", err, stdout)
			}
		})
	}
}

func TestAddSourceKinds(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("local-campaign", 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, "local-report.md", standaloneFixture)
	for _, tt := range []struct {
		input    string
		campaign bool
	}{
		{"daily-repo-status", false},
		{"daily-repo-status@feature/report", false},
		{"githubnext/gh-cao/daily-repo-status@v1.2.3", false},
		{"githubnext/gh-cao/repo-status@main", false},
		{"acme/workflows/reports/example.md@feature/report", false},
		{"https://github.com/acme/workflows/blob/main/report.md", false},
		{"local-report.md", false},
		{"local-campaign", true},
		{"./local-campaign", true},
		{"githubnext/gh-cao/dependabot@feature/config", true},
		{"acme/catalog", true},
		{"acme/catalog/nested/campaign@v1.2.3", true},
	} {
		t.Run(tt.input, func(t *testing.T) {
			got, err := addSourceIsCampaign(tt.input)
			if err != nil || got != tt.campaign {
				t.Fatalf("campaign=%v, want %v; error=%v", got, tt.campaign, err)
			}
		})
	}
	for _, input := range []string{"./missing-campaign", "/missing-cao-campaign", "acme/catalog/campaign@"} {
		if _, err := addSourceIsCampaign(input); err == nil {
			t.Fatalf("invalid source accepted: %s", input)
		}
	}
}

func TestAddStandaloneRejectsEscapingDestination(t *testing.T) {
	t.Chdir(t.TempDir())
	outside := t.TempDir()
	writeTestFile(t, filepath.Join(outside, "cao.json"), standalonePolicy)
	if err := os.Mkdir(".github", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, ".github/workflows"); err != nil {
		t.Fatal(err)
	}
	root, _, _ := testCommand(t, nil, nil)
	root.SetArgs([]string{"add", "daily-repo-status"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("error=%v", err)
	}
}
