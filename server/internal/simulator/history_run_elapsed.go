package simulator

import (
	"math/rand/v2"
	"time"
)

func historyRunUpdatedAt(run HistoricalRun, seed int64) time.Time {
	// The fitted cohort is successful runs with agent timing evidence. Leave
	// the placeholder clock for other conclusions and do not model queue time.
	if run.Conclusion == nil || *run.Conclusion != "success" {
		return run.CreatedAt
	}
	_, end, _ := renderHistorySession("", run, seed, false)
	return end.Add(historyRunRemainder(run, seed))
}

func historyRunRemainder(run HistoricalRun, seed int64) time.Duration {
	// Actions updated_at minus run_started_at, less the root agent session wall
	// time: 24 matched successful attempts on 2026-12-09 UTC. These bounded
	// empirical quantiles cover time outside the session, not an extra agent
	// job. Add it to the same clock used by UAS and safe-output delivery.
	rng := rand.New(rand.NewPCG(uint64(seed)^0xe1a95ed, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	remainder := historyClockQuantile(rng.Float64(), [7]int{367_000, 393_000, 427_000, 460_000, 472_000, 501_000, 549_000})
	return time.Duration(remainder) * time.Millisecond
}
