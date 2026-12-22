package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func dashboardTestGH(t *testing.T, now time.Time) ghExecutor {
	t.Helper()
	reset := time.Now().Add(time.Hour).Unix()
	return withMinimumRuntime(func(_ context.Context, args ...string) (string, string, error) {
		encode := func(value any) (string, string, error) {
			content, err := json.Marshal(value)
			return string(content), "", err
		}
		repository := "octo/api"
		for index, arg := range args {
			if arg == "--repo" && index+1 < len(args) {
				repository = strings.TrimPrefix(args[index+1], "github.com/")
			}
		}
		if args[0] == "repo" {
			if len(args) > 2 && args[2] != "--json" {
				repository = strings.TrimPrefix(args[2], "github.com/")
			}
			return encode(map[string]any{"nameWithOwner": repository, "url": "https://github.com/" + repository, "id": "R_" + repository})
		}
		switch args[0] + " " + args[1] {
		case "aw logs":
			if !reflect.DeepEqual(args, []string{"aw", "logs", "--help"}) {
				t.Fatalf("unexpected gh-aw command: %v", args)
			}
			return "", "--format jsonl", nil
		case "api --hostname":
			if args[len(args)-1] == "repos/octo/api/contents/work-queue.jsonl?ref=work-queue" {
				return `{"version":6,"id":"a","previous":null,"operations":[{"kind":"Work","work_id":"w"},{"kind":"Claim","work_id":"w","claim_id":"c"}]}`, "", nil
			}
			if args[len(args)-1] == "rate_limit" {
				return encode(map[string]any{"resources": map[string]any{"core": dashboardQuota{
					Limit: 5000, Remaining: 5000, Reset: reset,
				}}})
			}
			if strings.Contains(args[len(args)-1], "/artifacts") {
				return `{"total_count":0,"artifacts":[]}`, "", nil
			}
			return `{"total_count":0,"workflow_runs":[]}`, "", nil
		case "aw list":
			return encode([]map[string]any{{"workflow": "agent", "engine_id": "copilot", "compiled": "Yes"}})
		case "workflow list":
			return encode([]dashboardWorkflow{{42, "Agent", ".github/workflows/agent.lock.yml", "active"},
				{43, "Tests", ".github/workflows/tests.yml", "active"}})
		case "run list":
			return encode([]map[string]any{
				{"databaseId": 123, "workflowDatabaseId": 42, "workflowName": "Agent", "attempt": 1,
					"createdAt": now.Add(-time.Hour).Format(time.RFC3339Nano), "startedAt": now.Add(-time.Hour).Format(time.RFC3339Nano),
					"updatedAt": now.Format(time.RFC3339Nano),
					"status":    "in_progress", "conclusion": "", "displayTitle": "Agent work", "event": "schedule",
					"url": "https://github.com/" + repository + "/actions/runs/123"},
				{"databaseId": 124, "workflowDatabaseId": 43, "attempt": 1, "createdAt": now.Format(time.RFC3339Nano)},
			})
		default:
			t.Fatalf("unexpected GitHub command: %v", args)
			return "", "", nil
		}
	})
}

func dashboardTestLogs(t *testing.T) dashboardLogsCollector {
	t.Helper()
	return func(_ context.Context, request dashboardLogRequest) error {
		if request.Count < 1 || request.Directory == "" || request.StartDate == "" {
			t.Fatalf("unbounded log request: %+v", request)
		}
		content, err := json.Marshal(map[string]any{
			"schema_version": 5, "kind": "run",
			"run": map[string]any{"run_id": 123, "run_attempt": "1", "repository": request.Repository,
				"updated_at": time.Now().UTC().Format(time.RFC3339Nano), "status": "completed",
				"agent_id": "copilot", "engine_id": "copilot", "model_id": "old", "resolved_model": "observed",
				"token_usage_summary": map[string]any{"total_aic": 2.5, "total_input_tokens": 100}},
		})
		if err != nil {
			return err
		}
		return os.WriteFile(request.Cache, append(content, '\n'), 0o600)
	}
}

func TestDashboardValidationBeforeCollection(t *testing.T) {
	for _, args := range [][]string{
		{"--repo", "octo/*"}, {"--repo", "octo/../api"}, {"--repo", "evil.example/octo/api"},
		{"--repo", "octo/api", "--window", "169h"}, {"--repo", "octo/api", "--duration", "0s"},
		{"--repo", "octo/api", "--count", "0"}, {"--repo", "octo/api", "--count", "1001"},
		{"--repo", "octo/api", "--listen", "0.0.0.0:8080"}, {"--repo", "octo/api", "--refresh", "1s"},
		{"--repo", "octo/api", "--repo", "octo/web", "--logs-dir", "."},
		{"--server-executable", "server"},
		{"--ui-managed"},
		{"--logs-dir", "."},
		{"--session-archive"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			gh := func(context.Context, ...string) (string, string, error) {
				t.Fatal("invalid input must not contact GitHub")
				return "", "", nil
			}
			logs := func(context.Context, dashboardLogRequest) error {
				t.Fatal("invalid input must not collect")
				return nil
			}
			cmd := dashboardCommand("test", gh, logs)
			cmd.SilenceErrors, cmd.SilenceUsage = true, true
			cmd.SetArgs(args)
			if err := cmd.ExecuteContext(t.Context()); err == nil {
				t.Fatal("invalid command accepted")
			}
		})
	}
}

func TestDashboardRepositoryResolution(t *testing.T) {
	cmd := &cobra.Command{}
	options := &dashboardOptions{window: dashboardMaximumDuration, count: 200}
	repositories, first, err := resolveDashboardOptions(cmd, options, dashboardTestGH(t, time.Now()))
	if err != nil || !reflect.DeepEqual(repositories, []string{"octo/api"}) {
		t.Fatalf("current repository resolution: %v %v", repositories, err)
	}
	options.repositories = []string{"OCTO/API", "octo/api"}
	repositories, second, err := resolveDashboardOptions(cmd, options, nil)
	if err != nil || first != second || !reflect.DeepEqual(repositories, []string{"octo/api"}) {
		t.Fatalf("explicit repository scope was not canonical/deduplicated: %v %v", repositories, err)
	}
	if options.localRepository != "octo/api" {
		t.Fatalf("current checkout repository was not recorded: %q", options.localRepository)
	}
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join(".github", "aw", "logs"), 0o700); err != nil {
		t.Fatal(err)
	}
	remote := &dashboardOptions{window: dashboardMaximumDuration, count: 200, repositories: []string{"Remote/Target"}}
	repositories, _, err = resolveDashboardOptions(cmd, remote, dashboardTestGH(t, time.Now()))
	if err != nil || !reflect.DeepEqual(repositories, []string{"remote/target"}) || remote.localRepository != "octo/api" {
		t.Fatalf("explicit remote target was not separated from the checkout: %v %q %v", repositories, remote.localRepository, err)
	}
	failing := func(context.Context, ...string) (string, string, error) { return "", "", errors.New("not a checkout") }
	outside := &dashboardOptions{window: dashboardMaximumDuration, count: 200, repositories: []string{"remote/target"}}
	if _, _, err := resolveDashboardOptions(cmd, outside, failing); err != nil || outside.localRepository != "" {
		t.Fatalf("explicit remote target must not require a GitHub checkout: %q %v", outside.localRepository, err)
	}
}

