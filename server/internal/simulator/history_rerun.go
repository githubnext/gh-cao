package simulator

import (
	"strconv"
	"time"
)

func (run HistoricalRun) startedAt() time.Time {
	if !run.rerunStartedAt.IsZero() {
		return run.rerunStartedAt
	}
	return run.CreatedAt
}

// The opt-in rerun keeps the first attempt's usage, but has no usage of its own.
func (run HistoricalRun) firstAttempt() HistoricalRun {
	if run.Attempt == 2 {
		run.Attempt = 1
		run.Conclusion = new("failure")
		run.rerunStartedAt = time.Time{}
	}
	return run
}

func (run HistoricalRun) exactAttempt(raw string) (HistoricalRun, bool) {
	switch {
	case raw == strconv.Itoa(run.Attempt):
		return run, true
	case raw == "1" && run.Attempt == 2:
		return run.firstAttempt(), true
	default:
		return HistoricalRun{}, false
	}
}
