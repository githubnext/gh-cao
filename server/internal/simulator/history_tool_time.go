package simulator

import (
	"math"
	"math/rand/v2"
)

// Exclusive tool wall time in 38 successful attempts on Dec 8–9, 2026 UTC:
// paired tool intervals clipped to the session, excluding overlapping proxy
// intervals. Fit separately on either side of the gap around 10 seconds so
// interpolation does not fill the gap between the short and extended modes.
const historyShortToolTimeShare = 0.605 // 23 of 38 attempts

var (
	historyToolTimeRanks    = [...]float64{0, .05, .25, .50, .75, .90, .95, 1}
	historyShortToolTime    = [...]float64{550, 700, 950, 1_350, 1_800, 2_950, 5_150, 9_200}
	historyExtendedToolTime = [...]float64{23_000, 30_000, 48_000, 83_000, 151_000, 209_000, 244_000, 277_000}
)

func historyToolTime(run HistoricalRun, seed int64, proxyMillis int) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x70017, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	// Observed Spearman rho 0.365 with summed proxy time corresponds to a
	// Gaussian copula coefficient of 0.38. The same rank chooses the mode
	// and a duration within it; the proxy clock itself is unchanged.
	rank := historyConditionalRank(rng, historyProxyLatencyRank(proxyMillis), 0.38)
	if rank <= historyShortToolTimeShare {
		return historyToolTimeQuantile(rank/historyShortToolTimeShare, historyShortToolTime)
	}
	return historyToolTimeQuantile((rank-historyShortToolTimeShare)/(1-historyShortToolTimeShare), historyExtendedToolTime)
}

func historyToolTimeQuantile(rank float64, millis [len(historyToolTimeRanks)]float64) int {
	for i := 1; i < len(millis); i++ {
		if rank <= historyToolTimeRanks[i] {
			lo, hi := historyToolTimeRanks[i-1], historyToolTimeRanks[i]
			return int(math.Round(millis[i-1] + (millis[i]-millis[i-1])*(rank-lo)/(hi-lo)))
		}
	}
	return int(millis[len(millis)-1])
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
