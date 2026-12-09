package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/cliegress"
)

func TestWorkloadExitCode(t *testing.T) {
	if got := workloadExitCode(nil); got != 0 {
		t.Fatalf("nil error = %d, want 0", got)
	}

	err := exec.CommandContext(t.Context(), "sh", "-c", "exit 7").Run()
	if got := workloadExitCode(err); got != 7 {
		t.Fatalf("exit 7 = %d, want 7", got)
	}

	if got := workloadExitCode(errors.New("start failed")); got != 125 {
		t.Fatalf("non-exit error = %d, want 125", got)
	}

	if err := exec.CommandContext(t.Context(), "/nonexistent/cao-relay-workload").Run(); err == nil {
		t.Fatal("expected start failure")
	} else if got := workloadExitCode(err); got != 125 {
		t.Fatalf("missing executable = %d, want 125", got)
	}
}

func TestWorkloadExitCodeSignalKilled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := exec.CommandContext(ctx, "sleep", "5").Run()
	if err == nil {
		t.Fatal("expected cancelled command to fail")
	}
	if got := workloadExitCode(err); got != 125 {
		t.Fatalf("cancelled workload = %d, want 125", got)
	}
}

func TestRunWorkloadAppliesRelayEnvironmentAndExitCode(t *testing.T) {
	script := `[ "$HTTPS_PROXY" = "http://$RELAY" ] && [ "$http_proxy" = "http://$RELAY" ] && [ -z "$NO_PROXY" ] && [ "$KEEP" = "a=b" ] && exit "$CODE"; exit 9`
	environ := []string{"PATH=" + os.Getenv("PATH"), "RELAY=" + cliegress.RelayAddress, "KEEP=a=b", "CODE=7", "HTTPS_PROXY=http://evil:1", "NO_PROXY=contoso.com"}
	if got := runWorkload(t.Context(), []string{"sh", "-c", script}, environ); got != 7 {
		t.Fatalf("workload with relay environment = %d, want 7", got)
	}
	environ[3] = "CODE=0"
	if got := runWorkload(t.Context(), []string{"sh", "-c", script}, environ); got != 0 {
		t.Fatalf("successful workload = %d, want 0", got)
	}
}

func TestRunWorkloadReportsUnrunnableWorkload(t *testing.T) {
	if got := runWorkload(t.Context(), []string{"/nonexistent/cao-relay-workload", "arg"}, nil); got != 125 {
		t.Fatalf("missing executable = %d, want 125", got)
	}
}
