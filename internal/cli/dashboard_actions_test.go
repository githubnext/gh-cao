package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func dashboardTestActionExecutable(t *testing.T) string {
	t.Helper()
	dashboardTestGit(t)
	if runtime.GOOS == "windows" {
		t.Skip("native dashboard commands are unavailable on Windows")
	}
	executable := filepath.Join(t.TempDir(), "native-command")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nprintf 'Native command executed without terminal input\\n'\nprintf '%s\\n' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	gh := filepath.Join(".", "gh")
	content, err := os.ReadFile(gh)
	if err != nil {
		t.Fatal(err)
	}
	replacement := `  "repo clone "*)
    printf '%s\n' "$3" > "$CAO_TEST_CLONE_RECORD"
    mkdir -p "$4"
    ;;
  "aw "*)
    printf 'gh argument: %s\n' "$@"
    printf 'working directory: %s\n' "$PWD"
    printf 'host: %s\n' "$GH_HOST"
    printf 'repo override: %s\n' "$GH_REPO"
    printf 'workflow directory: %s\n' "$GH_AW_WORKFLOWS_DIR"
    printf 'git prompt: %s\n' "$GIT_TERMINAL_PROMPT"
    printf 'git identity: %s\n' "$GIT_AUTHOR_NAME"
    if [ -n "$CAO_TEST_SECRET_OUTPUT" ]; then
      printf 'secret: %s\n' "$GH_TOKEN"
      printf 'error secret: %s\n' "$GH_TOKEN" >&2
    fi
    if [ -n "$CAO_TEST_WAIT" ]; then
      printf 'ready\n'
      exec sleep 30
    fi
    exit "${CAO_TEST_AW_EXIT:-0}"
    ;;
  *) exit 99 ;;
`
	if err := os.WriteFile(gh, []byte(strings.Replace(string(content), "  *) exit 99 ;;\n", replacement, 1)), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CAO_TEST_CLONE_RECORD", filepath.Join(t.TempDir(), "clone-record"))
	return executable
}

func TestDashboardMarketplaceRuntimeGate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("native dashboard commands are unavailable on Windows")
	}
	nativeSetupTestDirectory(t)
	git := func(args ...string) {
		t.Helper()
		if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, output, err)
		}
	}
	git("remote", "add", "origin", "https://github.com/octo/control.git")
	executable := filepath.Join(t.TempDir(), "native-command")
	writeTestFile(t, executable, "#!/bin/sh\nprintf '%s\\n' \"$*\"\n")
	if err := os.Chmod(executable, 0o700); err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), dashboardConfigurationKey{}, &dashboardConfiguration{monitoringPath: filepath.Join(t.TempDir(), "monitoring.json")})
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(ctx, []string{"octo/monitored"}, t.TempDir(), executable, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, id, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, config.AdapterURL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Command-ID", id)
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = response.Body.Close() }()
		content, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, string(content)
	}
	if status, body := request("GET", "/marketplace/runtime", "", ""); status != 200 ||
		!strings.Contains(body, `"state":"missing"`) || !strings.Contains(body, `"repository":"octo/control"`) {
		t.Fatalf("runtime status: %d %s", status, body)
	}
	pinned := `["add","octo/catalog/reports@` + strings.Repeat("a", 40) + `"]`
	if _, body := request("POST", "/execute", "1", pinned); !strings.Contains(body, "No command was started.") {
		t.Fatalf("Add bypassed missing runtime: %s", body)
	}
	if _, body := request("POST", "/execute", "2", `["setup","runtime"]`); !strings.Contains(body, `"data":"setup runtime\n"`) ||
		!strings.Contains(body, `"exitCode":0`) || strings.Contains(body, "Monitoring approved") {
		t.Fatalf("unexpected preparation execution: %s", body)
	}
	for _, file := range append(append([]string{}, setupRuntimeFiles...), nativeRuntimeRequiredFiles...) {
		writeTestFile(t, file, "synthetic runtime file")
	}
	if status, body := request("GET", "/marketplace/runtime", "", ""); status != 200 || !strings.Contains(body, `"state":"ready"`) {
		t.Fatalf("runtime status did not refresh: %d %s", status, body)
	}
	if _, body := request("POST", "/execute", "3", pinned); !strings.Contains(body, `"exitCode":0`) {
		t.Fatalf("Add did not reach native CLI: %s", body)
	}
	git("remote", "set-url", "origin", "https://github.com/octo/other.git")
	if status, body := request("GET", "/marketplace/runtime", "", ""); status != 503 {
		t.Fatalf("replacement checkout was accepted: %d %s", status, body)
	}
	if _, body := request("POST", "/execute", "4", `["setup","runtime"]`); !strings.Contains(body, "No command was started.") {
		t.Fatalf("preparation escaped checkout binding: %s", body)
	}
}

