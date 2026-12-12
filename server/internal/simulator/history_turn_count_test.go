package simulator

import (
	"slices"
	"testing"
)

func TestHistorySuccessfulHighVolumeTurnDistribution(t *testing.T) {
	const samples, requests = 20_000, 35
	extras := make([]int, 0, samples)
	var tails, changedBySeed int
	for id := int64(1); id <= samples; id++ {
		run := HistoricalRun{ID: id, Conclusion: new("success")}
		turns := historyTurnCount(run, 42, requests)
		if replay := historyTurnCount(run, 42, requests); turns != replay || turns < 1 || turns > requests {
			t.Fatalf("run %d: %d turns out of %d requests, replay returned %d", id, turns, requests, replay)
		}
		if alternate := historyTurnCount(run, 43, requests); alternate != turns {
			changedBySeed++
		}
		extra := requests - turns
		extras = append(extras, extra)
		if extra > 11 {
			tails++
		}
	}
	if changedBySeed == 0 {
		t.Fatal("turn count did not vary with the scenario seed")
	}
	slices.Sort(extras)
	// Nearest-rank quantiles of the pooled high-volume fit. In particular,
	// the old median was 4–5 extra requests, not 6.
	for _, target := range []struct{ percentile, extra int }{{5, 3}, {25, 4}, {50, 6}, {75, 7}, {95, 11}} {
		if got := extras[samples*target.percentile/100-1]; got*100 < target.extra*85 || got*100 > target.extra*115 {
			t.Errorf("p%d extra requests = %d, want %d within 15%%", target.percentile, got, target.extra)
		}
	}
	// The prior keeps the fitted tail rare (one observation out of 26).
	if rate := float64(tails) / samples; rate < 0.03 || rate > 0.047 {
		t.Errorf("fraction above 11 extra requests = %.3f, want about 1/26", rate)
	}
}

func TestHistoryHighVolumeTurnFitScope(t *testing.T) {
	var changedAtThreshold bool
	for id := int64(1); id <= 256; id++ {
		success := HistoricalRun{ID: id, Conclusion: new("success")}
		failure := HistoricalRun{ID: id, Conclusion: new("failure")}
		unknown := HistoricalRun{ID: id}
		if got, want := historyTurnCount(success, 42, 23), historyTurnCount(unknown, 42, 23); got != want {
			t.Fatalf("run %d: below-threshold successful trace changed from %d to %d turns", id, want, got)
		}
		legacy := historyTurnCount(unknown, 42, 24)
		if got := historyTurnCount(failure, 42, 24); got != legacy {
			t.Fatalf("run %d: high-volume failed trace changed from %d to %d turns", id, legacy, got)
		}
		changedAtThreshold = changedAtThreshold || historyTurnCount(success, 42, 24) != legacy
	}
	if !changedAtThreshold {
		t.Fatal("the successful turn-count fit did not take effect at 24 requests")
	}
}
