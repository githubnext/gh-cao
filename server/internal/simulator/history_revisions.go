package simulator

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"iter"
	"math/rand/v2"
)

// Chunks bound the work needed to recover an arbitrary run's revision and keep
// revision identity independent of the requested page, date range or attempt.
const historyRevisionChunkSize = 256

type historyRevisionSpan struct{ start, end int }

func (s Scenario) historyRevisions(index, first, last int) iter.Seq[historyRevisionSpan] {
	return func(yield func(historyRevisionSpan) bool) {
		if first >= last {
			return
		}
		total := s.History.Days * s.History.RunsPerDay
		for chunk := first / historyRevisionChunkSize; chunk*historyRevisionChunkSize < last; chunk++ {
			rng := rand.New(rand.NewPCG(uint64(s.Seed)^0x5ca5e, uint64(index)<<32|uint64(chunk))) // #nosec G115,G404 -- reproducible simulation, not security.
			end := min((chunk+1)*historyRevisionChunkSize, total)
			for start := chunk * historyRevisionChunkSize; start < min(end, last); {
				next := min(start+historyRevisionSize(rng), end)
				if next > first && !yield(historyRevisionSpan{start, next}) {
					return
				}
				start = next
			}
		}
	}
}

// Observed branch-local runs per head SHA, 2026-12-07–08 UTC (28 revision
// groups, 57 runs). The bounded categorical fit describes sampled runs, not
// all commits or all workflow runs at a commit.
func historyRevisionSize(rng *rand.Rand) int {
	switch draw := rng.IntN(28); {
	case draw < 5:
		return 1
	case draw < 24:
		return 2
	case draw < 26:
		return 3
	default:
		return 4
	}
}

func (s Scenario) historyRevisionSHA(index, start int) string {
	if start == 0 {
		// The newest group points to the existing synthetic default-branch ref.
		return historyCommitSHA(fmt.Sprintf("%05d", index))
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "history-revision/%d/%d/%d", s.Seed, index, start))
	return hex.EncodeToString(sum[:20])
}

func (s Scenario) historyRevisionRange(index, first, last int, sha string) (int, int) {
	if first >= last || len(sha) != 40 {
		return 0, 0
	}
	if sha == s.historyRevisionSHA(index, 0) {
		// The common case (looking up the branch head) need not scan history.
		for span := range s.historyRevisions(index, 0, 1) {
			if end := min(last, span.end); first < end {
				return first, end
			}
		}
		return 0, 0
	}
	for span := range s.historyRevisions(index, first, last) {
		if span.start != 0 && s.historyRevisionSHA(index, span.start) == sha {
			return max(first, span.start), min(last, span.end)
		}
	}
	return 0, 0
}
