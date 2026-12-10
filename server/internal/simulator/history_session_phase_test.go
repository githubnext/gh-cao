package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"
)

func TestHistorySuccessfulSessionPhaseDistribution(t *testing.T) {
	const runsPerRepo = 1_000
	s := Scenario{Seed: 42, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var before, after, shares []int64
	for i := range 8 * runsPerRepo {
		run := s.HistoricalRun(i/runsPerRepo, i%runsPerRepo)
		if run.Conclusion == nil || *run.Conclusion != "success" {
			continue
		}
		repository := repositoryName(i / runsPerRepo)
		trace, err := historySession(repository, run, s.Seed)
		if err != nil {
			t.Fatal(err)
		}
		if len(before) == 0 {
			replay, err := historySession(repository, run, s.Seed)
			if err != nil || !bytes.Equal(replay, trace) {
				t.Fatalf("session did not replay with the same seed and run: %v", err)
			}
		}
		var start, end time.Time
		for line := range bytes.Lines(trace) {
			var event struct {
				Type      string
				Timestamp time.Time
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			switch event.Type {
			case "session.start":
				start = event.Timestamp
			case "session.result":
				end = event.Timestamp
			}
		}
		completion := historyRunUpdatedAt(run, s.Seed)
		if start.Before(run.CreatedAt) || !end.After(start) || !completion.After(end) {
			t.Fatalf("run %d: expected run start ≤ session start < session result < run completion", run.ID)
		}
		pre, post := start.Sub(run.CreatedAt), completion.Sub(end)
		if pre+post != historyRunRemainder(run, s.Seed) {
			t.Fatalf("run %d: placing the session changed the total non-session time", run.ID)
		}
		before = append(before, pre.Milliseconds())
		after = append(after, post.Milliseconds())
		if historySafeOutputKind(run, s.Seed) != "create_issue" {
			// Issue delivery imposes a deadline; verify the fitted CDF on
			// runs without that constraint.
			shares = append(shares, pre.Milliseconds()*1000/(pre+post).Milliseconds())
		}
	}
	if len(before) < 3_500 || len(shares) < 2_500 {
		t.Fatalf("insufficient sample: %d successes (%d unconstrained)", len(before), len(shares))
	}
	quantiles := func(xs []int64) (qs [5]int64) {
		slices.Sort(xs)
		for i, p := range [...]int{5, 25, 50, 75, 95} {
			qs[i] = xs[(p*len(xs)+99)/100-1]
		}
		return qs
	}
	pre, post, share := quantiles(before), quantiles(after), quantiles(shares)
	t.Logf("n=%d; pre/post-session ms p5/p25/p50/p75/p95: %v / %v; unconstrained share per mille (n=%d): %v",
		len(before), pre, post, len(shares), share)
	for i, want := range [...]int64{453, 472, 501, 525, 549} {
		if got := share[i]; math.Abs(float64(got-want)) > .03*float64(want) {
			t.Errorf("fitted pre-session share quantile %d: got %d‰; want %d‰ within 3%%", i, got, want)
		}
	}
	// Check absolute medians against the same matched attempts. The older
	// remainder mixture retains a heavier tail than this fitting window.
	for _, check := range [...]struct {
		label     string
		got, want int64
	}{{"pre", pre[2], 214_000}, {"post", post[2], 216_000}} {
		if math.Abs(float64(check.got-check.want)) > .15*float64(check.want) {
			t.Errorf("%s-session median: got %d ms; want %d ms within 15%%", check.label, check.got, check.want)
		}
	}
}
