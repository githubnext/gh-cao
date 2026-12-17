package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/internal/dashboardquery"
)

type fleetObservation map[string]any

func (row fleetObservation) ReadCanonical(_ context.Context, _ dashboardquery.CanonicalReadRequest) (dashboardquery.CanonicalReadResult, error) {
	return dashboardquery.CanonicalReadResult{Rows: []map[string]any{row}}, nil
}

func TestDashboardControlAndHundredTargets(t *testing.T) {
	repos := []string{"octo/control"}
	for i := range 100 {
		repos = append(repos, fmt.Sprintf("octo/target-%03d", i))
	}
	cache := t.TempDir()
	path := dashboardMonitoringPath(cache)
	approval, err := json.Marshal(map[string][]string{"repositories": repos})
	if err != nil {
		t.Fatal(err)
	}
	if err := approveDashboardMonitoring(path, approval); err != nil {
		t.Fatal(err)
	}
	if err := approveDashboardMonitoring(path, []byte(`{"repositories":["octo/extra"]}`)); err == nil {
		t.Fatal("approved more than 101 repositories")
	}
	options := dashboardOptions{cache: cache, repositories: repos, window: dashboardMaximumWindow, count: 1, refresh: 5 * time.Minute}
	for _, ui := range []bool{false, true} {
		session := options
		if ui {
			session.uiManaged, session.repositories = true, nil
		}
		got, _, err := resolveDashboardOptions(&cobra.Command{}, &session, nil)
		if err != nil || !reflect.DeepEqual(got, repos) {
			t.Fatalf("scope mismatch (UI=%t): %v %v", ui, got, err)
		}
	}
	tooMany := options
	tooMany.repositories = append(repos, "octo/extra")
	if _, _, err := resolveDashboardOptions(&cobra.Command{}, &tooMany, nil); err == nil {
		t.Fatal("accepted oversized explicit scope")
	}
	base := dashboardTestGH(t, time.Now())
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if args[0] == "run" {
			return "[]", "", nil
		}
		return base(ctx, args...)
	}
	logs := func(context.Context, dashboardLogRequest) error { return nil }
	for _, repo := range repos {
		row, err := collectDashboard(t.Context(), repos, cache, options, gh, logs)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dashboardquery.LocalDashboardMetadata(t.Context(), fleetObservation(row)); err != nil {
			t.Fatal(err)
		}
		state, err := readDashboardIngestion(t.Context(), cache)
		if err != nil || state.Repository != repo {
			t.Fatalf("expected %s, got %s: %v", repo, state.Repository, err)
		}
	}
	state, err := readDashboardIngestion(t.Context(), cache)
	if err != nil || state.NextRepo != 0 || state.Status != "watching" || dashboardRefreshInterval(cache, options.refresh) != options.refresh/101 {
		t.Fatalf("rotation did not finish: %s %d %v", state.Status, state.NextRepo, err)
	}
}

func TestDashboardFailedRepositoryDoesNotBlockRotation(t *testing.T) {
	repos := []string{"octo/denied", "octo/ok"}
	cache := t.TempDir()
	base := dashboardTestGH(t, time.Now())
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		if args[0] == "repo" && args[2] == "github.com/octo/denied" {
			return "", "", errors.New("denied")
		}
		return base(ctx, args...)
	}
	opts := dashboardOptions{window: dashboardMaximumWindow, count: 2, refresh: time.Minute}
	logs := func(context.Context, dashboardLogRequest) error { return nil }
	if _, err := collectDashboard(t.Context(), repos, cache, opts, gh, logs); err == nil {
		t.Fatal("missing repository failure")
	}
	if _, err := collectDashboard(t.Context(), repos, cache, opts, gh, logs); err != nil {
		t.Fatal(err)
	}
	state, err := readDashboardIngestion(t.Context(), cache)
	if err != nil || state.NextRepo != 0 || state.Repository != "octo/ok" || len(state.Cursors) != 1 || state.Status == "watching" {
		t.Fatalf("failed repository lost retry or fabricated coverage: %+v %v", state, err)
	}
}

