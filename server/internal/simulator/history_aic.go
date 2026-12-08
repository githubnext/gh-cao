package simulator

import (
	"math"
	"math/rand/v2"
)

// Bounded empirical quantiles of successful agent-phase proxy inference AIC
// (excluding classification) across 58 completed attempts, Dec 7–8, 2026 UTC.
// The latency column ranks summed proxy time under the unchanged simulator
// workload (6,391 sessions, separate calibration seed). It excludes tool time.
var historyAICQuantiles = [...]struct{ rank, latencyMs, aic float64 }{
	{0, 4800, .519}, {.01, 14700, .586}, {.05, 32500, .662},
	{.10, 46700, .711}, {.15, 57400, .774}, {.25, 76100, .877},
	{.35, 96500, 1.146}, {.45, 117300, 1.430}, {.50, 128900, 1.502},
	{.55, 140600, 1.643}, {.60, 153200, 2.882}, {.65, 168200, 3.962},
	{.70, 185500, 4.497}, {.75, 203400, 5.110}, {.80, 227800, 6.456},
	{.85, 256900, 8.256}, {.90, 303900, 9.774}, {.95, 415500, 11.828},
	{.99, 701200, 16.260}, {1, 1221000, 18.381},
}

const historyAICUnits = 10_000 // per credit, matching proxy event precision

func historyProxyLatencyRank(latencyMs int) float64 {
	for i := 1; i < len(historyAICQuantiles); i++ {
		lo, hi := historyAICQuantiles[i-1], historyAICQuantiles[i]
		if float64(latencyMs) <= hi.latencyMs {
			fraction := max(0, (float64(latencyMs)-lo.latencyMs)/(hi.latencyMs-lo.latencyMs))
			return lo.rank + (hi.rank-lo.rank)*fraction
		}
	}
	return 1
}

// Draw a Gaussian-copula rank with the given dependence on the workload rank.
func historyConditionalRank(rng *rand.Rand, latencyRank, rho float64) float64 {
	latencyRank = min(0.999999, max(0.000001, latencyRank)) // keep the inverse normal finite
	z := rho*math.Sqrt2*math.Erfinv(2*latencyRank-1) + math.Sqrt(1-rho*rho)*rng.NormFloat64()
	return 0.5 * (1 + math.Erf(z/math.Sqrt2))
}

func historySessionAIC(run HistoricalRun, seed int64, latencyMs int) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0xa1c810, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	// Gaussian copula: the measured Spearman rho with summed proxy latency
	// (0.962) maps to a Gaussian coefficient of 0.965. Latency also shares
	// workload rank with output tokens and the number of requests.
	rank := historyConditionalRank(rng, historyProxyLatencyRank(latencyMs), 0.965)
	for i := 1; i < len(historyAICQuantiles); i++ {
		lo, hi := historyAICQuantiles[i-1], historyAICQuantiles[i]
		if rank <= hi.rank {
			aic := lo.aic + (hi.aic-lo.aic)*(rank-lo.rank)/(hi.rank-lo.rank)
			return int(math.Round(aic * historyAICUnits))
		}
	}
	return int(math.Round(historyAICQuantiles[len(historyAICQuantiles)-1].aic * historyAICUnits))
}
