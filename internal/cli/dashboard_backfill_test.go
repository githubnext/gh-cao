package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDashboardIngestionRecordOmitsUnknownTimestamps(t *testing.T) {
	// The server rejects empty strings as invalid canonical timestamps.
	record, err := dashboardIngestionRecord(dashboardIngestion{ID: "local-dashboard-ingestion", Status: "collecting"})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"apiResetAt", "nextAttemptAt"} {
		if value, present := record[field]; present {
			t.Fatalf("%s = %#v, want absent", field, value)
		}
	}
}

func TestDashboardSevenDayWindow(t *testing.T) {
	cmd := dashboardCommand("test", nil, nil)
	window, err := cmd.Flags().GetDuration("window")
	if err != nil || window != 7*24*time.Hour {
		t.Fatalf("default evidence window = %v, %v", window, err)
	}
	options := dashboardOptions{repositories: []string{"octo/api"}, window: window, count: 100}
	if _, _, err := resolveDashboardOptions(cmd, &options, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardHistoryPagesResumeWithoutLosingSameSecondRuns(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	cutoff := now.Add(-dashboardMaximumWindow)
	cursor := dashboardHistoryRange(dashboardHistoryCursor{}, cutoff, now)
	calls := 0
	gh := func(_ context.Context, args ...string) (string, string, error) {
		location, err := url.Parse(args[len(args)-1])
		if err != nil {
			t.Fatal(err)
		}
		page, _ := strconv.Atoi(location.Query().Get("page"))
		if page != calls+1 || location.Query().Get("created") != cutoff.Format(time.RFC3339)+".."+now.Format(time.RFC3339) {
			t.Fatalf("history range moved during pagination: %v", args)
		}
		rows := []map[string]any{}
		for i := 0; i < min(2, 3-calls*2); i++ {
			rows = append(rows, map[string]any{"id": 100 + calls*2 + i, "workflow_id": 42,
				"created_at": now.Add(-5 * 24 * time.Hour).Format(time.RFC3339), "run_attempt": 1})
		}
		calls++
		content, err := json.Marshal(map[string]any{"total_count": 3, "workflow_runs": rows})
		return string(content), "", err
	}
	first, next, err := collectDashboardHistoryPage(t.Context(), "octo/api", cursor, 2, gh)
	if err != nil || len(first) != 2 || next.Page != 2 || next.End != cursor.End {
		t.Fatalf("first page checkpoint: %+v %v", next, err)
	}
	if resumed := dashboardHistoryRange(next, cutoff.Add(time.Minute), now.Add(time.Minute)); resumed != next {
		t.Fatal("moving retention cutoff restarted a partially scanned page range")
	}
	partial := dashboardIngestion{Cursors: map[string]dashboardHistoryCursor{"octo/api": next}}
	partial.summarize([]string{"octo/api"}, cutoff.Add(time.Minute), now.Add(time.Minute), dashboardMaximumWindow)
	if partial.ScannedHours != 0 {
		t.Fatal("elapsed wall time was reported as newly scanned history")
	}
	second, next, err := collectDashboardHistoryPage(t.Context(), "octo/api", next, 2, gh)
	if err != nil || len(second) != 1 || !next.End.Before(cutoff) || first[0]["createdAt"] != second[0]["createdAt"] {
		t.Fatalf("same-second page or history frontier lost: %+v %v", next, err)
	}
	state := dashboardIngestion{Cursors: map[string]dashboardHistoryCursor{"octo/api": next}, Status: "waiting"}
	state.summarize([]string{"octo/api"}, cutoff, now, dashboardMaximumWindow)
	if state.Status != "watching" || state.ScannedHours != 168 || state.TargetHours != 168 {
		t.Fatalf("discovery progress is not window coverage: %+v", state)
	}
	calls = 0
	all, next, err := collectDashboardHistory(t.Context(), "octo/api", cursor, 2, gh)
	if err != nil || len(all) != 3 || calls != 2 || !next.End.Before(cutoff) {
		t.Fatalf("one pass did not read the whole interval: %d runs, %d calls, %+v %v", len(all), calls, next, err)
	}
	calls = 0
	quota := func(ctx context.Context, args ...string) (string, string, error) {
		if calls == 1 {
			return "", "", errDashboardQuota
		}
		return gh(ctx, args...)
	}
	kept, next, err := collectDashboardHistory(t.Context(), "octo/api", cursor, 2, quota)
	if err != nil || len(kept) != 2 || next.Page != 2 || next.End != cursor.End {
		t.Fatalf("pages read before a quota pause were discarded: %+v %v", next, err)
	}
}

func TestDashboardQuotaPauseIsVisibleThroughCanonicalQuery(t *testing.T) {
	cache := t.TempDir()
	calls := 0
	gh := func(_ context.Context, args ...string) (string, string, error) {
		calls++
		if args[len(args)-1] != "rate_limit" {
			t.Fatalf("low quota admitted remote acquisition: %v", args)
		}
		content, err := json.Marshal(map[string]any{"resources": map[string]any{"core": dashboardQuota{
			Limit: 5000, Used: 4001, Remaining: 999, Reset: time.Now().Add(time.Hour).Unix(),
		}}})
		return string(content), "", err
	}
	logs := func(context.Context, dashboardLogRequest) error {
		t.Fatal("quota pause must not download artifacts")
		return nil
	}
	_, err := collectDashboard(t.Context(), []string{"octo/api"}, cache,
		dashboardOptions{window: dashboardMaximumWindow, count: 100, refresh: time.Minute}, gh, logs)
	if err != nil || calls != 1 {
		t.Fatalf("quota pause did not retain a queryable snapshot: %v", err)
	}
	state, err := readDashboardIngestion(t.Context(), cache)
	if err != nil {
		t.Fatal(err)
	}
	record, err := dashboardIngestionRecord(state)
	if err != nil {
		t.Fatal(err)
	}
	dsn := nativeTestSnapshot(t, map[string][]map[string]any{"transactions": {record}})
	db, err := openNativeSnapshot(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	catalog, err := loadNativeCatalog("")
	if err != nil {
		t.Fatal(err)
	}
	result, err := catalog.runQuery(t.Context(), db, "local-ingestion-progress", nil, 100)
	if err != nil {
		t.Fatal(err)
	}
	rows := result["rows"].([]map[string]any)
	if len(rows) != 1 || rows[0]["status"] != "paused" || nativeNumber(rows[0]["api-remaining"]) != 999 ||
		nativeNumber(rows[0]["target-hours"]) != 168 || rows[0]["next-attempt-at"] != rows[0]["api-reset-at"] {
		t.Fatalf("quota pause or progress was lost at canonical query boundary: %v", rows)
	}
}

func TestDashboardHistoryPublicationRetentionAndAttempts(t *testing.T) {
	cache := t.TempDir()
	now := time.Now().UTC()
	options := dashboardOptions{window: dashboardMaximumWindow, count: 100}
	metadata := dashboardObservationMetadata([]string{"octo/api"}, options, now, nil)
	old := now.Add(-8 * 24 * time.Hour).Format(time.RFC3339)
	recent := now.Add(-6 * 24 * time.Hour).Format(time.RFC3339)
	batch := map[string][]map[string]any{
		"transactions": {metadata},
		"runs": {
			{"id": "run:old", "createdAt": old, "attempt": 1},
			{"id": "run:recent", "createdAt": recent, "attempt": 1, "resolvedModel": "observed"},
		},
		"tools": {
			{"id": "tool:old", "runId": "run:old"},
			{"id": "tool:recent", "runId": "run:recent"},
		},
	}
	if err := publishDashboardSnapshot(t.Context(), cache, batch); err != nil {
		t.Fatal(err)
	}
	batch["runs"] = []map[string]any{{"id": "run:recent", "createdAt": recent, "attempt": 1, "status": "completed", "outputTokens": nil}}
	delete(batch, "tools")
	if err := writeDashboardSnapshot(t.Context(), cache, batch, true); err != nil {
		t.Fatal(err)
	}
	runs, err := readDashboardCachedCollection(t.Context(), cache, "runs")
	if err != nil || len(runs) != 1 || runs[0]["resolvedModel"] != "observed" {
		t.Fatalf("retention or same-attempt sparse merge lost evidence: %v %v", runs, err)
	}
	if value, present := runs[0]["outputTokens"]; !present || value != nil {
		t.Fatal("explicit null was converted into a missing field during sparse enrichment")
	}
	tools, err := readDashboardCachedCollection(t.Context(), cache, "tools")
	if err != nil || len(tools) != 1 || tools[0]["id"] != "tool:recent" {
		t.Fatalf("run-linked retention removed unrelated evidence: %v %v", tools, err)
	}
	batch["runs"] = []map[string]any{{"id": "run:recent", "createdAt": recent, "attempt": 2, "status": "in_progress"}}
	if err := writeDashboardSnapshot(t.Context(), cache, batch, true); err != nil {
		t.Fatal(err)
	}
	runs, err = readDashboardCachedCollection(t.Context(), cache, "runs")
	if err != nil || runs[0]["resolvedModel"] != nil {
		t.Fatalf("prior-attempt run evidence survived: %v %v", runs, err)
	}
	tools, err = readDashboardCachedCollection(t.Context(), cache, "tools")
	if err != nil || len(tools) != 0 {
		t.Fatalf("prior-attempt dependent evidence survived: %v %v", tools, err)
	}
	batch["runs"] = []map[string]any{{"id": "run:recent", "createdAt": recent, "attempt": 1, "resolvedModel": "stale"}}
	batch["tools"] = []map[string]any{{"id": "tool:stale", "runId": "run:recent"}}
	if err := writeDashboardSnapshot(t.Context(), cache, batch, true); err != nil {
		t.Fatal(err)
	}
	runs, err = readDashboardCachedCollection(t.Context(), cache, "runs")
	if err != nil || runs[0]["attempt"] != float64(2) || runs[0]["resolvedModel"] != nil {
		t.Fatalf("cached earlier attempt replaced newer retained evidence: %v %v", runs, err)
	}
	tools, err = readDashboardCachedCollection(t.Context(), cache, "tools")
	if err != nil || len(tools) != 0 {
		t.Fatalf("stale cached children were attached to a newer attempt: %v %v", tools, err)
	}
}

func TestDashboardHistorySplitsSearchCeilingAndRejectsIncompletePages(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	cursor := dashboardHistoryRange(dashboardHistoryCursor{}, now.Add(-dashboardMaximumWindow), now)
	response := `{"total_count":1200,"workflow_runs":[]}`
	calls := 0
	gh := func(context.Context, ...string) (string, string, error) {
		calls++
		if calls > 1 && response == `{"total_count":1200,"workflow_runs":[]}` {
			return `{"total_count":0,"workflow_runs":[]}`, "", nil
		}
		return response, "", nil
	}
	rows, next, err := collectDashboardHistory(t.Context(), "octo/api", cursor, 100, gh)
	if err != nil || len(rows) != 0 || calls != 2 || !next.End.After(cursor.Start) || !next.End.Before(cursor.End) || next.Page != 1 {
		t.Fatalf("search ceiling was not split within the pass before advancing coverage: %+v %d %v", next, calls, err)
	}
	quota := func(context.Context, ...string) (string, string, error) {
		calls++
		if calls > 1 {
			return "", "", errDashboardQuota
		}
		return response, "", nil
	}
	calls = 0
	if _, next, err := collectDashboardHistory(t.Context(), "octo/api", cursor, 100, quota); err != nil || !next.Start.After(cursor.Start) || next.End != cursor.End {
		t.Fatalf("quota pause discarded completed history splits: %+v %v", next, err)
	}
	response = `{"total_count":20,"workflow_runs":[]}`
	if _, _, err := collectDashboardHistory(t.Context(), "octo/api", cursor, 100, gh); err == nil {
		t.Fatal("incomplete page advanced the frontier")
	}
	response, calls = `{"total_count":1200,"workflow_runs":[]}`, 0
	cursor.Start = cursor.End
	if _, _, err := collectDashboardHistory(t.Context(), "octo/api", cursor, 100, gh); err == nil {
		t.Fatal("unrepresentable single-second history was silently skipped")
	}
}

func TestDashboardQuotaReservesHeadroomAndSharedPassCeiling(t *testing.T) {
	for _, used := range []int{200, 4000} {
		t.Run(strconv.Itoa(used), func(t *testing.T) {
			current, remote := used, 0
			gh := func(_ context.Context, args ...string) (string, string, error) {
				if args[len(args)-1] == "rate_limit" {
					content, err := json.Marshal(map[string]any{"resources": map[string]any{"core": dashboardQuota{
						Limit: 5000, Used: current, Remaining: 5000 - current, Reset: time.Now().Add(time.Hour).Unix(),
					}}})
					return string(content), "", err
				}
				remote++
				return "[]", "", nil
			}
			state := dashboardIngestion{}
			budget, err := newDashboardAcquisition(t.Context(), gh, &state)
			if used == 4000 {
				if !errors.Is(err, errDashboardQuota) || remote != 0 || state.Reserve != 1000 {
					t.Fatalf("quota reserve was not protected: %+v %v", state, err)
				}
				return
			}
			if err != nil || budget.ceiling != 200+dashboardPassRequests {
				t.Fatalf("pass ceiling was not bounded: %+v %v", budget, err)
			}
			// Other consumers sharing the token must not exhaust this pass's budget.
			current = 350
			if _, _, err := budget.exec(t.Context(), "run", "list", "--limit", "99"); err != nil || remote != 1 {
				t.Fatalf("concurrent quota use exhausted the pass budget: %v", err)
			}
			current = 400
			budget.spent = dashboardPassRequests - 1
			if _, _, err := budget.exec(t.Context(), "run", "list", "--limit", "200"); !errors.Is(err, errDashboardQuota) || remote != 1 {
				t.Fatal("discovery consumed points past the shared pass ceiling")
			}
			if err := budget.check(t.Context(), 1); err != nil || budget.ceiling != 401 {
				t.Fatalf("gh-aw ceiling did not track the remaining pass budget: %d %v", budget.ceiling, err)
			}
			budget.spent = 0
			current = 3999
			if err := budget.check(t.Context(), 2); !errors.Is(err, errDashboardQuota) {
				t.Fatal("multi-page read was admitted without enough reserve headroom")
			}
		})
	}
}

func TestDashboardHistoryPersistsAcrossPassesAndFailures(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	base := dashboardTestGH(t, now)
	page := 0
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if args[0] != "api" || !strings.Contains(args[len(args)-1], "/actions/runs?") {
			return base(ctx, args...)
		}
		// The first pass pauses on quota after one page; the next pass resumes.
		if page++; page == 2 {
			return "", "", errDashboardQuota
		}
		location, err := url.Parse(args[len(args)-1])
		if err != nil {
			t.Fatal(err)
		}
		number, _ := strconv.Atoi(location.Query().Get("page"))
		rows := []map[string]any{{
			"id": 900 + number, "workflow_id": 42, "run_attempt": 1, "status": "completed", "conclusion": "success",
			"created_at":     now.Add(-5 * 24 * time.Hour).Format(time.RFC3339),
			"run_started_at": now.Add(-5 * 24 * time.Hour).Format(time.RFC3339),
		}}
		content, err := json.Marshal(map[string]any{"total_count": 2, "workflow_runs": rows})
		return string(content), "", err
	}
	options := dashboardOptions{window: dashboardMaximumWindow, count: 1, refresh: time.Minute}
	logs := func(context.Context, dashboardLogRequest) error { return nil }
	for i := 0; i < 2; i++ {
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, logs); err != nil {
			t.Fatal(err)
		}
	}
	runs, err := readDashboardCachedCollection(t.Context(), cache, "runs")
	if err != nil || len(runs) != 3 {
		t.Fatalf("earlier history page was replaced: %v %v", runs, err)
	}
	state, err := readDashboardIngestion(t.Context(), cache)
	if err != nil || !state.Cursors["octo/api"].Done {
		t.Fatalf("history checkpoint was not persisted: %+v %v", state, err)
	}
	fail := func(context.Context, dashboardLogRequest) error { return errors.New("acquisition failed") }
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, base, fail); err == nil {
		t.Fatal("failed acquisition was hidden")
	}
	failed, err := readDashboardIngestion(t.Context(), cache)
	if err != nil || failed.Status != "failed" || !reflect.DeepEqual(failed.Cursors, state.Cursors) {
		t.Fatalf("failure lost status or advanced history: %+v %v", failed, err)
	}
	after, err := readDashboardCachedCollection(t.Context(), cache, "runs")
	if err != nil || !reflect.DeepEqual(runs, after) {
		t.Fatalf("failure changed retained evidence: %v", err)
	}

}

