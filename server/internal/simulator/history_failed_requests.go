package simulator

import "math"

// Failed-attempt proxy request count. Failed sessions stop at a driver exit
// rather than running a task to completion, so their request counts form a
// narrow band instead of the wide success-fitted log-normal (p5/p50/p95 of
// about 5/12/30 requests).
//
// Evidence: 39 failed attempts with a recorded session from one public
// upstream: 25 fresh attempts from 2026-12-26 20:29 to 2026-12-27 00:41 UTC
// (p5/p50/p95 10/12/17) pooled with 14 fresh attempts created 2026-12-28 11:23
// to 13:43 UTC (7-16 requests, plus one 86-request long session). The body is
// log-normal with mu 2.48 and sigma 0.18 (pooled, bounded KS 0.09 against the
// 14 raw observations); pooled empirical p5/p25/p50/p75/p95 are 9/11/12/13/16.
// One of 39 sessions (about 3%) ran a long workload, so that share keeps the
// success-fitted tail instead of being truncated. Most observations come from
// one workflow cohort; the rate is a modelled cohort, not a workflow-specific
// claim.
const (
	historyFailedRequestLogMean, historyFailedRequestLogSigma = 2.48, 0.18
	// Share of failed sessions that run a long workload, drawn from the upper
	// decile of the success-fitted marginal.
	historyFailedRequestTailShare = 0.03
	historyFailedRequestTailFloor = 0.90
)

// historyFailedRequestCount maps the workload-slot rank of a failed session to
// its fitted request count. Keeping the rank preserves the coupling between
// request count and the legacy workload slots; no new draws are taken.
func historyFailedRequestCount(rank float64) int {
	body := 1 - historyFailedRequestTailShare
	var count float64
	if rank < body {
		// Bound the body at its 0.5th and 99.5th percentiles.
		u := min(0.995, max(0.005, rank/body))
		count = math.Exp(historyFailedRequestLogMean + historyFailedRequestLogSigma*math.Sqrt2*math.Erfinv(2*u-1))
	} else {
		u := historyFailedRequestTailFloor + (1-historyFailedRequestTailFloor)*(rank-body)/historyFailedRequestTailShare
		u = min(u, 1-1e-9)
		count = math.Exp(historyRequestLogMean + historyRequestLogSigma*math.Sqrt2*math.Erfinv(2*u-1))
	}
	return int(min(historyMaxRequests, max(1, math.Round(count))))
}
