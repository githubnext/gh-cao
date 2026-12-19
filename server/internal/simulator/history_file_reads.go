package simulator

import "math/rand/v2"

const historyFileReadTool = "view"

// Model the file-read share of existing non-shell local calls with a
// beta-binomial (a Pólya urn), so the share varies across sessions.
type historyFileReadLabels struct {
	rng              *rand.Rand
	alpha, priorMass float64
	seen, reads      int
}

func historySampleFileReadLabels(run HistoricalRun, seed int64, opportunities int) historyFileReadLabels {
	if opportunities == 0 {
		return historyFileReadLabels{}
	}
	// Retain the larger-workload fit from 18 successful Copilot sessions
	// collected Dec 10, 2026 01:00–10:00 UTC. The smaller-workload fit uses
	// 22 successful sessions with 1–10 slots, Dec 17, 2026 13:00–19:00 UTC.
	alpha, priorMass := 1.79, 1.79+1.36
	if opportunities <= 10 {
		alpha, priorMass = 0.77, 0.77+2.07
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x76696577, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	return historyFileReadLabels{rng: rng, alpha: alpha, priorMass: priorMass}
}

// next labels one non-shell slot. Drawing in emission order gives both the
// fitted count and exchangeable positions without reshuffling the shell stream.
func (labels *historyFileReadLabels) next() string {
	probability := (labels.alpha + float64(labels.reads)) / (labels.priorMass + float64(labels.seen))
	labels.seen++
	if labels.rng.Float64() < probability {
		labels.reads++
		return historyFileReadTool
	}
	return historyOtherLocal
}