func readDashboardCachedCollection(ctx context.Context, cache, collection string) ([]map[string]any, error) {
	batch, err := readDashboardArtifactBatch(ctx, cache)
	return batch[collection], err
}

func TestDashboardArtifactQueueRetriesPendingRunsNewestFirst(t *testing.T) {
	now := time.Now().UTC()
	run := func(id, attempt int, age time.Duration) map[string]any {
		return map[string]any{"databaseId": id, "attempt": attempt, "createdAt": now.Add(-age).Format(time.RFC3339)}
	}
	queue := dashboardArtifactQueue(
		[]map[string]any{run(1, 1, time.Hour), run(2, 1, 9*24*time.Hour)},
		[]map[string]any{run(3, 1, time.Minute), run(4, 2, time.Minute), run(1, 1, time.Hour)},
		map[string]map[string]any{"3": {"run_attempt": "1"}, "4": {"run_attempt": "1"}},
		now.Add(-7*24*time.Hour),
	)
	ids := []string{}
	for _, run := range queue {
		ids = append(ids, nativeScalar(run["databaseId"]))
	}
	if !reflect.DeepEqual(ids, []string{"4", "1"}) {
		t.Fatalf("queue kept enriched, expired, or duplicate runs: %v", ids)
	}
}

func writeVerifiedDashboardUsageFixture(t *testing.T, root, repository, id string, attempt int) {
	t.Helper()
	usageDir := filepath.Join(root, "run-"+id, "usage")
	if err := os.MkdirAll(usageDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(usageDir, "aw_info.json"),
		`{"repository":"`+repository+`","run_id":`+id+`,"run_attempt":`+strconv.Itoa(attempt)+`}`)
	writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"),
		`{"type":"session.format","data":{"version":1}}`+"\n")
}

