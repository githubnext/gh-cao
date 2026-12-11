package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDashboardStreamEmitsExplicitVerifiedRunBundles(t *testing.T) {
	cache := t.TempDir()
	now := time.Now().UTC().Add(-time.Second)
	deltas, snapshots := 0, 0
	options := dashboardOptions{window: dashboardMaximumDuration, count: 2,
		onRunBundles: func() error {
			deltas++
			content, err := os.ReadFile(filepath.Join(cache, "run-bundles.json"))
			if err != nil {
				t.Fatal(err)
			}
			manifestContent, err := os.ReadFile(filepath.Join(cache, "payload-hashes.json"))
			if err != nil {
				t.Fatal(err)
			}
			var manifest map[string]string
			if err := json.Unmarshal(manifestContent, &manifest); err != nil {
				t.Fatal(err)
			}
			hash := sha256.Sum256(content)
			if manifest["run-bundles.json"] != hex.EncodeToString(hash[:]) {
				t.Fatal("streamed bundle is not bound to the published manifest")
			}
			var publication struct {
				Version int `json:"version"`
				Runs    []struct {
					Run         map[string]any `json:"run"`
					Collections map[string]struct {
						Coverage string `json:"coverage"`
					} `json:"collections"`
				} `json:"runs"`
			}
			if err := json.Unmarshal(content, &publication); err != nil || publication.Version != 1 ||
				len(publication.Runs) != 1 || publication.Runs[0].Run["attempt"] != float64(1) {
				t.Fatalf("unexpected normalized bundle: %+v %v", publication, err)
			}
			for _, collection := range publication.Runs[0].Collections {
				if collection.Coverage != "partial" {
					t.Fatal("streamed artifact claimed complete removal authority")
				}
			}
			return nil
		},
		onPublished: func() error { snapshots++; return nil },
	}
	logs := func(ctx context.Context, request dashboardLogRequest) error {
		return request.OnRuns(ctx, []map[string]any{{
			"run_id": 123, "run_attempt": "1", "repository": "octo/api",
			"workflow_path":       ".github/workflows/agent.lock.yml",
			"token_usage_summary": map[string]any{"total_aic": 2},
		}})
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs); err != nil || deltas != 1 || snapshots != 0 {
		t.Fatalf("streaming did not separate deltas from final reconciliation: deltas=%d snapshots=%d err=%v", deltas, snapshots, err)
	}
	manifestContent, err := os.ReadFile(filepath.Join(cache, "payload-hashes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]string
	if err := json.Unmarshal(manifestContent, &manifest); err != nil {
		t.Fatal(err)
	}
	if _, exists := manifest["run-bundles.json"]; exists {
		t.Fatal("final snapshot advertised a stale streamed bundle")
	}
}

func TestDashboardStreamPublishesAndReconcilesWhileCollecting(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "complete", true: "late-failure"}[fail], func(t *testing.T) {
			now := time.Now().UTC().Add(-time.Second)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cache := t.TempDir()
			published := make(chan struct{}, 2)
			publications := 0
			options := dashboardOptions{window: dashboardMaximumDuration, count: 2, onPublished: func() error {
				publications++
				rows := readDashboardPublishedCollection(t, cache, "runs")
				if len(rows) != 1 || rows[0]["aicTotal"] != float64(publications) {
					t.Fatalf("incremental publication was missing, duplicated or stale: %v", rows)
				}
				state, err := readDashboardIngestion(ctx, cache)
				if err != nil || state.Status != "collecting" || len(state.Cursors) != 0 {
					t.Fatalf("provisional evidence advanced history or completed acquisition: %+v %v", state, err)
				}
				published <- struct{}{}
				return nil
			}}
			logs := func(ctx context.Context, request dashboardLogRequest) error {
				return downloadDashboardLogs(ctx, request, func(ctx context.Context, _ []string, output io.Writer) error {
					record := map[string]any{
						"run_id": 123, "run_attempt": "1", "repository": "octo/api",
						"workflow_path":       ".github/workflows/agent.lock.yml",
						"token_usage_summary": map[string]any{"total_aic": 1},
					}
					encoder := json.NewEncoder(output)
					if err := encoder.Encode(map[string]any{"type": "run", "run": record}); err != nil {
						return err
					}
					select {
					case <-published:
					case <-ctx.Done():
						return ctx.Err()
					}
					if fail {
						return errors.New("late acquisition failure")
					}
					record["token_usage_summary"] = map[string]any{"total_aic": 2}
					if err := encoder.Encode(map[string]any{"type": "summary", "data": map[string]any{"runs": []any{record}}}); err != nil {
						return err
					}
					return encoder.Encode(map[string]any{"type": "complete"})
				})
			}
			_, err := collectDashboard(ctx, []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs)
			if (err != nil) != fail || publications != map[bool]int{false: 2, true: 1}[fail] {
				t.Fatalf("unexpected streaming collection outcome: publications=%d err=%v", publications, err)
			}
			rows := readDashboardPublishedCollection(t, cache, "runs")
			if len(rows) != 1 || rows[0]["aicTotal"] != float64(publications) {
				t.Fatalf("final publication lost streamed data or double counted: %v", rows)
			}
			if fail {
				state, err := readDashboardIngestion(ctx, cache)
				if err != nil || state.Status != "failed" || len(state.Cursors) != 0 {
					t.Fatalf("failed stream lost its checkpoint or failure status: %+v %v", state, err)
				}
			}
		})
	}
}

