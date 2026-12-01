package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDashboardStartupPresentation(t *testing.T) {
	plain := formatDashboardStartup([]string{"octo/api"}, "dashboard-example", 7*24*time.Hour, false)
	want := "◆ CAO dashboard · octo/api\n" +
		"  Last 7 days of activity · cached artifacts reused · history backfills in the background\n" +
		"  PostgreSQL namespace: dashboard-example\n"
	if plain != want {
		t.Fatalf("plain startup = %q, want %q", plain, want)
	}
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("plain startup contains ANSI escapes: %q", plain)
	}
	styled := formatDashboardStartup([]string{"octo/api"}, "dashboard-example", 7*24*time.Hour, true)
	if !strings.Contains(styled, "\x1b[1;36m◆ CAO dashboard · octo/api\x1b[0m") ||
		!strings.Contains(styled, "\x1b[2m  PostgreSQL namespace: dashboard-example\x1b[0m") {
		t.Fatalf("styled startup omitted semantic emphasis: %q", styled)
	}
}

func TestDashboardReadyPresentation(t *testing.T) {
	options := dashboardOptions{
		refresh:  5 * time.Minute,
		duration: 48 * time.Hour,
	}
	address := "http://127.0.0.1:8080/?access_token=test#page-overview"
	cache := filepath.Join("private", "dashboard", "cache")
	plain := formatDashboardReady(address, []string{"octo/api"}, cache, options, false)
	for _, want := range []string{
		"✓ CAO dashboard is ready",
		"Dashboard: " + address,
		"Repositories: octo/api",
		"Cache: " + cache,
		"Refresh: every 5 min",
		"Session: 48 hours · Ctrl+C to stop · cache kept",
		"Maintenance:",
		"Ingestion:",
		"Coverage:",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("ready output omitted %q:\n%s", want, plain)
		}
	}
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("plain ready output contains ANSI escapes: %q", plain)
	}
	styled := formatDashboardReady(address, []string{"octo/api"}, cache, options, true)
	if !strings.Contains(styled, "\x1b[1;32m✓ CAO dashboard is ready\x1b[0m") {
		t.Fatalf("styled ready output omitted success emphasis: %q", styled)
	}
	if !strings.Contains(styled, "Dashboard: "+address) {
		t.Fatalf("styled readiness URL is not byte-contiguous: %q", styled)
	}
}

func TestDashboardEngineFailurePresentation(t *testing.T) {
	selection := &dashboardEngineSelectionError{
		goos: "darwin",
		failures: []dashboardEngineFailure{
			{
				name: "docker", state: dashboardEngineNotRunning,
				err: &dashboardEngineCommandError{engine: "docker", command: "info", cause: errors.New("exit status 1")},
			},
			{
				name: "podman", state: dashboardEngineNotRunning,
				err: &dashboardEngineCommandError{engine: "podman", command: "info", cause: errors.New("exit status 125")},
			},
		},
	}
	plain := FormatTerminalError(selection, false)
	for _, want := range []string{
		"✗ Can't start the dashboard: no container engine is running",
		"docker  installed, not running",
		"podman  installed, not running",
		"Start Docker Desktop      open -a Docker",
		"Start Podman              podman machine start",
		"Use your own PostgreSQL   gh cao dashboard --postgres-url <url>",
		"docker: docker info failed: exit status 1",
		"podman: podman info failed: exit status 125",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("engine failure omitted %q:\n%s", want, plain)
		}
	}
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("plain engine failure contains ANSI escapes: %q", plain)
	}
	styled := FormatTerminalError(selection, true)
	if !strings.Contains(styled, "\x1b[1;31m✗ Can't start the dashboard: no container engine is running\x1b[0m") ||
		!strings.Contains(styled, "\x1b[36mopen -a Docker\x1b[0m") {
		t.Fatalf("styled engine failure omitted emphasis: %q", styled)
	}
}

func TestDashboardEngineFailureClassification(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want dashboardEngineState
	}{
		{
			name: "missing",
			err:  errors.Join(errors.New("docker unavailable"), exec.ErrNotFound),
			want: dashboardEngineMissing,
		},
		{
			name: "not running",
			err:  &dashboardEngineCommandError{engine: "docker", command: "info", cause: errors.New("exit status 1")},
			want: dashboardEngineNotRunning,
		},
		{
			name: "misconfigured",
			err:  &dashboardEngineCommandError{engine: "docker", command: "context", cause: errors.New("exit status 1")},
			want: dashboardEngineUnavailable,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := classifyDashboardEngineFailure(test.err); got != test.want {
				t.Fatalf("state = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDashboardEnginePreflightRunsBeforeStartupSideEffects(t *testing.T) {
	workspace := t.TempDir()
	t.Chdir(workspace)
	t.Setenv("PATH", t.TempDir())
	for _, name := range []string{"CAO_CONTAINER_ENGINE", "CAO_POSTGRES_URL"} {
		previous, present := os.LookupEnv(name)
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if present {
				_ = os.Setenv(name, previous)
			} else {
				_ = os.Unsetenv(name)
			}
		})
	}
	cache := filepath.Join(workspace, "private-cache")
	command := dashboardCommand("test", func(context.Context, ...string) (string, string, error) {
		t.Fatal("container preflight reached GitHub or gh-aw")
		return "", "", nil
	}, nil)
	command.SilenceErrors, command.SilenceUsage = true, true
	var stderr bytes.Buffer
	command.SetOut(io.Discard)
	command.SetErr(&stderr)
	command.SetArgs([]string{"--repo", "octo/api", "--cache-dir", cache, "--no-session-archive"})
	err := command.ExecuteContext(t.Context())
	var selection *dashboardEngineSelectionError
	if !errors.As(err, &selection) {
		t.Fatalf("dashboard returned %v, want container-engine preflight failure", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("dashboard printed startup output before preflight failed: %q", stderr.String())
	}
	if _, statErr := os.Stat(cache); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("dashboard cache exists before container preflight: %v", statErr)
	}
}
