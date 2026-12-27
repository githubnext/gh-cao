package simulator

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/githubapp"
	"github.com/githubnext/gh-cao/server/internal/repositorymemory"
)

// The memory branches the control repository publishes must be exactly what the
// repository-memory resolver reads: a ref, a recursive tree of admissible
// files, and a blob matching each advertised size.
func TestHistoryMemoryBranchesAreReadableAsCampaignMemory(t *testing.T) {
	scenario := Scenario{Name: "memory", Seed: 42, Repositories: 5,
		History: &History{Days: 1, RunsPerDay: 8, AsOf: "2026-10-01T12:00:00Z"}}
	api := newHistoryGitRefTestAPI(t, scenario)
	source := historyGitDataSource{t: t, api: api}
	const control = "simulator/repo-00001"

	for _, campaign := range historyMemoryCampaigns {
		commit, _, err := source.ResolveRef(t.Context(), 1, control, "heads/memory/"+campaign, "")
		if err != nil || len(commit) != 40 {
			t.Fatalf("%s ref: %q, %v", campaign, commit, err)
		}
		entries, _, err := source.Tree(t.Context(), 1, control, commit)
		if err != nil || len(entries) == 0 {
			t.Fatalf("%s tree: %v, %v", campaign, entries, err)
		}
		for _, entry := range entries {
			if entry.Type != "blob" || !repositorymemory.ValidPath(entry.Path) {
				t.Fatalf("%s: inadmissible entry %+v", campaign, entry)
			}
			content, _, err := source.Blob(t.Context(), 1, control, entry.OID)
			if err != nil || int64(len(content)) != entry.Size {
				t.Fatalf("%s/%s blob: %d bytes, size %d, %v", campaign, entry.Path, len(content), entry.Size, err)
			}
			if entry.Path == "dispatch-state.json" {
				var state struct {
					Version  int
					Campaign string
				}
				if err := json.Unmarshal(content, &state); err != nil || state.Version != 1 || state.Campaign != campaign {
					t.Fatalf("%s state: %+v, %v", campaign, state, err)
				}
			}
		}
		// A seed reproduces the branch, and a different seed changes it.
		again := newHistoryGitRefTestAPI(t, scenario)
		if other, _, _ := (historyGitDataSource{t: t, api: again}).ResolveRef(t.Context(), 1, control, "heads/memory/"+campaign, ""); other != commit {
			t.Fatalf("%s memory is not deterministic for a seed", campaign)
		}
		reseeded := scenario
		reseeded.Seed++
		if _, changed := reseeded.historyMemoryBranch(historyControlIndex, campaign); changed == commit {
			t.Fatalf("%s memory ignores the seed", campaign)
		}
	}

	// docs-quality has never persisted state, unknown campaigns have no branch
	// and only the control repository owns memory branches.
	for _, missing := range []struct{ repository, ref string }{
		{control, "heads/memory/docs-quality"}, {control, "heads/memory/unknown"},
		{"simulator/repo-00002", "heads/memory/build-health"}, {control, "heads/memory"},
	} {
		if _, _, err := source.ResolveRef(t.Context(), 1, missing.repository, missing.ref, ""); !errors.Is(err, githubapp.ErrNotFound) {
			t.Fatalf("%+v: err %v, want not found", missing, err)
		}
	}
}

// The synthetic memory campaigns must be declared by the Aspire inventory.
func TestHistoryMemoryCampaignsAreInventoryCampaigns(t *testing.T) {
	content, err := os.ReadFile("../../aspire/simulator-inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	var inventory struct {
		Sources struct {
			Campaigns struct{ Rows []struct{ Campaign string } }
		}
	}
	if err := json.Unmarshal(content, &inventory); err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{}
	for _, row := range inventory.Sources.Campaigns.Rows {
		declared[row.Campaign] = true
	}
	for _, campaign := range historyMemoryCampaigns {
		if !declared[campaign] {
			t.Fatalf("memory campaign %q is not declared by simulator-inventory.json", campaign)
		}
	}
}
