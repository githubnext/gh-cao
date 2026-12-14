package simulator

import (
	"errors"
	"math/rand/v2"
	"strconv"
	"time"
)

func (run HistoricalRun) startedAt() time.Time {
	if !run.rerunStartedAt.IsZero() {
		return run.rerunStartedAt
	}
	return run.CreatedAt
}

const historySecondAttemptIDBase = 20_000_000 // Disjoint from run and receipt IDs.

func (run HistoricalRun) cancelledBeforeAgent() bool {
	return !run.rerunStartedAt.IsZero() && run.Conclusion != nil && *run.Conclusion == "cancelled"
}

func (run HistoricalRun) attemptResourceID() int64 {
	if run.Attempt == 2 {
		return historySecondAttemptIDBase + run.ID
	}
	return run.ID
}

func (run HistoricalRun) sessionSeed(seed int64) int64 {
	if run.Attempt != 2 {
		return seed
	}
	// The producing rerun reuses the fitted session model, not its first
	// attempt's draws. Leave all first-attempt streams unchanged.
	rng := rand.New(rand.NewPCG(uint64(seed)^0xa77e2a2, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	return int64(rng.Uint64() >> 1)
}

func (s Scenario) validateProducingRerun() error {
	id := s.History.RerunWithUsageID
	if id == 0 {
		return nil
	}
	s.defaults()
	perRepo := int64(s.History.Days * s.History.RunsPerDay)
	run := s.HistoricalRun(int((id-1)/perRepo), int((id-1)%perRepo))
	asOf, _ := time.Parse(time.RFC3339, s.History.AsOf)
	if historyRunUpdatedAt(run, s.Seed).After(asOf) {
		return errors.New("synthetic history rerun_with_usage_id does not finish by as_of; select an older run or a different seed")
	}
	return nil
}

// Both opt-in reruns keep the failed first attempt.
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