func TestDashboardStreamRejectsUnselectedEvidence(t *testing.T) {
	for _, field := range []string{"repository", "workflow_path", "run_id", "run_attempt"} {
		t.Run(field, func(t *testing.T) {
			cache := t.TempDir()
			now := time.Now().UTC().Add(-time.Second)
			options := dashboardOptions{window: dashboardMaximumDuration, count: 2, onPublished: func() error {
				t.Fatal("unselected or mismatched-attempt stream evidence was published")
				return nil
			}}
			logs := func(ctx context.Context, request dashboardLogRequest) error {
				record := map[string]any{"run_id": 123, "run_attempt": "1", "repository": "octo/api", "workflow_path": ".github/workflows/agent.lock.yml"}
				record[field] = "unselected"
				return request.OnRuns(ctx, []map[string]any{record})
			}
			_, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs)
			if field == "run_attempt" {
				if err != nil {
					t.Fatalf("mismatched attempt should not block fresh Actions evidence: %v", err)
				}
			} else if err == nil {
				t.Fatal("out-of-scope streamed evidence was accepted")
			}
		})
	}
}

func TestDashboardHydratesRichCachedAndUnifiedEvidence(t *testing.T) {
	t.Setenv("CAO_DASHBOARD_EXECUTABLE", filepath.Join(t.TempDir(), "missing-cao-dashboard"))
	now := time.Now().UTC().Add(-time.Second)
	cache := t.TempDir()
	session, err := os.ReadFile("../../dashboard/site/test/fixtures/unified-telemetry-session.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	logs := func(_ context.Context, request dashboardLogRequest) error {
		content, err := json.Marshal(map[string]any{
			"schema_version": 5, "kind": "run", "run": map[string]any{
				"run_id": 123, "run_attempt": "1", "repository": request.Repository,
				"updated_at": now.Format(time.RFC3339Nano),
				"mcp_tool_usage": map[string]any{"tool_calls": []map[string]any{{
					"tool_call_id": "cached-call", "timestamp": now.Format(time.RFC3339Nano),
					"server_name": "cached-only-server", "tool_name": "must-not-double-count",
					"status": "success", "input_size": 10, "output_size": 20,
				}}},
			},
		})
		if err != nil {
			return err
		}
		if err := os.WriteFile(request.Cache, append(content, '\n'), 0o600); err != nil {
			return err
		}
		root := filepath.Join(request.Directory, "run-123", "usage")
		if err := os.MkdirAll(root, 0o700); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(root, "aw_session.jsonl"),
			[]byte(strings.ReplaceAll(string(session), `"303"`, `"123"`)), 0o600)
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache,
		dashboardOptions{window: dashboardMaximumDuration, count: 2}, dashboardTestGH(t, now), logs); err != nil {
		t.Fatal(err)
	}
	for _, store := range []string{"runs", "tools", "domains", "audits"} {
		rows := readDashboardPublishedCollection(t, cache, store)
		if len(rows) == 0 {
			t.Fatalf("rich %s evidence was discarded", store)
		}
		content, err := json.Marshal(rows)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(content), "PRIVATE_CONTEXT") || store == "tools" && strings.Contains(string(content), "cached-only-server") {
			t.Fatalf("raw context or duplicate cached timeline entered %s", store)
		}
	}
}

