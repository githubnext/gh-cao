package simulator

import (
	"encoding/json"
	"net/http"
	"net/url"
)

// The branch list is a structural fixture, not a fit to mined workflow
// activity: gh-aw run logs carry head branch names but no branch inventory.
// Synthetic history has exactly one branch, the default branch, whose head is
// the same commit served by the Git ref and commit list routes. The branch is
// reported unprotected because no evidence supports a protection rate; the
// protected filter is honored so a protected-only query returns an empty page.
// No random draw is involved, so enabling this route leaves every run,
// revision and release draw unchanged.

func validBranchListQuery(query url.Values) bool {
	for key, values := range query {
		if len(values) != 1 || values[0] == "" {
			return false
		}
		switch key {
		case "page", "per_page":
		case "protected":
			if values[0] != "true" && values[0] != "false" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// serveHistoryBranchList serves GET /repos/{owner}/{repo}/branches for
// scenario repositories with the GitHub default page size of 30, a 100-entry
// cap, a next Link and an entity tag. It needs no history window: the head
// SHA is the existing deterministic default-branch head.
func (s Scenario) serveHistoryBranchList(writer http.ResponseWriter, request *http.Request, repository string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.repositoryIndex(repository)
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || !validBranchListQuery(query) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported branch list query")
		return
	}
	branches := []map[string]any{}
	if query.Get("protected") != "true" {
		sha := s.historyRevisionSHA(index, 0)
		branches = append(branches, map[string]any{
			"name":      historyDefaultBranch,
			"commit":    map[string]string{"sha": sha, "url": "https://api.github.com/repos/" + repository + "/commits/" + sha},
			"protected": false,
		})
	}
	start, end, page, valid := historyPageWithDefault(query, len(branches), 30)
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid branch pagination")
		return
	}
	if end < len(branches) {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(branches[start:end])
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic branch list")
		return
	}
	writeConditionalJSON(writer, request, body)
}
