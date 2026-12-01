package cli

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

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