func TestDashboardArtifactBacklogSurvivesLimitedLogs(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second)
	cache := t.TempDir()
	options := dashboardOptions{window: dashboardMaximumDuration, count: 200}
	limited := func(_ context.Context, request dashboardLogRequest) error {
		*request.Limited = true
		return nil
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), limited); err != nil {
		t.Fatal(err)
	}
	backlog, err := readDashboardArtifactBacklog(cache, "octo/api")
	if err != nil || len(backlog) != 1 || nativeScalar(backlog[0]["databaseId"]) != "123" {
		t.Fatalf("limited artifact acquisition dropped its pending run: %v %v", backlog, err)
	}
	attempts, err := readDashboardArtifactState(cache, "octo/api", now.Add(-options.window))
	if err != nil || !dashboardAttemptInBackoff(attempts["123:1"], time.Now()) {
		t.Fatalf("unresolved limited run should back off: %v %v", attempts, err)
	}
	outcome := attempts["123:1"]
	outcome.NextRetryAt = now.Add(-time.Minute).Format(time.RFC3339Nano)
	attempts["123:1"] = outcome
	if err := writeDashboardArtifactState(cache, "octo/api", attempts, now.Add(-options.window)); err != nil {
		t.Fatal(err)
	}
	// A summary-only cached run record without verified on-disk usage must not retire the run.
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), dashboardTestLogs(t)); err != nil {
		t.Fatal(err)
	}
	if backlog, err = readDashboardArtifactBacklog(cache, "octo/api"); err != nil || len(backlog) != 1 {
		t.Fatalf("summary-only cache record prematurely retired run without verified usage: %v %v", backlog, err)
	}
	// Once verified usage bytes exist for the exact (repository, run_id, run_attempt), retire it.
	baseLogs := dashboardTestLogs(t)
	verifiedLogs := func(ctx context.Context, request dashboardLogRequest) error {
		if err := baseLogs(ctx, request); err != nil {
			return err
		}
		writeVerifiedDashboardUsageFixture(t, request.Directory, "octo/api", "123", 1)
		return nil
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), verifiedLogs); err != nil {
		t.Fatal(err)
	}
	if backlog, err = readDashboardArtifactBacklog(cache, "octo/api"); err != nil || len(backlog) != 0 {
		t.Fatalf("verified usage run stayed in the artifact backlog: %v %v", backlog, err)
	}
}

