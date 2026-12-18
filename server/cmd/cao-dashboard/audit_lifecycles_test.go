package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/auditlifecycle"
	"github.com/githubnext/gh-cao/server/internal/operational"
)

func TestAuditLifecyclesPostgresReadOnly(t *testing.T) {
	store, _, _ := operationalCommandFixture(t)
	defer func() { _ = store.Close() }()
	attrs := map[string]string{"rebuild_id": strings.Repeat("a", 64), "state": "running"}
	if _, err := store.AppendAudit(t.Context(), operational.AuditEvent{
		Event: "admin.rebuild.admitted", Outcome: "success", Attributes: attrs,
	}); err != nil {
		t.Fatal(err)
	}
	before, err := store.VerifyAudit(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// A writable verify/mirror path would create this file. The lifecycle
	// command must neither append audit rows nor open the JSON mirror.
	mirror := filepath.Join(t.TempDir(), "must-not-exist.jsonl")
	t.Setenv("CAO_AUDIT_LOG", mirror)
	output, err := runAudit(t, "lifecycles")
	var result auditlifecycle.Result
	if err != nil || json.Unmarshal([]byte(output), &result) != nil || result.Status != "ok" || result.Pending != 1 {
		t.Fatalf("output=%q err=%v", output, err)
	}
	if _, err := os.Stat(mirror); !os.IsNotExist(err) {
		t.Fatalf("read-only scan opened mirror: %v", err)
	}
	after, err := store.VerifyAudit(t.Context())
	if err != nil || before != after {
		t.Fatalf("scan changed history: before=%+v after=%+v err=%v", before, after, err)
	}
	attrs["state"] = "canceled"
	if _, err := store.AppendAudit(t.Context(), operational.AuditEvent{
		Event: "admin.rebuild.completed", Outcome: "failure", Attributes: attrs,
	}); err != nil {
		t.Fatal(err)
	}
	output, err = runAudit(t, "lifecycles")
	if err != nil || json.Unmarshal([]byte(output), &result) != nil || result.Completed != 1 {
		t.Fatalf("output=%q err=%v", output, err)
	}
	output, err = runAudit(t, "lifecycles", "--max-events", "1")
	if err == nil || json.Unmarshal([]byte(output), &result) != nil || result.Status != "incomplete" || result.MissingTerminal != 0 {
		t.Fatalf("truncated output=%q err=%v", output, err)
	}
	output, err = runAudit(t, "lifecycles", "--after", "1")
	if err == nil || json.Unmarshal([]byte(output), &result) != nil || result.HistoryComplete {
		t.Fatalf("suffix output=%q err=%v", output, err)
	}
}

func TestAuditLifecyclesRejectsInvalidOptionsAndMissingStore(t *testing.T) {
	t.Setenv("CAO_POLICY_PATH", filepath.Join(t.TempDir(), "missing-policy.json"))
	for _, flags := range [][]string{
		{"--grace", "1m"}, {"--grace", "169h"}, {"--max-events", "0"},
		{"--max-events", "100001"}, {"--timeout", "0s"}, {"--timeout", "31m"}, {"--after", "-1"}, {},
	} {
		args := append([]string{"lifecycles"}, flags...)
		if _, err := runAudit(t, args...); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}

func TestValidateLifecycleTimeout(t *testing.T) {
	for _, d := range []time.Duration{time.Second, 2 * time.Minute, 30 * time.Minute} {
		if err := validateLifecycleTimeout(d); err != nil {
			t.Fatalf("%v rejected: %v", d, err)
		}
	}
	for _, d := range []time.Duration{0, time.Second - 1, 30*time.Minute + 1, -time.Second} {
		if err := validateLifecycleTimeout(d); err == nil {
			t.Fatalf("%v accepted", d)
		}
	}
}

func TestBuildLifecycleOptions(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	options, err := buildLifecycleOptions(7, 500, auditlifecycle.DefaultGrace, time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	if options.AfterSequence != 7 || options.MaxEvents != 500 || options.Grace != auditlifecycle.DefaultGrace || !options.Now.Equal(now) {
		t.Fatalf("options = %+v", options)
	}

	cases := []struct {
		name      string
		after     int64
		maxEvents int
		grace     time.Duration
		timeout   time.Duration
		now       time.Time
		want      string
	}{
		{"negative after", -1, 10, auditlifecycle.DefaultGrace, time.Minute, now, "after >= 0"},
		{"zero max events", 0, 0, auditlifecycle.DefaultGrace, time.Minute, now, "max-events"},
		{"grace below minimum", 0, 10, time.Minute, time.Minute, now, "grace"},
		{"missing observation time", 0, 10, auditlifecycle.DefaultGrace, time.Minute, time.Time{}, "observation time"},
		{"timeout too short", 0, 10, auditlifecycle.DefaultGrace, time.Second - 1, now, "timeout"},
		{"timeout too long", 0, 10, auditlifecycle.DefaultGrace, 31 * time.Minute, now, "timeout"},
		{"scan options win over timeout", -1, 10, auditlifecycle.DefaultGrace, 0, now, "after >= 0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildLifecycleOptions(tc.after, tc.maxEvents, tc.grace, tc.timeout, tc.now)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want containing %q", err, tc.want)
			}
			if got != (auditlifecycle.Options{}) {
				t.Fatalf("options = %+v, want zero value on error", got)
			}
		})
	}
}