func TestDashboardCollectionCanonicalQueriesAndRefresh(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second)
	cache := filepath.Join(t.TempDir(), "private cache #1")
	options := dashboardOptions{window: dashboardMaximumDuration, count: 200}
	repositories := []string{"octo/api", "octo/web"}
	if _, err := collectDashboard(t.Context(), repositories, cache, options, dashboardTestGH(t, now), dashboardTestLogs(t)); err != nil {
		t.Fatal(err)
	}
	metadata, err := collectDashboard(t.Context(), repositories, cache, options, dashboardTestGH(t, now), dashboardTestLogs(t))
	if err != nil {
		t.Fatal(err)
	}
	if metadata["completeness"] != "partial" {
		t.Fatal("bounded evidence must remain partial")
	}
	for _, repo := range readDashboardPublishedCollection(t, cache, "repositories") {
		if repo["name"] == "api" {
			if repo["workQueueStatus"] != "observed" || nativeNumber(repo["workQueueItems"]) != 1 ||
				nativeNumber(repo["workQueueClaims"]) != 1 || nativeNumber(repo["workQueueFinished"]) != 0 {
				t.Fatalf("queue activity not preserved: %v", repo)
			}
		} else if repo["workQueueStatus"] != "unavailable" || repo["workQueueItems"] != nil {
			t.Fatalf("missing ledger counted as observed: %v", repo)
		}
	}
	runs := readDashboardPublishedCollection(t, cache, "runs")
	if len(runs) != 2 {
		t.Fatalf("repository-scoped IDs collided or ordinary Actions were counted: %v", runs)
	}
	for _, run := range runs {
		if run["status"] != "in_progress" || run["aicTotal"] != 2.5 || run["resolvedModel"] != "observed" {
			t.Fatalf("current GitHub state must win over cached enrichment: %v", run)
		}
		if run["outputTokens"] != nil {
			t.Fatal("missing usage was fabricated")
		}
	}
	if _, err := readDashboardStatus(t.Context(), cache, []string{"octo/api"}); err == nil {
		t.Fatal("shared cache scope widened or narrowed without rejection")
	}
	before, err := readDashboardArtifactBatch(t.Context(), cache)
	if err != nil {
		t.Fatal(err)
	}
	fail := func(context.Context, dashboardLogRequest) error { return errors.New("unavailable") }
	// Enriched runs leave the artifact backlog; drop the shards so logs are requested again.
	for _, repository := range repositories {
		if err := os.Remove(filepath.Join(cache, dashboardCoordinate(repository)+".jsonl")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := collectDashboard(t.Context(), repositories, cache, options, dashboardTestGH(t, now), fail); err == nil {
		t.Fatal("failed collection did not propagate")
	}
	after, err := readDashboardArtifactBatch(t.Context(), cache)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("failed collection modified the previous snapshot")
	}
	updated, err := collectDashboard(t.Context(), repositories, cache, options, dashboardTestGH(t, now), dashboardTestLogs(t))
	if err != nil || updated["createdAt"] == metadata["createdAt"] {
		t.Fatalf("refresh did not commit a fresh observation: %v", err)
	}
	status, err := readDashboardStatus(t.Context(), cache, repositories)
	if err != nil || status["createdAt"] != updated["createdAt"] {
		t.Fatalf("refresh metadata is not atomically visible: %v %v", status, err)
	}
}

func TestDashboardRepositoryAccessFailureExplainsRecovery(t *testing.T) {
	base := dashboardTestGH(t, time.Now())
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if args[0] == "api" {
			return base(ctx, args...)
		}
		return "", "", errors.New("private upstream diagnostic")
	}
	logs := func(context.Context, dashboardLogRequest) error {
		t.Fatal("repository access failure must not collect artifacts")
		return nil
	}
	_, err := collectDashboard(t.Context(), []string{"octo/api"}, t.TempDir(),
		dashboardOptions{window: dashboardMaximumDuration, count: 2}, gh, logs)
	if err == nil || !strings.Contains(err.Error(), "gh auth status --hostname github.com") ||
		!strings.Contains(err.Error(), "octo/api") || strings.Contains(err.Error(), "private upstream diagnostic") {
		t.Fatalf("repository failure lost safe recovery instructions: %v", err)
	}
}

