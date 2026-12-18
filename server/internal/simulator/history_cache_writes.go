package simulator

import (
	"math"
	"math/rand/v2"
)

// Successful Copilot UAS, Dec 17, 2026, 00–06 UTC: 449 in-session
// proxy requests across 20 attempts. After the first request, writes use
// bounded positive quantiles (p1/p99 endpoints), stratified by ordinal and,
// after request two, the warm cache-read median.
var historyCacheWriteRanks = [...]float64{0, .10, .25, .50, .75, .90, .95, 1}

type historyCacheWriteCurve [len(historyCacheWriteRanks)]int

// Warm request two only. The bounded inverse CDF pools 20 successful
// Copilot attempts from Dec 17, 2026 00–06 UTC (retained quantile curve)
// and 30 from Dec 17 23:00–Dec 18 05:00 UTC (observed counts).
var historySecondCacheWrites = historyCacheWriteCurve{3_860, 4_600, 5_170, 7_280, 9_090, 9_500, 9_990, 10_370}

var historyWarmCacheWrites = [...]struct {
	readMedian int
	lowerRead  historyCacheWriteCurve
	upperRead  historyCacheWriteCurve
}{
	{
		readMedian: 35_200, // requests 3–4
		lowerRead:  historyCacheWriteCurve{280, 2_050, 2_430, 4_100, 7_960, 13_590, 19_520, 19_520},
		upperRead:  historyCacheWriteCurve{560, 830, 1_950, 3_980, 5_470, 9_320, 9_800, 9_800},
	},
	{
		readMedian: 43_200, // requests 5–8
		lowerRead:  historyCacheWriteCurve{370, 1_120, 2_240, 3_750, 6_360, 8_730, 12_020, 20_130},
		upperRead:  historyCacheWriteCurve{320, 770, 1_390, 2_270, 4_000, 5_710, 6_460, 7_280},
	},
	{
		readMedian: 56_300, // requests 9–16
		lowerRead:  historyCacheWriteCurve{130, 350, 670, 1_940, 3_770, 7_290, 9_490, 13_910},
		upperRead:  historyCacheWriteCurve{40, 390, 630, 1_070, 2_230, 4_090, 5_580, 8_970},
	},
	{
		readMedian: 44_600, // requests 17+
		lowerRead:  historyCacheWriteCurve{220, 550, 930, 1_360, 2_730, 10_820, 12_890, 17_080},
		upperRead:  historyCacheWriteCurve{310, 570, 870, 1_470, 2_360, 3_980, 4_410, 9_710},
	},
}

func historySampleCacheWrites(run HistoricalRun, seed int64) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed)^0xcac4e4217e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
}

func historyCacheWrite(run HistoricalRun, seed int64, rng *rand.Rand, request, cacheRead, freshInput int) int {
	if cacheRead == 0 {
		// Later cold requests are rare but rewrite a much larger prefix.
		if rng.Float64() < .875 {
			return 10_380
		}
		return 27_200
	}
	if request == 2 {
		// Reserve the old draw so the stream for later requests is unchanged.
		_ = rng.Float64()
		second := rand.New(rand.NewPCG(uint64(seed)^0x636163686532, uint64(run.attemptResourceID()))) // #nosec G115,G404 -- reproducible simulation, not security.
		return historySecondCacheWrites.sample(second)
	}
	// Zero writes on a warm cache were concentrated at larger fresh-input
	// additions (16 of 36 after request two; none at ten tokens or less).
	if freshInput > 10 && rng.Float64() < .44 {
		return 0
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
	fit := &historyWarmCacheWrites[band]
	if cacheRead < fit.readMedian {
		return fit.lowerRead.sample(rng)
	}
	return fit.upperRead.sample(rng)
}

func (curve *historyCacheWriteCurve) sample(rng *rand.Rand) int {
	rank := rng.Float64()
	for i := 1; i < len(curve); i++ {
		lo, hi := historyCacheWriteRanks[i-1], historyCacheWriteRanks[i]
		if rank < hi {
			return curve[i-1] + int(math.Round(float64(curve[i]-curve[i-1])*(rank-lo)/(hi-lo)))
		}
	}
	return curve[len(curve)-1]
}
