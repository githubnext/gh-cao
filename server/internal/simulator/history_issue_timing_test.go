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
	// Pooled observed creation-to-delivery percentiles, rounded to seconds.
	for i, target := range [...]int64{357_000, 425_000, 457_000, 486_000, 546_000} {
		if got := delivery[i+1]; got*100 < target*85 || got*100 > target*115 {
			t.Errorf("delivery quantile = %d ms, want %d ms within 15%%", got, target)
		}
	}
	if !(correlation >= .65 && correlation <= .95) {
		t.Errorf("delivery/elapsed Pearson = %.3f, want within 0.15 of observed 0.80", correlation)
	}
}
