package simulator

import "math/rand/v2"

const (
	historyShellTool  = "bash"
	historyOtherLocal = "local_tool"
)

type historyLocalToolLabels struct {
	rng              *rand.Rand
	remaining, shell int
}

func historySampleLocalToolLabels(run HistoricalRun, seed int64, total, local int) historyLocalToolLabels {
	if local == 0 {
		return historyLocalToolLabels{}
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x7368656c6c, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	// Beta-binomial fit to 660 paired root tools across 25 successful Copilot
	// attempts on Dec 9, 2026 UTC. The Pólya urn pools trials within a session
	// so the shell share can vary more than in a fixed-rate binomial.
	const alpha, beta = 5.2, 4.2
	shell := 0
	for i := range total {
		if rng.Float64() < (alpha+float64(shell))/(alpha+beta+float64(i)) {
			shell++
		}
	}
	// Old GitHub calls keep their labels; only local slots can be shell calls.
	return historyLocalToolLabels{rng: rng, remaining: local, shell: min(shell, local)}
}

func (labels *historyLocalToolLabels) next() string {
	// Choose among the remaining slots without replacement. Do not bunch the
	// new labels at the beginning of each session or change event timing.
	isShell := labels.shell > 0 && labels.rng.IntN(labels.remaining) < labels.shell
	labels.remaining--
	if isShell {
		labels.shell--
		return historyShellTool
	}
	return historyOtherLocal
}
