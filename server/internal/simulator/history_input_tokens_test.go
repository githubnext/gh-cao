package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestHistoryFreshInputDistribution(t *testing.T) {
	scenario := Scenario{Seed: 42, History: &History{Days: 25, RunsPerDay: 400, AsOf: "2026-12-16T00:00:00Z"}}
	var first, later, totals, heavy []int
	var laterN, sumX, sumY, sumXX, sumYY, sumXY float64
	for offset := range 10_000 {
		run := scenario.HistoricalRun(0, offset)
		if run.Conclusion == nil || *run.Conclusion != "success" {
			continue
		}
		content, err := historySession(repositoryName(0), run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		var request, total int
		for line := range bytes.Lines(content) {
			if !bytes.HasPrefix(line, []byte(`{"type":"firewall.token_usage"`)) {
				continue
			}
			var event struct {
				Data struct {
					Usage struct{ InputTokens, CacheReadInputTokens int }
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			usage := event.Data.Usage
			request++
			total += usage.InputTokens
			if request == 1 {
				first = append(first, usage.InputTokens)
				continue
			}
			later = append(later, usage.InputTokens)
			x, y := math.Log1p(float64(usage.InputTokens)), math.Log1p(float64(usage.CacheReadInputTokens))
			laterN++
			sumX, sumY = sumX+x, sumY+y
			sumXX, sumYY, sumXY = sumXX+x*x, sumYY+y*y, sumXY+x*y
		}
		if request == 0 {
			t.Fatal("successful session missing proxy usage")
		}
		totals = append(totals, total)
		if request >= 24 {
			heavy = append(heavy, total)
		}
	}
	// Rounded observed nearest-rank quantiles, not model parameters. Check
	// the first and later requests separately so neither masks the other.
	for _, band := range []struct {
		name     string
		sample   []int
		p50, p95 int
	}{
		{"first request", first, 3223, 3237},
		{"later requests", later, 2, 495},
		{"session total", totals, 3263, 6402},
		{"24+ request session total", heavy, 6079, 7898},
	} {
		if len(band.sample) < 500 {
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
	// Observed later-request log-count correlation was -.41. Independent
	// fresh-input draws would erase the inverse association with cache reads.
	r := (laterN*sumXY - sumX*sumY) / math.Sqrt((laterN*sumXX-sumX*sumX)*(laterN*sumYY-sumY*sumY))
	if math.IsNaN(r) || math.Abs(r-(-.41)) > .15 {
		t.Errorf("later input vs. cache-read correlation = %.3f; want near -.41", r)
	}
}

func TestHistoryFreshInputReplay(t *testing.T) {
	run := HistoricalRun{ID: 101, Attempt: 1}
	cacheReads := []int{0, 19_400, 0, 0}
	const seed = 42
	got := historyInputTokens(run, seed, cacheReads)
	if replay := historyInputTokens(run, seed, cacheReads); got != replay {
		t.Fatal("same seed, run and cache observations produced different fresh inputs")
	}
	if got == historyInputTokens(run, seed+1, cacheReads) {
		t.Fatal("fresh inputs did not use the scenario seed")
	}
	if got[1] != 2 || (got[2] > 10) == (got[3] > 10) {
		t.Fatalf("want two tokens on request two and a burst on exactly one of the two later misses; got %v", got[:len(cacheReads)])
	}
}