func TestDashboardEnrollmentExecutesWithoutTerminalApproval(t *testing.T) {
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(t.Context(), []string{"octo/control"}, t.TempDir(),
		dashboardTestActionExecutable(t), nil)
	if err != nil {
		t.Fatal(err)
	}

	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/execute",
		strings.NewReader(`["repos","add","octo/new-repository"]`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Command-ID", "1")
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("queued enrollment did not execute without terminal input: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK ||
		!bytes.Contains(body, []byte("Native command executed without terminal input")) ||
		!bytes.Contains(body, []byte(`"data":"repos\n"`)) ||
		!bytes.Contains(body, []byte(`"data":"add\n"`)) ||
		!bytes.Contains(body, []byte(`"data":"octo/new-repository\n"`)) ||
		!bytes.Contains(body, []byte(`"complete":true,"exitCode":0`)) {
		t.Fatalf("enrollment did not execute through the native queue adapter: %s %v", body, err)
	}
}

func TestDashboardSetupApprovesUIManagedMonitoring(t *testing.T) {
	dashboardTestActionExecutable(t)
	executable := filepath.Join(t.TempDir(), "native-setup")
	script := "#!/bin/sh\n[ \"$*\" = 'setup --repository octo/* --json' ] || exit 3\nprintf '{\"command\":\"setup\",\"repositories\":[\"octo/public\"]}\\n'\n"
	if err := os.WriteFile(executable, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	configuration := &dashboardConfiguration{path: filepath.Join(cache, "cao.json"), monitoringPath: dashboardMonitoringPath(cache)}
	ctx := context.WithValue(t.Context(), dashboardConfigurationKey{}, configuration)
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(ctx, nil, cache, executable, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/execute", strings.NewReader(`["setup","--repository","octo/*"]`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Command-ID", "1")
	response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || !bytes.Contains(body, []byte(`"complete":true,"exitCode":0`)) {
		t.Fatalf("setup did not complete: %s %v", body, err)
	}
	repositories, err := readDashboardMonitoring(configuration.monitoringPath)
	if err != nil || !reflect.DeepEqual(repositories, []string{"octo/public"}) {
		t.Fatalf("setup scope was not approved for monitoring: %v %v", repositories, err)
	}
}

func TestDashboardInstallArguments(t *testing.T) {
	source := "octo/catalog/reports@" + strings.Repeat("a", 40)
	workflow := "octo/catalog/workflows/report.md@" + strings.Repeat("b", 40)
	for _, args := range [][]string{{"add", source}, {"add", workflow}} {
		if !dashboardInstallArgs(args) || dashboardActionArgs(args, nil) != nil {
			t.Fatalf("pinned installation rejected: %v", args)
		}
	}
	for _, args := range [][]string{
		{"add", "octo/catalog/reports@main"}, {"add", source, "--force"},
		{"add", source, "--create-pull-request"}, {"aw", "add", source},
		{"aw", "add", workflow}, {"aw", "add", workflow, "--repo", "octo/remote"}, {"add", "./report.md"},
		{"add", "octo/catalog/../reports@" + strings.Repeat("a", 40)},
	} {
		if dashboardInstallArgs(args) || dashboardActionArgs(args, nil) == nil {
			t.Fatalf("unsafe installation admitted: %v", args)
		}
	}
	if !dashboardInitArgs([]string{"init"}) || dashboardActionArgs([]string{"init"}, nil) != nil {
		t.Fatal("local CAO init was not admitted")
	}
	if dashboardInitArgs([]string{"init", "--force"}) || dashboardActionArgs([]string{"init", "--force"}, nil) == nil {
		t.Fatal("unsupported CAO init options were admitted")
	}
}

func TestDashboardPublishAndReviewRunArguments(t *testing.T) {
	scope := []string{"octo/service", "github/gh-aw"}
	for _, args := range [][]string{
		{"add", "daily-repo-status", "--publish"}, {"run", "daily-repo-status", "--target", "Octo/Service"},
	} {
		if err := dashboardActionArgs(args, scope); err != nil {
			t.Fatalf("onboarding publish or review run rejected: %v %v", args, err)
		}
	}
	workflow := "octo/catalog/workflows/report.md@" + strings.Repeat("b", 40)
	for _, args := range [][]string{
		{"add", workflow, "--publish"}, {"add", "report", "--publish"},
		{"run", "report", "--target", "octo/service"}, {"run", "daily-repo-status", "--target", "octo/other"},
		{"run", "daily-repo-status", "--target", "github/gh-aw"}, {"run", "daily-repo-status"},
		{"run", "daily-repo-status", "--target", "octo/service", "--live"},
	} {
		if dashboardActionArgs(args, scope) == nil {
			t.Fatalf("unsafe publish or review run admitted: %v", args)
		}
	}
}

func TestDashboardInstallExecutesCanonicalCommand(t *testing.T) {
	for _, test := range []struct {
		name, args, output string
	}{
		{"campaign", `["add","octo/catalog/reports@` + strings.Repeat("a", 40) + `"]`, `"data":"add\n"`},
		{"workflow", `["add","octo/catalog/workflows/report.md@` + strings.Repeat("b", 40) + `"]`, `"data":"add\n"`},
		{"init", `["init"]`, `"data":"init\n"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			executable := dashboardTestActionExecutable(t)
			dashboardGitOutput(t, os.Environ(), "init", "--quiet")
			dashboardGitOutput(t, os.Environ(), "remote", "add", "origin", "https://github.com/octo/control.git")
			for _, file := range append(append([]string{}, setupRuntimeFiles...), nativeRuntimeRequiredFiles...) {
				writeTestFile(t, file, "synthetic runtime file")
			}
			filename, cleanup, err := startDashboardActionAdapterWithExecutable(t.Context(), nil, t.TempDir(), executable, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer cleanup()
			data, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			var config struct{ AdapterURL string }
			if err := json.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/execute", strings.NewReader(test.args))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("X-Command-ID", "1")
			response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()
			body, err := io.ReadAll(response.Body)
			if err != nil || response.StatusCode != 200 || !bytes.Contains(body, []byte(test.output)) || !bytes.Contains(body, []byte(`"complete":true,"exitCode":0`)) {
				t.Fatalf("canonical install did not execute: %d %s %v", response.StatusCode, body, err)
			}
		})
	}
}

func TestDashboardReviewRunScopeFollowsCurrentUIManagedMonitoring(t *testing.T) {
	cache := t.TempDir()
	configuration := &dashboardConfiguration{
		path:           filepath.Join(cache, "cao.json"),
		monitoringPath: dashboardMonitoringPath(cache),
	}
	dashboardConfigurationTestPolicy(t, configuration.path, "octo/control", "octo/service")
	ctx := context.WithValue(t.Context(), dashboardConfigurationKey{}, configuration)
	run := []string{"run", "daily-repo-status", "--target", "octo/service"}
	scope, err := dashboardReviewRepositories(ctx, []string{"octo/control"})
	if err != nil || len(scope) != 0 || dashboardActionArgs(run, scope) == nil {
		t.Fatalf("empty UI-managed scope admitted a review run: %v %v", scope, err)
	}
	if err := writeDashboardFileAtomic(configuration.monitoringPath, []byte(`["octo/service"]`)); err != nil {
		t.Fatal(err)
	}
	scope, err = dashboardReviewRepositories(ctx, []string{"octo/control"})
	if err != nil || !reflect.DeepEqual(scope, []string{"octo/service"}) || dashboardActionArgs(run, scope) != nil {
		t.Fatalf("current UI-managed target was not admitted: %v %v", scope, err)
	}
	if dashboardActionArgs([]string{"run", "daily-repo-status", "--target", "octo/unapproved"}, scope) == nil {
		t.Fatal("review run admitted a target outside current UI-managed monitoring scope")
	}
	dashboardConfigurationTestPolicy(t, configuration.path, "octo/control")
	scope, err = dashboardReviewRepositories(ctx, []string{"octo/control"})
	if err != nil || len(scope) != 0 {
		t.Fatalf("run scope retained a repository no longer in CAO policy: %v %v", scope, err)
	}
}

func TestDashboardCampaignControlArguments(t *testing.T) {
	for _, args := range [][]string{
		{"campaigns", "mode", "live", "security"},
		{"campaigns", "mode", "preview", "repo-assist"},
		{"campaigns", "enable", "security"},
		{"campaigns", "disable", "security"},
	} {
		if !dashboardCampaignArgs(args) || dashboardActionArgs(args, nil) != nil {
			t.Fatalf("campaign control rejected: %v", args)
		}
	}
	for _, args := range [][]string{
		{"campaigns", "mode", "review", "security"},
		{"campaigns", "mode", "live", "security", "other"},
		{"campaigns", "enable", "Security"},
		{"campaigns", "enable", "../security"},
		{"campaigns", "remove", "security"},
	} {
		if dashboardCampaignArgs(args) || dashboardActionArgs(args, nil) == nil {
			t.Fatalf("invalid campaign control admitted: %v", args)
		}
	}
}

func TestDashboardSetupExecutesWithoutTerminalInput(t *testing.T) {
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(t.Context(), []string{"octo/control"}, t.TempDir(),
		dashboardTestActionExecutable(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/execute",
		strings.NewReader(`["setup","--repository","octo/control"]`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Command-ID", "2")
	response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
	if err != nil {
		t.Fatalf("queued setup did not execute without terminal input: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK ||
		!bytes.Contains(body, []byte(`"data":"setup\n"`)) ||
		!bytes.Contains(body, []byte(`"data":"--repository\n"`)) ||
		!bytes.Contains(body, []byte(`"data":"octo/control\n"`)) ||
		!bytes.Contains(body, []byte(`"complete":true,"exitCode":0`)) {
		t.Fatalf("setup did not execute through the native queue adapter: %s %v", body, err)
	}
}

func TestDashboardActionScopeAndPublication(t *testing.T) {
	scope := []string{"octo/control"}
	for _, args := range [][]string{
		{"upgrade", "--repo", "octo/control", "--create-pull-request"},
		{"upgrade", "--repo", "octo/control", "--create-pull-request", "--pre-releases"},
		{"update", "https://github.com/octo/source/workflow", "--repo", "octo/control", "--create-pull-request"},
		{"update", ".github/workflows/review.md", "--repo", "octo/control", "--create-pull-request"},
		{"update", "review.v2.md", "--repo", "octo/control", "--create-pull-request"},
		{"disable", "review.v2", "--repo", "octo/control"},
		{"update", "--repo", "octo/control", "--create-pull-request"},
		{"disable", "review", "--repo", "octo/control"},
		{"disable", "--repo", "octo/control"},
		{"enable", "review", "--repo", "octo/control"},
		{"enable", "--repo", "octo/control"},
		{"repos", "add", "octo/new-service"},
		{"repos", "add", "octo/service-*"},
		{"setup", "--repository", "octo/control"},
		{"setup", "--repository", "octo/*"},
	} {
		if err := dashboardActionArgs(args, scope); err != nil {
			t.Fatalf("valid maintenance rejected: %v", err)
		}
	}
	for _, args := range [][]string{
		{"upgrade", "--repo", "octo/other", "--create-pull-request"},
		{"upgrade", "--repo", "octo/control"},
		{"upgrade", "--repo", "octo/control", "--repo", "octo/other", "--create-pull-request"},
		{"upgrade", "--org", "github", "--create-pull-request"},
		{"upgrade", "--repo", "octo/control", "--create-pull-request", "--auto-merge"},
		{"update", "review.md", "--repo", "octo/control", "--pr-message", "Reviewed update", "--create-pull-request"},
		{"update", "https://evil.example/source", "--repo", "octo/control", "--create-pull-request"},
		{"update", "https://github.com/octo/source/../other", "--repo", "octo/control", "--create-pull-request"},
		{"update", "https://github.com/octo/source", "--repo", "octo/control", "--create-pull-request", "--pre-releases"},
		{"workflow", "run", "agent.yml", "--repo", "octo/control"},
		{"disable"},
		{"disable", "review* ", "--repo", "octo/control"},
		{"disable", "review..v2", "--repo", "octo/control"},
		{"disable", "review", "review-more", "--repo", "octo/control"},
		{"disable", "review", "--repo", "octo/other"},
		{"disable", "review", "--repo", "octo/control", "--create-pull-request"},
		{"enable", "review", "--repo", "octo/other"},
		{"enable", "review*", "--repo", "octo/control"},
		{"enable", "review", "--repo", "octo/control", "--create-pull-request"},
		{"update", "../review.md", "--repo", "octo/control", "--create-pull-request"},
		{"repos", "add"},
		{"repos", "add", "octo/a", "octo/b"},
		{"repos", "add", "octo/../other"},
		{"repos", "add", "--repo", "octo/api"},
		{"repos", "add", "octo"},
		{"setup"},
		{"setup", "--repository"},
		{"setup", "--repository", "octo/../other"},
		{"setup", "--repo", "octo/control"},
		{"setup", "--repository", "octo"},
	} {
		if dashboardActionArgs(args, scope) == nil {
			t.Fatalf("unscoped or unsupported maintenance accepted: %v", args)
		}
	}
}

func TestDashboardOperationsExcludeUpstreamButNotSiblingRepositories(t *testing.T) {
	scope := []string{"github/gh-aw", "github/gh-aw-actions"}
	for _, args := range [][]string{
		{"upgrade", "--repo", "github/gh-aw", "--create-pull-request"},
		{"update", "--repo", "GitHub/GH-AW", "--create-pull-request"},
		{"disable", "--repo", "github/gh-aw"},
		{"repos", "add", "github/gh-aw"},
		{"setup", "--repository", "github/gh-aw"},
	} {
		if dashboardActionArgs(args, scope) == nil {
			t.Fatalf("upstream repository operation was allowed: %v", args)
		}
	}
	if err := dashboardActionArgs([]string{"upgrade", "--repo", "github/gh-aw-actions", "--create-pull-request"}, scope); err != nil {
		t.Fatalf("upstream exclusion incorrectly blocked a sibling repository: %v", err)
	}
}

func TestDashboardDisableEnvironmentConfinesAmbientRepository(t *testing.T) {
	environment := dashboardDisableEnvironment([]string{
		"GH_TOKEN=test-credential", "GH_CONFIG_DIR=config", "PATH=bin",
		"GH_REPO=octo/other", "GH_HOST=evil.example",
		"GH_AW_WORKFLOWS_DIR=other/workflows",
		"GIT_DIR=other/.git", "GIT_WORK_TREE=other", "GIT_COMMON_DIR=other",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=remote.origin.url", "GIT_CONFIG_VALUE_0=other",
	})
	joined := strings.Join(environment, "\n")
	for _, name := range []string{"GH_REPO=", "GH_AW_WORKFLOWS_DIR=", "GIT_DIR=", "GIT_WORK_TREE=", "GIT_COMMON_DIR=", "GIT_CONFIG_"} {
		if strings.Contains(joined, name) {
			t.Fatalf("ambient repository override retained: %s", name)
		}
	}
	for _, entry := range []string{"GH_TOKEN=test-credential", "GH_CONFIG_DIR=config", "GH_HOST=github.com", "GIT_TERMINAL_PROMPT=0"} {
		if !strings.Contains(joined, entry) {
			t.Fatalf("required authentication or confinement missing: %s", entry)
		}
	}
}

func TestDashboardActionOutputRedactsSplitCredentials(t *testing.T) {
	var events []dashboardActionEvent
	writer := &dashboardActionWriter{stream: "stdout", secrets: []string{"private-test-value"}, send: func(event dashboardActionEvent) error {
		events = append(events, event)
		return nil
	}}
	for _, part := range []string{"ordinary private-", "test-value\n", strings.Repeat("x", 9000), "\n"} {
		if _, err := writer.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
	}
	if len(events) != 2 || events[0].Data != "ordinary [REDACTED]\n" ||
		events[1].Data != "[Overlong command output line suppressed.]\n" {
		t.Fatalf("unsafe output frames: %+v", events)
	}
}

func TestDashboardActionAdapterRequiresScopeAndPrivateCapability(t *testing.T) {
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(t.Context(), []string{"octo/control"}, t.TempDir(),
		dashboardTestActionExecutable(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		AdapterURL string `json:"adapterUrl"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		args   string
		status int
	}{
		{`["upgrade","--repo","octo/other","--create-pull-request"]`, 403},
		{`["upgrade","--repo","octo/control","--create-pull-request"]`, 200},
	} {
		request, err := http.NewRequest(http.MethodPost, config.AdapterURL+"/execute", bytes.NewBufferString(test.args))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("X-Command-ID", "1")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if readErr != nil || response.StatusCode != test.status {
			t.Fatalf("adapter status: %d %v", response.StatusCode, readErr)
		}
		if test.status == 200 && (!bytes.Contains(body, []byte(`"complete":true`)) ||
			!bytes.Contains(body, []byte(`"exitCode":0`))) {
			t.Fatalf("scoped queued command must execute without terminal approval: %s", body)
		}
	}
	response, err := http.Post(config.AdapterURL+"/ingest", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("ingestion trigger without a serve loop must be unavailable: %d", response.StatusCode)
	}
}

func TestDashboardMaintenanceUsesGhAwAndScopedCheckout(t *testing.T) {
	executable := dashboardTestActionExecutable(t)
	t.Setenv("GH_REPO", "octo/other")
	t.Setenv("GH_AW_WORKFLOWS_DIR", "other/workflows")
	t.Setenv("GH_TOKEN", "private-test-value")
	t.Setenv("GIT_AUTHOR_NAME", "Dashboard Tester")
	t.Setenv("CAO_TEST_SECRET_OUTPUT", "1")
	cache := t.TempDir()
	resolvedCache, err := filepath.EvalSymlinks(cache)
	if err != nil {
		t.Fatal(err)
	}
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(t.Context(), []string{"octo/control"}, cache, executable, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	controlDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for index, args := range [][]string{
		{"update", "review.md", "--repo", "octo/control", "--create-pull-request"},
		{"upgrade", "--repo", "octo/control", "--create-pull-request", "--pre-releases"},
		{"disable", "review", "--repo", "octo/control"},
		{"enable", "--repo", "octo/control"},
	} {
		body, err := json.Marshal(args)
		if err != nil {
			t.Fatal(err)
		}
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/execute", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("X-Command-ID", string(rune('1'+index)))
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		var output strings.Builder
		var complete bool
		decoder := json.NewDecoder(response.Body)
		for {
			var event dashboardActionEvent
			if err := decoder.Decode(&event); err != nil {
				if err != io.EOF {
					t.Fatal(err)
				}
				break
			}
			output.WriteString(event.Data)
			if event.Complete {
				complete = event.ExitCode != nil && *event.ExitCode == 0
			}
		}
		_ = response.Body.Close()
		got := output.String()
		if response.StatusCode != http.StatusOK || !complete || strings.Contains(got, "private-test-value") ||
			strings.Count(got, "[REDACTED]") != 2 || !strings.Contains(got, "gh argument: aw\n") ||
			!strings.Contains(got, "host: github.com\n") || !strings.Contains(got, "git prompt: 0\n") {
			t.Fatalf("%v: incorrect execution or redaction: %s", args, got)
		}
		for _, arg := range args {
			if !strings.Contains(got, "gh argument: "+arg+"\n") {
				t.Fatalf("%v: missing exact argument %q: %s", args, arg, got)
			}
		}
		if args[0] == "disable" || args[0] == "enable" {
			if !strings.Contains(got, "working directory: "+resolvedCache+"/.disable-checkout-") ||
				!strings.Contains(got, "/repository\n") || !strings.Contains(got, "repo override: \n") ||
				!strings.Contains(got, "workflow directory: \n") {
				t.Fatalf("%v: checkout or environment not confined: %s", args, got)
			}
			cloned, err := os.ReadFile(os.Getenv("CAO_TEST_CLONE_RECORD"))
			if err != nil || string(cloned) != "octo/control\n" {
				t.Fatalf("wrong checkout: %q, %v", cloned, err)
			}
		} else if !strings.Contains(got, "working directory: "+controlDir+"\n") ||
			!strings.Contains(got, "git identity: Dashboard Tester\n") {
			t.Fatalf("%v: missing control checkout or git readiness: %s", args, got)
		}
	}
}

func TestDashboardMaintenanceStreamsAndCancels(t *testing.T) {
	executable := dashboardTestActionExecutable(t)
	t.Setenv("CAO_TEST_WAIT", "1")
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(t.Context(), []string{"octo/control"}, t.TempDir(), executable, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/execute",
		strings.NewReader(`["disable","review","--repo","octo/control"]`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Command-ID", "10")
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	decoder := json.NewDecoder(response.Body)
	for {
		var event dashboardActionEvent
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		if event.Complete {
			t.Fatal("command completed before its streamed output")
		}
		if event.Data == "ready\n" {
			break
		}
	}
	cancel, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/cancel", nil)
	if err != nil {
		t.Fatal(err)
	}
	cancel.Header.Set("X-Command-ID", "10")
	canceled, err := client.Do(cancel)
	if err != nil {
		t.Fatal(err)
	}
	_ = canceled.Body.Close()
	if canceled.StatusCode != http.StatusAccepted {
		t.Fatalf("cancel returned %d", canceled.StatusCode)
	}
	for {
		var event dashboardActionEvent
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		if event.Complete {
			if event.ExitCode == nil || *event.ExitCode != 130 {
				t.Fatalf("unexpected canceled exit: %+v", event)
			}
			break
		}
	}
}

func TestDashboardMaintenanceReportsFailureAndPreCancellation(t *testing.T) {
	executable := dashboardTestActionExecutable(t)
	t.Setenv("CAO_TEST_AW_EXIT", "42")
	filename, cleanup, err := startDashboardActionAdapterWithExecutable(t.Context(), []string{"octo/control"}, t.TempDir(), executable, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	cancel, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/cancel", nil)
	if err != nil {
		t.Fatal(err)
	}
	cancel.Header.Set("X-Command-ID", "12")
	response, err := http.DefaultClient.Do(cancel)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("cancel returned %d", response.StatusCode)
	}
	for _, test := range []struct {
		id, code string
		started  bool
	}{
		{"11", `"complete":true,"exitCode":42`, true},
		{"12", `"complete":true,"exitCode":130`, false},
	} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, config.AdapterURL+"/execute",
			strings.NewReader(`["disable","review","--repo","octo/control"]`))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("X-Command-ID", test.id)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK || !strings.Contains(string(body), test.code) ||
			strings.Contains(string(body), "gh argument: aw") != test.started {
			t.Fatalf("id %s: unexpected response %s: %v", test.id, body, err)
		}
	}
}

func TestDashboardActionAdapterCoalescesIngestionRequests(t *testing.T) {
	trigger := make(chan struct{}, 1)
	filename, cleanup, err := startDashboardActionAdapter(t.Context(), []string{"octo/control"}, t.TempDir(), trigger)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		AdapterURL string `json:"adapterUrl"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	base := config.AdapterURL[:strings.LastIndex(config.AdapterURL, "/")]
	for _, target := range []string{config.AdapterURL + "/ingest", config.AdapterURL + "/ingest", base + "/ingest"} {
		response, err := http.Post(target, "application/json", nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		want := http.StatusAccepted
		if target == base+"/ingest" {
			want = http.StatusNotFound
		}
		if response.StatusCode != want {
			t.Fatalf("%s: status %d, want %d", target, response.StatusCode, want)
		}
	}
	if len(trigger) != 1 {
		t.Fatalf("ingestion requests must coalesce into one pending pass: %d", len(trigger))
	}
}
