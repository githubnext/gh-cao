package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func dashboardLogFlag(args []string, name string) string {
	index := slices.Index(args, name)
	if index < 0 || index+1 == len(args) {
		return ""
	}
	return args[index+1]
}

func finishDashboardLogStream(output io.Writer) error {
	_, err := io.WriteString(output, "{\"type\":\"summary\",\"data\":{\"runs\":[]}}\n{\"type\":\"complete\"}\n")
	return err
}

func TestDashboardLogsFinalSummaryRespectsRunBundleLimit(t *testing.T) {
	for _, count := range []int{17, 200} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			var received []map[string]any
			batches := 0
			err := streamDashboardLogs(t.Context(), dashboardLogRequest{
				Count: count,
				OnRuns: func(_ context.Context, rows []map[string]any) error {
					if len(rows) == 0 || len(rows) > 16 {
						return fmt.Errorf("summary exceeded the Run-bundle publication limit: %d", len(rows))
					}
					received = append(received, rows...)
					batches++
					return nil
				},
			}, nil, func(_ context.Context, _ []string, output io.Writer) error {
				rows := make([]map[string]any, count)
				for index := range rows {
					rows[index] = map[string]any{"run_id": index + 1}
				}
				encoder := json.NewEncoder(output)
				if err := encoder.Encode(map[string]any{"type": "summary", "data": map[string]any{"runs": rows}}); err != nil {
					return err
				}
				return encoder.Encode(map[string]any{"type": "complete"})
			})
			if err != nil || len(received) != count || batches != (count+15)/16 {
				t.Fatalf("final summary was not fully published in bounded batches: rows=%d batches=%d err=%v",
					len(received), batches, err)
			}
			for index, row := range received {
				if nativeScalar(row["run_id"]) != strconv.Itoa(index+1) {
					t.Fatal("summary batching lost ordering or duplicated a Run")
				}
			}
		})
	}
}

func TestDashboardLogsBatchRunsPeriodicallyBeforeCollectionCompletes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var batches []int
		published := make(chan int, 10)
		err := streamDashboardLogs(t.Context(), dashboardLogRequest{
			Count: 9,
			OnRuns: func(_ context.Context, runs []map[string]any) error {
				batches = append(batches, len(runs))
				published <- len(runs)
				return nil
			},
		}, nil, func(_ context.Context, _ []string, output io.Writer) error {
			encoder := json.NewEncoder(output)
			for id := range 9 {
				if err := encoder.Encode(map[string]any{"type": "run", "run": map[string]any{"run_id": id + 1}}); err != nil {
					return err
				}
			}
			time.Sleep(1100 * time.Millisecond)
			for _, expected := range []int{1, 8} {
				select {
				case count := <-published:
					if count != expected {
						return fmt.Errorf("unexpected periodic batch: got %d, want %d", count, expected)
					}
				default:
					return errors.New("run updates were delayed until EOF")
				}
			}
			return finishDashboardLogStream(output)
		})
		if err != nil || !slices.Equal(batches, []int{1, 8, 0}) {
			t.Fatalf("final summary was not reconciled after periodic batches: %v %v", batches, err)
		}
	})
}

type dashboardDelayedLogWriter struct {
	strings.Builder
}

func (w *dashboardDelayedLogWriter) Write(content []byte) (int, error) {
	time.Sleep(6 * time.Second)
	return w.Builder.Write(content)
}

