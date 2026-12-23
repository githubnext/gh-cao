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
	// Successful attempts add a fitted runner step inventory around the agent
	// session and the fitted non-agent job chain (pre_activation, activation,
	// detection, safe_outputs, conclusion and the optional prefilter and evals
	// jobs). Other conclusions model only the agent job without steps because
	// their session starts with the run; no chain is inferred from partial
	// evidence. The per-job log route uses the same attempt-specific job IDs.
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
		if run.Conclusion != nil && *run.Conclusion == "failure" {
			// A failed attempt queues and runs the pre-agent jobs before its
			// session, and its run outlives the agent job. The job spans the
			// session clocks, which the agent step log shares.
			if times, err := historySessionClock(run, s.Seed); err == nil {
				at = times.start.UTC().Format(time.RFC3339)
				completed = times.end.UTC().Format(time.RFC3339)
			}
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
			if chain, ok := historyAttemptChain(run, s.Seed, window); ok {
				// Successful attempts carry the fitted job chain around the
				// agent job, listed in creation order.
				const layout = time.RFC3339
				placed := false
				for _, other := range chain {
					if !placed && !other.created.Before(window.created) {
						jobs, placed = append(jobs, job), true
					}
					jobs = append(jobs, map[string]any{
						"id": other.id, "run_id": run.ID, "run_attempt": run.Attempt, "head_sha": sha, "name": other.name,
						"status": "completed", "conclusion": "success",
						"created_at":   other.created.UTC().Truncate(time.Second).Format(layout),
						"started_at":   other.started.UTC().Truncate(time.Second).Format(layout),
						"completed_at": other.completed.UTC().Truncate(time.Second).Format(layout),
					})
				}
				if !placed {
					jobs = append(jobs, job)
				}
				job = nil
			}
		}
		if job != nil {
			jobs = append(jobs, job)
		}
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