func TestDashboardArtifactReadRejectsSymlinksAndOversize(t *testing.T) {
	for _, kind := range []string{"symlink", "oversize"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			run := filepath.Join(root, "run-123")
			if err := os.Mkdir(run, 0o700); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(run, "aw_session.jsonl")
			if kind == "symlink" {
				outside := filepath.Join(t.TempDir(), "outside.jsonl")
				writeTestFile(t, outside, "{}")
				if err := os.Symlink(outside, target); err != nil {
					t.Fatal(err)
				}
			} else {
				file, err := os.Create(target)
				if err != nil {
					t.Fatal(err)
				}
				if err := file.Truncate((16 << 20) + 1); err != nil {
					t.Fatal(err)
				}
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
			}
			total := 0
			if _, err := readDashboardArtifacts(t.Context(), root, "123", &total); err == nil {
				t.Fatal("unsafe artifact was admitted")
			}
		})
	}
}

func TestDashboardSnapshotDoesNotRetainFalseEmptySources(t *testing.T) {
	cache := t.TempDir()
	batch := map[string][]map[string]any{"runs": {}, "tools": {{"id": "tool"}}}
	if err := publishDashboardSnapshot(t.Context(), cache, batch); err != nil {
		t.Fatal(err)
	}
	delete(batch, "tools")
	if err := publishDashboardSnapshot(t.Context(), cache, batch); err != nil {
		t.Fatal(err)
	}
	if rows := readDashboardPublishedCollection(t, cache, "tools"); len(rows) != 0 {
		t.Fatal("uncollected tools survived canonical artifact replacement")
	}
}

func TestDashboardSchemaV8AICCoveragePrecedence(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second)
	workflows := []dashboardWorkflow{{42, "Agent", ".github/workflows/agent.lock.yml", "active"}}
	cases := []struct {
		name           string
		enriched       map[string]any
		session        string
		wantAIC        any
		wantTokens     any
		wantUsageEvent string
	}{
		{
			name: "unavailable-suppresses-nested-total-aic",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": nil, "aic_coverage": "unavailable",
				"token_usage_summary": map[string]any{"total_input_tokens": 120, "total_aic": 5.0, "aic_found": true},
			},
			wantAIC: nil, wantTokens: float64(120), wantUsageEvent: "AIC unknown",
		},
		{
			name: "unavailable-without-usage-emits-no-usage-event",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": nil, "aic_coverage": "unavailable",
			},
			wantAIC: nil, wantTokens: nil, wantUsageEvent: "",
		},
		{
			name: "unavailable-allows-unified-session-aic",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": nil, "aic_coverage": "unavailable",
				"token_usage_summary": map[string]any{"total_aic": 5.0},
			},
			session: `{"type":"session.format","timestamp":"2026-12-06T09:00:00Z","data":{"version":1}}` + "\n" +
				`{"type":"firewall.token_usage","timestamp":"2026-12-06T09:00:01Z","data":{"model":"gpt-5","aic":0.42,"usage":{"inputTokens":200}},"provenance":{"component":"firewall","phase":"agent"}}` + "\n",
			wantAIC: 0.42, wantTokens: float64(200), wantUsageEvent: "AIC 0.42",
		},
		{
			name: "available-zero-overrides-stale-nested-total",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": json.Number("0"), "aic_coverage": "available",
				"token_usage_summary": map[string]any{"total_input_tokens": 80, "total_aic": 5.0},
			},
			wantAIC: float64(0), wantTokens: float64(80), wantUsageEvent: "AIC 0",
		},
		{
			name: "available-positive",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": 2.5, "aic_coverage": "available",
			},
			wantAIC: 2.5, wantTokens: nil, wantUsageEvent: "AIC 2.5",
		},
		{
			name: "available-null-aic-fails-closed",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": nil, "aic_coverage": "available",
				"token_usage_summary": map[string]any{"total_input_tokens": 90, "total_aic": 5.0},
			},
			wantAIC: nil, wantTokens: float64(90), wantUsageEvent: "AIC unknown",
		},
		{
			name: "null-or-blank-coverage-fails-closed",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": 5.0, "aic_coverage": "",
				"token_usage_summary": map[string]any{"total_input_tokens": 90, "total_aic": 5.0},
			},
			wantAIC: nil, wantTokens: float64(90), wantUsageEvent: "AIC unknown",
		},
		{
			name: "explicit-null-coverage-fails-closed",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1", "aic": 5.0, "aic_coverage": nil,
				"token_usage_summary": map[string]any{"total_input_tokens": 90, "total_aic": 5.0},
			},
			wantAIC: nil, wantTokens: float64(90), wantUsageEvent: "AIC unknown",
		},
		{
			name: "legacy-without-coverage-preserves-nested-total",
			enriched: map[string]any{
				"run_id": 123, "run_attempt": "1",
				"token_usage_summary": map[string]any{"total_input_tokens": 70, "total_aic": 3.5},
			},
			wantAIC: 3.5, wantTokens: float64(70), wantUsageEvent: "AIC 3.5",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			directory := ""
			if tc.session != "" {
				directory = t.TempDir()
				usageDir := filepath.Join(directory, "run-123", "usage")
				if err := os.MkdirAll(usageDir, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(usageDir, "aw_session.jsonl"), []byte(tc.session), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var origNested map[string]any
			if nested, ok := tc.enriched["token_usage_summary"].(map[string]any); ok {
				origNested = map[string]any{}
				for k, v := range nested {
					origNested[k] = v
				}
			}
			raw := []map[string]any{{
				"databaseId": 123, "workflowDatabaseId": 42, "attempt": 1,
				"status": "completed", "conclusion": "success",
				"createdAt": now.Format(time.RFC3339Nano), "updatedAt": now.Format(time.RFC3339Nano),
			}}
			evidence := []dashboardRepositoryEvidence{{
				Repository: "octo/api", Workflows: workflows, Runs: raw,
				Enriched: map[string]map[string]any{"123": tc.enriched}, Directory: directory,
			}}
			batch, err := projectDashboardEvidence(evidence, now.Add(-time.Hour), now.Add(time.Second))
			if err == nil {
				batch, err = hydrateDashboardEvidence(t.Context(), evidence, batch)
			}
			if err != nil {
				t.Fatalf("hydrateDashboardEvidence failed: %v", err)
			}
			if len(batch["runs"]) != 1 {
				t.Fatalf("expected 1 run, got %d", len(batch["runs"]))
			}
			run := batch["runs"][0]
			if run["aicTotal"] != tc.wantAIC {
				t.Fatalf("aicTotal = %#v, want %#v", run["aicTotal"], tc.wantAIC)
			}
			if run["inputTokens"] != tc.wantTokens {
				t.Fatalf("inputTokens = %#v, want %#v", run["inputTokens"], tc.wantTokens)
			}
			usageSummary := ""
			for _, audit := range batch["audits"] {
				if audit["type"] == "workflow_run_usage" {
					usageSummary = nativeText(audit["summary"])
				}
			}
			if usageSummary != tc.wantUsageEvent {
				t.Fatalf("workflow_run_usage summary = %q, want %q", usageSummary, tc.wantUsageEvent)
			}
			if origNested != nil {
				nested := tc.enriched["token_usage_summary"].(map[string]any)
				if len(nested) != len(origNested) {
					t.Fatalf("caller token_usage_summary mutated: got %+v, want %+v", nested, origNested)
				}
			}
		})
	}
}

