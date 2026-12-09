package simulator

import "math/rand/v2"

type historyExtraRequests struct {
	count, cumulativeWeight int
}

// Fit the number of requests not represented by a new main-agent turn, given
// the successful agent proxy request count (excludes routing classification).
// The categorical weights summarize 45 completed Copilot attempts on
// Dec 8, 2026 UTC. Larger sessions more often make multiple requests per turn.
var (
	historyShortExtraRequests = [...]historyExtraRequests{{0, 18}, {1, 19}, {2, 21}, {3, 22}}
	historyMidExtraRequests   = [...]historyExtraRequests{{0, 6}, {2, 9}, {3, 12}, {5, 13}}
	historyLongExtraRequests  = [...]historyExtraRequests{{3, 3}, {4, 5}, {5, 7}, {6, 8}, {7, 9}, {11, 10}}
)

func historyTurnCount(run HistoricalRun, seed int64, requests int) int {
	weights := historyShortExtraRequests[:]
	if requests >= 24 {
		weights = historyLongExtraRequests[:]
	} else if requests >= 16 {
		weights = historyMidExtraRequests[:]
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x7475726e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	rank := rng.IntN(weights[len(weights)-1].cumulativeWeight)
	for i := 0; i < len(weights)-1; i++ {
		if rank < weights[i].cumulativeWeight {
			return max(1, requests-weights[i].count)
		}
	}
	return max(1, requests-weights[len(weights)-1].count)
}
