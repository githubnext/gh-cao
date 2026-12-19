package simulator

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// Firewall-denied egress per agent session, fitted to 29 completed Copilot and
// Pi sessions from one public gh-aw upstream created 2026-12-18T09:23Z to
// 22:11Z (17 denied CONNECT requests among 4,513 firewall HTTP observations).
//
//   - 6 of 29 sessions (21%) had any denial; none of 23 sessions with at most
//     19 proxy requests had one and all 6 sessions with 22 or more did. A
//     ridge-penalised (lambda 0.1) logistic of the request count gives the
//     chance of any denial: logit = -1.3 + 1.8*(requests-20).
//   - A session with denials had 1 + Poisson(1.83) of them (observed 5, 4, 3,
//     2, 2, 1; mean 2.83).
//   - Denials sit in the middle of the session (fraction of the session clock
//     at p0/p50/p100 of 0.23/0.38/0.72) and about half join the previous one
//     at the same instant, so they come in short bursts.
const (
	blockedEgressLogitIntercept = -1.3
	blockedEgressLogitSlope     = 1.8
	blockedEgressLogitOrigin    = 20
	blockedEgressExtraMean      = 1.83
	blockedEgressJoinShare      = 0.5
)

// blockedEgressPositionQuantiles are the empirical inverse CDF of the denial
// position within the session at ranks 0, 0.1, 0.25, 0.5, 0.75, 0.9, 0.95 and 1.
var blockedEgressPositionQuantiles = [...]float64{0.23, 0.28, 0.29, 0.38, 0.47, 0.64, 0.72, 0.72}
var blockedEgressPositionRanks = [...]float64{0, 0.1, 0.25, 0.5, 0.75, 0.9, 0.95, 1}

// historyBlockedEgressPlan places the denied egress requests of one session on
// its GitHub tool calls in ascending order.
type historyBlockedEgressPlan struct {
	run    HistoricalRun
	seed   int64
	at     []int
	cursor int
}

// historyPlanBlockedEgress draws whether the gh-aw firewall denied egress during
// the session, how many requests and after which GitHub tool calls. Whether a
// session sees any denial rises steeply with the amount of agent work, so short
// sessions have none. A separate PRNG stream keeps every other draw of the
// session unchanged.
func historyPlanBlockedEgress(run HistoricalRun, seed int64, requests, toolCalls int, serialize bool) historyBlockedEgressPlan {
	plan := historyBlockedEgressPlan{run: run, seed: seed}
	if !serialize || toolCalls == 0 {
		return plan
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0xf1e3a11, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	logit := blockedEgressLogitIntercept + blockedEgressLogitSlope*float64(requests-blockedEgressLogitOrigin)
	if rng.Float64() >= 1/(1+math.Exp(-logit)) {
		return plan
	}
	// Knuth's Poisson sampler for the extra denials beyond the first.
	count, product, limit := 1, rng.Float64(), math.Exp(-blockedEgressExtraMean)
	for product > limit {
		count++
		product *= rng.Float64()
	}
	plan.at = make([]int, 0, count)
	last := 0
	for i := range count {
		call := last
		if i == 0 || rng.Float64() >= blockedEgressJoinShare {
			call = historyBlockedEgressCall(rng.Float64(), toolCalls)
			call = max(call, last)
		}
		plan.at = append(plan.at, call)
		last = call
	}
	return plan
}

// historyBlockedEgressCall maps a rank on the empirical position curve to a
// 1-based GitHub tool call.
func historyBlockedEgressCall(rank float64, toolCalls int) int {
	position := blockedEgressPositionQuantiles[len(blockedEgressPositionQuantiles)-1]
	for i := 1; i < len(blockedEgressPositionRanks); i++ {
		if rank <= blockedEgressPositionRanks[i] {
			lo, hi := blockedEgressPositionRanks[i-1], blockedEgressPositionRanks[i]
			share := (rank - lo) / (hi - lo)
			position = blockedEgressPositionQuantiles[i-1] + share*(blockedEgressPositionQuantiles[i]-blockedEgressPositionQuantiles[i-1])
			break
		}
	}
	return min(toolCalls, max(1, int(math.Ceil(position*float64(toolCalls)))))
}

// next returns the host denied after the given GitHub tool call, or "" when no
// more denials belong to it. Call it repeatedly for one call.
func (p *historyBlockedEgressPlan) next(call int) string {
	if p.cursor >= len(p.at) || p.at[p.cursor] != call {
		return ""
	}
	host := historyBlockedEgressHost(p.run, p.seed, p.cursor)
	p.cursor++
	return host
}

// historyBlockedEgressHost picks a denied destination. A fleet has a small set
// of recurring disallowed destinations (a package registry, a telemetry
// endpoint, a CDN) that tools keep reaching for, a few of them far more often
// than the rest, so the same domain is denied again across runs and a
// most-blocked ranking is informative. The set is derived from the seed.
func historyBlockedEgressHost(run HistoricalRun, seed int64, ordinal int) string {
	rng := rand.New(rand.NewPCG(uint64(seed)^0xf1e3a12, uint64(run.ID)<<8|uint64(ordinal))) // #nosec G115,G404 -- reproducible simulation, not security.
	pool := rand.New(rand.NewPCG(uint64(seed)^0xb10c4ed, 1))                                // #nosec G115,G404 -- reproducible simulation, not security.
	services := [...]string{"registry", "packages", "telemetry", "cdn", "api", "mirror"}
	domains := [...]string{"contoso.com", "contoso.net", "contoso.org", "contoso-cdn.com"}
	var hosts [blockedEgressDestinations]string
	for i := range hosts {
		hosts[i] = fmt.Sprintf("%s-%04x.%s", services[pool.IntN(len(services))], pool.IntN(0x10000), domains[pool.IntN(len(domains))])
	}
	// Squaring a uniform draw skews the choice toward the first destinations.
	pick := rng.Float64()
	return hosts[int(pick*pick*float64(len(hosts)))]
}
