package simulator

import (
	"math"
	"math/rand/v2"
)

type historyIdle struct {
	startup, between, wrapup int
}

// Fit the time outside the union of model-request and matched tool intervals
// in 16 completed agent sessions on 2026-12-08 UTC. Fit the opening and closing
// gaps with bounded empirical quantiles and the interior gap with a log-normal
// conditional on the request count. Do not count overlapping calls as idle.
func historySessionIdle(run HistoricalRun, seed int64, requests int) historyIdle {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x1d1e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	return historyIdle{
		startup: historyClockQuantile(rng.Float64(), [7]int{126, 127, 156, 190, 202, 216, 217}),
		between: int(math.Round(math.Exp(3.132 + 1.057*math.Log(float64(requests)) + 0.210*rng.NormFloat64()))),
		wrapup:  historyClockQuantile(rng.Float64(), [7]int{38, 41, 50, 60, 66, 83, 91}),
	}
}

// Use cumulative shares to distribute the integer budget without losing milliseconds.
func historyInterToolGap(idleMillis, tools, boundary int) int {
	return idleMillis*boundary/tools - idleMillis*(boundary-1)/tools
}

func historyClockQuantile(rank float64, millis [7]int) int {
	ranks := [...]float64{0, 0.05, 0.25, 0.50, 0.75, 0.95, 1}
	for i := 1; i < len(ranks); i++ {
		if rank <= ranks[i] {
			fraction := (rank - ranks[i-1]) / (ranks[i] - ranks[i-1])
			return millis[i-1] + int(math.Round(fraction*float64(millis[i]-millis[i-1])))
		}
	}
	return millis[len(millis)-1]
}