func TestDashboardQuotaCheckPinnedNonRenewingAcrossReset(t *testing.T) {
	reset := time.Now().Add(45 * time.Second).Unix()
	used := 200
	gh := func(_ context.Context, args ...string) (string, string, error) {
		content, err := json.Marshal(map[string]any{"resources": map[string]any{"core": dashboardQuota{
			Limit: 5000, Used: used, Remaining: 5000 - used, Reset: reset,
		}}})
		return string(content), "", err
	}
	state := dashboardIngestion{}
	budget, err := newDashboardAcquisition(t.Context(), gh, &state)
	if err != nil || budget.initialCeiling != 700 {
		t.Fatalf("unexpected initial budget: %+v %v", budget, err)
	}
	// Acquisition deadline must be clamped to the earlier quota reset time so child subprocesses never cross rollover.
	if budget.acquireDeadline.After(time.Unix(reset, 0)) {
		t.Fatalf("acquireDeadline %v exceeded quota reset %v", budget.acquireDeadline, time.Unix(reset, 0))
	}
	// External or child-process usage inside the same pass must not slide the pinned ceiling up.
	used = 600
	if err := budget.check(t.Context(), 1); err != nil || budget.ceiling != 700 {
		t.Fatalf("pinned ceiling slid upward: ceiling=%d err=%v", budget.ceiling, err)
	}
	used = 700
	if err := budget.check(t.Context(), 1); !errors.Is(err, errDashboardQuota) {
		t.Fatalf("expected quota limit at pinned ceiling, got: %v", err)
	}
	// A quota reset rollover mid-pass must end the pass instead of renewing the allowance.
	used = 0
	reset += 3600
	if err := budget.check(t.Context(), 1); !errors.Is(err, errDashboardQuota) {
		t.Fatalf("quota rollover renewed pass allowance instead of ending pass: %v", err)
	}
}

func TestDashboardDurableTerminalAbsenceAndRerunRecovery(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	baseGH := dashboardTestGH(t, now)

	attempt := 1
	startedAt := now.Add(-30 * time.Minute)
	artifactBody := `{"total_count":0,"artifacts":[]}`
	artifactCalls := 0
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
			content, err := json.Marshal([]map[string]any{{
				"databaseId": 201, "workflowDatabaseId": 42, "attempt": attempt,
				"status": "completed", "conclusion": "failure",
				"createdAt": now.Add(-time.Hour).Format(time.RFC3339),
				"startedAt": startedAt.Format(time.RFC3339),
				"updatedAt": now.Format(time.RFC3339),
			}})
			return string(content), "", err
		}
		if args[0] == "api" && strings.Contains(args[len(args)-1], "/actions/runs/201/artifacts") {
			artifactCalls++
			return artifactBody, "", nil
		}
		return baseGH(ctx, args...)
	}
	logCalls := 0
	emptyLogs := func(context.Context, dashboardLogRequest) error {
		logCalls++
		return nil
	}
	options := dashboardOptions{window: dashboardMaximumWindow, count: 20, refresh: 5 * time.Minute}

	// Pass 1: attempt 1 has no usage artifact -> confirmed terminal, retired, watching.
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, emptyLogs); err != nil {
		t.Fatalf("pass 1 failed: %v", err)
	}
	if logCalls != 1 || artifactCalls != 1 {
		t.Fatalf("expected 1 log call and 1 artifact lookup, got logs=%d artifacts=%d", logCalls, artifactCalls)
	}
	state, err := readDashboardIngestion(t.Context(), cache)
	if err != nil || state.Status != "watching" {
		t.Fatalf("expected watching after terminal absence, got status=%s err=%v", state.Status, err)
	}
	attempts, err := readDashboardArtifactState(cache, "octo/api", now.Add(-dashboardMaximumWindow))
	if err != nil || !attempts["201:1"].TerminalNoUsage {
		t.Fatalf("attempt 201:1 was not persisted as terminal: %+v %v", attempts, err)
	}

	// Pass 2: rediscovery of attempt 1 must neither re-enqueue nor re-invoke gh aw logs.
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, emptyLogs); err != nil {
		t.Fatalf("pass 2 failed: %v", err)
	}
	if logCalls != 1 || artifactCalls != 1 {
		t.Fatalf("terminal attempt 201:1 was re-queried on pass 2: logs=%d artifacts=%d", logCalls, artifactCalls)
	}

	// Pass 3: rerun attempt 2 starts later; an older unexpired usage artifact from attempt 1
	// provably predates attempt 2's startedAt and is excluded, so attempt 2 is also marked terminal.
	attempt = 2
	startedAt = now.Add(-10 * time.Minute)
	artifactBody = `{"total_count":1,"artifacts":[{"name":"usage","expired":false,"created_at":"` +
		now.Add(-25*time.Minute).Format(time.RFC3339) + `"}]}`
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, emptyLogs); err != nil {
		t.Fatalf("pass 3 failed: %v", err)
	}
	if logCalls != 2 || artifactCalls != 2 {
		t.Fatalf("rerun attempt 201:2 was not acquired/checked: logs=%d artifacts=%d", logCalls, artifactCalls)
	}
	attempts, err = readDashboardArtifactState(cache, "octo/api", now.Add(-dashboardMaximumWindow))
	if err != nil || !attempts["201:2"].TerminalNoUsage {
		t.Fatalf("rerun attempt 201:2 with only predating artifact was not marked terminal: %+v %v", attempts, err)
	}

	// Pass 4: rerun attempt 3 has a fresh unexpired usage artifact attributable to attempt 3;
	// it must NOT be marked terminal and must remain retryable with backoff.
	attempt = 3
	startedAt = now.Add(-5 * time.Minute)
	artifactBody = `{"total_count":1,"artifacts":[{"name":"usage","expired":false,"created_at":"` +
		now.Add(-4*time.Minute).Format(time.RFC3339) + `"}]}`
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, emptyLogs); err != nil {
		t.Fatalf("pass 4 failed: %v", err)
	}
	attempts, err = readDashboardArtifactState(cache, "octo/api", now.Add(-dashboardMaximumWindow))
	if err != nil || attempts["201:3"].TerminalNoUsage || attempts["201:3"].Failures != 1 || attempts["201:3"].NextRetryAt == "" {
		t.Fatalf("attributable unexpired usage artifact was mishandled: %+v %v", attempts["201:3"], err)
	}
	backlog, err := readDashboardArtifactBacklog(cache, "octo/api")
	if err != nil || len(backlog) != 1 || nativeScalar(backlog[0]["attempt"]) != "3" {
		t.Fatalf("retryable attempt 3 was dropped from backlog: %v %v", backlog, err)
	}

	// Pass 5: incomplete artifact listing must remain retryable (never terminal).
	attempt = 4
	startedAt = now.Add(-2 * time.Minute)
	artifactBody = `{"total_count":5,"artifacts":[]}`
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, emptyLogs); err != nil {
		t.Fatalf("pass 5 failed: %v", err)
	}
	attempts, err = readDashboardArtifactState(cache, "octo/api", now.Add(-dashboardMaximumWindow))
	if err != nil || attempts["201:4"].TerminalNoUsage || attempts["201:4"].Failures != 1 {
		t.Fatalf("incomplete artifact listing was marked terminal: %+v %v", attempts["201:4"], err)
	}
}