func TestDashboardUIManagedStartsEmptyWithoutCheckoutDiscovery(t *testing.T) {
	options := &dashboardOptions{uiManaged: true, cache: t.TempDir(), window: dashboardMaximumWindow, count: 1}
	gh := func(context.Context, ...string) (string, string, error) {
		t.Fatal("empty UI-managed selection must not resolve or discover a repository")
		return "", "", nil
	}
	repositories, _, err := resolveDashboardOptions(&cobra.Command{}, options, gh)
	if err != nil || len(repositories) != 0 || options.localRepository != "" {
		t.Fatalf("UI-managed mode did not start empty: %v %v", repositories, err)
	}
	if err := approveDashboardMonitoring(dashboardMonitoringPath(options.cache), []byte(`{"repositories":["octo/approved"]}`)); err != nil {
		t.Fatal(err)
	}
	repositories, _, err = resolveDashboardOptions(&cobra.Command{}, options, gh)
	if err != nil || !reflect.DeepEqual(repositories, []string{"octo/approved"}) {
		t.Fatalf("dashboard did not restore approved repositories: %v %v", repositories, err)
	}
}

func TestDashboardWithoutRepoReadsMonitoringScopeBeforeCollection(t *testing.T) {
	cache := t.TempDir()
	path := dashboardMonitoringPath(cache)
	if err := os.WriteFile(path, []byte(`["octo/unfinished"`), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := dashboardCommand("test", func(context.Context, ...string) (string, string, error) {
		t.Fatal("startup must not look up a default repository or collect with invalid saved scope")
		return "", "", nil
	}, nil)
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs([]string{"--cache-dir", cache})
	if err := cmd.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), "monitoring scope") {
		t.Fatalf("dashboard did not validate the saved monitoring scope: %v", err)
	}
}

func TestDashboardMonitoringApprovalIsIndependentOfPolicyInventory(t *testing.T) {
	path := dashboardMonitoringPath(t.TempDir())
	if err := approveDashboardMonitoring(path, []byte(`{"repositories":["Octo/Approved","octo/approved"]}`)); err != nil {
		t.Fatal(err)
	}
	configuration := &dashboardConfiguration{path: filepath.Join(t.TempDir(), "missing-policy"), monitoringPath: path, builtins: []string{"octo/checkout"}}
	snapshot, err := configuration.read()
	if err != nil {
		t.Fatal(err)
	}
	snapshot.repositories = []map[string]any{{"organization": "octo", "repository": "policy-only"}}
	configuration.current.Store(snapshot)
	if rows := configuration.repositoryRows(); !reflect.DeepEqual(rows, []map[string]any{{"organization": "octo", "repository": "approved"}}) {
		t.Fatalf("unapproved repository entered UI-managed inventory: %v", rows)
	}
	ctx := context.WithValue(t.Context(), dashboardConfigurationKey{}, configuration)
	if !dashboardScopeMayExpand(ctx, nil, []string{"octo/approved"}) ||
		dashboardScopeMayExpand(ctx, nil, []string{"octo/policy-only"}) ||
		dashboardScopeMayExpand(t.Context(), nil, []string{"octo/approved"}) {
		t.Fatal("scope expansion escaped the separate approved UI selection")
	}
	for _, invalid := range []string{`{}`, `{"repositories":["octo/*"]}`, `{"repositories":["github/gh-aw"]}`, `{"repositories":["octo/../other"]}`} {
		if err := approveDashboardMonitoring(path, []byte(invalid)); err == nil {
			t.Fatalf("invalid monitoring approval accepted: %s", invalid)
		}
	}
	repositories, err := readDashboardMonitoring(path)
	if err != nil || !reflect.DeepEqual(repositories, []string{"octo/approved"}) {
		t.Fatalf("invalid approval changed persisted monitoring: %v %v", repositories, err)
	}
	if err := os.WriteFile(path, []byte(`["octo/*"]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := configuration.read(); err == nil || dashboardScopeMayExpand(ctx, nil, []string{"octo/approved"}) {
		t.Fatal("invalid persisted monitoring scope did not fail closed")
	}
}
