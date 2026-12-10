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
	// Actions elapsed time less root-session wall time includes time on both
	// sides of the session, not a separate job. Mix bounded empirical fits
	// from three disjoint UTC windows: 24 early and 35 later on 2026-12-09,
	// and 21 more on 2026-12-09/10, all matched successful attempts. Keep the
	// older heavy tail without treating it as typical of the newest window.
	windowRNG := rand.New(rand.NewPCG(uint64(seed)^0xdec09ec, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	rng := rand.New(rand.NewPCG(uint64(seed)^0xe1a95ed, uint64(run.ID)))       // #nosec G115,G404 -- reproducible simulation, not security.
	rank := rng.Float64()
	// Use a separate window draw to preserve the old remainder for runs
	// assigned to either retained component.
	if windowRNG.IntN(80) < 21 {
		return time.Duration(historyClockQuantile(rank,
			[7]int{387_000, 402_000, 428_000, 439_000, 468_000, 532_000, 534_000})) * time.Millisecond
	}
	const earlyShare = 24.0 / 59
	if rank < earlyShare {
		return time.Duration(historyClockQuantile(rank/earlyShare,
			[7]int{367_000, 393_000, 427_000, 460_000, 472_000, 501_000, 549_000})) * time.Millisecond
	}
	return time.Duration(historyClockQuantile((rank-earlyShare)/(1-earlyShare),
		[7]int{407_000, 414_000, 463_000, 491_000, 528_000, 749_000, 940_000})) * time.Millisecond
}
