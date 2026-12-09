package simulator

import (
	"math/rand/v2"
	"time"
)

func historyIssuePublishedAt(run HistoricalRun, seed int64, agentEnd time.Time) time.Time {
	workflowEnd := agentEnd.Add(historyRunRemainder(run, seed))
	rng := rand.New(rand.NewPCG(uint64(seed)^0x1550e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.

	// Creation-to-delivery quantiles pooled from 28 matched issue deliveries
	// on Dec 7–9, 2026 UTC. Couple delivery to the workflow elapsed rank
	// (Spearman 0.85 on the 10 attempts with paired completion clocks).
	rank := historyConditionalRank(rng, historyIssueWorkflowRank(workflowEnd.Sub(run.CreatedAt)), 0.86)
	delay := historyClockQuantile(rank, [7]int{338_000, 357_000, 425_000, 457_000, 486_000, 546_000, 570_000})
	candidate := run.CreatedAt.Add(time.Duration(delay) * time.Millisecond)

	// Keep the existing agent and workflow clocks. A long agent loop can push
	// delivery past the fitted range, but never past workflow completion.
	if earliest := agentEnd.Add(time.Millisecond); candidate.Before(earliest) {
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
