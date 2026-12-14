package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/cliegress"
)

func TestRunWorkloadPinsProxyAndForwardsStreams(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWorkload(t.Context(),
		[]string{"sh", "-c", `printf '%s|%s|%s' "$HTTPS_PROXY" "[$NO_PROXY]" "$KEEP"; cat; echo oops >&2`},
		[]string{"HTTPS_PROXY=http://evil:1", "NO_PROXY=contoso.com", "KEEP=kept"},
		strings.NewReader("-stdin"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if want := "http://" + cliegress.RelayAddress + "|[]|kept-stdin"; stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.String() != "oops\n" {
		t.Fatalf("stderr = %q, want workload stderr", stderr.String())
	}
}

func TestRunWorkloadReturnsWorkloadExitCode(t *testing.T) {
	var out bytes.Buffer
	if got := runWorkload(t.Context(), []string{"sh", "-c", "exit 3"}, nil, strings.NewReader(""), &out, &out); got != 3 {
		t.Fatalf("exit code = %d, want 3", got)
	}
}

func TestRunWorkloadMissingExecutable(t *testing.T) {
	var out bytes.Buffer
	if got := runWorkload(t.Context(), []string{"/nonexistent/cao-relay-workload", "a", "b"}, nil, strings.NewReader(""), &out, &out); got != 125 {
		t.Fatalf("exit code = %d, want 125", got)
	}
}

func TestRunWorkloadCancelledContext(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if got := runWorkload(cancelled, []string{"sleep", "5"}, nil, strings.NewReader(""), &out, &out); got != 125 {
		t.Fatalf("exit code = %d, want 125", got)
	}
}