func TestDashboardStreamedV8UnavailableSuppressesStaleCachedAIC(t *testing.T) {
	for _, tc := range []struct {
		name       string
		record     map[string]any
		wantTokens float64
	}{
		{
			name: "unavailable",
			record: map[string]any{
				"run_id": 123, "run_attempt": "1", "repository": "octo/api",
				"workflow_path": ".github/workflows/agent.lock.yml",
				"aic":           nil, "aic_coverage": "unavailable",
			},
			wantTokens: 100,
		},
		{
			name: "available-omitting-aic",
			record: map[string]any{
				"run_id": 123, "run_attempt": "1", "repository": "octo/api",
				"workflow_path": ".github/workflows/agent.lock.yml",
				"aic_coverage":  "available",
			},
			wantTokens: 100,
		},
		{
			name: "legacy-summary-omitting-aic",
			record: map[string]any{
				"run_id": 123, "run_attempt": "1", "repository": "octo/api",
				"workflow_path":       ".github/workflows/agent.lock.yml",
				"token_usage_summary": map[string]any{"total_input_tokens": 10},
			},
			wantTokens: 10,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC().Add(-time.Second)
			cache := t.TempDir()
			shard := filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl")
			v8CachedLine := `{"schema_version":8,"kind":"run","run":{"run_id":125,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-time.Minute).Format(time.RFC3339Nano) + `","updated_at":"` + now.Add(-time.Minute).Format(time.RFC3339Nano) + `","status":"completed","aic":0,"aic_coverage":"available"}}`
			lifecycleLine := `{"schema_version":8,"kind":"output_lifecycle","lifecycle":{"id":"lc-1","kind":"issue"}}`
			writeTestFile(t, shard, v8CachedLine+"\n"+lifecycleLine+"\n")

			streamedChecks := 0
			options := dashboardOptions{window: dashboardMaximumDuration, count: 4, onPublished: func() error {
				streamedChecks++
				rows := readDashboardPublishedCollection(t, cache, "runs")
				if len(rows) != 1 || nativeScalar(rows[0]["githubRunId"]) != "123" || rows[0]["aicTotal"] != nil {
					t.Fatalf("streamed v8 run kept stale AIC: %+v", rows)
				}
				return nil
			}}
			logs := func(ctx context.Context, request dashboardLogRequest) error {
				staleCachedLine := `{"schema_version":8,"kind":"run","run":{"run_id":123,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Format(time.RFC3339Nano) + `","updated_at":"` + now.Format(time.RFC3339Nano) + `","status":"completed","aic":5.0,"aic_coverage":"available","token_usage_summary":{"total_aic":5.0,"total_input_tokens":100}}}`
				writeTestFile(t, request.Cache, staleCachedLine+"\n"+v8CachedLine+"\n"+lifecycleLine+"\n")
				return streamDashboardLogs(ctx, request, nil, func(_ context.Context, _ []string, output io.Writer) error {
					encoder := json.NewEncoder(output)
					if err := encoder.Encode(map[string]any{"type": "run", "run": tc.record}); err != nil {
						return err
					}
					if err := encoder.Encode(map[string]any{"type": "summary", "data": map[string]any{"runs": []any{tc.record}}}); err != nil {
						return err
					}
					return encoder.Encode(map[string]any{"type": "complete"})
				})
			}
			if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs); err != nil {
				t.Fatalf("collectDashboard failed on v8 cache: %v", err)
			}
			if streamedChecks == 0 {
				t.Fatal("expected streamed publication check to run")
			}
			byID := map[string]map[string]any{}
			for _, row := range readDashboardPublishedCollection(t, cache, "runs") {
				byID[nativeScalar(row["githubRunId"])] = row
			}
			if byID["123"] == nil || byID["123"]["aicTotal"] != nil || byID["123"]["inputTokens"] != tc.wantTokens {
				t.Fatalf("final run 123 leaked stale cached AIC or dropped tokens: %+v", byID["123"])
			}
			if byID["125"] == nil || byID["125"]["aicTotal"] != float64(0) {
				t.Fatalf("cached-only v8 run 125 missing or lost zero AIC: %+v", byID["125"])
			}
			usageByRun := map[string]string{}
			for _, audit := range readDashboardPublishedCollection(t, cache, "audits") {
				if audit["type"] == "workflow_run_usage" {
					usageByRun[nativeText(audit["runId"])] = nativeText(audit["summary"])
				}
			}
			if usageByRun["github:run:octo/api:123"] != "AIC unknown" {
				t.Fatalf("run 123 usage event = %q, want %q", usageByRun["github:run:octo/api:123"], "AIC unknown")
			}
			if usageByRun["github:run:octo/api:125"] != "AIC 0" {
				t.Fatalf("run 125 usage event = %q, want %q", usageByRun["github:run:octo/api:125"], "AIC 0")
			}
		})
	}
}

