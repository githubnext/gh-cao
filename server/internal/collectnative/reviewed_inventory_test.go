package collectnative

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/model"
)

func TestBuildReviewedInventoryAcceptsDeclaredCampaigns(t *testing.T) {
	policy := []byte(`{
		"version":1,
		"control-plane":{
			"campaigns":{
				"demo":{
					"mode":"review",
					"enabled":true,
					"workers":{"planner":{"workflow":"demo-planner","enabled":false}}
				}
			}
		}
	}`)
	revision := strings.Repeat("a", 40)
	content, err := BuildReviewedInventory(policy, "octo/ops", revision, map[string]ReviewedCampaign{
		"demo": {
			Name: "Demo", Source: "githubnext/gh-cao/demo@v1.0.0", Revision: revision,
			Workflows: []ReviewedWorkflow{
				{Path: ".github/workflows/demo.md", Name: "Demo", Compiled: true},
				{Path: ".github/workflows/demo-planner.md", Name: "Planner", Compiled: false},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(content)
	snapshot, err := NewInventorySnapshot(content, hex.EncodeToString(digest[:]), InventoryProvenance{
		SourceRepository: "octo/ops", SourceSHA: revision, PolicySHA: revision,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	document, err := snapshot.document()
	if err != nil {
		t.Fatal(err)
	}
	campaign := document.Sources["campaigns"].Rows[0]
	if campaign["campaign"] != "demo" || campaign["campaign-inventory-warnings"] != json.Number("1") {
		t.Fatalf("campaign row did not retain declared metadata or per-workflow warning count: %+v", campaign)
	}
	workers := 0
	for _, workflow := range document.Sources["workflows"].Rows {
		if workflow["workflow-role"] == "worker" {
			workers++
			if workflow["admission-reason"] != "worker-disabled" {
				t.Fatalf("disabled worker was not blocked: %+v", workflow)
			}
		}
	}
	if workers != 1 {
		t.Fatalf("workflow rows contain %d workers, want 1", workers)
	}
}

func TestBuildReviewedInventoryKeepsBareInventoryAndRejectsMissingCampaignRecord(t *testing.T) {
	policy := []byte(`{"version":1,"control-plane":{"campaigns":{}}}`)
	revision := strings.Repeat("b", 40)
	content, err := BuildReviewedInventory(policy, "octo/ops", revision, nil)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Sources map[string]model.Source `json:"sources"`
	}
	if err := json.Unmarshal(content, &document); err != nil {
		t.Fatal(err)
	}
	if len(document.Sources["campaigns"].Rows) != 0 || len(document.Sources["workflows"].Rows) != 0 {
		t.Fatalf("bare inventory included campaign rows: %+v", document.Sources)
	}
	declared := []byte(`{"version":1,"control-plane":{"campaigns":{"demo":{}}}}`)
	if _, err := BuildReviewedInventory(declared, "octo/ops", revision, nil); err == nil {
		t.Fatal("declared campaign without an installed record was accepted")
	}
}

func TestDecodeUniqueJSONRejectsDuplicateKeys(t *testing.T) {
	if _, err := DecodeUniqueJSON([]byte(`{"version":1,"version":1}`)); err == nil {
		t.Fatal("duplicate policy key was accepted")
	}
}
