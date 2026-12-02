package collect

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func inventoryRow(owner, repo string) string {
	return `{"organization":"` + owner + `","repository":"` + repo + `"}`
}

func TestRemoveInventoryRepositoryHandlesArraysAndEnvelopes(t *testing.T) {
	content := `{"repositories":[` + inventoryRow("Octo", "Api") + `,` + inventoryRow("octo", "web") + `],` +
		`"workflows":{"rows":[` + inventoryRow(" octo ", " api ") + `,` + inventoryRow("octo", "web") + `],"version":3},` +
		`"other":{"keep":true}}`
	updated, removed, err := removeInventoryRepository([]byte(content), "octo/api")
	if err != nil {
		t.Fatal(err)
	}
	if removed != 2 {
		t.Fatalf("removed rows = %d, want 2", removed)
	}
	var sources map[string]json.RawMessage
	if err := json.Unmarshal(updated, &sources); err != nil {
		t.Fatal(err)
	}
	if string(sources["other"]) != `{"keep":true}` {
		t.Fatalf("unrelated source changed: %s", sources["other"])
	}
	var repositories []map[string]string
	if err := json.Unmarshal(sources["repositories"], &repositories); err != nil {
		t.Fatal(err)
	}
	if len(repositories) != 1 || repositories[0]["repository"] != "web" {
		t.Fatalf("unexpected repositories: %v", repositories)
	}
	var workflows struct {
		Rows    []map[string]string `json:"rows"`
		Version int                 `json:"version"`
	}
	if err := json.Unmarshal(sources["workflows"], &workflows); err != nil {
		t.Fatal(err)
	}
	if len(workflows.Rows) != 1 || workflows.Rows[0]["repository"] != "web" || workflows.Version != 3 {
		t.Fatalf("unexpected workflows envelope: %+v", workflows)
	}
}

func TestRemoveInventoryRepositoryReturnsOriginalWhenAbsent(t *testing.T) {
	content := []byte(`{"repositories":[` + inventoryRow("octo", "web") + `]}`)
	updated, removed, err := removeInventoryRepository(content, "octo/api")
	if err != nil {
		t.Fatal(err)
	}
	if removed != 0 || string(updated) != string(content) {
		t.Fatalf("absent repository must leave the document untouched: removed=%d updated=%s", removed, updated)
	}
}

func TestRemoveInventoryRepositoryRejectsMalformedInventory(t *testing.T) {
	for name, content := range map[string]string{
		"not json":         `{`,
		"bad source":       `{"repositories":"text"}`,
		"envelope no rows": `{"workflows":{"version":1}}`,
		"missing owner":    `{"repositories":[{"repository":"api"}]}`,
		"missing repo":     `{"repositories":[{"organization":"octo"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := removeInventoryRepository([]byte(content), "octo/api"); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestForgetInventoryRepositoryRewritesInventory(t *testing.T) {
	lake := Lake{Directory: t.TempDir()}
	if err := os.WriteFile(lake.InventoryPath(), []byte(`{"repositories":[`+inventoryRow("octo", "api")+`,`+inventoryRow("octo", "web")+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := lake.forgetInventoryRepository("octo/api"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(lake.InventoryPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"api"`) || !strings.Contains(string(data), `"web"`) {
		t.Fatalf("unexpected inventory after forget: %s", data)
	}
}

func TestForgetInventoryRepositoryLeavesUnrelatedOrMissingInventory(t *testing.T) {
	lake := Lake{Directory: t.TempDir()}
	if err := lake.forgetInventoryRepository("octo/api"); err != nil {
		t.Fatalf("missing inventory must be tolerated: %v", err)
	}
	if _, err := os.Stat(lake.InventoryPath()); !os.IsNotExist(err) {
		t.Fatalf("missing inventory must not be created: %v", err)
	}
	original := `{"repositories":[` + inventoryRow("octo", "web") + `]}`
	if err := os.WriteFile(lake.InventoryPath(), []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := lake.forgetInventoryRepository("octo/api"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(lake.InventoryPath())
	if err != nil || string(data) != original {
		t.Fatalf("unrelated inventory rewritten: %s, %v", data, err)
	}
}

func TestForgetInventoryRepositoryRejectsInvalidInventory(t *testing.T) {
	lake := Lake{Directory: t.TempDir()}
	if err := os.WriteFile(lake.InventoryPath(), []byte(`not json`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := lake.forgetInventoryRepository("octo/api"); err == nil {
		t.Fatal("expected an error for an invalid inventory")
	}
}
