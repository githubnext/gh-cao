package simulator

import (
	"math"
	"math/rand/v2"
)

// Expand the non-shell local workload only in the tail. The existing paired
// call model already supplies the body and some of the tail; never remove its
// calls or borrow from the sampled shell and MCP counts.
func historyNonShellCapacity(run HistoricalRun, seed int64, shell, current, limit int) int {
	const threshold = 19
	// Expand existing above-median local workloads rather than turning a
	// short tool episode into a long one.
	if current < 9 || limit <= max(threshold, current) {
		return current
	}
	// Of 26 successful Copilot sessions on Dec 10–11, 2026 UTC, 4/10 with
	// <=12 shell calls and 1/16 with more shell calls exceeded 19 non-shell
	// calls. Use a stronger mixture for light shell workloads and constrain
	// the additions to preserve the existing paired-call workload profile.
	probability := 0.65
	if shell > 12 {
		probability = 0.12
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x6c6f63616c, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	if rng.Float64() >= probability && current <= threshold {
		return current
	}
	// Shifted log-normal fit on the five positive excesses, rounded to counts
	// and bounded by the remaining paired-call and clock budget.
	excess := math.Round(math.Exp(2.30 + 0.69*rng.NormFloat64()))
	return max(current, threshold+int(min(float64(limit-threshold), max(1, excess))))
}
