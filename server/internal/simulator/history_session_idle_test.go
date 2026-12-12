package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"
)

func TestHistorySessionIdleDistribution(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var opening, interior, closing []int
	for repo := range 4 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			if run.Conclusion == nil || *run.Conclusion != "success" {
				continue
			}
			repository := repositoryName(repo)
			trace, err := historySession(repository, run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			var start, firstRequest, toolStart, activeEnd, end time.Time
			var requests, active, wall int
			for line := range bytes.Lines(trace) {
				var event struct {
					Type      string
					Timestamp time.Time
					Data      struct {
						DurationMs int
						AgentID    string
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				if event.Data.AgentID != "" {
					continue // The root task already accounts for this interval.
				}
				switch event.Type {
				case "session.start":
					start = event.Timestamp
				case "firewall.token_usage":
					if requests == 0 {
						firstRequest = event.Timestamp.Add(-time.Duration(event.Data.DurationMs) * time.Millisecond)
					}
					requests++
					active += event.Data.DurationMs
					activeEnd = event.Timestamp
				case "tool.execution_start":
					toolStart = event.Timestamp
				case "tool.execution_complete":
					// Count the entire tool window, not just GitHub/MCP calls.
					active += int(event.Timestamp.Sub(toolStart).Milliseconds())
					activeEnd = event.Timestamp
				case "session.result":
					end, wall = event.Timestamp, event.Data.DurationMs
				}
			}
			if len(opening) == 0 {
				// Safe-output detail uses the clock-only path; it must include
				// exactly the same idle as serialized usage.
				_, replayEnd, err := renderHistorySession(repository, run, scenario.Seed, false)
				if err != nil || !end.Equal(replayEnd) {
					t.Fatalf("clock-only replay = %s, %v; want %s", replayEnd, err, end)
				}
			}
			firstGap := int(firstRequest.Sub(start).Milliseconds())
			lastGap := int(end.Sub(activeEnd).Milliseconds())
			middle := wall - active - firstGap - lastGap
			if firstGap <= 0 || lastGap <= 0 || middle <= 0 || end.Sub(start).Milliseconds() != int64(wall) {
				t.Fatalf("invalid idle accounting: startup %d, interior %d, wrap-up %d, wall %d", firstGap, middle, lastGap, wall)
			}
			opening = append(opening, firstGap)
			closing = append(closing, lastGap)
			// Compare the interior gap at a fixed request count. The overall
			// marginal would also depend on the fleet's request-count mix.
			if requests == 12 {
				interior = append(interior, middle)
			}
		}
	}
	for _, sample := range []struct {
		name     string
		values   []int
		p50, p95 int
	}{
		{"startup", opening, 190, 216},
		{"interior with 12 requests", interior, 317, 447},
		{"wrap-up", closing, 60, 83},
	} {
		if len(sample.values) < 100 {
			t.Fatalf("%s: only %d sessions", sample.name, len(sample.values))
		}
		slices.Sort(sample.values)
		for _, target := range []struct{ percentile, want int }{{50, sample.p50}, {95, sample.p95}} {
			got := sample.values[(len(sample.values)-1)*target.percentile/100]
			if math.Abs(float64(got-target.want)) > 0.15*float64(target.want) {
				t.Errorf("%s p%d = %d ms; want %d ms within 15%%", sample.name, target.percentile, got, target.want)
			}
		}
	}
}