func TestDashboardSparseSpanProgressAndCompletionAwareCadence(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	baseGH := dashboardTestGH(t, now)

	// Seed an already-acquired middle run (300) and an earlier-day cached run (50)
	// so sparse backlog runs 500 (today) and 100 (3 days ago) span an acquired run.
	managedDir := filepath.Join(cache, "logs", dashboardCoordinate("octo/api"))
	writeVerifiedDashboardUsageFixture(t, managedDir, "octo/api", "300", 1)
	writeVerifiedDashboardUsageFixture(t, managedDir, "octo/api", "50", 1)
	shard := filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl")
	initialCache := strings.Join([]string{
		`{"schema_version":8,"kind":"run","run":{"run_id":300,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-24*time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-24*time.Hour).Format(time.RFC3339) + `","status":"completed"}}`,
		`{"schema_version":8,"kind":"run","run":{"run_id":50,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-5*24*time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-5*24*time.Hour).Format(time.RFC3339) + `","status":"completed"}}`,
	}, "\n") + "\n"
	if err := os.WriteFile(shard, []byte(initialCache), 0o600); err != nil {
		t.Fatal(err)
	}

	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
			content, err := json.Marshal([]map[string]any{
				{
					"databaseId": 600, "workflowDatabaseId": 42, "attempt": 1,
					"status": "in_progress", "conclusion": "",
					"createdAt": now.Add(-5 * time.Minute).Format(time.RFC3339),
					"startedAt": now.Add(-5 * time.Minute).Format(time.RFC3339),
					"updatedAt": now.Format(time.RFC3339),
				},
				{
					"databaseId": 500, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "success",
					"createdAt": now.Add(-time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-time.Hour).Format(time.RFC3339),
					"updatedAt": now.Add(-30 * time.Minute).Format(time.RFC3339),
				},
				{
					"databaseId": 300, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "success",
					"createdAt": now.Add(-24 * time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-24 * time.Hour).Format(time.RFC3339),
					"updatedAt": now.Add(-24 * time.Hour).Format(time.RFC3339),
				},
				{
					"databaseId": 100, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "success",
					"createdAt": now.Add(-72 * time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-72 * time.Hour).Format(time.RFC3339),
					"updatedAt": now.Add(-72 * time.Hour).Format(time.RFC3339),
				},
			})
			return string(content), "", err
		}
		return baseGH(ctx, args...)
	}

	var spans [][]int64
	logs := func(_ context.Context, req dashboardLogRequest) error {
		spans = append(spans, []int64{req.AfterRunID, req.BeforeRunID})
		if req.AfterRunID < 500 && 500 < req.BeforeRunID {
			writeVerifiedDashboardUsageFixture(t, req.Directory, "octo/api", "500", 1)
			line := `{"schema_version":8,"kind":"run","run":{"run_id":500,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-30*time.Minute).Format(time.RFC3339) + `","status":"completed"}}` + "\n"
			return os.WriteFile(req.Cache, []byte(line), 0o600)
		}
		if req.AfterRunID < 100 && 100 < req.BeforeRunID {
			writeVerifiedDashboardUsageFixture(t, req.Directory, "octo/api", "100", 1)
			line := `{"schema_version":8,"kind":"run","run":{"run_id":100,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-72*time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-72*time.Hour).Format(time.RFC3339) + `","status":"completed"}}` + "\n"
			return os.WriteFile(req.Cache, []byte(line), 0o600)
		}
		return nil
	}

	// Pass 1 with --count 1: history reaches cutoff, completed run 500 is prioritized ahead of
	// in-progress 600, and completed run 100 remains eligible -> status stays "waiting" (2s backfill).
	opts := dashboardOptions{window: dashboardMaximumWindow, count: 1, refresh: 5 * time.Minute}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
		t.Fatalf("pass 1 failed: %v", err)
	}
	state1, err := readDashboardIngestion(t.Context(), cache)
	if err != nil || state1.Status != "waiting" || dashboardNextRefresh(state1, opts.refresh, now) != dashboardBackfillRefresh {
		t.Fatalf("pass 1 dropped to slow refresh while completed run 100 remained queued: status=%s err=%v", state1.Status, err)
	}

	// Pass 2 with --count 1: drains completed run 100; only in_progress run 600 remains ->
	// transitions to "watching" (5m refresh) while keeping 600 in the backlog and preserving day-5 run 50.
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
		t.Fatalf("pass 2 failed: %v", err)
	}
	state2, err := readDashboardIngestion(t.Context(), cache)
	if err != nil || state2.Status != "watching" || dashboardNextRefresh(state2, opts.refresh, now) != opts.refresh {
		t.Fatalf("pass 2 kept fast backfill active for in-progress-only backlog: status=%s err=%v", state2.Status, err)
	}
	backlog, err := readDashboardArtifactBacklog(cache, "octo/api")
	if err != nil || len(backlog) != 1 || nativeScalar(backlog[0]["databaseId"]) != "600" {
		t.Fatalf("expected only in_progress run 600 in backlog, got %v %v", backlog, err)
	}
	retained, err := readDashboardLogCache(shard, "octo/api")
	if err != nil || retained.Enriched["50"] == nil || retained.Enriched["100"] == nil || retained.Enriched["500"] == nil {
		t.Fatalf("date-bounded sparse fetches dropped retained earlier-day cache: keys=%v err=%v", retained.Enriched, err)
	}

	// Verify sparse partitioning splits around acquired run 300 in one --count 5 pass too.
	slicesOut := partitionDashboardSparseSlices(
		[]map[string]any{
			{"databaseId": 500, "workflowDatabaseId": 42},
			{"databaseId": 100, "workflowDatabaseId": 42},
		},
		map[string][]int64{"42": {300}},
	)
	if len(slicesOut) != 2 || nativeScalar(slicesOut[0][0]["databaseId"]) != "500" || nativeScalar(slicesOut[1][0]["databaseId"]) != "100" {
		t.Fatalf("sparse partition did not isolate runs across acquired middle run 300: %v", slicesOut)
	}
}

