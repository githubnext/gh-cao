package simulator

import (
	"math"
	"math/rand/v2"
)

const (
	historyShortTurnsMin, historyShortTurnsSpan = 2, 4
	historyLongTurnsMin, historyLongTurnsSpan   = 16, 17
	historyLongSessionEvery                     = 16
	historyOutputMin, historyOutputSpan         = 90, 500
	historyBoostMin, historyBoostSpan           = 1000, 4000
	historyOutputBoostEvery                     = 8

	historyShortMean           = historyShortTurnsMin + (historyShortTurnsSpan-1)/2.0
	historyLongMean            = historyLongTurnsMin + (historyLongTurnsSpan-1)/2.0
	historyBoostedRequestShare = (historyLongMean / ((historyLongSessionEvery-1)*historyShortMean + historyLongMean)) / historyOutputBoostEvery
)

// Rounded empirical latency quantiles from 868 successful agent-phase proxy
// requests (excluding routing classification) across 60 attempts on 2026-12-07 UTC.
// Interpolate between knots and bound the sparse tails.
var historyLatencyQuantiles = [...]struct{ rank, ms float64 }{
	{0, 800}, {0.05, 1520}, {0.10, 1780}, {0.20, 2520}, {0.25, 2770},
	{0.40, 3530}, {0.50, 4630}, {0.60, 6970}, {0.70, 11510}, {0.75, 14620},
	{0.80, 18780}, {0.90, 31500}, {0.95, 41800}, {0.99, 64190}, {1, 110000},
}

// Rank the legacy output slot under its synthetic mixture. Both latency and
// calibrated output tokens use this latent rank. Latency keeps the midpoint
// of each slot, while the output sampler jitters within the slot.
func historyOutputRank(output int, withinSlot float64) float64 {
	const boostShare = historyBoostedRequestShare
	const firstBoosted = historyOutputMin + historyBoostMin
	if output < firstBoosted {
		return (1 - boostShare) * (float64(output-historyOutputMin) + withinSlot) / historyOutputSpan
	}
	// The boosted output is a sum of two independent uniforms, giving a
	// trapezoidal density. The extra half slot centers the integer sum.
	x := float64(output-firstBoosted) + 0.5 + withinSlot
	switch {
	case x < historyOutputSpan:
		x = x * x / (2 * historyOutputSpan * historyBoostSpan)
	case x <= historyBoostSpan:
		x = (x - historyOutputSpan/2.0) / historyBoostSpan
	default:
		x = historyOutputSpan + historyBoostSpan - x
		x = 1 - x*x/(2*historyOutputSpan*historyBoostSpan)
	}
	return 1 - boostShare + boostShare*x
}

func historyRequestLatency(rng *rand.Rand, output int) int {
	// The sample's output/latency Spearman rho (0.981) corresponds to a
	// Gaussian copula coefficient of 0.983. Keep the legacy slot midpoint
	// so that calibrating the output token marginal does not move this clock.
	const rho = 0.983
	z := rho*math.Sqrt2*math.Erfinv(2*historyOutputRank(output, 0.5)-1) + math.Sqrt(1-rho*rho)*rng.NormFloat64()
	u := 0.5 * (1 + math.Erf(z/math.Sqrt2))
	for i := 1; i < len(historyLatencyQuantiles); i++ {
		hi := historyLatencyQuantiles[i]
		if u <= hi.rank {
			lo := historyLatencyQuantiles[i-1]
			return int(math.Round(lo.ms + (hi.ms-lo.ms)*(u-lo.rank)/(hi.rank-lo.rank)))
		}
	}
	return int(historyLatencyQuantiles[len(historyLatencyQuantiles)-1].ms)
}
