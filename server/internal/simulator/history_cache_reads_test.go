package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestHistoryCacheReadDistribution(t *testing.T) {
	scenario := Scenario{Seed: 42, History: &History{Days: 20, RunsPerDay: 200, AsOf: "2026-12-10T00:00:00Z"}}
	repository := repositoryName(0)
	var replayRun HistoricalRun
	var replayBytes []byte
	var pooled, early, later []int
	var pairs, sumX, sumY, sumXX, sumYY, sumXY float64
	for offset := range 4000 {
		run := scenario.HistoricalRun(0, offset)
		if run.Conclusion == nil || *run.Conclusion != "success" {
			continue
		}
		content, err := historySession(repository, run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		if replayBytes == nil {
			replayRun, replayBytes = run, content
		}
		var request, previous int
		for line := range bytes.Lines(content) {
			if !bytes.HasPrefix(line, []byte(`{"type":"firewall.token_usage"`)) {
				continue
			}
			var event struct {
				Data struct {
					Usage struct{ CacheReadInputTokens int }
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			request++
			read := event.Data.Usage.CacheReadInputTokens
			if request == 1 {
				if read != 0 {
					t.Fatalf("first request changed: cache read = %d", read)
				}
				continue
			}
			pooled = append(pooled, read)
			if request <= 4 {
				early = append(early, read)
			} else if request >= 9 && request <= 16 {
				later = append(later, read)
			}
			if request > 2 {
				x, y := float64(previous), float64(read)
				pairs++
				sumX, sumY = sumX+x, sumY+y
				sumXX, sumYY, sumXY = sumXX+x*x, sumYY+y*y, sumXY+x*y
			}
			previous = read
		}
	}
	// Rounded nearest-rank quantiles from the observed requests, not read
	// back from the implementation. Separate windows detect lost warm-up.
	for _, band := range []struct {
		name     string
		sample   []int
		p50, p95 int
	}{
		{"all later requests", pooled, 42_900, 68_900},
		{"requests 2–4", early, 30_500, 42_900},
		{"requests 9–16", later, 53_500, 70_800},
	} {
		if len(band.sample) < 2000 {
			t.Fatalf("%s: only %d observations", band.name, len(band.sample))
		}
		slices.Sort(band.sample)
		for _, q := range []struct{ p, want int }{{50, band.p50}, {95, band.p95}} {
			got := band.sample[(len(band.sample)*q.p+99)/100-1]
			if math.Abs(float64(got-q.want)) > .15*float64(q.want) {
				t.Errorf("%s p%d = %d; want %d within 15%%", band.name, q.p, got, q.want)
			}
		}
	}
	correlation := (pairs*sumXY - sumX*sumY) / math.Sqrt((pairs*sumXX-sumX*sumX)*(pairs*sumYY-sumY*sumY))
	if math.IsNaN(correlation) || math.Abs(correlation-.79) > .12 {
		t.Errorf("adjacent cache read correlation = %.3f; want near the observed .79", correlation)
	}
	replay, err := historySession(repository, replayRun, scenario.Seed)
	if err != nil || !bytes.Equal(replayBytes, replay) {
		t.Fatalf("cache read tokens did not replay for the same scenario and run: %v", err)
	}
}
