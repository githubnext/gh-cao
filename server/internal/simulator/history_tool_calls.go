package simulator

import (
	"math"
	"math/rand/v2"
)

const historyToolCallRequestRho = 0.91

// Bounded quantiles of paired main-agent tool calls from 25 successful
// attempts on Dec 8, 2026 UTC. Child-agent calls are outside this model.
var historyToolCallQuantiles = [...]struct{ rank, count float64 }{
	{0, 7}, {.05, 8.2}, {.10, 9.4}, {.25, 15}, {.50, 24},
	{.75, 33}, {.85, 34}, {.90, 35.2}, {.95, 40.8}, {1, 52},
}

func historyUsesShortToolCount(requests, toolMillis int) bool {
	return requests >= 5 && requests <= 8 && toolMillis <= 1000
}

// Five successful Copilot v1 sessions on Dec 14, 2026 (04–18 UTC) had
// 5–8 proxy requests and less than one second of paired root tool wall time.
// The paired counts were 7, 9, and 12 with cumulative probabilities .60,
// .80, and 1. Keep the previous request-rank coupling; the fresh cohort is
// too small to re-estimate the copula or generalize to longer tool loops.
func historyShortToolCallCount(run HistoricalRun, seed int64, requests int) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x5a077ca11, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	lo, hi := historyRequestCountRank(5, 0), historyRequestCountRank(8, 1)
	requestRank := (historyRequestCountRank(requests, rng.Float64()) - lo) / (hi - lo)
	rank := historyConditionalRank(rng, requestRank, historyToolCallRequestRho)
	switch {
	case rank < 0.60:
		return 7
	case rank < 0.80:
		return 9
	default:
		return 12
	}
}

func historyToolCallCount(run HistoricalRun, seed int64, requests int) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x7001ca11, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	// Observed Spearman rho with proxy request count was 0.898 (Gaussian
	// copula coefficient 0.91). Jitter discretized request ranks before coupling.
	rank := historyConditionalRank(rng, historyRequestCountRank(requests, rng.Float64()), historyToolCallRequestRho)
	for i := 1; i < len(historyToolCallQuantiles); i++ {
		lo, hi := historyToolCallQuantiles[i-1], historyToolCallQuantiles[i]
		if rank <= hi.rank {
			return int(math.Round(lo.count + (hi.count-lo.count)*(rank-lo.rank)/(hi.rank-lo.rank)))
		}
	}
	return int(historyToolCallQuantiles[len(historyToolCallQuantiles)-1].count)
}