func TestDashboardSparseSaturationDynamicResliceAndSharedDeadline(t *testing.T) {
	t.Run("intervening-summary", func(t *testing.T) { testDashboardSparseSaturation(t, true, 10) })
	t.Run("intervening-skip-with-callee", func(t *testing.T) { testDashboardSparseSaturation(t, false, 10) })
	t.Run("intervening-skip-at-cap", func(t *testing.T) { testDashboardSparseSaturation(t, false, 2) })
}

func testDashboardSparseSaturation(t *testing.T, interveningSummary bool, count int) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	if !interveningSummary {
		managed := filepath.Join(cache, "logs", dashboardCoordinate("octo/api"))
		writeVerifiedDashboardUsageFixture(t, managed, "octo/api", "200", 1)
		dir := filepath.Join(managed, "run-200")
		if err := os.Rename(filepath.Join(dir, "usage"), filepath.Join(dir, "worker-callee-usage")); err != nil {
			t.Fatal(err)
		}
	}
	baseGH := dashboardTestGH(t, now)
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
			content, err := json.Marshal([]map[string]any{
				{
					"databaseId": 400, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "success",
					"createdAt": now.Add(-time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-time.Hour).Format(time.RFC3339),
					"updatedAt": now.Format(time.RFC3339),
				},
				{
					"databaseId": 200, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "success",
					"createdAt": now.Add(-48 * time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-48 * time.Hour).Format(time.RFC3339),
					"updatedAt": now.Add(-48 * time.Hour).Format(time.RFC3339),
				},
			})
			return string(content), "", err
		}
		return baseGH(ctx, args...)
	}

	// Simulate an unknown intervening run (350) saturating --count 2 on the combined [200,400] span
	// so run 200 is omitted from the first call, then reached by the automatic tighter follow-up slice.
	var spans [][]int64
	logs := func(_ context.Context, req dashboardLogRequest) error {
		spans = append(spans, []int64{req.AfterRunID, req.BeforeRunID})
		if req.Deadline.IsZero() {
			t.Fatal("shared pass acquisition deadline was not propagated to log request")
		}
		if req.Count == 2 {
			// Intervening run 350 spends the other slot, with or without a summary.
			writeVerifiedDashboardUsageFixture(t, req.Directory, "octo/api", "400", 1)
			line := `{"schema_version":8,"kind":"run","run":{"run_id":400,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Format(time.RFC3339) + `","status":"completed"}}` + "\n"
			if interveningSummary {
				line += `{"schema_version":8,"kind":"run","run":{"run_id":350,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-24*time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-24*time.Hour).Format(time.RFC3339) + `","status":"completed"}}` + "\n"
			}
			return os.WriteFile(req.Cache, []byte(line), 0o600)
		}
		if req.AfterRunID < 200 && 200 < req.BeforeRunID {
			writeVerifiedDashboardUsageFixture(t, req.Directory, "octo/api", "200", 1)
			line := `{"schema_version":8,"kind":"run","run":{"run_id":200,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-48*time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-48*time.Hour).Format(time.RFC3339) + `","status":"completed"}}` + "\n"
			return os.WriteFile(req.Cache, []byte(line), 0o600)
		}
		return nil
	}
	opts := dashboardOptions{window: dashboardMaximumWindow, count: count, refresh: 5 * time.Minute}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
		t.Fatalf("collectDashboard failed: %v", err)
	}
	if count == 2 {
		if len(spans) != 1 {
			t.Fatalf("caller retry exceeded the pass run allowance: %v", spans)
		}
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
			t.Fatalf("next pass failed: %v", err)
		}
	}
	if len(spans) != 2 || spans[1][0] != 199 || spans[1][1] != 201 {
		t.Fatalf("saturated span did not dynamically re-slice omitted older run 200: spans=%v", spans)
	}
	backlog, err := readDashboardArtifactBacklog(cache, "octo/api")
	if err != nil || len(backlog) != 0 {
		t.Fatalf("backlog did not drain after dynamic sparse re-slice: %v %v", backlog, err)
	}
}

func TestDashboardMissingWorkflowDoesNotBlockBacklog(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	if err := writeDashboardArtifactBacklog(cache, "octo/api", []map[string]any{{
		"databaseId": 999, "workflowDatabaseId": 999, "attempt": 1, "status": "completed",
		"createdAt": now.Format(time.RFC3339),
	}}); err != nil {
		t.Fatal(err)
	}
	fetched := false
	logs := func(_ context.Context, req dashboardLogRequest) error {
		fetched = req.AfterRunID < 123 && 123 < req.BeforeRunID
		writeVerifiedDashboardUsageFixture(t, req.Directory, "octo/api", "123", 1)
		return nil
	}
	options := dashboardOptions{window: dashboardMaximumWindow, count: 1}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, dashboardTestGH(t, now), logs); err != nil {
		t.Fatal(err)
	}
	attempts, err := readDashboardArtifactState(cache, "octo/api", now.Add(-options.window))
	if err != nil || !fetched || !dashboardAttemptInBackoff(attempts["999:1"], time.Now()) {
		t.Fatalf("missing workflow took the only fetch slot or was not deferred: fetched=%t attempts=%v err=%v", fetched, attempts, err)
	}
}

func TestDashboardArtifactLookupRejectsShrinkingTotalAcrossPages(t *testing.T) {
	reset := time.Now().Add(time.Hour).Unix()
	page1Items := make([]map[string]any, dashboardArtifactLookupPageSize)
	for i := range page1Items {
		page1Items[i] = map[string]any{"name": "other-" + strconv.Itoa(i), "expired": false}
	}
	page1Body, err := json.Marshal(map[string]any{"total_count": 101, "artifacts": page1Items})
	if err != nil {
		t.Fatal(err)
	}
	gh := func(_ context.Context, args ...string) (string, string, error) {
		if args[len(args)-1] == "rate_limit" {
			content, err := json.Marshal(map[string]any{"resources": map[string]any{"core": dashboardQuota{
				Limit: 5000, Used: 10, Remaining: 4990, Reset: reset,
			}}})
			return string(content), "", err
		}
		if strings.Contains(args[len(args)-1], "?page=1&") {
			return string(page1Body), "", nil
		}
		// Unrelated artifact deleted between page 1 and page 2: total shrinks from 101 to 100.
		return `{"total_count":100,"artifacts":[]}`, "", nil
	}
	state := dashboardIngestion{}
	budget, err := newDashboardAcquisition(t.Context(), gh, &state)
	if err != nil {
		t.Fatal(err)
	}
	absent, limited, lookupErr := confirmDashboardUsageAbsent(t.Context(), budget, "octo/api", map[string]any{"databaseId": 777}, 1)
	if absent || limited || lookupErr == nil || !strings.Contains(lookupErr.Error(), "total changed during pagination") {
		t.Fatalf("shrinking total_count across pages must be inconclusive, got absent=%t limited=%t err=%v", absent, limited, lookupErr)
	}
}

