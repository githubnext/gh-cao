package simulator

import (
	"math/rand/v2"
	"slices"
	"time"
)

func historyIssuePublishedAt(run HistoricalRun, seed int64, earliestAgentEnd, workflowEnd time.Time) time.Time {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x1550e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.

	// Creation-to-delivery quantiles pooled from 28 matched issue deliveries
	// on Dec 7–9, 2026 UTC. Couple delivery to the workflow elapsed rank
	// (Spearman 0.85 on the 10 attempts with paired completion clocks).
	rank := historyConditionalRank(rng, historyIssueWorkflowRank(workflowEnd.Sub(run.CreatedAt)), 0.86)
	delay := historyClockQuantile(rank, [7]int{338_000, 357_000, 425_000, 457_000, 486_000, 546_000, 570_000})
	candidate := run.CreatedAt.Add(time.Duration(delay) * time.Millisecond)

	// A long agent loop can push delivery past the fitted range, but never
	// past workflow completion. Place the session within that budget.
	if earliest := earliestAgentEnd.Add(time.Millisecond); candidate.Before(earliest) {
		return earliest
	}
	if latest := workflowEnd.Add(-time.Millisecond); candidate.After(latest) {
		return latest
	}
	return candidate
}

func historyIssueWorkflowRank(elapsed time.Duration) float64 {
	// Approximate the refitted workflow elapsed CDF for synthetic issue
	// producers (988 runs). Keep delivery conditioned on completion rank
	// without applying the wider elapsed distribution to the delivery delay.
	type knot struct{ millis, rank float64 }
	knots := [...]knot{{386_000, 0}, {483_000, .05}, {562_000, .25}, {649_000, .5}, {788_000, .75}, {1_072_000, .95}, {1_598_000, 1}}
	millis := float64(elapsed.Milliseconds())
	for i := 1; i < len(knots); i++ {
		lo, hi := knots[i-1], knots[i]
		if millis <= hi.millis {
			return lo.rank + (hi.rank-lo.rank)*max(0, (millis-lo.millis)/(hi.millis-lo.millis))
		}
	}
	return 1
}

// Time from a create_issue delivery to the end of the safe_outputs job that
// made it (p0/p5/p25/p50/p75/p95/p100, ms). Sixteen successful deliveries from
// one public gh-aw upstream, 2026-12-21 to 2026-12-22 UTC, all landed inside
// their safe_outputs job window, between 2.4 and 5.7 s before it ended. Job
// clocks are truncated to whole seconds, so the observed tails are shortened by
// half a second on average; the table adds that back, and the API truncation
// restores the observed values.
var historyIssueSafeOutputsTailMs = [7]int{2850, 3000, 3300, 4300, 5100, 6000, 6200}

// historyAnchoredIssueTime places the issue delivery inside the safe_outputs
// job of the attempt chain, as a real create_issue is created by that job. A
// run with no modeled chain (an agent-only attempt) keeps the provisional
// delivery clock, which has no job to anchor to.
func historyAnchoredIssueTime(run HistoricalRun, seed int64, timing historySessionTiming) time.Time {
	if timing.issue.IsZero() {
		return timing.issue
	}
	window, ok := historyAgentJobWindow(run, seed)
	if !ok {
		return timing.issue
	}
	chain, ok := historyAttemptChain(run, seed, window)
	if !ok {
		return timing.issue
	}
	i := slices.IndexFunc(chain, func(job historyChainJob) bool { return job.slot == historyChainSafeOutputs })
	if i < 0 {
		return timing.issue
	}
	job := chain[i]
	// A separate stream keeps every other draw unchanged.
	rng := rand.New(rand.NewPCG(uint64(run.sessionSeed(seed))^0x69737375656f7574, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	tail := time.Duration(historyClockQuantile(rng.Float64(), historyIssueSafeOutputsTailMs)) * time.Millisecond
	published := job.completed.Add(-tail)
	if !published.After(job.started) {
		// A short job leaves no room for the full tail; publish mid-job.
		published = job.started.Add(job.completed.Sub(job.started) / 2)
	}
	// Event clocks have millisecond resolution; the artifact and the API agree.
	return published.Truncate(time.Millisecond)
}
