package simulator

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
)

const historyAttemptLogStoragePrefix = "/synthetic-attempt-logs/"

func historyAgentLoopDelay(run HistoricalRun, seed int64) time.Duration {
	// Bounded empirical first root assistant turn delay (ms) in 35 matched
	// Copilot sessions, 2026-12-09 to 2026-12-10 UTC. This calibrates a
	// synthetic checkpoint, not the timing of a separate runner step.
	rng := rand.New(rand.NewPCG(uint64(seed)^0xa77e109, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	return time.Duration(historyClockQuantile(rng.Float64(), [7]int{103, 114, 128, 150, 162, 185, 186})) * time.Millisecond
}

const historyAgentStepLogName = "agent/1_Run agent.txt"

// Both downloads expose the same checkpoints for the single modeled agent step.
// The attempt endpoint wraps the text in a ZIP; the job endpoint serves plain text.
func historyAgentStepLog(run HistoricalRun, seed int64) ([]byte, error) {
	_, times, err := buildHistorySession("", run, seed, false)
	if err != nil {
		return nil, err
	}
	loop := times.start.Add(historyAgentLoopDelay(run, run.sessionSeed(seed)))
	result := "Agent execution completed."
	if *run.Conclusion == "failure" {
		result = "##[error]Synthetic agent execution failed."
	}
	// One step-file fixture for the modeled agent job, not a replay of
	// runner stdout or a fitted count of steps or error annotations.
	const layout = "2006-01-02T15:04:05.000Z"
	loopLine := "Agent loop started."
	if _, startup := historyStartupFailure(run, run.sessionSeed(seed)); startup {
		// The agent never started: the second checkpoint records the failed setup.
		loopLine = "Agent setup failed."
	}
	return fmt.Appendf(nil, "%s Agent execution started.\n%s %s\n%s %s\n",
		times.start.Format(layout), loop.Format(layout), loopLine, times.end.Format(layout), result), nil
}

func historyAttemptLogArchive(run HistoricalRun, seed int64) ([]byte, error) {
	log, err := historyAgentStepLog(run, seed)
	if err != nil {
		return nil, err
	}
	return historyArtifactZIP(map[string][]byte{historyAgentStepLogName: log}, historyAgentStepLogName)
}

func (s Scenario) serveHistoryAttemptLogs(w http.ResponseWriter, r *http.Request, repository, rawID, rawAttempt, storageOrigin string) {
	w.Header().Set("Content-Type", "application/json")
	_, _, run, ok := s.historyRunByID(repository, rawID)
	if ok {
		run, ok = run.exactAttempt(rawAttempt)
	}
	if !ok {
		writeNotFound(w)
		return
	}
	if !s.allowHistoryLogDownload(w, r, run, "Synthetic attempt logs have expired") {
		return
	}
	if storageOrigin != "" {
		w.Header().Set("Location", storageOrigin+historyAttemptLogStoragePrefix+repository+"/"+rawID+"/"+rawAttempt+".zip")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusFound)
		return
	}
	archive, err := historyAttemptLogArchive(run, s.Seed)
	if err != nil {
		writeHistoryRunsError(w, http.StatusInternalServerError, "Invalid synthetic attempt log archive")
		return
	}
	writeConditionalBody(w, r, "application/zip", archive)
}

func (s Scenario) serveHistoryAttemptLogStorage(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, historyAttemptLogStoragePrefix), "/")
	if len(parts) != 4 {
		writeNotFound(w)
		return
	}
	attempt, ok := strings.CutSuffix(parts[3], ".zip")
	if !ok {
		writeNotFound(w)
		return
	}
	s.serveHistoryAttemptLogs(w, r, parts[0]+"/"+parts[1], parts[2], attempt, "")
}
