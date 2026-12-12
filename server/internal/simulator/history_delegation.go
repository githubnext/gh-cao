package simulator

import (
	"math"
	"math/rand/v2"
)

const (
	historyDelegationTool   = "task"
	historyDelegationCallID = "synthetic-delegation"
)

type historyChildCall struct {
	label  string
	millis int
}

type historyDelegation struct {
	boundary int // One-based root tool boundary; zero means no delegation.
	calls    []historyChildCall
}

type historyChildFrequency struct{ count, upper int }

var (
	historyMiddleChildCDF = [...]historyChildFrequency{{2, 3}, {4, 4}, {6, 5}}
	historyHeavyChildCDF  = [...]historyChildFrequency{{5, 1}, {8, 5}, {9, 6}, {10, 7}, {12, 8}, {13, 9}, {14, 11}}
)

func historySampleChildCount(rng *rand.Rand, cdf []historyChildFrequency) int {
	pick := rng.IntN(cdf[len(cdf)-1].upper)
	for _, entry := range cdf {
		if pick < entry.upper {
			return entry.count
		}
	}
	return cdf[len(cdf)-1].count
}

// Fit to 30 successful Copilot v1 sessions created Dec 12, 2026 03–15 UTC.
// A request-band Bernoulli hurdle (0/4, 5/14, 11/12) selects a single child;
// the band-specific discrete frequencies describe matched child tool pairs.
func historyPlanDelegation(run HistoricalRun, seed int64, requests, gaps, idleMillis int) historyDelegation {
	if run.Conclusion == nil || *run.Conclusion != "success" || requests <= 10 || gaps == 0 {
		return historyDelegation{}
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0xde1e6a7e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	rate, cdf := 0.357, historyMiddleChildCDF[:]
	if requests >= 20 {
		rate, cdf = 0.917, historyHeavyChildCDF[:]
	}
	if rng.Float64() >= rate {
		return historyDelegation{}
	}
	count := historySampleChildCount(rng, cdf)

	// Use the widest existing inter-call gap. Delegation adds evidence but
	// must not move any existing request, tool or publication timestamp.
	var boundary, budget int
	for i := 1; i <= gaps; i++ {
		if gap := historyInterToolGap(idleMillis, gaps, i); gap > budget {
			boundary, budget = i, gap
		}
	}
	if budget < count {
		return historyDelegation{} // Cannot fit positive intervals in this session.
	}
	calls := make([]historyChildCall, count)
	var weight int
	for i := range calls {
		label := historyFileReadTool
		if rng.Float64() < 0.408 {
			label = historyShellTool
		}
		// Relative durations from the same cohort's 125 child calls, fitted
		// on the log scale and bounded to the observed support.
		millis := min(90, max(2, int(math.Round(math.Exp(2.915+0.790*rng.NormFloat64())))))
		calls[i] = historyChildCall{label, millis}
		weight += millis - 1
	}
	if budget < weight+count {
		// Compress cumulative shares when the simulated gap is shorter
		// than the draw; keep each pair positive and inside its parent.
		var consumed, previous int
		for i := range calls {
			consumed += calls[i].millis - 1
			next := consumed * (budget - count) / weight
			calls[i].millis = 1 + next - previous
			previous = next
		}
	}
	return historyDelegation{boundary, calls}
}

func (d historyDelegation) emit(run HistoricalRun, elapsed *int, event func(string, string, string, ...any)) {
	const parent = historyDelegationCallID
	const agent = "synthetic-child"
	started := *elapsed
	event("tool.execution_start", "agent", `{"toolCallId":%q,"toolName":%q}`, parent, historyDelegationTool)
	event("subagent.started", "agent", `{"toolCallId":%q,"agentName":"synthetic-research"}`, parent)
	for i, call := range d.calls {
		event("tool.execution_start", "agent", `{"toolCallId":"synthetic-child-%d","toolName":%q,"agentId":%q}`, i+1, call.label, agent)
		*elapsed += call.millis
		event("tool.execution_complete", "agent", `{"toolCallId":"synthetic-child-%d","agentId":%q,"success":true,"durationMs":%d}`, i+1, agent, call.millis)
	}
	// Link the SDK's child agent ID back to its root launch without adding
	// a second accounting snapshot or synthesizing child inference usage.
	event("session.result", "agent", `{"sessionId":"synthetic-%d","agentId":%q,"parentToolCallId":%q}`, run.ID, agent, parent)
	duration := *elapsed - started
	event("subagent.completed", "agent", `{"toolCallId":%q,"agentName":"synthetic-research","durationMs":%d}`, parent, duration)
	event("tool.execution_complete", "agent", `{"toolCallId":%q,"success":true,"durationMs":%d}`, parent, duration)
}
