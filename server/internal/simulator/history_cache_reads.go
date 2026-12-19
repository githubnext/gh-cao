package simulator

import (
	"math"
	"math/rand/v2"
)

// Successful Copilot v1 sessions, Dec 15, 2026, 15–20 UTC: 423 timed
// agent-phase proxy requests after the first, from 22 attempts. Condition on
// request ordinal to capture warm-up and saturation. Request two clusters
// tightly around two prefix sizes; later bins have a zero mass and a bounded
// empirical quantile curve for positive counts (tails clipped at p1/p99).
var historyCacheReadRanks = [...]float64{0, .05, .10, .25, .50, .75, .90, .95, 1}

var historyCacheReadBands = [...]struct {
	zeroShare float64
	positive  [len(historyCacheReadRanks)]int
}{
	{.114, [9]int{10_400, 23_400, 27_600, 29_600, 38_900, 40_900, 42_700, 43_800, 50_100}}, // requests 3–4
	{.026, [9]int{10_400, 10_400, 11_100, 20_100, 42_500, 49_600, 57_200, 65_200, 68_800}}, // requests 5–8
	{0, [9]int{19_000, 21_300, 24_200, 34_700, 53_500, 61_100, 67_400, 70_800, 74_400}},    // requests 9–16
	{.006, [9]int{19_200, 23_600, 30_300, 34_900, 47_700, 57_500, 65_000, 69_500, 70_400}}, // requests 17+
}

const historySmallSecondPrefixShare = .409 // 9 of 22 second requests had the smaller prefix.

// The Dec 15–17, 2026 fit pools three disjoint windows: 53 of 82 successful
// Copilot v1 attempts recorded a positive first cache read. In the latest 40
// attempts it was either zero or one of two prefixes, and the second read
// identified which prefix was available. Use the same split for the paired
// first write (cold requests create a larger prefix).
func historyFirstCacheUsage(run HistoricalRun, seed int64, secondRead int) (read, write int) {
	rng := rand.New(rand.NewPCG(uint64(seed)^0xf1257cac4e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	warm := rng.Float64() < .646
	small := secondRead < 25_000
	if secondRead == 0 { // A one-request session has no second prefix to condition on.
		small = rng.Float64() < historySmallSecondPrefixShare
	}
	if small {
		if warm {
			return 7_500, 11_910
		}
		return 0, 19_410
	}
	if warm {
		return 12_500, 17_960
	}
	return 0, 30_450
}

type historyCacheReads struct {
	rng *rand.Rand
	z   float64
}

func historySampleCacheReads(run HistoricalRun, seed int64) historyCacheReads {
	return historyCacheReads{rng: rand.New(rand.NewPCG(uint64(seed)^0xcac4e2ead, uint64(run.ID)))} // #nosec G115,G404 -- reproducible simulation, not security.
}

// next labels the second and subsequent requests in order. Correlate the
// percentile draws to keep a shared context across neighboring requests. The
// adjacent normal-score correlation across ordinal bins in the fit was .728.
func (reads *historyCacheReads) next(request int) int {
	innovation := reads.rng.NormFloat64()
	if request == 2 {
		reads.z = innovation
	} else {
		const rho = .73
		reads.z = rho*reads.z + math.Sqrt(1-rho*rho)*innovation
	}
	rank := .5 * math.Erfc(-reads.z/math.Sqrt2)
	if request == 2 {
		if rank < historySmallSecondPrefixShare {
			return 19_400
		}
		return 30_450
	}
	band := 0
	switch {
	case request >= 17:
		band = 3
	case request >= 9:
		band = 2
	case request >= 5:
		band = 1
	}
	fit := &historyCacheReadBands[band]
	if rank < fit.zeroShare {
		return 0
	}
	rank = (rank - fit.zeroShare) / (1 - fit.zeroShare)
	for i := 1; i < len(fit.positive); i++ {
		lo, hi := historyCacheReadRanks[i-1], historyCacheReadRanks[i]
		if rank <= hi {
			return fit.positive[i-1] + int(math.Round(float64(fit.positive[i]-fit.positive[i-1])*(rank-lo)/(hi-lo)))
		}
	}
	return fit.positive[len(fit.positive)-1]
}
