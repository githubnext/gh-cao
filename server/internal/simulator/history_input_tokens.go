package simulator

import (
	"math"
	"math/rand/v2"
)

// Successful Copilot v1 sessions, Dec 15, 2026, 15–21 UTC: 475 timed
// agent proxy requests in 26 attempts (15 with at most 16 requests, 11 longer).
// The initial prefix has two modes; longer workloads usually start in the
// smaller mode but add more fresh input as the session progresses.
var historyInitialInput = [2][5]int{
	{3220, 3225, 3230, 3235, 3245},
	{2955, 2960, 2965, 2970, 2980},
}

// Later requests usually add only a few fresh tokens. Model larger additions
// (>10 tokens) as a session-level count to retain the workload relationship,
// then place them in the loop conditional on ordinal and existing cache reads.
func historyInputTokens(run HistoricalRun, seed int64, cacheReads []int) [historyMaxRequests]int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0xf2e548, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	var inputs [historyMaxRequests]int
	long := len(cacheReads) > 16
	smallPrefixShare := .067
	if long {
		smallPrefixShare = .91
	}
	mode := 0
	if rng.Float64() < smallPrefixShare {
		mode = 1
	}
	inputs[0] = historyInputQuantile(rng, historyInitialInput[mode])

	var weights [historyMaxRequests]float64
	var misses [historyMaxRequests]int
	var missCount int
	for i := 1; i < len(cacheReads); i++ {
		request, read := i+1, cacheReads[i]
		inputs[i] = 2
		if request == 2 {
			continue // All observed second requests added exactly two tokens.
		}
		if read == 0 {
			misses[missCount] = i
			missCount++
			continue
		}
		if request <= 16 && request >= 5 && read < 30_000 {
			// Small warm-cache additions concentrate in this band (39 of
			// 44 observations), with more sevens earlier in the loop.
			u := rng.Float64()
			switch {
			case request <= 8 && u < .74, request > 8 && u < .10:
				inputs[i] = 7
			case request <= 8 && u < .78, request > 8 && u < .36:
				inputs[i] = 6
			case request <= 8 && u < .93, request > 8 && u < .73:
				inputs[i] = 5
			}
		}
		// Relative frequencies of warm-cache bursts per opportunity.
		switch {
		case !long && request > 8:
		case request <= 4 && read < 30_000:
			weights[i] = .57
		case request <= 4:
			weights[i] = .03
		default:
			weights[i] = .052
		}
	}

	// Each of the six attempts with cache misses added substantial input
	// on one miss, including the attempt with two misses. Pool their sizes.
	if missCount > 0 {
		inputs[misses[rng.IntN(missCount)]] = historyInputQuantile(rng, [5]int{605, 750, 760, 865, 895})
	}

	// Cumulative frequencies for the warm-cache burst count by workload.
	// Pool burst sizes across workloads above 16 requests (only five
	// warm bursts in the 17–23 band).
	cdf := []float64{.867, .933}
	curve := [5]int{290, 290, 495, 905, 905}
	switch {
	case len(cacheReads) >= 24:
		cdf = []float64{.143, .143, .571, .571, .857}
	case long:
		cdf = []float64{.50, .50, .75}
	}
	if long {
		curve = [5]int{20, 495, 680, 1675, 1675}
	}
	u := rng.Float64()
	count := 0
	for _, cut := range cdf {
		if u < cut {
			break
		}
		count++
	}
	for range count {
		// Sample without replacement, bounded by available requests.
		var total float64
		for _, weight := range weights[:len(cacheReads)] {
			total += weight
		}
		if total == 0 {
			break
		}
		pick := rng.Float64() * total
		for i, weight := range weights[:len(cacheReads)] {
			pick -= weight
			if pick < 0 {
				weights[i] = 0
				inputs[i] = historyInputQuantile(rng, curve)
				break
			}
		}
	}
	return inputs
}

// Interpolate the fitted quartiles, bounding both tails. Counts are rounded
// only after interpolation so the sampler does not replay raw observations.
func historyInputQuantile(rng *rand.Rand, values [5]int) int {
	u := rng.Float64() * 4
	i := int(u)
	return values[i] + int(math.Round((u-float64(i))*float64(values[i+1]-values[i])))
}