func TestDashboardCacheFailsClosed(t *testing.T) {
	cache := t.TempDir()
	options := dashboardOptions{window: dashboardMaximumDuration, count: 2}
	for _, name := range []string{"foreign database", "locked collector"} {
		t.Run(name, func(t *testing.T) {
			directory := filepath.Join(cache, name)
			if err := os.Mkdir(directory, 0o700); err != nil {
				t.Fatal(err)
			}
			if name == "foreign database" {
				writeTestFile(t, filepath.Join(directory, "inventory-sources.json"), "operator data")
			} else {
				if err := os.Mkdir(filepath.Join(directory, "collection.lock"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			gh := func(context.Context, ...string) (string, string, error) {
				t.Fatal("must fail before remote reads")
				return "", "", nil
			}
			if _, err := collectDashboard(t.Context(), []string{"octo/api"}, directory, options, gh, nil); err == nil {
				t.Fatal("unsafe cache accepted")
			}
		})
	}
}

func TestDashboardRejectsSubcommandsBeforeCollection(t *testing.T) {
	for _, args := range [][]string{
		{"status"}, {"refresh"}, {"prompt", "runs-table"}, {"run"},
		{"run", "cancel", "123"}, {"run", "rerun", "123"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			gh := func(context.Context, ...string) (string, string, error) {
				t.Fatal("removed subcommands must not contact GitHub")
				return "", "", nil
			}
			logs := func(context.Context, dashboardLogRequest) error {
				t.Fatal("removed subcommands must not collect")
				return nil
			}
			cache := t.TempDir()
			cmd := dashboardCommand("test", gh, logs)
			cmd.SilenceErrors, cmd.SilenceUsage = true, true
			cmd.SetOut(&bytes.Buffer{})
			cmd.SetArgs(append(args, "--repo", "octo/api", "--cache-dir", cache))
			if err := cmd.ExecuteContext(t.Context()); err == nil {
				t.Fatal("removed subcommand accepted")
			}
			entries, err := os.ReadDir(cache)
			if err != nil || len(entries) != 0 {
				t.Fatalf("removed subcommand changed the cache: %v %v", entries, err)
			}
		})
	}
}

func TestDashboardHelpExposesServingAndOneShotCollection(t *testing.T) {
	cmd := dashboardCommand("test", nil, nil)
	if len(cmd.Commands()) != 1 || cmd.Commands()[0].Name() != "collect" {
		t.Fatal("dashboard must expose only the one-shot collect subcommand")
	}
	output := &bytes.Buffer{}
	cmd.SetOut(output)
	cmd.SetArgs([]string{"--help"})
	if err := cmd.ExecuteContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "collect") {
		t.Fatalf("dashboard help omits one-shot collection: %s", output)
	}
	for _, flag := range []string{"--repo", "--refresh", "--listen"} {
		if !strings.Contains(output.String(), flag) {
			t.Fatalf("dashboard help lost serving option %s", flag)
		}
	}
}

func TestDashboardServerAssetsRequireCompleteBundle(t *testing.T) {
	files := []string{"cao-dashboard", "site/index.html", "site/dashboard.json",
		"site/src/agent/queries.generated.json", "site/src/data/queries/database.json",
		"site/src/agent/catalog.generated.json", "site/src/agent/mcp-contract.json"}
	for _, missing := range append([]string{""}, files...) {
		t.Run(missing, func(t *testing.T) {
			directory := t.TempDir()
			for _, name := range files {
				if name != missing {
					writeTestFile(t, filepath.Join(directory, filepath.FromSlash(name)), "{}")
				}
			}
			_, _, cleanup, err := dashboardServerAssets(dashboardOptions{
				server: filepath.Join(directory, "cao-dashboard"), site: filepath.Join(directory, "site"),
			})
			if cleanup != nil {
				defer cleanup()
			}
			if missing == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), filepath.Base(missing)) {
				t.Fatalf("missing bundled resource %s was not rejected: %v", missing, err)
			}
		})
	}
}

func TestDashboardLogCacheRejectsCrossScopeAndUnknownVersions(t *testing.T) {
	validV8 := `{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":100}}` + "\n"
	for _, content := range []string{
		`{"schema_version":5,"kind":"run","run":{"repository":"other/api","run_id":123}}`,
		validV8 + `{"schema_version":3,"kind":"run","run":{"repository":"octo/api","run_id":123}}`,
		validV8 + `{"schema_version":9,"kind":"run","run":{"repository":"octo/api","run_id":123}}`,
		validV8 + `{"schema_version":9,"kind":"output_lifecycle","lifecycle":{"id":"lc-future"}}`,
		validV8 + `{"schema_version":99,"kind":"run","run":{"repository":"octo/api","run_id":123}}`,
		strings.TrimSpace(validV8) + ` {}`,
		`{not JSON}`,
	} {
		filename := filepath.Join(t.TempDir(), "logs.jsonl")
		writeTestFile(t, filename, content)
		cached, err := readDashboardLogCache(filename, "octo/api")
		if err == nil {
			t.Fatalf("accepted invalid cache: %s", content)
		}
		if len(cached.Enriched) != 0 || len(cached.Runs) != 0 || len(cached.SafeOutputs) != 0 {
			t.Fatalf("rejected cache leaked records: %+v", cached)
		}
	}
}

func TestDashboardLogCacheAcceptsCurrentSchemaVersions(t *testing.T) {
	lines := []string{
		`{"schema_version":2,"kind":"run","run":{"repository":"octo/api","run_id":102,"run_attempt":"1","aic":1.5}}`,
		`{"schema_version":4,"kind":"run","run":{"repository":"octo/api","run_id":104,"run_attempt":"1","aic":2.5}}`,
		`{"schema_version":5,"kind":"run","run":{"repository":"octo/api","run_id":105,"run_attempt":"1","aic":3.5}}`,
		`{"schema_version":6,"kind":"run","run":{"repository":"octo/api","run_id":106,"run_attempt":"1","steering_notices":[{"id":"n1"}],"steering_deliveries":[{"notice_id":"n1","conversation_id":"c1"}]}}`,
		`{"schema_version":7,"kind":"output_lifecycle","lifecycle":{"id":"lc-1","kind":"issue"}}`,
		`{"schema_version":7,"kind":"run","run":{"repository":"octo/api","run_id":107,"run_attempt":"1","aic":4.5}}`,
		`{"schema_version":8,"kind":"github_api_rate_limit","rate_limit":{"total_requests_made":3}}`,
		`{"schema_version":8,"kind":"workflow_runs","request":{"host":"github.com","repository":"octo/api"},"payload":[{"databaseId":108,"updatedAt":"2026-12-06T09:00:00Z"}]}`,
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":108,"type":"create_issue","url":"https://github.com/octo/api/issues/1"}}`,
		`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":108,"run_attempt":"1","aic":null,"aic_coverage":"unavailable"}}`,
		`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":109,"run_attempt":"1","aic":0,"aic_coverage":"available"}}`,
	}
	filename := filepath.Join(t.TempDir(), "logs.jsonl")
	writeTestFile(t, filename, strings.Join(lines, "\n")+"\n")
	cached, err := readDashboardLogCache(filename, "octo/api")
	if err != nil {
		t.Fatalf("rejected supported gh-aw cache versions: %v", err)
	}
	if len(cached.Enriched) != 7 || len(cached.Runs) != 1 || len(cached.SafeOutputs) != 1 {
		t.Fatalf("unexpected cache counts: enriched=%d runs=%d safe_outputs=%d",
			len(cached.Enriched), len(cached.Runs), len(cached.SafeOutputs))
	}
	if notices, ok := cached.Enriched["106"]["steering_notices"].([]any); !ok || len(notices) != 1 {
		t.Fatalf("v6 steering_notices lost: %+v", cached.Enriched["106"])
	}
	if deliveries, ok := cached.Enriched["106"]["steering_deliveries"].([]any); !ok || len(deliveries) != 1 {
		t.Fatalf("v6 steering_deliveries lost: %+v", cached.Enriched["106"])
	}
	if cached.Enriched["108"]["aic_coverage"] != "unavailable" || cached.Enriched["108"]["aic"] != nil {
		t.Fatalf("v8 unavailable aic fields altered: %+v", cached.Enriched["108"])
	}
	if cached.Enriched["109"]["aic_coverage"] != "available" || nativeNumber(cached.Enriched["109"]["aic"]) != 0 {
		t.Fatalf("v8 zero aic fields altered: %+v", cached.Enriched["109"])
	}
}

