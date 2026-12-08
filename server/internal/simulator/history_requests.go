package simulator

import (
	"math"
	"math/rand/v2"
)

const historyMaxRequests = 64

// historyRequestCount samples a rounded log-normal fit to 51 completed
// attempts on 2026-12-07 UTC (successful agent-phase proxy requests, excluding
// routing classification). Bound the far tail to keep synthetic traces small.
func historyRequestCount(run HistoricalRun, seed int64, turns int) int {
	const logMean, logSigma = 2.483, 0.566
	rng := rand.New(rand.NewPCG(uint64(seed)^0xa6e17c, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.

	// The observed request count and top-level turn count had a Spearman
	// correlation of 0.986. Draw a uniform rank within the turn count's
	// probability bucket to keep that dependence and the fitted marginal,
	// without changing the simulator's existing turn distribution.
	const longShare = 1.0 / historyLongSessionEvery
	var rank float64
	if turns < historyLongTurnsMin {
		rank = (1 - longShare) * (float64(turns-historyShortTurnsMin) + rng.Float64()) / historyShortTurnsSpan
	} else {
		rank = 1 - longShare + longShare*(float64(turns-historyLongTurnsMin)+rng.Float64())/historyLongTurnsSpan
	}
	count := math.Round(math.Exp(logMean + logSigma*math.Sqrt2*math.Erfinv(2*rank-1)))
	return int(min(historyMaxRequests, max(1, count)))
}
