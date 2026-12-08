package simulator

import (
	"math"
	"math/rand/v2"
)

// Rounded empirical output-token quantiles from 548 successful agent-phase
// proxy requests across 41 completed attempts, 2026-12-07 to 2026-12-08 UTC.
// Bound the sparse tails and interpolate rather than replaying observations.
var historyOutputQuantiles = [...]struct{ rank, tokens float64 }{
	{0, 70}, {0.01, 92}, {0.05, 121}, {0.10, 173}, {0.15, 243},
	{0.25, 398}, {0.35, 536}, {0.45, 717}, {0.50, 802}, {0.55, 997},
	{0.60, 1198}, {0.65, 1558}, {0.70, 2102}, {0.75, 2949}, {0.80, 3626},
	{0.85, 4678}, {0.90, 6329}, {0.95, 8524}, {0.99, 14785}, {1, 17769},
}

func historyRequestOutputTokens(rng *rand.Rand, outputSlot int) int {
	// Sharing the slot with latency preserves the observed strong association
	// without changing any existing request timing or other random draws.
	u := historyOutputRank(outputSlot, rng.Float64())
	for i := 1; i < len(historyOutputQuantiles); i++ {
		hi := historyOutputQuantiles[i]
		if u <= hi.rank {
			lo := historyOutputQuantiles[i-1]
			return int(math.Round(lo.tokens + (hi.tokens-lo.tokens)*(u-lo.rank)/(hi.rank-lo.rank)))
		}
	}
	return int(historyOutputQuantiles[len(historyOutputQuantiles)-1].tokens)
}
