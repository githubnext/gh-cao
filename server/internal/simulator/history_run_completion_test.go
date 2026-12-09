package simulator

import (
	"testing"
	"time"
)

// A history observed at AsOf cannot contain a run, session or safe output that
// finishes later; the dashboard would show completed runs ending in the future.
func TestHistoryRunsCompleteBeforeAsOf(t *testing.T) {
	const asOf = "2026-12-09T22:00:00Z"
	limit, err := time.Parse(time.RFC3339, asOf)
	if err != nil {
		t.Fatal(err)
	}
	for _, perDay := range []int{1, 4, 24, 96} {
		scenario := Scenario{Seed: 7, Repositories: 6, History: &History{Days: 3, RunsPerDay: perDay, AsOf: asOf}}
		for repo := range scenario.Repositories {
			for offset := range 3 * perDay {
				run := scenario.HistoricalRun(repo, offset)
				if updated := historyRunUpdatedAt(run, scenario.Seed); updated.After(limit) {
					t.Fatalf("runs_per_day=%d repo=%d offset=%d: updated_at %s is after as_of", perDay, repo, offset, updated)
				}
				if _, end, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, false); err != nil || end.After(limit) {
					t.Fatalf("runs_per_day=%d repo=%d offset=%d: session end %s is after as_of (%v)", perDay, repo, offset, end, err)
				}
			}
		}
	}
}
