package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/internal/dashboardquery"
)

func nativeTestSnapshot(t *testing.T, collections map[string][]map[string]any) string {
	t.Helper()
	endpoint := os.Getenv("POSTGRES_URL")
	if endpoint == "" {
		t.Skip("POSTGRES_URL is required for native PostgreSQL query tests")
	}
	executable := os.Getenv("CAO_DASHBOARD_EXECUTABLE")
	if executable == "" {
		executable, _ = filepath.Abs("../../.tmp/cao-dashboard")
		if _, err := os.Stat(executable); err != nil {
			t.Skip("build .tmp/cao-dashboard to run native PostgreSQL query tests")
		}
		t.Setenv("CAO_DASHBOARD_EXECUTABLE", executable)
	}
	schema := "native_" + strings.ToLower(rand.Text())
	command := exec.CommandContext(t.Context(), "psql", "-X", "--dbname", endpoint, "-v", "ON_ERROR_STOP=1",
		"-c", "CREATE SCHEMA "+schema)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("create isolated PostgreSQL schema: %v\n%s", err, output)
	}
	t.Cleanup(func() {
		command := exec.CommandContext(context.WithoutCancel(t.Context()), "psql", "-X", "--dbname", endpoint,
			"-v", "ON_ERROR_STOP=1", "-c", "DROP SCHEMA "+schema+" CASCADE")
		if output, err := command.CombinedOutput(); err != nil {
			t.Errorf("remove isolated PostgreSQL schema: %v\n%s", err, output)
		}
	})
	connection, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	parameters := connection.Query()
	parameters.Set("search_path", schema)
	connection.RawQuery = parameters.Encode()
	dsn := connection.String()
	namespace := "native-test"
	t.Setenv("CAO_DATABASE_NAMESPACE", namespace)
	command = exec.CommandContext(t.Context(), executable, "database", "bootstrap", "--store", "canonical", "--namespace", namespace)
	command.Env = append(os.Environ(), "CAO_DATABASE_ADMIN_URL="+dsn, "OTEL_SDK_DISABLED=true")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("bootstrap canonical PostgreSQL: %v\n%s", err, output)
	}
	directory := t.TempDir()
	if err := publishDashboardSnapshot(t.Context(), directory, collections); err != nil {
		t.Fatal(err)
	}
	command = exec.CommandContext(t.Context(), executable, "ingest", "--source", directory, "--postgres-url", dsn,
		"--namespace", namespace, "--database-queries", "../../dashboard/site/src/data/queries/database.json")
	command.Env = append(os.Environ(), "OTEL_SDK_DISABLED=true")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("ingest canonical PostgreSQL: %v\n%s", err, output)
	}
	return dsn
}

