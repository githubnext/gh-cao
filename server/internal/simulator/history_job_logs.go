package simulator

import (
	"fmt"
	"net/http"
	"strconv"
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
	// Resolve the agent job without walking run or job pages.
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || rawID != strconv.FormatInt(id, 10) {
		writeNotFound(w)
		return
	}
	slot := int(id/historyChainJobIDStride) - 1
	id %= historyChainJobIDStride
	runID := id
	if id > historySecondAttemptIDBase {
		runID -= historySecondAttemptIDBase
	}
	_, _, run, ok := s.historyRunByID(repository, strconv.FormatInt(runID, 10))
	if !ok {
		writeNotFound(w)
		return
	}
	if id == runID {
		run = run.firstAttempt()
	}
	if id != run.attemptResourceID() || run.cancelledBeforeAgent() {
		writeNotFound(w)
		return
	}
	var chainJob *historyChainJob
	if slot >= 0 {
		// Only a modeled chain job of this exact attempt has a log.
		if window, ok := historyAgentJobWindow(run, s.Seed); ok {
			if chain, ok := historyAttemptChain(run, s.Seed, window); ok {
				for i := range chain {
					if chain[i].slot == slot {
						chainJob = &chain[i]
					}
				}
			}
		}
		if chainJob == nil {
			writeNotFound(w)
			return
		}
	}
	if !s.allowHistoryLogDownload(w, r, run, "Synthetic job logs have expired") {
		return
	}
	if storageOrigin != "" {
		w.Header().Set("Location", storageOrigin+historyJobLogStoragePrefix+repository+"/"+rawID+".txt")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusFound)
		return
	}
	if chainJob != nil {
		const layout = "2006-01-02T15:04:05.000Z"
		writeConditionalBody(w, r, "text/plain; charset=utf-8", fmt.Appendf(nil, "%s Job %s started.\n%s Job %s completed.\n",
			chainJob.started.UTC().Format(layout), chainJob.name, chainJob.completed.UTC().Format(layout), chainJob.name))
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
