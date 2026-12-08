package simulator

import (
	"math"
	"math/rand/v2"
)

// Bounded quantiles of paired main-agent tool calls from 25 successful
// attempts on Dec 8, 2026 UTC. Child-agent calls are outside this model.
var historyToolCallQuantiles = [...]struct{ rank, count float64 }{
	{0, 7}, {.05, 8.2}, {.10, 9.4}, {.25, 15}, {.50, 24},
	{.75, 33}, {.85, 34}, {.90, 35.2}, {.95, 40.8}, {1, 52},
}

func historyToolCallCount(run HistoricalRun, seed int64, requests int) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x7001ca11, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	// Observed Spearman rho with proxy request count was 0.898 (Gaussian
	// copula coefficient 0.91). Jitter discretized request ranks before coupling.
	rank := historyConditionalRank(rng, historyRequestCountRank(requests, rng.Float64()), 0.91)
	for i := 1; i < len(historyToolCallQuantiles); i++ {
		lo, hi := historyToolCallQuantiles[i-1], historyToolCallQuantiles[i]
		if rank <= hi.rank {
			return int(math.Round(lo.count + (hi.count-lo.count)*(rank-lo.rank)/(hi.rank-lo.rank)))
		}
	}
	return int(historyToolCallQuantiles[len(historyToolCallQuantiles)-1].count)
}