func TestNativePostgresCanonicalRead(t *testing.T) {
	dsn := nativeTestSnapshot(t, map[string][]map[string]any{
		"repositories": {{"id": "octo/one", "owner": "octo", "name": "one"}},
	})
	db, err := openNativeSnapshot(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	rows, err := readNativeCollection(t.Context(), db, "repositories")
	if err != nil || len(rows) != 1 || rows[0]["name"] != "one" {
		t.Fatalf("canonical PostgreSQL read: %v %v", rows, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := readNativeCollection(ctx, db, "repositories"); err == nil {
		t.Fatal("canceled PostgreSQL read succeeded")
	}
}

func TestNativePostgresRequired(t *testing.T) {
	if _, err := openNativeSnapshot(""); err == nil || !strings.Contains(fmt.Sprint(err), "PostgreSQL is required") {
		t.Fatalf("missing PostgreSQL configuration: %v", err)
	}
}

func TestNativePostgresDailyCounts(t *testing.T) {
	now := time.Now().UTC().Add(-time.Hour)
	dsn := nativeTestSnapshot(t, map[string][]map[string]any{
		"repositories": {{"id": "repo:one", "owner": "octo", "name": "one"}},
		"workflows":    {{"id": "workflow:one", "repositoryId": "repo:one", "path": ".github/workflows/test.md"}},
		"runs": {{"id": "run:one", "repositoryId": "repo:one", "workflowId": "workflow:one",
			"owner": "octo", "repository": "one", "githubRunId": "1", "attempt": 1,
			"workflowPath": ".github/workflows/test.md",
			"startedAt":    now.Format(time.RFC3339), "status": "completed", "conclusion": "success"}},
	})
	db, err := openNativeSnapshot(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, available, undated, err := dashboardquery.ReadDailyRunCounts(t.Context(), db, 100, 1<<20)
	if err != nil || !available || undated != 0 || len(rows) != 1 ||
		rows[0]["total"] != float64(1) || rows[0]["successful"] != float64(1) {
		t.Fatalf("native PostgreSQL daily counts: %+v available=%t undated=%d error=%v", rows, available, undated, err)
	}
	metadata, err := nativeDailyCountMetadata(t.Context(), db, undated)
	if err != nil || metadata["aggregate-coverage"] != "available-evidence-only" ||
		metadata["aggregate-time-grain"] != "utc-run-start-day" {
		t.Fatalf("native PostgreSQL aggregate provenance: %+v %v", metadata, err)
	}
}

type nativePostgresRefreshHarness struct {
	dsn        string
	executable string
	namespace  string
	directory  string
}

func newNativePostgresRefreshHarness(t *testing.T, namespace string) nativePostgresRefreshHarness {
	t.Helper()
	endpoint := os.Getenv("POSTGRES_URL")
	if endpoint == "" {
		t.Skip("POSTGRES_URL is required for native PostgreSQL query tests")
	}
	executable := os.Getenv("CAO_DASHBOARD_EXECUTABLE")
	if executable == "" {
		executable, _ = filepath.Abs("../../.tmp/cao-dashboard")
		if _, err := os.Stat(executable); err != nil {
			t.Skip("build .tmp/cao-dashboard to run native PostgreSQL query tests")
		}
		t.Setenv("CAO_DASHBOARD_EXECUTABLE", executable)
	}
	schema := "native_" + strings.ToLower(rand.Text())
	psql := func(ctx context.Context, sql string) {
		t.Helper()
		command := exec.CommandContext(ctx, "psql", "-X", "--dbname", endpoint, "-v", "ON_ERROR_STOP=1", "-c", sql)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("psql %q: %v\n%s", sql, err, output)
		}
	}
	psql(t.Context(), "CREATE SCHEMA "+schema)
	t.Cleanup(func() {
		psql(context.WithoutCancel(t.Context()), "DROP SCHEMA "+schema+" CASCADE")
	})
	connection, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	parameters := connection.Query()
	parameters.Set("search_path", schema)
	connection.RawQuery = parameters.Encode()
	dsn := connection.String()
	t.Setenv("CAO_DATABASE_NAMESPACE", namespace)
	bootstrap := exec.CommandContext(t.Context(), executable, "database", "bootstrap", "--store", "canonical", "--namespace", namespace)
	bootstrap.Env = append(os.Environ(), "CAO_DATABASE_ADMIN_URL="+dsn, "OTEL_SDK_DISABLED=true")
	if output, err := bootstrap.CombinedOutput(); err != nil {
		t.Fatalf("bootstrap canonical PostgreSQL: %v\n%s", err, output)
	}
	return nativePostgresRefreshHarness{
		dsn:        dsn,
		executable: executable,
		namespace:  namespace,
		directory:  t.TempDir(),
	}
}

func (h nativePostgresRefreshHarness) ingestSnapshot(t *testing.T) (int64, string, error) {
	t.Helper()
	command := exec.CommandContext(t.Context(), h.executable, "ingest", "--source", h.directory, "--postgres-url", h.dsn,
		"--namespace", h.namespace, "--database-queries", "../../dashboard/site/src/data/queries/database.json")
	command.Env = append(os.Environ(), "OTEL_SDK_DISABLED=true")
	output, err := command.CombinedOutput()
	if err != nil {
		return 0, string(output), err
	}
	var result struct {
		Revision int64 `json:"revision"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("parse ingest result: %v\n%s", err, output)
	}
	return result.Revision, string(output), nil
}

func TestNativePostgresRepeatedAssignments(t *testing.T) {
	h := newNativePostgresRefreshHarness(t, "native-repeated-assignments")
	repos := []string{"octo/api"}
	options := dashboardOptions{window: dashboardMaximumDuration, count: 2}
	if err := initializeDashboardSnapshot(t.Context(), h.directory, repos, options); err != nil {
		t.Fatal(err)
	}
	worker, err := startDashboardIngestor(t.Context(), h.executable, "../../dashboard/site", h.directory, h.namespace, h.dsn, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = worker.Close() }()
	if err := worker.Ingest(); err != nil {
		t.Fatal(err)
	}
	options.onRunBundles = func() error {
		if err := worker.IngestRunBundles(); err != nil {
			return err
		}
		// Reconcile the streamed checkpoint before the retained cache replaces it.
		return worker.Ingest()
	}
	now := time.Now().UTC().Add(-time.Second).Truncate(time.Millisecond)
	if _, err := collectDashboard(t.Context(), repos, h.directory, options, dashboardTestGH(t, now), dashboardRepeatedAssignmentLogs(now)); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, output, err := h.ingestSnapshot(t); err != nil {
			t.Fatalf("refresh after streamed assignments: %v\n%s", err, output)
		}
	}
	db, err := openNativeSnapshot(h.dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := dashboardquery.ReadCollection(t.Context(), db, "outputLifecycles", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	assertDashboardRepeatedAssignments(t, rows, now)
}

func TestNativePostgresRepeatedCacheSnapshotRefresh(t *testing.T) {
	harness := newNativePostgresRefreshHarness(t, "native-lifecycle-refresh")
	directory := harness.directory
	cachePath := filepath.Join(t.TempDir(), "logs.jsonl")
	now := time.Now().UTC().Truncate(time.Second)
	created := now.Add(-10 * time.Minute).Format(time.RFC3339)
	started := now.Add(-9 * time.Minute).Format(time.RFC3339)
	deliveredIssue := now.Add(-5 * time.Minute).Format("2006-01-02T15:04:05.000Z")
	deliveredLabel := now.Add(-4 * time.Minute).Format("2006-01-02T15:04:05.000Z")
	pass1Updated := now.Add(-3 * time.Minute).Format(time.RFC3339)
	pass2Updated := now.Add(-1 * time.Minute).Format(time.RFC3339)

	safeOutputsJSON := fmt.Sprintf(
		`[{"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":%q},{"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":%q}]`,
		deliveredIssue, deliveredLabel,
	)
	pass1Lines := strings.Join([]string{
		fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"in_progress","created_at":%q,"started_at":%q,"updated_at":%q,"safe_outputs":%s}}`, created, started, pass1Updated, safeOutputsJSON),
		fmt.Sprintf(`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":%q}}`, deliveredIssue),
		fmt.Sprintf(`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":%q}}`, deliveredLabel),
		fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":202,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":%q,"started_at":%q,"updated_at":%q}}`, created, started, pass1Updated),
	}, "\n") + "\n"
	pass2Lines := pass1Lines + strings.Join([]string{
		fmt.Sprintf(`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":%q,"started_at":%q,"updated_at":%q,"safe_outputs":%s}}`, created, started, pass2Updated, safeOutputsJSON),
		fmt.Sprintf(`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":%q}}`, deliveredIssue),
		fmt.Sprintf(`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":%q}}`, deliveredLabel),
	}, "\n") + "\n"

	buildBatch := func(cacheContent, run101Status, run101Updated string) map[string][]map[string]any {
		t.Helper()
		writeTestFile(t, cachePath, cacheContent)
		cached, err := readDashboardLogCache(cachePath, "octo/api")
		if err != nil {
			t.Fatalf("readDashboardLogCache: %v", err)
		}
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api",
			GithubID:   "R_octo_api",
			Workflows:  []dashboardWorkflow{{ID: 42, Name: "Check", Path: ".github/workflows/check.lock.yml", State: "active"}},
			Runs: []map[string]any{
				{
					"databaseId": 101, "workflowDatabaseId": 42, "workflowName": "Check",
					"displayTitle": "Check 101", "status": run101Status, "conclusion": "success",
					"event": "schedule", "headBranch": "main", "headSha": "abc123",
					"createdAt": created, "startedAt": started, "updatedAt": run101Updated,
					"url": "https://github.com/octo/api/actions/runs/101", "attempt": 1,
				},
				{
					"databaseId": 202, "workflowDatabaseId": 42, "workflowName": "Check",
					"displayTitle": "Check 202", "status": "completed", "conclusion": "success",
					"event": "schedule", "headBranch": "main", "headSha": "def456",
					"createdAt": created, "startedAt": started, "updatedAt": pass1Updated,
					"url": "https://github.com/octo/api/actions/runs/202", "attempt": 1,
				},
			},
			Enriched:    cached.Enriched,
			SafeOutputs: cached.SafeOutputs,
		}}
		batch, err := projectDashboardEvidence(evidence, now.Add(-time.Hour), now)
		if err != nil {
			t.Fatalf("projectDashboardEvidence: %v", err)
		}
		hydrated, err := hydrateDashboardEvidence(t.Context(), evidence, batch)
		if err != nil {
			t.Fatalf("hydrateDashboardEvidence: %v", err)
		}
		hydrated["transactions"] = []map[string]any{
			dashboardObservationMetadata([]string{"octo/api"}, dashboardOptions{window: dashboardMaximumDuration, count: 10}, now, nil),
		}
		return hydrated
	}

	// Pass 1: commit initial full snapshot.
	batch1 := buildBatch(pass1Lines, "in_progress", pass1Updated)
	if err := publishDashboardSnapshot(t.Context(), directory, batch1); err != nil {
		t.Fatal(err)
	}
	rev1, out1, err := harness.ingestSnapshot(t)
	if err != nil || rev1 != 1 {
		t.Fatalf("initial snapshot ingest failed: rev=%d err=%v\n%s", rev1, err, out1)
	}

	// Verify per-run bundle publication works alongside committed snapshot.
	bundleBatch := map[string][]map[string]any{
		"repositories": batch1["repositories"],
		"workflows":    batch1["workflows"],
		"runs":         {batch1["runs"][1]},
	}
	bundles, err := dashboardRunBundles(bundleBatch, now.Add(time.Second))
	if err != nil {
		t.Fatalf("dashboardRunBundles: %v", err)
	}
	if err := writeDashboardSnapshotWithBundles(t.Context(), directory, batch1, true, bundles); err != nil {
		t.Fatalf("writeDashboardSnapshotWithBundles: %v", err)
	}
	streamCmd := exec.CommandContext(t.Context(), harness.executable, "ingest", "--stdin", "--source", directory, "--postgres-url", harness.dsn,
		"--namespace", harness.namespace, "--database-queries", "../../dashboard/site/src/data/queries/database.json")
	streamCmd.Env = append(os.Environ(), "OTEL_SDK_DISABLED=true")
	streamCmd.Stdin = strings.NewReader("{\"type\":\"ingest\",\"mode\":\"run-bundles\"}\n")
	if output, err := streamCmd.CombinedOutput(); err != nil || !strings.Contains(string(output), `"type":"complete"`) {
		t.Fatalf("run-bundles ingest failed: %v\n%s", err, output)
	}

	// Pass 2: publish uncommitted snapshot from repeated-pass cache and ingest via fresh process (restart).
	batch2 := buildBatch(pass2Lines, "completed", pass2Updated)
	if err := publishDashboardSnapshot(t.Context(), directory, batch2); err != nil {
		t.Fatal(err)
	}
	rev2, out2, err := harness.ingestSnapshot(t)
	if err != nil || rev2 <= rev1 {
		t.Fatalf("repeated-pass snapshot ingest failed: rev1=%d rev2=%d err=%v\n%s", rev1, rev2, err, out2)
	}

	// Unchanged replay is idempotent and keeps revision unchanged.
	revReplay, outReplay, err := harness.ingestSnapshot(t)
	if err != nil || revReplay != rev2 {
		t.Fatalf("unchanged snapshot replay was not idempotent: rev2=%d replay=%d err=%v\n%s", rev2, revReplay, err, outReplay)
	}

	db, err := openNativeSnapshot(harness.dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	lifecycles, err := dashboardquery.ReadCollection(t.Context(), db, "outputLifecycles", 0, 0)
	if err != nil || len(lifecycles) != 2 {
		t.Fatalf("expected 2 committed outputLifecycles after repeated pass, got %d (err=%v): %+v", len(lifecycles), err, lifecycles)
	}
	runs, err := readNativeCollection(t.Context(), db, "runs")
	if err != nil || len(runs) != 2 {
		t.Fatalf("expected 2 committed runs including unrelated record, got %d (err=%v)", len(runs), err)
	}
	for _, run := range runs {
		if run["githubRunId"] == "101" && run["status"] != "completed" {
			t.Fatalf("updated run 101 status did not publish: %+v", run)
		}
	}

	// Genuine conflict still fails closed without advancing revision or mutating committed state.
	for _, row := range batch2["outputLifecycles"] {
		if row["safeOutputType"] == "create_issue" {
			row["deliveryEvidenceId"] = "tampered:conflict:evidence"
		}
	}
	if err := publishDashboardSnapshot(t.Context(), directory, batch2); err != nil {
		t.Fatal(err)
	}
	if _, out3, err := harness.ingestSnapshot(t); err == nil || !strings.Contains(out3, "conflicting output lifecycle replacement evidence") {
		t.Fatalf("expected conflicting lifecycle error, got err=%v\n%s", err, out3)
	}
	afterConflict, err := dashboardquery.ReadCollection(t.Context(), db, "outputLifecycles", 0, 0)
	if err != nil || len(afterConflict) != 2 {
		t.Fatalf("committed outputLifecycles changed after conflict rejection: %d err=%v", len(afterConflict), err)
	}
	for _, row := range afterConflict {
		if row["deliveryEvidenceId"] == "tampered:conflict:evidence" {
			t.Fatalf("conflicting evidence leaked into committed storage: %+v", row)
		}
	}
}

