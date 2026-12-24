package simulator

import "math/rand/v2"

// Model-routing selection labels, effort tier and mode of a routed attempt.
// Fitted to the 44 routed Copilot attempts (selection status "selected") of
// one public upstream created 2026-12-23 21:15-22:43 UTC, across 15 workflows.
// The former model labelled every selection chore/repository, drew complexity
// uniformly from easy/medium/hard and effort uniformly from low/medium/high,
// tiers that real routing never reported; observed attempts were mostly
// review work at medium complexity on the top effort tier. Bounded empirical
// categorical tables (counts out of 44) keep the observed joint structure:
// scope follows task type, and the effort tier follows the resolved mode.
// Complexity is drawn independently (effort given complexity is too sparse to
// condition on).
type historyLabelCount struct {
	value string
	count int
}

type historyTaskScope struct {
	taskType, scope string
	count           int
}

var (
	// Joint task type and scope.
	historyRoutingTaskScopes = [...]historyTaskScope{
		{"review", "multi_file", 22}, {"chore", "subsystem", 7}, {"fix", "subsystem", 4},
		{"analyze", "multi_file", 3}, {"review", "subsystem", 3}, {"chore", "multi_file", 2},
		{"implement", "subsystem", 1}, {"refactor", "subsystem", 1}, {"chore", "local", 1},
	}
	historyRoutingComplexities = [...]historyLabelCount{{"medium", 32}, {"hard", 7}, {"easy", 4}, {"trivial", 1}}
	// Joint resolved mode and configured objective mode ("auto" resolves to the
	// mode).
	historyRoutingModes = [...]struct {
		mode, objective string
		count           int
	}{
		{"economy", "economy", 28}, {"balanced", "economy", 5}, {"economy", "auto", 3},
		{"balanced", "auto", 3}, {"economy", "balanced", 3}, {"balanced", "balanced", 2},
	}
	// Effort tier given the resolved mode.
	historyRoutingEfforts = map[string][]historyLabelCount{
		"economy":  {{"xhigh", 24}, {"medium", 7}, {"max", 2}, {"high", 1}},
		"balanced": {{"xhigh", 5}, {"high", 3}, {"medium", 2}},
	}
)

// historyPickCount returns the index of the bucket holding rank u in [0, 1).
func historyPickCount(u float64, total int, count func(int) int, n int) int {
	target := int(u * float64(total))
	for i := range n {
		if target -= count(i); target < 0 {
			return i
		}
	}
	return n - 1
}

// historyRoutingLabels draws one routed attempt's selection labels from a
// separate PRNG stream so no other draw of the session changes.
func historyRoutingLabels(run HistoricalRun, seed int64) (taskType, scope, complexity, mode, objective, effort string) {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x1ab31ed, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	i := historyPickCount(rng.Float64(), 44, func(i int) int { return historyRoutingTaskScopes[i].count }, len(historyRoutingTaskScopes))
	taskType, scope = historyRoutingTaskScopes[i].taskType, historyRoutingTaskScopes[i].scope
	i = historyPickCount(rng.Float64(), 44, func(i int) int { return historyRoutingComplexities[i].count }, len(historyRoutingComplexities))
	complexity = historyRoutingComplexities[i].value
	i = historyPickCount(rng.Float64(), 44, func(i int) int { return historyRoutingModes[i].count }, len(historyRoutingModes))
	mode, objective = historyRoutingModes[i].mode, historyRoutingModes[i].objective
	efforts := historyRoutingEfforts[mode]
	total := 0
	for _, e := range efforts {
		total += e.count
	}
	i = historyPickCount(rng.Float64(), total, func(i int) int { return efforts[i].count }, len(efforts))
	return taskType, scope, complexity, mode, objective, efforts[i].value
}
