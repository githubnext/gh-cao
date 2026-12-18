package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestHistoryCacheWriteDistribution(t *testing.T) {
	scenario := Scenario{Seed: 42, History: &History{Days: 20, RunsPerDay: 400, AsOf: "2026-12-17T00:00:00Z"}}
	repository := repositoryName(0)
	var replayRun HistoricalRun
	var replayBytes []byte
	var first, secondWarm, cold, longLow, longHigh []int
	var later [5][]int
	var largeFresh, largeFreshZero, smallFreshZero int
	for offset := range 8000 {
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
		var request int
		for line := range bytes.Lines(content) {
			if !bytes.HasPrefix(line, []byte(`{"type":"firewall.token_usage"`)) {
				continue
			}
			var event struct {
				Data struct {
					Usage struct {
						CacheCreationInputTokens          *int
						CacheReadInputTokens, InputTokens int
					}
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			request++
			usage := event.Data.Usage
			if usage.CacheCreationInputTokens == nil || *usage.CacheCreationInputTokens < 0 {
				t.Fatalf("run %d request %d: absent or negative cache writes", run.ID, request)
			}
			write := *usage.CacheCreationInputTokens
			if request == 1 {
				first = append(first, write)
				continue
			}
			band := 0
			switch {
			case request >= 17:
				band = 4
			case request >= 9:
				band = 3
			case request >= 5:
				band = 2
			case request >= 3:
				band = 1
			}
			later[band] = append(later[band], write)
			if request == 2 && usage.CacheReadInputTokens > 0 {
				secondWarm = append(secondWarm, write)
			}
			switch {
			case usage.CacheReadInputTokens == 0:
				cold = append(cold, write)
			case request > 2 && usage.InputTokens > 10:
				largeFresh++
				if write == 0 {
					largeFreshZero++
				}
			case write == 0:
				smallFreshZero++
			}
			if request >= 17 && usage.CacheReadInputTokens > 0 {
				if usage.CacheReadInputTokens < 44_600 {
					longLow = append(longLow, write)
				} else {
					longHigh = append(longHigh, write)
				}
			}
		}
	}
	// Match the observed ordinal mix, not the simulator's shorter workloads.
	// Evenly spaced midpoints sample each bin's empirical CDF deterministically.
	var matchedLater []int
	for band, count := range [...]int{20, 40, 80, 133, 156} {
		sample := later[band]
		if len(sample) < 2000 {
			t.Fatalf("ordinal band %d: only %d observations", band, len(sample))
		}
		slices.Sort(sample)
		for i := range count {
			matchedLater = append(matchedLater, sample[(2*i+1)*len(sample)/(2*count)])
		}
	}
	if len(secondWarm) < 2000 {
		t.Fatalf("only %d warm second requests", len(secondWarm))
	}
	var secondQuantiles [5]int
	for i, p := range [...]int{5, 25, 50, 75, 95} {
		secondQuantiles[i] = cacheWritePercentile(secondWarm, p)
	}
	t.Logf("warm second request, n=%d, p5/p25/p50/p75/p95=%v", len(secondWarm), secondQuantiles)
	// 20 prior and 30 fresh successful Copilot sessions, weighted by
	// sample size. Use the pooled ordinal-two p50 and p95, not all writes.
	for _, q := range []struct{ p, got, want int }{{50, secondQuantiles[2], 7_278}, {95, secondQuantiles[4], 9_990}} {
		if math.Abs(float64(q.got-q.want)) > .10*float64(q.want) {
			t.Errorf("warm second request p%d = %d; want %d within 10%%", q.p, q.got, q.want)
		}
	}
	for _, band := range []struct {
		name     string
		sample   []int
		p50, p95 int
	}{
		{"first", first, 17_956, 30_450},
		{"later, matched ordinal mix", matchedLater, 1_998, 10_378},
		{"later cold", cold, 10_378, 27_187},
	} {
		if len(band.sample) < 400 {
			t.Fatalf("%s: only %d observations", band.name, len(band.sample))
		}
		for _, q := range []struct{ p, want int }{{50, band.p50}, {95, band.p95}} {
			got := cacheWritePercentile(band.sample, q.p)
			if math.Abs(float64(got-q.want)) > .15*float64(q.want) {
				t.Errorf("%s p%d = %d; want %d within 15%%", band.name, q.p, got, q.want)
			}
		}
	}
	// With warm reads at request 17+, observed p95 was higher on the
	// lower-read half (12.9k versus 4.4k), even at matched ordinal.
	if len(longLow) < 400 || len(longHigh) < 400 {
		t.Fatalf("too few long warm requests: lower read=%d, upper read=%d", len(longLow), len(longHigh))
	}
	if low, high := cacheWritePercentile(longLow, 95), cacheWritePercentile(longHigh, 95); low < 2*high || high == 0 {
		t.Errorf("request 17+ warm writes p95: lower read=%d, upper read=%d; want a heavier tail with fewer reads", low, high)
	}
	if largeFresh < 1000 || math.Abs(float64(largeFreshZero)/float64(largeFresh)-.44) > .06 || smallFreshZero != 0 {
		t.Errorf("warm zero writes: %d/%d at larger fresh input, %d at small fresh input", largeFreshZero, largeFresh, smallFreshZero)
	}
	replay, err := historySession(repository, replayRun, scenario.Seed)
	if err != nil || !bytes.Equal(replayBytes, replay) {
		t.Fatalf("cache write tokens did not replay for the same scenario and run: %v", err)
	}
}

func TestHistoryWarmSecondCacheWriteReplayAndIsolation(t *testing.T) {
	run := HistoricalRun{ID: 101, Attempt: 1}
	const seed, read = 42, 19_400
	stream := historySampleCacheWrites(run, seed)
	control := historySampleCacheWrites(run, seed)
	got := historyCacheWrite(run, seed, stream, 2, read, 2)
	_ = control.Float64() // The original warm second request consumed one draw.
	if next, want := stream.Uint64(), control.Uint64(); next != want {
		t.Fatal("the warm second request changed the stream for later writes")
	}
	if replay := historyCacheWrite(run, seed, stream, 2, read, 2); replay != got {
		t.Fatalf("warm second request did not replay independently of the later-write stream: %d != %d", replay, got)
	}
	if other := historyCacheWrite(run, seed+1, stream, 2, read, 2); other == got {
		t.Fatal("warm second request did not vary with the scenario seed")
	}
}

func cacheWritePercentile(sample []int, p int) int {
	slices.Sort(sample)
	return sample[(len(sample)*p+99)/100-1]
}
