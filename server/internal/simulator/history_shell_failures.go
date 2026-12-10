package simulator

import "math/rand/v2"

type historyShellFailures struct {
	rng               *rand.Rand
	remaining, failed int
}

// Fit a zero-inflated binomial to 340 paired root shell calls across 23
// successful Copilot attempts (2026-12-09 20:55 to 2026-12-10 01:54 UTC).
// A shared session draw captures the concentration of failures; condition the
// count on shell exposure and bound it at the observed maximum of two.
func historySampleShellFailures(run HistoricalRun, seed int64, shellCalls int) historyShellFailures {
	if shellCalls == 0 {
		return historyShellFailures{}
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x7368656c6c657272, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	const zeroInflation, perCall, maxFailures = 0.490, 0.137, 2
	failed := 0
	if rng.Float64() >= zeroInflation {
		for i := 0; i < shellCalls && failed < maxFailures; i++ {
			if rng.Float64() < perCall {
				failed++
			}
		}
	}
	return historyShellFailures{rng: rng, remaining: shellCalls, failed: failed}
}

// Choose from the remaining shell calls without replacement so the cap does
// not bias failures towards the first calls. Non-shell calls never consume a draw.
func (f *historyShellFailures) next() bool {
	failed := f.failed > 0 && f.rng.IntN(f.remaining) < f.failed
	f.remaining--
	if failed {
		f.failed--
	}
	return failed
}