func readDashboardPublishedCollection(t *testing.T, directory, collection string) []map[string]any {
	t.Helper()
	batch, err := readDashboardArtifactBatch(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	return batch[collection]
}

func TestDashboardHydrationChunkEquivalenceAcrossSharedEntities(t *testing.T) {
	now := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	workflows := []dashboardWorkflow{{42, "Check", ".github/workflows/check.lock.yml", "active"}}
	// Order raw runs as [oldest, newest, middle] so chunk boundaries split
	// interleaved observations for the same grader/eval/experiment/issue.
	raw := []map[string]any{
		{
			"databaseId": 101, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success",
			"createdAt": now.Add(-3 * time.Hour).Format(time.RFC3339Nano), "updatedAt": now.Add(-3*time.Hour + time.Minute).Format(time.RFC3339Nano),
		},
		{
			"databaseId": 103, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success",
			"createdAt": now.Add(-1 * time.Hour).Format(time.RFC3339Nano), "updatedAt": now.Add(-1*time.Hour + time.Minute).Format(time.RFC3339Nano),
		},
		{
			"databaseId": 102, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success",
			"createdAt": now.Add(-2 * time.Hour).Format(time.RFC3339Nano), "updatedAt": now.Add(-2*time.Hour + time.Minute).Format(time.RFC3339Nano),
		},
	}
	issue101 := map[string]any{
		"type": "create_issue", "status": "success", "repo": "octo/api", "provider": "github",
		"url": "https://github.com/octo/api/issues/7", "number": 7,
		"timestamp": now.Add(-3*time.Hour + time.Minute).Format(time.RFC3339Nano),
	}
	issue102 := map[string]any{
		"type": "create_issue", "status": "success", "repo": "octo/api", "provider": "github",
		"url": "https://github.com/octo/api/issues/7", "number": 7,
		"timestamp": now.Add(-2*time.Hour + time.Minute).Format(time.RFC3339Nano),
	}
	enriched := map[string]map[string]any{
		"101": {
			"run_id": 101, "run_attempt": "1",
			"experiments":  map[string]any{"assignments": map[string]any{"rollout": "control"}},
			"graders":      map[string]any{"results": []any{map[string]any{"id": "latency", "name": "Latency", "unit": "ms", "value": 10, "status": "passed", "timestamp": now.Add(-3*time.Hour + time.Minute).Format(time.RFC3339Nano)}}},
			"evals":        []any{map[string]any{"id": "quality", "answer": "YES", "runId": "101", "runAttempt": "1", "timestamp": now.Add(-3*time.Hour + time.Minute).Format(time.RFC3339Nano)}},
			"safe_outputs": []any{issue101},
		},
		"102": {
			"run_id": 102, "run_attempt": "1",
			"experiments":  map[string]any{"assignments": map[string]any{"rollout": "treatment"}},
			"graders":      map[string]any{"results": []any{map[string]any{"id": "latency", "name": "Latency", "unit": "s", "value": 20, "status": "passed", "timestamp": now.Add(-2*time.Hour + time.Minute).Format(time.RFC3339Nano)}}},
			"evals":        []any{map[string]any{"id": "quality", "answer": "NO", "runId": "102", "runAttempt": "1", "timestamp": now.Add(-2*time.Hour + time.Minute).Format(time.RFC3339Nano)}},
			"safe_outputs": []any{issue102},
		},
		"103": {
			"run_id": 103, "run_attempt": "1",
			"experiments": map[string]any{"assignments": map[string]any{"rollout": "treatment"}},
			"graders":     map[string]any{"results": []any{map[string]any{"id": "latency", "name": "Latency", "value": 30, "status": "passed", "timestamp": now.Add(-1*time.Hour + time.Minute).Format(time.RFC3339Nano)}}},
			"evals":       []any{map[string]any{"id": "quality", "answer": "YES", "runId": "103", "runAttempt": "1", "timestamp": now.Add(-1*time.Hour + time.Minute).Format(time.RFC3339Nano)}},
		},
	}
	safeOutputs := []map[string]any{
		{"run_id": 101, "type": "create_issue", "status": "success", "repo": "octo/api", "provider": "github", "url": "https://github.com/octo/api/issues/7", "number": 7, "timestamp": now.Add(-3*time.Hour + time.Minute).Format(time.RFC3339Nano)},
		{"run_id": 102, "type": "create_issue", "status": "success", "repo": "octo/api", "provider": "github", "url": "https://github.com/octo/api/issues/7", "number": 7, "timestamp": now.Add(-2*time.Hour + time.Minute).Format(time.RFC3339Nano)},
	}
	evidence := []dashboardRepositoryEvidence{{
		Repository: "octo/api", Workflows: workflows, Runs: raw, Enriched: enriched, SafeOutputs: safeOutputs,
	}}
	baseBatch, err := projectDashboardEvidence(evidence, now.Add(-24*time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	single, err := hydrateDashboardEvidence(t.Context(), evidence, baseBatch)
	if err != nil {
		t.Fatalf("single-batch hydration failed: %v", err)
	}

	origJSONL, origArtifacts := dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes
	dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes = 1, 1
	t.Cleanup(func() {
		dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes = origJSONL, origArtifacts
	})
	chunked, err := hydrateDashboardEvidence(t.Context(), evidence, baseBatch)
	if err != nil {
		t.Fatalf("chunked hydration failed: %v", err)
	}
	if !reflect.DeepEqual(chunked, single) {
		t.Fatalf("chunked snapshot differed from single-batch snapshot:\nchunked=%+v\nsingle=%+v", chunked, single)
	}
	if len(chunked["graders"]) != 1 || chunked["graders"][0]["unit"] != "s" {
		t.Fatalf("shared grader convergence did not preserve middle unit \"s\": %+v", chunked["graders"])
	}
	if safeOutputs[0]["sessionPayloadRef"] != nil || safeOutputs[1]["sessionPayloadRef"] != nil {
		t.Fatal("hydration mutated caller-owned safeOutputs")
	}
}

func TestDashboardHydrationExceeds32MiBAndKeepsPerRunBounds(t *testing.T) {
	now := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	workflows := []dashboardWorkflow{{42, "Agent", ".github/workflows/agent.lock.yml", "active"}}

	t.Run("artifacts-over-32mib", func(t *testing.T) {
		dir := t.TempDir()
		raw := make([]map[string]any, 0, 4)
		enriched := map[string]map[string]any{}
		// 4 runs x ~9 MiB aw_session.jsonl = ~36 MiB (> 32 MiB repository total, each <= 16 MiB file limit).
		header := `{"type":"session.format","timestamp":"2026-12-10T10:00:00Z","data":{"version":1}}` + "\n"
		padLine := `{"type":"assistant.message","timestamp":"2026-12-10T10:00:01Z","data":{"text":"` + strings.Repeat("a", 8000) + `"}}` + "\n"
		session := header + strings.Repeat(padLine, 1150) // ~9.2 MiB per run
		for i := 1; i <= 4; i++ {
			id := 200 + i
			idStr := strconv.Itoa(id)
			at := now.Add(-time.Duration(i) * time.Minute).Format(time.RFC3339Nano)
			raw = append(raw, map[string]any{
				"databaseId": id, "workflowDatabaseId": 42, "attempt": 1,
				"status": "completed", "conclusion": "success", "createdAt": at, "updatedAt": at,
			})
			enriched[idStr] = map[string]any{"run_id": id, "run_attempt": "1"}
			usageDir := filepath.Join(dir, "run-"+idStr, "usage")
			if err := os.MkdirAll(usageDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(usageDir, "aw_session.jsonl"), []byte(session), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api", Workflows: workflows, Runs: raw, Enriched: enriched, Directory: dir,
		}}
		batch, err := projectDashboardEvidence(evidence, now.Add(-time.Hour), now)
		if err == nil {
			batch, err = hydrateDashboardEvidence(t.Context(), evidence, batch)
		}
		if err != nil || len(batch["runs"]) != 4 {
			t.Fatalf("multi-run >32 MiB artifacts did not hydrate cleanly: runs=%d err=%v", len(batch["runs"]), err)
		}
	})

	t.Run("envelopes-over-32mib", func(t *testing.T) {
		raw := make([]map[string]any, 0, 4)
		enriched := map[string]map[string]any{}
		// 4 runs x ~9 MiB serialized JSONL envelope = ~36 MiB (> 32 MiB repository total).
		bigPayload := strings.Repeat("x", 9<<20)
		for i := 1; i <= 4; i++ {
			id := 300 + i
			idStr := strconv.Itoa(id)
			at := now.Add(-time.Duration(i) * time.Minute).Format(time.RFC3339Nano)
			raw = append(raw, map[string]any{
				"databaseId": id, "workflowDatabaseId": 42, "attempt": 1,
				"status": "completed", "conclusion": "success", "createdAt": at, "updatedAt": at,
			})
			enriched[idStr] = map[string]any{"run_id": id, "run_attempt": "1", "unused_metadata": bigPayload}
		}
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api", Workflows: workflows, Runs: raw, Enriched: enriched,
		}}
		batch, err := projectDashboardEvidence(evidence, now.Add(-time.Hour), now)
		if err == nil {
			batch, err = hydrateDashboardEvidence(t.Context(), evidence, batch)
		}
		if err != nil || len(batch["runs"]) != 4 {
			t.Fatalf("multi-run >32 MiB envelopes did not hydrate cleanly: runs=%d err=%v", len(batch["runs"]), err)
		}
	})

	t.Run("single-run-artifacts-over-32mib-rejected", func(t *testing.T) {
		dir := t.TempDir()
		runDir := filepath.Join(dir, "run-401", "usage")
		if err := os.MkdirAll(runDir, 0o700); err != nil {
			t.Fatal(err)
		}
		// 3 files x 12 MiB = 36 MiB in one run (each file <= 16 MiB, combined > 32 MiB per-run bound).
		payload := []byte(strings.Repeat(" ", 12<<20))
		for _, name := range []string{"evals.jsonl", "grader_results.json", "grader_manifest.json"} {
			if err := os.WriteFile(filepath.Join(runDir, name), payload, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		at := now.Add(-time.Minute).Format(time.RFC3339Nano)
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api", Workflows: workflows, Directory: dir,
			Runs:     []map[string]any{{"databaseId": 401, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "createdAt": at, "updatedAt": at}},
			Enriched: map[string]map[string]any{"401": {"run_id": 401, "run_attempt": "1"}},
		}}
		batch, err := projectDashboardEvidence(evidence, now.Add(-time.Hour), now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hydrateDashboardEvidence(t.Context(), evidence, batch); err == nil {
			t.Fatal("single run exceeding 32 MiB artifacts was accepted")
		}
	})

	t.Run("single-run-envelopes-over-32mib-rejected", func(t *testing.T) {
		at := now.Add(-time.Minute).Format(time.RFC3339Nano)
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api", Workflows: workflows,
			Runs:     []map[string]any{{"databaseId": 402, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "createdAt": at, "updatedAt": at}},
			Enriched: map[string]map[string]any{"402": {"run_id": 402, "run_attempt": "1", "unused_metadata": strings.Repeat("x", (32<<20)+1024)}},
		}}
		batch, err := projectDashboardEvidence(evidence, now.Add(-time.Hour), now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hydrateDashboardEvidence(t.Context(), evidence, batch); err == nil {
			t.Fatal("single run exceeding 32 MiB JSONL envelopes was accepted")
		}
	})
}

func TestDashboardRetainsInWindowCachedRunsBeyondCount(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second)
	cache := t.TempDir()
	shard := filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl")
	var lines []string
	// 5 cached in-window runs (beyond --count 2) plus 1 out-of-window run.
	for i := 1; i <= 5; i++ {
		at := now.Add(-time.Duration(i) * time.Hour).Format(time.RFC3339Nano)
		lines = append(lines, fmt.Sprintf(
			`{"schema_version":5,"kind":"run","run":{"run_id":%d,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed","conclusion":"success","aic":%d}}`,
			500+i, at, at, i,
		))
	}
	expiredAt := now.Add(-dashboardMaximumDuration - 2*time.Hour).Format(time.RFC3339Nano)
	lines = append(lines, fmt.Sprintf(
		`{"schema_version":5,"kind":"run","run":{"run_id":599,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed","conclusion":"success","aic":99}}`,
		expiredAt, expiredAt,
	))
	writeTestFile(t, shard, strings.Join(lines, "\n")+"\n")

	logs := func(context.Context, dashboardLogRequest) error { return nil }
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache,
		dashboardOptions{window: dashboardMaximumDuration, count: 2}, dashboardTestGH(t, now), logs); err != nil {
		t.Fatal(err)
	}
	rows := readDashboardPublishedCollection(t, cache, "runs")
	got := map[string]bool{}
	for _, row := range rows {
		got[nativeScalar(row["githubRunId"])] = true
	}
	// Run 123 from dashboardTestGH + all 5 in-window cached runs (501..505), excluding expired 599.
	for _, want := range []string{"123", "501", "502", "503", "504", "505"} {
		if !got[want] {
			t.Fatalf("in-window run %s was dropped under --count 2: got %v", want, got)
		}
	}
	if got["599"] {
		t.Fatalf("out-of-window run 599 should not be retained: got %v", got)
	}
}

