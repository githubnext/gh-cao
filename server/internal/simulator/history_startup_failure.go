package simulator

import (
	"math/rand/v2"
	"time"
)

// Agent start-up failures. Some failed attempts never start the agent: the
// runner fails a setup step of the agent job, the harness records execution
// state "not_started", and the session holds no prompt, request, token or tool
// event. The former model gave every failed attempt an assistant session.
//
// Evidence (counts and durations only) from one public gh-aw upstream, outside
// the 2026-12-22 incident: 4 of 20 failed attempts on 2026-12-29 15:31-16:51 UTC
// (agent job 42, 51, 148 and 168 s; the 3 other failures were queued
// pull-request runs that never reached the agent) and 5 of 30 on 2026-12-26
// 20:29 to 2026-12-27 00:41 UTC, 9 of 50 in all (share 0.18). The incident
// day's 40 start-up failures supply the duration body (agent job p5-p95
// 77/90/103/129/174 s); with the fresh attempts the pooled n=44 quantile table
// below has p50 104 s. Bounded empirical quantiles keep the short fresh
// attempts (KS 0.09 against the incident quantiles reconstructed to 40 points
// plus the 4 fresh attempts).
const historyStartupFailureShare = 0.18

// Quantile ranks 0, 5, 25, 50, 75, 95 and 100% of the agent-job wall (ms).
var historyStartupWallMs = [7]int{42_000, 60_000, 88_000, 104_000, 130_000, 170_000, 200_000}

// historyStartupFailure reports whether a failed attempt never started its
// agent, and the agent-job wall time until the runner gave up. The separate
// PRNG stream leaves every other draw of the session unchanged. seed is the
// attempt's session seed.
func historyStartupFailure(run HistoricalRun, seed int64) (time.Duration, bool) {
	if run.Conclusion == nil || *run.Conclusion != "failure" {
		return 0, false
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x57a27fa1, uint64(run.ID)<<2|uint64(run.Attempt&3))) // #nosec G115,G404 -- reproducible simulation, not security.
	if rng.Float64() >= historyStartupFailureShare {
		return 0, false
	}
	return time.Duration(historyClockQuantile(rng.Float64(), historyStartupWallMs)) * time.Millisecond, true
}