func TestDashboardLogCacheReplacesRepeatedSafeOutputItemsPerRun(t *testing.T) {
	now := time.Date(2026, 12, 11, 1, 15, 0, 0, time.UTC)
	pass1 := strings.Join([]string{
		`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"in_progress","created_at":"2026-12-11T01:10:00Z","started_at":"2026-12-11T01:10:05Z","updated_at":"2026-12-11T01:11:30Z","safe_outputs":[{"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"},{"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:22.000Z"}]}}`,
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"}}`,
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:22.000Z"}}`,
	}, "\n") + "\n"
	pass2 := pass1 + strings.Join([]string{
		// Newer pass appends the updated run and repeats its safe-output items.
		`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-11T01:10:00Z","started_at":"2026-12-11T01:10:05Z","updated_at":"2026-12-11T01:12:02Z","safe_outputs":[{"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"},{"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:22.000Z"}]}}`,
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"}}`,
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:22.000Z"}}`,
		// A stale run observation arriving later must not replace or append safe outputs.
		`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"in_progress","created_at":"2026-12-11T01:10:00Z","started_at":"2026-12-11T01:10:05Z","updated_at":"2026-12-11T01:11:00Z"}}`,
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/999","number":999,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:10:50.000Z"}}`,
		// A newer attempt clears the previous attempt's retained safe-output items.
		`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":102,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","created_at":"2026-12-11T01:10:00Z","updated_at":"2026-12-11T01:11:00Z"}}`,
		`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":102,"status":"success","type":"add_labels","number":8,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:10:55.000Z"}}`,
		`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":102,"run_attempt":"2","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","created_at":"2026-12-11T01:10:00Z","updated_at":"2026-12-11T01:13:00Z"}}`,
	}, "\n") + "\n"

	hydrate := func(content string, status string, updatedAt string) map[string][]map[string]any {
		t.Helper()
		filename := filepath.Join(t.TempDir(), "logs.jsonl")
		writeTestFile(t, filename, content)
		cached, err := readDashboardLogCache(filename, "octo/api")
		if err != nil {
			t.Fatalf("readDashboardLogCache: %v", err)
		}
		if len(cached.SafeOutputs) != 2 {
			t.Fatalf("expected 2 retained safe_output_item rows, got %d: %+v", len(cached.SafeOutputs), cached.SafeOutputs)
		}
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api",
			GithubID:   "R_octo_api",
			Workflows:  []dashboardWorkflow{{ID: 42, Name: "Check", Path: ".github/workflows/check.lock.yml", State: "active"}},
			Runs: []map[string]any{{
				"databaseId": 101, "workflowDatabaseId": 42, "workflowName": "Check",
				"displayTitle": "Check", "status": status, "conclusion": "success",
				"event": "schedule", "headBranch": "main", "headSha": "abc123",
				"createdAt": "2026-12-11T01:10:00Z", "startedAt": "2026-12-11T01:10:05Z",
				"updatedAt": updatedAt, "url": "https://github.com/octo/api/actions/runs/101", "attempt": 1,
			}},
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
		return hydrated
	}

	first := hydrate(pass1, "in_progress", "2026-12-11T01:11:30Z")
	second := hydrate(pass2, "completed", "2026-12-11T01:12:02Z")

	if len(first["outputLifecycles"]) != 2 || len(second["outputLifecycles"]) != 2 {
		t.Fatalf("expected 2 outputLifecycles per pass, got pass1=%d pass2=%d",
			len(first["outputLifecycles"]), len(second["outputLifecycles"]))
	}
	byType := func(rows []map[string]any) map[string]map[string]any {
		index := map[string]map[string]any{}
		for _, row := range rows {
			index[nativeText(row["safeOutputType"])] = row
		}
		return index
	}
	firstByType, secondByType := byType(first["outputLifecycles"]), byType(second["outputLifecycles"])
	for _, outputType := range []string{"create_issue", "add_labels"} {
		if firstByType[outputType]["id"] != secondByType[outputType]["id"] ||
			firstByType[outputType]["deliveryEvidenceId"] != secondByType[outputType]["deliveryEvidenceId"] {
			t.Fatalf("%s lifecycle drifted across passes:\npass1=%+v\npass2=%+v",
				outputType, firstByType[outputType], secondByType[outputType])
		}
	}
	addLabelsAudits := 0
	for _, row := range second["audits"] {
		if row["type"] == "safe_output.result" && row["safeOutputType"] == "add_labels" {
			addLabelsAudits++
		}
	}
	if addLabelsAudits != 1 {
		t.Fatalf("expected 1 add_labels audit row after repeated pass, got %d", addLabelsAudits)
	}
}

