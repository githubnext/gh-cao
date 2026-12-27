package simulator

import (
	"math/rand/v2"
	"time"
)

type historySessionTiming struct {
	start, end, completion, issue time.Time
}

func historyRunUpdatedAt(run HistoricalRun, seed int64) time.Time {
	if run.cancelledBeforeAgent() {
		return run.startedAt()
	}
	// Only runs with a recorded conclusion have a session. The queue and
	// overhead fits cover successful and failed runs; other conclusions end
	// when their session ends, so GitHub never reports a completed run that
	// finished before its own agent session.
	if run.Conclusion == nil {
		return run.CreatedAt
	}
	_, times, _ := buildHistorySession("", run, seed, false)
	return times.completion
}

func historyPlanSessionTiming(run HistoricalRun, seed int64, wall time.Duration) historySessionTiming {
	start := run.startedAt().UTC()
	times := historySessionTiming{start: start, end: start.Add(wall), completion: run.CreatedAt}
	if run.Conclusion == nil {
		return times
	}
	var remainder time.Duration
	switch *run.Conclusion {
	case "success":
		remainder = historyRunRemainder(run, seed)
	case "failure":
		// A failed attempt still queues, runs the activation jobs, and ends
		// with the detection, safe-output and conclusion jobs.
		remainder = historyFailedRunRemainder(run, seed, wall)
	default:
		// No fit exists for other conclusions; the run ends with its session.
		times.completion = times.end
		return times
	}
	times.completion = times.end.Add(remainder)
	before := historyPreSessionDelay(run, seed, remainder)
	if historySafeOutputKind(run, seed) == "create_issue" {
		// Keep the independently fitted issue delivery clock. On runs with
		// little slack, leave enough room after the agent for delivery.
		times.issue = historyIssuePublishedAt(run, seed, times.end, times.completion)
		before = min(before, times.issue.Sub(times.end)-time.Millisecond)
	}
	times.start = times.start.Add(before)
	times.end = times.end.Add(before)
	return times
}

func historyPreSessionDelay(run HistoricalRun, seed int64, remainder time.Duration) time.Duration {
	// Bounded empirical share of non-session time before the root session
	// (parts per thousand): 20 matched successful Copilot attempts from two
	// workflow cohorts, 2026-12-10 01:00–10:00 UTC. Split the existing total
	// rather than fitting two independent delays and changing run duration.
	rng := rand.New(rand.NewPCG(uint64(seed)^0x70a5e570, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	share := historyClockQuantile(rng.Float64(), [7]int{443, 453, 472, 501, 525, 549, 598})
	return time.Duration(remainder.Milliseconds()*int64(share)/1000) * time.Millisecond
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

// historyFailedRunElapsed is the Actions elapsed time of a failed attempt,
// drawn from a bounded empirical quantile table (p0/p5/p25/p50/p75/p95/p100,
// ms) pooling 56 failed attempts of one public upstream: 9 fresh attempts from
// 2026-12-23 01:42-06:58 UTC (five agent-job failures and four conclusion-job
// failures across three workflows) and 47 attempts from the 2026-12-22
// 10:57-16:25 UTC incident reconstructed from their published quantiles. The
// windows agree (p50 492 s and 482 s). A failed attempt still queues, runs the
// activation jobs and ends with the detection, safe-output and conclusion jobs,
// unlike the former model in which the run ended with its session (p50 elapsed
// 131 s). The observed time outside the agent job never fell below 320 s, but
// the unfitted failed-session wall is heavier tailed than the observed agent
// job (p95 423 s against about 175 s), so only a conservative 60 s lower bound
// is enforced; a long session still extends the run instead of being absorbed.
// The failed session wall is now fitted separately (history_failed_session_wall.go).
func historyFailedRunRemainder(run HistoricalRun, seed int64, wall time.Duration) time.Duration {
	const minimum = 60 * time.Second
	rng := rand.New(rand.NewPCG(uint64(seed)^0xfa11ed2e, uint64(run.ID)<<2|uint64(run.Attempt&3))) // #nosec G115,G404 -- reproducible simulation, not security.
	elapsed := time.Duration(historyClockQuantile(rng.Float64(),
		[7]int{385_000, 420_000, 447_000, 484_000, 534_000, 650_000, 959_000})) * time.Millisecond
	return max(elapsed-wall, minimum)
}
