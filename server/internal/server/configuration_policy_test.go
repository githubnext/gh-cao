package server

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestConfigurationPolicySourceIsAdministratorOnlyAndLive(t *testing.T) {
	if !slices.Contains(RuntimeQuerySourceNames(), configurationPolicySourceName) {
		t.Fatal("configuration policy is not registered as a runtime query source")
	}
	path := filepath.Join(t.TempDir(), "cao.json")
	const raw = `{"version":1}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CAO_POLICY_PATH", path)
	app := &App{}

	denied := app.configurationPolicySource(t.Context(), false)
	if len(denied.Rows) != 0 || denied.Metadata["availability"] != "unavailable" {
		t.Fatalf("unauthorized policy was exposed: %+v", denied)
	}
	source := app.configurationPolicySource(t.Context(), true)
	if len(source.Rows) != 1 || source.Rows[0]["raw"] != raw || source.Rows[0]["path"] != ".github/workflows/cao.json" ||
		source.Metadata["availability"] != "available" {
		t.Fatalf("policy source = %+v", source)
	}

	t.Setenv("CAO_POLICY_PATH", filepath.Join(t.TempDir(), "missing.json"))
	missing := app.configurationPolicySource(t.Context(), true)
	if len(missing.Rows) != 0 || missing.Metadata["availability"] != "unavailable" {
		t.Fatalf("missing policy must be unavailable, got %+v", missing)
	}
}
