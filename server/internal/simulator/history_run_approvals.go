package simulator

import (
	"encoding/json"
	"net/http"
)

// serveHistoryRunApprovals serves GET /repos/{owner}/{repo}/actions/runs/{id}/approvals,
// the deployment-protection review history of a workflow run. Synthetic gh-aw
// workflows target no environment with required reviewers, so every known run
// has an empty history, which is what GitHub returns in that case. The route
// follows run detail scope: unknown repositories and run IDs, and runs with no
// modeled revision, are 404. Only GET is allowed. The history is not paginated
// by GitHub, so page parameters are ignored. Responses carry a strong ETag with
// 304 revalidation, and quota and fault modes apply through the shared
// middleware. No synthetic draw is made, so other generated data is unchanged.
func (s Scenario) serveHistoryRunApprovals(writer http.ResponseWriter, request *http.Request, repository, rawID string) {
	writer.Header().Set("Content-Type", "application/json")
	index, offset, _, ok := s.historyRunByID(repository, rawID)
	if !ok || s.historyRunSHA(index, offset) == "" {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	body, err := json.Marshal([]any{})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic approval history")
		return
	}
	writeConditionalJSON(writer, request, body)
}
