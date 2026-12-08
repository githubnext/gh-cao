package simulator

import (
	"math"
	"math/rand/v2"
)

// Exclusive tool wall time in 23 successful attempts on Dec 8, 2026 UTC:
// paired tool intervals clipped to the session and excluding overlapping
// successful agent proxy time. The broad right tail is kept as empirical
// quantiles rather than extending it with an unbounded parametric fit.
var historyToolTimeQuantiles = [...]struct{ rank, millis float64 }{
	{0, 440}, {.05, 520}, {.25, 830}, {.50, 1650}, {.75, 3840},
	{.77, 4130}, {.80, 15560}, {.82, 28500}, {.85, 47900},
	{.90, 70340}, {.95, 84450}, {1, 94690},
}

func historyToolTime(run HistoricalRun, seed int64, proxyMillis int) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x70017, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	// In nine freshly observed sessions, exclusive tool time and successful
	// proxy wall time had Spearman rho 0.78 (Gaussian coefficient 0.80).
	rank := historyConditionalRank(rng, historyProxyLatencyRank(proxyMillis), 0.80)
	for i := 1; i < len(historyToolTimeQuantiles); i++ {
		lo, hi := historyToolTimeQuantiles[i-1], historyToolTimeQuantiles[i]
		if rank <= hi.rank {
			return int(math.Round(lo.millis + (hi.millis-lo.millis)*(rank-lo.rank)/(hi.rank-lo.rank)))
		}
	}
	return int(historyToolTimeQuantiles[len(historyToolTimeQuantiles)-1].millis)
}

// Synthetic tool intervals are serial, so their sum is the exclusive budget.
// The old durations are now allocation weights only. Reserve one millisecond
// per call, then use cumulative shares so rounding cannot change the total.
func (w *historyWorkload) fitToolDurations(run HistoricalRun, seed int64, turns, totalWeight int) {
	budget := max(0, historyToolTime(run, seed, w.proxyMillis)-w.toolCalls)
	var cumulativeWeight, allocated int
	for i := range turns {
		t := &w.turns[i]
		if t.tool == "" {
			continue
		}
		cumulativeWeight += t.toolDuration
		next := int(int64(budget) * int64(cumulativeWeight) / int64(totalWeight))
		t.toolDuration = 1 + next - allocated
		allocated = next
	}
}
