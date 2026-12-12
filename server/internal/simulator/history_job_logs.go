package simulator

import (
	"net/http"
	"strings"
)

const historyJobLogStoragePrefix = "/synthetic-job-logs/"

func (s Scenario) allowHistoryLogDownload(w http.ResponseWriter, r *http.Request, run HistoricalRun, expiredMessage string) bool {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return false
	}
	if run.Conclusion == nil || (*run.Conclusion != "success" && *run.Conclusion != "failure") {
		writeNotFound(w)
		return false
	}
	if _, expired := s.History.historyArchiveExpiry(run); expired {
		writeHistoryRunsError(w, http.StatusGone, expiredMessage)
		return false
	}
	return true
}

func (s Scenario) serveHistoryJobLog(w http.ResponseWriter, r *http.Request, repository, rawID, storageOrigin string) {
	w.Header().Set("Content-Type", "application/json")
	// The historical attempt job listing publishes the one agent job with
	// id == run_id. Resolve it directly without walking runs or job pages.
	_, _, run, ok := s.historyRunByID(repository, rawID)
	if !ok {
		writeNotFound(w)
		return
	}
	run = run.firstAttempt() // The cancelled rerun has no agent job.
	if !s.allowHistoryLogDownload(w, r, run, "Synthetic job logs have expired") {
		return
	}
	if storageOrigin != "" {
		w.Header().Set("Location", storageOrigin+historyJobLogStoragePrefix+repository+"/"+rawID+".txt")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusFound)
		return
	}
	log, err := historyAgentStepLog(run, s.Seed)
	if err != nil {
		writeHistoryRunsError(w, http.StatusInternalServerError, "Invalid synthetic job log")
		return
	}
	writeConditionalBody(w, r, "text/plain; charset=utf-8", log)
}

func (s Scenario) serveHistoryJobLogStorage(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, historyJobLogStoragePrefix), "/")
	if len(parts) != 3 {
		writeNotFound(w)
		return
	}
	id, ok := strings.CutSuffix(parts[2], ".txt")
	if !ok {
		writeNotFound(w)
		return
	}
	s.serveHistoryJobLog(w, r, parts[0]+"/"+parts[1], id, "")
}