func TestNativePostgresMultiChunkWindowIdempotentRefresh(t *testing.T) {
	harness := newNativePostgresRefreshHarness(t, "native-multichunk-refresh")
	origJSONL, origArtifacts := dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes
	dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes = 1, 1
	t.Cleanup(func() {
		dashboardHydrationChunkJSONLBytes, dashboardHydrationChunkArtifactBytes = origJSONL, origArtifacts
	})

	now := time.Now().UTC().Truncate(time.Second)
	options := dashboardOptions{window: dashboardMaximumDuration, count: 2}
	workflows := []dashboardWorkflow{{42, "Check", ".github/workflows/check.lock.yml", "active"}}
	raw := []map[string]any{
		{
			"databaseId": 101, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success",
			"createdAt": now.Add(-3 * time.Hour).Format(time.RFC3339), "updatedAt": now.Add(-3*time.Hour + time.Minute).Format(time.RFC3339),
		},
		{
			"databaseId": 103, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success",
			"createdAt": now.Add(-1 * time.Hour).Format(time.RFC3339), "updatedAt": now.Add(-1*time.Hour + time.Minute).Format(time.RFC3339),
		},
		{
			"databaseId": 102, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success",
			"createdAt": now.Add(-2 * time.Hour).Format(time.RFC3339), "updatedAt": now.Add(-2*time.Hour + time.Minute).Format(time.RFC3339),
		},
	}
	issue101 := map[string]any{
		"type": "create_issue", "status": "success", "repo": "octo/api", "provider": "github",
		"url": "https://github.com/octo/api/issues/7", "number": 7,
		"timestamp": now.Add(-3*time.Hour + time.Minute).Format("2006-01-02T15:04:05.000Z"),
	}
	evidence := []dashboardRepositoryEvidence{{
		Repository: "octo/api", GithubID: "R_octo_api", Workflows: workflows, Runs: raw,
		Enriched: map[string]map[string]any{
			"101": {
				"run_id": 101, "run_attempt": "1",
				"graders":      map[string]any{"results": []any{map[string]any{"id": "latency", "name": "Latency", "unit": "ms", "value": 10, "status": "passed", "timestamp": now.Add(-3*time.Hour + time.Minute).Format(time.RFC3339)}}},
				"safe_outputs": []any{issue101},
			},
			"102": {
				"run_id": 102, "run_attempt": "1",
				"graders": map[string]any{"results": []any{map[string]any{"id": "latency", "name": "Latency", "unit": "s", "value": 20, "status": "passed", "timestamp": now.Add(-2*time.Hour + time.Minute).Format(time.RFC3339)}}},
			},
			"103": {
				"run_id": 103, "run_attempt": "1",
				"graders": map[string]any{"results": []any{map[string]any{"id": "latency", "name": "Latency", "value": 30, "status": "passed", "timestamp": now.Add(-1*time.Hour + time.Minute).Format(time.RFC3339)}}},
			},
		},
		SafeOutputs: []map[string]any{
			{"run_id": 101, "type": "create_issue", "status": "success", "repo": "octo/api", "provider": "github", "url": "https://github.com/octo/api/issues/7", "number": 7, "timestamp": now.Add(-3*time.Hour + time.Minute).Format("2006-01-02T15:04:05.000Z")},
		},
	}}

	publish := func() {
		t.Helper()
		batch, err := projectDashboardEvidence(evidence, now.Add(-24*time.Hour), now)
		if err != nil {
			t.Fatalf("projectDashboardEvidence: %v", err)
		}
		hydrated, err := hydrateDashboardEvidence(t.Context(), evidence, batch)
		if err != nil {
			t.Fatalf("hydrateDashboardEvidence: %v", err)
		}
		hydrated["transactions"] = []map[string]any{
			dashboardObservationMetadata([]string{"octo/api"}, options, now, nil),
		}
		if err := options.publishSnapshot(t.Context(), harness.directory, hydrated); err != nil {
			t.Fatalf("options.publishSnapshot: %v", err)
		}
	}

	publish()
	rev1, out1, err := harness.ingestSnapshot(t)
	if err != nil {
		t.Fatalf("initial multi-chunk ingest failed: %v\n%s", err, out1)
	}
	publish()
	rev2, out2, err := harness.ingestSnapshot(t)
	if err != nil {
		t.Fatalf("second multi-chunk ingest failed: %v\n%s", err, out2)
	}
	if rev2 != rev1 {
		t.Fatalf("repeated multi-chunk full-snapshot refresh was not idempotent: rev1=%d rev2=%d", rev1, rev2)
	}
	db, err := openNativeSnapshot(harness.dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	runs, err := readNativeCollection(t.Context(), db, "runs")
	if err != nil || len(runs) != 3 {
		t.Fatalf("expected 3 committed runs across chunks, got %d (err=%v)", len(runs), err)
	}
	graders, err := dashboardquery.ReadCollection(t.Context(), db, "graders", 0, 0)
	if err != nil || len(graders) != 1 || graders[0]["unit"] != "s" {
		t.Fatalf("expected 1 converged grader with unit \"s\", got %+v (err=%v)", graders, err)
	}
	lifecycles, err := dashboardquery.ReadCollection(t.Context(), db, "outputLifecycles", 0, 0)
	if err != nil || len(lifecycles) != 1 {
		t.Fatalf("expected 1 committed outputLifecycle, got %d (err=%v)", len(lifecycles), err)
	}
}

func TestNativePostgresUsageOnlyMultiPassLifecycleStability(t *testing.T) {
	harness := newNativePostgresRefreshHarness(t, "native-usage-only-lifecycle")
	now := time.Now().UTC().Truncate(time.Second)
	created := now.Add(-10 * time.Minute).Format(time.RFC3339)
	started := now.Add(-9 * time.Minute).Format(time.RFC3339)
	pass1Updated := now.Add(-3 * time.Minute).Format(time.RFC3339)
	pass2Updated := now.Add(-1 * time.Minute).Format(time.RFC3339)
	deliveredIssue := now.Add(-2 * time.Minute).Format("2006-01-02T15:04:05.000Z")
	deliveredPR := now.Add(-90 * time.Second).Format("2006-01-02T15:04:05.000Z")
	deliveredLabel := now.Add(-80 * time.Second).Format("2006-01-02T15:04:05.000Z")

	logsDir := t.TempDir()
	options := dashboardOptions{window: dashboardMaximumDuration, count: 10}
	workflows := []dashboardWorkflow{{ID: 42, Name: "Check", Path: ".github/workflows/check.lock.yml", State: "active"}}

	publish := func(status, updatedAt string) map[string][]map[string]any {
		t.Helper()
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api", GithubID: "R_octo_api", Workflows: workflows, Directory: logsDir,
			Runs: []map[string]any{{
				"databaseId": 101, "workflowDatabaseId": 42, "workflowName": "Check",
				"displayTitle": "Check 101", "status": status, "conclusion": "success",
				"event": "schedule", "headBranch": "main", "headSha": "abc123",
				"createdAt": created, "startedAt": started, "updatedAt": updatedAt,
				"url": "https://github.com/octo/api/actions/runs/101", "attempt": 1,
			}},
			Enriched: map[string]map[string]any{
				"101": {"run_id": 101, "run_attempt": "1", "status": status, "updated_at": updatedAt},
			},
		}}
		batch, err := projectDashboardEvidence(evidence, now.Add(-time.Hour), now)
		if err != nil {
			t.Fatalf("projectDashboardEvidence: %v", err)
		}
		hydrated, err := hydrateDashboardEvidence(t.Context(), evidence, batch)
		if err != nil {
			t.Fatalf("hydrateDashboardEvidence: %v", err)
		}
		hydrated["transactions"] = []map[string]any{
			dashboardObservationMetadata([]string{"octo/api"}, options, now, nil),
		}
		if err := options.publishSnapshot(t.Context(), harness.directory, hydrated); err != nil {
			t.Fatalf("options.publishSnapshot: %v", err)
		}
		return hydrated
	}

	// Pass 1: run is in_progress before conclusion uploads usage/aw_session.jsonl.
	publish("in_progress", pass1Updated)
	rev1, out1, err := harness.ingestSnapshot(t)
	if err != nil || rev1 != 1 {
		t.Fatalf("pass 1 in-progress ingest failed: rev=%d err=%v\n%s", rev1, err, out1)
	}

	// Pass 2: run completes and verified usage/aw_session.jsonl arrives with issue, PR, and non-URL safe outputs.
	usageDir := filepath.Join(logsDir, "run-101", "usage")
	if err := os.MkdirAll(usageDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(usageDir, "aw_info.json"), `{"repository":"octo/api","run_id":101,"run_attempt":1}`)
	writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"), strings.Join([]string{
		`{"type":"session.format","timestamp":"` + started + `","data":{"version":1}}`,
		`{"type":"safe_output.result","timestamp":"` + deliveredIssue + `","data":{"type":"create_issue","status":"success","repo":"octo/api","provider":"github","number":7,"url":"https://github.com/octo/api/issues/7"}}`,
		`{"type":"safe_output.result","timestamp":"` + deliveredPR + `","data":{"type":"create_pull_request","status":"success","repo":"octo/api","provider":"github","number":8,"url":"https://github.com/octo/api/pull/8"}}`,
		`{"type":"safe_output.result","timestamp":"` + deliveredLabel + `","data":{"type":"add_labels","status":"success","repo":"octo/api","provider":"github","number":7}}`,
	}, "\n")+"\n")

	hydrated2 := publish("completed", pass2Updated)
	rev2, out2, err := harness.ingestSnapshot(t)
	if err != nil || rev2 <= rev1 {
		t.Fatalf("pass 2 completed usage-only ingest failed: rev1=%d rev2=%d err=%v\n%s", rev1, rev2, err, out2)
	}

	// Pass 3: repeat refresh of the same completed run commits cleanly without lifecycle conflicts.
	publish("completed", pass2Updated)
	rev3, out3, err := harness.ingestSnapshot(t)
	if err != nil || rev3 != rev2 {
		t.Fatalf("pass 3 repeat usage-only refresh failed or changed revision: rev2=%d rev3=%d err=%v\n%s", rev2, rev3, err, out3)
	}

	db, err := openNativeSnapshot(harness.dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	lifecycles, err := dashboardquery.ReadCollection(t.Context(), db, "outputLifecycles", 0, 0)
	if err != nil || len(lifecycles) != 3 {
		t.Fatalf("expected 3 committed outputLifecycles from usage/aw_session.jsonl, got %d (err=%v)", len(lifecycles), err)
	}

	// Tampered lifecycle conflict still fails closed atomically.
	for _, row := range hydrated2["outputLifecycles"] {
		if row["safeOutputType"] == "create_issue" {
			row["deliveryEvidenceId"] = "tampered:usage:conflict"
		}
	}
	if err := publishDashboardSnapshot(t.Context(), harness.directory, hydrated2); err != nil {
		t.Fatal(err)
	}
	if _, out4, err := harness.ingestSnapshot(t); err == nil || !strings.Contains(out4, "conflicting output lifecycle replacement evidence") {
		t.Fatalf("expected tampered lifecycle conflict error, got err=%v\n%s", err, out4)
	}
}
