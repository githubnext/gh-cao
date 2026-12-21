package simulator

import (
	"encoding/json"
	"net/http"
	"time"
)

func (s Scenario) serveHistoryAttemptJobs(writer http.ResponseWriter, request *http.Request, repository, rawID, rawAttempt string) {
	writer.Header().Set("Content-Type", "application/json")
	index, offset, run, ok := s.historyRunByID(repository, rawID)
	if ok {
		run, ok = run.exactAttempt(rawAttempt)
	}
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	// The existing scenario represents only the agent job. Do not infer other
	// runner jobs from partial agent-session evidence. Successful attempts add
	// a fitted runner step inventory around the agent session; other
	// conclusions leave steps unmodeled because their session starts with the
	// run. The per-job log route uses the same attempt-specific job ID.
	sha := s.historyRunSHA(index, offset)
	if sha == "" {
		writeNotFound(writer)
		return
	}
	jobs := []any{}
	if !run.cancelledBeforeAgent() {
		at := run.startedAt().UTC().Format(time.RFC3339)
		completed := at
		if run.Attempt == 2 {
			completed = historyRunUpdatedAt(run, s.Seed).UTC().Format(time.RFC3339Nano)
		}
		job := map[string]any{
			"id": run.attemptResourceID(), "run_id": run.ID, "run_attempt": run.Attempt, "head_sha": sha, "name": "agent",
			"status": run.Status, "conclusion": run.Conclusion,
			"created_at": at, "started_at": at, "completed_at": completed,
		}
		if window, ok := historyAgentJobWindow(run, s.Seed); ok {
			const layout = time.RFC3339
			job["created_at"] = window.created.UTC().Truncate(time.Second).Format(layout)
			job["started_at"] = window.started.UTC().Truncate(time.Second).Format(layout)
			job["completed_at"] = window.completed.UTC().Truncate(time.Second).Format(layout)
			job["steps"] = window.jobSteps()
		}
		jobs = append(jobs, job)
	}
	start, end, page, valid := historyPage(request, len(jobs))
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "invalid attempt jobs pagination")
		return
	}
	body, err := json.Marshal(map[string]any{"total_count": len(jobs), "jobs": jobs[start:end]})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic job listing")
		return
	}
	if end < len(jobs) {
		historyLink(writer, request, page)
	}
	writeConditionalJSON(writer, request, body)
}