func TestLifecycleOutcome(t *testing.T) {
	scanErr := errors.New("scan failed")
	if err := lifecycleOutcome(auditlifecycle.Result{Status: "ok"}, nil); err != nil {
		t.Fatalf("ok result: %v", err)
	}
	if err := lifecycleOutcome(auditlifecycle.Result{Status: "ok"}, scanErr); !errors.Is(err, scanErr) {
		t.Fatalf("scan error not preferred: %v", err)
	}
	err := lifecycleOutcome(auditlifecycle.Result{Status: "alert", MissingTerminal: 1}, nil)
	if err == nil || !strings.Contains(err.Error(), "operator attention") {
		t.Fatalf("non-ok status: %v", err)
	}
}

func TestReportLifecycleResult(t *testing.T) {
	scanErr := errors.New("scan failed")
	cases := []struct {
		name    string
		result  auditlifecycle.Result
		scanErr error
		wantErr string
	}{
		{"ok", auditlifecycle.Result{Status: "ok", Scanned: 3, Completed: 1}, nil, ""},
		{"alert", auditlifecycle.Result{Status: "alert", MissingTerminal: 1}, nil, "operator attention"},
		{"incomplete", auditlifecycle.Result{Status: "incomplete", Issues: []string{"event_limit"}}, nil, "operator attention"},
		{"scan error", auditlifecycle.Result{Status: "incomplete", Scanned: 2, Issues: []string{"read_failed"}}, scanErr, "scan failed"},
		{"scan error overrides ok", auditlifecycle.Result{Status: "ok"}, scanErr, "scan failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := reportLifecycleResult(&out, tc.result, tc.scanErr)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("report: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %q", err, tc.wantErr)
			}
			if tc.scanErr != nil && !errors.Is(err, tc.scanErr) {
				t.Fatalf("scan error not preserved: %v", err)
			}
			decoder := json.NewDecoder(&out)
			var got auditlifecycle.Result
			if err := decoder.Decode(&got); err != nil {
				t.Fatalf("decode report: %v", err)
			}
			if !reflect.DeepEqual(got, tc.result) {
				t.Fatalf("report = %+v, want %+v", got, tc.result)
			}
			if err := decoder.Decode(&got); err != io.EOF {
				t.Fatalf("trailing report content: %v", err)
			}
		})
	}
}

func TestReportLifecycleResultWriteFailureTakesPrecedence(t *testing.T) {
	out, err := os.CreateTemp(t.TempDir(), "report-*.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	scanErr := errors.New("scan failed")
	for _, tc := range []struct {
		name    string
		status  string
		scanErr error
	}{
		{"ok", "ok", nil},
		{"alert", "alert", nil},
		{"scan error", "incomplete", scanErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := reportLifecycleResult(out, auditlifecycle.Result{Status: tc.status}, tc.scanErr)
			if err == nil || err.Error() != "audit lifecycle scan could not write its operational result" {
				t.Fatalf("write error not preferred: %v", err)
			}
		})
	}
}
