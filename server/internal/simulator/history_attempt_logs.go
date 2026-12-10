package simulator

import (
	"archive/zip"
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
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

func historyAttemptLogArchive(run HistoricalRun, seed int64) ([]byte, error) {
	_, end, err := renderHistorySession("", run, seed, false)
	if err != nil {
		return nil, err
	}
	start := run.CreatedAt.UTC()
	loop := start.Add(historyAgentLoopDelay(run, seed))
	result := "Agent execution completed."
	if *run.Conclusion == "failure" {
		result = "##[error]Synthetic agent execution failed."
	}
	// One step-file fixture for the modeled agent job, not a replay of
	// runner stdout or a fitted count of steps or error annotations.
	const layout = "2006-01-02T15:04:05.000Z"
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	entry, err := archive.Create("agent/1_Run agent.txt")
	if err != nil {
		return nil, err
	}
	if _, err := fmt.Fprintf(entry, "%s Agent execution started.\n%s Agent loop started.\n%s %s\n",
		start.Format(layout), loop.Format(layout), end.Format(layout), result); err != nil {
		return nil, err
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return content.Bytes(), nil
}

func (s Scenario) serveHistoryAttemptLogs(w http.ResponseWriter, r *http.Request, repository, rawID, rawAttempt, storageOrigin string) {
	w.Header().Set("Content-Type", "application/json")
	_, _, run, ok := s.historyRunByID(repository, rawID)
	if !ok || rawAttempt != strconv.Itoa(run.Attempt) {
		writeNotFound(w)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if run.Conclusion == nil || (*run.Conclusion != "success" && *run.Conclusion != "failure") {
		writeNotFound(w)
		return
	}
	if _, expired := s.History.historyArchiveExpiry(run); expired {
		writeHistoryRunsError(w, http.StatusGone, "Synthetic attempt logs have expired")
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