func TestDashboardLimitedSliceAllowsOlderBacklogToProgress(t *testing.T) {
	t.Run("matching-summary", func(t *testing.T) { testDashboardLimitedSlice(t, true) })
	t.Run("limited-before-evidence", func(t *testing.T) { testDashboardLimitedSlice(t, false) })
}

func testDashboardLimitedSlice(t *testing.T, summary bool) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
	cache := t.TempDir()
	baseGH := dashboardTestGH(t, now)

	// Seed acquired middle run 300 so runs 500 and 100 execute as separate sparse slices.
	managedDir := filepath.Join(cache, "logs", dashboardCoordinate("octo/api"))
	writeVerifiedDashboardUsageFixture(t, managedDir, "octo/api", "300", 1)
	shard := filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl")
	writeTestFile(t, shard,
		`{"schema_version":8,"kind":"run","run":{"run_id":300,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"`+now.Add(-24*time.Hour).Format(time.RFC3339)+`","updated_at":"`+now.Add(-24*time.Hour).Format(time.RFC3339)+`","status":"completed"}}`+"\n")

	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
			content, err := json.Marshal([]map[string]any{
				{
					"databaseId": 500, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "failure",
					"createdAt": now.Add(-time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-time.Hour).Format(time.RFC3339),
					"updatedAt": now.Format(time.RFC3339),
				},
				{
					"databaseId": 300, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "success",
					"createdAt": now.Add(-24 * time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-24 * time.Hour).Format(time.RFC3339),
					"updatedAt": now.Add(-24 * time.Hour).Format(time.RFC3339),
				},
				{
					"databaseId": 100, "workflowDatabaseId": 42, "attempt": 1,
					"status": "completed", "conclusion": "failure",
					"createdAt": now.Add(-48 * time.Hour).Format(time.RFC3339),
					"startedAt": now.Add(-48 * time.Hour).Format(time.RFC3339),
					"updatedAt": now.Add(-48 * time.Hour).Format(time.RFC3339),
				},
			})
			return string(content), "", err
		}
		return baseGH(ctx, args...)
	}

	// The first slice is interrupted. Its deferred absence check or retry backoff
	// must let run 100 be fetched on the next pass.
	var logSpans [][]int64
	logs := func(_ context.Context, req dashboardLogRequest) error {
		logSpans = append(logSpans, []int64{req.AfterRunID, req.BeforeRunID})
		if req.AfterRunID < 500 && 500 < req.BeforeRunID {
			*req.Limited = true
			if !summary {
				return nil
			}
			line := `{"schema_version":8,"kind":"run","run":{"run_id":500,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Format(time.RFC3339) + `","status":"completed"}}` + "\n"
			return os.WriteFile(req.Cache, []byte(line), 0o600)
		}
		return nil
	}

	opts := dashboardOptions{window: dashboardMaximumWindow, count: 10, refresh: 5 * time.Minute}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
		t.Fatalf("pass 1 failed: %v", err)
	}
	attempts, err := readDashboardArtifactState(cache, "octo/api", now.Add(-dashboardMaximumWindow))
	outcome := attempts["500:1"]
	if err != nil || outcome.NeedsAbsenceCheck != summary || dashboardAttemptInBackoff(outcome, time.Now()) == summary {
		t.Fatalf("pass 1 did not persist the interrupted run's next action: %+v %v", attempts, err)
	}
	if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
		t.Fatalf("pass 2 failed: %v", err)
	}
	if len(logSpans) != 2 || logSpans[1][0] >= 100 || 100 >= logSpans[1][1] {
		t.Fatalf("pass 2 re-ran logs for 500 instead of retiring it first and draining 100: spans=%v", logSpans)
	}
	attempts, err = readDashboardArtifactState(cache, "octo/api", now.Add(-dashboardMaximumWindow))
	if err != nil || attempts["500:1"].TerminalNoUsage != summary || !attempts["100:1"].TerminalNoUsage {
		t.Fatalf("older run and only conclusively checked attempts should be terminal: %+v %v", attempts, err)
	}
	backlog, err := readDashboardArtifactBacklog(cache, "octo/api")
	if err != nil || (summary && len(backlog) != 0) ||
		(!summary && (len(backlog) != 1 || nativeScalar(backlog[0]["databaseId"]) != "500")) {
		t.Fatalf("backlog did not retain only work still awaiting a retry: %v %v", backlog, err)
	}
}

func TestDashboardArtifactStateCompactsSupersededAttemptsBeforeRunCap(t *testing.T) {
	cache := t.TempDir()
	created := time.Now().UTC().Format(time.RFC3339)
	state := map[string]dashboardAttemptOutcome{
		"1:1": {RunID: "1", Attempt: 1, CreatedAt: created, TerminalNoUsage: true},
	}
	for attempt := 1; attempt <= dashboardRetainedRunBudget; attempt++ {
		state[dashboardAttemptKey("2", attempt)] = dashboardAttemptOutcome{RunID: "2", Attempt: attempt, CreatedAt: created, TerminalNoUsage: true}
	}
	if err := writeDashboardArtifactState(cache, "octo/api", state, time.Time{}); err != nil {
		t.Fatal(err)
	}
	retained, err := readDashboardArtifactState(cache, "octo/api", time.Time{})
	newest := dashboardAttemptKey("2", dashboardRetainedRunBudget)
	if err != nil || len(retained) != 2 || !retained["1:1"].TerminalNoUsage || !retained[newest].TerminalNoUsage {
		t.Fatalf("want oldest run and latest rerun receipt, got %d entries, oldest=%v latest=%v err=%v",
			len(retained), retained["1:1"], retained[newest], err)
	}
}

func TestDashboardCalleeUsageWaitsForCompletedCallerFetch(t *testing.T) {
	managed := t.TempDir()
	writeVerifiedDashboardUsageFixture(t, managed, "octo/api", "123", 1)
	runDir := filepath.Join(managed, "run-123")
	if err := os.Rename(filepath.Join(runDir, "usage"), filepath.Join(runDir, "worker-callee-usage")); err != nil {
		t.Fatal(err)
	}
	run := map[string]any{"databaseId": 123, "attempt": 1, "status": "completed"}
	p := dashboardRetireParams{
		repository: "octo/api", managedDir: managed, eligibleQueue: []map[string]any{run},
		reached:       map[string]bool{"123": true},
		priorEnriched: map[string]map[string]any{"123": {"status": "in_progress", "run_attempt": 1}},
	}
	pending, _, err := retireDashboardBacklog(t.Context(), p)
	if err != nil || len(pending) != 1 {
		t.Fatalf("incomplete caller fetch must not retire callee-only usage: pending=%v err=%v", pending, err)
	}
	p.checked = map[string]bool{"123": true}
	pending, _, err = retireDashboardBacklog(t.Context(), p)
	if err != nil || len(pending) != 0 {
		t.Fatalf("a completed fetch can retire verified callee-only usage: pending=%v err=%v", pending, err)
	}
}