func TestDashboardLogCacheSafeOutputEdgeCases(t *testing.T) {
	now := time.Date(2026, 12, 11, 1, 15, 0, 0, time.UTC)

	t.Run("leading item before first run is replaced by trailing item", func(t *testing.T) {
		content := strings.Join([]string{
			`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"}}`,
			`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","updated_at":"2026-12-11T01:11:30Z","safe_outputs":[{"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"}]}}`,
			`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"}}`,
		}, "\n") + "\n"
		filename := filepath.Join(t.TempDir(), "logs.jsonl")
		writeTestFile(t, filename, content)
		cached, err := readDashboardLogCache(filename, "octo/api")
		if err != nil {
			t.Fatalf("readDashboardLogCache: %v", err)
		}
		if len(cached.SafeOutputs) != 1 {
			t.Fatalf("expected 1 safe_output_item after item->run->item, got %d", len(cached.SafeOutputs))
		}
	})

	t.Run("interrupted partial append falls back to complete nested safe_outputs", func(t *testing.T) {
		content := strings.Join([]string{
			`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-11T01:10:00Z","started_at":"2026-12-11T01:10:05Z","updated_at":"2026-12-11T01:12:02Z","safe_outputs":[{"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"},{"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:22.000Z"}]}}`,
			// Only the first of two safe_output_item records landed before an interrupted append.
			`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"}}`,
		}, "\n") + "\n"
		filename := filepath.Join(t.TempDir(), "logs.jsonl")
		writeTestFile(t, filename, content)
		cached, err := readDashboardLogCache(filename, "octo/api")
		if err != nil {
			t.Fatalf("readDashboardLogCache: %v", err)
		}
		if len(cached.SafeOutputs) != 0 {
			t.Fatalf("expected truncated safe_output_item prefix to be omitted, got %d", len(cached.SafeOutputs))
		}
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api",
			GithubID:   "R_octo_api",
			Workflows:  []dashboardWorkflow{{ID: 42, Name: "Check", Path: ".github/workflows/check.lock.yml", State: "active"}},
			Runs: []map[string]any{{
				"databaseId": 101, "workflowDatabaseId": 42, "workflowName": "Check",
				"displayTitle": "Check", "status": "completed", "conclusion": "success",
				"event": "schedule", "headBranch": "main", "headSha": "abc123",
				"createdAt": "2026-12-11T01:10:00Z", "startedAt": "2026-12-11T01:10:05Z",
				"updatedAt": "2026-12-11T01:12:02Z", "url": "https://github.com/octo/api/actions/runs/101", "attempt": 1,
			}},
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
		if len(hydrated["outputLifecycles"]) != 2 {
			t.Fatalf("expected both safe outputs from nested run.safe_outputs, got %d", len(hydrated["outputLifecycles"]))
		}
	})

	t.Run("empty replacement frees retained safe-output budget", func(t *testing.T) {
		var lines strings.Builder
		lines.WriteString(`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":1,"run_attempt":"1","updated_at":"2026-12-11T01:10:00Z"}}` + "\n")
		for range 9999 {
			lines.WriteString(`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":1,"status":"success","type":"add_labels"}}` + "\n")
		}
		lines.WriteString(`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":2,"run_attempt":"1","updated_at":"2026-12-11T01:10:00Z","safe_outputs":[{"status":"success","type":"add_labels"}]}}` + "\n")
		lines.WriteString(`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":2,"status":"success","type":"add_labels"}}` + "\n")
		// Newer observation for run 2 has no safe outputs, freeing its slot in the 10,000 budget.
		lines.WriteString(`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":2,"run_attempt":"1","updated_at":"2026-12-11T01:11:00Z"}}` + "\n")
		lines.WriteString(`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":3,"run_attempt":"1","updated_at":"2026-12-11T01:11:00Z","safe_outputs":[{"status":"success","type":"add_labels"}]}}` + "\n")
		lines.WriteString(`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":3,"status":"success","type":"add_labels"}}` + "\n")

		filename := filepath.Join(t.TempDir(), "logs.jsonl")
		writeTestFile(t, filename, lines.String())
		cached, err := readDashboardLogCache(filename, "octo/api")
		if err != nil {
			t.Fatalf("empty replacement should free retained safe-output budget: %v", err)
		}
		if len(cached.SafeOutputs) != 10000 {
			t.Fatalf("expected 10000 retained safe outputs, got %d", len(cached.SafeOutputs))
		}
	})

	t.Run("replacement run with zero trailing items clears prior items and uses nested safe_outputs", func(t *testing.T) {
		content := strings.Join([]string{
			`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"in_progress","created_at":"2026-12-11T01:10:00Z","started_at":"2026-12-11T01:10:05Z","updated_at":"2026-12-11T01:11:30Z","safe_outputs":[{"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"},{"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:22.000Z"}]}}`,
			`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"}}`,
			`{"schema_version":8,"kind":"safe_output_item","safe_output":{"run_id":101,"status":"success","type":"add_labels","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:22.000Z"}}`,
			// Newer observation updates the second output and writes no trailing safe_output_item lines.
			`{"schema_version":8,"kind":"run","run":{"repository":"octo/api","run_id":101,"run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-11T01:10:00Z","started_at":"2026-12-11T01:10:05Z","updated_at":"2026-12-11T01:12:02Z","safe_outputs":[{"status":"success","type":"create_issue","url":"https://github.com/octo/api/issues/7","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:20.000Z"},{"status":"success","type":"add_comment","number":7,"repo":"octo/api","provider":"github","timestamp":"2026-12-11T01:11:25.000Z"}]}}`,
		}, "\n") + "\n"
		filename := filepath.Join(t.TempDir(), "logs.jsonl")
		writeTestFile(t, filename, content)
		cached, err := readDashboardLogCache(filename, "octo/api")
		if err != nil {
			t.Fatalf("readDashboardLogCache: %v", err)
		}
		if len(cached.SafeOutputs) != 0 {
			t.Fatalf("expected prior safe_output_item rows to be cleared by replacement run, got %d", len(cached.SafeOutputs))
		}
		evidence := []dashboardRepositoryEvidence{{
			Repository: "octo/api",
			GithubID:   "R_octo_api",
			Workflows:  []dashboardWorkflow{{ID: 42, Name: "Check", Path: ".github/workflows/check.lock.yml", State: "active"}},
			Runs: []map[string]any{{
				"databaseId": 101, "workflowDatabaseId": 42, "workflowName": "Check",
				"displayTitle": "Check", "status": "completed", "conclusion": "success",
				"event": "schedule", "headBranch": "main", "headSha": "abc123",
				"createdAt": "2026-12-11T01:10:00Z", "startedAt": "2026-12-11T01:10:05Z",
				"updatedAt": "2026-12-11T01:12:02Z", "url": "https://github.com/octo/api/actions/runs/101", "attempt": 1,
			}},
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
		if len(hydrated["outputLifecycles"]) != 2 {
			t.Fatalf("expected both outputs from replacement run, got %d", len(hydrated["outputLifecycles"]))
		}
		foundComment := false
		for _, row := range hydrated["outputLifecycles"] {
			if row["safeOutputType"] == "add_comment" {
				foundComment = true
			}
		}
		if !foundComment {
			t.Fatalf("replacement run's add_comment output was dropped: %+v", hydrated["outputLifecycles"])
		}
	})
}

func TestDashboardServerEnvironmentHasNoAuthorityOrTelemetry(t *testing.T) {
	for _, name := range []string{"CAO_POLICY_PATH", "CAO_POSTGRES_URL", "GH_TOKEN", "GITHUB_TOKEN", "OTEL_EXPORTER_OTLP_ENDPOINT"} {
		t.Setenv(name, "must-not-reach-server")
	}
	for _, value := range dashboardServerEnvironment() {
		if strings.Contains(value, "must-not-reach-server") {
			t.Fatal("read-only server inherited credentials, authority, or telemetry")
		}
	}
}

func TestDashboardCachedUsageUnionIsBoundedAndAttemptSafe(t *testing.T) {
	now := time.Now().UTC()
	raw := []map[string]any{{"databaseId": 1, "workflowDatabaseId": 42, "attempt": 2,
		"status": "in_progress", "createdAt": now.Add(-time.Hour).Format(time.RFC3339Nano)}}
	cached := dashboardCachedLogs{Runs: map[string]map[string]any{}, Enriched: map[string]map[string]any{
		"1": {"run_id": 1, "run_attempt": 1, "created_at": now.Format(time.RFC3339Nano), "aic": 999},
		"2": {"run_id": 2, "run_attempt": "1", "workflow_path": ".github/workflows/agent.lock.yml",
			"created_at": now.Add(-time.Hour).Format(time.RFC3339Nano), "status": "completed", "aic": 5.0},
		"3": {"run_id": 3, "run_attempt": "1", "workflow_path": ".github/workflows/agent.lock.yml",
			"created_at": now.Add(-2 * time.Hour).Format(time.RFC3339Nano), "aic": 10.0},
	}}
	workflows := []dashboardWorkflow{{42, "Agent", ".github/workflows/agent.lock.yml", "active"}}
	merged := mergeDashboardCachedRuns(raw, workflows, cached, 2)
	if len(merged) != 2 {
		t.Fatalf("usage sample was unbounded or not combined with active work: %v", merged)
	}
	evidence := []dashboardRepositoryEvidence{{Repository: "octo/api", Workflows: workflows, Runs: merged, Enriched: cached.Enriched}}
	batch, err := projectDashboardEvidence(evidence, now.Add(-48*time.Hour), now)
	if err == nil {
		batch, err = hydrateDashboardEvidence(t.Context(), evidence, batch)
	}
	if err != nil || len(batch["runs"]) != 2 {
		t.Fatalf("usage union did not project: %v %v", batch, err)
	}
	byID := map[string]map[string]any{}
	for _, run := range batch["runs"] {
		byID[nativeScalar(run["githubRunId"])] = run
	}
	if byID["1"]["aicTotal"] != nil {
		t.Fatal("usage from a previous run attempt was attached")
	}
	if byID["2"]["aicTotal"] != 5.0 {
		t.Fatal("cached completed usage was discarded")
	}
	raw[0]["attempt"] = "invalid"
	if _, err := projectDashboardEvidence([]dashboardRepositoryEvidence{{Repository: "octo/api", Workflows: workflows, Runs: raw}}, now.Add(-48*time.Hour), now); err == nil {
		t.Fatal("invalid attempt accepted")
	}
}

func TestDashboardDetectsCheckedInCampaigns(t *testing.T) {
	root := t.TempDir()
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("care/cao.json", `{"campaign":"care","orchestrator":"care","workers":{"lint":"care-lint"},"standalone-workflows":["care-solo"]}`)
	write("care/aw.yml", "name: Care\nicon: \":check-circle:\"\ndescription: Keeps things tidy.\n")
	write("docs/readme.md", "not a campaign")
	write(policyPath, `{"control-plane":{"campaigns":{"care":{"mode":"live"},"other":{"mode":"widened"}}}}`)
	campaigns, err := detectDashboardCampaigns(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	workflows := []dashboardWorkflow{
		{1, "Care", ".github/workflows/care.lock.yml", "active"},
		{2, "Lint", ".github/workflows/care-lint.lock.yml", "active"},
		{3, "Solo", ".github/workflows/care-solo.lock.yml", "active"},
	}
	batch, err := projectDashboardEvidence([]dashboardRepositoryEvidence{{Repository: "octo/api", Workflows: workflows,
		AgenticWorkflows: map[string]bool{"care": true, "care-lint": true, "care-solo": true}, Campaigns: campaigns}},
		now.Add(-time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch["campaigns"]) != 1 {
		t.Fatalf("unexpected campaigns: %v", batch["campaigns"])
	}
	campaign := batch["campaigns"][0]
	if campaign["id"] != "campaign:dashboard-sources:care" || campaign["slug"] != "care" || campaign["name"] != "Care" ||
		campaign["icon"] != "check-circle" || campaign["description"] != "Keeps things tidy." || campaign["workerCount"] != 1 || campaign["mode"] != "live" {
		t.Fatalf("unexpected campaign record: %v", campaign)
	}
	got := map[string][2]any{}
	for _, row := range batch["workflows"] {
		got[nativeText(row["path"])] = [2]any{row["role"], row["campaignId"]}
	}
	want := map[string][2]any{
		".github/workflows/care.md":      {"orchestrator", "campaign:dashboard-sources:care"},
		".github/workflows/care-lint.md": {"worker", "campaign:dashboard-sources:care"},
		".github/workflows/care-solo.md": {"standalone", nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected workflow membership: %v", got)
	}
	write("other/cao.json", `{"campaign":"other","orchestrator":"other","workers":{"lint":"care-lint"}}`)
	if _, err := detectDashboardCampaigns(root); err == nil {
		t.Fatal("a workflow claimed by two campaigns was accepted")
	}
}

func TestDashboardMarksGhAwListedWorkflowsStandalone(t *testing.T) {
	now := time.Now().UTC()
	workflows := []dashboardWorkflow{
		{42, "Agent", ".github/workflows/Agent.lock.yml", "active"},
		{44, "Other", ".github/workflows/other.lock.yml", "active"},
	}
	agentic, err := collectDashboardAgenticWorkflows(t.Context(), "octo/api",
		func(_ context.Context, args ...string) (string, string, error) {
			if strings.Join(args, " ") != "aw list --repo octo/api --json" {
				t.Fatalf("unexpected command: %v", args)
			}
			return `[{"workflow":"agent","engine_id":"copilot","compiled":"Yes"}]`, "", nil
		})
	if err != nil {
		t.Fatal(err)
	}
	batch, err := projectDashboardEvidence([]dashboardRepositoryEvidence{{Repository: "octo/api", Workflows: workflows,
		AgenticWorkflows: agentic}}, now.Add(-time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	roles := map[string]any{}
	for _, row := range batch["workflows"] {
		if _, present := row["sourceKind"]; present {
			t.Fatalf("source provenance was invented: %v", row)
		}
		roles[nativeText(row["path"])] = row["role"]
	}
	if roles[".github/workflows/agent.md"] != "standalone" || roles[".github/workflows/other.md"] != nil {
		t.Fatalf("unexpected workflow roles: %v", roles)
	}
	for _, invalid := range []string{`{}`, `[{"workflow":"../x"}]`, `[{"workflow":""}]`} {
		if _, err := collectDashboardAgenticWorkflows(t.Context(), "octo/api",
			func(context.Context, ...string) (string, string, error) { return invalid, "", nil }); err == nil {
			t.Fatalf("invalid gh aw list output accepted: %s", invalid)
		}
	}
	t.Setenv("GH_HOST", "ghe.contoso.com")
	if _, err := collectDashboardAgenticWorkflows(t.Context(), "octo/api",
		func(context.Context, ...string) (string, string, error) {
			t.Fatal("gh aw list ran against an ambient non-github.com host")
			return "", "", nil
		}); err == nil {
		t.Fatal("ambient GH_HOST was not rejected")
	}
}

func TestDashboardEmptyActivityDoesNotRequireArtifacts(t *testing.T) {
	for _, absent := range []string{"runs", "agentic workflows"} {
		t.Run(absent, func(t *testing.T) {
			base := dashboardTestGH(t, time.Now())
			gh := func(ctx context.Context, args ...string) (string, string, error) {
				if absent == "runs" && args[0] == "run" ||
					absent == "agentic workflows" && args[0] == "workflow" {
					return "[]", "", nil
				}
				return base(ctx, args...)
			}
			logs := func(context.Context, dashboardLogRequest) error {
				t.Fatal("empty activity must not require a gh-aw artifact download")
				return nil
			}
			metadata, err := collectDashboard(t.Context(), []string{"octo/api"}, t.TempDir(),
				dashboardOptions{window: dashboardMaximumDuration, count: 2}, gh, logs)
			if err != nil || metadata["counts"].(map[string]int)["runs"] != 0 {
				t.Fatalf("empty activity failed to publish: %v %v", metadata, err)
			}
		})
	}
}

func TestDashboardRetainsCachedEvidenceWithoutObservedAgenticRuns(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(map[bool]string{false: "nonagentic sample", true: "empty sample"}[empty], func(t *testing.T) {
			now := time.Now().UTC().Add(-time.Second)
			cache := t.TempDir()
			content, err := json.Marshal(map[string]any{
				"schema_version": 5, "kind": "run", "run": map[string]any{
					"repository": "octo/api", "run_id": 123, "run_attempt": "1",
					"workflow_path": ".github/workflows/agent.lock.yml",
					"created_at":    now.Add(-time.Hour).Format(time.RFC3339Nano),
					"started_at":    now.Add(-time.Hour).Format(time.RFC3339Nano),
					"updated_at":    now.Format(time.RFC3339Nano),
					"status":        "completed", "conclusion": "success",
					"token_usage_summary": map[string]any{"total_aic": 2.5},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl"), append(content, '\n'), 0o600); err != nil {
				t.Fatal(err)
			}
			base := dashboardTestGH(t, now)
			gh := func(ctx context.Context, args ...string) (string, string, error) {
				if args[0] == "run" {
					if empty {
						return "[]", "", nil
					}
					content, err := json.Marshal([]map[string]any{{
						"databaseId": 124, "workflowDatabaseId": 43, "attempt": 1,
						"createdAt": now.Format(time.RFC3339Nano),
					}})
					return string(content), "", err
				}
				return base(ctx, args...)
			}
			logs := func(context.Context, dashboardLogRequest) error {
				t.Fatal("no observed agentic workflows must not trigger artifact acquisition")
				return nil
			}
			_, err = collectDashboard(t.Context(), []string{"octo/api"}, cache,
				dashboardOptions{window: dashboardMaximumDuration, count: 1}, gh, logs)
			if err != nil {
				t.Fatal(err)
			}
			runs := readDashboardPublishedCollection(t, cache, "runs")
			if len(runs) != 1 || nativeScalar(runs[0]["githubRunId"]) != "123" || runs[0]["aicTotal"] != 2.5 {
				t.Fatalf("valid cached run and enrichment were discarded: %v", runs)
			}
		})
	}
}

func TestDashboardListenValidation(t *testing.T) {
	for _, address := range []string{"127.0.0.1:0", "127.0.0.1:65535", "[::1]:8080"} {
		if err := validateDashboardListen(address); err != nil {
			t.Fatalf("valid loopback listener %q rejected: %v", address, err)
		}
	}
	for _, address := range []string{
		"127.0.0.1:http", "127.0.0.1:65536", "127.0.0.1:-1", "127.0.0.1:", "127.0.0.1:+80",
		"localhost:8080", "0.0.0.0:8080",
	} {
		if err := validateDashboardListen(address); err == nil {
			t.Errorf("invalid loopback listener %q accepted", address)
		}
	}
}

func TestDashboardRejectsInvalidExistingCacheWithoutObservedRuns(t *testing.T) {
	for _, content := range []string{
		"{",
		`{"schema_version":99,"kind":"run","run":{"repository":"octo/api","run_id":123}}`,
		`{"schema_version":5,"kind":"run","run":{"repository":"other/api","run_id":123}}`,
	} {
		t.Run(content, func(t *testing.T) {
			cache := t.TempDir()
			base := dashboardTestGH(t, time.Now().UTC().Add(-time.Second))
			options := dashboardOptions{window: dashboardMaximumDuration, count: 2}
			if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, base, dashboardTestLogs(t)); err != nil {
				t.Fatal(err)
			}
			before, err := readDashboardArtifactBatch(t.Context(), cache)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(cache, dashboardCoordinate("octo/api")+".jsonl"), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			gh := func(ctx context.Context, args ...string) (string, string, error) {
				if args[0] == "run" {
					return "[]", "", nil
				}
				return base(ctx, args...)
			}
			logs := func(context.Context, dashboardLogRequest) error {
				t.Fatal("empty activity must not trigger artifact acquisition")
				return nil
			}
			if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache, options, gh, logs); err == nil {
				t.Fatal("invalid cached evidence was silently discarded")
			}
			after, err := readDashboardArtifactBatch(t.Context(), cache)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatalf("invalid cached evidence changed the previous snapshot: %v", err)
			}
		})
	}
}

func TestDashboardArtifactCachesKeepExactScopeAndOwnership(t *testing.T) {
	for _, external := range []bool{false, true} {
		cache := t.TempDir()
		options := dashboardOptions{window: dashboardMaximumDuration, count: 2}
		repositories := []string{"a--b/c", "a/b--c"}
		if external {
			options.logs = t.TempDir()
			repositories = repositories[:1]
		}
		requests := []dashboardLogRequest{}
		writeLogs := dashboardTestLogs(t)
		logs := func(ctx context.Context, request dashboardLogRequest) error {
			requests = append(requests, request)
			return writeLogs(ctx, request)
		}
		if _, err := collectDashboard(t.Context(), repositories, cache, options, dashboardTestGH(t, time.Now()), logs); err != nil {
			t.Fatal(err)
		}
		if !external {
			if _, err := collectDashboard(t.Context(), repositories, cache, options, dashboardTestGH(t, time.Now()), logs); err != nil {
				t.Fatal(err)
			}
		}
		for _, request := range requests {
			if !request.ManagedCache {
				t.Fatalf("collector writes must stay in CAO-owned storage: %+v", request)
			}
			if external && request.Directory == options.logs {
				t.Fatalf("operator --logs-dir must remain read-only, got download target %q", request.Directory)
			}
		}
		if external {
			entries, err := os.ReadDir(options.logs)
			if err != nil || len(entries) != 0 {
				t.Fatalf("operator --logs-dir was modified during collection: %v %v", entries, err)
			}
		}
		if !external && (requests[0].Directory == requests[1].Directory || requests[0].Cache == requests[1].Cache) {
			t.Fatal("distinct repositories shared a staging directory or cache")
		}
	}
}

func TestDashboardOptionalLocalArtifactCache(t *testing.T) {
	for _, test := range []struct {
		name          string
		present       bool
		local, reused string
	}{
		{name: "without local files", local: "octo/api"},
		{name: "with local cache", present: true, local: "octo/api", reused: "octo/api"},
		{name: "remote target ignores local cache", present: true, local: "octo/other"},
		{name: "unknown checkout ignores local cache", present: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			local := filepath.Join(".github", "aw", "logs")
			if test.present {
				usageDir := filepath.Join(local, "run-123", "usage")
				if err := os.MkdirAll(usageDir, 0o700); err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(usageDir, "aw_info.json"), `{"repository":"octo/api","run_id":123,"run_attempt":1}`)
				writeTestFile(t, filepath.Join(usageDir, "aw_session.jsonl"),
					`{"type":"session.format","timestamp":"2026-12-06T09:00:00Z","data":{"version":1}}`+"\n"+
						`{"type":"firewall.token_usage","timestamp":"2026-12-06T09:00:01Z","data":{"model":"gpt-5","aic":1.75,"usage":{"inputTokens":200}},"provenance":{"component":"firewall","phase":"agent"}}`+"\n")
			}
			reuse := test.reused != ""
			cache := t.TempDir()
			writeLogs := dashboardTestLogs(t)
			localAbs, err := filepath.Abs(local)
			if err != nil {
				t.Fatal(err)
			}
			logs := func(ctx context.Context, request dashboardLogRequest) error {
				if !request.ManagedCache || request.Directory == localAbs {
					t.Fatalf("collector must never write into operator .github/aw/logs: %+v", request)
				}
				return writeLogs(ctx, request)
			}
			if _, err := collectDashboard(t.Context(), []string{"octo/api"}, cache,
				dashboardOptions{window: dashboardMaximumDuration, count: 2, localRepository: test.local},
				dashboardTestGH(t, time.Now().UTC().Add(-time.Second)), logs); err != nil {
				t.Fatal(err)
			}
			runs := readDashboardPublishedCollection(t, cache, "runs")
			if len(runs) != 1 {
				t.Fatalf("expected 1 run, got %d", len(runs))
			}
			wantAIC := 2.5
			if reuse {
				wantAIC = 1.75
			}
			if runs[0]["aicTotal"] != wantAIC {
				t.Fatalf("read-only local cache reuse=%t: aicTotal = %#v, want %#v", reuse, runs[0]["aicTotal"], wantAIC)
			}
			if _, err := os.Stat(policyPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("dashboard must not require or create local CAO policy: %v", err)
			}
		})
	}
}

func TestDashboardRefreshIntervalBackfillsUntilHistoryCompletes(t *testing.T) {
	if got := dashboardRefreshInterval(t.TempDir(), 5*time.Minute); got != dashboardBackfillRefresh {
		t.Fatalf("empty cache interval = %s", got)
	}
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	low, high := 3000, 9000
	for name, test := range map[string]struct {
		state dashboardIngestion
		want  time.Duration
	}{
		"waiting":        {dashboardIngestion{Status: "waiting"}, dashboardBackfillRefresh},
		"pass ceiling":   {dashboardIngestion{Status: "paused", Remaining: &high, Reserve: 3000}, dashboardBackfillRefresh},
		"reserve":        {dashboardIngestion{Status: "paused", Remaining: &low, Reserve: 3000, ResetAt: now.Add(time.Minute).Format(time.RFC3339)}, time.Minute},
		"reserve capped": {dashboardIngestion{Status: "paused", Remaining: &low, Reserve: 3000, ResetAt: now.Add(time.Hour).Format(time.RFC3339)}, 5 * time.Minute},
		"failed":         {dashboardIngestion{Status: "failed"}, 5 * time.Minute},
		"watching":       {dashboardIngestion{Status: "watching"}, 5 * time.Minute},
	} {
		if got := dashboardNextRefresh(test.state, 5*time.Minute, now); got != test.want {
			t.Fatalf("%s interval = %s, want %s", name, got, test.want)
		}
	}
}

func TestDashboardRunNotExecutedExcludesSkippedAndApprovalRuns(t *testing.T) {
	for _, test := range []struct {
		status, conclusion string
		excluded           bool
	}{
		{"completed", "skipped", true},
		{"completed", "action_required", true},
		{"waiting", "", true},
		{"completed", "success", false},
		{"completed", "failure", false},
		{"completed", "cancelled", false},
		{"in_progress", "", false},
		{"queued", "", false},
	} {
		run := map[string]any{"status": test.status, "conclusion": test.conclusion}
		if got := dashboardRunNotExecuted(run); got != test.excluded {
			t.Fatalf("%s/%s excluded = %t", test.status, test.conclusion, got)
		}
	}
}
