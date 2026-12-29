package simulator

// Failed-attempt agent session wall time. The agent job of a failed attempt
// spans its session, and real failures end much sooner than the success-fitted
// request workload implies: the simulated failed wall had p50/p95 132/429 s
// (n=200,000 at seed 42) against agent-job p50/p95 121/198 s observed. The
// natural quantiles were re-measured (n=200,000, seed 42) after failed request
// counts were fitted separately (see history_failed_requests.go).
//
// Evidence: 77 failed attempts of one public upstream: 30 fresh attempts from
// 2026-12-26 20:29 to 2026-12-27 00:41 UTC (agent-job duration from the job
// listing; 25 with a recorded session, 5 early start-up failures) pooled with
// 47 attempts from the 2026-12-22 10:57-16:25 UTC incident reconstructed from
// their published p5-p95 quantiles. The two windows agree (p50 146 s and 103 s
// with the start-up failures in the second; pooled log-normal mu 4.77, sigma
// 0.38, KS 0.053). The pooled bounded empirical quantiles below keep the
// observed tail; the 391 s maximum is a single run.
//
// The workload draws stay untouched. The natural wall (requests, tool and idle
// time) is mapped through a monotone piecewise-linear quantile transfer to the
// fitted marginal, so a long natural workload remains the longest failure and
// the fitted AIC, token and tool draws keep their existing coupling. Only the
// timed request latencies and the interior idle gap are stretched; start-up,
// wrap-up and tool durations are unchanged and every request keeps at least
// one millisecond. Session cost follows the stretched proxy time, the contract
// that ties AIC to summed request latency.
var (
	// Quantile ranks 0, 5, 25, 50, 75, 90, 95, 99 and 100%.
	historyFailedWallNatural = [...]int{18_037, 60_103, 97_314, 131_478, 174_685, 230_255, 292_858, 565_727, 1_271_045}
	historyFailedWallFitted  = [...]int{38_000, 62_000, 94_000, 121_000, 152_000, 182_000, 198_000, 260_000, 391_000}
)

// historyFailedWallTarget maps a natural failed session wall (ms) to the fitted
// marginal. Walls beyond the table are clamped to its last knot.
func historyFailedWallTarget(natural int) int {
	if natural <= historyFailedWallNatural[0] {
		return historyFailedWallFitted[0]
	}
	for i := 1; i < len(historyFailedWallNatural); i++ {
		if natural <= historyFailedWallNatural[i] {
			lo, hi := historyFailedWallNatural[i-1], historyFailedWallNatural[i]
			span := historyFailedWallFitted[i] - historyFailedWallFitted[i-1]
			return historyFailedWallFitted[i-1] + int((int64(natural-lo)*int64(span)+int64(hi-lo)/2)/int64(hi-lo))
		}
	}
	return historyFailedWallFitted[len(historyFailedWallFitted)-1]
}

// historyFitFailedWall stretches the timed request latencies and the interior
// idle gap of a failed session so its wall time follows the fitted marginal,
// and returns the new wall time. fixed is the unscaled part of the wall.
func historyFitFailedWall(workload *historyWorkload, idle *historyIdle, requests, fixed int) int {
	variable := idle.between
	if workload.toolCalls == 0 {
		variable = 0
	}
	for _, r := range workload.requests[:requests] {
		variable += r.latency
	}
	natural := fixed + variable
	target := historyFailedWallTarget(natural)
	// Keep one millisecond per request even when the fixed time exceeds the target.
	budget := max(requests+1, target-fixed)
	if variable <= 0 || budget == variable {
		return natural
	}
	var assigned, scaled int
	for i := range requests {
		// Cumulative rounding keeps the stretched total exact.
		assigned += workload.requests[i].latency
		next := int(int64(assigned) * int64(budget) / int64(variable))
		workload.requests[i].latency = max(1, next-scaled)
		scaled += workload.requests[i].latency
	}
	workload.proxyMillis = scaled
	if workload.toolCalls > 0 {
		idle.between = max(1, int(int64(idle.between)*int64(budget)/int64(variable)))
		scaled += idle.between
	}
	return fixed + scaled
}
