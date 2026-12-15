package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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

func dashboardRepeatedAssignmentLogs(now time.Time) dashboardLogsCollector {
	return func(ctx context.Context, request dashboardLogRequest) error {
		// Like gh-aw runs 49419282606 and 49430918300, only the comments have numeric fields.
		outputs := []map[string]any{
			{"type": "add_comment", "number": 7, "url": "https://github.com/octo/api/issues/7#issuecomment-1"},
			{"type": "assign_to_agent"},
			{"type": "add_comment", "number": 8, "url": "https://github.com/octo/api/issues/8#issuecomment-2"},
			{"type": "assign_to_agent"},
		}
		run := map[string]any{
			"repository": request.Repository, "run_id": 123, "run_attempt": "1",
			"workflow_path": ".github/workflows/agent.lock.yml", "safe_outputs": outputs,
		}
		cache := dashboardCachedLogs{Enriched: map[string]map[string]any{"123": run}}
		for i, item := range outputs {
			item["status"] = "success"
			item["timestamp"] = now.Add(time.Duration(i-4) * time.Second).Format(time.RFC3339Nano)
			flat := maps.Clone(item)
			flat["run_id"] = 123
			cache.SafeOutputs = append(cache.SafeOutputs, flat)
		}
		if err := writeDashboardLogCache(request.Cache, request.Repository, cache); err != nil {
			return err
		}
		return streamDashboardLogs(ctx, request, nil, func(_ context.Context, _ []string, output io.Writer) error {
			if err := json.NewEncoder(output).Encode(map[string]any{"type": "run", "run": run}); err != nil {
				return err
			}
			return finishDashboardLogStream(output)
		})
	}
}

func TestDashboardStreamedRepeatedAssignments(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second).Truncate(time.Millisecond)
	cache := t.TempDir()
	var streamed []map[string]any
	options := dashboardOptions{window: dashboardMaximumDuration, count: 2, onRunBundles: func() error {
		var err error
		streamed, err = readDashboardCachedCollection(t.Context(), cache, "outputLifecycles")
		return err
	}}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), dashboardRepeatedAssignmentLogs(now)); err != nil {
		t.Fatal(err)
	}
	final := readDashboardPublishedCollection(t, cache, "outputLifecycles")
	if !reflect.DeepEqual(streamed, final) {
		t.Fatalf("lifecycle drift: streamed=%d final=%d\n%v\n%v", len(streamed), len(final), streamed, final)
	}
	assertDashboardRepeatedAssignments(t, final, now)
}

