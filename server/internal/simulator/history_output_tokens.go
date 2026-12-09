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

// Successful routed Copilot sessions, Dec 8–9, 2026 UTC (27 attempts,
// 448 keyed agent-phase requests, excluding routing classification). Fit
// throughput in tokens/s on log(mean proxy seconds/request); interpolate
// empirical residual quantiles to retain session-level variation.
var historyOutputRateResiduals = [...]struct{ rank, tokensPerSecond float64 }{
	{0, -26.8}, {.05, -11.1}, {.25, -4.2}, {.50, .4}, {.75, 3.3}, {.95, 15.7}, {1, 19.8},
}

func historySessionOutputTokens(run HistoricalRun, seed int64, requests, proxyMillis int) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x0f748a, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	rank := rng.Float64()
	// Hold the rate curve flat outside the observed workload range instead
	// of extrapolating throughput to shorter and longer synthetic calls.
	meanSeconds := min(27.34, max(2.68, float64(proxyMillis)/(1000*float64(requests))))
	rate := 174.5 + 17.6*math.Log(meanSeconds)
	for i := 1; i < len(historyOutputRateResiduals); i++ {
		lo, hi := historyOutputRateResiduals[i-1], historyOutputRateResiduals[i]
		if rank <= hi.rank {
			rate += lo.tokensPerSecond + (hi.tokensPerSecond-lo.tokensPerSecond)*(rank-lo.rank)/(hi.rank-lo.rank)
			break
		}
	}
	return int(math.Round(float64(proxyMillis) * rate / 1000))
}

// Apply one budget to the whole session, retaining the relative weights from
// the latency-correlated request draws. Cumulative rounding keeps the emitted
// request totals equal to the sampled session budget.
func (w *historyWorkload) fitOutputTokens(run HistoricalRun, seed int64, requests int) {
	budget := int64(historySessionOutputTokens(run, seed, requests, w.proxyMillis))
	var total, cumulative, allocated int64
	for _, r := range w.requests[:requests] {
		total += int64(r.output)
	}
	for i := range requests {
		r := &w.requests[i]
		cumulative += int64(r.output)
		next := (budget*cumulative + total/2) / total
		r.output = int(next - allocated)
		allocated = next
	}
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
