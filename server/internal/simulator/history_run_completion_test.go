package simulator

import (
	"slices"
	"testing"
	"time"
)

func TestHistoryRunRemainderDistribution(t *testing.T) {
	const samples = 128_000
	remainders := make([]int, 0, samples)
	var heavy int
	for i := range samples {
		run := HistoricalRun{ID: int64(i + 1)}
		draw := historyRunRemainder(run, 42)
		if draw < 367*time.Second || draw > 940*time.Second {
			t.Fatalf("remainder %s is outside fitted support", draw)
		}
		if draw > 600*time.Second {
			heavy++
		}
		remainders = append(remainders, int(draw.Milliseconds()))
	}
	if got := historyRunRemainder(HistoricalRun{ID: samples / 2}, 42); got.Milliseconds() != int64(remainders[samples/2-1]) {
		t.Fatal("replaying a run with the same seed did not reproduce its remainder")
	}
	slices.Sort(remainders)
	var quantiles [5]int
	// Inverse CDF of the sample-weighted mixture, not an average of percentiles.
	for i, target := range [...]struct{ p, millis int }{{5, 404_000}, {25, 434_000}, {50, 466_000}, {75, 500_000}, {95, 678_000}} {
		got := remainders[samples*target.p/100-1]
		quantiles[i] = got
		if got*100 < target.millis*98 || got*100 > target.millis*102 {
			t.Errorf("remainder p%d = %d ms; want %d ms within 2%%", target.p, got, target.millis)
		}
	}
	if share := float64(heavy) / samples; share < .075 || share > .087 {
		t.Errorf("remainder above 600 s: %.2f%%; want 8.1%% ±0.6 pp", 100*share)
	}
	t.Logf("n=%d; remainder ms p5/p25/p50/p75/p95=%v; above 600 s=%.2f%%", samples, quantiles, 100*float64(heavy)/samples)
}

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