func assertDashboardRepeatedAssignments(t *testing.T, rows []map[string]any, now time.Time) {
	t.Helper()
	times := map[string]bool{}
	for _, row := range rows {
		if row["safeOutputType"] == "assign_to_agent" && row["adoptionAt"] == row["deliveredAt"] {
			times[nativeText(row["adoptionAt"])] = true
		}
	}
	if len(rows) != 4 || len(times) != 2 {
		t.Fatalf("expected two comments and two distinct assignments, got %v", rows)
	}
	for _, offset := range []time.Duration{-3 * time.Second, -time.Second} {
		if !times[now.Add(offset).Format("2006-01-02T15:04:05.000Z")] {
			t.Fatalf("assignment lost its own delivery time: %v", times)
		}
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
		if err := os.WriteFile(filepath.Join(root, "aw_info.json"),
			[]byte(`{"repository":"octo/api","run_id":123,"run_attempt":1}`), 0o600); err != nil {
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
			usage := filepath.Join(root, "run-123", "usage")
			if err := os.MkdirAll(usage, 0o700); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(usage, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
			target := filepath.Join(usage, "aw_session.jsonl")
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
			if _, _, err := readDashboardUsageArtifacts(t.Context(), []string{root}, "octo/api", "123", 1, &total); err == nil {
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
				if err := os.WriteFile(filepath.Join(usageDir, "aw_info.json"),
					[]byte(`{"repository":"octo/api","run_id":123,"run_attempt":1}`), 0o600); err != nil {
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
			if err := os.WriteFile(filepath.Join(usageDir, "aw_info.json"),
				[]byte(fmt.Sprintf(`{"repository":"octo/api","run_id":%d,"run_attempt":1}`, id)), 0o600); err != nil {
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
		gradersDir := filepath.Join(runDir, "graders")
		if err := os.MkdirAll(gradersDir, 0o700); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(runDir, "aw_info.json"), `{"repository":"octo/api","run_id":401,"run_attempt":1}`)
		writeTestFile(t, filepath.Join(runDir, "aw_session.jsonl"), `{"type":"session.format","data":{"version":1}}`+"\n")
		// 3 files x 12 MiB = 36 MiB in one run (each file <= 16 MiB, combined > 32 MiB per-run bound).
		payload := []byte(strings.Repeat(" ", 12<<20))
		for _, target := range []string{
			filepath.Join(runDir, "evals.jsonl"),
			filepath.Join(gradersDir, "grader_results.json"),
			filepath.Join(gradersDir, "grader_manifest.json"),
		} {
			if err := os.WriteFile(target, payload, 0o600); err != nil {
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
	writeTestFile(t, filepath.Join(filepath.Dir(oversized), "aw_info.json"), `{"repository":"octo/api","run_id":1001,"run_attempt":1}`)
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

func TestDashboardDisjointBatchesAndNarrowRefreshPreserveInWindowCache(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	baseGH := dashboardTestGH(t, now)
	makeGH := func(runID int, created time.Time) ghExecutor {
		return func(ctx context.Context, args ...string) (string, string, error) {
			if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
				content, err := json.Marshal([]map[string]any{{
					"databaseId": runID, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "success",
					"createdAt": created.Format(time.RFC3339), "updatedAt": created.Add(time.Minute).Format(time.RFC3339),
				}})
				return string(content), "", err
			}
			return baseGH(ctx, args...)
		}
	}
	// Each logs invocation writes ONLY its own run into the disposable request.Cache
	// (mirroring gh aw logs date-filtering its invocation cache).
	logs := func(_ context.Context, request dashboardLogRequest) error {
		runID := int(request.BeforeRunID - 1)
		usageDir := filepath.Join(request.Directory, fmt.Sprintf("run-%d", runID), "usage")
		if err := os.MkdirAll(usageDir, 0o700); err != nil {
			return err
		}
		writeTestFile(t, filepath.Join(usageDir, "aw_info.json"),
			fmt.Sprintf(`{"repository":"octo/api","run_id":%d,"run_attempt":1}`, runID))
		writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"),
			`{"type":"session.format","timestamp":"2026-12-10T09:00:00Z","data":{"version":1}}`+"\n"+
				fmt.Sprintf(`{"type":"firewall.token_usage","timestamp":"2026-12-10T09:00:01Z","data":{"model":"gpt-5","aic":%d,"usage":{"inputTokens":100}},"provenance":{"component":"firewall","phase":"agent"}}`+"\n", runID%10))
		line := fmt.Sprintf(
			`{"schema_version":8,"kind":"run","run":{"run_id":%d,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed","conclusion":"success"}}`+"\n",
			runID, request.StartDate, request.EndDate,
		)
		return os.WriteFile(request.Cache, []byte(line), 0o600)
	}

	options := dashboardOptions{window: dashboardMaximumWindow, count: 10}
	for _, batch := range []struct {
		id  int
		age time.Duration
	}{
		{701, 48 * time.Hour},
		{702, 24 * time.Hour},
		{703, 5 * time.Minute},
	} {
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, makeGH(batch.id, now.Add(-batch.age)), logs); err != nil {
			t.Fatalf("batch %d failed: %v", batch.id, err)
		}
	}
	runs := readDashboardPublishedCollection(t, cache, "runs")
	got := map[string]any{}
	for _, run := range runs {
		got[nativeScalar(run["githubRunId"])] = run["aicTotal"]
	}
	for _, want := range []struct {
		id  string
		aic float64
	}{{"701", 1}, {"702", 2}, {"703", 3}} {
		if got[want.id] != want.aic {
			t.Fatalf("earlier in-window run %s lost or missing session AIC after narrow refresh: got=%v", want.id, got)
		}
	}
}

func TestDashboardVersionedStorageIsolatesLegacyCaches(t *testing.T) {
	legacyRoot := t.TempDir()
	// Neither the all-artifact cache nor a usage-v1 snapshot rejected by PostgreSQL is safe to replay.
	legacy := []string{legacyRoot, filepath.Join(legacyRoot, "usage-v1")}
	const legacyLog = "legacy invalid jsonl\n"
	for _, dir := range legacy {
		writeTestFile(t, filepath.Join(dir, "inventory-sources.json"), `{"legacy":true}`)
		writeTestFile(t, filepath.Join(dir, "octo%2Fapi.jsonl"), legacyLog)
	}

	options := &dashboardOptions{repositories: []string{"octo/api"}, cache: legacyRoot, window: dashboardMaximumWindow, count: 10}
	repos, resolvedCache, err := resolveDashboardOptions(dashboardCommand("test", nil, nil), options, nil)
	if err != nil {
		t.Fatalf("resolveDashboardOptions failed on upgraded --cache-dir: %v", err)
	}
	if slices.Contains(legacy, resolvedCache) || resolvedCache != filepath.Join(legacyRoot, dashboardStorageVersion) {
		t.Fatalf("expected versioned cache under %q, got %q", legacyRoot, resolvedCache)
	}
	for _, key := range []string{"octo/api", "usage-v1\x00octo/api"} {
		digest := sha256.Sum256([]byte(key))
		if dashboardPostgresNamespace(repos) == fmt.Sprintf("dashboard-%x", digest[:12]) {
			t.Fatalf("upgraded PostgreSQL namespace collided with legacy scope %q", key)
		}
	}

	now := time.Now().UTC().Add(-time.Second)
	if _, err := collectDashboard(t.Context(), repos, resolvedCache, *options, dashboardTestGH(t, now), dashboardTestLogs(t)); err != nil {
		t.Fatalf("upgraded versioned cache collection failed: %v", err)
	}
	for _, dir := range legacy {
		if got, err := os.ReadFile(filepath.Join(dir, "inventory-sources.json")); err != nil || string(got) != `{"legacy":true}` {
			t.Fatalf("upgraded collection modified %s: %q %v", dir, got, err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, "octo%2Fapi.jsonl")); err != nil || string(got) != legacyLog {
			t.Fatalf("upgraded collection modified cached JSONL in %s: %q %v", dir, got, err)
		}
	}
}

func TestDashboardReadOnlyOperatorLogsIgnoresNonUsageAndCustomGraders(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	operatorLogs := t.TempDir()
	runDir := filepath.Join(operatorLogs, "run-123")
	usageDir := filepath.Join(runDir, "usage")
	usageGradersDir := filepath.Join(usageDir, "graders")
	standaloneGradersDir := filepath.Join(runDir, "graders")
	firewallDir := filepath.Join(runDir, "sandbox", "firewall", "logs")
	for _, dir := range []string{usageGradersDir, standaloneGradersDir, firewallDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, filepath.Join(usageDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
	writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"),
		`{"type":"session.format","timestamp":"2026-12-10T09:00:00Z","data":{"version":1}}`+"\n"+
			`{"type":"firewall.model_routing","timestamp":"2026-12-10T09:00:01Z","data":{"stage":"selection","selectedModel":"gpt-5-mini","selectedEffort":"medium"},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
	writeTestFile(t, filepath.Join(usageGradersDir, "grader_results.json"),
		`{"version":1,"results":[{"id":"builtin-check","name":"Built-in Check","status":"passed","value":1,"timestamp":"2026-12-10T09:00:02Z"}]}`)
	// Standalone custom grader outside usage/ plus legacy non-usage files.
	writeTestFile(t, filepath.Join(standaloneGradersDir, "grader_results.json"),
		`{"version":1,"results":[{"id":"custom-external","name":"Custom External","status":"passed","value":99,"timestamp":"2026-12-10T09:00:03Z"}]}`)
	writeTestFile(t, filepath.Join(runDir, "gateway.jsonl"), `{"serverName":"legacy-gw","toolName":"must-ignore"}`+"\n")
	writeTestFile(t, filepath.Join(firewallDir, "audit.jsonl"), `{"host":"legacy.example.com","decision":"allowed"}`+"\n")

	beforeFiles := snapshotDirFiles(t, operatorLogs)
	cache := t.TempDir()
	options := dashboardOptions{window: dashboardMaximumDuration, count: 2, logs: operatorLogs}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), dashboardTestLogs(t)); err != nil {
		t.Fatalf("collection with read-only --logs-dir failed: %v", err)
	}
	afterFiles := snapshotDirFiles(t, operatorLogs)
	if !reflect.DeepEqual(beforeFiles, afterFiles) {
		t.Fatalf("operator --logs-dir was modified: before=%v after=%v", beforeFiles, afterFiles)
	}

	graderIDs := map[string]bool{}
	for _, g := range readDashboardPublishedCollection(t, cache, "graders") {
		graderIDs[nativeText(g["sourceGraderId"])] = true
	}
	if !graderIDs["builtin-check"] {
		t.Fatalf("built-in grader inside usage/ was not retained: %v", graderIDs)
	}
	if graderIDs["custom-external"] {
		t.Fatalf("standalone custom grader outside usage/ leaked into compact hydration: %v", graderIDs)
	}
	if domains := readDashboardPublishedCollection(t, cache, "domains"); len(domains) != 0 {
		t.Fatalf("legacy firewall/audit.jsonl leaked into compact hydration: %+v", domains)
	}
	if tools := readDashboardPublishedCollection(t, cache, "tools"); len(tools) != 0 {
		t.Fatalf("legacy gateway.jsonl leaked into compact hydration: %+v", tools)
	}
}

func TestDashboardRetainsMultiWorkflowUsage(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second)
	at := now.Format(time.RFC3339)
	cache := t.TempDir()
	writeTestFile(t, filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl"),
		fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"run_id":123,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed"}}`+"\n", at, at))
	base := dashboardTestGH(t, now)
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		switch args[0] {
		case "workflow":
			return `[{"id":42,"name":"Agent","path":".github/workflows/agent.lock.yml","state":"active"},
				{"id":43,"name":"Review","path":".github/workflows/review.lock.yml","state":"active"}]`, "", nil
		case "run":
			return fmt.Sprintf(`[{"databaseId":123,"workflowDatabaseId":42,"attempt":1,"createdAt":%[1]q,"updatedAt":%[1]q,"status":"completed","conclusion":"success"},
				{"databaseId":124,"workflowDatabaseId":43,"attempt":2,"createdAt":%[1]q,"updatedAt":%[1]q,"status":"completed","conclusion":"success"}]`, at), "", nil
		}
		return base(ctx, args...)
	}
	selections := func() map[string]string {
		models := map[string]string{}
		var gaps, audited []string
		for _, audit := range readDashboardPublishedCollection(t, cache, "audits") {
			id := nativeText(audit["runId"])
			if audit["routingStage"] == "selection" {
				models[id] = nativeText(audit["routingSelectedModel"])
			}
			switch audit["code"] {
			case "unsupported-audit-engine":
				gaps = append(gaps, id)
			case "workflow_succeeded":
				audited = append(audited, id)
			}
		}
		if !slices.Equal(gaps, []string{"github:run:octo/api:123"}) || !slices.Equal(audited, []string{"github:run:octo/api:124"}) {
			t.Errorf("expected an Aider gap and a Copilot audit, got gaps %v, audited %v", gaps, audited)
		}
		return models
	}
	writeUsage := func(dir, id string, attempt int, model string) {
		writeTestFile(t, filepath.Join(dir, "aw_info.json"), fmt.Sprintf(`{"repository":"octo/api","run_id":%s,"run_attempt":%d}`, id, attempt))
		writeTestFile(t, filepath.Join(dir, "aw_session.jsonl"),
			`{"type":"session.format","data":{"version":1}}`+"\n"+
				fmt.Sprintf(`{"type":"firewall.model_routing","timestamp":%q,"data":{"stage":"selection","selectedModel":%q},"provenance":{"component":"firewall","phase":"agent"}}`+"\n", at, model))
	}
	want := map[string]string{"github:run:octo/api:123": "gpt-5-mini"}
	var slice string
	logs := func(ctx context.Context, req dashboardLogRequest) error {
		if slice != "" || len(req.WorkflowIDs) != 2 {
			t.Fatalf("expected one batched download, got workflows %v", req.WorkflowIDs)
		}
		slice = req.Directory
		repo := filepath.Join(slice, "repo-github.com-octo-api")
		writeUsage(filepath.Join(repo, "workflow-Agent", "run-123", "usage"), "123", 1, "gpt-5-mini")
		review := filepath.Join(repo, "workflow-Review", "run-124")
		writeUsage(filepath.Join(review, "usage"), "124", 1, "stale")
		writeUsage(filepath.Join(review, "worker-usage"), "124", 2, "gpt-4.1")
		if err := req.OnRuns(ctx, []map[string]any{
			{"run_id": 123, "run_attempt": "1", "repository": "octo/api", "workflow_path": req.WorkflowPaths["42"], "status": "completed", "engine_id": "aider"},
			{"run_id": 124, "run_attempt": "2", "repository": "octo/api", "workflow_path": req.WorkflowPaths["43"], "status": "completed", "engine_id": "copilot"},
		}); err != nil {
			return err
		}
		want["github:run:octo/api:124"] = "gpt-4.1"
		if got := selections(); !maps.Equal(got, want) {
			t.Errorf("streamed selections = %v, want %v", got, want)
		}
		// A reusable workflow finishes before the caller's own session arrives.
		writeUsage(filepath.Join(review, "usage"), "124", 2, "gpt-5")
		return nil
	}
	options := dashboardOptions{window: dashboardMaximumWindow, count: 2}
	for pass := 1; pass <= 2; pass++ {
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, logs); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(slice); slice == "" || !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected download and staging cleanup, got %q: %v", slice, err)
		}
		want["github:run:octo/api:124"] = "gpt-5"
		if got := selections(); !maps.Equal(got, want) {
			t.Fatalf("pass %d selections = %v, want %v", pass, got, want)
		}
		if backlog, err := readDashboardArtifactBacklog(cache, "octo/api"); err != nil || len(backlog) != 0 {
			t.Fatalf("verified attempts still pending: %v %v", backlog, err)
		}
	}
}

func TestDashboardStagingIgnoresUnrelatedAndLinkedTrees(t *testing.T) {
	staging, outside, managed := t.TempDir(), t.TempDir(), t.TempDir()
	writeVerifiedDashboardUsageFixture(t, filepath.Join(staging, "run-999", "agent", "repo-other", "workflow-other"), "octo/api", "123", 1)
	writeVerifiedDashboardUsageFixture(t, filepath.Join(outside, "workflow-agent"), "octo/api", "123", 1)
	if err := os.Symlink(outside, filepath.Join(staging, "repo-linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	staged, err := indexDashboardStaging(t.Context(), staging)
	if err != nil {
		t.Fatal(err)
	}
	if rank, err := promoteDashboardUsageArtifacts(t.Context(), staging, managed, "octo/api", "123", 1, staged); err != nil || rank != 0 {
		t.Fatalf("unrelated or linked session considered for promotion: rank=%d err=%v", rank, err)
	}
}

func TestDashboardExactAttemptVerificationAndCleanStagingRecovery(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	managedDir := filepath.Join(cache, "logs", dashboardCoordinate("octo/api"))
	// Pre-seed a stale attempt-1 usage artifact for run 123 and an earlier retained run 501.
	staleDir := filepath.Join(managedDir, "run-123", "usage")
	if err := os.MkdirAll(staleDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(staleDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
	writeTestFile(t, filepath.Join(staleDir, "aw_session.jsonl"),
		`{"type":"session.format","timestamp":"2026-12-10T08:00:00Z","data":{"version":1}}`+"\n"+
			`{"type":"firewall.token_usage","timestamp":"2026-12-10T08:00:01Z","data":{"model":"gpt-5","aic":99.0,"usage":{"inputTokens":999}},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
	// Pre-seed shard with earlier run 501 and a summary-only entry for run 123 attempt 2.
	shard := filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl")
	writeTestFile(t, shard, strings.Join([]string{
		fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"run_id":501,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed","conclusion":"success","aic":4.0,"aic_coverage":"available"}}`,
			now.Add(-2*time.Hour).Format(time.RFC3339Nano), now.Add(-2*time.Hour).Format(time.RFC3339Nano)),
		fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"run_id":123,"run_attempt":"2","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed","conclusion":"success"}}`,
			now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano)),
	}, "\n")+"\n")

	baseGH := dashboardTestGH(t, now)
	attempt2GH := func(ctx context.Context, args ...string) (string, string, error) {
		if strings.HasPrefix(args[len(args)-1], "repos/octo/api/actions/runs/123/artifacts?") {
			return `{"total_count":1,"artifacts":[{"name":"usage","expired":false}]}`, "", nil
		}
		if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
			content, err := json.Marshal([]map[string]any{{
				"databaseId": 123, "workflowDatabaseId": 42, "attempt": 2,
				"status": "completed", "conclusion": "success",
				"createdAt": now.Format(time.RFC3339), "updatedAt": now.Format(time.RFC3339),
			}})
			return string(content), "", err
		}
		return baseGH(ctx, args...)
	}

	// Pass 1: staging returns ONLY compact fallback aw_info.json (no aw_session.jsonl)
	// before hitting the pass limit. Neither stale attempt-1 session nor fallback metadata may be hydrated.
	fallbackLogs := func(ctx context.Context, request dashboardLogRequest) error {
		if request.Limited != nil {
			*request.Limited = true
		}
		runDir := filepath.Join(request.Directory, "run-123")
		if err := os.MkdirAll(runDir, 0o700); err != nil {
			return err
		}
		writeTestFile(t, filepath.Join(runDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":2}`)
		return request.OnRuns(ctx, []map[string]any{{
			"run_id": 123, "run_attempt": "2", "repository": "octo/api",
			"workflow_path": ".github/workflows/agent.lock.yml",
		}})
	}
	streamedChecked := false
	options := dashboardOptions{
		window: dashboardMaximumWindow, count: 5,
		onPublished: func() error {
			streamedChecked = true
			for _, run := range readDashboardPublishedCollection(t, cache, "runs") {
				if nativeScalar(run["githubRunId"]) == "123" && run["aicTotal"] != nil {
					t.Fatalf("stale attempt-1 session or fallback metadata leaked into streamed run 123: %+v", run)
				}
			}
			return nil
		},
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, attempt2GH, fallbackLogs); err != nil {
		t.Fatalf("pass 1 failed: %v", err)
	}
	if !streamedChecked {
		t.Fatal("expected streaming publication callback to run")
	}
	for _, run := range readDashboardPublishedCollection(t, cache, "runs") {
		if nativeScalar(run["githubRunId"]) == "123" && run["aicTotal"] != nil {
			t.Fatalf("stale attempt-1 session leaked into full snapshot for attempt 2: %+v", run)
		}
	}

	// Confirm the remote artifact exists, then make its retry due without sleeping.
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, attempt2GH, func(context.Context, dashboardLogRequest) error {
		t.Fatal("presence check should back off before retrying downloads")
		return nil
	}); err != nil {
		t.Fatalf("presence check failed: %v", err)
	}
	attempts, err := readDashboardArtifactState(cache, "octo/api", now.Add(-dashboardMaximumWindow))
	if err != nil {
		t.Fatal(err)
	}
	outcome := attempts["123:2"]
	if !dashboardAttemptInBackoff(outcome, time.Now()) {
		t.Fatalf("unverified attempt with present usage should remain retryable: %+v", outcome)
	}
	outcome.NextRetryAt = now.Add(-time.Minute).Format(time.RFC3339Nano)
	attempts["123:2"] = outcome
	if err := writeDashboardArtifactState(cache, "octo/api", attempts, now.Add(-dashboardMaximumWindow)); err != nil {
		t.Fatal(err)
	}

	// Retry through clean staging recovers verified attempt-2 usage, promotes
	// it over stale attempt-1 on disk, and preserves earlier retained run 501.
	recoveryCalls := 0
	recoveryLogs := func(_ context.Context, request dashboardLogRequest) error {
		recoveryCalls++
		if _, err := os.Stat(request.Cache); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("disposable invocation cache must start empty, got stat err=%v", err)
		}
		usageDir := filepath.Join(request.Directory, "run-123", "usage")
		if err := os.MkdirAll(usageDir, 0o700); err != nil {
			return err
		}
		writeTestFile(t, filepath.Join(usageDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":2}`)
		writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"),
			`{"type":"session.format","timestamp":"2026-12-10T10:00:00Z","data":{"version":1}}`+"\n"+
				`{"type":"firewall.token_usage","timestamp":"2026-12-10T10:00:01Z","data":{"model":"gpt-5","aic":3.25,"usage":{"inputTokens":250}},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
		return nil
	}
	options.onPublished = nil
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, attempt2GH, recoveryLogs); err != nil {
		t.Fatalf("pass 2 recovery failed: %v", err)
	}
	if recoveryCalls != 1 {
		t.Fatalf("expected clean-staging retry for unverified attempt 2, got %d calls", recoveryCalls)
	}
	byID := map[string]map[string]any{}
	for _, run := range readDashboardPublishedCollection(t, cache, "runs") {
		byID[nativeScalar(run["githubRunId"])] = run
	}
	if byID["123"] == nil || byID["123"]["aicTotal"] != 3.25 {
		t.Fatalf("recovered attempt-2 usage was not promoted and hydrated: %+v", byID["123"])
	}
	if byID["501"] == nil || byID["501"]["aicTotal"] != 4.0 {
		t.Fatalf("earlier retained cached run 501 was lost during recovery: %+v", byID["501"])
	}

	// Pass 3: verified attempt 2 is now on disk, so logs is not invoked again.
	pass3Logs := func(context.Context, dashboardLogRequest) error {
		t.Fatal("already-verified attempt 2 should not be re-fetched")
		return nil
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, attempt2GH, pass3Logs); err != nil {
		t.Fatalf("pass 3 failed: %v", err)
	}
}

func TestDashboardCallerCalleeUsageSelectsRootDeterministically(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	logs := func(_ context.Context, request dashboardLogRequest) error {
		rootUsage := filepath.Join(request.Directory, "run-123", "usage")
		calleeUsage := filepath.Join(request.Directory, "run-123", "worker-callee-usage")
		for _, dir := range []string{rootUsage, calleeUsage} {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			writeTestFile(t, filepath.Join(dir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
		}
		writeTestFile(t, filepath.Join(rootUsage, "aw_session.jsonl"),
			`{"type":"session.format","timestamp":"2026-12-10T09:00:00Z","data":{"version":1}}`+"\n"+
				`{"type":"firewall.token_usage","timestamp":"2026-12-10T09:00:01Z","data":{"model":"gpt-5","aic":6.5,"usage":{"inputTokens":300}},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
		writeTestFile(t, filepath.Join(calleeUsage, "aw_session.jsonl"),
			`{"type":"session.format","timestamp":"2026-12-10T09:00:00Z","data":{"version":1}}`+"\n"+
				`{"type":"firewall.token_usage","timestamp":"2026-12-10T09:00:01Z","data":{"model":"gpt-5","aic":99.5,"usage":{"inputTokens":999}},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
		return nil
	}
	options := dashboardOptions{window: dashboardMaximumDuration, count: 5}
	for pass := 1; pass <= 2; pass++ {
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs); err != nil {
			t.Fatalf("caller+callee pass %d failed: %v", pass, err)
		}
		runs := readDashboardPublishedCollection(t, cache, "runs")
		if len(runs) != 1 || runs[0]["aicTotal"] != 6.5 {
			t.Fatalf("pass %d did not deterministically select root usage session: %+v", pass, runs)
		}
	}
}

func TestDashboardRejectsRunRootMetadataMismatchAndStagedCalleeShadowing(t *testing.T) {
	t.Run("run-root-metadata-cannot-verify-usage-session", func(t *testing.T) {
		root := t.TempDir()
		runDir := filepath.Join(root, "run-123")
		usageDir := filepath.Join(runDir, "usage")
		if err := os.MkdirAll(usageDir, 0o700); err != nil {
			t.Fatal(err)
		}
		// Attempt-2 aw_info.json at run root (e.g. from info/activation) next to
		// an attempt-1 usage/aw_session.jsonl without its own usage/aw_info.json.
		writeTestFile(t, filepath.Join(runDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":2}`)
		writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"), `{"type":"session.format","data":{"version":1}}`+"\n")
		writeTestFile(t, filepath.Join(runDir, "aw_session.jsonl"), `{"type":"session.format","data":{"version":1}}`+"\n")

		total := 0
		files, verified, err := readDashboardUsageArtifacts(t.Context(), []string{root}, "octo/api", "123", 2, &total)
		if err != nil || verified || len(files) != 0 {
			t.Fatalf("loose run-root metadata verified uncompanion session: verified=%t files=%d err=%v", verified, len(files), err)
		}
	})

	t.Run("staged-callee-does-not-shadow-operator-root-usage", func(t *testing.T) {
		staging := t.TempDir()
		managed := t.TempDir()
		operator := t.TempDir()

		calleeDir := filepath.Join(staging, "run-123", "worker-callee-usage")
		rootDir := filepath.Join(operator, "run-123", "usage")
		for _, dir := range []string{calleeDir, rootDir} {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(dir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
		}
		writeTestFile(t, filepath.Join(calleeDir, "aw_session.jsonl"),
			`{"type":"session.format","data":{"version":1}}`+"\n"+
				`{"type":"firewall.token_usage","data":{"aic":99.0},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
		writeTestFile(t, filepath.Join(rootDir, "aw_session.jsonl"),
			`{"type":"session.format","data":{"version":1}}`+"\n"+
				`{"type":"firewall.token_usage","data":{"aic":4.5},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")

		// Promote callee first: it must retain its prefixed directory name (not root usage/).
		if rank, err := promoteDashboardUsageArtifacts(t.Context(), staging, managed, "octo/api", "123", 1, dashboardStaging{}); err != nil || rank != 1 {
			t.Fatalf("expected prefixed rank 1, got rank=%d err=%v", rank, err)
		}
		if _, err := os.Stat(filepath.Join(managed, "run-123", "usage")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("prefixed callee was promoted as root usage/: %v", err)
		}
		// Reading across [staging, managed, operator] must rank verified root usage/ ahead of prefixed callee.
		total := 0
		files, verified, err := readDashboardUsageArtifacts(t.Context(), []string{staging, managed, operator}, "octo/api", "123", 1, &total)
		if err != nil || !verified || len(files) != 1 || !strings.Contains(files[0].Content, `"aic":4.5`) {
			t.Fatalf("prefixed callee shadowed verified operator root usage: verified=%t files=%+v err=%v", verified, files, err)
		}
		// Promoting root usage from operator into managed supersedes callee, and a later callee cannot overwrite root.
		if rank, err := promoteDashboardUsageArtifacts(t.Context(), operator, managed, "octo/api", "123", 1, nil); err != nil || rank != 2 {
			t.Fatalf("expected root rank 2 promotion, got rank=%d err=%v", rank, err)
		}
		if _, err := promoteDashboardUsageArtifacts(t.Context(), staging, managed, "octo/api", "123", 1, dashboardStaging{}); err != nil {
			t.Fatalf("re-promoting callee failed: %v", err)
		}
		// An equal-rank operator copy (overwriteEqualRank=false) must not replace an existing managed root usage.
		writeTestFile(t, filepath.Join(rootDir, "aw_session.jsonl"),
			`{"type":"session.format","data":{"version":1}}`+"\n"+
				`{"type":"firewall.token_usage","data":{"aic":1.25},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
		if _, err := promoteDashboardUsageArtifacts(t.Context(), operator, managed, "octo/api", "123", 1, nil); err != nil {
			t.Fatalf("equal-rank operator promote check failed: %v", err)
		}
		total = 0
		files, verified, err = readDashboardUsageArtifacts(t.Context(), []string{managed}, "octo/api", "123", 1, &total)
		if err != nil || !verified || len(files) != 1 || !strings.Contains(files[0].Content, `"aic":4.5`) {
			t.Fatalf("later callee or equal-rank operator copy overwrote promoted root usage: verified=%t files=%+v err=%v", verified, files, err)
		}
	})

	t.Run("excluded-legacy-symlink-does-not-block-valid-usage", func(t *testing.T) {
		root := t.TempDir()
		runDir := filepath.Join(root, "run-123")
		usageDir := filepath.Join(runDir, "usage")
		legacyDir := filepath.Join(runDir, "agent")
		for _, dir := range []string{usageDir, legacyDir} {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		writeTestFile(t, filepath.Join(usageDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
		writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"), `{"type":"session.format","data":{"version":1}}`+"\n")
		outside := filepath.Join(t.TempDir(), "outside.txt")
		writeTestFile(t, outside, "x")
		if err := os.Symlink(outside, filepath.Join(legacyDir, "link.txt")); err != nil {
			t.Fatal(err)
		}
		total := 0
		files, verified, err := readDashboardUsageArtifacts(t.Context(), []string{root}, "octo/api", "123", 1, &total)
		if err != nil || !verified || len(files) != 1 {
			t.Fatalf("excluded legacy symlink blocked valid usage hydration: verified=%t files=%d err=%v", verified, len(files), err)
		}
	})

	t.Run("overlapping-cache-and-logs-dir-rejected", func(t *testing.T) {
		shared := t.TempDir()
		options := &dashboardOptions{repositories: []string{"octo/api"}, cache: shared, logs: shared, window: dashboardMaximumWindow, count: 5}
		if _, _, err := resolveDashboardOptions(dashboardCommand("test", nil, nil), options, nil); err == nil {
			t.Fatal("overlapping --cache-dir and --logs-dir was accepted")
		}
	})

	t.Run("implicit-local-logs-overlap-rejected", func(t *testing.T) {
		workspace := t.TempDir()
		t.Chdir(workspace)
		localLogs := filepath.Join(workspace, ".github", "aw", "logs")
		if err := os.MkdirAll(localLogs, 0o700); err != nil {
			t.Fatal(err)
		}
		gh := dashboardTestGH(t, time.Now().UTC())
		options := &dashboardOptions{repositories: []string{"octo/api"}, cache: localLogs, window: dashboardMaximumWindow, count: 5}
		if _, _, err := resolveDashboardOptions(dashboardCommand("test", nil, nil), options, gh); err == nil {
			t.Fatal("overlapping implicit .github/aw/logs and --cache-dir was accepted")
		}
	})

	t.Run("experiment-assignments-path-admitted", func(t *testing.T) {
		root := t.TempDir()
		usageDir := filepath.Join(root, "run-123", "usage")
		if err := os.MkdirAll(filepath.Join(usageDir, "experiment"), 0o700); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(usageDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
		writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"), `{"type":"session.format","data":{"version":1}}`+"\n")
		writeTestFile(t, filepath.Join(usageDir, "experiment", "assignments.json"), `{"assignments":[]}`)
		total := 0
		files, verified, err := readDashboardUsageArtifacts(t.Context(), []string{root}, "octo/api", "123", 1, &total)
		if err != nil || !verified {
			t.Fatalf("usage hydration failed: verified=%t err=%v", verified, err)
		}
		foundAssignments := false
		for _, f := range files {
			if f.Path == "run-123/usage/experiment/assignments.json" {
				foundAssignments = true
				break
			}
		}
		if !foundAssignments {
			t.Fatalf("usage/experiment/assignments.json was dropped: files=%+v", files)
		}
	})

	t.Run("cache-writer-enforces-limits-and-roundtrips-runs", func(t *testing.T) {
		dir := t.TempDir()
		shard := filepath.Join(dir, "octo%2Fapi.jsonl")
		original := `{"schema_version":8,"kind":"run","run":{"run_id":1,"run_attempt":"1","repository":"octo/api"}}` + "\n"
		writeTestFile(t, shard, original)
		oversized := dashboardCachedLogs{
			Enriched:    map[string]map[string]any{"1": {"run_id": 1, "run_attempt": "1", "repository": "octo/api"}},
			SafeOutputs: make([]map[string]any, dashboardRetainedRunBudget+1),
		}
		if err := writeDashboardLogCache(shard, "octo/api", oversized); err == nil {
			t.Fatal("oversized merged cache was written past reader safe-output budget")
		}
		// 1 MiB of literal '<' expands to ~6 MiB after JSON HTML escaping, exceeding the 4 MiB line budget.
		escapedLine := dashboardCachedLogs{
			Enriched: map[string]map[string]any{
				"1": {"run_id": 1, "run_attempt": "1", "repository": "octo/api", "note": strings.Repeat("<", 1<<20)},
			},
		}
		if err := writeDashboardLogCache(shard, "octo/api", escapedLine); err == nil {
			t.Fatal("envelope exceeding 4 MiB reader line limit was written")
		}
		got, err := os.ReadFile(shard)
		if err != nil || string(got) != original {
			t.Fatalf("failed cache write corrupted prior shard: %q %v", got, err)
		}

		// Valid write round-trips workflow_runs listings alongside enriched records.
		withRuns := dashboardCachedLogs{
			Enriched: map[string]map[string]any{
				"123": {"run_id": 123, "run_attempt": "1", "repository": "octo/api", "workflow_path": ".github/workflows/agent.lock.yml", "created_at": "2026-12-10T00:00:00Z"},
			},
			Runs: map[string]map[string]any{
				"123": {"databaseId": 123, "attempt": 2, "status": "completed", "updatedAt": "2026-12-10T02:00:00Z", "createdAt": "2026-12-10T00:00:00Z"},
			},
		}
		if err := writeDashboardLogCache(shard, "octo/api", withRuns); err != nil {
			t.Fatalf("writeDashboardLogCache with workflow_runs failed: %v", err)
		}
		roundTrip, err := readDashboardLogCache(shard, "octo/api")
		if err != nil {
			t.Fatalf("readDashboardLogCache failed: %v", err)
		}
		if nativeScalar(roundTrip.Runs["123"]["attempt"]) != "2" {
			t.Fatalf("round-tripped workflow_runs lost attempt 2: %v", roundTrip.Runs["123"])
		}
	})

	t.Run("no-usage-run-does-not-starve-older-backlog-under-count-one", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
		cache := t.TempDir()
		baseGH := dashboardTestGH(t, now)
		gh := func(ctx context.Context, args ...string) (string, string, error) {
			if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
				content, err := json.Marshal([]map[string]any{
					{
						"databaseId": 200, "workflowDatabaseId": 42, "attempt": 1,
						"status": "completed", "conclusion": "cancelled",
						"createdAt": now.Format(time.RFC3339), "updatedAt": now.Format(time.RFC3339),
					},
					{
						"databaseId": 100, "workflowDatabaseId": 42, "attempt": 1,
						"status": "completed", "conclusion": "success",
						"createdAt": now.Add(-time.Minute).Format(time.RFC3339), "updatedAt": now.Add(-time.Minute).Format(time.RFC3339),
					},
				})
				return string(content), "", err
			}
			return baseGH(ctx, args...)
		}
		var requested [][]int64
		logs := func(ctx context.Context, req dashboardLogRequest) error {
			requested = append(requested, []int64{req.AfterRunID, req.BeforeRunID})
			var lines []string
			if req.AfterRunID < 200 && 200 < req.BeforeRunID {
				lines = append(lines, fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"run_id":200,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed"}}`, now.Format(time.RFC3339), now.Format(time.RFC3339)))
			}
			if req.AfterRunID < 100 && 100 < req.BeforeRunID {
				usageDir := filepath.Join(req.Directory, "run-100", "usage")
				if err := os.MkdirAll(usageDir, 0o700); err != nil {
					return err
				}
				writeTestFile(t, filepath.Join(usageDir, "aw_info.json"), `{"repository":"octo/api","run_id":100,"run_attempt":1}`)
				writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"), `{"type":"session.format","data":{"version":1}}`+"\n")
				lines = append(lines, fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"run_id":100,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed"}}`, now.Add(-time.Minute).Format(time.RFC3339), now.Add(-time.Minute).Format(time.RFC3339)))
			}
			writeTestFile(t, req.Cache, strings.Join(lines, "\n")+"\n")
			return nil
		}
		options := dashboardOptions{window: dashboardMaximumWindow, count: 1}
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, logs); err != nil {
			t.Fatalf("pass 1 failed: %v", err)
		}
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, logs); err != nil {
			t.Fatalf("pass 2 failed: %v", err)
		}
		if len(requested) != 2 || requested[1][0] >= 100 || 100 >= requested[1][1] {
			t.Fatalf("pass 2 starved older untouched run 100: spans=%v", requested)
		}
		ok, _, err := hasVerifiedDashboardUsage(t.Context(), []string{filepath.Join(cache, "logs", dashboardCoordinate("octo/api"))}, "octo/api", "100", 1)
		if err != nil || !ok {
			t.Fatalf("older untouched run 100 was not hydrated on pass 2: ok=%t err=%v", ok, err)
		}
	})
}

func TestDashboardRollingCachePrunesExpiredRunsAndCapturesReadOnlyArchive(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	operatorLogs := t.TempDir()

	// Seed read-only operator logs with verified usage for completed run 123.
	opUsage := filepath.Join(operatorLogs, "run-123", "usage")
	if err := os.MkdirAll(opUsage, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(opUsage, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
	writeTestFile(t, filepath.Join(opUsage, "aw_session.jsonl"), `{"type":"session.format","data":{"version":1}}`+"\n")

	// Seed shard with one expired run (999) + its safe_output_item and one expired managed dir.
	expiredAt := now.Add(-dashboardMaximumWindow - 48*time.Hour).Format(time.RFC3339Nano)
	shard := filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl")
	writeTestFile(t, shard, strings.Join([]string{
		fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"run_id":999,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":%q,"updated_at":%q,"status":"completed"}}`, expiredAt, expiredAt),
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":999,"type":"add_labels","status":"success"}}`,
	}, "\n")+"\n")
	expiredDir := filepath.Join(cache, "logs", dashboardCoordinate("octo/api"), "run-999", "usage")
	if err := os.MkdirAll(expiredDir, 0o700); err != nil {
		t.Fatal(err)
	}
	oldTime := now.Add(-dashboardMaximumWindow - 48*time.Hour)
	if err := os.Chtimes(filepath.Dir(expiredDir), oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	baseGH := dashboardTestGH(t, now)
	completedGH := func(ctx context.Context, args ...string) (string, string, error) {
		if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
			content, err := json.Marshal([]map[string]any{{
				"databaseId": 123, "workflowDatabaseId": 42, "attempt": 1,
				"status": "completed", "conclusion": "success",
				"createdAt": now.Format(time.RFC3339), "updatedAt": now.Format(time.RFC3339),
			}})
			return string(content), "", err
		}
		return baseGH(ctx, args...)
	}

	archiveFrames := filepath.Join(cache, "session-archive", "frames")
	archive := &dashboardSessionArchive{
		frames: archiveFrames, window: dashboardMaximumWindow, logs: map[string]string{}, diagnostics: io.Discard,
	}
	options := dashboardOptions{
		window:               dashboardMaximumWindow,
		count:                5,
		logs:                 operatorLogs,
		onSessionArchiveRuns: archive.recordRuns,
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, completedGH, func(context.Context, dashboardLogRequest) error { return nil }); err != nil {
		t.Fatalf("collectDashboard failed: %v", err)
	}

	// Expired run 999 and its safe output must be pruned from shard and managed logs.
	afterCache, err := readDashboardLogCache(shard, "octo/api")
	if err != nil {
		t.Fatal(err)
	}
	if afterCache.Enriched["999"] != nil || len(afterCache.SafeOutputs) != 0 {
		t.Fatalf("expired run survived rolling cache merge: enriched=%v safeOutputs=%v", afterCache.Enriched, afterCache.SafeOutputs)
	}
	if _, err := os.Stat(filepath.Dir(expiredDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expired managed run directory was not pruned: %v", err)
	}

	// Session archive must have emitted a capture frame for completed run 123 sourced from read-only --logs-dir.
	framePath := filepath.Join(archiveFrames, dashboardCoordinate("octo/api"), "run-123-1.jsonl")
	if _, err := os.Stat(framePath); err != nil {
		t.Fatalf("session archive omitted completed run sourced from read-only --logs-dir: %v", err)
	}
}

func snapshotDirFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(name string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(content)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
