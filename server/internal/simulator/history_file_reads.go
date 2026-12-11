package simulator

import "math/rand/v2"

const historyFileReadTool = "view"

// Model the file-read share of existing non-shell local calls. The fit uses
// 18 successful Copilot sessions collected Dec 10, 2026 01:00–10:00 UTC.
// A binomial fits small workloads; larger workloads use a beta-binomial
// (a Pólya urn) so the read share varies from session to session.
type historyFileReadLabels struct {
	rng                        *rand.Rand
	opportunities, seen, reads int
}

func historySampleFileReadLabels(run HistoricalRun, seed int64, opportunities int) historyFileReadLabels {
	if opportunities == 0 {
		return historyFileReadLabels{}
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x76696577, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	return historyFileReadLabels{rng: rng, opportunities: opportunities}
}

// next labels one non-shell slot. Drawing in emission order gives both the
// fitted count and exchangeable positions without reshuffling the shell stream.
func (labels *historyFileReadLabels) next() string {
	probability := 0.118
	if labels.opportunities > 6 {
		const alpha, beta = 1.79, 1.36
		probability = (alpha + float64(labels.reads)) / (alpha + beta + float64(labels.seen))
	}
	labels.seen++
	if labels.rng.Float64() < probability {
		labels.reads++
		return historyFileReadTool
	}
	return historyOtherLocal
}
