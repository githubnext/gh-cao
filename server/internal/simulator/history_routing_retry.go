package simulator

import (
	"math/rand/v2"
	"time"
)

// Model-routing classifier retries. A selection takes a second classifier
// attempt when the first one fails; retries are not independent per run but
// arrive in router degradation episodes. Mined routed attempts of one public
// upstream (n=131 in three windows, 2026-12-23 and 2026-12-26 UTC): 1 of 40
// retried (07:10-11:18), 16 of 44 (21:15-22:43), and 26 of 47 (15:50-19:26),
// where all 20 attempts before 17:30 were single-attempt and 26 of the 27
// after it retried. Fitted as a two-state latent episode per two-hour UTC
// block: healthy blocks retry about 1 in 60, degraded blocks 26 in 27, and a
// block is degraded with probability 0.33 so the pooled share is 0.33
// (43/131). Retried selections took p5/p50/p95 of 2.7/4.5/7.5 s in total (26
// attempts; 1.8-6.3 s with p50 3.7 s in the earlier window), a log-normal with
// mu 8.34 and sigma 0.40; the retry adds mu 8.22 / sigma 0.41 over the
// classifier core. The previous model retried 1 in 40 independently and added a
// 5.9 s median delay.
const (
	historyClassifierRetryBlock         = 2 * time.Hour
	historyClassifierDegradedBlock      = 0.33
	historyClassifierRetryShareHealthy  = 1.0 / 60
	historyClassifierRetryShareDegraded = 26.0 / 27
	historyClassifierRetryMu            = 8.22 // ln(3,700 ms) added by the retry
	historyClassifierRetrySigma         = 0.41
)

// historyClassifierRetryShare returns the retry probability of a selection
// made at the run's creation time. The block state comes from its own PRNG
// stream so every other routing draw stays unchanged.
func historyClassifierRetryShare(run HistoricalRun, seed int64) float64 {
	block := uint64(run.CreatedAt.UnixNano() / int64(historyClassifierRetryBlock)) // #nosec G115 -- bounded timestamp.
	rng := rand.New(rand.NewPCG(uint64(seed)^0x7e72a15e, block))                   // #nosec G115,G404 -- reproducible simulation, not security.
	if rng.Float64() < historyClassifierDegradedBlock {
		return historyClassifierRetryShareDegraded
	}
	return historyClassifierRetryShareHealthy
}
