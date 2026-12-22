package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"
)

func TestHistoryIssuePublicationTiming(t *testing.T) {
	scenario := Scenario{Seed: 42, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var deliveryTimes, elapsedTimes, requestCounts, turnCounts []int64
	var orders, invalid int
	var sumX, sumY, sumXY, sumXX, sumYY float64
	for repo := range 8 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			if historySafeOutputKind(run, scenario.Seed) != "create_issue" {
				continue
			}
			trace, end, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, true)
			if err != nil {
				t.Fatal(err)
			}
			completed := historyRunUpdatedAt(run, scenario.Seed)
			var published, result time.Time
			var requests, turns int64
			for line := range bytes.Lines(trace) {
				var event struct {
					Type       string
					Timestamp  time.Time
					Provenance struct{ Phase string }
					Data       struct {
						Type     string
						NumTurns int64
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				switch event.Type {
				case "safe_output.result":
					if !published.IsZero() || event.Data.Type != "create_issue" || event.Provenance.Phase != "safe_outputs" {
						invalid++
					}
					published = event.Timestamp
				case "session.result":
					result = event.Timestamp
					turns = event.Data.NumTurns
				case "firewall.token_usage":
					requests++
				}
			}
			if !result.Equal(end) || !published.After(result) || !completed.After(published) {
				orders++
			}
			if len(deliveryTimes) == 0 {
				replay, replayEnd, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, true)
				_, clockEnd, clockErr := renderHistorySession(repositoryName(repo), run, scenario.Seed, false)
				if err != nil || clockErr != nil || !bytes.Equal(trace, replay) || !end.Equal(replayEnd) || !end.Equal(clockEnd) {
					t.Fatalf("issue trace or agent clock did not replay: %v, %v", err, clockErr)
				}
			}
			delay, elapsed := published.Sub(run.CreatedAt).Milliseconds(), completed.Sub(run.CreatedAt).Milliseconds()
			deliveryTimes = append(deliveryTimes, delay)
			elapsedTimes = append(elapsedTimes, elapsed)
			requestCounts = append(requestCounts, requests)
			turnCounts = append(turnCounts, turns)
			x, y := float64(delay), float64(elapsed)
			sumX, sumY, sumXY, sumXX, sumYY = sumX+x, sumY+y, sumXY+x*y, sumXX+x*x, sumYY+y*y
		}
	}
	if len(deliveryTimes) < 900 {
		t.Fatalf("only %d synthetic issues", len(deliveryTimes))
	}
	quantiles := func(xs []int64) [7]int64 {
		slices.Sort(xs)
		var values [7]int64
		for i, p := range [...]int{0, 5, 25, 50, 75, 95, 100} {
			values[i] = xs[(len(xs)-1)*p/100]
		}
		return values
	}
	delivery, elapsed := quantiles(deliveryTimes), quantiles(elapsedTimes)
	n := float64(len(deliveryTimes))
	correlation := (n*sumXY - sumX*sumY) / math.Sqrt((n*sumXX-sumX*sumX)*(n*sumYY-sumY*sumY))
	t.Logf("n=%d; delivery=%v; run elapsed=%v; turns=%v; requests=%v; delivery vs elapsed Pearson=%.3f",
		len(deliveryTimes), delivery, elapsed, quantiles(turnCounts), quantiles(requestCounts), correlation)
	if orders != 0 || invalid != 0 {
		t.Errorf("%d traces violate agent-end < delivery < workflow-completion; %d invalid delivery events", orders, invalid)
	}
	// Pooled observed creation-to-delivery percentiles of 44 matched deliveries
	// (28 from 2026-12-07 to 2026-12-09 and 16 from 2026-12-21 to 2026-12-22
	// UTC), rounded to seconds. Delivery is anchored to the safe_outputs job, so
	// it follows the run elapsed model: the upper quantiles inherit that
	// model's longer tail (p95 1,064 s against 654 s observed for issue runs).
	for i, target := range [...]struct{ want, tolerance int64 }{{367_000, 15}, {430_000, 15}, {462_000, 15}, {498_000, 25}, {549_000, 35}} {
		if got := delivery[i+1]; got*100 < target.want*(100-target.tolerance) || got*100 > target.want*(100+target.tolerance) {
			t.Errorf("delivery quantile = %d ms, want %d ms within %d%%", got, target.want, target.tolerance)
		}
	}
	if !(correlation >= .6 && correlation <= .99) {
		t.Errorf("delivery/elapsed Pearson = %.3f, want within 0.6 and 0.99 (observed 0.95, n=16)", correlation)
	}
}