func TestDashboardBusySevenDayWindowPublishesAndOverBudgetPreservesSnapshot(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second)
	cache := t.TempDir()
	shard := filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl")
	// 250 cached runs spanning 7 days (> --count 50) across forced chunks.
	var lines []string
	for i := 1; i <= 250; i++ {
		at := now.Add(-time.Duration(i) * 35 * time.Minute).Format(time.RFC3339Nano)
		lines = append(lines, fmt.Sprintf(
			`{"schema_version":5,"kind":"run","run":{"run_id":%d,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed","conclusion":"success","aic":%d}}`,
			1000+i, at, at, i%7+1,
		))
	}
	writeTestFile(t, shard, strings.Join(lines, "\n")+"\n")

	origJSONL, origArtifacts := dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes
	dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes = 32<<10, 32<<10
	t.Cleanup(func() {
		dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes = origJSONL, origArtifacts
	})

	logs := func(context.Context, dashboardLogRequest) error { return nil }
	options := dashboardOptions{window: dashboardMaximumWindow, count: 50}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs); err != nil {
		t.Fatalf("busy 7-day window collection failed: %v", err)
	}
	beforeRows := readDashboardPublishedCollection(t, cache, "runs")
	// 250 cached runs + run 123 from dashboardTestGH.
	if len(beforeRows) != 251 {
		t.Fatalf("expected 251 published runs across 7-day window, got %d", len(beforeRows))
	}

	// Add an over-budget artifact on disk for one retained run; collection must
	// fail explicitly and preserve the previously committed 251-run snapshot.
	oversized := filepath.Join(cache, "logs", dashboardCoordinate("octo/api"), "run-1001", "usage", "aw_session.jsonl")
	if err := os.MkdirAll(filepath.Dir(oversized), 0o700); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(oversized)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate((16 << 20) + 1); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs); err == nil {
		t.Fatal("over-budget hydration succeeded instead of failing closed")
	}
	afterRows := readDashboardPublishedCollection(t, cache, "runs")
	if len(afterRows) != len(beforeRows) {
		t.Fatalf("over-budget failure altered committed snapshot: before=%d after=%d", len(beforeRows), len(afterRows))
	}
}