func TestDashboardRound2EdgeContracts(t *testing.T) {
	t.Run("progress-skipped-does-not-mark-slice-limited", func(t *testing.T) {
		limited := false
		err := streamDashboardLogs(t.Context(), dashboardLogRequest{
			Count:   1,
			Limited: &limited,
		}, nil, func(_ context.Context, _ []string, output io.Writer) error {
			_, writeErr := io.WriteString(output,
				"{\"type\":\"progress\",\"stage\":\"skipped\"}\n{\"type\":\"summary\",\"data\":{\"runs\":[{\"run_id\":901}]}}\n{\"type\":\"complete\"}\n")
			return writeErr
		})
		if err != nil {
			t.Fatalf("streamDashboardLogs failed: %v", err)
		}
		if limited {
			t.Fatal("ordinary progress/skipped event should not mark slice limited")
		}
	})

	t.Run("quota-probe-deadline-treated-as-limited-not-failure", func(t *testing.T) {
		gh := func(ctx context.Context, args ...string) (string, string, error) {
			<-ctx.Done()
			return "", "", ctx.Err()
		}
		budget := &dashboardAcquisition{
			gh:              gh,
			reset:           time.Now().Add(time.Hour).Unix(),
			initialCeiling:  500,
			ceiling:         500,
			acquireDeadline: time.Now().Add(20 * time.Millisecond),
			state:           &dashboardIngestion{},
		}
		absent, quotaLimited, err := confirmDashboardUsageAbsent(t.Context(), budget, "octo/api", map[string]any{"databaseId": 888}, 1)
		if absent || !quotaLimited || err != nil {
			t.Fatalf("deadline expiry during quota probe must report quotaLimited=true err=nil, got absent=%t limited=%t err=%v", absent, quotaLimited, err)
		}
	})

	t.Run("reslice-respects-count-limit-and-carries-overflow-to-next-pass", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Second).Add(-time.Second)
		cache := t.TempDir()
		baseGH := dashboardTestGH(t, now)
		gh := func(ctx context.Context, args ...string) (string, string, error) {
			if len(args) >= 2 && args[0] == "run" && args[1] == "list" {
				content, err := json.Marshal([]map[string]any{
					{"databaseId": 400, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success", "createdAt": now.Add(-time.Hour).Format(time.RFC3339), "updatedAt": now.Format(time.RFC3339)},
					{"databaseId": 200, "workflowDatabaseId": 42, "attempt": 1, "status": "completed", "conclusion": "success", "createdAt": now.Add(-48 * time.Hour).Format(time.RFC3339), "updatedAt": now.Add(-48 * time.Hour).Format(time.RFC3339)},
				})
				return string(content), "", err
			}
			return baseGH(ctx, args...)
		}
		calls := 0
		logs := func(_ context.Context, req dashboardLogRequest) error {
			calls++
			if calls == 1 {
				writeVerifiedDashboardUsageFixture(t, req.Directory, "octo/api", "400", 1)
				lines := strings.Join([]string{
					`{"schema_version":8,"kind":"run","run":{"run_id":400,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Format(time.RFC3339) + `","status":"completed"}}`,
					`{"schema_version":8,"kind":"run","run":{"run_id":350,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-24*time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-24*time.Hour).Format(time.RFC3339) + `","status":"completed"}}`,
				}, "\n") + "\n"
				return os.WriteFile(req.Cache, []byte(lines), 0o600)
			}
			writeVerifiedDashboardUsageFixture(t, req.Directory, "octo/api", "200", 1)
			line := `{"schema_version":8,"kind":"run","run":{"run_id":200,"run_attempt":"1","repository":"octo/api","workflow_path":".github/workflows/agent.lock.yml","created_at":"` + now.Add(-48*time.Hour).Format(time.RFC3339) + `","updated_at":"` + now.Add(-48*time.Hour).Format(time.RFC3339) + `","status":"completed"}}` + "\n"
			return os.WriteFile(req.Cache, []byte(line), 0o600)
		}
		// With --count 2, pass 1 already processed 2 returned runs (400 + intervening 350), so
		// run 200 must carry into pass 2 instead of exceeding --count in pass 1.
		opts := dashboardOptions{window: dashboardMaximumWindow, count: 2, refresh: 5 * time.Minute}
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
			t.Fatalf("pass 1 failed: %v", err)
		}
		if calls != 1 {
			t.Fatalf("pass 1 exceeded --count 2 by issuing %d log calls", calls)
		}
		backlog, err := readDashboardArtifactBacklog(cache, "octo/api")
		if err != nil || len(backlog) != 1 || nativeScalar(backlog[0]["databaseId"]) != "200" {
			t.Fatalf("run 200 was not carried to pass 2: %v %v", backlog, err)
		}
		if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, opts, gh, logs); err != nil {
			t.Fatalf("pass 2 failed: %v", err)
		}
		if backlog, err = readDashboardArtifactBacklog(cache, "octo/api"); err != nil || len(backlog) != 0 {
			t.Fatalf("pass 2 did not drain carried run 200: %v %v", backlog, err)
		}
	})

	t.Run("terminal-attempts-filtered-before-backlog-cap", func(t *testing.T) {
		now := time.Now().UTC()
		pending := make([]map[string]any, dashboardArtifactBacklogLimit)
		for i := range pending {
			pending[i] = map[string]any{"databaseId": i + 1, "attempt": 1, "createdAt": now.Add(-time.Hour).Format(time.RFC3339)}
		}
		discovered := []map[string]any{
			{"databaseId": dashboardArtifactBacklogLimit + 10, "attempt": 1, "createdAt": now.Format(time.RFC3339)},
		}
		attempts := map[string]dashboardAttemptOutcome{
			dashboardAttemptKey(strconv.Itoa(dashboardArtifactBacklogLimit+10), 1): {
				RunID: strconv.Itoa(dashboardArtifactBacklogLimit + 10), Attempt: 1, TerminalNoUsage: true,
			},
		}
		queue := dashboardArtifactQueue(
			filterNonTerminalDashboardRuns(pending, attempts),
			filterNonTerminalDashboardRuns(discovered, attempts),
			nil,
			now.Add(-dashboardMaximumWindow),
		)
		if len(queue) != dashboardArtifactBacklogLimit || nativeScalar(queue[len(queue)-1]["databaseId"]) != "1" {
			t.Fatalf("rediscovered terminal attempt evicted oldest pending run: len=%d oldest=%s", len(queue), nativeScalar(queue[len(queue)-1]["databaseId"]))
		}
	})
}
