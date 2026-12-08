package simulator

import "math/rand/v2"

type historyRequest struct {
	input, output, latency, priceWeight int
}

type historyTurn struct {
	throughRequest                                 int
	tool                                           string
	toolDuration, blockedDuration, inputSize, size int
}

type historyWorkload struct {
	requests    [historyMaxRequests]historyRequest
	turns       [historyLongTurnsMin + historyLongTurnsSpan - 1]historyTurn
	proxyMillis int
	priceWeight int
	toolCalls   int
}

// Plan the existing draws before serialization so each request can receive a
// share of the sampled session AIC. Clock-only replay needs no token pricing.
func (w *historyWorkload) draw(run HistoricalRun, seed int64, rng *rand.Rand, turns, requests int, serialize bool) {
	latencyRNG := rand.New(rand.NewPCG(uint64(seed)^0x1a7e9c, uint64(run.ID)))    // #nosec G115,G404 -- reproducible simulation, not security.
	additionalRNG := rand.New(rand.NewPCG(uint64(seed)^0xa6e17d, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	outputRNG := rand.New(rand.NewPCG(uint64(seed)^0x0f7489, uint64(run.ID)))     // #nosec G115,G404 -- reproducible simulation, not security.
	var requestNumber, toolWeight int
	for turn := 1; turn <= turns; turn++ {
		input := 2
		if turn == 1 || rng.IntN(4) == 0 {
			input = 1000 + rng.IntN(30_000)
		}
		outputSlot := historyOutputMin + rng.IntN(historyOutputSpan)
		if turns >= historyLongTurnsMin && rng.IntN(historyOutputBoostEvery) == 0 {
			outputSlot += historyBoostMin + rng.IntN(historyBoostSpan)
		}
		_ = rng.IntN(1000) // Preserve the stream position of subsequent token and tool draws.
		latency := historyRequestLatency(latencyRNG, outputSlot)
		// Spread requests across turns and still draw unused legacy slots.
		t := &w.turns[turn-1]
		t.throughRequest = (turn*requests + turns - 1) / turns
		firstInTurn := requestNumber
		for requestNumber < t.throughRequest {
			if requestNumber != firstInTurn {
				input = 2
				if additionalRNG.IntN(4) == 0 {
					input = 1000 + additionalRNG.IntN(30_000)
				}
				outputSlot = historyOutputMin + additionalRNG.IntN(historyOutputSpan)
				if additionalRNG.Float64() < historyBoostedRequestShare {
					outputSlot += historyBoostMin + additionalRNG.IntN(historyBoostSpan)
				}
				latency = historyRequestLatency(additionalRNG, outputSlot)
			}
			r := &w.requests[requestNumber]
			r.latency = latency
			w.proxyMillis += latency
			requestNumber++
			if !serialize {
				continue
			}
			r.input = input
			r.output = historyRequestOutputTokens(outputRNG, outputSlot)
			// Preserve relative prices and the separate engine USD estimate.
			r.priceWeight = input + 4*outputSlot
			w.priceWeight += r.priceWeight
		}
		if turn == turns || (turn > 1 && rng.IntN(4) == 0) {
			continue
		}
		w.toolCalls++
		t.tool = [...]string{"get_file_contents", "list_issues"}[rng.IntN(2)]
		t.toolDuration, t.size, t.inputSize = 10+rng.IntN(600), 128+rng.IntN(8192), 32+rng.IntN(128)
		t.blockedDuration = 5 + t.toolDuration%40 // Keep denied HTTP timing independent of the tool budget.
		toolWeight += t.toolDuration
	}
	if w.toolCalls > 0 && run.Conclusion != nil && *run.Conclusion == "success" {
		w.fitToolDurations(run, seed, turns, toolWeight)
	}
}
