package simulator

import (
	"fmt"
	"testing"
	"time"
)

// Sixteen successful create_issue deliveries from one public gh-aw upstream
// (2026-12-21 to 2026-12-22 UTC) landed inside their safe_outputs job window
// every time, 75 to 121 s (median 96 s) before the run ended.
func TestHistoryIssueIsPublishedInsideSafeOutputsJob(t *testing.T) {
	scenario := historyJobStepsScenario(6000)
	samples, _ := historyChainSamples(t, scenario, 6000)
	replay, _ := historyChainSamples(t, scenario, 6000)
	var anchored int
	var tails, toEnd, sinceStart []float64
	for i, sample := range samples {
		if sample.times.issue.IsZero() {
			continue
		}
		job, ok := sample.job(historyChainSafeOutputs)
		if !ok {
			t.Fatalf("run %d: issue producer has a chain without a safe_outputs job", sample.run.ID)
		}
		anchored++
		issue := sample.times.issue
		if issue.Before(job.started) || !issue.Before(job.completed) {
			t.Fatalf("run %d: issue %v outside safe_outputs job %v to %v", sample.run.ID, issue, job.started, job.completed)
		}
		if !replay[i].times.issue.Equal(issue) || issue.Nanosecond()%int(time.Millisecond) != 0 {
			t.Fatalf("run %d: anchored issue time is not reproducible at millisecond resolution", sample.run.ID)
		}
		tails = append(tails, job.completed.Sub(issue).Seconds())
		sinceStart = append(sinceStart, issue.Sub(job.started).Seconds())
		toEnd = append(toEnd, sample.times.completion.Sub(issue).Seconds())
	}
	if anchored < 400 {
		t.Fatalf("only %d anchored issue deliveries", anchored)
	}
	spread := func(values []float64) string {
		return fmt.Sprintf("p5/p50/p95 %.1f/%.1f/%.1f", quantileOf(values, .05), quantileOf(values, .5), quantileOf(values, .95))
	}
	t.Logf("n=%d; issue to safe_outputs end s: %s; since job start s: %s; to run end s: %s", anchored, spread(tails), spread(sinceStart), spread(toEnd))
	within := func(name string, values []float64, p, want, tolerance float64) {
		t.Helper()
		got := quantileOf(values, p)
		if got < want*(1-tolerance) || got > want*(1+tolerance) {
			t.Errorf("%s p%.0f = %.1f s, want %.1f s within %.0f%%", name, p*100, got, want, tolerance*100)
		}
	}
	// Fitted tail table, in seconds, before whole-second job clock truncation.
	within("delivery to safe_outputs end", tails, .5, 4.3, .15)
	within("delivery to safe_outputs end", tails, .95, 6.0, .15)
	// Observed 96 s; the existing post-agent chain model ends 70 s after the
	// safe_outputs job against 82 s observed, so allow 25%.
	within("delivery to run end", toEnd, .5, 96, .25)
}

func TestHistoryIssueAnchorKeepsAgentOnlyAttemptsOnProvisionalClock(t *testing.T) {
	scenario := historyJobStepsScenario(6000)
	scenario.defaults()
	var checked int
	for offset := range 6000 {
		run := scenario.HistoricalRun(0, offset)
		clock, err := historySessionClock(run, scenario.Seed)
		if err != nil || clock.issue.IsZero() {
			continue
		}
		window, ok := historyAgentJobWindow(run, scenario.Seed)
		if ok {
			if _, ok = historyAttemptChain(run, scenario.Seed, window); ok {
				continue
			}
		}
		_, times, _ := buildHistorySession("", run, scenario.Seed, false)
		if !times.issue.Equal(clock.issue) || !times.issue.After(clock.end) || !times.issue.Before(clock.completion) {
			t.Fatalf("run %d: agent-only issue %v moved from provisional %v", run.ID, times.issue, clock.issue)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no agent-only issue producers to check")
	}
}