func TestDashboardLogsOutputHelper(t *testing.T) {
	if os.Getenv("CAO_TEST_LOGS_OUTPUT") != "1" {
		return
	}
	if err := finishDashboardLogStream(os.Stdout); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func TestDashboardLogsSlowConsumerDrainsAfterProcessExit(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_PATH", binary)
	t.Setenv("CAO_TEST_LOGS_OUTPUT", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	var output dashboardDelayedLogWriter
	request := dashboardLogRequest{Repository: "octo/api"}
	if err := request.executeLogs(ctx, []string{"-test.run=^TestDashboardLogsOutputHelper$"}, &output); err != nil {
		t.Fatalf("slow ingestion lost stdout after the collector exited successfully: %v", err)
	}
	if !strings.HasSuffix(output.String(), "{\"type\":\"complete\"}\n") {
		t.Fatal("collector completion was lost under consumer backpressure")
	}
}

func TestDashboardLogsScopeJobLookupsToEachRepository(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX GitHub CLI fixture")
	}
	executable := filepath.Join(t.TempDir(), "gh")
	if err := os.WriteFile(executable, []byte(`#!/bin/sh
set -eu
test "$3" = .github/workflows/smoke-opencode.lock.yml
test "$4" = --repo
test "$5" = "$GH_REPO"
while [ "$1" != --cached-jsonl ]; do shift; done
repo=${GH_REPO#github.com/}
if [ "$repo" = octo/api ]; then
  jobs=',"job_count":1,"job_details":[{"id":456,"run_attempt":2,"name":"agent","conclusion":"success"}]'
else
  echo 'Failed to fetch job details for run 123' >&2
  jobs=''
fi
printf '{"schema_version":8,"kind":"run","run":{"run_id":123,"run_attempt":"2","repository":"%s"%s}}\n' "$repo" "$jobs" > "$2"
printf '{"type":"summary","data":{"runs":[]}}\n{"type":"complete"}\n'
`), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_PATH", executable)
	t.Setenv("GH_REPO", "github.com/other/checkout")
	for _, repository := range []string{"octo/api", "octo/web"} {
		dir := t.TempDir()
		request := dashboardLogRequest{
			Repository: repository, Directory: dir, Cache: filepath.Join(dir, "cache.jsonl"),
			Count: 1, WorkflowIDs: []string{"42"}, WorkflowPaths: map[string]string{"42": ".github/workflows/smoke-opencode.lock.yml"},
		}
		if err := installedDashboardLogs(t.Context(), request); err != nil {
			t.Fatal(err)
		}
		if os.Getenv("GH_REPO") != "github.com/other/checkout" {
			t.Fatal("log download changed the caller's GH_REPO")
		}
		cached, err := readDashboardLogCache(request.Cache, repository)
		if err != nil {
			t.Fatal(err)
		}
		run := cached.Enriched["123"]
		if repository == "octo/web" {
			if run == nil || run["job_details"] != nil || run["job_count"] != nil {
				t.Fatalf("unavailable jobs must remain unknown: %v", run)
			}
			continue
		}
		jobs := nativeArray(run["job_details"])
		if len(jobs) != 1 || nativeScalar(run["job_count"]) != "1" {
			t.Fatalf("missing job evidence: %v", run)
		}
		job := nativeObject(jobs[0])
		if nativeScalar(job["run_attempt"]) != "2" || job["name"] != "agent" || job["conclusion"] != "success" {
			t.Fatalf("wrong attempt's job: %v", job)
		}
	}
}

func TestDashboardRemoteCollectionDoesNotDiscoverLocalWorkflows(t *testing.T) {
	t.Chdir(t.TempDir())
	ids := dashboardObservedWorkflowIDs([]dashboardWorkflow{
		{ID: 1, Path: ".github/workflows/first.lock.yml"},
		{ID: 2, Path: ".github/workflows/second.lock.yml"},
		{ID: 3, Path: ".github/workflows/ordinary.yml"},
	}, []map[string]any{
		{"workflowDatabaseId": 2}, {"workflowDatabaseId": 1},
		{"workflowDatabaseId": 3}, {"workflowDatabaseId": 2},
	})
	if !slices.Equal(ids, []string{"2", "1"}) {
		t.Fatalf("unexpected remote workflow scope: %v", ids)
	}
	cache := filepath.Join(t.TempDir(), "cached.jsonl")
	analysis := `{"schema_version":5,"kind":"run","run":{"run_id":123}}`
	writeTestFile(t, cache, analysis+"\n"+`{"kind":"workflow_runs","payload":[]}`+"\n")
	calls, count := 0, 0
	err := downloadDashboardLogs(t.Context(), dashboardLogRequest{
		Repository: "octo/api", Cache: cache, Directory: filepath.Dir(cache),
		WorkflowIDs: ids, Count: 5, ManagedCache: true,
		WorkflowPaths: map[string]string{"1": ".github/workflows/first.lock.yml", "2": ".github/workflows/second.lock.yml"},
	}, func(ctx context.Context, args []string, output io.Writer) error {
		if !slices.Equal(args[:4], []string{"aw", "logs", ".github/workflows/second.lock.yml", ".github/workflows/first.lock.yml"}) || dashboardLogFlag(args, "--repo") != "github.com/octo/api" ||
			slices.Contains(args, "--audit") || slices.Contains(args, "--parse") ||
			dashboardLogFlag(args, "--format") != "jsonl" || !slices.Contains(args, "--verbose") ||
			dashboardLogFlag(args, "--max-storage") != "1024" || slices.Contains(args, "--prune-older-runs") ||
			dashboardLogFlag(args, "--artifacts") != "usage" {
			t.Fatalf("remote compact usage collection contract was lost: %v", args)
		}
		if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 2*time.Minute {
			t.Fatal("workflow targets do not share a bounded collection lifetime")
		}
		content, err := os.ReadFile(cache)
		if err != nil || strings.TrimSpace(string(content)) != analysis {
			t.Fatalf("discovery must be fresh while cached analysis survives: %s, %v", content, err)
		}
		calls++
		part, err := strconv.Atoi(dashboardLogFlag(args, "--count"))
		if err != nil {
			return err
		}
		count += part
		return finishDashboardLogStream(output)
	})
	if err != nil || calls != 1 || count != 5 {
		t.Fatalf("shared rich acquisition budget changed: calls=%d count=%d err=%v", calls, count, err)
	}
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 0 {
		t.Fatalf("remote collection populated the empty working folder: %v, %v", entries, err)
	}
}

func TestDashboardListingRefreshConsecutiveReplacesExistingCache(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cached.jsonl")
	firstRun := `{"schema_version":5,"kind":"run","run":{"run_id":123}}`
	secondRun := `{"schema_version":5,"kind":"run","run":{"run_id":124}}`
	writeTestFile(t, cache, firstRun+"\n"+`{"kind":"workflow_runs","payload":[]}`+"\n")

	if err := refreshDashboardLogListings(cache); err != nil {
		t.Fatalf("first refresh failed: %v", err)
	}
	actual, err := os.ReadFile(cache)
	if err != nil || strings.TrimSpace(string(actual)) != firstRun {
		t.Fatalf("unexpected cache after first refresh: %q, %v", actual, err)
	}

	writeTestFile(t, cache, string(actual)+secondRun+"\n"+`{"kind":"workflow_runs","payload":[{"databaseId":124}]}`+"\n")
	if err := refreshDashboardLogListings(cache); err != nil {
		t.Fatalf("second consecutive refresh failed: %v", err)
	}
	actual, err = os.ReadFile(cache)
	want := firstRun + "\n" + secondRun
	if err != nil || strings.TrimSpace(string(actual)) != want {
		t.Fatalf("unexpected cache after second refresh: %q, %v", actual, err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "cached.jsonl" {
		t.Fatalf("refresh left temporary files behind: %v, %v", entries, err)
	}
}

func TestDashboardListingRefreshPreservesInvalidCache(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cached.jsonl")
	content := "{\"kind\":\"workflow_runs\"}\ninvalid\n"
	writeTestFile(t, cache, content)
	if err := refreshDashboardLogListings(cache); err == nil {
		t.Fatal("invalid cached evidence was silently discarded")
	}

	actual, err := os.ReadFile(cache)
	if err != nil || string(actual) != content {
		t.Fatalf("failed refresh replaced the original cache: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "cached.jsonl" {
		t.Fatalf("failed refresh left temporary files behind: %v, %v", entries, err)
	}
}

func TestDashboardCollectionBudgetDoesNotMaskErrors(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(strconv.FormatBool(failed), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cause := errors.New("invalid acquired evidence")
				err := downloadDashboardLogs(t.Context(), dashboardLogRequest{
					Cache: filepath.Join(t.TempDir(), "cached.jsonl"), WorkflowIDs: []string{"1"}, Count: 1,
					WorkflowPaths: map[string]string{"1": ".github/workflows/agent.lock.yml"},
				}, func(ctx context.Context, _ []string, _ io.Writer) error {
					time.Sleep(3 * time.Minute)
					if failed {
						return cause
					}
					return ctx.Err()
				})
				if failed && !errors.Is(err, cause) || !failed && err != nil {
					t.Fatalf("acquisition limit masked an error or rejected bounded partial evidence: %v", err)
				}
			})
		})
	}
}

func TestDashboardLogsShareQuotaCeilingAndHistoryBounds(t *testing.T) {
	calls := 0
	limited := false
	request := dashboardLogRequest{
		Repository: "octo/api", Cache: filepath.Join(t.TempDir(), "cache.jsonl"),
		WorkflowIDs: []string{"1", "2"}, WorkflowCounts: map[string]int{"1": 3, "2": 1}, Count: 4,
		WorkflowPaths: map[string]string{"1": ".github/workflows/first.lock.yml", "2": ".github/workflows/second.lock.yml"},
		StartDate:     "2026-11-05T00:00:00Z", EndDate: "2026-11-06T00:00:00Z",
		BeforeRunID: 101, AfterRunID: 90, MaxAPIUsed: 350, Limited: &limited,
		CheckQuota: func(context.Context, int) error {
			if calls > 0 {
				return errDashboardQuota
			}
			return nil
		},
	}
	err := downloadDashboardLogs(t.Context(), request, func(_ context.Context, args []string, output io.Writer) error {
		calls++
		if dashboardLogFlag(args, "--max-github-api-rate-limit") != "350" || dashboardLogFlag(args, "--count") != "4" ||
			dashboardLogFlag(args, "--before-run-id") != "101" || dashboardLogFlag(args, "--after-run-id") != "90" ||
			dashboardLogFlag(args, "--start-date") != request.StartDate || dashboardLogFlag(args, "--end-date") != request.EndDate ||
			dashboardLogFlag(args, "--max-storage") != "0" || slices.Contains(args, "--prune-older-runs") {
			t.Fatalf("collector widened shared quota, cache ownership or historical scope: %v", args)
		}
		return finishDashboardLogStream(output)
	})
	if err != nil || calls != 1 || limited {
		t.Fatalf("quota limit did not preserve partial bounded acquisition: calls=%d limited=%v err=%v", calls, limited, err)
	}
	request.CheckQuota = func(context.Context, int) error { return errDashboardQuota }
	err = downloadDashboardLogs(t.Context(), request, func(context.Context, []string, io.Writer) error {
		t.Fatal("collector ran after the shared quota was exhausted")
		return nil
	})
	if err != nil || !limited {
		t.Fatalf("quota pause was not preserved: limited=%v err=%v", limited, err)
	}
}

func TestDashboardLogsStreamPublishesBeforeCommandFinishes(t *testing.T) {
	published := make(chan struct{})
	var observations []string
	err := streamDashboardLogs(t.Context(), dashboardLogRequest{
		Count: 1,
		OnRuns: func(_ context.Context, runs []map[string]any) error {
			if nativeScalar(runs[0]["run_id"]) != "9007199254740993" {
				t.Fatal("stream parsing rounded a GitHub run identity")
			}
			observations = append(observations, nativeText(runs[0]["classification"]))
			if len(observations) == 1 {
				close(published)
			}
			return nil
		},
	}, nil, func(ctx context.Context, _ []string, output io.Writer) error {
		if _, err := io.WriteString(output, `{"type":"progress","stage":"started"}
	{"type":"future-extension","extra":true}
	{"type":"run","run":{"run_id":9007199254740993,"classification":"provisional"}}
	`); err != nil {
			return err
		}
		select {
		case <-published:
		case <-ctx.Done():
			return ctx.Err()
		}
		_, err := io.WriteString(output, `{"type":"summary","data":{"runs":[{"run_id":9007199254740993,"classification":"final"}]}}
	{"type":"complete"}
	`)
		return err
	})
	if err != nil || !slices.Equal(observations, []string{"provisional", "final"}) {
		t.Fatalf("stream did not reconcile after incremental publication: %v, %v", observations, err)
	}
}

func TestDashboardLogsStreamRejectsIncompleteAndFailedCommands(t *testing.T) {
	for _, test := range []struct {
		name, stream string
		exit         error
	}{
		{"empty", "", nil},
		{"missing-terminal", `{"type":"summary","data":{"runs":[]}}` + "\n", nil},
		{"missing-summary", `{"type":"complete"}` + "\n", nil},
		{"malformed", "not-json\n", nil},
		{"multiple-events", `{"type":"complete"} {"type":"complete"}` + "\n", nil},
		{"invalid-run", `{"type":"run"}` + "\n", nil},
		{"invalid-summary", `{"type":"summary","data":{}}` + "\n", nil},
		{"over-budget", `{"type":"summary","data":{"runs":[{},{}]}}` + "\n", nil},
		{"error-event", `{"type":"error","message":"PRIVATE_DIAGNOSTIC"}` + "\n", nil},
		{"late-exit-error", "{\"type\":\"summary\",\"data\":{\"runs\":[]}}\n{\"type\":\"complete\"}\n", errors.New("exit failed")},
	} {
		t.Run(test.name, func(t *testing.T) {
			summaries := 0
			err := streamDashboardLogs(t.Context(), dashboardLogRequest{
				Count: 1, OnRuns: func(context.Context, []map[string]any) error { summaries++; return nil },
			}, nil, func(_ context.Context, _ []string, output io.Writer) error {
				if _, err := io.WriteString(output, test.stream); err != nil {
					return err
				}
				return test.exit
			})
			if err == nil || summaries != 0 || strings.Contains(err.Error(), "PRIVATE_DIAGNOSTIC") {
				t.Fatalf("invalid stream reported success, published final data or leaked diagnostics: %v %d", err, summaries)
			}
		})
	}
}

func TestDashboardLogsStreamPublicationFailureCancelsProducer(t *testing.T) {
	cause := errors.New("publication failed")
	err := streamDashboardLogs(t.Context(), dashboardLogRequest{
		Count: 1, OnRuns: func(context.Context, []map[string]any) error { return cause },
	}, nil, func(ctx context.Context, _ []string, output io.Writer) error {
		if _, err := fmt.Fprintln(output, `{"type":"run","run":{"run_id":123}}`); err != nil {
			return err
		}
		<-ctx.Done()
		return ctx.Err()
	})
	if !errors.Is(err, cause) {
		t.Fatalf("publication error was masked: %v", err)
	}
}

func TestDashboardLogsStreamReceivesWhilePublicationIsBlocked(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	publishing := make(chan struct{})
	received := make(chan struct{})
	first := true
	err := streamDashboardLogs(ctx, dashboardLogRequest{
		Count: 2,
		OnRunReceived: func(_ context.Context, run map[string]any) error {
			if nativeScalar(run["run_id"]) == "124" {
				select {
				case <-received:
				default:
					close(received)
				}
			}
			return nil
		},
		OnRuns: func(ctx context.Context, _ []map[string]any) error {
			if first {
				first = false
				close(publishing)
				select {
				case <-received:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		},
	}, nil, func(ctx context.Context, _ []string, output io.Writer) error {
		if _, err := fmt.Fprintln(output, `{"type":"run","run":{"run_id":123}}`); err != nil {
			return err
		}
		select {
		case <-publishing:
		case <-ctx.Done():
			return ctx.Err()
		}
		_, err := io.WriteString(output, "{\"type\":\"run\",\"run\":{\"run_id\":124}}\n"+
			"{\"type\":\"summary\",\"data\":{\"runs\":[{\"run_id\":123},{\"run_id\":124}]}}\n{\"type\":\"complete\"}\n")
		return err
	})
	if err != nil {
		t.Fatalf("receipt stalled behind PostgreSQL publication: %v", err)
	}
}

func TestDashboardProgressCountsUniqueAttemptsBeforePublication(t *testing.T) {
	cache := t.TempDir()
	progress := newDashboardProgress(cache, time.Now().UTC())
	for _, attempt := range []int{1, 1, 2} {
		if err := progress.receive("octo/api", map[string]any{"run_id": "123", "run_attempt": attempt}); err != nil {
			t.Fatal(err)
		}
	}
	content, err := os.ReadFile(filepath.Join(cache, "ingestion-progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	var receipt struct {
		ReceivedRuns int    `json:"receivedRuns"`
		Phase        string `json:"phase"`
	}
	if err := json.Unmarshal(content, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.ReceivedRuns != 2 || receipt.Phase != "receiving" {
		t.Fatalf("receipt counted duplicates or implied ingestion: %+v", receipt)
	}
	if err := progress.publish("failed", "octo/api"); err != nil {
		t.Fatal(err)
	}
	next := newDashboardProgress(cache, time.Now().UTC())
	if err := next.publish("discovering", "octo/api"); err != nil || next.value.ReceivedRuns != 0 {
		t.Fatalf("a new pass reused previous counts: %v", err)
	}
}

func TestDashboardProgressPreservesQuotaPause(t *testing.T) {
	cache := t.TempDir()
	gh := func(context.Context, ...string) (string, string, error) {
		content, err := json.Marshal(map[string]any{"resources": map[string]any{"core": dashboardQuota{
			Limit: 5000, Used: 4000, Remaining: 1000, Reset: time.Now().Add(time.Hour).Unix(),
		}}})
		return string(content), "", err
	}
	_, err := collectDashboard(t.Context(), []string{"octo/api"}, cache,
		dashboardOptions{window: time.Hour, count: 1, refresh: time.Minute}, gh, nil)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(cache, "ingestion-progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	var progress struct {
		Phase string `json:"phase"`
	}
	if err := json.Unmarshal(content, &progress); err != nil || progress.Phase != "paused" {
		t.Fatalf("quota pause was reported as successful idle acquisition: %s, %v", content, err)
	}
}

func TestDashboardLogsPrerequisite(t *testing.T) {
	for _, test := range []struct {
		name        string
		policy      string
		gh          string
		aw          string
		help        string
		stderrHelp  bool
		installed   string
		installFail bool
		cancel      bool
		install     string
		wantError   string
	}{
		{name: "installed", aw: minimumGHAWVersion, help: "--format jsonl"},
		{name: "stderr-help", aw: minimumGHAWVersion, help: "--format jsonl", stderrHelp: true},
		{name: "newer installed is kept", aw: "v9.0.0", help: "--format jsonl"},
		{name: "missing", installed: minimumGHAWVersion, install: minimumGHAWVersion},
		{name: "outdated", aw: "v1.2.3", help: "--format jsonl", installed: minimumGHAWVersion, install: minimumGHAWVersion},
		{name: "unsupported", aw: minimumGHAWVersion, help: "--format tsv", installed: minimumGHAWVersion, install: minimumGHAWVersion},
		{name: "policy pin", policy: `{"version":1,"gh-aw-version":"v1.5.7"}`, aw: minimumGHAWVersion, help: "--format jsonl", installed: "v1.5.7", install: "v1.5.7"},
		{name: "policy pin replaces newer install", policy: `{"version":1,"gh-aw-version":"v1.5.7"}`, aw: "v9.0.0", help: "--format jsonl", installed: "v1.5.7", install: "v1.5.7"},
		{name: "policy pin already installed", policy: `{"version":1,"gh-aw-version":"v1.5.7"}`, aw: "v1.5.7", help: "--format jsonl"},
		{name: "policy pin mismatch after install", policy: `{"version":1,"gh-aw-version":"v1.5.7"}`, installed: "v1.6.0", install: "v1.5.7", wantError: "installed gh-aw v1.6.0 does not match the required v1.5.7"},
		{name: "missing policy pin", policy: `{"version":1}`, wantError: "gh-aw-version must be"},
		{name: "policy pin below minimum", policy: `{"version":1,"gh-aw-version":"v0.93.1"}`, installed: minimumGHAWVersion, install: minimumGHAWVersion},
		{name: "invalid policy pin", policy: `{"version":1,"gh-aw-version":"latest"}`, wantError: "gh-aw-version must be"},
		{name: "unreadable policy", policy: `{`, wantError: "cao.json"},
		{name: "old gh", gh: "2.40.0", wantError: "GitHub CLI v2.40.0 is older than the required " + minimumGitHubCLIVersion},
		{name: "install-fails", installFail: true, install: minimumGHAWVersion, wantError: "gh extension install github/gh-aw --pin " + minimumGHAWVersion + " --force"},
		{name: "still-older", installed: "v1.3.0", install: minimumGHAWVersion, wantError: "installed gh-aw v1.3.0 is older than the required " + minimumGHAWVersion},
		{name: "still-unsupported", aw: minimumGHAWVersion, help: "--format tsv", installed: minimumGHAWVersion, install: minimumGHAWVersion, wantError: "does not support"},
		{name: "canceled", aw: minimumGHAWVersion, help: "--format tsv", cancel: true, wantError: "context canceled"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if test.policy != "" {
				if err := os.MkdirAll(filepath.Dir(policyPath), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(policyPath, []byte(test.policy), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			ghVersion := test.gh
			if ghVersion == "" {
				ghVersion = strings.TrimPrefix(minimumGitHubCLIVersion, "v")
			}
			aw, help, installed := test.aw, test.help, ""
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			err := ensureDashboardLogs(ctx, func(_ context.Context, args ...string) (string, string, error) {
				switch strings.Join(args, " ") {
				case "--version":
					return "gh version " + ghVersion + " (2025-03-06)", "", nil
				case "aw version":
					if aw == "" {
						return "", "unknown command", errors.New("missing")
					}
					return "gh aw version " + aw, "", nil
				case "aw logs --help":
					if test.cancel {
						cancel()
					}
					if test.stderrHelp {
						return "", help, nil
					}
					return help, "", nil
				}
				if !slices.Equal(args[:4], []string{"extension", "install", "github/gh-aw", "--pin"}) || len(args) != 6 || args[5] != "--force" {
					t.Fatalf("prerequisite installation changed workflows or policy: %v", args)
				}
				if installed != "" {
					t.Fatalf("repeated installation: %v", args)
				}
				installed = args[4]
				if test.installFail {
					return "", "PRIVATE_DIAGNOSTIC", errors.New("install failed")
				}
				aw = test.installed
				if test.name != "still-unsupported" {
					help = "--format jsonl"
				}
				return "", "", nil
			})
			if test.wantError == "" && err != nil || test.wantError != "" && (err == nil || !strings.Contains(err.Error(), test.wantError)) {
				t.Fatalf("error = %v, want %q", err, test.wantError)
			}
			if err != nil && strings.Contains(err.Error(), "PRIVATE_DIAGNOSTIC") {
				t.Fatalf("diagnostics leaked: %v", err)
			}
			if installed != test.install {
				t.Fatalf("installed %q, want %q", installed, test.install)
			}
		})
	}
}

func TestDashboardLogsInstallationPreservesContext(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		name := "cancellation"
		want := context.Canceled
		if deadline {
			name, want = "deadline", context.DeadlineExceeded
		}
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			synctest.Test(t, func(t *testing.T) {
				type contextKey struct{}
				parent := context.WithValue(t.Context(), contextKey{}, "installation")
				ctx, cancel := context.WithTimeout(parent, time.Minute)
				defer cancel()
				installationStarted := false
				err := ensureDashboardLogs(ctx, func(callCtx context.Context, args ...string) (string, string, error) {
					if installationStarted {
						t.Fatalf("installation failure triggered another command: %v", args)
					}
					switch strings.Join(args, " ") {
					case "--version":
						return "gh version " + strings.TrimPrefix(minimumGitHubCLIVersion, "v"), "", nil
					case "aw version":
						return "", "unknown command", errors.New("missing")
					case "extension install github/gh-aw --pin " + minimumGHAWVersion + " --force":
						installationStarted = true
						if callCtx.Value(contextKey{}) != "installation" {
							t.Fatal("installer lost the parent context")
						}
						gotDeadline, _ := callCtx.Deadline()
						wantDeadline, _ := ctx.Deadline()
						if !gotDeadline.Equal(wantDeadline) {
							t.Fatal("installer extended the parent deadline")
						}
						if !deadline {
							cancel()
						}
						<-callCtx.Done()
						return "PRIVATE_OUTPUT", "PRIVATE_DIAGNOSTIC", callCtx.Err()
					default:
						t.Fatalf("unexpected command: %v", args)
						return "", "", errors.New("unexpected command")
					}
				})
				if !installationStarted || !errors.Is(err, want) {
					t.Fatalf("installation started = %t, error = %v, want %v", installationStarted, err, want)
				}
			})
		})
	}
}
